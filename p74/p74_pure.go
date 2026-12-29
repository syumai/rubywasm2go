package p74

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p64"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var G, e4, e5, e6, e7, e8, L, e9, fa, fb, fc, Y, N, bd, Z, fd int32
	var fe, ff, fg, fh, fi, fj, ay, fk, v, e, az, l, n, f, w, x int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, o, C, bx, by, p, s, g, y, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, fl, fm, fn int32
	var q, t, h, z, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, fo, fp, fq, r, u, i, A, b9, ca, cb int32
	var cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, fr int32
	var fs, ft, fu, fv, O, aa, P, cr, cs, aA, aB, ab, ac, ad, aC, j int32
	var aD, fw, ct, fx, fy, fz, fA, fB, cu, fC, fD, cv, aE, fE, fF, fG int32
	var fH, fI, fJ, fK, cw, fL, cx, fM, aF, fN, aG, aH, fO, cy, fP, fQ int32
	var fR, fS, fT, Q, fU, fV, fW, fX, fY, R, cz, cA, D, cB, fZ, f0 int32
	var f1, f2, f3, f4, f5, aI, f6, f7, cC, K, cD, f8, d, b, cE, cF int32
	var cG, f9, ga, gb, cH, aJ, gc, gd, ge, cI, gf, gg, aK, gh, cJ, cK int32
	var cL, cM, gi, gj, aL, gk, cN, cO, cP, cQ, gl, gm, aM, gn, cR, cS int32
	var cT, aN, gp, cU, cV, cW, cX, gq, gr, ae, gs, cY, cZ, c0, gt, c1 int32
	var c2, c3, c4, gu, gv, aO, gw, c5, c6, c7, af, gx, c8, c9, da, gy int32
	var db, dc, dd, de, gz, gA, S, gB, df, dg, dh, gC, di, dj, dk, gD int32
	var dl, dm, dn, do, gE, gF, B, dp, dq, E, ag, ah, ai, gG, aj, gH int32
	var dr, ak, al, gI, ds, gJ, gK, am, gL, dt, du, dv, an, gM, gN, dw int32
	var dx, dy, gO, T, gP, gQ, gR, gS, gT, gU, gV, gW, dz, gX, gY, gZ int32
	var g0, g1, g2, g3, dA, g4, g5, g6, g7, g8, g9, ha, dB, hb, hc, aP int32
	var aQ, hd, dC, he, hf, hg, hh, hi, aR, hj, hk, hl, dD, ao, aS, hm int32
	var hn, ho, hp, hq, hr, hs, dE, ht, hu, dF, hv, aT, hw, dG, hx, hy int32
	var hz, hA, hB, hC, hD, hE, hF, aU, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, dH, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, dI int32
	var h2, h3, dJ, dK, dL, dM, h4, h5, h6, h7, h8, h9, U, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, dN, il, im, in, io, ip, dO, iq, aV int32
	var ir, is, it, iu, aW, aX, aY, iv, aZ, iw, ix, iy, iz, iA, V, iB int32
	var iC, iD, iE, iF, F, a0, H, dP, ap, iG, iH, iI, iJ, iK, iL, iM int32
	var a1, iN, aq, iO, ar, iP, dQ, as, at, iQ, dR, iR, iS, au, iT, dS int32
	var a2, dT, dU, iU, dV, dW, dX, dY, iV, dZ, iW, iX, d0, d1, d2, d3 int32
	var iY, iZ, i0, i1, i2, i3, W, i4, i5, i6, d4, i7, i8, k, I, i9 int32
	var d5, d6, ja, d7, d8, jb, av, jc, J, jd, a3, d9, ea, eb, ec, ed int32
	var a4, ee, ef, eg, a5, eh, je, a6, a7, ei, jf, jg, jh, a8, ej, ji int32
	var jj, ek, el, em, en, jk, jl, jm, jn, jo, jp, X, jq, jr, js int32
	var jt, eo, a9, aw, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA int64
	var eB, eC, eD, eE, eF, eG, eH, eI, ju, eJ, eK, eL, eM, eN, eO, eP int64
	var eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, ba, ax, bb int64
	var jv, e3, bc int64
	_, _ = hx, jc
	G = 0
	e4 = m.G1
	if e4 == 2 {
		goto t
	}
	Y = l0
	N = l1
	bd = G
	Z = G
	eo = 0
u:
	fd = m.G1
	if fd == 2 {
		goto v
	}
	ay = G
w:
	fk = m.G1
	if fk == 0 {
		goto x
	}
	ad = Y
	aC = N
	j = bd
	aD = Z
	bb = eo
y:
	fw = m.G1
	ct = 0
	if base.B2i32(fw == ct)|base.B2i32(ay == ct) != 0 {
		goto z
	}
A:
	ip = m.G1
	if ip == 0 {
		goto B
	}
	aV = ad
C:
	ir = m.G1
	if ir == 0 {
		goto D
	}
	aW = aV
	aX = aC
	aY = aD
E:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ay == 1) != 0 {
		goto F
	}
i:
	i8 = m.G1
	if i8 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(L)))
	fa = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	jt = *(*int64)(unsafe.Add(a, uint32(L)+12))
	fc = *(*int32)(unsafe.Add(a, uint32(L)+20))
	Y = e9
	N = fa
	bd = fb
	Z = fc
	eo = jt
	goto u
j:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = en
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(X)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = em
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 24
	m.StepsLeft = c
	return 0
v:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	ay = fj
	goto w
x:
	v = m.G0
	e = v + -64
	m.G0 = e
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = Y + N
	if N <= 0 {
		ab = N
		ac = Z
		ax = a9
		goto g
	}
	az = Z
	aw = a9
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l = v + -16
	n = v + -32
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	w = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(w) <= uint32(f) {
		o = 0
		goto d
	}
	x = 1
	be = f + x
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	bf = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	ep = base.I64_extend_i32_u(bf & 127)
	*(*int64)(unsafe.Add(a, uint32(n))) = ep
	if 0 <= bf {
		o = x
		goto d
	}
	if uint32(w) <= uint32(be) {
		goto I
	}
	bg = f + 2
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	bh = int32(*(*int8)(unsafe.Add(a, uint32(f)+1)))
	eq = base.I64_extend_i32_u(bh&127)<<7 | ep
	*(*int64)(unsafe.Add(a, uint32(n))) = eq
	if 0 <= bh {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bg) {
		goto J
	}
	bi = f + 3
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	bj = int32(*(*int8)(unsafe.Add(a, uint32(f)+2)))
	er = base.I64_extend_i32_u(bj&127)<<14 | eq
	*(*int64)(unsafe.Add(a, uint32(n))) = er
	if 0 <= bj {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bi) {
		goto K
	}
	bk = f + 4
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	bl = int32(*(*int8)(unsafe.Add(a, uint32(f)+3)))
	es = base.I64_extend_i32_u(bl&127)<<21 | er
	*(*int64)(unsafe.Add(a, uint32(n))) = es
	if 0 <= bl {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bk) {
		goto L
	}
	bm = f + 5
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	bn = int32(*(*int8)(unsafe.Add(a, uint32(f)+4)))
	et = base.I64_extend_i32_u(bn&127)<<28 | es
	*(*int64)(unsafe.Add(a, uint32(n))) = et
	if 0 <= bn {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bm) {
		goto M
	}
	bo = f + 6
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	bp = int32(*(*int8)(unsafe.Add(a, uint32(f)+5)))
	eu = base.I64_extend_i32_u(bp&127)<<35 | et
	*(*int64)(unsafe.Add(a, uint32(n))) = eu
	if 0 <= bp {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bo) {
		goto N
	}
	bq = f + 7
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	br = int32(*(*int8)(unsafe.Add(a, uint32(f)+6)))
	ev = base.I64_extend_i32_u(br&127)<<42 | eu
	*(*int64)(unsafe.Add(a, uint32(n))) = ev
	if 0 <= br {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bq) {
		goto O
	}
	bs = f + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	bt = int32(*(*int8)(unsafe.Add(a, uint32(f)+7)))
	ew = base.I64_extend_i32_u(bt&127)<<49 | ev
	*(*int64)(unsafe.Add(a, uint32(n))) = ew
	if 0 <= bt {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bs) {
		goto P
	}
	bu = f + 9
	*(*int32)(unsafe.Add(a, uint32(l))) = bu
	bv = int32(*(*int8)(unsafe.Add(a, uint32(f)+8)))
	ex = base.I64_extend_i32_u(bv&127)<<56 | ew
	*(*int64)(unsafe.Add(a, uint32(n))) = ex
	if 0 <= bv {
		o = x
		goto d
	}
	if uint32(w) <= uint32(bu) {
		o = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f + 10
	bw = int32(*(*int8)(unsafe.Add(a, uint32(f)+9)))
	*(*int64)(unsafe.Add(a, uint32(n))) = base.I64_extend_i32_u(bw)<<63 | ex
	o = base.B2i32(0 <= bw)
d:
	C = o
f:
	if C == 0 {
		ab = n
		ac = az
		ax = aw
		goto g
	}
	ey = *(*int64)(unsafe.Add(a, uint32(e)+32))
	bx = base.I32_wrap_i64(ey) & 7
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = bx
	by = base.I32_wrap_i64(int64(uint64(ey) >> 3))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = by
	if by == 1 {
		goto Q
	}
	switch bx {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	default:
	case 5:
		goto U
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+52))
	O = fv
h:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = O
	aa = O
V:
	P = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cr = base.B2i32(uint32(aa) <= uint32(P))
	if uint32(aa) <= uint32(P) {
		cs = aa
		aA = P
		aB = cr
		ba = aw
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = P
	ab = P
	ac = cr
	ax = aw
g:
	ad = v + -32
	aC = ab
	j = e
	aD = ac
	bb = ax
	goto y
W:
	ab = aA
	ac = aB
	ax = ba
	goto g
I:
	C = 0
	goto f
J:
	C = 0
	goto f
K:
	C = 0
	goto f
L:
	C = 0
	goto f
M:
	C = 0
	goto f
N:
	C = 0
	goto f
O:
	C = 0
	goto f
P:
	C = 0
	goto f
k:
	if uint32(cs) < uint32(aA) {
		az = aB
		aw = ba
		goto H
	}
	goto W
Q:
	ez = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ez
	p = v + -16
	s = v + -32
	*(*int64)(unsafe.Add(a, uint32(s))) = ez
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(y) <= uint32(g) {
		goto a
	}
	bz = g + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bz
	bA = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	eA = base.I64_extend_i32_u(bA & 127)
	*(*int64)(unsafe.Add(a, uint32(s))) = eA
	if 0 <= bA {
		goto a
	}
	if uint32(y) <= uint32(bz) {
		goto a
	}
	bB = g + 2
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	bC = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	eB = base.I64_extend_i32_u(bC&127)<<7 | eA
	*(*int64)(unsafe.Add(a, uint32(s))) = eB
	if 0 <= bC {
		goto a
	}
	if uint32(y) <= uint32(bB) {
		goto a
	}
	bD = g + 3
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	bE = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	eC = base.I64_extend_i32_u(bE&127)<<14 | eB
	*(*int64)(unsafe.Add(a, uint32(s))) = eC
	if 0 <= bE {
		goto a
	}
	if uint32(y) <= uint32(bD) {
		goto a
	}
	bF = g + 4
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	bG = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	eD = base.I64_extend_i32_u(bG&127)<<21 | eC
	*(*int64)(unsafe.Add(a, uint32(s))) = eD
	if 0 <= bG {
		goto a
	}
	if uint32(y) <= uint32(bF) {
		goto a
	}
	bH = g + 5
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	bI = int32(*(*int8)(unsafe.Add(a, uint32(g)+4)))
	eE = base.I64_extend_i32_u(bI&127)<<28 | eD
	*(*int64)(unsafe.Add(a, uint32(s))) = eE
	if 0 <= bI {
		goto a
	}
	if uint32(y) <= uint32(bH) {
		goto a
	}
	bJ = g + 6
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	bK = int32(*(*int8)(unsafe.Add(a, uint32(g)+5)))
	eF = base.I64_extend_i32_u(bK&127)<<35 | eE
	*(*int64)(unsafe.Add(a, uint32(s))) = eF
	if 0 <= bK {
		goto a
	}
	if uint32(y) <= uint32(bJ) {
		goto a
	}
	bL = g + 7
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	bM = int32(*(*int8)(unsafe.Add(a, uint32(g)+6)))
	eG = base.I64_extend_i32_u(bM&127)<<42 | eF
	*(*int64)(unsafe.Add(a, uint32(s))) = eG
	if 0 <= bM {
		goto a
	}
	if uint32(y) <= uint32(bL) {
		goto a
	}
	bN = g + 8
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	bO = int32(*(*int8)(unsafe.Add(a, uint32(g)+7)))
	eH = base.I64_extend_i32_u(bO&127)<<49 | eG
	*(*int64)(unsafe.Add(a, uint32(s))) = eH
	if 0 <= bO {
		goto a
	}
	if uint32(y) <= uint32(bN) {
		goto a
	}
	bP = g + 9
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+8)))
	eI = base.I64_extend_i32_u(bQ&127)<<56 | eH
	*(*int64)(unsafe.Add(a, uint32(s))) = eI
	if 0 <= bQ {
		goto a
	}
	if uint32(y) <= uint32(bP) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = g + 10
	fl = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_u(fl)<<63 | eI
a:
	ju = *(*int64)(unsafe.Add(a, uint32(e)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	fn = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cs = fn
	aA = fm
	aB = az
	ba = ju
	goto k
U:
	fu = *(*int32)(unsafe.Add(a, uint32(e)+48))
	O = fu + 4
	goto h
T:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eT
	r = v + -16
	u = v + -32
	*(*int64)(unsafe.Add(a, uint32(u))) = eT
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	A = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if uint32(A) <= uint32(i) {
		goto b
	}
	b9 = i + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = b9
	ca = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	eU = base.I64_extend_i32_u(ca & 127)
	*(*int64)(unsafe.Add(a, uint32(u))) = eU
	if 0 <= ca {
		goto b
	}
	if uint32(A) <= uint32(b9) {
		goto b
	}
	cb = i + 2
	*(*int32)(unsafe.Add(a, uint32(r))) = cb
	cc = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	eV = base.I64_extend_i32_u(cc&127)<<7 | eU
	*(*int64)(unsafe.Add(a, uint32(u))) = eV
	if 0 <= cc {
		goto b
	}
	if uint32(A) <= uint32(cb) {
		goto b
	}
	cd = i + 3
	*(*int32)(unsafe.Add(a, uint32(r))) = cd
	ce = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	eW = base.I64_extend_i32_u(ce&127)<<14 | eV
	*(*int64)(unsafe.Add(a, uint32(u))) = eW
	if 0 <= ce {
		goto b
	}
	if uint32(A) <= uint32(cd) {
		goto b
	}
	cf = i + 4
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	cg = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	eX = base.I64_extend_i32_u(cg&127)<<21 | eW
	*(*int64)(unsafe.Add(a, uint32(u))) = eX
	if 0 <= cg {
		goto b
	}
	if uint32(A) <= uint32(cf) {
		goto b
	}
	ch = i + 5
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	ci = int32(*(*int8)(unsafe.Add(a, uint32(i)+4)))
	eY = base.I64_extend_i32_u(ci&127)<<28 | eX
	*(*int64)(unsafe.Add(a, uint32(u))) = eY
	if 0 <= ci {
		goto b
	}
	if uint32(A) <= uint32(ch) {
		goto b
	}
	cj = i + 6
	*(*int32)(unsafe.Add(a, uint32(r))) = cj
	ck = int32(*(*int8)(unsafe.Add(a, uint32(i)+5)))
	eZ = base.I64_extend_i32_u(ck&127)<<35 | eY
	*(*int64)(unsafe.Add(a, uint32(u))) = eZ
	if 0 <= ck {
		goto b
	}
	if uint32(A) <= uint32(cj) {
		goto b
	}
	cl = i + 7
	*(*int32)(unsafe.Add(a, uint32(r))) = cl
	cm = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	e0 = base.I64_extend_i32_u(cm&127)<<42 | eZ
	*(*int64)(unsafe.Add(a, uint32(u))) = e0
	if 0 <= cm {
		goto b
	}
	if uint32(A) <= uint32(cl) {
		goto b
	}
	cn = i + 8
	*(*int32)(unsafe.Add(a, uint32(r))) = cn
	co = int32(*(*int8)(unsafe.Add(a, uint32(i)+7)))
	e1 = base.I64_extend_i32_u(co&127)<<49 | e0
	*(*int64)(unsafe.Add(a, uint32(u))) = e1
	if 0 <= co {
		goto b
	}
	if uint32(A) <= uint32(cn) {
		goto b
	}
	cp = i + 9
	*(*int32)(unsafe.Add(a, uint32(r))) = cp
	cq = int32(*(*int8)(unsafe.Add(a, uint32(i)+8)))
	e2 = base.I64_extend_i32_u(cq&127)<<56 | e1
	*(*int64)(unsafe.Add(a, uint32(u))) = e2
	if 0 <= cq {
		goto b
	}
	if uint32(A) <= uint32(cp) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = i + 10
	fr = int32(*(*int8)(unsafe.Add(a, uint32(i)+9)))
	*(*int64)(unsafe.Add(a, uint32(u))) = base.I64_extend_i32_u(fr)<<63 | e2
b:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ft = *(*int32)(unsafe.Add(a, uint32(e)+32))
	O = fs + ft
	goto h
S:
	fq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	O = fq + 8
	goto h
R:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = eJ
	q = v + -16
	t = v + -32
	*(*int64)(unsafe.Add(a, uint32(t))) = eJ
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if uint32(z) <= uint32(h) {
		goto c
	}
	bR = h + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = bR
	bS = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	eK = base.I64_extend_i32_u(bS & 127)
	*(*int64)(unsafe.Add(a, uint32(t))) = eK
	if 0 <= bS {
		goto c
	}
	if uint32(z) <= uint32(bR) {
		goto c
	}
	bT = h + 2
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	bU = int32(*(*int8)(unsafe.Add(a, uint32(h)+1)))
	eL = base.I64_extend_i32_u(bU&127)<<7 | eK
	*(*int64)(unsafe.Add(a, uint32(t))) = eL
	if 0 <= bU {
		goto c
	}
	if uint32(z) <= uint32(bT) {
		goto c
	}
	bV = h + 3
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = int32(*(*int8)(unsafe.Add(a, uint32(h)+2)))
	eM = base.I64_extend_i32_u(bW&127)<<14 | eL
	*(*int64)(unsafe.Add(a, uint32(t))) = eM
	if 0 <= bW {
		goto c
	}
	if uint32(z) <= uint32(bV) {
		goto c
	}
	bX = h + 4
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	bY = int32(*(*int8)(unsafe.Add(a, uint32(h)+3)))
	eN = base.I64_extend_i32_u(bY&127)<<21 | eM
	*(*int64)(unsafe.Add(a, uint32(t))) = eN
	if 0 <= bY {
		goto c
	}
	if uint32(z) <= uint32(bX) {
		goto c
	}
	bZ = h + 5
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(h)+4)))
	eO = base.I64_extend_i32_u(b0&127)<<28 | eN
	*(*int64)(unsafe.Add(a, uint32(t))) = eO
	if 0 <= b0 {
		goto c
	}
	if uint32(z) <= uint32(bZ) {
		goto c
	}
	b1 = h + 6
	*(*int32)(unsafe.Add(a, uint32(q))) = b1
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(h)+5)))
	eP = base.I64_extend_i32_u(b2&127)<<35 | eO
	*(*int64)(unsafe.Add(a, uint32(t))) = eP
	if 0 <= b2 {
		goto c
	}
	if uint32(z) <= uint32(b1) {
		goto c
	}
	b3 = h + 7
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	b4 = int32(*(*int8)(unsafe.Add(a, uint32(h)+6)))
	eQ = base.I64_extend_i32_u(b4&127)<<42 | eP
	*(*int64)(unsafe.Add(a, uint32(t))) = eQ
	if 0 <= b4 {
		goto c
	}
	if uint32(z) <= uint32(b3) {
		goto c
	}
	b5 = h + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(h)+7)))
	eR = base.I64_extend_i32_u(b6&127)<<49 | eQ
	*(*int64)(unsafe.Add(a, uint32(t))) = eR
	if 0 <= b6 {
		goto c
	}
	if uint32(z) <= uint32(b5) {
		goto c
	}
	b7 = h + 9
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(h)+8)))
	eS = base.I64_extend_i32_u(b8&127)<<56 | eR
	*(*int64)(unsafe.Add(a, uint32(t))) = eS
	if 0 <= b8 {
		goto c
	}
	if uint32(z) <= uint32(b7) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h + 10
	fo = int32(*(*int8)(unsafe.Add(a, uint32(h)+9)))
	*(*int64)(unsafe.Add(a, uint32(t))) = base.I64_extend_i32_u(fo)<<63 | eS
c:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+48))
	aa = fp
	goto V
z:
	fx = m.G1
	if fx == 2 {
		goto X
	}
	cv = G
	aE = ad
Y:
	fE = m.G1
	if fE == 2 {
		goto Z
	}
	cw = G
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	aH = cv
ac:
	fO = m.G1
	cy = 0
	if base.B2i32(fO == cy)|base.B2i32(cw == cy) != 0 {
		goto ad
	}
l:
	io = m.G1
	if io == 1 {
		ek = ad
		el = aC
		em = aD
		en = 0
		goto j
	}
	goto A
X:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(cu)))
	fD = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = fD
	aE = fC
	goto Y
ae:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = 0
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aE
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = aH
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 8
	goto l
Z:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cw = fK
	goto aa
ab:
	cx = -1
	if bb != 1 {
		aG = cx
		goto m
	}
	fM = *(*int32)(unsafe.Add(a, _consts[0]))
	if fM == 0 {
		aG = cx
		goto m
	}
	aF = 0
	*(*int32)(unsafe.Add(a, _consts[0])) = aF
	m.StepsLeft = c - 1
	fN = Fn9653(m, 6, aF, aF)
	a = m.M
	c = m.StepsLeft
	aG = fN
m:
	aH = aG
	goto ac
ad:
	fP = m.G1
	if fP == 2 {
		goto af
	}
	R = aH
	cz = G
	cA = 0
	D = aE
	cB = G
ag:
	fZ = m.G1
	if fZ == 2 {
		goto ah
	}
	aI = G
ai:
	f6 = m.G1
	if f6 == 0 {
		goto aj
	}
	E = R
	ag = cz
	ah = cA
	ai = cB
ak:
	gG = m.G1
	if gG == 0 {
		goto al
	}
	aj = ah
am:
	gH = m.G1
	if gH == 0 {
		goto an
	}
	ak = ag
	al = aj
ao:
	gI = m.G1
	ds = 0
	if base.B2i32(gI == ds)|base.B2i32(aI == ds) != 0 {
		goto ap
	}
	am = al
aq:
	gL = m.G1
	if gL == 0 {
		goto ar
	}
	dt = D
as:
	du = ak
	dv = am
	an = dt
at:
	gM = m.G1
	if gM == 0 {
		goto au
	}
	dw = du
	dx = dv
	dy = an
av:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(aI == 1) != 0 {
		goto aw
	}
ax:
	h3 = m.G1
	if h3 == 0 {
		goto ay
	}
n:
	id = m.G1
	if id == 1 {
		goto ae
	}
	goto l
af:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 20
	fT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	fV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fW = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = fX
	cz = fW
	cA = fY
	D = fU
	cB = fV
	goto ag
o:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = dM
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(U))) = dL
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = dK
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = dJ
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 20
	goto n
ah:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	aI = f5
	goto ai
aj:
	f7 = m.G0
	cC = 16
	K = f7 - cC
	m.G0 = K
	cD = K + cC
	if R < 0 {
		goto az
	}
	d = R
	b = K + 5
aA:
	cE = cD - b
	if cE <= 9 {
		goto aB
	}
aC:
	if uint32(d) <= 999999 {
		goto aD
	}
	if uint32(d) <= 99999999 {
		goto aE
	}
	aO = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto aF
	}
	S = 1
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gB)
	df = d - aO*100000000
	dg = 1000000
	dh = base.I32_div_u_s(df, dg)
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(dh<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gC)
	di = df - dh*dg
	dj = 10000
	dk = base.I32_div_u_s(di, dj)
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(dk<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gD)
	dl = di - dk*dj
	dm = 65535
	dn = 100
	do = base.I32_div_u_s(dl&dm, dn)
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(do<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(gE)
	gF = int32(*(*uint16)(unsafe.Add(a, uint32((dl-do*dn)&dm<<(uint(S)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+8)) = uint16(gF)
	B = b + 10
e:
	dp = B
aG:
	dq = dp - (K + 5)
	E = dq
	ag = b
	ah = base.B2i32(2147483639 <= uint32(dq))
	ai = K
	goto ak
az:
	f8 = 45
	*(*uint8)(unsafe.Add(a, uint32(K)+5)) = uint8(f8)
	d = 0 - R
	b = K + 6
	goto aA
aB:
	cF = 1
	cG = int32(uint32((32-base.I32_clz(d|cF))*1233) >> 12)
	f9 = *(*int32)(unsafe.Add(a, uint32(cG<<2)+uint32(_consts[2])))
	if cE < cG-base.B2i32(uint32(d) < uint32(f9))+cF {
		dp = cD
		goto aG
	}
	goto aC
aD:
	if uint32(d) <= 9999 {
		goto aH
	}
	aK = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto aI
	}
	aL = 1
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(aL)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gk)
	cN = d - aK*10000
	cO = 65535
	cP = 100
	cQ = base.I32_div_u_s(cN&cO, cP)
	gl = int32(*(*uint16)(unsafe.Add(a, uint32(cQ<<(uint(aL)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gl)
	gm = int32(*(*uint16)(unsafe.Add(a, uint32((cN-cQ*cP)&cO<<(uint(aL)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gm)
	B = b + 6
	goto e
aH:
	if uint32(d) <= 99 {
		goto aJ
	}
	cH = d & 65535
	aJ = base.I32_div_u_s(cH, int32(100))
	if uint32(d) <= 999 {
		goto aK
	}
	cI = 1
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(aJ<<(uint(cI)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gf)
	gg = int32(*(*uint16)(unsafe.Add(a, uint32((d-aJ*100)&65535<<(uint(cI)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gg)
	B = b + 4
	goto e
aJ:
	if !(uint32(d) <= 9) {
		gb = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gb)
		B = b + 2
		goto e
	}
	ga = d | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ga)
	B = b + 1
	goto e
aK:
	gc = aJ | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gc)
	gd = base.I32_rem_u_s(cH, int32(100))
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(gd<<1)+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ge)
	B = b + 3
	goto e
aI:
	gh = aK | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gh)
	cJ = base.I32_rem_u_s(d, int32(10000))
	cK = 100
	cL = base.I32_div_u_s(cJ, cK)
	cM = 1
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(cL<<(uint(cM)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(gi)
	gj = int32(*(*uint16)(unsafe.Add(a, uint32((cJ-cL*cK)&65535<<(uint(cM)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(gj)
	B = b + 5
	goto e
aE:
	aM = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		ae = 1
		gs = int32(*(*uint16)(unsafe.Add(a, uint32(aM<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gs)
		cY = d - aM*1000000
		cZ = 10000
		c0 = base.I32_div_u_s(cY, cZ)
		gt = int32(*(*uint16)(unsafe.Add(a, uint32(c0<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gt)
		c1 = cY - c0*cZ
		c2 = 65535
		c3 = 100
		c4 = base.I32_div_u_s(c1&c2, c3)
		gu = int32(*(*uint16)(unsafe.Add(a, uint32(c4<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gu)
		gv = int32(*(*uint16)(unsafe.Add(a, uint32((c1-c4*c3)&c2<<(uint(ae)%32))+uint32(_consts[1]))))
		*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(gv)
		B = b + 8
		goto e
	}
	gn = aM + 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gn)
	cR = base.I32_rem_u_s(d, int32(1000000))
	cS = 10000
	cT = base.I32_div_u_s(cR, cS)
	aN = 1
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(cT<<(uint(aN)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(gp)
	cU = cR - cT*cS
	cV = 65535
	cW = 100
	cX = base.I32_div_u_s(cU&cV, cW)
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(cX<<(uint(aN)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(gq)
	gr = int32(*(*uint16)(unsafe.Add(a, uint32((cU-cX*cW)&cV<<(uint(aN)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(gr)
	B = b + 7
	goto e
aF:
	gw = aO | 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(gw)
	c5 = base.I32_rem_u_s(d, int32(100000000))
	c6 = 1000000
	c7 = base.I32_div_u_s(c5, c6)
	af = 1
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(c7<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(gx)
	c8 = c5 - c7*c6
	c9 = 10000
	da = base.I32_div_u_s(c8, c9)
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(da<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+3)) = uint16(gy)
	db = c8 - da*c9
	dc = 65535
	dd = 100
	de = base.I32_div_u_s(db&dc, dd)
	gz = int32(*(*uint16)(unsafe.Add(a, uint32(de<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+5)) = uint16(gz)
	gA = int32(*(*uint16)(unsafe.Add(a, uint32((db-de*dd)&dc<<(uint(af)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+7)) = uint16(gA)
	B = b + 9
	goto e
al:
	if ah != 0 {
		dw = ag
		dx = ah
		dy = D
		goto av
	}
	aj = base.B2i32(10 < uint32(E))
	goto am
an:
	if aj != 0 {
		dr = E & 2147483640
		ak = dr
		al = dr + 8
		goto ao
	}
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(E)
	du = ag
	dv = aj
	an = D
	goto at
ap:
	m.StepsLeft = c - 1
	gJ = Fn9676(m, al)
	a = m.M
	c = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		dJ = ak
		dK = al
		dL = D
		dM = 0
		goto o
	}
	am = gJ
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ak - 2147483640
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	dt = am
	goto as
au:
	if E != 0 {
		goto aL
	}
aM:
	gN = 0
	*(*uint8)(unsafe.Add(a, uint32(E+an))) = uint8(gN)
	m.G0 = ai + 16
	goto n
aL:
	base.MemoryCopy(m, an, ai+5, E)
	goto aM
aw:
	T = 0
	gP = m.G1
	gQ = m.G1
	if gQ == 2 {
		goto aN
	}
	dz = 0
aO:
	if base.B2i32(gP == T)|base.B2i32(dz == 0) != 0 {
		goto aP
	}
aQ:
	hW = m.G1
	if hW == 0 {
		goto aR
	}
aS:
	dI = 1
	h2 = m.G1
	if h2 == dI {
		dJ = dw
		dK = dx
		dL = dy
		dM = dI
		goto o
	}
	goto ax
aT:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	goto aS
aN:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	dz = gW
	goto aO
aP:
	gX = m.G1
	if gX == 2 {
		goto aU
	}
	dA = T
aV:
	g4 = m.G1
	if g4 == 2 {
		goto aW
	}
	dB = T
aX:
	hb = m.G1
	if hb == 0 {
		goto aY
	}
	aQ = dA
aZ:
	hd = m.G1
	dC = 0
	if base.B2i32(hd == dC)|base.B2i32(dB == dC) != 0 {
		goto a0
	}
a1:
	hK = m.G1
	if hK == 0 {
		goto a2
	}
a3:
	hV = m.G1
	if hV == 1 {
		goto aT
	}
	goto aQ
aU:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	dA = g3
	goto aV
a4:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = 0
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + dH
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = aQ
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + dH
	goto a3
aW:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	dB = ha
	goto aX
aY:
	hc = m.G0
	aP = hc - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP))) = 16859346
	aQ = aP
	goto aZ
a0:
	he = m.G1
	if he == 2 {
		goto a5
	}
	dD = T
	ao = aQ
	aS = 16981159
a6:
	hm = m.G1
	if hm == 2 {
		goto a7
	}
	dE = T
a8:
	ht = m.G1
	if ht == 0 {
		goto a9
	}
	aT = dD
ba:
	hw = m.G1
	dG = 0
	if base.B2i32(hw == dG)|base.B2i32(dE == dG) != 0 {
		goto bb
	}
bc:
	hz = m.G1
	if hz == 0 {
		goto bd
	}
be:
	hJ = m.G1
	if hJ == 1 {
		goto a4
	}
	goto a1
a5:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(aR)))
	hk = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	dD = hl
	ao = hk
	aS = hj
	goto a6
bf:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = 0
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	goto be
a7:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	dE = hs
	goto a8
a9:
	hu = m.G0
	dF = hu - 16
	m.G0 = dF
	*(*int32)(unsafe.Add(a, uint32(dF)+12)) = ao
	hv = *(*int32)(unsafe.Add(a, _consts[3]))
	aT = hv
	goto ba
bb:
	m.StepsLeft = c - 1
	hx = Fn9671(m, aT, aS, ao)
	a = m.M
	c = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		goto bf
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = dO
	iq = int32(*(*int8)(unsafe.Add(a, uint32(j)+43)))
	aV = base.B2i32(iq < dO)
	goto C
D:
	if aV != 0 {
		it = *(*int32)(unsafe.Add(a, uint32(j)+32))
		iu = *(*int32)(unsafe.Add(a, uint32(j)+36))
		aW = j + 8
		aX = it
		aY = iu
		goto E
	}
	is = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = is
	jv = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = jv
	goto i
F:
	aZ = 0
	iw = m.G1
	if iw == 2 {
		goto bg
	}
	F = aW
	a0 = aX
	H = aY
	dP = aZ
	ap = aZ
bh:
	iG = m.G1
	if iG == 2 {
		goto bi
	}
	a1 = aZ
bj:
	iN = m.G1
	if iN != 0 {
		goto bk
	}
	aq = base.B2i32(2147483639 <= uint32(H))
bl:
	iO = m.G1
	if iO == 0 {
		goto bm
	}
	ar = aq
bn:
	iP = m.G1
	if iP == 0 {
		goto bo
	}
	as = ar
	at = ap
bp:
	iQ = m.G1
	dR = 0
	if base.B2i32(iQ == dR)|base.B2i32(a1 == dR) != 0 {
		goto bq
	}
	au = as
br:
	iT = m.G1
	if iT == 0 {
		goto bs
	}
	dS = F
bt:
	a2 = dS
	dT = au
	dU = at
bu:
	iU = m.G1
	if iU == 0 {
		goto bv
	}
	dW = a2
	dX = dT
	dY = dU
bw:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(a1 == 1) != 0 {
		goto bx
	}
by:
	iX = m.G1
	if iX == 0 {
		goto bz
	}
p:
	d4 = 1
	i7 = m.G1
	if i7 == d4 {
		ek = aW
		el = aX
		em = aY
		en = d4
		goto j
	}
	goto i
bg:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 20
	iA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	iC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	F = iB
	a0 = iF
	H = iC
	dP = iD
	ap = iE
	goto bh
q:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = d3
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d0
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = d1
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = d2
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 20
	goto p
bi:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	a1 = iM
	goto bj
bk:
	aq = dP
	goto bl
bm:
	if aq != 0 {
		dW = F
		dX = aq
		dY = ap
		goto bw
	}
	ar = base.B2i32(10 < uint32(H))
	goto bn
bo:
	if ar != 0 {
		dQ = H & 2147483640
		as = dQ + 8
		at = dQ
		goto bp
	}
	*(*uint8)(unsafe.Add(a, uint32(F)+11)) = uint8(H)
	a2 = F
	dT = ar
	dU = ap
	goto bu
bq:
	m.StepsLeft = c - 1
	iR = Fn9676(m, as)
	a = m.M
	c = m.StepsLeft
	iS = m.G1
	if iS == 1 {
		d0 = F
		d1 = as
		d2 = at
		d3 = 0
		goto q
	}
	au = iR
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = at - 2147483640
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	dS = au
	goto bt
bv:
	dV = H + 1
	if dV != 0 {
		goto bA
	}
bB:
	goto p
bA:
	base.MemoryCopy(m, a2, a0, dV)
	goto bB
bx:
	m.StepsLeft = c - 1
	Fn43(m)
	a = m.M
	c = m.StepsLeft
	dZ = 1
	iW = m.G1
	if iW == dZ {
		d0 = dW
		d1 = dX
		d2 = dY
		d3 = dZ
		goto q
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	k = j + 20
	I = j + 8
	i9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if d5 < 0 {
		goto bC
	}
	d6 = d5
bD:
	if d6 != 0 {
		goto bE
	}
bF:
	jg = int32(*(*int8)(unsafe.Add(a, uint32(j)+19)))
	if jg < 0 {
		goto bG
	}
bH:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if ej == 0 {
		goto bI
	}
	bc = base.I64_extend_i32_u(ej) | base.I64_extend_i32_u(a8)<<32
r:
	ji = int32(*(*int8)(unsafe.Add(a, uint32(j)+43)))
	if ji < 0 {
		goto bJ
	}
bK:
	m.G0 = j - -64
	m.StepsLeft = c
	return bc
bC:
	d6 = i9
	goto bD
bE:
	m.StepsLeft = c - 1
	Fn41(m, k, 10)
	a = m.M
	c = m.StepsLeft
	ja = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if d7 < 0 {
		goto bL
	}
	d8 = d7
bM:
	m.StepsLeft = c - 1
	Fn41(m, k, base.I64_extend_i32_u(d8))
	a = m.M
	c = m.StepsLeft
	jb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	av = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	jc = base.B2i32(av < 0)
	if av < 0 {
		goto bN
	}
	J = av
bO:
	jd = *(*int32)(unsafe.Add(a, uint32(I)))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a3 != 0 {
		goto bP
	}
	eg = 128
	if J <= eg {
		goto bQ
	}
	a5 = J
bR:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a5
	m.StepsLeft = c - 1
	eh = Fn9842(m, a5)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = eh
	je = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = eh
	a7 = je
s:
	if J != 0 {
		goto bS
	}
bT:
	jf = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = jf + J
	goto bF
bL:
	d8 = ja
	goto bM
bN:
	J = jb
	goto bO
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ea+J <= d9 {
		a6 = a3
		a7 = ea
		goto s
	}
	eb = a3
	ec = d9
bU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ed = ec << 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ed
	m.StepsLeft = c - 1
	a4 = Fn9845(m, eb, ed)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	ee = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ee < ef+J {
		eb = a4
		ec = ee
		goto bU
	}
	a6 = a4
	a7 = ef
	goto s
bQ:
	a5 = eg
	goto bR
bS:
	if av < 0 {
		goto bV
	}
	ei = I
bW:
	base.MemoryCopy(m, a6+a7, ei, J)
	goto bT
bV:
	ei = jd
	goto bW
bG:
	jh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	m.StepsLeft = c - 1
	Fn9843(m, jh)
	a = m.M
	c = m.StepsLeft
	goto bH
bI:
	e3 = 0
	if a8 == 0 {
		bc = e3
		goto r
	}
	m.StepsLeft = c - 1
	Fn9843(m, a8)
	a = m.M
	c = m.StepsLeft
	bc = e3
	goto r
bJ:
	jj = *(*int32)(unsafe.Add(a, uint32(j)+32))
	m.StepsLeft = c - 1
	Fn9843(m, jj)
	a = m.M
	c = m.StepsLeft
	goto bK
}
func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	eb = Fn1845(m, t, bv, P, bv)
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
	em = Fn1845(m, t, aR, P, 0)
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
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 1206
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1207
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
	Fn1719(m, h, 16968911, ai)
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
	eJ = Fn1838(m, a2, w)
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1207
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J & -134254609
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cI
	if J&524288 != 0 {
		goto bN
	}
	cJ = 1206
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
	Fn1719(m, an, 16968911, ao)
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
	e2 = Fn1838(m, a7, z)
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1207
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K & -134254609
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cW
	if K&524288 != 0 {
		goto bQ
	}
	cX = 1206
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
	Fn1719(m, at, 16968911, b)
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
	fl = Fn1838(m, bc, A)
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
	fx = Fn2286(m, d, f, aw, c8, c8)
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
	fF = Fn1839(m, d)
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
	Fn2285(m, d, w, O)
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
	Fn2285(m, d, z, bl)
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
	Fn2285(m, d, A, aA)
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
	Fn2465(m, d, dp, T, bm, U, aL, dp)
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
	fX = Fn1852(m, u, 170, V, dt, dt)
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
	Fn1658(m, t, w)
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
	Fn1658(m, t, z)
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
	Fn1658(m, t, A)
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
func Fn2798(m *base.Module, l0 int32) {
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
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	W = base.B2i32(dd == 0)
	goto o
p:
	if W != 0 {
		bF = W
		aW = O
		goto v
	}
	df = *(*int32)(unsafe.Add(a, _consts[5]))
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
	dk = 18698088
	bB = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = bB - aV
	dl = 18698124
	dm = *(*int32)(unsafe.Add(a, _consts[7]))
	bC = dm - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = bC
	bD = bC
	bE = bB
	goto u
w:
	do = *(*int32)(unsafe.Add(a, _consts[8]))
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
	dt = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = base.B2i32(dt == 0)
	goto E
F:
	if aa != 0 {
		bN = aa
		aY = P
		goto L
	}
	dv = *(*int32)(unsafe.Add(a, _consts[5]))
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
	dA = 18698088
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = bJ - aX
	dB = 18698124
	dC = *(*int32)(unsafe.Add(a, _consts[7]))
	bK = dC - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = bK
	bL = bK
	bM = bJ
	goto K
M:
	dE = *(*int32)(unsafe.Add(a, _consts[8]))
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
	hd = *(*int64)(unsafe.Add(a, uint32(n)+136))
	dO = *(*int32)(unsafe.Add(a, uint32(n)))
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
	Fn1716(m, t, n)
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
	dU = Fn1717(m, n)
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
	Fn1726(m, o, 7)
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
	eC = Fn1714(m, n)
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
	eI = Fn1714(m, aj)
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
	eL = *(*int32)(unsafe.Add(a, _consts[4]))
	ak = base.B2i32(eL == 0)
	goto ax
ay:
	if ak != 0 {
		cc = ak
		be = B
		goto aE
	}
	eN = *(*int32)(unsafe.Add(a, _consts[5]))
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
	eS = 18698088
	b8 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = b8 - bd
	eT = 18698124
	eU = *(*int32)(unsafe.Add(a, _consts[7]))
	b9 = eU - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = b9
	ca = b9
	cb = b8
	goto aD
aF:
	eW = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn2810(m, ao)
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
	e8 = *(*int32)(unsafe.Add(a, _consts[4]))
	aq = base.B2i32(e8 == 0)
	goto aT
aU:
	if aq != 0 {
		ch = aq
		bg = p
		goto a0
	}
	fa = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ff = 18698088
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fg - bf
	fh = 18698124
	fi = *(*int32)(unsafe.Add(a, _consts[7]))
	cf = fi - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cf
	cg = cf
	goto aZ
a1:
	fk = *(*int32)(unsafe.Add(a, _consts[8]))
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
	fo = *(*int32)(unsafe.Add(a, _consts[4]))
	av = base.B2i32(fo == 0)
	goto a7
a8:
	if av != 0 {
		cm = av
		bi = at
		goto be
	}
	fq = *(*int32)(unsafe.Add(a, _consts[5]))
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
	fv = 18698088
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = ci - bh
	fw = 18698124
	fx = *(*int32)(unsafe.Add(a, _consts[7]))
	cj = fx - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cj
	ck = cj
	cl = ci
	goto bd
bf:
	fz = *(*int32)(unsafe.Add(a, _consts[8]))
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
	fL = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = base.B2i32(fL == 0)
	goto cO
cP:
	if aD != 0 {
		cw = aD
		aF = K
		goto cV
	}
	fN = *(*int32)(unsafe.Add(a, _consts[5]))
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
	fS = 18698088
	fT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fT - bm
	fU = 18698124
	fV = *(*int32)(unsafe.Add(a, _consts[7]))
	cu = fV - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cu
	cv = cu
	goto cU
cW:
	fX = *(*int32)(unsafe.Add(a, _consts[8]))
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
	f4 = Fn1714(m, aG)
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
	f8 = *(*int32)(unsafe.Add(a, _consts[4]))
	aI = base.B2i32(f8 == 0)
	goto bw
bx:
	if aI != 0 {
		cD = aI
		goto bD
	}
	ga = *(*int32)(unsafe.Add(a, _consts[5]))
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
	gf = 18698088
	gg = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = gg - bo
	gh = 18698124
	gi = *(*int32)(unsafe.Add(a, _consts[7]))
	cB = gi - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cB
	cC = cB
	goto bC
bE:
	gk = *(*int32)(unsafe.Add(a, _consts[8]))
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
	gs = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = base.B2i32(gs == 0)
	goto bO
bP:
	if aN != 0 {
		cI = aN
		goto bV
	}
	gu = *(*int32)(unsafe.Add(a, _consts[5]))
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
	gz = 18698088
	gA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = gA - bp
	gB = 18698124
	gC = *(*int32)(unsafe.Add(a, _consts[7]))
	cG = gC - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cG
	cH = cG
	goto bU
bW:
	gE = *(*int32)(unsafe.Add(a, _consts[8]))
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
	gJ = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = base.B2i32(gJ == 0)
	N = aQ
	goto b2
b3:
	if aR != 0 {
		cM = aR
		goto b9
	}
	gL = *(*int32)(unsafe.Add(a, _consts[5]))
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
	gQ = 18698088
	gR = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = gR - bq
	gS = 18698124
	gT = *(*int32)(unsafe.Add(a, _consts[7]))
	cK = gT - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cK
	cL = cK
	goto b8
ca:
	gV = *(*int32)(unsafe.Add(a, _consts[8]))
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
	g1 = Fn1859(m, bv)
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
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, dq, dr, ds, dt, du, C, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, f, e, g, b5, b6, b7, b8, E, F, A, b9, dG, dH, dI int32
	var dJ, dK, dL, dM, h, dN, dO, bt, bu, ca, cb, K, G, b, aF, w int32
	var dP, dQ, d, dR, dS, cc, ai, bv, dT, cd, dU, dV, bw, dW, ce, cf int32
	var dX, dY, cg, ch, bx, dZ, aj, aG, aH, aI, d0, d1, ci, d2, by, d3 int32
	var cj, ck, cl, aJ, d4, d5, d6, cm, d7, ak, aK, aL, d8, d9, ea, bz int32
	var eb, cn, bA, al, bB, ec, co, ed, aM, bC, ee, cp, aN, am, aO, ef int32
	var eg, eh, bD, ei, cq, cr, T, cs, ct, U, cu, ej, Z, cv, ek, cw int32
	var aP, el, em, bE, cx, cy, aQ, aR, an, aS, en, eo, ep, bF, eq, cz int32
	var cA, cB, ao, aa, V, W, R, er, es, aT, et, bG, eu, bH, cC, cD int32
	var ap, cE, cF, bI, bJ, ev, aU, ew, ex, cG, cH, ab, aV, aW, aq, cI int32
	var ey, ez, ac, eA, ar, aX, ad, eB, eC, eD, aY, eE, cJ, cK, bK, as int32
	var bL, bM, eF, aZ, cL, cM, cN, at, au, av, x, H, eG, eH, a0, a1 int32
	var X, eI, eJ, eK, ae, eL, eM, eN, a2, eO, eP, a3, eQ, eR, eS, bN int32
	var eT, eU, cO, eV, eW, cP, cQ, cR, cS, a4, eX, eY, aw, eZ, e0, e1 int32
	var cT, bO, a5, a6, a7, e2, e3, cU, ax, e4, e5, e6, bP, e7, cV, bQ int32
	var a8, a9, ba, e8, e9, cW, ay, fa, fb, fc, bR, fd, cX, cY, bS, bT int32
	var bU, fe, ff, bb, bc, fg, fh, fi, cZ, S, v, L, I, z, fj, N int32
	var fk, c0, fl, c1, fm, bd, be, fn, c2, fo, fp, O, fq, c3, fr, c4 int32
	var fs, bf, P, ft, fu, bg, fv, fw, fx, bV, fy, fz, fA, fB, fC, c5 int32
	var c6, c7, fD, fE, Q, fF, fG, fH, c8, bW, fI, c9, fJ, fK, bh, fL int32
	var fM, fN, bi, fO, fP, fQ, fR, bX, fS, fT, da, db, az, aA, af, aB int32
	var aC, aD, fU, bj, fV, dc, dd, de, df, bk, ag, bl, ah, y, bm, bn int32
	var bo, bp, fW, fX, aE, Y, fY, dg, fZ, f0, f1, f2, f3, bq, f4, bY int32
	var f5, f6, f7, f8, bZ, f9, ga, gb, gc, gd, dh, ge, gf, B, b0, gg int32
	var gh, gi, gj, gk, gl, gm, di, gn, gp, br, dj, gq, gr, dk, bs, gs int32
	var dl, gt, b1, b2, dm, gu, dn, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var do, gE, gF, gG, gH, b3, b4, gI, i, j, k, l, n, o, p, q int32
	var r, s, t, u, gJ, gK, gL, gM, gN, gO, D, gP, gQ, gR int32
	var gS, gT, gU, gV, gW, dp int64
	_, _, _, _ = eU, eV, fz, fB
	J = 0
	dq = m.G1
	if dq == 2 {
		goto k
	}
	f = l0
	e = l1
	g = l2
	b5 = J
	b6 = J
	b7 = J
	b8 = J
	E = J
	F = J
	A = J
	b9 = J
l:
	dG = m.G1
	if dG == 2 {
		goto m
	}
	h = J
n:
	dN = m.G1
	if dN == 0 {
		goto o
	}
	K = b5
	G = b6
	b = b7
	aF = b8
	w = b9
p:
	dP = m.G1
	if dP == 0 {
		goto q
	}
	d = aF
r:
	dR = m.G1
	if dR == 0 {
		goto s
	}
	ai = K
	bv = G
t:
	dT = m.G1
	cd = 0
	if base.B2i32(dT == cd)|base.B2i32(h == cd) != 0 {
		goto u
	}
	bw = bv
v:
	dW = m.G1
	if dW == 0 {
		S = ai
		v = bw
		L = E
		I = F
		z = A
		goto b
	}
	ce = ai
	cf = bw
w:
	dX = m.G1
	if dX == 0 {
		goto x
	}
	aj = ce
	aG = cf
	aH = E
	aI = F
y:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	by = aG
A:
	d3 = m.G1
	if d3 == 0 {
		S = aj
		v = by
		L = aH
		I = aI
		z = A
		goto b
	}
	cj = aj
	ck = by
	cl = aH
	aJ = aI
B:
	d4 = m.G1
	if d4 == 0 {
		goto C
	}
	ak = cj
	aK = ck
	aL = cl
D:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	bz = aK
F:
	eb = m.G1
	if eb == 0 {
		S = ak
		v = bz
		L = aL
		I = aJ
		z = A
		goto b
	}
	cn = ak
	bA = bz
	al = aL
	bB = aJ
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
	aM = cn
	bC = A
I:
	ee = m.G1
	if ee == 0 {
		goto J
	}
	aN = aM
	am = bA
	aO = bC
K:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	bD = bB
M:
	ei = m.G1
	if ei == 0 {
		goto N
	}
	cr = aN
O:
	T = cr
	cs = am
	ct = al
	U = bD
	cu = aO
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ej = m.G1
	if ej == 0 {
		goto Q
	}
	aQ = T
	aR = cs
	an = ct
	aS = cu
R:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
	bF = U
T:
	eq = m.G1
	if eq == 0 {
		goto U
	}
	cB = aR
V:
	ao = aQ
	aa = cB
	V = an
	W = bF
	R = aS
c:
	er = m.G1
	if er == 0 {
		goto W
	}
	aT = ao
X:
	et = m.G1
	if et == 0 {
		goto Y
	}
	cC = aT
	cD = aa
Z:
	ap = cC
	cE = cD
	cF = V
	bI = W
	bJ = R
aa:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ev = m.G1
	if ev == 0 {
		goto ab
	}
	cG = cE
	cH = cF
ac:
	ab = ap
	aV = cG
	aW = cH
	aq = bI
	cI = bJ
ad:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = m.G1
	if ey == 0 {
		goto ae
	}
	ac = cI
af:
	eA = m.G1
	if eA == 0 {
		goto ag
	}
	ar = ab
	aX = aV
	ad = aW
ah:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	aY = aq
aj:
	eE = m.G1
	if eE == 0 {
		goto ak
	}
	bK = ar
	as = aX
	bL = ad
	bM = aY
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
	cM = bK
	cN = ac
an:
	at = cM
	au = as
	av = bL
	x = bM
	H = cN
d:
	eG = m.G1
	if eG == 0 {
		goto ao
	}
	a0 = at
	a1 = au
	X = av
ap:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(h == 6) != 0 {
		goto aq
	}
	ae = a1
ar:
	eL = m.G1
	if eL == 0 {
		goto as
	}
	a2 = a0
at:
	eO = m.G1
	if eO == 0 {
		goto au
	}
	a3 = a2
av:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(h == 7) != 0 {
		goto aw
	}
	bN = a3
ax:
	eT = m.G1
	if eT == 0 {
		goto ay
	}
	cQ = bN
	cR = X
az:
	cS = cQ
	a4 = cR
aA:
	eX = m.G1
	if eX == 0 {
		goto aB
	}
	aw = cS
aC:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(h == 8) != 0 {
		goto aD
	}
aE:
	e1 = m.G1
	if e1 == 0 {
		S = aw
		v = ae
		L = a4
		I = x
		z = H
		goto b
	}
	cT = aw
	bO = ae
	a5 = a4
	a6 = x
	a7 = H
aF:
	e2 = m.G1
	if e2 == 0 {
		goto aG
	}
	ax = cT
aH:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 9) != 0 {
		goto aI
	}
	bP = bO
aJ:
	e7 = m.G1
	if e7 == 0 {
		S = ax
		v = bP
		L = a5
		I = a6
		z = a7
		goto b
	}
	cV = ax
	bQ = bP
	a8 = a5
	a9 = a6
	ba = a7
aK:
	e8 = m.G1
	if e8 == 0 {
		goto aL
	}
	ay = cV
aM:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 10) != 0 {
		goto aN
	}
	bR = bQ
aO:
	fd = m.G1
	if fd == 0 {
		S = ay
		v = bR
		L = a8
		I = a9
		z = ba
		goto b
	}
	cX = ay
	cY = bR
	bS = a8
	bT = a9
	bU = ba
aP:
	fe = m.G1
	if fe == 0 {
		goto aQ
	}
	bb = cX
	bc = cY
aR:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
	cZ = bc
aT:
	S = bb
	v = cZ
	L = bS
	I = bT
	z = bU
b:
	fj = m.G1
	if fj != 0 {
		goto aU
	}
	N = w + 32
aV:
	fk = m.G1
	if fk == 0 {
		goto aW
	}
	bd = S
	be = L
aX:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
	O = bd
aZ:
	fq = m.G1
	if fq == 0 {
		goto a0
	}
	bf = be
	P = I
a1:
	ft = m.G1
	if ft == 0 {
		goto a2
	}
	bg = bf
a3:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 13) != 0 {
		goto a4
	}
	bV = bg
a5:
	fy = m.G1
	if fy == 0 {
		goto a6
	}
	c6 = bV
a7:
	c7 = c6
a8:
	fD = m.G1
	if fD == 0 {
		goto a9
	}
	Q = c7
ba:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 14) != 0 {
		goto bb
	}
bc:
	fH = m.G1
	if fH == 0 {
		goto bd
	}
	bh = e
be:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 15) != 0 {
		goto bf
	}
	bi = bh
bg:
	fO = m.G1
	if fO == 0 {
		goto bh
	}
bi:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 16) != 0 {
		goto bj
	}
	bX = d
bk:
	fS = m.G1
	if fS == 0 {
		goto bl
	}
	db = f
bm:
	az = db
	aA = bi
	af = O
	aB = bX
	aC = Q
	aD = P
e:
	fU = m.G1
	if fU == 0 {
		goto bn
	}
	dc = az
	dd = aB
bo:
	de = dc
	df = aA
	bk = g
	ag = af
	bl = v
	ah = b
	y = dd
	bm = aC
	bn = aD
	bo = z
	bp = N
bp:
	fW = m.G1
	if fW == 0 {
		goto bq
	}
	aE = de
	Y = df
br:
	fY = m.G1
	if aE != 0 {
		goto bs
	}
	dg = 1
bt:
	if dg != 0 {
		goto bu
	}
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 18) != 0 {
		goto bw
	}
	bq = aE
bx:
	f4 = m.G1
	if f4 == 0 {
		goto by
	}
bz:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 19) != 0 {
		goto bA
	}
bB:
	b3 = ag
	b4 = ah
h:
	gI = m.G1
	if gI == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 44
	du = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(C)))
	dw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	dD = *(*int32)(unsafe.Add(a, uint32(C)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+40))
	dF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	f = dv
	e = dF
	g = dw
	b5 = dx
	b6 = dA
	b7 = dy
	b8 = dz
	E = dB
	F = dC
	A = dD
	b9 = dE
	goto l
a:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = u
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = t
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 44
	m.StepsLeft = c
	return 0
m:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	h = dM
	goto n
o:
	dO = m.G0
	bt = dO - 192
	m.G0 = bt
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+188)) = bu
	ca = e<<2 + f
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	K = bu
	G = base.B2i32(cb == bu)
	b = bt
	aF = cb
	w = ca
	goto p
q:
	if G != 0 {
		dQ = *(*int32)(unsafe.Add(a, uint32(f)))
		d = dQ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	de = f
	df = e
	bk = g
	ag = K
	bl = G
	ah = b
	y = aF
	bm = E
	bn = F
	bo = A
	bp = w
	goto bp
s:
	switch e {
	case 0, 1:
		ce = K
		cf = G
		goto w
	case 2, 3:
		cj = K
		ck = G
		cl = E
		aJ = F
		goto B
	case 4, 5:
		cn = K
		bA = G
		al = E
		bB = F
		goto G
	default:
		cX = K
		cY = G
		bS = E
		bT = F
		bU = A
		goto aP
	case 7:
		cT = K
		bO = G
		a5 = E
		a6 = F
		a7 = A
		goto aF
	case 9:
		cV = K
		bQ = G
		a8 = E
		a9 = F
		ba = A
		goto aK
	case 11:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dS
	ai = b + 32
	bv = cc
	goto t
u:
	m.StepsLeft = c - 1
	dU = Fn1683(m, 16917374, ai)
	a = m.M
	c = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = f
		j = e
		k = g
		l = ai
		n = bv
		o = b
		p = d
		q = E
		r = F
		s = A
		t = w
		u = 0
		goto a
	}
	bw = dU
	goto v
x:
	dY = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ch = b - -64
	bx = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(ch))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[9])))
	aj = dZ
	aG = b + 48
	aH = cg
	aI = ch
	goto y
z:
	m.StepsLeft = c - 1
	d1 = Fn1683(m, aj, aG)
	a = m.M
	c = m.StepsLeft
	ci = 1
	d2 = m.G1
	if d2 == ci {
		i = f
		j = e
		k = g
		l = aj
		n = aG
		o = b
		p = d
		q = aH
		r = aI
		s = A
		t = w
		u = ci
		goto a
	}
	by = d1
	goto A
C:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[9])))
	ak = d7
	aK = b + 80
	aL = cm
	goto D
E:
	m.StepsLeft = c - 1
	d9 = Fn1683(m, ak, aK)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		i = f
		j = e
		k = g
		l = ak
		n = aK
		o = b
		p = d
		q = aL
		r = aJ
		s = A
		t = w
		u = 2
		goto a
	}
	bz = d9
	goto F
H:
	co = 0
	ed = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aM = base.B2i32(co <= ed)
	bC = co
	goto I
J:
	if aM != 0 {
		cp = 1
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = 17012733
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
		aN = b + 188
		am = b + 144
		aO = cp
		goto K
	}
	ao = aM
	aa = bA
	V = al
	W = 0
	R = bC
	goto c
L:
	m.StepsLeft = c - 1
	eg = Fn2802(m, aN, 16904092, am)
	a = m.M
	c = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		i = f
		j = e
		k = g
		l = aN
		n = am
		o = b
		p = d
		q = al
		r = bB
		s = aO
		t = w
		u = 3
		goto a
	}
	bD = eg
	goto M
N:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cq != 0 {
		ao = cq
		aa = am
		V = al
		W = bD
		R = aO
		goto c
	}
	cr = 1
	goto O
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cv = base.B2i32(T <= Z)
	ek = base.B2i32(Z < T)
	if Z < T {
		ao = T
		aa = Z
		V = ek
		W = U
		R = cv
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = T - 1
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cw == 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(d)+24))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(el+aP))))
	if em != 0 {
		goto i
	}
	bE = aP + 1
	if bE < Z {
		aP = bE
		goto bD
	}
	ao = bE
	aa = Z
	V = cw
	W = U
	R = 0
	goto c
i:
	cx = aP + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	if U != 0 {
		goto bE
	}
	cy = 17012733
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cy
	aQ = cx
	aR = b + 188
	an = b + 128
	aS = cv
	goto R
bE:
	cy = 16957573
	goto bF
S:
	m.StepsLeft = c - 1
	eo = Fn2802(m, aR, 16904092, an)
	a = m.M
	c = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = f
		j = e
		k = g
		l = aQ
		n = aR
		o = b
		p = d
		q = an
		r = U
		s = aS
		t = w
		u = 4
		goto a
	}
	bF = eo
	goto T
U:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cA = base.B2i32(cz == 0)
	if cz == 0 {
		T = aQ
		cs = cA
		ct = an
		U = bF
		cu = aS
		goto P
	}
	cB = cA
	goto V
W:
	es = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aT = base.B2i32(es == 0)
	goto X
Y:
	if aT != 0 {
		at = aT
		au = aa
		av = V
		x = W
		H = R
		goto d
	}
	bG = 0
	eu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bH = R | base.B2i32(eu != bG)
	if bH != 0 {
		at = bG
		au = bH
		av = V
		x = W
		H = R
		goto d
	}
	cC = bG
	cD = bH
	goto Z
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ew = base.B2i32(aU <= ap)
	if aU <= ap {
		at = ap
		au = aU
		av = ew
		x = bI
		H = bJ
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cG = aU
	cH = ex
	goto ac
ae:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(ab+aW))))
	ac = ez
	goto af
ag:
	if ac != 0 {
		bK = ab
		as = aV
		bL = aW
		bM = aq
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab + aV + 2
	ar = ab + 1
	aX = b + 188
	ad = b + 112
	goto ah
ai:
	m.StepsLeft = c - 1
	eC = Fn2802(m, aX, 16904100, ad)
	a = m.M
	c = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = f
		j = e
		k = g
		l = ar
		n = aX
		o = b
		p = d
		q = ad
		r = aq
		s = ac
		t = w
		u = 5
		goto a
	}
	aY = eC
	goto aj
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cK = base.B2i32(cJ == 0)
	if cJ == 0 {
		ap = ar
		cE = cK
		cF = ad
		bI = aY
		bJ = ac
		goto aa
	}
	at = ar
	au = cK
	av = ad
	x = aY
	H = ac
	goto d
am:
	aZ = bK + 1
	cL = base.B2i32(aZ < as)
	if aZ < as {
		ab = aZ
		aV = as
		aW = bL
		aq = bM
		cI = cL
		goto ad
	}
	cM = aZ
	cN = cL
	goto an
ao:
	gS = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gS
	eH = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[9])))
	a0 = b + 188
	a1 = eH
	X = b + 96
	goto ap
aq:
	m.StepsLeft = c - 1
	eJ = Fn2802(m, a0, a1, X)
	a = m.M
	c = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = f
		j = e
		k = g
		l = a0
		n = a1
		o = b
		p = d
		q = X
		r = x
		s = H
		t = w
		u = 6
		goto a
	}
	ae = eJ
	goto ar
as:
	eM = base.B2i32(x == 0)
	if x == 0 {
		S = eM
		v = ae
		L = X
		I = x
		z = H
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, _consts[4]))
	a2 = base.B2i32(eN == 0)
	goto at
au:
	if a2 != 0 {
		cS = a2
		a4 = X
		goto aA
	}
	eP = *(*int32)(unsafe.Add(a, _consts[5]))
	a3 = eP
	goto av
aw:
	m.StepsLeft = c - 1
	eR = m.T0[a3].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		i = f
		j = e
		k = g
		l = a3
		n = ae
		o = b
		p = d
		q = X
		r = x
		s = H
		t = w
		u = 7
		goto a
	}
	bN = eR
	goto ax
ay:
	eU = 18698088
	cO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = cO - bN
	eV = 18698124
	eW = *(*int32)(unsafe.Add(a, _consts[7]))
	cP = eW - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = cP
	cQ = cP
	cR = cO
	goto az
aB:
	eY = *(*int32)(unsafe.Add(a, _consts[8]))
	aw = eY
	goto aC
aD:
	m.StepsLeft = c - 1
	m.T0[aw].(func(*base.Module, int32))(m, x)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		i = f
		j = e
		k = g
		l = aw
		n = ae
		o = b
		p = d
		q = a4
		r = x
		s = H
		t = w
		u = 8
		goto a
	}
	goto aE
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = gT
	if e3 != 0 {
		goto bG
	}
	cU = 17012733
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cU
	ax = b + 160
	goto aH
bG:
	cU = 16939691
	goto bH
aI:
	m.StepsLeft = c - 1
	e5 = Fn1683(m, 16961191, ax)
	a = m.M
	c = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		i = f
		j = e
		k = g
		l = ax
		n = bO
		o = b
		p = d
		q = a5
		r = a6
		s = a7
		t = w
		u = 9
		goto a
	}
	bP = e5
	goto aJ
aL:
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	gU = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = gU
	if e9 != 0 {
		goto bI
	}
	cW = 17012733
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cW
	ay = b + 176
	goto aM
bI:
	cW = 16844462
	goto bJ
aN:
	m.StepsLeft = c - 1
	fb = Fn1683(m, 16939517, ay)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		i = f
		j = e
		k = g
		l = ay
		n = bQ
		o = b
		p = d
		q = a8
		r = a9
		s = ba
		t = w
		u = 10
		goto a
	}
	bR = fb
	goto aO
aQ:
	gV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gV
	ff = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[9])))
	bb = ff
	bc = b + 16
	goto aR
aS:
	m.StepsLeft = c - 1
	fh = Fn1683(m, bb, bc)
	a = m.M
	c = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		i = f
		j = e
		k = g
		l = bb
		n = bc
		o = b
		p = d
		q = bS
		r = bT
		s = bU
		t = w
		u = 11
		goto a
	}
	cZ = fh
	goto aT
aU:
	N = w
	goto aV
aW:
	if v == 0 {
		goto bK
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	fl = *(*int32)(unsafe.Add(a, uint32(c0)+108))
	*(*int32)(unsafe.Add(a, uint32(c0)+108)) = fl + 1
	if 3 < uint32(e) {
		goto bL
	}
	c1 = 161
bM:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = fm
	be = c1
	goto aX
bK:
	az = f
	aA = e
	af = 7
	aB = d
	aC = L
	aD = I
	goto e
bL:
	c1 = 165
	goto bM
aY:
	c2 = 0
	m.StepsLeft = c - 1
	fo = Fn1707(m, bd, v, -1, be, c2, N, c2)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		i = f
		j = e
		k = g
		l = bd
		n = v
		o = b
		p = d
		q = be
		r = I
		s = z
		t = N
		u = 12
		goto a
	}
	O = fo
	goto aZ
a0:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	fr = *(*int32)(unsafe.Add(a, uint32(c3)+108))
	c4 = fr - 1
	*(*int32)(unsafe.Add(a, uint32(c3)+108)) = c4
	fs = *(*int32)(unsafe.Add(a, _consts[4]))
	bf = base.B2i32(fs == 0)
	P = c4
	goto a1
a2:
	if bf != 0 {
		c7 = bf
		goto a8
	}
	fu = *(*int32)(unsafe.Add(a, _consts[5]))
	bg = fu
	goto a3
a4:
	m.StepsLeft = c - 1
	fw = m.T0[bg].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	c = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = f
		j = e
		k = g
		l = O
		n = v
		o = b
		p = d
		q = bg
		r = P
		s = z
		t = N
		u = 13
		goto a
	}
	bV = fw
	goto a5
a6:
	fz = 18698088
	fA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = fA - bV
	fB = 18698124
	fC = *(*int32)(unsafe.Add(a, _consts[7]))
	c5 = fC - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = c5
	c6 = c5
	goto a7
a9:
	fE = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = fE
	goto ba
bb:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32))(m, v)
	a = m.M
	c = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = f
		j = e
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 14
		goto a
	}
	goto bc
bd:
	if uint32(e) < 4 {
		bW = e
		goto f
	}
	if O != 1 {
		bW = e
		goto f
	}
	c8 = base.B2i32(11 <= uint32(e))
	if 11 <= uint32(e) {
		bW = c8
		goto f
	}
	az = f
	aA = c8
	af = 267
	aB = d
	aC = Q
	aD = P
	goto e
f:
	if O == 0 {
		goto bN
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	c9 = *(*int32)(unsafe.Add(a, uint32(fI)+164))
	fJ = base.B2i32(c9 == 0)
	if c9 == 0 {
		az = f
		aA = fJ
		af = O
		aB = d
		aC = Q
		aD = P
		goto e
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = fK
	goto be
bN:
	az = f
	aA = bW
	af = 0
	aB = d
	aC = Q
	aD = P
	goto e
bf:
	m.StepsLeft = c - 1
	fM = Fn1729(m, bh)
	a = m.M
	c = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = f
		j = bh
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 15
		goto a
	}
	bi = fM
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	goto bi
bj:
	m.StepsLeft = c - 1
	fQ = Fn1683(m, 16819530, b)
	a = m.M
	c = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		i = f
		j = bi
		k = g
		l = O
		n = v
		o = b
		p = d
		q = Q
		r = P
		s = z
		t = N
		u = 16
		goto a
	}
	bX = fQ
	goto bk
bl:
	fT = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(fT)+164))
	*(*int32)(unsafe.Add(a, uint32(da))) = bX
	db = da
	goto bm
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	fV = base.B2i32(bj == 0)
	if bj == 0 {
		b3 = af
		b4 = b
		goto h
	}
	dc = fV
	dd = bj
	goto bo
bq:
	fX = *(*int32)(unsafe.Add(a, uint32(y)))
	gW = *(*int64)(unsafe.Add(a, uint32(y)+136))
	aE = base.B2i32(gW <= 0)
	Y = fX
	goto br
bs:
	dg = fY
	goto bt
bu:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 17) != 0 {
		goto bO
	}
bP:
	goto bv
bO:
	m.StepsLeft = c - 1
	Fn1716(m, Y, y)
	a = m.M
	c = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = aE
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 17
		goto a
	}
	goto bP
bw:
	m.StepsLeft = c - 1
	f2 = Fn1717(m, y)
	a = m.M
	c = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = aE
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 18
		goto a
	}
	bq = f2
	goto bx
by:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = bY
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+151)) = uint8(f5)
	dp = 0
	*(*int64)(unsafe.Add(a, uint32(y)+40)) = dp
	f6 = 65282
	*(*uint16)(unsafe.Add(a, uint32(y)+148)) = uint16(f6)
	*(*int64)(unsafe.Add(a, uint32(y)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(y)+64)) = dp
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = bY
	if bq == bY {
		goto bQ
	}
bR:
	goto bz
bQ:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if f7 == 0 {
		b3 = ag
		b4 = ah
		goto h
	}
	goto bR
bA:
	bZ = 0
	f9 = m.G1
	if f9 == 2 {
		goto bS
	}
	B = Y
	b0 = bq
bT:
	gg = m.G1
	if gg == 2 {
		goto bU
	}
	di = bZ
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	br = bZ
	dj = bZ
bX:
	gq = m.G1
	if gq == 0 {
		goto bY
	}
	dm = b0
bZ:
	gu = m.G1
	dn = 0
	if base.B2i32(gu == dn)|base.B2i32(di == dn) != 0 {
		goto b0
	}
b1:
	gw = m.G1
	if gw == 0 {
		goto g
	}
b2:
	gx = m.G1
	if gx == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gH = m.G1
	if gH == 1 {
		i = bq
		j = Y
		k = bk
		l = ag
		n = bl
		o = ah
		p = y
		q = bm
		r = bn
		s = bo
		t = bp
		u = 19
		goto a
	}
	goto bB
bS:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(dh)))
	gf = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	B = ge
	b0 = gf
	goto bT
b3:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(do))) = B
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = dm
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	goto g
bU:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	di = gm
	goto bV
bW:
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	br = gp
	dj = base.B2i32(b0 == 3082)
	goto bX
bY:
	if dj|br&255 == 0 {
		goto b2
	}
	gr = base.B2i32(br&255 == 0)
	if br&255 == 0 {
		b2 = gr
		goto j
	}
	dk = *(*int32)(unsafe.Add(a, uint32(B)+220))
	if dk != 0 {
		b2 = dk
		goto j
	}
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(B)+320)) = bs
	*(*uint8)(unsafe.Add(a, uint32(B)+83)) = uint8(bs)
	gs = *(*int32)(unsafe.Add(a, uint32(B)+328))
	dl = gs - 1
	*(*int32)(unsafe.Add(a, uint32(B)+328)) = dl
	if dl == bs {
		goto b4
	}
	b1 = bs
b5:
	*(*uint16)(unsafe.Add(a, uint32(B)+332)) = uint16(b1)
	b2 = b1
j:
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = 7
	dm = b2
	goto bZ
b4:
	gt = int32(*(*uint16)(unsafe.Add(a, uint32(B)+334)))
	b1 = gt
	goto b5
b0:
	m.StepsLeft = c - 1
	Fn1726(m, B, 7)
	a = m.M
	c = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto b3
	}
	goto b1
bC:
	m.G0 = b4 + 192
	m.StepsLeft = c
	return b3
}
func Fn2914(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2895(m, v, c)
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
	Fn2842(m, bl, 16981107, g)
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
	hN = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = base.B2i32(hN == 0)
	goto X
Y:
	if bm != 0 {
		fv = bm
		cw = ap
		goto ae
	}
	hP = *(*int32)(unsafe.Add(a, _consts[5]))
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
	hU = 18698088
	hV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = hV - cv
	hW = 18698124
	hX = *(*int32)(unsafe.Add(a, _consts[7]))
	ft = hX - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = ft
	fu = ft
	goto ad
af:
	hZ = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn2915(m, aq, d, an)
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
	ig = Fn2896(m, bq, bp+8)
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
	in = *(*int32)(unsafe.Add(a, _consts[4]))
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
	ip = *(*int32)(unsafe.Add(a, _consts[5]))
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
	iu = 18698088
	iv = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, _consts[6])) = iv - cF
	iw = 18698124
	ix = *(*int32)(unsafe.Add(a, _consts[7]))
	fK = ix - 1
	*(*int32)(unsafe.Add(a, _consts[7])) = fK
	fL = fK
	goto ay
aA:
	iz = *(*int32)(unsafe.Add(a, _consts[8]))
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
	iK = Fn2074(m, f+iJ, base.I64_extend_i32_u(aa))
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
	iS = *(*int32)(unsafe.Add(a, _consts[10]))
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
	iW = Fn1662(m)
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
	i0 = Fn1666(m, aO, ab)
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
func Fn3516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, fP, fQ, fR, fS, fT, N, fU, fV, fW, fX, fY, fZ, f0, bO, y int32
	var t, E, c1, c2, c3, f1, f2, f3, f4, f5, f6, f7, d, f8, f9, c4 int32
	var c5, aG, aH, O, ga, c6, c7, gb, bP, bQ, gc, c8, c9, gd, ge, gf int32
	var gg, gh, da, gi, gj, bR, bS, gk, gl, gm, gn, gp, gq, gr, gs, db int32
	var gt, gu, gv, gw, gx, gy, gz, gA, dc, gB, gC, gD, gE, gF, e, W int32
	var gG, aI, gH, dd, de, gI, aJ, gJ, gK, df, gL, aK, gM, gN, dg, f int32
	var aL, F, gO, aM, gP, dh, di, gQ, aN, gR, gS, gT, aO, gU, gV, dj int32
	var g, aP, P, gW, aQ, gX, dk, dl, gY, X, dm, gZ, q, aR, g0, G int32
	var g1, bT, dn, do, dp, g2, aS, g3, aT, g4, dq, dr, bU, ao, g5, aU int32
	var g6, g7, g8, g9, ha, ap, hb, hc, hd, he, hf, Y, aV, ds, dt, du int32
	var hg, hh, hi, hj, hk, hl, hm, bV, hn, ho, Q, dv, aq, aW, aX, hp int32
	var dw, hq, hr, ar, hs, bW, ht, bX, aY, hu, hv, dx, aZ, dy, hw, bY int32
	var hx, hy, bZ, hz, dz, dA, dB, hA, dC, dD, dE, hB, hC, hD, hE, hF int32
	var hG, as, hH, hI, hJ, dF, hK, at, hL, b0, b1, hM, b2, dG, a0, a1 int32
	var hN, hO, dH, c, B, u, hP, a2, hQ, dI, dJ, hR, Z, dK, hS, r int32
	var a3, hT, H, hU, b3, dL, dM, dN, hV, a4, hW, a5, hX, dO, dP, b4 int32
	var au, hY, a6, hZ, h0, h1, h2, h3, av, h4, h5, h6, h7, h8, aa, a7 int32
	var dQ, dR, dS, h9, ia, ib, ic, id, ie, ig, b5, ih, ii, R, dT, aw int32
	var a8, a9, ij, dU, ik, il, ax, im, b6, in, b7, ba, io, ip, dV, bb int32
	var dW, iq, b8, ir, is, b9, it, dX, dY, dZ, iu, d0, d1, d2, iv, iw int32
	var ix, iy, iz, iA, ay, iB, iC, iD, d3, iE, az, iF, ca, cb, iG, cc int32
	var d4, bc, bd, iH, iI, d5, h, C, x, iJ, be, iK, d6, d7, iL, iM int32
	var d8, d9, ea, cd, ce, iN, cf, iO, iP, iQ, iR, iS, eb, iT, iU, v int32
	var ec, iV, iW, iX, iY, iZ, i0, i1, ed, i2, ee, i3, i4, i5, i6, bf int32
	var ef, i7, ab, eg, i8, i9, cg, ch, ja, eh, ei, jb, jc, ej, jd, ek int32
	var ci, je, jf, jg, jh, ji, jj, jk, el, jl, jm, jn, aA, jo, bg, jp int32
	var jq, ac, jr, js, bh, jt, ju, jv, D, jw, s, jx, bi, jy, em, cj int32
	var jz, jA, ck, jB, bj, jC, en, jD, jE, bk, jF, cl, jG, cm, jH, jI int32
	var jJ, jK, jL, eo, jM, jN, cn, ep, jO, jP, jQ, jR, jS, jT, jU, eq int32
	var jV, I, er, jW, jX, jY, ad, bl, es, jZ, ae, et, j0, j1, co, cp int32
	var j2, eu, ev, j3, j4, ew, j5, ex, cq, j6, j7, j8, j9, ka, kb, kc int32
	var ey, kd, ke, kf, aB, kg, bm, kh, af, ki, kj, bn, kk, kl, km, S int32
	var kn, ez, ko, eA, kp, kq, kr, bo, ks, eB, cr, kt, ku, kv, kw, kx int32
	var cs, ky, kz, kA, T, eC, eD, kB, kC, kD, kE, kF, kG, kH, ct, kI int32
	var kJ, eE, cu, bp, kK, kL, bq, kM, eF, kN, kO, cv, kP, kQ, br, kR int32
	var eG, kS, kT, cw, kU, eH, eI, eJ, eK, kV, kW, kX, kY, kZ, k0, cx int32
	var k1, k2, k3, k4, k5, cy, k6, k7, k8, cz, k9, p, cA, la, bs, lb int32
	var lc, bt, ld, le, lf, bu, lg, eL, cB, lh, cC, li, lj, lk, ll, lm int32
	var eM, ln, lo, z, eN, lp, lq, lr, ls, lt, lu, lv, cD, lw, eO, cE int32
	var ag, lx, eP, ly, lz, lA, lB, eQ, lC, lD, cF, lE, ah, lF, lG, bv int32
	var lH, eR, lI, eS, lJ, eT, lK, eU, bw, lL, eV, eW, eX, lM, lN, lO int32
	var lP, lQ, lR, eY, lS, lT, lU, cG, lV, cH, lW, lX, aC, eZ, lY, cI int32
	var lZ, l4, l5, l6, l7, e0, l8, l9, A, e1, ma, mb, mc, md, me, mf int32
	var mg, cJ, mh, e2, cK, ai, mi, e3, mj, mk, ml, mm, e4, mn, mo, cL int32
	var mp, aj, mq, mr, bx, ms, e5, mt, e6, mu, e7, mv, e8, by, mw, e9 int32
	var fa, fb, mx, my, mz, mA, mB, mC, fc, mD, mE, mF, cM, mG, bz, mH int32
	var fd, aD, mI, mJ, bA, mK, mL, mM, mN, mO, mP, cN, mQ, mR, mS, bB int32
	var fe, ff, mT, mU, mV, mW, mX, mY, mZ, cO, m0, m1, cP, fg, bC, cQ int32
	var m2, fh, cR, m3, m4, m5, m6, m7, ak, m8, m9, na, nb, nc, nd, cS int32
	var bD, bE, bF, fi, fj, ne, nf, ng, nh, ni, nj, nk, cT, nl, nm, cU int32
	var fk, nn, no, np, bG, bH, cV, nq, fl, fm, nr, ns, J, nt, nu, fn int32
	var bI, bJ, cW, nv, fo, fp, fq, nw, fr, fs, ft, fu, nx, fv, ny, nz int32
	var fw, fx, fy, fz, nA, nB, nC, nD, nE, nF, al, nG, nH, nI, fA, nJ int32
	var K, nK, cX, nL, nM, nN, fB, nO, nP, fC, fD, fE, nQ, nR, nS, nT int32
	var nU, nV, cY, nW, nX, nY, fF, nZ, bK, n0, n1, n2, bL, n3, n4, n5 int32
	var cZ, n6, U, bM, n7, am, fG, n8, fH, n9, fI, fJ, fK, fL, oa, fM int32
	var fN, aE, bN, aF, an, ob, c0, oc, od, oe, fO, w, of, i, j, k int32
	var l, n, o, og, oh, oi, oj, ok, ol, V, om, on, oo int32
	var op, oq, or, os float64
	L = 0
	fP = m.G1
	if fP == 2 {
		goto ac
	}
	bO = l0
	y = l1
	t = l2
	E = l3
	c1 = L
	c2 = L
	c3 = L
ad:
	f1 = m.G1
	if f1 == 2 {
		goto ae
	}
	d = L
af:
	f8 = m.G1
	if f8 == 0 {
		goto ag
	}
	aG = c1
	aH = c2
	O = c3
ah:
	ga = m.G1
	if ga == 0 {
		goto ai
	}
	bP = bO
	bQ = aH
aj:
	gc = m.G1
	c8 = 0
	if base.B2i32(gc == c8)|base.B2i32(d == c8) != 0 {
		goto ak
	}
al:
	gF = m.G1
	if gF == 0 {
		goto am
	}
	e = bP
	W = bQ
an:
	gG = m.G1
	if gG != 0 {
		goto ao
	}
	aI = base.B2i32(y == 0)
ap:
	gH = m.G1
	if gH == 0 {
		goto aq
	}
	aJ = aI
ar:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(d == 1) != 0 {
		goto as
	}
	aK = y
at:
	gM = m.G1
	if gM == 0 {
		goto au
	}
	dg = W
av:
	f = aK
	aL = aJ
	F = dg
l:
	gO = m.G1
	if gO != 0 {
		goto aw
	}
	aM = base.B2i32(t == 0)
ax:
	gP = m.G1
	if gP == 0 {
		goto ay
	}
	aN = aM
az:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 2) != 0 {
		goto aA
	}
	aO = t
aB:
	gU = m.G1
	if gU == 0 {
		goto aC
	}
	dj = F
aD:
	g = aO
	aP = aN
	P = dj
m:
	gW = m.G1
	if gW != 0 {
		goto aE
	}
	aQ = base.B2i32(f == 0)
aF:
	gX = m.G1
	if gX == 0 {
		goto aG
	}
	q = aQ
	aR = P
aH:
	g0 = m.G1
	if g0 == 0 {
		goto aI
	}
	ao = aR
aJ:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(d == 3) != 0 {
		goto aK
	}
	at = q
aL:
	hL = m.G1
	if hL == 0 {
		goto aM
	}
	b0 = at
	b1 = ao
aN:
	hM = m.G1
	if hM == 0 {
		goto aO
	}
	dG = b0
aP:
	a0 = dG
	a1 = b1
n:
	hN = m.G1
	if hN == 0 {
		goto aQ
	}
	dH = f
aR:
	c = dH
	B = a0
	u = a1
c:
	hP = m.G1
	if hP != 0 {
		goto aS
	}
	a2 = base.B2i32(g == 0)
aT:
	hQ = m.G1
	if hQ == 0 {
		goto aU
	}
	r = a2
	a3 = u
aV:
	hT = m.G1
	if hT == 0 {
		goto aW
	}
	au = a3
aX:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(d == 4) != 0 {
		goto aY
	}
	az = r
aZ:
	iF = m.G1
	if iF == 0 {
		goto a0
	}
	ca = az
	cb = au
a1:
	iG = m.G1
	if iG == 0 {
		goto a2
	}
	d4 = ca
a3:
	bc = d4
	bd = cb
o:
	iH = m.G1
	if iH == 0 {
		goto a4
	}
	d5 = g
a5:
	h = d5
	C = bc
	x = bd
d:
	iJ = m.G1
	if iJ != 0 {
		goto a6
	}
	be = base.B2i32(c == 0)
a7:
	iK = m.G1
	if iK == 0 {
		goto a8
	}
	ce = be
a9:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(d == 5) != 0 {
		goto ba
	}
	bg = ce
bb:
	jp = m.G1
	if jp == 0 {
		goto bc
	}
	ac = bg
e:
	jr = m.G1
	if jr == 0 {
		goto bd
	}
	bh = ac
be:
	jt = m.G1
	if base.B2i32(jt == 0)|base.B2i32(d == 6) != 0 {
		goto bf
	}
	D = bh
bg:
	jw = m.G1
	if jw != 0 {
		goto bh
	}
	s = base.B2i32(h != 10)
bi:
	jx = m.G1
	if jx == 0 {
		goto bj
	}
	bi = h
bk:
	jy = m.G1
	if jy == 0 {
		goto bl
	}
	cj = bi
bm:
	jz = m.G1
	if jz == 0 {
		goto bn
	}
	bj = cj
bo:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(d == 7) != 0 {
		goto bp
	}
	bk = bj
bq:
	jF = m.G1
	if jF == 0 {
		goto br
	}
	cl = bk
bs:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(d == 8) != 0 {
		goto bt
	}
	bm = cl
bu:
	kh = m.G1
	if kh == 0 {
		goto bv
	}
	af = bm
f:
	ki = m.G1
	if ki == 0 {
		goto bw
	}
	bn = af
bx:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 9) != 0 {
		goto by
	}
	S = bn
bz:
	kn = m.G1
	if S != 0 {
		goto bA
	}
	ez = 1
bB:
	if ez == 0 {
		fJ = e
		fK = S
		fL = D
		goto bC
	}
	ko = m.G1
	if E != 0 {
		goto bD
	}
	eA = 1
bE:
	if eA != 0 {
		goto bF
	}
	cy = D
bG:
	k6 = m.G1
	if base.B2i32(k6 == 0)|base.B2i32(d == 12) != 0 {
		goto bH
	}
	cz = cy
bI:
	k9 = m.G1
	if k9 == 0 {
		w = cz
		goto b
	}
	p = S
	cA = cz
bJ:
	la = m.G1
	if la != 0 {
		goto bK
	}
	bs = base.B2i32(cA == 0)
bL:
	lb = m.G1
	if lb == 0 {
		goto bM
	}
	bt = bs
bN:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(d == 13) != 0 {
		goto bO
	}
	bu = bt
bP:
	lg = m.G1
	if lg == 0 {
		goto bQ
	}
	cB = bu
bR:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(d == 14) != 0 {
		goto bS
	}
	cH = cB
bT:
	lW = m.G1
	lX = m.G1
	if lX != 0 {
		goto bU
	}
	aC = base.B2i32(cH == 0)
bV:
	if aC != 0 {
		goto bW
	}
	eZ = 1
bX:
	if eZ != 0 {
		goto bY
	}
	aD = aC
bZ:
	mI = m.G1
	if mI == 0 {
		goto b0
	}
	bA = e
b1:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(d == 16) != 0 {
		goto b2
	}
	bK = bA
b3:
	n0 = m.G1
	if base.B2i32(n0 == 0)|base.B2i32(d == 17) != 0 {
		goto b4
	}
	bL = bK
b5:
	n3 = m.G1
	if base.B2i32(n3 == 0)|base.B2i32(d == 18) != 0 {
		goto b6
	}
	cZ = aD
b7:
	n6 = m.G1
	if n6 == 0 {
		w = cZ
		goto b
	}
	U = bL
	bM = cZ
p:
	n7 = m.G1
	if n7 == 0 {
		goto b8
	}
	fJ = U
	fK = p
	fL = bM
bC:
	oa = m.G1
	if oa == 0 {
		goto b9
	}
	fM = fK
	fN = fL
ca:
	aE = fJ
	bN = c
	aF = fM
	an = fN
q:
	ob = m.G1
	if ob == 0 {
		goto cb
	}
	c0 = bN
cc:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(d == 19) != 0 {
		goto cd
	}
	fO = an
ce:
	w = fO
b:
	of = m.G1
	if of == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 28
	fT = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(N)))
	fV = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(N)+24))
	f0 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bO = fU
	y = f0
	t = fV
	E = fW
	c1 = fX
	c2 = fY
	c3 = fZ
	goto ad
a:
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(oh))) = o
	oi = m.G2
	oj = m.G2
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	*(*int32)(unsafe.Add(a, uint32(oi))) = ok + 4
	ol = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ol)))
	*(*int32)(unsafe.Add(a, uint32(V))) = i
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(V)+24)) = O
	om = m.G2
	on = m.G2
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	*(*int32)(unsafe.Add(a, uint32(om))) = oo + 28
	m.StepsLeft = b
	return 0
ae:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	d = f7
	goto af
ag:
	f9 = m.G0
	c4 = f9 - 16
	m.G0 = c4
	c5 = 2
	aG = c5
	aH = base.B2i32(y == c5)
	O = c4
	goto ah
ai:
	if aH == 0 {
		goto cg
	}
	c7 = aH
ch:
	gb = base.B2i32(E == 0)
	if E == 0 {
		w = aG
		goto b
	}
	bP = gb
	bQ = c7
	goto aj
cg:
	c6 = base.B2i32(t != 2)
	if t != 2 {
		e = bO
		W = c6
		goto an
	}
	c7 = c6
	goto ch
ak:
	c9 = 2
	gd = m.G1
	if gd == c9 {
		goto ci
	}
	bR = c9
	bS = 16782571
cj:
	gk = m.G1
	gl = m.G1
	if gl == 2 {
		goto ck
	}
	db = 0
cl:
	if base.B2i32(gk == 0)|base.B2i32(db == 0) != 0 {
		goto cm
	}
cn:
	gu = m.G1
	if gu == 0 {
		goto co
	}
cp:
	gE = m.G1
	if gE == 1 {
		i = bP
		j = y
		k = t
		l = aG
		n = bQ
		o = 0
		goto a
	}
	goto al
ci:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 8
	gh = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(da)))
	gj = *(*int32)(unsafe.Add(a, uint32(da)+4))
	bR = gi
	bS = gj
	goto cj
cq:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bR
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = bS
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 8
	goto cp
ck:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	db = gs
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn4031(m, bR, bS, 16787813)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		goto cq
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aI = aG
	goto ap
aq:
	if aI != 0 {
		f = y
		aL = aI
		F = W
		goto l
	}
	dd = y & 3
	if dd != 0 {
		f = y
		aL = dd
		F = W
		goto l
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	gI = base.B2i32(de&31 != 5)
	if de&31 != 5 {
		f = y
		aL = gI
		F = W
		goto l
	}
	aJ = 2
	goto ar
as:
	m.StepsLeft = b - 1
	gK = Fn3552(m, y, E)
	a = m.M
	b = m.StepsLeft
	df = 1
	gL = m.G1
	if gL == df {
		i = e
		j = y
		k = t
		l = aJ
		n = W
		o = df
		goto a
	}
	aK = gK
	goto at
au:
	gN = base.B2i32(aK == 2)
	if aK == 2 {
		w = aJ
		goto b
	}
	dg = gN
	goto av
aw:
	aM = aL
	goto ax
ay:
	if aM != 0 {
		g = t
		aP = aM
		P = F
		goto m
	}
	dh = t & 3
	if dh != 0 {
		g = t
		aP = dh
		P = F
		goto m
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	gQ = base.B2i32(di&31 != 5)
	if di&31 != 5 {
		g = t
		aP = gQ
		P = F
		goto m
	}
	aN = 2
	goto az
aA:
	m.StepsLeft = b - 1
	gS = Fn3552(m, t, E)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		i = e
		j = f
		k = t
		l = aN
		n = F
		o = 2
		goto a
	}
	aO = gS
	goto aB
aC:
	gV = base.B2i32(aO == 2)
	if aO == 2 {
		w = aN
		goto b
	}
	dj = gV
	goto aD
aE:
	aQ = aP
	goto aF
aG:
	if aQ != 0 {
		c = f
		B = aQ
		u = P
		goto c
	}
	dk = f & 3
	if dk != 0 {
		c = f
		B = dk
		u = P
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f)))
	gY = base.B2i32(dl&31 != 14)
	if dl&31 != 14 {
		c = f
		B = gY
		u = P
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if X == 0 {
		goto z
	}
	if X&3 != 0 {
		goto z
	}
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	gZ = base.B2i32(dm&31 == 4)
	if dm&31 == 4 {
		c = f
		B = X
		u = gZ
		goto c
	}
z:
	q = X
	aR = X & 1
	goto aH
aI:
	if aR != 0 {
		bT = aR
		goto A
	}
	G = q & 2
	if q == 0 {
		goto B
	}
	if G != 0 {
		goto B
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(q)))
	switch g1&31 - 4 {
	case 0:
		b0 = q
		b1 = G
		goto aN
	default:
	case 6:
		bT = G
		goto A
	case 11:
		goto cr
	}
B:
	g2 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if g2&32 != 0 {
		bU = G
		goto C
	}
	aS = 0
	g3 = base.B2i32(base.B2i32(G == aS) == base.B2i32(q == aS))
	if base.B2i32(G == aS) == base.B2i32(q == aS) {
		c = f
		B = q
		u = g3
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	g4 = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT == g4 {
		bU = aT
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, _consts[14]))
	dr = base.B2i32(dq == aT)
	if dq == aT {
		c = f
		B = q
		u = dr
		goto c
	}
	bU = dr
C:
	ao = bU
	goto aJ
cr:
	do = *(*int32)(unsafe.Add(a, uint32(q+12)))
	dp = base.B2i32(do == 1)
	if do == 1 {
		a0 = dp
		a1 = G
		goto n
	}
	c = f
	B = dp
	u = G
	goto c
A:
	dn = base.B2i32(q == 1)
	if q == 1 {
		a0 = dn
		a1 = bT
		goto n
	}
	c = f
	B = dn
	u = bT
	goto c
aK:
	aU = 0
	g6 = m.G1
	if g6 == 2 {
		goto cs
	}
	Y = q
	aV = 1
	ds = aU
	dt = aU
	du = aU
ct:
	hg = m.G1
	if hg == 2 {
		goto cu
	}
	bV = aU
cv:
	hn = m.G1
	if hn == 0 {
		goto cw
	}
	aq = ds
	aW = dt
	aX = du
cx:
	hp = m.G1
	dw = 0
	if base.B2i32(hp == dw)|base.B2i32(bV == dw) != 0 {
		goto cy
	}
	ar = aW
cz:
	hs = m.G1
	if hs != 0 {
		goto cA
	}
	bW = base.B2i32(ar == 0)
cB:
	ht = m.G1
	if ht == 0 {
		goto cC
	}
	dy = ar
cD:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bV == 1) != 0 {
		goto cE
	}
	bZ = Y
cF:
	hz = m.G1
	if hz != 0 {
		goto cG
	}
	if bZ&-3 != 0 {
		goto cH
	}
	dz = 0
cI:
	dA = dz
cJ:
	dB = dA
cK:
	hA = m.G1
	if hA == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hK = m.G1
	if hK == 1 {
		i = e
		j = f
		k = g
		l = q
		n = ao
		o = 3
		goto a
	}
	at = dF
	goto aL
cs:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 20
	ha = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(ap)))
	hc = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	he = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	hf = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Y = hb
	aV = hf
	ds = hc
	dt = hd
	du = he
	goto ct
E:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = dE
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Y
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dC
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = dD
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 20
	dF = 0
	goto D
cu:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bV = hm
	goto cv
cw:
	ho = m.G0
	Q = ho - 32
	m.G0 = Q
	dv = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = dv
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 303130
	aq = Q
	aW = dv
	aX = Q + 8
	goto cx
cy:
	m.StepsLeft = b - 1
	hq = Fn8618(m, aW, Y, 140, aX)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		dC = aW
		dD = aX
		dE = 0
		goto E
	}
	ar = hq
	goto cz
cA:
	bW = aX
	goto cB
cC:
	if bW != 0 {
		aZ = ar
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if bX == 0 {
		aZ = bX
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if hu&15 != 1 {
		aZ = aY
		goto i
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if hv != 3400 {
		aZ = aY
		goto i
	}
	if Y == aV {
		goto cM
	}
	dx = 0
cN:
	dB = dx
	goto cK
i:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aV
	dy = aZ
	goto cD
cM:
	dx = 6
	goto cN
cE:
	bY = 1
	m.StepsLeft = b - 1
	hx = Fn8619(m, Y, 140, bY, aq)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == bY {
		dC = dy
		dD = bW
		dE = bY
		goto E
	}
	bZ = hx
	goto cF
cG:
	dA = bZ
	goto cJ
cH:
	dz = 6
	goto cI
cL:
	m.G0 = aq + 32
	dF = dB
	goto D
aM:
	if at != 0 {
		a0 = at
		a1 = ao
		goto n
	}
	c = f
	B = at
	u = ao
	goto c
aO:
	op = *(*float64)(unsafe.Add(a, uint32(b0+12)))
	b2 = base.F64_ne(op, float64(0))
	if b2 != 0 {
		c = f
		B = b2
		u = b1
		goto c
	}
	dG = b2
	goto aP
aQ:
	hO = *(*int32)(unsafe.Add(a, uint32(f+12)))
	dH = hO
	goto aR
aS:
	a2 = B
	goto aT
aU:
	if a2 != 0 {
		h = g
		C = a2
		x = u
		goto d
	}
	dI = g & 3
	if dI != 0 {
		h = g
		C = dI
		x = u
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(g)))
	hR = base.B2i32(dJ&31 != 14)
	if dJ&31 != 14 {
		h = g
		C = hR
		x = u
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Z == 0 {
		goto F
	}
	if Z&3 != 0 {
		goto F
	}
	dK = *(*int32)(unsafe.Add(a, uint32(Z)))
	hS = base.B2i32(dK&31 == 4)
	if dK&31 == 4 {
		h = g
		C = Z
		x = hS
		goto d
	}
F:
	r = Z
	a3 = Z & 1
	goto aV
aW:
	if a3 != 0 {
		b3 = a3
		goto G
	}
	H = r & 2
	if r == 0 {
		goto H
	}
	if H != 0 {
		goto H
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)))
	switch hU&31 - 4 {
	case 0:
		ca = r
		cb = H
		goto a1
	default:
	case 6:
		b3 = H
		goto G
	case 11:
		goto cO
	}
H:
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if hV&32 != 0 {
		b4 = H
		goto I
	}
	a4 = 0
	hW = base.B2i32(base.B2i32(H == a4) == base.B2i32(r == a4))
	if base.B2i32(H == a4) == base.B2i32(r == a4) {
		h = g
		C = r
		x = hW
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	hX = *(*int32)(unsafe.Add(a, _consts[13]))
	if a5 == hX {
		b4 = a5
		goto I
	}
	dO = *(*int32)(unsafe.Add(a, _consts[14]))
	dP = base.B2i32(dO == a5)
	if dO == a5 {
		h = g
		C = r
		x = dP
		goto d
	}
	b4 = dP
I:
	au = b4
	goto aX
cO:
	dM = *(*int32)(unsafe.Add(a, uint32(r+12)))
	dN = base.B2i32(dM == 1)
	if dM == 1 {
		bc = dN
		bd = H
		goto o
	}
	h = g
	C = dN
	x = H
	goto d
G:
	dL = base.B2i32(r == 1)
	if r == 1 {
		bc = dL
		bd = b3
		goto o
	}
	h = g
	C = dL
	x = b3
	goto d
aY:
	a6 = 0
	hZ = m.G1
	if hZ == 2 {
		goto cP
	}
	aa = r
	a7 = 1
	dQ = a6
	dR = a6
	dS = a6
cQ:
	h9 = m.G1
	if h9 == 2 {
		goto cR
	}
	b5 = a6
cS:
	ih = m.G1
	if ih == 0 {
		goto cT
	}
	aw = dQ
	a8 = dR
	a9 = dS
cU:
	ij = m.G1
	dU = 0
	if base.B2i32(ij == dU)|base.B2i32(b5 == dU) != 0 {
		goto cV
	}
	ax = a8
cW:
	im = m.G1
	if im != 0 {
		goto cX
	}
	b6 = base.B2i32(ax == 0)
cY:
	in = m.G1
	if in == 0 {
		goto cZ
	}
	dW = ax
c0:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(b5 == 1) != 0 {
		goto c1
	}
	b9 = aa
c2:
	it = m.G1
	if it != 0 {
		goto c3
	}
	if b9&-3 != 0 {
		goto c4
	}
	dX = 0
c5:
	dY = dX
c6:
	dZ = dY
c7:
	iu = m.G1
	if iu == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	iE = m.G1
	if iE == 1 {
		i = e
		j = c
		k = g
		l = r
		n = au
		o = 4
		goto a
	}
	az = d3
	goto aZ
cP:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 20
	h3 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(av)))
	h5 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(av)+16))
	h8 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aa = h4
	a7 = h8
	dQ = h5
	dR = h6
	dS = h7
	goto cQ
K:
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = d2
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 4
	iA = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aa
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = d0
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = d1
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 20
	d3 = 0
	goto J
cR:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	b5 = ig
	goto cS
cT:
	ii = m.G0
	R = ii - 32
	m.G0 = R
	dT = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = dT
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = 303130
	aw = R
	a8 = dT
	a9 = R + 8
	goto cU
cV:
	m.StepsLeft = b - 1
	ik = Fn8618(m, a8, aa, 140, a9)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		d0 = a8
		d1 = a9
		d2 = 0
		goto K
	}
	ax = ik
	goto cW
cX:
	b6 = a9
	goto cY
cZ:
	if b6 != 0 {
		bb = ax
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if b7 == 0 {
		bb = b7
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if io&15 != 1 {
		bb = ba
		goto j
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	if ip != 3400 {
		bb = ba
		goto j
	}
	if aa == a7 {
		goto c9
	}
	dV = 0
da:
	dZ = dV
	goto c7
j:
	*(*int32)(unsafe.Add(a, uint32(aw))) = a7
	dW = bb
	goto c0
c9:
	dV = 6
	goto da
c1:
	b8 = 1
	m.StepsLeft = b - 1
	ir = Fn8619(m, aa, 140, b8, aw)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == b8 {
		d0 = dW
		d1 = b6
		d2 = b8
		goto K
	}
	b9 = ir
	goto c2
c3:
	dY = b9
	goto c6
c4:
	dX = 6
	goto c5
c8:
	m.G0 = aw + 32
	d3 = dZ
	goto J
a0:
	if az != 0 {
		bc = az
		bd = au
		goto o
	}
	h = g
	C = az
	x = au
	goto d
a2:
	oq = *(*float64)(unsafe.Add(a, uint32(ca+12)))
	cc = base.F64_ne(oq, float64(0))
	if cc != 0 {
		h = g
		C = cc
		x = cb
		goto d
	}
	d4 = cc
	goto a3
a4:
	iI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	d5 = iI
	goto a5
a6:
	be = C
	goto a7
a8:
	if be != 0 {
		ac = be
		goto e
	}
	d6 = c & 3
	if d6 != 0 {
		ac = d6
		goto e
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	iL = base.B2i32(d7&31 != 14)
	if d7&31 != 14 {
		ac = iL
		goto e
	}
	if h == 10 {
		goto db
	}
	iM = base.B2i32(h == 0)
	if h == 0 {
		cd = iM
		goto L
	}
	d8 = h & 3
	if d8 != 0 {
		cd = d8
		goto L
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ea = base.B2i32(d9&31 == 4)
	if d9&31 == 4 {
		ac = ea
		goto e
	}
	cd = ea
L:
	ce = cd
	goto a9
db:
	w = c
	goto b
ba:
	cf = 0
	iO = m.G1
	if iO == 2 {
		goto dc
	}
	v = h
	ec = cf
dd:
	iV = m.G1
	if iV == 2 {
		goto de
	}
	ed = cf
df:
	i2 = m.G1
	if i2 == 0 {
		goto dg
	}
	bf = ec
	ef = cf
dh:
	i7 = m.G1
	if i7 == 0 {
		goto di
	}
	ch = bf
dj:
	ja = m.G1
	eh = 0
	if base.B2i32(ja == eh)|base.B2i32(ed == eh) != 0 {
		goto dk
	}
	ej = v
dl:
	jd = m.G1
	if jd != 0 {
		goto dm
	}
	ek = base.B2i32(ej != 0)
dn:
	ci = ek
M:
	je = m.G1
	if je == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	jo = m.G1
	if jo == 1 {
		i = e
		j = c
		k = h
		l = ce
		n = x
		o = 5
		goto a
	}
	bg = aA
	goto bb
dc:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(eb)))
	iU = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	v = iT
	ec = iU
	goto dd
dp:
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = 0
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj + 4
	jk = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(el))) = v
	*(*int32)(unsafe.Add(a, uint32(el)+4)) = ch
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 8
	aA = 0
	goto g
de:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	ed = i1
	goto df
dg:
	if v&1 == 0 {
		goto dq
	}
dr:
	aA = base.B2i32(v == 1)
	goto g
r:
	i6 = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	bf = i6 & 32
	ef = ee
	goto dh
ds:
	i4 = *(*int32)(unsafe.Add(a, uint32(v)))
	switch i4&31 - 4 {
	case 0:
		goto dt
	default:
		goto r
	case 11:
		goto du
	}
dq:
	ee = v & 2
	if v == 0 {
		goto r
	}
	if ee != 0 {
		goto r
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if i3&31 != 10 {
		goto ds
	}
	goto dr
du:
	i5 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = base.B2i32(i5 == 1)
	goto g
dt:
	or = *(*float64)(unsafe.Add(a, uint32(v+12)))
	aA = base.F64_eq(or, float64(0))
	goto g
di:
	if bf != 0 {
		cg = bf
		goto N
	}
	ab = 0
	if base.B2i32(ef == ab) == base.B2i32(v == ab) {
		ci = ab
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v+4)))
	i8 = *(*int32)(unsafe.Add(a, _consts[13]))
	if eg == i8 {
		cg = ab
		goto N
	}
	i9 = *(*int32)(unsafe.Add(a, _consts[14]))
	if i9 == eg {
		ci = ab
		goto M
	}
	cg = ab
N:
	ch = cg
	goto dj
dk:
	ei = 1
	m.StepsLeft = b - 1
	jb = Fn8617(m, v, ei)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == ei {
		goto dp
	}
	ej = jb
	goto dl
dm:
	ek = ch
	goto dn
do:
	aA = ci
	goto g
bc:
	jq = base.B2i32(bg == 0)
	if bg == 0 {
		ac = jq
		goto e
	}
	w = c
	goto b
bd:
	js = *(*int32)(unsafe.Add(a, _consts[11]))
	bh = js
	goto be
bf:
	m.StepsLeft = b - 1
	ju = Fn6069(m, c, bh)
	a = m.M
	b = m.StepsLeft
	jv = m.G1
	if jv == 1 {
		i = e
		j = c
		k = h
		l = bh
		n = x
		o = 6
		goto a
	}
	D = ju
	goto bg
bh:
	s = x
	goto bi
bj:
	if s != 0 {
		p = h
		cA = D
		goto bJ
	}
	bi = base.B2i32(D == 0)
	goto bk
bl:
	if bi != 0 {
		af = bi
		goto f
	}
	em = c & 1
	if em != 0 {
		af = em
		goto f
	}
	cj = base.B2i32(c == 0)
	goto bm
bn:
	if cj != 0 {
		goto O
	}
	if c&2 != 0 {
		goto O
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = jA&31 - 4
	switch ck {
	case 0, 6, 11:
		af = ck
		goto f
	default:
	case 10:
		cl = ck
		goto bs
	}
O:
	jB = *(*int32)(unsafe.Add(a, _consts[16]))
	bj = jB
	goto bo
bp:
	en = 0
	m.StepsLeft = b - 1
	jD = Fn8619(m, c, bj, en, en)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		i = e
		j = c
		k = bj
		l = D
		n = s
		o = 7
		goto a
	}
	bk = jD
	goto bq
br:
	if bk != 0 {
		af = bk
		goto f
	}
	w = c
	goto b
bt:
	cm = 0
	jH = m.G1
	if jH == 2 {
		goto dv
	}
	cn = c
	ep = cm
dw:
	jO = m.G1
	if jO == 2 {
		goto dx
	}
	eq = cm
dy:
	jV = m.G1
	if jV == 0 {
		goto dz
	}
	ad = cn
	bl = ep
	es = cm
dA:
	jZ = m.G1
	if jZ == 0 {
		goto dB
	}
	cp = bl
dC:
	j2 = m.G1
	eu = 0
	if base.B2i32(j2 == eu)|base.B2i32(eq == eu) != 0 {
		goto dD
	}
	ew = ad
dE:
	j5 = m.G1
	if j5 != 0 {
		goto dF
	}
	ex = base.B2i32(ew != 0)
dG:
	cq = ex
P:
	j6 = m.G1
	if j6 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	kg = m.G1
	if kg == 1 {
		i = e
		j = c
		k = cl
		l = D
		n = s
		o = 8
		goto a
	}
	bm = aB
	goto bu
dv:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 8
	jL = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(jL)))
	jM = *(*int32)(unsafe.Add(a, uint32(eo)))
	jN = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	cn = jM
	ep = jN
	goto dw
dI:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = 0
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ad
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = cp
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 8
	aB = 0
	goto h
dx:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	eq = jU
	goto dy
dz:
	I = *(*int32)(unsafe.Add(a, uint32(cn+16)))
	if I&1 != 0 {
		goto Q
	}
	er = I & 2
	if I == 0 {
		goto R
	}
	if er != 0 {
		goto R
	}
	jW = *(*int32)(unsafe.Add(a, uint32(I)))
	switch jW&31 - 4 {
	case 0:
		goto dJ
	default:
	case 6:
		goto Q
	case 11:
		goto dK
	}
R:
	jY = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	ad = I
	bl = jY & 32
	es = er
	goto dA
dK:
	jX = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aB = base.B2i32(jX == 1)
	goto h
dJ:
	os = *(*float64)(unsafe.Add(a, uint32(I+12)))
	aB = base.F64_eq(os, float64(0))
	goto h
Q:
	aB = base.B2i32(I == 1)
	goto h
dB:
	if bl != 0 {
		co = bl
		goto S
	}
	ae = 0
	if base.B2i32(es == ae) == base.B2i32(ad == ae) {
		cq = ae
		goto P
	}
	et = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	j0 = *(*int32)(unsafe.Add(a, _consts[13]))
	if et == j0 {
		co = ae
		goto S
	}
	j1 = *(*int32)(unsafe.Add(a, _consts[14]))
	if j1 == et {
		cq = ae
		goto P
	}
	co = ae
S:
	cp = co
	goto dC
dD:
	ev = 1
	m.StepsLeft = b - 1
	j3 = Fn8617(m, ad, ev)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == ev {
		goto dI
	}
	ew = j3
	goto dE
dF:
	ex = cp
	goto dG
dH:
	aB = cq
	goto h
bv:
	if bm != 0 {
		af = bm
		goto f
	}
	w = c
	goto b
bw:
	kj = *(*int32)(unsafe.Add(a, _consts[11]))
	bn = kj
	goto bx
by:
	m.StepsLeft = b - 1
	kl = Fn6069(m, c, bn)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		i = e
		j = c
		k = bn
		l = D
		n = s
		o = 9
		goto a
	}
	S = kl
	goto bz
bA:
	ez = kn
	goto bB
bD:
	eA = ko
	goto bE
bF:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(d == 10) != 0 {
		goto dL
	}
	bo = D
dM:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(d == 11) != 0 {
		goto dN
	}
dO:
	k5 = m.G1
	if k5 == 0 {
		w = bo
		goto b
	}
	cy = bo
	goto bG
dL:
	m.StepsLeft = b - 1
	kq = Fn4142(m, 1839, c, 0)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		i = e
		j = c
		k = S
		l = D
		n = s
		o = 10
		goto a
	}
	bo = kq
	goto dM
dN:
	eB = 2
	cr = 0
	kt = m.G1
	if kt == eB {
		goto dP
	}
	T = eB
	eC = cr
	eD = cr
dQ:
	kB = m.G1
	if kB == 2 {
		goto dR
	}
	ct = cr
dS:
	kI = m.G1
	if kI == 0 {
		goto dT
	}
	cu = eC
	bp = eD
dU:
	kK = m.G1
	if kK == 0 {
		goto dV
	}
	bq = cu
dW:
	kM = m.G1
	eF = 0
	if base.B2i32(kM == eF)|base.B2i32(ct == eF) != 0 {
		goto dX
	}
	cv = bq
dY:
	kP = m.G1
	if kP == 0 {
		goto dZ
	}
	br = T
d0:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(ct == 1) != 0 {
		goto d1
	}
d2:
	kT = m.G1
	if kT == 0 {
		goto d3
	}
	cw = br
T:
	kU = m.G1
	if kU == 0 {
		goto d4
	}
U:
	k4 = m.G1
	if k4 == 1 {
		i = e
		j = c
		k = S
		l = bo
		n = s
		o = 11
		goto a
	}
	goto dO
dP:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 12
	kx = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(cs)))
	kz = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	T = ky
	eC = kA
	eD = kz
	goto dQ
V:
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = eK
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ + 4
	k0 = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = eI
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(cx)+8)) = bp
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 + 12
	goto U
dR:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	ct = kH
	goto dS
dT:
	kJ = m.G0
	eE = kJ - 16
	m.G0 = eE
	cu = base.B2i32(T == 2)
	bp = eE
	goto dU
dV:
	if cu != 0 {
		cw = T
		goto T
	}
	kL = *(*int32)(unsafe.Add(a, _consts[17]))
	bq = kL
	goto dW
dX:
	m.StepsLeft = b - 1
	kN = Fn6069(m, T, bq)
	a = m.M
	b = m.StepsLeft
	kO = m.G1
	if kO == 1 {
		eI = T
		eJ = bq
		eK = 0
		goto V
	}
	cv = kN
	goto dY
dZ:
	if cv != 0 {
		cw = T
		goto T
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[18]))
	br = kQ
	goto d0
d1:
	m.StepsLeft = b - 1
	Fn3987(m, br, 16985840, 0)
	a = m.M
	b = m.StepsLeft
	eG = 1
	kS = m.G1
	if kS == eG {
		eI = br
		eJ = cv
		eK = eG
		goto V
	}
	goto d2
d3:
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	eH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = eH
	*(*int32)(unsafe.Add(a, uint32(eH+76))) = cw
	m.G0 = bp + 16
	goto U
bH:
	m.StepsLeft = b - 1
	k7 = Fn6086(m, c, 14, 16782571, 16908225)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		i = e
		j = c
		k = S
		l = cy
		n = s
		o = 12
		goto a
	}
	cz = k7
	goto bI
bK:
	bs = cA
	goto bL
bM:
	if bs != 0 {
		U = e
		bM = bs
		goto p
	}
	lc = *(*int32)(unsafe.Add(a, _consts[11]))
	bt = lc
	goto bN
bO:
	m.StepsLeft = b - 1
	le = Fn6069(m, p, bt)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		i = e
		j = c
		k = p
		l = bt
		n = s
		o = 13
		goto a
	}
	bu = le
	goto bP
bQ:
	eL = base.B2i32(bu == 0)
	if bu == 0 {
		U = e
		bM = eL
		goto p
	}
	cB = eL
	goto bR
bS:
	cC = 0
	li = m.G1
	if li == 2 {
		goto d5
	}
	z = c
	eN = cC
d6:
	lp = m.G1
	if lp == 2 {
		goto d7
	}
	cD = cC
d8:
	lw = m.G1
	if lw == 0 {
		goto d9
	}
	cE = cC
	ag = eN
ea:
	lx = m.G1
	if lx == 0 {
		goto eb
	}
	eP = cE
ec:
	ly = m.G1
	if ly == 0 {
		goto ed
	}
ee:
	lB = m.G1
	eQ = 0
	if base.B2i32(lB == eQ)|base.B2i32(cD == eQ) != 0 {
		goto ef
	}
	cF = z
eg:
	lE = m.G1
	if lE == 0 {
		goto eh
	}
	ah = cF
s:
	lF = m.G1
	if lF == 0 {
		goto ei
	}
	bv = ag
ej:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(cD == 1) != 0 {
		goto ek
	}
	eT = ah
el:
	lK = m.G1
	if lK != 0 {
		goto em
	}
	eU = base.B2i32(eT != 0)
en:
	bw = eU
t:
	lL = m.G1
	if lL == 0 {
		goto eo
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lV = m.G1
	if lV == 1 {
		i = e
		j = c
		k = p
		l = cB
		n = s
		o = 14
		goto a
	}
	cH = cG
	goto bT
d5:
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll - 8
	lm = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(lm)))
	ln = *(*int32)(unsafe.Add(a, uint32(eM)))
	lo = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	z = ln
	eN = lo
	goto d6
W:
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	*(*int32)(unsafe.Add(a, uint32(lN))) = eX
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 4
	lR = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = eV
	*(*int32)(unsafe.Add(a, uint32(eY)+4)) = eW
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + 8
	cG = 0
	goto u
d7:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	cD = lv
	goto d8
d9:
	eO = 1
	cE = z & eO
	ag = eO
	goto ea
eb:
	if cE != 0 {
		bw = ag
		goto t
	}
	eP = base.B2i32(z == 0)
	goto ec
ed:
	if eP != 0 {
		ah = z
		goto s
	}
	if z&2 != 0 {
		ah = z
		goto s
	}
	lz = *(*int32)(unsafe.Add(a, uint32(z)))
	if lz&31 == 10 {
		bw = ag
		goto t
	}
	lA = *(*int32)(unsafe.Add(a, uint32(z)))
	switch lA&31 - 4 {
	case 0, 11:
		bw = ag
		goto t
	default:
		ah = z
		goto s
	case 10:
	}
	goto ee
ef:
	m.StepsLeft = b - 1
	lC = Fn3493(m, z)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		eV = z
		eW = ag
		eX = 0
		goto W
	}
	cF = lC
	goto eg
eh:
	cG = cF
	goto u
ei:
	lG = *(*int32)(unsafe.Add(a, _consts[16]))
	bv = lG
	goto ej
ek:
	eR = 0
	m.StepsLeft = b - 1
	lI = Fn8619(m, ah, bv, eR, eR)
	a = m.M
	b = m.StepsLeft
	eS = 1
	lJ = m.G1
	if lJ == eS {
		eV = ah
		eW = bv
		eX = eS
		goto W
	}
	eT = lI
	goto el
em:
	eU = bv
	goto en
eo:
	cG = bw
	goto u
bU:
	aC = cH
	goto bV
bW:
	eZ = lW
	goto bX
bY:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(d == 15) != 0 {
		goto ep
	}
	bz = aC
eq:
	mH = m.G1
	if bz != 0 {
		goto er
	}
	fd = 1
es:
	if fd == 0 {
		U = e
		bM = bz
		goto p
	}
	aD = bz
	goto bZ
ep:
	cI = 0
	lZ = m.G1
	if lZ == 2 {
		goto et
	}
	A = p
	e1 = cI
eu:
	ma = m.G1
	if ma == 2 {
		goto ev
	}
	cJ = cI
ew:
	mh = m.G1
	if mh == 0 {
		goto ex
	}
	cK = cI
	ai = e1
ey:
	mi = m.G1
	if mi == 0 {
		goto ez
	}
	e3 = cK
eA:
	mj = m.G1
	if mj == 0 {
		goto eB
	}
eC:
	mm = m.G1
	e4 = 0
	if base.B2i32(mm == e4)|base.B2i32(cJ == e4) != 0 {
		goto eD
	}
	cL = A
eE:
	mp = m.G1
	if mp == 0 {
		goto eF
	}
	aj = cL
v:
	mq = m.G1
	if mq == 0 {
		goto eG
	}
	bx = ai
eH:
	ms = m.G1
	if base.B2i32(ms == 0)|base.B2i32(cJ == 1) != 0 {
		goto eI
	}
	e7 = aj
eJ:
	mv = m.G1
	if mv != 0 {
		goto eK
	}
	e8 = base.B2i32(e7 != 0)
eL:
	by = e8
w:
	mw = m.G1
	if mw == 0 {
		goto eM
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	mG = m.G1
	if mG == 1 {
		i = e
		j = c
		k = p
		l = aC
		n = s
		o = 15
		goto a
	}
	bz = cM
	goto eq
et:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 8
	l7 = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l8 = *(*int32)(unsafe.Add(a, uint32(e0)))
	l9 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	A = l8
	e1 = l9
	goto eu
X:
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(my))) = fb
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 4
	mC = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = e9
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = fa
	mD = m.G2
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mF + 8
	cM = 0
	goto x
ev:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cJ = mg
	goto ew
ex:
	e2 = 1
	cK = A & e2
	ai = e2
	goto ey
ez:
	if cK != 0 {
		by = ai
		goto w
	}
	e3 = base.B2i32(A == 0)
	goto eA
eB:
	if e3 != 0 {
		aj = A
		goto v
	}
	if A&2 != 0 {
		aj = A
		goto v
	}
	mk = *(*int32)(unsafe.Add(a, uint32(A)))
	if mk&31 == 10 {
		by = ai
		goto w
	}
	ml = *(*int32)(unsafe.Add(a, uint32(A)))
	switch ml&31 - 4 {
	case 0, 11:
		by = ai
		goto w
	default:
		aj = A
		goto v
	case 10:
	}
	goto eC
eD:
	m.StepsLeft = b - 1
	mn = Fn3493(m, A)
	a = m.M
	b = m.StepsLeft
	mo = m.G1
	if mo == 1 {
		e9 = A
		fa = ai
		fb = 0
		goto X
	}
	cL = mn
	goto eE
eF:
	cM = cL
	goto x
eG:
	mr = *(*int32)(unsafe.Add(a, _consts[16]))
	bx = mr
	goto eH
eI:
	e5 = 0
	m.StepsLeft = b - 1
	mt = Fn8619(m, aj, bx, e5, e5)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	mu = m.G1
	if mu == e6 {
		e9 = aj
		fa = bx
		fb = e6
		goto X
	}
	e7 = mt
	goto eJ
eK:
	e8 = bx
	goto eL
eM:
	cM = by
	goto x
er:
	fd = mH
	goto es
b0:
	mJ = *(*int32)(unsafe.Add(a, _consts[19]))
	bA = mJ
	goto b1
b2:
	mL = m.G1
	if mL == 2 {
		goto eN
	}
	bB = bA
	fe = L
	ff = L
eO:
	mT = m.G1
	if mT == 2 {
		goto eP
	}
	cO = L
eQ:
	m0 = m.G1
	if m0 == 0 {
		goto eR
	}
	bC = fe
	cQ = ff
eS:
	m2 = m.G1
	fh = 0
	if base.B2i32(m2 == fh)|base.B2i32(cO == fh) != 0 {
		goto eT
	}
	K = bB
eU:
	nK = m.G1
	if nK == 0 {
		goto eV
	}
	cX = bC
eW:
	nL = m.G1
	if nL == 0 {
		goto eX
	}
eY:
	nN = m.G1
	if base.B2i32(nN == 0)|base.B2i32(cO == 1) != 0 {
		goto eZ
	}
k:
	nP = m.G1
	if nP == 0 {
		goto e0
	}
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	nZ = m.G1
	if nZ == 1 {
		i = bA
		j = c
		k = p
		l = aD
		n = s
		o = 16
		goto a
	}
	bK = fF
	goto b3
eN:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 12
	mP = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	mR = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	bB = mQ
	fe = mR
	ff = mS
	goto eO
Z:
	nQ = m.G2
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	*(*int32)(unsafe.Add(a, uint32(nR))) = fE
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU + 4
	nV = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(nV)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = fC
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(cY)+8)) = cQ
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY + 12
	fF = 0
	goto Y
eP:
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW - 4
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	cO = mZ
	goto eQ
eR:
	m1 = m.G0
	cP = m1 - 16
	m.G0 = cP
	fg = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cP)+12)) = fg
	bC = fg
	cQ = cP
	goto eS
eT:
	cR = 0
	m3 = m.G1
	if m3 == 2 {
		goto e1
	}
	cS = bC
	bD = bB
	bE = 14
	bF = 20
	fi = cR
	fj = cR
e2:
	ne = m.G1
	if ne == 2 {
		goto e3
	}
	cT = cR
e4:
	nl = m.G1
	if nl == 0 {
		goto e5
	}
	bG = cS
	bH = fi
	cV = fj
e6:
	nq = m.G1
	fl = 0
	if base.B2i32(nq == fl)|base.B2i32(cT == fl) != 0 {
		goto e7
	}
	J = bG
e8:
	nt = m.G1
	nu = m.G1
	if nu != 0 {
		goto e9
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	if J&3 != 0 {
		goto y
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if bI&31 != 26 {
		goto y
	}
	if bI&127002 == 53274 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bI & -131078
	fp = bI
	fq = fn
fa:
	nw = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	fr = fp
	fs = fq
	ft = base.B2i32(nw&64 == 0)
fb:
	if ft != 0 {
		goto fc
	}
	fu = 1
fd:
	if fu != 0 {
		goto fe
	}
ff:
	nz = m.G1
	if nz == 0 {
		goto fg
	}
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	nJ = m.G1
	if nJ == 1 {
		fC = bB
		fD = bC
		fE = 0
		goto Z
	}
	K = fA
	goto eU
e1:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 24
	m7 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(m7)))
	m8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	m9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	na = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	nc = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	nd = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cS = m8
	bD = nd
	bE = m9
	bF = na
	fi = nb
	fj = nc
	goto e2
ab:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = fz
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fy
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bH
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = cV
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 24
	fA = 0
	goto aa
e3:
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh - 4
	ni = m.G2
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	cT = nk
	goto e4
e5:
	nm = m.G0
	cU = nm - 16
	m.G0 = cU
	fk = 12
	nn = *(*int32)(unsafe.Add(a, uint32(cS+28)))
	no = *(*int32)(unsafe.Add(a, uint32(nn+fk)))
	np = *(*int32)(unsafe.Add(a, uint32(no+328)))
	bG = np
	bH = cU
	cV = cU + fk
	goto e6
e7:
	fm = 1
	m.StepsLeft = b - 1
	nr = Fn4454(m, bG, bD, bE, fm, bF, cV)
	a = m.M
	b = m.StepsLeft
	ns = m.G1
	if ns == fm {
		fw = bG
		fx = bE
		fy = bF
		fz = 0
		goto ab
	}
	J = nr
	goto e8
e9:
	fr = bE
	fs = bF
	ft = bD
	goto fb
y:
	bJ = int32(uint32(fn-12) >> 2)
	cW = 127
	nv = base.B2i32(uint32(bJ) < uint32(cW))
	if uint32(bJ) < uint32(cW) {
		goto fh
	}
	fo = cW
fi:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = fo<<19 | 1610612736
	fp = nv
	fq = bJ
	goto fa
fh:
	fo = bJ
	goto fi
fc:
	fu = nt
	goto fd
fe:
	nx = m.G1
	if base.B2i32(nx == 0)|base.B2i32(cT == 1) != 0 {
		goto fj
	}
fk:
	goto ff
fj:
	m.StepsLeft = b - 1
	Fn4455(m, J)
	a = m.M
	b = m.StepsLeft
	fv = 1
	ny = m.G1
	if ny == fv {
		fw = J
		fx = fr
		fy = fs
		fz = fv
		goto ab
	}
	goto fk
fg:
	m.G0 = bH + 16
	fA = J
	goto aa
eV:
	*(*int64)(unsafe.Add(a, uint32(K+12))) = 12884901889
	cX = base.B2i32(K == 0)
	goto eW
eX:
	if cX != 0 {
		goto k
	}
	if K&3 != 0 {
		goto k
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if nM&8 != 0 {
		goto k
	}
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn8425(m, K)
	a = m.M
	b = m.StepsLeft
	fB = 1
	nO = m.G1
	if nO == fB {
		fC = K
		fD = cX
		fE = fB
		goto Z
	}
	goto k
e0:
	m.G0 = cQ + 16
	fF = K
	goto Y
b4:
	m.StepsLeft = b - 1
	n1 = Fn3498(m, p, bK)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		i = bK
		j = c
		k = p
		l = aD
		n = s
		o = 17
		goto a
	}
	bL = n1
	goto b5
b6:
	m.StepsLeft = b - 1
	n4 = Fn3491(m, c, bL)
	a = m.M
	b = m.StepsLeft
	n5 = m.G1
	if n5 == 1 {
		i = bL
		j = c
		k = p
		l = aD
		n = s
		o = 18
		goto a
	}
	cZ = n4
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	am = 2
	fG = E | p&1
	if fG != 0 {
		aE = U
		bN = fG
		aF = p
		an = am
		goto q
	}
	if p == 0 {
		w = am
		goto b
	}
	if p&2 != 0 {
		w = am
		goto b
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(p)))
	fH = base.B2i32(n8&31 != 10)
	if fH == 0 {
		aE = U
		bN = fH
		aF = p
		an = am
		goto q
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(p)))
	fI = n9&31 - 4
	switch fI {
	case 0, 11:
		aE = U
		bN = fI
		aF = p
		an = am
		goto q
	default:
		w = am
		goto b
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	fM = 2
	fN = 1
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aF
	c0 = O + 8
	goto cc
cd:
	m.StepsLeft = b - 1
	od = Fn3519(m, an, c0, aE)
	a = m.M
	b = m.StepsLeft
	oe = m.G1
	if oe == 1 {
		i = aE
		j = c0
		k = aF
		l = an
		n = s
		o = 19
		goto a
	}
	fO = od
	goto ce
cf:
	m.G0 = O + 16
	m.StepsLeft = b
	return w
}
func Fn4435(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, hS, hT, hU, hV, hW, E, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, ag, eF, cU, cV, eG, eH, cW, cX, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, id, ie, ig, ih, ii, ij, ik, c6, il int32
	var im, eI, c7, in, eJ, bS, c8, c9, io, eK, eL, eM, eN, eO, eP, e int32
	var eQ, ab, au, ah, h, c, eR, av, aO, bT, aP, f, aQ, aR, aS, aT int32
	var ip, da, iq, db, ir, bU, eS, dc, eT, bV, dd, de, is, eU, aU, it int32
	var iu, iv, iw, ix, aV, iy, iz, iA, iB, iC, bW, eV, eW, eX, eY, iD int32
	var iE, iF, iG, iH, iI, iJ, bX, iK, iL, eZ, e0, e1, df, iM, iN, aW int32
	var aX, aY, bY, iO, e2, bZ, iP, e3, iQ, iR, aZ, iS, e4, aw, e5, iT int32
	var e6, b0, iU, iV, e7, iW, ax, iX, dg, iY, e8, iZ, i0, dh, i1, i2 int32
	var e9, i3, di, dj, dk, dl, i4, i5, i6, i7, i8, i9, a0, ja, jb, jc int32
	var fa, jd, d, je, fb, fc, fd, A, fe, ff, B, C, fg, fh, fi, F int32
	var H, I, g, O, J, jf, dm, jg, jh, ji, fj, dn, P, b1, b2, jj int32
	var fk, fl, aa, ay, jk, jl, fm, do, jm, fn, jn, jo, jp, jq, jr, fo int32
	var js, jt, b3, dp, ju, jv, jw, jx, jy, jz, jA, fp, jB, jC, jD, fq int32
	var fr, dq, fs, ft, dr, jE, fu, jF, jG, fv, jH, jI, jJ, jK, jL, jM int32
	var jN, jO, fw, jP, jQ, jR, fx, fy, jS, az, jT, fz, jU, jV, ds, fA int32
	var a1, a2, jW, b4, jX, b5, jY, jZ, j0, j1, j2, dt, j3, j4, j5, a3 int32
	var fB, fC, j6, j7, j8, j9, ka, kb, kc, a4, kd, ke, fD, fE, ai, fF int32
	var a5, kf, kg, kh, fG, ki, kj, du, kk, b6, kl, a6, km, kn, fH, ko int32
	var b7, kp, fI, kq, b8, kr, ks, kt, dv, ku, dw, kv, kw, kx, b9, ca int32
	var cb, ky, kz, kA, kB, kC, kD, dx, kE, kF, kG, fJ, kH, dy, kI, aj int32
	var a7, fK, kJ, fL, cc, kK, fM, kL, kM, kN, kO, kP, cd, kQ, kR, kS int32
	var kT, ce, dz, dA, fN, kU, kV, kW, kX, kY, kZ, k0, fO, k1, k2, dB int32
	var k3, fP, dC, k4, k5, fQ, k6, k7, k8, k9, la, lb, lc, cf, ld, le int32
	var lf, fR, lg, cg, lh, ac, ch, ad, li, lj, a8, lk, fS, ll, lm, ln int32
	var dD, lo, aA, lp, a9, lq, dE, lr, ls, lt, lu, lv, ba, lw, lx, ly int32
	var lz, lA, ci, dF, dG, dH, dI, lB, lC, lD, lE, lF, lG, lH, lI, fT int32
	var fU, lJ, lK, fV, lL, lM, lN, lO, lP, lQ, lR, bb, lS, lT, lU, fW int32
	var lV, dJ, lW, cj, lX, dK, lY, lZ, l1, l2, l3, fX, l4, l5, ck, fY int32
	var l6, l7, l8, l9, ma, mb, mc, fZ, md, f0, ak, f1, me, mf, mg, f2 int32
	var mh, mi, dL, mj, f3, mk, ml, mm, mn, mo, mp, mq, f4, mr, ms, mt int32
	var f5, mu, f6, mv, mw, cl, mx, cm, my, mz, mA, mB, mC, cn, mD, mE int32
	var mF, mG, N, f7, f8, bc, mH, mI, mJ, mK, mL, mM, mN, aB, mO, mP int32
	var f9, ga, co, dM, mQ, gb, dN, mR, gc, mS, mT, S, mU, cp, mV, cq int32
	var gd, ge, bd, dO, mW, mX, gf, mY, be, mZ, m0, m1, cr, cs, m2, m3 int32
	var m4, gg, al, aC, aD, aE, m5, m6, m7, ct, m8, m9, na, gh, nb, bf int32
	var bg, bh, bi, bj, nc, nd, ne, nf, ng, nh, cu, ni, nj, nk, gi, nl int32
	var dP, nm, dQ, am, dR, K, nn, gj, no, np, gk, dS, Q, nq, nr, bk int32
	var ns, nt, nu, nv, nw, nx, gl, ny, nz, dT, cv, nA, nB, nC, nD, nE int32
	var nF, nG, dU, nH, gm, nI, nJ, dV, nK, nL, gn, nM, gp, gq, nN, nO int32
	var nP, nQ, nR, nS, gr, nT, nU, nV, nW, nX, gs, nY, nZ, cw, n0, gt int32
	var n1, n2, n3, n4, n5, gu, n6, n7, cx, gv, n8, dW, n9, oa, ob, oc int32
	var od, oe, of, og, gw, oh, oi, dX, oj, gx, ok, ol, dY, om, on, oo int32
	var op, oq, or, gy, os, ot, ou, gz, ov, ae, ow, gA, cy, dZ, L, ox int32
	var gB, gC, cz, d0, af, oy, oz, cA, oA, aF, gD, oB, cB, d1, oC, oD int32
	var oE, oF, d2, oG, gE, gF, d3, d4, bl, oH, gG, gH, d5, cC, d6, T int32
	var oI, gI, oJ, bm, an, oK, gJ, oL, oM, cD, gK, oN, bn, cE, oO, oP int32
	var oQ, d7, bo, oR, gL, d8, oS, gM, oT, oU, gN, bp, cF, U, V, W int32
	var X, oV, oW, Y, oX, oY, oZ, aG, o0, o1, gO, bq, o2, gP, o3, o4 int32
	var o5, br, o6, o7, cG, gQ, o8, o9, pa, gR, cH, pb, gS, gT, pc, pd int32
	var d9, gU, bs, gV, pe, pf, cI, pg, ph, pi, cJ, pj, pk, pl, pm, pn int32
	var po, gW, pp, pq, bt, bu, pr, ps, pt, pu, pv, pw, px, ea, py, gX int32
	var pz, gY, gZ, pA, pB, eb, pC, cK, pD, pE, ec, pF, pG, g0, pH, g1 int32
	var pI, g2, g3, g4, pJ, pK, pL, pM, pN, pO, g5, pP, pQ, pR, ed, pS int32
	var ee, pT, ef, eg, eh, ei, ej, ek, el, em, pU, pV, cL, pW, pX, pY int32
	var en, aH, cM, bv, bw, bx, eo, by, bz, pZ, p0, g6, p1, ep, bA, bB int32
	var p2, p3, p4, eq, p5, cN, p6, p7, p8, aI, cO, bC, ao, Z, er, ap int32
	var aJ, es, bD, aq, ar, as, at, p9, et, R, bE, cP, qa, g7, bF, g8 int32
	var bG, bH, bI, qb, g9, qc, ha, qd, qe, qf, qg, qh, hb, qi, qj, cQ int32
	var eu, qk, ql, qm, qn, qo, qp, qq, hc, qr, qs, qt, hd, he, ev, hf int32
	var hg, ew, qu, hh, qv, qw, hi, qx, qy, qz, qA, qB, qC, qD, qE, hj int32
	var qF, qG, qH, hk, qI, aK, qJ, qK, qL, ex, qM, hl, hm, hn, ho, hp int32
	var qN, hq, qO, hr, hs, bJ, bK, aL, bL, bM, qP, aM, bN, aN, bO, bP int32
	var qQ, qR, ht, qS, ey, bQ, bR, qT, qU, qV, cR, qW, qX, qY, qZ, hu int32
	var hv, hw, hx, ez, hy, eA, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int32
	var q0, cS, q1, q2, q3, q4, q5, eB, q6, q7, q8, cT, eC, hJ, q9, ra int32
	var rb, rc, rd, re, rf, hK, rg, rh, eD, ri, hL, hM, rj, rk, hN, rl int32
	var rm, rn, ro, rp, rq, rr, eE, rs, rt, ru, hO, rv, hP, hQ, hR, rw int32
	var i, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var z, rx, ry, rz, rA, rB, rC, G, rD, rE, rF int32
	_ = nL
	D = 0
	hS = m.G1
	if hS == 2 {
		goto I
	}
	ag = l0
	eF = D
	cU = D
	cV = D
	eG = D
	eH = D
	cW = D
	cX = D
	cY = D
	cZ = D
	c0 = D
	c1 = D
	c2 = D
	c3 = D
	c4 = D
	c5 = D
J:
	id = m.G1
	if id == 2 {
		goto K
	}
	c6 = D
L:
	il = m.G1
	if il == 0 {
		goto M
	}
	bS = eF
	c8 = eG
	c9 = eH
N:
	io = m.G1
	if io == 0 {
		goto O
	}
	eL = cU
	eM = cV
	eN = cX
	eO = cY
	eP = c1
P:
	e = ag
	eQ = bS
	ab = eL
	au = eM
	ah = c8
	h = c6
	c = c9
	eR = cW
	av = eN
	aO = eO
	bT = cZ
	aP = c0
	f = eP
	aQ = c2
	aR = c3
	aS = c4
	aT = c5
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ip = m.G1
	if ip != 0 {
		goto R
	}
	da = ah & 8192
S:
	iq = m.G1
	if iq == 0 {
		goto T
	}
	bV = da
	dd = eR
	de = bT
U:
	is = m.G1
	eU = 0
	if base.B2i32(is == eU)|base.B2i32(h == eU) != 0 {
		goto V
	}
	d = ah
W:
	je = m.G1
	if je == 0 {
		goto X
	}
	fd = bV
	A = de
	fe = aP
	ff = aQ
	B = aS
	C = aT
Y:
	fg = fd
	fh = ab
	fi = au
	F = dd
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
	b1 = fh
	b2 = fi
ab:
	jj = m.G1
	if jj == 0 {
		goto ac
	}
	aa = b1
	ay = b2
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
	do = ay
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
	fA = do
al:
	a1 = az
	a2 = fA
j:
	jW = m.G1
	if jW != 0 {
		goto am
	}
	b4 = c + 24
an:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(h == 2) != 0 {
		goto ao
	}
	dy = b4
ap:
	kI = m.G1
	if kI == 0 {
		dQ = dy
		am = a1
		dR = a2
		K = O
		goto k
	}
	aj = dy
	a7 = a1
	fK = a2
aq:
	kJ = m.G1
	if kJ == 0 {
		goto ar
	}
	cc = fK
as:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(h == 3) != 0 {
		goto at
	}
	cg = aj
au:
	lh = m.G1
	if lh == 0 {
		goto av
	}
	ac = cg
	ch = a7
	ad = cc
e:
	li = m.G1
	if li == 0 {
		goto aw
	}
	a8 = ch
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
	dJ = ac
aF:
	lW = m.G1
	if lW == 0 {
		goto aG
	}
	cj = dJ
aH:
	lX = m.G1
	if base.B2i32(lX == 0)|base.B2i32(h == 6) != 0 {
		goto aI
	}
	f6 = cj
aJ:
	mv = m.G1
	if mv == 0 {
		goto aK
	}
	cl = f6
aL:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(h == 7) != 0 {
		goto aM
	}
	dP = cl
aN:
	nm = m.G1
	if nm == 0 {
		goto aO
	}
aP:
	dQ = dP
	am = aA
	dR = ad
	K = a9
k:
	nn = m.G1
	if nn == 0 {
		goto aQ
	}
	dS = dQ
	Q = dR
aR:
	nq = m.G1
	if nq == 0 {
		goto aS
	}
	bk = dS
aT:
	ns = m.G1
	if base.B2i32(ns == 0)|base.B2i32(h == 8) != 0 {
		goto aU
	}
aV:
	nX = m.G1
	if nX == 0 {
		bp = bk
		cF = am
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
	cw = gs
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
	cy = cw
	dZ = H
	L = I
a2:
	ox = m.G1
	if cy != 0 {
		goto a3
	}
	gB = 1
a4:
	if gB == 0 {
		d5 = cy
		cC = am
		d6 = F
		T = dZ
		goto l
	}
	gC = cy
	cz = am
	d0 = F
	af = dZ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oy = m.G1
	if oy == 0 {
		goto a6
	}
	cA = gC
a7:
	oA = m.G1
	if oA|cA == 0 {
		goto a8
	}
	oD = m.G1
	if base.B2i32(oD == 0)|base.B2i32(h == 10) != 0 {
		goto a9
	}
	d2 = cA
ba:
	oG = m.G1
	if oG != 0 {
		goto bb
	}
	gE = d2 + af
bc:
	gF = d2
	d3 = cz
	d4 = d0
	bl = gE
bd:
	oH = m.G1
	if oH == 0 {
		goto be
	}
	gH = gF
bf:
	d5 = gH
	cC = d3
	d6 = d4
	T = bl
l:
	oI = m.G1
	if oI == 0 {
		goto bg
	}
	bm = d5
	an = d6
bh:
	oK = m.G1
	if oK == 0 {
		goto bi
	}
	bn = bm
	cE = cC
bj:
	oO = m.G1
	if base.B2i32(oO == 0)|base.B2i32(h == 11) != 0 {
		goto bk
	}
bl:
	oQ = m.G1
	if oQ == 0 {
		bp = bn
		cF = cE
		U = an
		V = T
		W = L
		X = ae
		goto f
	}
	d7 = bn
	bo = cE
m:
	oR = m.G1
	if oR == 0 {
		goto bm
	}
	d8 = d7
bn:
	oS = m.G1
	if base.B2i32(oS == 0)|base.B2i32(h == 12) != 0 {
		goto bo
	}
	gN = d8
bp:
	bp = gN
	cF = bo
	U = an
	V = T
	W = L
	X = ae
f:
	oV = m.G1
	if oV == 0 {
		goto bq
	}
	Y = cF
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
	cI = gV
bB:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(h == 16) != 0 {
		goto bC
	}
	cJ = cI
bD:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(h == 17) != 0 {
		goto bE
	}
	ee = bs
bF:
	pT = m.G1
	if pT == 0 {
		goto bG
	}
	ef = ee
	eg = Y
	eh = cJ
	ei = U
	ej = V
	ek = W
	el = K
	em = X
bH:
	pU = m.G1
	if pU == 0 {
		goto bI
	}
	cL = e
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
	en = cL
	aH = ef
	cM = eg
	bv = eh
	bw = ei
	bx = ej
	eo = ek
	by = el
	bz = em
n:
	pZ = m.G1
	if pZ == 0 {
		goto bN
	}
	ep = en
	bA = cM
	bB = eo
bO:
	p2 = m.G1
	if base.B2i32(p2 == 0)|base.B2i32(h == 19) != 0 {
		goto bP
	}
	eq = ep
bQ:
	p5 = m.G1
	if p5 == 0 {
		goto bR
	}
	cN = eq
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
	aI = cN
	cO = aH
	bC = bA
	ao = bv
	Z = d
	er = bw
	ap = bx
	aJ = bB
	es = A
	bD = g
	aq = by
	ar = bz
	as = B
	at = C
o:
	p9 = m.G1
	if p9 == 0 {
		goto bW
	}
	R = cO
	bE = er
	cP = es
bX:
	qa = m.G1
	if qa == 0 {
		goto bY
	}
	bG = bE
	bH = cP
	bI = bD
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
	hp = bH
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
	bL = hp
	bM = bI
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
	ey = aI
	bQ = bC
	bR = aJ
b8:
	qT = m.G1
	if base.B2i32(qT == 0)|base.B2i32(h == 22) != 0 {
		goto b9
	}
	cR = ey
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
	hu = cR
	hv = aM
	hw = bQ
	hx = ao
	ez = bN
	hy = h
	eA = c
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
	hP = ez
ci:
	hQ = hP
	hR = eA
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
	eF = ic
	cU = hY
	cV = hZ
	eG = h0
	eH = h1
	cW = h2
	cX = h4
	cY = h3
	cZ = h5
	c0 = h6
	c1 = h7
	c2 = h8
	c3 = ib
	c4 = h9
	c5 = ia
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
	*(*int32)(unsafe.Add(a, uint32(G)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = t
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
	c6 = ik
	goto L
M:
	im = m.G0
	eI = im - 32
	m.G0 = eI
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if c7&8192 != 0 {
		goto cl
	}
	in = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	eJ = in
cm:
	bS = base.B2i32(eJ == 0)
	c8 = c7
	c9 = eI
	goto N
cl:
	eJ = int32(uint32(c7)>>15) & 127
	goto cm
O:
	if bS != 0 {
		hu = ag
		hv = bS
		hw = cU
		hx = cV
		ez = c8
		hy = c6
		eA = c9
		hz = cW
		hA = cX
		hB = cY
		hC = cZ
		hD = c0
		hE = c1
		hF = c2
		hG = c3
		hH = c4
		hI = c5
		goto cg
	}
	eK = 0
	eL = eK
	eM = ag + 20
	eN = 1
	eO = eK
	eP = ag + 12
	goto P
R:
	da = eQ
	goto S
T:
	if da == 0 {
		goto cn
	}
	bU = int32(uint32(ah)>>15) & 127
	eS = base.B2i32(uint32(ab) < uint32(bU))
	if uint32(ab) < uint32(bU) {
		aI = e
		cO = f
		bC = ab
		ao = au
		Z = ah
		er = bU
		ap = av
		aJ = aO
		es = eS
		bD = aP
		aq = aQ
		ar = aR
		as = aS
		at = aT
		goto o
	}
	dc = bU
	eT = eS
co:
	bV = dc + av - 1
	dd = dc
	de = eT
	goto U
cn:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if db <= ab {
		dc = db
		eT = bT
		goto co
	}
	ir = *(*int32)(unsafe.Add(a, uint32(au)))
	aI = e
	cO = ir
	bC = ab
	ao = au
	Z = ah
	er = db
	ap = av
	aJ = aO
	es = bT
	bD = aP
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
	eV = aU
	eW = aU
	eX = aU
	eY = aU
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
	aW = eV
	aX = eW
	aY = eX
	bY = eY
cu:
	iO = m.G1
	if iO == 0 {
		goto cv
	}
	bZ = bW
cw:
	iP = m.G1
	e3 = 0
	if base.B2i32(iP == e3)|base.B2i32(bX == e3) != 0 {
		goto cx
	}
	aZ = aW
cy:
	iS = m.G1
	if iS == 0 {
		goto cz
	}
	aw = bZ
	e5 = aZ
cA:
	iT = m.G1
	if iT == 0 {
		goto cB
	}
	b0 = e5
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
	dg = aX
cG:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(bX == 2) != 0 {
		goto cH
	}
	dh = aw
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
		p = dd
		q = av
		r = aO
		s = de
		t = aP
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
	eV = iC
	eW = iz
	eX = iA
	eY = iB
	goto cq
h:
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = dl
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + 4
	i9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = di
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dk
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
	eZ = iL - 16
	m.G0 = eZ
	e0 = bW + 17
	e1 = 24
	if uint32(e1) < uint32(e0) {
		goto cN
	}
	df = e1
cO:
	m.StepsLeft = b - 1
	iM = Fn4573(m, df)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, _consts[13]))
	aW = base.B2i32(iM == 0)
	aX = df
	aY = eZ
	bY = iN
	goto cu
cN:
	df = e0
	goto cO
cv:
	if aW != 0 {
		aw = bW
		e5 = aW
		goto cA
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = e2
	bZ = e2
	goto cw
cx:
	m.StepsLeft = b - 1
	iQ = Fn4456(m, bZ, bY, 5, aX)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		di = bZ
		dj = aW
		dk = aX
		dl = 0
		goto h
	}
	aZ = iQ
	goto cy
cz:
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(aZ+16))) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(aZ+12))) = e4
	e9 = aZ
	goto cL
cB:
	e6 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = e6
	b0 = e6
	goto cC
cD:
	m.StepsLeft = b - 1
	iV = Fn4456(m, b0, bY, 8197, 24)
	a = m.M
	b = m.StepsLeft
	e7 = 1
	iW = m.G1
	if iW == e7 {
		di = aw
		dj = b0
		dk = aX
		dl = e7
		goto h
	}
	ax = iV
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(ax+20))) = aw
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 0
	dg = ax + 16
	goto cG
cH:
	e8 = 1
	m.StepsLeft = b - 1
	iZ = Fn4611(m, aw, e8)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == e8 {
		di = aw
		dj = ax
		dk = dg
		dl = 2
		goto h
	}
	dh = iZ
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(dg))) = dh
	i2 = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(i2)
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
	A = d + 16
	fe = fc
	ff = 1
	B = e + 20
	C = d + 12
	goto Y
aa:
	dm = *(*int32)(unsafe.Add(a, uint32(e)))
	if dm&8192 == 0 {
		goto cP
	}
	if g < int32(uint32(dm)>>15)&127 {
		fj = f
		goto r
	}
cQ:
	ji = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = ji
	hQ = d
	hR = c
	goto cj
r:
	dn = *(*int32)(unsafe.Add(a, uint32(g<<2+fj)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dn
	P = dn
	b1 = dm
	b2 = base.B2i32(dn == 0)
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
	if b2 != 0 {
		ac = P
		ch = b1
		ad = b2
		goto e
	}
	fk = P & 3
	if fk != 0 {
		ac = P
		ch = b1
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
		ch = aa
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
	do = fm
	goto ah
ai:
	fn = 0
	jn = m.G1
	if jn == 2 {
		goto cR
	}
	b3 = P
	dp = fn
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
	jD = *(*int32)(unsafe.Add(a, uint32(b3)))
	fq = 127
	fr = int32(uint32(jD)>>22) & fq
	dq = fr
	fs = base.B2i32(fr != fq)
cW:
	if fs != 0 {
		goto cX
	}
	ft = 1
cY:
	dr = 0
	jE = m.G1
	if base.B2i32(jE == dr)|base.B2i32(fp == dr) != 0 {
		goto cZ
	}
	fu = dr
c0:
	if fu != 0 {
		goto c1
	}
	fv = dq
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
		l = do
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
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
	b3 = js
	dp = jt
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
	*(*int32)(unsafe.Add(a, uint32(fw))) = b3
	*(*int32)(unsafe.Add(a, uint32(fw)+4)) = dq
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
	dq = dp
	fs = dp
	goto cW
cX:
	ft = jB
	goto cY
cZ:
	fu = ft
	goto c0
c1:
	m.StepsLeft = b - 1
	jF = Fn3562(m, b3)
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
	jI = Fn3569(m, fv)
	a = m.M
	b = m.StepsLeft
	fx = jI
	goto s
ak:
	fz = *(*int32)(unsafe.Add(a, uint32(az+12)))
	jU = base.B2i32(fz != 1)
	if fz != 1 {
		en = e
		aH = P
		cM = az
		bv = jU
		bw = F
		bx = H
		eo = I
		by = O
		bz = J
		goto n
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(az+71))))
	ds = jV & 1
	if ds != 0 {
		en = e
		aH = P
		cM = az
		bv = ds
		bw = F
		bx = H
		eo = I
		by = O
		bz = J
		goto n
	}
	fA = ds
	goto al
am:
	b4 = P
	goto an
ao:
	b5 = 0
	jY = m.G1
	if jY == 2 {
		goto c5
	}
	a3 = b4
	fB = b5
	fC = b5
c6:
	j6 = m.G1
	if j6 == 2 {
		goto c7
	}
	a4 = b5
c8:
	kd = m.G1
	if kd == 0 {
		goto c9
	}
	ai = fB
	fF = b5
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
	du = ai
de:
	kk = m.G1
	if kk == 0 {
		goto df
	}
dg:
	b6 = du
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
	b7 = b6
dl:
	kp = m.G1
	if kp == 0 {
		goto dm
	}
	b8 = b7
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
	dv = b8
dr:
	ku = m.G1
	if ku == 0 {
		goto ds
	}
	dw = dv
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
		j = b4
		k = a1
		l = a2
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 2
		goto a
	}
	dy = fJ
	goto ap
c5:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 12
	j2 = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(dt)))
	j4 = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	a3 = j3
	fB = j4
	fC = j5
	goto c6
c:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = cb
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = b9
	*(*int32)(unsafe.Add(a, uint32(dx)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(dx)+8)) = a5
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
		b6 = ai
		goto dh
	}
u:
	goto dc
dd:
	m.StepsLeft = b - 1
	ki = Fn6088(m, ai, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		b9 = a3
		ca = ai
		cb = 0
		goto c
	}
	du = ki
	goto de
df:
	*(*int32)(unsafe.Add(a, uint32(a3))) = du
	goto dg
di:
	a6 = a3
	goto dj
dk:
	m.StepsLeft = b - 1
	kn = Fn7608(m, b6, a6)
	a = m.M
	b = m.StepsLeft
	fH = 1
	ko = m.G1
	if ko == fH {
		b9 = a6
		ca = b6
		cb = fH
		goto c
	}
	b7 = kn
	goto dl
dm:
	if b7 != 0 {
		dv = b7
		goto dr
	}
	fI = *(*int32)(unsafe.Add(a, _consts[21]))
	kq = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	if kq != 0 {
		dw = fI
		goto dt
	}
	b8 = fI
	goto dn
do:
	m.StepsLeft = b - 1
	Fn3987(m, b8, 16867822, 0)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		b9 = a6
		ca = b8
		cb = 2
		goto c
	}
	goto dp
dq:
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	m.G0 = a5 + 16
	fJ = dv
	goto t
du:
	m.StepsLeft = b - 1
	Fn3987(m, dw, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		b9 = a6
		ca = dw
		cb = 3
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
		ef = aj
		eg = a7
		eh = fL
		ei = F
		ej = H
		ek = I
		el = O
		em = J
		goto bH
	}
	cc = fL
	goto as
at:
	fM = 0
	kL = m.G1
	if kL == 2 {
		goto dx
	}
	ce = 2514
	dz = e
	dA = aj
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
	dB = fN
dC:
	k3 = m.G1
	fP = 0
	if base.B2i32(k3 == fP)|base.B2i32(fO == fP) != 0 {
		goto dD
	}
	fQ = ce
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
		l = cc
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 3
		goto a
	}
	cg = fR
	goto au
dx:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 16
	kP = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	kR = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	kT = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	ce = kQ
	dz = kR
	dA = kS
	fN = kT
	goto dy
dG:
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k8))) = dC
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 4
	lc = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ce
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = dB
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
	k2 = Fn4147(m)
	a = m.M
	b = m.StepsLeft
	dB = k2
	goto dC
dD:
	dC = 0
	m.StepsLeft = b - 1
	k4 = Fn8121(m, ce, dz, dC, dA, dC, dB)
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	dQ = cg
	am = a7
	dR = cc
	K = O
	goto k
aw:
	lj = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dD = a8
dI:
	lo = m.G1
	if lo == 0 {
		goto dJ
	}
dK:
	aA = dD
	goto aB
dH:
	m.StepsLeft = b - 1
	lm = Fn7933(m, 16856430, 7)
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
		s = A
		t = g
		u = f
		v = O
		w = J
		x = B
		y = C
		z = 4
		goto a
	}
	dD = lm
	goto dI
dJ:
	*(*int32)(unsafe.Add(a, _consts[22])) = dD
	goto dK
aC:
	a9 = O
	goto aD
aE:
	dE = 0
	lr = m.G1
	if lr == 2 {
		goto dL
	}
	ci = ac
	dF = aA
	dG = dE
	dH = dE
	dI = ac
dM:
	lB = m.G1
	lC = m.G1
	if lC == 2 {
		goto dN
	}
	fT = dE
dO:
	if base.B2i32(lB == 0)|base.B2i32(fT == 0) != 0 {
		goto dP
	}
	fV = ci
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
		s = A
		t = g
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 5
		goto a
	}
	dJ = fW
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
	ci = lw
	dF = lx
	dG = ly
	dH = lz
	dI = lA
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
	*(*int32)(unsafe.Add(a, uint32(bb))) = ci
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(bb)+16)) = dI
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
	lJ = Fn8631(m, ci, dF, dG, dH, dI, fU)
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dJ
	cj = c + 28
	goto aH
aI:
	dK = 0
	lY = m.G1
	if lY == 2 {
		goto dT
	}
	ck = cj
	fY = dK
dU:
	l6 = m.G1
	if l6 == 2 {
		goto dV
	}
	fZ = dK
dW:
	md = m.G1
	if md == 0 {
		goto dX
	}
	ak = fY
	f1 = dK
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
	dL = ak
d2:
	mj = m.G1
	if mj == 0 {
		goto d3
	}
d4:
	f3 = dL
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
		j = cj
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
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
	ck = l4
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
	*(*int32)(unsafe.Add(a, uint32(f4))) = ck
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
	f0 = *(*int32)(unsafe.Add(a, uint32(ck)))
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
	mh = Fn6088(m, ak, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	mi = m.G1
	if mi == 1 {
		goto d7
	}
	dL = mh
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(ck))) = dL
	goto d4
d6:
	f5 = f3
	goto x
aK:
	mw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = mw
	goto aL
aM:
	cm = 0
	my = m.G1
	if my == 2 {
		goto d8
	}
	N = cl
	f7 = cm
	f8 = cm
	bc = cm
d9:
	mH = m.G1
	if mH == 2 {
		goto ea
	}
	aB = cm
eb:
	mO = m.G1
	if mO == 0 {
		goto ec
	}
	co = f7
	dM = f8
ed:
	mQ = m.G1
	if co != 0 {
		goto ee
	}
	gb = 1
ef:
	dN = 0
	mR = m.G1
	if base.B2i32(mR == dN)|base.B2i32(aB == dN) != 0 {
		goto eg
	}
	gc = dN
eh:
	if gc != 0 {
		goto ei
	}
	S = dM
ej:
	mU = m.G1
	if mU != 0 {
		goto ek
	}
	cp = base.B2i32(S&-3 == 0)
el:
	mV = m.G1
	if mV == 0 {
		goto em
	}
	bd = cp
	dO = bc
en:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(aB == 1) != 0 {
		goto eo
	}
	be = dO
ep:
	mZ = m.G1
	if mZ == 0 {
		goto eq
	}
	cr = bd
	cs = S
er:
	m2 = m.G1
	if base.B2i32(m2 == 0)|base.B2i32(aB == 2) != 0 {
		goto es
	}
	gg = N
et:
	al = gg
	aC = cr
	aD = cs
	aE = be
d:
	m5 = m.G1
	if base.B2i32(m5 == 0)|base.B2i32(aB == 3) != 0 {
		goto eu
	}
	ct = al
ev:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(aB == 4) != 0 {
		goto ew
	}
	gh = ct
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
		j = cl
		k = aA
		l = ad
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
		u = f
		v = a9
		w = J
		x = B
		y = C
		z = 7
		goto a
	}
	dP = gi
	goto aN
d8:
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB - 16
	mC = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(mC)))
	mD = *(*int32)(unsafe.Add(a, uint32(cn)))
	mE = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	mF = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	N = mD
	f7 = mE
	f8 = mG
	bc = mF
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
	cu = *(*int32)(unsafe.Add(a, uint32(nh)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = bf
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(cu)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = bi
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
	co = base.B2i32(ga != f9)
	dM = ga
	goto ed
ee:
	gb = mQ
	goto ef
eg:
	gc = gb
	goto eh
ei:
	m.StepsLeft = b - 1
	mS = Fn3562(m, N)
	a = m.M
	b = m.StepsLeft
	mT = m.G1
	if mT == 1 {
		bf = N
		bg = co
		bh = dM
		bi = bc
		bj = 0
		goto b
	}
	S = mS
	goto ej
ek:
	cp = co
	goto el
em:
	if cp != 0 {
		al = N
		aC = cp
		aD = S
		aE = bc
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, _consts[23]))
	if cq == S {
		al = N
		aC = cq
		aD = S
		aE = bc
		goto d
	}
	m.StepsLeft = b - 1
	gd = Fn3615(m)
	a = m.M
	b = m.StepsLeft
	ge = base.B2i32(gd == 0)
	if gd == 0 {
		al = N
		aC = cq
		aD = S
		aE = ge
		goto d
	}
	bd = cq
	dO = ge
	goto en
eo:
	m.StepsLeft = b - 1
	mX = Fn7536(m, N)
	a = m.M
	b = m.StepsLeft
	gf = 1
	mY = m.G1
	if mY == gf {
		bf = N
		bg = bd
		bh = S
		bi = dO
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
	m0 = Fn3569(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m1 = Fn3569(m, bd)
	a = m.M
	b = m.StepsLeft
	cr = m1
	cs = m0
	goto er
es:
	m.StepsLeft = b - 1
	m3 = Fn7560(m, N, cs, cr)
	a = m.M
	b = m.StepsLeft
	m4 = m.G1
	if m4 == 1 {
		bf = N
		bg = cr
		bh = cs
		bi = be
		bj = 2
		goto b
	}
	gg = m3
	goto et
eu:
	m.StepsLeft = b - 1
	m6 = Fn4278(m, al)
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
	ct = m6
	goto ev
ew:
	m.StepsLeft = b - 1
	m9 = Fn7566(m, ct)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		bf = ct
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
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dP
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
	dS = no
	Q = gk
	goto aR
ez:
	gk = A
	goto eA
aS:
	if g != 0 {
		gs = dS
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
	dT = d
	cv = bk
eC:
	nA = m.G1
	if nA == 2 {
		goto eD
	}
	dU = 0
eE:
	nH = m.G1
	gm = 0
	if base.B2i32(nH == gm)|base.B2i32(dU == gm) != 0 {
		goto eF
	}
	dV = cv
eG:
	nK = m.G1
	if base.B2i32(nK == 0)|base.B2i32(dU == 1) != 0 {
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
		s = A
		t = g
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
	dT = ny
	cv = nz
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
	*(*int32)(unsafe.Add(a, uint32(gr))) = dT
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
	dU = nG
	goto eE
eF:
	m.StepsLeft = b - 1
	nI = Fn3562(m, cv)
	a = m.M
	b = m.StepsLeft
	nJ = m.G1
	if nJ == 1 {
		gp = cv
		gq = 0
		goto B
	}
	dV = nI
	goto eG
eH:
	m.StepsLeft = b - 1
	nL = Fn3591(m, dT, dV)
	a = m.M
	b = m.StepsLeft
	gn = 1
	nM = m.G1
	if nM == gn {
		gp = dV
		gq = gn
		goto B
	}
	goto A
aX:
	nZ = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = nZ
	goto aY
aZ:
	gt = 0
	n1 = m.G1
	if n1 == 2 {
		goto eI
	}
	cx = d
	gv = gt
eJ:
	n8 = m.G1
	if n8 != 0 {
		goto eK
	}
	dW = 0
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
	dX = cx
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
		j = cw
		k = am
		l = Q
		n = d
		o = c
		p = F
		q = H
		r = I
		s = A
		t = g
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
	*(*int32)(unsafe.Add(a, uint32(gy))) = cx
	*(*int32)(unsafe.Add(a, uint32(gy)+4)) = dW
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
	cx = n6
	gv = n7
	goto eJ
eK:
	dW = gv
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
	oh = Fn3562(m, cx)
	a = m.M
	b = m.StepsLeft
	oi = m.G1
	if oi == 1 {
		goto eR
	}
	dX = oh
	goto eP
eQ:
	if dX < 0 {
		dY = dW
		goto D
	}
	gx = dX & 16777215
	ok = *(*int32)(unsafe.Add(a, _consts[24]))
	if ok <= gx {
		dY = 0
		goto D
	}
	ol = *(*int32)(unsafe.Add(a, uint32(gx<<4)+uint32(_consts[25])))
	dY = ol
D:
	gz = dY
	goto C
a1:
	gA = cw + Q
	cy = base.B2i32(uint32(gA) <= uint32(Q))
	dZ = Q
	L = gA
	goto a2
a3:
	gB = ox
	goto a4
a6:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	cA = base.B2i32(oz != 47)
	goto a7
a8:
	aF = af + 1
	gD = cz
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = base.B2i32(uint32(L) <= uint32(aF))
	if uint32(L) <= uint32(aF) {
		d5 = aF
		cC = gD
		d6 = oB
		T = af
		goto l
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	d1 = aF + 1
	oC = base.B2i32(cB == 47)
	if cB == 47 {
		aF = d1
		gD = cB
		goto eS
	}
	gF = d1
	d3 = cB
	d4 = oC
	bl = d1 - 1
	goto bd
a9:
	m.StepsLeft = b - 1
	oE = Fn3602(m, af, L, ae)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
		i = e
		j = cA
		k = cz
		l = Q
		n = d
		o = c
		p = d0
		q = af
		r = L
		s = A
		t = g
		u = f
		v = K
		w = ae
		x = B
		y = C
		z = 10
		goto a
	}
	d2 = oE
	goto ba
bb:
	gE = af
	goto bc
be:
	gG = base.B2i32(uint32(bl) < uint32(L))
	if uint32(bl) < uint32(L) {
		gC = gG
		cz = d3
		d0 = d4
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
		d7 = bm
		bo = cC
		goto m
	}
	gJ = bm + 16
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+1)))
	if oL&32 != 0 {
		goto eT
	}
	cD = gJ
eU:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	oN = base.B2i32(gK != 47)
	if gK != 47 {
		d7 = oN
		bo = cD
		goto m
	}
	bn = T - Q
	cE = cD
	goto bj
eT:
	oM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	cD = oM
	goto eU
bk:
	m.StepsLeft = b - 1
	Fn7555(m, d, bn)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == 1 {
		i = e
		j = bn
		k = cE
		l = Q
		n = d
		o = c
		p = an
		q = T
		r = L
		s = A
		t = g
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
		cF = bo
		U = an
		V = T
		W = L
		X = ae
		goto f
	}
	d8 = gL
	goto bn
bo:
	gM = 1
	m.StepsLeft = b - 1
	oT = Fn7559(m, d, 16951859, gM)
	a = m.M
	b = m.StepsLeft
	oU = m.G1
	if oU == gM {
		i = e
		j = d8
		k = bo
		l = Q
		n = d
		o = c
		p = an
		q = T
		r = L
		s = A
		t = g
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
	oY = Fn3594(m, d, Y)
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
		s = A
		t = g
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
	cG = base.B2i32(br != 2)
e0:
	if cG != 0 {
		goto e1
	}
	gQ = 1
e2:
	if gQ != 0 {
		goto e3
	}
	cH = br
e4:
	pb = m.G1
	if pb != 0 {
		goto e5
	}
	gS = 0
	if cH < gS {
		d9 = gS
		goto E
	}
	gT = cH & 16777215
	pc = *(*int32)(unsafe.Add(a, _consts[24]))
	if pc <= gT {
		d9 = 0
		goto E
	}
	pd = *(*int32)(unsafe.Add(a, uint32(gT<<4)+uint32(_consts[25])))
	d9 = pd
E:
	gU = d9
e6:
	bs = gU
	gV = cG
	goto bz
eX:
	m.StepsLeft = b - 1
	o4 = Fn3562(m, d)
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
		s = A
		t = g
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
	cG = bq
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
	cH = gR
	goto e4
e7:
	m.StepsLeft = b - 1
	o9 = Fn3562(m, Y)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		i = e
		j = br
		k = Y
		l = cG
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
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
	gU = cH
	goto e6
bA:
	pf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cI = pf
	goto bB
bC:
	m.StepsLeft = b - 1
	ph = Fn7627(m, d, cI)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		i = e
		j = bs
		k = Y
		l = cI
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 16
		goto a
	}
	cJ = ph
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
	ea = 0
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
	cK = bt
fg:
	pD = m.G1
	if pD == 0 {
		goto fh
	}
	ec = bu
fi:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(ea == 1) != 0 {
		goto fj
	}
	g1 = cK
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
		l = cJ
		n = d
		o = c
		p = U
		q = V
		r = W
		s = A
		t = g
		u = f
		v = K
		w = X
		x = B
		y = C
		z = 17
		goto a
	}
	ee = ed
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
	ed = 0
	goto i
fb:
	ps = m.G2
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(ps))) = pu - 4
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	ea = px
	goto fc
fd:
	gX = py
	goto fe
ff:
	pz = m.G1
	gY = 0
	if base.B2i32(pz == gY)|base.B2i32(ea == gY) != 0 {
		goto fm
	}
	eb = bt
fn:
	pC = m.G1
	if pC == 0 {
		goto fo
	}
	cK = eb
	goto fg
fm:
	gZ = 0
	m.StepsLeft = b - 1
	pA = Fn3591(m, bt, gZ)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		g2 = bt
		g3 = bu
		g4 = gZ
		goto F
	}
	eb = pA
	goto fn
fo:
	ed = eb
	goto i
fh:
	pE = *(*int32)(unsafe.Add(a, uint32(bu+68)))
	ec = pE & 16777215
	goto fi
fj:
	m.StepsLeft = b - 1
	pG = Fn3591(m, cK, ec)
	a = m.M
	b = m.StepsLeft
	g0 = 1
	pH = m.G1
	if pH == g0 {
		g2 = cK
		g3 = ec
		g4 = g0
		goto F
	}
	g1 = pG
	goto fk
fl:
	ed = g1
	goto i
bG:
	fg = ee
	fh = Y
	fi = cJ
	F = U
	H = V
	I = W
	g = g + 1
	O = K
	J = X
	goto Z
bI:
	pV = *(*int32)(unsafe.Add(a, _consts[21]))
	cL = pV
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3987(m, cL, 16781233, 0)
	a = m.M
	b = m.StepsLeft
	pX = m.G1
	if pX == 1 {
		i = cL
		j = ef
		k = eg
		l = eh
		n = d
		o = c
		p = ei
		q = ej
		r = ek
		s = A
		t = g
		u = f
		v = el
		w = em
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
	p0 = *(*int32)(unsafe.Add(a, _consts[26]))
	g6 = cM + 4
	p1 = *(*int32)(unsafe.Add(a, uint32(g6)))
	ep = g6
	bA = p1
	bB = p0
	goto bO
bP:
	m.StepsLeft = b - 1
	p3 = Fn7654(m, aH)
	a = m.M
	b = m.StepsLeft
	p4 = m.G1
	if p4 == 1 {
		i = ep
		j = aH
		k = bA
		l = bv
		n = d
		o = c
		p = bw
		q = bx
		r = bB
		s = A
		t = g
		u = f
		v = by
		w = bz
		x = B
		y = C
		z = 19
		goto a
	}
	eq = p3
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bA
	cN = c + 16
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3987(m, bB, 16996214, cN)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		i = cN
		j = aH
		k = bA
		l = bv
		n = d
		o = c
		p = bw
		q = bx
		r = bB
		s = A
		t = g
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
	et = *(*int32)(unsafe.Add(a, uint32(cO+aJ)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = et
	R = et
	bE = 10
	cP = base.B2i32(et == 0)
	goto bX
bY:
	if cP != 0 {
		bJ = R
		bK = Z
		aL = bE
		bL = cP
		bM = bD
		goto g
	}
	g7 = R & 3
	if g7 != 0 {
		bJ = R
		bK = Z
		aL = bE
		bL = g7
		bM = bD
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)))
	g8 = base.B2i32(bF&31 != 5)
	if bF&31 != 5 {
		bJ = R
		bK = Z
		aL = bE
		bL = g8
		bM = bF
		goto g
	}
	bG = base.B2i32(uint32(bF&532676608) < 12582912)
	bH = g8
	bI = bF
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
	ex = qL & 1
	if ex != 0 {
		aM = R
		bN = Z
		aN = aK
		bO = ex
		bP = bI
		goto p
	}
	qM = *(*int32)(unsafe.Add(a, uint32(aI)))
	hl = ex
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
	cQ = R
	eu = ha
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
	qt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	hd = 127
	he = int32(uint32(qt)>>22) & hd
	ev = he
	hf = base.B2i32(he != hd)
fy:
	if hf != 0 {
		goto fz
	}
	hg = 1
fA:
	ew = 0
	qu = m.G1
	if base.B2i32(qu == ew)|base.B2i32(hc == ew) != 0 {
		goto fB
	}
	hh = ew
fC:
	if hh != 0 {
		goto fD
	}
	hi = ev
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
	cQ = qi
	eu = qj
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
	*(*int32)(unsafe.Add(a, uint32(hj))) = cQ
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = ev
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
	ev = eu
	hf = eu
	goto fy
fz:
	hg = qr
	goto fA
fB:
	hh = hg
	goto fC
fD:
	m.StepsLeft = b - 1
	qv = Fn3562(m, cQ)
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
	qy = Fn3569(m, hi)
	a = m.M
	b = m.StepsLeft
	hk = qy
	goto G
fr:
	hl = bH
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
	eQ = bJ
	ab = bC + 1
	au = ao
	ah = bK
	eR = aL
	av = aL + ap
	aO = aJ + 4
	bT = bL
	aP = bM
	aQ = aq
	aR = ar
	aS = as
	aT = at
	goto Q
b7:
	qR = *(*int32)(unsafe.Add(a, _consts[26]))
	ht = aN + 4
	qS = *(*int32)(unsafe.Add(a, uint32(ht)))
	ey = ht
	bQ = qS
	bR = qR
	goto b8
b9:
	m.StepsLeft = b - 1
	qU = Fn7654(m, aM)
	a = m.M
	b = m.StepsLeft
	qV = m.G1
	if qV == 1 {
		i = ey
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
	cR = qU
	goto ca
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn3987(m, bR, 16996214, c)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		i = cR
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
	cS = 0
	q1 = m.G1
	if q1 == 2 {
		goto fH
	}
	cT = cS
	eC = cS
	hJ = cS
fI:
	q9 = m.G1
	if q9 == 2 {
		goto fJ
	}
	hK = cS
fK:
	rg = m.G1
	if rg == 0 {
		goto fL
	}
	eD = hJ
fM:
	ri = m.G1
	hL = 0
	if base.B2i32(ri == hL)|base.B2i32(hK == hL) != 0 {
		goto fN
	}
	hN = cT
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
		n = ez
		o = eA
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
	eB = *(*int32)(unsafe.Add(a, uint32(q5)))
	q6 = *(*int32)(unsafe.Add(a, uint32(eB)))
	q7 = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	q8 = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	cT = q6
	eC = q7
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
	eE = *(*int32)(unsafe.Add(a, uint32(rr)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = cT
	*(*int32)(unsafe.Add(a, uint32(eE)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(eE)+8)) = eD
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
	rh = *(*int32)(unsafe.Add(a, _consts[13]))
	eD = rh
	goto fM
fN:
	hM = 0
	m.StepsLeft = b - 1
	rj = Fn7546(m, eD, cT, eC, hM)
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
func Fn4658(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cZ, c0, c1, c2, c3, D, c4, c5, c6, c7, c8, c9, da, c, d int32
	var by, bz, J, bA, o, db, dc, dd, de, df, dg, dh, e, di, dj, bB int32
	var bC, dk, ak, aU, t, dl, dm, dn, al, do, bD, bE, dp, dq, S, dr int32
	var ds, am, dt, du, an, dv, bF, dw, ao, dx, bG, dy, dz, aV, dA, dB int32
	var ap, dC, aq, dD, dE, dF, dG, dH, dI, bH, dJ, w, dK, dL, dM, dN int32
	var dO, dP, dQ, bI, dR, bJ, dS, dT, bK, dU, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, bL, d5, d6, d7, ar, d8, as, d9, ea, bM, bN, aW int32
	var bO, bP, bQ, bR, bS, x, eb, aX, ec, at, T, ed, ee, au, ef, eg int32
	var eh, U, ei, bT, ej, ek, el, bU, em, ab, bV, en, bW, bX, eo, av int32
	var ac, ep, bY, aY, eq, er, es, aw, et, bZ, aZ, eu, a0, ev, ew, V int32
	var W, ex, ey, ez, eA, eB, eC, a1, E, F, eD, eE, ad, eF, eG, eH int32
	var ax, eI, b0, b1, a2, eJ, eK, eL, b2, b3, a3, eM, eN, ay, eO, az int32
	var eP, eQ, eR, eS, eT, eU, b4, eV, y, eW, eX, eY, eZ, e0, e1, e2 int32
	var b5, e3, b6, e4, e5, b7, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, b8, fh, fi, fj, aA, fk, aB, fl, fm, b9, ca, a4, cb, cc, cd int32
	var ce, cf, a5, fn, a6, p, a7, fo, fp, fq, ae, fr, X, fs, cg, ch int32
	var ci, cj, a8, ft, fu, fv, ck, a9, fw, z, fx, fy, fz, af, fA, Y int32
	var fB, cl, cm, cn, co, ba, fC, fD, fE, cp, bb, aC, fF, A, fG, fH int32
	var fI, ag, fJ, Z, fK, cq, cr, cs, ct, bc, fL, fM, fN, cu, bd, aD int32
	var fO, B, fP, fQ, fR, ah, fS, v, fT, cv, cw, cx, cy, be, fU, fV int32
	var fW, cz, bf, aE, fX, u, fY, fZ, f0, G, f1, cA, cB, cC, cD, cE int32
	var bg, f2, f3, f4, bh, f5, aa, q, r, s, f6, f7, cF, f8, aF, cG int32
	var cH, f9, ga, gb, gc, gd, ge, cI, gf, aG, aH, gg, aI, gh, gi, gj int32
	var gk, gl, cJ, gm, cK, gn, aJ, aK, gp, aL, gq, gr, gs, gt, gu, cL int32
	var gv, cM, gw, aM, aN, gx, aO, gy, gz, gA, gB, gC, cN, gD, cO, gE int32
	var aP, aQ, gF, aR, gG, gH, gI, gJ, gK, ai, gL, cP, gM, bi, bj, gN int32
	var gO, K, L, N, O, P, gP, gQ, bk, bl, bm, bn, bo, gR, bp, gS int32
	var cQ, gT, gU, f, g, h, i, j, k, gV, gW, gX, gY, gZ, g0, H int32
	var g1, g2, g3 int32
	var g4, Q, g5, bq, aj, g6, br, g7, bs, cR, cS, cT, aS, g8, bt, cU int64
	var C, I, g9, bu, n, ha, bv, hb, bw, cV, cW, cX, aT, hc, cY, bx int64
	var l int64
	_, _, _, _, _ = ga, gi, gr, gz, gH
	R = 0
	cZ = m.G1
	if cZ == 2 {
		goto u
	}
	c = l0
	d = l1
	by = R
	bz = R
	J = R
	bA = R
	o = R
	Q = 0
v:
	db = m.G1
	if db == 2 {
		goto w
	}
	e = R
x:
	di = m.G1
	if di == 0 {
		goto y
	}
	ak = by
	aU = bz
	t = bA
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
	al = aU
B:
	do = m.G1
	bD = 0
	if base.B2i32(do == bD)|base.B2i32(e == bD) != 0 {
		goto C
	}
	S = al
D:
	dr = m.G1
	if dr == 0 {
		goto E
	}
	am = ak
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	an = am
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	ao = an
J:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
	bq = Q
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
N:
	aV = ao
	aj = bq
g:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	ap = aV
P:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
	aq = ap
R:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	as = aq
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	bO = as
	bP = S
	bQ = J
	cU = aj
V:
	bR = bO
	bS = bP
	x = bQ
	C = cU
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	at = bR
	T = bS
Y:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	au = at
aa:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 3) != 0 {
		goto ab
	}
	U = au
ac:
	ei = m.G1
	if U != 0 {
		goto ad
	}
	bT = 1
ae:
	if bT == 0 {
		V = U
		W = T
		goto h
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 4) != 0 {
		goto af
	}
ag:
	el = m.G1
	if el == 0 {
		a1 = U
		E = T
		F = x
		I = C
		goto i
	}
	bU = U
ah:
	em = m.G1
	if em == 0 {
		goto ai
	}
	av = bU
	ac = T
aj:
	ep = m.G1
	if av != 0 {
		goto ak
	}
	bY = 1
al:
	if bY != 0 {
		goto am
	}
	a0 = av
an:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 6) != 0 {
		goto ao
	}
ap:
	V = a0
	W = ac
h:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
ar:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
at:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
av:
	a1 = V
	E = W
	F = x
	I = C
i:
	eD = m.G1
	if eD == 0 {
		goto aw
	}
	ad = a1
ax:
	eF = m.G1
	if eF == 0 {
		goto ay
	}
	ax = ad
az:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	a2 = ax
aB:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
	bu = I
aD:
	eL = m.G1
	if eL == 0 {
		goto aE
	}
	b3 = a2
aF:
	a3 = b3
	n = bu
j:
	eM = m.G1
	if eM == 0 {
		goto aG
	}
	ay = a3
aH:
	eO = m.G1
	if eO == 0 {
		goto aI
	}
	az = ay
aJ:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
	aB = az
aL:
	fl = m.G1
	if fl == 0 {
		goto aM
	}
	cb = aB
	cc = E
	cd = F
aN:
	ce = cb
	cf = cc
	a5 = cd
aO:
	fn = m.G1
	if fn == 0 {
		goto aP
	}
	p = ce
	a7 = cf
aQ:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 12) != 0 {
		goto aR
	}
	ae = a7
aS:
	fr = m.G1
	if fr != 0 {
		goto aT
	}
	X = base.B2i32(d != p)
aU:
	fs = m.G1
	if fs == 0 {
		goto aV
	}
	a8 = ae
aW:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 13) != 0 {
		goto aX
	}
	ck = a8
aY:
	a9 = ck
k:
	fw = m.G1
	if fw != 0 {
		goto aZ
	}
	z = c + 112
a0:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(e == 14) != 0 {
		goto a1
	}
	af = X
a2:
	fA = m.G1
	if fA != 0 {
		goto a3
	}
	Y = base.B2i32(d != z)
a4:
	fB = m.G1
	if fB == 0 {
		goto a5
	}
	ba = af
a6:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 15) != 0 {
		goto a7
	}
	cp = z
a8:
	bb = cp
	aC = ba
l:
	fF = m.G1
	if fF != 0 {
		goto a9
	}
	A = c + 200
ba:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 16) != 0 {
		goto bb
	}
	ag = aC
bc:
	fJ = m.G1
	if fJ != 0 {
		goto bd
	}
	Z = base.B2i32(d != A)
be:
	fK = m.G1
	if fK == 0 {
		goto bf
	}
	bc = ag
bg:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(e == 17) != 0 {
		goto bh
	}
	cu = A
bi:
	bd = cu
	aD = bc
m:
	fO = m.G1
	if fO != 0 {
		goto bj
	}
	B = c + 288
bk:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 18) != 0 {
		goto bl
	}
	ah = aD
bm:
	fS = m.G1
	if fS != 0 {
		goto bn
	}
	v = base.B2i32(d != B)
bo:
	fT = m.G1
	if fT == 0 {
		goto bp
	}
	be = ah
bq:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 19) != 0 {
		goto br
	}
	cz = B
bs:
	bf = cz
	aE = be
n:
	fX = m.G1
	if fX != 0 {
		goto bt
	}
	u = c + 376
bu:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 20) != 0 {
		goto bv
	}
	G = aE
bw:
	f1 = m.G1
	if f1 == 0 {
		goto bx
	}
	bg = d
by:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(e == 21) != 0 {
		goto bz
	}
	bh = bg
bA:
	f5 = m.G1
	if f5 == 0 {
		K = bh
		L = p
		N = u
		O = G
		P = v
		goto b
	}
	aa = bh
	q = u
	r = G
	s = v
c:
	f6 = m.G1
	f7 = m.G1
	if f7 != 0 {
		goto bB
	}
	cF = c + 88
	f8 = *(*int32)(unsafe.Add(a, uint32(cF)))
	aF = cF
	cG = base.B2i32(f8 == 0)
bC:
	if cG != 0 {
		goto bD
	}
	cH = 1
bE:
	if cH != 0 {
		goto o
	}
bF:
	ge = m.G1
	if ge == 0 {
		goto bG
	}
	aG = aF
	aH = p
bH:
	gg = m.G1
	if gg == 0 {
		goto bI
	}
	aI = aH
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(e == 23) != 0 {
		goto bJ
	}
bK:
	gk = m.G1
	if gk == 0 {
		goto bL
	}
bM:
	cJ = aI
bN:
	gm = m.G1
	if gm == 0 {
		goto bO
	}
	aJ = aG
	aK = cJ
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	aL = aK
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 24) != 0 {
		goto bR
	}
bS:
	gt = m.G1
	if gt == 0 {
		goto bT
	}
bU:
	cL = aL
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aM = aJ
	aN = cL
bX:
	gx = m.G1
	if gx == 0 {
		goto bY
	}
	aO = aN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(e == 25) != 0 {
		goto bZ
	}
b0:
	gB = m.G1
	if gB == 0 {
		goto b1
	}
b2:
	cN = aO
b3:
	gD = m.G1
	if gD == 0 {
		goto b4
	}
	aP = aM
	aQ = cN
b5:
	gF = m.G1
	if gF == 0 {
		goto b6
	}
	aR = aQ
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 26) != 0 {
		goto b7
	}
b8:
	gJ = m.G1
	if gJ == 0 {
		goto b9
	}
ca:
	ai = aR
cb:
	gL = m.G1
	if gL == 0 {
		goto cc
	}
	bj = aP
cd:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(e == 27) != 0 {
		goto ce
	}
cf:
	K = bj
	L = ai
	N = q
	O = r
	P = s
b:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(e == 28) != 0 {
		goto cg
	}
ch:
	bk = K
	bl = L
	bm = N
	bn = O
	bo = P
	bx = n
t:
	gR = m.G1
	if gR != 0 {
		goto ci
	}
	bp = t + 12
cj:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 29) != 0 {
		goto ck
	}
f:
	gU = m.G1
	if gU == 0 {
		goto cl
	}
cm:
	m.StepsLeft = b
	return
u:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 36
	c3 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	g4 = *(*int64)(unsafe.Add(a, uint32(D)+28))
	da = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = c4
	d = da
	by = c5
	bz = c6
	J = c7
	bA = c8
	o = c9
	Q = g4
	goto v
a:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = k
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(H)+28)) = l
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 36
	m.StepsLeft = b
	return
w:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	e = dh
	goto x
y:
	dj = m.G0
	bB = dj - 48
	m.G0 = bB
	bC = c + 1400
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ak = bC
	aU = dk
	t = bB
	goto z
A:
	if aU == 0 {
		goto cn
	}
co:
	al = t + 12
	goto B
cn:
	dm = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if dm != 0 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if dn == 0 {
		goto f
	}
	goto co
C:
	bE = 1
	m.StepsLeft = b - 1
	dp = Fn4660(m, c, bE, al)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bE {
		f = d
		g = ak
		h = al
		i = J
		j = o
		l = Q
		k = 0
		goto a
	}
	S = dp
	goto D
E:
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	am = base.B2i32(ds != 1)
	goto F
G:
	if am != 0 {
		a1 = am
		E = S
		F = J
		I = Q
		goto i
	}
	du = *(*int32)(unsafe.Add(a, uint32(c+560)))
	an = base.B2i32(du == 0)
	goto H
I:
	if an != 0 {
		aV = an
		aj = Q
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c+572)))
	dw = base.B2i32(bF == 0)
	if bF == 0 {
		aV = dw
		aj = Q
		goto g
	}
	ao = c + 696
	goto J
K:
	m.StepsLeft = b - 1
	g5 = Fn8047(m)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dy = m.G1
	if dy == bG {
		f = d
		g = ao
		h = S
		i = J
		j = o
		l = Q
		k = bG
		goto a
	}
	bq = g5
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(ao))) = bq
	goto N
O:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	ap = base.B2i32(dB&64 == 0)
	goto P
Q:
	if ap != 0 {
		bR = ap
		bS = S
		x = J
		C = aj
		goto W
	}
	aq = t + 16
	goto R
S:
	dE = m.G1
	if dE == 2 {
		goto cp
	}
	w = aq
	br = 0
cq:
	dK = m.G1
	if dK == 2 {
		goto cr
	}
	bI = 0
cs:
	dR = m.G1
	if dR != 0 {
		goto ct
	}
	bJ = 0
cu:
	dS = m.G1
	if dS == 0 {
		goto cv
	}
cw:
	dT = m.G1
	bK = 0
	if base.B2i32(dT == bK)|base.B2i32(bI == bK) != 0 {
		goto cx
	}
	bs = br
cy:
	dV = m.G1
	if dV == 0 {
		goto cz
	}
cA:
	dX = m.G1
	if dX == 0 {
		goto cB
	}
cC:
	dY = m.G1
	if dY == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d8 = m.G1
	if d8 == 1 {
		f = d
		g = aq
		h = S
		i = J
		j = o
		l = aj
		k = 2
		goto a
	}
	as = ar
	goto T
cp:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	g6 = *(*int64)(unsafe.Add(a, uint32(bH)+4))
	w = dJ
	br = g6
	goto cq
cE:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = w
	*(*int64)(unsafe.Add(a, uint32(bL)+4)) = br
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	ar = 0
	goto d
cr:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bI = dQ
	goto cs
ct:
	bJ = 1
	goto cu
cv:
	switch bJ {
	case 0:
	case 1:
		goto cA
	default:
		goto cC
	}
	goto cw
cx:
	m.StepsLeft = b - 1
	g7 = Fn9668(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto cE
	}
	bs = g7
	goto cy
cz:
	cR = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = cR
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = cR
	cS = 1000000000
	cT = base.I64_div_u_s(bs, cS)
	*(*int64)(unsafe.Add(a, uint32(w))) = cT
	dW = base.I32_div_u_s(base.I32_wrap_i64(bs-cT*cS), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = base.I64_extend_i32_u(dW)
	ar = 0
	goto d
cB:
	aS = 0
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = aS
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = aS
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = aS
	*(*int64)(unsafe.Add(a, uint32(w))) = aS
	ar = 0
	goto d
cD:
	*(*int32)(unsafe.Add(a, _consts[27])) = 28
	ar = -1
	goto d
U:
	ea = *(*int32)(unsafe.Add(a, uint32(t)+24))
	g8 = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if as != 0 {
		goto cF
	}
	bt = g8
cG:
	*(*int64)(unsafe.Add(a, uint32(c+728))) = bt
	bM = c + 736
	bN = ea * 1000
	if as != 0 {
		goto cH
	}
	aW = bN
cI:
	*(*int32)(unsafe.Add(a, uint32(bM))) = aW
	bO = aW
	bP = bN
	bQ = bM
	cU = bt
	goto V
cF:
	bt = 0
	goto cG
cH:
	aW = 0
	goto cI
X:
	aX = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = aX
	ec = *(*int32)(unsafe.Add(a, uint32(d+52)))
	at = base.B2i32(ec == 0)
	T = aX
	goto Y
Z:
	if at != 0 {
		bU = at
		goto ah
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+1324)))
	au = ee
	goto aa
ab:
	m.StepsLeft = b - 1
	eg = Fn4661(m, c, au)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		f = d
		g = au
		h = T
		i = x
		j = o
		l = C
		k = 3
		goto a
	}
	U = eg
	goto ac
ad:
	bT = ei
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4662(m, c)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		f = d
		g = U
		h = T
		i = x
		j = o
		l = C
		k = 4
		goto a
	}
	goto ag
ai:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c+452))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+364))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+276))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+188))) = ab
	*(*int32)(unsafe.Add(a, uint32(c+100))) = ab
	bV = d + 12
	en = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = 1
	bX = en + bW
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c+1400))))
	av = base.B2i32(eo != bW)
	ac = bX
	goto aj
ak:
	bY = ep
	goto al
am:
	aY = av
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 5) != 0 {
		goto cK
	}
	aw = aY
cL:
	et = m.G1
	if et == 0 {
		goto cM
	}
	aZ = aw
cN:
	eu = m.G1
	if eu == 0 {
		V = aZ
		W = ac
		goto h
	}
	a0 = aZ
	goto an
cK:
	m.StepsLeft = b - 1
	er = Fn4661(m, c, 2147483647)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		f = d
		g = aY
		h = ac
		i = x
		j = o
		l = C
		k = 5
		goto a
	}
	aw = er
	goto cL
cM:
	bZ = base.B2i32(aw == 0)
	if aw == 0 {
		aY = bZ
		goto cJ
	}
	aZ = bZ
	goto cN
ao:
	m.StepsLeft = b - 1
	Fn4663(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		f = d
		g = a0
		h = ac
		i = x
		j = o
		l = C
		k = 6
		goto a
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4664(m, c)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = d
		g = V
		h = W
		i = x
		j = o
		l = C
		k = 7
		goto a
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4662(m, c)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = d
		g = V
		h = W
		i = x
		j = o
		l = C
		k = 8
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4665(m, c)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		f = d
		g = V
		h = W
		i = x
		j = o
		l = C
		k = 9
		goto a
	}
	goto av
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(d+52)))
	ad = eE
	goto ax
ay:
	if ad != 0 {
		bk = d
		bl = ad
		bm = E
		bn = F
		bo = o
		bx = I
		goto t
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if eG == 0 {
		bk = d
		bl = ad
		bm = E
		bn = F
		bo = o
		bx = I
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c+560)))
	ax = base.B2i32(eH == 0)
	goto az
aA:
	if ax != 0 {
		a3 = ax
		n = I
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+572)))
	b1 = base.B2i32(b0 == 0)
	if b0 == 0 {
		a3 = b1
		n = I
		goto j
	}
	a2 = b1
	goto aB
aC:
	m.StepsLeft = b - 1
	g9 = Fn8047(m)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		f = d
		g = a2
		h = E
		i = F
		j = o
		l = I
		k = 10
		goto a
	}
	bu = g9
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(c+664))) = 0
	b2 = c + 704
	*(*int64)(unsafe.Add(a, uint32(b2))) = bu
	b3 = b2
	goto aF
aG:
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	ay = base.B2i32(eN&64 == 0)
	goto aH
aI:
	if ay != 0 {
		ce = ay
		cf = E
		a5 = F
		goto aO
	}
	az = t + 16
	goto aJ
aK:
	eQ = m.G1
	if eQ == 2 {
		goto cO
	}
	y = az
	bv = 0
cP:
	eW = m.G1
	if eW == 2 {
		goto cQ
	}
	b5 = 0
cR:
	e3 = m.G1
	if e3 != 0 {
		goto cS
	}
	b6 = 0
cT:
	e4 = m.G1
	if e4 == 0 {
		goto cU
	}
cV:
	e5 = m.G1
	b7 = 0
	if base.B2i32(e5 == b7)|base.B2i32(b5 == b7) != 0 {
		goto cW
	}
	bw = bv
cX:
	e7 = m.G1
	if e7 == 0 {
		goto cY
	}
cZ:
	e9 = m.G1
	if e9 == 0 {
		goto c0
	}
c1:
	fa = m.G1
	if fa == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fk = m.G1
	if fk == 1 {
		f = d
		g = az
		h = E
		i = F
		j = o
		l = n
		k = 11
		goto a
	}
	aB = aA
	goto aL
cO:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(b4)))
	ha = *(*int64)(unsafe.Add(a, uint32(b4)+4))
	y = eV
	bv = ha
	goto cP
c3:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = 0
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = y
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = bv
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 12
	aA = 0
	goto e
cQ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	b5 = e2
	goto cR
cS:
	b6 = 1
	goto cT
cU:
	switch b6 {
	case 0:
	case 1:
		goto cZ
	default:
		goto c1
	}
	goto cV
cW:
	m.StepsLeft = b - 1
	hb = Fn9668(m)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto c3
	}
	bw = hb
	goto cX
cY:
	cV = 0
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = cV
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = cV
	cW = 1000000000
	cX = base.I64_div_u_s(bw, cW)
	*(*int64)(unsafe.Add(a, uint32(y))) = cX
	e8 = base.I32_div_u_s(base.I32_wrap_i64(bw-cX*cW), int32(1000))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = base.I64_extend_i32_u(e8)
	aA = 0
	goto e
c0:
	aT = 0
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = aT
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aT
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(y))) = aT
	aA = 0
	goto e
c2:
	*(*int32)(unsafe.Add(a, _consts[27])) = 28
	aA = -1
	goto e
aM:
	fm = *(*int32)(unsafe.Add(a, uint32(t)+24))
	hc = *(*int64)(unsafe.Add(a, uint32(t)+16))
	if aB != 0 {
		goto c4
	}
	cY = hc
c5:
	*(*int64)(unsafe.Add(a, uint32(c+752))) = cY
	b9 = c + 760
	ca = fm * 1000
	if aB != 0 {
		goto c6
	}
	a4 = ca
c7:
	*(*int32)(unsafe.Add(a, uint32(b9))) = a4
	cb = a4
	cc = ca
	cd = b9
	goto aN
c4:
	cY = 0
	goto c5
c6:
	a4 = 0
	goto c7
aP:
	a6 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(c+1348))) = a6
	p = c + 24
	a7 = a6
	goto aQ
aR:
	m.StepsLeft = b - 1
	fp = Fn4666(m, c, p)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = d
		g = p
		h = a7
		i = a5
		j = o
		l = n
		k = 12
		goto a
	}
	ae = fp
	goto aS
aT:
	X = a5
	goto aU
aV:
	if X != 0 {
		a9 = ae
		goto k
	}
	if ae != 0 {
		a9 = ae
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cg == 0 {
		goto c8
	}
	cj = cg
c9:
	a8 = cj
	goto aW
c8:
	ch = *(*int32)(unsafe.Add(a, uint32(c+548)))
	ci = base.B2i32(ch == 0)
	if ch == 0 {
		aa = d
		q = ci
		r = X
		s = o
		goto c
	}
	cj = ci
	goto c9
aX:
	m.StepsLeft = b - 1
	fu = Fn4659(m, c, p)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		f = d
		g = p
		h = a8
		i = X
		j = o
		l = n
		k = 13
		goto a
	}
	ck = fu
	goto aY
aZ:
	z = a9
	goto a0
a1:
	m.StepsLeft = b - 1
	fy = Fn4666(m, c, z)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		f = d
		g = p
		h = z
		i = X
		j = o
		l = n
		k = 14
		goto a
	}
	af = fy
	goto a2
a3:
	Y = o
	goto a4
a5:
	if Y != 0 {
		bb = z
		aC = af
		goto l
	}
	if af != 0 {
		bb = z
		aC = af
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cl == 0 {
		goto da
	}
	co = cl
db:
	ba = co
	goto a6
da:
	cm = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cn = base.B2i32(cm == 0)
	if cm == 0 {
		aa = d
		q = z
		r = cn
		s = Y
		goto c
	}
	co = cn
	goto db
a7:
	m.StepsLeft = b - 1
	fD = Fn4659(m, c, z)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		f = d
		g = p
		h = z
		i = ba
		j = Y
		l = n
		k = 15
		goto a
	}
	cp = fD
	goto a8
a9:
	A = bb
	goto ba
bb:
	m.StepsLeft = b - 1
	fH = Fn4666(m, c, A)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		f = d
		g = p
		h = A
		i = aC
		j = Y
		l = n
		k = 16
		goto a
	}
	ag = fH
	goto bc
bd:
	Z = Y
	goto be
bf:
	if Z != 0 {
		bd = A
		aD = ag
		goto m
	}
	if ag != 0 {
		bd = A
		aD = ag
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cq == 0 {
		goto dc
	}
	ct = cq
dd:
	bc = ct
	goto bg
dc:
	cr = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		aa = d
		q = A
		r = cs
		s = Z
		goto c
	}
	ct = cs
	goto dd
bh:
	m.StepsLeft = b - 1
	fM = Fn4659(m, c, A)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		f = d
		g = p
		h = A
		i = bc
		j = Z
		l = n
		k = 17
		goto a
	}
	cu = fM
	goto bi
bj:
	B = bd
	goto bk
bl:
	m.StepsLeft = b - 1
	fQ = Fn4666(m, c, B)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = d
		g = p
		h = B
		i = aD
		j = Z
		l = n
		k = 18
		goto a
	}
	ah = fQ
	goto bm
bn:
	v = Z
	goto bo
bp:
	if v != 0 {
		bf = B
		aE = ah
		goto n
	}
	if ah != 0 {
		bf = B
		aE = ah
		goto n
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cv == 0 {
		goto de
	}
	cy = cv
df:
	be = cy
	goto bq
de:
	cw = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cx = base.B2i32(cw == 0)
	if cw == 0 {
		aa = d
		q = B
		r = cx
		s = v
		goto c
	}
	cy = cx
	goto df
br:
	m.StepsLeft = b - 1
	fV = Fn4659(m, c, B)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		f = d
		g = p
		h = B
		i = be
		j = v
		l = n
		k = 19
		goto a
	}
	cz = fV
	goto bs
bt:
	u = bf
	goto bu
bv:
	m.StepsLeft = b - 1
	fZ = Fn4666(m, c, u)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = d
		g = p
		h = u
		i = aE
		j = v
		l = n
		k = 20
		goto a
	}
	G = fZ
	goto bw
bx:
	cA = base.B2i32(d != u)
	if d != u {
		K = cA
		L = p
		N = u
		O = G
		P = v
		goto b
	}
	if G != 0 {
		K = cA
		L = p
		N = u
		O = G
		P = v
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+464)))
	if cB == 0 {
		goto dg
	}
	cE = cB
dh:
	bg = cE
	goto by
dg:
	cC = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cD = base.B2i32(cC == 0)
	if cC == 0 {
		aa = cD
		q = u
		r = G
		s = v
		goto c
	}
	cE = cD
	goto dh
bz:
	m.StepsLeft = b - 1
	f3 = Fn4659(m, c, u)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = bg
		g = p
		h = u
		i = G
		j = v
		l = n
		k = 21
		goto a
	}
	bh = f3
	goto bA
bB:
	aF = aa
	cG = q
	goto bC
bD:
	cH = f6
	goto bE
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 22) != 0 {
		goto di
	}
dj:
	gc = m.G1
	if gc == 0 {
		goto dk
	}
dl:
	goto bF
di:
	m.StepsLeft = b - 1
	ga = Fn4666(m, c, p)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = aF
		g = p
		h = q
		i = r
		j = s
		l = n
		k = 22
		goto a
	}
	goto dj
dk:
	gd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if gd != 0 {
		goto o
	}
	goto dl
bG:
	cI = c + 176
	gf = *(*int32)(unsafe.Add(a, uint32(cI)))
	aG = cI
	aH = base.B2i32(gf == 0)
	goto bH
bI:
	if aH != 0 {
		cJ = aH
		goto bN
	}
	aI = c + 112
	goto p
bJ:
	m.StepsLeft = b - 1
	gi = Fn4666(m, c, aI)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		f = aG
		g = aI
		h = q
		i = r
		j = s
		l = n
		k = 23
		goto a
	}
	goto bK
bL:
	gl = *(*int32)(unsafe.Add(a, uint32(aG)))
	if gl != 0 {
		goto p
	}
	goto bM
bO:
	cK = c + 264
	gn = *(*int32)(unsafe.Add(a, uint32(cK)))
	aJ = cK
	aK = base.B2i32(gn == 0)
	goto bP
bQ:
	if aK != 0 {
		cL = aK
		goto bV
	}
	aL = c + 200
	goto q
bR:
	m.StepsLeft = b - 1
	gr = Fn4666(m, c, aL)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = aJ
		g = aL
		h = q
		i = r
		j = s
		l = n
		k = 24
		goto a
	}
	goto bS
bT:
	gu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if gu != 0 {
		goto q
	}
	goto bU
bW:
	cM = c + 352
	gw = *(*int32)(unsafe.Add(a, uint32(cM)))
	aM = cM
	aN = base.B2i32(gw == 0)
	goto bX
bY:
	if aN != 0 {
		cN = aN
		goto b3
	}
	aO = c + 288
	goto r
bZ:
	m.StepsLeft = b - 1
	gz = Fn4666(m, c, aO)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		f = aM
		g = aO
		h = q
		i = r
		j = s
		l = n
		k = 25
		goto a
	}
	goto b0
b1:
	gC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if gC != 0 {
		goto r
	}
	goto b2
b4:
	cO = c + 440
	gE = *(*int32)(unsafe.Add(a, uint32(cO)))
	aP = cO
	aQ = base.B2i32(gE == 0)
	goto b5
b6:
	if aQ != 0 {
		ai = aQ
		goto cb
	}
	aR = c + 376
	goto s
b7:
	m.StepsLeft = b - 1
	gH = Fn4666(m, c, aR)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		f = aP
		g = aR
		h = q
		i = r
		j = s
		l = n
		k = 26
		goto a
	}
	goto b8
b9:
	gK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if gK != 0 {
		goto s
	}
	goto ca
cc:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	gM = base.B2i32(cP&3 == 0)
	if cP&3 == 0 {
		K = gM
		L = ai
		N = q
		O = r
		P = s
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if bi != 0 {
		K = bi
		L = ai
		N = q
		O = r
		P = s
		goto b
	}
	bj = bi
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn4667(m, c)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		f = bj
		g = ai
		h = q
		i = r
		j = s
		l = n
		k = 27
		goto a
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4668(m, c)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		f = K
		g = L
		h = N
		i = O
		j = P
		l = n
		k = 28
		goto a
	}
	goto ch
ci:
	bp = bk
	goto cj
ck:
	cQ = 1
	m.StepsLeft = b - 1
	Fn4483(m, c, cQ, bp)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == cQ {
		f = bp
		g = bl
		h = bm
		i = bn
		j = bo
		l = bx
		k = 29
		goto a
	}
	goto f
cl:
	m.G0 = t + 48
	goto cm
}
func Fn4799(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ct, cu, cv, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var d, a2, F, G, z, O, a3, a4, j, cH, cI, cJ, cK, cL, cM, cN int32
	var g, cO, a5, a6, P, k, as, cP, a7, at, cQ, a8, au, cR, cS, cT int32
	var cU, cV, a9, cW, cX, av, ba, cY, aw, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, bb, c7, c8, ax, c9, bc, da, db, ay, dc, dd, de, df, dg, dh int32
	var bd, di, dj, dk, be, dl, h, dm, A, dn, do, dp, dq, dr, H, ds int32
	var dt, du, dv, dw, bf, bg, bh, az, Q, dx, dy, dz, dA, dB, dC, dD int32
	var R, dE, dF, bi, dG, dH, I, S, T, dI, bj, dJ, bk, dK, dL, aA int32
	var dM, U, dN, bl, V, dO, dP, bm, dQ, J, dR, bn, bo, aB, aC, dS int32
	var dT, dU, bp, dV, bq, dW, aD, aE, aF, aG, dX, dY, dZ, d0, d1, d2 int32
	var K, d3, d4, d5, br, bs, d6, c, d7, d8, W, d9, X, ea, L, eb int32
	var ec, ed, ee, ef, Y, eg, eh, ei, ej, Z, bt, bu, bv, ek, el, em int32
	var en, eo, ep, eq, bw, er, es, aH, bx, by, bz, bA, bB, et, aa, eu int32
	var bC, ab, bD, ac, ev, bE, ew, bF, bG, bH, bI, bJ, ex, aI, aJ, ey int32
	var bK, ez, eA, eB, eC, eD, eE, eF, eG, ad, eH, eI, eJ, eK, bL, eL int32
	var bM, bN, ae, aK, af, eM, bO, bP, l, w, bQ, eN, bR, bS, eO, aL int32
	var ag, ah, eP, B, x, eQ, bT, eR, aM, eS, eT, eU, eV, eW, ai, eX int32
	var eY, eZ, e0, aj, aN, bU, bV, e1, e2, e3, e4, e5, e6, e7, bW, e8 int32
	var e9, fa, aO, aP, fb, bX, fc, fd, bY, fe, ff, fg, fh, fi, fj, fk int32
	var ak, fl, fm, fn, bZ, fo, aQ, fp, al, fq, aR, fr, fs, ft, fu, fv int32
	var am, fw, fx, fy, fz, an, aS, b0, b1, fA, fB, fC, fD, fE, fF, fG int32
	var b2, fH, fI, fJ, aT, aU, fK, b3, fL, fM, b4, fN, fO, fP, fQ, fR int32
	var fS, fT, ao, fU, fV, fW, b5, fX, b6, ap, fY, fZ, f0, b7, aV, b8 int32
	var aW, f1, aX, b9, ca, cb, cc, cd, ce, cf, f2, cg, ch, aq, f3, f4 int32
	var aY, f5, ci, f6, cj, ck, f7, cl, C, cm, cn, N, co, cp, D, E int32
	var f8, cq, f9, ga, aZ, gb, ar, a0, gc, gd, ge, y, gf, gg, gh, cr int32
	var a1, gi, gj, gk, gl, cs, gm, gn, n, o, p, q, r, s, t, u int32
	var v, gp, gq, gr, gs, gt, gu, i, gv, gw, gx int32
	e = 0
	ct = m.G1
	if ct == 2 {
		goto n
	}
	d = l0
	a2 = e
	F = e
	G = e
	z = e
	O = e
	a3 = e
	a4 = e
	j = e
o:
	cH = m.G1
	if cH == 2 {
		goto p
	}
	g = e
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	P = a2
	k = a3
	as = a4
s:
	cP = m.G1
	if d != 0 {
		goto t
	}
	a7 = 1
u:
	at = 0
	cQ = m.G1
	if base.B2i32(cQ == at)|base.B2i32(g == at) != 0 {
		goto v
	}
	a8 = at
w:
	if a8 != 0 {
		goto x
	}
	h = as
y:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	c = O
A:
	d7 = m.G1
	if d7 == 0 {
		goto B
	}
	W = P
C:
	d9 = m.G1
	if d9 == 0 {
		goto D
	}
	X = W
E:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	bL = X
H:
	eL = m.G1
	if eL == 0 {
		goto I
	}
	ae = bL
	aK = F
	af = G
J:
	eM = m.G1
	if eM == 0 {
		goto K
	}
	bO = af
L:
	bP = ae
	l = aK
	w = bO
	bQ = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eN = m.G1
	if eN == 0 {
		goto N
	}
	ag = bP
	ah = bQ
O:
	eP = m.G1
	if eP == 0 {
		goto P
	}
	B = ag
	x = ah
Q:
	eQ = m.G1
	if B != 0 {
		goto R
	}
	bT = 1
S:
	if bT != 0 {
		goto T
	}
	al = l
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	b6 = al
W:
	ap = b6
X:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	b7 = B
Z:
	aV = b7
	b8 = ap
	aW = x
aa:
	f1 = m.G1
	if f1 == 0 {
		goto ab
	}
	ca = b8
	cb = w
ac:
	cc = aV
	cd = ca
	ce = cb
	cf = aW
ad:
	f2 = m.G1
	if f2 == 0 {
		goto ae
	}
	ck = cc
af:
	f7 = m.G1
	if f7 == 0 {
		goto ag
	}
	C = ck
	cm = ce
	cn = cf
	N = j
ah:
	co = d
	cp = cd
	D = cm
	E = cn
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = m.G1
	if f8 == 0 {
		goto aj
	}
	ar = co
	a0 = cp
ak:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 6) != 0 {
		goto al
	}
	y = a0
am:
	gf = m.G1
	if gf == 0 {
		goto an
	}
	a1 = ar
ao:
	gi = m.G1
	if gi == 0 {
		goto ap
	}
aq:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
b:
	gl = m.G1
	if gl == 0 {
		goto as
	}
c:
	gn = m.G1
	if gn == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 36
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = cy
	a2 = cz
	F = cG
	G = cA
	z = cB
	O = cC
	a3 = cD
	a4 = cE
	j = cF
	goto o
a:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = v
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 36
	m.StepsLeft = b
	return 0
p:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	g = cN
	goto q
r:
	a5 = m.G0
	a6 = a5 - 16
	m.G0 = a6
	P = a5
	k = a6
	as = 0
	goto s
t:
	a7 = cP
	goto u
v:
	a8 = a7
	goto w
x:
	au = 0
	cR = m.G1
	if cR == 2 {
		goto au
	}
	av = au
	ba = au
av:
	cY = m.G1
	if cY != 0 {
		goto aw
	}
	aw = 0
ax:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto ay
	}
	bb = au
az:
	if base.B2i32(cZ == 0)|base.B2i32(bb == 0) != 0 {
		goto aA
	}
	ax = av
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		n = d
		o = P
		p = F
		q = G
		r = z
		s = O
		t = as
		u = j
		v = 0
		goto a
	}
	h = be
	goto y
au:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(a9)))
	cX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	av = cX
	ba = cW
	goto av
aD:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = aw
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = av
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	be = 0
	goto e
aw:
	aw = ba
	goto ax
ay:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bb = c6
	goto az
aA:
	m.StepsLeft = b - 1
	c7 = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aD
	}
	ax = c7
	goto aB
aC:
	if ax < 0 {
		ay = aw
		goto f
	}
	bc = ax & 16777215
	da = *(*int32)(unsafe.Add(a, _consts[24]))
	if da <= bc {
		ay = 0
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc<<4)+uint32(_consts[25])))
	ay = db
f:
	be = ay
	goto e
z:
	A = 0
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	bf = A
	bg = A
	bh = A
	az = A
	Q = A
aF:
	dx = m.G1
	if dx == 2 {
		goto aG
	}
	R = A
aH:
	dE = m.G1
	if dE == 0 {
		goto aI
	}
	I = bf
	S = bg
	T = bh
aJ:
	dI = m.G1
	if S != 0 {
		goto aK
	}
	bj = 1
aL:
	if bj != 0 {
		goto aM
	}
	U = I
aN:
	dN = m.G1
	if dN == 0 {
		goto aO
	}
	V = S
aP:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(R == 1) != 0 {
		goto aQ
	}
	J = U
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	aB = V
	aC = Q
aT:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(R == 2) != 0 {
		goto aU
	}
	bp = az
aV:
	dV = m.G1
	if dV == 0 {
		goto aW
	}
aX:
	bq = J
aY:
	dW = m.G1
	if dW == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bs = 1
	d6 = m.G1
	if d6 == bs {
		n = d
		o = P
		p = F
		q = G
		r = z
		s = O
		t = h
		u = j
		v = bs
		goto a
	}
	c = br
	goto A
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 20
	dr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	dt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	du = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bf = ds
	bg = dt
	bh = du
	az = dw
	Q = dv
	goto aF
d:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aG
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = az
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	br = 0
	goto g
aG:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	R = dD
	goto aH
aI:
	dF = m.G0
	bi = dF - 16
	m.G0 = bi
	dG = *(*int32)(unsafe.Add(a, _consts[28]))
	m.StepsLeft = b - 1
	dH = Fn4573(m, 24)
	a = m.M
	b = m.StepsLeft
	I = dG
	S = base.B2i32(dH == 0)
	T = bi
	goto aJ
aK:
	bj = dI
	goto aL
aM:
	dJ = m.G1
	bk = 0
	if base.B2i32(dJ == bk)|base.B2i32(R == bk) != 0 {
		goto a0
	}
	aA = I
a1:
	dM = m.G1
	if dM == 0 {
		bq = aA
		goto aY
	}
	U = aA
	goto aN
a0:
	m.StepsLeft = b - 1
	dK = Fn4457(m, I, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aD = I
		aE = S
		aF = Q
		aG = 0
		goto d
	}
	aA = dK
	goto a1
aO:
	bl = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bl
	V = bl
	goto aP
aQ:
	m.StepsLeft = b - 1
	dP = Fn4456(m, V, U, 7, 24)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dQ = m.G1
	if dQ == bm {
		aD = U
		aE = V
		aF = Q
		aG = bm
		goto d
	}
	J = dP
	goto aR
aS:
	bn = J + 20
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = J + 12
	*(*int64)(unsafe.Add(a, uint32(bo))) = 0
	aB = bn
	aC = bo
	goto aT
aU:
	m.StepsLeft = b - 1
	dT = Fn4531(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aD = J
		aE = aB
		aF = aC
		aG = 2
		goto d
	}
	bp = dT
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bp
	goto aX
aZ:
	m.G0 = T + 16
	br = bq
	goto g
B:
	d8 = *(*int32)(unsafe.Add(a, _consts[29]))
	W = d8
	goto C
D:
	if W != 0 {
		bL = W
		goto H
	}
	X = k + 4
	goto E
F:
	L = 0
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	Z = X
	bt = L
	bu = L
	bv = L
a3:
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	bw = L
a5:
	er = m.G1
	if er == 0 {
		goto a6
	}
	bC = L
	ab = bt
	bD = bu
	ac = bv
a7:
	ev = m.G1
	if ev == 0 {
		goto a8
	}
	aJ = bD
a9:
	ey = m.G1
	bK = 0
	if base.B2i32(ey == bK)|base.B2i32(bw == bK) != 0 {
		goto ba
	}
h:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
i:
	eK = m.G1
	if eK == 1 {
		n = d
		o = X
		p = F
		q = G
		r = z
		s = c
		t = h
		u = j
		v = 2
		goto a
	}
	goto G
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	eh = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = eg
	bt = ej
	bu = eh
	bv = ei
	goto a3
bc:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	goto i
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bw = eq
	goto a5
a6:
	es = m.G0
	aH = es - 16
	m.G0 = aH
	bx = *(*int32)(unsafe.Add(a, _consts[30]))
	by = *(*int32)(unsafe.Add(a, _consts[29]))
	if by != 0 {
		aa = by
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bz
	bA = 0
	bB = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	if bB == bA {
		aa = bA
		goto j
	}
	et = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	aa = et
j:
	eu = *(*int32)(unsafe.Add(a, uint32(bx+44)))
	bC = base.B2i32(aa != eu)
	ab = aH
	bD = aa
	ac = bx
	goto a7
a8:
	if bC == 0 {
		goto bd
	}
	bG = *(*int32)(unsafe.Add(a, _consts[29]))
	if bG != 0 {
		aI = bG
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bH
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	if bJ == bI {
		aI = bI
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	aI = ex
k:
	aJ = aI
	goto a9
bd:
	bE = ac + 48
	ew = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = ew + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	goto h
ba:
	m.StepsLeft = b - 1
	Fn9080(m, aJ, ac, Z)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bc
	}
	goto h
bb:
	m.G0 = ab + 16
	goto i
I:
	bM = *(*int32)(unsafe.Add(a, _consts[31]))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ae = base.B2i32(bN == 0)
	aK = bN
	af = bM
	goto J
K:
	if ae != 0 {
		cc = ae
		cd = aK
		ce = af
		cf = z
		goto ad
	}
	bO = af + 4
	goto L
N:
	bR = 61
	m.StepsLeft = b - 1
	bS = Fn9828(m, l, bR)
	a = m.M
	b = m.StepsLeft
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if eO == bR {
		goto be
	}
	aL = 0
bf:
	ag = base.B2i32(aL == 0)
	ah = aL
	goto O
be:
	aL = bS
	goto bf
P:
	if ag != 0 {
		aV = ag
		b8 = l
		aW = ah
		goto aa
	}
	B = base.B2i32(d == 0)
	x = ah - l
	goto Q
R:
	bT = eQ
	goto S
T:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(g == 3) != 0 {
		goto bg
	}
	aQ = l
bh:
	fp = m.G1
	if fp == 0 {
		ap = aQ
		goto X
	}
	al = aQ
	goto U
bg:
	aM = 0
	eS = m.G1
	if eS == 2 {
		goto bi
	}
	aj = l
	aN = x
	bU = aM
	bV = aM
bj:
	e1 = m.G1
	if e1 == 2 {
		goto bk
	}
	bW = aM
bl:
	e8 = m.G1
	if e8 == 0 {
		goto bm
	}
	aO = bU
	aP = bV
bn:
	fb = m.G1
	bX = 0
	if base.B2i32(fb == bX)|base.B2i32(bW == bX) != 0 {
		goto bo
	}
	bY = aj
bp:
	fe = m.G1
	if fe == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fo = m.G1
	if fo == 1 {
		n = d
		o = B
		p = l
		q = w
		r = x
		s = c
		t = h
		u = j
		v = 3
		goto a
	}
	aQ = bZ
	goto bh
bi:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eX
	aN = eY
	bU = e0
	bV = eZ
	goto bj
br:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aO
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 16
	bZ = 0
	goto l
bk:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bW = e7
	goto bl
bm:
	e9 = *(*int32)(unsafe.Add(a, _consts[32]))
	fa = *(*int32)(unsafe.Add(a, _consts[13]))
	aO = fa
	aP = e9
	goto bn
bo:
	m.StepsLeft = b - 1
	fc = Fn7521(m, aO, aj, aN, aP)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto br
	}
	bY = fc
	goto bp
bq:
	bZ = bY
	goto l
V:
	aR = 0
	fr = m.G1
	if fr == 2 {
		goto bs
	}
	an = al
	aS = x
	b0 = aR
	b1 = aR
bt:
	fA = m.G1
	if fA == 2 {
		goto bu
	}
	b2 = aR
bv:
	fH = m.G1
	if fH == 0 {
		goto bw
	}
	aT = b0
	aU = b1
bx:
	fK = m.G1
	b3 = 0
	if base.B2i32(fK == b3)|base.B2i32(b2 == b3) != 0 {
		goto by
	}
	b4 = an
bz:
	fN = m.G1
	if fN == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fX = m.G1
	if fX == 1 {
		n = d
		o = B
		p = al
		q = w
		r = x
		s = c
		t = h
		u = j
		v = 4
		goto a
	}
	b6 = b5
	goto W
bs:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(am)))
	fx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(am)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = fw
	aS = fx
	b0 = fz
	b1 = fy
	goto bt
bB:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aT
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	b5 = 0
	goto m
bu:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	b2 = fG
	goto bv
bw:
	fI = *(*int32)(unsafe.Add(a, _consts[33]))
	fJ = *(*int32)(unsafe.Add(a, _consts[13]))
	aT = fJ
	aU = fI
	goto bx
by:
	m.StepsLeft = b - 1
	fL = Fn7521(m, aT, an, aS, aU)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bB
	}
	b4 = fL
	goto bz
bA:
	b5 = b4
	goto m
Y:
	m.StepsLeft = b - 1
	fZ = Fn3071(m, c, ap)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		n = d
		o = B
		p = ap
		q = w
		r = x
		s = c
		t = h
		u = j
		v = 5
		goto a
	}
	b7 = fZ
	goto Z
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	b9 = w + 4
	if aX != 0 {
		bP = aV
		l = aX
		w = b9
		bQ = aW
		goto M
	}
	ca = aX
	cb = b9
	goto ac
ae:
	cg = *(*int32)(unsafe.Add(a, _consts[29]))
	if cg == 0 {
		goto bC
	}
	cj = cg
bD:
	ck = cj
	goto af
bC:
	ch = k + 4
	aq = *(*int32)(unsafe.Add(a, _consts[30]))
	f3 = *(*int32)(unsafe.Add(a, uint32(aq+184)))
	f4 = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	if f3 == f4 {
	}
	aY = aq + 48
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	ci = f5 - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ci
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	f6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if f6 == 0 {
		goto bE
	}
bF:
	cj = ch
	goto bD
bE:
	*(*int32)(unsafe.Add(a, uint32(aq+44))) = 0
	goto bF
ag:
	if d != 0 {
		goto c
	}
	cl = 0
	C = c + 12
	cm = cl
	cn = cl
	N = c + 20
	goto ah
aj:
	cq = *(*int32)(unsafe.Add(a, uint32(c)))
	if cq&8192 == 0 {
		goto bG
	}
	if uint32(int32(uint32(cq)>>15)&127) <= uint32(E) {
		goto c
	}
	aZ = C
bH:
	gb = *(*int32)(unsafe.Add(a, uint32(aZ+D)))
	ar = gb
	a0 = aZ
	goto ak
bG:
	f9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if f9 <= E {
		goto c
	}
	ga = *(*int32)(unsafe.Add(a, uint32(N)))
	aZ = ga
	goto bH
al:
	m.StepsLeft = b - 1
	gd = Fn4800(m, ar, h)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		n = ar
		o = C
		p = a0
		q = D
		r = E
		s = c
		t = h
		u = N
		v = 6
		goto a
	}
	y = gd
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if gg&32 != 0 {
		goto bI
	}
	gh = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = gh
bJ:
	*(*int32)(unsafe.Add(a, uint32(cr+D))) = y
	a1 = base.B2i32(y == 0)
	goto ao
bI:
	cr = C
	goto bJ
ap:
	if a1 != 0 {
		goto b
	}
	if y&3 != 0 {
		goto b
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4461(m, c, y)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		n = a1
		o = C
		p = y
		q = D
		r = E
		s = c
		t = h
		u = N
		v = 7
		goto a
	}
	goto b
as:
	cs = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cs
	gm = *(*int32)(unsafe.Add(a, uint32(cs)))
	co = gm
	cp = y
	D = D + 4
	E = E + 1
	goto ai
at:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn4825(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, gb, gc, gd, ge, gf, ba, gg, gh, gi, gj, g, da, ap, db, gk int32
	var gl, gm, gn, gp, gq, gr, h, gs, gt, dc, aq, c, gu, bb, bc, bd int32
	var gv, dd, gw, de, gx, gy, gz, df, D, gA, be, gB, bf, gC, ci, dg int32
	var ar, bg, dh, gD, di, dj, dk, gE, gF, gG, cj, dl, dm, dn, do, gH int32
	var gI, as, at, ck, gJ, dp, gK, gL, gM, gN, gO, dq, gP, gQ, bh, dr int32
	var gR, gS, gT, gU, gV, gW, gX, ds, gY, gZ, bi, bj, g0, dt, g1, g2 int32
	var du, g3, g4, g5, g6, g7, g8, g9, dv, ha, hb, hc, dw, dx, hd, cl int32
	var he, ad, cm, cn, hf, hg, hh, dy, bk, bl, hi, bm, au, hj, hk, hl int32
	var dz, hm, hn, ho, av, aw, hp, dA, hq, hr, hs, ht, hu, dB, hv, hw int32
	var bn, dC, hx, hy, hz, hA, hB, hC, hD, dD, hE, hF, bo, bp, hG, dE int32
	var hH, hI, dF, hJ, hK, hL, hM, hN, hO, hP, dG, hQ, hR, hS, dH, hT int32
	var co, hU, ax, dI, dJ, hV, cp, dK, ay, bq, ah, hW, br, hX, az, aA int32
	var hY, hZ, h0, h1, h2, h3, e, h4, h5, h6, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, dL, dM, dN, ae int32
	var dO, dP, dQ, dR, dS, dT, cq, dU, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var d3, iq, ir, is, it, iu, iv, iw, d4, ix, d5, d6, d7, d8, d9, cr int32
	var ea, eb, ec, iy, ed, ee, ef, aB, aC, eg, aD, aE, eh, ei, r, ej int32
	var ek, el, cs, aF, em, en, eo, aG, ep, eq, bs, ct, cu, er, es, et int32
	var eu, ev, iz, ew, ex, iA, ey, ez, eA, cv, eB, bt, eC, eD, cw, ai int32
	var bu, E, aH, cx, cy, cz, cA, cB, iB, eE, eF, aI, eG, bv, iC, eH int32
	var eI, eJ, eK, eL, eM, F, eN, cC, k, s, bw, bx, l, n, cD, by int32
	var bz, bA, iD, iE, bB, iF, bC, aJ, iG, eO, eP, iH, eQ, i, eR, eS int32
	var eT, t, o, p, q, eU, eV, u, iI, iJ, cE, bD, iK, eW, cF, bE int32
	var eX, iL, iM, bF, bG, iN, eY, iO, iP, aj, iQ, eZ, iR, e0, iS, e1 int32
	var e2, e3, e4, bH, e5, iT, e6, cG, e7, bI, e8, bJ, iU, e9, fa, aK int32
	var aL, iV, bK, cH, cI, ak, V, W, X, Y, Z, aa, iW, iX, fb, iY int32
	var j, iZ, cJ, aM, i0, aN, al, i1, i2, i3, i4, bL, fc, i5, J, aO int32
	var bM, fd, i6, fe, ff, fg, fh, fi, fj, fk, fl, fm, aP, am, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, i7, fn, i8, fo, i9, fp, cK, fq int32
	var ja, fr, cL, cM, jb, fs, K, L, ab, ac, N, O, P, Q, R, S int32
	var T, U, jc, jd, a0, cN, cO, cP, cQ, cR, bN, cS, cT, cU, cV, cW int32
	var je, ft, cX, jf, fu, jg, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE int32
	var fF, fG, fH, jh, ji, fI, an, bO, bP, bQ, bR, bS, bT, a1, bU, bV int32
	var bW, bX, bY, jj, cY, jk, cZ, c0, c1, c2, c3, bZ, jl, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, jm, jn, jo, jp, jq, jr, f, js, jt int32
	var ju, b0, a2, a3, a4, b1, b2, jv, b3, c4, c5, af, a5, jw, jx, jy int32
	var a6, a7, jz, fT, jA, jB, jC, jD, jE, fU, jF, jG, b4, fV, jH, jI int32
	var jJ, jK, jL, jM, jN, fW, jO, jP, b5, b6, jQ, fX, jR, jS, fY, jT int32
	var jU, jV, jW, jX, jY, jZ, fZ, j0, j1, j2, f0, j3, c6, j4, ag, c7 int32
	var c8, v, ao, j5, j6, j7, c9, b7, a8, j8, j9, ka, f1, kb, kc, kd int32
	var b8, b9, ke, f2, kf, kg, kh, ki, kj, f3, kk, kl, ca, f4, km, kn int32
	var ko, kp, kq, kr, ks, f5, kt, ku, cb, cc, kv, f6, kw, kx, f7, ky int32
	var kz, kA, kB, kC, kD, kE, f8, kF, kG, kH, f9, kI, ga, G, H, w int32
	var x, I, kJ, a9, cd, ce, cf, cg, kK, kL, kM, y, z, A, B, C int32
	var kN, kO, kP, kQ, kR, kS, ch, kT, kU, kV int32
	d = 0
	gb = m.G1
	if gb == 2 {
		goto q
	}
	g = l0
	da = d
	ap = d
	db = d
r:
	gk = m.G1
	if gk == 2 {
		goto s
	}
	h = d
t:
	gs = m.G1
	if gs == 0 {
		goto u
	}
	aq = da
	c = db
v:
	gu = m.G1
	if gu == 0 {
		goto w
	}
	bc = aq
	bd = ap
x:
	gv = m.G1
	if bd != 0 {
		goto y
	}
	dd = 1
z:
	if dd != 0 {
		goto A
	}
	D = bc
B:
	gA = m.G1
	if gA != 0 {
		goto C
	}
	be = D & 32768
D:
	gB = m.G1
	if gB == 0 {
		goto E
	}
	bf = be
F:
	gC = m.G1
	if gC == 0 {
		goto G
	}
	as = g
	at = D
	ck = bf
H:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	cl = ck
J:
	he = m.G1
	if he == 0 {
		G = as
		H = at
		w = cl
		x = c
		I = h
		goto b
	}
	ad = as
	cm = at
	cn = cl
K:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
M:
	hh = m.G1
	if hh == 0 {
		goto N
	}
	bk = cm
	bl = cn
O:
	hi = m.G1
	if hi == 0 {
		goto P
	}
	bm = bk
	au = bl
Q:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	dz = ad
S:
	hm = m.G1
	if hm == 0 {
		goto T
	}
	av = dz
	aw = bm
U:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
	co = au
W:
	hU = m.G1
	if hU == 0 {
		G = av
		H = aw
		w = co
		x = c
		I = h
		goto b
	}
	ax = av
	dI = aw
	dJ = co
X:
	hV = m.G1
	if hV == 0 {
		goto Y
	}
	ay = ax
	bq = dI
	ah = dJ
i:
	hW = m.G1
	if hW == 0 {
		goto Z
	}
	br = bq
aa:
	hX = m.G1
	if hX == 0 {
		goto ab
	}
	az = ay
	aA = br
ac:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	b3 = az
	c4 = aA
	c5 = ah
	af = c
	a5 = h
ae:
	jw = m.G1
	if jw == 0 {
		goto af
	}
	a6 = b3
	a7 = c4
ag:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(a5 == 6) != 0 {
		goto ah
	}
	c6 = c5
ai:
	j4 = m.G1
	if j4 == 0 {
		G = a6
		H = a7
		w = c6
		x = af
		I = a5
		goto b
	}
	ag = a6
	c7 = a7
	c8 = c6
	v = af
	ao = a5
aj:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(ao == 7) != 0 {
		goto ak
	}
al:
	j7 = m.G1
	if j7 == 0 {
		goto am
	}
	b7 = c7
	a8 = c8
an:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(ao == 8) != 0 {
		goto ao
	}
	f1 = ag
ap:
	kb = m.G1
	if kb == 0 {
		goto aq
	}
	b8 = f1
	b9 = b7
ar:
	ke = m.G1
	if base.B2i32(ke == 0)|base.B2i32(ao == 9) != 0 {
		goto as
	}
	ga = a8
at:
	G = b8
	H = b9
	w = ga
	x = v
	I = ao
b:
	kJ = m.G1
	if kJ == 0 {
		goto au
	}
	a9 = G
	cd = H
	ce = w
	cf = x
	cg = I
f:
	kK = m.G1
	if base.B2i32(kK == 0)|base.B2i32(cg == 10) != 0 {
		goto av
	}
aw:
	kM = m.G1
	if kM == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(ba)))
	gh = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	g = gg
	da = gh
	ap = gj
	db = gi
	goto r
a:
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = C
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 4
	kS = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = y
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(ch)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = A
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV + 16
	m.StepsLeft = b
	return 0
s:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	h = gr
	goto t
u:
	gt = m.G0
	dc = gt - 16
	m.G0 = dc
	aq = base.B2i32(g == 0)
	c = dc
	goto v
w:
	if aq != 0 {
		a9 = g
		cd = aq
		ce = ap
		cf = c
		cg = h
		goto f
	}
	if g&3 != 0 {
		a9 = g
		cd = aq
		ce = ap
		cf = c
		cg = h
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if bb&2048 != 0 {
		a9 = g
		cd = bb
		ce = ap
		cf = c
		cg = h
		goto f
	}
	bc = bb
	bd = base.B2i32(bb&16415 != 16389)
	goto x
y:
	dd = gv
	goto z
A:
	gw = m.G1
	de = 0
	if base.B2i32(gw == de)|base.B2i32(h == de) != 0 {
		goto ay
	}
az:
	gy = m.G1
	if gy != 0 {
		goto aA
	}
	gz = *(*int32)(unsafe.Add(a, uint32(g)))
	df = gz
aB:
	D = df
	goto B
ay:
	m.StepsLeft = b - 1
	Fn7558(m, g)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		y = g
		z = bc
		A = bd
		B = c
		C = 0
		goto a
	}
	goto az
aA:
	df = bc
	goto aB
C:
	be = bd
	goto D
E:
	if be != 0 {
		ay = g
		bq = D
		ah = be
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	bf = base.B2i32(33554431 < uint32(D))
	goto F
G:
	if bf != 0 {
		ad = g
		cm = D
		cn = bf
		goto K
	}
	ci = 2
	if D&983040 == 0 {
		G = g
		H = D
		w = ci
		x = c
		I = h
		goto b
	}
	dg = int32(uint32(D)>>20) & 15
	if dg == 0 {
		G = g
		H = D
		w = ci
		x = c
		I = h
		goto b
	}
	ar = g + 20
	bg = g + 16
	dh = dg
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if gD != 0 {
		goto aD
	}
	di = 1
	dj = bg + di
	dk = dh - di
	if dk != 0 {
		ar = ar + 8
		bg = dj
		dh = dk
		goto aC
	}
	G = g
	H = dj
	w = ci
	x = c
	I = h
	goto b
aD:
	gE = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gF
	*(*int32)(unsafe.Add(a, uint32(ar))) = 10
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(gG)
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	dl = 16
	dm = int32(uint32(cj)>>(uint(dl)%32))&15 - 1
	dn = dm<<(uint(dl)%32) | cj&-983041
	if dm != 0 {
		goto aE
	}
	do = cj & -16711681
aF:
	*(*int32)(unsafe.Add(a, uint32(g))) = do
	gH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(c)))
	as = gI
	at = gH
	ck = dn
	goto H
aE:
	do = dn
	goto aF
I:
	dp = 0
	gK = m.G1
	if gK == 2 {
		goto aG
	}
	bh = at
	dr = dp
aH:
	gR = m.G1
	if gR == 2 {
		goto aI
	}
	ds = dp
aJ:
	gY = m.G1
	if gY == 0 {
		goto aK
	}
	bj = dr
aL:
	g0 = m.G1
	dt = 0
	if base.B2i32(g0 == dt)|base.B2i32(ds == dt) != 0 {
		goto aM
	}
	du = bh
aN:
	g3 = m.G1
	if g3 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dx = 1
	hd = m.G1
	if hd == dx {
		y = as
		z = at
		A = ck
		B = c
		C = dx
		goto a
	}
	cl = dw
	goto J
aG:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 8
	gO = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dq)))
	gQ = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	bh = gP
	dr = gQ
	goto aH
aP:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bh
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = bj
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	dw = 0
	goto j
aI:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ds = gX
	goto aJ
aK:
	gZ = m.G0
	bi = gZ - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = as
	bj = bi
	goto aL
aM:
	m.StepsLeft = b - 1
	g1 = Fn3059(m, 2, bj)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto aP
	}
	du = g1
	goto aN
aO:
	m.G0 = bj + 16
	dw = du
	goto j
L:
	m.StepsLeft = b - 1
	Fn4728(m, ad, 2749, c)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		y = ad
		z = cm
		A = cn
		B = c
		C = 2
		goto a
	}
	goto M
N:
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dy
	bl = base.B2i32(dy == 10)
	goto O
P:
	if bl != 0 {
		ax = ad
		dI = bk
		dJ = bl
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bk
	bm = c + 12
	au = c + 8
	goto Q
R:
	m.StepsLeft = b - 1
	hk = Fn4761(m, ad, bm, au)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		y = ad
		z = bm
		A = au
		B = c
		C = 3
		goto a
	}
	dz = hk
	goto S
T:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(c)))
	av = ho
	aw = hn
	goto U
V:
	dA = 0
	hq = m.G1
	if hq == 2 {
		goto aQ
	}
	bn = aw
	dC = dA
aR:
	hx = m.G1
	if hx == 2 {
		goto aS
	}
	dD = dA
aT:
	hE = m.G1
	if hE == 0 {
		goto aU
	}
	bp = dC
aV:
	hG = m.G1
	dE = 0
	if base.B2i32(hG == dE)|base.B2i32(dD == dE) != 0 {
		goto aW
	}
	dF = bn
aX:
	hJ = m.G1
	if hJ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hT = m.G1
	if hT == 1 {
		y = av
		z = aw
		A = au
		B = c
		C = 4
		goto a
	}
	co = dH
	goto W
aQ:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 8
	hu = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(dB)))
	hw = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bn = hv
	dC = hw
	goto aR
aZ:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = bn
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bp
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	dH = 0
	goto k
aS:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	dD = hD
	goto aT
aU:
	hF = m.G0
	bo = hF - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bo))) = av
	bp = bo
	goto aV
aW:
	m.StepsLeft = b - 1
	hH = Fn3059(m, 2, bp)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto aZ
	}
	dF = hH
	goto aX
aY:
	m.G0 = bp + 16
	dH = dF
	goto k
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(ax)))
	dK = cp & 32768
	if dK != 0 {
		ay = ax
		bq = cp
		ah = dK
		goto i
	}
	G = ax
	H = cp
	w = 2
	x = c
	I = h
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	br = base.B2i32(33554431 < uint32(bq))
	goto aa
ab:
	if br != 0 {
		ag = ay
		c7 = br
		c8 = ah
		v = c
		ao = h
		goto aj
	}
	az = ay + 16
	aA = c + 4
	goto ac
ad:
	hZ = m.G1
	if hZ == 2 {
		goto a0
	}
	dL = 0
	dM = d
	dN = d
	ae = az
	dO = d
	dP = d
	dQ = d
	dR = d
	dS = c
	dT = d
	cq = aA
	dU = d
	dV = d
	dW = d
	dX = d
	dY = d
	dZ = d
	d0 = d
	d1 = d
	d2 = d
	d3 = d
a1:
	iq = m.G1
	if iq == 2 {
		goto a2
	}
	d4 = d
a3:
	ix = m.G1
	if ix == 0 {
		goto a4
	}
	d9 = dL
	cr = dO
	ea = dR
	eb = dX
	ec = dY
a5:
	iy = m.G1
	if iy == 0 {
		goto a6
	}
	ed = dU
	ee = dZ
	ef = d0
a7:
	aB = az
	aC = aA
	eg = d9
	aD = ah
	aE = c
	eh = dM
	ei = dN
	r = ae
	ej = cr
	ek = dP
	el = dQ
	cs = ea
	aF = h
	em = dS
	en = dT
	eo = cq
	aG = ed
	ep = dV
	eq = dW
	bs = eb
	ct = ec
	cu = ee
	er = ef
	es = d1
	et = d2
	eu = d3
	ev = d4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iz = m.G1
	if iz == 0 {
		goto a9
	}
	ey = ei
	ez = ej
	eA = en
ba:
	cv = eg
	eB = eh
	bt = ey
	eC = ez
	eD = ek
	cw = el
	ai = cs
	bu = em
	E = eA
	aH = eo
	cx = ep
	cy = eq
	cz = es
	cA = et
	cB = eu
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = m.G1
	if iB == 0 {
		goto bc
	}
	aI = eB
	eG = eC
	bv = eD
bd:
	iC = m.G1
	if iC == 0 {
		goto be
	}
	eM = cv
	F = cx
bf:
	eN = eM
	cC = aI
	k = bt
	s = eG
	bw = bv
	bx = cw
	l = bu
	n = aH
	cD = cy
	by = cz
	bz = cA
	bA = cB
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iD = m.G1
	if iD == 0 {
		goto bh
	}
	bB = eN
bi:
	iF = m.G1
	if iF == 0 {
		goto bj
	}
	i = bB
	eR = cC
	eS = bw
	eT = cD
	t = by
	o = bz
	p = bA
bk:
	q = eR
	eU = eS
	eV = bx
	u = eT
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = m.G1
	if iI == 0 {
		goto bm
	}
	cE = eU
	bD = eV
bn:
	iK = m.G1
	if iK == 0 {
		goto bo
	}
	bF = cE
	bG = bD
bp:
	iN = m.G1
	eY = 0
	if base.B2i32(iN == eY)|base.B2i32(ev == eY) != 0 {
		goto bq
	}
	aj = bF
br:
	iQ = m.G1
	if iQ == 0 {
		goto bs
	}
	e3 = aj
	e4 = bG
bt:
	bH = e3
	e5 = e4
bu:
	iT = m.G1
	if iT == 0 {
		goto bv
	}
	bJ = e5
bw:
	iU = m.G1
	if bJ != 0 {
		goto bx
	}
	e9 = 1
by:
	if e9 == 0 {
		K = i
		L = q
		ab = k
		ac = s
		N = bH
		O = bJ
		P = l
		Q = n
		R = u
		S = t
		T = o
		U = p
		goto c
	}
	fa = k
	aK = bH
	aL = bJ
bz:
	iV = m.G1
	if iV == 0 {
		goto bA
	}
	cH = i
	cI = q
	ak = fa
	V = aK
	W = aL
	X = u
	Y = t
	Z = o
	aa = p
bB:
	iW = m.G1
	if base.B2i32(iW == 0)|base.B2i32(ev == 1) != 0 {
		goto bC
	}
	j = cH
bD:
	iZ = m.G1
	if iZ == 0 {
		goto bE
	}
	fi = cI
	fj = ak
	fk = s
	fl = l
	fm = n
bF:
	aP = j
	am = fi
	aQ = fj
	aR = fk
	aS = V
	aT = W
	aU = fl
	aV = fm
	aW = X
	aX = Y
	aY = Z
	aZ = aa
d:
	i7 = m.G1
	if i7 == 0 {
		goto bG
	}
	K = aP
	L = am
	ab = aQ
	ac = aR
	N = aS
	O = aT
	P = aU
	Q = aV
	R = aW
	S = aX
	T = aY
	U = aZ
c:
	jc = m.G1
	if jc == 0 {
		goto bH
	}
	a0 = K
	cN = L
	cO = ab
	cP = N
	cQ = O
	cR = P
	bN = Q
	cS = F
	cT = R
	cU = S
	cV = T
	cW = U
bI:
	je = m.G1
	if je == 0 {
		goto bJ
	}
	fu = E
bK:
	jg = m.G1
	if jg == 0 {
		cZ = aB
		c0 = aC
		c1 = aD
		c2 = aE
		c3 = aF
		bZ = bN
		goto l
	}
	fv = a0
	fw = cN
	fx = cO
	fy = cP
	fz = cQ
	fA = cR
	fB = fu
	fC = bN
	fD = cS
	fE = cT
	fF = cU
	fG = cV
	fH = cW
bL:
	jh = m.G1
	if jh == 0 {
		goto bM
	}
	fI = fv
bN:
	an = fI
	bO = fw
	bP = fx
	bQ = fy
	bR = fz
	bS = fA
	bT = fB
	a1 = fC
	bU = fD
	bV = fE
	bW = fF
	bX = fG
	bY = fH
g:
	jj = m.G1
	if jj == 0 {
		goto bO
	}
bP:
	cZ = aB
	c0 = aC
	c1 = aD
	c2 = aE
	c3 = aF
	bZ = a1
l:
	jl = m.G1
	if jl == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	jv = m.G1
	if jv == 1 {
		y = b0
		z = a2
		A = a3
		B = a4
		C = 5
		goto a
	}
	b3 = b2
	c4 = a2
	c5 = a3
	af = a4
	a5 = b1
	goto ae
a0:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 84
	h3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ia = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ib = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(e)+40))
	id = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ie = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(e)+52))
	ih = *(*int32)(unsafe.Add(a, uint32(e)+56))
	ii = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ij = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ik = *(*int32)(unsafe.Add(a, uint32(e)+68))
	il = *(*int32)(unsafe.Add(a, uint32(e)+72))
	im = *(*int32)(unsafe.Add(a, uint32(e)+76))
	in = *(*int32)(unsafe.Add(a, uint32(e)+80))
	io = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ip = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dL = ip
	dM = h6
	dN = h7
	ae = h4
	dO = h8
	dP = h9
	dQ = ia
	dR = ib
	dS = io
	dT = ic
	cq = h5
	dU = id
	dV = ie
	dW = ig
	dX = ih
	dY = ii
	dZ = ij
	d0 = ik
	d1 = il
	d2 = im
	d3 = in
	goto a1
m:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = fS
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = fJ
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fK
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fL
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = fM
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = fN
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = fO
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bs
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ct
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = cu
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = er
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = fP
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = fQ
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = fR
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 84
	b0 = aB
	a2 = aC
	a3 = aD
	a4 = aE
	b1 = aF
	b2 = 0
	goto e
a2:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	d4 = iw
	goto a3
a4:
	d5 = ae + 16
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = ae + 4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = d6
	cr = base.B2i32(uint32(d6) <= uint32(d8))
	ea = d8
	eb = d5
	ec = d7
	goto a5
a6:
	if cr != 0 {
		cZ = az
		c0 = aA
		c1 = ah
		c2 = c
		c3 = h
		bZ = cq
		goto l
	}
	ed = ae + 20
	ee = ae + 3
	ef = ae + 8
	goto a7
a9:
	ew = 12
	ex = cs * ew
	iA = *(*int32)(unsafe.Add(a, uint32(aG)))
	ey = iA
	ez = ex
	eA = ex + ew
	goto ba
bc:
	eE = bt + E
	eF = *(*int32)(unsafe.Add(a, uint32(eE-12)))
	aI = eE
	eG = eF
	bv = base.B2i32(eF == -1)
	goto bd
be:
	if bv != 0 {
		a0 = cv
		cN = aI
		cO = bt
		cP = bv
		cQ = cw
		cR = bu
		bN = aH
		cS = cx
		cT = cy
		cU = cz
		cV = cA
		cW = cB
		goto bI
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aI-8)))
	eI = 0
	eJ = base.B2i32(aH == eI)
	if eJ == eI {
		goto bR
	}
	eL = eJ
bS:
	*(*int32)(unsafe.Add(a, uint32(bu))) = eH
	eM = eL
	F = eH
	goto bf
bR:
	eK = *(*int32)(unsafe.Add(a, uint32(aI-4)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	eL = eK
	goto bS
bh:
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	bB = base.B2i32(4 < uint32(iE))
	goto bi
bj:
	if bB != 0 {
		cH = bB
		cI = cC
		ak = k
		V = bw
		W = bx
		X = cD
		Y = by
		Z = bz
		aa = bA
		goto bB
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bs)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	iG = base.B2i32(uint32(bC) <= uint32(aJ))
	if uint32(bC) <= uint32(aJ) {
		an = bC
		bO = iG
		bP = k
		bQ = bw
		bR = bx
		bS = l
		bT = E
		a1 = n
		bU = F
		bV = aJ
		bW = by
		bX = bz
		bY = bA
		goto g
	}
	eO = 12
	eP = r + eO
	iH = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	i = bC
	eR = k + aJ*eO
	eS = eQ
	eT = aJ
	t = eP
	o = iH
	p = eQ
	goto bk
bm:
	iJ = *(*int32)(unsafe.Add(a, uint32(q)))
	cE = 0
	bD = base.B2i32(s != iJ)
	goto bn
bo:
	if bD != 0 {
		bH = cE
		e5 = bD
		goto bu
	}
	eW = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cF = base.B2i32(F != eW)
	if cF != 0 {
		iL = *(*int32)(unsafe.Add(a, uint32(er)))
		iM = *(*int32)(unsafe.Add(a, uint32(iL)))
		bF = eW
		bG = iM
		goto bp
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	eX = base.B2i32(bE == k)
	if bE == k {
		fa = eX
		aK = bE
		aL = cF
		goto bz
	}
	K = i
	L = q
	ab = eX
	ac = s
	N = bE
	O = cF
	P = l
	Q = n
	R = u
	S = t
	T = o
	U = p
	goto c
bq:
	m.StepsLeft = b - 1
	iO = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, F, bF)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		fJ = i
		fK = q
		fL = k
		fM = bF
		fN = bG
		fO = u
		fP = t
		fQ = o
		fR = p
		fS = 0
		goto m
	}
	aj = iO
	goto br
bs:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	iR = base.B2i32(p != eZ)
	if p != eZ {
		K = i
		L = q
		ab = k
		ac = s
		N = aj
		O = iR
		P = l
		Q = n
		R = u
		S = t
		T = o
		U = p
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	iS = base.B2i32(e0 != i)
	if e0 != i {
		K = i
		L = q
		ab = k
		ac = s
		N = aj
		O = iS
		P = l
		Q = n
		R = u
		S = t
		T = o
		U = p
		goto c
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	e2 = base.B2i32(o != e1)
	if o != e1 {
		K = i
		L = q
		ab = k
		ac = s
		N = aj
		O = e2
		P = l
		Q = n
		R = u
		S = t
		T = o
		U = p
		goto c
	}
	e3 = base.B2i32(aj == 0)
	e4 = e2
	goto bt
bv:
	e6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	cG = base.B2i32(k != e6)
	if k != e6 {
		goto n
	}
	if bH != 0 {
		goto n
	}
	e7 = q + 12
	bI = u + 1
	e8 = base.B2i32(bI == i)
	if bI == i {
		an = i
		bO = e7
		bP = k
		bQ = e8
		bR = cG
		bS = l
		bT = E
		a1 = n
		bU = F
		bV = bI
		bW = t
		bX = o
		bY = p
		goto g
	}
	q = e7
	eU = e8
	eV = cG
	u = bI
	goto bl
n:
	bJ = cG
	goto bw
bx:
	e9 = iU
	goto by
bA:
	bK = u + 2
	switch bK {
	case 0:
		K = i
		L = q
		ab = bK
		ac = s
		N = aK
		O = aL
		P = l
		Q = n
		R = u
		S = t
		T = o
		U = p
		goto c
	case 1:
		an = i
		bO = q
		bP = bK
		bQ = aK
		bR = aL
		bS = l
		bT = E
		a1 = n
		bU = F
		bV = u
		bW = t
		bX = o
		bY = p
		goto g
	default:
		aP = i
		am = q
		aQ = bK
		aR = s
		aS = aK
		aT = aL
		aU = l
		aV = n
		aW = u
		aX = t
		aY = o
		aZ = p
		goto d
	}
bC:
	m.StepsLeft = b - 1
	iX = Fn7470(m, r, s, F)
	a = m.M
	b = m.StepsLeft
	fb = 1
	iY = m.G1
	if iY == fb {
		fJ = cH
		fK = cI
		fL = ak
		fM = V
		fN = W
		fO = X
		fP = Y
		fQ = Z
		fR = aa
		fS = fb
		goto m
	}
	j = iX
	goto bD
bE:
	cJ = j + 2
	switch cJ {
	case 0:
		K = j
		L = cJ
		ab = ak
		ac = s
		N = V
		O = W
		P = l
		Q = n
		R = X
		S = Y
		T = Z
		U = aa
		goto c
	case 1:
		fv = j
		fw = cJ
		fx = ak
		fy = V
		fz = W
		fA = l
		fB = E
		fC = n
		fD = F
		fE = X
		fF = Y
		fG = Z
		fH = aa
		goto bL
	default:
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if 5 <= uint32(aM) {
		goto bT
	}
	aN = 0
bU:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(r+2))))
	switch al {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	bL = i4
h:
	if 5 <= uint32(aM) {
		goto bY
	}
	J = 0
	aO = aM
bZ:
	bM = ak + bL*12 - 24
	switch al {
	case 0:
		goto b0
	case 1:
		goto b1
	case 2:
		goto b2
	default:
	}
	fh = J + j<<2
	*(*int32)(unsafe.Add(a, uint32(fh))) = 1
	fi = bM
	fj = J
	fk = aO
	fl = fh
	fm = al
	goto bF
bT:
	i0 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	aN = int32(int64(i0) + int64(int32(12)<<(uint(aM)%32)))
	goto bU
bX:
	i3 = *(*int32)(unsafe.Add(a, uint32(aN+j<<2)))
	bL = i3
	goto h
bW:
	i2 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+j<<1))))
	bL = i2
	goto h
bV:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+aN))))
	bL = i1
	goto h
bY:
	fc = int32(12) << (uint(aM) % 32)
	i5 = *(*int32)(unsafe.Add(a, uint32(r+20)))
	J = int32(int64(fc) + int64(i5))
	aO = fc
	goto bZ
b2:
	fg = J + j<<2
	*(*int32)(unsafe.Add(a, uint32(fg))) = 1
	aP = j
	am = bM
	aQ = J
	aR = aO
	aS = V
	aT = W
	aU = fg
	aV = al
	aW = X
	aX = Y
	aY = Z
	aZ = aa
	goto d
b1:
	fe = 1
	ff = J + j<<(uint(fe)%32)
	*(*uint16)(unsafe.Add(a, uint32(ff))) = uint16(fe)
	aP = j
	am = bM
	aQ = J
	aR = aO
	aS = V
	aT = W
	aU = ff
	aV = al
	aW = X
	aX = Y
	aY = Z
	aZ = aa
	goto d
b0:
	fd = j + J
	i6 = 1
	*(*uint8)(unsafe.Add(a, uint32(fd))) = uint8(i6)
	aP = j
	am = bM
	aQ = J
	aR = aO
	aS = V
	aT = W
	aU = fd
	aV = al
	aW = X
	aX = Y
	aY = Z
	aZ = aa
	goto d
bG:
	*(*int32)(unsafe.Add(a, uint32(am))) = -1
	fn = r + 12
	i8 = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = 1
	*(*int32)(unsafe.Add(a, uint32(fn))) = i8 - fo
	i9 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if i9 != ai {
		b0 = aB
		a2 = aC
		a3 = aD
		a4 = aE
		b1 = aF
		b2 = fo
		goto e
	}
	fp = ai + 1
	cK = *(*int32)(unsafe.Add(a, uint32(r+16)))
	if uint32(fp) < uint32(cK) {
		goto b3
	}
	fq = fp
b4:
	ja = *(*int32)(unsafe.Add(a, uint32(r+20)))
	fr = ai
	cL = E + ja
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = fr + 1
	if uint32(cK) <= uint32(cM) {
		goto b6
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cL)))
	if jb == -1 {
		fr = cM
		cL = cL + 12
		goto b5
	}
	fs = cM
b7:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = fs
	b0 = aB
	a2 = aC
	a3 = aD
	a4 = aE
	b1 = aF
	b2 = 1
	goto e
b3:
	fq = cK
	goto b4
b6:
	fs = fq
	goto b7
bH:
	jd = *(*int32)(unsafe.Add(a, uint32(aG)))
	eN = K
	cC = L
	k = jd
	s = ac
	bw = N
	bx = O
	l = P
	n = Q
	cD = R
	by = S
	bz = T
	bA = U
	goto bg
bJ:
	ft = E + 12
	cX = ai + 1
	jf = base.B2i32(uint32(cX) < uint32(a0))
	if uint32(cX) < uint32(a0) {
		cv = a0
		eB = cN
		bt = cO
		eC = jf
		eD = cP
		cw = cQ
		ai = cX
		bu = cR
		E = ft
		aH = bN
		cx = cS
		cy = cT
		cz = cU
		cA = cV
		cB = cW
		goto bb
	}
	fu = ft
	goto bK
bM:
	ji = *(*int32)(unsafe.Add(a, uint32(bs)))
	fI = ji
	goto bN
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(ct)))
	jk = base.B2i32(uint32(cY) < uint32(an))
	if uint32(cY) < uint32(an) {
		eg = an
		eh = bO
		ei = bP
		ej = jk
		ek = bQ
		el = bR
		cs = cY
		em = bS
		en = bT
		eo = a1
		ep = bU
		eq = bV
		es = bW
		et = bX
		eu = bY
		goto a8
	}
	goto bP
bQ:
	if bZ != 0 {
		goto b8
	}
b9:
	b0 = cZ
	a2 = c0
	a3 = c1
	a4 = c2
	b1 = c3
	b2 = 0
	goto e
b8:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	goto b9
af:
	if b3 != 0 {
		jx = *(*int32)(unsafe.Add(a, uint32(af)+4))
		jy = *(*int32)(unsafe.Add(a, uint32(af)))
		a6 = jy
		a7 = jx
		goto ag
	}
	G = b3
	H = c4
	w = 2
	x = af
	I = a5
	goto b
ah:
	fT = 0
	jA = m.G1
	if jA == 2 {
		goto ca
	}
	b4 = a7
	fV = fT
cb:
	jH = m.G1
	if jH == 2 {
		goto cc
	}
	fW = fT
cd:
	jO = m.G1
	if jO == 0 {
		goto ce
	}
	b6 = fV
cf:
	jQ = m.G1
	fX = 0
	if base.B2i32(jQ == fX)|base.B2i32(fW == fX) != 0 {
		goto cg
	}
	fY = b4
ch:
	jT = m.G1
	if jT == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j3 = m.G1
	if j3 == 1 {
		y = a6
		z = a7
		A = c5
		B = af
		C = 6
		goto a
	}
	c6 = f0
	goto ai
ca:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 8
	jE = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(jE)))
	jF = *(*int32)(unsafe.Add(a, uint32(fU)))
	jG = *(*int32)(unsafe.Add(a, uint32(fU)+4))
	b4 = jF
	fV = jG
	goto cb
cj:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = b4
	*(*int32)(unsafe.Add(a, uint32(fZ)+4)) = b6
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 8
	f0 = 0
	goto o
cc:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	fW = jN
	goto cd
ce:
	jP = m.G0
	b5 = jP - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b5))) = a6
	b6 = b5
	goto cf
cg:
	m.StepsLeft = b - 1
	jR = Fn3059(m, 2, b6)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		goto cj
	}
	fY = jR
	goto ch
ci:
	m.G0 = b6 + 16
	f0 = fY
	goto o
ak:
	m.StepsLeft = b - 1
	Fn4728(m, ag, 2749, v)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		y = ag
		z = c7
		A = c8
		B = v
		C = 7
		goto a
	}
	goto al
am:
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if c9 != 10 {
		*(*int32)(unsafe.Add(a, uint32(v)+12)) = c9
		b7 = v + 12
		a8 = v + 8
		goto an
	}
	G = ag
	H = c9
	w = 2
	x = v
	I = ao
	goto b
ao:
	m.StepsLeft = b - 1
	j9 = Fn4761(m, ag, b7, a8)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		y = ag
		z = b7
		A = a8
		B = v
		C = 8
		goto a
	}
	f1 = j9
	goto ap
aq:
	kc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(v)))
	b8 = kd
	b9 = kc
	goto ar
as:
	f2 = 0
	kf = m.G1
	if kf == 2 {
		goto ck
	}
	ca = b9
	f4 = f2
cl:
	km = m.G1
	if km == 2 {
		goto cm
	}
	f5 = f2
cn:
	kt = m.G1
	if kt == 0 {
		goto co
	}
	cc = f4
cp:
	kv = m.G1
	f6 = 0
	if base.B2i32(kv == f6)|base.B2i32(f5 == f6) != 0 {
		goto cq
	}
	f7 = ca
cr:
	ky = m.G1
	if ky == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	kI = m.G1
	if kI == 1 {
		y = b8
		z = b9
		A = a8
		B = v
		C = 9
		goto a
	}
	ga = f9
	goto at
ck:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 8
	kj = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = *(*int32)(unsafe.Add(a, uint32(f3)))
	kl = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	ca = kk
	f4 = kl
	goto cl
ct:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ca
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = cc
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 8
	f9 = 0
	goto p
cm:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	f5 = ks
	goto cn
co:
	ku = m.G0
	cb = ku - 16
	m.G0 = cb
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(cb))) = b8
	cc = cb
	goto cp
cq:
	m.StepsLeft = b - 1
	kw = Fn3059(m, 2, cc)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto ct
	}
	f7 = kw
	goto cr
cs:
	m.G0 = cc + 16
	f9 = f7
	goto p
au:
	m.G0 = x + 16
	m.StepsLeft = b
	return w
av:
	m.StepsLeft = b - 1
	Fn4097(m, a9)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		y = a9
		z = cd
		A = ce
		B = cf
		C = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ga, gb, gc, gd, ge, y, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, gs, gt, gu, a1, b0, b1, b2, b3, ac, dA, dB, dC, b4 int32
	var b5, a2, b6, b7, b8, gv, gw, gx, gy, gz, gA, gB, e, gC, dD, b9 int32
	var dE, ca, cb, c, gD, dF, cc, gE, gF, gG, gH, gI, dG, gJ, gK, dH int32
	var dI, gL, gM, gN, gO, gP, gQ, gR, dJ, gS, gT, a3, gU, cd, dK, gV int32
	var gW, ce, cf, a4, gX, dL, gY, gZ, cg, g0, dM, g1, g2, dN, a5, g3 int32
	var g4, g5, g6, g7, g8, g9, dO, ha, hb, hc, ch, hd, N, he, hf, ci int32
	var dP, dQ, hg, hh, cj, ck, ad, hi, dR, cl, dS, cm, dT, dU, dV, dW int32
	var dX, v, f, d, dY, ae, t, ar, O, P, G, D, hj, as, hk, hl int32
	var hm, hn, ho, hp, hq, dZ, hr, hs, H, at, ht, hu, hv, hw, hx, hy int32
	var hz, cn, hA, co, hB, hC, d0, d1, d2, hD, hE, hF, d3, hG, hH, d4 int32
	var a6, hI, d5, hJ, d6, hK, Q, hL, cp, hM, d7, d8, af, hN, d9, ea int32
	var hO, hP, hQ, hR, hS, hT, eb, hU, hV, hW, cq, ec, hX, E, hY, a7 int32
	var hZ, a8, h0, h1, h2, h3, ed, U, h4, cr, a9, ee, ef, eg, eh, ei int32
	var ej, au, h5, ba, h6, cs, h7, h8, h9, ia, ib, ek, ic, id, bb, el int32
	var ie, ig, ih, ii, ij, ik, il, em, im, en, V, eo, in, io, ip, ep int32
	var iq, ir, ct, is, eq, it, iu, iv, iw, ix, iy, iz, er, iA, iB, iC int32
	var es, iD, et, iE, bc, iF, bd, iG, iH, iI, iJ, iK, cu, iL, iM, iN int32
	var av, eu, ev, iO, iP, iQ, iR, iS, iT, iU, aw, iV, iW, ew, ex, W int32
	var ey, ax, iX, iY, iZ, ez, i0, i1, cv, i2, be, i3, ay, i4, i5, eA int32
	var i6, bf, i7, eB, i8, bg, i9, ja, jb, cw, jc, cx, jd, je, jf, bh int32
	var bi, bj, jg, jh, ji, jj, jk, jl, cy, jm, jn, jo, eC, jp, az, jq int32
	var jr, js, R, jt, ju, eD, eE, eF, eG, jv, cz, bk, ag, aA, bl, jw int32
	var eH, jx, ah, bm, aB, jy, eI, jz, jA, jB, jC, jD, eJ, jE, jF, bn int32
	var eK, jG, cA, jH, jI, jJ, jK, jL, jM, jN, jO, eL, jP, jQ, cB, jR int32
	var eM, jS, jT, cC, jU, jV, jW, jX, jY, jZ, eN, j0, j1, j2, eO, j3 int32
	var aC, j4, aD, aE, aF, j5, j6, j7, eP, aG, cD, eQ, cE, cF, j8, eR int32
	var bo, bp, j9, ka, kb, cG, kc, kd, ke, kf, kg, eS, kh, ki, eT, eU int32
	var kj, kk, kl, km, kn, ko, kp, eV, kq, kr, bq, ks, cH, eW, kt, ku int32
	var cI, cJ, br, kv, eX, kw, kx, cK, ky, eY, kz, kA, eZ, bs, kB, kC int32
	var kD, kE, kF, kG, kH, e0, kI, kJ, kK, cL, kL, e1, K, kM, kN, cM int32
	var e2, e3, kO, kP, cN, cO, ai, e4, e5, bt, bu, e6, e7, bv, aj, z int32
	var A, w, u, x, kQ, cP, kR, S, e8, bw, e9, I, kS, cQ, fa, fb int32
	var kT, kU, cR, cS, ak, fc, fd, fe, ff, cT, bx, by, bz, kV, kW, bA int32
	var kX, kY, kZ, X, k0, k1, fg, fh, k2, bB, cU, k3, k4, k5, C, cV int32
	var bC, k6, k7, bD, k8, k9, la, al, lb, lc, aH, fi, ld, le, lf, am int32
	var fj, lg, bE, lh, li, lj, lk, fk, bF, ll, fl, bG, L, lm, fm, fn int32
	var ln, cW, lo, lp, lq, lr, ls, cX, lt, lu, lv, aI, fo, fp, lw, lx int32
	var ly, lz, lA, lB, lC, fq, lD, fr, lE, bH, bI, lF, fs, cY, lG, lH int32
	var Y, lI, cZ, ft, lJ, fu, fv, lK, lL, lM, lN, lO, lP, c0, lQ, lR int32
	var lS, fw, lT, fx, fy, c1, lU, c2, aJ, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, c3, aK, T, aL, lV, bJ, lW, lX, lY, c4, an, c5, fI, fJ int32
	var lZ, l6, c6, c7, aM, bK, bL, c8, c9, l7, bM, J, da, Z, l8, l9 int32
	var ma, aN, mb, fK, mc, bN, aO, aP, md, me, mf, db, mg, fL, fM, mh int32
	var fN, bO, bP, dc, mi, mj, mk, fO, ao, bQ, bR, aQ, aa, bS, ap, aR int32
	var ml, mm, mn, bT, aS, aT, mo, dd, mp, mq, mr, ms, mt, aU, mu, mv int32
	var mw, mx, my, ab, aV, aq, fP, fQ, mz, mA, mB, mC, mD, mE, mF, bU int32
	var mG, fR, bV, aW, mH, mI, fS, de, mJ, fT, mK, mL, aX, mM, mN, fU int32
	var fV, mO, bW, df, mP, fW, mQ, mR, aY, dg, mS, dh, fX, bX, aZ, mT int32
	var fY, fZ, f0, mU, mV, di, mW, mX, mY, dj, dk, dl, mZ, m0, m1, m2 int32
	var m3, m4, a0, m5, m6, m7, m8, m9, na, nb, nc, f1, dm, dn, do, dp int32
	var dq, dr, ds, nd, ne, bY, nf, ng, nh, f2, dt, du, dv, dw, f3, dx int32
	var dy, ni, nj, bZ, nk, nl, nm, f4, f5, f6, f7, dz, f8, f9, nn, g int32
	var h, i, j, k, l, n, o, p, q, r, s, no, np, nq, nr, ns int32
	var nt, B, nu, nv, nw int32
	F = 0
	ga = m.G1
	if ga == 2 {
		goto P
	}
	a1 = l0
	b0 = l1
	b1 = l2
	b2 = l3
	b3 = l4
	ac = l5
	dA = F
	dB = F
	dC = F
	b4 = F
	b5 = F
	a2 = F
	b6 = F
	b7 = F
	b8 = F
Q:
	gv = m.G1
	if gv == 2 {
		goto R
	}
	e = F
S:
	gC = m.G1
	if gC == 0 {
		goto T
	}
	ca = dA
	cb = dB
	c = dC
U:
	gD = m.G1
	dF = 0
	if base.B2i32(gD == dF)|base.B2i32(e == dF) != 0 {
		goto V
	}
	N = b4
W:
	he = m.G1
	if he == 0 {
		goto X
	}
	dT = ca
	dU = N
	dV = b5
	dW = a2
	dX = b7
Y:
	v = a1
	f = b0
	d = b1
	dY = dT
	ae = cb
	t = dU
	ar = dV
	O = dW
	P = b6
	G = dX
	D = b8
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj != 0 {
		goto aa
	}
	as = base.B2i32(ae != 2)
ab:
	hk = m.G1
	if as|hk == 0 {
		goto ac
	}
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(e == 1) != 0 {
		goto ad
	}
	E = ae
ae:
	hY = m.G1
	if hY != 0 {
		goto af
	}
	a7 = base.B2i32(E == 2)
ag:
	hZ = m.G1
	if hZ == 0 {
		goto ah
	}
	a8 = a7
ai:
	h0 = m.G1
	if h0|a8 != 0 {
		goto aj
	}
	U = E >> 1
ak:
	h4 = m.G1
	if h4 == 0 {
		goto al
	}
	ej = a8
	au = U
am:
	h5 = m.G1
	if h5 != 0 {
		goto an
	}
	ba = c + 28
ao:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(e == 3) != 0 {
		goto ap
	}
	et = ba
aq:
	iE = m.G1
	if iE != 0 {
		goto ar
	}
	bc = c + 28
as:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 4) != 0 {
		goto at
	}
	az = bc
au:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 5) != 0 {
		goto av
	}
	R = E
aw:
	jt = m.G1
	if jt == 0 {
		goto ax
	}
	bk = az
	ag = au
	aA = O
	bl = P
ay:
	jw = m.G1
	if jw == 0 {
		goto az
	}
	ah = bk
	bm = R
	aB = G
aA:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(e == 6) != 0 {
		goto aB
	}
	aC = bm
aC:
	j4 = m.G1
	if j4 == 0 {
		goto aD
	}
	aD = aA
	aE = bl
	aF = D
aE:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
aG:
	j7 = m.G1
	if j7 == 0 {
		bv = ah
		aj = aC
		z = ag
		A = aD
		w = aE
		u = aB
		x = aF
		goto d
	}
	eP = ah
	aG = aC
	cD = aD
	eQ = aE
	cE = aB
	cF = aF
aH:
	j8 = m.G1
	if j8 == 0 {
		goto aI
	}
	bo = eP
	bp = eQ
aJ:
	j9 = m.G1
	if j9|bo == 0 {
		goto aK
	}
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 8) != 0 {
		goto aL
	}
	e1 = bo
aM:
	K = e1
aN:
	kM = m.G1
	if kM == 0 {
		goto aO
	}
	e6 = aG
	e7 = cD
aP:
	bv = K
	aj = e6
	z = ag
	A = e7
	w = bp
	u = cE
	x = cF
d:
	kQ = m.G1
	if kQ != 0 {
		goto aQ
	}
	cP = base.B2i32(d != 2)
aR:
	kR = m.G1
	if kR == 0 {
		goto aS
	}
	bz = cP
aT:
	kV = m.G1
	if kV == 0 {
		goto aU
	}
	bA = bz
aV:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(e == 9) != 0 {
		goto aW
	}
	X = aj
aX:
	k0 = m.G1
	if k0 == 0 {
		goto aY
	}
	bB = v
	cU = bA
aZ:
	k3 = m.G1
	if base.B2i32(k3 == 0)|base.B2i32(e == 10) != 0 {
		goto a0
	}
a1:
	k5 = m.G1
	if k5 == 0 {
		goto a2
	}
	C = bB
	cV = cU
	bC = X
n:
	k6 = m.G1
	if k6 == 0 {
		goto a3
	}
	bD = cV
a4:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(e == 11) != 0 {
		goto a5
	}
	al = bC
a6:
	lb = m.G1
	lc = m.G1
	if lc != 0 {
		goto a7
	}
	aH = base.B2i32(al == 2)
a8:
	if aH != 0 {
		goto a9
	}
	fi = 1
ba:
	if fi != 0 {
		goto bb
	}
	fH = aH
	c3 = al
	aK = t
	T = z
	aL = A
bc:
	lV = m.G1
	if lV != 0 {
		goto bd
	}
	bJ = c + 24
be:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(e == 15) != 0 {
		goto bf
	}
bg:
	lY = m.G1
	if lY == 0 {
		goto bh
	}
	bM = bJ
	J = c3
	da = aK
	Z = aL
bi:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(e == 16) != 0 {
		goto bj
	}
	aN = da
bk:
	mb = m.G1
	if mb == 0 {
		goto bl
	}
	bN = f
	aO = bM
	aP = aN
bm:
	md = m.G1
	if base.B2i32(md == 0)|base.B2i32(e == 17) != 0 {
		goto bn
	}
	db = bN
bo:
	mg = m.G1
	if mg == 0 {
		goto bp
	}
	bO = db
	bP = aO
	dc = aP
bq:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(e == 18) != 0 {
		goto br
	}
	fO = J
bs:
	ao = C
	bQ = bO
	bR = d
	aQ = bP
	aa = fO
	bS = dc
	ap = T
	aR = Z
e:
	ml = m.G1
	if ml == 0 {
		goto bt
	}
	bT = bQ
	aS = bR
	aT = bS
bu:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(e == 19) != 0 {
		goto bv
	}
bw:
	m9 = m.G1
	if m9 == 0 {
		goto bx
	}
	f1 = ao
	dm = bT
	dn = aS
	do = aQ
	dp = aa
	dq = aT
	dr = ap
	ds = aR
by:
	nd = m.G1
	if nd == 0 {
		goto bz
	}
	bY = f1
bA:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(e == 20) != 0 {
		goto bB
	}
bC:
	nh = m.G1
	if nh == 0 {
		goto bD
	}
	f2 = bY
	dt = dm
	du = dn
	dv = do
	dw = dp
	f3 = dq
	dx = dr
	dy = ds
bE:
	ni = m.G1
	if ni == 0 {
		goto bF
	}
	bZ = f2
bG:
	nk = m.G1
	if base.B2i32(nk == 0)|base.B2i32(e == 21) != 0 {
		goto bH
	}
bI:
	nm = m.G1
	if nm == 0 {
		goto bJ
	}
	f4 = bZ
	f5 = dt
	f6 = du
	f7 = dv
	dz = dw
	f8 = dx
	f9 = dy
bK:
	nn = m.G1
	if nn == 0 {
		goto bL
	}
	m.StepsLeft = b
	return
P:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 60
	ge = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(y)))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+24))
	gl = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(y)+32))
	gn = *(*int32)(unsafe.Add(a, uint32(y)+36))
	gp = *(*int32)(unsafe.Add(a, uint32(y)+40))
	gq = *(*int32)(unsafe.Add(a, uint32(y)+44))
	gr = *(*int32)(unsafe.Add(a, uint32(y)+48))
	gs = *(*int32)(unsafe.Add(a, uint32(y)+52))
	gt = *(*int32)(unsafe.Add(a, uint32(y)+56))
	gu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a1 = gf
	b0 = gu
	b1 = gg
	b2 = gh
	b3 = gi
	ac = gj
	dA = gk
	dB = gl
	dC = gm
	b4 = gn
	b5 = gp
	a2 = gq
	b6 = gr
	b7 = gs
	b8 = gt
	goto Q
a:
	no = m.G2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(np))) = s
	nq = m.G2
	nr = m.G2
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = ns + 4
	nt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(nt)))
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
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 60
	m.StepsLeft = b
	return
R:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	e = gB
	goto S
T:
	dD = m.G0
	b9 = dD - 32
	m.G0 = b9
	dE = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(b9)+28)) = dE
	ca = dD
	cb = dE
	c = b9
	goto U
V:
	cc = 0
	gE = m.G1
	if gE == 2 {
		goto bM
	}
	dH = cc
	dI = cc
bN:
	gL = m.G1
	if gL == 2 {
		goto bO
	}
	dJ = cc
bP:
	gS = m.G1
	if gS == 0 {
		goto bQ
	}
	a3 = dI
bR:
	gU = m.G1
	if gU == 0 {
		goto bS
	}
	cf = dH
	a4 = a3
bT:
	gX = m.G1
	dL = 0
	if base.B2i32(gX == dL)|base.B2i32(dJ == dL) != 0 {
		goto bU
	}
	cg = cf
bV:
	g0 = m.G1
	if g0 == 0 {
		goto bW
	}
	dN = a4
bX:
	a5 = dN
f:
	g3 = m.G1
	if g3 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hd = m.G1
	if hd == 1 {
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
	N = ch
	goto W
bM:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 8
	gI = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(dG)))
	gK = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	dH = gK
	dI = gJ
	goto bN
bZ:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = a4
	*(*int32)(unsafe.Add(a, uint32(dO)+4)) = cf
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 8
	ch = 0
	goto g
bO:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	dJ = gR
	goto bP
bQ:
	gT = *(*int32)(unsafe.Add(a, _consts[34]))
	a3 = gT
	goto bR
bS:
	if a3 != 0 {
		a5 = a3
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, _consts[35]))
	if !(0 <= cd) {
		cf = cd
		a4 = 0
		goto bT
	}
	dK = cd & 16777215
	gV = *(*int32)(unsafe.Add(a, _consts[24]))
	if dK < gV {
		goto b0
	}
	ce = 0
b1:
	*(*int32)(unsafe.Add(a, _consts[34])) = ce
	ch = ce
	goto g
b0:
	gW = *(*int32)(unsafe.Add(a, uint32(dK<<4)+uint32(_consts[25])))
	ce = gW
	goto b1
bU:
	m.StepsLeft = b - 1
	gY = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		goto bZ
	}
	cg = gY
	goto bV
bW:
	if cg < 0 {
		a5 = a4
		goto f
	}
	dM = cg & 16777215
	g1 = *(*int32)(unsafe.Add(a, _consts[24]))
	if g1 <= dM {
		a5 = 0
		goto f
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dM<<4)+uint32(_consts[25])))
	dN = g2
	goto bX
bY:
	ch = a5
	goto g
X:
	hf = *(*int32)(unsafe.Add(a, _consts[33]))
	if N == hf {
		goto b2
	}
	ci = *(*int32)(unsafe.Add(a, _consts[36]))
	if ci != 0 {
		ck = ci
		goto o
	}
	dP = *(*int32)(unsafe.Add(a, _consts[37]))
	if dP < 0 {
		ck = ci
		goto o
	}
	dQ = dP & 16777215
	hg = *(*int32)(unsafe.Add(a, _consts[24]))
	if dQ < hg {
		goto b3
	}
	cj = 0
b4:
	*(*int32)(unsafe.Add(a, _consts[36])) = cj
	ck = cj
o:
	ad = ck
b5:
	switch ad {
	case 0, 2:
		goto p
	default:
	}
	if N == ad {
		goto p
	}
	cl = ad
	dS = a2
	cm = N
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cl
	dT = cm
	dU = 1
	dV = cl
	dW = dS
	dX = 0
	goto Y
p:
	hi = base.B2i32(N == ad)
	if N == ad {
		goto b7
	}
	dR = 0
b8:
	cl = dR
	dS = hi
	cm = 0
	goto b6
b2:
	ad = 0
	goto b5
b3:
	hh = *(*int32)(unsafe.Add(a, uint32(dQ<<4)+uint32(_consts[25])))
	cj = hh
	goto b4
b7:
	dR = N
	goto b8
aa:
	as = dY
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	bv = as
	aj = ae
	z = 67108864
	A = O
	w = P
	u = G
	x = D
	goto d
ad:
	hm = m.G1
	if hm == 2 {
		goto b9
	}
	H = ae
	at = 16789382
ca:
	ht = m.G1
	if ht == 2 {
		goto cb
	}
	cn = 0
cc:
	hA = m.G1
	if hA != 0 {
		goto cd
	}
	co = H & 1
ce:
	hB = m.G1
	if hB != 0 {
		goto cf
	}
	if co != 0 {
		af = H
		goto b
	}
	if H == 0 {
		goto q
	}
	if H&2 != 0 {
		goto q
	}
	hC = *(*int32)(unsafe.Add(a, uint32(H)))
	if hC&31 == 10 {
		af = H
		goto b
	}
q:
	m.StepsLeft = b - 1
	d0 = Fn6087(m, at)
	a = m.M
	b = m.StepsLeft
	d1 = d0
	d2 = base.B2i32(11 < uint32(d0))
cg:
	hD = m.G1
	if d2|hD == 0 {
		goto ch
	}
	hF = m.G1
	d3 = 0
	if base.B2i32(hF == d3)|base.B2i32(cn == d3) != 0 {
		goto ci
	}
	d4 = at
cj:
	a6 = d4
ck:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(cn == 1) != 0 {
		goto cl
	}
	Q = a6
cm:
	hL = m.G1
	if hL == 0 {
		goto cn
	}
	d8 = H
co:
	af = d8
b:
	hN = m.G1
	if hN == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ec = 1
	hX = m.G1
	if hX == ec {
		g = v
		h = f
		i = d
		j = as
		k = ae
		l = t
		n = ar
		o = O
		p = P
		q = G
		r = D
		s = ec
		goto a
	}
	E = cq
	goto ae
b9:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 8
	hq = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(dZ)))
	hs = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	H = hr
	at = hs
	goto ca
r:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = ea
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = H
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = d9
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 8
	cq = 0
	goto h
cb:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	cn = hz
	goto cc
cd:
	co = 0
	goto ce
cf:
	d1 = co
	d2 = 0
	goto cg
ch:
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(d1<<3)+uint32(_consts[38]))))
	a6 = hE
	goto ck
ci:
	m.StepsLeft = b - 1
	hG = Fn7934(m, at)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		d9 = at
		ea = 0
		goto r
	}
	d4 = hG
	goto cj
cl:
	d5 = 0
	m.StepsLeft = b - 1
	hJ = Fn8756(m, H, a6, d5, d5)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	hK = m.G1
	if hK == d6 {
		d9 = a6
		ea = d6
		goto r
	}
	Q = hJ
	goto cm
cn:
	cp = 2
	if Q == 10 {
		af = cp
		goto b
	}
	if Q&1 != 0 {
		goto cq
	}
	if Q == 0 {
		af = cp
		goto b
	}
	if Q&2 != 0 {
		af = cp
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if hM&31 != 10 {
		goto cr
	}
	d7 = Q
cs:
	d8 = d7
	goto co
cq:
	cq = Q
	goto h
cr:
	d7 = 2
	goto cs
cp:
	cq = af
	goto h
af:
	a7 = as
	goto ag
ah:
	if a7 != 0 {
		ej = a7
		au = ar
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = E
	a8 = base.B2i32(E&1 == 0)
	goto ai
aj:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 2) != 0 {
		goto ct
	}
	ed = ar
cu:
	U = ed
	goto ak
ct:
	m.StepsLeft = b - 1
	h2 = Fn5895(m, E)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		g = v
		h = f
		i = d
		j = a8
		k = E
		l = t
		n = ar
		o = O
		p = P
		q = G
		r = D
		s = 2
		goto a
	}
	ed = h2
	goto cu
al:
	cr = U & 503316480
	if cr != 335544320 {
		goto cv
	}
	a9 = 3
i:
	ee = int32(uint32(U)>>5) & 128
	ef = int32(uint32(U) >> 4)
	eg = ee | (ef&2048 | U<<6&64)
	eh = eg | ef&1024
	ei = a9 | eh
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ei
	bv = ei
	aj = eh
	z = U
	A = eg
	w = ee
	u = G
	x = D
	goto d
cv:
	if cr == 268435456 {
		a9 = 2
		goto i
	}
	if cr != 67108864 {
		a9 = 0
		goto i
	}
	a9 = 1
	goto i
an:
	ba = ej
	goto ao
ap:
	cs = 0
	h7 = m.G1
	if h7 == 2 {
		goto cw
	}
	bb = ba
	el = cs
cx:
	ie = m.G1
	if ie == 2 {
		goto cy
	}
	em = cs
cz:
	im = m.G1
	if im == 0 {
		goto cA
	}
	V = el
	eo = cs
cB:
	in = m.G1
	if in == 0 {
		goto cC
	}
cD:
	ip = m.G1
	ep = 0
	if base.B2i32(ip == ep)|base.B2i32(em == ep) != 0 {
		goto cE
	}
	ct = V
cF:
	is = m.G1
	if is == 0 {
		goto cG
	}
cH:
	eq = ct
cI:
	it = m.G1
	if it == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iD = m.G1
	if iD == 1 {
		g = v
		h = f
		i = d
		j = ba
		k = E
		l = t
		n = au
		o = O
		p = P
		q = G
		r = D
		s = 3
		goto a
	}
	et = es
	goto aq
cw:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 8
	ib = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(ek)))
	id = *(*int32)(unsafe.Add(a, uint32(ek)+4))
	bb = ic
	el = id
	goto cx
cK:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = 0
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(er))) = bb
	*(*int32)(unsafe.Add(a, uint32(er)+4)) = V
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 8
	es = 0
	goto s
cy:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	em = il
	goto cz
cA:
	en = *(*int32)(unsafe.Add(a, uint32(bb)))
	V = en
	eo = base.B2i32(en == 0)
	goto cB
cC:
	if eo != 0 {
		goto t
	}
	if V&3 != 0 {
		goto t
	}
	io = *(*int32)(unsafe.Add(a, uint32(V)))
	if io&31 == 5 {
		eq = V
		goto cI
	}
t:
	goto cD
cE:
	m.StepsLeft = b - 1
	iq = Fn6088(m, V, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		goto cK
	}
	ct = iq
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(bb))) = ct
	goto cH
cJ:
	es = eq
	goto s
ar:
	bc = et
	goto as
at:
	bd = 0
	iG = m.G1
	if iG == 2 {
		goto cL
	}
	av = bc
	eu = bd
	ev = bd
cM:
	iO = m.G1
	if iO == 2 {
		goto cN
	}
	aw = bd
cO:
	iV = m.G1
	if iV == 0 {
		goto cP
	}
	W = eu
	ey = bd
	ax = ev
cQ:
	iX = m.G1
	if iX == 0 {
		goto cR
	}
cS:
	iZ = m.G1
	ez = 0
	if base.B2i32(iZ == ez)|base.B2i32(aw == ez) != 0 {
		goto cT
	}
	cv = W
cU:
	i2 = m.G1
	if i2 == 0 {
		goto cV
	}
cW:
	be = cv
cX:
	i3 = m.G1
	if i3 != 0 {
		goto cY
	}
	ay = ax + 12
cZ:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(aw == 1) != 0 {
		goto c0
	}
	bf = be
c1:
	i7 = m.G1
	if i7 == 0 {
		goto c2
	}
	bg = bf
c3:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(aw == 2) != 0 {
		goto c4
	}
c5:
	jb = m.G1
	if jb == 0 {
		goto c6
	}
	cw = bg
c7:
	jc = m.G1
	if jc == 0 {
		goto c8
	}
	cx = cw
c9:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(aw == 3) != 0 {
		goto da
	}
db:
	jf = m.G1
	if jf == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jp = m.G1
	if jp == 1 {
		g = v
		h = f
		i = d
		j = bc
		k = E
		l = t
		n = au
		o = O
		p = P
		q = G
		r = D
		s = 4
		goto a
	}
	az = eC
	goto au
cL:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 12
	iK = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(iK)))
	iL = *(*int32)(unsafe.Add(a, uint32(cu)))
	iM = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	av = iL
	eu = iM
	ev = iN
	goto cM
c:
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = bj
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 4
	jl = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = bh
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = ax
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 12
	eC = 0
	goto u
cN:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	aw = iU
	goto cO
cP:
	iW = m.G0
	ew = iW - 16
	m.G0 = ew
	ex = *(*int32)(unsafe.Add(a, uint32(av)))
	W = ex
	ey = base.B2i32(ex == 0)
	ax = ew
	goto cQ
cR:
	if ey != 0 {
		goto v
	}
	if W&3 != 0 {
		goto v
	}
	iY = *(*int32)(unsafe.Add(a, uint32(W)))
	if iY&31 == 5 {
		be = W
		goto cX
	}
v:
	goto cS
cT:
	m.StepsLeft = b - 1
	i0 = Fn6088(m, W, 5, 16860564, 3377)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		bh = av
		bi = W
		bj = 0
		goto c
	}
	cv = i0
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(av))) = cv
	goto cW
cY:
	ay = av
	goto cZ
c0:
	m.StepsLeft = b - 1
	i5 = Fn7608(m, be, ay)
	a = m.M
	b = m.StepsLeft
	eA = 1
	i6 = m.G1
	if i6 == eA {
		bh = ay
		bi = be
		bj = eA
		goto c
	}
	bf = i5
	goto c1
c2:
	if bf != 0 {
		cw = bf
		goto c7
	}
	eB = *(*int32)(unsafe.Add(a, _consts[21]))
	i8 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if i8 != 0 {
		cx = eB
		goto c9
	}
	bg = eB
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn3987(m, bg, 16867822, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		bh = ay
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
	m.G0 = ax + 16
	eC = cw
	goto u
da:
	m.StepsLeft = b - 1
	Fn3987(m, cx, 16831799, 0)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		bh = ay
		bi = cx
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
	jr = Fn5057(m, az)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		g = v
		h = f
		i = d
		j = az
		k = E
		l = t
		n = au
		o = O
		p = P
		q = G
		r = D
		s = 5
		goto a
	}
	R = jr
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = R
	ju = *(*int32)(unsafe.Add(a, uint32(R&3<<2)+uint32(_consts[39])))
	eD = R << 5 & 4096
	eE = R << 4
	eF = 58
	m.StepsLeft = b - 1
	eG = Fn9828(m, az, eF)
	a = m.M
	b = m.StepsLeft
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(eG))))
	if jv == eF {
		goto dd
	}
	cz = 0
de:
	bk = cz
	ag = ju | (eD | (eE&32768 | int32(uint32(R)>>6)&1) | eE&16384)
	aA = base.B2i32(cz == 0)
	bl = eD
	goto ay
dd:
	cz = eG
	goto de
az:
	if aA != 0 {
		eP = bk
		aG = R
		cD = aA
		eQ = bl
		cE = G
		cF = D
		goto aH
	}
	eH = 1
	jx = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ah = bk + eH
	bm = jx
	aB = eH
	goto aA
aB:
	eI = 0
	jz = m.G1
	if jz == 2 {
		goto df
	}
	bn = bm
	eK = eI
dg:
	jG = m.G1
	if jG != 0 {
		goto dh
	}
	cA = 0
di:
	jH = m.G1
	jI = m.G1
	if jI == 2 {
		goto dj
	}
	eL = eI
dk:
	if base.B2i32(jH == 0)|base.B2i32(eL == 0) != 0 {
		goto dl
	}
	cB = bn
dm:
	jR = m.G1
	if jR == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j3 = m.G1
	if j3 == 1 {
		g = v
		h = f
		i = d
		j = ah
		k = bm
		l = t
		n = ag
		o = aA
		p = bl
		q = aB
		r = D
		s = 6
		goto a
	}
	aC = eO
	goto aC
do:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bn
	*(*int32)(unsafe.Add(a, uint32(eN)+4)) = cA
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 8
	eO = 0
	goto w
df:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 8
	jD = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(jD)))
	jE = *(*int32)(unsafe.Add(a, uint32(eJ)))
	jF = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	bn = jE
	eK = jF
	goto dg
dh:
	cA = eK
	goto di
dj:
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL - 4
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	eL = jO
	goto dk
dl:
	m.StepsLeft = b - 1
	jP = Fn3562(m, bn)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		goto do
	}
	cB = jP
	goto dm
dn:
	if cB < 0 {
		cC = cA
		goto x
	}
	eM = cB & 16777215
	jS = *(*int32)(unsafe.Add(a, _consts[24]))
	if jS <= eM {
		cC = 0
		goto x
	}
	jT = *(*int32)(unsafe.Add(a, uint32(eM<<4)+uint32(_consts[25])))
	cC = jT
x:
	eO = cC
	goto w
aD:
	aD = c + 20
	aE = c + 16
	aF = c + 24
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5059(m, ah, aC, aD, aE, aF)
	a = m.M
	b = m.StepsLeft
	j6 = m.G1
	if j6 == 1 {
		g = v
		h = f
		i = d
		j = ah
		k = aC
		l = t
		n = ag
		o = aD
		p = aE
		q = aB
		r = aF
		s = 7
		goto a
	}
	goto aG
aI:
	eR = aG & 4
	bo = base.B2i32(eR == 0)
	bp = eR
	goto aJ
aK:
	ka = *(*int32)(unsafe.Add(a, _consts[33]))
	K = ka
	goto aN
aL:
	cG = 0
	kc = m.G1
	if kc == 2 {
		goto dp
	}
	eT = cG
	eU = cG
dq:
	kj = m.G1
	if kj == 2 {
		goto dr
	}
	eV = cG
ds:
	kq = m.G1
	if kq == 0 {
		goto dt
	}
	bq = eU
du:
	ks = m.G1
	if ks == 0 {
		goto dv
	}
	cJ = eT
	br = bq
dw:
	kv = m.G1
	eX = 0
	if base.B2i32(kv == eX)|base.B2i32(eV == eX) != 0 {
		goto dx
	}
	cK = cJ
dy:
	ky = m.G1
	if ky == 0 {
		goto dz
	}
	eZ = br
dA:
	bs = eZ
j:
	kB = m.G1
	if kB == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	kL = m.G1
	if kL == 1 {
		g = v
		h = f
		i = d
		j = bo
		k = aG
		l = t
		n = ag
		o = cD
		p = bp
		q = cE
		r = cF
		s = 8
		goto a
	}
	e1 = cL
	goto aM
dp:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(eS)))
	ki = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	eT = ki
	eU = kh
	goto dq
dC:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 4
	kH = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = br
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = cJ
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK + 8
	cL = 0
	goto k
dr:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	eV = kp
	goto ds
dt:
	kr = *(*int32)(unsafe.Add(a, _consts[34]))
	bq = kr
	goto du
dv:
	if bq != 0 {
		bs = bq
		goto j
	}
	cH = *(*int32)(unsafe.Add(a, _consts[35]))
	if !(0 <= cH) {
		cJ = cH
		br = 0
		goto dw
	}
	eW = cH & 16777215
	kt = *(*int32)(unsafe.Add(a, _consts[24]))
	if eW < kt {
		goto dD
	}
	cI = 0
dE:
	*(*int32)(unsafe.Add(a, _consts[34])) = cI
	cL = cI
	goto k
dD:
	ku = *(*int32)(unsafe.Add(a, uint32(eW<<4)+uint32(_consts[25])))
	cI = ku
	goto dE
dx:
	m.StepsLeft = b - 1
	kw = Fn3608(m)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto dC
	}
	cK = kw
	goto dy
dz:
	if cK < 0 {
		bs = br
		goto j
	}
	eY = cK & 16777215
	kz = *(*int32)(unsafe.Add(a, _consts[24]))
	if kz <= eY {
		bs = 0
		goto j
	}
	kA = *(*int32)(unsafe.Add(a, uint32(eY<<4)+uint32(_consts[25])))
	eZ = kA
	goto dA
dB:
	cL = bs
	goto k
aO:
	kN = *(*int32)(unsafe.Add(a, _consts[33]))
	if K == kN {
		goto dF
	}
	cM = *(*int32)(unsafe.Add(a, _consts[36]))
	if cM != 0 {
		cO = cM
		goto y
	}
	e2 = *(*int32)(unsafe.Add(a, _consts[37]))
	if e2 < 0 {
		cO = cM
		goto y
	}
	e3 = e2 & 16777215
	kO = *(*int32)(unsafe.Add(a, _consts[24]))
	if e3 < kO {
		goto dG
	}
	cN = 0
dH:
	*(*int32)(unsafe.Add(a, _consts[36])) = cN
	cO = cN
y:
	ai = cO
dI:
	switch ai {
	case 0, 2:
		goto z
	default:
	}
	if aG&1048576 != 0 {
		bt = ai
		bu = K
		goto A
	}
	if K == ai {
		goto z
	}
	bt = ai
	bu = K
A:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bt
	e6 = bu
	e7 = bt
	goto aP
z:
	if K == ai {
		goto dJ
	}
	e4 = 0
dK:
	if bp != 0 {
		goto dL
	}
	e5 = e4
dM:
	bt = e5
	bu = 0
	goto A
dF:
	ai = 0
	goto dI
dG:
	kP = *(*int32)(unsafe.Add(a, uint32(e3<<4)+uint32(_consts[25])))
	cN = kP
	goto dH
dJ:
	e4 = K
	goto dK
dL:
	e5 = K
	goto dM
aQ:
	cP = bv
	goto aR
aS:
	if cP != 0 {
		bz = base.B2i32(t&1 == 0)
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	e8 = base.B2i32(S&5 == 1)
	if S&5 == 1 {
		goto dN
	}
	bw = 0
dO:
	e9 = base.B2i32(S&4 == 0)
	if S&4 == 0 {
		ao = v
		bQ = e9
		bR = S
		aQ = e8
		aa = bw
		bS = t
		ap = z
		aR = A
		goto e
	}
	if u != 0 {
		ao = v
		bQ = e9
		bR = S
		aQ = e8
		aa = bw
		bS = t
		ap = z
		aR = A
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	kS = base.B2i32(I != I)
	if I != I {
		goto dP
	}
	ak = 0
dQ:
	switch ak {
	case 0, 2:
		ff = kS
		goto B
	default:
	}
	fc = 0
	fd = base.B2i32(S&1048576 == fc)
	if fd == fc {
		cT = fd
		bx = ak
		by = I
		goto C
	}
	fe = base.B2i32(I == ak)
	if I == ak {
		ff = fe
		goto B
	}
	cT = fe
	bx = ak
	by = I
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	ao = v
	bQ = cT
	bR = by
	aQ = I
	aa = bw
	bS = bx
	ap = z
	aR = A
	goto e
dN:
	bw = int32(uint32(S)>>4) & 256
	goto dO
B:
	cT = ff
	bx = I
	by = 0
	goto C
dP:
	cQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if cQ != 0 {
		cS = cQ
		goto D
	}
	fa = *(*int32)(unsafe.Add(a, _consts[37]))
	if fa < 0 {
		cS = cQ
		goto D
	}
	fb = fa & 16777215
	kT = *(*int32)(unsafe.Add(a, _consts[24]))
	if fb < kT {
		goto dR
	}
	cR = 0
dS:
	*(*int32)(unsafe.Add(a, _consts[36])) = cR
	cS = cR
D:
	ak = cS
	goto dQ
dR:
	kU = *(*int32)(unsafe.Add(a, uint32(fb<<4)+uint32(_consts[25])))
	cR = kU
	goto dS
aU:
	if bz != 0 {
		C = v
		cV = bz
		bC = aj
		goto n
	}
	kW = *(*int32)(unsafe.Add(a, _consts[40]))
	bA = kW
	goto aV
aW:
	m.StepsLeft = b - 1
	kY = Fn4754(m, d, bA)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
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
	X = kY
	goto aX
aY:
	k1 = base.B2i32(X == 2)
	if X == 2 {
		C = v
		cV = k1
		bC = X
		goto n
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fh = base.B2i32(fg == 2)
	if fg == 2 {
		f4 = v
		f5 = f
		f6 = d
		f7 = fh
		dz = X
		f8 = z
		f9 = A
		goto bK
	}
	k2 = *(*int32)(unsafe.Add(a, _consts[21]))
	bB = k2
	cU = fh
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3987(m, bB, 16890259, 0)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		g = bB
		h = f
		i = d
		j = cU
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
	k7 = *(*int32)(unsafe.Add(a, _consts[41]))
	bD = k7
	goto a4
a5:
	m.StepsLeft = b - 1
	k9 = Fn4754(m, d, bD)
	a = m.M
	b = m.StepsLeft
	la = m.G1
	if la == 1 {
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
	al = k9
	goto a6
a7:
	aH = bD
	goto a8
a9:
	fi = lb
	goto ba
bb:
	ld = m.G1
	if base.B2i32(ld == 0)|base.B2i32(e == 12) != 0 {
		goto dT
	}
	am = al
dU:
	fj = 1
	lg = m.G1
	if lg != 0 {
		goto dV
	}
	bE = base.B2i32(am&fj == 0)
dW:
	lh = m.G1
	if bE|lh == 0 {
		bF = am >> (uint(fj) % 32)
		goto dX
	}
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(e == 13) != 0 {
		goto dY
	}
	fk = am
dZ:
	bF = fk
dX:
	ll = m.G1
	if ll == 0 {
		goto d0
	}
	bG = bE
	L = z
d1:
	lm = m.G1
	if lm|bG == 0 {
		goto d2
	}
	ln = m.G1
	if base.B2i32(ln == 0)|base.B2i32(e == 14) != 0 {
		goto d3
	}
	fx = bF
d4:
	fy = bG
	c1 = fx
d5:
	lU = m.G1
	if lU == 0 {
		goto d6
	}
	fD = fy
	fE = c1
	fF = t
	fG = A
d7:
	fH = fD
	c3 = fE
	aK = fF
	T = L
	aL = fG
	goto bc
dT:
	m.StepsLeft = b - 1
	le = Fn6092(m, al)
	a = m.M
	b = m.StepsLeft
	lf = m.G1
	if lf == 1 {
		g = C
		h = f
		i = d
		j = aH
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
	am = le
	goto dU
dV:
	bE = aH
	goto dW
dY:
	m.StepsLeft = b - 1
	lj = Fn5895(m, am)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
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
	fk = lj
	goto dZ
d0:
	fl = bF | z
	bG = base.B2i32(fl+1073741824 < 0)
	L = fl
	goto d1
d2:
	fm = 1
	fn = L << (uint(fm) % 32)
	fy = fn
	c1 = fn | fm
	goto d5
d3:
	cW = 0
	lo = m.G1
	if lo == 2 {
		goto d8
	}
	aI = L
	fo = cW
	fp = cW
d9:
	lw = m.G1
	if lw == 2 {
		goto ea
	}
	fq = cW
eb:
	lD = m.G1
	if lD == 0 {
		goto ec
	}
	bH = fo
	bI = fp
ed:
	lF = m.G1
	fs = 0
	if base.B2i32(lF == fs)|base.B2i32(fq == fs) != 0 {
		goto ee
	}
	Y = bH
ef:
	lI = m.G1
	if lI == 0 {
		goto eg
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lT = m.G1
	if lT == 1 {
		g = C
		h = f
		i = d
		j = bG
		k = bF
		l = t
		n = L
		o = A
		p = w
		q = u
		r = x
		s = 14
		goto a
	}
	fx = fw
	goto d4
d8:
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr - 12
	ls = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(ls)))
	lt = *(*int32)(unsafe.Add(a, uint32(cX)))
	lu = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	aI = lt
	fo = lu
	fp = lv
	goto d9
eh:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aI
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(c0)+8)) = bI
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 12
	fw = 0
	goto E
ea:
	lx = m.G2
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = lz - 4
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	fq = lC
	goto eb
ec:
	fr = aI >> 31
	lE = *(*int32)(unsafe.Add(a, _consts[42]))
	bH = lE
	bI = fr ^ aI - fr
	goto ed
ee:
	cY = 1
	m.StepsLeft = b - 1
	lG = Fn3246(m, bH, cY, cY)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == cY {
		goto eh
	}
	Y = lG
	goto ef
eg:
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cZ&16384 != 0 {
		goto ei
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = bI
	fu = cZ
	fv = 1
ej:
	*(*int32)(unsafe.Add(a, uint32(Y+12))) = fv
	if aI < 0 {
		goto ek
	}
el:
	fw = Y
	goto E
ei:
	ft = cZ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	fu = ft
	fv = bI
	goto ej
ek:
	*(*int32)(unsafe.Add(a, uint32(Y))) = fu & -8193
	goto el
d6:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c1
	c2 = L & 503316480
	if c2 != 335544320 {
		goto em
	}
	aJ = 3
l:
	fz = int32(uint32(L)>>5) & 128
	fA = int32(uint32(L) >> 4)
	fB = fA & 1024
	fC = aJ | (fz | (fA&2048 | L<<6&64) | fB)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fC
	fD = fC
	fE = aJ
	fF = fB
	fG = fz
	goto d7
em:
	if c2 == 268435456 {
		aJ = 2
		goto l
	}
	if c2 != 67108864 {
		aJ = 0
		goto l
	}
	aJ = 1
	goto l
bd:
	bJ = fH
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5061(m, d, bJ)
	a = m.M
	b = m.StepsLeft
	lX = m.G1
	if lX == 1 {
		g = C
		h = f
		i = d
		j = bJ
		k = c3
		l = aK
		n = T
		o = aL
		p = w
		q = u
		r = x
		s = 15
		goto a
	}
	goto bg
bh:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if c4&4 == 0 {
		c8 = aK
		c9 = aL
		goto F
	}
	if u != 0 {
		c8 = aK
		c9 = aL
		goto F
	}
	an = *(*int32)(unsafe.Add(a, _consts[33]))
	if an == an {
		goto en
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if c5 != 0 {
		c7 = c5
		goto G
	}
	fI = *(*int32)(unsafe.Add(a, _consts[37]))
	if fI < 0 {
		c7 = c5
		goto G
	}
	fJ = fI & 16777215
	lZ = *(*int32)(unsafe.Add(a, _consts[24]))
	if fJ < lZ {
		goto eo
	}
	c6 = 0
ep:
	*(*int32)(unsafe.Add(a, _consts[36])) = c6
	c7 = c6
G:
	aM = c7
eq:
	switch aM {
	case 0, 2:
		goto H
	default:
	}
	if c4&1048576 != 0 {
		bK = aM
		bL = an
		goto I
	}
	if an == aM {
		goto H
	}
	bK = aM
	bL = an
I:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bK
	c8 = bK
	c9 = bL
F:
	l7 = *(*int32)(unsafe.Add(a, _consts[43]))
	bM = l7
	J = c4
	da = c8
	Z = c9
	goto bi
H:
	bK = an
	bL = 0
	goto I
en:
	aM = 0
	goto eq
eo:
	l6 = *(*int32)(unsafe.Add(a, uint32(fJ<<4)+uint32(_consts[25])))
	c6 = l6
	goto ep
bj:
	m.StepsLeft = b - 1
	l9 = Fn4754(m, d, bM)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		g = C
		h = f
		i = d
		j = bM
		k = J
		l = da
		n = T
		o = Z
		p = w
		q = u
		r = x
		s = 16
		goto a
	}
	aN = l9
	goto bk
bl:
	if f == 0 {
		goto J
	}
	if aN == 2 {
		goto J
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)))
	mc = base.B2i32(fK != 2)
	if fK != 2 {
		f1 = C
		dm = f
		dn = d
		do = mc
		dp = J
		dq = aN
		dr = T
		ds = Z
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
	me = Fn5058(m, d, bN, aO, aP)
	a = m.M
	b = m.StepsLeft
	mf = m.G1
	if mf == 1 {
		g = C
		h = bN
		i = d
		j = aO
		k = J
		l = aP
		n = T
		o = Z
		p = w
		q = u
		r = x
		s = 17
		goto a
	}
	db = me
	goto bo
bp:
	fL = 0
	fM = base.B2i32(db == fL)
	if u&base.B2i32(fM == fL) != 0 {
		f2 = C
		dt = fM
		du = d
		dv = aO
		dw = J
		f3 = aP
		dx = T
		dy = Z
		goto bE
	}
	mh = base.B2i32(J&5 == 1)
	if J&5 == 1 {
		goto er
	}
	fN = 0
es:
	bO = c + 12
	bP = fN
	dc = mh
	goto bq
er:
	fN = int32(uint32(J)>>4) & 256
	goto es
br:
	m.StepsLeft = b - 1
	mj = Fn8352(m, d, bO, bP)
	a = m.M
	b = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		g = C
		h = bO
		i = d
		j = bP
		k = J
		l = dc
		n = T
		o = Z
		p = w
		q = u
		r = x
		s = 18
		goto a
	}
	fO = mj
	goto bs
bt:
	mm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bT = c + 24
	aS = mm
	aT = mn
	goto bu
bv:
	dd = 0
	mp = m.G1
	if mp == 2 {
		goto et
	}
	ab = bT
	aV = aa
	aq = aS
	fP = dd
	fQ = dd
eu:
	mz = m.G1
	if mz == 2 {
		goto ev
	}
	bU = dd
ew:
	mG = m.G1
	if mG == 0 {
		goto ex
	}
	bV = fP
	aW = fQ
ey:
	mH = m.G1
	if mH == 0 {
		goto ez
	}
eA:
	mI = m.G1
	if aq != 0 {
		goto eB
	}
	fS = 1
eC:
	de = 0
	mJ = m.G1
	if base.B2i32(mJ == de)|base.B2i32(bU == de) != 0 {
		goto eD
	}
	fT = de
eE:
	if fT != 0 {
		goto eF
	}
	aX = aq
eG:
	mM = m.G1
	if mM == 0 {
		goto eH
	}
	bW = ab
	df = aX
eI:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(bU == 1) != 0 {
		goto eJ
	}
eK:
	mR = m.G1
	if mR == 0 {
		goto eL
	}
	aY = bW
	dg = df
K:
	mS = m.G1
	if mS == 0 {
		goto eM
	}
	fX = dg
eN:
	bX = aY
	aZ = fX
L:
	mT = m.G1
	if mT == 0 {
		goto eO
	}
	fZ = bX
	f0 = aZ
eP:
	mU = m.G1
	if mU == 0 {
		goto eQ
	}
	di = fZ
eR:
	mW = m.G1
	if base.B2i32(mW == 0)|base.B2i32(bU == 2) != 0 {
		goto eS
	}
eT:
	mY = m.G1
	if mY == 0 {
		goto eU
	}
M:
	m8 = m.G1
	if m8 == 1 {
		g = ao
		h = bT
		i = aS
		j = aQ
		k = aa
		l = aT
		n = ap
		o = aR
		p = w
		q = u
		r = x
		s = 19
		goto a
	}
	goto bw
et:
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 20
	mt = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(aU)))
	mv = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	mw = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	mx = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	my = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	ab = mu
	aV = mv
	aq = mw
	fP = my
	fQ = mx
	goto eu
m:
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = dl
	m1 = m.G2
	m2 = m.G2
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(m1))) = m3 + 4
	m4 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = dj
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = bV
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 + 20
	goto M
ev:
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC - 4
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	bU = mF
	goto ew
ex:
	fR = *(*int32)(unsafe.Add(a, uint32(ab)))
	bV = fR & 4
	aW = fR
	goto ey
ez:
	if aT != 0 {
		aY = ab
		dg = aq
		goto K
	}
	if aW&5 != 1 {
		aY = ab
		dg = aq
		goto K
	}
	goto eA
eB:
	fS = mI
	goto eC
eD:
	fT = fS
	goto eE
eF:
	m.StepsLeft = b - 1
	mK = Fn3611(m)
	a = m.M
	b = m.StepsLeft
	mL = m.G1
	if mL == 1 {
		dj = ab
		dk = aq
		dl = 0
		goto m
	}
	aX = mK
	goto eG
eH:
	mN = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	if mN != 1 {
		fV = aX
		goto N
	}
	m.StepsLeft = b - 1
	fU = Fn3559(m, aX)
	a = m.M
	b = m.StepsLeft
	if fU != 0 {
		fV = fU
		goto N
	}
	bX = ab
	aZ = base.B2i32(aV&32512 == 0)
	goto L
N:
	mO = *(*int32)(unsafe.Add(a, _consts[21]))
	bW = mO
	df = fV
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn3987(m, bW, 16885211, 0)
	a = m.M
	b = m.StepsLeft
	fW = 1
	mQ = m.G1
	if mQ == fW {
		dj = bW
		dk = df
		dl = fW
		goto m
	}
	goto eK
eL:
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	dh = base.B2i32(aV&32512 == 0)
	if aV&32512 == 0 {
		bX = aY
		aZ = dh
		goto L
	}
	if bV != 0 {
		fZ = aY
		f0 = dh
		goto eP
	}
	fX = dh
	goto eN
eO:
	if aZ != 0 {
		goto O
	}
	if bV != 0 {
		goto O
	}
	fY = aW | 4096
eV:
	*(*int32)(unsafe.Add(a, uint32(bX))) = fY
eW:
	goto M
O:
	if aZ == 0 {
		goto eW
	}
	fY = aW & -4097
	goto eV
eQ:
	mV = *(*int32)(unsafe.Add(a, _consts[21]))
	di = mV
	goto eR
eS:
	m.StepsLeft = b - 1
	Fn3987(m, di, 16885420, 0)
	a = m.M
	b = m.StepsLeft
	mX = m.G1
	if mX == 1 {
		dj = di
		dk = f0
		dl = 2
		goto m
	}
	goto eT
eU:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b2))) = ap
	na = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ao))) = na
	nb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b3))) = nb
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = aT
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS
	nc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ac+12))) = nc
	*(*int32)(unsafe.Add(a, uint32(ac+8))) = aa
	m.G0 = c + 32
	m.StepsLeft = b
	return
bz:
	ne = *(*int32)(unsafe.Add(a, _consts[21]))
	bY = ne
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn3987(m, bY, 16890185, 0)
	a = m.M
	b = m.StepsLeft
	ng = m.G1
	if ng == 1 {
		g = bY
		h = dm
		i = dn
		j = do
		k = dp
		l = dq
		n = dr
		o = ds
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
	nj = *(*int32)(unsafe.Add(a, _consts[21]))
	bZ = nj
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn3987(m, bZ, 16890206, 0)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		g = bZ
		h = dt
		i = du
		j = dv
		k = dw
		l = f3
		n = dx
		o = dy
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
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dz
	v = f4
	f = f5
	d = f6
	dY = f7
	ae = dz
	t = 0
	ar = f8
	O = f9
	P = w
	G = u
	D = x
	goto Z
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var pg, ph, pi, pj, pk, pl, pm, aq, pn, po, pp, b5, b6, pq, gK, pr int32
	var ps, K, pt, ar, pu, pv, b7, pw, gL, px, py, dL, pz, pA, pB, gM int32
	var dM, b8, pC, gN, gO, gP, pD, dN, aM, pE, gQ, pF, dO, pG, pH, pI int32
	var pJ, dP, pK, pL, pM, dQ, pN, aN, aO, aP, aQ, pO, pP, pQ, pR, pS int32
	var pT, dR, pU, pV, pW, gR, pX, aR, pY, b9, pZ, gS, gT, gU, p0, dS int32
	var dT, p1, p2, p3, gV, ca, dU, dV, dW, dX, p4, p5, cb, p6, p7, p8 int32
	var as, aS, aT, aU, aV, aW, p9, qa, qb, gW, dY, dZ, d0, d1, d2, qc int32
	var qd, cc, qe, qf, qg, d3, cd, ce, cf, cg, ch, qh, d4, qi, qj, qk int32
	var ql, qm, gX, qn, qo, gY, gZ, qp, qq, qr, qs, qt, qu, qv, g0, qw int32
	var qx, d5, g1, d6, d7, qy, g2, qz, qA, qB, qC, qD, qE, qF, qG, g3 int32
	var qH, qI, qJ, qK, qL, qM, ci, qN, qO, qP, g4, d8, d9, ea, eb, ec int32
	var qQ, qR, cj, qS, qT, qU, ed, ck, cl, cm, cn, co, qV, ee, qW, qX int32
	var qY, qZ, q0, g5, q1, q2, g6, g7, q3, q4, q5, q6, q7, q8, q9, g8 int32
	var ra, rb, ef, g9, eg, eh, rc, ha, rd, re, rf, rg, rh, ri, rj, rk int32
	var hb, rl, rm, rn, ro, rp, rq, cp, rr, rs, rt, cq, cr, aX, cs, ct int32
	var cu, ru, rv, cv, rw, rx, ry, rz, rA, rB, ei, rC, rD, rE, cw, ej int32
	var ek, rF, rG, rH, rI, rJ, rK, rL, el, rM, hc, rN, rO, em, rP, hd int32
	var rQ, rR, he, hf, rS, rT, rU, rV, rW, rX, en, rY, rZ, r0, r1, r2 int32
	var aY, cx, hg, hh, cy, eo, hi, hj, hk, hl, r3, cz, at, r4, r5, r6 int32
	var ep, r7, hm, hn, ho, hp, hq, hr, hs, ac, aZ, a0, L, a1, a2, U int32
	var a3, a4, r8, ht, r9, a5, N, sa, hu, sb, sc, sd, se, sf, sg, eq int32
	var sh, cA, si, sj, sk, sl, sm, er, sn, so, sp, F, hv, hw, sq, sr int32
	var ss, st, su, sv, sw, hx, sx, hy, cB, es, hz, sy, hA, hB, et, cC int32
	var sz, hC, eu, sA, hD, sB, sC, ev, sD, sE, sF, sG, hE, hF, au, ew int32
	var sH, hG, sI, ex, hH, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, ey, sS int32
	var sT, sU, a6, sV, ez, sW, sX, sY, sZ, s0, s1, hI, hJ, eA, eB, s2 int32
	var h, i, j, k, l, n, o, p, q, r, s, s3, s4, s5, s6, s7 int32
	var s8, O, s9, ta, tb int32
	_ = sY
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
	pZ = m.G1
	if pZ == 0 {
		goto bC
	}
	dS = u
	dT = v
bD:
	p1 = m.G1
	if base.B2i32(p1 == 0)|base.B2i32(g == 22) != 0 {
		goto bE
	}
bF:
	p3 = m.G1
	if p3 == 0 {
		goto bG
	}
	gV = dS
	ca = dT
	dU = Q
	dV = b9
	dW = z
	dX = P
bH:
	p4 = m.G1
	if p4 == 0 {
		goto bI
	}
	cb = gV
bJ:
	p6 = m.G1
	if base.B2i32(p6 == 0)|base.B2i32(g == 23) != 0 {
		goto bK
	}
bL:
	p8 = m.G1
	if p8 == 0 {
		goto bM
	}
	as = cb
	aS = ca
	aT = dU
	aU = dV
	aV = dW
	aW = dX
p:
	p9 = m.G1
	if base.B2i32(p9 == 0)|base.B2i32(g == 24) != 0 {
		goto bN
	}
bO:
	qb = m.G1
	if qb == 0 {
		goto bP
	}
	gW = as
	dY = aS
	dZ = aT
	d0 = aU
	d1 = aV
	d2 = aW
bQ:
	qc = m.G1
	if qc == 0 {
		goto bR
	}
	cc = gW
bS:
	qe = m.G1
	if base.B2i32(qe == 0)|base.B2i32(g == 25) != 0 {
		goto bT
	}
bU:
	qg = m.G1
	if qg == 0 {
		goto bV
	}
	d3 = cc
	cd = dY
	ce = dZ
	cf = d0
	cg = d1
	ch = d2
bW:
	qh = m.G1
	if base.B2i32(qh == 0)|base.B2i32(g == 26) != 0 {
		goto bX
	}
bY:
	qL = m.G1
	if qL == 0 {
		goto bZ
	}
	ci = d3
b0:
	qN = m.G1
	if base.B2i32(qN == 0)|base.B2i32(g == 27) != 0 {
		goto b1
	}
b2:
	qP = m.G1
	if qP == 0 {
		goto b3
	}
	g4 = ci
	d8 = cd
	d9 = ce
	ea = cf
	eb = cg
	ec = ch
b4:
	qQ = m.G1
	if qQ == 0 {
		goto b5
	}
	cj = g4
b6:
	qS = m.G1
	if base.B2i32(qS == 0)|base.B2i32(g == 28) != 0 {
		goto b7
	}
b8:
	qU = m.G1
	if qU == 0 {
		goto b9
	}
	ed = cj
	ck = d8
	cl = d9
	cm = ea
	cn = eb
	co = ec
ca:
	qV = m.G1
	if base.B2i32(qV == 0)|base.B2i32(g == 29) != 0 {
		goto cb
	}
cc:
	rp = m.G1
	if rp == 0 {
		goto cd
	}
	cp = ed
ce:
	rr = m.G1
	if base.B2i32(rr == 0)|base.B2i32(g == 30) != 0 {
		goto cf
	}
cg:
	rt = m.G1
	if rt == 0 {
		goto ch
	}
	cq = cp
	cr = ck
	aX = cl
	cs = cm
	ct = cn
	cu = co
u:
	ru = m.G1
	if ru == 0 {
		goto ci
	}
	cv = cq
cj:
	rw = m.G1
	if base.B2i32(rw == 0)|base.B2i32(g == 31) != 0 {
		goto ck
	}
cl:
	r2 = m.G1
	if r2 == 0 {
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
	r3 = m.G1
	if r3 == 0 {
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
	r8 = m.G1
	if r8 == 0 {
		goto cr
	}
	a5 = hr
	N = hs
cs:
	sa = m.G1
	if a5 != 0 {
		goto ct
	}
	hu = 1
cu:
	if hu == 0 {
		goto g
	}
	sb = m.G1
	if base.B2i32(sb == 0)|base.B2i32(a2 == 32) != 0 {
		goto cv
	}
cw:
	sd = m.G1
	if base.B2i32(sd == 0)|base.B2i32(a2 == 33) != 0 {
		goto cx
	}
cy:
	sf = m.G1
	if sf == 0 {
		goto cz
	}
	eq = a5
cA:
	sh = m.G1
	if base.B2i32(sh == 0)|base.B2i32(a2 == 34) != 0 {
		goto cB
	}
	ez = eq
cC:
	sW = m.G1
	if base.B2i32(sW == 0)&base.B2i32(uint32(ez-L) < 4097) != 0 {
		goto g
	}
	sX = m.G1
	if base.B2i32(sX == 0)|base.B2i32(a2 == 35) != 0 {
		goto cD
	}
g:
	s0 = m.G1
	if s0 != 0 {
		goto cE
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(U)+60))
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
	s2 = m.G1
	if s2 == 0 {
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
	s3 = m.G2
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s
	s5 = m.G2
	s6 = m.G2
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)))
	*(*int32)(unsafe.Add(a, uint32(s5))) = s7 + 4
	s8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(s8)))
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
	s9 = m.G2
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(s9))) = tb + 40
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
	ia = Fn5895(m, ae)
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
	iy = *(*int32)(unsafe.Add(a, _consts[33]))
	iz = *(*int32)(unsafe.Add(a, _consts[13]))
	cF = iz
	cG = iy
	goto cT
cU:
	m.StepsLeft = b - 1
	iB = Fn7521(m, cF, bb, cE, cG)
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
	i9 = Fn6088(m, V, 5, 16860564, 3377)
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
	Fn7558(m, aw)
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
	jM = Fn3562(m, C)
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
	jP = Fn3569(m, cN)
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
	jU = Fn4452(m, C)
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
	Fn7603(m, S, bo)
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
	Fn7558(m, w)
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
	Fn5010(m, W)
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
	Fn7558(m, J)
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
	Fn7555(m, J, 0)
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
	kM = Fn3562(m, D)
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
	kP = Fn3569(m, c2)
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
	kU = Fn4452(m, D)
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
	k9 = Fn7522(m, J, 0)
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
	lm = Fn9681(m, X, 3, 0)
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
	lq = Fn9681(m, X, 4, bz)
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
	lN = *(*int32)(unsafe.Add(a, _consts[33]))
	lO = *(*int32)(unsafe.Add(a, _consts[13]))
	dd = lO
	de = lN
	goto ed
ee:
	m.StepsLeft = b - 1
	lQ = Fn7521(m, dd, bC, dc, de)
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
	mt = Fn6088(m, Z, 5, 16860564, 3377)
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
	Fn7558(m, aC)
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
	m4 = Fn3562(m, E)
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
	m7 = Fn3569(m, dm)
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
	nc = Fn4452(m, E)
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
	Fn7603(m, T, bN)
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
	nP = Fn3562(m, aa)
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
	nS = Fn3569(m, dv)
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
	nX = Fn7517(m, aa)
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
	Fn7515(m, aa, aH, dx, bT)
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
	gs = *(*int32)(unsafe.Add(a, _consts[15]))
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
	dF = 2995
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
	Fn7558(m, A)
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
	oJ = Fn4144(m, dF, dG, 2997, A)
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
	Fn4097(m, ap)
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
	oQ = *(*int32)(unsafe.Add(a, _consts[44]))
	dI = oQ
	goto fI
fJ:
	m.StepsLeft = b - 1
	Fn3987(m, dI, 16860468, 0)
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
	o5 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	pY = m.G1
	if pY == 0 {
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
	pq = m.G1
	gK = 0
	if base.B2i32(pq == gK)|base.B2i32(aq == gK) != 0 {
		goto fZ
	}
	K = b5
f0:
	pt = m.G1
	if pt != 0 {
		goto f1
	}
	ar = base.B2i32(K&-3 == 0)
f2:
	pu = m.G1
	if pu == 0 {
		goto f3
	}
	b7 = ab
f4:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(aq == 1) != 0 {
		goto f5
	}
f6:
	py = m.G1
	if py == 0 {
		goto f7
	}
	dL = b7
f8:
	pz = m.G1
	if base.B2i32(pz == 0)|base.B2i32(aq == 2) != 0 {
		goto f9
	}
	gM = K
ga:
	dM = dL
	b8 = gM
gb:
	pC = m.G1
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
	pD = m.G1
	if pD == 0 {
		goto gg
	}
	dN = gO
	aM = gP
ge:
	pE = m.G1
	if pE == 0 {
		goto gh
	}
	dO = dN
gi:
	pG = m.G1
	if base.B2i32(pG == 0)|base.B2i32(aq == 3) != 0 {
		goto gj
	}
gk:
	pI = m.G1
	if pI == 0 {
		goto gl
	}
	dP = dO
gm:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(aq == 4) != 0 {
		goto gn
	}
gp:
	pM = m.G1
	if pM == 0 {
		goto gq
	}
	dQ = aM
E:
	pN = m.G1
	if pN == 0 {
		goto gr
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	pX = m.G1
	if pX == 1 {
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
	pO = m.G2
	pP = *(*int32)(unsafe.Add(a, uint32(pO)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = aQ
	pQ = m.G2
	pR = m.G2
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS + 4
	pT = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(pT)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aN
	*(*int32)(unsafe.Add(a, uint32(dR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(dR)+8)) = aP
	pU = m.G2
	pV = m.G2
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	*(*int32)(unsafe.Add(a, uint32(pU))) = pW + 12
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
	po = *(*int32)(unsafe.Add(a, uint32(ab)))
	pp = *(*int32)(unsafe.Add(a, _consts[27]))
	b5 = pp
	b6 = po
	goto fY
fZ:
	m.StepsLeft = b - 1
	pr = Fn5014(m, b5, b6, 3)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		aN = ab
		aO = b5
		aP = b6
		aQ = 0
		goto e
	}
	K = pr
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
	pv = *(*int32)(unsafe.Add(a, _consts[45]))
	b7 = pv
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
	Fn3987(m, b7, 16985181, 0)
	a = m.M
	b = m.StepsLeft
	gL = 1
	px = m.G1
	if px == gL {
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
	pA = Fn5895(m, K)
	a = m.M
	b = m.StepsLeft
	pB = m.G1
	if pB == 1 {
		aN = dL
		aO = K
		aP = ar
		aQ = 2
		goto e
	}
	gM = pA
	goto ga
gc:
	gN = pC
	goto gd
gg:
	dQ = 0
	goto E
gh:
	gQ = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	pF = base.B2i32(0 <= gQ)
	if 0 <= gQ {
		dQ = aM
		goto E
	}
	dO = pF
	goto gi
gj:
	m.StepsLeft = b - 1
	Fn8082(m)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		aN = dO
		aO = aM
		aP = ar
		aQ = 3
		goto e
	}
	goto gk
gl:
	pJ = *(*int32)(unsafe.Add(a, _consts[46]))
	dP = pJ
	goto gm
gn:
	m.StepsLeft = b - 1
	Fn3987(m, dP, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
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
	p0 = *(*int32)(unsafe.Add(a, _consts[47]))
	eA = c
	eB = p0
	goto v
bE:
	m.StepsLeft = b - 1
	Fn5095(m, 0, 16853844)
	a = m.M
	b = m.StepsLeft
	p2 = m.G1
	if p2 == 1 {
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
	p5 = *(*int32)(unsafe.Add(a, _consts[21]))
	cb = p5
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn3987(m, cb, 16845548, c)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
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
	Fn4097(m, as)
	a = m.M
	b = m.StepsLeft
	qa = m.G1
	if qa == 1 {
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
	qd = *(*int32)(unsafe.Add(a, _consts[46]))
	cc = qd
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn3987(m, cc, 16848297, 0)
	a = m.M
	b = m.StepsLeft
	qf = m.G1
	if qf == 1 {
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
	qi = m.G1
	if qi == 2 {
		goto gt
	}
	gY = d4
	gZ = d4
gu:
	qp = m.G1
	if qp == 2 {
		goto gv
	}
	g0 = d4
gw:
	qw = m.G1
	if qw == 0 {
		goto gx
	}
	d6 = gY
	d7 = gZ
gy:
	qy = m.G1
	g2 = 0
	if base.B2i32(qy == g2)|base.B2i32(g0 == g2) != 0 {
		goto gz
	}
gA:
	qA = m.G1
	if qA == 0 {
		goto gB
	}
G:
	qK = m.G1
	if qK == 1 {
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
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql - 8
	qm = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(qm)))
	qn = *(*int32)(unsafe.Add(a, uint32(gX)))
	qo = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	gY = qo
	gZ = qn
	goto gu
gC:
	qB = m.G2
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	*(*int32)(unsafe.Add(a, uint32(qC))) = 0
	qD = m.G2
	qE = m.G2
	qF = *(*int32)(unsafe.Add(a, uint32(qE)))
	*(*int32)(unsafe.Add(a, uint32(qD))) = qF + 4
	qG = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = d7
	*(*int32)(unsafe.Add(a, uint32(g3)+4)) = d6
	qH = m.G2
	qI = m.G2
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(qH))) = qJ + 8
	goto G
gv:
	qq = m.G2
	qr = m.G2
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs - 4
	qt = m.G2
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = *(*int32)(unsafe.Add(a, uint32(qu)))
	g0 = qv
	goto gw
gx:
	qx = m.G0
	d5 = qx - 16
	m.G0 = d5
	g1 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(d5)+12)) = g1
	d6 = g1
	d7 = d5
	goto gy
gz:
	m.StepsLeft = b - 1
	Fn8081(m, d6)
	a = m.M
	b = m.StepsLeft
	qz = m.G1
	if qz == 1 {
		goto gC
	}
	goto gA
gB:
	m.G0 = d7 + 16
	goto G
bZ:
	qM = *(*int32)(unsafe.Add(a, _consts[46]))
	ci = qM
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn3987(m, ci, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	qO = m.G1
	if qO == 1 {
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
	qR = *(*int32)(unsafe.Add(a, _consts[46]))
	cj = qR
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn3987(m, cj, 16922724, 0)
	a = m.M
	b = m.StepsLeft
	qT = m.G1
	if qT == 1 {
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
	qW = m.G1
	if qW == 2 {
		goto gD
	}
	g6 = ee
	g7 = ee
gE:
	q3 = m.G1
	if q3 == 2 {
		goto gF
	}
	g8 = ee
gG:
	ra = m.G1
	if ra == 0 {
		goto gH
	}
	eg = g6
	eh = g7
gI:
	rc = m.G1
	ha = 0
	if base.B2i32(rc == ha)|base.B2i32(g8 == ha) != 0 {
		goto gJ
	}
gK:
	re = m.G1
	if re == 0 {
		goto gL
	}
H:
	ro = m.G1
	if ro == 1 {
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
	qX = m.G2
	qY = m.G2
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	*(*int32)(unsafe.Add(a, uint32(qX))) = qZ - 8
	q0 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q1 = *(*int32)(unsafe.Add(a, uint32(g5)))
	q2 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	g6 = q2
	g7 = q1
	goto gE
gM:
	rf = m.G2
	rg = *(*int32)(unsafe.Add(a, uint32(rf)))
	*(*int32)(unsafe.Add(a, uint32(rg))) = 0
	rh = m.G2
	ri = m.G2
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	*(*int32)(unsafe.Add(a, uint32(rh))) = rj + 4
	rk = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = eh
	*(*int32)(unsafe.Add(a, uint32(hb)+4)) = eg
	rl = m.G2
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rl))) = rn + 8
	goto H
gF:
	q4 = m.G2
	q5 = m.G2
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(q4))) = q6 - 4
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	g8 = q9
	goto gG
gH:
	rb = m.G0
	ef = rb - 16
	m.G0 = ef
	g9 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ef)+12)) = g9
	eg = g9
	eh = ef
	goto gI
gJ:
	m.StepsLeft = b - 1
	Fn8081(m, eg)
	a = m.M
	b = m.StepsLeft
	rd = m.G1
	if rd == 1 {
		goto gM
	}
	goto gK
gL:
	m.G0 = eh + 16
	goto H
cd:
	rq = *(*int32)(unsafe.Add(a, _consts[46]))
	cp = rq
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn3987(m, cp, 17968112, 0)
	a = m.M
	b = m.StepsLeft
	rs = m.G1
	if rs == 1 {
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
	rv = *(*int32)(unsafe.Add(a, uint32(cq+24)))
	cv = rv
	goto cj
ck:
	rx = m.G1
	if rx == 2 {
		goto gN
	}
	cw = 16851969
	ej = aX
	ek = cv
gO:
	rF = m.G1
	if rF == 2 {
		goto gP
	}
	el = 0
gQ:
	rM = m.G1
	hc = 0
	if base.B2i32(rM == hc)|base.B2i32(el == hc) != 0 {
		goto gR
	}
	em = cw
gS:
	rP = m.G1
	if base.B2i32(rP == 0)|base.B2i32(el == 1) != 0 {
		goto gT
	}
gU:
	rR = m.G1
	if rR == 0 {
		goto gV
	}
gW:
	r1 = m.G1
	if r1 == 1 {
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
	ry = m.G2
	rz = m.G2
	rA = *(*int32)(unsafe.Add(a, uint32(rz)))
	*(*int32)(unsafe.Add(a, uint32(ry))) = rA - 12
	rB = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(rB)))
	rC = *(*int32)(unsafe.Add(a, uint32(ei)))
	rD = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	rE = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	cw = rC
	ej = rD
	ek = rE
	goto gO
I:
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rT))) = hf
	rU = m.G2
	rV = m.G2
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	*(*int32)(unsafe.Add(a, uint32(rU))) = rW + 4
	rX = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(rX)))
	*(*int32)(unsafe.Add(a, uint32(en))) = he
	*(*int32)(unsafe.Add(a, uint32(en)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(en)+8)) = ek
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 + 12
	goto gW
gP:
	rG = m.G2
	rH = m.G2
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = rI - 4
	rJ = m.G2
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)))
	rL = *(*int32)(unsafe.Add(a, uint32(rK)))
	el = rL
	goto gQ
gR:
	m.StepsLeft = b - 1
	rN = Fn4093(m, cw, ej, ek)
	a = m.M
	b = m.StepsLeft
	rO = m.G1
	if rO == 1 {
		he = cw
		hf = 0
		goto I
	}
	em = rN
	goto gS
gT:
	m.StepsLeft = b - 1
	Fn4116(m, em)
	a = m.M
	b = m.StepsLeft
	hd = 1
	rQ = m.G1
	if rQ == hd {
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
	r6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = at + r6
	ep = aY + 56
	r7 = *(*int32)(unsafe.Add(a, uint32(ep)))
	hm = r7 - at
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
	r4 = *(*int32)(unsafe.Add(a, uint32(aY+48)))
	r5 = *(*int32)(unsafe.Add(a, uint32(cz)))
	base.MemoryCopy(m, eo, r4+r5, at)
	goto g0
cr:
	ht = *(*int32)(unsafe.Add(a, uint32(U)+60))
	r9 = *(*int32)(unsafe.Add(a, uint32(ht+12)))
	a5 = base.B2i32(L == r9)
	N = ht
	goto cs
ct:
	hu = sa
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn7558(m, N)
	a = m.M
	b = m.StepsLeft
	sc = m.G1
	if sc == 1 {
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
	Fn7555(m, N, L)
	a = m.M
	b = m.StepsLeft
	se = m.G1
	if se == 1 {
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
	sg = base.B2i32(ac != 2)
	if ac != 2 {
		goto g
	}
	eq = sg
	goto cA
cB:
	cA = 0
	si = m.G1
	if si == 2 {
		goto g1
	}
	F = N
	hv = cA
	hw = cA
g2:
	sq = m.G1
	if sq == 2 {
		goto g3
	}
	hx = cA
g4:
	sx = m.G1
	if sx == 0 {
		goto g5
	}
	cB = hv
	es = hw
	hz = cA
g6:
	sy = m.G1
	if sy == 0 {
		goto g7
	}
	et = cB
	cC = es
g8:
	sz = m.G1
	if cC != 0 {
		goto g9
	}
	hC = 1
ha:
	eu = 0
	sA = m.G1
	if base.B2i32(sA == eu)|base.B2i32(hx == eu) != 0 {
		goto hb
	}
	hD = eu
hc:
	if hD != 0 {
		goto hd
	}
	ev = et
he:
	sD = m.G1
	if sD == 0 {
		goto hf
	}
	hE = ev
	hF = cC
hg:
	au = hE
	ew = hF
hh:
	sH = m.G1
	if sH == 0 {
		goto hi
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	sV = m.G1
	if sV == 1 {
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
	sj = m.G2
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sj))) = sl - 12
	sm = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(sm)))
	sn = *(*int32)(unsafe.Add(a, uint32(er)))
	so = *(*int32)(unsafe.Add(a, uint32(er)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(er)+8))
	F = sn
	hv = so
	hw = sp
	goto g2
hj:
	sM = m.G2
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	*(*int32)(unsafe.Add(a, uint32(sN))) = 0
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ + 4
	sR = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(sR)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = F
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(ey)+8)) = cC
	sS = m.G2
	sT = m.G2
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	*(*int32)(unsafe.Add(a, uint32(sS))) = sU + 12
	a6 = 0
	goto f
g3:
	sr = m.G2
	ss = m.G2
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = st - 4
	su = m.G2
	sv = *(*int32)(unsafe.Add(a, uint32(su)))
	sw = *(*int32)(unsafe.Add(a, uint32(sv)))
	hx = sw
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
	hC = sz
	goto ha
hb:
	hD = hC
	goto hc
hd:
	m.StepsLeft = b - 1
	sB = Fn3562(m, F)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		goto hj
	}
	ev = sB
	goto he
hf:
	m.StepsLeft = b - 1
	sE = Fn3569(m, ev)
	a = m.M
	b = m.StepsLeft
	sF = *(*int32)(unsafe.Add(a, uint32(sE+12)))
	sG = *(*int32)(unsafe.Add(a, uint32(F)))
	hE = sG
	hF = -16 - sF
	goto hg
hi:
	if au&8192 == 0 {
		goto hk
	}
	if au&1073745920 != 0 {
		goto hl
	}
	sL = *(*int32)(unsafe.Add(a, uint32(F+20)))
	a6 = sL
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
	sJ = Fn4452(m, F)
	a = m.M
	b = m.StepsLeft
	a6 = sJ + ew
	goto f
l:
	sI = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ex = sI
	goto ho
hm:
	hG = 1879048193
	goto hn
hp:
	a6 = ew + (int32(uint32(ex)>>17)&508 + 12)
	goto f
hl:
	sK = *(*int32)(unsafe.Add(a, uint32(F+12)))
	a6 = sK
	goto f
cD:
	m.StepsLeft = b - 1
	sY = Fn7522(m, N, L)
	a = m.M
	b = m.StepsLeft
	sZ = m.G1
	if sZ == 1 {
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
	hI = s1
	goto cG
cI:
	m.G0 = eA - -64
	m.StepsLeft = b
	return eB
}
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, hE, hF, hG, hH, hI, A, hJ, hK, hL, hM, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, hV, hW, R, D, d, dN, dO, dP, aS, dQ, U, V, aT int32
	var W, X, Y, hX, hY, hZ, h0, h1, h2, h3, g, h4, h5, dR, an, c int32
	var bS, h6, aU, bT, h7, h8, bU, h9, dS, dT, dU, dV, ia, bV, ib, aV int32
	var bW, bX, ic, dW, dX, dY, dZ, id, ao, L, ie, d0, d1, d2, ig, d3 int32
	var aW, G, bY, ac, ap, ih, ii, aX, ij, ik, il, im, bZ, in, aY, Z int32
	var io, d4, d5, d6, d7, ip, d8, iq, ir, b0, is, ad, it, aZ, iu, iv int32
	var iw, ix, iy, d9, iz, iA, ea, eb, iB, iC, iD, iE, iF, iG, iH, ec int32
	var iI, ed, ee, ef, aq, a0, iJ, b1, a1, b2, eg, eh, iK, iL, iM, iN int32
	var iO, ei, iP, iQ, iR, iS, ej, iT, iU, ek, iV, iW, el, b3, iX, iY int32
	var iZ, i0, i1, i2, i3, em, i4, i5, i6, en, eo, i7, a2, i8, ep, b4 int32
	var i9, ja, jb, jc, jd, je, ar, jf, jg, jh, ji, jj, ae, b5, eq, er int32
	var b6, jk, jl, jm, jn, jo, jp, jq, b7, jr, js, es, jt, af, a3, ju int32
	var et, a4, a5, jv, eu, b8, jw, jx, jy, jz, jA, ag, jB, jC, jD, jE int32
	var jF, jG, b9, ca, cb, cc, ev, ew, jH, jI, jJ, jK, jL, jM, jN, ex int32
	var jO, jP, cd, ey, ce, cf, jQ, ez, jR, jS, jT, jU, jV, jW, jX, jY int32
	var jZ, ah, j0, j1, j2, j3, eA, eB, j4, as, j5, j6, j7, j8, j9, at int32
	var ka, kb, kc, kd, ke, O, a6, eC, eD, eE, kf, kg, kh, ki, kj, kk int32
	var kl, eF, km, cg, eG, kn, ko, kp, eH, eI, eJ, eK, ch, a7, ci, cj int32
	var eL, kq, ck, kr, ks, a8, kt, eM, ku, kv, eN, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, au, kF, kG, kH, eO, eP, kI, eQ, kJ, eR, eS, eT int32
	var kK, kL, kM, kN, kO, kP, av, kQ, kR, kS, eU, kT, cl, kU, a9, ba int32
	var kV, eV, z, B, eW, N, cm, e, aw, E, bb, ax, F, ay, kW, kX int32
	var bc, kY, bd, kZ, az, k0, k1, k2, k3, k4, be, k5, k6, k7, k8, bf int32
	var eX, eY, eZ, k9, la, lb, lc, ld, le, lf, e0, lg, lh, cn, e1, e2 int32
	var e3, e4, e5, li, bg, lj, e6, bh, e7, bi, lk, e8, ll, e9, fa, fb int32
	var fc, fd, lm, co, cp, ln, fe, lo, lp, lq, lr, ls, lt, lu, lv, bj int32
	var lw, lx, ly, lz, ff, lA, cq, lB, lC, cr, lD, lE, lF, lG, lH, fg int32
	var lI, cs, fh, aA, lJ, lK, bk, aB, fi, bl, fj, bm, bn, ct, lL, lM int32
	var lN, cu, lO, lP, fk, lQ, cv, fl, lR, fm, lS, fn, cw, ai, cx, lT int32
	var cy, lU, bo, lV, lW, lX, lY, lZ, fo, l3, l4, fp, fq, l5, l6, l7 int32
	var l8, l9, ma, mb, fr, mc, fs, ft, fu, aC, bp, md, cz, bq, cA, fv int32
	var fw, me, mf, mg, mh, mi, fx, mj, mk, ml, mm, fy, mn, mo, fz, mp int32
	var mq, fA, cB, mr, ms, mt, mu, mv, mw, mx, fB, my, mz, mA, fC, mB int32
	var cC, mC, cD, fD, fE, fF, fG, fH, aj, f, i, H, S, mD, mE, br int32
	var mF, mG, cE, mH, fI, mI, I, mJ, fJ, mK, fK, fL, fM, cF, fN, fO int32
	var cG, cH, mL, mM, mN, cI, mO, fP, T, mP, fQ, fR, fS, fT, fU, cJ int32
	var fV, bs, cK, mQ, fW, mR, fX, bt, bu, aa, mS, bv, mT, fY, mU, mV int32
	var mW, mX, mY, bw, mZ, m0, m1, m2, cL, cM, aD, fZ, m3, m4, m5, m6 int32
	var m7, m8, m9, f0, na, nb, cN, cO, nc, f1, nd, ne, f2, nf, ng, nh int32
	var ni, nj, nk, nl, bx, nm, nn, no, f3, np, f4, nq, f5, f6, ak, nr int32
	var by, ns, f7, f8, bz, bA, aE, f9, bB, ga, nt, nu, gb, nv, gc, gd int32
	var cP, bC, nw, ge, nx, ny, nz, nA, nB, bD, nC, nD, nE, nF, cQ, cR int32
	var aF, gf, nG, nH, nI, nJ, nK, nL, nM, gg, nN, nO, cS, cT, nP, gh int32
	var nQ, nR, gi, nS, nT, nU, nV, nW, nX, nY, bE, nZ, n0, n1, gj, n2 int32
	var cU, n3, gk, cV, gl, gm, gn, gp, gq, gr, gs, gt, n4, gu, n5, gv int32
	var gw, gx, gy, gz, gA, gB, n6, gC, cW, bF, ab, bG, bH, bI, n7, n8 int32
	var bJ, n9, gD, bK, bL, oa, cX, ob, oc, od, oe, of, al, og, oh, oi int32
	var oj, ok, ol, cY, cZ, c0, bM, gE, gF, om, on, oo, op, oq, or, os int32
	var gG, ot, ou, c1, gH, c2, c3, ov, gI, ow, ox, gJ, oy, oz, oA, oB int32
	var oC, oD, oE, am, oF, oG, oH, gK, oI, gL, c4, c5, oJ, aG, oK, oL int32
	var oM, oN, oO, aH, oP, oQ, oR, oS, oT, P, bN, gM, gN, gO, oU, oV int32
	var oW, oX, oY, oZ, o0, gP, o1, c6, gQ, o2, o3, o4, gR, gS, gT, gU int32
	var c7, bO, c8, c9, gV, o5, da, o6, o7, bP, o8, gW, o9, pa, gX, pb int32
	var pc, pd, pe, pf, pg, ph, pi, pj, aI, pk, pl, pm, gY, pn, db, po int32
	var gZ, aJ, aK, Q, aL, aM, aN, pp, bQ, pq, pr, ps, g0, pt, g1, g2 int32
	var g3, pu, g4, g5, g6, g7, pv, bR, pw, dc, px, py, pz, pA, pB, g8 int32
	var pC, pD, aO, g9, pE, pF, pG, pH, pI, pJ, pK, dd, pL, pM, ha, aP int32
	var hb, pN, pO, hc, pP, pQ, pR, pS, de, pT, hd, pU, pV, he, hf, pW int32
	var pX, pY, pZ, p0, p1, hg, p2, p3, p4, p5, p6, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, p7, p8, p9, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, qa, qb, qc, dG, hh, hi, dH int32
	var hj, dI, hk, hl, hm, hn, ho, hp, hq, hr, hs, qd, dJ, qe, qf, qg int32
	var qh, qi, ht, qj, qk, aQ, hu, ql, qm, qn, qo, qp, qq, qr, dK, qs int32
	var qt, hv, aR, hw, qu, qv, hx, qw, qx, qy, qz, dL, qA, hy, qB, qC int32
	var hz, hA, qD, qE, qF, qG, qH, qI, hB, qJ, qK, qL, qM, qN, J, K int32
	var qO, j, k, l, n, o, p, q, r, s, t, u, v, w, x, y int32
	var qP, qQ, qR, qS, qT, qU, C, qV, qW, qX int32
	var dM, hC, hD int64
	_ = jR
	h = 0
	hE = m.G1
	if hE == 2 {
		goto D
	}
	R = l0
	D = l1
	d = l2
	dN = h
	dO = h
	dP = h
	aS = h
	dQ = h
	U = h
	V = h
	aT = h
	W = h
	X = h
	Y = h
E:
	hX = m.G1
	if hX == 2 {
		goto F
	}
	g = h
G:
	h4 = m.G1
	if h4 == 0 {
		goto H
	}
	an = dN
	c = dP
	bS = dQ
I:
	h6 = m.G1
	if h6 == 0 {
		goto J
	}
	aV = an
	bW = dO
	bX = bS
K:
	ic = m.G1
	if ic == 0 {
		goto L
	}
	aW = aV
	G = bW
	bY = aS
	ac = bX
	ap = aT
M:
	ih = m.G1
	if ih == 0 {
		goto N
	}
	aY = aW
	Z = bY
O:
	io = m.G1
	if io == 0 {
		goto P
	}
Q:
	ip = m.G1
	d8 = 0
	if base.B2i32(ip == d8)|base.B2i32(g == d8) != 0 {
		goto R
	}
	b0 = aY
S:
	is = m.G1
	if is == 0 {
		J = b0
		K = c
		goto b
	}
	ad = b0
T:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(g == 1) != 0 {
		goto U
	}
	a2 = ad
V:
	i8 = m.G1
	if i8 == 0 {
		goto W
	}
	b4 = a2
X:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	cl = b4
Z:
	kU = m.G1
	if kU == 0 {
		J = cl
		K = c
		goto b
	}
	a9 = cl
	ba = Z
c:
	kV = m.G1
	if kV == 0 {
		goto aa
	}
	eV = a9
	z = W
	B = Y
ab:
	eW = R
	N = D
	cm = eV
	e = G
	aw = ba
	E = ac
	bb = U
	ax = V
	F = ap
	ay = X
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kW = m.G1
	if kW == 0 {
		goto ad
	}
	bc = eW
ae:
	kY = m.G1
	if kY == 0 {
		goto af
	}
	bd = bc
ag:
	kZ = m.G1
	if base.B2i32(kZ == 0)|base.B2i32(g == 3) != 0 {
		goto ah
	}
ai:
	ff = bd
aj:
	lA = m.G1
	if lA != 0 {
		goto ak
	}
	cq = base.B2i32(F == 0)
al:
	lB = m.G1
	if lB == 0 {
		goto am
	}
	bm = cq
	bn = cm
	ct = aw
an:
	lL = m.G1
	if base.B2i32(lL == 0)|base.B2i32(g == 4) != 0 {
		goto ao
	}
	cu = bn
ap:
	lO = m.G1
	if lO == 0 {
		goto aq
	}
	cw = bm
	ai = cu
	cx = ct
ar:
	lT = m.G1
	if lT != 0 {
		goto as
	}
	cy = 2
at:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(g == 5) != 0 {
		goto au
	}
	cC = cw
av:
	mC = m.G1
	if mC != 0 {
		goto aw
	}
	cD = 0
	if cC != 0 {
		goto ax
	}
	fD = 3
ay:
	fE = cD
	fF = cD
	fG = cD
	fH = fD
az:
	aj = fE
	f = fF
	i = cy
	H = fG
	S = fH
d:
	mD = m.G1
	if mD == 0 {
		goto aA
	}
	I = ay
aB:
	mJ = m.G1
	fJ = 0
	if I&base.B2i32(mJ == fJ) == fJ {
		goto aC
	}
	gZ = S
	aJ = N
	aK = aj
	Q = e
	aL = E
	aM = H
	aN = F
aD:
	pp = m.G1
	if pp != 0 {
		goto aE
	}
	bQ = c + 56
aF:
	pq = m.G1
	if base.B2i32(pq == 0)|base.B2i32(g == 11) != 0 {
		goto aG
	}
	g0 = bQ
aH:
	pt = m.G1
	if pt == 0 {
		goto aI
	}
	g3 = g0
aJ:
	pu = m.G1
	if pu == 0 {
		goto aK
	}
	bR = g3
aL:
	pw = m.G1
	if base.B2i32(pw == 0)|base.B2i32(g == 12) != 0 {
		goto aM
	}
aN:
	p6 = m.G1
	if p6 == 0 {
		goto aO
	}
	df = bR
	dg = aJ
	dh = aK
	di = Q
	dj = f
	dk = aL
	dl = i
	dm = aM
	dn = aN
	do = z
	dp = I
	dq = B
aP:
	p7 = m.G1
	if base.B2i32(p7 == 0)|base.B2i32(g == 13) != 0 {
		goto aQ
	}
aR:
	p9 = m.G1
	if p9 == 0 {
		goto aS
	}
	dr = df
	ds = dg
	dt = d
	du = dh
	dv = di
	dw = c
	dx = dj
	dy = g
	dz = dk
	dA = dl
	dB = dm
	dC = dn
	dD = do
	dE = dp
	dF = dq
aT:
	qa = m.G1
	if base.B2i32(qa == 0)|base.B2i32(dy == 14) != 0 {
		goto aU
	}
aV:
	qc = m.G1
	if qc == 0 {
		goto aW
	}
	dG = dr
	hh = ds
	hi = dt
	dH = du
	hj = dv
	dI = dw
	hk = dx
	hl = dy
	hm = dz
	hn = dA
	ho = dB
	hp = dC
	hq = dD
	hr = dE
	hs = dF
aX:
	qd = m.G1
	if base.B2i32(qd == 0)|base.B2i32(hl == 15) != 0 {
		goto aY
	}
aZ:
	qN = m.G1
	if qN == 0 {
		goto a0
	}
	J = dH
	K = dI
b:
	qO = m.G1
	if qO == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 56
	hI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(A)))
	hK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hN = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hP = *(*int32)(unsafe.Add(a, uint32(A)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(A)+32))
	hR = *(*int32)(unsafe.Add(a, uint32(A)+36))
	hS = *(*int32)(unsafe.Add(a, uint32(A)+40))
	hT = *(*int32)(unsafe.Add(a, uint32(A)+44))
	hU = *(*int32)(unsafe.Add(a, uint32(A)+48))
	hV = *(*int32)(unsafe.Add(a, uint32(A)+52))
	hW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = hJ
	D = hW
	d = hK
	dN = hL
	dO = hM
	dP = hN
	aS = hO
	dQ = hP
	U = hQ
	V = hR
	aT = hS
	W = hT
	X = hU
	Y = hV
	goto E
a:
	qP = m.G2
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	*(*int32)(unsafe.Add(a, uint32(qQ))) = y
	qR = m.G2
	qS = m.G2
	qT = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qT + 4
	qU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(C)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = x
	qV = m.G2
	qW = m.G2
	qX = *(*int32)(unsafe.Add(a, uint32(qW)))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qX + 56
	m.StepsLeft = b
	return 0
F:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	g = h3
	goto G
H:
	h5 = m.G0
	dR = h5 + -64
	m.G0 = dR
	an = 1
	c = dR
	bS = base.B2i32(D == 0)
	goto I
J:
	if bS != 0 {
		J = an
		K = c
		goto b
	}
	if D&3 != 0 {
		J = an
		K = c
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if aU&256 != 0 {
		J = an
		K = c
		goto b
	}
	bT = 0
	h7 = base.B2i32(aU&2048 == bT)
	if aU&2048 == bT {
		J = bT
		K = c
		goto b
	}
	h8 = m.G0
	bU = h8 - 16
	m.G0 = bU
	h9 = *(*int32)(unsafe.Add(a, _consts[30]))
	dS = *(*int32)(unsafe.Add(a, _consts[29]))
	if dS != 0 {
		bV = dS
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dT
	dU = 0
	dV = *(*int32)(unsafe.Add(a, uint32(dT+28)))
	if dV == dU {
		bV = dU
		goto e
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dV+12)))
	bV = ia
e:
	ib = *(*int32)(unsafe.Add(a, uint32(h9+44)))
	m.G0 = bU + 16
	aV = base.B2i32(ib == bV)
	bW = aU
	bX = h7
	goto K
L:
	if aV != 0 {
		df = R
		dg = D
		dh = aV
		di = bW
		dj = aS
		dk = bX
		dl = U
		dm = V
		dn = aT
		do = W
		dp = X
		dq = Y
		goto aP
	}
	dW = *(*int32)(unsafe.Add(a, _consts[29]))
	if dW != 0 {
		ao = dW
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dX
	dY = 0
	dZ = *(*int32)(unsafe.Add(a, uint32(dX+28)))
	if dZ == dY {
		ao = dY
		goto f
	}
	id = *(*int32)(unsafe.Add(a, uint32(dZ+12)))
	ao = id
f:
	m.StepsLeft = b - 1
	L = Fn9844(m, 1, 64)
	a = m.M
	b = m.StepsLeft
	ie = base.B2i32(L == 0)
	if L == 0 {
		dr = R
		ds = D
		dt = d
		du = ie
		dv = L
		dw = c
		dx = aS
		dy = g
		dz = ao
		dA = U
		dB = V
		dC = aT
		dD = W
		dE = X
		dF = Y
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(L+12))) = D
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(L+60))) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(L+32))) = d1
	d2 = 4
	ig = 18690096
	*(*int32)(unsafe.Add(a, uint32(L+d2))) = ig
	d3 = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(L))) = d3
	*(*int32)(unsafe.Add(a, _consts[48])) = L
	*(*int32)(unsafe.Add(a, uint32(d3+d2))) = L
	aW = d0
	G = L
	bY = d1
	ac = ao
	ap = 1
	goto M
N:
	if aW != 0 {
		a9 = aW
		ba = bY
		goto c
	}
	ii = *(*int32)(unsafe.Add(a, _consts[30]))
	aX = *(*int32)(unsafe.Add(a, uint32(ii+32)))
	ij = *(*int32)(unsafe.Add(a, uint32(aX+328)))
	ik = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ik != 0 {
		goto a2
	}
	bZ = 1
a3:
	in = base.B2i32(bZ == 0)
	if bZ == 0 {
		a9 = aX
		ba = in
		goto c
	}
	aY = aX
	Z = base.B2i32(aX != ac)
	goto O
a2:
	il = *(*int32)(unsafe.Add(a, uint32(D&-65536)))
	im = *(*int32)(unsafe.Add(a, uint32(il+36)))
	bZ = base.B2i32(ij == im)
	goto a3
P:
	if Z != 0 {
		ad = aY
		goto T
	}
	d4 = 4
	d5 = *(*int32)(unsafe.Add(a, uint32(G+d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6
	*(*int32)(unsafe.Add(a, uint32(d6+d4))) = d5
	d7 = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if d7 != 0 {
		goto a4
	}
a5:
	m.StepsLeft = b - 1
	Fn9843(m, G)
	a = m.M
	b = m.StepsLeft
	goto Q
a4:
	m.StepsLeft = b - 1
	Fn9843(m, d7)
	a = m.M
	b = m.StepsLeft
	goto a5
R:
	m.StepsLeft = b - 1
	iq = Fn6698(m, D, d)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == 1 {
		j = R
		k = D
		l = d
		n = aY
		o = G
		p = c
		q = Z
		r = ac
		s = U
		t = V
		u = ap
		v = W
		w = X
		x = Y
		y = 0
		goto a
	}
	b0 = iq
	goto S
U:
	aZ = 0
	iu = m.G1
	if iu == 2 {
		goto a6
	}
	ea = aZ
	eb = aZ
a7:
	iB = m.G1
	if iB == 2 {
		goto a8
	}
	ec = aZ
a9:
	iI = m.G1
	if iI == 0 {
		goto ba
	}
	ef = aZ
	aq = ea
	a0 = eb
bb:
	iJ = m.G1
	if iJ == 0 {
		goto bc
	}
bd:
	iU = m.G1
	ek = 0
	if base.B2i32(iU == ek)|base.B2i32(ec == ek) != 0 {
		goto be
	}
bf:
	iW = m.G1
	if iW != 0 {
		goto bg
	}
	el = 1
bh:
	b3 = el
g:
	iX = m.G1
	if iX == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eo = 1
	i7 = m.G1
	if i7 == eo {
		j = R
		k = D
		l = d
		n = ad
		o = G
		p = c
		q = Z
		r = ac
		s = U
		t = V
		u = ap
		v = W
		w = X
		x = Y
		y = eo
		goto a
	}
	a2 = en
	goto V
a6:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 8
	iy = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(d9)))
	iA = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	ea = iz
	eb = iA
	goto a7
bj:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(em))) = aq
	*(*int32)(unsafe.Add(a, uint32(em)+4)) = a0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 8
	en = 0
	goto h
a8:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	ec = iH
	goto a9
ba:
	ed = 0
	ee = *(*int32)(unsafe.Add(a, uint32(ad+232)))
	ef = base.B2i32(ee == ed)
	aq = ed
	a0 = ee
	goto bb
bc:
	if ef != 0 {
		b3 = aq
		goto g
	}
	b1 = ad + 248
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if a1 == 1 {
		b3 = aq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(G+8))) = a1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == a1 {
		goto bl
	}
	eg = b2
bm:
	*(*int32)(unsafe.Add(a, uint32(b1))) = eg
	if a1 != b2 {
		goto bk
	}
	eh = *(*int32)(unsafe.Add(a, _consts[15]))
	if eh != 0 {
		goto bn
	}
bo:
	iN = *(*int32)(unsafe.Add(a, _consts[50]))
	iO = *(*int32)(unsafe.Add(a, uint32(ad)))
	m.StepsLeft = b - 1
	Fn9134(m, iN, iO)
	a = m.M
	b = m.StepsLeft
	ei = *(*int32)(unsafe.Add(a, _consts[15]))
	if ei != 0 {
		goto bp
	}
bq:
	iS = *(*int32)(unsafe.Add(a, uint32(a0+24)))
	ej = iS + 16
	iT = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = iT | 4
	goto bd
bl:
	eg = G
	goto bm
bn:
	iK = *(*int32)(unsafe.Add(a, uint32(eh+28)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK+12)))
	iM = 1
	*(*uint8)(unsafe.Add(a, uint32(iL+320))) = uint8(iM)
	goto bo
bp:
	iP = *(*int32)(unsafe.Add(a, uint32(ei+28)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+12)))
	iR = 0
	*(*uint8)(unsafe.Add(a, uint32(iQ+320))) = uint8(iR)
	goto bq
be:
	m.StepsLeft = b - 1
	Fn8076(m, a0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		goto bj
	}
	goto bf
bg:
	el = aq
	goto bh
bi:
	en = b3
	goto h
W:
	ep = base.B2i32(a2 == 0)
	if a2 == 0 {
		a9 = ep
		ba = Z
		goto c
	}
	b4 = ep
	goto X
Y:
	ja = m.G1
	if ja == 2 {
		goto br
	}
	ae = G
	b5 = h
	eq = h
	er = h
	b6 = d
bs:
	jk = m.G1
	if jk == 2 {
		goto bt
	}
	b7 = h
bu:
	jr = m.G1
	if jr == 0 {
		goto bv
	}
	af = eq
	a3 = er
bw:
	ju = m.G1
	if ju == 0 {
		goto bx
	}
	a4 = b5
	a5 = a3
by:
	jv = m.G1
	eu = 0
	if base.B2i32(jv == eu)|base.B2i32(b7 == eu) != 0 {
		goto bz
	}
bA:
	eA = a4
	eB = a5
bB:
	j4 = m.G1
	if base.B2i32(j4 == 0)|base.B2i32(b7 == 1) != 0 {
		goto bC
	}
	eQ = ae
bD:
	kJ = m.G1
	if kJ == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	kT = m.G1
	if kT == 1 {
		j = R
		k = D
		l = d
		n = b4
		o = G
		p = c
		q = Z
		r = ac
		s = U
		t = V
		u = ap
		v = W
		w = X
		x = Y
		y = 2
		goto a
	}
	cl = eU
	goto Z
br:
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd - 20
	je = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(je)))
	jf = *(*int32)(unsafe.Add(a, uint32(ar)))
	jg = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ji = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	jj = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	ae = jf
	b5 = jj
	eq = jh
	er = ji
	b6 = jg
	goto bs
j:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = eT
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ae
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = eS
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = eR
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 20
	eU = 0
	goto i
bt:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	b7 = jq
	goto bu
bv:
	js = m.G0
	es = js - 16
	m.G0 = es
	jt = *(*int32)(unsafe.Add(a, uint32(ae+60)))
	af = es
	a3 = base.B2i32(jt == 1)
	goto bw
bx:
	if a3 != 0 {
		eA = b5
		eB = a3
		goto bB
	}
	*(*int64)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ae
	et = af + 4
	a4 = et
	a5 = et
	goto by
bz:
	b8 = 0
	jw = m.G1
	if jw == 2 {
		goto bF
	}
	b9 = 3735
	ca = a5
	cb = 3736
	cc = a4
	ev = b8
	ew = b8
bG:
	jH = m.G1
	if jH == 2 {
		goto bH
	}
	ex = b8
bI:
	jO = m.G1
	if jO == 0 {
		goto bJ
	}
	ce = ev
	cf = ew
bK:
	jQ = m.G1
	ez = 0
	if base.B2i32(jQ == ez)|base.B2i32(ex == ez) != 0 {
		goto bL
	}
bM:
	jT = m.G1
	if jT == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j3 = m.G1
	if j3 == 1 {
		eR = a4
		eS = a5
		eT = 0
		goto j
	}
	goto bA
bF:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 24
	jA = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jA)))
	jB = *(*int32)(unsafe.Add(a, uint32(ag)))
	jC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	jE = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	jF = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	jG = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	b9 = jB
	ca = jC
	cb = jD
	cc = jE
	ev = jG
	ew = jF
	goto bG
bO:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = 0
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cb
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = cc
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = cf
	*(*int32)(unsafe.Add(a, uint32(ah)+20)) = ce
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 24
	goto k
bH:
	jI = m.G2
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = jK - 4
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	ex = jN
	goto bI
bJ:
	jP = m.G0
	cd = jP - 16
	m.G0 = cd
	ey = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = ey
	ce = ey
	cf = cd
	goto bK
bL:
	m.StepsLeft = b - 1
	jR = Fn4143(m, ce, b9, ca, cb, cc)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		goto bO
	}
	goto bM
bN:
	m.G0 = cf + 16
	goto k
bC:
	as = 0
	j5 = m.G1
	if j5 == 2 {
		goto bP
	}
	O = ae
	a6 = b6
	eC = as
	eD = as
	eE = as
bQ:
	kf = m.G1
	if kf == 2 {
		goto bR
	}
	eF = as
bS:
	km = m.G1
	if km == 0 {
		goto bT
	}
	ch = O
	a7 = eC
	ci = eD
	cj = eE
	eL = as
bU:
	kq = m.G1
	if kq == 0 {
		goto bV
	}
	ck = ch
bW:
	kr = m.G1
	if kr == 0 {
		goto bX
	}
	a8 = ck
bY:
	kt = m.G1
	eM = 0
	if base.B2i32(kt == eM)|base.B2i32(eF == eM) != 0 {
		goto bZ
	}
	eN = a8
b0:
	kw = m.G1
	if kw == 0 {
		goto b1
	}
l:
	kx = m.G1
	if kx == 0 {
		goto b2
	}
m:
	ky = m.G1
	if ky == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eP = 1
	kI = m.G1
	if kI == eP {
		eR = eA
		eS = eB
		eT = eP
		goto j
	}
	eQ = eO
	goto bD
bP:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 20
	j9 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(j9)))
	ka = *(*int32)(unsafe.Add(a, uint32(at)))
	kb = *(*int32)(unsafe.Add(a, uint32(at)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(at)+16))
	ke = *(*int32)(unsafe.Add(a, uint32(at)+4))
	O = ka
	a6 = ke
	eC = kb
	eD = kc
	eE = kd
	goto bQ
b4:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a8
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = cj
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 20
	eO = 0
	goto n
bR:
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki - 4
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	eF = kl
	goto bS
bT:
	cg = O + 48
	eG = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(O+56)))
	ko = *(*int32)(unsafe.Add(a, uint32(O+52)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(O+44))))
	eH = 4
	eI = *(*int32)(unsafe.Add(a, uint32(O+eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eJ
	*(*int32)(unsafe.Add(a, uint32(eJ+eH))) = eI
	eK = *(*int32)(unsafe.Add(a, uint32(cg)))
	if eK != 0 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	Fn9843(m, O)
	a = m.M
	b = m.StepsLeft
	ch = base.B2i32(eG == 0)
	a7 = eG
	ci = ko
	cj = kp
	eL = kn
	goto bU
b5:
	m.StepsLeft = b - 1
	Fn9843(m, eK)
	a = m.M
	b = m.StepsLeft
	goto b6
bV:
	if ch != 0 {
		goto m
	}
	ck = base.B2i32(a6 == 0)
	goto bW
bX:
	if ck != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	ks = Fn3569(m, eL)
	a = m.M
	b = m.StepsLeft
	a8 = ks
	goto bY
bZ:
	m.StepsLeft = b - 1
	ku = Fn7540(m, a7, ci, a8)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
		goto b4
	}
	eN = ku
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	goto l
b2:
	m.StepsLeft = b - 1
	Fn9843(m, a7)
	a = m.M
	b = m.StepsLeft
	goto m
b3:
	eO = cj & 1
	goto n
bE:
	m.G0 = af + 16
	eU = eQ
	goto i
aa:
	eV = c + 32
	z = c + 40
	B = R + 80
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	kX = *(*int32)(unsafe.Add(a, _consts[29]))
	bc = kX
	goto ae
af:
	if bc != 0 {
		ff = bc
		goto aj
	}
	bd = c + 60
	goto ag
ah:
	az = 0
	k0 = m.G1
	if k0 == 2 {
		goto b7
	}
	bf = bd
	eX = az
	eY = az
	eZ = az
b8:
	k9 = m.G1
	if k9 == 2 {
		goto b9
	}
	e0 = az
ca:
	lg = m.G1
	if lg == 0 {
		goto cb
	}
	e6 = az
	bh = eX
	e7 = eY
	bi = eZ
cc:
	lk = m.G1
	if lk == 0 {
		goto cd
	}
	cp = e7
ce:
	ln = m.G1
	fe = 0
	if base.B2i32(ln == fe)|base.B2i32(e0 == fe) != 0 {
		goto cf
	}
o:
	lp = m.G1
	if lp == 0 {
		goto cg
	}
p:
	lz = m.G1
	if lz == 1 {
		j = bd
		k = N
		l = d
		n = cm
		o = e
		p = c
		q = aw
		r = E
		s = bb
		t = ax
		u = F
		v = z
		w = ay
		x = B
		y = 3
		goto a
	}
	goto ai
b7:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 16
	k4 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(k4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(be)))
	k6 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	bf = k5
	eX = k8
	eY = k6
	eZ = k7
	goto b8
ch:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = 0
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bh
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 16
	goto p
b9:
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc - 4
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	e0 = lf
	goto ca
cb:
	lh = m.G0
	cn = lh - 16
	m.G0 = cn
	e1 = *(*int32)(unsafe.Add(a, _consts[30]))
	e2 = *(*int32)(unsafe.Add(a, _consts[29]))
	if e2 != 0 {
		bg = e2
		goto q
	}
	e3 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cn)+8)) = e3
	e4 = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(e3+28)))
	if e5 == e4 {
		bg = e4
		goto q
	}
	li = *(*int32)(unsafe.Add(a, uint32(e5+12)))
	bg = li
q:
	lj = *(*int32)(unsafe.Add(a, uint32(e1+44)))
	e6 = base.B2i32(bg != lj)
	bh = cn
	e7 = bg
	bi = e1
	goto cc
cd:
	if e6 == 0 {
		goto ci
	}
	fa = *(*int32)(unsafe.Add(a, _consts[29]))
	if fa != 0 {
		co = fa
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fb
	fc = 0
	fd = *(*int32)(unsafe.Add(a, uint32(fb+28)))
	if fd == fc {
		co = fc
		goto r
	}
	lm = *(*int32)(unsafe.Add(a, uint32(fd+12)))
	co = lm
r:
	cp = co
	goto ce
ci:
	e8 = bi + 48
	ll = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = ll + 1
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	*(*int32)(unsafe.Add(a, uint32(bf))) = e9
	goto o
cf:
	m.StepsLeft = b - 1
	Fn9080(m, cp, bi, bf)
	a = m.M
	b = m.StepsLeft
	lo = m.G1
	if lo == 1 {
		goto ch
	}
	goto o
cg:
	m.G0 = bh + 16
	goto p
ak:
	cq = ff
	goto al
am:
	if cq == 0 {
		goto cj
	}
	fg = *(*int32)(unsafe.Add(a, _consts[30]))
	dM = *(*int64)(unsafe.Add(a, uint32(B)))
	if dM == 0 {
		goto ck
	}
	cs = fg + 8
	fh = cs
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(fh)))
	lJ = base.B2i32(aA == cs)
	if aA == cs {
		fj = lJ
		goto cm
	}
	hC = *(*int64)(unsafe.Add(a, uint32(aA-260)))
	lK = base.B2i32(hC != dM)
	if hC != dM {
		fh = aA
		goto cl
	}
	bk = lK
	aB = aA - 268
s:
	fi = base.B2i32(E != aB)
	if fi == 0 {
		goto cn
	}
	if aB != 0 {
		cw = fi
		ai = aB
		cx = bk
		goto ar
	}
	fj = bk
cm:
	hD = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = hD
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = hD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	bm = c + 32
	bn = c + 56
	ct = fj
	goto an
cj:
	lC = m.G0
	cr = lC - 16
	m.G0 = cr
	lD = *(*int32)(unsafe.Add(a, _consts[29]))
	if lD == 0 {
		goto co
	}
cp:
	lF = *(*int32)(unsafe.Add(a, uint32(N&-65536)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+36)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG+1404)))
	m.G0 = cr + 16
	bk = aw
	aB = lH
	goto s
co:
	lE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = lE
	goto cp
ck:
	lI = *(*int32)(unsafe.Add(a, uint32(fg+32)))
	bk = aw
	aB = lI
	goto s
cn:
	bl = 0
	aj = bl
	f = bl
	i = 2
	H = bl
	S = bl
	goto d
ao:
	m.StepsLeft = b - 1
	lM = Fn4142(m, 3705, bm, bn)
	a = m.M
	b = m.StepsLeft
	lN = m.G1
	if lN == 1 {
		j = bm
		k = N
		l = d
		n = bn
		o = e
		p = c
		q = ct
		r = E
		s = bb
		t = ax
		u = F
		v = z
		w = ay
		x = B
		y = 4
		goto a
	}
	cu = lM
	goto ap
aq:
	lP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fk = cu & -3
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cv = fk | lQ
	if cv != 0 {
		goto cq
	}
	fl = lP
cr:
	lR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if cv != 0 {
		goto cs
	}
	fm = lR
ct:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cv != 0 {
		goto cu
	}
	fn = lS
cv:
	aj = base.B2i32(fk != 0)
	f = fm
	i = fl
	H = fn
	S = 1
	goto d
cq:
	fl = 2
	goto cr
cs:
	fm = 0
	goto ct
cu:
	fn = 0
	goto cv
as:
	cy = bb
	goto at
au:
	bo = 0
	lV = m.G1
	if lV == 2 {
		goto cw
	}
	fp = bo
	fq = bo
cx:
	l5 = m.G1
	if l5 == 2 {
		goto cy
	}
	fr = bo
cz:
	mc = m.G1
	if mc == 0 {
		goto cA
	}
	fu = bo
	aC = fp
	bp = fq
cB:
	md = m.G1
	if md == 0 {
		goto cC
	}
cD:
	mo = m.G1
	fz = 0
	if base.B2i32(mo == fz)|base.B2i32(fr == fz) != 0 {
		goto cE
	}
cF:
	mq = m.G1
	if mq != 0 {
		goto cG
	}
	fA = 1
cH:
	cB = fA
t:
	mr = m.G1
	if mr == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	mB = m.G1
	if mB == 1 {
		j = cw
		k = N
		l = d
		n = ai
		o = e
		p = c
		q = cx
		r = E
		s = cy
		t = ax
		u = F
		v = z
		w = ay
		x = B
		y = 5
		goto a
	}
	cC = fC
	goto av
cw:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 8
	lZ = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l3 = *(*int32)(unsafe.Add(a, uint32(fo)))
	l4 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	fp = l3
	fq = l4
	goto cx
cJ:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = 0
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = aC
	*(*int32)(unsafe.Add(a, uint32(fB)+4)) = bp
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 8
	fC = 0
	goto u
cy:
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 - 4
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	fr = mb
	goto cz
cA:
	fs = 0
	ft = *(*int32)(unsafe.Add(a, uint32(ai+232)))
	fu = base.B2i32(ft == fs)
	aC = fs
	bp = ft
	goto cB
cC:
	if fu != 0 {
		cB = aC
		goto t
	}
	cz = ai + 248
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if bq == 1 {
		cB = aC
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bq
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == bq {
		goto cL
	}
	fv = cA
cM:
	*(*int32)(unsafe.Add(a, uint32(cz))) = fv
	if bq != cA {
		goto cK
	}
	fw = *(*int32)(unsafe.Add(a, _consts[15]))
	if fw != 0 {
		goto cN
	}
cO:
	mh = *(*int32)(unsafe.Add(a, _consts[50]))
	mi = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	Fn9134(m, mh, mi)
	a = m.M
	b = m.StepsLeft
	fx = *(*int32)(unsafe.Add(a, _consts[15]))
	if fx != 0 {
		goto cP
	}
cQ:
	mm = *(*int32)(unsafe.Add(a, uint32(bp+24)))
	fy = mm + 16
	mn = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = mn | 4
	goto cD
cL:
	fv = e
	goto cM
cN:
	me = *(*int32)(unsafe.Add(a, uint32(fw+28)))
	mf = *(*int32)(unsafe.Add(a, uint32(me+12)))
	mg = 1
	*(*uint8)(unsafe.Add(a, uint32(mf+320))) = uint8(mg)
	goto cO
cP:
	mj = *(*int32)(unsafe.Add(a, uint32(fx+28)))
	mk = *(*int32)(unsafe.Add(a, uint32(mj+12)))
	ml = 0
	*(*uint8)(unsafe.Add(a, uint32(mk+320))) = uint8(ml)
	goto cQ
cE:
	m.StepsLeft = b - 1
	Fn8076(m, bp)
	a = m.M
	b = m.StepsLeft
	mp = m.G1
	if mp == 1 {
		goto cJ
	}
	goto cF
cG:
	fA = aC
	goto cH
cI:
	fC = cB
	goto u
aw:
	fE = ai
	fF = cx
	fG = ax
	fH = cC
	goto az
ax:
	fD = 2
	goto ay
aA:
	mE = *(*int32)(unsafe.Add(a, _consts[29]))
	if mE == 0 {
		goto cR
	}
cS:
	I = base.B2i32(S == 3)
	goto aB
cR:
	br = *(*int32)(unsafe.Add(a, _consts[30]))
	mF = *(*int32)(unsafe.Add(a, uint32(br+184)))
	mG = *(*int32)(unsafe.Add(a, uint32(br+44)))
	if mF == mG {
	}
	cE = br + 48
	mH = *(*int32)(unsafe.Add(a, uint32(cE)))
	fI = mH - 1
	*(*int32)(unsafe.Add(a, uint32(cE))) = fI
	*(*int32)(unsafe.Add(a, uint32(c+60))) = fI
	mI = *(*int32)(unsafe.Add(a, uint32(cE)))
	if mI == 0 {
		goto cT
	}
cU:
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(br+44))) = 0
	goto cU
aC:
	mK = m.G1
	if mK == 0 {
		goto cV
	}
	cG = S
	cH = aj
cW:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(g == 6) != 0 {
		goto cX
	}
	cI = cH
cY:
	mO = m.G1
	if mO == 0 {
		J = cI
		K = c
		goto b
	}
	fP = cG
	T = cI
cZ:
	mP = m.G1
	if mP == 0 {
		goto c0
	}
	bs = fP
	cK = N
c1:
	mQ = m.G1
	if mQ == 0 {
		goto c2
	}
	bt = bs
	bu = cK
	aa = e
c3:
	mS = m.G1
	if mS == 0 {
		goto c4
	}
	bv = bt
c5:
	mT = m.G1
	if base.B2i32(mT == 0)|base.B2i32(g == 7) != 0 {
		goto c6
	}
	f4 = bv
c7:
	nq = m.G1
	if nq != 0 {
		goto c8
	}
	f5 = aa - 4
c9:
	f6 = f4
	ak = f5
da:
	nr = m.G1
	if nr != 0 {
		goto db
	}
	by = base.B2i32(aa <= ak)
dc:
	ns = m.G1
	if ns == 0 {
		goto dd
	}
	f7 = by
	f8 = aa
	bz = E
	bA = F
de:
	aE = f7
	f9 = ak
	bB = f8
	ga = H
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nt = m.G1
	if nt == 0 {
		goto dg
	}
	cP = f9
	bC = ga
dh:
	nw = m.G1
	if base.B2i32(nw == 0)|base.B2i32(g == 8) != 0 {
		goto di
	}
	cU = cP
dj:
	n3 = m.G1
	if n3 == 0 {
		goto dk
	}
	gl = aE
	gm = bB
dl:
	gn = gl
	gp = cU
	gq = gm
	gr = bz
	gs = bC
	gt = bA
dm:
	n4 = m.G1
	if n4 == 0 {
		goto dn
	}
	gv = gn
do:
	gw = gv
	gx = gp
	gy = gq
	gz = gr
	gA = gs
	gB = gt
dp:
	n6 = m.G1
	if n6 == 0 {
		goto dq
	}
	gC = gw
	cW = gx
	bF = T
	ab = gy
	bG = gz
	bH = gA
	bI = gB
dr:
	n7 = m.G1
	if n7 == 0 {
		goto ds
	}
	bJ = gC
dt:
	n9 = m.G1
	if n9 == 0 {
		goto du
	}
	bK = bJ
	bL = cW
dv:
	oa = m.G1
	if base.B2i32(oa == 0)|base.B2i32(g == 9) != 0 {
		goto dw
	}
	gL = bK
dx:
	c4 = gL
	c5 = bL
dy:
	oJ = m.G1
	if base.B2i32(oJ == 0)|base.B2i32(g == 10) != 0 {
		goto dz
	}
	db = bF
dA:
	po = m.G1
	if po == 0 {
		J = db
		K = c
		goto b
	}
	gZ = c4
	aJ = c5
	aK = db
	Q = ab
	aL = bG
	aM = bH
	aN = bI
	goto aD
cV:
	switch S - 1 {
	case 0:
		fP = S
		T = aj
		goto cZ
	case 1:
		gC = S
		cW = N
		bF = aj
		ab = e
		bG = E
		bH = H
		bI = F
		goto dr
	default:
	}
	fK = 4
	fL = *(*int32)(unsafe.Add(a, uint32(e+fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fM
	*(*int32)(unsafe.Add(a, uint32(fM+fK))) = fL
	cF = *(*int32)(unsafe.Add(a, uint32(e+48)))
	fN = 0
	fO = base.B2i32(cF == fN)
	if fO == fN {
		goto dB
	}
dC:
	m.StepsLeft = b - 1
	Fn9843(m, e)
	a = m.M
	b = m.StepsLeft
	cG = fO
	cH = cF
	goto cW
dB:
	m.StepsLeft = b - 1
	Fn9843(m, cF)
	a = m.M
	b = m.StepsLeft
	goto dC
cX:
	m.StepsLeft = b - 1
	mM = Fn6698(m, N, d)
	a = m.M
	b = m.StepsLeft
	mN = m.G1
	if mN == 1 {
		j = cG
		k = N
		l = d
		n = cH
		o = e
		p = c
		q = f
		r = E
		s = i
		t = H
		u = F
		v = z
		w = I
		x = B
		y = 6
		goto a
	}
	cI = mM
	goto cY
c0:
	fQ = 4
	fR = *(*int32)(unsafe.Add(a, uint32(e+fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	*(*int32)(unsafe.Add(a, uint32(fS+fQ))) = fR
	fT = *(*int32)(unsafe.Add(a, uint32(e+48)))
	fU = 0
	cJ = base.B2i32(fT == fU)
	if cJ == fU {
		goto dD
	}
dE:
	m.StepsLeft = b - 1
	Fn9843(m, e)
	a = m.M
	b = m.StepsLeft
	fV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if fV != 0 {
		dG = fV
		hh = cJ
		hi = d
		dH = T
		hj = e
		dI = c
		hk = f
		hl = g
		hm = E
		hn = i
		ho = H
		hp = F
		hq = z
		hr = I
		hs = B
		goto aX
	}
	if d == 0 {
		J = T
		K = c
		goto b
	}
	if i == 2 {
		J = T
		K = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	bs = base.B2i32(f == 0)
	cK = cJ
	goto c1
dD:
	m.StepsLeft = b - 1
	Fn9843(m, fT)
	a = m.M
	b = m.StepsLeft
	goto dE
c2:
	if bs != 0 {
		gw = bs
		gx = cK
		gy = e
		gz = E
		gA = H
		gB = F
		goto dp
	}
	fW = *(*int32)(unsafe.Add(a, uint32(f)))
	if fW&8192 != 0 {
		goto dF
	}
	mR = *(*int32)(unsafe.Add(a, uint32(f+12)))
	fX = mR
dG:
	bt = base.B2i32(H < 19)
	bu = 0
	aa = fX
	goto c3
dF:
	fX = int32(uint32(fW)>>15) & 127
	goto dG
c4:
	if bt != 0 {
		f6 = bt
		ak = bu
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H - 13
	bv = c + 16
	goto c5
c6:
	fY = 0
	mU = m.G1
	if mU == 2 {
		goto dH
	}
	cL = i
	cM = 16956558
	aD = bv
	fZ = fY
dI:
	m3 = m.G1
	if m3 == 2 {
		goto dJ
	}
	f0 = fY
dK:
	na = m.G1
	if na == 0 {
		goto dL
	}
	cO = fZ
dM:
	nc = m.G1
	f1 = 0
	if base.B2i32(nc == f1)|base.B2i32(f0 == f1) != 0 {
		goto dN
	}
	f2 = aD
dO:
	nf = m.G1
	if nf == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	np = m.G1
	if np == 1 {
		j = bv
		k = bu
		l = d
		n = T
		o = aa
		p = c
		q = f
		r = E
		s = i
		t = H
		u = F
		v = z
		w = I
		x = B
		y = 7
		goto a
	}
	f4 = f3
	goto c7
dH:
	mV = m.G2
	mW = m.G2
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mX - 16
	mY = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	m0 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	m1 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	cL = mZ
	cM = m0
	aD = m1
	fZ = m2
	goto dI
dQ:
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nh))) = 0
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk + 4
	nl = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(nl)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cL
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cO
	nm = m.G2
	nn = m.G2
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	*(*int32)(unsafe.Add(a, uint32(nm))) = no + 16
	f3 = 0
	goto v
dJ:
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 - 4
	m7 = m.G2
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	f0 = m9
	goto dK
dL:
	nb = m.G0
	cN = nb - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = aD
	cO = cN
	goto dM
dN:
	m.StepsLeft = b - 1
	nd = Fn7434(m, cL, cM, aD)
	a = m.M
	b = m.StepsLeft
	ne = m.G1
	if ne == 1 {
		goto dQ
	}
	f2 = nd
	goto dO
dP:
	m.G0 = cO + 16
	f3 = f2
	goto v
c8:
	f5 = bu
	goto c9
db:
	by = f6
	goto dc
dd:
	if by != 0 {
		gn = by
		gp = ak
		gq = aa
		gr = E
		gs = H
		gt = F
		goto dm
	}
	f7 = ak << 2
	f8 = aa - ak
	bz = f + 12
	bA = f + 20
	goto de
dg:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	gb = nu & 32
	if gb != 0 {
		goto dR
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bA)))
	gc = nv
dS:
	gd = *(*int32)(unsafe.Add(a, uint32(gc+aE)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gd
	cP = gd
	bC = gb
	goto dh
dR:
	gc = bz
	goto dS
di:
	ge = 0
	nx = m.G1
	if nx == 2 {
		goto dT
	}
	cQ = i
	cR = 16996600
	aF = c
	gf = ge
dU:
	nG = m.G1
	if nG == 2 {
		goto dV
	}
	gg = ge
dW:
	nN = m.G1
	if nN == 0 {
		goto dX
	}
	cT = gf
dY:
	nP = m.G1
	gh = 0
	if base.B2i32(nP == gh)|base.B2i32(gg == gh) != 0 {
		goto dZ
	}
	gi = aF
d0:
	nS = m.G1
	if nS == 0 {
		goto d1
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	n2 = m.G1
	if n2 == 1 {
		j = aE
		k = cP
		l = d
		n = T
		o = bB
		p = c
		q = f
		r = bz
		s = i
		t = bC
		u = bA
		v = z
		w = I
		x = B
		y = 8
		goto a
	}
	cU = gj
	goto dj
dT:
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA - 16
	nB = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(nB)))
	nC = *(*int32)(unsafe.Add(a, uint32(bD)))
	nD = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	nF = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	cQ = nC
	cR = nD
	aF = nE
	gf = nF
	goto dU
d2:
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nU))) = 0
	nV = m.G2
	nW = m.G2
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(nV))) = nX + 4
	nY = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(nY)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = cT
	nZ = m.G2
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(nZ))) = n1 + 16
	gj = 0
	goto w
dV:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 4
	nK = m.G2
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	gg = nM
	goto dW
dX:
	nO = m.G0
	cS = nO - 16
	m.G0 = cS
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = aF
	cT = cS
	goto dY
dZ:
	m.StepsLeft = b - 1
	nQ = Fn7434(m, cQ, cR, aF)
	a = m.M
	b = m.StepsLeft
	nR = m.G1
	if nR == 1 {
		goto d2
	}
	gi = nQ
	goto d0
d1:
	m.G0 = cT + 16
	gj = gi
	goto w
dk:
	gk = aE + 4
	cV = bB - 1
	if cV != 0 {
		aE = gk
		f9 = cU
		bB = cV
		ga = bC
		goto df
	}
	gl = gk
	gm = cV
	goto dl
dn:
	gu = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gu
	n5 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = n5
	goto do
dq:
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	J = T
	K = c
	goto b
ds:
	n8 = *(*int32)(unsafe.Add(a, uint32(ab+60)))
	bJ = base.B2i32(n8 == 1)
	goto dt
du:
	if bJ != 0 {
		c4 = bJ
		c5 = cW
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ab
	gD = c + 32
	bK = gD
	bL = gD
	goto dv
dw:
	cX = 0
	ob = m.G1
	if ob == 2 {
		goto d3
	}
	cY = 3735
	cZ = bK
	c0 = 3736
	bM = bL
	gE = cX
	gF = cX
d4:
	om = m.G1
	if om == 2 {
		goto d5
	}
	gG = cX
d6:
	ot = m.G1
	if ot == 0 {
		goto d7
	}
	c2 = gE
	c3 = gF
d8:
	ov = m.G1
	gI = 0
	if base.B2i32(ov == gI)|base.B2i32(gG == gI) != 0 {
		goto d9
	}
	gJ = bM
ea:
	oy = m.G1
	if oy == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	oI = m.G1
	if oI == 1 {
		j = bK
		k = bL
		l = d
		n = bF
		o = ab
		p = c
		q = f
		r = bG
		s = i
		t = bH
		u = bI
		v = z
		w = I
		x = B
		y = 9
		goto a
	}
	gL = gK
	goto dx
d3:
	oc = m.G2
	od = m.G2
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(oc))) = oe - 24
	of = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(of)))
	og = *(*int32)(unsafe.Add(a, uint32(al)))
	oh = *(*int32)(unsafe.Add(a, uint32(al)+4))
	oi = *(*int32)(unsafe.Add(a, uint32(al)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ok = *(*int32)(unsafe.Add(a, uint32(al)+16))
	ol = *(*int32)(unsafe.Add(a, uint32(al)+20))
	cY = og
	cZ = oh
	c0 = oi
	bM = oj
	gE = ol
	gF = ok
	goto d4
ec:
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	*(*int32)(unsafe.Add(a, uint32(oA))) = 0
	oB = m.G2
	oC = m.G2
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	*(*int32)(unsafe.Add(a, uint32(oB))) = oD + 4
	oE = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(oE)))
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = cZ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = c0
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bM
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(am)+20)) = c2
	oF = m.G2
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oF))) = oH + 24
	gK = 0
	goto x
d5:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 4
	oq = m.G2
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	gG = os
	goto d6
d7:
	ou = m.G0
	c1 = ou - 16
	m.G0 = c1
	gH = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(c1)+12)) = gH
	c2 = gH
	c3 = c1
	goto d8
d9:
	m.StepsLeft = b - 1
	ow = Fn4143(m, c2, cY, cZ, c0, bM)
	a = m.M
	b = m.StepsLeft
	ox = m.G1
	if ox == 1 {
		goto ec
	}
	gJ = ow
	goto ea
eb:
	m.G0 = c3 + 16
	gK = gJ
	goto x
dz:
	aG = 0
	oK = m.G1
	if oK == 2 {
		goto ed
	}
	P = ab
	bN = d
	gM = aG
	gN = aG
	gO = aG
ee:
	oU = m.G1
	if oU == 2 {
		goto ef
	}
	gP = aG
eg:
	o1 = m.G1
	if o1 == 0 {
		goto eh
	}
	c7 = P
	bO = gM
	c8 = gN
	c9 = gO
	gV = aG
ei:
	o5 = m.G1
	if o5 == 0 {
		goto ej
	}
	da = c7
ek:
	o6 = m.G1
	if o6 == 0 {
		goto el
	}
	bP = da
em:
	o8 = m.G1
	gW = 0
	if base.B2i32(o8 == gW)|base.B2i32(gP == gW) != 0 {
		goto en
	}
	gX = bP
eo:
	pb = m.G1
	if pb == 0 {
		goto ep
	}
y:
	pc = m.G1
	if pc == 0 {
		goto eq
	}
z:
	pd = m.G1
	if pd == 0 {
		goto er
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	pn = m.G1
	if pn == 1 {
		j = c4
		k = c5
		l = d
		n = bF
		o = ab
		p = c
		q = f
		r = bG
		s = i
		t = bH
		u = bI
		v = z
		w = I
		x = B
		y = 10
		goto a
	}
	db = gY
	goto dA
ed:
	oL = m.G2
	oM = m.G2
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oN - 20
	oO = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = *(*int32)(unsafe.Add(a, uint32(aH)))
	oQ = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	oR = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	oS = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	oT = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	P = oP
	bN = oT
	gM = oQ
	gN = oR
	gO = oS
	goto ee
es:
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pf))) = 0
	pg = m.G2
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi + 4
	pj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(pj)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bP
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = c9
	pk = m.G2
	pl = m.G2
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	*(*int32)(unsafe.Add(a, uint32(pk))) = pm + 20
	gY = 0
	goto A
ef:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 4
	oY = m.G2
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	gP = o0
	goto eg
eh:
	c6 = P + 48
	gQ = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(P+56)))
	o3 = *(*int32)(unsafe.Add(a, uint32(P+52)))
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(P+44))))
	gR = 4
	gS = *(*int32)(unsafe.Add(a, uint32(P+gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gT
	*(*int32)(unsafe.Add(a, uint32(gT+gR))) = gS
	gU = *(*int32)(unsafe.Add(a, uint32(c6)))
	if gU != 0 {
		goto et
	}
eu:
	m.StepsLeft = b - 1
	Fn9843(m, P)
	a = m.M
	b = m.StepsLeft
	c7 = base.B2i32(gQ == 0)
	bO = gQ
	c8 = o3
	c9 = o4
	gV = o2
	goto ei
et:
	m.StepsLeft = b - 1
	Fn9843(m, gU)
	a = m.M
	b = m.StepsLeft
	goto eu
ej:
	if c7 != 0 {
		goto z
	}
	da = base.B2i32(bN == 0)
	goto ek
el:
	if da != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	o7 = Fn3569(m, gV)
	a = m.M
	b = m.StepsLeft
	bP = o7
	goto em
en:
	m.StepsLeft = b - 1
	o9 = Fn7540(m, bO, c8, bP)
	a = m.M
	b = m.StepsLeft
	pa = m.G1
	if pa == 1 {
		goto es
	}
	gX = o9
	goto eo
ep:
	*(*int32)(unsafe.Add(a, uint32(bN))) = gX
	goto y
eq:
	m.StepsLeft = b - 1
	Fn9843(m, bO)
	a = m.M
	b = m.StepsLeft
	goto z
er:
	gY = c9 & 1
	goto A
aE:
	bQ = gZ
	goto aF
aG:
	m.StepsLeft = b - 1
	pr = Fn4142(m, 3737, 2, bQ)
	a = m.M
	b = m.StepsLeft
	ps = m.G1
	if ps == 1 {
		j = bQ
		k = aJ
		l = d
		n = aK
		o = Q
		p = c
		q = f
		r = aL
		s = i
		t = aM
		u = aN
		v = z
		w = I
		x = B
		y = 11
		goto a
	}
	g0 = pr
	goto aH
aI:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g2 = base.B2i32(g1 == 0)
	if g1 == 0 {
		eW = g2
		N = aJ
		cm = aK
		e = Q
		aw = f
		E = aL
		bb = i
		ax = aM
		F = aN
		ay = I
		goto ac
	}
	g3 = g2
	goto aJ
aK:
	g4 = 4
	g5 = *(*int32)(unsafe.Add(a, uint32(Q+g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	*(*int32)(unsafe.Add(a, uint32(g6+g4))) = g5
	g7 = *(*int32)(unsafe.Add(a, uint32(Q+48)))
	if g7 != 0 {
		goto ev
	}
ew:
	m.StepsLeft = b - 1
	Fn9843(m, Q)
	a = m.M
	b = m.StepsLeft
	pv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bR = pv
	goto aL
ev:
	m.StepsLeft = b - 1
	Fn9843(m, g7)
	a = m.M
	b = m.StepsLeft
	goto ew
aM:
	dc = 0
	px = m.G1
	if px == 2 {
		goto ex
	}
	aO = bR
	g9 = dc
ey:
	pE = m.G1
	if pE == 2 {
		goto ez
	}
	dd = dc
eA:
	pL = m.G1
	if pL == 0 {
		goto eB
	}
	aP = g9
	hb = dc
eC:
	pN = m.G1
	if pN == 0 {
		goto eD
	}
eE:
	pO = m.G1
	hc = 0
	if base.B2i32(pO == hc)|base.B2i32(dd == hc) != 0 {
		goto eF
	}
eG:
	pQ = m.G1
	if pQ == 0 {
		goto eH
	}
eI:
	pR = m.G1
	if pR == 0 {
		goto eJ
	}
	de = aP
eK:
	pT = m.G1
	if base.B2i32(pT == 0)|base.B2i32(dd == 1) != 0 {
		goto eL
	}
eM:
	pV = m.G1
	if pV == 0 {
		goto eN
	}
eO:
	p5 = m.G1
	if p5 == 1 {
		j = bR
		k = aJ
		l = d
		n = aK
		o = Q
		p = c
		q = f
		r = aL
		s = i
		t = aM
		u = aN
		v = z
		w = I
		x = B
		y = 12
		goto a
	}
	goto aN
ex:
	py = m.G2
	pz = m.G2
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	*(*int32)(unsafe.Add(a, uint32(py))) = pA - 8
	pB = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(g8)))
	pD = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	aO = pC
	g9 = pD
	goto ey
B:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = hf
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aO
	*(*int32)(unsafe.Add(a, uint32(hg)+4)) = he
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 8
	goto eO
ez:
	pF = m.G2
	pG = m.G2
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pH - 4
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)))
	dd = pK
	goto eA
eB:
	pM = m.G0
	ha = pM - 16
	m.G0 = ha
	aP = ha
	hb = base.B2i32(4294967287 < uint32(aO-9))
	goto eC
eD:
	if hb != 0 {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO
	goto eE
eF:
	m.StepsLeft = b - 1
	Fn4007(m, 16905097, aP)
	a = m.M
	b = m.StepsLeft
	pP = m.G1
	if pP == 1 {
		he = aP
		hf = 0
		goto B
	}
	goto eG
eH:
	base.Wasm_trap_unreachable()
	for {
	}
eJ:
	m.StepsLeft = b - 1
	pS = Fn4121(m)
	a = m.M
	b = m.StepsLeft
	de = pS
	goto eK
eL:
	m.StepsLeft = b - 1
	Fn4136(m, de, aO)
	a = m.M
	b = m.StepsLeft
	hd = 1
	pU = m.G1
	if pU == hd {
		he = de
		hf = hd
		goto B
	}
	goto eM
eN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn4007(m, 16893528, 0)
	a = m.M
	b = m.StepsLeft
	p8 = m.G1
	if p8 == 1 {
		j = df
		k = dg
		l = d
		n = dh
		o = di
		p = c
		q = dj
		r = dk
		s = dl
		t = dm
		u = dn
		v = do
		w = dp
		x = dq
		y = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn4007(m, 16778769, 0)
	a = m.M
	b = m.StepsLeft
	qb = m.G1
	if qb == 1 {
		j = dr
		k = ds
		l = dt
		n = du
		o = dv
		p = dw
		q = dx
		r = dz
		s = dA
		t = dB
		u = dC
		v = dD
		w = dE
		x = dF
		y = 14
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dJ = 0
	qe = m.G1
	if qe == 2 {
		goto eP
	}
	aQ = dG
	hu = dJ
eQ:
	ql = m.G1
	if ql == 2 {
		goto eR
	}
	dK = dJ
eS:
	qs = m.G1
	if qs == 0 {
		goto eT
	}
	aR = hu
	hw = dJ
eU:
	qu = m.G1
	if qu == 0 {
		goto eV
	}
eW:
	qv = m.G1
	hx = 0
	if base.B2i32(qv == hx)|base.B2i32(dK == hx) != 0 {
		goto eX
	}
eY:
	qx = m.G1
	if qx == 0 {
		goto eZ
	}
e0:
	qy = m.G1
	if qy == 0 {
		goto e1
	}
	dL = aR
e2:
	qA = m.G1
	if base.B2i32(qA == 0)|base.B2i32(dK == 1) != 0 {
		goto e3
	}
e4:
	qC = m.G1
	if qC == 0 {
		goto e5
	}
e6:
	qM = m.G1
	if qM == 1 {
		j = dG
		k = hh
		l = hi
		n = dH
		o = hj
		p = dI
		q = hk
		r = hm
		s = hn
		t = ho
		u = hp
		v = hq
		w = hr
		x = hs
		y = 15
		goto a
	}
	goto aZ
eP:
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh - 8
	qi = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(qi)))
	qj = *(*int32)(unsafe.Add(a, uint32(ht)))
	qk = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	aQ = qj
	hu = qk
	goto eQ
C:
	qD = m.G2
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = hA
	qF = m.G2
	qG = m.G2
	qH = *(*int32)(unsafe.Add(a, uint32(qG)))
	*(*int32)(unsafe.Add(a, uint32(qF))) = qH + 4
	qI = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(qI)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = aQ
	*(*int32)(unsafe.Add(a, uint32(hB)+4)) = hz
	qJ = m.G2
	qK = m.G2
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(qJ))) = qL + 8
	goto e6
eR:
	qm = m.G2
	qn = m.G2
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = qo - 4
	qp = m.G2
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	dK = qr
	goto eS
eT:
	qt = m.G0
	hv = qt - 16
	m.G0 = hv
	aR = hv
	hw = base.B2i32(4294967287 < uint32(aQ-9))
	goto eU
eV:
	if hw != 0 {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	goto eW
eX:
	m.StepsLeft = b - 1
	Fn4007(m, 16905097, aR)
	a = m.M
	b = m.StepsLeft
	qw = m.G1
	if qw == 1 {
		hz = aR
		hA = 0
		goto C
	}
	goto eY
eZ:
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	m.StepsLeft = b - 1
	qz = Fn4121(m)
	a = m.M
	b = m.StepsLeft
	dL = qz
	goto e2
e3:
	m.StepsLeft = b - 1
	Fn4136(m, dL, aQ)
	a = m.M
	b = m.StepsLeft
	hy = 1
	qB = m.G1
	if qB == hy {
		hz = dL
		hA = hy
		goto C
	}
	goto e4
e5:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	m.G0 = K - -64
	m.StepsLeft = b
	return J
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	var ae, es, hn, et, eu, bt, bu, bv, af, ag, D, cq, cr, H, ho, bw int32
	var bx, aK, aL, hp, hq, hr, aM, hs, ev, ew, aN, by, ah, ai, ht, bz int32
	var hu, cs, hv, hw, hx, hy, hz, ex, hA, hB, I, ey, hC, hD, hE, hF int32
	var hG, hH, hI, ct, hJ, hK, hL, hM, ez, bA, eA, hN, eB, hO, eC, hP int32
	var hQ, hR, eD, hS, eE, hT, hU, hV, hW, hX, hY, eF, hZ, h0, h1, h2 int32
	var h3, bB, h4, h5, h6, eG, h7, aO, eH, eI, S, aP, aQ, eJ, aj, eK int32
	var T, eL, h8, eM, eN, h9, ia, eO, eP, eQ, eR, eS, ib, ic, eT, cu int32
	var U, id, aR, ie, bC, ig, ih, ii, ij, ik, aS, il, im, in, io, ip int32
	var aT, ak, eU, eV, cv, iq, ir, is, it, iu, iv, iw, bD, ix, iy, eW int32
	var iz, iA, cw, J, iB, bE, iC, eX, iD, iE, bF, iF, iG, bG, iH, iI int32
	var eY, iJ, cx, iK, iL, iM, cy, cz, cA, iN, eZ, iO, iP, iQ, cB, cC int32
	var cD, cE, cF, iR, iS, iT, iU, iV, iW, aU, iX, iY, iZ, i0, i1, e0 int32
	var i2, bH, i3, cG, i4, i5, i6, i7, i8, aV, i9, ja, jb, jc, jd, bI int32
	var bJ, bK, aW, e1, je, jf, jg, jh, ji, jj, jk, cH, jl, jm, e2, jn int32
	var jo, al, e3, jp, jq, e4, e5, jr, js, cI, jt, ju, jv, cJ, cK, cL int32
	var jw, cM, jx, jy, jz, e6, e7, e8, e9, fa, jA, jB, jC, jD, jE, jF int32
	var aX, jG, jH, jI, jJ, cN, jK, fb, cO, cP, cQ, cR, cS, cT, cU, cV int32
	var cW, jL, jM, bL, jN, jO, jP, e, fc, aY, A, y, aZ, a0, bM, a1 int32
	var a2, jQ, jR, bN, jS, bO, jT, cX, jU, jV, jW, jX, jY, fd, jZ, j0 int32
	var K, fe, j1, j2, j3, j4, j5, j6, j7, cY, j8, j9, ka, kb, ff, bP int32
	var fg, kc, fh, kd, fi, ke, kf, kg, fj, kh, fk, ki, kj, kk, kl, km int32
	var kn, fl, ko, kp, kq, kr, ks, cZ, bQ, B, kt, fm, fn, fo, V, am int32
	var fp, fq, E, W, ku, bR, kv, kw, kx, fr, fs, ky, ft, fu, fv, fw int32
	var kz, kA, fx, bS, a3, kB, a4, kC, bT, kD, kE, kF, kG, kH, a5, kI int32
	var kJ, kK, kL, kM, a6, an, fy, fz, c0, kN, kO, kP, kQ, kR, kS, kT int32
	var bU, kU, kV, fA, kW, kX, c1, L, kY, bV, kZ, fB, k0, k1, bW, k2 int32
	var k3, bX, k4, k5, fC, k6, c2, k7, k8, k9, c3, c4, c5, la, fD, lb int32
	var lc, ld, c6, c7, c8, c9, da, le, lf, lg, lh, li, lj, a7, lk, ll int32
	var lm, ln, lo, db, lp, bY, lq, dc, lr, ls, lt, lu, lv, a8, lw, lx int32
	var ly, lz, lA, bZ, b0, b1, a9, fE, lB, lC, lD, lE, lF, lG, lH, dd int32
	var lI, lJ, fF, lK, lL, ao, fG, lM, lN, fH, fI, lO, lP, de, lQ, lR int32
	var lS, df, dg, dh, lT, di, lU, lV, lW, fJ, fK, fL, fM, fN, lX, lY int32
	var lZ, l8, l9, ma, ba, mb, mc, md, me, dj, mf, dk, ap, dl, aq, ar int32
	var as, mg, b2, fO, b3, b4, mh, fP, mi, mj, mk, ml, fQ, b5, mm, dm int32
	var fR, fS, fT, dn, b6, b7, X, Y, mn, fU, fV, do, b8, mo, mp, mq int32
	var mr, ms, mt, fW, mu, mv, bb, bc, mw, mx, my, mz, mA, mB, mC, dp int32
	var mD, fX, mE, fY, fZ, mF, mG, dq, mH, b9, mI, mJ, dr, mK, mL, f0 int32
	var mM, f1, mN, f2, f3, f4, mO, mP, mQ, mR, mS, mT, f5, mU, mV, mW int32
	var ds, mX, f6, mY, dt, du, f7, at, f8, bd, N, f9, ga, gb, au, dv int32
	var gc, O, Z, mZ, dw, m0, m1, gd, ge, m2, gf, dx, gg, m3, m4, gh int32
	var av, be, m5, m6, ca, m7, m8, m9, na, nb, bf, nc, nd, ne, nf, ng int32
	var bg, aw, gi, gj, dy, nh, ni, nj, nk, nl, nm, nn, cb, no, np, gk int32
	var nq, nr, dz, P, ns, cc, nt, gl, nu, nv, cd, nw, nx, ce, ny, nz int32
	var gm, nA, dA, nB, nC, nD, dB, dC, dD, nE, gn, nF, nG, nH, dE, dF int32
	var dG, dH, dI, nI, nJ, nK, nL, nM, nN, bh, nO, nP, nQ, nR, nS, nT int32
	var cf, nU, dJ, nV, nW, nX, nY, nZ, bi, n0, n1, n2, n3, n4, cg, ch int32
	var ci, bj, gp, n5, n6, n7, n8, n9, oa, ob, dK, oc, od, gq, oe, of int32
	var ax, gr, og, oh, gs, gt, oi, oj, dL, ok, ol, om, dM, dN, dO, on int32
	var dP, oo, op, oq, gu, gv, gw, gx, gy, or, os, ot, ou, ov, ow, bk int32
	var ox, oy, oz, oA, dQ, oB, dR, dS, dT, dU, dV, dW, dX, dY, dZ, oC int32
	var oD, cj, oE, oF, oG, aa, ay, az, aA, aB, aC, aD, aE, aF, aG, oH int32
	var oI, oJ, aH, d0, d1, d2, d3, d4, d5, d6, d7, d8, oK, oL, oM, d9 int32
	var ck, oN, oO, oP, oQ, oR, cl, oS, gz, cm, oT, g, h, i, j, k int32
	var l, n, o, p, q, r, oU, oV, oW, oX, oY, oZ, w, o0, o1, o2 int32
	var o3, o4, o5, o6, o7, o8, o9, pa, pb, gA int64
	_, _, _, _, _, _, _ = hg, iO, jx, lb, lU, nF, oo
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
	ho = m.G1
	if ho == 0 {
		goto af
	}
	bw = bu
	bx = bv
	aK = cq
	aL = cr
ag:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 2) != 0 {
		goto ah
	}
	aM = bw
ai:
	hs = m.G1
	if hs == 0 {
		goto aj
	}
	ew = bx
ak:
	aN = aM
	by = ew
	ah = aK
	ai = aL
al:
	ht = m.G1
	if ht != 0 {
		goto am
	}
	bz = c + 104
an:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(f == 3) != 0 {
		goto ao
	}
ap:
	h3 = m.G1
	if h3 == 0 {
		goto aq
	}
	bB = bz
ar:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(f == 4) != 0 {
		goto as
	}
	eG = bB
at:
	h7 = m.G1
	if h7 == 0 {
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
	h8 = m.G1
	if h8 == 0 {
		goto ax
	}
	cu = eK
	U = eL
ay:
	id = m.G1
	if id == 0 {
		goto az
	}
	aR = cu
aA:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(f == 5) != 0 {
		goto aB
	}
aC:
	i1 = m.G1
	if i1 == 0 {
		cN = aR
		goto aD
	}
	e0 = aR
aE:
	i2 = m.G1
	if i2 == 0 {
		goto aF
	}
	bH = e0
aG:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
aI:
	cN = bH
aD:
	jK = m.G1
	if jK == 0 {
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
	jL = m.G1
	if jL == 0 {
		goto aL
	}
	bL = fb
aM:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(f == 7) != 0 {
		goto aN
	}
aO:
	jP = m.G1
	if jP == 0 {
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
	jQ = m.G1
	if jQ == 0 {
		goto aR
	}
	bN = fc
aS:
	jS = m.G1
	if jS == 0 {
		goto aT
	}
	bO = bN
aU:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(f == 8) != 0 {
		goto aV
	}
aW:
	ks = m.G1
	if ks == 0 {
		goto aX
	}
	bQ = bO
	B = bM
aY:
	kt = m.G1
	if kt == 0 {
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
	ku = m.G1
	if ku == 0 {
		goto a2
	}
	bS = fp
	a3 = fq
a3:
	kB = m.G1
	if kB == 0 {
		goto a4
	}
	a4 = bS
a5:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(f == 9) != 0 {
		goto a6
	}
a7:
	lo = m.G1
	if lo == 0 {
		dj = a4
		goto a8
	}
	db = a4
a9:
	lp = m.G1
	if lp == 0 {
		goto ba
	}
	bY = db
bb:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(f == 10) != 0 {
		goto bc
	}
bd:
	dj = bY
a8:
	mf = m.G1
	if mf == 0 {
		goto be
	}
	dk = dj
	ap = a3
	dl = E
	aq = W
	ar = V
	as = am
m:
	mg = m.G1
	if mg == 0 {
		goto bf
	}
	b3 = dk
	b4 = dl
bg:
	mh = m.G1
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
	mm = m.G1
	if mm == 0 {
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
	mn = m.G1
	if mn == 0 {
		goto bo
	}
	do = fS
	b8 = fT
bp:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(f == 12) != 0 {
		goto bq
	}
	f6 = do
br:
	mY = m.G1
	if mY == 0 {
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
	mZ = m.G1
	if mZ == 0 {
		goto bv
	}
	av = dv
	be = gc
bw:
	m5 = m.G1
	if m5 == 0 {
		goto bx
	}
by:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(f == 13) != 0 {
		goto bz
	}
bA:
	nS = m.G1
	if nS == 0 {
		dQ = av
		goto bB
	}
bC:
	nT = m.G1
	if nT == 0 {
		goto bD
	}
	cf = av
bE:
	nU = m.G1
	if base.B2i32(nU == 0)|base.B2i32(f == 14) != 0 {
		goto bF
	}
bG:
	dQ = cf
bB:
	oB = m.G1
	if oB == 0 {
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
	oC = m.G1
	if oC == 0 {
		goto bJ
	}
	cj = e
bK:
	oE = m.G1
	if base.B2i32(oE == 0)|base.B2i32(f == 15) != 0 {
		goto bL
	}
bM:
	oG = m.G1
	if oG == 0 {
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
	oH = m.G1
	if base.B2i32(oH == 0)|base.B2i32(f == 16) != 0 {
		goto bO
	}
bP:
	oJ = m.G1
	if oJ == 0 {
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
	oK = m.G1
	if oK == 0 {
		goto bR
	}
	d9 = d0
	ck = d5
bS:
	oN = m.G1
	if oN == 0 {
		goto bT
	}
bU:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(f == 17) != 0 {
		goto bV
	}
c:
	oR = m.G1
	if oR == 0 {
		goto bW
	}
	cl = ck
d:
	oS = m.G1
	if oS != 0 {
		goto bX
	}
	gz = -1
bY:
	cm = gz
e:
	oT = m.G1
	if oT == 0 {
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
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = r
	oW = m.G2
	oX = m.G2
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(oW))) = oY + 4
	oZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(oZ)))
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
	o0 = m.G2
	o1 = m.G2
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	*(*int32)(unsafe.Add(a, uint32(o0))) = o2 + 52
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
	g2 = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn7558(m, t)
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
	o3 = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(d)+30)) = o3
	o4 = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o4
	o5 = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o5
	o6 = *(*int64)(unsafe.Add(a, _consts[54]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o6
	o7 = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(d))) = o7
	cl = ej
	goto d
ab:
	m.StepsLeft = b - 1
	hd = Fn6943(m, z, bp, v, bq, d, s)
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
	hh = *(*int32)(unsafe.Add(a, _consts[56]))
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
	er = *(*int32)(unsafe.Add(a, _consts[57]))
	cp = *(*int32)(unsafe.Add(a, _consts[58]))
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(cp+12)))
	et = hn | bs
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
	o8 = *(*int64)(unsafe.Add(a, _consts[60]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = o8
	o9 = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o9
	pa = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = pa
	pb = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(d))) = pb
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
	*(*uint8)(unsafe.Add(a, _consts[59])) = uint8(hm)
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
	hq = Fn7058(m, bw, D, bx, aL, C, ac, aK)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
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
	aM = hq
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
	hv = m.G1
	if hv == 2 {
		goto ck
	}
	I = bz
	ey = cs
cl:
	hC = m.G1
	if hC == 2 {
		goto cm
	}
	ct = cs
cn:
	hJ = m.G1
	if hJ == 0 {
		goto co
	}
	bA = ey
	eA = cs
cp:
	hN = m.G1
	eB = 0
	if eA&base.B2i32(hN == eB) == eB {
		goto cq
	}
cr:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(ct == 1) != 0 {
		goto cs
	}
g:
	h2 = m.G1
	if h2 == 1 {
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
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 8
	hz = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(ex)))
	hB = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	I = hA
	ey = hB
	goto cl
q:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = eE
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = I
	*(*int32)(unsafe.Add(a, uint32(eF)+4)) = bA
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 8
	goto g
cm:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 4
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	ct = hI
	goto cn
co:
	if I == 0 {
		goto g
	}
	hK = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn9843(m, hK)
	a = m.M
	b = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, uint32(I+100)))
	m.StepsLeft = b - 1
	Fn9843(m, hL)
	a = m.M
	b = m.StepsLeft
	hM = *(*int32)(unsafe.Add(a, uint32(I+56)))
	m.StepsLeft = b - 1
	Fn9843(m, hM)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(I+392)))
	bA = ez
	eA = base.B2i32(ez == 0)
	goto cp
cq:
	hO = m.G1
	eC = 0
	if base.B2i32(hO == eC)|base.B2i32(ct == eC) != 0 {
		goto ct
	}
cu:
	hQ = m.G1
	if hQ == 0 {
		goto cv
	}
cw:
	goto cr
ct:
	m.StepsLeft = b - 1
	Fn7053(m, bA)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		eE = 0
		goto q
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn9843(m, bA)
	a = m.M
	b = m.StepsLeft
	goto cw
cs:
	m.StepsLeft = b - 1
	Fn7143(m, I)
	a = m.M
	b = m.StepsLeft
	eD = 1
	hS = m.G1
	if hS == eD {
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
	h5 = Fn7123(m, d, aN, bB)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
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
	eG = h5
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
	ib = base.B2i32(eS&32 == 0)
	if eS&32 == 0 {
		goto cz
	}
	ic = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = ic
cA:
	cu = ib
	U = eT
	goto ay
cx:
	h9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if h9 <= T {
		eO = eN
		goto cy
	}
	ia = *(*int32)(unsafe.Add(a, uint32(aP)))
	eP = ia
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
	ig = m.G1
	if ig == 2 {
		goto cB
	}
	aT = 16819530
	ak = aR
	eU = bC
	eV = bC
	cv = bC
cC:
	iq = m.G1
	if iq == 2 {
		goto cD
	}
	bD = bC
cE:
	ix = m.G1
	if ix == 0 {
		goto cF
	}
	cw = eU
	J = eV
cG:
	iB = m.G1
	if iB == 0 {
		goto cH
	}
	bE = cw
cI:
	iC = m.G1
	eX = 0
	if base.B2i32(iC == eX)|base.B2i32(bD == eX) != 0 {
		goto cJ
	}
	bF = bE
cK:
	iF = m.G1
	if iF == 0 {
		goto cL
	}
	bG = cv
cM:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(bD == 1) != 0 {
		goto cN
	}
	cx = ak
cO:
	iK = m.G1
	if iK == 0 {
		goto cP
	}
	cy = aT
	cz = cx
	cA = bF
cQ:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bD == 2) != 0 {
		goto cR
	}
s:
	iQ = m.G1
	if iQ == 0 {
		goto cS
	}
t:
	i0 = m.G1
	if i0 == 1 {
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
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 20
	ik = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ik)))
	il = *(*int32)(unsafe.Add(a, uint32(aS)))
	im = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	io = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	ip = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = il
	ak = ip
	eU = im
	eV = in
	cv = io
	goto cC
h:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = cF
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = cB
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = cD
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = cE
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 20
	goto t
cD:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bD = iw
	goto cE
cF:
	iy = m.G0
	eW = iy - 16
	m.G0 = eW
	m.StepsLeft = b - 1
	iz = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	cw = base.B2i32(iA == 2)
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
	iD = Fn8824(m, bE)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		cB = aT
		cC = ak
		cD = bE
		cE = cv
		cF = 0
		goto h
	}
	bF = iD
	goto cK
cL:
	iG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bG = iG
	goto cM
cN:
	m.StepsLeft = b - 1
	iI = Fn3994(m, 0, bF, bG, aT, ak)
	a = m.M
	b = m.StepsLeft
	eY = 1
	iJ = m.G1
	if iJ == eY {
		cB = aT
		cC = ak
		cD = bF
		cE = bG
		cF = eY
		goto h
	}
	cx = iI
	goto cO
cP:
	iL = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cx
	iM = *(*int32)(unsafe.Add(a, _consts[65]))
	cy = iL
	cz = iM
	cA = J + 12
	goto cQ
cR:
	eZ = 1
	m.StepsLeft = b - 1
	iO = Fn8706(m, cy, cz, eZ, cA)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == eZ {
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
	i4 = m.G1
	if i4 == 2 {
		goto cT
	}
	bI = C
	bJ = ac
	bK = 16819530
	aW = bH
	e1 = cG
cU:
	je = m.G1
	if je == 2 {
		goto cV
	}
	cH = cG
cW:
	jl = m.G1
	if jl == 0 {
		goto cX
	}
	al = e1
	e3 = cG
cY:
	jp = m.G1
	if jp == 0 {
		goto cZ
	}
c0:
	jq = m.G1
	e4 = 0
	if base.B2i32(jq == e4)|base.B2i32(cH == e4) != 0 {
		goto c1
	}
	cI = aW
c2:
	jt = m.G1
	if jt == 0 {
		goto c3
	}
	cJ = bI
	cK = bJ
	cL = bK
c4:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(cH == 1) != 0 {
		goto c5
	}
u:
	jz = m.G1
	if jz == 0 {
		goto c6
	}
v:
	jJ = m.G1
	if jJ == 1 {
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
	i5 = m.G2
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i7 - 20
	i8 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(i8)))
	i9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	ja = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	jd = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	bI = i9
	bJ = ja
	bK = jb
	aW = jc
	e1 = jd
	goto cU
w:
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = fa
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE + 4
	jF = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = e6
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = e7
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = e8
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = e9
	*(*int32)(unsafe.Add(a, uint32(aX)+16)) = al
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 20
	goto v
cV:
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh - 4
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	cH = jk
	goto cW
cX:
	jm = m.G0
	e2 = jm - 16
	m.G0 = e2
	m.StepsLeft = b - 1
	jn = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	al = e2
	e3 = base.B2i32(jo == 2)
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
	jr = Fn3994(m, e5, bI, bJ, bK, aW)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		e6 = bI
		e7 = bJ
		e8 = bK
		e9 = aW
		fa = e5
		goto w
	}
	cI = jr
	goto c2
c3:
	ju = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cI
	jv = *(*int32)(unsafe.Add(a, _consts[65]))
	cJ = jv
	cK = al + 12
	cL = ju
	goto c4
c5:
	cM = 1
	m.StepsLeft = b - 1
	jx = Fn8706(m, cL, cJ, cM, cK)
	a = m.M
	b = m.StepsLeft
	jy = m.G1
	if jy == cM {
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
	jM = *(*int32)(unsafe.Add(a, _consts[18]))
	bL = jM
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3987(m, bL, 16832196, 0)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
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
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	bN = base.B2i32(jR&520 == 0)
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
	jU = m.G1
	if jU == 2 {
		goto c7
	}
	K = bO
	fe = cX
c8:
	j1 = m.G1
	if j1 == 2 {
		goto c9
	}
	cY = cX
da:
	j8 = m.G1
	if j8 == 0 {
		goto db
	}
	bP = fe
	fg = cX
dc:
	kc = m.G1
	fh = 0
	if fg&base.B2i32(kc == fh) == fh {
		goto dd
	}
de:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(cY == 1) != 0 {
		goto df
	}
i:
	kr = m.G1
	if kr == 1 {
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
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX - 8
	jY = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(jY)))
	jZ = *(*int32)(unsafe.Add(a, uint32(fd)))
	j0 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	K = jZ
	fe = j0
	goto c8
x:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = fk
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = K
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = bP
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 8
	goto i
c9:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	cY = j7
	goto da
db:
	if K == 0 {
		goto i
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn9843(m, j9)
	a = m.M
	b = m.StepsLeft
	ka = *(*int32)(unsafe.Add(a, uint32(K+100)))
	m.StepsLeft = b - 1
	Fn9843(m, ka)
	a = m.M
	b = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, uint32(K+56)))
	m.StepsLeft = b - 1
	Fn9843(m, kb)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(K+392)))
	bP = ff
	fg = base.B2i32(ff == 0)
	goto dc
dd:
	kd = m.G1
	fi = 0
	if base.B2i32(kd == fi)|base.B2i32(cY == fi) != 0 {
		goto dg
	}
dh:
	kf = m.G1
	if kf == 0 {
		goto di
	}
dj:
	goto de
dg:
	m.StepsLeft = b - 1
	Fn7053(m, bP)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		fk = 0
		goto x
	}
	goto dh
di:
	m.StepsLeft = b - 1
	Fn9843(m, bP)
	a = m.M
	b = m.StepsLeft
	goto dj
df:
	m.StepsLeft = b - 1
	Fn7143(m, K)
	a = m.M
	b = m.StepsLeft
	fj = 1
	kh = m.G1
	if kh == fj {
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
	kx = base.B2i32(uint32(E) < uint32(int32(uint32(bR)>>15)&127))
	if uint32(E) < uint32(int32(uint32(bR)>>15)&127) {
		ft = V
		goto y
	}
	fr = kx
dl:
	fs = c + 512
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = fs
	ky = *(*int32)(unsafe.Add(a, uint32(fs)))
	dk = ky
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
	kz = base.B2i32(fw&32 == 0)
	if fw&32 == 0 {
		goto dm
	}
	kA = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = kA
dn:
	bS = fx
	a3 = kz
	goto a3
dk:
	kv = *(*int32)(unsafe.Add(a, uint32(V)))
	if kv <= E {
		fr = bR
		goto dl
	}
	kw = *(*int32)(unsafe.Add(a, uint32(am)))
	ft = kw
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
	kD = m.G1
	if kD == 2 {
		goto do
	}
	a6 = 16819530
	an = a4
	fy = bT
	fz = bT
	c0 = bT
dp:
	kN = m.G1
	if kN == 2 {
		goto dq
	}
	bU = bT
dr:
	kU = m.G1
	if kU == 0 {
		goto ds
	}
	c1 = fy
	L = fz
dt:
	kY = m.G1
	if kY == 0 {
		goto du
	}
	bV = c1
dv:
	kZ = m.G1
	fB = 0
	if base.B2i32(kZ == fB)|base.B2i32(bU == fB) != 0 {
		goto dw
	}
	bW = bV
dx:
	k2 = m.G1
	if k2 == 0 {
		goto dy
	}
	bX = c0
dz:
	k4 = m.G1
	if base.B2i32(k4 == 0)|base.B2i32(bU == 1) != 0 {
		goto dA
	}
	c2 = an
dB:
	k7 = m.G1
	if k7 == 0 {
		goto dC
	}
	c3 = a6
	c4 = c2
	c5 = bW
dD:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(bU == 2) != 0 {
		goto dE
	}
z:
	ld = m.G1
	if ld == 0 {
		goto dF
	}
A:
	ln = m.G1
	if ln == 1 {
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
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 20
	kH = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(a5)))
	kJ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kK = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	kM = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	a6 = kI
	an = kM
	fy = kJ
	fz = kK
	c0 = kL
	goto dp
j:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = da
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = c6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(a7)+16)) = c9
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 20
	goto A
dq:
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ - 4
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	bU = kT
	goto dr
ds:
	kV = m.G0
	fA = kV - 16
	m.G0 = fA
	m.StepsLeft = b - 1
	kW = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	c1 = base.B2i32(kX == 2)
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
	k0 = Fn8824(m, bV)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		c6 = a6
		c7 = an
		c8 = bV
		c9 = c0
		da = 0
		goto j
	}
	bW = k0
	goto dx
dy:
	k3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bX = k3
	goto dz
dA:
	m.StepsLeft = b - 1
	k5 = Fn3994(m, 0, bW, bX, a6, an)
	a = m.M
	b = m.StepsLeft
	fC = 1
	k6 = m.G1
	if k6 == fC {
		c6 = a6
		c7 = an
		c8 = bW
		c9 = bX
		da = fC
		goto j
	}
	c2 = k5
	goto dB
dC:
	k8 = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c2
	k9 = *(*int32)(unsafe.Add(a, _consts[65]))
	c3 = k8
	c4 = k9
	c5 = L + 12
	goto dD
dE:
	fD = 1
	m.StepsLeft = b - 1
	lb = Fn8706(m, c3, c4, fD, c5)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == fD {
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
	lr = m.G1
	if lr == 2 {
		goto dG
	}
	bZ = C
	b0 = ac
	b1 = 16819530
	a9 = bY
	fE = dc
dH:
	lB = m.G1
	if lB == 2 {
		goto dI
	}
	dd = dc
dJ:
	lI = m.G1
	if lI == 0 {
		goto dK
	}
	ao = fE
	fG = dc
dL:
	lM = m.G1
	if lM == 0 {
		goto dM
	}
dN:
	lN = m.G1
	fH = 0
	if base.B2i32(lN == fH)|base.B2i32(dd == fH) != 0 {
		goto dO
	}
	de = a9
dP:
	lQ = m.G1
	if lQ == 0 {
		goto dQ
	}
	df = bZ
	dg = b0
	dh = b1
dR:
	lT = m.G1
	if base.B2i32(lT == 0)|base.B2i32(dd == 1) != 0 {
		goto dS
	}
B:
	lW = m.G1
	if lW == 0 {
		goto dT
	}
C:
	me = m.G1
	if me == 1 {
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
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu - 20
	lv = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(lv)))
	lw = *(*int32)(unsafe.Add(a, uint32(a8)))
	lx = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	bZ = lw
	b0 = lx
	b1 = ly
	a9 = lz
	fE = lA
	goto dH
D:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = fN
	lZ = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l9 + 4
	ma = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ma)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = fJ
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = fK
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = fL
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = fM
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = ao
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 20
	goto C
dI:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	dd = lH
	goto dJ
dK:
	lJ = m.G0
	fF = lJ - 16
	m.G0 = fF
	m.StepsLeft = b - 1
	lK = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	ao = fF
	fG = base.B2i32(lL == 2)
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
	lO = Fn3994(m, fI, bZ, b0, b1, a9)
	a = m.M
	b = m.StepsLeft
	lP = m.G1
	if lP == 1 {
		fJ = bZ
		fK = b0
		fL = b1
		fM = a9
		fN = fI
		goto D
	}
	de = lO
	goto dP
dQ:
	lR = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = de
	lS = *(*int32)(unsafe.Add(a, _consts[65]))
	df = lS
	dg = ao + 12
	dh = lR
	goto dR
dS:
	di = 1
	m.StepsLeft = b - 1
	lU = Fn8706(m, dh, df, di, dg)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == di {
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
	fP = mh
	goto bi
bj:
	mi = m.G1
	if base.B2i32(mi == 0)|base.B2i32(f == 11) != 0 {
		goto dU
	}
dV:
	mk = m.G1
	if mk != 0 {
		goto dW
	}
	ml = *(*int32)(unsafe.Add(a, uint32(e)))
	fQ = ml
dX:
	b5 = fQ
	goto bk
dU:
	m.StepsLeft = b - 1
	Fn7558(m, e)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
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
	mp = m.G1
	if mp == 2 {
		goto dY
	}
	bb = e
	bc = A
dZ:
	mw = m.G1
	if mw == 2 {
		goto d0
	}
	dp = 0
d1:
	mD = m.G1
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
	mI = m.G1
	if mI == 0 {
		goto d6
	}
	dr = bc
d7:
	mK = m.G1
	if base.B2i32(mK == 0)|base.B2i32(dp == 1) != 0 {
		goto d8
	}
	f1 = b9
d9:
	mN = m.G1
	if mN == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	mX = m.G1
	if mX == 1 {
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
	mq = m.G2
	mr = m.G2
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ms - 8
	mt = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(mt)))
	mu = *(*int32)(unsafe.Add(a, uint32(fW)))
	mv = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	bb = mu
	bc = mv
	goto dZ
E:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = f4
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f2
	*(*int32)(unsafe.Add(a, uint32(f5)+4)) = f3
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 8
	ds = 0
	goto k
d0:
	mx = m.G2
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mx))) = mz - 4
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	dp = mC
	goto d1
d2:
	fX = mD
	goto d3
d4:
	mE = m.G1
	fY = 0
	if base.B2i32(mE == fY)|base.B2i32(dp == fY) != 0 {
		goto eb
	}
	dq = bb
ec:
	mH = m.G1
	if mH == 0 {
		goto ed
	}
	b9 = dq
	goto d5
eb:
	fZ = 0
	m.StepsLeft = b - 1
	mF = Fn3591(m, bb, fZ)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		f2 = bb
		f3 = bc
		f4 = fZ
		goto E
	}
	dq = mF
	goto ec
ed:
	ds = dq
	goto k
d6:
	mJ = *(*int32)(unsafe.Add(a, uint32(bc+68)))
	dr = mJ & 16777215
	goto d7
d8:
	m.StepsLeft = b - 1
	mL = Fn3591(m, b9, dr)
	a = m.M
	b = m.StepsLeft
	f0 = 1
	mM = m.G1
	if mM == f0 {
		f2 = b9
		f3 = dr
		f4 = f0
		goto E
	}
	f1 = mL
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
	m2 = *(*int32)(unsafe.Add(a, uint32(ge)))
	aH = e
	d0 = m2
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
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+1)))
	if m3&32 != 0 {
		goto ei
	}
	gh = gg
ej:
	av = gh
	be = dx
	goto bw
eg:
	m0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if m0 <= O {
		gd = dv
		goto eh
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(au)))
	gf = m1
	goto F
ei:
	m4 = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = m4
	goto ej
bx:
	if C != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	goto by
bz:
	ca = 0
	m7 = m.G1
	if m7 == 2 {
		goto ek
	}
	bg = 16819530
	aw = c
	gi = ca
	gj = ca
	dy = ca
el:
	nh = m.G1
	if nh == 2 {
		goto em
	}
	cb = ca
en:
	no = m.G1
	if no == 0 {
		goto eo
	}
	dz = gi
	P = gj
ep:
	ns = m.G1
	if ns == 0 {
		goto eq
	}
	cc = dz
er:
	nt = m.G1
	gl = 0
	if base.B2i32(nt == gl)|base.B2i32(cb == gl) != 0 {
		goto es
	}
	cd = cc
et:
	nw = m.G1
	if nw == 0 {
		goto eu
	}
	ce = dy
ev:
	ny = m.G1
	if base.B2i32(ny == 0)|base.B2i32(cb == 1) != 0 {
		goto ew
	}
	dA = aw
ex:
	nB = m.G1
	if nB == 0 {
		goto ey
	}
	dB = bg
	dC = dA
	dD = cd
ez:
	nE = m.G1
	if base.B2i32(nE == 0)|base.B2i32(cb == 2) != 0 {
		goto eA
	}
G:
	nH = m.G1
	if nH == 0 {
		goto eB
	}
H:
	nR = m.G1
	if nR == 1 {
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
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 20
	nb = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(bf)))
	nd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = nc
	aw = ng
	gi = nd
	gj = ne
	dy = nf
	goto el
l:
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nJ))) = dI
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM + 4
	nN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(nN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = dE
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = dG
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = dH
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ + 20
	goto H
em:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	cb = nn
	goto en
eo:
	np = m.G0
	gk = np - 16
	m.G0 = gk
	m.StepsLeft = b - 1
	nq = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	dz = base.B2i32(nr == 2)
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
	nu = Fn8824(m, cc)
	a = m.M
	b = m.StepsLeft
	nv = m.G1
	if nv == 1 {
		dE = bg
		dF = aw
		dG = cc
		dH = dy
		dI = 0
		goto l
	}
	cd = nu
	goto et
eu:
	nx = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ce = nx
	goto ev
ew:
	m.StepsLeft = b - 1
	nz = Fn3994(m, 0, cd, ce, bg, aw)
	a = m.M
	b = m.StepsLeft
	gm = 1
	nA = m.G1
	if nA == gm {
		dE = bg
		dF = aw
		dG = cd
		dH = ce
		dI = gm
		goto l
	}
	dA = nz
	goto ex
ey:
	nC = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = dA
	nD = *(*int32)(unsafe.Add(a, _consts[65]))
	dB = nC
	dC = nD
	dD = P + 12
	goto ez
eA:
	gn = 1
	m.StepsLeft = b - 1
	nF = Fn8706(m, dB, dC, gn, dD)
	a = m.M
	b = m.StepsLeft
	nG = m.G1
	if nG == gn {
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
	nV = m.G1
	if nV == 2 {
		goto eC
	}
	cg = C
	ch = ac
	ci = 16819530
	bj = cf
	gp = dJ
eD:
	n5 = m.G1
	if n5 == 2 {
		goto eE
	}
	dK = dJ
eF:
	oc = m.G1
	if oc == 0 {
		goto eG
	}
	ax = gp
	gr = dJ
eH:
	og = m.G1
	if og == 0 {
		goto eI
	}
eJ:
	oh = m.G1
	gs = 0
	if base.B2i32(oh == gs)|base.B2i32(dK == gs) != 0 {
		goto eK
	}
	dL = bj
eL:
	ok = m.G1
	if ok == 0 {
		goto eM
	}
	dM = cg
	dN = ch
	dO = ci
eN:
	on = m.G1
	if base.B2i32(on == 0)|base.B2i32(dK == 1) != 0 {
		goto eO
	}
I:
	oq = m.G1
	if oq == 0 {
		goto eP
	}
J:
	oA = m.G1
	if oA == 1 {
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
	nW = m.G2
	nX = m.G2
	nY = *(*int32)(unsafe.Add(a, uint32(nX)))
	*(*int32)(unsafe.Add(a, uint32(nW))) = nY - 20
	nZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(nZ)))
	n0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	n1 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	n3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	n4 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	cg = n0
	ch = n1
	ci = n2
	bj = n3
	gp = n4
	goto eD
K:
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	*(*int32)(unsafe.Add(a, uint32(os))) = gy
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov + 4
	ow = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(ow)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = gu
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = gv
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = gw
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = gx
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = ax
	ox = m.G2
	oy = m.G2
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	*(*int32)(unsafe.Add(a, uint32(ox))) = oz + 20
	goto J
eE:
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 - 4
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	dK = ob
	goto eF
eG:
	od = m.G0
	gq = od - 16
	m.G0 = gq
	m.StepsLeft = b - 1
	oe = Fn8722(m)
	a = m.M
	b = m.StepsLeft
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	ax = gq
	gr = base.B2i32(of == 2)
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
	oi = Fn3994(m, gt, cg, ch, ci, bj)
	a = m.M
	b = m.StepsLeft
	oj = m.G1
	if oj == 1 {
		gu = cg
		gv = ch
		gw = ci
		gx = bj
		gy = gt
		goto K
	}
	dL = oi
	goto eL
eM:
	ol = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = dL
	om = *(*int32)(unsafe.Add(a, _consts[65]))
	dM = om
	dN = ax + 12
	dO = ol
	goto eN
eO:
	dP = 1
	m.StepsLeft = b - 1
	oo = Fn8706(m, dO, dM, dP, dN)
	a = m.M
	b = m.StepsLeft
	op = m.G1
	if op == dP {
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
	oD = *(*int32)(unsafe.Add(a, _consts[18]))
	cj = oD
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn3987(m, cj, 16832196, 0)
	a = m.M
	b = m.StepsLeft
	oF = m.G1
	if oF == 1 {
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
	Fn4097(m, aa)
	a = m.M
	b = m.StepsLeft
	oI = m.G1
	if oI == 1 {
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
	oL = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	oM = *(*int32)(unsafe.Add(a, _consts[66]))
	d9 = base.B2i32(oL != oM)
	ck = 0
	goto bS
bT:
	if d9 != 0 {
		goto c
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if oO&8 != 0 {
		goto c
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn8425(m, aH)
	a = m.M
	b = m.StepsLeft
	oQ = m.G1
	if oQ == 1 {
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
func Fn7494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, gN, gO, gP, gQ, gR, e, gS, gT, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, c, S, dO int32
	var cx, cy, cz, cA, dP, cB, cC, cD, cE, cF, cG, cH, cI, cJ, dQ, cK int32
	var cL, cM, cN, he, hf, hg, hh, hi, hj, hk, ap, hl, hm, dR, dS, hn int32
	var ho, bP, h, bn, hp, dT, hq, hr, bo, hs, ht, dU, dV, l, n, B int32
	var I, cO, cP, cQ, cR, K, cS, T, U, aq, V, W, i, X, Y, hu int32
	var dW, dX, dY, cT, ar, as, bQ, hv, cU, hw, dZ, bp, bR, hx, bq, cV int32
	var d0, d1, hy, hz, br, hA, d2, hB, d3, cW, cX, cY, d4, d5, d6, cZ int32
	var d7, hC, d8, bs, d9, bt, c0, bS, hD, ea, eb, ec, hE, hF, ed, ee int32
	var ef, hG, bu, L, hH, hI, hJ, hK, bT, eg, bU, hL, eh, ei, ej, hM int32
	var bv, hN, ek, el, bV, em, hO, at, bW, bX, bY, bZ, hP, hQ, en, au int32
	var N, hR, hS, eo, hT, b0, hU, c1, aF, hV, ep, c2, c3, c4, hW, hX int32
	var hY, c5, hZ, b1, b2, b3, b4, h0, eq, er, es, et, eu, h1, ev, h2 int32
	var ew, ex, ey, bw, ez, bx, c6, b5, h3, eA, eB, eC, h4, h5, eD, eE int32
	var eF, h6, by, O, h7, h8, h9, ia, b6, eG, b7, ib, eH, eI, eJ, ic int32
	var eK, id, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, ie int32
	var eY, eZ, c7, ig, e0, e1, e2, e3, e4, aG, bz, e5, b8, c8, o, ih int32
	var b9, ii, ij, ca, J, ik, e6, e7, il, e8, e9, p, fa, av, Z, C int32
	var aa, fb, c9, fc, ab, im, in, da, aw, io, fd, db, fe, ff, ip, iq int32
	var cb, cc, ir, is, it, aH, iu, dc, fg, iv, fh, iw, cd, fi, fj, fk int32
	var fl, dd, bA, fm, fn, ix, bB, de, fo, ce, fp, bC, df, iy, fq, fr int32
	var fs, ft, fu, fv, fw, fx, iz, fy, aI, P, ac, ad, ae, iA, dg, fz int32
	var iB, fA, fB, dh, cf, cg, ch, bD, ci, cj, ck, cl, iC, fC, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, iD, di, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, D, E, F, cm, d, fU, fV, j, af, aJ, fW, G, iE, bE, fX int32
	var iF, iG, iH, iI, cn, H, q, r, iJ, ax, iK, aK, iL, iM, fY, iN int32
	var dj, co, aL, iO, cp, dk, fZ, f0, iP, iQ, iR, f1, iS, cq, cr, cs int32
	var ay, az, iT, iU, iV, aM, iW, bF, iX, f2, iY, f3, iZ, dl, f4, f5 int32
	var f6, bG, f7, ct, bH, bI, i0, aN, f8, i1, i2, i3, f9, ga, gb, gc int32
	var gd, i4, i5, ge, gf, gg, dm, dn, gh, do, cu, dp, dq, i6, gi, gj int32
	var gk, bJ, dr, bK, aA, bL, bM, bN, i7, gl, ds, dt, du, dv, dw, dx int32
	var dy, i8, gm, ag, ah, Q, ai, aj, ak, al, R, am, i9, cv, gn, ja int32
	var gp, k, aB, aC, aD, s, t, u, v, w, x, y, z, A, jb, gq int32
	var cw, aO, dz, gr, bO, gs, an, jc, ao, jd, gt, gu, gv, gw, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, je, gx, aP, aQ, aE int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, jf, gy, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, jg, jh, dN, ji int32
	var jj, jk, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm, jl, jm, jn, jo, jp, jq, f, jr, js, jt int32
	var ju, jv int64
	g = 0
	gN = m.G1
	if gN == 2 {
		goto s
	}
	c = l0
	S = l1
	dO = g
	cx = g
	cy = g
	cz = g
	cA = g
	dP = g
	cB = g
	cC = g
	cD = g
	cE = g
	cF = g
	cG = g
	cH = g
	cI = g
	cJ = g
	dQ = g
	cK = g
	cL = g
	cM = g
	cN = g
t:
	he = m.G1
	if he == 2 {
		goto u
	}
	ap = g
v:
	hl = m.G1
	if hl == 0 {
		goto w
	}
	bP = dO
	h = dP
	bn = dQ
x:
	hp = m.G1
	dT = 0
	if base.B2i32(hp == dT)|base.B2i32(ap == dT) != 0 {
		goto y
	}
	bo = cx
z:
	hs = m.G1
	if hs == 0 {
		goto A
	}
	dV = bP
	l = cE
	n = cG
	B = cH
	I = cJ
B:
	cO = dV
	cP = bo
	cQ = cy
	cR = cz
	K = cA
	cS = cB
	T = cC
	U = cD
	aq = cF
	V = cI
	W = cK
	i = cL
	X = cM
	Y = cN
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = m.G1
	if hu == 0 {
		goto C
	}
	cT = cO
	ar = cP
	as = cR
	bQ = cS
D:
	hv = m.G1
	if hv == 0 {
		goto E
	}
	bp = cT
	bR = cQ
F:
	hx = m.G1
	if hx == 0 {
		goto G
	}
	at = bp
	bW = ar
	bX = bR
	bY = as
	bZ = bQ
H:
	hP = m.G1
	if hP == 0 {
		goto I
	}
	au = bX
	N = bY
J:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(ap == 1) != 0 {
		goto K
	}
	b0 = bW
L:
	hU = m.G1
	if hU == 0 {
		goto M
	}
	c2 = b0
	c3 = au
	c4 = N
N:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(ap == 2) != 0 {
		goto O
	}
	c5 = c2
P:
	hZ = m.G1
	if hZ == 0 {
		goto Q
	}
R:
	b1 = at
	b2 = c5
	b3 = c3
	b4 = c4
h:
	h0 = m.G1
	if h0 == 0 {
		goto S
	}
	eO = b1
	eP = b2
	eQ = b3
	eR = b4
T:
	eS = eO
	eT = eP
	eU = eQ
	eV = eR
	eW = K
	eX = bZ
U:
	ie = m.G1
	if ie == 0 {
		goto V
	}
	e1 = eS
	e2 = eU
	e3 = eV
	e4 = eX
W:
	aG = e1
	bz = eT
	e5 = e2
	b8 = e3
	c8 = eW
	o = e4
X:
	ih = m.G1
	if ih != 0 {
		goto Y
	}
	b9 = base.B2i32(4 < uint32(bz&255))
Z:
	ii = m.G1
	if ii == 0 {
		goto aa
	}
	ca = b9
	J = aq
ab:
	ik = m.G1
	if ik == 0 {
		goto ac
	}
	e9 = bz
	p = ca
	fa = c8
	av = U
	Z = V
ad:
	C = aG
	aa = e9
	fb = b8
	c9 = fa
	fc = T
	ab = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = m.G1
	if im == 0 {
		goto af
	}
	da = fb
	aw = fc
ag:
	io = m.G1
	if io == 0 {
		goto ah
	}
	cb = da
	cc = c9
ai:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(ap == 3) != 0 {
		goto aj
	}
	aH = aw
ak:
	iu = m.G1
	if iu == 0 {
		goto al
	}
	fj = cb
	fk = cc
	fl = ab
am:
	dd = fj
	bA = fk
	fm = aH
	fn = fl
an:
	ix = m.G1
	if ix == 0 {
		goto ao
	}
	bC = fm
	df = fn
ap:
	iy = m.G1
	if iy == 0 {
		goto aq
	}
	fr = C
	fs = dd
ar:
	ft = fr
	fu = fs
	fv = bA
	fw = bC
	fx = df
as:
	iz = m.G1
	if iz != 0 {
		goto at
	}
	fy = -2
au:
	aI = ft
	P = fy
	ac = fv
	ad = fw
	ae = fx
c:
	iA = m.G1
	if iA == 0 {
		goto av
	}
	fA = aI
	fB = ac
aw:
	dh = fA
	cf = aa
	cg = p
	ch = P
	bD = fB
	ci = ad
	cj = av
	ck = Z
	cl = ae
m:
	iC = m.G1
	if iC == 0 {
		goto ax
	}
	fC = dh
	fD = cf
	fE = cg
	fF = ch
	fG = bD
	fH = ci
	fI = cj
	fJ = J
	fK = ck
	fL = cl
ay:
	iD = m.G1
	if iD == 0 {
		goto az
	}
	fP = fC
	fQ = fE
	fR = fH
	fS = fI
	fT = fJ
	D = fL
	E = X
aA:
	F = fP
	cm = fD
	d = fQ
	fU = fF
	fV = fG
	j = fR
	af = fS
	aJ = fT
	fW = fK
	G = Y
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = m.G1
	if iE == 0 {
		goto aC
	}
	H = fU
	q = fV
	r = fW
aD:
	iJ = m.G1
	if iJ == 0 {
		goto aE
	}
	dj = cm
	co = q
	aL = af
aF:
	iO = m.G1
	if iO == 0 {
		goto aG
	}
	cq = dj
	cr = co
	cs = aL
	ay = r
	az = G
aH:
	iT = m.G1
	if base.B2i32(iT == 0)|base.B2i32(ap == 4) != 0 {
		goto aI
	}
	aM = cq
aJ:
	iW = m.G1
	if iW == 0 {
		goto aK
	}
	f4 = aM
	f5 = cr
	f6 = cs
aL:
	bG = f4
	f7 = f5
	ct = f6
	bH = ay
	bI = az
aM:
	i0 = m.G1
	if i0 == 0 {
		goto aN
	}
	f9 = bG
	ga = f7
	gb = ct
	gc = bH
	gd = bI
aO:
	i4 = m.G1
	if i4 == 0 {
		goto aP
	}
	gf = d
	gg = ga
aQ:
	dm = f9
	dn = gf
	gh = gg
	do = j
	cu = gb
	dp = gc
	dq = gd
aR:
	i6 = m.G1
	if i6 == 0 {
		goto aS
	}
	bJ = dm
	dr = dn
	bK = gh
	aA = do
	bL = cu
	bM = dp
	bN = dq
n:
	i7 = m.G1
	if i7 == 0 {
		goto aT
	}
	ds = bJ
	dt = dr
	du = bK
	dv = aA
	dw = bL
	dx = bM
	dy = bN
o:
	i8 = m.G1
	if i8 != 0 {
		goto aU
	}
	gm = F
aV:
	ag = ds
	ah = dt
	Q = H
	ai = du
	aj = dv
	ak = dw
	al = dx
	R = gm
	am = dy
d:
	i9 = m.G1
	if i9 == 0 {
		goto aW
	}
	gn = F
aX:
	ja = m.G1
	if ja != 0 {
		goto aY
	}
	gp = R
aZ:
	k = gp
	aB = ag
	aC = ah
	aD = Q
	s = ai
	t = aj
	u = ak
	v = aJ
	w = al
	x = D
	y = R
	z = E
	A = am
a:
	jb = m.G1
	if jb == 0 {
		goto a0
	}
	dA = k
	dB = aB
	dC = aC
	dD = aD
	dE = s
	dF = t
	dG = u
	dH = v
	dI = w
	dJ = x
	dK = y
	dL = z
	dM = A
p:
	je = m.G1
	if je != 0 {
		goto a1
	}
	gx = 1
a2:
	aP = c
	aQ = dA
	aE = gx
	aR = dC
	aS = dD
	aT = dE
	aU = o
	aV = dF
	aW = dG
	aX = dH
	aY = dI
	aZ = dJ
	a0 = dK
	a1 = dL
	a2 = dM
e:
	jf = m.G1
	if jf == 0 {
		goto a3
	}
	gy = aP
	gz = aQ
	gA = aE
	gB = aR
	gC = aS
	gD = aT
	gE = aU
	gF = aV
	gG = aW
	gH = aX
	gI = aY
	gJ = aZ
	gK = a0
	gL = a1
	gM = a2
a4:
	jg = m.G1
	if jg == 0 {
		goto a5
	}
	dN = gy
a6:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(ap == 5) != 0 {
		goto a7
	}
a8:
	jk = m.G1
	if jk == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 88
	gR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(e)))
	gT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	gY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	g0 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	g4 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+64))
	g8 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	ha = *(*int32)(unsafe.Add(a, uint32(e)+76))
	hb = *(*int32)(unsafe.Add(a, uint32(e)+80))
	hc = *(*int32)(unsafe.Add(a, uint32(e)+84))
	hd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = gS
	S = hd
	dO = gT
	cx = gU
	cy = gV
	cz = gW
	cA = gX
	dP = gY
	cB = gZ
	cC = g0
	cD = g1
	cE = g2
	cF = g3
	cG = g4
	cH = g5
	cI = g6
	cJ = g7
	dQ = g8
	cK = g9
	cL = ha
	cM = hb
	cN = hc
	goto t
b:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = bm
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bn
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+84)) = bl
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 88
	m.StepsLeft = b
	return 0
u:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 4
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	ap = hk
	goto v
w:
	hm = m.G0
	dR = hm - 32
	m.G0 = dR
	dS = c + 8
	hn = *(*int32)(unsafe.Add(a, uint32(dS)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn+4)))
	bP = ho
	h = dR
	bn = dS
	goto x
y:
	m.StepsLeft = b - 1
	hq = m.T0[bP].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		a3 = c
		a4 = bP
		a5 = cx
		a6 = cy
		a7 = cz
		a8 = cA
		a9 = cB
		ba = cC
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cJ
		bi = cK
		bj = cL
		bk = cM
		bl = cN
		bm = 0
		goto b
	}
	bo = hq
	goto z
A:
	ht = base.B2i32(bo == -1)
	if bo == -1 {
		goto ba
	}
	dU = bo
bb:
	dV = ht
	l = c + 20
	n = c + 12
	B = dU
	I = c + 16
	goto B
ba:
	dU = 0
	goto bb
C:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dX = int32(1) << (uint(dW) % 32)
	dY = *(*int32)(unsafe.Add(a, uint32(I)))
	cT = base.B2i32(dX == dY)
	ar = dW
	as = dX
	bQ = dY
	goto D
E:
	if cT == 0 {
		goto bc
	}
bd:
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = dZ
	bR = base.B2i32(uint32(dZ) < 4)
	goto F
bc:
	cU = *(*int32)(unsafe.Add(a, uint32(c+4)))
	hw = base.B2i32(cU != -1)
	if cU != -1 {
		aG = cU
		bz = ar
		e5 = hw
		b8 = as
		c8 = K
		o = bQ
		goto X
	}
	goto bd
G:
	if bR == 0 {
		goto be
	}
	d0 = bR
	d1 = bQ
bf:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	hy = base.B2i32(uint32(ar) < 5)
	if uint32(ar) < 5 {
		cW = hy
		cX = d0
		cY = K
		goto q
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ar<<3)+uint32(_consts[67])))
	br = hz << 2
	hA = base.B2i32(br == 0)
	if br == 0 {
		cW = br
		cX = hA
		cY = K
		goto q
	}
	d2 = int32(8) << (uint(ar) % 32)
	hB = *(*int32)(unsafe.Add(a, uint32(l)))
	d3 = int32(int64(d2) + int64(hB))
	base.MemoryFill(m, d3, int32(0), br)
	cW = br
	cX = d3
	cY = d2
q:
	d4 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(d4) < uint32(d5) {
		goto bg
	}
bh:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eS = cW
	eT = hM
	eU = cX
	eV = as
	eW = cY
	eX = d1
	goto U
bi:
	bv = bq - 1
	if 134217728 <= uint32(bv) {
		gy = c
		gz = bp
		gA = bv
		gB = cV
		gC = as
		gD = K
		gE = bq
		gF = T
		gG = U
		gH = aq
		gI = V
		gJ = W
		gK = i
		gL = X
		gM = Y
		goto a4
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hN
	ek = 32 - base.I32_clz(bv)
	el = 2
	if uint32(el) < uint32(ek) {
		goto bj
	}
	bV = el
bk:
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(bV)
	em = bV << 3
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(em)+uint32(_consts[68]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+9)) = uint16(hO)
	at = int32(8) << (uint(bV) % 32)
	bW = bv
	bX = base.B2i32(uint32(bv) < 16)
	bY = em
	bZ = bq
	goto H
be:
	bq = bp << 1
	cV = base.B2i32(uint32(bq) <= uint32(as))
	if cV&base.B2i32(uint32(as) < uint32(bp<<2)) == 0 {
		goto bi
	}
	d0 = cV
	d1 = bq
	goto bf
bg:
	d6 = c + 20
	cZ = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = c + 2
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bs = int32(int64(cZ) + int64(int32(8)<<(uint(d8)%32)))
	d9 = c + 12
	bt = 0
	c0 = d4
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = cZ + c0<<3
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if hD != -1 {
		goto bm
	}
	ei = bt
bn:
	ej = c0 + 1
	if ej != d5 {
		bt = ei
		c0 = ej
		goto bl
	}
	goto bh
bm:
	ea = cZ + bt<<3
	if bS != ea {
		goto bo
	}
bp:
	if base.B2i32(uint32(d8) < 5)|base.B2i32(bs == 0) != 0 {
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ec = -1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	ed = *(*int32)(unsafe.Add(a, uint32(bS)))
	ee = ed
	ef = ed
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(eb) {
		goto br
	}
	bu = 0
bs:
	L = ee & int32(int64(ec<<(uint(hE)%32))^int64(ec))
	switch hF {
	case 0:
		goto bt
	case 1:
		goto bu
	case 2:
		goto bv
	default:
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bu+L<<2)))
	bT = hK
i:
	if 2 <= uint32(bT) {
		goto bw
	}
	bU = bt + 2
	switch hC {
	case 0:
		goto bx
	case 1:
		goto by
	case 2:
		goto bz
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bs+L<<2))) = bU
f:
	hL = *(*int32)(unsafe.Add(a, uint32(d9)))
	eh = 1
	*(*int32)(unsafe.Add(a, uint32(d9))) = hL + eh
	ei = bt + eh
	goto bn
bo:
	ju = *(*int64)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(ea))) = ju
	goto bp
br:
	hG = *(*int32)(unsafe.Add(a, uint32(d6)))
	bu = int32(int64(hG) + int64(int32(8)<<(uint(eb)%32)))
	goto bs
bv:
	hJ = *(*int32)(unsafe.Add(a, uint32(bu+L<<2)))
	bT = hJ
	goto i
bu:
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(bu+L<<1))))
	bT = hI
	goto i
bt:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(L+bu))))
	bT = hH
	goto i
bw:
	eg = int32(uint32(ef) >> 11)
	ee = eg + L*5 + 1
	ef = eg
	goto bq
bz:
	*(*int32)(unsafe.Add(a, uint32(bs+L<<2))) = bU
	goto f
by:
	*(*uint16)(unsafe.Add(a, uint32(bs+L<<1))) = uint16(bU)
	goto f
bx:
	*(*uint8)(unsafe.Add(a, uint32(L+bs))) = uint8(bU)
	goto f
bj:
	bV = ek
	goto bk
I:
	if bX != 0 {
		c2 = bW
		c3 = bX
		c4 = bY
		goto N
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[67])))
	en = hQ << 2
	au = en + at
	N = en
	goto J
K:
	m.StepsLeft = b - 1
	hS = Fn4586(m, au)
	a = m.M
	b = m.StepsLeft
	eo = 1
	hT = m.G1
	if hT == eo {
		a3 = c
		a4 = at
		a5 = bW
		a6 = au
		a7 = N
		a8 = K
		a9 = bZ
		ba = T
		bb = U
		bc = l
		bd = aq
		be = n
		bf = B
		bg = V
		bh = I
		bi = W
		bj = i
		bk = X
		bl = Y
		bm = eo
		goto b
	}
	b0 = hS
	goto L
M:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b0
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c1
	aF = at + b0
	hV = base.B2i32(aF == c1)
	if aF == c1 {
		b1 = hV
		b2 = aF
		b3 = au
		b4 = N
		goto h
	}
	ep = base.B2i32(N == 0)
	if N == 0 {
		b1 = ep
		b2 = aF
		b3 = au
		b4 = N
		goto h
	}
	base.MemoryFill(m, aF, int32(0), N)
	b1 = ep
	b2 = aF
	b3 = au
	b4 = N
	goto h
O:
	m.StepsLeft = b - 1
	hX = Fn4586(m, at)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		a3 = c
		a4 = at
		a5 = c2
		a6 = c3
		a7 = c4
		a8 = K
		a9 = bZ
		ba = T
		bb = U
		bc = l
		bd = aq
		be = n
		bf = B
		bg = V
		bh = I
		bi = W
		bj = i
		bk = X
		bl = Y
		bm = 2
		goto b
	}
	c5 = hX
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c5
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto R
S:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+11)) = uint8(eq)
	er = h + 8
	es = *(*int32)(unsafe.Add(a, uint32(c+4)))
	et = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if uint32(es) < uint32(et) {
		goto bA
	}
bB:
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	eK = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(5 <= uint32(ic)) {
	}
	m.StepsLeft = b - 1
	Fn4609(m, eK)
	a = m.M
	b = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(eL)
	eM = c + 1
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(h)+9)))
	*(*uint16)(unsafe.Add(a, uint32(eM))) = uint16(eN)
	eO = eM
	eP = eL
	eQ = eN
	eR = eK
	goto T
bA:
	eu = 20
	h1 = *(*int32)(unsafe.Add(a, uint32(c+eu)))
	ev = h + 10
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	ex = h + 28
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bw = int32(int64(ey) + int64(int32(8)<<(uint(ew)%32)))
	ez = h + eu
	bx = eq
	c6 = es
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = h1 + c6<<3
	h3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if h3 != -1 {
		goto bD
	}
	eI = bx
bE:
	eJ = c6 + 1
	if eJ != et {
		bx = eI
		c6 = eJ
		goto bC
	}
	goto bB
bD:
	eA = ey + bx<<3
	if b5 != eA {
		goto bF
	}
bG:
	if base.B2i32(uint32(ew) < 5)|base.B2i32(bw == 0) != 0 {
		goto g
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(er))))
	eC = -1
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	eD = *(*int32)(unsafe.Add(a, uint32(b5)))
	eE = eD
	eF = eD
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 5 <= uint32(eB) {
		goto bI
	}
	by = 0
bJ:
	O = eE & int32(int64(eC<<(uint(h4)%32))^int64(eC))
	switch h5 {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
	}
	ia = *(*int32)(unsafe.Add(a, uint32(by+O<<2)))
	b6 = ia
j:
	if 2 <= uint32(b6) {
		goto bN
	}
	b7 = bx + 2
	switch h2 {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(bw+O<<2))) = b7
g:
	ib = *(*int32)(unsafe.Add(a, uint32(ez)))
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(ez))) = ib + eH
	eI = bx + eH
	goto bE
bF:
	jv = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(eA))) = jv
	goto bG
bI:
	h6 = *(*int32)(unsafe.Add(a, uint32(ex)))
	by = int32(int64(h6) + int64(int32(8)<<(uint(eB)%32)))
	goto bJ
bM:
	h9 = *(*int32)(unsafe.Add(a, uint32(by+O<<2)))
	b6 = h9
	goto j
bL:
	h8 = int32(*(*uint16)(unsafe.Add(a, uint32(by+O<<1))))
	b6 = h8
	goto j
bK:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(O+by))))
	b6 = h7
	goto j
bN:
	eG = int32(uint32(eF) >> 11)
	eE = eG + O*5 + 1
	eF = eG
	goto bH
bQ:
	*(*int32)(unsafe.Add(a, uint32(bw+O<<2))) = b7
	goto g
bP:
	*(*uint16)(unsafe.Add(a, uint32(bw+O<<1))) = uint16(b7)
	goto g
bO:
	*(*uint8)(unsafe.Add(a, uint32(O+bw))) = uint8(b7)
	goto g
V:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(I))) = eZ
	c7 = c + 3
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	e0 = ig + 1
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(e0)
	e1 = eY
	e2 = e0
	e3 = c7
	e4 = eZ
	goto W
Y:
	b9 = e5
	goto Z
aa:
	if b9 != 0 {
		fC = aG
		fD = bz
		fE = b9
		fF = b8
		fG = c8
		fH = T
		fI = U
		fJ = aq
		fK = V
		fL = W
		goto ay
	}
	ij = *(*int32)(unsafe.Add(a, uint32(n)))
	ca = base.B2i32(uint32(aG) < uint32(o))
	J = ij
	goto ab
ac:
	if ca != 0 {
		e6 = 3
		e7 = c + e6
		il = int32(*(*uint8)(unsafe.Add(a, uint32(e7))))
		e8 = *(*int32)(unsafe.Add(a, uint32(l)))
		e9 = e8 + aG<<(uint(e6)%32)
		p = e8
		fa = J
		av = e7
		Z = il
		goto ad
	}
	dh = aG
	cf = bz
	cg = ca
	ch = b8
	bD = J
	ci = T
	cj = U
	ck = V
	cl = W
	goto m
af:
	in = *(*int32)(unsafe.Add(a, uint32(aa)))
	da = 0
	aw = base.B2i32(B != in)
	goto ag
ah:
	if aw != 0 {
		dd = da
		bA = c9
		fm = aw
		fn = ab
		goto an
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	db = base.B2i32(fd != S)
	if db != 0 {
		ip = *(*int32)(unsafe.Add(a, uint32(bn)))
		iq = *(*int32)(unsafe.Add(a, uint32(ip)))
		cb = fd
		cc = iq
		goto ai
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	ff = base.B2i32(p != fe)
	if p != fe {
		ft = ff
		fu = C
		fv = db
		fw = aw
		fx = ab
		goto as
	}
	aI = ff
	P = C
	ac = db
	ad = aw
	ae = ab
	goto c
aj:
	m.StepsLeft = b - 1
	is = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, S, cb)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		a3 = c
		a4 = C
		a5 = aa
		a6 = p
		a7 = cb
		a8 = cc
		a9 = o
		ba = aw
		bb = av
		bc = l
		bd = J
		be = n
		bf = B
		bg = Z
		bh = I
		bi = ab
		bj = i
		bk = X
		bl = Y
		bm = 3
		goto b
	}
	aH = is
	goto ak
al:
	dc = -2
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	iv = base.B2i32(Z != fg)
	if Z != fg {
		aI = C
		P = dc
		ac = iv
		ad = aH
		ae = ab
		goto c
	}
	fh = *(*int32)(unsafe.Add(a, uint32(I)))
	iw = base.B2i32(o != fh)
	if o != fh {
		aI = C
		P = dc
		ac = iw
		ad = aH
		ae = ab
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(n)))
	fi = base.B2i32(J != cd)
	if J != cd {
		aI = C
		P = dc
		ac = cd
		ad = aH
		ae = fi
		goto c
	}
	fj = base.B2i32(aH == 0)
	fk = cd
	fl = fi
	goto am
ao:
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	de = base.B2i32(bB != p)
	if bB != p {
		goto r
	}
	if dd != 0 {
		goto r
	}
	fo = aa + 8
	ce = C + 1
	fp = base.B2i32(o != ce)
	if o != ce {
		C = ce
		aa = fo
		fb = fp
		c9 = bA
		fc = bB
		ab = de
		goto ae
	}
	dh = ce
	cf = fo
	cg = p
	ch = fp
	bD = bA
	ci = bB
	cj = av
	ck = Z
	cl = de
	goto m
r:
	bC = bB
	df = de
	goto ap
aq:
	fq = base.B2i32(p == bC)
	if p == bC {
		aI = fq
		P = C
		ac = bA
		ad = bC
		ae = df
		goto c
	}
	fr = fq
	fs = C
	goto ar
at:
	fy = fu
	goto au
av:
	dg = P + 2
	switch dg {
	case 0:
		cO = dg
		cP = aa
		cQ = p
		cR = P
		K = ac
		cS = o
		T = ad
		U = av
		aq = J
		V = Z
		W = ae
		goto l
	case 1:
	default:
		dA = dg
		dB = aa
		dC = p
		dD = P
		dE = ac
		dF = ad
		dG = av
		dH = J
		dI = Z
		dJ = ae
		dK = i
		dL = X
		dM = Y
		goto p
	}
	fz = c + 12
	iB = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = fz
	fB = iB
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bD + 1
	k = -1
	aB = cf
	aC = cg
	aD = ch
	s = bD
	t = ci
	u = cj
	v = J
	w = ck
	x = cl
	y = i
	z = X
	A = Y
	goto a
az:
	di = -1
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	fN = c + 1
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	fP = B & int32(int64(di<<(uint(fO)%32))^int64(di))
	fQ = di
	fR = fM
	fS = fO
	fT = B
	D = fM
	E = fN
	goto aA
aC:
	bE = int32(int64(j) + int64(int32(8)<<(uint(cm)%32)))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	switch fX {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		goto bT
	default:
	}
	iI = *(*int32)(unsafe.Add(a, uint32(F<<2+bE)))
	cn = iI
k:
	H = cn
	q = bE
	r = fX
	goto aD
bT:
	iH = *(*int32)(unsafe.Add(a, uint32(F<<2+bE)))
	cn = iH
	goto k
bS:
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1+bE))))
	cn = iG
	goto k
bR:
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(F+bE))))
	cn = iF
	goto k
aE:
	switch H {
	case 0:
		goto bU
	case 1:
		f9 = cm
		ga = q
		gb = af
		gc = r
		gd = G
		goto aO
	default:
	}
	fY = D + H<<3
	iN = *(*int32)(unsafe.Add(a, uint32(fY-16)))
	dj = 1
	co = fY
	aL = base.B2i32(B != iN)
	goto aF
bU:
	ax = c + 12
	iK = *(*int32)(unsafe.Add(a, uint32(ax)))
	aK = iK + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = aK
	if d == -1 {
		k = F
		aB = ax
		aC = d
		aD = H
		s = q
		t = j
		u = af
		v = aK
		w = r
		x = D
		y = i
		z = E
		A = G
		goto a
	}
	switch r {
	case 0:
		goto bV
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bX:
	*(*int32)(unsafe.Add(a, uint32(q+d<<2))) = 0
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bW:
	iM = 0
	*(*uint16)(unsafe.Add(a, uint32(q+d<<1))) = uint16(iM)
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
bV:
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(d+q))) = uint8(iL)
	k = d
	aB = ax
	aC = d
	aD = H
	s = q
	t = j
	u = af
	v = aK
	w = r
	x = D
	y = i
	z = E
	A = G
	goto a
aG:
	if aL != 0 {
		bG = dj
		f7 = co
		ct = aL
		bH = r
		bI = G
		goto aM
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co-12)))
	dk = base.B2i32(cp != S)
	if dk != 0 {
		iP = *(*int32)(unsafe.Add(a, uint32(n)))
		iQ = *(*int32)(unsafe.Add(a, uint32(bn)))
		iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
		f1 = c + 3
		iS = int32(*(*uint8)(unsafe.Add(a, uint32(f1))))
		cq = cp
		cr = f1
		cs = iS
		ay = iP
		az = iR
		goto aH
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l)))
	f0 = base.B2i32(j == fZ)
	if j == fZ {
		ds = cp
		dt = f0
		du = dk
		dv = j
		dw = aL
		dx = r
		dy = G
		goto o
	}
	ag = cp
	ah = f0
	Q = -2
	ai = dk
	aj = j
	ak = aL
	al = r
	R = i
	am = G
	goto d
aI:
	m.StepsLeft = b - 1
	iU = m.T0[az].(func(*base.Module, int32, int32) int32)(m, S, cq)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a3 = c
		a4 = F
		a5 = cq
		a6 = d
		a7 = H
		a8 = cr
		a9 = o
		ba = j
		bb = cs
		bc = l
		bd = aJ
		be = n
		bf = B
		bg = ay
		bh = I
		bi = D
		bj = i
		bk = E
		bl = az
		bm = 4
		goto b
	}
	aM = iU
	goto aJ
aK:
	bF = cs & 255
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(cr))))
	f2 = base.B2i32(bF == iX)
	if f2 == 0 {
		goto bY
	}
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	f3 = base.B2i32(o == iY)
	if f3 == 0 {
		goto bZ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(n)))
	dl = base.B2i32(ay == iZ)
	if dl == 0 {
		goto b0
	}
	f4 = base.B2i32(aM != 0)
	f5 = dl
	f6 = bF
	goto aL
bY:
	ag = aM
	ah = d
	Q = -2
	ai = f2
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
bZ:
	ag = aM
	ah = d
	Q = -2
	ai = f3
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
b0:
	ag = aM
	ah = d
	Q = -2
	ai = dl
	aj = j
	ak = bF
	al = ay
	R = i
	am = az
	goto d
aN:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	f8 = base.B2i32(j != aN)
	if j != aN {
		bJ = bG
		dr = d
		bK = aN
		aA = f8
		bL = ct
		bM = bH
		bN = bI
		goto n
	}
	i1 = base.B2i32(bG == 0)
	if bG == 0 {
		bJ = i1
		dr = d
		bK = aN
		aA = f8
		bL = ct
		bM = bH
		bN = bI
		goto n
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dm = i3
	dn = d
	gh = aN
	do = aN
	cu = i2
	dp = bH
	dq = bI
	goto aR
aP:
	i5 = base.B2i32(d == -1)
	if d == -1 {
		goto b1
	}
	ge = d
b2:
	gf = ge
	gg = i5
	goto aQ
b1:
	ge = F
	goto b2
aS:
	gi = -1
	gj = int32(int64(gi<<(uint(cu)%32)) ^ int64(gi))
	gk = int32(uint32(aJ) >> 11)
	F = gj & (gk + F*5 + 1)
	cm = dm
	d = dn
	fU = H
	fV = gj
	j = do
	af = cu
	aJ = gk
	fW = dp
	G = dq
	goto aB
aT:
	gl = base.B2i32(aA == 0)
	if aA == 0 {
		ds = bJ
		dt = gl
		du = bK
		dv = aA
		dw = bL
		dx = bM
		dy = bN
		goto o
	}
	ag = bJ
	ah = gl
	Q = -2
	ai = bK
	aj = aA
	ak = bL
	al = bM
	R = i
	am = bN
	goto d
aU:
	gm = i
	goto aV
aW:
	cv = Q + 2
	switch cv {
	case 0:
		cO = cv
		cP = ag
		cQ = ah
		cR = Q
		K = ai
		cS = o
		T = aj
		U = ak
		aq = aJ
		V = al
		W = D
		i = R
		X = E
		Y = am
		goto l
	case 1:
	default:
		dA = cv
		dB = ag
		dC = ah
		dD = Q
		dE = ai
		dF = aj
		dG = ak
		dH = aJ
		dI = al
		dJ = D
		dK = R
		dL = E
		dM = am
		goto p
	}
	gn = cv
	goto aX
aY:
	gp = gn
	goto aZ
a0:
	gq = c + 16
	cw = *(*int32)(unsafe.Add(a, uint32(gq)))
	aO = cw + 1
	*(*int32)(unsafe.Add(a, uint32(gq))) = aO
	dz = *(*int32)(unsafe.Add(a, uint32(c+20)))
	gr = dz + cw<<3
	*(*int32)(unsafe.Add(a, uint32(gr))) = B
	*(*int32)(unsafe.Add(a, uint32(gr+4))) = S
	bO = 0
	if k == -1 {
		aP = c
		aQ = k
		aE = bO
		aR = aO
		aS = cw
		aT = s
		aU = dz
		aV = t
		aW = u
		aX = v
		aY = w
		aZ = x
		a0 = y
		a1 = z
		a2 = A
		goto e
	}
	gs = 2
	an = cw + gs
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ao = int32(int64(dz) + int64(int32(8)<<(uint(jc)%32)))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c+gs))))
	switch jd {
	case 0:
		goto b3
	case 1:
		goto b4
	case 2:
		goto b5
	default:
	}
	gw = ao + k<<2
	*(*int32)(unsafe.Add(a, uint32(gw))) = an
	aP = gw
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b5:
	gv = ao + k<<2
	*(*int32)(unsafe.Add(a, uint32(gv))) = an
	aP = gv
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b4:
	gu = ao + k<<1
	*(*uint16)(unsafe.Add(a, uint32(gu))) = uint16(an)
	aP = gu
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
b3:
	gt = k + ao
	*(*uint8)(unsafe.Add(a, uint32(gt))) = uint8(an)
	aP = gt
	aQ = k
	aE = bO
	aR = aO
	aS = an
	aT = s
	aU = ao
	aV = t
	aW = u
	aX = v
	aY = w
	aZ = x
	a0 = y
	a1 = z
	a2 = A
	goto e
a1:
	gx = dB
	goto a2
a3:
	m.G0 = h + 32
	m.StepsLeft = b
	return aE
a5:
	jh = *(*int32)(unsafe.Add(a, _consts[44]))
	dN = jh
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3987(m, dN, 16862474, 0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		a3 = dN
		a4 = gz
		a5 = gA
		a6 = gB
		a7 = gC
		a8 = gD
		a9 = gE
		ba = gF
		bb = gG
		bc = l
		bd = gH
		be = n
		bf = B
		bg = gI
		bh = I
		bi = gJ
		bj = gK
		bk = gL
		bl = gM
		bm = 5
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, fp, fq, fr, fs, ft, y, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, s, c, d, cG, cH, bS, aM, aN, X, cI, J, fF, fG, fH int32
	var fI, fJ, fK, fL, e, fM, fN, cJ, fO, S, aO, ao, fP, fQ, cK, cL int32
	var bT, aP, fR, cM, bU, fS, cN, fT, fU, aQ, fV, cO, cP, fW, fX, aR int32
	var ap, fY, cQ, cR, aS, aq, aT, aU, fZ, cS, f0, f1, cT, f2, cU, aV int32
	var f3, cV, cW, f4, f5, bV, f6, cX, cY, cZ, c0, f7, f8, c1, c2, bW int32
	var ar, G, aW, f9, ga, as, gb, at, gc, gd, ge, bX, gf, Y, aX, gg int32
	var c3, c4, c5, c6, gh, aY, u, au, gi, c7, gj, gk, c8, av, aZ, gl int32
	var gm, gn, bY, gp, c9, bZ, b0, gq, a0, gr, a1, da, db, dc, gs, dd int32
	var gt, de, b1, gu, a2, f, aw, z, w, H, gv, gw, df, gx, dg, dh int32
	var a3, a4, gy, di, gz, gA, gB, dj, gC, gD, dk, ax, b2, gE, dl, dm int32
	var ay, a5, gF, dn, gG, gH, gI, do, az, gJ, dp, dq, a6, Z, aa, gK int32
	var dr, a7, gL, b3, gM, gN, gO, gP, gQ, ab, gR, gS, gT, gU, gV, gW int32
	var b4, a8, a9, ba, ds, dt, gX, gY, gZ, g0, g1, g2, g3, b5, g4, g5 int32
	var b6, du, g6, g7, g8, bb, bc, b7, g9, dv, dw, ha, hb, L, hc, hd int32
	var dx, bd, be, b8, he, dy, dz, dA, hf, dB, dC, dD, dE, hg, dF, hh int32
	var hi, dG, dH, dI, dJ, hj, hk, hl, hm, hn, ho, ac, hp, hq, hr, dK int32
	var hs, v, ht, dL, b9, hu, hv, hw, ad, hx, hy, dM, dN, aA, bf, hz int32
	var dO, hA, hB, hC, dP, bg, hD, dQ, hE, hF, hG, hH, hI, dR, hJ, hK int32
	var N, bh, hL, hM, hN, hO, hP, hQ, hR, aB, hS, ca, hT, hU, dS, dT int32
	var dU, cb, hV, dV, hW, hX, hY, dW, hZ, h0, h1, h2, h3, h4, h5, bi int32
	var h6, h7, h8, h9, ia, ib, dX, ic, id, ie, ig, ih, ii, dY, ij, cc int32
	var ik, dZ, il, d0, d1, d2, d3, d4, im, in, d5, T, d6, bj, d7, O int32
	var bk, d8, ae, io, ip, cd, bl, U, iq, d9, ea, bm, bn, ir, eb, is int32
	var it, iu, ec, bo, iv, ed, ee, iw, ix, ce, iy, ef, cf, eg, iz, cg int32
	var ch, iA, eh, bp, ci, iB, ei, iC, cj, bq, br, aC, iD, ej, ek, bs int32
	var bt, iE, el, iF, iG, iH, em, bu, iI, en, eo, iJ, iK, ck, iL, ep int32
	var cl, eq, iM, er, cm, es, et, cn, bv, bw, iN, co, iO, iP, iQ, iR int32
	var iS, af, iT, iU, iV, iW, iX, iY, cp, bx, by, bz, eu, ev, iZ, i0 int32
	var i1, i2, i3, i4, i5, cq, i6, i7, cr, ew, i8, i9, ja, bA, bB, cs int32
	var jb, ex, ey, jc, jd, P, je, jf, ez, bC, bD, ct, jg, eA, eB, eC int32
	var jh, eD, eE, eF, eG, ji, eH, jj, jk, eI, eJ, eK, eL, jl, jm, jn int32
	var jo, jp, jq, ag, jr, js, jt, eM, ju, t, jv, aD, cu, cv, eN, bE int32
	var eO, jw, cw, eP, eQ, jx, eR, eS, aE, eT, jy, jz, eU, bF, bG, aF int32
	var jA, eV, cx, cy, jB, eW, eX, bH, Q, V, ah, ai, aj, ak, jC, eY int32
	var jD, jE, jF, eZ, bI, jG, e0, e1, jH, jI, cz, al, jJ, W, e2, cA int32
	var e3, aG, am, aH, aI, jK, e4, bJ, an, jL, e5, jM, e6, jN, bK, aJ int32
	var jO, jP, jQ, cB, jR, cC, bL, jS, jT, jU, e7, K, g, x, A, B int32
	var C, D, E, jV, bM, jW, jX, e8, e9, aK, bN, jY, fa, jZ, j0, j1 int32
	var fb, bO, j2, fc, j3, j4, j5, j6, j7, fd, j8, j9, R, bP, ka, kb int32
	var kc, kd, ke, kf, kg, aL, kh, cD, ki, kj, fe, ff, fg, cE, kk, fh int32
	var kl, km, kn, fi, ko, kp, kq, kr, ks, kt, ku, bQ, kv, kw, kx, ky int32
	var kz, kA, fj, kB, kC, kD, kE, kF, kG, kH, fk, fl, fm, fn, kI, cF int32
	var kJ, kK, kL, kM, kN, fo, bR, kO, h, i, j, k, l, n, o, p int32
	var q, r, kP, kQ, kR, kS, kT, kU, F, kV, kW, kX int32
	_, _ = hY, kn
	I = 0
	fp = m.G1
	if fp == 2 {
		goto y
	}
	s = l0
	c = l1
	d = l2
	cG = I
	cH = I
	bS = I
	aM = I
	aN = I
	X = I
	cI = I
	J = I
z:
	fF = m.G1
	if fF == 2 {
		goto A
	}
	e = I
B:
	fM = m.G1
	if fM == 0 {
		goto C
	}
	S = cG
	aO = cH
	ao = cI
D:
	fP = m.G1
	if fP == 0 {
		goto E
	}
	bT = aO
	aP = bS
F:
	fR = m.G1
	if aP != 0 {
		goto G
	}
	cM = 1
H:
	bU = 0
	fS = m.G1
	if base.B2i32(fS == bU)|base.B2i32(e == bU) != 0 {
		goto I
	}
	cN = bU
J:
	if cN != 0 {
		goto K
	}
	aQ = bT
L:
	fV = m.G1
	if fV == 0 {
		goto M
	}
	aS = aQ
	aq = aP
	aT = aM
	aU = aN
N:
	fZ = m.G1
	if aq != 0 {
		goto O
	}
	cS = 1
P:
	if cS != 0 {
		goto Q
	}
	aV = aS
R:
	f3 = m.G1
	if f3 == 0 {
		goto S
	}
	cX = aV
	cY = aq
	cZ = aT
	c0 = aU
T:
	f7 = m.G1
	if f7 != 0 {
		goto U
	}
	f8 = *(*int32)(unsafe.Add(a, _consts[33]))
	c1 = f8
	c2 = 1
V:
	bW = cY
	ar = cZ
	G = c1
	aW = c2
l:
	f9 = m.G1
	if f9 == 0 {
		goto W
	}
	as = bW
X:
	gb = m.G1
	if gb == 0 {
		goto Y
	}
	at = aW
Z:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(e == 2) != 0 {
		goto aa
	}
	bX = S
ab:
	gf = m.G1
	if gf == 0 {
		K = s
		g = bX
		x = at
		A = as
		B = ar
		C = G
		D = X
		E = J
		goto b
	}
	Y = bX
	aX = at
ac:
	gg = m.G1
	if gg == 0 {
		goto ad
	}
	aY = as
	u = ar
	au = X
ae:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	av = aX
	aZ = aY
ag:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 3) != 0 {
		goto ah
	}
	bY = Y
ai:
	gp = m.G1
	if gp == 0 {
		K = s
		g = bY
		x = av
		A = aZ
		B = u
		C = G
		D = au
		E = J
		goto b
	}
	c9 = bY
	bZ = av
	b0 = aZ
aj:
	gq = m.G1
	if gq != 0 {
		goto ak
	}
	a0 = base.B2i32(u&4096 == 0)
al:
	gr = m.G1
	if gr == 0 {
		goto am
	}
	a2 = a0
	f = bZ
	aw = b0
	z = G
	w = au
	H = J
an:
	gv = m.G1
	if gv == 0 {
		goto ao
	}
	a3 = a2
	a4 = aw
ap:
	gy = m.G1
	if a4 != 0 {
		goto aq
	}
	di = 1
ar:
	if di != 0 {
		goto as
	}
	ax = a3
	b2 = u
at:
	gE = m.G1
	if gE == 0 {
		goto au
	}
	ay = a4
	a5 = b2
av:
	gF = m.G1
	if ay != 0 {
		goto aw
	}
	dn = 1
ax:
	if dn != 0 {
		goto ay
	}
	az = a5
az:
	gJ = m.G1
	if gJ == 0 {
		goto aA
	}
	dq = ax
aB:
	a6 = dq
	Z = ay
	aa = az
f:
	gK = m.G1
	if gK == 0 {
		goto aC
	}
	a7 = a6
aD:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 6) != 0 {
		goto aE
	}
	v = s
aF:
	ht = m.G1
	if ht == 0 {
		goto aG
	}
	b9 = a7
aH:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(e == 7) != 0 {
		goto aI
	}
	ad = b9
aJ:
	hx = m.G1
	if hx == 0 {
		goto aK
	}
	aA = Z
	bf = aa
aL:
	hz = m.G1
	if aA != 0 {
		goto aM
	}
	dO = 1
aN:
	if dO != 0 {
		goto aO
	}
	bg = bf
aP:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 9) != 0 {
		goto aQ
	}
aR:
	ih = m.G1
	if ih == 0 {
		goto aS
	}
	d1 = v
	d2 = ad
	d3 = aA
	d4 = bg
aT:
	im = m.G1
	if im == 0 {
		goto aU
	}
	T = d1
	d6 = d2
	bj = f
	d7 = d3
	O = d4
	bk = z
	d8 = w
	ae = H
aV:
	io = m.G1
	if io == 0 {
		goto aW
	}
	cd = d6
	bl = d7
	U = d8
aX:
	iq = m.G1
	if iq == 0 {
		goto aY
	}
	bm = cd
	bn = bl
aZ:
	ir = m.G1
	if bn != 0 {
		goto a0
	}
	eb = 1
a1:
	if eb != 0 {
		goto a2
	}
	bo = bm
a3:
	iv = m.G1
	if iv == 0 {
		goto a4
	}
	ef = bo
a5:
	cf = ef
	eg = bn
a6:
	iz = m.G1
	if iz == 0 {
		goto a7
	}
	bp = cf
	ci = eg
a8:
	iB = m.G1
	if iB == 0 {
		goto a9
	}
	cj = bp
	bq = bj
	br = ci
	aC = bk
ba:
	iD = m.G1
	if iD == 0 {
		goto bb
	}
	bs = cj
	bt = br
bc:
	iE = m.G1
	if bt != 0 {
		goto bd
	}
	el = 1
be:
	if el != 0 {
		goto bf
	}
	bu = bs
bg:
	iI = m.G1
	if iI == 0 {
		goto bh
	}
	ep = bu
bi:
	cl = ep
	eq = bt
bj:
	iM = m.G1
	if iM == 0 {
		goto bk
	}
	cn = cl
	bv = bq
	bw = eq
bl:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 12) != 0 {
		goto bm
	}
	t = cn
bn:
	jv = m.G1
	if jv == 0 {
		goto bo
	}
	bH = T
	Q = bv
	V = bw
	ah = O
	ai = aC
	aj = U
	ak = ae
bp:
	jC = m.G1
	if V != 0 {
		goto bq
	}
	eY = 1
br:
	if eY != 0 {
		goto bs
	}
	bI = bH
bt:
	jG = m.G1
	if jG == 0 {
		goto bu
	}
	W = bI
	e2 = t
	cA = Q
	e3 = V
	aG = ah
	am = ai
	aH = aj
	aI = ak
bv:
	jK = m.G1
	if jK == 0 {
		goto bw
	}
	bJ = e2
	an = e3
bx:
	jL = m.G1
	if jL == 0 {
		goto by
	}
	bK = bJ
	aJ = cA
bz:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(e == 14) != 0 {
		goto bA
	}
	cB = bK
bB:
	jR = m.G1
	if jR == 0 {
		K = W
		g = cB
		x = aJ
		A = an
		B = aG
		C = am
		D = aH
		E = aI
		goto b
	}
	cC = cB
	bL = aJ
bC:
	jS = m.G1
	if base.B2i32(jS == 0)|base.B2i32(e == 15) != 0 {
		goto bD
	}
	e7 = cC
bE:
	K = W
	g = e7
	x = bL
	A = an
	B = aG
	C = am
	D = aH
	E = aI
b:
	jV = m.G1
	if jV != 0 {
		goto bF
	}
	bM = base.B2i32(d == 0)
bG:
	jW = m.G1
	if jW == 0 {
		goto bH
	}
	aK = bM
	bN = d
bI:
	jY = m.G1
	if aK != 0 {
		goto bJ
	}
	fa = 1
bK:
	if fa != 0 {
		goto bL
	}
	bO = bN
bM:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(e == 17) != 0 {
		goto bN
	}
bO:
	kF = m.G1
	if kF == 0 {
		goto bP
	}
	fl = aK
bQ:
	fm = fl
	fn = bO
bR:
	kI = m.G1
	if kI != 0 {
		goto bS
	}
	cF = base.B2i32(g == 0)
bT:
	kJ = m.G1
	if kJ == 0 {
		goto bU
	}
bV:
	kL = m.G1
	if base.B2i32(kL == 0)|base.B2i32(e == 18) != 0 {
		goto bW
	}
c:
	kN = m.G1
	if kN != 0 {
		goto bX
	}
	fo = g
bY:
	bR = fo
g:
	kO = m.G1
	if kO == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 44
	ft = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(y)))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(y)+28))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+32))
	fC = *(*int32)(unsafe.Add(a, uint32(y)+36))
	fD = *(*int32)(unsafe.Add(a, uint32(y)+40))
	fE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = fu
	c = fE
	d = fv
	cG = fw
	cH = fx
	bS = fy
	aM = fz
	aN = fA
	X = fB
	cI = fC
	J = fD
	goto z
a:
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = r
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT + 4
	kU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(F)+40)) = q
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 44
	m.StepsLeft = b
	return 0
A:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	e = fL
	goto B
C:
	fN = m.G0
	cJ = fN - 16
	m.G0 = cJ
	fO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	S = fO
	aO = base.B2i32(d == 0)
	ao = cJ
	goto D
E:
	if aO != 0 {
		cX = aO
		cY = bS
		cZ = aM
		c0 = aN
		goto T
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = 127
	cL = int32(uint32(fQ)>>22) & cK
	bT = cL
	aP = base.B2i32(cL != cK)
	goto F
G:
	cM = fR
	goto H
I:
	cN = cM
	goto J
K:
	m.StepsLeft = b - 1
	fT = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		h = s
		i = d
		j = S
		k = bT
		l = aP
		n = aM
		o = aN
		p = X
		q = J
		r = 0
		goto a
	}
	aQ = fT
	goto L
M:
	cO = 0
	if aQ < cO {
		aR = cO
		goto m
	}
	cP = aQ & 16777215
	fW = *(*int32)(unsafe.Add(a, _consts[24]))
	if fW <= cP {
		aR = 0
		goto m
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cP<<4)+uint32(_consts[25])))
	aR = fX
m:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	fY = base.B2i32(uint32(ap&532676608) < 12582912)
	if uint32(ap&532676608) < 12582912 {
		bW = fY
		ar = ap
		G = aR
		aW = 1
		goto l
	}
	cQ = 127
	cR = int32(uint32(ap)>>22) & cQ
	aS = cR
	aq = base.B2i32(cR != cQ)
	aT = ap
	aU = aR
	goto N
O:
	cS = fZ
	goto P
Q:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 1) != 0 {
		goto b0
	}
	cU = aS
b1:
	aV = cU
	goto R
b0:
	m.StepsLeft = b - 1
	f1 = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	cT = 1
	f2 = m.G1
	if f2 == cT {
		h = s
		i = d
		j = S
		k = aS
		l = aq
		n = aT
		o = aU
		p = X
		q = J
		r = cT
		goto a
	}
	cU = f1
	goto b1
S:
	cV = 0
	if aV < cV {
		bV = cV
		goto n
	}
	cW = aV & 16777215
	f4 = *(*int32)(unsafe.Add(a, _consts[24]))
	if f4 <= cW {
		bV = 0
		goto n
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(cW<<4)+uint32(_consts[25])))
	bV = f5
n:
	f6 = *(*int32)(unsafe.Add(a, uint32(bV+12)))
	bW = aq
	ar = aT
	G = aU
	aW = f6
	goto l
U:
	c1 = c0
	c2 = cX
	goto V
W:
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	as = ga & 32
	goto X
Y:
	if as != 0 {
		Y = S
		aX = aW
		goto ac
	}
	at = c + 16
	goto Z
aa:
	m.StepsLeft = b - 1
	gd = Fn7521(m, s, at, S, G)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		h = s
		i = d
		j = S
		k = at
		l = as
		n = ar
		o = G
		p = X
		q = J
		r = 2
		goto a
	}
	bX = gd
	goto ab
ad:
	c3 = Y + aX + 16
	c4 = 24
	if uint32(c4) < uint32(c3) {
		goto b2
	}
	c5 = c4
b3:
	c6 = base.B2i32(uint32(c5) < 513)
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = base.B2i32(c6 == 0)
	u = gh
	au = c6
	goto ae
b2:
	c5 = c3
	goto b3
af:
	if aY != 0 {
		c9 = Y
		bZ = aX
		b0 = aY
		goto aj
	}
	c7 = c + 16
	gj = base.B2i32(u&8192 == 0)
	if u&8192 == 0 {
		goto b4
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = gk
b5:
	av = c8
	aZ = gj
	goto ag
b4:
	c8 = c7
	goto b5
ah:
	m.StepsLeft = b - 1
	gm = Fn7521(m, s, av, Y, G)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		h = s
		i = d
		j = Y
		k = av
		l = aZ
		n = u
		o = G
		p = au
		q = J
		r = 3
		goto a
	}
	bY = gm
	goto ai
ak:
	a0 = c9
	goto al
am:
	if a0 != 0 {
		T = s
		d6 = a0
		bj = bZ
		d7 = b0
		O = u
		bk = G
		d8 = au
		ae = J
		goto aV
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	da = 16
	db = a1 + da
	dc = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	gs = *(*int32)(unsafe.Add(a, uint32(c+da)))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if dd&8192 != 0 {
		goto b6
	}
	de = db
b7:
	b1 = gs - de
	gu = *(*int32)(unsafe.Add(a, uint32(c+12)))
	a2 = base.B2i32(0 < b1)
	f = a1
	aw = dc
	z = b1
	w = dc - (b1 + gu)
	H = dd
	goto an
b6:
	gt = *(*int32)(unsafe.Add(a, uint32(db)))
	de = gt
	goto b7
ao:
	if a2 != 0 {
		a6 = a2
		Z = aw
		aa = u
		goto f
	}
	gw = base.B2i32(0 < w)
	if 0 < w {
		a6 = gw
		Z = aw
		aa = u
		goto f
	}
	df = *(*int32)(unsafe.Add(a, uint32(f+4)))
	gx = base.B2i32(df != s)
	if df != s {
		a6 = gx
		Z = aw
		aa = u
		goto f
	}
	dg = 127
	dh = int32(uint32(H)>>22) & dg
	a3 = dh
	a4 = base.B2i32(dh != dg)
	goto ap
aq:
	di = gy
	goto ar
as:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 4) != 0 {
		goto b8
	}
	dj = a3
b9:
	gC = m.G1
	if gC != 0 {
		goto ca
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	dk = gD
cb:
	ax = dj
	b2 = dk
	goto at
b8:
	m.StepsLeft = b - 1
	gA = Fn3562(m, f)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		h = s
		i = d
		j = a3
		k = f
		l = a4
		n = u
		o = z
		p = w
		q = H
		r = 4
		goto a
	}
	dj = gA
	goto b9
ca:
	dk = u
	goto cb
au:
	dl = 127
	dm = int32(uint32(b2)>>22) & dl
	ay = base.B2i32(dm != dl)
	a5 = dm
	goto av
aw:
	dn = gF
	goto ax
ay:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(e == 5) != 0 {
		goto cc
	}
	do = a5
cd:
	az = do
	goto az
cc:
	m.StepsLeft = b - 1
	gH = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		h = s
		i = d
		j = ax
		k = f
		l = ay
		n = a5
		o = z
		p = w
		q = H
		r = 5
		goto a
	}
	do = gH
	goto cd
aA:
	dp = base.B2i32(ax == az)
	if ax == az {
		d1 = s
		d2 = dp
		d3 = ay
		d4 = az
		goto aT
	}
	dq = dp
	goto aB
aC:
	dr = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = dr
	a7 = dr
	goto aD
aE:
	b3 = 0
	gM = m.G1
	if gM == 2 {
		goto ce
	}
	b4 = a7
	a8 = s
	a9 = 8197
	ba = 24
	ds = b3
	dt = b3
cf:
	gX = m.G1
	if gX == 2 {
		goto cg
	}
	b5 = b3
ch:
	g4 = m.G1
	if g4 == 0 {
		goto ci
	}
	bb = b4
	bc = ds
	b7 = dt
cj:
	g9 = m.G1
	dv = 0
	if base.B2i32(g9 == dv)|base.B2i32(b5 == dv) != 0 {
		goto ck
	}
	L = bb
cl:
	hc = m.G1
	hd = m.G1
	if hd != 0 {
		goto cm
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if L&3 != 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if bd&31 != 26 {
		goto h
	}
	if bd&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bd & -131078
	dz = bd
	dA = dx
cn:
	hf = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	dB = dz
	dC = dA
	dD = base.B2i32(hf&64 == 0)
co:
	if dD != 0 {
		goto cp
	}
	dE = 1
cq:
	if dE != 0 {
		goto cr
	}
cs:
	hi = m.G1
	if hi == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hs = m.G1
	if hs == 1 {
		h = s
		i = d
		j = a7
		k = f
		l = Z
		n = aa
		o = z
		p = w
		q = H
		r = 6
		goto a
	}
	v = dK
	goto aF
ce:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 24
	gQ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(ab)))
	gS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	gW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	b4 = gR
	a8 = gW
	a9 = gS
	ba = gT
	ds = gU
	dt = gV
	goto cf
p:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dJ
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = dG
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = b7
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 24
	dK = 0
	goto o
cg:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	b5 = g3
	goto ch
ci:
	g5 = m.G0
	b6 = g5 - 16
	m.G0 = b6
	du = 12
	g6 = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+du)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7+328)))
	bb = g8
	bc = b6
	b7 = b6 + du
	goto cj
ck:
	dw = 1
	m.StepsLeft = b - 1
	ha = Fn4454(m, bb, a8, a9, dw, ba, b7)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == dw {
		dG = bb
		dH = a9
		dI = ba
		dJ = 0
		goto p
	}
	L = ha
	goto cl
cm:
	dB = a9
	dC = ba
	dD = a8
	goto co
h:
	be = int32(uint32(dx-12) >> 2)
	b8 = 127
	he = base.B2i32(uint32(be) < uint32(b8))
	if uint32(be) < uint32(b8) {
		goto cu
	}
	dy = b8
cv:
	*(*int32)(unsafe.Add(a, uint32(L+8))) = dy<<19 | 1610612736
	dz = he
	dA = be
	goto cn
cu:
	dy = be
	goto cv
cp:
	dE = hc
	goto cq
cr:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(b5 == 1) != 0 {
		goto cw
	}
cx:
	goto cs
cw:
	m.StepsLeft = b - 1
	Fn4455(m, L)
	a = m.M
	b = m.StepsLeft
	dF = 1
	hh = m.G1
	if hh == dF {
		dG = L
		dH = dB
		dI = dC
		dJ = dF
		goto p
	}
	goto cx
ct:
	m.G0 = bc + 16
	dK = L
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = 0
	dL = v + 12
	*(*int64)(unsafe.Add(a, uint32(dL))) = 0
	b9 = dL
	goto aH
aI:
	m.StepsLeft = b - 1
	hv = Fn7524(m, v, f)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		h = v
		i = d
		j = b9
		k = f
		l = Z
		n = aa
		o = z
		p = w
		q = H
		r = 7
		goto a
	}
	ad = hv
	goto aJ
aK:
	hy = *(*int32)(unsafe.Add(a, uint32(f)))
	dM = 127
	dN = int32(uint32(hy)>>22) & dM
	aA = base.B2i32(dN != dM)
	bf = dN
	goto aL
aM:
	dO = hz
	goto aN
aO:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(e == 8) != 0 {
		goto cy
	}
	dP = bf
cz:
	bg = dP
	goto aP
cy:
	m.StepsLeft = b - 1
	hB = Fn3562(m, f)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		h = v
		i = d
		j = ad
		k = f
		l = aA
		n = bf
		o = z
		p = w
		q = H
		r = 8
		goto a
	}
	dP = hB
	goto cz
aQ:
	dQ = 0
	hE = m.G1
	if hE == 2 {
		goto cA
	}
	N = ad
	bh = bg
cB:
	hL = m.G1
	if hL == 2 {
		goto cC
	}
	aB = dQ
cD:
	hS = m.G1
	if hS != 0 {
		goto cE
	}
	ca = base.B2i32(N == 0)
cF:
	hT = m.G1
	hU = m.G1
	if hU != 0 {
		goto cG
	}
	if ca != 0 {
		goto i
	}
	if N&3 != 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	if dS&2048 != 0 {
		goto i
	}
	dT = base.B2i32(dS&16415 != 16389)
cH:
	if dT != 0 {
		goto cI
	}
	dU = 1
cJ:
	cb = 0
	hV = m.G1
	if base.B2i32(hV == cb)|base.B2i32(aB == cb) != 0 {
		goto cK
	}
	dV = cb
cL:
	if dV != 0 {
		goto cM
	}
cN:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(aB == 1) != 0 {
		goto cO
	}
cP:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(aB == 2) != 0 {
		goto cQ
	}
cR:
	h2 = m.G1
	if h2 == 0 {
		goto q
	}
i:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(aB == 3) != 0 {
		goto cS
	}
cT:
	h5 = m.G1
	if h5 == 0 {
		goto cU
	}
q:
	ig = m.G1
	if ig == 1 {
		h = v
		i = d
		j = ad
		k = f
		l = aA
		n = bg
		o = z
		p = w
		q = H
		r = 9
		goto a
	}
	goto aR
cA:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 8
	hI = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	hK = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	N = hJ
	bh = hK
	goto cB
d:
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bi
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 4
	ib = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = N
	*(*int32)(unsafe.Add(a, uint32(dX)+4)) = bh
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie + 8
	goto q
cC:
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO - 4
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	aB = hR
	goto cD
cE:
	ca = dQ
	goto cF
cG:
	dT = ca
	goto cH
cI:
	dU = hT
	goto cJ
cK:
	dV = dU
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn7558(m, N)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		bi = 0
		goto d
	}
	goto cN
cO:
	m.StepsLeft = b - 1
	hY = Fn3584(m, bh)
	a = m.M
	b = m.StepsLeft
	dW = 1
	hZ = m.G1
	if hZ == dW {
		bi = dW
		goto d
	}
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn3590(m, N, bh)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		bi = 2
		goto d
	}
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn4097(m, N)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		bi = 3
		goto d
	}
	goto cT
cU:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ii = *(*int32)(unsafe.Add(a, uint32(f)))
	dY = v + 16
	ij = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = z + ij
	cc = v + 12
	ik = *(*int32)(unsafe.Add(a, uint32(cc)))
	dZ = ik - (z + w)
	*(*int32)(unsafe.Add(a, uint32(cc))) = dZ
	il = *(*int32)(unsafe.Add(a, uint32(v)))
	d0 = il&-3145729 | ii&3145728
	*(*int32)(unsafe.Add(a, uint32(v))) = d0
	K = v
	g = ad
	x = d0
	A = dZ
	B = cc
	C = z
	D = w
	E = H
	goto b
aU:
	in = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if in != 0 {
		bR = f
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5&262144 != 0 {
		bR = f
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d5 | 262144
	bR = f
	goto g
aW:
	ip = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cd = 1
	bl = base.B2i32(uint32(O&532676608) < 12582912)
	U = ip
	goto aX
aY:
	if bl != 0 {
		cf = cd
		eg = bl
		goto a6
	}
	d9 = 127
	ea = int32(uint32(O)>>22) & d9
	bm = ea
	bn = base.B2i32(ea != d9)
	goto aZ
a0:
	eb = ir
	goto a1
a2:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(e == 10) != 0 {
		goto cV
	}
	ec = bm
cW:
	bo = ec
	goto a3
cV:
	m.StepsLeft = b - 1
	it = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		h = T
		i = d
		j = bm
		k = bj
		l = bn
		n = O
		o = bk
		p = U
		q = ae
		r = 10
		goto a
	}
	ec = it
	goto cW
a4:
	ed = 0
	if bo < ed {
		ce = ed
		goto r
	}
	ee = bo & 16777215
	iw = *(*int32)(unsafe.Add(a, _consts[24]))
	if iw <= ee {
		ce = 0
		goto r
	}
	ix = *(*int32)(unsafe.Add(a, uint32(ee<<4)+uint32(_consts[25])))
	ce = ix
r:
	iy = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ef = iy
	goto a5
a7:
	cg = cf + U + 16
	ch = 24
	iA = base.B2i32(uint32(ch) < uint32(cg))
	if uint32(ch) < uint32(cg) {
		goto cX
	}
	eh = ch
cY:
	bp = base.B2i32(base.B2i32(uint32(eh) < 513) == 0)
	ci = iA
	goto a8
cX:
	eh = cg
	goto cY
a9:
	if bp != 0 {
		W = T
		e2 = bp
		cA = bj
		e3 = ci
		aG = O
		am = bk
		aH = U
		aI = ae
		goto bv
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)))
	iC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cj = 1
	bq = iC
	br = base.B2i32(uint32(ei&532676608) < 12582912)
	aC = ei
	goto ba
bb:
	if br != 0 {
		cl = cj
		eq = br
		goto bj
	}
	ej = 127
	ek = int32(uint32(aC)>>22) & ej
	bs = ek
	bt = base.B2i32(ek != ej)
	goto bc
bd:
	el = iE
	goto be
bf:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 11) != 0 {
		goto cZ
	}
	em = bs
c0:
	bu = em
	goto bg
cZ:
	m.StepsLeft = b - 1
	iG = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		h = T
		i = d
		j = bs
		k = bq
		l = bt
		n = O
		o = aC
		p = U
		q = ae
		r = 11
		goto a
	}
	em = iG
	goto c0
bh:
	en = 0
	if bu < en {
		ck = en
		goto s
	}
	eo = bu & 16777215
	iJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if iJ <= eo {
		ck = 0
		goto s
	}
	iK = *(*int32)(unsafe.Add(a, uint32(eo<<4)+uint32(_consts[25])))
	ck = iK
s:
	iL = *(*int32)(unsafe.Add(a, uint32(ck+12)))
	ep = iL
	goto bi
bk:
	er = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = er
	cm = cl + bq + 16
	es = 24
	if uint32(es) < uint32(cm) {
		goto c1
	}
	et = es
c2:
	cn = cm
	bv = et
	bw = er
	goto bl
c1:
	et = cm
	goto c2
bm:
	co = 0
	iO = m.G1
	if iO == 2 {
		goto c3
	}
	cp = bw
	bx = T
	by = 5
	bz = bv
	eu = co
	ev = co
c4:
	iZ = m.G1
	if iZ == 2 {
		goto c5
	}
	cq = co
c6:
	i6 = m.G1
	if i6 == 0 {
		goto c7
	}
	bA = cp
	bB = eu
	cs = ev
c8:
	jb = m.G1
	ex = 0
	if base.B2i32(jb == ex)|base.B2i32(cq == ex) != 0 {
		goto c9
	}
	P = bA
da:
	je = m.G1
	jf = m.G1
	if jf != 0 {
		goto db
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	if P&3 != 0 {
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if bC&31 != 26 {
		goto j
	}
	if bC&127002 == 53274 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bC & -131078
	eB = bC
	eC = ez
dc:
	jh = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	eD = eB
	eE = eC
	eF = base.B2i32(jh&64 == 0)
dd:
	if eF != 0 {
		goto de
	}
	eG = 1
df:
	if eG != 0 {
		goto dg
	}
dh:
	jk = m.G1
	if jk == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ju = m.G1
	if ju == 1 {
		h = T
		i = d
		j = cn
		k = bv
		l = bw
		n = O
		o = aC
		p = U
		q = ae
		r = 12
		goto a
	}
	t = eM
	goto bn
c3:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 24
	iS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(af)))
	iU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iW = *(*int32)(unsafe.Add(a, uint32(af)+16))
	iX = *(*int32)(unsafe.Add(a, uint32(af)+20))
	iY = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cp = iT
	bx = iY
	by = iU
	bz = iV
	eu = iW
	ev = iX
	goto c4
u:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = eL
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = eI
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = eK
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bB
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = cs
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 24
	eM = 0
	goto t
c5:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	cq = i5
	goto c6
c7:
	i7 = m.G0
	cr = i7 - 16
	m.G0 = cr
	ew = 12
	i8 = *(*int32)(unsafe.Add(a, uint32(cp+28)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8+ew)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9+328)))
	bA = ja
	bB = cr
	cs = cr + ew
	goto c8
c9:
	ey = 1
	m.StepsLeft = b - 1
	jc = Fn4454(m, bA, bx, by, ey, bz, cs)
	a = m.M
	b = m.StepsLeft
	jd = m.G1
	if jd == ey {
		eI = bA
		eJ = by
		eK = bz
		eL = 0
		goto u
	}
	P = jc
	goto da
db:
	eD = by
	eE = bz
	eF = bx
	goto dd
j:
	bD = int32(uint32(ez-12) >> 2)
	ct = 127
	jg = base.B2i32(uint32(bD) < uint32(ct))
	if uint32(bD) < uint32(ct) {
		goto dj
	}
	eA = ct
dk:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = eA<<19 | 1610612736
	eB = jg
	eC = bD
	goto dc
dj:
	eA = bD
	goto dk
de:
	eG = je
	goto df
dg:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(cq == 1) != 0 {
		goto dl
	}
dm:
	goto dh
dl:
	m.StepsLeft = b - 1
	Fn4455(m, P)
	a = m.M
	b = m.StepsLeft
	eH = 1
	jj = m.G1
	if jj == eH {
		eI = P
		eJ = eD
		eK = eE
		eL = eH
		goto u
	}
	goto dm
di:
	m.G0 = bB + 16
	eM = P
	goto t
bo:
	aD = t + 16
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(t+12))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if t == cu {
		bE = cv
		goto v
	}
	if t&3 != 0 {
		bE = cv
		goto v
	}
	eN = cv & -1073754113
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	bE = eN
v:
	eO = bE & 8192
	if eO != 0 {
		goto dn
	}
	cw = aD
do:
	eP = c + 16
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if eQ&8192 != 0 {
		goto dp
	}
	eR = eP
dq:
	eS = 12
	aE = *(*int32)(unsafe.Add(a, uint32(c+eS)))
	if aE != 0 {
		goto dr
	}
	eU = bE
	bF = eO
	bG = eQ
	aF = 0
ds:
	*(*int32)(unsafe.Add(a, uint32(t+eS))) = aF
	*(*int32)(unsafe.Add(a, uint32(t))) = eU&-3145729 | bG&3145728
	if bF != 0 {
		goto dt
	}
	eV = aD
du:
	cx = eV + aF
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(cy&532676608) <= 12582911 {
		goto dv
	}
	eW = 127
	eX = int32(uint32(cy)>>22) & eW
	bH = eX
	Q = cx
	V = base.B2i32(eX != eW)
	ah = bF
	ai = aF
	aj = bG
	ak = aE
	goto bp
dn:
	jw = *(*int32)(unsafe.Add(a, uint32(aD)))
	cw = jw
	goto do
dp:
	jx = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = jx
	goto dq
dr:
	if aE != 0 {
		goto dw
	}
dx:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	jy = *(*int32)(unsafe.Add(a, uint32(c)))
	jz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eU = eT
	bF = eT & 8192
	bG = jy
	aF = jz
	goto ds
dw:
	base.MemoryCopy(m, cw, eR, aE)
	goto dx
dt:
	jA = *(*int32)(unsafe.Add(a, uint32(aD)))
	eV = jA
	goto du
dv:
	jB = 0
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(jB)
	K = cy
	g = t
	x = cx
	A = cw
	B = bF
	C = aF
	D = bG
	E = aE
	goto b
bq:
	eY = jC
	goto br
bs:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 13) != 0 {
		goto dy
	}
	eZ = bH
dz:
	bI = eZ
	goto bt
dy:
	m.StepsLeft = b - 1
	jE = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
		h = bH
		i = d
		j = t
		k = Q
		l = V
		n = ah
		o = ai
		p = aj
		q = ak
		r = 13
		goto a
	}
	eZ = jE
	goto dz
bu:
	e0 = 0
	if bI < e0 {
		cz = e0
		goto w
	}
	e1 = bI & 16777215
	jH = *(*int32)(unsafe.Add(a, _consts[24]))
	if jH <= e1 {
		cz = 0
		goto w
	}
	jI = *(*int32)(unsafe.Add(a, uint32(e1<<4)+uint32(_consts[25])))
	cz = jI
w:
	al = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	jJ = 0
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(jJ)
	if al < 2 {
		K = al
		g = t
		x = Q
		A = V
		B = ah
		C = ai
		D = aj
		E = ak
		goto b
	}
	if al == 0 {
		K = al
		g = t
		x = Q
		A = V
		B = ah
		C = ai
		D = aj
		E = ak
		goto b
	}
	base.MemoryFill(m, Q, int32(0), al)
	K = al
	g = t
	x = Q
	A = V
	B = ah
	C = ai
	D = aj
	E = ak
	goto b
bw:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = e4
	an = base.B2i32(e4&256 == 0)
	goto bx
by:
	if an != 0 {
		cC = bJ
		bL = cA
		goto bC
	}
	e5 = c + 16
	if bJ&8192 != 0 {
		goto dA
	}
	e6 = e5
dB:
	jN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bK = jN
	aJ = e6
	goto bz
dA:
	jM = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = jM
	goto dB
bA:
	m.StepsLeft = b - 1
	jP = Fn7521(m, W, aJ, bK, am)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		h = W
		i = d
		j = bK
		k = aJ
		l = an
		n = aG
		o = am
		p = aH
		q = aI
		r = 14
		goto a
	}
	cB = jP
	goto bB
bD:
	m.StepsLeft = b - 1
	jT = Fn7569(m, W, c, bL)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		h = W
		i = d
		j = cC
		k = bL
		l = an
		n = aG
		o = am
		p = aH
		q = aI
		r = 15
		goto a
	}
	e7 = jT
	goto bE
bF:
	bM = K
	goto bG
bH:
	if bM != 0 {
		fm = bM
		fn = d
		goto bR
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c)))
	e8 = 127
	e9 = int32(uint32(jX)>>22) & e8
	aK = base.B2i32(e9 != e8)
	bN = e9
	goto bI
bJ:
	fa = jY
	goto bK
bL:
	jZ = m.G1
	if base.B2i32(jZ == 0)|base.B2i32(e == 16) != 0 {
		goto dC
	}
	fb = bN
dD:
	bO = fb
	goto bM
dC:
	m.StepsLeft = b - 1
	j0 = Fn3562(m, c)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		h = aK
		i = bN
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 16
		goto a
	}
	fb = j0
	goto dD
bN:
	fc = 0
	j3 = m.G1
	if j3 == 2 {
		goto dE
	}
	R = g
	bP = bO
dF:
	ka = m.G1
	if ka == 2 {
		goto dG
	}
	aL = fc
dH:
	kh = m.G1
	if kh != 0 {
		goto dI
	}
	cD = base.B2i32(R == 0)
dJ:
	ki = m.G1
	kj = m.G1
	if kj != 0 {
		goto dK
	}
	if cD != 0 {
		goto k
	}
	if R&3 != 0 {
		goto k
	}
	fe = *(*int32)(unsafe.Add(a, uint32(R)))
	if fe&2048 != 0 {
		goto k
	}
	ff = base.B2i32(fe&16415 != 16389)
dL:
	if ff != 0 {
		goto dM
	}
	fg = 1
dN:
	cE = 0
	kk = m.G1
	if base.B2i32(kk == cE)|base.B2i32(aL == cE) != 0 {
		goto dO
	}
	fh = cE
dP:
	if fh != 0 {
		goto dQ
	}
dR:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(aL == 1) != 0 {
		goto dS
	}
dT:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(aL == 2) != 0 {
		goto dU
	}
dV:
	kr = m.G1
	if kr == 0 {
		goto x
	}
k:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(aL == 3) != 0 {
		goto dW
	}
dX:
	ku = m.G1
	if ku == 0 {
		goto dY
	}
x:
	kE = m.G1
	if kE == 1 {
		h = aK
		i = bO
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 17
		goto a
	}
	goto bO
dE:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 8
	j7 = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	R = j8
	bP = j9
	goto dF
e:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bQ
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = R
	*(*int32)(unsafe.Add(a, uint32(fj)+4)) = bP
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 8
	goto x
dG:
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd - 4
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	aL = kg
	goto dH
dI:
	cD = fc
	goto dJ
dK:
	ff = cD
	goto dL
dM:
	fg = ki
	goto dN
dO:
	fh = fg
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn7558(m, R)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
		bQ = 0
		goto e
	}
	goto dR
dS:
	m.StepsLeft = b - 1
	kn = Fn3584(m, bP)
	a = m.M
	b = m.StepsLeft
	fi = 1
	ko = m.G1
	if ko == fi {
		bQ = fi
		goto e
	}
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn3590(m, R, bP)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		bQ = 2
		goto e
	}
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn4097(m, R)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bQ = 3
		goto e
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	kG = *(*int32)(unsafe.Add(a, uint32(g)))
	kH = *(*int32)(unsafe.Add(a, uint32(c)))
	fk = kG&-3145729 | kH&3145728
	*(*int32)(unsafe.Add(a, uint32(g))) = fk
	fl = fk
	goto bQ
bS:
	cF = fm
	goto bT
bU:
	if cF != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if kK&8 != 0 {
		goto c
	}
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn8425(m, g)
	a = m.M
	b = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		h = cF
		i = fn
		j = g
		k = x
		l = A
		n = B
		o = C
		p = D
		q = E
		r = 18
		goto a
	}
	goto c
bX:
	fo = x
	goto bY
bZ:
	m.G0 = ao + 16
	m.StepsLeft = b
	return bR
}
func Fn7855(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, fm, fn, fo, fp, fq, H, fr, fs, ft, fu, fv, fw, fx, fy, fz int32
	var f, aa, cJ, aW, bQ, Q, cK, R, cL, fA, fB, fC, fD, fE, fF, fG int32
	var e, fH, fI, cM, cN, aX, c, aY, fJ, fK, cO, aZ, a0, fL, fM, a1 int32
	var G, fN, cP, cQ, bR, a2, fO, cR, bS, fP, cS, fQ, fR, a3, fS, cT int32
	var cU, fT, fU, bT, fV, cV, aE, bU, fW, cW, fX, a4, fY, cX, cY, aF int32
	var fZ, f0, cZ, a5, a6, a7, f1, bV, f2, f3, f4, f5, f6, ar, f7, f8 int32
	var f9, ga, gb, gc, bW, a8, a9, ba, c0, c1, gd, ge, gf, gg, gh, gi int32
	var gj, bX, gk, gl, bY, c2, gm, gn, gp, bb, bc, bZ, gq, c3, c4, gr int32
	var gs, S, gt, gu, c5, bd, be, b0, gv, c6, c7, c8, gw, c9, da, db int32
	var dc, gx, dd, gy, gz, de, df, dg, dh, gA, gB, gC, gD, gE, gF, as int32
	var gG, gH, gI, di, dj, gJ, d, gK, at, dk, gL, dl, gM, dm, dn, gN int32
	var gO, do, gP, dp, dq, b1, gQ, dr, ds, ab, bf, T, bg, I, gR, gS int32
	var dt, du, bh, bi, gT, dv, gU, gV, gW, dw, bj, gX, dx, dy, gY, gZ int32
	var b2, U, g0, g1, dz, dA, dB, au, av, g2, g3, g4, g5, g6, g7, dC int32
	var g8, g9, b3, bk, ha, hb, hc, hd, he, hf, hg, b4, hh, dD, hi, hj int32
	var b5, hk, hl, dE, hm, dF, dG, hn, ho, hp, hq, hr, hs, dH, ht, hu int32
	var hv, hw, hx, hy, hz, ac, hA, b6, hB, dI, hC, bl, b7, ad, ae, hD int32
	var dJ, dK, bm, bn, hE, dL, hF, hG, hH, dM, bo, hI, dN, dO, hJ, hK int32
	var b8, dP, hL, dQ, dR, dS, aw, hM, hN, dT, hO, dU, B, b9, V, ca int32
	var cb, cc, cd, hP, hQ, dV, hR, hS, hT, bp, ax, ay, af, C, hU, hV int32
	var hW, r, hX, hY, hZ, h0, h1, h2, dW, h3, h4, ce, bq, h5, h6, h7 int32
	var h8, h9, ia, ib, cf, ic, dX, id, ie, cg, ig, ih, dY, ii, dZ, d0 int32
	var ij, ik, il, im, in, io, d1, ip, iq, ir, is, it, br, iu, iv, iw int32
	var ix, iy, ch, iz, iA, iB, D, d2, d3, iC, iD, iE, iF, iG, iH, iI int32
	var d4, iJ, d5, bs, ci, d6, iK, d7, d8, cj, bt, iL, d9, ck, iM, ea int32
	var iN, iO, cl, iP, iQ, iR, iS, eb, ec, az, cm, iT, ed, iU, cn, ee int32
	var iV, iW, iX, iY, iZ, i0, i1, i2, i3, co, i4, i5, i6, aG, i7, aH int32
	var i8, cp, i9, ef, ja, cq, jb, eg, jc, bu, cr, ag, ah, ai, jd, eh int32
	var ei, bv, bw, je, ej, jf, jg, jh, ek, bx, ji, el, em, jj, jk, cs int32
	var en, jl, eo, ep, eq, aA, jm, jn, er, jo, es, aj, et, eu, ev, ew int32
	var ex, by, jp, jq, jr, ey, ez, js, bz, aI, aJ, aK, aL, jt, eA, ju int32
	var jv, jw, eB, bA, jx, jy, jz, eC, W, s, v, w, x, y, z, jA int32
	var jB, eD, jC, ct, bB, jD, jE, jF, t, eE, eF, aM, aN, E, F, jG int32
	var ak, cu, jH, jI, bC, jJ, eG, jK, bD, bE, jL, eH, jM, jN, cv, jO int32
	var bF, aO, jP, eI, jQ, jR, jS, jT, bG, J, K, L, jU, jV, jW, A int32
	var jX, jY, jZ, j0, j1, j2, eJ, j3, j4, cw, bH, j5, j6, j7, j8, j9 int32
	var ka, kb, cx, kc, eK, kd, ke, cy, kf, kg, eL, kh, eM, eN, ki, kj int32
	var kk, kl, km, kn, eO, ko, kp, kq, kr, ks, kt, eP, ku, cz, cA, kv int32
	var kw, aB, g, aC, al, am, kx, eQ, eR, aD, bI, ky, kz, cB, aP, aQ int32
	var kA, eS, eT, bJ, bK, kB, eU, kC, kD, kE, eV, bL, kF, eW, eX, kG int32
	var kH, cC, eY, kI, eZ, e0, cD, bM, kJ, kK, e1, aR, aS, aT, kL, bN int32
	var kM, aU, aV, kN, e2, bO, cE, kO, e3, kP, kQ, e4, X, u, an, ao int32
	var Y, ap, aq, kR, kS, cF, e5, bP, cG, kT, Z, e6, e7, cH, N, e8 int32
	var e9, kU, fa, fb, fc, fd, kV, fe, ff, fg, fh, fi, fj, kW, kX, kY int32
	var kZ, k0, k1, k2, k3, cI, k4, k5, k6, k7, k8, k9, la, lb, fk, lc int32
	var ld, le, lf, lg, lh, li, fl, lj, lk, ll, lm, ln, lo, lp, h, i int32
	var j, k, l, n, o, p, q, lq, lr, ls, lt, lu, lv, O, lw, lx int32
	var ly int32
	_, _, _ = hl, ih, kg
	P = 0
	fm = m.G1
	if fm == 2 {
		goto A
	}
	f = l0
	aa = l1
	cJ = P
	aW = P
	bQ = P
	Q = P
	cK = P
	R = P
	cL = P
B:
	fA = m.G1
	if fA == 2 {
		goto C
	}
	e = P
D:
	fH = m.G1
	if fH == 0 {
		goto E
	}
	aX = cJ
	c = cK
	aY = cL
F:
	fJ = m.G1
	if fJ == 0 {
		goto G
	}
	aZ = aX
	a0 = bQ
H:
	fL = m.G1
	if fL == 0 {
		goto I
	}
	a1 = aW
	G = a0
J:
	fN = m.G1
	if fN == 0 {
		goto K
	}
	bR = aZ
	a2 = a1
L:
	fO = m.G1
	if a2 != 0 {
		goto M
	}
	cR = 1
N:
	bS = 0
	fP = m.G1
	if base.B2i32(fP == bS)|base.B2i32(e == bS) != 0 {
		goto O
	}
	cS = bS
P:
	if cS != 0 {
		goto Q
	}
	a3 = bR
R:
	fS = m.G1
	if fS == 0 {
		goto S
	}
	cV = a3
T:
	aE = cV
	bU = a2
U:
	fW = m.G1
	if fW == 0 {
		goto V
	}
	a4 = aa
W:
	fY = m.G1
	if fY == 0 {
		goto X
	}
	a5 = a4
	a6 = aE
	a7 = bU
Y:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 1) != 0 {
		goto Z
	}
	d = a5
aa:
	gK = m.G1
	if gK == 0 {
		goto ab
	}
	ab = a6
	bf = a7
	T = G
	bg = Q
	I = R
ac:
	gR = m.G1
	if gR == 0 {
		goto ad
	}
	bh = bf
	bi = bg
ae:
	gT = m.G1
	if bh != 0 {
		goto af
	}
	dv = 1
ag:
	if dv != 0 {
		goto ah
	}
	bj = bi
ai:
	gX = m.G1
	if gX == 0 {
		goto aj
	}
	dA = bh
	dB = bj
ak:
	au = dA
	av = dB
g:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 3) != 0 {
		goto al
	}
am:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(e == 4) != 0 {
		goto an
	}
	ac = T
ao:
	hA = m.G1
	if hA == 0 {
		goto ap
	}
	bl = f
	b7 = ab
	ad = au
	ae = av
aq:
	hD = m.G1
	if hD == 0 {
		goto ar
	}
	bm = bl
	bn = b7
as:
	hE = m.G1
	if bn != 0 {
		goto at
	}
	dL = 1
au:
	if dL != 0 {
		goto av
	}
	bo = bm
aw:
	hI = m.G1
	if hI == 0 {
		goto ax
	}
	dQ = bo
	dR = bn
ay:
	dS = dQ
	aw = dR
az:
	hM = m.G1
	if hM == 0 {
		goto aA
	}
	B = dS
	b9 = d
	V = aw
	ca = ad
	cb = ac
	cc = ae
	cd = I
k:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
	bp = b9
	ax = ca
	ay = cb
	af = cc
	C = cd
aC:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(e == 6) != 0 {
		goto aD
	}
	r = bp
aE:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 7) != 0 {
		goto aF
	}
aG:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(e == 8) != 0 {
		goto aH
	}
	aH = ax
aI:
	i8 = m.G1
	if i8 == 0 {
		goto aJ
	}
	bu = B
	cr = V
	ag = aH
	ah = ay
	ai = af
aK:
	jd = m.G1
	if jd == 0 {
		goto aL
	}
	bv = bu
	bw = cr
aM:
	je = m.G1
	if bw != 0 {
		goto aN
	}
	ej = 1
aO:
	if ej != 0 {
		goto aP
	}
	bx = bv
aQ:
	ji = m.G1
	if ji == 0 {
		goto aR
	}
	eo = bx
	ep = bw
aS:
	eq = eo
	aA = ep
aT:
	jm = m.G1
	if jm == 0 {
		goto aU
	}
	aj = eq
	et = r
	eu = aA
	ev = ag
	ew = ah
	ex = ai
	by = C
aV:
	jp = m.G1
	if jp == 0 {
		goto aW
	}
	bz = et
	aI = eu
	aJ = ev
	aK = ew
	aL = ex
aX:
	jt = m.G1
	if aJ != 0 {
		goto aY
	}
	eA = 1
aZ:
	if eA != 0 {
		goto a0
	}
	bA = bz
a1:
	jx = m.G1
	if base.B2i32(jx == 0)|base.B2i32(e == 11) != 0 {
		goto a2
	}
	eC = bA
a3:
	W = aj
	s = eC
	v = aI
	w = aJ
	x = aK
	y = aL
	z = by
b:
	jA = m.G1
	if jA == 0 {
		goto a4
	}
	bB = W
a5:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(e == 12) != 0 {
		goto a6
	}
a7:
	jF = m.G1
	if jF == 0 {
		X = bB
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	t = bB
	eE = s
	eF = v
	aM = w
	aN = x
	E = y
	F = z
a8:
	jG = m.G1
	if jG == 0 {
		goto a9
	}
	ak = eE
	cu = eF
ba:
	jH = m.G1
	if jH == 0 {
		goto bb
	}
	bD = ak
	bE = cu
bc:
	jL = m.G1
	if base.B2i32(jL == 0)|base.B2i32(e == 13) != 0 {
		goto bd
	}
	cv = bD
be:
	jO = m.G1
	if jO == 0 {
		aB = t
		g = cv
		aC = bE
		al = aM
		am = aN
		goto d
	}
	bF = cv
	aO = bE
h:
	jP = m.G1
	if jP == 0 {
		goto bf
	}
	bG = bF
	J = aO
	K = aM
	L = aN
bg:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(e == 14) != 0 {
		goto bh
	}
	A = bG
bi:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(e == 15) != 0 {
		goto bj
	}
bk:
	ks = m.G1
	if ks == 0 {
		goto bl
	}
	cA = t
bm:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(e == 16) != 0 {
		goto bn
	}
bo:
	aB = cA
	g = A
	aC = J
	al = K
	am = L
d:
	kx = m.G1
	if kx == 0 {
		goto bp
	}
	aD = aB
	bI = aC
bq:
	ky = m.G1
	if ky == 0 {
		goto br
	}
	cB = bI
	aP = al
	aQ = am
bs:
	kA = m.G1
	if kA == 0 {
		goto bt
	}
	bJ = aD
	bK = cB
bu:
	kB = m.G1
	if bK != 0 {
		goto bv
	}
	eU = 1
bw:
	if eU != 0 {
		goto bx
	}
	bL = bJ
by:
	kF = m.G1
	if kF == 0 {
		goto bz
	}
	eZ = bL
	e0 = bK
bA:
	cD = eZ
	bM = e0
bB:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(e == 18) != 0 {
		goto bC
	}
bD:
	e1 = cD
	aR = bM
	aS = aP
	aT = aQ
bE:
	kL = m.G1
	if kL == 0 {
		goto bF
	}
	bO = e1
	cE = aR
bG:
	kO = m.G1
	if base.B2i32(kO == 0)|base.B2i32(e == 19) != 0 {
		goto bH
	}
	e4 = g
bI:
	X = bO
	u = e4
	an = cE
	ao = aS
	Y = aT
	ap = E
	aq = F
c:
	kR = m.G1
	kS = m.G1
	if kS != 0 {
		goto bJ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(u)))
	if cF&256 != 0 {
		cG = c
		goto l
	}
	e5 = 3145728
	bP = c & e5
	if bP == cF&e5 {
		cG = bP
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bP | cF&-3145985
	cG = bP
l:
	kT = *(*int32)(unsafe.Add(a, uint32(u)))
	Z = kT
	e6 = Y
	e7 = cG
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = Z | 536870912
	if Z != cH {
		goto bL
	}
	fa = Z
	fb = cH
	fc = e6
	fd = e7
bM:
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	fe = fa
	ff = fb
	fg = fc
	fh = fd
	fi = kV & 1
bN:
	if fi != 0 {
		goto bO
	}
	fj = 1
bP:
	if fj != 0 {
		goto bQ
	}
bR:
	lp = m.G1
	if lp == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 36
	fq = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fw = *(*int32)(unsafe.Add(a, uint32(H)+24))
	fx = *(*int32)(unsafe.Add(a, uint32(H)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(H)+32))
	fz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	f = fr
	aa = fz
	cJ = fs
	aW = ft
	bQ = fu
	Q = fv
	cK = fw
	R = fx
	cL = fy
	goto B
a:
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lr))) = q
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 4
	lv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+32)) = aY
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 36
	m.StepsLeft = b
	return 0
C:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	e = fG
	goto D
E:
	fI = m.G0
	cM = fI - 16
	m.G0 = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	aX = base.B2i32(0 <= cN)
	c = cN
	aY = cM
	goto F
G:
	if aX != 0 {
		t = f
		eE = aa
		eF = aX
		aM = aW
		aN = bQ
		E = Q
		F = R
		goto a8
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	cO = 1
	aZ = cO
	a0 = base.B2i32(fK != cO)
	goto H
I:
	if a0 != 0 {
		aj = f
		et = aa
		eu = aZ
		ev = aW
		ew = a0
		ex = Q
		by = R
		goto aV
	}
	fM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	a1 = base.B2i32(uint32(c&532676608) < 12582912)
	G = fM
	goto J
K:
	if a1 != 0 {
		aE = aZ
		bU = a1
		goto U
	}
	cP = 127
	cQ = int32(uint32(c)>>22) & cP
	bR = cQ
	a2 = base.B2i32(cQ != cP)
	goto L
M:
	cR = fO
	goto N
O:
	cS = cR
	goto P
Q:
	m.StepsLeft = b - 1
	fQ = Fn3562(m, f)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		h = f
		i = aa
		j = bR
		k = a2
		l = G
		n = Q
		o = c
		p = R
		q = 0
		goto a
	}
	a3 = fQ
	goto R
S:
	cT = 0
	if a3 < cT {
		bT = cT
		goto m
	}
	cU = a3 & 16777215
	fT = *(*int32)(unsafe.Add(a, _consts[24]))
	if fT <= cU {
		bT = 0
		goto m
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cU<<4)+uint32(_consts[25])))
	bT = fU
m:
	fV = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	cV = fV
	goto T
V:
	cW = 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aa+cW))))
	a4 = base.B2i32(fX != cW)
	goto W
X:
	if a4 != 0 {
		B = f
		b9 = a4
		V = aE
		ca = bU
		cb = G
		cc = Q
		cd = R
		goto k
	}
	cX = aE + G + 20
	cY = 24
	if uint32(cY) < uint32(cX) {
		goto bT
	}
	aF = cY
bU:
	fZ = base.B2i32(base.B2i32(uint32(aF) < 513) == 0)
	if base.B2i32(uint32(aF) < 513) == 0 {
		B = f
		b9 = aF
		V = aE
		ca = fZ
		cb = G
		cc = Q
		cd = R
		goto k
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[13]))
	cZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = cZ
	a5 = aF
	a6 = f0
	a7 = cZ
	goto Y
bT:
	aF = cX
	goto bU
Z:
	bV = 0
	f2 = m.G1
	if f2 == 2 {
		goto bV
	}
	bW = a7
	a8 = a6
	a9 = 5
	ba = a5
	c0 = bV
	c1 = bV
bW:
	gd = m.G1
	if gd == 2 {
		goto bX
	}
	bX = bV
bY:
	gk = m.G1
	if gk == 0 {
		goto bZ
	}
	bb = bW
	bc = c0
	bZ = c1
b0:
	gq = m.G1
	c3 = 0
	if base.B2i32(gq == c3)|base.B2i32(bX == c3) != 0 {
		goto b1
	}
	S = bb
b2:
	gt = m.G1
	gu = m.G1
	if gu != 0 {
		goto b3
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	if S&3 != 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(S)))
	if bd&31 != 26 {
		goto i
	}
	if bd&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bd & -131078
	c7 = bd
	c8 = c5
b4:
	gw = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	c9 = c7
	da = c8
	db = base.B2i32(gw&64 == 0)
b5:
	if db != 0 {
		goto b6
	}
	dc = 1
b7:
	if dc != 0 {
		goto b8
	}
b9:
	gz = m.G1
	if gz == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dj = 1
	gJ = m.G1
	if gJ == dj {
		h = f
		i = a5
		j = a6
		k = a7
		l = G
		n = Q
		o = c
		p = R
		q = dj
		goto a
	}
	d = di
	goto aa
bV:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bW = f7
	a8 = gc
	a9 = f8
	ba = f9
	c0 = ga
	c1 = gb
	goto bW
o:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = dh
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = df
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = dg
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = bZ
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	di = 0
	goto n
bX:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bX = gj
	goto bY
bZ:
	gl = m.G0
	bY = gl - 16
	m.G0 = bY
	c2 = 12
	gm = *(*int32)(unsafe.Add(a, uint32(bW+28)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm+c2)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+328)))
	bb = gp
	bc = bY
	bZ = bY + c2
	goto b0
b1:
	c4 = 1
	m.StepsLeft = b - 1
	gr = Fn4454(m, bb, a8, a9, c4, ba, bZ)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == c4 {
		de = bb
		df = a9
		dg = ba
		dh = 0
		goto o
	}
	S = gr
	goto b2
b3:
	c9 = a9
	da = ba
	db = a8
	goto b5
i:
	be = int32(uint32(c5-12) >> 2)
	b0 = 127
	gv = base.B2i32(uint32(be) < uint32(b0))
	if uint32(be) < uint32(b0) {
		goto cb
	}
	c6 = b0
cc:
	*(*int32)(unsafe.Add(a, uint32(S+8))) = c6<<19 | 1610612736
	c7 = gv
	c8 = be
	goto b4
cb:
	c6 = be
	goto cc
b6:
	dc = gt
	goto b7
b8:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(bX == 1) != 0 {
		goto cd
	}
ce:
	goto b9
cd:
	m.StepsLeft = b - 1
	Fn4455(m, S)
	a = m.M
	b = m.StepsLeft
	dd = 1
	gy = m.G1
	if gy == dd {
		de = S
		df = c9
		dg = da
		dh = dd
		goto o
	}
	goto ce
ca:
	m.G0 = bc + 16
	di = S
	goto n
ab:
	at = d + 16
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(dk)
	*(*int32)(unsafe.Add(a, uint32(d+12))) = dk
	gL = *(*int32)(unsafe.Add(a, uint32(d)))
	dl = gL & 8192
	if dl != 0 {
		goto cf
	}
	dm = at
cg:
	dn = f + 16
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if gN&32 != 0 {
		goto ch
	}
	do = dn
ci:
	if G != 0 {
		goto cj
	}
	dp = dl
ck:
	dq = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(f+dq)))
	*(*int32)(unsafe.Add(a, uint32(d+dq))) = b1
	if dp != 0 {
		goto cl
	}
	dr = at
cm:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = at
	bf = base.B2i32(12582911 < uint32(ds&532676608))
	T = dr + b1
	bg = ds
	I = b1
	goto ac
cf:
	gM = *(*int32)(unsafe.Add(a, uint32(at)))
	dm = gM
	goto cg
ch:
	gO = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = gO
	goto ci
cj:
	if G != 0 {
		goto cn
	}
co:
	gP = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = gP & 8192
	goto ck
cn:
	base.MemoryCopy(m, dm, do, G)
	goto co
cl:
	gQ = *(*int32)(unsafe.Add(a, uint32(at)))
	dr = gQ
	goto cm
ad:
	if bf != 0 {
		dt = 127
		du = int32(uint32(bg)>>22) & dt
		bh = base.B2i32(du != dt)
		bi = du
		goto ae
	}
	gS = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(gS)
	au = bf
	av = bg
	goto g
af:
	dv = gT
	goto ag
ah:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 2) != 0 {
		goto cp
	}
	dw = bi
cq:
	bj = dw
	goto ai
cp:
	m.StepsLeft = b - 1
	gV = Fn3562(m, f)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		h = f
		i = d
		j = ab
		k = bh
		l = T
		n = bi
		o = c
		p = I
		q = 2
		goto a
	}
	dw = gV
	goto cq
aj:
	dx = 0
	if bj < dx {
		b2 = dx
		goto p
	}
	dy = bj & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[24]))
	if gY <= dy {
		b2 = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(dy<<4)+uint32(_consts[25])))
	b2 = gZ
p:
	U = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(g0)
	g1 = base.B2i32(U < 2)
	if U < 2 {
		au = g1
		av = U
		goto g
	}
	dz = base.B2i32(U == 0)
	if U == 0 {
		au = dz
		av = U
		goto g
	}
	base.MemoryFill(m, T, int32(0), U)
	dA = dz
	dB = U
	goto ak
al:
	g3 = m.G1
	if g3 == 2 {
		goto cr
	}
	b3 = d
	bk = f
cs:
	ha = m.G1
	if ha == 2 {
		goto ct
	}
	b4 = 0
cu:
	hh = m.G1
	dD = 0
	if base.B2i32(hh == dD)|base.B2i32(b4 == dD) != 0 {
		goto cv
	}
	b5 = bk
cw:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(b4 == 1) != 0 {
		goto cx
	}
q:
	hw = m.G1
	if hw == 1 {
		h = f
		i = d
		j = ab
		k = au
		l = T
		n = av
		o = c
		p = I
		q = 3
		goto a
	}
	goto am
cr:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 8
	g7 = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	g9 = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	b3 = g8
	bk = g9
	goto cs
r:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dG
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = b3
	*(*int32)(unsafe.Add(a, uint32(dH)+4)) = dF
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 8
	goto q
ct:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	b4 = hg
	goto cu
cv:
	m.StepsLeft = b - 1
	hi = Fn3562(m, bk)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		dF = bk
		dG = 0
		goto r
	}
	b5 = hi
	goto cw
cx:
	m.StepsLeft = b - 1
	hl = Fn3591(m, b3, b5)
	a = m.M
	b = m.StepsLeft
	dE = 1
	hm = m.G1
	if hm == dE {
		dF = b5
		dG = dE
		goto r
	}
	goto q
an:
	m.StepsLeft = b - 1
	hy = Fn7523(m, f)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		h = f
		i = d
		j = ab
		k = au
		l = T
		n = av
		o = c
		p = I
		q = 4
		goto a
	}
	ac = hy
	goto ao
ap:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b6&8192 != 0 {
		goto cy
	}
	dI = ab
cz:
	hC = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bl = b6
	b7 = 1
	ad = base.B2i32(uint32(b6&532676608) < 12582912)
	ae = dI + hC
	goto aq
cy:
	hB = *(*int32)(unsafe.Add(a, uint32(ab)))
	dI = hB
	goto cz
ar:
	if ad != 0 {
		dS = bl
		aw = b7
		goto az
	}
	dJ = 127
	dK = int32(uint32(bl)>>22) & dJ
	bm = dK
	bn = base.B2i32(dK != dJ)
	goto as
at:
	dL = hE
	goto au
av:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(e == 5) != 0 {
		goto cA
	}
	dM = bm
cB:
	bo = dM
	goto aw
cA:
	m.StepsLeft = b - 1
	hG = Fn3562(m, d)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		h = bm
		i = d
		j = bn
		k = ad
		l = ac
		n = ae
		o = c
		p = I
		q = 5
		goto a
	}
	dM = hG
	goto cB
ax:
	dN = 0
	if bo < dN {
		b8 = dN
		goto s
	}
	dO = bo & 16777215
	hJ = *(*int32)(unsafe.Add(a, _consts[24]))
	if hJ <= dO {
		b8 = 0
		goto s
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dO<<4)+uint32(_consts[25])))
	b8 = hK
s:
	dP = b8 + 12
	hL = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = dP
	dR = hL
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(aw+ae))) = ac
	hN = base.B2i32(d == 0)
	if d == 0 {
		W = hN
		s = d
		v = aw
		w = ad
		x = ac
		y = ae
		z = I
		goto b
	}
	dT = d & 3
	if dT != 0 {
		W = dT
		s = d
		v = aw
		w = ad
		x = ac
		y = ae
		z = I
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)))
	dU = hO | 65536
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	W = dU
	s = d
	v = aw
	w = ad
	x = ac
	y = ae
	z = I
	goto b
aB:
	hQ = *(*int32)(unsafe.Add(a, uint32(B+16)))
	dV = B + 12
	hR = *(*int32)(unsafe.Add(a, uint32(dV)))
	hS = *(*int32)(unsafe.Add(a, _consts[33]))
	hT = *(*int32)(unsafe.Add(a, _consts[13]))
	bp = hT
	ax = hQ
	ay = dV
	af = hR
	C = hS
	goto aC
aD:
	m.StepsLeft = b - 1
	hV = Fn7521(m, bp, ax, af, C)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		h = B
		i = bp
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 6
		goto a
	}
	r = hV
	goto aE
aF:
	hY = m.G1
	if hY == 2 {
		goto cC
	}
	ce = r
	bq = B
cD:
	h5 = m.G1
	if h5 == 2 {
		goto cE
	}
	cf = 0
cF:
	ic = m.G1
	dX = 0
	if base.B2i32(ic == dX)|base.B2i32(cf == dX) != 0 {
		goto cG
	}
	cg = bq
cH:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(cf == 1) != 0 {
		goto cI
	}
t:
	is = m.G1
	if is == 1 {
		h = B
		i = r
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 7
		goto a
	}
	goto aG
cC:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 8
	h2 = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	h4 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ce = h3
	bq = h4
	goto cD
u:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = d0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ce
	*(*int32)(unsafe.Add(a, uint32(d1)+4)) = dZ
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 8
	goto t
cE:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	cf = ib
	goto cF
cG:
	m.StepsLeft = b - 1
	id = Fn3562(m, bq)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		dZ = bq
		d0 = 0
		goto u
	}
	cg = id
	goto cH
cI:
	m.StepsLeft = b - 1
	ih = Fn3591(m, ce, cg)
	a = m.M
	b = m.StepsLeft
	dY = 1
	ii = m.G1
	if ii == dY {
		dZ = cg
		d0 = dY
		goto u
	}
	goto t
aH:
	br = 0
	iu = m.G1
	if iu == 2 {
		goto cJ
	}
	D = r
	d2 = br
	d3 = br
cK:
	iC = m.G1
	if iC == 2 {
		goto cL
	}
	d4 = br
cM:
	iJ = m.G1
	if iJ == 0 {
		goto cN
	}
	bs = d2
	ci = d3
	d6 = br
cO:
	iK = m.G1
	if iK == 0 {
		goto cP
	}
	cj = bs
	bt = ci
cQ:
	iL = m.G1
	if bt != 0 {
		goto cR
	}
	d9 = 1
cS:
	ck = 0
	iM = m.G1
	if base.B2i32(iM == ck)|base.B2i32(d4 == ck) != 0 {
		goto cT
	}
	ea = ck
cU:
	if ea != 0 {
		goto cV
	}
	cl = cj
cW:
	iP = m.G1
	if iP == 0 {
		goto cX
	}
	eb = cl
	ec = bt
cY:
	az = eb
	cm = ec
cZ:
	iT = m.G1
	if iT == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i7 = m.G1
	if i7 == 1 {
		h = B
		i = r
		j = V
		k = ax
		l = ay
		n = af
		o = c
		p = C
		q = 8
		goto a
	}
	aH = aG
	goto aI
cJ:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 12
	iy = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = *(*int32)(unsafe.Add(a, uint32(ch)))
	iA = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	D = iz
	d2 = iA
	d3 = iB
	goto cK
c1:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(co))) = D
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = bt
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	aG = 0
	goto e
cL:
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF - 4
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	d4 = iI
	goto cM
cN:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	bs = d5
	ci = -17
	d6 = base.B2i32(uint32(d5&532676608) < 12582912)
	goto cO
cP:
	if d6 != 0 {
		az = bs
		cm = ci
		goto cZ
	}
	d7 = 127
	d8 = int32(uint32(bs)>>22) & d7
	cj = d8
	bt = base.B2i32(d8 != d7)
	goto cQ
cR:
	d9 = iL
	goto cS
cT:
	ea = d9
	goto cU
cV:
	m.StepsLeft = b - 1
	iN = Fn3562(m, D)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto c1
	}
	cl = iN
	goto cW
cX:
	m.StepsLeft = b - 1
	iQ = Fn3569(m, cl)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+12)))
	iS = *(*int32)(unsafe.Add(a, uint32(D)))
	eb = iS
	ec = -16 - iR
	goto cY
c0:
	if az&8192 == 0 {
		goto c2
	}
	if az&1073745920 != 0 {
		goto c3
	}
	iX = *(*int32)(unsafe.Add(a, uint32(D+20)))
	aG = iX
	goto e
c2:
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	if az&31 != 26 {
		goto f
	}
	if az&118810 == 53274 {
		goto f
	}
	if az&131072 != 0 {
		goto c4
	}
	ed = 1610612736
c5:
	cn = ed
c6:
	ee = 66584576
	if cn&ee != ee {
		goto c7
	}
	m.StepsLeft = b - 1
	iV = Fn4452(m, D)
	a = m.M
	b = m.StepsLeft
	aG = iV + cm
	goto e
f:
	iU = *(*int32)(unsafe.Add(a, uint32(D+8)))
	cn = iU
	goto c6
c4:
	ed = 1879048193
	goto c5
c7:
	aG = cm + (int32(uint32(cn)>>17)&508 + 12)
	goto e
c3:
	iW = *(*int32)(unsafe.Add(a, uint32(D+12)))
	aG = iW
	goto e
aJ:
	cp = *(*int32)(unsafe.Add(a, uint32(ay)))
	i9 = base.B2i32(uint32(aH) < uint32(cp+V+4))
	if uint32(aH) < uint32(cp+V+4) {
		W = B
		s = r
		v = i9
		w = aH
		x = cp
		y = af
		z = C
		goto b
	}
	ef = r + 16
	ja = *(*int32)(unsafe.Add(a, uint32(B+20)))
	cq = *(*int32)(unsafe.Add(a, uint32(r)))
	if cq&8192 != 0 {
		goto c8
	}
	eg = ef
c9:
	jc = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bu = cq
	cr = 1
	ag = base.B2i32(uint32(cq&532676608) < 12582912)
	ah = ja
	ai = eg + jc
	goto aK
c8:
	jb = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = jb
	goto c9
aL:
	if ag != 0 {
		eq = bu
		aA = cr
		goto aT
	}
	eh = 127
	ei = int32(uint32(bu)>>22) & eh
	bv = ei
	bw = base.B2i32(ei != eh)
	goto aM
aN:
	ej = je
	goto aO
aP:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(e == 9) != 0 {
		goto da
	}
	ek = bv
db:
	bx = ek
	goto aQ
da:
	m.StepsLeft = b - 1
	jg = Fn3562(m, r)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		h = bv
		i = r
		j = bw
		k = ag
		l = ah
		n = ai
		o = c
		p = C
		q = 9
		goto a
	}
	ek = jg
	goto db
aR:
	el = 0
	if bx < el {
		cs = el
		goto v
	}
	em = bx & 16777215
	jj = *(*int32)(unsafe.Add(a, _consts[24]))
	if jj <= em {
		cs = 0
		goto v
	}
	jk = *(*int32)(unsafe.Add(a, uint32(em<<4)+uint32(_consts[25])))
	cs = jk
v:
	en = cs + 12
	jl = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = en
	ep = jl
	goto aS
aU:
	*(*int32)(unsafe.Add(a, uint32(aA+ai))) = ah
	jn = base.B2i32(r == 0)
	if r == 0 {
		W = jn
		s = r
		v = aA
		w = ag
		x = ah
		y = ai
		z = C
		goto b
	}
	er = r & 3
	if er != 0 {
		W = er
		s = r
		v = aA
		w = ag
		x = ah
		y = ai
		z = C
		goto b
	}
	jo = *(*int32)(unsafe.Add(a, uint32(r)))
	es = jo | 65536
	*(*int32)(unsafe.Add(a, uint32(r))) = es
	W = es
	s = r
	v = aA
	w = ag
	x = ah
	y = ai
	z = C
	goto b
aW:
	jq = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	jr = *(*int32)(unsafe.Add(a, _consts[13]))
	ey = 127
	ez = int32(uint32(c)>>22) & ey
	js = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	bz = ez
	aI = js
	aJ = base.B2i32(ez != ey)
	aK = jq
	aL = jr
	goto aX
aY:
	eA = jt
	goto aZ
a0:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(e == 10) != 0 {
		goto dc
	}
	eB = bz
dd:
	bA = eB
	goto a1
dc:
	m.StepsLeft = b - 1
	jv = Fn3562(m, aj)
	a = m.M
	b = m.StepsLeft
	jw = m.G1
	if jw == 1 {
		h = aj
		i = bz
		j = aI
		k = aJ
		l = aK
		n = aL
		o = c
		p = by
		q = 10
		goto a
	}
	eB = jv
	goto dd
a2:
	m.StepsLeft = b - 1
	jy = Fn7546(m, aL, aK, aI, bA)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		h = aj
		i = bA
		j = aI
		k = aJ
		l = aK
		n = aL
		o = c
		p = by
		q = 11
		goto a
	}
	eC = jy
	goto a3
a4:
	jB = base.B2i32(s == 0)
	if s == 0 {
		X = jB
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	eD = s & 3
	if eD != 0 {
		X = eD
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	ct = jC & 8
	if ct != 0 {
		X = ct
		u = s
		an = v
		ao = w
		Y = x
		ap = y
		aq = z
		goto c
	}
	bB = ct
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn8425(m, s)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		h = bB
		i = s
		j = v
		k = w
		l = x
		n = y
		o = c
		p = z
		q = 12
		goto a
	}
	goto a7
a9:
	ak = t & 3
	cu = base.B2i32(t == 0)
	goto ba
bb:
	if cu == 0 {
		goto de
	}
df:
	bC = base.B2i32(t == 0)
	if t == 0 {
		bF = ak
		aO = bC
		goto h
	}
	if ak != 0 {
		bF = ak
		aO = bC
		goto h
	}
	jJ = base.B2i32(c&16415 != 16389)
	if c&16415 != 16389 {
		bF = jJ
		aO = bC
		goto h
	}
	eG = bC
dg:
	jK = *(*int32)(unsafe.Add(a, _consts[13]))
	bD = jK
	bE = eG
	goto bc
de:
	jI = base.B2i32(c&2048|ak == 0)
	if c&2048|ak == 0 {
		eG = jI
		goto dg
	}
	goto df
bd:
	eH = 1
	m.StepsLeft = b - 1
	jM = Fn7526(m, bD, t, eH)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == eH {
		h = t
		i = bD
		j = bE
		k = aM
		l = aN
		n = E
		o = c
		p = F
		q = 13
		goto a
	}
	cv = jM
	goto be
bf:
	eI = 12288
	if c&eI == eI {
		jQ = *(*int32)(unsafe.Add(a, uint32(t+16)))
		jR = *(*int32)(unsafe.Add(a, uint32(t+12)))
		jS = *(*int32)(unsafe.Add(a, _consts[33]))
		jT = *(*int32)(unsafe.Add(a, _consts[13]))
		bG = jT
		J = jQ
		K = jS
		L = jR
		goto bg
	}
	aB = t
	g = t
	aC = aO
	al = aM
	am = aN
	goto d
bh:
	m.StepsLeft = b - 1
	jV = Fn7521(m, bG, J, L, K)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		h = t
		i = bG
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 14
		goto a
	}
	A = jV
	goto bi
bj:
	jY = m.G1
	if jY == 2 {
		goto dh
	}
	cw = A
	bH = t
di:
	j5 = m.G1
	if j5 == 2 {
		goto dj
	}
	cx = 0
dk:
	kc = m.G1
	eK = 0
	if base.B2i32(kc == eK)|base.B2i32(cx == eK) != 0 {
		goto dl
	}
	cy = bH
dm:
	kf = m.G1
	if base.B2i32(kf == 0)|base.B2i32(cx == 1) != 0 {
		goto dn
	}
w:
	kr = m.G1
	if kr == 1 {
		h = t
		i = A
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 15
		goto a
	}
	goto bk
dh:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 8
	j2 = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(j2)))
	j3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	j4 = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	cw = j3
	bH = j4
	goto di
x:
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = eN
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + 4
	kn = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = cw
	*(*int32)(unsafe.Add(a, uint32(eO)+4)) = eM
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq + 8
	goto w
dj:
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 - 4
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	cx = kb
	goto dk
dl:
	m.StepsLeft = b - 1
	kd = Fn3562(m, bH)
	a = m.M
	b = m.StepsLeft
	ke = m.G1
	if ke == 1 {
		eM = bH
		eN = 0
		goto x
	}
	cy = kd
	goto dm
dn:
	m.StepsLeft = b - 1
	kg = Fn3591(m, cw, cy)
	a = m.M
	b = m.StepsLeft
	eL = 1
	kh = m.G1
	if kh == eL {
		eM = cy
		eN = eL
		goto x
	}
	goto w
bl:
	kt = base.B2i32(A == 0)
	if A == 0 {
		aB = kt
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	eP = A & 3
	if eP != 0 {
		aB = eP
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	cz = ku & 8
	if cz != 0 {
		aB = cz
		g = A
		aC = J
		al = K
		am = L
		goto d
	}
	cA = cz
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn8425(m, A)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		h = cA
		i = A
		j = J
		k = K
		l = L
		n = E
		o = c
		p = F
		q = 16
		goto a
	}
	goto bo
bp:
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	eR = 12288
	aD = eQ
	bI = base.B2i32(eQ&eR != eR)
	goto bq
br:
	if bI != 0 {
		e1 = aD
		aR = bI
		aS = al
		aT = am
		goto bE
	}
	kz = *(*int32)(unsafe.Add(a, uint32(g+12)))
	cB = 1
	aP = base.B2i32(uint32(aD&532676608) < 12582912)
	aQ = kz
	goto bs
bt:
	if aP != 0 {
		cD = aD
		bM = cB
		goto bB
	}
	eS = 127
	eT = int32(uint32(aD)>>22) & eS
	bJ = eT
	bK = base.B2i32(eT != eS)
	goto bu
bv:
	eU = kB
	goto bw
bx:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(e == 17) != 0 {
		goto do
	}
	eV = bJ
dp:
	bL = eV
	goto by
do:
	m.StepsLeft = b - 1
	kD = Fn3562(m, g)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		h = bJ
		i = g
		j = bK
		k = aP
		l = aQ
		n = E
		o = c
		p = F
		q = 17
		goto a
	}
	eV = kD
	goto dp
bz:
	eW = 0
	if bL < eW {
		cC = eW
		goto y
	}
	eX = bL & 16777215
	kG = *(*int32)(unsafe.Add(a, _consts[24]))
	if kG <= eX {
		cC = 0
		goto y
	}
	kH = *(*int32)(unsafe.Add(a, uint32(eX<<4)+uint32(_consts[25])))
	cC = kH
y:
	eY = cC + 12
	kI = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = eY
	e0 = kI
	goto bA
bC:
	m.StepsLeft = b - 1
	Fn7515(m, g, aQ, 0, bM)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		h = cD
		i = g
		j = bM
		k = aP
		l = aQ
		n = E
		o = c
		p = F
		q = 18
		goto a
	}
	goto bD
bF:
	bN = *(*int32)(unsafe.Add(a, _consts[13]))
	kM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bN == kM {
		goto dq
	}
	e2 = aR
dr:
	bO = bN
	cE = e2
	goto bG
dq:
	if g == 0 {
		aV = aR
		goto j
	}
	if g&3 != 0 {
		aV = aR
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&31 != 26 {
		aV = aU
		goto j
	}
	if aU&127002 != 53274 {
		X = bN
		u = g
		an = aU
		ao = aS
		Y = aT
		ap = E
		aq = F
		goto c
	}
	aV = aU
j:
	kN = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if kN&67633150 == 0 {
		X = bN
		u = g
		an = aV
		ao = aS
		Y = aT
		ap = E
		aq = F
		goto c
	}
	e2 = aV
	goto dr
bH:
	e3 = 1
	m.StepsLeft = b - 1
	kP = Fn7526(m, bO, g, e3)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == e3 {
		h = bO
		i = g
		j = cE
		k = aS
		l = aT
		n = E
		o = c
		p = F
		q = 19
		goto a
	}
	e4 = kP
	goto bI
bJ:
	fe = X
	ff = an
	fg = Y
	fh = c
	fi = X
	goto bN
bL:
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	e8 = base.B2i32(N == Z)
	if N == Z {
		goto ds
	}
	e9 = N
dt:
	*(*int32)(unsafe.Add(a, uint32(u))) = e9
	kU = base.B2i32(Z != N)
	if Z != N {
		Z = N
		e6 = e8
		e7 = N
		goto bK
	}
	fa = N
	fb = kU
	fc = e8
	fd = N
	goto bM
ds:
	e9 = cH
	goto dt
bO:
	fj = kR
	goto bP
bQ:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(e == 20) != 0 {
		goto du
	}
dv:
	goto bR
du:
	kX = m.G1
	if kX == 2 {
		goto dw
	}
	cI = u
dx:
	k4 = m.G1
	k5 = m.G1
	if k5 == 2 {
		goto dy
	}
	fk = 0
dz:
	if base.B2i32(k4 == 0)|base.B2i32(fk == 0) != 0 {
		goto dA
	}
dB:
	ld = m.G1
	if ld == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lo = m.G1
	if lo == 1 {
		h = fe
		i = u
		j = ff
		k = ao
		l = fg
		n = ap
		o = fh
		p = aq
		q = 20
		goto a
	}
	goto dv
dw:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	cI = k3
	goto dx
dC:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = 0
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	fl = 4
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + fl
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = cI
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + fl
	goto z
dy:
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 - 4
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	fk = lb
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn6624(m, cI)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		goto dC
	}
	goto dB
bS:
	m.G0 = aY + 16
	m.StepsLeft = b
	return u
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eU, eV, eW, eX, eY, t, eZ, e0, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, e9, j, k, l, n, f, di, dj, dk, dl, bw, bx, fa, fb, fc int32
	var fd, fe, ff, fg, o, fh, fi, by, bz, fj, p, bA, g, q, fk, dm int32
	var bB, dn, do, fl, dp, dq, dr, ds, aW, aX, r, fm, fn, bC, dt, du int32
	var fo, fp, aY, u, v, fq, dv, fr, fs, ft, fu, fv, C, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, an, dw, B, dx, S, O, D, E, F, fF int32
	var fG, fH, fI, fJ, fK, fL, T, fM, fN, dy, fO, h, aZ, fP, dz, bD int32
	var fQ, fR, fS, fT, fU, a0, fV, fW, fX, fY, bE, a1, dA, dB, fZ, f0 int32
	var f1, f2, f3, f4, f5, dC, f6, f7, bF, dD, bG, bH, f8, dE, dF, f9 int32
	var ga, dG, gb, gc, gd, ge, gf, gg, gh, a2, gi, gj, gk, dH, gl, K int32
	var gm, gn, gp, gq, gr, gs, gt, w, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, gE, dI, bI, bJ, bK, U, bL, bM, bN, bO, bP, bQ, gF, gG int32
	var gH, gI, gJ, gK, gL, a3, gM, gN, a4, gO, dJ, bR, gP, gQ, gR, gS int32
	var gT, ao, gU, gV, gW, gX, gY, bS, bT, a5, dK, dL, gZ, g0, g1, g2 int32
	var g3, g4, g5, dM, g6, g7, bU, dN, g8, g9, ha, bV, bW, hb, dO, hc int32
	var hd, dP, he, hf, hg, hh, hi, hj, hk, ap, hl, hm, hn, dQ, ho, x int32
	var hp, bX, hq, dR, hr, aq, dS, V, ar, as, hs, ht, dT, dU, bY, a6 int32
	var a7, hu, a8, bZ, b0, hv, dV, hw, hx, dW, hy, hz, P, a9, ba, bb int32
	var hA, hB, hC, b1, b2, b3, b4, b5, b6, hD, hE, hF, hG, hH, hI, y int32
	var hJ, hK, hL, dX, dY, hM, s, hN, hO, Q, hP, dZ, hQ, hR, W, hS int32
	var hT, d0, d1, b7, bc, bd, hU, be, b8, b9, hV, hW, hX, d2, hY, d3 int32
	var hZ, at, h0, d4, d5, d6, d7, d8, d9, ea, ca, h1, cb, cc, cd, ce int32
	var cf, bf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, h2, h3, h4, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, h5, h6, h7, h8, h9, ia int32
	var G, ib, ic, id, cv, cw, cx, cy, cz, cA, eb, cB, cC, cD, ec, cE int32
	var ed, ie, cF, cG, cH, cI, cJ, cK, bg, X, cL, cM, cN, cO, ig, ih int32
	var ii, ij, H, I, L, aQ, J, c, bh, z, i, bi, N, bj, ik, ee int32
	var il, ef, eg, bk, aR, bl, Y, R, im, in, eh, io, cP, ip, ei, cQ int32
	var bm, Z, bn, iq, ir, is, it, iu, iv, ej, iw, ix, e, ek, iy, iz int32
	var cR, iA, iB, iC, iD, iE, iF, iG, iH, el, iI, em, iJ, cS, iK, en int32
	var iL, iM, iN, iO, iP, iQ, iR, eo, iS, iT, iU, ep, iV, eq, iW, iX int32
	var er, iY, cT, iZ, i0, i1, cU, i2, es, et, bo, eu, i3, i4, i5, ev int32
	var i6, i7, ew, i8, bp, aS, i9, ja, ex, ey, ez, eA, eB, eC, cV, bq int32
	var aT, cW, cX, aU, jb, cY, jc, cZ, eD, c0, jd, eE, je, eF, eG, eH int32
	var jf, jg, c1, jh, eI, eJ, eK, c2, aa, c3, c4, ji, eL, jj, jk, c5 int32
	var jl, jm, jn, jo, jp, c6, c7, jq, br, jr, js, jt, ju, jv, bs, jw int32
	var jx, jy, jz, bt, eM, eN, c8, jA, jB, jC, jD, jE, jF, jG, c9, jH int32
	var jI, eO, jJ, bu, aV, jK, eP, da, jL, jM, db, jN, dc, jO, jP, dd int32
	var jQ, de, jR, jS, jT, eQ, eR, eS, jU, jV, jW, jX, jY, jZ, bv, j0 int32
	var j1, j2, j3, j4, df, dg, j5, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, al, am, j6, j7, j8, j9, ka, kb, A, kc, kd, ke int32
	var dh, eT int64
	_ = jR
	d = 0
	eU = m.G1
	if eU == 2 {
		goto t
	}
	j = l0
	k = l1
	l = l2
	n = l3
	f = l4
	di = d
	dj = d
	dk = d
	dl = d
	bw = d
	bx = d
u:
	fa = m.G1
	if fa == 2 {
		goto v
	}
	o = d
w:
	fh = m.G1
	if fh == 0 {
		goto x
	}
	p = di
	bA = dj
	g = dk
	q = dl
y:
	fk = m.G1
	if fk == 0 {
		goto z
	}
	aW = bA
	aX = bw
	r = bx
A:
	fm = m.G1
	if fm == 0 {
		goto B
	}
	u = aW
	v = aX
C:
	fq = m.G1
	dv = 0
	if base.B2i32(fq == dv)|base.B2i32(o == dv) != 0 {
		goto D
	}
	cF = j
	cG = k
	cH = l
	cI = n
	cJ = f
	cK = p
	bg = u
	X = g
	cL = q
	cM = v
	cN = o
	cO = r
E:
	ig = m.G1
	if ig == 0 {
		goto F
	}
	H = cF
	I = cG
	L = cH
	aQ = cI
	J = cJ
	c = cK
	bh = bg
	z = X
	i = cL
	bi = cM
	N = cN
	bj = cO
d:
	ik = m.G1
	if ik == 0 {
		goto G
	}
	bk = L
	aR = aQ
	bl = bh
	Y = bi
	R = bj
H:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(N == 1) != 0 {
		goto I
	}
	cP = bk
J:
	ip = m.G1
	if ip == 0 {
		goto K
	}
	bm = cP
	Z = aR
	bn = bl
L:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(N == 2) != 0 {
		goto M
	}
	eq = bm
N:
	iW = m.G1
	if iW == 0 {
		goto O
	}
	cT = eq
P:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(N == 3) != 0 {
		goto Q
	}
	cU = bn
R:
	i2 = m.G1
	if i2 == 0 {
		goto S
	}
	ey = H
	ez = I
	eA = cT
	eB = Z
	eC = c
T:
	cV = ey
	bq = ez
	aT = eA
	cW = eB
	cX = eC
	aU = cU
h:
	jb = m.G1
	if jb != 0 {
		goto U
	}
	cY = J & 1
V:
	jc = m.G1
	if jc == 0 {
		goto W
	}
	c2 = cY
	aa = cW
	c3 = J
	c4 = cX
X:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(N == 4) != 0 {
		goto Y
	}
	c5 = c2
Z:
	jl = m.G1
	if jl == 0 {
		goto aa
	}
	c7 = c4
ab:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(N == 5) != 0 {
		goto ac
	}
b:
	j4 = m.G1
	if j4 == 0 {
		goto ad
	}
ae:
	df = aU
	dg = z
i:
	j5 = m.G1
	if j5 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 44
	eY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(t)))
	e0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+32))
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+36))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	e9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	j = eZ
	k = e9
	l = e0
	n = e1
	f = e2
	di = e3
	dj = e4
	dk = e5
	dl = e6
	bw = e7
	bx = e8
	goto u
a:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = am
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = al
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 44
	m.StepsLeft = b
	return 0
v:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	o = fg
	goto w
x:
	fi = m.G0
	by = fi - 16
	m.G0 = by
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = bz
	fj = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	p = fj
	bA = base.B2i32(f&8 == 0)
	g = by
	q = bz
	goto y
z:
	if bA != 0 {
		dr = bw
		ds = bx
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(p+180)))
	bB = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = 0
	do = base.B2i32(bB&8192 == dn)
	if do == dn {
		goto ag
	}
	fl = *(*int32)(unsafe.Add(a, uint32(dm+12)))
	dp = fl
ah:
	if dp == 0 {
		dr = bB
		ds = do
		goto j
	}
	dq = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = dq
	df = dq
	dg = g
	goto i
j:
	aW = base.B2i32(f&4 == 0)
	aX = dr
	r = ds
	goto A
ag:
	dp = int32(uint32(bB)>>15) & 127
	goto ah
B:
	if aW != 0 {
		H = j
		I = k
		L = l
		aQ = n
		J = f
		c = p
		bh = aW
		z = g
		i = q
		bi = aX
		N = o
		bj = r
		goto d
	}
	fn = m.G0
	bC = fn - 16
	m.G0 = bC
	dt = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(dt+28)))
	fo = *(*int32)(unsafe.Add(a, uint32(du+248)))
	if fo == 0 {
		goto ai
	}
	aY = 2
aj:
	m.G0 = bC + 16
	if aY == 2 {
		H = j
		I = k
		L = l
		aQ = n
		J = f
		c = p
		bh = aY
		z = g
		i = q
		bi = aX
		N = o
		bj = r
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	u = aY
	v = g + 8
	goto C
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(du+244)))
	aY = fp
	goto aj
D:
	fr = m.G1
	if fr == 2 {
		goto ak
	}
	an = v
	dw = d
	B = u
	dx = d
	S = j
	O = f
	D = l
	E = n
	F = k
al:
	fF = m.G1
	if fF == 2 {
		goto am
	}
	T = d
an:
	fM = m.G1
	if fM == 0 {
		goto ao
	}
	h = dw
	aZ = dx
ap:
	fP = m.G1
	dz = 0
	if base.B2i32(fP == dz)|base.B2i32(T == dz) != 0 {
		goto aq
	}
	K = aZ
ar:
	gm = m.G1
	if gm|K != 0 {
		goto as
	}
	d6 = B
	d7 = S
	d8 = O
	d9 = D
	ea = E
	ca = 10
at:
	h1 = m.G1
	if h1 == 0 {
		goto au
	}
	cb = j
	cc = k
	cd = l
	ce = n
	cf = f
	bf = ca
	cg = p
	ch = u
	ci = g
	cj = h
	ck = d6
	cl = q
	cm = v
	cn = o
	co = K
	cp = d7
	cq = d8
	cr = d9
	cs = ea
	ct = r
	cu = F
k:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(T == 4) != 0 {
		goto av
	}
aw:
	h4 = m.G1
	if h4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ie = m.G1
	if ie == 1 {
		ab = cv
		ac = cw
		ad = cx
		ae = cy
		af = cz
		ag = cA
		ah = eb
		ai = cB
		aj = cC
		ak = cD
		al = cE
		am = 0
		goto a
	}
	cF = cv
	cG = cw
	cH = cx
	cI = cy
	cJ = cz
	cK = cA
	bg = ed
	X = cB
	cL = cC
	cM = cD
	cN = ec
	cO = cE
	goto E
ak:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 36
	fv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(C)))
	fx = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fC = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(C)+24))
	an = fE
	dw = fB
	B = fw
	dx = fC
	S = fD
	O = fA
	D = fy
	E = fz
	F = fx
	goto al
c:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = aP
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = aI
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 36
	cv = au
	cw = av
	cx = aw
	cy = ax
	cz = ay
	cA = aA
	eb = aB
	cB = aC
	cC = aF
	cD = aG
	ec = aH
	cE = aN
	ed = 0
	goto l
am:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	T = fL
	goto an
ao:
	fN = m.G0
	dy = fN - 16
	m.G0 = dy
	fO = *(*int32)(unsafe.Add(a, _consts[69]))
	h = dy
	aZ = fO
	goto ap
aq:
	bD = 0
	fQ = m.G1
	if fQ == 2 {
		goto ay
	}
	bE = B
	a1 = aZ
	dA = bD
	dB = bD
az:
	fZ = m.G1
	if fZ == 2 {
		goto aA
	}
	dC = bD
aB:
	f6 = m.G1
	if f6 == 0 {
		goto aC
	}
	bG = dA
	bH = dB
aD:
	f8 = m.G1
	dE = 0
	if base.B2i32(f8 == dE)|base.B2i32(dC == dE) != 0 {
		goto aE
	}
	dG = a1
aF:
	gb = m.G1
	if gb == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gl = m.G1
	if gl == 1 {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = an
		aA = p
		aB = u
		aC = g
		aD = h
		aE = B
		aF = q
		aG = v
		aH = o
		aI = aZ
		aJ = S
		aK = O
		aL = D
		aM = E
		aN = r
		aO = F
		aP = 0
		goto c
	}
	K = dH
	goto ar
ay:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	fW = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	bE = fV
	a1 = fW
	dA = fY
	dB = fX
	goto az
aH:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = dF
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = bE
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = bG
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 16
	dH = 0
	goto m
aA:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	dC = f5
	goto aB
aC:
	f7 = m.G0
	bF = f7 - 16
	m.G0 = bF
	dD = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = dD
	bG = dD
	bH = bF
	goto aD
aE:
	dF = 0
	m.StepsLeft = b - 1
	f9 = Fn8629(m, bG, bE, a1, dF)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto aH
	}
	dG = f9
	goto aF
aG:
	m.G0 = bH + 16
	dH = dG
	goto m
as:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(T == 1) != 0 {
		goto aI
	}
	s = an
aJ:
	hN = m.G1
	if hN == 0 {
		goto aK
	}
	Q = S
aL:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(T == 2) != 0 {
		goto aM
	}
	W = O
aN:
	hS = m.G1
	if hS == 0 {
		goto aO
	}
	b7 = B
	bc = D
	bd = E
aP:
	hU = m.G1
	if hU == 0 {
		goto aQ
	}
	b9 = b7
aR:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(T == 3) != 0 {
		goto aS
	}
aT:
	hX = m.G1
	if hX == 0 {
		goto aU
	}
	d2 = b9
aV:
	hY = m.G1
	if hY != 0 {
		goto aW
	}
	d3 = s + 20
	if bd&1 == 0 {
		goto aX
	}
	at = d3
aY:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = eT
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = eT
	*(*int32)(unsafe.Add(a, uint32(at+20))) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(at+24)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	if h0 != 0 {
		goto aZ
	}
	d4 = 10
a0:
	d5 = d4
a1:
	d6 = d2
	d7 = Q
	d8 = W
	d9 = bc
	ea = bd
	ca = d5
	goto at
aI:
	gp = m.G1
	if gp == 2 {
		goto a2
	}
	dI = d
	bI = d
	bJ = d
	bK = d
	U = d
	bL = S
	bM = F
	bN = D
	bO = E
	bP = O
	bQ = an
a3:
	gF = m.G1
	if gF == 2 {
		goto a4
	}
	a3 = d
a5:
	gM = m.G1
	if gM == 0 {
		goto a6
	}
	a4 = dI
a7:
	gO = m.G1
	dJ = 0
	if base.B2i32(gO == dJ)|base.B2i32(a3 == dJ) != 0 {
		goto a8
	}
	x = bI
a9:
	hp = m.G1
	if hp == 0 {
		goto ba
	}
	V = a4
	ar = bJ
	as = bK
bb:
	hs = m.G1
	if hs == 0 {
		goto bc
	}
	bY = V
	a6 = as
	a7 = U
bd:
	hu = m.G1
	if hu == 0 {
		goto be
	}
	b0 = bY
bf:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(a3 == 1) != 0 {
		goto bg
	}
bh:
	hx = m.G1
	if hx == 0 {
		goto bi
	}
	dW = b0
bj:
	hy = m.G1
	if hy == 0 {
		goto bk
	}
	a9 = dW
	ba = a6
	bb = a7
e:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(a3 == 2) != 0 {
		goto bl
	}
bm:
	hC = m.G1
	if hC == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dY = 1
	hM = m.G1
	if hM == dY {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = an
		aA = p
		aB = u
		aC = g
		aD = h
		aE = B
		aF = q
		aG = v
		aH = o
		aI = K
		aJ = S
		aK = O
		aL = D
		aM = E
		aN = r
		aO = F
		aP = dY
		goto c
	}
	s = dX
	goto aJ
a2:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 44
	gt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(w)))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+24))
	gA = *(*int32)(unsafe.Add(a, uint32(w)+32))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+36))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+40))
	gD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dI = gz
	bI = gE
	bJ = gA
	bK = gB
	U = gC
	bL = gu
	bM = gD
	bN = gv
	bO = gw
	bP = gx
	bQ = gy
	goto a3
f:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = b6
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bL
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = b1
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = b2
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = b3
	*(*int32)(unsafe.Add(a, uint32(y)+36)) = b4
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = b5
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 44
	dX = 0
	goto n
a4:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	a3 = gL
	goto a5
a6:
	gN = *(*int32)(unsafe.Add(a, _consts[70]))
	a4 = gN
	goto a7
a8:
	bR = 0
	gP = m.G1
	if gP == 2 {
		goto bo
	}
	bS = a4
	bT = 28
	a5 = 18079900
	dK = bR
	dL = bR
bp:
	gZ = m.G1
	if gZ == 2 {
		goto bq
	}
	dM = bR
br:
	g6 = m.G1
	if g6 == 0 {
		goto bs
	}
	bV = dK
	bW = dL
bt:
	hb = m.G1
	dO = 0
	if base.B2i32(hb == dO)|base.B2i32(dM == dO) != 0 {
		goto bu
	}
	dP = a5
bv:
	he = m.G1
	if he == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ho = m.G1
	if ho == 1 {
		b1 = a4
		b2 = bI
		b3 = bJ
		b4 = bK
		b5 = U
		b6 = 0
		goto f
	}
	x = dQ
	goto a9
bo:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 20
	gT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(ao)))
	gV = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	bS = gU
	bT = gV
	a5 = gW
	dK = gY
	dL = gX
	goto bp
bx:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bS
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bV
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	dQ = 0
	goto o
bq:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	dM = g5
	goto br
bs:
	g7 = m.G0
	bU = g7 - 16
	m.G0 = bU
	dN = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = dN
	g8 = *(*int32)(unsafe.Add(a, uint32(dN+28)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+12)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+328)))
	bV = ha
	bW = bU
	goto bt
bu:
	m.StepsLeft = b - 1
	hc = Fn4468(m, bV, bS, bT, a5)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bx
	}
	dP = hc
	goto bv
bw:
	m.G0 = bW + 16
	dQ = dP
	goto o
ba:
	bX = x + 20
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	dR = hq & 1
	if dR == 0 {
		goto by
	}
	aq = bX
bz:
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(aq))) = dh
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(aq+24))) = dS
	V = base.B2i32(x == dS)
	ar = bX
	as = dR
	goto bb
by:
	hr = *(*int32)(unsafe.Add(a, uint32(bX)))
	aq = hr
	goto bz
bc:
	if V != 0 {
		a9 = V
		ba = as
		bb = U
		goto e
	}
	if x&3 != 0 {
		a9 = V
		ba = as
		bb = U
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(x)))
	if ht&31 != 12 {
		a9 = V
		ba = as
		bb = U
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	dU = dT & -2
	bY = dU
	a6 = dU
	a7 = dT
	goto bd
be:
	a8 = bY
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 18079900 {
		dW = a8
		goto bj
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a8+52)))
	if bZ != 0 {
		a8 = bZ
		goto bA
	}
	b0 = bZ
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4013(m, a6, 18079900)
	a = m.M
	b = m.StepsLeft
	dV = 1
	hw = m.G1
	if hw == dV {
		b1 = b0
		b2 = x
		b3 = ar
		b4 = a6
		b5 = a7
		b6 = dV
		goto f
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	if a7&1 == 0 {
		goto bB
	}
	P = ar
bC:
	*(*int32)(unsafe.Add(a, uint32(P))) = bL
	*(*int32)(unsafe.Add(a, uint32(P+20))) = bQ
	*(*int32)(unsafe.Add(a, uint32(P+16))) = bP
	*(*int32)(unsafe.Add(a, uint32(P+12))) = bO
	*(*int32)(unsafe.Add(a, uint32(P+8))) = bN
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bM
	dX = x
	goto n
bB:
	hz = *(*int32)(unsafe.Add(a, uint32(ar)))
	P = hz
	goto bC
bl:
	m.StepsLeft = b - 1
	Fn4014(m, x, 16841757)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		b1 = a9
		b2 = x
		b3 = ar
		b4 = ba
		b5 = bb
		b6 = 2
		goto f
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	hO = *(*int32)(unsafe.Add(a, _consts[69]))
	Q = hO
	goto aL
aM:
	dZ = 1
	m.StepsLeft = b - 1
	hQ = Fn8619(m, B, Q, dZ, h)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == dZ {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = s
		aA = p
		aB = u
		aC = g
		aD = h
		aE = B
		aF = q
		aG = v
		aH = o
		aI = K
		aJ = Q
		aK = O
		aL = D
		aM = E
		aN = r
		aO = F
		aP = 2
		goto c
	}
	W = hQ
	goto aN
aO:
	if s&3 != 0 {
		cb = j
		cc = k
		cd = l
		ce = n
		cf = f
		bf = s
		cg = p
		ch = u
		ci = g
		cj = h
		ck = B
		cl = q
		cm = v
		cn = o
		co = K
		cp = Q
		cq = W
		cr = D
		cs = E
		ct = r
		cu = F
		goto k
	}
	hT = *(*int32)(unsafe.Add(a, uint32(s)))
	if hT&31 != 12 {
		cb = j
		cc = k
		cd = l
		ce = n
		cf = f
		bf = s
		cg = p
		ch = u
		ci = g
		cj = h
		ck = B
		cl = q
		cm = v
		cn = o
		co = K
		cp = Q
		cq = W
		cr = D
		cs = E
		ct = r
		cu = F
		goto k
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	d1 = d0 & -2
	b7 = d1
	bc = d1
	bd = d0
	goto aP
aQ:
	be = b7
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 18079900 {
		d2 = be
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(be+52)))
	if b8 != 0 {
		be = b8
		goto bD
	}
	b9 = b8
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn4013(m, bc, 18079900)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		au = j
		av = k
		aw = l
		ax = n
		ay = f
		az = s
		aA = p
		aB = u
		aC = g
		aD = h
		aE = b9
		aF = q
		aG = v
		aH = o
		aI = K
		aJ = Q
		aK = W
		aL = bc
		aM = bd
		aN = r
		aO = F
		aP = 3
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	d5 = s
	goto a1
aX:
	hZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	at = hZ
	goto aY
aZ:
	d4 = W
	goto a0
au:
	m.G0 = h + 16
	cv = j
	cw = k
	cx = l
	cy = n
	cz = f
	cA = p
	eb = u
	cB = g
	cC = q
	cD = v
	ec = o
	cE = r
	ed = ca
	goto l
av:
	m.StepsLeft = b - 1
	Fn4014(m, bf, 16841757)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		au = cb
		av = cc
		aw = cd
		ax = ce
		ay = cf
		az = bf
		aA = cg
		aB = ch
		aC = ci
		aD = cj
		aE = ck
		aF = cl
		aG = cm
		aH = cn
		aI = co
		aJ = cp
		aK = cq
		aL = cr
		aM = cs
		aN = ct
		aO = cu
		aP = 4
		goto c
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ih = base.B2i32(bg == 10)
	if bg == 10 {
		H = cF
		I = cG
		L = cH
		aQ = cI
		J = cJ
		c = cK
		bh = ih
		z = X
		i = cL
		bi = cM
		N = cN
		bj = cO
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, _consts[27])) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(X)+8))
	df = ij
	dg = X
	goto i
G:
	ee = 0
	il = base.B2i32(L == -1)
	if L == -1 {
		goto bE
	}
	ef = L
bF:
	if L == -1 {
		goto bG
	}
	eg = aQ
bH:
	bk = ef
	aR = eg
	bl = ee
	Y = il
	R = z + 8
	goto H
bE:
	ef = ee
	goto bF
bG:
	eg = c
	goto bH
I:
	m.StepsLeft = b - 1
	in = Fn8087(m, c, R, bk, aR, J)
	a = m.M
	b = m.StepsLeft
	eh = 1
	io = m.G1
	if io == eh {
		ab = H
		ac = I
		ad = bk
		ae = aR
		af = J
		ag = c
		ah = bl
		ai = z
		aj = i
		ak = Y
		al = R
		am = eh
		goto a
	}
	cP = in
	goto J
K:
	if cP != 0 {
		ei = c + 24
		cQ = *(*int32)(unsafe.Add(a, uint32(ei)))
		*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[71]))) = 0
		bm = cQ + 112
		Z = ei
		bn = cQ
		goto L
	}
	cV = H
	bq = I
	aT = 0
	cW = aR
	cX = c
	aU = bl
	goto h
M:
	ir = m.G1
	if ir == 2 {
		goto bI
	}
	e = bm
	ek = 0
bJ:
	iy = m.G0
	iz = m.G1
	if iz != 0 {
		goto bK
	}
	cR = iy
bL:
	iA = m.G1
	iB = m.G1
	if iB == 2 {
		goto bM
	}
	el = 0
bN:
	if base.B2i32(iA == 0)|base.B2i32(el == 0) != 0 {
		goto bO
	}
	en = e
bP:
	iL = m.G1
	if iL == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iV = m.G1
	if iV == 1 {
		ab = H
		ac = I
		ad = bm
		ae = Z
		af = J
		ag = c
		ah = bn
		ai = z
		aj = i
		ak = Y
		al = R
		am = 2
		goto a
	}
	eq = ep
	goto N
bR:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = 0
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = e
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = cR
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 8
	ep = 0
	goto p
bI:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 8
	iv = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(ej)))
	ix = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	e = iw
	ek = ix
	goto bJ
bK:
	cR = ek
	goto bL
bM:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 4
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	el = iH
	goto bN
bO:
	iI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	switch iI {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	case 3:
		goto bU
	}
	m.StepsLeft = b - 1
	Fn9747(m, 16981797, 16908525, 108, 16851499)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	iK = m.G1
	if iK == 1 {
		goto bR
	}
	en = cS
	goto bP
bS:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = e
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 24584
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 8
	*(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[76])) = e
	m.StepsLeft = b - 1
	Fn9856(m, e)
	a = m.M
	b = m.StepsLeft
	cS = -1
	goto g
bU:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	cS = iJ
	goto g
bT:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = 2
	em = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = em
	cS = em
	goto g
bQ:
	m.G0 = cR
	ep = en
	goto p
O:
	iX = *(*int32)(unsafe.Add(a, uint32(Z)))
	er = iX + 104
	iY = m.G0
	*(*int32)(unsafe.Add(a, uint32(er))) = iY - 4
	cT = er
	goto P
Q:
	m.StepsLeft = b - 1
	i0 = m.T0[H].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		ab = H
		ac = I
		ad = cT
		ae = Z
		af = J
		ag = c
		ah = bn
		ai = z
		aj = i
		ak = Y
		al = R
		am = 3
		goto a
	}
	cU = i0
	goto R
S:
	es = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c+192))) = 0
	et = *(*int32)(unsafe.Add(a, uint32(Z)))
	bo = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eu = bo + 228
	i3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if et != i3 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(eu))) = et
	i4 = *(*int32)(unsafe.Add(a, uint32(bo+244)))
	if i4 != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(c+168))) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ew = i7 + 172
	i8 = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = i8 - 1
	bp = c + 160
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	i9 = base.B2i32(aS&3 != 1)
	if aS&3 != 1 {
		cV = i9
		bq = bo
		aT = es
		cW = aS
		cX = bp
		aU = cU
		goto h
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	ex = ja&3 | aS&252
	*(*uint8)(unsafe.Add(a, uint32(bp))) = uint8(ex)
	ey = ex
	ez = bo
	eA = es
	eB = aS
	eC = bp
	goto T
bV:
	*(*int32)(unsafe.Add(a, uint32(c+164))) = 0
	goto bW
bX:
	i5 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ev = i5 + 16
	i6 = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = i6 | 4
	goto bY
U:
	cY = cV
	goto V
W:
	if cY != 0 {
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(i+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(cZ+180)))
	c0 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if c0&8192 != 0 {
		goto bZ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(eD+12)))
	eE = jd
b0:
	if eE == 0 {
		goto b1
	}
	eH = cZ + 160
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(eH))))
	jg = jf & 127
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(jg)
	c1 = i + 16
	jh = *(*int32)(unsafe.Add(a, uint32(c1)))
	eI = jh | 2
	*(*int32)(unsafe.Add(a, uint32(c1))) = eI
	eJ = eI
	eK = c1
b2:
	c2 = eJ
	aa = cZ
	c3 = c0
	c4 = eK
	goto X
bZ:
	eE = int32(uint32(c0)>>15) & 127
	goto b0
b1:
	je = *(*int32)(unsafe.Add(a, uint32(i+16)))
	eF = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eG = je & (eF ^ -1)
	if eG != 0 {
		eJ = eG
		eK = eF
		goto b2
	}
	goto b
Y:
	eL = 1
	m.StepsLeft = b - 1
	jj = Fn8007(m, aa, eL)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == eL {
		ab = c2
		ac = bq
		ad = aT
		ae = aa
		af = c3
		ag = c4
		ah = aU
		ai = z
		aj = i
		ak = Y
		al = R
		am = 4
		goto a
	}
	c5 = jj
	goto Z
aa:
	if c5 == 0 {
		goto b3
	}
b4:
	jo = *(*int32)(unsafe.Add(a, uint32(aa+248)))
	if jo != 0 {
		goto b5
	}
	jp = *(*int32)(unsafe.Add(a, uint32(aa+244)))
	c6 = jp
b6:
	if c6 == 2 {
		goto b
	}
	c7 = c6
	goto ab
b3:
	jm = *(*int32)(unsafe.Add(a, uint32(i+16)))
	jn = *(*int32)(unsafe.Add(a, uint32(i+20)))
	if jm&(jn^-1)&10 == 0 {
		goto b
	}
	goto b4
b5:
	c6 = 2
	goto b6
ac:
	br = 0
	jr = m.G1
	if jr == 2 {
		goto b7
	}
	bt = c7
	eM = br
	eN = br
	c8 = br
b8:
	jA = m.G1
	if jA == 2 {
		goto b9
	}
	c9 = br
ca:
	jH = m.G1
	if jH == 0 {
		goto cb
	}
	bu = eM
	aV = eN
cc:
	jK = m.G1
	eP = 0
	if base.B2i32(jK == eP)|base.B2i32(c9 == eP) != 0 {
		goto cd
	}
	db = bu
ce:
	jN = m.G1
	if jN != 0 {
		goto cf
	}
	dc = base.B2i32(db != 10)
cg:
	jO = m.G1
	if jO == 0 {
		goto ch
	}
	dd = db
ci:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c9 == 1) != 0 {
		goto cj
	}
q:
	jT = m.G1
	if jT == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j3 = m.G1
	if j3 == 1 {
		ab = c5
		ac = bq
		ad = aT
		ae = aa
		af = c3
		ag = c7
		ah = aU
		ai = z
		aj = i
		ak = Y
		al = R
		am = 5
		goto a
	}
	goto b
b7:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 16
	jv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bs)))
	jx = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jy = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	bt = jw
	eM = jz
	eN = jx
	c8 = jy
	goto b8
s:
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jV))) = eS
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 4
	jZ = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bt
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = eQ
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = eR
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 16
	goto r
b9:
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD - 4
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	c9 = jG
	goto ca
cb:
	jI = m.G0
	eO = jI - 16
	m.G0 = eO
	jJ = *(*int32)(unsafe.Add(a, _consts[77]))
	bu = jJ
	aV = eO
	goto cc
cd:
	da = 0
	m.StepsLeft = b - 1
	jL = Fn8756(m, bt, bu, da, da)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		eQ = bu
		eR = c8
		eS = da
		goto s
	}
	db = jL
	goto ce
cf:
	dc = c8
	goto cg
ch:
	if dc != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = 1
	jP = *(*int32)(unsafe.Add(a, _consts[78]))
	dd = jP
	goto ci
cj:
	de = 1
	m.StepsLeft = b - 1
	jR = Fn8619(m, bt, dd, de, aV)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == de {
		eQ = dd
		eR = dc
		eS = de
		goto s
	}
	goto q
ck:
	m.G0 = aV + 16
	goto r
ad:
	*(*int32)(unsafe.Add(a, _consts[27])) = aT
	goto ae
af:
	m.G0 = dg + 16
	m.StepsLeft = b
	return df
}
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, fb, fc, fd, fe, ff, u, fg, fh, fi, fj, fk, fl, fm, fn, fo int32
	var fp, fq, fr, fs, d, af, bp, H, cz, cA, cB, cC, cD, cE, Q, R int32
	var S, ft, fu, fv, fw, fx, fy, fz, f, fA, fB, e, bq, cF, cG, cH int32
	var fC, fD, fE, ag, fF, cI, fG, br, cJ, aF, bs, cK, fH, cL, bt, fI int32
	var fJ, cM, fK, bu, c, I, bv, T, U, V, fL, cN, fM, fN, W, fO int32
	var fP, fQ, fR, fS, fT, fU, cO, fV, fW, g, cP, fX, fY, bw, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, cQ, f7, cR, f8, bx, f9, cS, ga, gb, gc int32
	var gd, ge, gf, gg, cT, gh, gi, gj, cU, cV, gk, by, gl, ah, gm, gn int32
	var ai, gp, aj, gq, gr, gs, gt, gu, aG, gv, gw, gx, gy, aH, cW, cX int32
	var cY, gz, gA, gB, gC, gD, gE, gF, cZ, gG, gH, c0, c1, c2, c3, gI int32
	var c4, c5, c6, gJ, gK, gL, bz, c7, bA, bB, bC, c8, c9, bD, gM, da int32
	var gN, gO, gP, gQ, gR, gS, gT, gU, aI, gV, gW, gX, db, gY, bE, gZ int32
	var D, v, g0, ak, aJ, dc, dd, de, x, y, z, al, am, an, E, g1 int32
	var df, aK, X, Y, g2, dg, g3, g4, dh, g5, g6, di, g7, g8, g9, aL int32
	var ha, hb, hc, hd, he, hf, dj, hg, hh, h, dk, hi, hj, bF, hk, hl int32
	var hm, hn, ho, hp, hq, hr, dl, hs, dm, ht, bG, hu, dn, hv, hw, hx int32
	var hy, hz, hA, hB, do, hC, hD, hE, dp, hF, dq, hG, hH, hI, hJ, hK int32
	var bH, hL, hM, hN, bI, hO, hP, Z, dr, ds, dt, du, bJ, hQ, hR, hS int32
	var dv, hT, dw, dx, hU, dy, hV, dz, bK, dA, hW, dB, dC, dD, dE, aM int32
	var bL, J, K, hX, ao, dF, hY, hZ, h0, dG, h1, dH, dI, dJ, dK, aN int32
	var aO, h2, bM, h3, h4, h5, h6, h7, aa, h8, h9, ia, ib, ic, id, bN int32
	var bO, bP, aP, dL, dM, ie, ig, ih, ii, ij, ik, il, dN, im, in, bQ int32
	var dO, bR, bS, io, dP, ip, iq, dQ, ir, is, it, iu, iv, iw, ix, ab int32
	var iy, iz, iA, dR, iB, bT, iC, iD, ac, aQ, dS, dT, iE, dU, aR, dV int32
	var dW, dX, iF, iG, bU, iH, dY, dZ, d0, ap, bV, L, B, iI, d1, iJ int32
	var iK, bW, iL, iM, bX, d2, iN, iO, iP, aq, d3, aS, aT, iQ, aU, iR int32
	var iS, iT, iU, iV, aV, iW, iX, iY, iZ, aW, d4, d5, bY, i0, i1, i2 int32
	var i3, i4, i5, i6, bZ, i7, i8, d6, i9, aX, ar, ja, d7, b0, jb, jc int32
	var aY, jd, b1, je, jf, aZ, jg, b2, jh, ji, d8, d9, jj, ea, eb, ec int32
	var jk, jl, jm, jn, jo, jp, a0, jq, jr, js, ed, jt, b3, ju, as, at int32
	var au, N, jv, ee, ef, eg, b4, eh, ei, jw, ej, ek, el, C, a1, b5 int32
	var F, jx, jy, b6, b7, em, jz, jA, b8, jB, en, eo, ep, b9, a2, jC int32
	var eq, jD, jE, ca, jF, er, a3, jG, cb, jH, jI, av, es, cc, a4, cd int32
	var jJ, a5, jK, jL, jM, jN, jO, a6, jP, jQ, jR, jS, a7, et, eu, ce int32
	var jT, jU, jV, jW, jX, jY, jZ, cf, j0, j1, ev, j2, a8, aw, j3, ew int32
	var cg, j4, j5, a9, j6, ch, j7, j8, ba, j9, ci, ka, kb, ex, ey, kc int32
	var ez, eA, eB, kd, ke, kf, kg, kh, ki, bb, kj, kk, kl, eC, km, eD int32
	var bc, bd, be, kn, ko, eE, eF, eG, eH, O, ax, ay, az, aA, aB, kp int32
	var kq, kr, bf, ks, cj, kt, eI, ck, cl, eJ, ku, aC, kv, kw, bg, kx int32
	var ky, eK, kz, kA, eL, bh, P, ad, kB, eM, kC, bi, kD, kE, kF, kG int32
	var kH, cm, kI, kJ, kK, G, aD, eN, kL, kM, kN, kO, kP, kQ, kR, cn int32
	var kS, ae, kT, kU, eO, eP, eQ, bj, bk, kV, co, eR, kW, eS, kX, kY int32
	var kZ, eT, k0, cp, k1, bl, bm, k2, eU, k3, k4, eV, eW, eX, k5, k6 int32
	var k7, k8, k9, la, cq, lb, lc, ld, le, lf, aE, lg, bn, lh, li, lj int32
	var cr, lk, eY, ll, cs, ct, eZ, e0, e1, e2, e3, cu, cv, lm, e4, ln int32
	var lo, lp, lq, bo, lr, ls, lt, lu, lv, lw, lx, ly, cw, lz, lA, lB int32
	var lC, lD, lE, lF, e5, lG, e6, lH, cx, lI, e7, lJ, lK, lL, lM, lN int32
	var lO, lP, e8, lQ, lR, lS, lT, lU, lV, lW, e9, lX, lY, cy, lZ, l4 int32
	var l5, i, j, k, l, n, o, p, q, r, s, t, l6, l7, l8, l9 int32
	var ma, mb, w, mc, md, me int32
	var fa, mf int64
	A = 0
	fb = m.G1
	if fb == 2 {
		goto t
	}
	d = l0
	af = l1
	bp = l2
	H = l3
	cz = A
	cA = A
	cB = A
	cC = A
	cD = A
	cE = A
	Q = A
	R = A
	S = A
u:
	ft = m.G1
	if ft == 2 {
		goto v
	}
	f = A
w:
	fA = m.G1
	if fA == 0 {
		goto x
	}
	c = cz
	I = cA
	bv = cB
	T = cC
	U = cD
	V = cE
y:
	fL = m.G1
	cN = 0
	if base.B2i32(fL == cN)|base.B2i32(f == cN) != 0 {
		goto z
	}
	W = bv
A:
	fO = m.G1
	if fO == 0 {
		goto B
	}
C:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	by = W
E:
	gl = m.G1
	if gl != 0 {
		goto F
	}
	ah = base.B2i32(by == 0)
G:
	gm = m.G1
	if gm == 0 {
		goto H
	}
	ai = af
I:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	bE = T
K:
	gZ = m.G1
	if gZ == 0 {
		eF = ai
		eG = I
		eH = ah
		O = bE
		ax = U
		ay = V
		az = Q
		aA = R
		aB = S
		goto L
	}
	D = ai
	v = bE
M:
	g0 = m.G1
	if g0 == 0 {
		goto N
	}
	dd = I
	de = ah
	x = Q
	y = R
	z = S
O:
	al = dd
	am = de
	an = U
	E = V
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = m.G1
	if g1 == 0 {
		goto P
	}
	aK = al
	X = am
	Y = an
Q:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	dh = aK
S:
	g5 = m.G1
	if g5 == 0 {
		goto T
	}
	aL = dh
U:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(f == 4) != 0 {
		goto V
	}
	dq = aL
W:
	hG = m.G1
	if hG == 0 {
		goto X
	}
	bH = dq
Y:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	bI = bH
aa:
	hO = m.G1
	if hO == 0 {
		goto ab
	}
	aM = bI
	bL = X
	J = Y
	K = E
ac:
	hX = m.G1
	if hX == 0 {
		goto ad
	}
	aN = aM
	aO = bL
ae:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bT = aN
ag:
	iC = m.G1
	if iC == 0 {
		goto ah
	}
	ap = bT
	bV = aO
	L = J
	B = K
ai:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	bW = bV
ak:
	iL = m.G1
	if iL == 0 {
		goto al
	}
	aS = ap
	aT = bW
am:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	b3 = aS
ao:
	ju = m.G1
	if ju == 0 {
		al = b3
		am = aT
		an = L
		E = B
		goto b
	}
	as = b3
	at = aT
	au = L
	N = B
c:
	jv = m.G1
	if jv == 0 {
		goto ap
	}
	el = D
	C = as
	a1 = at
	b5 = v
	F = au
aq:
	jx = m.G1
	if jx == 0 {
		goto ar
	}
	b9 = el
	a2 = b5
as:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	ca = b9
au:
	jF = m.G1
	if jF == 0 {
		goto av
	}
	cc = ca
	a4 = C
	cd = a2
aw:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
	eD = cc
ay:
	bc = eD
	bd = a4
	be = cd
e:
	kn = m.G1
	if kn == 0 {
		goto az
	}
	eE = be
aA:
	eF = bc
	eG = bd
	eH = a1
	O = eE
	ax = F
	ay = N
	az = x
	aA = y
	aB = z
L:
	kp = m.G1
	if kp == 0 {
		goto aB
	}
	bh = eF
	P = eG
	ad = eH
aC:
	kB = m.G1
	if bh != 0 {
		goto aD
	}
	eM = 1
aE:
	if eM != 0 {
		goto aF
	}
aG:
	lf = m.G1
	if lf != 0 {
		goto aH
	}
	aE = base.B2i32(P&-3 == 0)
aI:
	lg = m.G1
	if lg == 0 {
		goto aJ
	}
	bn = d
aK:
	lh = m.G1
	if base.B2i32(lh == 0)|base.B2i32(f == 12) != 0 {
		goto aL
	}
	cr = bn
aM:
	lk = m.G1
	if lk == 0 {
		e3 = cr
		cu = P
		cv = ad
		goto aN
	}
	eY = cr
aO:
	ll = m.G1
	if ll == 0 {
		goto aP
	}
	e0 = eY
	e1 = P
	e2 = ad
aQ:
	e3 = e0
	cu = e1
	cv = e2
aN:
	lm = m.G1
	if lm == 0 {
		goto aR
	}
	bo = e3
aS:
	lr = m.G1
	if base.B2i32(lr == 0)|base.B2i32(f == 13) != 0 {
		goto aT
	}
aU:
	lW = m.G1
	if lW == 0 {
		goto aV
	}
	e9 = bo
aW:
	lX = m.G1
	if lX == 0 {
		goto aX
	}
	cy = e9
aY:
	lZ = m.G1
	if base.B2i32(lZ == 0)|base.B2i32(f == 14) != 0 {
		goto aZ
	}
a0:
	l5 = m.G1
	if l5 == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 52
	ff = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(u)))
	fh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(u)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(u)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(u)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(u)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(u)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(u)+40))
	fq = *(*int32)(unsafe.Add(a, uint32(u)+44))
	fr = *(*int32)(unsafe.Add(a, uint32(u)+48))
	fs = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = fg
	af = fs
	bp = fh
	H = fi
	cz = fj
	cA = fk
	cB = fl
	cC = fm
	cD = fn
	cE = fo
	Q = fp
	R = fq
	S = fr
	goto u
a:
	l6 = m.G2
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = t
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma + 4
	mb = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+48)) = s
	mc = m.G2
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	*(*int32)(unsafe.Add(a, uint32(mc))) = me + 52
	m.StepsLeft = b
	return 0
v:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	f = fz
	goto w
x:
	fB = m.G0
	e = fB - 12400
	m.G0 = e
	bq = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))) = bq
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bq
	cF = *(*int32)(unsafe.Add(a, uint32(bq+28)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = 10
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = cG
	cH = cF + 136
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	*(*uint8)(unsafe.Add(a, uint32(e)+55)) = uint8(fC)
	*(*uint8)(unsafe.Add(a, uint32(cH))) = uint8(cG)
	fD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 2
	fE = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = fE
	ag = d + 132
	fF = *(*int32)(unsafe.Add(a, _consts[30]))
	fa = *(*int64)(unsafe.Add(a, uint32(fF+192)))
	cI = d + 152
	mf = *(*int64)(unsafe.Add(a, uint32(cI)))
	if fa == mf {
		goto a2
	}
	*(*int64)(unsafe.Add(a, uint32(cI))) = fa
	*(*int32)(unsafe.Add(a, uint32(d+136))) = ag
	br = ag
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ag
	cJ = e + 32
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = br
	*(*int32)(unsafe.Add(a, uint32(br+4))) = cJ
	aF = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 10
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bs
	cK = 12
	fH = *(*int32)(unsafe.Add(a, uint32(aF+cK)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fH
	cL = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(cL+16)))
	fI = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cL+cK)))
	cM = base.B2i32(fI != fJ)
	if cM == bs {
		goto a4
	}
	bu = bs
a5:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bu
	c = e
	I = aF
	bv = bu
	T = fD
	U = cM
	V = bt
	goto y
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(ag)))
	br = fG
	goto a3
a4:
	fK = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	bu = fK
	goto a5
z:
	m.StepsLeft = b - 1
	fM = Fn4586(m, 24600)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = d
		j = af
		k = I
		l = bv
		n = T
		o = U
		p = V
		q = Q
		r = R
		s = S
		t = 0
		goto a
	}
	W = fM
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[72]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	goto C
D:
	fQ = m.G1
	if fQ == 2 {
		goto a6
	}
	g = W
	cP = 0
a7:
	fX = m.G0
	fY = m.G1
	if fY != 0 {
		goto a8
	}
	bw = fX
a9:
	fZ = m.G1
	f0 = m.G1
	if f0 == 2 {
		goto ba
	}
	cQ = 0
bb:
	if base.B2i32(fZ == 0)|base.B2i32(cQ == 0) != 0 {
		goto bc
	}
	cS = g
bd:
	ga = m.G1
	if ga == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cV = 1
	gk = m.G1
	if gk == cV {
		i = d
		j = af
		k = I
		l = W
		n = T
		o = U
		p = V
		q = Q
		r = R
		s = S
		t = cV
		goto a
	}
	by = cU
	goto E
bf:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = 0
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = g
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = bw
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	cU = 0
	goto j
a6:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 8
	fU = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(cO)))
	fW = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	g = fV
	cP = fW
	goto a7
a8:
	bw = cP
	goto a9
ba:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cQ = f6
	goto bb
bc:
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	switch f7 {
	case 0:
		goto bg
	case 1:
		goto bh
	default:
	case 3:
		goto bi
	}
	m.StepsLeft = b - 1
	Fn9747(m, 16981797, 16908525, 108, 16851499)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f9 = m.G1
	if f9 == 1 {
		goto bf
	}
	cS = bx
	goto bd
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))) = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = g
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 24584
	*(*int32)(unsafe.Add(a, uint32(g))) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[76])) = g
	m.StepsLeft = b - 1
	Fn9856(m, g)
	a = m.M
	b = m.StepsLeft
	bx = -1
	goto f
bi:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75])))
	bx = f8
	goto f
bh:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = 2
	cR = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = cR
	bx = cR
	goto f
be:
	m.G0 = bw
	cU = cS
	goto j
F:
	ah = by
	goto G
H:
	if ah != 0 {
		D = af
		v = T
		goto M
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ai = gn
	goto I
J:
	aj = 0
	gq = m.G1
	if gq == 2 {
		goto bj
	}
	aH = ai
	cW = aj
	cX = aj
	cY = aj
bk:
	gz = m.G1
	if gz == 2 {
		goto bl
	}
	cZ = aj
bm:
	gG = m.G1
	gH = m.G1
	if gH != 0 {
		goto bn
	}
	c0 = 12
	c1 = *(*int32)(unsafe.Add(a, uint32(aH+c0)))
	c2 = 16
	c3 = c1 + c2
	gI = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aH+28)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+c2)))
	gJ = *(*int32)(unsafe.Add(a, uint32(c6+44)))
	gK = *(*int32)(unsafe.Add(a, uint32(c5+c0)))
	if gJ == gK {
		goto bo
	}
	bz = c4
bp:
	c7 = *(*int32)(unsafe.Add(a, uint32(c1+20)))
	bA = gI
	bB = c7
	bC = bz
	c8 = base.B2i32(bz == c7)
bq:
	if c8 != 0 {
		goto br
	}
	c9 = 1
bs:
	bD = 0
	gM = m.G1
	if base.B2i32(gM == bD)|base.B2i32(cZ == bD) != 0 {
		goto bt
	}
	da = bD
bu:
	if da != 0 {
		goto bv
	}
bw:
	gO = m.G1
	if gO == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gY = m.G1
	if gY == 1 {
		i = d
		j = ai
		k = I
		l = ah
		n = T
		o = U
		p = V
		q = Q
		r = R
		s = S
		t = 2
		goto a
	}
	bE = db
	goto K
bj:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 16
	gu = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(aG)))
	gw = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = gv
	cW = gy
	cX = gw
	cY = gx
	goto bk
by:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bC
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bA
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 16
	db = 0
	goto k
bl:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cZ = gF
	goto bm
bn:
	bA = cW
	bB = cX
	bC = cY
	c8 = aj
	goto bq
bo:
	gL = *(*int32)(unsafe.Add(a, uint32(c6+48)))
	bz = gL
	goto bp
br:
	c9 = gG
	goto bs
bt:
	da = c9
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn9086(m, bB, bC)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		goto by
	}
	goto bw
bx:
	db = bA
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = c + 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	aJ = base.B2i32(v < ak)
	dc = base.B2i32(H&1 == ak)
	dd = aJ
	de = dc
	x = dc | aJ
	y = aJ | base.B2i32(H&512 == ak)
	z = base.B2i32(H&2 == ak) | aJ
	goto O
P:
	df = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aK = df
	X = c + 8300
	Y = df
	goto Q
R:
	dg = 0
	m.StepsLeft = b - 1
	g3 = Fn8087(m, aK, X, dg, Y, dg)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		i = d
		j = D
		k = aK
		l = X
		n = v
		o = Y
		p = E
		q = x
		r = y
		s = z
		t = 3
		goto a
	}
	dh = g3
	goto S
T:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	di = 24
	g7 = *(*int32)(unsafe.Add(a, uint32(g6+di)))
	*(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[71]))) = 0
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+di)))
	aL = g9 + 112
	goto U
V:
	hb = m.G1
	if hb == 2 {
		goto bz
	}
	h = aL
	dk = 0
bA:
	hi = m.G0
	hj = m.G1
	if hj != 0 {
		goto bB
	}
	bF = hi
bC:
	hk = m.G1
	hl = m.G1
	if hl == 2 {
		goto bD
	}
	dl = 0
bE:
	if base.B2i32(hk == 0)|base.B2i32(dl == 0) != 0 {
		goto bF
	}
	dn = h
bG:
	hv = m.G1
	if hv == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hF = m.G1
	if hF == 1 {
		i = d
		j = D
		k = aL
		l = X
		n = v
		o = Y
		p = E
		q = x
		r = y
		s = z
		t = 4
		goto a
	}
	dq = dp
	goto W
bI:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = 0
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 4
	hB = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(do))) = h
	*(*int32)(unsafe.Add(a, uint32(do)+4)) = bF
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 8
	dp = 0
	goto l
bz:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 8
	hf = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(dj)))
	hh = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	h = hg
	dk = hh
	goto bA
bB:
	bF = dk
	goto bC
bD:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 4
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	dl = hr
	goto bE
bF:
	hs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
	switch hs {
	case 0:
		goto bJ
	case 1:
		goto bK
	default:
	case 3:
		goto bL
	}
	m.StepsLeft = b - 1
	Fn9747(m, 16981797, 16908525, 108, 16851499)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	hu = m.G1
	if hu == 1 {
		goto bI
	}
	dn = bG
	goto bG
bJ:
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73]))) = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = h
	*(*int32)(unsafe.Add(a, uint32(h+4))) = h + 24584
	*(*int32)(unsafe.Add(a, uint32(h))) = h + 8
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[75]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[76])) = h
	m.StepsLeft = b - 1
	Fn9856(m, h)
	a = m.M
	b = m.StepsLeft
	bG = -1
	goto g
bL:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = 2
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	ht = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[75])))
	bG = ht
	goto g
bK:
	m.StepsLeft = b - 1
	Fn9857(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72]))) = 2
	dm = 0
	*(*int32)(unsafe.Add(a, _consts[74])) = dm
	bG = dm
	goto g
bH:
	m.G0 = bF
	dp = dn
	goto l
X:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+24)))
	hJ = m.G0
	*(*int32)(unsafe.Add(a, uint32(hI+104))) = hJ - 4
	hK = 18889204
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	bH = hK
	goto Y
Z:
	m.StepsLeft = b - 1
	hM = m.T0[D].(func(*base.Module, int32) int32)(m, bp)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		i = d
		j = D
		k = bH
		l = X
		n = v
		o = Y
		p = E
		q = x
		r = y
		s = z
		t = 5
		goto a
	}
	bI = hM
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bI
	hP = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = hP
	Z = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(Z+192))) = 0
	dr = Z + 24
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = Z + 12
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bJ = du + 228
	hQ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if ds != hQ {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ds
	hR = *(*int32)(unsafe.Add(a, uint32(du+244)))
	if hR != 0 {
		goto bO
	}
	dx = bJ
bP:
	*(*int32)(unsafe.Add(a, uint32(Z+168))) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(dt)))
	dy = hU + 172
	hV = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = hV - 1
	dz = Z + 160
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(dz))))
	dA = base.B2i32(bK&3 != 1)
	if dA == 0 {
		goto bQ
	}
	dD = bK
	dE = dA
bR:
	aM = base.B2i32(H == 0)
	bL = dD
	J = dE
	K = dx
	goto ac
bM:
	*(*int32)(unsafe.Add(a, uint32(Z+164))) = 0
	goto bN
bO:
	hS = *(*int32)(unsafe.Add(a, uint32(dr)))
	dv = hS + 16
	hT = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = hT | 4
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	dx = dw
	goto bP
bQ:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))))
	dB = hW & 3
	dC = dB | bK&252
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(dC)
	dD = dC
	dE = dB
	goto bR
ad:
	if aM != 0 {
		as = aM
		at = bL
		au = J
		N = K
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	hY = base.B2i32(dF != -1)
	if dF != -1 {
		as = hY
		at = ao
		au = J
		N = K
		goto c
	}
	hZ = base.B2i32(ao != 6)
	if ao != 6 {
		as = hZ
		at = ao
		au = J
		N = K
		goto c
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(h0+136))))
	h1 = base.B2i32(dG != 1)
	if dG != 1 {
		as = h1
		at = ao
		au = J
		N = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	if x != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = 1
	dH = c + 8300
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = dH
	if z != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = v
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = 1
	dI = c + 4200
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dI
	if y == 0 {
		goto bW
	}
	dJ = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dJ
	dK = c + 72
	aN = dK
	aO = dK
	goto ae
bS:
	dH = 0
	goto bT
bU:
	dI = 0
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 1
	dJ = c + 100
	goto bX
af:
	bM = 0
	h3 = m.G1
	if h3 == 2 {
		goto bY
	}
	bN = 4414
	bO = aN
	bP = 4415
	aP = aO
	dL = bM
	dM = bM
bZ:
	ie = m.G1
	if ie == 2 {
		goto b0
	}
	dN = bM
b1:
	im = m.G1
	if im == 0 {
		goto b2
	}
	bR = dL
	bS = dM
b3:
	io = m.G1
	dP = 0
	if base.B2i32(io == dP)|base.B2i32(dN == dP) != 0 {
		goto b4
	}
	dQ = aP
b5:
	ir = m.G1
	if ir == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	iB = m.G1
	if iB == 1 {
		i = d
		j = D
		k = aN
		l = aO
		n = v
		o = J
		p = K
		q = x
		r = y
		s = z
		t = 6
		goto a
	}
	bT = dR
	goto ag
bY:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 24
	h7 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	id = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	bN = h8
	bO = h9
	bP = ia
	aP = ib
	dL = id
	dM = ic
	goto bZ
b7:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + 4
	ix = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bR
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 24
	dR = 0
	goto m
b0:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dN = il
	goto b1
b2:
	in = m.G0
	bQ = in - 16
	m.G0 = bQ
	dO = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = dO
	bR = dO
	bS = bQ
	goto b3
b4:
	m.StepsLeft = b - 1
	ip = Fn4143(m, bR, bN, bO, bP, aP)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		goto b7
	}
	dQ = ip
	goto b5
b6:
	m.G0 = bS + 16
	dR = dQ
	goto m
ah:
	if bT == -1 {
		goto b8
	}
b9:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	dS = *(*int32)(unsafe.Add(a, uint32(aQ+180)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if dT&8192 != 0 {
		goto ca
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	dU = iE
cb:
	if dU == 0 {
		goto cc
	}
	dX = aQ + 160
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	iG = iF & 127
	*(*uint8)(unsafe.Add(a, uint32(dX))) = uint8(iG)
	bU = ac + 16
	iH = *(*int32)(unsafe.Add(a, uint32(bU)))
	dY = iH | 2
	*(*int32)(unsafe.Add(a, uint32(bU))) = dY
	dZ = bU
	d0 = dY
cd:
	ap = ac
	bV = dZ
	L = d0
	B = aQ
	goto ai
b8:
	iD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, _consts[27])) = iD
	goto b9
ca:
	dU = int32(uint32(dT)>>15) & 127
	goto cb
cc:
	aR = *(*int32)(unsafe.Add(a, uint32(ac+16)))
	dV = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	dW = base.B2i32(aR&(dV^-1) == 0)
	if aR&(dV^-1) == 0 {
		al = ac
		am = dW
		an = aR
		E = aQ
		goto b
	}
	dZ = dW
	d0 = aR
	goto cd
aj:
	d1 = 1
	m.StepsLeft = b - 1
	iJ = Fn8007(m, B, d1)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == d1 {
		i = d
		j = D
		k = ap
		l = bV
		n = v
		o = L
		p = B
		q = x
		r = y
		s = z
		t = 7
		goto a
	}
	bW = iJ
	goto ak
al:
	if bW == 0 {
		goto ce
	}
cf:
	iO = *(*int32)(unsafe.Add(a, uint32(B+248)))
	if iO != 0 {
		goto cg
	}
	iP = *(*int32)(unsafe.Add(a, uint32(B+244)))
	aq = iP
ch:
	d3 = base.B2i32(aq == 2)
	if aq == 2 {
		al = aq
		am = d3
		an = L
		E = B
		goto b
	}
	aS = aq
	aT = d3
	goto am
ce:
	iM = *(*int32)(unsafe.Add(a, uint32(ap+20)))
	bX = iM ^ -1
	d2 = *(*int32)(unsafe.Add(a, uint32(ap+16)))
	iN = base.B2i32(bX&d2&10 == 0)
	if bX&d2&10 == 0 {
		al = iN
		am = bX
		an = L
		E = B
		goto b
	}
	goto cf
cg:
	aq = 2
	goto ch
an:
	aU = 0
	iR = m.G1
	if iR == 2 {
		goto ci
	}
	aW = aS
	d4 = aU
	d5 = aU
	bY = aU
cj:
	i0 = m.G1
	if i0 == 2 {
		goto ck
	}
	bZ = aU
cl:
	i7 = m.G1
	if i7 == 0 {
		goto cm
	}
	aX = d4
	ar = d5
cn:
	ja = m.G1
	d7 = 0
	if base.B2i32(ja == d7)|base.B2i32(bZ == d7) != 0 {
		goto co
	}
	aY = aX
cp:
	jd = m.G1
	if jd != 0 {
		goto cq
	}
	b1 = base.B2i32(aY != 10)
cr:
	je = m.G1
	if je == 0 {
		goto cs
	}
	aZ = aY
ct:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(bZ == 1) != 0 {
		goto cu
	}
	d8 = aZ
cv:
	d9 = d8
cw:
	jj = m.G1
	if jj == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	jt = m.G1
	if jt == 1 {
		i = d
		j = D
		k = aS
		l = aT
		n = v
		o = L
		p = B
		q = x
		r = y
		s = z
		t = 8
		goto a
	}
	b3 = ed
	goto ao
ci:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 16
	iV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(aV)))
	iX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = iW
	d4 = iZ
	d5 = iX
	bY = iY
	goto cj
o:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = ec
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = eb
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 16
	ed = 0
	goto n
ck:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	bZ = i6
	goto cl
cm:
	i8 = m.G0
	d6 = i8 - 16
	m.G0 = d6
	i9 = *(*int32)(unsafe.Add(a, _consts[77]))
	aX = i9
	ar = d6
	goto cn
co:
	b0 = 0
	m.StepsLeft = b - 1
	jb = Fn8756(m, aW, aX, b0, b0)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		ea = aX
		eb = bY
		ec = b0
		goto o
	}
	aY = jb
	goto cp
cq:
	b1 = bY
	goto cr
cs:
	if b1 != 0 {
		d9 = aY
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = 1
	jf = *(*int32)(unsafe.Add(a, _consts[78]))
	aZ = jf
	goto ct
cu:
	b2 = 1
	m.StepsLeft = b - 1
	jh = Fn8619(m, aW, aZ, b2, ar)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == b2 {
		ea = aZ
		eb = b1
		ec = b2
		goto o
	}
	d8 = jh
	goto cv
cx:
	m.G0 = ar + 16
	ed = d9
	goto n
ap:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ef = *(*int32)(unsafe.Add(a, uint32(ee+28)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+180)))
	b4 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if b4&8192 != 0 {
		goto cy
	}
	ei = eg + 12
	jw = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = ei
	ek = jw
cz:
	el = ej
	C = ee
	a1 = b4
	b5 = ek
	F = ef
	goto aq
cy:
	eh = int32(uint32(b4) >> 15)
	ej = eh
	ek = eh & 127
	goto cz
ar:
	if b5 == 0 {
		goto cA
	}
	em = F + 160
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	jA = jz & 127
	*(*uint8)(unsafe.Add(a, uint32(em))) = uint8(jA)
	b8 = C + 16
	jB = *(*int32)(unsafe.Add(a, uint32(b8)))
	en = jB | 2
	*(*int32)(unsafe.Add(a, uint32(b8))) = en
	eo = en
	ep = b8
cB:
	b9 = eo
	a2 = ep
	goto as
cA:
	jy = *(*int32)(unsafe.Add(a, uint32(C+16)))
	b6 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	b7 = jy & (b6 ^ -1)
	if b7 != 0 {
		eo = b7
		ep = b6
		goto cB
	}
	bc = b7
	bd = C
	be = b6
	goto e
at:
	eq = 1
	m.StepsLeft = b - 1
	jD = Fn8007(m, F, eq)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == eq {
		i = d
		j = b9
		k = C
		l = a1
		n = a2
		o = F
		p = N
		q = x
		r = y
		s = z
		t = 9
		goto a
	}
	ca = jD
	goto au
av:
	if ca == 0 {
		goto cC
	}
	cb = a2
cD:
	jH = *(*int32)(unsafe.Add(a, uint32(F+248)))
	if jH != 0 {
		goto cE
	}
	jI = *(*int32)(unsafe.Add(a, uint32(F+244)))
	av = jI
cF:
	es = base.B2i32(av == 2)
	if av == 2 {
		bc = es
		bd = av
		be = cb
		goto e
	}
	cc = es
	a4 = av
	cd = cb
	goto aw
cC:
	er = *(*int32)(unsafe.Add(a, uint32(C+16)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C+20)))
	jG = base.B2i32(er&(a3^-1)&10 == 0)
	if er&(a3^-1)&10 == 0 {
		bc = jG
		bd = C
		be = a3
		goto e
	}
	cb = a3
	goto cD
cE:
	av = 2
	goto cF
ax:
	a5 = 0
	jK = m.G1
	if jK == 2 {
		goto cG
	}
	a7 = a4
	et = a5
	eu = a5
	ce = a5
cH:
	jT = m.G1
	if jT == 2 {
		goto cI
	}
	cf = a5
cJ:
	j0 = m.G1
	if j0 == 0 {
		goto cK
	}
	a8 = et
	aw = eu
cL:
	j3 = m.G1
	ew = 0
	if base.B2i32(j3 == ew)|base.B2i32(cf == ew) != 0 {
		goto cM
	}
	a9 = a8
cN:
	j6 = m.G1
	if j6 != 0 {
		goto cO
	}
	ch = base.B2i32(a9 != 10)
cP:
	j7 = m.G1
	if j7 == 0 {
		goto cQ
	}
	ba = a9
cR:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(cf == 1) != 0 {
		goto cS
	}
	ex = ba
cT:
	ey = ex
cU:
	kc = m.G1
	if kc == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	km = m.G1
	if km == 1 {
		i = d
		j = cc
		k = a4
		l = a1
		n = cd
		o = F
		p = N
		q = x
		r = y
		s = z
		t = 10
		goto a
	}
	eD = eC
	goto ay
cG:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 16
	jO = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(a6)))
	jQ = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	jS = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = jP
	et = jS
	eu = jQ
	ce = jR
	goto cH
q:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = eB
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ez
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = eA
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 16
	eC = 0
	goto p
cI:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	cf = jZ
	goto cJ
cK:
	j1 = m.G0
	ev = j1 - 16
	m.G0 = ev
	j2 = *(*int32)(unsafe.Add(a, _consts[77]))
	a8 = j2
	aw = ev
	goto cL
cM:
	cg = 0
	m.StepsLeft = b - 1
	j4 = Fn8756(m, a7, a8, cg, cg)
	a = m.M
	b = m.StepsLeft
	j5 = m.G1
	if j5 == 1 {
		ez = a8
		eA = ce
		eB = cg
		goto q
	}
	a9 = j4
	goto cN
cO:
	ch = ce
	goto cP
cQ:
	if ch != 0 {
		ey = a9
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	j8 = *(*int32)(unsafe.Add(a, _consts[78]))
	ba = j8
	goto cR
cS:
	ci = 1
	m.StepsLeft = b - 1
	ka = Fn8619(m, a7, ba, ci, aw)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == ci {
		ez = ba
		eA = ch
		eB = ci
		goto q
	}
	ex = ka
	goto cT
cV:
	m.G0 = aw + 16
	eC = ey
	goto p
az:
	ko = *(*int32)(unsafe.Add(a, uint32(c)))
	eE = ko
	goto aA
aB:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(kq+12))) = kr
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ks = m.G0
	cj = ks - 16
	m.G0 = cj
	if bf == 0 {
		goto h
	}
	kt = *(*int32)(unsafe.Add(a, _consts[30]))
	if kt != 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	Fn9843(m, bf)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = cj + 16
	ky = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eK = *(*int32)(unsafe.Add(a, uint32(ky+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eK
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	*(*uint8)(unsafe.Add(a, uint32(eK+136))) = uint8(kz)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(d+144)))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bh = base.B2i32(eL == 2)
	P = kA
	ad = eL
	goto aC
cW:
	eI = *(*int32)(unsafe.Add(a, _consts[29]))
	if eI == 0 {
		goto cX
	}
	aC = eI
cY:
	if aC == 0 {
		bg = aC
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, _consts[83]))
	if kv != 0 {
		bg = aC
		goto d
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aC+328)))
	m.StepsLeft = b - 1
	Fn4532(m, kw, bf)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	kx = Fn4442(m, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4532(m, kx, bf)
	a = m.M
	b = m.StepsLeft
	goto h
cX:
	ck = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = ck
	cl = 0
	if ck == cl {
		bg = cl
		goto d
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	if eJ == 0 {
		bg = cl
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	aC = ku
	goto cY
aD:
	eM = kB
	goto aE
aF:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(f == 11) != 0 {
		goto cZ
	}
c0:
	goto aG
cZ:
	bi = 0
	kD = m.G1
	if kD == 2 {
		goto c1
	}
	G = ad
	aD = bi
	eN = bi
c2:
	kL = m.G1
	if kL == 2 {
		goto c3
	}
	cn = bi
c4:
	kS = m.G1
	if kS != 0 {
		goto c5
	}
	ae = base.B2i32(G == 0)
c6:
	kT = m.G1
	if kT == 0 {
		goto c7
	}
	eQ = bi
	bj = aD
	bk = ae
c8:
	kV = m.G1
	if kV == 0 {
		goto c9
	}
da:
	kW = m.G1
	eS = 0
	if base.B2i32(kW == eS)|base.B2i32(cn == eS) != 0 {
		goto db
	}
dc:
	kY = m.G1
	if kY == 0 {
		goto dd
	}
de:
	kZ = m.G1
	if kZ == 0 {
		goto df
	}
	bl = bj
	bm = bk
i:
	k2 = m.G1
	if base.B2i32(k2 == 0)|base.B2i32(cn == 1) != 0 {
		goto dg
	}
dh:
	k4 = m.G1
	if k4 == 0 {
		goto di
	}
r:
	le = m.G1
	if le == 1 {
		i = d
		j = bh
		k = P
		l = ad
		n = O
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = 11
		goto a
	}
	goto c0
c1:
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG - 12
	kH = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(kH)))
	kI = *(*int32)(unsafe.Add(a, uint32(cm)))
	kJ = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	G = kI
	aD = kK
	eN = kJ
	goto c2
s:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = eX
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = G
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = eV
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 12
	goto r
c3:
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO - 4
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	cn = kR
	goto c4
c5:
	ae = eN
	goto c6
c7:
	if ae != 0 {
		bl = aD
		bm = ae
		goto i
	}
	if G&3 != 0 {
		bl = aD
		bm = ae
		goto i
	}
	kU = *(*int32)(unsafe.Add(a, uint32(G)))
	if kU&31 != 12 {
		bl = aD
		bm = ae
		goto i
	}
	eO = *(*int32)(unsafe.Add(a, uint32(G+16)))
	eP = eO & -2
	eQ = eP
	bj = eO
	bk = eP
	goto c8
c9:
	co = eQ
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co == 18079836 {
		goto de
	}
	eR = *(*int32)(unsafe.Add(a, uint32(co+52)))
	if eR != 0 {
		co = eR
		goto dj
	}
	goto da
db:
	m.StepsLeft = b - 1
	Fn4013(m, bk, 18079836)
	a = m.M
	b = m.StepsLeft
	kX = m.G1
	if kX == 1 {
		eV = bj
		eW = bk
		eX = 0
		goto s
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	eT = G + 20
	if bj&1 == 0 {
		goto dk
	}
	cp = eT
dl:
	*(*int64)(unsafe.Add(a, uint32(cp))) = 8589934594
	k1 = 0
	*(*uint8)(unsafe.Add(a, uint32(cp+8))) = uint8(k1)
	goto r
dk:
	k0 = *(*int32)(unsafe.Add(a, uint32(eT)))
	cp = k0
	goto dl
dg:
	m.StepsLeft = b - 1
	Fn4014(m, G, 16796625)
	a = m.M
	b = m.StepsLeft
	eU = 1
	k3 = m.G1
	if k3 == eU {
		eV = bl
		eW = bm
		eX = eU
		goto s
	}
	goto dh
di:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aE = bh
	goto aI
aJ:
	if aE != 0 {
		eY = d
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = c + 32
	bn = c + 8300
	goto aK
aL:
	m.StepsLeft = b - 1
	li = Fn8027(m, P, 4413, bn)
	a = m.M
	b = m.StepsLeft
	lj = m.G1
	if lj == 1 {
		i = bn
		j = aE
		k = P
		l = ad
		n = O
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = 12
		goto a
	}
	cr = li
	goto aM
aP:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	eZ = ct + 4
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cs
	e0 = eZ
	e1 = cs
	e2 = ct
	goto aQ
aR:
	if O != 0 {
		lq = *(*int32)(unsafe.Add(a, uint32(c)+68))
		bo = lq
		goto aS
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ln = base.B2i32(e4 == 73)
	if e4 == 73 {
		e9 = ln
		goto aW
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, _consts[27])) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.G0 = c + 12400
	m.StepsLeft = b
	return lp
aT:
	ls = m.G1
	if ls == 2 {
		goto dm
	}
	cw = bo
dn:
	lz = m.G1
	if lz == 2 {
		goto do
	}
	e5 = 0
dp:
	lG = m.G1
	if lG == 0 {
		goto dq
	}
	cx = cw
dr:
	lI = m.G1
	e7 = 0
	if base.B2i32(lI == e7)|base.B2i32(e5 == e7) != 0 {
		goto ds
	}
dt:
	lK = m.G1
	if lK == 0 {
		goto du
	}
dv:
	lV = m.G1
	if lV == 1 {
		i = bo
		j = aE
		k = cu
		l = cv
		n = O
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = 13
		goto a
	}
	goto aU
dm:
	lt = m.G2
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lv - 4
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	cw = ly
	goto dn
dw:
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = 0
	lN = m.G2
	lO = m.G2
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	e8 = 4
	*(*int32)(unsafe.Add(a, uint32(lN))) = lP + e8
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = cx
	lS = m.G2
	lT = m.G2
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lU + e8
	goto dv
do:
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC - 4
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	e5 = lF
	goto dp
dq:
	e6 = *(*int32)(unsafe.Add(a, uint32(cw+12)))
	*(*int32)(unsafe.Add(a, uint32(e6+16))) = O
	lH = *(*int32)(unsafe.Add(a, uint32(e6+8)))
	cx = lH
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn9655(m, cx)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
		goto dw
	}
	goto dt
du:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	lY = *(*int32)(unsafe.Add(a, _consts[45]))
	cy = lY
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3987(m, cy, 16983361, 0)
	a = m.M
	b = m.StepsLeft
	l4 = m.G1
	if l4 == 1 {
		i = cy
		j = aE
		k = cu
		l = cv
		n = O
		o = ax
		p = ay
		q = az
		r = aA
		s = aB
		t = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8282(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aL, f8, f9, ga, gb, gc, ag, gd, ge, gf, gg, gh, gi, d, p, dx int32
	var dy, dz, o, gj, gk, gl, gm, gn, gp, gq, e, gr, gs, dA, dB, U int32
	var b, aM, gt, dC, a6, gu, dD, dE, gv, gw, aN, gx, gy, dF, gz, a7 int32
	var gA, dG, dH, a8, a9, gB, gC, gD, ba, V, gE, gF, gG, bb, gH, gI int32
	var gJ, dI, aO, gK, gL, dJ, gM, gN, gO, gP, gQ, bU, gR, dK, gS, gT int32
	var gU, gV, gW, gX, gY, dL, gZ, dM, g0, bc, g1, dN, dO, g2, g3, E int32
	var g4, dP, dQ, dR, g5, dS, g6, g7, g8, g9, ha, hb, hc, bV, hd, he int32
	var hf, bW, hg, x, hh, bX, hi, hj, dT, hk, hl, r, dU, dV, hm, dW int32
	var dX, dY, t, bY, hn, bZ, ho, hp, hq, hr, hs, b0, ht, hu, hv, bd int32
	var as, dZ, hw, hx, hy, hz, hA, hB, hC, d0, hD, hE, d1, at, hF, d2 int32
	var hG, hH, W, hI, d3, d4, hJ, hK, b1, d5, be, b2, aP, b3, d6, d7 int32
	var hL, b4, hM, d8, b5, hN, hO, hP, hQ, hR, hS, b6, hT, hU, hV, d9 int32
	var hW, bf, hX, hY, bg, hZ, aQ, h0, h1, h2, h3, h4, F, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, id, aR, b7, b8, b9, ca, cb, ea, cc, cd, ie int32
	var ig, ih, ii, ij, ik, il, ce, im, in, cf, X, io, eb, ip, iq, cg int32
	var ir, ec, ed, ah, ee, ch, ci, cj, is, it, ck, cl, cm, bh, cn, co int32
	var iu, iv, ef, iw, eg, ix, eh, ei, ej, ek, iy, iz, iA, iB, iC, iD int32
	var G, iE, iF, iG, el, iH, au, iI, ai, em, iJ, en, C, H, I, iK int32
	var av, aw, ax, iL, bi, bj, n, iM, iN, iO, bk, aS, iP, iQ, iR, cp int32
	var iS, bl, iT, bm, ay, az, iU, iV, iW, aT, iX, iY, iZ, w, eo, ep int32
	var i0, eq, aU, bn, i1, i2, i3, i4, er, cq, i5, i6, es, bo, et, eu int32
	var cr, ev, aV, bp, i7, i8, ew, i9, ja, jb, jc, jd, cs, je, ex, jf int32
	var jg, jh, ji, jj, jk, jl, ey, jm, ez, jn, bq, jo, eA, eB, jp, jq int32
	var J, jr, eC, eD, eE, js, eF, jt, ju, jv, jw, jx, jy, jz, ct, jA int32
	var jB, jC, cu, jD, y, jE, cv, jF, jG, eG, jH, jI, s, eH, eI, jJ int32
	var eJ, eK, eL, u, cw, jK, cx, jL, jM, jN, jO, jP, cy, jQ, jR, jS int32
	var br, aA, eM, jT, jU, jV, jW, jX, jY, jZ, eN, j0, j1, eO, aB, j2 int32
	var eP, j3, j4, Y, j5, eQ, eR, j6, j7, cz, eS, bs, cA, aW, cB, eT int32
	var eU, j8, cC, j9, eV, cD, ka, kb, kc, kd, ke, kf, cE, kg, kh, ki int32
	var eW, kj, bt, kk, kl, bu, km, aX, kn, ko, kp, kq, kr, K, ks, kt int32
	var ku, kv, kw, kx, ky, kz, kA, aY, cF, cG, cH, cI, cJ, eX, cK, cL int32
	var kB, kC, kD, kE, kF, kG, kH, cM, kI, kJ, cN, Z, kK, eY, kL, kM int32
	var cO, kN, eZ, e0, aj, e1, cP, cQ, cR, kO, kP, cS, cT, cU, bv, cV int32
	var cW, kQ, kR, e2, kS, e3, kT, e4, e5, e6, e7, kU, kV, kW, kX, kY int32
	var kZ, L, k0, k1, k2, e8, k3, aC, k4, ak, e9, k5, fa, D, N, O int32
	var k6, aD, aE, aF, k7, bw, al, am, k8, k9, la, fb, z, cX, lb, lc int32
	var ld, fc, le, aa, fd, fe, v, bx, lf, ff, fg, fh, cY, lg, cZ, lh int32
	var li, lj, lk, ll, c0, lm, ln, lo, by, aG, fi, lp, lq, lr, ls, lt int32
	var lu, lv, fj, lw, lx, fk, aH, ly, fl, lz, lA, ab, lB, fm, fn, lC int32
	var lD, c1, fo, bz, c2, aZ, c3, fp, fq, lE, c4, lF, fr, c5, lG, lH int32
	var lI, lJ, lK, lL, c6, lM, lN, lO, fs, lP, bA, lQ, lR, bB, lS, a0 int32
	var lT, lU, lV, lW, lX, P, lY, lZ, l2, l3, l4, l5, l6, l7, l8, a1 int32
	var c7, c8, c9, da, db, ft, dc, dd, l9, ma, mb, mc, md, me, mf, de int32
	var mg, mh, df, ac, mi, fu, mj, mk, dg, ml, fv, fw, an, fx, dh, di int32
	var dj, mm, mn, dk, dl, dm, bC, dn, do, mo, mp, fy, mq, fz, mr, fA int32
	var fB, fC, fD, ms, mt, mu, mv, mw, mx, Q, my, mz, mA, fE, mB, aI int32
	var mC, fF, mD, fG, dp, fH, a2, mE, aJ, aK, mF, bD, bE, mG, mH, bF int32
	var bG, bH, bI, mI, fI, dq, fJ, fK, mJ, mK, dr, ds, mL, mM, mN, f int32
	var g, h, i, j, k, mO, mP, mQ, mR, mS, mT, ao, mU, mV, mW int32
	var mX, ad, dt, fL, A, fM, mY, mZ, ap, fN, fO, ae, a3, bJ, fP, bK int64
	var fQ, R, fR, S, fS, m0, fT, bL, fU, m1, fV, du, dv, m2, fW, bM int64
	var bN, fX, B, fY, m3, m4, aq, fZ, f0, af, a4, bO, f1, bP, f2, T int64
	var f3, q, f4, bQ, bR, f5, bS, f6, dw, a5, ar, m5, m6, bT, f7, l int64
	aL = 0
	f8 = m.G1
	if f8 == 2 {
		goto F
	}
	d = l0
	p = l1
	dx = aL
	dy = aL
	dz = aL
	o = aL
	ad = 0
G:
	gj = m.G1
	if gj == 2 {
		goto H
	}
	e = aL
I:
	gr = m.G1
	if gr == 0 {
		goto J
	}
	U = dx
	b = dy
	aM = dz
K:
	gt = m.G1
	if gt == 0 {
		goto L
	}
	a6 = aM
M:
	gu = m.G1
	dD = 0
	if base.B2i32(gu == dD)|base.B2i32(e == dD) != 0 {
		goto N
	}
	aN = a6
O:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 1) != 0 {
		goto P
	}
	a7 = U
Q:
	gA = m.G1
	if gA == 0 {
		goto R
	}
	dH = a7
S:
	a8 = dH
	a9 = aN
T:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 2) != 0 {
		goto U
	}
V:
	gD = m.G1
	if gD == 0 {
		bF = p
		bG = a8
		bH = a9
		bI = o
		bT = ad
		goto h
	}
	ba = a8
	V = a9
o:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	gG = m.G1
	if gG != 0 {
		goto Y
	}
	bb = b + 168
Z:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
ab:
	gJ = m.G1
	if gJ == 0 {
		goto ac
	}
	aO = bb
	A = ad
ad:
	gK = m.G1
	if gK|aO == 0 {
		goto ae
	}
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	x = aO
ag:
	hh = m.G1
	if hh != 0 {
		goto ah
	}
	bX = base.B2i32(x == 0)
ai:
	hi = m.G1
	if hi == 0 {
		goto aj
	}
	t = x
	bY = bX
ak:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(e == 6) != 0 {
		goto al
	}
	bf = bY
am:
	hX = m.G1
	if hX == 0 {
		goto an
	}
	bg = bf
	a3 = A
ao:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	au = bg
aq:
	iI = m.G1
	if iI == 0 {
		goto ar
	}
	C = t
	H = au
	I = o
	R = a3
b:
	iK = m.G1
	if iK != 0 {
		goto as
	}
	fR = base.I64_extend_i32_u(C)
at:
	av = C
	aw = H
	ax = I
	S = fR
d:
	iL = m.G1
	if iL == 0 {
		goto au
	}
	bi = av
	bj = aw
	n = ax
av:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
ax:
	iO = m.G1
	if iO == 0 {
		goto ay
	}
	bk = bi
	aS = bj
	bL = S
az:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(e == 9) != 0 {
		goto aA
	}
	cp = bk
aB:
	iS = m.G1
	if iS != 0 {
		goto aC
	}
	bl = base.B2i32(0 <= cp)
aD:
	iT = m.G1
	if iT == 0 {
		goto aE
	}
	bm = p
	ay = bl
	az = aS
	dv = bL
aF:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
aH:
	iW = m.G1
	if iW == 0 {
		goto aI
	}
	aT = bm
	bM = dv
aJ:
	iX = m.G1
	if base.B2i32(iX == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
aL:
	iZ = m.G1
	if iZ == 0 {
		bF = aT
		bG = ay
		bH = az
		bI = n
		bT = bM
		goto h
	}
	w = aT
	eo = ay
	ep = az
	bN = bM
aM:
	i0 = m.G1
	if i0 == 0 {
		goto aN
	}
	aU = eo
	bn = ep
aO:
	i1 = m.G1
	if i1|bn == 0 {
		cq = aU >> 1
		goto aP
	}
	i2 = m.G1
	if base.B2i32(i2 == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
	er = aU
aR:
	cq = er
aP:
	i5 = m.G1
	if i5 == 0 {
		goto aS
	}
	aV = cq
	bp = bn
	B = bN
aT:
	i7 = m.G1
	if i7|aV == 0 {
		goto aU
	}
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(e == 13) != 0 {
		goto aV
	}
	y = aV
aW:
	jE = m.G1
	if jE != 0 {
		goto aX
	}
	cv = base.B2i32(y == 0)
aY:
	jF = m.G1
	if jF == 0 {
		goto aZ
	}
	u = y
	cw = cv
a0:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(e == 14) != 0 {
		goto a1
	}
	bt = cw
a2:
	kk = m.G1
	if kk == 0 {
		goto a3
	}
	bu = bt
	a4 = B
a4:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(e == 15) != 0 {
		goto a5
	}
	aC = bu
a6:
	k4 = m.G1
	if k4 == 0 {
		goto a7
	}
	D = u
	N = aC
	O = n
	T = a4
c:
	k6 = m.G1
	if k6 != 0 {
		goto a8
	}
	f3 = base.I64_extend_i32_u(D)
a9:
	aD = D
	aE = N
	aF = O
	q = f3
e:
	k7 = m.G1
	if k7 == 0 {
		goto ba
	}
	bw = aD
	al = aE
	am = aF
bb:
	k8 = m.G1
	if base.B2i32(k8 == 0)|base.B2i32(e == 16) != 0 {
		goto bc
	}
bd:
	la = m.G1
	if la == 0 {
		goto be
	}
	z = w
	cX = bw
bf:
	lb = m.G1
	if lb == 0 {
		goto bg
	}
	v = z
	bx = cX
bh:
	lf = m.G1
	if lf == 0 {
		goto bi
	}
	cY = bx
bj:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(e == 17) != 0 {
		goto bk
	}
	bA = cY
bl:
	lQ = m.G1
	if lQ == 0 {
		goto bm
	}
	bB = bA
	bQ = q
bn:
	lS = m.G1
	if base.B2i32(lS == 0)|base.B2i32(e == 18) != 0 {
		goto bo
	}
	aI = bB
bp:
	mC = m.G1
	if mC == 0 {
		goto bq
	}
	a2 = aI
	a5 = bQ
g:
	mE = m.G1
	if mE == 0 {
		goto br
	}
bs:
	aJ = v
	aK = a2
	ar = a5
f:
	mF = m.G1
	if mF == 0 {
		goto bt
	}
	bD = aJ
	bE = aK
bu:
	mG = m.G1
	if base.B2i32(mG == 0)|base.B2i32(e == 19) != 0 {
		goto bv
	}
bw:
	bF = bD
	bG = bE
	bH = al
	bI = am
	bT = ar
h:
	mI = m.G1
	if mI == 0 {
		goto bx
	}
	fI = bF
	dq = bG
	fJ = bH
	fK = bI
	f7 = bT
by:
	mJ = m.G1
	if mJ == 0 {
		goto bz
	}
	dr = d
	ds = fI
bA:
	mL = m.G1
	if base.B2i32(mL == 0)|base.B2i32(e == 20) != 0 {
		goto bB
	}
bC:
	mN = m.G1
	if mN == 0 {
		goto bD
	}
	m.StepsLeft = c
	return
F:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 32
	gc = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	mX = *(*int64)(unsafe.Add(a, uint32(ag)+20))
	gh = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	d = gd
	p = gi
	dx = ge
	dy = gf
	dz = gg
	o = gh
	ad = mX
	goto G
a:
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = k
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS + 4
	mT = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(mT)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = f
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(ao)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(ao)+28)) = j
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 32
	m.StepsLeft = c
	return
H:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	e = gq
	goto I
J:
	gs = m.G0
	dA = gs - 240
	m.G0 = dA
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	U = dB
	b = dA
	aM = base.B2i32(dB&1 == 0)
	goto K
L:
	if aM != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
		a6 = b + 112
		goto M
	}
	dC = base.B2i32(U < 3945)
	if U < 3945 {
		a8 = dC
		a9 = aM
		goto T
	}
	ba = dC
	V = aM
	goto o
N:
	dE = 1
	m.StepsLeft = c - 1
	gv = Fn8619(m, 3945, 135, dE, a6)
	a = m.M
	c = m.StepsLeft
	gw = m.G1
	if gw == dE {
		f = d
		g = p
		h = U
		i = a6
		j = o
		l = ad
		k = 0
		goto a
	}
	aN = gv
	goto O
P:
	m.StepsLeft = c - 1
	gy = Fn3257(m, aN, 3945, U)
	a = m.M
	c = m.StepsLeft
	dF = 1
	gz = m.G1
	if gz == dF {
		f = d
		g = p
		h = U
		i = aN
		j = o
		l = ad
		k = dF
		goto a
	}
	a7 = gy
	goto Q
R:
	dG = base.B2i32(a7 <= 0)
	if a7 <= 0 {
		ba = dG
		V = aN
		goto o
	}
	dH = dG
	goto S
U:
	m.StepsLeft = c - 1
	Fn8312(m, d, p)
	a = m.M
	c = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = d
		g = p
		h = a8
		i = a9
		j = o
		l = ad
		k = 2
		goto a
	}
	goto V
W:
	m.StepsLeft = c - 1
	Fn8310(m)
	a = m.M
	c = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		f = d
		g = p
		h = ba
		i = V
		j = o
		l = ad
		k = 3
		goto a
	}
	goto X
Y:
	bb = ba
	goto Z
aa:
	m.StepsLeft = c - 1
	Fn8312(m, bb, p)
	a = m.M
	c = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		f = d
		g = p
		h = bb
		i = V
		j = o
		l = ad
		k = 4
		goto a
	}
	goto ab
ac:
	dt = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dt
	dI = *(*int32)(unsafe.Add(a, _consts[84]))
	if dI != 0 {
		fL = *(*int64)(unsafe.Add(a, _consts[85]))
		aO = base.B2i32(fL - -4611686018427387904 < 0)
		A = fL
		goto ad
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = dt
	bF = p
	bG = dI
	bH = V
	bI = o
	bT = dt
	goto h
ae:
	fM = 1
	av = aO
	aw = V
	ax = o
	S = A<<(uint(fM)%64) | fM
	goto d
af:
	dJ = 0
	gM = m.G1
	if gM == 2 {
		goto bE
	}
	ap = A
	dK = dJ
	fN = 0
bF:
	gS = m.G1
	if gS == 2 {
		goto bG
	}
	dL = dJ
bH:
	gZ = m.G1
	if gZ == 0 {
		goto bI
	}
	bc = dK
	ae = fN
bJ:
	g1 = m.G1
	dN = 0
	if base.B2i32(g1 == dN)|base.B2i32(dL == dN) != 0 {
		goto bK
	}
	E = bc
bL:
	g4 = m.G1
	if g4 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hg = m.G1
	if hg == 1 {
		f = d
		g = p
		h = aO
		i = V
		j = o
		l = A
		k = 5
		goto a
	}
	x = bW
	goto ag
bE:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 20
	gQ = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(gQ)))
	mY = *(*int64)(unsafe.Add(a, uint32(bU)))
	mZ = *(*int64)(unsafe.Add(a, uint32(bU)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	ap = mY
	dK = gR
	fN = mZ
	goto bF
bN:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = 0
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int64)(unsafe.Add(a, uint32(bV))) = ap
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(bV)+12)) = ae
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 20
	bW = 0
	goto i
bG:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	dL = gY
	goto bH
bI:
	if !(uint64(ap+1073741824) <= 2147483647) {
		fO = ap >> 63
		g0 = *(*int32)(unsafe.Add(a, _consts[42]))
		bc = g0
		ae = fO ^ ap - fO
		goto bJ
	}
	dM = 1
	bW = base.I32_wrap_i64(ap)<<(uint(dM)%32) | dM
	goto i
bK:
	dO = 1
	m.StepsLeft = c - 1
	g2 = Fn3246(m, bc, 2, dO)
	a = m.M
	c = m.StepsLeft
	g3 = m.G1
	if g3 == dO {
		goto bN
	}
	E = g2
	goto bL
bM:
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if dP&16384 != 0 {
		goto bO
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(E+16)))
	*(*int64)(unsafe.Add(a, uint32(g5))) = ae
	if 4294967296 <= uint64(ae) {
		goto bP
	}
	dS = base.B2i32(base.I32_wrap_i64(ae) != 0)
bQ:
	*(*int32)(unsafe.Add(a, uint32(E+12))) = dS
bR:
	if ap < 0 {
		goto bS
	}
bT:
	bW = E
	goto i
bO:
	*(*int64)(unsafe.Add(a, uint32(E+12))) = ae
	if base.I32_wrap_i64(ae) != 0 {
		goto bU
	}
	dQ = 0
bV:
	if 4294967296 <= uint64(ae) {
		goto bW
	}
	dR = dQ
bX:
	*(*int32)(unsafe.Add(a, uint32(E))) = dP&-16744449 | dR
	goto bR
bU:
	dQ = 32768
	goto bV
bW:
	dR = 65536
	goto bX
bP:
	dS = 2
	goto bQ
bS:
	g6 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = g6 & -8193
	goto bT
ah:
	bX = V
	goto ai
aj:
	if bX != 0 {
		r = x
		goto j
	}
	if x&3 != 0 {
		r = x
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(x)))
	if hj&31 != 15 {
		r = x
		goto j
	}
	dT = *(*int32)(unsafe.Add(a, uint32(x+16)))
	hk = base.B2i32(dT != 3)
	if dT != 3 {
		C = x
		H = hk
		I = o
		R = A
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(x+12)))
	r = hl
j:
	dU = 0
	dV = base.B2i32(r&1 == dU)
	if dV == dU {
		goto bY
	}
	hm = base.B2i32(r == 0)
	if r == 0 {
		C = r
		H = hm
		I = o
		R = A
		goto b
	}
	dW = r & 2
	if dW != 0 {
		C = r
		H = dW
		I = o
		R = A
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	dY = base.B2i32(dX&31 != 10)
	if dX&31 != 10 {
		C = r
		H = dY
		I = o
		R = A
		goto b
	}
	t = r
	bY = dY
	goto ak
bY:
	av = r
	aw = dV
	ax = o
	S = base.I64_extend_i32_s(r)
	goto d
al:
	bZ = 0
	ho = m.G1
	if ho == 2 {
		goto bZ
	}
	bd = t
	as = bZ
	dZ = bZ
b0:
	hw = m.G1
	if hw == 2 {
		goto b1
	}
	d0 = bZ
b2:
	hD = m.G1
	if hD == 0 {
		goto b3
	}
	at = dZ
b4:
	hF = m.G1
	d2 = 0
	if base.B2i32(hF == d2)|base.B2i32(d0 == d2) != 0 {
		goto b5
	}
	W = bd
b6:
	hI = m.G1
	if hI == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hW = m.G1
	if hW == 1 {
		f = d
		g = p
		h = t
		i = bY
		j = o
		l = A
		k = 6
		goto a
	}
	bf = d9
	goto am
bZ:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 12
	hs = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(b0)))
	hu = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	bd = ht
	as = hv
	dZ = hu
	goto b0
b8:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bd
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = at
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	d9 = 0
	goto p
b1:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 4
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	d0 = hC
	goto b2
b3:
	hE = m.G0
	d1 = hE - 16
	m.G0 = d1
	at = d1
	goto b4
b5:
	m.StepsLeft = c - 1
	hG = Fn6092(m, bd)
	a = m.M
	c = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		goto b8
	}
	W = hG
	goto b6
b7:
	if W&1 != 0 {
		goto b9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if d4&16384 == 0 {
		goto ca
	}
	b1 = W + 12
	d5 = int32(uint32(d4)>>15) & 511
cb:
	be = b1
	b2 = d5<<2 + b1
cc:
	aP = b2
	b3 = be - b2
cd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aP) <= uint32(be) {
		goto ce
	}
	d6 = 4
	d7 = aP - d6
	hL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if hL == 0 {
		aP = d7
		b3 = b3 + d6
		goto cd
	}
ce:
	if aP == be {
		goto cf
	}
	hM = *(*int32)(unsafe.Add(a, uint32(aP-4)))
	d8 = base.I32_clz(hM)
	if as != 0 {
		goto cg
	}
ch:
	b5 = 0 - (b3 + int32(uint32(d8)>>3))
q:
	m.G0 = at + 16
	d9 = b5
	goto p
b9:
	d3 = W >> 31
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = W>>1 ^ d3 - d3
	be = at + 12
	b2 = at + 16
	goto cc
ca:
	hJ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	hK = *(*int32)(unsafe.Add(a, uint32(W+12)))
	b1 = hJ
	d5 = hK
	goto cb
cf:
	b4 = 0
	if as == b4 {
		b5 = b4
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	b5 = b4
	goto q
cg:
	*(*int32)(unsafe.Add(a, uint32(as))) = d8 & 7
	goto ch
an:
	hY = base.B2i32(8 < uint32(bf))
	if 8 < uint32(bf) {
		C = t
		H = hY
		I = o
		R = A
		goto b
	}
	bg = b + 168
	a3 = 1
	goto ao
ap:
	aQ = 0
	h0 = m.G1
	if h0 == 2 {
		goto ci
	}
	aR = t
	b7 = bg
	b8 = 1
	b9 = 8
	ca = aQ
	cb = 64
	ea = aQ
	cc = aQ
	cd = aQ
cj:
	ie = m.G1
	if ie == 2 {
		goto ck
	}
	ce = aQ
cl:
	im = m.G1
	if im == 0 {
		goto cm
	}
	X = ea
cn:
	io = m.G1
	eb = 0
	if base.B2i32(io == eb)|base.B2i32(ce == eb) != 0 {
		goto co
	}
	cg = aR
cp:
	ir = m.G1
	if ir == 0 {
		goto cq
	}
	bh = cg
	cn = cc
	co = cd
cr:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(ce == 1) != 0 {
		goto cs
	}
	eg = bh
ct:
	ix = m.G1
	if ix == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iH = m.G1
	if iH == 1 {
		f = d
		g = p
		h = t
		i = bg
		j = o
		l = a3
		k = 7
		goto a
	}
	au = el
	goto aq
ci:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 36
	h4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(F)))
	h6 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	h9 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ib = *(*int32)(unsafe.Add(a, uint32(F)+28))
	ic = *(*int32)(unsafe.Add(a, uint32(F)+32))
	id = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aR = h5
	b7 = id
	b8 = h6
	b9 = h7
	ca = h8
	cb = h9
	ea = ia
	cc = ib
	cd = ic
	goto cj
s:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = ek
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b8
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = cb
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = ei
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = ej
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 36
	el = 0
	goto r
ck:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	ce = il
	goto cl
cm:
	in = m.G0
	cf = in - 16
	m.G0 = cf
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = aR
	X = cf
	goto cn
co:
	m.StepsLeft = c - 1
	ip = Fn6092(m, aR)
	a = m.M
	c = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		eh = aR
		ei = cc
		ej = cd
		ek = 0
		goto s
	}
	cg = ip
	goto cp
cq:
	ec = X + 12
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(ec))) = cg
	ed = 1
	ah = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if ah&ed != 0 {
		goto cv
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ci&8192 != 0 {
		goto cw
	}
	cj = -1
cx:
	if ci&16384 == 0 {
		goto cy
	}
	ck = int32(uint32(ci)>>15) & 511
	cl = cj
	cm = ah + 12
t:
	bh = cm
	cn = ck
	co = cl
	goto cr
cv:
	ee = 1
	ch = ah >> 31
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ah>>(uint(ee)%32) ^ ch - ch
	ck = ed
	cl = ch | ee
	cm = X + 8
	goto t
cw:
	cj = 1
	goto cx
cy:
	is = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	it = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	ck = is
	cl = cj
	cm = it
	goto t
cs:
	m.StepsLeft = c - 1
	iv = Fn3266(m, co, bh, cn, b7, b8, b9, ca, cb)
	a = m.M
	c = m.StepsLeft
	ef = 1
	iw = m.G1
	if iw == ef {
		eh = bh
		ei = cn
		ej = co
		ek = ef
		goto s
	}
	eg = iv
	goto ct
cu:
	m.G0 = X + 16
	el = eg
	goto r
ar:
	ai = au + 1
	switch ai {
	case 0:
		goto cz
	case 1:
		av = t
		aw = au
		ax = ai
		S = a3
		goto d
	default:
	}
	iJ = base.B2i32(au != 1)
	if au != 1 {
		C = t
		H = iJ
		I = ai
		R = a3
		goto b
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+168))
	en = base.B2i32(4611686018427387903 < uint64(bK))
	if 4611686018427387903 < uint64(bK) {
		C = t
		H = en
		I = ai
		R = bK
		goto b
	}
	fQ = 1
	av = t
	aw = en
	ax = ai
	S = bK<<(uint(fQ)%64) | fQ
	goto d
cz:
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+168))
	em = base.B2i32(4611686018427387904 < uint64(bJ))
	if 4611686018427387904 < uint64(bJ) {
		C = t
		H = em
		I = ai
		R = bJ
		goto b
	}
	fP = 1
	av = t
	aw = em
	ax = ai
	S = fP - bJ<<(uint(fP)%64)
	goto d
as:
	fR = R
	goto at
au:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	fS = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fS
	bi = b + 152
	bj = b + 104
	n = b + 96
	goto av
aw:
	m.StepsLeft = c - 1
	Fn8205(m, bi, bj, n)
	a = m.M
	c = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		f = d
		g = p
		h = bi
		i = bj
		j = n
		l = S
		k = 8
		goto a
	}
	goto ax
ay:
	m0 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = m0
	fT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fT
	bk = b + 88
	aS = b + 80
	bL = fT
	goto az
aA:
	m.StepsLeft = c - 1
	iQ = Fn8285(m, bk, aS)
	a = m.M
	c = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = d
		g = p
		h = bk
		i = aS
		j = n
		l = bL
		k = 9
		goto a
	}
	cp = iQ
	goto aB
aC:
	bl = cp
	goto aD
aE:
	if bl != 0 {
		w = p
		eo = bl
		ep = aS
		bN = bL
		goto aM
	}
	fU = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fU
	m1 = int64(*(*int32)(unsafe.Add(a, _consts[84])))
	fV = 1
	du = m1<<(uint(fV)%64) | fV
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = du
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = fU
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = du
	bm = b + 144
	ay = b + 24
	az = b + 16
	dv = du
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn8205(m, bm, ay, az)
	a = m.M
	c = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		f = d
		g = bm
		h = ay
		i = az
		j = n
		l = dv
		k = 10
		goto a
	}
	goto aH
aI:
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = m2
	fW = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = fW
	aT = b + 8
	bM = fW
	goto aJ
aK:
	m.StepsLeft = c - 1
	Fn8206(m, d, aT, b)
	a = m.M
	c = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		f = d
		g = aT
		h = ay
		i = az
		j = n
		l = bM
		k = 11
		goto a
	}
	goto aL
aN:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	aU = eq
	bn = base.B2i32(eq&1 == 0)
	goto aO
aQ:
	m.StepsLeft = c - 1
	i3 = Fn5895(m, aU)
	a = m.M
	c = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		f = d
		g = w
		h = aU
		i = bn
		j = n
		l = bN
		k = 12
		goto a
	}
	er = i3
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cq - 1900
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(w+20))))
	es = 63
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i6 & es
	bo = *(*int32)(unsafe.Add(a, uint32(w+16)))
	et = 31
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = int32(uint32(bo)>>13) & et
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = int32(uint32(bo)>>18) & et
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = int32(uint32(bo)>>23) & es
	eu = 1
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = int32(uint32(bo)>>9)&15 - eu
	cr = b + 160
	m.StepsLeft = c - 1
	ev = Fn8318(m, b+168, eu, cr)
	a = m.M
	c = m.StepsLeft
	if ev != 0 {
		fI = w
		dq = ev
		fJ = cr
		fK = n
		f7 = bN
		goto by
	}
	fX = *(*int64)(unsafe.Add(a, uint32(b)+160))
	aV = base.B2i32(fX - -4611686018427387904 < 0)
	bp = cr
	B = fX
	goto aT
aU:
	fY = 1
	aD = aV
	aE = bp
	aF = n
	q = B<<(uint(fY)%64) | fY
	goto e
aV:
	ew = 0
	i9 = m.G1
	if i9 == 2 {
		goto cA
	}
	aq = B
	ex = ew
	fZ = 0
cB:
	jf = m.G1
	if jf == 2 {
		goto cC
	}
	ey = ew
cD:
	jm = m.G1
	if jm == 0 {
		goto cE
	}
	bq = ex
	af = fZ
cF:
	jo = m.G1
	eA = 0
	if base.B2i32(jo == eA)|base.B2i32(ey == eA) != 0 {
		goto cG
	}
	J = bq
cH:
	jr = m.G1
	if jr == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	jD = m.G1
	if jD == 1 {
		f = d
		g = w
		h = aV
		i = bp
		j = n
		l = B
		k = 13
		goto a
	}
	y = cu
	goto aW
cA:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 20
	jd = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(jd)))
	m3 = *(*int64)(unsafe.Add(a, uint32(cs)))
	m4 = *(*int64)(unsafe.Add(a, uint32(cs)+12))
	je = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	aq = m3
	ex = je
	fZ = m4
	goto cB
cJ:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + 4
	jz = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = aq
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = bq
	*(*int64)(unsafe.Add(a, uint32(ct)+12)) = af
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 20
	cu = 0
	goto k
cC:
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji - 4
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	ey = jl
	goto cD
cE:
	if !(uint64(aq+1073741824) <= 2147483647) {
		f0 = aq >> 63
		jn = *(*int32)(unsafe.Add(a, _consts[42]))
		bq = jn
		af = f0 ^ aq - f0
		goto cF
	}
	ez = 1
	cu = base.I32_wrap_i64(aq)<<(uint(ez)%32) | ez
	goto k
cG:
	eB = 1
	m.StepsLeft = c - 1
	jp = Fn3246(m, bq, 2, eB)
	a = m.M
	c = m.StepsLeft
	jq = m.G1
	if jq == eB {
		goto cJ
	}
	J = jp
	goto cH
cI:
	eC = *(*int32)(unsafe.Add(a, uint32(J)))
	if eC&16384 != 0 {
		goto cK
	}
	js = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int64)(unsafe.Add(a, uint32(js))) = af
	if 4294967296 <= uint64(af) {
		goto cL
	}
	eF = base.B2i32(base.I32_wrap_i64(af) != 0)
cM:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = eF
cN:
	if aq < 0 {
		goto cO
	}
cP:
	cu = J
	goto k
cK:
	*(*int64)(unsafe.Add(a, uint32(J+12))) = af
	if base.I32_wrap_i64(af) != 0 {
		goto cQ
	}
	eD = 0
cR:
	if 4294967296 <= uint64(af) {
		goto cS
	}
	eE = eD
cT:
	*(*int32)(unsafe.Add(a, uint32(J))) = eC&-16744449 | eE
	goto cN
cQ:
	eD = 32768
	goto cR
cS:
	eE = 65536
	goto cT
cL:
	eF = 2
	goto cM
cO:
	jt = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = jt & -8193
	goto cP
aX:
	cv = bp
	goto aY
aZ:
	if cv != 0 {
		s = y
		goto l
	}
	if y&3 != 0 {
		s = y
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(y)))
	if jG&31 != 15 {
		s = y
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(y+16)))
	jH = base.B2i32(eG != 3)
	if eG != 3 {
		D = y
		N = jH
		O = n
		T = B
		goto c
	}
	jI = *(*int32)(unsafe.Add(a, uint32(y+12)))
	s = jI
l:
	eH = 0
	eI = base.B2i32(s&1 == eH)
	if eI == eH {
		goto cU
	}
	jJ = base.B2i32(s == 0)
	if s == 0 {
		D = s
		N = jJ
		O = n
		T = B
		goto c
	}
	eJ = s & 2
	if eJ != 0 {
		D = s
		N = eJ
		O = n
		T = B
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	eL = base.B2i32(eK&31 != 10)
	if eK&31 != 10 {
		D = s
		N = eL
		O = n
		T = B
		goto c
	}
	u = s
	cw = eL
	goto a0
cU:
	aD = s
	aE = eI
	aF = n
	q = base.I64_extend_i32_s(s)
	goto e
a1:
	cx = 0
	jL = m.G1
	if jL == 2 {
		goto cV
	}
	br = u
	aA = cx
	eM = cx
cW:
	jT = m.G1
	if jT == 2 {
		goto cX
	}
	eN = cx
cY:
	j0 = m.G1
	if j0 == 0 {
		goto cZ
	}
	aB = eM
c0:
	j2 = m.G1
	eP = 0
	if base.B2i32(j2 == eP)|base.B2i32(eN == eP) != 0 {
		goto c1
	}
	Y = br
c2:
	j5 = m.G1
	if j5 == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kj = m.G1
	if kj == 1 {
		f = d
		g = w
		h = u
		i = cw
		j = n
		l = B
		k = 14
		goto a
	}
	bt = eW
	goto a2
cV:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 12
	jP = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = *(*int32)(unsafe.Add(a, uint32(cy)))
	jR = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	br = jQ
	aA = jS
	eM = jR
	goto cW
c4:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = 0
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = br
	*(*int32)(unsafe.Add(a, uint32(cE)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = aB
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 12
	eW = 0
	goto u
cX:
	jU = m.G2
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = jW - 4
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	eN = jZ
	goto cY
cZ:
	j1 = m.G0
	eO = j1 - 16
	m.G0 = eO
	aB = eO
	goto c0
c1:
	m.StepsLeft = c - 1
	j3 = Fn6092(m, br)
	a = m.M
	c = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		goto c4
	}
	Y = j3
	goto c2
c3:
	if Y&1 != 0 {
		goto c5
	}
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eR&16384 == 0 {
		goto c6
	}
	cz = Y + 12
	eS = int32(uint32(eR)>>15) & 511
c7:
	bs = cz
	cA = eS<<2 + cz
c8:
	aW = cA
	cB = bs - cA
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aW) <= uint32(bs) {
		goto da
	}
	eT = 4
	eU = aW - eT
	j8 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if j8 == 0 {
		aW = eU
		cB = cB + eT
		goto c9
	}
da:
	if aW == bs {
		goto db
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aW-4)))
	eV = base.I32_clz(j9)
	if aA != 0 {
		goto dc
	}
dd:
	cD = 0 - (cB + int32(uint32(eV)>>3))
v:
	m.G0 = aB + 16
	eW = cD
	goto u
c5:
	eQ = Y >> 31
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = Y>>1 ^ eQ - eQ
	bs = aB + 12
	cA = aB + 16
	goto c8
c6:
	j6 = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	j7 = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	cz = j6
	eS = j7
	goto c7
db:
	cC = 0
	if aA == cC {
		cD = cC
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	cD = cC
	goto v
dc:
	*(*int32)(unsafe.Add(a, uint32(aA))) = eV & 7
	goto dd
a3:
	kl = base.B2i32(8 < uint32(bt))
	if 8 < uint32(bt) {
		D = u
		N = kl
		O = n
		T = B
		goto c
	}
	bu = b + 232
	a4 = 1
	goto a4
a5:
	aX = 0
	kn = m.G1
	if kn == 2 {
		goto de
	}
	aY = u
	cF = bu
	cG = 1
	cH = 8
	cI = aX
	cJ = 64
	eX = aX
	cK = aX
	cL = aX
df:
	kB = m.G1
	if kB == 2 {
		goto dg
	}
	cM = aX
dh:
	kI = m.G1
	if kI == 0 {
		goto di
	}
	Z = eX
dj:
	kK = m.G1
	eY = 0
	if base.B2i32(kK == eY)|base.B2i32(cM == eY) != 0 {
		goto dk
	}
	cO = aY
dl:
	kN = m.G1
	if kN == 0 {
		goto dm
	}
	bv = cO
	cV = cK
	cW = cL
dn:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(cM == 1) != 0 {
		goto do
	}
	e3 = bv
dp:
	kT = m.G1
	if kT == 0 {
		goto dq
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	k3 = m.G1
	if k3 == 1 {
		f = d
		g = w
		h = u
		i = bu
		j = n
		l = a4
		k = 15
		goto a
	}
	aC = e8
	goto a6
de:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 36
	kr = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(K)))
	kt = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ku = *(*int32)(unsafe.Add(a, uint32(K)+12))
	kv = *(*int32)(unsafe.Add(a, uint32(K)+16))
	kw = *(*int32)(unsafe.Add(a, uint32(K)+20))
	kx = *(*int32)(unsafe.Add(a, uint32(K)+24))
	ky = *(*int32)(unsafe.Add(a, uint32(K)+28))
	kz = *(*int32)(unsafe.Add(a, uint32(K)+32))
	kA = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aY = ks
	cF = kA
	cG = kt
	cH = ku
	cI = kv
	cJ = kw
	eX = kx
	cK = ky
	cL = kz
	goto df
x:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = e7
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = e4
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cI
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = e5
	*(*int32)(unsafe.Add(a, uint32(L)+32)) = e6
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 36
	e8 = 0
	goto w
dg:
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE - 4
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	cM = kH
	goto dh
di:
	kJ = m.G0
	cN = kJ - 16
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = aY
	Z = cN
	goto dj
dk:
	m.StepsLeft = c - 1
	kL = Fn6092(m, aY)
	a = m.M
	c = m.StepsLeft
	kM = m.G1
	if kM == 1 {
		e4 = aY
		e5 = cK
		e6 = cL
		e7 = 0
		goto x
	}
	cO = kL
	goto dl
dm:
	eZ = Z + 12
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = eZ
	*(*int32)(unsafe.Add(a, uint32(eZ))) = cO
	e0 = 1
	aj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if aj&e0 != 0 {
		goto dr
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cQ&8192 != 0 {
		goto ds
	}
	cR = -1
dt:
	if cQ&16384 == 0 {
		goto du
	}
	cS = int32(uint32(cQ)>>15) & 511
	cT = cR
	cU = aj + 12
y:
	bv = cU
	cV = cS
	cW = cT
	goto dn
dr:
	e1 = 1
	cP = aj >> 31
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aj>>(uint(e1)%32) ^ cP - cP
	cS = e0
	cT = cP | e1
	cU = Z + 8
	goto y
ds:
	cR = 1
	goto dt
du:
	kO = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	kP = *(*int32)(unsafe.Add(a, uint32(aj+16)))
	cS = kO
	cT = cR
	cU = kP
	goto y
do:
	m.StepsLeft = c - 1
	kR = Fn3266(m, cW, bv, cV, cF, cG, cH, cI, cJ)
	a = m.M
	c = m.StepsLeft
	e2 = 1
	kS = m.G1
	if kS == e2 {
		e4 = bv
		e5 = cV
		e6 = cW
		e7 = e2
		goto x
	}
	e3 = kR
	goto dp
dq:
	m.G0 = Z + 16
	e8 = e3
	goto w
a7:
	ak = aC + 1
	switch ak {
	case 0:
		goto dv
	case 1:
		aD = u
		aE = aC
		aF = ak
		q = a4
		goto e
	default:
	}
	k5 = base.B2i32(aC != 1)
	if aC != 1 {
		D = u
		N = k5
		O = ak
		T = a4
		goto c
	}
	bP = *(*int64)(unsafe.Add(a, uint32(b)+232))
	fa = base.B2i32(4611686018427387903 < uint64(bP))
	if 4611686018427387903 < uint64(bP) {
		D = u
		N = fa
		O = ak
		T = bP
		goto c
	}
	f2 = 1
	aD = u
	aE = fa
	aF = ak
	q = bP<<(uint(f2)%64) | f2
	goto e
dv:
	bO = *(*int64)(unsafe.Add(a, uint32(b)+232))
	e9 = base.B2i32(4611686018427387904 < uint64(bO))
	if 4611686018427387904 < uint64(bO) {
		D = u
		N = e9
		O = ak
		T = bO
		goto c
	}
	f1 = 1
	aD = u
	aE = e9
	aF = ak
	q = f1 - bO<<(uint(f1)%64)
	goto e
a8:
	f3 = T
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	f4 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f4
	bw = b + 136
	al = b + 56
	am = b + 48
	goto bb
bc:
	m.StepsLeft = c - 1
	Fn8205(m, bw, al, am)
	a = m.M
	c = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		f = d
		g = w
		h = bw
		i = al
		j = am
		l = q
		k = 16
		goto a
	}
	goto bd
be:
	fb = *(*int32)(unsafe.Add(a, uint32(w+4)))
	z = fb
	cX = base.B2i32(fb == 0)
	goto bf
bg:
	if cX != 0 {
		aa = z
		goto m
	}
	if z&3 != 0 {
		aa = z
		goto m
	}
	lc = *(*int32)(unsafe.Add(a, uint32(z)))
	if lc&31 != 15 {
		aa = z
		goto m
	}
	ld = *(*int32)(unsafe.Add(a, uint32(z+16)))
	fc = base.B2i32(ld == 3)
	if fc == 0 {
		goto dw
	}
	le = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aa = le
m:
	fd = 0
	fe = base.B2i32(aa&1 == fd)
	if fe == fd {
		goto dx
	}
	v = aa
	bx = base.B2i32(aa == 0)
	goto bh
dw:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(z)
	aJ = z
	aK = fc
	ar = q
	goto f
dx:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_s(aa)
	aJ = aa
	aK = fe
	ar = q
	goto f
bi:
	if bx != 0 {
		a2 = bx
		a5 = q
		goto g
	}
	ff = v & 2
	if ff != 0 {
		a2 = ff
		a5 = q
		goto g
	}
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	fh = base.B2i32(fg&31 != 10)
	if fg&31 != 10 {
		a2 = fh
		a5 = q
		goto g
	}
	cY = fh
	goto bj
bk:
	cZ = 0
	lh = m.G1
	if lh == 2 {
		goto dy
	}
	by = v
	aG = cZ
	fi = cZ
dz:
	lp = m.G1
	if lp == 2 {
		goto dA
	}
	fj = cZ
dB:
	lw = m.G1
	if lw == 0 {
		goto dC
	}
	aH = fi
dD:
	ly = m.G1
	fl = 0
	if base.B2i32(ly == fl)|base.B2i32(fj == fl) != 0 {
		goto dE
	}
	ab = by
dF:
	lB = m.G1
	if lB == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	lP = m.G1
	if lP == 1 {
		f = d
		g = v
		h = cY
		i = al
		j = am
		l = q
		k = 17
		goto a
	}
	bA = fs
	goto bl
dy:
	li = m.G2
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(li))) = lk - 12
	ll = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(ll)))
	lm = *(*int32)(unsafe.Add(a, uint32(c0)))
	ln = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	by = lm
	aG = lo
	fi = ln
	goto dz
dH:
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = 0
	lI = m.G2
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = lK + 4
	lL = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = by
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(c6)+8)) = aH
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 12
	fs = 0
	goto z
dA:
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls - 4
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	fj = lv
	goto dB
dC:
	lx = m.G0
	fk = lx - 16
	m.G0 = fk
	aH = fk
	goto dD
dE:
	m.StepsLeft = c - 1
	lz = Fn6092(m, by)
	a = m.M
	c = m.StepsLeft
	lA = m.G1
	if lA == 1 {
		goto dH
	}
	ab = lz
	goto dF
dG:
	if ab&1 != 0 {
		goto dI
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fn&16384 == 0 {
		goto dJ
	}
	c1 = ab + 12
	fo = int32(uint32(fn)>>15) & 511
dK:
	bz = c1
	c2 = fo<<2 + c1
dL:
	aZ = c2
	c3 = bz - c2
dM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(aZ) <= uint32(bz) {
		goto dN
	}
	fp = 4
	fq = aZ - fp
	lE = *(*int32)(unsafe.Add(a, uint32(fq)))
	if lE == 0 {
		aZ = fq
		c3 = c3 + fp
		goto dM
	}
dN:
	if aZ == bz {
		goto dO
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aZ-4)))
	fr = base.I32_clz(lF)
	if aG != 0 {
		goto dP
	}
dQ:
	c5 = 0 - (c3 + int32(uint32(fr)>>3))
A:
	m.G0 = aH + 16
	fs = c5
	goto z
dI:
	fm = ab >> 31
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ab>>1 ^ fm - fm
	bz = aH + 12
	c2 = aH + 16
	goto dL
dJ:
	lC = *(*int32)(unsafe.Add(a, uint32(ab+16)))
	lD = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	c1 = lC
	fo = lD
	goto dK
dO:
	c4 = 0
	if aG == c4 {
		c5 = c4
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	c5 = c4
	goto A
dP:
	*(*int32)(unsafe.Add(a, uint32(aG))) = fr & 7
	goto dQ
bm:
	lR = base.B2i32(8 < uint32(bA))
	if 8 < uint32(bA) {
		a2 = lR
		a5 = q
		goto g
	}
	bB = b + 232
	bQ = 1
	goto bn
bo:
	a0 = 0
	lT = m.G1
	if lT == 2 {
		goto dR
	}
	a1 = v
	c7 = bB
	c8 = 1
	c9 = 8
	da = a0
	db = 64
	ft = a0
	dc = a0
	dd = a0
dS:
	l9 = m.G1
	if l9 == 2 {
		goto dT
	}
	de = a0
dU:
	mg = m.G1
	if mg == 0 {
		goto dV
	}
	ac = ft
dW:
	mi = m.G1
	fu = 0
	if base.B2i32(mi == fu)|base.B2i32(de == fu) != 0 {
		goto dX
	}
	dg = a1
dY:
	ml = m.G1
	if ml == 0 {
		goto dZ
	}
	bC = dg
	dn = dc
	do = dd
d0:
	mo = m.G1
	if base.B2i32(mo == 0)|base.B2i32(de == 1) != 0 {
		goto d1
	}
	fz = bC
d2:
	mr = m.G1
	if mr == 0 {
		goto d3
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	mB = m.G1
	if mB == 1 {
		f = d
		g = v
		h = bB
		i = al
		j = am
		l = bQ
		k = 18
		goto a
	}
	aI = fE
	goto bp
dR:
	lU = m.G2
	lV = m.G2
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lW - 36
	lX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = *(*int32)(unsafe.Add(a, uint32(P)))
	lZ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	l2 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l3 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	l4 = *(*int32)(unsafe.Add(a, uint32(P)+20))
	l5 = *(*int32)(unsafe.Add(a, uint32(P)+24))
	l6 = *(*int32)(unsafe.Add(a, uint32(P)+28))
	l7 = *(*int32)(unsafe.Add(a, uint32(P)+32))
	l8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	a1 = lY
	c7 = l8
	c8 = lZ
	c9 = l2
	da = l3
	db = l4
	ft = l5
	dc = l6
	dd = l7
	goto dS
C:
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = fD
	mu = m.G2
	mv = m.G2
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = mw + 4
	mx = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = fA
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c7
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = c9
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = da
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = db
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = fB
	*(*int32)(unsafe.Add(a, uint32(Q)+32)) = fC
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA + 36
	fE = 0
	goto B
dT:
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc - 4
	md = m.G2
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	de = mf
	goto dU
dV:
	mh = m.G0
	df = mh - 16
	m.G0 = df
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = a1
	ac = df
	goto dW
dX:
	m.StepsLeft = c - 1
	mj = Fn6092(m, a1)
	a = m.M
	c = m.StepsLeft
	mk = m.G1
	if mk == 1 {
		fA = a1
		fB = dc
		fC = dd
		fD = 0
		goto C
	}
	dg = mj
	goto dY
dZ:
	fv = ac + 12
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = fv
	*(*int32)(unsafe.Add(a, uint32(fv))) = dg
	fw = 1
	an = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if an&fw != 0 {
		goto d4
	}
	di = *(*int32)(unsafe.Add(a, uint32(an)))
	if di&8192 != 0 {
		goto d5
	}
	dj = -1
d6:
	if di&16384 == 0 {
		goto d7
	}
	dk = int32(uint32(di)>>15) & 511
	dl = dj
	dm = an + 12
D:
	bC = dm
	dn = dk
	do = dl
	goto d0
d4:
	fx = 1
	dh = an >> 31
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = an>>(uint(fx)%32) ^ dh - dh
	dk = fw
	dl = dh | fx
	dm = ac + 8
	goto D
d5:
	dj = 1
	goto d6
d7:
	mm = *(*int32)(unsafe.Add(a, uint32(an+12)))
	mn = *(*int32)(unsafe.Add(a, uint32(an+16)))
	dk = mm
	dl = dj
	dm = mn
	goto D
d1:
	m.StepsLeft = c - 1
	mp = Fn3266(m, do, bC, dn, c7, c8, c9, da, db)
	a = m.M
	c = m.StepsLeft
	fy = 1
	mq = m.G1
	if mq == fy {
		fA = bC
		fB = dn
		fC = do
		fD = fy
		goto C
	}
	fz = mp
	goto d2
d3:
	m.G0 = ac + 16
	fE = fz
	goto B
bq:
	switch aI + 1 {
	case 0:
		goto d8
	case 1:
		fH = aI
		dw = bQ
		goto E
	default:
	}
	mD = base.B2i32(aI != 1)
	if aI != 1 {
		dp = mD
		goto n
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+232))
	fG = base.B2i32(4611686018427387903 < uint64(bS))
	if 4611686018427387903 < uint64(bS) {
		dp = fG
		goto n
	}
	f6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS<<(uint(f6)%64) | f6
	aJ = v
	aK = fG
	ar = bS
	goto f
E:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dw
	aJ = v
	aK = fH
	ar = dw
	goto f
n:
	fH = dp
	dw = base.I64_extend_i32_u(v)
	goto E
d8:
	bR = *(*int64)(unsafe.Add(a, uint32(b)+232))
	fF = base.B2i32(4611686018427387904 < uint64(bR))
	if 4611686018427387904 < uint64(bR) {
		dp = fF
		goto n
	}
	f5 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f5 - bR<<(uint(f5)%64)
	aJ = v
	aK = fF
	ar = bR
	goto f
br:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = base.I64_extend_i32_u(v)
	goto bs
bt:
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = m6
	bD = b + 40
	bE = b + 32
	goto bu
bv:
	m.StepsLeft = c - 1
	Fn8206(m, d, bD, bE)
	a = m.M
	c = m.StepsLeft
	mH = m.G1
	if mH == 1 {
		f = d
		g = bD
		h = bE
		i = al
		j = am
		l = ar
		k = 19
		goto a
	}
	goto bw
bx:
	m.G0 = b + 240
	m.StepsLeft = c
	return
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dq
	mK = *(*int32)(unsafe.Add(a, _consts[21]))
	dr = mK
	ds = b - -64
	goto bA
bB:
	m.StepsLeft = c - 1
	Fn3987(m, dr, 16819530, ds)
	a = m.M
	c = m.StepsLeft
	mM = m.G1
	if mM == 1 {
		f = dr
		g = ds
		h = dq
		i = fJ
		j = fK
		l = f7
		k = 20
		goto a
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, jv, jw, jx, jy, jz, E, jA, jB, jC, jD, jE, jF, jG, jH, jI int32
	var jJ, c, d, w, eY, ae, F, eZ, e0, z, i, jK, jL, jM, jN, jO int32
	var jP, jQ, g, jR, jS, e1, e2, aO, bk, e, jT, aP, jU, jV, e3, cE int32
	var jW, jX, jY, jZ, j0, e4, j1, j2, e5, e6, j3, j4, j5, j6, j7, j8 int32
	var j9, e7, ka, kb, e8, kc, bl, bm, kd, ke, e9, bn, kf, fa, kg, kh int32
	var fb, cF, ki, kj, kk, kl, km, kn, ko, fc, kp, kq, kr, fd, ks, af int32
	var kt, ku, fe, cG, cH, cI, kv, kw, ff, kx, fg, cJ, bo, ky, fh, ax int32
	var aQ, kz, cK, fi, kA, kB, cL, cM, bp, fj, fk, fl, fm, fn, cN, fo int32
	var fp, fq, cO, fr, cP, fs, ft, kC, cQ, kD, aR, kE, kF, cR, kG, cS int32
	var bq, kH, br, kI, aS, kJ, kK, kL, kM, kN, bs, kO, kP, kQ, kR, bt int32
	var fu, fv, fw, kS, kT, kU, kV, kW, kX, kY, fx, kZ, k0, cT, fy, fz int32
	var fA, fB, fC, k1, bu, k2, fD, bv, fE, bw, k3, fF, k4, fG, fH, fI int32
	var fJ, fK, k5, cU, cV, k6, fL, k7, k8, k9, la, lb, lc, ld, le, bx int32
	var lf, lg, lh, li, fM, lj, lk, fN, ay, aT, h, ll, fO, lm, cW, ln int32
	var lo, lp, lq, lr, fP, ls, lt, fQ, fR, lu, lv, lw, lx, ly, lz, lA int32
	var fS, lB, lC, fT, lD, by, bz, lE, lF, fU, bA, lG, fV, lH, lI, fW int32
	var cX, lJ, lK, lL, lM, lN, lO, lP, fX, lQ, lR, lS, fY, lT, V, lU int32
	var lV, fZ, f0, f1, cY, cZ, lW, lX, lY, f2, bB, c0, aU, lZ, f3, bC int32
	var al, l3, c1, f4, l4, l5, c2, c3, bD, f5, f6, f7, f8, f9, c4, ga int32
	var gb, gc, c5, gd, c6, ge, gf, l6, bE, l7, am, c7, gg, gh, l8, gi int32
	var l9, ma, aV, c8, bF, gj, gk, c9, gl, gm, da, db, dc, gn, gp, gq int32
	var dd, de, df, gr, gs, gt, mb, gu, mc, gv, md, bG, bH, gw, me, gx int32
	var mf, mg, gy, mh, dg, gz, gA, mi, gB, mj, dh, di, dj, dk, bI, az int32
	var aA, mk, ml, mm, an, mn, gC, gD, gE, dl, mo, mp, aW, bJ, mq, mr int32
	var ms, dm, mt, aB, aX, bK, bL, bM, mu, mv, gF, dn, gG, aY, aZ, mw int32
	var gH, do, dp, dq, bN, gI, gJ, gK, gL, gM, dr, gN, gO, ds, gP, gQ int32
	var dt, gR, gS, mx, du, gT, dv, my, a0, dw, mz, gU, mA, mB, mC, mD int32
	var mE, dx, mF, mG, mH, dy, dz, dA, mI, mJ, mK, mL, mM, mN, mO, gV int32
	var mP, bO, mQ, gW, mR, mS, gX, mT, mU, mV, mW, mX, mY, mZ, dB, m0 int32
	var m1, m2, gY, m3, ao, m4, m5, dC, m6, m7, gZ, dD, m8, m9, na, nb int32
	var nc, nd, dE, ne, nf, ng, dF, a1, dG, nh, ni, nj, nk, nl, nm, nn int32
	var g0, no, g1, dH, np, g2, nq, nr, ns, nt, nu, nv, nw, nx, dI, ny int32
	var nz, nA, g3, nB, g4, dJ, f, dK, a2, W, nC, nD, aC, a3, nE, g5 int32
	var nF, dL, nG, nH, nI, nJ, nK, g6, nL, nM, g7, g8, nN, nO, nP, nQ int32
	var nR, nS, nT, g9, nU, nV, ha, nW, bP, bQ, nX, nY, hb, bR, nZ, hc int32
	var n0, n1, hd, dM, n2, n3, n4, n5, n6, n7, n8, he, n9, oa, ob, hf int32
	var oc, X, od, oe, hg, hh, hi, dN, dO, of, og, oh, hj, bS, a4, a5 int32
	var oi, oj, a6, ok, hk, ol, hl, dP, om, on, oo, op, oq, bT, or, os int32
	var ot, ou, ag, dQ, bU, dR, ov, ow, ox, oy, oz, oA, oB, bV, oC, hm int32
	var hn, oD, oE, ap, oF, ho, oG, hp, oH, hq, dS, aq, oI, oJ, hr, oK int32
	var hs, oL, dT, oM, dU, ht, hu, hv, hw, hx, hy, hz, hA, bW, hB, dV int32
	var oN, hC, oO, oP, hD, oQ, oR, dW, dX, dY, dZ, d0, oS, oT, oU, oV int32
	var oW, oX, bX, oY, oZ, o0, hE, o1, A, o2, o3, aD, a7, o4, hF, o5 int32
	var d1, o6, o7, o8, o9, pa, hG, pb, pc, hH, hI, pd, pe, pf, pg, ph int32
	var pi, pj, hJ, pk, pl, hK, pm, bY, bZ, pn, po, hL, b0, pp, hM, pq int32
	var pr, hN, d2, ps, pt, pu, pv, pw, px, py, hO, pz, pA, pB, hP, pC int32
	var Y, pD, pE, hQ, hR, hS, d3, d4, pF, pG, pH, hT, b1, aE, aF, pI int32
	var pJ, d5, d6, pK, pL, x, a8, B, ar, pM, d7, hU, pN, pO, d8, d9 int32
	var b2, hV, hW, hX, hY, hZ, ea, h0, h1, h2, eb, h3, ec, h4, h5, pP int32
	var ed, pQ, b3, pR, h6, pS, pT, h7, pU, Z, pV, ee, pW, pX, pY, pZ int32
	var p0, b4, p1, p2, p3, p4, ah, ef, b5, eg, p5, p6, p7, p8, p9, qa int32
	var qb, b6, qc, h8, h9, qd, qe, as, qf, ia, qg, ib, qh, ic, eh, at int32
	var qi, qj, id, qk, ie, ql, ei, qm, ej, ig, ih, ii, ij, ik, il, im int32
	var in, b7, io, ek, qn, ip, qo, qp, iq, qq, qr, el, em, en, eo, ep int32
	var qs, qt, qu, qv, qw, qx, b8, qy, qz, qA, ir, qB, v, qC, eq, qD int32
	var qE, qF, qG, qH, b9, qI, qJ, qK, qL, er, es, is, it, qM, qN, qO int32
	var qP, qQ, qR, qS, iu, qT, qU, iv, et, iw, qV, qW, ix, eu, a9, qX int32
	var iy, qY, qZ, q0, q1, q2, q3, q4, q5, ca, q6, q7, q8, q9, ra, rb int32
	var rc, y, rd, iz, re, iA, rf, au, iB, ev, ai, iC, rg, cb, cc, cd int32
	var aG, G, H, rh, ew, ri, rj, rk, rl, rm, ce, rn, ro, rp, rq, ba int32
	var ex, iD, iE, rr, rs, rt, ru, rv, rw, rx, iF, ry, rz, iG, ey, iH int32
	var rA, rB, iI, iJ, ez, eA, bb, rC, iK, rD, rE, rF, rG, rH, rI, rJ int32
	var rK, cf, rL, rM, rN, iL, rO, iM, rP, cg, rQ, eB, eC, rR, rS, eD int32
	var rT, rU, bc, rV, iN, rW, eE, rX, rY, rZ, r0, r1, iO, r2, r3, iP int32
	var iQ, r4, r5, r6, r7, r8, r9, sa, iR, sb, sc, iS, sd, ch, ci, se int32
	var sf, iT, cj, sg, iU, sh, si, iV, eF, sj, sk, sl, sm, sn, so, sp int32
	var iW, sq, sr, ss, iX, st, aa, su, sv, iY, iZ, i0, eG, eH, sw, sx int32
	var sy, i1, eI, av, aj, sz, sA, eJ, ck, sB, sC, sD, I, ab, bd, eK int32
	var aH, aI, aw, sE, sF, sG, ac, sH, sI, sJ, sK, ak, i2, i3, eL, ad int32
	var i4, i5, sL, cl, cm, cn, co, aJ, aK, aL, aM, sM, eM, sN, sO, sP int32
	var sQ, sR, cp, sS, sT, sU, sV, be, eN, i6, i7, sW, sX, sY, sZ, s0 int32
	var s1, s2, i8, s3, s4, i9, eO, ja, s5, s6, jb, jc, eP, eQ, bf, s7 int32
	var jd, s8, s9, ta, tb, tc, td, te, tf, cq, tg, th, ti, tj, tk, tl int32
	var tm, J, K, L, N, O, P, Q, R, C, S, T, tn, to, cr, tp int32
	var tq, eR, tr, je, ts, cs, ct, cu, bg, cv, cw, cx, cy, bh, cz, cA int32
	var tt, jf, bi, jg, jh, ji, jj, jk, jl, cB, jm, jn, tu, cC, tv, eS int32
	var bj, tw, eT, jo, tx, ty, eU, jp, tz, tA, eV, jq, tB, tC, jr, cD int32
	var eW, eX, js, tD, tE, aN, tF, tG, tH, j, k, l, n, o, p, q int32
	var r, s, t, u, tI, tJ, tK, tL, tM, tN, U, tO, tP, tQ int32
	var jt, ju int64
	D = 0
	jv = m.G1
	if jv == 2 {
		goto ab
	}
	c = l0
	d = l1
	w = l2
	eY = D
	ae = D
	F = D
	eZ = D
	e0 = D
	z = D
	i = D
ac:
	jK = m.G1
	if jK == 2 {
		goto ad
	}
	g = D
ae:
	jR = m.G1
	if jR == 0 {
		goto af
	}
	aO = eY
	bk = eZ
	e = e0
ag:
	jT = m.G1
	if jT == 0 {
		goto ah
	}
	aP = bk
ai:
	jU = m.G1
	if jU|aP == 0 {
		cJ = aP
		bo = c + 16
		goto m
	}
	jV = m.G1
	e3 = 0
	if base.B2i32(jV == e3)|base.B2i32(g == e3) != 0 {
		goto aj
	}
	af = aO
ak:
	kt = m.G1
	if kt == 0 {
		goto al
	}
	cI = aP
am:
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(g == 1) != 0 {
		goto an
	}
	fg = af
ao:
	cJ = cI
	bo = fg
m:
	ky = m.G1
	if ky == 0 {
		goto ap
	}
	ax = bo
	aQ = cJ
aq:
	kz = m.G1
	if kz == 0 {
		goto ar
	}
	cS = ax
	bq = aQ
as:
	kH = m.G1
	if kH == 0 {
		goto at
	}
	br = bq
au:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(g == 2) != 0 {
		goto av
	}
aw:
	fM = br
ax:
	lj = m.G1
	if lj == 0 {
		goto ay
	}
	ay = cS
	aT = ae
	h = fM
az:
	ll = m.G1
	if aT != 0 {
		goto aA
	}
	fO = 1
aB:
	if fO == 0 {
		bB = ay
		c0 = aT
		aU = F
		goto n
	}
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(g == 3) != 0 {
		goto aC
	}
	V = aT
aD:
	lU = m.G1
	if lU == 0 {
		goto aE
	}
	cZ = F
aF:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(g == 4) != 0 {
		goto aG
	}
	f2 = ay
aH:
	bB = f2
	c0 = V
	aU = cZ
n:
	lZ = m.G1
	if lZ == 0 {
		goto aI
	}
	bC = bB
	al = c0
aJ:
	l3 = m.G1
	if l3 == 0 {
		goto aK
	}
	dk = bC
	bI = al
	az = aU
	aA = z
aL:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(g == 5) != 0 {
		goto aM
	}
	an = dk
aN:
	mn = m.G1
	if mn == 0 {
		goto aO
	}
	aW = w
	bJ = bI
aP:
	mq = m.G1
	if base.B2i32(mq == 0)|base.B2i32(g == 6) != 0 {
		goto aQ
	}
	dm = an
aR:
	mt = m.G1
	if mt == 0 {
		dJ = aW
		f = dm
		dK = bJ
		a2 = az
		W = aA
		goto o
	}
	aB = aW
	aX = dm
	bK = bJ
	bL = az
	bM = aA
aS:
	mu = m.G1
	if mu == 0 {
		goto aT
	}
	gF = aB
	dn = aX
	gG = bK
	aY = bL
	aZ = bM
aU:
	mw = m.G1
	if mw == 0 {
		goto aV
	}
	a0 = gF
	dw = gG
aW:
	mz = m.G1
	if base.B2i32(mz == 0)|base.B2i32(g == 7) != 0 {
		goto aX
	}
	ao = dn
aY:
	m4 = m.G1
	if m4 == 0 {
		goto aZ
	}
	dD = dw
a0:
	m8 = m.G1
	if base.B2i32(m8 == 0)|base.B2i32(g == 8) != 0 {
		goto a1
	}
	g4 = a0
a2:
	dJ = g4
	f = ao
	dK = dD
	a2 = aY
	W = aZ
o:
	nC = m.G1
	if nC == 0 {
		goto a3
	}
	aC = dJ
	a3 = dK
a4:
	nE = m.G1
	if a3 != 0 {
		goto a5
	}
	g5 = 1
a6:
	if g5 == 0 {
		bS = aC
		a4 = a3
		a5 = a2
		goto p
	}
	nF = m.G1
	if base.B2i32(nF == 0)|base.B2i32(g == 9) != 0 {
		goto a7
	}
	X = a3
a8:
	od = m.G1
	if od == 0 {
		goto a9
	}
	dO = a2
ba:
	of = m.G1
	if base.B2i32(of == 0)|base.B2i32(g == 10) != 0 {
		goto bb
	}
	hj = aC
bc:
	bS = hj
	a4 = X
	a5 = dO
p:
	oi = m.G1
	if oi == 0 {
		goto bd
	}
	a6 = bS
be:
	ok = m.G1
	if a6 != 0 {
		goto bf
	}
	hk = 1
bg:
	if hk == 0 {
		x = a6
		a8 = a4
		B = a5
		ar = W
		goto d
	}
	ol = m.G1
	if base.B2i32(ol == 0)|base.B2i32(g == 11) != 0 {
		goto bh
	}
	A = a6
bi:
	o2 = m.G1
	if o2 == 0 {
		goto bj
	}
	aD = a4
	a7 = a5
bk:
	o4 = m.G1
	if a7 != 0 {
		goto bl
	}
	hF = 1
bm:
	if hF == 0 {
		b1 = aD
		aE = a7
		aF = W
		goto q
	}
	o5 = m.G1
	if base.B2i32(o5 == 0)|base.B2i32(g == 12) != 0 {
		goto bn
	}
	Y = a7
bo:
	pD = m.G1
	if pD == 0 {
		goto bp
	}
	d4 = W
bq:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(g == 13) != 0 {
		goto br
	}
	hT = aD
bs:
	b1 = hT
	aE = Y
	aF = d4
q:
	pI = m.G1
	if pI == 0 {
		goto bt
	}
	d6 = b1
bu:
	pK = m.G1
	if base.B2i32(pK == 0)|base.B2i32(g == 14) != 0 {
		goto bv
	}
bw:
	x = A
	a8 = d6
	B = aE
	ar = aF
d:
	pM = m.G1
	if pM == 0 {
		goto bx
	}
	b3 = a8
by:
	pR = m.G1
	if pR == 0 {
		goto bz
	}
	Z = b3
bA:
	pV = m.G1
	if base.B2i32(pV == 0)|base.B2i32(g == 15) != 0 {
		goto bB
	}
	v = ar
bC:
	qC = m.G1
	if base.B2i32(qC == 0)|base.B2i32(g == 16) != 0 {
		goto bD
	}
bE:
	ra = m.G1
	if base.B2i32(ra == 0)|base.B2i32(g == 17) != 0 {
		goto bF
	}
	y = i
bG:
	rd = m.G1
	if rd == 0 {
		goto bH
	}
	aG = x
	G = Z
	H = B
bI:
	rh = m.G1
	if base.B2i32(rh == 0)|base.B2i32(g == 18) != 0 {
		goto bJ
	}
	iM = d
bK:
	rP = m.G1
	if rP != 0 {
		goto bL
	}
	cg = base.B2i32(f == 0)
bM:
	rQ = m.G1
	if rQ == 0 {
		goto bN
	}
	eC = cg
bO:
	rR = m.G1
	if base.B2i32(rR == 0)|base.B2i32(g == 19) != 0 {
		goto bP
	}
bQ:
	eD = eC
r:
	rT = m.G1
	if rT == 0 {
		goto bR
	}
	bc = eD
bS:
	rV = m.G1
	if bc != 0 {
		goto bT
	}
	iN = 1
bU:
	if iN == 0 {
		eI = bc
		av = aG
		aj = h
		goto s
	}
	rW = m.G1
	if base.B2i32(rW == 0)|base.B2i32(g == 20) != 0 {
		goto bV
	}
	aa = bc
bW:
	su = m.G1
	if su == 0 {
		goto bX
	}
	eH = aG
bY:
	sw = m.G1
	if base.B2i32(sw == 0)|base.B2i32(g == 21) != 0 {
		goto bZ
	}
	i1 = h
b0:
	eI = aa
	av = eH
	aj = i1
s:
	sz = m.G1
	if sz == 0 {
		goto b1
	}
	ck = eI
b2:
	sB = m.G1
	if base.B2i32(sB == 0)|base.B2i32(g == 22) != 0 {
		goto b3
	}
b4:
	sD = m.G1
	if sD == 0 {
		J = c
		K = ck
		L = av
		N = f
		O = G
		P = H
		Q = aj
		R = g
		C = e
		S = v
		T = y
		goto b
	}
	I = ck
	ab = av
	bd = G
	eK = H
	aH = aj
	aI = v
	aw = y
b5:
	sE = m.G1
	if base.B2i32(sE == 0)|base.B2i32(g == 23) != 0 {
		goto b6
	}
	ac = eK
b7:
	sH = m.G1
	if sH == 0 {
		goto b8
	}
	aJ = c
	aK = bd
	aL = aH
	aM = aI
b9:
	sM = m.G1
	if base.B2i32(sM == 0)|base.B2i32(g == 24) != 0 {
		goto ca
	}
cb:
	tk = m.G1
	if tk == 0 {
		goto cc
	}
cd:
	tl = m.G1
	if base.B2i32(tl == 0)|base.B2i32(g == 25) != 0 {
		goto ce
	}
cf:
	J = aJ
	K = I
	L = ab
	N = f
	O = aK
	P = ac
	Q = aL
	R = g
	C = e
	S = aM
	T = aw
b:
	tn = m.G1
	if tn == 0 {
		goto cg
	}
ch:
	cs = J
	ct = K
	cu = L
	bg = N
	cv = O
	cw = P
	cx = Q
	cy = R
	bh = C
	cz = S
	cA = T
e:
	tt = m.G1
	if tt == 0 {
		goto ci
	}
	jf = cs
	bi = ct
	jg = cu
	jh = bg
	ji = cv
	jj = cw
	jk = cx
	jl = cy
	cB = bh
	jm = cz
	jn = cA
cj:
	tu = m.G1
	if tu == 0 {
		goto ck
	}
cl:
	tF = m.G1
	if base.B2i32(tF == 0)|base.B2i32(jl == 26) != 0 {
		goto cm
	}
cn:
	tH = m.G1
	if tH == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy - 40
	jz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(E)))
	jB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(E)+16))
	jE = *(*int32)(unsafe.Add(a, uint32(E)+20))
	jF = *(*int32)(unsafe.Add(a, uint32(E)+24))
	jG = *(*int32)(unsafe.Add(a, uint32(E)+28))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(E)+36))
	jJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = jA
	d = jJ
	w = jB
	eY = jC
	ae = jD
	F = jF
	eZ = jE
	e0 = jG
	z = jH
	i = jI
	goto ac
a:
	tI = m.G2
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	*(*int32)(unsafe.Add(a, uint32(tJ))) = u
	tK = m.G2
	tL = m.G2
	tM = *(*int32)(unsafe.Add(a, uint32(tL)))
	*(*int32)(unsafe.Add(a, uint32(tK))) = tM + 4
	tN = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(tN)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(U)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+36)) = t
	tO = m.G2
	tP = m.G2
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	*(*int32)(unsafe.Add(a, uint32(tO))) = tQ + 40
	m.StepsLeft = b
	return 0
ad:
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN - 4
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	g = jQ
	goto ae
af:
	jS = m.G0
	e1 = jS - 16
	m.G0 = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = e2
	bk = base.B2i32(e2&31 == 0)
	e = e1
	goto ag
ah:
	if bk != 0 {
		jf = c
		bi = d
		jg = w
		jh = aO
		ji = ae
		jj = F
		jk = bk
		jl = g
		cB = e
		jm = z
		jn = i
		goto cj
	}
	aP = base.B2i32(aO&16384 == 0)
	goto ai
aj:
	cE = 0
	jW = m.G1
	if jW == 2 {
		goto cp
	}
	e5 = cE
	e6 = cE
cq:
	j3 = m.G1
	if j3 == 2 {
		goto cr
	}
	e7 = cE
cs:
	ka = m.G1
	if ka == 0 {
		goto ct
	}
	bl = e5
	bm = e6
cu:
	kd = m.G1
	if kd == 0 {
		goto cv
	}
	bn = bl
cw:
	kf = m.G1
	fa = 0
	if base.B2i32(kf == fa)|base.B2i32(e7 == fa) != 0 {
		goto cx
	}
	fb = bn
cy:
	cF = fb
t:
	ki = m.G1
	if ki == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ks = m.G1
	if ks == 1 {
		j = c
		k = d
		l = w
		n = aO
		o = ae
		p = F
		q = aP
		r = e
		s = z
		t = i
		u = 0
		goto a
	}
	af = fd
	goto ak
cp:
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ - 8
	j0 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(e4)))
	j2 = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = j1
	e6 = j2
	goto cq
cA:
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = 0
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 4
	ko = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = bn
	*(*int32)(unsafe.Add(a, uint32(fc)+4)) = bm
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr + 8
	fd = 0
	goto u
cr:
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 - 4
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	e7 = j9
	goto cs
ct:
	kb = m.G0
	e8 = kb - 16
	m.G0 = e8
	kc = *(*int32)(unsafe.Add(a, _consts[86]))
	bl = kc
	bm = e8
	goto cu
cv:
	if bl == 0 {
		goto cB
	}
	ke = *(*int32)(unsafe.Add(a, _consts[87]))
	if ke == 0 {
		cF = bl
		goto t
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = e9
	bn = e9
	goto cw
cB:
	cF = 18707968
	goto t
cx:
	m.StepsLeft = b - 1
	kg = Fn8859(m, bn)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		goto cA
	}
	fb = kg
	goto cy
cz:
	m.G0 = bm + 16
	fd = cF
	goto u
al:
	ku = base.B2i32(af == 0)
	if af == 0 {
		cH = ku
		goto f
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(af+72))))
	if fe != 0 {
		cH = fe
		goto f
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(af+73))))
	if cG != 0 {
		cH = cG
		goto f
	}
	cJ = cG
	bo = c + 16
	goto m
f:
	cI = cH
	goto am
an:
	m.StepsLeft = b - 1
	kw = Fn3386(m, c, af)
	a = m.M
	b = m.StepsLeft
	ff = 1
	kx = m.G1
	if kx == ff {
		j = c
		k = d
		l = w
		n = af
		o = ae
		p = F
		q = cI
		r = e
		s = z
		t = i
		u = ff
		goto a
	}
	fg = kw
	goto ao
ap:
	fh = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	ax = fh
	aQ = base.B2i32(fh == 0)
	goto aq
ar:
	if aQ != 0 {
		cR = ax
		goto g
	}
	cK = 0
	fi = ax + 20
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if kA&1 == cK {
		goto cC
	}
	cL = fi
cD:
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM <= 0 {
		cQ = cK
		goto v
	}
	if 174 < uint32(d) {
		goto cE
	}
	bp = d
cF:
	fj = *(*int32)(unsafe.Add(a, uint32(cL+12)))
	fk = 2
	fl = fj + cM<<(uint(fk)%32)
	fm = 1
	fn = cM - fm
	cN = bp & fn
	fo = *(*int32)(unsafe.Add(a, uint32(fl+cN<<(uint(fk)%32))))
	if bp != int32(uint32(fo)>>(uint(fm)%32)) {
		goto cG
	}
	ft = cN
cH:
	kC = *(*int32)(unsafe.Add(a, uint32(fj+ft<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = kC
	cQ = 1
v:
	if cQ == 0 {
		cR = ax
		goto g
	}
	kD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(kD+8)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+2)))
	if kE&128 != 0 {
		cR = aR
		goto g
	}
	if w == 0 {
		cs = c
		ct = d
		cu = w
		bg = aR
		cv = ae
		cw = F
		cx = aQ
		cy = g
		bh = e
		cz = z
		cA = i
		goto e
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = kF
	cs = c
	ct = d
	cu = w
	bg = aR
	cv = ae
	cw = F
	cx = aQ
	cy = g
	bh = e
	cz = z
	cA = i
	goto e
g:
	kG = *(*int32)(unsafe.Add(a, _consts[29]))
	cS = cR
	bq = kG
	goto as
cC:
	kB = *(*int32)(unsafe.Add(a, uint32(fi)))
	cL = kB
	goto cD
cE:
	bp = int32(uint32(d) >> 4)
	goto cF
cG:
	fp = cN
	fq = fo
	cO = 1
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fq&1 == 0 {
		cQ = cK
		goto v
	}
	fr = 1
	cP = (fp + cO) & fn
	fs = *(*int32)(unsafe.Add(a, uint32(fl+cP<<2)))
	if bp != int32(uint32(fs)>>(uint(fr)%32)) {
		fp = cP
		fq = fs
		cO = cO + fr
		goto cI
	}
	ft = cP
	goto cH
at:
	if bq != 0 {
		fM = bq
		goto ax
	}
	br = e + 8
	goto au
av:
	aS = 0
	kJ = m.G1
	if kJ == 2 {
		goto cJ
	}
	bt = br
	fu = aS
	fv = aS
	fw = aS
cK:
	kS = m.G1
	if kS == 2 {
		goto cL
	}
	fx = aS
cM:
	kZ = m.G1
	if kZ == 0 {
		goto cN
	}
	fD = aS
	bv = fu
	fE = fv
	bw = fw
cO:
	k3 = m.G1
	if k3 == 0 {
		goto cP
	}
	cV = fE
cQ:
	k6 = m.G1
	fL = 0
	if base.B2i32(k6 == fL)|base.B2i32(fx == fL) != 0 {
		goto cR
	}
w:
	k8 = m.G1
	if k8 == 0 {
		goto cS
	}
x:
	li = m.G1
	if li == 1 {
		j = c
		k = d
		l = w
		n = cS
		o = ae
		p = F
		q = br
		r = e
		s = z
		t = i
		u = 2
		goto a
	}
	goto aw
cJ:
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM - 16
	kN = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(kN)))
	kO = *(*int32)(unsafe.Add(a, uint32(bs)))
	kP = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	kQ = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	bt = kO
	fu = kR
	fv = kP
	fw = kQ
	goto cK
cT:
	k9 = m.G2
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(la))) = 0
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 4
	le = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bt
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = bv
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 16
	goto x
cL:
	kT = m.G2
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kV - 4
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	fx = kY
	goto cM
cN:
	k0 = m.G0
	cT = k0 - 16
	m.G0 = cT
	fy = *(*int32)(unsafe.Add(a, _consts[30]))
	fz = *(*int32)(unsafe.Add(a, _consts[29]))
	if fz != 0 {
		bu = fz
		goto y
	}
	fA = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(cT)+8)) = fA
	fB = 0
	fC = *(*int32)(unsafe.Add(a, uint32(fA+28)))
	if fC == fB {
		bu = fB
		goto y
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(fC+12)))
	bu = k1
y:
	k2 = *(*int32)(unsafe.Add(a, uint32(fy+44)))
	fD = base.B2i32(bu != k2)
	bv = cT
	fE = bu
	bw = fy
	goto cO
cP:
	if fD == 0 {
		goto cU
	}
	fH = *(*int32)(unsafe.Add(a, _consts[29]))
	if fH != 0 {
		cU = fH
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = fI
	fJ = 0
	fK = *(*int32)(unsafe.Add(a, uint32(fI+28)))
	if fK == fJ {
		cU = fJ
		goto z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(fK+12)))
	cU = k5
z:
	cV = cU
	goto cQ
cU:
	fF = bw + 48
	k4 = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = k4 + 1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	*(*int32)(unsafe.Add(a, uint32(bt))) = fG
	goto w
cR:
	m.StepsLeft = b - 1
	Fn9080(m, cV, bw, bt)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		goto cT
	}
	goto w
cS:
	m.G0 = bv + 16
	goto x
ay:
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	fN = c + 16
	ay = fN
	aT = lk & 64
	h = fN
	goto az
aA:
	fO = ll
	goto aB
aC:
	cW = 0
	ln = m.G1
	if ln == 2 {
		goto cV
	}
	fQ = cW
	fR = cW
cW:
	lu = m.G1
	if lu == 2 {
		goto cX
	}
	fS = cW
cY:
	lB = m.G1
	if lB == 0 {
		goto cZ
	}
	by = fQ
	bz = fR
c0:
	lE = m.G1
	if lE == 0 {
		goto c1
	}
	bA = by
c2:
	lG = m.G1
	fV = 0
	if base.B2i32(lG == fV)|base.B2i32(fS == fV) != 0 {
		goto c3
	}
	fW = bA
c4:
	cX = fW
A:
	lJ = m.G1
	if lJ == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	lT = m.G1
	if lT == 1 {
		j = c
		k = d
		l = w
		n = ay
		o = aT
		p = F
		q = h
		r = e
		s = z
		t = i
		u = 3
		goto a
	}
	V = fY
	goto aD
cV:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 8
	lr = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(fP)))
	lt = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	fQ = ls
	fR = lt
	goto cW
c6:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bA
	*(*int32)(unsafe.Add(a, uint32(fX)+4)) = bz
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 8
	fY = 0
	goto B
cX:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	fS = lA
	goto cY
cZ:
	lC = m.G0
	fT = lC - 16
	m.G0 = fT
	lD = *(*int32)(unsafe.Add(a, _consts[86]))
	by = lD
	bz = fT
	goto c0
c1:
	if by == 0 {
		goto c7
	}
	lF = *(*int32)(unsafe.Add(a, _consts[87]))
	if lF == 0 {
		cX = by
		goto A
	}
	fU = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = fU
	bA = fU
	goto c2
c7:
	cX = 18707968
	goto A
c3:
	m.StepsLeft = b - 1
	lH = Fn8859(m, bA)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto c6
	}
	fW = lH
	goto c4
c5:
	m.G0 = bz + 16
	fY = cX
	goto B
aE:
	lV = base.B2i32(V == 0)
	if V == 0 {
		cY = lV
		goto C
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(V+72))))
	if fZ != 0 {
		cY = fZ
		goto C
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(V+73))))
	f1 = base.B2i32(f0 != 1)
	if f0 != 1 {
		bB = ay
		c0 = V
		aU = f1
		goto n
	}
	cY = f1
C:
	cZ = cY
	goto aF
aG:
	m.StepsLeft = b - 1
	lX = Fn3386(m, c, V)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == 1 {
		j = c
		k = d
		l = w
		n = ay
		o = V
		p = cZ
		q = h
		r = e
		s = z
		t = i
		u = 4
		goto a
	}
	f2 = lX
	goto aH
aI:
	f3 = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	bC = base.B2i32(f3 == 0)
	al = f3
	goto aJ
aK:
	if bC != 0 {
		dh = bC
		di = aU
		dj = z
		goto D
	}
	c1 = 0
	f4 = al + 20
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if l4&1 == c1 {
		goto c8
	}
	c2 = f4
c9:
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3 <= 0 {
		bE = c1
		goto E
	}
	if 174 < uint32(d) {
		goto da
	}
	bD = d
db:
	f5 = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	f6 = 2
	f7 = f5 + c3<<(uint(f6)%32)
	f8 = 1
	f9 = c3 - f8
	c4 = bD & f9
	ga = *(*int32)(unsafe.Add(a, uint32(f7+c4<<(uint(f6)%32))))
	if bD != int32(uint32(ga)>>(uint(f8)%32)) {
		goto dc
	}
	gf = c4
dd:
	l6 = *(*int32)(unsafe.Add(a, uint32(f5+gf<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l6
	bE = 1
E:
	l7 = base.B2i32(bE == 0)
	if bE == 0 {
		dh = l7
		di = aU
		dj = z
		goto D
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(c7)+2)))
	gh = base.B2i32(gg&128 == 0)
	if gg&128 == 0 {
		aB = w
		aX = c7
		bK = al
		bL = am
		bM = gh
		goto aS
	}
	l8 = *(*int32)(unsafe.Add(a, _consts[29]))
	if l8 == 0 {
	}
	gi = al + 20
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if l9&1 == 0 {
		goto de
	}
	aV = gi
df:
	c8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if c8 <= 0 {
		goto F
	}
	if 174 < uint32(d) {
		goto dg
	}
	bF = d
dh:
	gj = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	gk = 2
	c9 = gj + c8<<(uint(gk)%32)
	gl = 1
	gm = c8 - gl
	da = bF & gm
	db = *(*int32)(unsafe.Add(a, uint32(c9+da<<(uint(gk)%32))))
	if bF != int32(uint32(db)>>(uint(gl)%32)) {
		goto di
	}
	df = da
	gr = db
dj:
	gs = c9 + df<<2
	if gr&1 == 0 {
		goto dk
	}
dl:
	gu = aV + 4
	mc = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = 1
	*(*int32)(unsafe.Add(a, uint32(gu))) = mc - gv
	*(*int32)(unsafe.Add(a, uint32(gj+df<<2))) = 0
	md = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = md & gv
F:
	bG = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if bG <= 0 {
		goto h
	}
	if bG != 1 {
		goto dm
	}
	gz = D
dn:
	gA = 12
	mi = *(*int32)(unsafe.Add(a, uint32(am+gA+gz*gA)))
	gB = mi + 4
	mj = *(*int32)(unsafe.Add(a, uint32(gB)))
	if mj == 10 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = 10
h:
	m.StepsLeft = b - 1
	Fn4609(m, am)
	a = m.M
	b = m.StepsLeft
	dh = c7
	di = am
	dj = gh
D:
	dk = dh
	bI = e + 4
	az = di
	aA = dj
	goto aL
c8:
	l5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	c2 = l5
	goto c9
da:
	bD = int32(uint32(d) >> 4)
	goto db
dc:
	gb = c4
	gc = ga
	c5 = 1
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gc&1 == 0 {
		bE = c1
		goto E
	}
	gd = 1
	c6 = (gb + c5) & f9
	ge = *(*int32)(unsafe.Add(a, uint32(f7+c6<<2)))
	if bD != int32(uint32(ge)>>(uint(gd)%32)) {
		gb = c6
		gc = ge
		c5 = c5 + gd
		goto do
	}
	gf = c6
	goto dd
de:
	ma = *(*int32)(unsafe.Add(a, uint32(gi)))
	aV = ma
	goto df
dg:
	bF = int32(uint32(d) >> 4)
	goto dh
di:
	dc = 1
	gn = da
	gp = db
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gp&1 == 0 {
		goto F
	}
	gq = 1
	dd = (dc + gn) & gm
	de = *(*int32)(unsafe.Add(a, uint32(c9+dd<<2)))
	if bF != int32(uint32(de)>>(uint(gq)%32)) {
		dc = dc + gq
		gn = dd
		gp = de
		goto dp
	}
	df = dd
	gr = de
	goto dj
dk:
	gt = aV + 8
	mb = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = mb - 1
	goto dl
dm:
	bH = am + 24
	gw = D
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	me = *(*int32)(unsafe.Add(a, uint32(bH-12)))
	gx = me + 4
	mf = *(*int32)(unsafe.Add(a, uint32(gx)))
	if mf != 10 {
		goto dr
	}
ds:
	mg = *(*int32)(unsafe.Add(a, uint32(bH)))
	gy = mg + 4
	mh = *(*int32)(unsafe.Add(a, uint32(gy)))
	if mh != 10 {
		goto dt
	}
du:
	dg = gw + 2
	if bG&2147483646 != dg {
		bH = bH + 24
		gw = dg
		goto dq
	}
	if bG&1 == 0 {
		goto h
	}
	gz = dg
	goto dn
dr:
	*(*int32)(unsafe.Add(a, uint32(gx))) = 10
	goto ds
dt:
	*(*int32)(unsafe.Add(a, uint32(gy))) = 10
	goto du
aM:
	m.StepsLeft = b - 1
	ml = Fn8663(m, c, d, bI, 0)
	a = m.M
	b = m.StepsLeft
	mm = m.G1
	if mm == 1 {
		j = c
		k = d
		l = w
		n = dk
		o = bI
		p = az
		q = h
		r = e
		s = aA
		t = i
		u = 5
		goto a
	}
	an = ml
	goto aN
aO:
	gC = 0
	gD = base.B2i32(w == gC)
	if gD == gC {
		goto dv
	}
	dl = gD
dw:
	mo = base.B2i32(an == 0)
	if an == 0 {
		gF = mo
		dn = an
		gG = dl
		aY = az
		aZ = aA
		goto aU
	}
	mp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aW = mp
	bJ = dl
	goto aP
dv:
	gE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(w))) = gE
	dl = gE
	goto dw
aQ:
	m.StepsLeft = b - 1
	mr = Fn8708(m, aW, d, an)
	a = m.M
	b = m.StepsLeft
	ms = m.G1
	if ms == 1 {
		j = c
		k = d
		l = aW
		n = an
		o = bJ
		p = az
		q = h
		r = e
		s = aA
		t = i
		u = 6
		goto a
	}
	dm = mr
	goto aR
aT:
	if aB == 0 {
		J = c
		K = d
		L = aB
		N = aX
		O = bK
		P = bL
		Q = h
		R = g
		C = e
		S = bM
		T = i
		goto b
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = mv
	J = c
	K = d
	L = aB
	N = aX
	O = bK
	P = bL
	Q = h
	R = g
	C = e
	S = bM
	T = i
	goto b
aV:
	gH = *(*int32)(unsafe.Add(a, _consts[30]))
	do = gH + 652
	dp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(do)))
	if dq <= dp {
		du = dp
		goto G
	}
	if 174 < uint32(d) {
		goto dx
	}
	bN = d
dy:
	gI = *(*int32)(unsafe.Add(a, uint32(gH+664)))
	gJ = 2
	gK = gI + dq<<(uint(gJ)%32)
	gL = 1
	gM = dq - gL
	dr = bN & gM
	gN = *(*int32)(unsafe.Add(a, uint32(gK+dr<<(uint(gJ)%32))))
	if bN != int32(uint32(gN)>>(uint(gL)%32)) {
		goto dz
	}
	gS = dr
dA:
	mx = *(*int32)(unsafe.Add(a, uint32(gI+gS<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = mx
	du = 1
G:
	gT = 0
	dv = base.B2i32(du == gT)
	if dv == gT {
		goto dB
	}
	a0 = do
	dw = dv
	goto aW
dx:
	bN = int32(uint32(d) >> 4)
	goto dy
dz:
	gO = dr
	ds = 1
	gP = gN
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gP&1 == 0 {
		du = dp
		goto G
	}
	gQ = 1
	dt = (gO + ds) & gM
	gR = *(*int32)(unsafe.Add(a, uint32(gK+dt<<2)))
	if bN != int32(uint32(gR)>>(uint(gQ)%32)) {
		gO = dt
		ds = ds + gQ
		gP = gR
		goto dC
	}
	gS = dt
	goto dA
dB:
	my = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = do
	f = my
	dK = dv
	a2 = aY
	W = aZ
	goto o
aX:
	gU = 2
	mA = m.G1
	if mA == gU {
		goto dD
	}
	dy = 6
	dz = gU
	dA = 20
dE:
	mI = m.G1
	if mI == 2 {
		goto dF
	}
	gV = 0
dG:
	mP = m.G1
	if mP == 0 {
		goto dH
	}
	bO = dy
dI:
	mQ = m.G1
	gW = 0
	if base.B2i32(mQ == gW)|base.B2i32(gV == gW) != 0 {
		goto dJ
	}
	gX = bO
dK:
	mT = m.G1
	if mT == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m3 = m.G1
	if m3 == 1 {
		j = c
		k = d
		l = a0
		n = dn
		o = dw
		p = aY
		q = h
		r = e
		s = aZ
		t = i
		u = 7
		goto a
	}
	ao = gY
	goto aY
dD:
	mB = m.G2
	mC = m.G2
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mD - 12
	mE = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(dx)))
	mG = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	mH = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	dy = mF
	dz = mG
	dA = mH
	goto dE
dM:
	mU = m.G2
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = 0
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY + 4
	mZ = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bO
	*(*int32)(unsafe.Add(a, uint32(dB)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dB)+8)) = dA
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 12
	gY = 0
	goto H
dF:
	mJ = m.G2
	mK = m.G2
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = mL - 4
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	gV = mO
	goto dG
dH:
	bO = dy<<12 | 256 | 26
	goto dI
dJ:
	m.StepsLeft = b - 1
	mR = Fn4457(m, dz, bO, dA)
	a = m.M
	b = m.StepsLeft
	mS = m.G1
	if mS == 1 {
		goto dM
	}
	gX = mR
	goto dK
dL:
	gY = gX
	goto H
aZ:
	m5 = m.G0
	dC = m5 - 16
	m.G0 = dC
	m6 = *(*int32)(unsafe.Add(a, _consts[29]))
	if m6 == 0 {
		goto dN
	}
dO:
	m.G0 = dC + 16
	*(*int32)(unsafe.Add(a, uint32(ao+16))) = 2
	*(*int32)(unsafe.Add(a, uint32(ao+12))) = d
	gZ = ao + 8
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
	dD = gZ
	goto a0
dN:
	m7 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(dC)+12)) = m7
	goto dO
a1:
	m9 = m.G1
	if m9 == 2 {
		goto dP
	}
	dF = a0
	a1 = d
	dG = ao
dQ:
	nh = m.G1
	if nh == 2 {
		goto dR
	}
	g0 = 0
dS:
	no = m.G1
	if no == 0 {
		goto dT
	}
	dH = a1
dU:
	np = m.G1
	g2 = 0
	if base.B2i32(np == g2)|base.B2i32(g0 == g2) != 0 {
		goto dV
	}
dW:
	nr = m.G1
	if nr == 0 {
		goto dX
	}
	base.Wasm_trap_unreachable()
	for {
	}
I:
	nB = m.G1
	if nB == 1 {
		j = c
		k = d
		l = a0
		n = ao
		o = dD
		p = aY
		q = h
		r = e
		s = aZ
		t = i
		u = 8
		goto a
	}
	g4 = g3
	goto a2
dP:
	na = m.G2
	nb = m.G2
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	*(*int32)(unsafe.Add(a, uint32(na))) = nc - 12
	nd = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(nd)))
	ne = *(*int32)(unsafe.Add(a, uint32(dE)))
	nf = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	dF = ne
	a1 = nf
	dG = ng
	goto dQ
dY:
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nt))) = 0
	nu = m.G2
	nv = m.G2
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	*(*int32)(unsafe.Add(a, uint32(nu))) = nw + 4
	nx = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(nx)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dF
	*(*int32)(unsafe.Add(a, uint32(dI)+4)) = dH
	*(*int32)(unsafe.Add(a, uint32(dI)+8)) = dG
	ny = m.G2
	nz = m.G2
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	*(*int32)(unsafe.Add(a, uint32(ny))) = nA + 12
	g3 = 0
	goto I
dR:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	g0 = nn
	goto dS
dT:
	if 174 < uint32(a1) {
		goto dZ
	}
	g1 = a1
d0:
	dH = g1
	goto dU
dZ:
	g1 = int32(uint32(a1) >> 4)
	goto d0
dV:
	m.StepsLeft = b - 1
	Fn7970(m, dF, dH, dG)
	a = m.M
	b = m.StepsLeft
	nq = m.G1
	if nq == 1 {
		goto dY
	}
	goto dW
dX:
	g3 = 1
	goto I
a3:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = h
	a3 = nD & 64
	goto a4
a5:
	g5 = nE
	goto a6
a7:
	dL = 0
	nG = m.G1
	if nG == 2 {
		goto d1
	}
	g7 = dL
	g8 = dL
d2:
	nN = m.G1
	if nN == 2 {
		goto d3
	}
	g9 = dL
d4:
	nU = m.G1
	if nU == 0 {
		goto d5
	}
	bP = g7
	bQ = g8
d6:
	nX = m.G1
	if nX == 0 {
		goto d7
	}
	bR = bP
d8:
	nZ = m.G1
	hc = 0
	if base.B2i32(nZ == hc)|base.B2i32(g9 == hc) != 0 {
		goto d9
	}
	hd = bR
ea:
	dM = hd
J:
	n2 = m.G1
	if n2 == 0 {
		goto eb
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	oc = m.G1
	if oc == 1 {
		j = c
		k = d
		l = aC
		n = f
		o = a3
		p = a2
		q = h
		r = e
		s = W
		t = i
		u = 9
		goto a
	}
	X = hf
	goto a8
d1:
	nH = m.G2
	nI = m.G2
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	*(*int32)(unsafe.Add(a, uint32(nH))) = nJ - 8
	nK = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(nK)))
	nL = *(*int32)(unsafe.Add(a, uint32(g6)))
	nM = *(*int32)(unsafe.Add(a, uint32(g6)+4))
	g7 = nL
	g8 = nM
	goto d2
ec:
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n4))) = 0
	n5 = m.G2
	n6 = m.G2
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n7 + 4
	n8 = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(he))) = bR
	*(*int32)(unsafe.Add(a, uint32(he)+4)) = bQ
	n9 = m.G2
	oa = m.G2
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = ob + 8
	hf = 0
	goto K
d3:
	nO = m.G2
	nP = m.G2
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ - 4
	nR = m.G2
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	g9 = nT
	goto d4
d5:
	nV = m.G0
	ha = nV - 16
	m.G0 = ha
	nW = *(*int32)(unsafe.Add(a, _consts[86]))
	bP = nW
	bQ = ha
	goto d6
d7:
	if bP == 0 {
		goto ed
	}
	nY = *(*int32)(unsafe.Add(a, _consts[87]))
	if nY == 0 {
		dM = bP
		goto J
	}
	hb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = hb
	bR = hb
	goto d8
ed:
	dM = 18707968
	goto J
d9:
	m.StepsLeft = b - 1
	n0 = Fn8859(m, bR)
	a = m.M
	b = m.StepsLeft
	n1 = m.G1
	if n1 == 1 {
		goto ec
	}
	hd = n0
	goto ea
eb:
	m.G0 = bQ + 16
	hf = dM
	goto K
a9:
	oe = base.B2i32(X == 0)
	if X == 0 {
		dN = oe
		goto L
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(X+72))))
	if hg != 0 {
		dN = hg
		goto L
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(X+73))))
	hi = base.B2i32(hh != 1)
	if hh != 1 {
		bS = aC
		a4 = X
		a5 = hi
		goto p
	}
	dN = hi
L:
	dO = dN
	goto ba
bb:
	m.StepsLeft = b - 1
	og = Fn3386(m, c, X)
	a = m.M
	b = m.StepsLeft
	oh = m.G1
	if oh == 1 {
		j = c
		k = d
		l = aC
		n = f
		o = X
		p = dO
		q = h
		r = e
		s = W
		t = i
		u = 10
		goto a
	}
	hj = og
	goto bc
bd:
	oj = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	a6 = oj
	goto be
bf:
	hk = ok
	goto bg
bh:
	hl = 2
	dP = 0
	om = m.G1
	if om == hl {
		goto ee
	}
	ag = hl
	dQ = dP
	bU = 18087784
	dR = dP
ef:
	ov = m.G1
	if ov == 2 {
		goto eg
	}
	bV = dP
eh:
	oC = m.G1
	hm = 0
	if base.B2i32(oC == hm)|base.B2i32(bV == hm) != 0 {
		goto ei
	}
	ap = dR
ej:
	oF = m.G1
	if oF == 0 {
		goto ek
	}
	dS = dQ
	aq = bU
el:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(bV == 1) != 0 {
		goto em
	}
	hs = dS
en:
	oL = m.G1
	if oL == 0 {
		goto eo
	}
	dT = hs
ep:
	oM = m.G1
	if oM == 0 {
		goto eq
	}
	bW = ag
	hB = dT
	dV = aq
er:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(bV == 2) != 0 {
		goto es
	}
	hD = bW
et:
	oQ = m.G1
	if oQ == 0 {
		goto eu
	}
M:
	oR = m.G1
	if oR == 0 {
		goto ev
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	o1 = m.G1
	if o1 == 1 {
		j = c
		k = d
		l = a6
		n = f
		o = a4
		p = a5
		q = h
		r = e
		s = W
		t = i
		u = 11
		goto a
	}
	A = hE
	goto bi
ee:
	on = m.G2
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	*(*int32)(unsafe.Add(a, uint32(on))) = op - 16
	oq = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(oq)))
	or = *(*int32)(unsafe.Add(a, uint32(bT)))
	os = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ot = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	ag = ou
	dQ = os
	bU = or
	dR = ot
	goto ef
i:
	oS = m.G2
	oT = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = d0
	oU = m.G2
	oV = m.G2
	oW = *(*int32)(unsafe.Add(a, uint32(oV)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = oW + 4
	oX = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(oX)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dY
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = dZ
	oY = m.G2
	oZ = m.G2
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0 + 16
	hE = 0
	goto N
eg:
	ow = m.G2
	ox = m.G2
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	*(*int32)(unsafe.Add(a, uint32(ow))) = oy - 4
	oz = m.G2
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	bV = oB
	goto eh
ei:
	hn = 0
	m.StepsLeft = b - 1
	oD = Fn4467(m, hn, 16, bU)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		dW = ag
		dX = dQ
		dY = bU
		dZ = dR
		d0 = hn
		goto i
	}
	ap = oD
	goto ej
ek:
	ho = ap + 20
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	hp = oG & 1
	if hp != 0 {
		goto ew
	}
	oH = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = oH
ex:
	dS = hp
	aq = hq
	goto el
ew:
	hq = ho
	goto ex
em:
	m.StepsLeft = b - 1
	oJ = Fn6625(m, ap)
	a = m.M
	b = m.StepsLeft
	hr = 1
	oK = m.G1
	if oK == hr {
		dW = ag
		dX = dS
		dY = aq
		dZ = ap
		d0 = hr
		goto i
	}
	hs = oJ
	goto en
eo:
	jt = 0
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = jt
	*(*int64)(unsafe.Add(a, uint32(aq))) = jt
	dT = base.B2i32(ag <= 0)
	goto ep
eq:
	if dT != 0 {
		goto M
	}
	dU = 2
	ht = 3
	hu = int32(uint32(ag) >> (uint(ht) % 32))
	hv = hu | int32(uint32(int32(uint32(ag)>>(uint(dU)%32))|ag|hu)>>(uint(dU)%32))
	hw = 4
	hx = hv | int32(uint32(hv)>>(uint(hw)%32))
	hy = hx | int32(uint32(hx)>>8)
	hz = int32(uint32(hy) >> 16)
	hA = (hy|hz)<<(uint(dU)%32) + hw
	*(*int32)(unsafe.Add(a, uint32(aq))) = hA
	bW = hA << (uint(ht) % 32)
	hB = hz
	dV = aq + 12
	goto er
es:
	hC = 1
	m.StepsLeft = b - 1
	oO = Fn4469(m, hC, bW)
	a = m.M
	b = m.StepsLeft
	oP = m.G1
	if oP == hC {
		dW = bW
		dX = hB
		dY = dV
		dZ = ap
		d0 = 2
		goto i
	}
	hD = oO
	goto et
eu:
	*(*int32)(unsafe.Add(a, uint32(dV))) = hD
	goto M
ev:
	hE = ap
	goto N
bj:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aD = h
	a7 = o3 & 64
	goto bk
bl:
	hF = o4
	goto bm
bn:
	d1 = 0
	o6 = m.G1
	if o6 == 2 {
		goto ey
	}
	hH = d1
	hI = d1
ez:
	pd = m.G1
	if pd == 2 {
		goto eA
	}
	hJ = d1
eB:
	pk = m.G1
	if pk == 0 {
		goto eC
	}
	bY = hH
	bZ = hI
eD:
	pn = m.G1
	if pn == 0 {
		goto eE
	}
	b0 = bY
eF:
	pp = m.G1
	hM = 0
	if base.B2i32(pp == hM)|base.B2i32(hJ == hM) != 0 {
		goto eG
	}
	hN = b0
eH:
	d2 = hN
O:
	ps = m.G1
	if ps == 0 {
		goto eI
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	pC = m.G1
	if pC == 1 {
		j = c
		k = d
		l = A
		n = f
		o = aD
		p = a7
		q = h
		r = e
		s = W
		t = i
		u = 12
		goto a
	}
	Y = hP
	goto bo
ey:
	o7 = m.G2
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	*(*int32)(unsafe.Add(a, uint32(o7))) = o9 - 8
	pa = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(pa)))
	pb = *(*int32)(unsafe.Add(a, uint32(hG)))
	pc = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	hH = pb
	hI = pc
	goto ez
eJ:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = 0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = b0
	*(*int32)(unsafe.Add(a, uint32(hO)+4)) = bZ
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 8
	hP = 0
	goto P
eA:
	pe = m.G2
	pf = m.G2
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pg - 4
	ph = m.G2
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	hJ = pj
	goto eB
eC:
	pl = m.G0
	hK = pl - 16
	m.G0 = hK
	pm = *(*int32)(unsafe.Add(a, _consts[86]))
	bY = pm
	bZ = hK
	goto eD
eE:
	if bY == 0 {
		goto eK
	}
	po = *(*int32)(unsafe.Add(a, _consts[87]))
	if po == 0 {
		d2 = bY
		goto O
	}
	hL = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = hL
	b0 = hL
	goto eF
eK:
	d2 = 18707968
	goto O
eG:
	m.StepsLeft = b - 1
	pq = Fn8859(m, b0)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto eJ
	}
	hN = pq
	goto eH
eI:
	m.G0 = bZ + 16
	hP = d2
	goto P
bp:
	pE = base.B2i32(Y == 0)
	if Y == 0 {
		d3 = pE
		goto Q
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(Y+72))))
	if hQ != 0 {
		d3 = hQ
		goto Q
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(Y+73))))
	hS = base.B2i32(hR != 1)
	if hR != 1 {
		b1 = aD
		aE = Y
		aF = hS
		goto q
	}
	d3 = hS
Q:
	d4 = d3
	goto bq
br:
	m.StepsLeft = b - 1
	pG = Fn3386(m, c, Y)
	a = m.M
	b = m.StepsLeft
	pH = m.G1
	if pH == 1 {
		j = c
		k = d
		l = A
		n = f
		o = aD
		p = Y
		q = h
		r = e
		s = d4
		t = i
		u = 13
		goto a
	}
	hT = pG
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(b1+28))) = A
	pJ = base.B2i32(A == 0)
	if A == 0 {
		x = A
		a8 = pJ
		B = aE
		ar = aF
		goto d
	}
	d5 = A & 3
	if d5 != 0 {
		x = A
		a8 = d5
		B = aE
		ar = aF
		goto d
	}
	d6 = d5
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4461(m, c, A)
	a = m.M
	b = m.StepsLeft
	pL = m.G1
	if pL == 1 {
		j = c
		k = d
		l = A
		n = f
		o = d6
		p = aE
		q = h
		r = e
		s = aF
		t = i
		u = 14
		goto a
	}
	goto bw
bx:
	d7 = 0
	hU = x + 20
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if pN&1 == d7 {
		goto eL
	}
	d8 = hU
eM:
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d9 <= 0 {
		ed = d7
		goto R
	}
	if 174 < uint32(d) {
		goto eN
	}
	b2 = d
eO:
	hV = *(*int32)(unsafe.Add(a, uint32(d8+12)))
	hW = 2
	hX = hV + d9<<(uint(hW)%32)
	hY = 1
	hZ = d9 - hY
	ea = b2 & hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(hX+ea<<(uint(hW)%32))))
	if b2 != int32(uint32(h0)>>(uint(hY)%32)) {
		goto eP
	}
	h5 = ea
eQ:
	pP = *(*int32)(unsafe.Add(a, uint32(hV+h5<<2)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = pP
	ed = 1
R:
	if ed != 0 {
		J = c
		K = d
		L = x
		N = f
		O = a8
		P = B
		Q = h
		R = g
		C = e
		S = ar
		T = i
		goto b
	}
	pQ = *(*int32)(unsafe.Add(a, _consts[29]))
	b3 = pQ
	goto by
eL:
	pO = *(*int32)(unsafe.Add(a, uint32(hU)))
	d8 = pO
	goto eM
eN:
	b2 = int32(uint32(d) >> 4)
	goto eO
eP:
	h1 = ea
	h2 = h0
	eb = 1
eR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h2&1 == 0 {
		ed = d7
		goto R
	}
	h3 = 1
	ec = (h1 + eb) & hZ
	h4 = *(*int32)(unsafe.Add(a, uint32(hX+ec<<2)))
	if b2 != int32(uint32(h4)>>(uint(h3)%32)) {
		h1 = ec
		h2 = h4
		eb = eb + h3
		goto eR
	}
	h5 = ec
	goto eQ
bz:
	if b3 != 0 {
		I = d
		ab = x
		bd = b3
		eK = B
		aH = h
		aI = ar
		aw = i
		goto b5
	}
	h6 = x + 20
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if pS&1 != 0 {
		goto eS
	}
	pT = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = pT
eT:
	pU = *(*int32)(unsafe.Add(a, uint32(h7+4)))
	Z = pU
	goto bA
eS:
	h7 = h6
	goto eT
bB:
	ee = 0
	pW = m.G1
	if pW == 2 {
		goto eU
	}
	ah = Z
	ef = ee
	b5 = 18087784
	eg = ee
eV:
	p5 = m.G1
	if p5 == 2 {
		goto eW
	}
	b6 = ee
eX:
	qc = m.G1
	h8 = 0
	if base.B2i32(qc == h8)|base.B2i32(b6 == h8) != 0 {
		goto eY
	}
	as = eg
eZ:
	qf = m.G1
	if qf == 0 {
		goto e0
	}
	eh = ef
	at = b5
e1:
	qi = m.G1
	if base.B2i32(qi == 0)|base.B2i32(b6 == 1) != 0 {
		goto e2
	}
	ie = eh
e3:
	ql = m.G1
	if ql == 0 {
		goto e4
	}
	ei = ie
e5:
	qm = m.G1
	if qm == 0 {
		goto e6
	}
	b7 = ah
	io = ei
	ek = at
e7:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(b6 == 2) != 0 {
		goto e8
	}
	iq = b7
e9:
	qq = m.G1
	if qq == 0 {
		goto fa
	}
S:
	qr = m.G1
	if qr == 0 {
		goto fb
	}
	base.Wasm_trap_unreachable()
	for {
	}
T:
	qB = m.G1
	if qB == 1 {
		j = c
		k = d
		l = x
		n = f
		o = Z
		p = B
		q = h
		r = e
		s = ar
		t = i
		u = 15
		goto a
	}
	v = ir
	goto bC
eU:
	pX = m.G2
	pY = m.G2
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = pZ - 16
	p0 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	p2 = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	p4 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ah = p4
	ef = p2
	b5 = p1
	eg = p3
	goto eV
j:
	qs = m.G2
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	*(*int32)(unsafe.Add(a, uint32(qt))) = ep
	qu = m.G2
	qv = m.G2
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qw + 4
	qx = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(qx)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = en
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = el
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = em
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = eo
	qy = m.G2
	qz = m.G2
	qA = *(*int32)(unsafe.Add(a, uint32(qz)))
	*(*int32)(unsafe.Add(a, uint32(qy))) = qA + 16
	ir = 0
	goto T
eW:
	p6 = m.G2
	p7 = m.G2
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	*(*int32)(unsafe.Add(a, uint32(p6))) = p8 - 4
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	b6 = qb
	goto eX
eY:
	h9 = 0
	m.StepsLeft = b - 1
	qd = Fn4467(m, h9, 16, b5)
	a = m.M
	b = m.StepsLeft
	qe = m.G1
	if qe == 1 {
		el = ah
		em = ef
		en = b5
		eo = eg
		ep = h9
		goto j
	}
	as = qd
	goto eZ
e0:
	ia = as + 20
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(as+16))))
	ib = qg & 1
	if ib != 0 {
		goto fc
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = qh
fd:
	eh = ib
	at = ic
	goto e1
fc:
	ic = ia
	goto fd
e2:
	m.StepsLeft = b - 1
	qj = Fn6625(m, as)
	a = m.M
	b = m.StepsLeft
	id = 1
	qk = m.G1
	if qk == id {
		el = ah
		em = eh
		en = at
		eo = as
		ep = id
		goto j
	}
	ie = qj
	goto e3
e4:
	ju = 0
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = ju
	*(*int64)(unsafe.Add(a, uint32(at))) = ju
	ei = base.B2i32(ah <= 0)
	goto e5
e6:
	if ei != 0 {
		goto S
	}
	ej = 2
	ig = 3
	ih = int32(uint32(ah) >> (uint(ig) % 32))
	ii = ih | int32(uint32(int32(uint32(ah)>>(uint(ej)%32))|ah|ih)>>(uint(ej)%32))
	ij = 4
	ik = ii | int32(uint32(ii)>>(uint(ij)%32))
	il = ik | int32(uint32(ik)>>8)
	im = int32(uint32(il) >> 16)
	in = (il|im)<<(uint(ej)%32) + ij
	*(*int32)(unsafe.Add(a, uint32(at))) = in
	b7 = in << (uint(ig) % 32)
	io = im
	ek = at + 12
	goto e7
e8:
	ip = 1
	m.StepsLeft = b - 1
	qo = Fn4469(m, ip, b7)
	a = m.M
	b = m.StepsLeft
	qp = m.G1
	if qp == ip {
		el = b7
		em = io
		en = ek
		eo = as
		ep = 2
		goto j
	}
	iq = qo
	goto e9
fa:
	*(*int32)(unsafe.Add(a, uint32(ek))) = iq
	goto S
fb:
	ir = as
	goto T
bD:
	eq = 0
	qD = m.G1
	if qD == 2 {
		goto fe
	}
	er = 4688
	es = v
	is = eq
	it = eq
ff:
	qM = m.G1
	if qM == 2 {
		goto fg
	}
	iu = eq
fh:
	qT = m.G1
	if qT == 0 {
		goto fi
	}
	eu = is
	a9 = it
fj:
	qX = m.G1
	iy = 0
	if base.B2i32(qX == iy)|base.B2i32(iu == iy) != 0 {
		goto fk
	}
fl:
	qZ = m.G1
	if qZ == 0 {
		goto fm
	}
U:
	q9 = m.G1
	if q9 == 1 {
		j = c
		k = d
		l = x
		n = f
		o = Z
		p = B
		q = h
		r = e
		s = v
		t = i
		u = 16
		goto a
	}
	goto bE
fe:
	qE = m.G2
	qF = m.G2
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	*(*int32)(unsafe.Add(a, uint32(qE))) = qG - 16
	qH = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(qH)))
	qI = *(*int32)(unsafe.Add(a, uint32(b9)))
	qJ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	qK = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	qL = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	er = qI
	es = qJ
	is = qL
	it = qK
	goto ff
fn:
	q0 = m.G2
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = 0
	q2 = m.G2
	q3 = m.G2
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	*(*int32)(unsafe.Add(a, uint32(q2))) = q4 + 4
	q5 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(q5)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = er
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = es
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(ca)+12)) = eu
	q6 = m.G2
	q7 = m.G2
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)))
	*(*int32)(unsafe.Add(a, uint32(q6))) = q8 + 16
	goto U
fg:
	qN = m.G2
	qO = m.G2
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	*(*int32)(unsafe.Add(a, uint32(qN))) = qP - 4
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	iu = qS
	goto fh
fi:
	qU = m.G0
	iv = 16
	et = qU - iv
	m.G0 = et
	*(*int32)(unsafe.Add(a, uint32(et)+12)) = x
	iw = x + 20
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(x+iv))))
	if qV&1 != 0 {
		goto fo
	}
	qW = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = qW
fp:
	eu = ix
	a9 = et
	goto fj
fo:
	ix = iw
	goto fp
fk:
	m.StepsLeft = b - 1
	Fn7972(m, eu, er, es)
	a = m.M
	b = m.StepsLeft
	qY = m.G1
	if qY == 1 {
		goto fn
	}
	goto fl
fm:
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a9 + 12
	m.G0 = a9 + 16
	goto U
bF:
	m.StepsLeft = b - 1
	rb = Fn4586(m, 12)
	a = m.M
	b = m.StepsLeft
	rc = m.G1
	if rc == 1 {
		j = c
		k = d
		l = x
		n = f
		o = Z
		p = B
		q = h
		r = e
		s = v
		t = i
		u = 17
		goto a
	}
	y = rb
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	iz = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if iz != 0 {
		cb = iz
		cc = Z
		cd = B
		goto k
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	iA = re & 64
	if iA != 0 {
		cb = iA
		cc = Z
		cd = B
		goto k
	}
	rf = *(*int32)(unsafe.Add(a, uint32(f)))
	au = rf
	iB = Z
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = au | 4194304
	if ev == au {
		cb = au
		cc = iB
		cd = ev
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if au == ai {
		goto fr
	}
	iC = ai
fs:
	*(*int32)(unsafe.Add(a, uint32(f))) = iC
	rg = base.B2i32(au != ai)
	if au != ai {
		au = ai
		iB = ai
		goto fq
	}
	cb = ai
	cc = ai
	cd = rg
k:
	aG = cb
	G = cc
	H = cd
	goto bI
fr:
	iC = ev
	goto fs
bJ:
	ew = 0
	ri = m.G1
	if ri == 2 {
		goto ft
	}
	ba = v
	ex = y
	iD = ew
	iE = ew
fu:
	rr = m.G1
	if rr == 2 {
		goto fv
	}
	iF = ew
fw:
	ry = m.G1
	if ry == 0 {
		goto fx
	}
	ez = ba
	eA = iD
	bb = iE
fy:
	rC = m.G1
	iK = 0
	if base.B2i32(rC == iK)|base.B2i32(iF == iK) != 0 {
		goto fz
	}
fA:
	rE = m.G1
	if rE == 0 {
		goto fB
	}
	base.Wasm_trap_unreachable()
	for {
	}
V:
	rO = m.G1
	if rO == 1 {
		j = c
		k = d
		l = aG
		n = f
		o = G
		p = H
		q = h
		r = e
		s = v
		t = y
		u = 18
		goto a
	}
	iM = iL
	goto bK
ft:
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl - 16
	rm = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(rm)))
	rn = *(*int32)(unsafe.Add(a, uint32(ce)))
	ro = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	rq = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	ba = rn
	ex = ro
	iD = rq
	iE = rp
	goto fu
fC:
	rF = m.G2
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rG))) = 0
	rH = m.G2
	rI = m.G2
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	*(*int32)(unsafe.Add(a, uint32(rH))) = rJ + 4
	rK = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(rK)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ez
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = ex
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(cf)+12)) = eA
	rL = m.G2
	rM = m.G2
	rN = *(*int32)(unsafe.Add(a, uint32(rM)))
	*(*int32)(unsafe.Add(a, uint32(rL))) = rN + 16
	iL = 0
	goto V
fv:
	rs = m.G2
	rt = m.G2
	ru = *(*int32)(unsafe.Add(a, uint32(rt)))
	*(*int32)(unsafe.Add(a, uint32(rs))) = ru - 4
	rv = m.G2
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	iF = rx
	goto fw
fx:
	rz = m.G0
	iG = 16
	ey = rz - iG
	m.G0 = ey
	*(*int32)(unsafe.Add(a, uint32(ey)+12)) = ba
	iH = ba + 20
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ba+iG))))
	if rA&1 == 0 {
		goto fD
	}
	iI = iH
fE:
	if 174 < uint32(d) {
		goto fF
	}
	iJ = d
fG:
	ez = iJ
	eA = iI
	bb = ey
	goto fy
fD:
	rB = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = rB
	goto fE
fF:
	iJ = int32(uint32(d) >> 4)
	goto fG
fz:
	m.StepsLeft = b - 1
	Fn7970(m, eA, ez, ex)
	a = m.M
	b = m.StepsLeft
	rD = m.G1
	if rD == 1 {
		goto fC
	}
	goto fA
fB:
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bb + 12
	m.G0 = bb + 16
	iL = 1
	goto V
bL:
	cg = iM
	goto bM
bN:
	if cg != 0 {
		eD = cg
		goto r
	}
	eB = f & 3
	if eB != 0 {
		eD = eB
		goto r
	}
	eC = eB
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn4461(m, v, f)
	a = m.M
	b = m.StepsLeft
	rS = m.G1
	if rS == 1 {
		j = c
		k = eC
		l = aG
		n = f
		o = G
		p = H
		q = h
		r = e
		s = v
		t = y
		u = 19
		goto a
	}
	goto bQ
bR:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bc = rU & 64
	goto bS
bT:
	iN = rV
	goto bU
bV:
	eE = 0
	rX = m.G1
	if rX == 2 {
		goto fH
	}
	iP = eE
	iQ = eE
fI:
	r4 = m.G1
	if r4 == 2 {
		goto fJ
	}
	iR = eE
fK:
	sb = m.G1
	if sb == 0 {
		goto fL
	}
	ch = iP
	ci = iQ
fM:
	se = m.G1
	if se == 0 {
		goto fN
	}
	cj = ch
fO:
	sg = m.G1
	iU = 0
	if base.B2i32(sg == iU)|base.B2i32(iR == iU) != 0 {
		goto fP
	}
	iV = cj
fQ:
	eF = iV
W:
	sj = m.G1
	if sj == 0 {
		goto fR
	}
	base.Wasm_trap_unreachable()
	for {
	}
X:
	st = m.G1
	if st == 1 {
		j = c
		k = bc
		l = aG
		n = f
		o = G
		p = H
		q = h
		r = e
		s = v
		t = y
		u = 20
		goto a
	}
	aa = iX
	goto bW
fH:
	rY = m.G2
	rZ = m.G2
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)))
	*(*int32)(unsafe.Add(a, uint32(rY))) = r0 - 8
	r1 = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(r1)))
	r2 = *(*int32)(unsafe.Add(a, uint32(iO)))
	r3 = *(*int32)(unsafe.Add(a, uint32(iO)+4))
	iP = r2
	iQ = r3
	goto fI
fS:
	sk = m.G2
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	*(*int32)(unsafe.Add(a, uint32(sl))) = 0
	sm = m.G2
	sn = m.G2
	so = *(*int32)(unsafe.Add(a, uint32(sn)))
	*(*int32)(unsafe.Add(a, uint32(sm))) = so + 4
	sp = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(sp)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = cj
	*(*int32)(unsafe.Add(a, uint32(iW)+4)) = ci
	sq = m.G2
	sr = m.G2
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	*(*int32)(unsafe.Add(a, uint32(sq))) = ss + 8
	iX = 0
	goto X
fJ:
	r5 = m.G2
	r6 = m.G2
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	*(*int32)(unsafe.Add(a, uint32(r5))) = r7 - 4
	r8 = m.G2
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)))
	sa = *(*int32)(unsafe.Add(a, uint32(r9)))
	iR = sa
	goto fK
fL:
	sc = m.G0
	iS = sc - 16
	m.G0 = iS
	sd = *(*int32)(unsafe.Add(a, _consts[86]))
	ch = sd
	ci = iS
	goto fM
fN:
	if ch == 0 {
		goto fT
	}
	sf = *(*int32)(unsafe.Add(a, _consts[87]))
	if sf == 0 {
		eF = ch
		goto W
	}
	iT = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = iT
	cj = iT
	goto fO
fT:
	eF = 18707968
	goto W
fP:
	m.StepsLeft = b - 1
	sh = Fn8859(m, cj)
	a = m.M
	b = m.StepsLeft
	si = m.G1
	if si == 1 {
		goto fS
	}
	iV = sh
	goto fQ
fR:
	m.G0 = ci + 16
	iX = eF
	goto X
bX:
	sv = base.B2i32(aa == 0)
	if aa == 0 {
		eG = sv
		goto Y
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(aa+72))))
	if iY != 0 {
		eG = iY
		goto Y
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(aa+73))))
	i0 = base.B2i32(iZ != 1)
	if iZ != 1 {
		eI = aa
		av = i0
		aj = h
		goto s
	}
	eG = i0
Y:
	eH = eG
	goto bY
bZ:
	m.StepsLeft = b - 1
	sx = Fn3386(m, c, aa)
	a = m.M
	b = m.StepsLeft
	sy = m.G1
	if sy == 1 {
		j = c
		k = aa
		l = eH
		n = f
		o = G
		p = H
		q = h
		r = e
		s = v
		t = y
		u = 21
		goto a
	}
	i1 = sx
	goto b0
b1:
	*(*int32)(unsafe.Add(a, uint32(aj+28))) = v
	sA = base.B2i32(v == 0)
	if v == 0 {
		J = c
		K = sA
		L = av
		N = f
		O = G
		P = H
		Q = aj
		R = g
		C = e
		S = v
		T = y
		goto b
	}
	eJ = v & 3
	if eJ != 0 {
		J = c
		K = eJ
		L = av
		N = f
		O = G
		P = H
		Q = aj
		R = g
		C = e
		S = v
		T = y
		goto b
	}
	ck = eJ
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn4461(m, c, v)
	a = m.M
	b = m.StepsLeft
	sC = m.G1
	if sC == 1 {
		j = c
		k = ck
		l = av
		n = f
		o = G
		p = H
		q = aj
		r = e
		s = v
		t = y
		u = 22
		goto a
	}
	goto b4
b6:
	m.StepsLeft = b - 1
	sF = Fn4586(m, 12)
	a = m.M
	b = m.StepsLeft
	sG = m.G1
	if sG == 1 {
		j = c
		k = I
		l = ab
		n = f
		o = bd
		p = eK
		q = aH
		r = e
		s = aI
		t = aw
		u = 23
		goto a
	}
	ac = sF
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	sI = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if sI != 0 {
		cl = c
		cm = bd
		cn = aH
		co = aI
		goto l
	}
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if sJ&64 != 0 {
		cl = c
		cm = bd
		cn = aH
		co = aI
		goto l
	}
	sK = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = sK
	i2 = aH
	i3 = aI
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = ak | 4194304
	if eL == ak {
		cl = ak
		cm = eL
		cn = i2
		co = i3
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	i4 = base.B2i32(ad == ak)
	if ad == ak {
		goto fV
	}
	i5 = ad
fW:
	*(*int32)(unsafe.Add(a, uint32(f))) = i5
	sL = base.B2i32(ak != ad)
	if ak != ad {
		ak = ad
		i2 = ad
		i3 = i4
		goto fU
	}
	cl = ad
	cm = sL
	cn = ad
	co = i4
l:
	aJ = cl
	aK = cm
	aL = cn
	aM = co
	goto b9
fV:
	i5 = eL
	goto fW
ca:
	eM = 0
	sN = m.G1
	if sN == 2 {
		goto fX
	}
	be = ab
	eN = ac
	i6 = eM
	i7 = eM
fY:
	sW = m.G1
	if sW == 2 {
		goto fZ
	}
	i8 = eM
f0:
	s3 = m.G1
	if s3 == 0 {
		goto f1
	}
	eP = be
	eQ = i6
	bf = i7
f2:
	s7 = m.G1
	jd = 0
	if base.B2i32(s7 == jd)|base.B2i32(i8 == jd) != 0 {
		goto f3
	}
f4:
	s9 = m.G1
	if s9 == 0 {
		goto f5
	}
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	tj = m.G1
	if tj == 1 {
		j = aJ
		k = I
		l = ab
		n = f
		o = aK
		p = ac
		q = aL
		r = e
		s = aM
		t = aw
		u = 24
		goto a
	}
	goto cb
fX:
	sO = m.G2
	sP = m.G2
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)))
	*(*int32)(unsafe.Add(a, uint32(sO))) = sQ - 16
	sR = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(sR)))
	sS = *(*int32)(unsafe.Add(a, uint32(cp)))
	sT = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	sU = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	sV = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	be = sS
	eN = sT
	i6 = sV
	i7 = sU
	goto fY
f6:
	ta = m.G2
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	*(*int32)(unsafe.Add(a, uint32(tb))) = 0
	tc = m.G2
	td = m.G2
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	*(*int32)(unsafe.Add(a, uint32(tc))) = te + 4
	tf = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(tf)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = eP
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = eN
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(cq)+12)) = eQ
	tg = m.G2
	th = m.G2
	ti = *(*int32)(unsafe.Add(a, uint32(th)))
	*(*int32)(unsafe.Add(a, uint32(tg))) = ti + 16
	goto Z
fZ:
	sX = m.G2
	sY = m.G2
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	*(*int32)(unsafe.Add(a, uint32(sX))) = sZ - 4
	s0 = m.G2
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	i8 = s2
	goto f0
f1:
	s4 = m.G0
	i9 = 16
	eO = s4 - i9
	m.G0 = eO
	*(*int32)(unsafe.Add(a, uint32(eO)+12)) = be
	ja = be + 20
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(be+i9))))
	if s5&1 == 0 {
		goto f7
	}
	jb = ja
f8:
	if 174 < uint32(I) {
		goto f9
	}
	jc = I
ga:
	eP = jc
	eQ = jb
	bf = eO
	goto f2
f7:
	s6 = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = s6
	goto f8
f9:
	jc = int32(uint32(I) >> 4)
	goto ga
f3:
	m.StepsLeft = b - 1
	Fn7970(m, eQ, eP, eN)
	a = m.M
	b = m.StepsLeft
	s8 = m.G1
	if s8 == 1 {
		goto f6
	}
	goto f4
f5:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bf + 12
	m.G0 = bf + 16
	goto Z
cc:
	if f == 0 {
		J = aJ
		K = I
		L = ab
		N = f
		O = aK
		P = ac
		Q = aL
		R = g
		C = e
		S = aM
		T = aw
		goto b
	}
	if f&3 != 0 {
		J = aJ
		K = I
		L = ab
		N = f
		O = aK
		P = ac
		Q = aL
		R = g
		C = e
		S = aM
		T = aw
		goto b
	}
	goto cd
ce:
	m.StepsLeft = b - 1
	Fn4461(m, ab, f)
	a = m.M
	b = m.StepsLeft
	tm = m.G1
	if tm == 1 {
		j = aJ
		k = I
		l = ab
		n = f
		o = aK
		p = ac
		q = aL
		r = e
		s = aM
		t = aw
		u = 25
		goto a
	}
	goto cf
cg:
	to = *(*int32)(unsafe.Add(a, _consts[29]))
	if to != 0 {
		cs = J
		ct = K
		cu = L
		bg = N
		cv = O
		cw = P
		cx = Q
		cy = R
		bh = C
		cz = S
		cA = T
		goto e
	}
	cr = *(*int32)(unsafe.Add(a, _consts[30]))
	tp = *(*int32)(unsafe.Add(a, uint32(cr+184)))
	tq = *(*int32)(unsafe.Add(a, uint32(cr+44)))
	if tp == tq {
	}
	eR = cr + 48
	tr = *(*int32)(unsafe.Add(a, uint32(eR)))
	je = tr - 1
	*(*int32)(unsafe.Add(a, uint32(eR))) = je
	*(*int32)(unsafe.Add(a, uint32(C+8))) = je
	ts = *(*int32)(unsafe.Add(a, uint32(eR)))
	if ts == 0 {
		goto gb
	}
gc:
	goto ch
gb:
	*(*int32)(unsafe.Add(a, uint32(cr+44))) = 0
	goto gc
ci:
	m.G0 = bh + 16
	m.StepsLeft = b
	return bg
ck:
	cC = 0
	tv = m.G0
	eS = tv - 16
	if 174 < uint32(bi) {
		goto gd
	}
	bj = bi
ge:
	if bj == 0 {
		aN = cC
		goto c
	}
	tw = *(*int32)(unsafe.Add(a, _consts[89]))
	if uint32(tw) <= uint32(bj) {
		aN = cC
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, uint32(eS)+12)) = eT
	jo = eT + 20
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(eT+16))))
	if tx&1 == 0 {
		goto gf
	}
	eU = jo
gg:
	jp = int32(uint32(bj) >> 9)
	tz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if uint32(tz) <= uint32(jp) {
		cD = cC
		goto aa
	}
	tA = *(*int32)(unsafe.Add(a, uint32(eU+4)))
	eV = *(*int32)(unsafe.Add(a, uint32(tA+jp<<2)))
	if eV == 0 {
		cD = cC
		goto aa
	}
	jq = eV + 20
	tB = int32(*(*uint8)(unsafe.Add(a, uint32(eV+16))))
	if tB&1 != 0 {
		goto gh
	}
	tC = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = tC
gi:
	cD = jr + bj&511<<3 + 8
aa:
	*(*int32)(unsafe.Add(a, uint32(eS)+8)) = eS + 12
	eW = 0
	if cD == eW {
		aN = eW
		goto c
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cD+4)))
	if eX == 0 {
		aN = eW
		goto c
	}
	js = eX + 16
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(eX)+1)))
	if tD&32 == 0 {
		aN = js
		goto c
	}
	tE = *(*int32)(unsafe.Add(a, uint32(js)))
	aN = tE
c:
	*(*int32)(unsafe.Add(a, uint32(cB))) = aN
	goto cl
gd:
	bj = int32(uint32(bi) >> 4)
	goto ge
gf:
	ty = *(*int32)(unsafe.Add(a, uint32(jo)))
	eU = ty
	goto gg
gh:
	jr = jq
	goto gi
cm:
	m.StepsLeft = b - 1
	Fn4007(m, 16798288, cB)
	a = m.M
	b = m.StepsLeft
	tG = m.G1
	if tG == 1 {
		j = jf
		k = bi
		l = jg
		n = jh
		o = ji
		p = jj
		q = jk
		r = cB
		s = jm
		t = jn
		u = 26
		goto a
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, fC, fD, fE, fF, fG, p, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, e, k, q, aB, g, b7, dl, dm int32
	var dn, do, b8, dp, dq, dr, ds, dt, du, fY, fZ, f0, f1, f2, f3, f4 int32
	var n, f5, dv, dw, dx, dy, dz, dA, dB, dC, dD, aH, a7, d, c, b9 int32
	var aR, aC, f, o, h, i, f6, a8, dE, dF, ca, cb, a9, f7, cc, ba int32
	var dG, dH, ac, bb, X, w, aS, f8, dI, f9, ga, dJ, gb, cd, aT, Y int32
	var gc, bc, gd, dK, dL, bd, ge, gf, be, ce, gg, dM, gh, gi, gj, gk int32
	var gl, gm, gn, ad, gp, gq, gr, gs, gt, gu, gv, dN, gw, dO, gx, gy int32
	var gz, dP, gA, gB, dQ, dR, gC, gD, gE, gF, gG, gH, dS, gI, gJ, gK int32
	var gL, gM, dT, dU, gN, H, gO, dV, gP, dW, dX, dY, gQ, cf, gR, cg int32
	var gS, ch, aI, ci, dZ, aU, d0, d1, gT, gU, d2, gV, gW, gX, d3, gY int32
	var cj, d4, d5, gZ, g0, d6, g1, ck, d7, d8, aJ, ae, u, g2, cl, d9 int32
	var aV, cm, ea, cn, aK, eb, ec, ed, aW, ee, ef, eg, co, eh, cp, ei int32
	var cq, cr, cs, ct, cu, bf, bg, aL, g3, ej, bh, bi, aX, bj, g4, cv int32
	var cw, cx, bk, cy, g5, g6, g7, s, aD, aE, Z, cz, cA, aY, bl, g8 int32
	var cB, g9, cC, ek, cD, el, ha, em, hb, en, eo, aa, N, O, aZ, P int32
	var hc, ep, hd, eq, er, j, W, he, hf, hg, es, hh, cE, af, hi, bm int32
	var hj, hk, hl, bn, hm, et, hn, ho, hp, hq, hr, hs, ht, ag, hu, hv int32
	var hw, hx, hy, hz, hA, eu, hB, ev, hC, hD, hE, ew, hF, hG, ex, ey int32
	var hH, hI, hJ, hK, hL, hM, ez, hN, hO, hP, hQ, hR, eA, hS, Q, hT int32
	var eB, eC, hU, eD, hV, cF, hW, cG, hX, cH, ab, eE, eF, a0, eG, eH int32
	var a1, eI, eJ, hY, hZ, eK, h0, h1, h2, eL, h3, a2, eM, h4, cI, eN int32
	var eO, h5, h6, eP, eQ, cJ, bo, cK, cL, cM, eR, eS, eT, eU, eV, eW int32
	var eX, a3, aF, x, aM, ah, bp, h7, cN, eY, a4, cO, eZ, cP, aN, e0 int32
	var e1, e2, a5, e3, e4, e5, cQ, e6, cR, e7, cS, cT, cU, cV, cW, bq int32
	var br, aO, bs, bt, cX, h8, e8, bu, bv, a6, bw, bx, by, h9, cY, cZ int32
	var c0, bz, c1, c2, c3, ia, ib, ic, bA, c4, bB, bC, bD, e9, c5, c6 int32
	var bE, c7, c8, c9, da, bF, db, dc, dd, de, id, bG, ie, ig, ih, fa int32
	var y, B, R, S, C, T, U, V, v, I, J, D, t, z, K, A int32
	var E, F, ii, df, bH, fb, bI, fc, aP, aG, fd, bJ, ij, ik, il, im int32
	var dg, fe, ff, fg, aQ, fh, dh, fi, fj, fk, di, fl, fm, fn, fo, fp int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, in, fq, io, ip, iq, ir, is, it, iu, fr, iv, iw, ix, iy int32
	var iz, iA, iB, fs, iC, iD, ft, fu, dj, iE, fv, fw, iF, iG, iH, iI int32
	var iJ, iK, iL, fx, iM, iN, iO, iP, iQ, iR, iS, ai, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, iT, iU, iV int32
	var iW, iX, iY, r, iZ, i0, i1 int32
	var fy, i2, fz, b2, fA, l, fB, b3, b4, dk, L, b5, b6, aA int64
	G = 0
	fy = 0
	fC = m.G1
	if fC == 2 {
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
	fz = fy
p:
	fY = m.G1
	if fY == 2 {
		goto q
	}
	n = G
r:
	f5 = m.G1
	if f5 == 0 {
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
	l = fz
	fB = fy
t:
	f6 = m.G1
	if f6 == 0 {
		goto u
	}
	ac = aH
	bb = a7
	X = b9
	w = b8
	aS = aR
v:
	f8 = m.G1
	dI = 0
	if base.B2i32(f8 == dI)|base.B2i32(n == dI) != 0 {
		goto w
	}
x:
	ga = m.G1
	if ga == 0 {
		goto y
	}
	cd = aB
	aT = bb
	Y = aC
z:
	gc = m.G1
	if gc == 0 {
		goto A
	}
	bc = cd
B:
	gd = m.G1
	if gd == 0 {
		goto C
	}
	be = bc
	ce = aT
D:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(n == 1) != 0 {
		goto E
	}
	H = ac
F:
	gO = m.G1
	if gO == 0 {
		goto G
	}
	d7 = be
	d8 = ce
H:
	aJ = d7
	ae = H
	u = d8
c:
	g2 = m.G1
	if g2 == 0 {
		goto I
	}
	bf = aJ
	bg = ae
	aL = u
J:
	g3 = m.G1
	if g3 == 0 {
		goto K
	}
	bh = bf
	bi = bg
	aX = aL
	bj = aS
L:
	g4 = m.G1
	if g4 == 0 {
		goto M
	}
	cv = q
	cw = bh
	cx = bi
	bk = aX
	cy = bj
N:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
P:
	g7 = m.G1
	if g7 == 0 {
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
	g8 = m.G1
	if g8 == 0 {
		goto R
	}
	aa = aE
	N = cz
	O = cA
	aZ = aY
	P = bl
S:
	hc = m.G1
	if hc == 0 {
		goto T
	}
	j = d
	W = aZ
U:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(n == 3) != 0 {
		goto V
	}
W:
	hg = m.G1
	if hg == 0 {
		goto X
	}
	cE = aD
	af = Z
Y:
	hi = m.G1
	if hi == 0 {
		goto Z
	}
	bm = cE
aa:
	hj = m.G1
	if hj == 0 {
		goto ab
	}
	bn = bm
ac:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(n == 4) != 0 {
		goto ad
	}
	Q = bn
ae:
	hT = m.G1
	if hT == 0 {
		goto af
	}
	eS = Q
	eT = aa
	eU = af
	eV = N
	eW = O
	eX = W
ag:
	a3 = eS
	aF = eT
	x = eU
	aM = eV
	ah = eW
	bp = eX
d:
	h7 = m.G1
	if h7 == 0 {
		goto ah
	}
	bq = a3
	br = aF
	aO = x
	bs = aM
	bt = ah
	cX = bp
ai:
	h8 = m.G1
	if h8 == 0 {
		goto aj
	}
	bu = bq
	bv = br
	a6 = aO
	bw = bs
	bx = bt
	by = cX
ak:
	h9 = m.G1
	if h9 == 0 {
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
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(n == 5) != 0 {
		goto an
	}
ao:
	ic = m.G1
	if ic == 0 {
		goto ap
	}
	bA = e
	c4 = k
	bB = cY
	bC = cZ
	bD = g
	e9 = c0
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
	id = m.G1
	if id != 0 {
		goto ar
	}
	bG = bD ^ 1
as:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(db == 6) != 0 {
		goto at
	}
	fa = c9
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
	D = fa
	t = da
	z = bF
	K = db
	A = dc
	E = dd
	F = de
	L = dk
a:
	ii = m.G1
	if ii == 0 {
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
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(bY == 7) != 0 {
		goto aw
	}
ax:
	iS = m.G1
	if iS == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 76
	fG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	fI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(p)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(p)+28))
	fO = *(*int32)(unsafe.Add(a, uint32(p)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(p)+36))
	fQ = *(*int32)(unsafe.Add(a, uint32(p)+40))
	fR = *(*int32)(unsafe.Add(a, uint32(p)+44))
	fS = *(*int32)(unsafe.Add(a, uint32(p)+48))
	fT = *(*int32)(unsafe.Add(a, uint32(p)+52))
	fU = *(*int32)(unsafe.Add(a, uint32(p)+56))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+60))
	fW = *(*int32)(unsafe.Add(a, uint32(p)+64))
	i2 = *(*int64)(unsafe.Add(a, uint32(p)+68))
	fX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = fH
	k = fX
	q = fI
	aB = fJ
	g = fK
	b7 = fL
	dl = fM
	dm = fN
	dn = fO
	do = fP
	b8 = fR
	dp = fQ
	dq = fS
	dr = fT
	ds = fU
	dt = fV
	du = fW
	fz = i2
	goto p
b:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = az
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(iY)))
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
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 76
	m.StepsLeft = b
	return 0
q:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	n = f4
	goto r
s:
	dv = 4
	dw = *(*int32)(unsafe.Add(a, uint32(k+dv)))
	dx = 16
	dy = *(*int32)(unsafe.Add(a, uint32(q+dx)))
	dz = b7 & -4
	dA = *(*int32)(unsafe.Add(a, uint32(dz+8)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA+dv)))
	dC = dB + dx
	b2 = *(*int64)(unsafe.Add(a, uint32(dC)))
	dD = base.I32_wrap_i64(b2)
	fA = b2 & 1
	aH = dB
	a7 = dD
	d = int32(uint32(dD) >> 24)
	c = dw - dy<<2
	b9 = dC
	aR = base.B2i32(fA == 0)
	aC = base.I32_wrap_i64(int64(uint64(b2) >> 40))
	f = dA
	o = dz
	h = dw
	i = dy
	l = fA
	fB = b2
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
	a8 = base.I32_wrap_i64(int64(uint64(fB) >> 8))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(aH+dF)))
	cc = 2
	ba = c + f7<<(uint(cc)%32)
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
	Fn8902(m, bb, q, aB, d)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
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
	gb = *(*int32)(unsafe.Add(a, uint32(dJ)))
	cd = dJ
	aT = gb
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
	ge = base.B2i32(w&bd == 0)
	if w&bd == 0 {
		aJ = ge
		ae = ac
		u = bd
		goto c
	}
	gf = *(*int32)(unsafe.Add(a, uint32(c)))
	be = gf
	ce = bd
	goto D
az:
	aJ = dL
	ae = ac
	u = 1
	goto c
E:
	dM = 0
	gh = m.G1
	if gh == 2 {
		goto aA
	}
	ad = be
aB:
	gp = m.G1
	if gp == 2 {
		goto aC
	}
	dN = dM
aD:
	gw = m.G1
	if gw != 0 {
		goto aE
	}
	dO = base.B2i32(ad == 0)
aF:
	gx = m.G1
	if gx == 0 {
		goto aG
	}
aH:
	gz = m.G1
	dP = 0
	if base.B2i32(gz == dP)|base.B2i32(dN == dP) != 0 {
		goto aI
	}
	dQ = ad
aJ:
	dR = dQ
aK:
	gC = m.G1
	if gC == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = 1
	gN = m.G1
	if gN == dU {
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
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	ad = gn
	goto aB
aM:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	dS = 4
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + dS
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = ad
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + dS
	dT = 0
	goto g
aC:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	dN = gv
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
	gy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if gy&31 == 7 {
		dR = ad
		goto aK
	}
h:
	goto aH
aI:
	m.StepsLeft = b - 1
	gA = Fn6090(m, ad, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		goto aM
	}
	dQ = gA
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
	gQ = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cf = gQ
aP:
	gR = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(gR+16)))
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
	d4 = dX
aW:
	d5 = d4 << 2
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gZ&32 != 0 {
		goto aX
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(H+20)))
	d6 = g0
aY:
	g1 = *(*int32)(unsafe.Add(a, uint32(d6+d5)))
	*(*int32)(unsafe.Add(a, uint32(c+d5))) = g1
aZ:
	ck = aI
a0:
	*(*int32)(unsafe.Add(a, uint32(dW))) = ck
	d7 = dW
	d8 = ck
	goto H
aN:
	dV = q + 16
	gP = *(*int32)(unsafe.Add(a, uint32(dV)))
	aJ = dV
	ae = H
	u = gP
	goto c
aO:
	cf = int32(uint32(dY)>>15) & 127
	goto aP
aQ:
	gS = *(*int32)(unsafe.Add(a, uint32(cg+8)))
	ch = gS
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
	d1 = c + aU
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gT&32 != 0 {
		goto a2
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d2 = gU
a3:
	gV = *(*int32)(unsafe.Add(a, uint32(d2+aU-4)))
	*(*int32)(unsafe.Add(a, uint32(d1-4))) = gV
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if gW&32 != 0 {
		goto a4
	}
	gX = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d3 = gX
a5:
	gY = *(*int32)(unsafe.Add(a, uint32(d3+aU)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = gY
	cj = d0 + 2
	if aI&2147483646 != cj {
		aU = aU + 8
		d0 = cj
		goto a1
	}
	if aI&1 == 0 {
		goto aZ
	}
	d4 = cj
	goto aW
a2:
	d2 = ci
	goto a3
a4:
	d3 = ci
	goto a5
aX:
	d6 = ci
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
	d9 = base.B2i32(d <= u)
	if d <= u {
		bh = d9
		bi = ae
		aX = u
		bj = cl
		goto L
	}
	aV = d - u
	if aV <= 0 {
		cr = d9
		cs = ae
		ct = aV
		cu = w
		goto i
	}
	cm = aV & 7
	if uint32(u-d) <= 4294967288 {
		goto a6
	}
	ee = aV
	ef = w
	eg = 0
a7:
	co = 2
	eh = cm
	cp = h + (eg<<(uint(co)%32) + u<<(uint(co)%32) - i<<(uint(co)%32))
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = 2
	ei = cp + 4
	cq = eh - 1
	if cq != 0 {
		eh = cq
		cp = ei
		goto a8
	}
	cr = cq
	cs = ei
	ct = ee
	cu = ef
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
	ea = 0
	cn = ea - aV&2147483640
	aK = c + u<<2
	eb = ea
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aK))) = b3
	*(*int64)(unsafe.Add(a, uint32(aK+24))) = b3
	*(*int64)(unsafe.Add(a, uint32(aK+16))) = b3
	ec = 8
	*(*int64)(unsafe.Add(a, uint32(aK+ec))) = b3
	ed = aK + 32
	aW = eb - ec
	if aW != cn {
		aK = ed
		eb = aW
		goto a9
	}
	if cm == 0 {
		cr = cm
		cs = ed
		ct = cn
		cu = aW
		goto i
	}
	ee = cn
	ef = aW
	eg = 0 - aW
	goto a7
K:
	ej = base.B2i32(aL != d)
	if aL != d {
		cv = ej
		cw = bf
		cx = bg
		bk = aL
		cy = aS
		goto N
	}
	y = e
	B = k
	R = ej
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
	Fn8932(m, e, f, 0, bk, d, d)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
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
	ek = 8
	cD = *(*int32)(unsafe.Add(a, uint32(e+ek)))
	el = 28
	ha = *(*int32)(unsafe.Add(a, uint32(aE+ek)))
	em = 2
	hb = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if uint32(cD-el) <= uint32(ha<<(uint(em)%32)+c+hb<<(uint(em)%32)+el) {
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
	en = aE + 17
bd:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	aa = eo
	N = cD
	O = cB
	aZ = eo & 24958
	P = cC
	goto S
ba:
	g9 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	cC = g9
	goto bb
bc:
	en = Z
	goto bd
T:
	if aZ != 0 {
		bA = e
		c4 = k
		bB = s
		bC = aD
		bD = g
		e9 = aa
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
	ep = Z + 8
	hd = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = ep
	er = hd
bf:
	j = er
	W = eq
	goto U
be:
	eq = aZ
	er = d
	goto bf
V:
	m.StepsLeft = b - 1
	Fn8902(m, N, s, aD, j)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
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
	es = s + 16
	hh = *(*int32)(unsafe.Add(a, uint32(es)))
	cE = es
	af = hh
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
	hk = base.B2i32(af != 1)
	if af != 1 {
		a3 = hk
		aF = aa
		x = af
		aM = N
		ah = O
		bp = W
		goto d
	}
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = hl
	goto ac
ad:
	et = 0
	hn = m.G1
	if hn == 2 {
		goto bg
	}
	ag = bn
bh:
	hu = m.G1
	if hu == 2 {
		goto bi
	}
	eu = et
bj:
	hB = m.G1
	if hB != 0 {
		goto bk
	}
	ev = base.B2i32(ag == 0)
bl:
	hC = m.G1
	if hC == 0 {
		goto bm
	}
bn:
	hE = m.G1
	ew = 0
	if base.B2i32(hE == ew)|base.B2i32(eu == ew) != 0 {
		goto bo
	}
	ex = ag
bp:
	ey = ex
bq:
	hH = m.G1
	if hH == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hS = m.G1
	if hS == 1 {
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
	Q = eA
	goto ae
bg:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	ag = ht
	goto bh
bs:
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = 0
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	ez = 4
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + ez
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ag
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + ez
	eA = 0
	goto j
bi:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	eu = hA
	goto bj
bk:
	ev = et
	goto bl
bm:
	if ev != 0 {
		goto k
	}
	if ag&3 != 0 {
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if hD&31 == 7 {
		ey = ag
		goto bq
	}
k:
	goto bn
bo:
	m.StepsLeft = b - 1
	hF = Fn6090(m, ag, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto bs
	}
	ex = hF
	goto bp
br:
	eA = ey
	goto j
af:
	eB = base.B2i32(Q != 2)
	if eB == 0 {
		goto bt
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eD&8192 != 0 {
		goto bu
	}
	hV = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	cF = hV
bv:
	hW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cG = *(*int32)(unsafe.Add(a, uint32(hW+16)))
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
	eE = 0
	eF = base.B2i32(eE < ab)
	if eF == eE {
		goto bA
	}
	a0 = Q + 12
	eG = 0
	if ab != 1 {
		goto bB
	}
	cI = eG
	eN = W
bC:
	eO = cI << 2
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if h5&32 != 0 {
		goto bD
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(Q+20)))
	eP = h6
bE:
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+eO)))
	*(*int32)(unsafe.Add(a, uint32(c+eO))) = eQ
	cJ = eQ
	bo = ab
	cK = a0
	cL = cI
	cM = eN
l:
	eR = s + 16
	*(*int32)(unsafe.Add(a, uint32(eR))) = bo
	eS = eR
	eT = cJ
	eU = bo
	eV = cK
	eW = cL
	eX = cM
	goto ag
bt:
	eC = s + 16
	hU = *(*int32)(unsafe.Add(a, uint32(eC)))
	a3 = eC
	aF = eB
	x = hU
	aM = N
	ah = O
	bp = W
	goto d
bu:
	cF = int32(uint32(eD)>>15) & 127
	goto bv
bw:
	hX = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	cH = hX
	goto bx
by:
	ab = cF
	goto bz
bA:
	cJ = eF
	bo = 0
	cK = N
	cL = O
	cM = W
	goto l
bB:
	eH = Q + 20
	a1 = 4
	eI = eG
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = a1 + c
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if hY&32 != 0 {
		goto bG
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(eH)))
	eK = hZ
bH:
	h0 = *(*int32)(unsafe.Add(a, uint32(eK+a1-4)))
	*(*int32)(unsafe.Add(a, uint32(eJ-4))) = h0
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if h1&32 != 0 {
		goto bI
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(eH)))
	eL = h2
bJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(eL+a1)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = h3
	a2 = eI + 2
	eM = base.B2i32(ab&2147483646 != a2)
	if ab&2147483646 != a2 {
		a1 = a1 + 8
		eI = a2
		goto bF
	}
	h4 = base.B2i32(ab&1 == 0)
	if ab&1 == 0 {
		cJ = h4
		bo = ab
		cK = a0
		cL = a2
		cM = eM
		goto l
	}
	cI = a2
	eN = eM
	goto bC
bG:
	eK = a0
	goto bH
bI:
	eL = a0
	goto bJ
bD:
	eP = a0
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
	eY = base.B2i32(j <= x)
	if j <= x {
		bu = eY
		bv = aF
		a6 = x
		bw = aM
		bx = ah
		by = cN
		goto ak
	}
	a4 = j - x
	if a4 <= 0 {
		cT = eY
		cU = aF
		cV = a4
		cW = ah
		goto m
	}
	cO = a4 & 7
	if uint32(x-j) <= 4294967288 {
		goto bK
	}
	e3 = a4
	e4 = ah
	e5 = 0
bL:
	cQ = 2
	e6 = cO
	cR = h + (e5<<(uint(cQ)%32) + x<<(uint(cQ)%32) - i<<(uint(cQ)%32))
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = 2
	e7 = cR + 4
	cS = e6 - 1
	if cS != 0 {
		e6 = cS
		cR = e7
		goto bM
	}
	cT = cS
	cU = e7
	cV = e3
	cW = e4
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
	eZ = 0
	cP = eZ - a4&2147483640
	aN = c + x<<2
	e0 = eZ
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aN))) = b4
	*(*int64)(unsafe.Add(a, uint32(aN+24))) = b4
	*(*int64)(unsafe.Add(a, uint32(aN+16))) = b4
	e1 = 8
	*(*int64)(unsafe.Add(a, uint32(aN+e1))) = b4
	e2 = aN + 32
	a5 = e0 - e1
	if a5 != cP {
		aN = e2
		e0 = a5
		goto bN
	}
	if cO == 0 {
		cT = cO
		cU = e2
		cV = cP
		cW = a5
		goto m
	}
	e3 = cP
	e4 = a5
	e5 = 0 - a5
	goto bL
aj:
	e8 = base.B2i32(aO != j)
	if aO != j {
		cY = e8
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
	R = e8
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
	Fn8932(m, e, f, 0, bz, j, j)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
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
	bG = e9
	goto as
at:
	m.StepsLeft = b - 1
	ig = Fn8936(m, bA, bF, bB, bC, bE, bG)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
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
	fa = ig
	goto au
av:
	df = 4
	*(*int32)(unsafe.Add(a, uint32(B+df))) = v
	bH = *(*int32)(unsafe.Add(a, uint32(z+df)))
	fb = 8
	bI = *(*int32)(unsafe.Add(a, uint32(bH+fb)))
	fc = 2
	aP = v + bI<<(uint(fc)%32)
	aG = *(*int32)(unsafe.Add(a, uint32(y+fb)))
	fd = 28
	bJ = aG - fd
	ij = *(*int32)(unsafe.Add(a, uint32(bH+df)))
	if uint32(bJ) <= uint32(aP+ij<<(uint(fc)%32)+fd) {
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
	ik = *(*int32)(unsafe.Add(a, uint32(A+4)))
	il = *(*int32)(unsafe.Add(a, uint32(bH)))
	im = *(*int32)(unsafe.Add(a, uint32(A)))
	dg = bI - t
	if dg <= 0 {
		goto n
	}
	fe = dg & 7
	if uint32(t-bI) <= 4294967288 {
		goto bO
	}
	fi = 0
bP:
	fj = 2
	fk = fe
	di = E + (t<<2 + fi<<(uint(fj)%32) - F<<(uint(fj)%32))
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = 2
	fl = fk - 1
	if fl != 0 {
		fk = fl
		di = di + 4
		goto bQ
	}
n:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	fm = aP + 8
	if C != 0 {
		goto bR
	}
	fn = 572653569
bS:
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	*(*int32)(unsafe.Add(a, uint32(aP+4))) = ik | 1
	fo = 8
	*(*int64)(unsafe.Add(a, uint32(aG-fo))) = 0
	fp = 12
	*(*int32)(unsafe.Add(a, uint32(aG-fp))) = fm
	*(*int32)(unsafe.Add(a, uint32(aG-20))) = z
	*(*int32)(unsafe.Add(a, uint32(aG-24))) = aP + fp
	*(*int32)(unsafe.Add(a, uint32(bJ))) = il + D<<2
	*(*int32)(unsafe.Add(a, uint32(aG-16))) = im
	*(*int32)(unsafe.Add(a, uint32(y+fo))) = bJ
	m.StepsLeft = b
	return 10
bO:
	ff = 0
	fg = ff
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
	fh = 8
	*(*int64)(unsafe.Add(a, uint32(aQ+fh))) = b5
	dh = fg - fh
	if dh != ff-dg&2147483640 {
		fg = dh
		aQ = aQ + 32
		goto bT
	}
	if fe == 0 {
		goto n
	}
	fi = 0 - dh
	goto bP
bR:
	fn = 572653825
	goto bS
aw:
	fq = 0
	io = m.G1
	if io == 2 {
		goto bU
	}
	fr = fq
bV:
	iv = m.G1
	if iv == 2 {
		goto bW
	}
	fs = fq
bX:
	iC = m.G1
	if iC == 0 {
		goto bY
	}
	dj = fr
bZ:
	iE = m.G1
	fv = 0
	if base.B2i32(iE == fv)|base.B2i32(fs == fv) != 0 {
		goto b0
	}
b1:
	iG = m.G1
	if iG == 0 {
		goto b2
	}
b3:
	iR = m.G1
	if iR == 1 {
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
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir - 4
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	fr = iu
	goto bV
b4:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = 0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	fx = 4
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + fx
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dj
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + fx
	goto b3
bW:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	fs = iB
	goto bX
bY:
	iD = m.G0
	ft = iD - 16
	m.G0 = ft
	fu = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ft)+12)) = fu
	dj = fu
	goto bZ
b0:
	fw = 1
	m.StepsLeft = b - 1
	Fn8591(m, dj, fw)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == fw {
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
func Fn9476(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn9476(m, e, as, cZ)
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
	Fn9476(m, e, ay, bI)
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
	Fn9476(m, e, aA, c6)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16985944
	switch bJ - 1 {
	case 0:
		goto ba
	case 1:
		d = c
		goto a
	default:
		c9 = 16839950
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
	c9 = 16833112
	goto bb
V:
	m.StepsLeft = b - 1
	Fn9226(m, aC, aB, aF, aE, 323, aD, c)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16985944
	switch bL - 1 {
	case 0:
		goto bc
	case 1:
		d = c
		goto a
	default:
		de = 16839950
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
	de = 16833112
	goto bd
aa:
	m.StepsLeft = b - 1
	Fn9226(m, aH, aG, aK, aJ, 324, aI, aL)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16986629
	switch bM - 1 {
	case 0:
		goto be
	case 1:
		d = c
		goto a
	default:
		di = 16839950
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
	di = 16833112
	goto bf
af:
	m.StepsLeft = b - 1
	Fn9226(m, aP, aO, aS, aR, 323, aQ, aT)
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
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 16986614
	switch bN - 1 {
	case 0:
		goto bg
	case 1:
		d = c
		goto a
	default:
		dm = 16839950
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
	dm = 16833112
	goto bh
ak:
	m.StepsLeft = b - 1
	Fn9226(m, aX, aW, a0, aZ, 324, aY, a1)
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
	Fn9221(m, a3, a2, a4, a5, 318)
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
	*(*int32)(unsafe.Add(a, uint32(h)+80)) = 18105512
	switch Y - 1 {
	case 0:
		goto bi
	case 1:
		d = h
		goto a
	default:
		dp = 16839950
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
	dp = 16833112
	goto bj
at:
	m.StepsLeft = b - 1
	Fn9226(m, ba, a9, bd, bc, 324, bb, be)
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
	ga = Fn9531(m, f9)
	a = m.M
	b = m.StepsLeft
	if ga == 0 {
		C = bU
		goto c
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bV+20)))
	m.StepsLeft = b - 1
	gc = Fn9531(m, gb)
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
	bS = Fn9531(m, f5)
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
	Fn9221(m, bg, bh, bi, bj, bf)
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
	gt = Fn9531(m, gs)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		D = b3
		goto d
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	m.StepsLeft = b - 1
	gv = Fn9531(m, gu)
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
	b1 = Fn9531(m, gn)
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
	Fn9221(m, bl, bm, bn, bo, bk)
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
	gL = Fn9531(m, gK)
	a = m.M
	b = m.StepsLeft
	if gL == 0 {
		E = cc
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(cd+20)))
	m.StepsLeft = b - 1
	gN = Fn9531(m, gM)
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
	ca = Fn9531(m, gG)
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
	Fn9221(m, bq, br, bs, bt, bp)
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
	g3 = Fn9531(m, g2)
	a = m.M
	b = m.StepsLeft
	if g3 == 0 {
		F = cl
		goto f
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(cm+20)))
	m.StepsLeft = b - 1
	g5 = Fn9531(m, g4)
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
	cj = Fn9531(m, gY)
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
	Fn9221(m, bv, bw, bx, by, bu)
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
	hl = Fn9531(m, hk)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		G = cu
		goto g
	}
	hm = *(*int32)(unsafe.Add(a, uint32(cv+20)))
	m.StepsLeft = b - 1
	hn = Fn9531(m, hm)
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
	cs = Fn9531(m, hg)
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
	Fn9221(m, bA, bB, bC, bD, bz)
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
	hD = Fn9531(m, hC)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		H = cC
		goto h
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cD+20)))
	m.StepsLeft = b - 1
	hF = Fn9531(m, hE)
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
	cA = Fn9531(m, hy)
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
	Fn9221(m, cF, cG, cH, cI, cE)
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
func Fn9509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, dp, dq, dr, ds, dt, h, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, R, O, bu, at, b7, b8, b9, ca, au, av int32
	var aw, ax, ay, az, aA, dJ, dK, dL, dM, dN, dO, dP, u, dQ, dR, cb int32
	var cc, dS, Z, aN, S, c, dT, dU, cd, dV, aB, P, dW, dX, dY, aO int32
	var aP, aQ, aR, dZ, ce, d0, d1, aS, cf, cg, ch, d2, d3, d4, aT, aU int32
	var aV, aW, d5, ci, d6, d7, bv, bw, bx, by, d8, cj, d9, ea, eb, ec int32
	var ed, ee, ef, ck, eg, eh, ei, ej, ek, el, em, cl, en, eo, aa, bz int32
	var ep, cm, eq, er, es, et, eu, ev, ew, ex, cn, ey, ez, eA, eB, eC int32
	var eD, eE, d, l, n, co, bA, eF, bB, cp, cq, cr, i, j, p, q int32
	var r, s, ab, bC, o, bD, f, eG, eH, cs, eI, ac, e, eJ, aX, eK int32
	var eL, eM, aY, aC, eN, eO, eP, ct, cu, eQ, cv, bE, aZ, eR, cw, ad int32
	var eS, eT, eU, eV, a0, aD, eW, eX, eY, bF, aE, eZ, e0, a1, e1, e2 int32
	var e3, a2, aF, e4, e5, e6, cx, ae, e7, cy, e8, e9, aG, fa, bG, fb int32
	var a3, fc, cz, bH, fd, fe, ff, a4, fg, cA, a5, bI, fh, fi, fj, a6 int32
	var a7, fk, fl, T, af, v, t, fm, ag, cB, a8, fn, bJ, aH, cC, cD int32
	var fo, a9, fp, bK, bL, cE, cF, cG, bM, cH, fq, bN, cI, ba, cJ, cK int32
	var cL, cM, cN, cO, cP, bO, cQ, bP, bQ, fr, cR, fs, cS, cT, cU, cV int32
	var ft, cW, fu, bb, bc, bR, bS, bd, fv, fw, fx, fy, fz, fA, aI, fB int32
	var fC, fD, fE, fF, be, cX, bT, bU, bV, fG, fH, fI, fJ, fK, fL, fM int32
	var cY, fN, cZ, U, c0, fO, fP, bW, c1, c2, bf, fQ, c3, fR, fS, c4 int32
	var ah, fT, fU, fV, fW, fX, fY, fZ, f0, aJ, f1, f2, f3, c5, f4, bX int32
	var f5, ai, aj, ak, al, am, an, ao, ap, f6, c6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, ge, gf, gg, gh, gi, gj, gk, c8, gl, gm, aq, bY, gn int32
	var c9, gp, gq, gr, gs, gt, gu, gv, gw, da, gx, gy, gz, gA, gB, gC int32
	var gD, V, bg, aK, aL, bh, bi, bj, w, aM, bk, bl, bm, bn, bo, bp int32
	var gE, db, gF, dc, gG, dd, gH, gI, bZ, bq, b0, b1, gJ, br, gK, gL int32
	var gM, gN, gO, ar, gP, gQ, gR, gS, gT, gU, bs, de, b2, b3, b4, b5 int32
	var gV, gW, gX, gY, gZ, g0, g1, df, g2, dg, W, dh, g3, g4, b6, di int32
	var dj, bt, g5, dk, g6, g7, dl, Q, g8, dm, g9, ha, hb, hc, hd, he int32
	var hf, as, hg, hh, hi, dn, hj, do, X, Y, hk, x, y, z, A, B int32
	var C, D, E, F, G, H, I, J, K, L, N, hl, hm, hn, ho, hp int32
	var hq, k, hr, hs, ht int32
	var hu, hv, hw, hx int64
	_, _ = eq, gp
	g = 0
	dp = m.G1
	if dp == 2 {
		goto l
	}
	R = l0
	O = l1
	bu = l2
	at = l3
	b7 = g
	b8 = g
	b9 = g
	ca = g
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
m:
	dJ = m.G1
	if dJ == 2 {
		goto n
	}
	u = g
o:
	dQ = m.G1
	if dQ == 0 {
		goto p
	}
	Z = b7
	aN = b8
	S = b9
	c = ca
q:
	dT = m.G1
	if dT == 0 {
		goto r
	}
	aB = bu
	P = aN
s:
	dW = m.G1
	if dW == 0 {
		goto t
	}
	aO = R
	aP = aB
	aQ = at
	aR = Z
u:
	dZ = m.G1
	ce = 0
	if base.B2i32(dZ == ce)|base.B2i32(u == ce) != 0 {
		goto v
	}
w:
	d1 = m.G1
	if d1 == 0 {
		X = O
		Y = c
		goto b
	}
	aS = aO
	cf = aP
	cg = aQ
	ch = aR
x:
	d2 = m.G1
	if d2 == 0 {
		goto y
	}
	aT = aS
	aU = cf
	aV = cg
	aW = ch
z:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(u == 1) != 0 {
		goto A
	}
B:
	d7 = m.G1
	if d7 == 0 {
		X = O
		Y = c
		goto b
	}
	bv = aT
	bw = aU
	bx = aV
	by = aW
C:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
E:
	eE = m.G1
	if eE == 0 {
		goto F
	}
	d = bv
	l = bw
	n = bx
	co = by
	bA = P
G:
	eF = m.G1
	if eF == 0 {
		goto H
	}
	cp = O
	cq = bA
	cr = au
	i = av
	j = aw
	p = ax
	q = ay
	r = az
	s = aA
I:
	ab = cp
	bC = co
	o = cq
	bD = S
	f = cr
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = m.G1
	if eG == 0 {
		goto J
	}
	ac = bC
	e = bD
K:
	eJ = m.G1
	if eJ == 0 {
		goto L
	}
	aX = ab
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aY = aX
	aC = ac
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
Q:
	eP = m.G1
	if eP == 0 {
		goto R
	}
	ct = aY
	cu = aC
S:
	eQ = m.G1
	if eQ == 0 {
		goto T
	}
	bE = ct
	aZ = cu
U:
	eR = m.G1
	if eR == 0 {
		goto V
	}
	a0 = bE
	aD = aZ
W:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(u == 4) != 0 {
		goto X
	}
Y:
	eY = m.G1
	if eY == 0 {
		goto Z
	}
	bF = a0
	aE = aD
g:
	eZ = m.G1
	if eZ == 0 {
		goto aa
	}
	a1 = bF
ab:
	e1 = m.G1
	if e1 == 0 {
		goto ac
	}
	a2 = a1
	aF = aE
ad:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(u == 5) != 0 {
		goto ae
	}
af:
	e6 = m.G1
	if e6 == 0 {
		goto ag
	}
	cx = a2
	ae = aF
ah:
	e7 = m.G1
	if e7 == 0 {
		goto ai
	}
	a5 = cx
	bI = ae
aj:
	fh = m.G1
	if fh == 0 {
		goto ak
	}
	a6 = bI
	a7 = e
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(u == 6) != 0 {
		goto am
	}
an:
	T = a5
	af = a6
	v = a7
	t = f
c:
	fm = m.G1
	if fm == 0 {
		goto ao
	}
	cF = T
	cG = af
	bM = v
	cH = t
ap:
	fq = m.G1
	if fq == 0 {
		goto aq
	}
	cL = cF
	cM = cG
	cN = o
	cO = cH
ar:
	cP = cL
	bO = cM
	cQ = cN
	bP = bM
	bQ = cO
as:
	fr = m.G1
	if fr == 0 {
		goto at
	}
	bb = d
	bc = cP
	bR = l
	bS = n
	bd = cQ
au:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(u == 7) != 0 {
		goto av
	}
	bX = bc
aw:
	f5 = m.G1
	if f5 == 0 {
		X = bX
		Y = c
		goto b
	}
	ai = bb
	aj = bX
	ak = bR
	al = bS
	am = bO
	an = bd
	ao = bP
	ap = bQ
d:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(u == 8) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	V = ai
	bg = aj
	aK = ak
	aL = al
	bh = am
	bi = an
	bj = ao
	w = c
	aM = ap
	bk = i
	bl = j
	bm = p
	bn = q
	bo = r
	bp = s
e:
	gE = m.G1
	if gE == 0 {
		goto aA
	}
	bZ = V
	bq = bg
	b0 = aK
	b1 = bi
aB:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(u == 9) != 0 {
		goto aC
	}
	do = bq
aD:
	X = do
	Y = w
b:
	hk = m.G1
	if hk == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 60
	dt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dA = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dB = *(*int32)(unsafe.Add(a, uint32(h)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(h)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+40))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+44))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+48))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+52))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+56))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = du
	O = dI
	bu = dv
	at = dw
	b7 = dx
	b8 = dy
	b9 = dz
	ca = dA
	au = dB
	av = dC
	aw = dD
	ax = dE
	ay = dF
	az = dG
	aA = dH
	goto m
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = N
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = L
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 60
	m.StepsLeft = b
	return 0
n:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	u = dP
	goto o
p:
	dR = m.G0
	cb = dR - 32
	m.G0 = cb
	cc = *(*int32)(unsafe.Add(a, uint32(R+288)))
	dS = *(*int32)(unsafe.Add(a, uint32(cc+16)))
	Z = base.B2i32(O == 0)
	aN = dS
	S = cc
	c = cb
	goto q
r:
	if Z != 0 {
		d = R
		l = bu
		n = at
		co = Z
		bA = aN
		goto G
	}
	if aN == 0 {
		X = O
		Y = c
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(S+24)))
	cd = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	aB = dV - 89
	P = cd
	goto s
t:
	switch aB {
	case 0:
		aS = R
		cf = aB
		cg = at
		ch = Z
		goto x
	default:
		bv = R
		bw = aB
		bx = at
		by = Z
		goto C
	case 8:
	}
	dX = *(*int32)(unsafe.Add(a, uint32(P+8)))
	dY = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aO = R + 276
	aP = R + 4
	aQ = dX
	aR = dY
	goto u
v:
	m.StepsLeft = b - 1
	Fn9221(m, aP, aO, aQ, aR, 200)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		x = aO
		y = O
		z = aP
		A = aQ
		B = aR
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = 0
		goto a
	}
	goto w
y:
	d3 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	d4 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	aT = aS + 276
	aU = aS + 4
	aV = d3
	aW = d4
	goto z
A:
	m.StepsLeft = b - 1
	Fn9221(m, aU, aT, aV, aW, 174)
	a = m.M
	b = m.StepsLeft
	ci = 1
	d6 = m.G1
	if d6 == ci {
		x = aT
		y = O
		z = aU
		A = aV
		B = aW
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = ci
		goto a
	}
	goto B
D:
	cj = 0
	d9 = m.G1
	if d9 == 2 {
		goto aF
	}
	ck = cj
aG:
	eg = m.G1
	if eg == 2 {
		goto aH
	}
	cl = cj
aI:
	en = m.G1
	if en == 0 {
		goto aJ
	}
	bz = ck
aK:
	ep = m.G1
	cm = 0
	if base.B2i32(ep == cm)|base.B2i32(cl == cm) != 0 {
		goto aL
	}
aM:
	es = m.G1
	if es == 0 {
		goto aN
	}
aO:
	eD = m.G1
	if eD == 1 {
		x = bv
		y = O
		z = bw
		A = bx
		B = by
		C = P
		D = S
		E = c
		F = au
		G = av
		H = aw
		I = ax
		J = ay
		K = az
		L = aA
		N = 2
		goto a
	}
	goto E
aF:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	ck = ef
	goto aG
aP:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cn = 4
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + cn
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bz
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + cn
	goto aO
aH:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cl = em
	goto aI
aJ:
	eo = m.G0
	aa = eo - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 15505
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = 16804209
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aa))) = 16981904
	bz = aa
	goto aK
aL:
	m.StepsLeft = b - 1
	eq = Fn9803(m, 18692832, 17010756, bz)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if bA != 0 {
		bB = 0
		cp = bB
		cq = bB
		cr = bB
		i = d + 276
		j = d + 4
		p = S + 16
		q = d + 172
		r = S + 24
		s = d + 288
		goto I
	}
	X = 0
	Y = c
	goto b
J:
	eH = *(*int32)(unsafe.Add(a, uint32(r)))
	cs = *(*int32)(unsafe.Add(a, uint32(eH+o<<2)))
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(cs))))
	ac = eI - 89
	e = cs
	goto K
L:
	switch ac {
	case 0:
		a5 = ab
		bI = ac
		goto aj
	default:
		T = ab
		af = ac
		v = e
		t = f
		goto c
	case 8:
	}
	aX = base.B2i32(ab&1 == 0)
	goto M
N:
	if aX != 0 {
		ct = aX
		cu = ac
		goto S
	}
	eL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aY = eM
	aC = eL
	goto O
P:
	m.StepsLeft = b - 1
	Fn9221(m, j, i, aY, aC, 199)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		x = d
		y = aY
		z = l
		A = n
		B = aC
		C = o
		D = e
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 3
		goto a
	}
	goto Q
R:
	T = 1
	af = aC
	v = e
	t = f
	goto c
T:
	cv = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = cv
	aZ = cv
	goto U
V:
	cw = bE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ad == 0 {
		bF = ad
		aE = aZ
		goto g
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(ad+30))))
	if eS != 0 {
		bF = ad
		aE = aZ
		goto g
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ad+28))))
	if eT&64 == 0 {
		cw = ad
		goto aQ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a0 = eV
	aD = eU
	goto W
X:
	m.StepsLeft = b - 1
	Fn9221(m, j, i, a0, aD, 201)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		x = d
		y = a0
		z = l
		A = n
		B = aD
		C = o
		D = e
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 4
		goto a
	}
	goto Y
Z:
	T = 0
	af = aD
	v = e
	t = f
	goto c
aa:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+28))))
	a1 = base.B2i32(e0&32 == 0)
	goto ab
ac:
	if a1 != 0 {
		cx = a1
		ae = aE
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a2 = e3
	aF = e2
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9221(m, j, i, a2, aF, 198)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		x = d
		y = a2
		z = l
		A = n
		B = aF
		C = o
		D = e
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 5
		goto a
	}
	goto af
ag:
	T = 0
	af = aF
	v = e
	t = f
	goto c
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(e+12)))
	e8 = base.B2i32(uint32(cy) < 2)
	if uint32(cy) < 2 {
		ai = d
		aj = e8
		ak = l
		al = n
		am = ae
		an = o
		ao = e
		ap = f
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	aG = e + 8
	fa = *(*int32)(unsafe.Add(a, uint32(aG)))
	bG = e9 + fa
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fb != 95 {
		ai = d
		aj = bG
		ak = l
		al = n
		am = ae
		an = o
		ao = aG
		ap = f
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(bG+1))))
	if a3 == 48 {
		ai = d
		aj = a3
		ak = l
		al = n
		am = ae
		an = o
		ao = aG
		ap = f
		goto d
	}
	fc = base.B2i32(base.B2i32(uint32((a3-48)&255) < 10) == 0)
	if base.B2i32(uint32((a3-48)&255) < 10) == 0 {
		ai = d
		aj = fc
		ak = l
		al = n
		am = ae
		an = o
		ao = aG
		ap = f
		goto d
	}
	cz = 255
	bH = f & cz
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	fe = *(*int32)(unsafe.Add(a, uint32(aG)))
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fd+fe+1))))
	a4 = (ff - 48) & cz
	fg = base.B2i32(uint32(a4) < uint32(bH))
	if uint32(a4) < uint32(bH) {
		goto aR
	}
	cA = a4
aS:
	T = 0
	af = fg
	v = a4
	t = cA
	goto c
aR:
	cA = bH
	goto aS
ak:
	if f&255 == 0 {
		cF = a5
		cG = bI
		bM = e
		cH = f
		goto ap
	}
	fi = *(*int32)(unsafe.Add(a, uint32(e+8)))
	fj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	a6 = fi
	a7 = fj
	goto al
am:
	m.StepsLeft = b - 1
	Fn9221(m, j, i, a6, a7, 173)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		x = d
		y = a5
		z = l
		A = n
		B = a6
		C = o
		D = a7
		E = c
		F = f
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 6
		goto a
	}
	goto an
ao:
	ag = o + 1
	cB = *(*int32)(unsafe.Add(a, uint32(p)))
	a8 = base.B2i32(uint32(ag) < uint32(cB))
	if uint32(ag) < uint32(cB) {
		ab = T
		bC = a8
		o = ag
		bD = v
		f = t
		goto f
	}
	if t&255 != 0 {
		goto aT
	}
	cE = T & 1
	if cE != 0 {
		cP = cE
		bO = a8
		cQ = ag
		bP = v
		bQ = t
		goto as
	}
	X = 0
	Y = c
	goto b
aT:
	fn = *(*int32)(unsafe.Add(a, uint32(d+288)))
	bJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if bJ == 0 {
		V = d
		bg = bJ
		aK = l
		aL = n
		bh = a8
		bi = ag
		bj = v
		w = c
		aM = t
		bk = i
		bl = j
		bm = p
		bn = q
		bo = r
		bp = s
		goto e
	}
	aH = bJ
	cC = a8
	cD = ag
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aH+30))))
	if fo == 1 {
		V = d
		bg = aH
		aK = l
		aL = n
		bh = cC
		bi = cD
		bj = v
		w = c
		aM = t
		bk = i
		bl = j
		bm = p
		bn = q
		bo = r
		bp = s
		goto e
	}
	a9 = aH + 28
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bK = fp | 32
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bL != 0 {
		aH = bL
		cC = bK
		cD = a9
		goto aU
	}
	V = d
	bg = bL
	aK = l
	aL = n
	bh = bK
	bi = a9
	bj = v
	w = c
	aM = t
	bk = i
	bl = j
	bm = p
	bn = q
	bo = r
	bp = s
	goto e
aq:
	bN = 1
	cI = 0
	ba = o + bN
	cJ = *(*int32)(unsafe.Add(a, uint32(p)))
	cK = base.B2i32(uint32(ba) < uint32(cJ))
	if uint32(ba) < uint32(cJ) {
		ab = bN
		bC = cK
		o = ba
		bD = bM
		f = cI
		goto f
	}
	cL = bN
	cM = cK
	cN = ba
	cO = cI
	goto ar
at:
	cR = d + 28
	fs = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = fs + 1
	*(*int32)(unsafe.Add(a, uint32(cR))) = cS
	cT = 8
	cU = *(*int32)(unsafe.Add(a, uint32(n+cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cU - cV
	ft = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cW = cV - ft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cW
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	hu = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hu
	bb = c + cT
	bc = cS
	bR = cW
	bS = cU
	bd = fu
	goto au
av:
	fw = m.G1
	if fw == 2 {
		goto aV
	}
	be = bd
	cX = g
	bT = bc
	bU = bb
	bV = g
aW:
	fG = m.G1
	if fG == 2 {
		goto aX
	}
	cY = g
aY:
	fN = m.G1
	if fN == 0 {
		goto aZ
	}
	U = cX
	c0 = g
a0:
	fO = m.G1
	if fO == 0 {
		goto a1
	}
a2:
	fQ = m.G1
	c3 = 0
	if base.B2i32(fQ == c3)|base.B2i32(cY == c3) != 0 {
		goto a3
	}
	c4 = U
a4:
	ah = c4
a5:
	fT = m.G1
	if fT == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f4 = m.G1
	if f4 == 1 {
		x = bb
		y = bc
		z = bR
		A = bS
		B = bO
		C = bd
		D = bP
		E = c
		F = bQ
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 7
		goto a
	}
	bX = c5
	goto aw
aV:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 20
	fA = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(aI)))
	fC = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	be = fB
	cX = fE
	bT = fF
	bU = fD
	bV = fC
	goto aW
a7:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = 0
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bU
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = U
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	c5 = 0
	goto h
aX:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	cY = fM
	goto aY
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(be)))
	U = cZ
	c0 = base.B2i32(cZ == 0)
	goto a0
a1:
	if c0 != 0 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bW = *(*int32)(unsafe.Add(a, uint32(U+8)))
	c1 = fP - bW
	c2 = U + bW
	bf = (-12 - c2) & 3
	if uint32(c1) < uint32(bf) {
		goto i
	}
	if !(uint32(c1-bf) < 16) {
		*(*int32)(unsafe.Add(a, uint32(U+8))) = bf + bW + 16
		ah = bf + (c2 + 12)
		goto a5
	}
i:
	goto a2
a3:
	m.StepsLeft = b - 1
	fR = Fn9176(m, be, 16, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		goto a7
	}
	c4 = fR
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bT
	*(*uint16)(unsafe.Add(a, uint32(ah)+2)) = uint16(bV)
	fU = 90
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(fU)
	hv = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = hv
	c5 = ah
	goto h
ax:
	c6 = 0
	f7 = m.G1
	if f7 == 2 {
		goto a8
	}
	c7 = c6
a9:
	ge = m.G1
	if ge == 2 {
		goto ba
	}
	c8 = c6
bb:
	gl = m.G1
	if gl == 0 {
		goto bc
	}
	bY = c7
bd:
	gn = m.G1
	c9 = 0
	if base.B2i32(gn == c9)|base.B2i32(c8 == c9) != 0 {
		goto be
	}
bf:
	gr = m.G1
	if gr == 0 {
		goto bg
	}
bh:
	gC = m.G1
	if gC == 1 {
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = ao
		E = c
		F = ap
		G = i
		H = j
		I = p
		J = q
		K = r
		L = s
		N = 8
		goto a
	}
	goto ay
a8:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	c7 = gd
	goto a9
bi:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + da
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = bY
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + da
	goto bh
ba:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	c8 = gk
	goto bb
bc:
	gm = m.G0
	aq = gm - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 15536
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 16804209
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 16908559
	*(*int32)(unsafe.Add(a, uint32(aq))) = 16970828
	bY = aq
	goto bd
be:
	m.StepsLeft = b - 1
	gp = Fn9803(m, 18692832, 17010756, bY)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	db = V + 28
	gF = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = gF + 1
	*(*int32)(unsafe.Add(a, uint32(db))) = dc
	gG = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	dd = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = gG - dd
	gH = *(*int32)(unsafe.Add(a, uint32(V+172)))
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = dd - gH
	gI = *(*int32)(unsafe.Add(a, uint32(V)))
	hw = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = hw
	bZ = w + 16
	bq = dc
	b0 = aM & 255
	b1 = gI
	goto aB
aC:
	br = 0
	gK = m.G1
	if gK == 2 {
		goto bj
	}
	bs = b1
	de = br
	b2 = b0
	b3 = bq
	b4 = bZ
	b5 = br
bk:
	gV = m.G1
	if gV == 2 {
		goto bl
	}
	df = br
bm:
	g2 = m.G1
	if g2 == 0 {
		goto bn
	}
	W = de
	dh = br
bo:
	g3 = m.G1
	if g3 == 0 {
		goto bp
	}
bq:
	g5 = m.G1
	dk = 0
	if base.B2i32(g5 == dk)|base.B2i32(df == dk) != 0 {
		goto br
	}
	dl = W
bs:
	Q = dl
bt:
	g8 = m.G1
	if g8 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hj = m.G1
	if hj == 1 {
		x = bZ
		y = bq
		z = b0
		A = aL
		B = bh
		C = b1
		D = bj
		E = w
		F = aM
		G = bk
		H = bl
		I = bm
		J = bn
		K = bo
		L = bp
		N = 9
		goto a
	}
	do = dn
	goto aD
bj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 24
	gO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(ar)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bs = gP
	de = gT
	b2 = gS
	b3 = gU
	b4 = gR
	b5 = gQ
	goto bk
bv:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bs
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = b4
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(as)+20)) = W
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 24
	dn = 0
	goto j
bl:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	df = g1
	goto bm
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(bs)))
	W = dg
	dh = base.B2i32(dg == 0)
	goto bo
bp:
	if dh != 0 {
		goto k
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(W+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(W+8)))
	di = g4 - b6
	dj = W + b6
	bt = (-12 - dj) & 3
	if uint32(di) < uint32(bt) {
		goto k
	}
	if !(uint32(di-bt) < 20) {
		*(*int32)(unsafe.Add(a, uint32(W+8))) = bt + b6 + 20
		Q = bt + (dj + 12)
		goto bt
	}
k:
	goto bq
br:
	m.StepsLeft = b - 1
	g6 = Fn9176(m, bs, 20, 4)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		goto bv
	}
	dl = g6
	goto bs
bu:
	dm = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+17)) = uint16(dm)
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = b3
	*(*uint16)(unsafe.Add(a, uint32(Q)+2)) = uint16(b5)
	g9 = 111
	*(*uint16)(unsafe.Add(a, uint32(Q))) = uint16(g9)
	*(*uint8)(unsafe.Add(a, uint32(Q)+19)) = uint8(dm)
	hx = *(*int64)(unsafe.Add(a, uint32(b4)))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = hx
	dn = Q
	goto j
aE:
	m.G0 = Y + 32
	m.StepsLeft = b
	return X
}
func Fn9555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var H, ac, E, C, fL, z, S, jp, fM, b2, y, jq, jr, aY, b3, js int32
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
	var eq, cx, mC, mD, mE, cy, cz, aM, g3, cA, g4, bo, cB, cC, cD, bp int32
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
	fI = Q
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
	fL = P
	z = fI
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
	a5 = y
	a6 = z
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
	cD = bj
	bp = bk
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
	cL = cD
	cM = bp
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
	P = hH
	Q = hF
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
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = s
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 16777635
	e8 = *(*int32)(unsafe.Add(a, uint32(w)))
	ny = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(B))) = ny
	bJ = e8 + 276
	bK = e8 + 4
	bL = aB - aa
	goto S
T:
	m.StepsLeft = b - 1
	Fn9225(m, bK, bJ, aa, bL, 253, B)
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
	Fn9542(m, bN, aa, bO, 16777635, 19)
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
	iw = Fn9231(m, bS, d, bT)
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
	iC = Fn9230(m, aU, d, aq)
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
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(fg)%32)))+uint32(_consts[91]))))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(J)>>(uint(dA)%32))&31|iI<<5)+uint32(_consts[92]))))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(J&7|iJ<<(uint(dA)%32))+uint32(_consts[93]))))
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
	iS = Fn9231(m, aW, aV, K)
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
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(i4)+uint32(_consts[94]))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(i5)+uint32(_consts[95]))))
	if fx == 0 {
		goto c6
	}
	if K == 1 {
		goto k
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+1))))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6)+uint32(_consts[94]))))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(i7+fx<<4)+uint32(_consts[95]))))
	if fy == 0 {
		goto c7
	}
	if K == 2 {
		goto k
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+2))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(i8)+uint32(_consts[94]))))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(i9+fy<<4)+uint32(_consts[95]))))
	if fz == 0 {
		goto c8
	}
	if K == 3 {
		goto k
	}
	fA = 4
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ar+3))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(ja)+uint32(_consts[94]))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+fz<<(uint(fA)%32))+uint32(_consts[95]))))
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
	Fn9747(m, 16950852, 16908640, 365, 16856196)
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
	jv = Fn9231(m, aZ, e, aY)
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
		s = y
		t = z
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
		s = y
		t = z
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
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(jH)+uint32(_consts[94]))))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(jI)+uint32(_consts[95]))))
	if fQ == 0 {
		goto di
	}
	if ad == 1 {
		goto l
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+uint32(_consts[94]))))
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(jK+fQ<<4)+uint32(_consts[95]))))
	if fR == 0 {
		goto dj
	}
	if ad == 2 {
		goto l
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+uint32(_consts[94]))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(jM+fR<<4)+uint32(_consts[95]))))
	if fS == 0 {
		goto dk
	}
	if ad == 3 {
		goto l
	}
	fT = 4
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(jN)+uint32(_consts[94]))))
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO+fS<<(uint(fT)%32))+uint32(_consts[95]))))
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
	Fn9747(m, 16950852, 16908640, 365, 16856196)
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
	dR = 18105676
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
		eC = y
		eD = z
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
		bj = y
		bk = z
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
		cD = y
		bp = z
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
	cL = y
	cM = z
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
	j8 = Fn9231(m, b9, e, ca)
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
		s = y
		t = z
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
	ke = Fn9230(m, cb, e, U)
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
		s = y
		t = z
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
		cL = y
		cM = z
		cN = S
		goto q
	}
	f4 = cc
	f5 = dT
	goto a5
dn:
	dU = 3
	f2 = 8
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(f2)%32)))+uint32(_consts[91]))))
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(V)>>(uint(dU)%32))&31|kj<<5)+uint32(_consts[92]))))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(V&7|kk<<(uint(dU)%32))+uint32(_consts[93]))))
	cc = base.B2i32(uint32(int32(uint32(f3&240)>>4)) <= uint32(dT)) & int32(uint32(f3&f2)>>(uint(dU)%32))
	goto do
a6:
	dV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dW = int32(*(*int8)(unsafe.Add(a, uint32(dV))))
	if 0 <= dW {
		goto dp
	}
dq:
	f6 = 18105676
dr:
	kn = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(c+61))))
	cf = base.B2i32(ko != 1)
	a1 = dV
	L = kn - dV
	cg = f6
	goto a7
dp:
	km = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+uint32(_consts[96]))))
	if int32(uint32(km&2)>>1)|base.B2i32(dW == 95) == 0 {
		f6 = 18105688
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
	ks = Fn9231(m, a2, a1, L)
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
		s = y
		t = z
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
		s = y
		t = z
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
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+uint32(_consts[94]))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+uint32(_consts[95]))))
	if ga == 0 {
		goto dz
	}
	if L == 1 {
		goto m
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(at+1))))
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG)+uint32(_consts[94]))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(kH+ga<<4)+uint32(_consts[95]))))
	if gb == 0 {
		goto dA
	}
	if L == 2 {
		goto m
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(at+2))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(kI)+uint32(_consts[94]))))
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(kJ+gb<<4)+uint32(_consts[95]))))
	if gc == 0 {
		goto dB
	}
	if L == 3 {
		goto m
	}
	gd = 4
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(at+3))))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(kK)+uint32(_consts[94]))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(kL+gc<<(uint(gd)%32))+uint32(_consts[95]))))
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
	Fn9747(m, 16950852, 16908640, 365, 16856196)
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
		ee = y
		ef = z
		goto bC
	}
	aI = c + 12
	a5 = c + 61
	a6 = c + 40
	goto bm
bo:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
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
	k4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a9 = k4
	goto br
bs:
	m.StepsLeft = b - 1
	k6 = Fn9231(m, a9, ae, a7)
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
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(li)+uint32(_consts[94]))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(lj)+uint32(_consts[95]))))
	if gy == 0 {
		goto dL
	}
	if af == 1 {
		goto n
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(lk)+uint32(_consts[94]))))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(ll+gy<<4)+uint32(_consts[95]))))
	if gz == 0 {
		goto dM
	}
	if af == 2 {
		goto n
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm)+uint32(_consts[94]))))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(ln+gz<<4)+uint32(_consts[95]))))
	if gA == 0 {
		goto dN
	}
	if af == 3 {
		goto n
	}
	gB = 4
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(lo)+uint32(_consts[94]))))
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(lp+gA<<(uint(gB)%32))+uint32(_consts[95]))))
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
	Fn9747(m, 16950852, 16908640, 365, 16856196)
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
	Fn9543(m, c, d, bd, aG)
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
	lL = Fn9564(m, c, aK, I, cq)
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
	cr = 16830553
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
	me = Fn9541(m, au, eg, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mf = Fn9541(m, au, eh, 0)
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
	Fn9225(m, cw, cu, aL, cv, 253, ai)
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
	Fn9542(m, eo, aL, ep, en, cs)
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
	Fn9543(m, c, d, I, 18105676)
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
	mK = Fn9231(m, br, aM, O)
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
		s = cD
		t = bp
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
		s = cD
		t = bp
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
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(mW)+uint32(_consts[94]))))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(mX)+uint32(_consts[95]))))
	if g8 == 0 {
		goto eg
	}
	if O == 1 {
		goto o
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(av+1))))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY)+uint32(_consts[94]))))
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(mZ+g8<<4)+uint32(_consts[95]))))
	if g9 == 0 {
		goto eh
	}
	if O == 2 {
		goto o
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(av+2))))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(m0)+uint32(_consts[94]))))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(m1+g9<<4)+uint32(_consts[95]))))
	if ha == 0 {
		goto ei
	}
	if O == 3 {
		goto o
	}
	hb = 4
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(av+3))))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(m2)+uint32(_consts[94]))))
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(m3+ha<<(uint(hb)%32))+uint32(_consts[95]))))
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
	Fn9747(m, 16950852, 16908640, 365, 16856196)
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
		fL = cL
		z = cM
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
	Fn9543(m, c, d, cS, 18105676)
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
func Fn9820(m *base.Module, l0 int32, l1 int32, l2 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, eO, eP, eQ, eR, eS, g, eT, eU, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, b, h, cK, n, a3, an, ao, cL, o, p, e3, e4, e5, e6, e7 int32
	var e8, e9, r, fa, fb, cM, a4, ap, fc, cN, cO, bV, bW, fd, cP, fe int32
	var aC, a5, ff, cQ, fg, fh, cR, fi, fj, cS, cT, W, fk, fl, a6, cU int32
	var fm, bX, a7, fn, cV, cW, fo, bY, a8, a9, fp, fq, cX, fr, bZ, fs int32
	var cY, cZ, c0, ft, c1, ae, b0, k, fu, c2, ba, D, fv, fw, c3, fx int32
	var aD, bb, fy, c4, fz, fA, fB, fC, c5, c6, bc, fD, aq, fE, c7, fF int32
	var bd, aE, fG, c8, fH, fI, fJ, fK, c9, da, be, fL, b1, db, fM, dc int32
	var fN, fO, fP, bf, bg, fQ, aF, aG, bh, fR, bi, dd, fS, fT, fU, fV int32
	var fW, ar, as, b2, aH, fX, fY, de, bj, b3, fZ, df, dg, bk, bl, dh int32
	var f0, di, f1, aI, bm, f2, dj, f3, f4, f5, f6, dk, b4, b5, f7, bn int32
	var b6, dl, dm, dn, do, b7, dp, f8, dq, dr, aJ, aK, f9, ga, ds, dt int32
	var du, b8, gb, dv, gc, bo, aL, gd, dw, ge, gf, gg, gh, dx, dy, at int32
	var gi, b9, dz, ca, dA, dB, dC, cb, gj, cc, cd, ce, cf, cg, ch, gk int32
	var d, X, bp, aM, af, e, gl, ci, gm, bq, dD, cj, dE, gn, dF, dG int32
	var dH, T, dI, br, bs, dJ, ck, gp, dK, gq, aN, bt, gr, dL, gs, gt int32
	var gu, gv, dM, dN, au, gw, bu, dO, cl, cm, dP, dQ, bv, bw, ag, ac int32
	var gx, dR, dS, dT, cn, bx, gy, dU, gz, aO, by, gA, dV, gB, gC, gD int32
	var gE, dW, dX, av, gF, bz, dY, co, cp, gG, dZ, d0, d1, d2, ah, ai int32
	var gH, d3, d4, bA, bB, d5, gI, d6, gJ, aP, bC, gK, d7, gL, gM, gN int32
	var gO, d8, d9, aQ, gP, cq, cr, cs, bD, ct, aj, gQ, cu, ea, aR, gR int32
	var gS, eb, gT, aS, bE, gU, ec, gV, gW, gX, gY, ed, ee, aT, gZ, aU int32
	var g0, ef, eg, eh, f, q, s, t, u, i, v, w, g1, ei, g2, ej int32
	var ek, cv, g3, el, g4, aV, em, g5, g6, g7, g8, g9, en, cw, ha, eo int32
	var hb, hc, ep, eq, aW, hd, he, hf, E, F, G, H, I, J, K, L int32
	var N, hg, hh, hi, hj, hk, hl, j, hm, hn, ho int32
	var bF, hp, hq, hr, hs, ht, U, O, x, y, z, bG, hu, er, hv, bH int64
	var es, bI, et, eu, cx, aX, aY, bJ, ak, bK, cy, bL, cz, cA, cB, cC int64
	var cD, cE, cF, cG, aw, V, Y, Z, aZ, cH, bM, ev, ax, al, bN, ew int64
	var am, a0, cI, cJ, bO, bP, bQ, ex, ey, aa, a1, ez, eA, bR, bS, a2 int64
	var ay, az, eB, aA, eC, eD, bT, eE, eF, eG, eH, eI, bU, eJ, eK, l int64
	var A, B, C, eL, aB, hw, eM, eN, ad, P, Q, R, S int64
	ab = 0
	bF = 0
	eO = m.G1
	if eO == 2 {
		goto m
	}
	b = l0
	h = l1
	U = l2
	cK = ab
	n = 1
	a3 = ab
	an = ab
	ao = ab
	cL = ab
	o = ab
	p = ab
	O = bF
	x = bF
	y = bF
	z = bF
n:
	e3 = m.G1
	if e3 == 2 {
		goto o
	}
	r = ab
p:
	fa = m.G1
	if fa == 0 {
		goto q
	}
	a4 = cK
	ap = cL
r:
	fc = m.G1
	if fc == 0 {
		goto s
	}
	cO = a4
t:
	bV = cO
	bW = a3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fd = m.G1
	if fd == 0 {
		goto u
	}
	aC = bV
	a5 = bW
v:
	ff = m.G1
	if ff|a5 == 0 {
		goto w
	}
	fh = m.G1
	cR = 0
	if base.B2i32(fh == cR)|base.B2i32(r == cR) != 0 {
		goto x
	}
	cS = aC
y:
	cT = a5
	W = cS
z:
	fk = m.G1
	if fk == 0 {
		goto A
	}
	cU = cT
B:
	fm = m.G1
	if fm == 0 {
		goto C
	}
	bY = W
	a8 = cU
	a9 = ao
D:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
	bZ = bY
F:
	fs = m.G1
	if fs == 0 {
		ae = bZ
		b0 = a8
		k = a9
		goto g
	}
	cY = bZ
	cZ = a8
	c0 = a9
G:
	ft = m.G1
	if ft != 0 {
		goto H
	}
	c1 = 0
I:
	ae = cY
	b0 = cZ
	k = c1
g:
	fu = m.G1
	if fu == 0 {
		goto J
	}
	ba = b0
	D = an
K:
	fv = m.G1
	if fv == 0 {
		goto L
	}
	aD = ae
	bb = ba
M:
	fy = m.G1
	if fy|bb == 0 {
		goto N
	}
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(r == 2) != 0 {
		goto O
	}
	c5 = aD
P:
	c6 = bb
	bc = c5
Q:
	fD = m.G1
	if fD != 0 {
		goto R
	}
	aq = base.B2i32(bc&-33 != 88)
S:
	fE = m.G1
	if fE == 0 {
		goto T
	}
	bd = h
	aE = bc
U:
	fG = m.G1
	if fG|bd == 0 {
		goto V
	}
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(r == 3) != 0 {
		goto W
	}
	c9 = aE
X:
	da = bd
	be = c9
Y:
	fL = m.G1
	if fL == 0 {
		goto Z
	}
	bf = da
	bg = be
aa:
	fQ = m.G1
	if fQ == 0 {
		goto ab
	}
	aF = bf
	aG = bg
	bh = aq
h:
	fR = m.G1
	if fR == 0 {
		goto ac
	}
	ar = aF
	as = aG
	b2 = n
	aH = bh
i:
	fX = m.G1
	if fX == 0 {
		goto ad
	}
	bj = ar
	b3 = b2
	bH = O
ae:
	fZ = m.G1
	if fZ == 0 {
		goto af
	}
	df = as
ag:
	dg = bj
	bk = df
	bl = b3
	dh = aH
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f0 = m.G1
	if f0 == 0 {
		goto ai
	}
	aI = dg
	bm = dh
aj:
	f2 = m.G1
	if f2|bm == 0 {
		goto ak
	}
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(r == 4) != 0 {
		goto al
	}
	dk = aI
am:
	b4 = bm
	b5 = dk
an:
	f7 = m.G1
	if f7 == 0 {
		goto ao
	}
	do = b5
	b7 = bk
	dp = bl
ap:
	f8 = m.G1
	if f8 != 0 {
		goto aq
	}
	es = base.I64_extend_i32_u(b7)
ar:
	dq = do
	dr = b7
	aJ = dp
	aK = b4
	bI = es
as:
	f9 = m.G1
	if f9 == 0 {
		goto at
	}
	ds = dq
	et = x
	eu = y
au:
	dt = ds
	du = dr
	b8 = aJ
	cx = bI
	aX = et
	aY = eu
	bJ = z
av:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gb = m.G1
	if gb == 0 {
		goto aw
	}
	bo = dt
	aL = du
ax:
	gd = m.G1
	if gd|bo == 0 {
		goto ay
	}
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(r == 5) != 0 {
		goto az
	}
	dx = aL
aA:
	dy = bo
	at = dx
aB:
	gi = m.G1
	if gi == 0 {
		goto aC
	}
	dC = dy
	cb = b8
	cz = cx
	cA = aX
	cB = aY
	cC = bJ
aD:
	gj = m.G1
	if gj == 0 {
		goto aE
	}
	cc = dC
	cd = at
	ce = cb
	cf = aK
	cg = D
	ch = k
	cD = cz
	cE = cA
	cF = cB
	cG = cC
j:
	gk = m.G1
	if gk == 0 {
		goto aF
	}
	d = cc
	X = cd
	bp = ce
	aM = cf
	af = cg
	e = ch
	aw = cD
	V = cE
	Y = cF
	Z = cG
d:
	gl = m.G1
	if gl != 0 {
		goto aG
	}
	ci = base.B2i32((d-1)&d == 0)
aH:
	gm = m.G1
	if gm == 0 {
		goto aI
	}
	dF = X
	dG = ci
	dH = aM
	T = o
aJ:
	dI = dF
	br = dG
	bs = dH
	dJ = af
	ck = p
aK:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gp = m.G1
	if gp == 0 {
		goto aL
	}
	aN = dI
	bt = dJ
aM:
	gr = m.G1
	if gr|bt == 0 {
		goto aN
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(r == 6) != 0 {
		goto aO
	}
	dM = aN
aP:
	dN = bt
	au = dM
aQ:
	gw = m.G1
	if gw == 0 {
		goto aR
	}
	bv = br
	bw = bs
	ag = dN
	ac = ck
aS:
	gx = m.G1
	if gx == 0 {
		goto aT
	}
	dS = bw
	ev = aw
	ax = Y
	al = Z
aU:
	dT = au
	cn = bv
	bx = dS
	bN = ev
	ew = V
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gy = m.G1
	if gy == 0 {
		goto aW
	}
	aO = dT
	by = cn
	am = ew
aX:
	gA = m.G1
	if gA|by == 0 {
		goto aY
	}
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(r == 7) != 0 {
		goto aZ
	}
	dW = aO
a0:
	dX = by
	av = dW
a1:
	gF = m.G1
	if gF == 0 {
		goto a2
	}
	co = dX
	cp = bx
	cI = bN
a3:
	gG = m.G1
	if gG == 0 {
		f = d
		q = av
		s = co
		t = cp
		u = ag
		i = e
		v = T
		w = ac
		l = cI
		A = am
		B = ax
		C = al
		goto a
	}
	dZ = av
	d0 = co
	d1 = cp
	d2 = ag
	ah = T
	ai = ac
	cJ = cI
	bO = am
	bP = ax
	bQ = al
a4:
	gH = m.G1
	if gH != 0 {
		goto a5
	}
	d3 = 0
a6:
	d4 = dZ
	bA = d3
	bB = d1
	d5 = d2
a7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gI = m.G1
	if gI == 0 {
		goto a8
	}
	aP = d4
	bC = d5
a9:
	gK = m.G1
	if gK|bC == 0 {
		goto ba
	}
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(r == 8) != 0 {
		goto bb
	}
	d8 = aP
bc:
	d9 = bC
	aQ = d8
bd:
	gP = m.G1
	if gP == 0 {
		goto be
	}
	bD = bA
	ct = bB
	aj = d9
bf:
	gQ = m.G1
	if gQ == 0 {
		goto bg
	}
	ey = cJ
	aa = bO
bh:
	cu = aQ
	ea = bD
	aR = ct
	a1 = ey
	ez = bP
	eA = bQ
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gR = m.G1
	if gR == 0 {
		goto bj
	}
	aS = cu
	bE = ea
	a2 = ez
	ay = eA
bk:
	gU = m.G1
	if gU|bE == 0 {
		goto bl
	}
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(r == 9) != 0 {
		goto bm
	}
	ed = aS
bn:
	ee = bE
	aT = ed
bo:
	gZ = m.G1
	if gZ == 0 {
		goto bp
	}
	eg = ee
	eh = aR
	eJ = a1
	eK = a2
bq:
	f = d
	q = aT
	s = eg
	t = eh
	u = aj
	i = e
	v = ah
	w = ai
	l = eJ
	A = aa
	B = eK
	C = ay
a:
	g1 = m.G1
	if g1 == 0 {
		goto br
	}
	ej = s
bs:
	ek = q
	cv = ej
bt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g3 = m.G1
	if g3 != 0 {
		goto bu
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aV = el
	em = base.B2i32(el == g4)
bv:
	g5 = m.G1
	if em|g5 == 0 {
		goto bw
	}
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(r == 10) != 0 {
		goto bx
	}
	en = aV
by:
	cw = en
bz:
	ha = m.G1
	if ha == 0 {
		goto bA
	}
bB:
	hc = m.G1
	if hc == 0 {
		goto bC
	}
	eq = i
	eL = l
bD:
	aW = eq
	aB = eL
e:
	hd = m.G1
	if hd == 0 {
		goto bE
	}
	eN = U
bF:
	ad = eN
c:
	hf = m.G1
	if hf == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 80
	eS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hp = *(*int64)(unsafe.Add(a, uint32(g)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	hq = *(*int64)(unsafe.Add(a, uint32(g)+28))
	eX = *(*int32)(unsafe.Add(a, uint32(g)+36))
	hr = *(*int64)(unsafe.Add(a, uint32(g)+40))
	hs = *(*int64)(unsafe.Add(a, uint32(g)+48))
	eY = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ht = *(*int64)(unsafe.Add(a, uint32(g)+60))
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+68))
	e0 = *(*int32)(unsafe.Add(a, uint32(g)+72))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)+76))
	e2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = eT
	h = e2
	U = hp
	cK = eV
	n = eU
	a3 = eW
	an = eX
	ao = eY
	cL = eZ
	o = e0
	p = e1
	O = hq
	x = hr
	y = hs
	z = ht
	goto n
b:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = N
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = I
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(j)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+76)) = L
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 80
	m.StepsLeft = c
	return 0
o:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	r = e9
	goto p
q:
	fb = m.G0
	cM = fb - 16
	m.G0 = cM
	a4 = base.B2i32(36 < uint32(h))
	ap = cM
	goto r
s:
	if a4 != 0 {
		cc = h
		cd = a4
		ce = n
		cf = a3
		cg = an
		ch = ao
		cD = O
		cE = x
		cF = y
		cG = z
		goto j
	}
	cN = base.B2i32(h == 1)
	if h == 1 {
		cc = h
		cd = cN
		ce = n
		cf = a3
		cg = an
		ch = ao
		cD = O
		cE = x
		cF = y
		cG = z
		goto j
	}
	cO = cN
	goto t
u:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aC = cP
	a5 = base.B2i32(cP == fe)
	goto v
w:
	cQ = aC + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cQ
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cT = cQ
	W = fg
	goto z
x:
	m.StepsLeft = c - 1
	fi = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		E = h
		F = aC
		G = n
		H = a5
		I = an
		J = ao
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = 0
		goto b
	}
	cS = fi
	goto y
A:
	fl = base.B2i32(uint32(W-9) < 5)
	if uint32(W-9) < 5 {
		bV = W
		bW = fl
		goto f
	}
	a6 = W - 32
	switch a6 {
	case 0:
		bV = W
		bW = a6
		goto f
	default:
		cY = W
		cZ = a6
		c0 = ao
		goto G
	case 11, 13:
	}
	cU = a6
	goto B
C:
	if W == 45 {
		goto bH
	}
	bX = 0
bI:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cV = base.B2i32(a7 == fn)
	if cV == 0 {
		goto bJ
	}
	bY = a7
	a8 = cV
	a9 = bX
	goto D
bH:
	bX = -1
	goto bI
bJ:
	cW = a7 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cW
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	ae = fo
	b0 = cW
	k = bX
	goto g
E:
	m.StepsLeft = c - 1
	fq = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	cX = 1
	fr = m.G1
	if fr == cX {
		E = h
		F = bY
		G = n
		H = a8
		I = an
		J = a9
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = cX
		goto b
	}
	bZ = fq
	goto F
H:
	c1 = c0
	goto I
J:
	c2 = base.B2i32(h != 16)
	ba = c2 & base.B2i32(h != 0)
	D = c2
	goto K
L:
	if ba != 0 {
		aF = h
		aG = ae
		bh = ba
		goto h
	}
	fw = base.B2i32(ae != 48)
	if ae != 48 {
		aF = h
		aG = ae
		bh = fw
		goto h
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aD = c3
	bb = base.B2i32(c3 == fx)
	goto M
N:
	c4 = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c4
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	c6 = c4
	bc = fz
	goto Q
O:
	m.StepsLeft = c - 1
	fB = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		E = h
		F = aD
		G = n
		H = bb
		I = D
		J = k
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = 2
		goto b
	}
	c5 = fB
	goto P
R:
	aq = c6
	goto S
T:
	if aq != 0 {
		bf = h
		bg = bc
		goto aa
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bd = base.B2i32(c7 == fF)
	aE = c7
	goto U
V:
	c8 = aE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c8
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	da = c8
	be = fH
	goto Y
W:
	m.StepsLeft = c - 1
	fJ = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		E = bd
		F = aE
		G = n
		H = aq
		I = D
		J = k
		K = o
		L = p
		P = O
		Q = x
		R = y
		S = z
		N = 3
		goto b
	}
	c9 = fJ
	goto X
Z:
	b1 = 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(be)+uint32(_consts[97]))))
	fM = base.B2i32(uint32(db) < uint32(b1))
	if uint32(db) < uint32(b1) {
		d = b1
		X = be
		bp = n
		aM = fM
		af = D
		e = k
		aw = O
		V = x
		Y = y
		Z = z
		goto d
	}
	bG = 0
	hu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if bG <= hu {
		goto bK
	}
	if n != 0 {
		ad = bG
		goto c
	}
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	fN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(fN - fO)
	fP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fP
	ad = bG
	goto c
bK:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc - 1
	if n == 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dc - 2
	ad = bG
	goto c
ab:
	if bf != 0 {
		ar = bf
		as = bg
		b2 = n
		aH = aq
		goto i
	}
	d = 8
	X = bg
	bp = n
	aM = aq
	af = D
	e = k
	aw = O
	V = x
	Y = y
	Z = z
	goto d
ac:
	if aF != 0 {
		goto bM
	}
	bi = 10
bN:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+uint32(_consts[97]))))
	fS = base.B2i32(uint32(dd) < uint32(bi))
	if uint32(dd) < uint32(bi) {
		ar = bi
		as = aG
		b2 = fS
		aH = bh
		goto i
	}
	er = 0
	hv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if er <= hv {
		goto bO
	}
bP:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	fU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_extend_i32_s(fU - fV)
	fW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fW
	*(*int32)(unsafe.Add(a, _consts[27])) = 28
	ad = er
	goto c
bM:
	bi = aF
	goto bN
bO:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT - 1
	goto bP
ad:
	fY = base.B2i32(ar != 10)
	if ar != 10 {
		d = ar
		X = as
		bp = fY
		aM = aH
		af = D
		e = k
		aw = O
		V = x
		Y = y
		Z = z
		goto d
	}
	de = as - 48
	bj = base.B2i32(9 < uint32(de))
	b3 = de
	bH = 0
	goto ae
af:
	if bj != 0 {
		dq = bj
		dr = as
		aJ = b3
		aK = aH
		bI = bH
		goto as
	}
	df = 0
	goto ag
ai:
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = di
	bm = base.B2i32(di == f1)
	goto aj
ak:
	dj = aI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	b4 = dj
	b5 = f3
	goto an
al:
	m.StepsLeft = c - 1
	f5 = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		E = aI
		F = bk
		G = bl
		H = bm
		I = D
		J = k
		K = o
		L = p
		P = bH
		Q = x
		R = y
		S = z
		N = 4
		goto b
	}
	dk = f5
	goto am
ao:
	bn = bk*10 + bl
	b6 = b5 - 48
	dl = base.B2i32(9 < uint32(b6))
	if dl == 0 {
		goto bQ
	}
	dn = dl
bR:
	do = dn
	b7 = bn
	dp = b6
	goto ap
bQ:
	dm = base.B2i32(uint32(bn) < 429496729)
	if uint32(bn) < 429496729 {
		dg = dm
		bk = bn
		bl = b6
		dh = b4
		goto ah
	}
	dn = dm
	goto bR
aq:
	es = bH
	goto ar
at:
	ga = base.B2i32(9 < uint32(aJ))
	if 9 < uint32(aJ) {
		aW = k
		aB = bI
		goto e
	}
	ds = ga
	et = bI * 10
	eu = base.I64_extend_i32_u(aJ)
	goto au
aw:
	dv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bo = base.B2i32(dv == gc)
	aL = dv
	goto ax
ay:
	dw = aL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dw
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	dy = dw
	at = ge
	goto aB
az:
	m.StepsLeft = c - 1
	gg = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		E = bo
		F = aL
		G = b8
		H = aK
		I = D
		J = k
		K = o
		L = p
		P = cx
		Q = aX
		R = aY
		S = bJ
		N = 5
		goto b
	}
	dx = gg
	goto aA
aC:
	ak = aX + aY
	b9 = at - 48
	dz = base.B2i32(9 < uint32(b9))
	if dz == 0 {
		goto bS
	}
	dA = dz
bT:
	if 9 < uint32(b9) {
		aW = k
		aB = ak
		goto e
	}
	f = 10
	q = at
	s = dA
	t = aK
	u = D
	i = k
	v = o
	w = p
	l = ak
	A = aX
	B = aY
	C = bJ
	goto a
bU:
	bK = ak * 10
	cy = base.I64_extend_i32_u(b9)
	bL = cy ^ -1
	dB = base.B2i32(uint64(bK) <= uint64(bL))
	if uint64(bK) <= uint64(bL) {
		dt = dB
		du = at
		b8 = ca
		cx = ak
		aX = bK
		aY = cy
		bJ = bL
		goto av
	}
	dC = dB
	cb = ca
	cz = ak
	cA = bK
	cB = cy
	cC = bL
	goto aD
bS:
	ca = base.B2i32(uint64(ak) < 1844674407370955162)
	if uint64(ak) < 1844674407370955162 {
		goto bU
	}
	dA = ca
	goto bT
aE:
	f = 10
	q = at
	s = cb
	t = aK
	u = D
	i = k
	v = o
	w = p
	l = cz
	A = cA
	B = cB
	C = cC
	goto a
aF:
	*(*int32)(unsafe.Add(a, _consts[27])) = 28
	ad = 0
	goto c
aG:
	ci = bp
	goto aH
aI:
	if ci == 0 {
		goto bV
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[97]))))
	if uint32(d) <= uint32(cj) {
		goto bW
	}
	dE = int32(uint32(d*23)>>5) & 7
	gn = int32(*(*int8)(unsafe.Add(a, uint32(dE)+uint32(_consts[98]))))
	dF = dE
	dG = cj
	dH = 0
	T = gn
	goto aJ
bV:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[97]))))
	dD = base.B2i32(uint32(bq) < uint32(d))
	if uint32(bq) < uint32(d) {
		dZ = X
		d0 = dD
		d1 = bq
		d2 = af
		ah = o
		ai = p
		cJ = aw
		bO = V
		bP = Y
		bQ = Z
		goto a4
	}
	f = d
	q = X
	s = dD
	t = bq
	u = af
	i = e
	v = o
	w = p
	l = 0
	A = V
	B = Y
	C = Z
	goto a
bW:
	f = d
	q = X
	s = cj
	t = aM
	u = af
	i = e
	v = o
	w = p
	l = 0
	A = V
	B = Y
	C = Z
	goto a
aL:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aN = dK
	bt = base.B2i32(dK == gq)
	goto aM
aN:
	dL = aN + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dL
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	dN = dL
	au = gs
	goto aQ
aO:
	m.StepsLeft = c - 1
	gu = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		E = d
		F = aN
		G = br
		H = bs
		I = bt
		J = e
		K = T
		L = ck
		P = aw
		Q = V
		R = Y
		S = Z
		N = 6
		goto b
	}
	dM = gu
	goto aP
aR:
	bu = bs << (uint(T) % 32)
	dO = int32(int64(bu) | int64(br))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(au)+uint32(_consts[97]))))
	cm = base.B2i32(uint32(d) <= uint32(cl))
	if cm == 0 {
		goto bX
	}
	dQ = bu
bY:
	bv = cl
	bw = dO
	ag = dQ
	ac = cm
	goto aS
bX:
	dP = base.B2i32(uint32(bu) < 134217728)
	if uint32(bu) < 134217728 {
		dI = au
		br = cl
		bs = dO
		dJ = dP
		ck = cm
		goto aK
	}
	dQ = dP
	goto bY
aT:
	aZ = base.I64_extend_i32_u(bw)
	if ac != 0 {
		f = d
		q = au
		s = bv
		t = bw
		u = ag
		i = e
		v = T
		w = ac
		l = aZ
		A = V
		B = Y
		C = Z
		goto a
	}
	cH = base.I64_extend_i32_u(T)
	bM = int64(base.Ui64(int64(-1)) >> (uint(cH) % 64))
	dR = base.B2i32(uint64(bM) < uint64(aZ))
	if uint64(bM) < uint64(aZ) {
		f = d
		q = au
		s = bv
		t = dR
		u = ag
		i = e
		v = T
		w = ac
		l = aZ
		A = V
		B = cH
		C = bM
		goto a
	}
	dS = dR
	ev = aZ
	ax = cH
	al = bM
	goto aU
aW:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aO = dU
	by = base.B2i32(dU == gz)
	am = base.I64_extend_i32_u(cn) & 255
	goto aX
aY:
	dV = aO + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dV
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	dX = dV
	av = gB
	goto a1
aZ:
	m.StepsLeft = c - 1
	gD = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		E = d
		F = aO
		G = by
		H = bx
		I = ag
		J = e
		K = T
		L = ac
		P = bN
		Q = am
		R = ax
		S = al
		N = 7
		goto b
	}
	dW = gD
	goto a0
a2:
	a0 = am | bN<<(uint(ax)%64)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[97]))))
	if uint32(d) <= uint32(bz) {
		f = d
		q = av
		s = bz
		t = bx
		u = ag
		i = e
		v = T
		w = ac
		l = a0
		A = am
		B = ax
		C = al
		goto a
	}
	dY = base.B2i32(uint64(a0) <= uint64(al))
	if uint64(a0) <= uint64(al) {
		dT = av
		cn = bz
		bx = dY
		bN = a0
		ew = am
		goto aV
	}
	co = bz
	cp = dY
	cI = a0
	goto a3
a5:
	d3 = d0
	goto a6
a8:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aP = d6
	bC = base.B2i32(d6 == gJ)
	goto a9
ba:
	d7 = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d7
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	d9 = d7
	aQ = gL
	goto bd
bb:
	m.StepsLeft = c - 1
	gN = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		E = d
		F = aP
		G = bA
		H = bB
		I = bC
		J = e
		K = ah
		L = ai
		P = cJ
		Q = bO
		R = bP
		S = bQ
		N = 8
		goto b
	}
	d8 = gN
	goto bc
be:
	cq = bB + d*bA
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[97]))))
	cs = base.B2i32(uint32(d) <= uint32(cr))
	if base.B2i32(cs == 0)&base.B2i32(uint32(cq) < 119304647) != 0 {
		d4 = aQ
		bA = cq
		bB = cr
		d5 = cs
		goto a7
	}
	bD = cq
	ct = cr
	aj = cs
	goto bf
bg:
	ex = base.I64_extend_i32_u(bD)
	if aj != 0 {
		f = d
		q = aQ
		s = bD
		t = ct
		u = aj
		i = e
		v = ah
		w = ai
		l = ex
		A = bO
		B = bP
		C = bQ
		goto a
	}
	ey = ex
	aa = base.I64_extend_i32_u(d)
	goto bh
bj:
	bR = a1 * aa
	bS = base.I64_extend_i32_u(aR) & 255
	gS = base.B2i32(uint64(bS^-1) < uint64(bR))
	if uint64(bS^-1) < uint64(bR) {
		f = d
		q = cu
		s = gS
		t = aR
		u = aj
		i = e
		v = ah
		w = ai
		l = a1
		A = aa
		B = bR
		C = bS
		goto a
	}
	eb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aS = eb
	bE = base.B2i32(eb == gT)
	a2 = bR
	ay = bS
	goto bk
bl:
	ec = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ee = ec
	aT = gV
	goto bo
bm:
	m.StepsLeft = c - 1
	gX = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		E = d
		F = aS
		G = bE
		H = aR
		I = aj
		J = e
		K = ah
		L = ai
		P = a1
		Q = aa
		R = a2
		S = ay
		N = 9
		goto b
	}
	ed = gX
	goto bn
bp:
	az = a2 + ay
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[97]))))
	g0 = base.B2i32(uint32(d) <= uint32(aU))
	if uint32(d) <= uint32(aU) {
		f = d
		q = aT
		s = g0
		t = aU
		u = aj
		i = e
		v = ah
		w = ai
		l = az
		A = aa
		B = a2
		C = ay
		goto a
	}
	eB = 0
	aA = 32
	eC = int64(uint64(az) >> (uint(aA) % 64))
	eD = int64(uint64(aa) >> (uint(aA) % 64))
	bT = 4294967295
	eE = az & bT
	eF = aa & bT
	eG = eE * eF
	eH = int64(uint64(eG)>>(uint(aA)%64)) + eE*eD
	eI = eF*eC + eH&bT
	*(*int64)(unsafe.Add(a, uint32(ap)+8)) = aa*eB + eB*az + eC*eD + int64(uint64(eH)>>(uint(aA)%64)) + int64(uint64(eI)>>(uint(aA)%64))
	*(*int64)(unsafe.Add(a, uint32(ap))) = eG&bT | eI<<(uint(aA)%64)
	bU = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	ef = base.B2i32(bU == 0)
	if bU == 0 {
		cu = aT
		ea = ef
		aR = aU
		a1 = az
		ez = bU
		eA = ay
		goto bi
	}
	eg = ef
	eh = aU
	eJ = az
	eK = bU
	goto bq
br:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[97]))))
	g2 = base.B2i32(uint32(f) <= uint32(ei))
	if uint32(f) <= uint32(ei) {
		aW = i
		aB = l
		goto e
	}
	ej = g2
	goto bs
bu:
	aV = ek
	em = cv
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 1
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cw = g6
	goto bz
bx:
	m.StepsLeft = c - 1
	g8 = Fn9750(m, b)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		E = f
		F = aV
		G = cv
		H = t
		I = u
		J = i
		K = v
		L = w
		P = l
		Q = A
		R = B
		S = C
		N = 10
		goto b
	}
	en = g8
	goto by
bA:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+uint32(_consts[97]))))
	hb = base.B2i32(uint32(eo) < uint32(f))
	if uint32(eo) < uint32(f) {
		ek = cw
		cv = hb
		goto bt
	}
	goto bB
bC:
	*(*int32)(unsafe.Add(a, _consts[27])) = 68
	if U&1 == 0 {
		goto bZ
	}
	ep = 0
b0:
	eq = ep
	eL = U
	goto bD
bZ:
	ep = i
	goto b0
bE:
	hw = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 0 <= hw {
		goto b1
	}
b2:
	if uint64(aB) < uint64(U) {
		goto k
	}
	if base.I32_wrap_i64(U)&1 != 0 {
		goto l
	}
	if aW != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 68
	ad = U - 1
	goto c
b1:
	he = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = he - 1
	goto b2
k:
	eM = base.I64_extend_i32_s(aW)
	eN = aB ^ eM - eM
	goto bF
l:
	if uint64(aB) <= uint64(U) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 68
	ad = U
	goto c
bG:
	m.G0 = ap + 16
	m.StepsLeft = c
	return ad
}
