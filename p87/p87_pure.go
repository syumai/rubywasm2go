package p87

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p77"
	"unsafe"
)

func Fn599(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, cJ, cK, cL, cM, cN, A, cO, cP, cQ, cR, cS, cT, ah, t, q int32
	var bM, bN, n, cU, cV, cW, cX, cY, cZ, c0, c, c1, bO, bP, a7, o int32
	var c2, bQ, a8, c3, c4, c5, c6, c7, ai, c8, c9, da, db, s, j, bR int32
	var bS, dc, dd, de, df, dg, dh, di, a9, dj, bT, B, u, dk, dl, ba int32
	var bb, C, dm, bU, bV, bc, bW, dn, bd, do, be, bf, dp, dq, aj, ak int32
	var bg, al, dr, bX, ds, dt, bY, D, E, v, F, du, bZ, b0, b1, b2 int32
	var dv, dw, bh, dx, b3, dy, dz, b4, b5, b6, b7, b8, dA, dB, dC, dD int32
	var dE, dF, am, dG, dH, dI, b9, dJ, i, dK, dL, Q, dM, ca, dN, dO int32
	var cb, dP, bi, dQ, bj, dR, dS, an, dT, dU, dV, bk, dW, ao, dX, dY int32
	var R, dZ, cc, d0, d1, d2, bl, d3, bm, d4, d5, ap, d6, d7, d8, aq int32
	var d9, cd, bn, ea, S, eb, ec, ed, ee, ef, G, eg, eh, ei, ej, ek int32
	var el, bo, H, ar, ce, as, at, em, en, eo, ep, eq, er, es, T, et int32
	var eu, au, av, w, ev, cf, ew, ex, cg, ey, ez, aw, eA, ch, eB, eC int32
	var bp, ci, eD, eE, cj, ck, eF, ax, ay, az, eG, eH, eI, U, eJ, bq int32
	var eK, eL, aA, eM, eN, eO, aB, eP, cl, aC, aD, aE, aF, aG, eQ, eR int32
	var eS, eT, eU, eV, I, eW, eX, eY, cm, eZ, l, e0, e1, V, e2, cn int32
	var e3, e4, e5, br, e6, aH, e7, J, e8, co, e9, fa, aI, fb, fc, fd int32
	var W, fe, cp, ff, fg, fh, bs, fi, aJ, fj, x, fk, cq, fl, fm, aK int32
	var fn, fo, fp, X, fq, cr, fr, fs, ft, bt, fu, bu, fv, fw, aL, fx int32
	var fy, fz, cs, Y, p, k, fA, fB, Z, fC, ct, fD, fE, fF, bv, fG int32
	var bw, fH, fI, aM, fJ, fK, fL, bx, fM, by, fN, fO, aa, fP, cu, fQ int32
	var fR, fS, bz, fT, bA, fU, fV, aN, fW, fX, fY, aO, fZ, f0, bB, f1 int32
	var ab, f2, f3, f4, f5, f6, K, f7, f8, f9, ga, gb, gc, bC, L, aP int32
	var cv, aQ, aR, gd, ge, gf, gg, gh, gi, gj, ac, gk, gl, aS, aT, y int32
	var gm, cw, gn, gp, cx, gq, gr, aU, gs, cy, gt, gu, bD, cz, gv, gw int32
	var cA, cB, gx, aV, aW, aX, gy, gz, gA, ad, gB, bE, gC, gD, aY, gE int32
	var gF, gG, aZ, gH, cC, a0, a1, a2, a3, a4, gI, gJ, gK, gL, gM, gN int32
	var N, gO, gP, gQ, cD, gR, r, gS, gT, ae, gU, cE, gV, gW, gX, bF int32
	var gY, a5, gZ, z, g0, cF, g1, g2, bG, g3, g4, af, g5, cG, g6, g7 int32
	var g8, bH, g9, a6, ha, hb, cH, hc, hd, bI, he, hf, ag, hg, cI, hh int32
	var hi, hj, bJ, hk, bK, hl, hm, bL, hn, ho, hp, hq, d, e, f, g int32
	var h, hr, hs, ht, hu, hv, hw, O, hx, hy, hz int32
	_ = ho
	P = 0
	cJ = m.G1
	if cJ == 2 {
		goto m
	}
	ah = l0
	t = l1
	q = P
	bM = P
	bN = P
	n = P
n:
	cU = m.G1
	if cU == 2 {
		goto o
	}
	c = P
p:
	c1 = m.G1
	if c1 == 0 {
		goto q
	}
	a7 = bM
	o = bN
r:
	c2 = m.G1
	bQ = 0
	if base.B2i32(c2 == bQ)|base.B2i32(c == bQ) != 0 {
		goto s
	}
	i = a7
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	Q = ah
v:
	dM = m.G1
	if Q != 0 {
		goto w
	}
	ca = 1
x:
	if ca != 0 {
		goto y
	}
	bj = Q
z:
	dR = m.G1
	if dR == 0 {
		goto A
	}
	an = bj
B:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(c == 2) != 0 {
		goto C
	}
	bk = an
D:
	dW = m.G1
	if dW != 0 {
		goto E
	}
	ao = base.B2i32(bk == 2)
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	R = ao
H:
	dZ = m.G1
	if R != 0 {
		goto I
	}
	cc = 1
J:
	if cc != 0 {
		goto K
	}
	bm = R
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	ap = bm
N:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(c == 4) != 0 {
		goto O
	}
	aq = ap
P:
	d9 = m.G1
	if d9 == 0 {
		goto Q
	}
	bn = aq
R:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 5) != 0 {
		goto S
	}
	l = bn
T:
	e0 = m.G1
	if e0 == 0 {
		goto U
	}
	V = q
V:
	e2 = m.G1
	if V != 0 {
		goto W
	}
	cn = 1
X:
	if cn != 0 {
		goto Y
	}
	aH = V
Z:
	e7 = m.G1
	if e7 == 0 {
		goto aa
	}
	J = n
ab:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(c == 7) != 0 {
		goto ac
	}
	aI = aH
ad:
	fb = m.G1
	if fb == 0 {
		goto ae
	}
	W = aI
af:
	fe = m.G1
	if W != 0 {
		goto ag
	}
	cp = 1
ah:
	if cp != 0 {
		goto ai
	}
	aJ = W
aj:
	fj = m.G1
	if fj == 0 {
		goto ak
	}
	x = J
al:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(c == 9) != 0 {
		goto am
	}
	aK = aJ
an:
	fn = m.G1
	if fn == 0 {
		goto ao
	}
	X = aK
ap:
	fq = m.G1
	if X != 0 {
		goto aq
	}
	cr = 1
ar:
	if cr != 0 {
		goto as
	}
	bu = X
at:
	fv = m.G1
	if fv == 0 {
		goto au
	}
	aL = bu
av:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 11) != 0 {
		goto aw
	}
	cs = l
ax:
	Y = cs
	p = aL
	k = x
d:
	fA = m.G1
	if fA == 0 {
		goto ay
	}
	Z = Y
az:
	fC = m.G1
	if Z != 0 {
		goto aA
	}
	ct = 1
aB:
	if ct != 0 {
		goto aC
	}
	bw = Z
aD:
	fH = m.G1
	if fH == 0 {
		goto aE
	}
	aM = bw
aF:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(c == 13) != 0 {
		goto aG
	}
	bx = aM
aH:
	fM = m.G1
	if fM != 0 {
		goto aI
	}
	by = base.B2i32(bx == 2)
aJ:
	fN = m.G1
	if fN == 0 {
		goto aK
	}
	aa = by
aL:
	fP = m.G1
	if aa != 0 {
		goto aM
	}
	cu = 1
aN:
	if cu != 0 {
		goto aO
	}
	bA = aa
aP:
	fU = m.G1
	if fU == 0 {
		goto aQ
	}
	aN = bA
aR:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(c == 15) != 0 {
		goto aS
	}
	aO = aN
aT:
	fZ = m.G1
	if fZ == 0 {
		goto aU
	}
	bB = aO
aV:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(c == 16) != 0 {
		goto aW
	}
	r = bB
aX:
	gS = m.G1
	if gS == 0 {
		goto aY
	}
	ae = i
aZ:
	gU = m.G1
	if ae != 0 {
		goto a0
	}
	cE = 1
a1:
	if cE != 0 {
		goto a2
	}
	a5 = ae
a3:
	gZ = m.G1
	if gZ == 0 {
		goto a4
	}
	z = p
a5:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(c == 18) != 0 {
		goto a6
	}
	bG = a5
a7:
	g3 = m.G1
	if g3 == 0 {
		goto a8
	}
	af = bG
a9:
	g5 = m.G1
	if af != 0 {
		goto ba
	}
	cG = 1
bb:
	if cG != 0 {
		goto bc
	}
	a6 = af
bd:
	ha = m.G1
	if ha == 0 {
		goto be
	}
bf:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(c == 20) != 0 {
		goto bg
	}
	bI = a6
bh:
	he = m.G1
	if he == 0 {
		goto bi
	}
	ag = bI
bj:
	hg = m.G1
	if ag != 0 {
		goto bk
	}
	cI = 1
bl:
	if cI != 0 {
		goto bm
	}
	bK = ag
bn:
	hl = m.G1
	if hl == 0 {
		goto bo
	}
	bL = bK
bp:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(c == 22) != 0 {
		goto bq
	}
b:
	hq = m.G1
	if hq == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 24
	cN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(A)))
	cP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ah = cO
	t = cT
	q = cP
	bM = cQ
	bN = cR
	n = cS
	goto n
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = h
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(O))) = d
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = g
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	m.StepsLeft = b
	return 0
o:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c = c0
	goto p
q:
	bO = m.G0
	bP = bO + -64
	m.G0 = bP
	a7 = bO
	o = bP
	goto r
s:
	a8 = 0
	c3 = m.G1
	if c3 == 2 {
		goto bs
	}
	s = 1
	j = ah
	bR = a8
	bS = a8
bt:
	dc = m.G1
	if dc == 2 {
		goto bu
	}
	a9 = a8
bv:
	dj = m.G1
	if dj == 0 {
		goto bw
	}
	B = bR
	u = bS
bx:
	dk = m.G1
	if dk == 0 {
		goto by
	}
	aj = s
	ak = j
	bg = B
	al = u
bz:
	dr = m.G1
	bX = 0
	if base.B2i32(dr == bX)|base.B2i32(a9 == bX) != 0 {
		goto bA
	}
	bY = bg
bB:
	D = aj
	E = ak
	v = bY
	F = al
c:
	du = m.G1
	if du == 0 {
		goto bC
	}
	bZ = D
	b0 = E
	b1 = v
	b2 = F
bD:
	dv = m.G1
	if dv == 0 {
		goto bE
	}
	bh = bZ
bF:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(a9 == 1) != 0 {
		goto bG
	}
bH:
	dz = m.G1
	if dz == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dJ = m.G1
	if dJ == 1 {
		d = ah
		e = q
		f = a7
		g = n
		h = 0
		goto a
	}
	i = b9
	goto t
bs:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = c8
	j = db
	bR = c9
	bS = da
	goto bt
h:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = b8
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b7
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	b9 = 0
	goto g
bu:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a9 = di
	goto bv
bw:
	bT = 2
	B = bT
	u = base.B2i32(j == bT)
	goto bx
by:
	if u != 0 {
		D = s
		E = j
		v = B
		F = u
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if dl == 0 {
		bZ = s
		b0 = j
		b1 = B
		b2 = u
		goto bD
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if ba <= s {
		D = s
		E = j
		v = B
		F = u
		goto c
	}
	if s < 0 {
		goto bJ
	}
	C = s
bK:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dm&32 == 0 {
		goto bL
	}
	bW = 2
	dn = *(*int32)(unsafe.Add(a, uint32(j+44)))
	bd = *(*int32)(unsafe.Add(a, uint32(dn+C<<(uint(bW)%32))))
	if bd == -1 {
		D = C
		E = j
		v = bW
		F = bd
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(j+48)))
	be = bd
	bf = do
bM:
	dp = *(*int32)(unsafe.Add(a, uint32(j+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(bf+C<<2)))
	aj = dq - be
	ak = dp
	bg = bf
	al = be
	goto bz
bJ:
	bb = s + ba
	if bb <= 0 {
		D = bb
		E = j
		v = B
		F = u
		goto c
	}
	C = bb
	goto bK
bL:
	bU = 2
	bV = j + 36
	bc = *(*int32)(unsafe.Add(a, uint32(bV+C<<(uint(bU)%32))))
	if bc == -1 {
		D = C
		E = j
		v = bU
		F = bc
		goto c
	}
	be = bc
	bf = bV + ba<<2
	goto bM
bA:
	m.StepsLeft = b - 1
	ds = Fn9671(m, ak, al, aj)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		b4 = aj
		b5 = ak
		b6 = bg
		b7 = al
		b8 = 0
		goto h
	}
	bY = ds
	goto bB
bC:
	b9 = v
	goto g
bE:
	dw = *(*int32)(unsafe.Add(a, _consts[1]))
	bh = dw
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn5099(m, bh, 25300731, 0)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dy = m.G1
	if dy == b3 {
		b4 = bh
		b5 = b0
		b6 = b1
		b7 = b2
		b8 = b3
		goto h
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dL = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = dL
	goto v
w:
	ca = dM
	goto x
y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(c == 1) != 0 {
		goto bN
	}
	bi = Q
bO:
	dQ = m.G1
	if dQ == 0 {
		goto bP
	}
bQ:
	bj = bi
	goto z
bN:
	m.StepsLeft = b - 1
	dO = Fn10027(m, 25209648, 4)
	a = m.M
	b = m.StepsLeft
	cb = 1
	dP = m.G1
	if dP == cb {
		d = Q
		e = q
		f = i
		g = n
		h = cb
		goto a
	}
	bi = dO
	goto bO
bP:
	*(*int32)(unsafe.Add(a, _consts[0])) = bi
	goto bQ
A:
	m.StepsLeft = b - 1
	dS = Fn10035(m, bj)
	a = m.M
	b = m.StepsLeft
	an = dS
	goto B
C:
	m.StepsLeft = b - 1
	dU = Fn6051(m, t, an)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		d = an
		e = q
		f = i
		g = n
		h = 2
		goto a
	}
	bk = dU
	goto D
E:
	ao = bk
	goto F
G:
	if ao != 0 {
		Y = ao
		p = q
		k = n
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, _consts[2]))
	R = dY
	goto H
I:
	cc = dZ
	goto J
K:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(c == 3) != 0 {
		goto bR
	}
	bl = R
bS:
	d3 = m.G1
	if d3 == 0 {
		goto bT
	}
bU:
	bm = bl
	goto L
bR:
	m.StepsLeft = b - 1
	d1 = Fn10027(m, 25170281, 4)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		d = R
		e = q
		f = i
		g = n
		h = 3
		goto a
	}
	bl = d1
	goto bS
bT:
	*(*int32)(unsafe.Add(a, _consts[2])) = bl
	goto bU
M:
	m.StepsLeft = b - 1
	d5 = Fn10035(m, bm)
	a = m.M
	b = m.StepsLeft
	ap = d5
	goto N
O:
	m.StepsLeft = b - 1
	d7 = Fn6051(m, t, ap)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		d = ap
		e = q
		f = i
		g = n
		h = 4
		goto a
	}
	aq = d7
	goto P
Q:
	cd = base.B2i32(aq != 2)
	if aq != 2 {
		Y = cd
		p = q
		k = n
		goto d
	}
	bn = cd
	goto R
S:
	S = 0
	eb = m.G1
	if eb == 2 {
		goto bV
	}
	bo = i
	H = 10
	ar = S
	ce = S
	as = S
	at = S
bW:
	em = m.G1
	if em == 2 {
		goto bX
	}
	T = S
bY:
	et = m.G1
	if et == 0 {
		goto bZ
	}
	av = bo
	w = ce
b0:
	ev = m.G1
	cf = 0
	if base.B2i32(ev == cf)|base.B2i32(T == cf) != 0 {
		goto b1
	}
	cg = av
b2:
	ey = m.G1
	if ey == 0 {
		goto b3
	}
	aw = cg
b4:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(T == 1) != 0 {
		goto b5
	}
b6:
	eC = m.G1
	if eC == 0 {
		goto b7
	}
	ax = aw
	ay = as
	az = at
b8:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(T == 2) != 0 {
		goto b9
	}
	U = ax
ca:
	eJ = m.G1
	if eJ != 0 {
		goto cb
	}
	bq = base.B2i32(ar == 0)
cc:
	eK = m.G1
	if eK == 0 {
		goto cd
	}
	aA = U
ce:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(T == 3) != 0 {
		goto cf
	}
cg:
	eO = m.G1
	if eO == 0 {
		goto ch
	}
	aB = aA
i:
	eP = m.G1
	if eP == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eZ = m.G1
	if eZ == 1 {
		d = bn
		e = q
		f = i
		g = n
		h = 5
		goto a
	}
	l = cm
	goto T
bV:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 24
	ef = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	eh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(G)+20))
	el = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bo = eg
	H = el
	ar = eh
	ce = ei
	as = ej
	at = ek
	goto bW
e:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = aG
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = aF
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	cm = 0
	goto j
bX:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	T = es
	goto bY
bZ:
	eu = m.G0
	au = eu - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bo
	av = au + 12
	w = au
	goto b0
b1:
	m.StepsLeft = b - 1
	ew = Fn9649(m, av)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aC = av
		aD = H
		aE = as
		aF = at
		aG = 0
		goto e
	}
	cg = ew
	goto b2
b3:
	ez = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aw = ez
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn9654(m, aw)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eB = m.G1
	if eB == ch {
		aC = aw
		aD = H
		aE = as
		aF = at
		aG = ch
		goto e
	}
	goto b6
b7:
	bp = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = bp + 16
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if eD&32 != 0 {
		goto cj
	}
	cj = ci
ck:
	if ar != 0 {
		goto cl
	}
	ck = w + 8
cm:
	eF = *(*int32)(unsafe.Add(a, uint32(bp+12)))
	ax = eF
	ay = cj
	az = ck
	goto b8
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = eE
	goto ck
cl:
	ck = 0
	goto cm
b9:
	m.StepsLeft = b - 1
	eH = Fn4270(m, ay, ax, az, 0, H, 7)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aC = ax
		aD = H
		aE = ay
		aF = az
		aG = 2
		goto e
	}
	U = eH
	goto ca
cb:
	bq = H
	goto cc
cd:
	if bq != 0 {
		aB = U
		goto i
	}
	if U != 2 {
		aB = U
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aA = eL
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn4277(m, aA)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		aC = aA
		aD = bq
		aE = ay
		aF = az
		aG = 3
		goto e
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.G0 = w + 16
	if aB == 2 {
		goto cn
	}
	cl = aB
co:
	cm = cl
	goto j
cn:
	cl = 1
	goto co
U:
	e1 = *(*int32)(unsafe.Add(a, _consts[3]))
	V = e1
	goto V
W:
	cn = e2
	goto X
Y:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(c == 6) != 0 {
		goto cp
	}
	br = V
cq:
	e6 = m.G1
	if e6 == 0 {
		goto cr
	}
cs:
	aH = br
	goto Z
cp:
	m.StepsLeft = b - 1
	e4 = Fn10027(m, 25333617, 2)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		d = l
		e = V
		f = i
		g = n
		h = 6
		goto a
	}
	br = e4
	goto cq
cr:
	*(*int32)(unsafe.Add(a, _consts[3])) = br
	goto cs
aa:
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = 3
	J = o + 48
	goto ab
ac:
	co = 1
	m.StepsLeft = b - 1
	e9 = Fn10915(m, l, aH, co, J)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == co {
		d = l
		e = aH
		f = i
		g = J
		h = 7
		goto a
	}
	aI = e9
	goto ad
ae:
	fc = base.B2i32(aI == 0)
	if aI == 0 {
		Y = l
		p = fc
		k = J
		goto d
	}
	fd = *(*int32)(unsafe.Add(a, _consts[4]))
	W = fd
	goto af
ag:
	cp = fe
	goto ah
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(c == 8) != 0 {
		goto ct
	}
	bs = W
cu:
	fi = m.G1
	if fi == 0 {
		goto cv
	}
cw:
	aJ = bs
	goto aj
ct:
	m.StepsLeft = b - 1
	fg = Fn10027(m, 25333718, 2)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		d = l
		e = W
		f = i
		g = J
		h = 8
		goto a
	}
	bs = fg
	goto cu
cv:
	*(*int32)(unsafe.Add(a, _consts[4])) = bs
	goto cw
ak:
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 63
	x = o + 32
	goto al
am:
	cq = 1
	m.StepsLeft = b - 1
	fl = Fn10915(m, l, aJ, cq, x)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == cq {
		d = l
		e = aJ
		f = i
		g = x
		h = 9
		goto a
	}
	aK = fl
	goto an
ao:
	fo = base.B2i32(aK == 0)
	if aK == 0 {
		Y = l
		p = fo
		k = x
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, _consts[5]))
	X = fp
	goto ap
aq:
	cr = fq
	goto ar
as:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(c == 10) != 0 {
		goto cx
	}
	bt = X
cy:
	fu = m.G1
	if fu == 0 {
		goto cz
	}
cA:
	bu = bt
	goto at
cx:
	m.StepsLeft = b - 1
	fs = Fn10027(m, 25170281, 4)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		d = l
		e = X
		f = i
		g = x
		h = 10
		goto a
	}
	bt = fs
	goto cy
cz:
	*(*int32)(unsafe.Add(a, _consts[5])) = bt
	goto cA
au:
	m.StepsLeft = b - 1
	fw = Fn10035(m, bu)
	a = m.M
	b = m.StepsLeft
	aL = fw
	goto av
aw:
	m.StepsLeft = b - 1
	fy = Fn6067(m, t, aL, l)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = l
		e = aL
		f = i
		g = x
		h = 11
		goto a
	}
	cs = fy
	goto ax
ay:
	fB = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = fB
	goto az
aA:
	ct = fC
	goto aB
aC:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 12) != 0 {
		goto cB
	}
	bv = Z
cC:
	fG = m.G1
	if fG == 0 {
		goto cD
	}
cE:
	bw = bv
	goto aD
cB:
	m.StepsLeft = b - 1
	fE = Fn10027(m, 25170281, 4)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		d = Z
		e = p
		f = i
		g = k
		h = 12
		goto a
	}
	bv = fE
	goto cC
cD:
	*(*int32)(unsafe.Add(a, _consts[6])) = bv
	goto cE
aE:
	m.StepsLeft = b - 1
	fI = Fn10035(m, bw)
	a = m.M
	b = m.StepsLeft
	aM = fI
	goto aF
aG:
	m.StepsLeft = b - 1
	fK = Fn6051(m, t, aM)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		d = aM
		e = p
		f = i
		g = k
		h = 13
		goto a
	}
	bx = fK
	goto aH
aI:
	by = bx
	goto aJ
aK:
	if by != 0 {
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, _consts[7]))
	aa = fO
	goto aL
aM:
	cu = fP
	goto aN
aO:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(c == 14) != 0 {
		goto cF
	}
	bz = aa
cG:
	fT = m.G1
	if fT == 0 {
		goto cH
	}
cI:
	bA = bz
	goto aP
cF:
	m.StepsLeft = b - 1
	fR = Fn10027(m, 25209648, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		d = aa
		e = p
		f = i
		g = k
		h = 14
		goto a
	}
	bz = fR
	goto cG
cH:
	*(*int32)(unsafe.Add(a, _consts[7])) = bz
	goto cI
aQ:
	m.StepsLeft = b - 1
	fV = Fn10035(m, bA)
	a = m.M
	b = m.StepsLeft
	aN = fV
	goto aR
aS:
	m.StepsLeft = b - 1
	fX = Fn6051(m, t, aN)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		d = aN
		e = p
		f = i
		g = k
		h = 15
		goto a
	}
	aO = fX
	goto aT
aU:
	f0 = base.B2i32(aO != 2)
	if aO != 2 {
		goto b
	}
	bB = f0
	goto aV
aW:
	ab = 0
	f2 = m.G1
	if f2 == 2 {
		goto cJ
	}
	bC = i
	L = 10
	aP = ab
	cv = ab
	aQ = ab
	aR = ab
cK:
	gd = m.G1
	if gd == 2 {
		goto cL
	}
	ac = ab
cM:
	gk = m.G1
	if gk == 0 {
		goto cN
	}
	aT = bC
	y = cv
cO:
	gm = m.G1
	cw = 0
	if base.B2i32(gm == cw)|base.B2i32(ac == cw) != 0 {
		goto cP
	}
	cx = aT
cQ:
	gq = m.G1
	if gq == 0 {
		goto cR
	}
	aU = cx
cS:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(ac == 1) != 0 {
		goto cT
	}
cU:
	gu = m.G1
	if gu == 0 {
		goto cV
	}
	aV = aU
	aW = aQ
	aX = aR
cW:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(ac == 2) != 0 {
		goto cX
	}
	ad = aV
cY:
	gB = m.G1
	if gB != 0 {
		goto cZ
	}
	bE = base.B2i32(aP == 0)
c0:
	gC = m.G1
	if gC == 0 {
		goto c1
	}
	aY = ad
c2:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(ac == 3) != 0 {
		goto c3
	}
c4:
	gG = m.G1
	if gG == 0 {
		goto c5
	}
	aZ = aY
k:
	gH = m.G1
	if gH == 0 {
		goto c6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gR = m.G1
	if gR == 1 {
		d = bB
		e = p
		f = i
		g = k
		h = 16
		goto a
	}
	r = cD
	goto aX
cJ:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(K)))
	f8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(K)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(K)+20))
	gc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bC = f7
	L = gc
	aP = f8
	cv = f9
	aQ = ga
	aR = gb
	goto cK
f:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = a4
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = a3
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 24
	cD = 0
	goto l
cL:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	ac = gj
	goto cM
cN:
	gl = m.G0
	aS = gl - 16
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bC
	aT = aS + 12
	y = aS
	goto cO
cP:
	m.StepsLeft = b - 1
	gn = Fn9649(m, aT)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		a0 = aT
		a1 = L
		a2 = aQ
		a3 = aR
		a4 = 0
		goto f
	}
	cx = gn
	goto cQ
cR:
	gr = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aU = gr
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn9654(m, aU)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gt = m.G1
	if gt == cy {
		a0 = aU
		a1 = L
		a2 = aQ
		a3 = aR
		a4 = cy
		goto f
	}
	goto cU
cV:
	bD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cz = bD + 16
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+1)))
	if gv&32 != 0 {
		goto c7
	}
	cA = cz
c8:
	if aP != 0 {
		goto c9
	}
	cB = y + 8
da:
	gx = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	aV = gx
	aW = cA
	aX = cB
	goto cW
c7:
	gw = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = gw
	goto c8
c9:
	cB = 0
	goto da
cX:
	m.StepsLeft = b - 1
	gz = Fn4270(m, aW, aV, aX, 0, L, 7)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		a0 = aV
		a1 = L
		a2 = aW
		a3 = aX
		a4 = 2
		goto f
	}
	ad = gz
	goto cY
cZ:
	bE = L
	goto c0
c1:
	if bE != 0 {
		aZ = ad
		goto k
	}
	if ad != 2 {
		aZ = ad
		goto k
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aY = gD
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn4277(m, aY)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		a0 = aY
		a1 = bE
		a2 = aW
		a3 = aX
		a4 = 3
		goto f
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.G0 = y + 16
	if aZ == 2 {
		goto db
	}
	cC = aZ
dc:
	cD = cC
	goto l
db:
	cC = 1
	goto dc
aY:
	gT = *(*int32)(unsafe.Add(a, _consts[8]))
	ae = gT
	goto aZ
a0:
	cE = gU
	goto a1
a2:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(c == 17) != 0 {
		goto dd
	}
	bF = ae
de:
	gY = m.G1
	if gY == 0 {
		goto df
	}
dg:
	a5 = bF
	goto a3
dd:
	m.StepsLeft = b - 1
	gW = Fn10027(m, 25333617, 2)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		d = r
		e = p
		f = ae
		g = k
		h = 17
		goto a
	}
	bF = gW
	goto de
df:
	*(*int32)(unsafe.Add(a, _consts[8])) = bF
	goto dg
a4:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 1
	z = o + 16
	goto a5
a6:
	cF = 1
	m.StepsLeft = b - 1
	g1 = Fn10915(m, r, a5, cF, z)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == cF {
		d = r
		e = z
		f = a5
		g = k
		h = 18
		goto a
	}
	bG = g1
	goto a7
a8:
	if bG == 0 {
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, _consts[9]))
	af = g4
	goto a9
ba:
	cG = g5
	goto bb
bc:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(c == 19) != 0 {
		goto dh
	}
	bH = af
di:
	g9 = m.G1
	if g9 == 0 {
		goto dj
	}
dk:
	a6 = bH
	goto bd
dh:
	m.StepsLeft = b - 1
	g7 = Fn10027(m, 25333718, 2)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		d = r
		e = z
		f = af
		g = k
		h = 19
		goto a
	}
	bH = g7
	goto di
dj:
	*(*int32)(unsafe.Add(a, _consts[9])) = bH
	goto dk
be:
	*(*int32)(unsafe.Add(a, uint32(o))) = 49
	goto bf
bg:
	cH = 1
	m.StepsLeft = b - 1
	hc = Fn10915(m, r, a6, cH, o)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == cH {
		d = r
		e = z
		f = a6
		g = k
		h = 20
		goto a
	}
	bI = hc
	goto bh
bi:
	if bI == 0 {
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = hf
	goto bj
bk:
	cI = hg
	goto bl
bm:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 21) != 0 {
		goto dl
	}
	bJ = ag
dm:
	hk = m.G1
	if hk == 0 {
		goto dn
	}
do:
	bK = bJ
	goto bn
dl:
	m.StepsLeft = b - 1
	hi = Fn10027(m, 25209648, 4)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		d = r
		e = z
		f = ag
		g = k
		h = 21
		goto a
	}
	bJ = hi
	goto dm
dn:
	*(*int32)(unsafe.Add(a, _consts[10])) = bJ
	goto do
bo:
	m.StepsLeft = b - 1
	hm = Fn10035(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = hm
	goto bp
bq:
	m.StepsLeft = b - 1
	ho = Fn6067(m, t, bL, r)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		d = r
		e = z
		f = bL
		g = k
		h = 22
		goto a
	}
	goto b
br:
	m.G0 = o - -64
	m.StepsLeft = b
	return 1
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, dk, dl, dm, dn, do, B, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var r, H, s, cf, Y, cg, ch, Z, ag, dy, dz, dA, dB, dC, dD, dE int32
	var e, dF, dG, ci, dH, cj, bo, ck, dI, dJ, dK, ax, ay, q, dL, cl int32
	var cm, dM, dN, dO, dP, dQ, bp, dR, dS, dT, az, aA, cn, dU, dV, dW int32
	var dX, dY, dZ, d0, co, d1, d2, cp, ah, d3, cq, d4, d5, bq, d6, d7 int32
	var d8, d9, cr, ea, eb, cs, br, ec, ed, ee, ef, eg, eh, bs, ei, ej int32
	var ek, ct, el, aB, em, aC, en, eo, cu, bt, cv, ep, eq, er, ai, aD int32
	var es, bu, et, eu, ev, ew, ex, aj, ey, ez, eA, eB, eC, C, ak, N int32
	var cw, aa, eD, eE, eF, eG, eH, eI, eJ, al, eK, am, eL, eM, bv, bw int32
	var eN, cx, eO, eP, ab, eQ, cy, eR, O, an, eS, eT, eU, cz, eV, eW int32
	var cA, eX, bx, eY, eZ, aE, e0, e1, e2, cB, cC, e3, ao, aF, aG, e4 int32
	var e5, e6, aH, aI, aJ, aK, e7, e8, e9, fa, fb, fc, ap, fd, fe, ff int32
	var aL, cD, fg, by, fh, aM, bz, fi, bA, fj, fk, fl, fm, fn, bB, fo int32
	var fp, fq, aN, cE, cF, fr, fs, ft, fu, fv, fw, fx, aO, fy, fz, bC int32
	var P, aP, fA, cG, fB, fC, ac, fD, fE, aQ, fF, fG, aR, aS, fH, cH int32
	var fI, fJ, aq, ad, fK, fL, aT, fM, fN, fO, bD, bE, fP, bF, bG, bH int32
	var bI, fQ, fR, fS, fT, fU, fV, bJ, fW, fX, fY, cI, fZ, cJ, cK, cL int32
	var D, f0, cM, aU, aV, f1, cN, f2, ae, bK, cO, f3, bL, aW, bM, R int32
	var A, d, S, w, f4, aX, f5, cP, cQ, f6, aY, aZ, f7, f8, f9, bN int32
	var ga, a0, ar, af, gb, a1, gc, gd, ge, gf, cR, a2, gg, cS, bO, T int32
	var gh, a3, gi, gj, gk, gl, cT, as, gm, a4, gn, cU, cV, gp, a5, gq int32
	var gr, gs, bP, gt, a6, at, gu, bQ, gv, gw, gx, cW, t, u, v, gy int32
	var U, gz, cX, gA, gB, bR, cY, au, x, gC, gD, gE, E, gF, gG, cZ int32
	var c0, a7, bS, V, gH, a8, bT, bU, gI, gJ, gK, c1, gL, c2, gM, W int32
	var gN, c3, F, c, I, gO, gP, c4, bV, gQ, gR, c5, bW, gS, gT, c6 int32
	var c7, a9, c8, bX, bY, gU, gV, gW, c9, X, J, K, gX, da, gY, ba int32
	var gZ, g0, g1, av, g2, db, g3, g4, g5, dc, bZ, g6, aw, bb, bc, bd int32
	var be, bf, bg, bh, g7, dd, de, g8, g9, ha, hb, hc, b0, hd, he, hf int32
	var bi, b1, b2, hg, hh, hi, hj, hk, hl, hm, b3, hn, df, ho, hp, b4 int32
	var hq, dg, hr, hs, dh, di, ht, hu, hv, hw, hx, hy, b5, hz, hA, hB int32
	var hC, hD, b6, b7, b8, b9, bj, ca, cb, cc, hE, hF, hG, f, g, h int32
	var i, j, k, l, n, o, hH, hI, hJ, hK, hL, hM, G, hN, hO, hP int32
	var hQ, y, hR, dj, hS, z, hT, bk, cd, bl, bm, L, hU, bn, ce, p int64
	_ = eT
	Q = 0
	dk = m.G1
	if dk == 2 {
		goto s
	}
	r = l0
	H = l1
	s = l2
	cf = Q
	Y = Q
	cg = Q
	ch = Q
	Z = Q
	ag = Q
	y = 0
t:
	dy = m.G1
	if dy == 2 {
		goto u
	}
	e = Q
v:
	dF = m.G1
	if dF == 0 {
		goto w
	}
	ax = cf
	ay = cg
	q = ch
x:
	dL = m.G1
	cl = 0
	if base.B2i32(dL == cl)|base.B2i32(e == cl) != 0 {
		goto y
	}
	aB = ax
z:
	em = m.G1
	if em != 0 {
		goto A
	}
	aC = base.B2i32(aB != 2)
B:
	en = m.G1
	if en == 0 {
		goto C
	}
	ai = aB
	aD = aC
D:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	by = aD
F:
	fh = m.G1
	if fh == 0 {
		cK = ai
		cL = by
		D = 3
		goto G
	}
	aM = ai
	bz = by
H:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	cJ = ag
J:
	cK = aM
	cL = bz
	D = cJ
G:
	f0 = m.G1
	if f0 == 0 {
		goto K
	}
	aU = cK
	aV = cL
L:
	f1 = m.G1
	if f1 == 0 {
		goto M
	}
	R = H
	A = aU
	d = Y
	S = aV
	w = Z
N:
	f4 = m.G1
	if f4 == 0 {
		goto O
	}
	aX = r
P:
	f5 = m.G1
	if f5 == 0 {
		goto Q
	}
	aY = aX
	aZ = R
R:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bN = D
T:
	ga = m.G1
	if ga == 0 {
		t = aY
		u = aZ
		v = bN
		goto c
	}
	a0 = aY
	ar = aZ
	af = bN
f:
	gb = m.G1
	if gb != 0 {
		goto U
	}
	a1 = base.B2i32(d&1 == 0)
V:
	gc = m.G1
	if a1|gc != 0 {
		goto W
	}
	a2 = d >> 1
X:
	gg = m.G1
	if gg == 0 {
		goto Y
	}
	cS = a2
	bO = ar
	T = af
Z:
	gh = m.G1
	if gh != 0 {
		goto aa
	}
	a3 = base.B2i32(d&1 == 0)
ab:
	gi = m.G1
	if a3|gi != 0 {
		goto ac
	}
	as = d >> 1
ad:
	gm = m.G1
	if gm != 0 {
		goto ae
	}
	a4 = base.B2i32(w == 0)
af:
	gn = m.G1
	if gn == 0 {
		goto ag
	}
	a5 = a4
ah:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	bP = T
aj:
	gt = m.G1
	if gt == 0 {
		t = as
		u = a5
		v = bP
		goto c
	}
	a6 = a5
	at = bP
g:
	gu = m.G1
	if gu != 0 {
		goto ak
	}
	bQ = 1
al:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	cW = at
an:
	t = as
	u = bQ
	v = cW
c:
	gy = m.G1
	if gy != 0 {
		goto ao
	}
	U = q + 24
ap:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
ar:
	gB = m.G1
	if gB == 0 {
		goto as
	}
	au = s
	x = w
	z = y
at:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 9) != 0 {
		goto au
	}
	E = d
av:
	gF = m.G1
	if gF == 0 {
		goto aw
	}
	a7 = au
	bS = A
	V = U
ax:
	gH = m.G1
	if gH == 0 {
		goto ay
	}
	bU = bS
az:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 10) != 0 {
		goto aA
	}
aB:
	gK = m.G1
	if gK == 0 {
		goto aC
	}
	c1 = bU
aD:
	gL = m.G1
	if gL == 0 {
		goto aE
	}
	F = a7
	c = c1
	I = E
aF:
	gO = m.G1
	if gO == 0 {
		goto aG
	}
	bX = F
	bY = I
	bm = z
aH:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
	c9 = t
aJ:
	X = c9
	J = bX
	K = bY
	L = bm
b:
	gX = m.G1
	if gX == 0 {
		goto aK
	}
	ba = X
aL:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
	av = c
aN:
	g2 = m.G1
	if u != 0 {
		goto aO
	}
	db = 1
aP:
	if db != 0 {
		goto aQ
	}
	bZ = av
aR:
	g6 = m.G1
	if g6 == 0 {
		goto aS
	}
	aw = ba
	bb = u
	bc = J
	bd = bZ
	be = K
	bf = V
	bg = x
	bh = v
	bn = L
j:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	hD = m.G1
	if hD == 0 {
		goto aV
	}
	b6 = aw
	b7 = bb
	b8 = bc
	b9 = bd
	bj = be
	ca = bf
	cb = bg
	cc = bh
	ce = bn
k:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 15) != 0 {
		goto aW
	}
aX:
	hG = m.G1
	if hG == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 44
	do = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(B)))
	dq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(B)+20))
	du = *(*int32)(unsafe.Add(a, uint32(B)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(B)+28))
	hQ = *(*int64)(unsafe.Add(a, uint32(B)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+40))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	r = dp
	H = dx
	s = dq
	cf = dr
	Y = ds
	cg = dt
	ch = du
	Z = dv
	ag = dw
	y = hQ
	goto t
a:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = o
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 4
	hM = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = l
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = n
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 44
	m.StepsLeft = b
	return 0
u:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	e = dE
	goto v
w:
	dG = m.G0
	ci = dG - 32
	m.G0 = ci
	dH = m.G0
	cj = 16
	bo = dH - cj
	m.G0 = bo
	m.StepsLeft = b - 1
	ck = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = ck
	dI = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+8)))
	m.G0 = bo + cj
	dK = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = dJ
	ay = dK
	q = ci
	goto x
y:
	cm = 0
	dM = m.G1
	if dM == 2 {
		goto aZ
	}
	az = ax
	aA = ay
	cn = cm
a0:
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	co = cm
a2:
	d1 = m.G1
	if d1 == 0 {
		goto a3
	}
	ah = cn
a4:
	d3 = m.G1
	cq = 0
	if base.B2i32(d3 == cq)|base.B2i32(co == cq) != 0 {
		goto a5
	}
	bq = az
a6:
	d6 = m.G1
	if d6 == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	el = m.G1
	if el == 1 {
		f = r
		g = H
		h = s
		i = ax
		j = Y
		k = ay
		l = Z
		n = ag
		p = y
		o = 0
		goto a
	}
	aB = ct
	goto z
aZ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(bp)))
	dS = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	az = dR
	aA = dS
	cn = dT
	goto a0
a8:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = az
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = ah
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	ct = 0
	goto l
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	co = d0
	goto a2
a3:
	d2 = m.G0
	cp = d2 - 16
	m.G0 = cp
	ah = cp
	goto a4
a5:
	m.StepsLeft = b - 1
	d4 = Fn5144(m, az, 27882368)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto a8
	}
	bq = d4
	goto a6
a7:
	if aA == 3249 {
		goto a9
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bq+24)))
	cr = *(*int32)(unsafe.Add(a, uint32(d9+48)))
	if cr == 0 {
		br = 2
		goto m
	}
	m.StepsLeft = b - 1
	ea = Fn10069(m, cr, aA, ah+12)
	a = m.M
	b = m.StepsLeft
	eb = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	if ea != 0 {
		goto ba
	}
	cs = 2
bb:
	br = cs
m:
	m.G0 = ah + 16
	ct = br
	goto l
a9:
	d7 = *(*int32)(unsafe.Add(a, uint32(bq+24)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+52)))
	br = d8
	goto m
ba:
	cs = eb
	goto bb
A:
	aC = ay
	goto B
C:
	if aC != 0 {
		aM = aB
		bz = aC
		goto H
	}
	eo = m.G0
	cu = 16
	bt = eo - cu
	m.G0 = bt
	m.StepsLeft = b - 1
	cv = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cv
	ep = *(*int32)(unsafe.Add(a, uint32(cv+28)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+8)))
	m.G0 = bt + cu
	er = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = eq
	aD = er
	goto D
E:
	bu = 0
	et = m.G1
	if et == 2 {
		goto bc
	}
	C = ai
	ak = aD
	N = 7
	cw = bu
	aa = bu
bd:
	eD = m.G1
	if eD == 2 {
		goto be
	}
	al = bu
bf:
	eK = m.G1
	if eK != 0 {
		goto bg
	}
	am = base.B2i32(C == 0)
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	bw = am
bj:
	eN = m.G1
	cx = 0
	if base.B2i32(eN == cx)|base.B2i32(al == cx) != 0 {
		goto bk
	}
	ab = bw
bl:
	eQ = m.G1
	if eQ == 0 {
		goto bm
	}
	O = C
	an = aa
bn:
	eS = m.G1
	if eS|an == 0 {
		goto bo
	}
	eU = m.G1
	if O != 0 {
		goto bp
	}
	cz = 1
bq:
	if cz != 0 {
		goto br
	}
	aE = O
bs:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(al == 2) != 0 {
		goto bt
	}
	cB = aE
bu:
	cC = cB
bv:
	e3 = m.G1
	if e3 == 0 {
		goto bw
	}
	ao = cC
	aF = ab
	aG = an
h:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(al == 3) != 0 {
		goto bx
	}
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = 1
	fg = m.G1
	if fg == cD {
		f = r
		g = H
		h = s
		i = ai
		j = Y
		k = aD
		l = Z
		n = ag
		p = y
		o = cD
		goto a
	}
	by = aL
	goto F
bc:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 20
	ex = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aj)))
	ez = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	C = ey
	ak = eC
	N = ez
	cw = eA
	aa = eB
	goto bd
e:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aK
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aH
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aJ
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	aL = 0
	goto d
be:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	al = eJ
	goto bf
bg:
	am = cw
	goto bh
bi:
	if am != 0 {
		ao = C
		aF = am
		aG = aa
		goto h
	}
	if C&3 != 0 {
		ao = C
		aF = am
		aG = aa
		goto h
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	bv = eM & 8
	if bv != 0 {
		ao = C
		aF = bv
		aG = aa
		goto h
	}
	bw = bv
	goto bj
bk:
	m.StepsLeft = b - 1
	eO = Fn5144(m, C, 27882368)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		aH = C
		aI = bw
		aJ = aa
		aK = 0
		goto e
	}
	ab = eO
	goto bl
bm:
	cy = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	if ak != 3249 {
		eR = *(*int32)(unsafe.Add(a, uint32(cy+48)))
		O = eR
		an = base.B2i32(N != 2)
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cy+52))) = N
	aL = N
	goto d
bo:
	if O == 0 {
		cC = O
		goto bv
	}
	m.StepsLeft = b - 1
	eT = Fn10072(m, O, ak)
	a = m.M
	b = m.StepsLeft
	aL = N
	goto d
bp:
	cz = eU
	goto bq
br:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(al == 1) != 0 {
		goto bA
	}
	bx = O
bB:
	eY = m.G1
	if eY == 0 {
		goto bC
	}
bD:
	aE = bx
	goto bs
bA:
	m.StepsLeft = b - 1
	eW = Fn10064(m, 0)
	a = m.M
	b = m.StepsLeft
	cA = 1
	eX = m.G1
	if eX == cA {
		aH = O
		aI = ab
		aJ = an
		aK = cA
		goto e
	}
	bx = eW
	goto bB
bC:
	eZ = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	*(*int32)(unsafe.Add(a, uint32(eZ+48))) = bx
	goto bD
bt:
	m.StepsLeft = b - 1
	e1 = Fn10070(m, aE, ak, N)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		aH = aE
		aI = ab
		aJ = an
		aK = 2
		goto e
	}
	cB = e1
	goto bu
bw:
	aL = N
	goto d
bx:
	m.StepsLeft = b - 1
	Fn5242(m, ao, 25196699, 0)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		aH = ao
		aI = aF
		aJ = aG
		aK = 3
		goto e
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bA = 0
	fj = m.G1
	if fj == 2 {
		goto bE
	}
	aN = aM
	cE = bA
	cF = bA
bF:
	fr = m.G1
	if fr == 2 {
		goto bG
	}
	aO = bA
bH:
	fy = m.G1
	if fy == 0 {
		goto bI
	}
	P = cE
	aP = cF
bJ:
	fA = m.G1
	cG = 0
	if base.B2i32(fA == cG)|base.B2i32(aO == cG) != 0 {
		goto bK
	}
	ac = aN
bL:
	fD = m.G1
	if fD == 0 {
		goto bM
	}
	aQ = aP
bN:
	fF = m.G1
	if fF == 0 {
		goto bO
	}
	aR = ac
	aS = P
bP:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aO == 1) != 0 {
		goto bQ
	}
bR:
	fJ = m.G1
	if fJ == 0 {
		goto bS
	}
	aq = aR
	ad = aS
bT:
	fK = m.G1
	if fK == 0 {
		goto bU
	}
	aT = aq
bV:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aO == 2) != 0 {
		goto bW
	}
bX:
	fO = m.G1
	if fO == 0 {
		goto bY
	}
	bD = aT
	bE = ad
n:
	fP = m.G1
	if fP == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fZ = m.G1
	if fZ == 1 {
		f = r
		g = H
		h = s
		i = aM
		j = Y
		k = bz
		l = Z
		n = ag
		p = y
		o = 2
		goto a
	}
	cJ = cI
	goto J
bE:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bB)))
	fp = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	aN = fo
	cE = fq
	cF = fp
	goto bF
i:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bI
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bF
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bH
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 12
	cI = 0
	goto o
bG:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aO = fx
	goto bH
bI:
	fz = m.G0
	bC = fz - 32
	m.G0 = bC
	P = bC
	aP = bC + 28
	goto bJ
bK:
	m.StepsLeft = b - 1
	fB = Fn7510(m, aN, aP)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		bF = aN
		bG = P
		bH = aP
		bI = 0
		goto i
	}
	ac = fB
	goto bL
bM:
	fE = *(*int32)(unsafe.Add(a, uint32(P)+28))
	aQ = base.B2i32(fE == 0)
	goto bN
bO:
	if aQ != 0 {
		aq = ac
		ad = P
		goto bT
	}
	if 4294934527 < uint32(ac) {
		bD = ac
		bE = P
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ac
	fG = *(*int32)(unsafe.Add(a, _consts[12]))
	aR = fG
	aS = P + 16
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5099(m, aR, 25368259, aS)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fI = m.G1
	if fI == cH {
		bF = aR
		bG = aS
		bH = aQ
		bI = cH
		goto i
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	if uint32(aq) < 65536 {
		bD = aq
		bE = ad
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aq
	fL = *(*int32)(unsafe.Add(a, _consts[12]))
	aT = fL
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5099(m, aT, 25368312, ad)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		bF = aT
		bG = ad
		bH = aQ
		bI = 2
		goto i
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.G0 = bE + 32
	cI = bD & 65535
	goto o
K:
	cM = 0
	aU = cM
	aV = base.B2i32(r < cM)
	goto L
M:
	if aV != 0 {
		aw = r
		bb = H
		bc = s
		bd = aU
		be = Y
		bf = aV
		bg = Z
		bh = D
		bn = y
		goto j
	}
	cN = 2
	if r != 0 {
		goto b0
	}
	ae = aU
	bK = cN
b1:
	if uint32(r) <= uint32(ae) {
		goto b2
	}
	cO = ae << 2
	f3 = *(*int32)(unsafe.Add(a, uint32(cO+H)))
	bL = cO
	aW = ae + 1
	bM = f3
b3:
	if r != aW {
		aw = r
		bb = H
		bc = s
		bd = bL
		be = bK
		bf = aW
		bg = bM
		bh = D
		bn = y
		goto j
	}
	R = 0
	A = bL
	d = bK
	S = aW
	w = bM
	goto N
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = 1
	bK = f2
	goto b1
b2:
	bL = ae
	aW = ae
	bM = cN
	goto b3
O:
	switch r - 1 {
	case 0:
	case 1:
		cS = r
		bO = R
		T = D
		goto Z
	default:
		t = r
		u = R
		v = D
		goto c
	}
	aX = base.B2i32(d == 0)
	goto P
Q:
	if aX != 0 {
		a0 = aX
		ar = R
		af = D
		goto f
	}
	cP = d & 3
	if cP != 0 {
		a0 = cP
		ar = R
		af = D
		goto f
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	f6 = base.B2i32(cQ&31 != 8)
	if cQ&31 != 8 {
		a0 = f6
		ar = R
		af = D
		goto f
	}
	aY = 0
	aZ = 1
	goto R
S:
	m.StepsLeft = b - 1
	f8 = Fn761(m, d)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		f = aY
		g = aZ
		h = s
		i = A
		j = d
		k = S
		l = w
		n = D
		p = y
		o = 3
		goto a
	}
	bN = f8
	goto T
U:
	a1 = a0
	goto V
W:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(e == 4) != 0 {
		goto b4
	}
	cR = a1
b5:
	a2 = cR
	goto X
b4:
	m.StepsLeft = b - 1
	ge = Fn7484(m, d)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		f = a1
		g = ar
		h = s
		i = A
		j = d
		k = S
		l = w
		n = af
		p = y
		o = 4
		goto a
	}
	cR = ge
	goto b5
Y:
	t = a2
	u = base.B2i32(0 < a2)
	v = af
	goto c
aa:
	a3 = cS
	goto ab
ac:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(e == 5) != 0 {
		goto b6
	}
	cT = a3
b7:
	as = cT
	goto ad
b6:
	m.StepsLeft = b - 1
	gk = Fn7484(m, d)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = a3
		g = bO
		h = s
		i = A
		j = d
		k = S
		l = w
		n = T
		p = y
		o = 5
		goto a
	}
	cT = gk
	goto b7
ae:
	a4 = bO
	goto af
ag:
	if a4 != 0 {
		a6 = a4
		at = T
		goto g
	}
	cU = w & 3
	if cU != 0 {
		a6 = cU
		at = T
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	gp = base.B2i32(cV&31 != 8)
	if cV&31 != 8 {
		a6 = gp
		at = T
		goto g
	}
	a5 = 1
	goto ah
ai:
	m.StepsLeft = b - 1
	gr = Fn761(m, w)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		f = as
		g = a5
		h = s
		i = A
		j = d
		k = S
		l = w
		n = T
		p = y
		o = 6
		goto a
	}
	bP = gr
	goto aj
ak:
	bQ = a6
	goto al
am:
	m.StepsLeft = b - 1
	gw = Fn752(m, w)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		f = as
		g = bQ
		h = s
		i = A
		j = d
		k = S
		l = w
		n = at
		p = y
		o = 7
		goto a
	}
	cW = gw
	goto an
ao:
	U = S
	goto ap
aq:
	cX = 1
	m.StepsLeft = b - 1
	Fn660(m, U, s, 0, cX)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cX {
		f = t
		g = u
		h = s
		i = A
		j = d
		k = U
		l = w
		n = v
		p = y
		o = 8
		goto a
	}
	goto ar
as:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+28))
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bR
	cY = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cY
	hR = *(*int64)(unsafe.Add(a, uint32(bR)+8))
	dj = 9
	hS = base.I64_div_u_s(hR*dj+17, dj)
	au = cY
	x = bR
	z = hS
	goto at
au:
	m.StepsLeft = b - 1
	gD = Fn661(m, z)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		f = t
		g = u
		h = au
		i = A
		j = d
		k = U
		l = x
		n = v
		p = z
		o = 9
		goto a
	}
	E = gD
	goto av
aw:
	if E&3 != 0 {
		b6 = t
		b7 = u
		b8 = au
		b9 = A
		bj = E
		ca = U
		cb = x
		cc = v
		ce = z
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(E)))
	if gG&31 != 12 {
		b6 = t
		b7 = u
		b8 = au
		b9 = A
		bj = E
		ca = U
		cb = x
		cc = v
		ce = z
		goto k
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	c0 = cZ & -2
	a7 = cZ
	bS = c0
	V = c0
	goto ax
ay:
	a8 = bS
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a8 == 25615360 {
		c1 = a8
		goto aD
	}
	bT = *(*int32)(unsafe.Add(a, uint32(a8)+52))
	if bT != 0 {
		a8 = bT
		goto b8
	}
	bU = bT
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5139(m, V, 25615360)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		f = t
		g = u
		h = a7
		i = bU
		j = E
		k = V
		l = x
		n = v
		p = z
		o = 10
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	c2 = E + 20
	if a7&1 == 0 {
		goto b9
	}
	W = c2
ca:
	gN = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+24)) = uint16(gN)
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(W)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = E
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(x)+24)))
	F = base.I32_extend16_s(c3)
	c = W
	I = c3
	goto aF
b9:
	gM = *(*int32)(unsafe.Add(a, uint32(c2)))
	W = gM
	goto ca
aG:
	switch I {
	case 0:
		goto cb
	case 1:
		goto p
	case 2:
		goto cc
	case 3:
		goto q
	default:
	}
	switch I - 65533 {
	case 0:
		goto q
	default:
	case 2:
		goto p
	}
cc:
	hT = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hT
	if 0 < F {
		goto cd
	}
	c6 = -2
ce:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(c6)
	bk = *(*int64)(unsafe.Add(a, uint32(c)))
	cd = *(*int64)(unsafe.Add(a, uint32(x)+8))
	c7 = base.B2i32(uint64(cd) < uint64(bk))
	if uint64(cd) < uint64(bk) {
		goto cf
	}
	bl = bk
cg:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl
	a9 = base.I32_wrap_i64(bl) << 2
	if a9 != 0 {
		goto ch
	}
ci:
	if uint64(bl*9) < 2 {
		X = t
		J = c7
		K = a9
		L = bk
		goto b
	}
	bX = c7
	bY = a9
	bm = base.I64_extend_i32_s(t)
	goto aH
p:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	c5 = 0
	bW = base.B2i32(F <= c5)
	if bW == c5 {
		goto cj
	}
	gT = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gT)
	X = bW
	J = F
	K = I
	L = z
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	c4 = 0
	bV = base.B2i32(F <= c4)
	if bV == c4 {
		goto ck
	}
	gR = 65533
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gR)
	X = bV
	J = F
	K = I
	L = z
	goto b
cb:
	gP = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gP)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	X = t
	J = F
	K = I
	L = z
	goto b
ck:
	gQ = 3
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gQ)
	X = bV
	J = F
	K = I
	L = z
	goto b
cj:
	gS = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(gS)
	X = bW
	J = F
	K = I
	L = z
	goto b
cd:
	c6 = 2
	goto ce
cf:
	bl = cd
	goto cg
ch:
	c8 = 28
	base.MemoryCopy(m, c+c8, x+c8, a9)
	goto ci
aI:
	m.StepsLeft = b - 1
	gV = Fn759(m, c, v, bm)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		f = t
		g = u
		h = bX
		i = c
		j = bY
		k = V
		l = x
		n = v
		p = bm
		o = 11
		goto a
	}
	c9 = gV
	goto aJ
aK:
	da = q + 16
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = da
	gY = *(*int32)(unsafe.Add(a, uint32(da)))
	hU = *(*int64)(unsafe.Add(a, uint32(q)+24))
	*(*int64)(unsafe.Add(a, uint32(q))) = hU
	ba = gY
	goto aL
aM:
	m.StepsLeft = b - 1
	g0 = Fn751(m, q)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		f = ba
		g = u
		h = J
		i = c
		j = K
		k = V
		l = x
		n = v
		p = L
		o = 12
		goto a
	}
	av = g0
	goto aN
aO:
	db = g2
	goto aP
aQ:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(e == 13) != 0 {
		goto cl
	}
	dc = av
cm:
	bZ = dc
	goto aR
cl:
	m.StepsLeft = b - 1
	g4 = Fn705(m, av)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		f = ba
		g = u
		h = J
		i = av
		j = K
		k = V
		l = x
		n = v
		p = L
		o = 13
		goto a
	}
	dc = g4
	goto cm
aS:
	m.G0 = q + 32
	m.StepsLeft = b
	return bZ
aT:
	dd = 0
	de = 2
	g8 = m.G1
	if g8 == de {
		goto cn
	}
	bi = aw
	b1 = dd
	b2 = de
co:
	hg = m.G1
	if hg == 2 {
		goto cp
	}
	b3 = dd
cq:
	hn = m.G1
	df = 0
	if base.B2i32(hn == df)|base.B2i32(b3 == df) != 0 {
		goto cr
	}
	b4 = bi
cs:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(b3 == 1) != 0 {
		goto ct
	}
cu:
	hs = m.G1
	if hs == 0 {
		goto cv
	}
cw:
	hC = m.G1
	if hC == 1 {
		f = aw
		g = bb
		h = bc
		i = bd
		j = be
		k = bf
		l = bg
		n = bh
		p = bn
		o = 14
		goto a
	}
	goto aU
cn:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 12
	hc = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(b0)))
	he = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	bi = hd
	b1 = he
	b2 = hf
	goto co
r:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = di
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = dh
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = b2
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 12
	goto cw
cp:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	b3 = hm
	goto cq
cr:
	m.StepsLeft = b - 1
	ho = Fn10881(m, bi, b1, b2)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		dh = bi
		di = 0
		goto r
	}
	b4 = ho
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5273(m, b4)
	a = m.M
	b = m.StepsLeft
	dg = 1
	hr = m.G1
	if hr == dg {
		dh = b4
		di = dg
		goto r
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	Fn5140(m, bj, 25242396)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		f = b6
		g = b7
		h = b8
		i = b9
		j = bj
		k = ca
		l = cb
		n = cc
		p = ce
		o = 15
		goto a
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, by, bz, bA, bB, bC, z, bD, bE, bF, bG, bH, bI, bJ, n, g int32
	var E, al, aK, aL, am, bK, bL, bM, bN, bO, bP, bQ, o, bR, bS, an int32
	var W, p, bT, aM, aN, bU, bV, ao, bW, X, y, Y, bX, aO, bY, bZ int32
	var b0, c, b1, A, b2, b3, N, b4, aP, b5, b6, b7, ap, b8, Z, b9 int32
	var ca, cb, aq, cc, aQ, cd, ce, O, cf, aR, cg, ch, ci, ar, cj, aa int32
	var ck, cl, cm, as, cn, aS, F, ab, co, at, ac, cp, cq, cr, P, cs int32
	var ct, cu, cv, au, cw, G, ad, aT, cx, av, ae, cy, cz, cA, Q, cB int32
	var cC, cD, cE, aw, cF, aU, aV, aW, cG, aX, H, R, I, cH, cI, cJ int32
	var ax, cK, aY, f, ay, cL, aZ, J, e, S, B, az, a0, a1, a2, a3 int32
	var K, a4, a5, aA, T, U, V, a6, a7, a8, aB, aC, aD, a9, ba, h int32
	var i, j, k, bb, C, aE, aF, bc, bd, cM, be, bf, bg, bh, bi, bj int32
	var bk, cN, bl, cO, cP, cQ, cR, cS, bm, cT, cU, aG, af, cV, cW, cX int32
	var cY, cZ, c0, c1, bn, c2, c3, bo, c4, bp, c5, c6, c7, c8, c9, da int32
	var db, dc, bq, dd, de, df, dg, dh, br, di, bs, q, dj, r, s, t int32
	var u, v, w, dk, dl, dm, dn, do, dp, D, dq, dr, ds int32
	var dt, aH, du, bt, bu, bv, d, ag, bw, ah, ai, aj, ak, aI, aJ, l int64
	var bx, x int64
	L = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	n = l0
	g = l1
	E = l2
	al = L
	aK = L
	aL = L
	am = L
	aH = 0
h:
	bK = m.G1
	if bK == 2 {
		goto i
	}
	o = L
j:
	bR = m.G1
	if bR == 0 {
		goto k
	}
	W = aK
	p = aL
l:
	bT = m.G1
	aM = 0
	if base.B2i32(bT == aM)|base.B2i32(o == aM) != 0 {
		goto m
	}
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	X = al
	y = W
	Y = am
	d = aH
p:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
r:
	bZ = m.G1
	if bZ == 0 {
		goto s
	}
	c = Y
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	A = X
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	N = A
x:
	b4 = m.G1
	if N != 0 {
		goto y
	}
	aP = 1
z:
	if aP != 0 {
		goto A
	}
	Z = N
B:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 3) != 0 {
		goto C
	}
	aq = Z
D:
	cc = m.G1
	if cc == 0 {
		q = aq
		goto c
	}
	aQ = aq
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	O = aQ
G:
	cf = m.G1
	if O != 0 {
		goto H
	}
	aR = 1
I:
	if aR != 0 {
		goto J
	}
	aa = O
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(o == 5) != 0 {
		goto L
	}
	as = n
M:
	cn = m.G1
	if cn == 0 {
		goto N
	}
	F = as
	ab = aa
O:
	co = m.G1
	if co == 0 {
		goto P
	}
	ac = y
Q:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(o == 6) != 0 {
		goto R
	}
	P = ab
S:
	cs = m.G1
	if cs == 0 {
		goto T
	}
U:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(o == 7) != 0 {
		goto V
	}
	au = P
W:
	cw = m.G1
	if cw == 0 {
		q = au
		goto c
	}
	G = F
	ad = au
	aT = ac
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	ae = aT
Z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(o == 8) != 0 {
		goto aa
	}
	Q = ad
ab:
	cB = m.G1
	if cB == 0 {
		goto ac
	}
ad:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(o == 9) != 0 {
		goto ae
	}
	aw = Q
af:
	cF = m.G1
	if cF == 0 {
		q = aw
		goto c
	}
	aU = G
	aV = aw
	aW = ae
ag:
	cG = m.G1
	if cG != 0 {
		goto ah
	}
	aX = E
ai:
	H = aU
	R = aV
	I = aX
d:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(o == 10) != 0 {
		goto aj
	}
	ax = R
ak:
	cK = m.G1
	if cK == 0 {
		q = ax
		goto c
	}
	aY = H
	f = ax
	ay = I
al:
	cL = m.G1
	if cL == 0 {
		goto am
	}
	C = aY
	aE = g
	aF = f
	bc = ay
	bd = c
	bx = d
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
ap:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(o == 11) != 0 {
		goto aq
	}
ar:
	dh = m.G1
	if dh == 0 {
		goto as
	}
at:
	br = 1
	di = m.G1
	if di != 0 {
		goto au
	}
	bs = C<<(uint(br)%32) | br
av:
	q = bs
c:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 36
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dt = *(*int64)(unsafe.Add(a, uint32(z)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	n = bD
	g = bJ
	E = bE
	al = bF
	aK = bG
	aL = bH
	am = bI
	aH = dt
	goto h
b:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = w
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(D)+28)) = x
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 36
	m.StepsLeft = b
	return 0
i:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	o = bQ
	goto j
k:
	bS = m.G0
	an = bS - 32
	m.G0 = an
	W = an + 24
	p = an
	goto l
m:
	aN = 1
	m.StepsLeft = b - 1
	Fn660(m, W, n, 0, aN)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == aN {
		r = n
		s = g
		t = al
		u = W
		v = am
		x = aH
		w = 0
		goto b
	}
	goto n
o:
	ao = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ao
	bW = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = bW
	du = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	bt = du * 9
	bu = 32
	if uint64(bu) < uint64(bt) {
		goto ax
	}
	bv = bu
ay:
	X = ao
	y = 0
	Y = p + 24
	d = bv
	goto p
ax:
	bv = bt
	goto ay
q:
	m.StepsLeft = b - 1
	Fn660(m, Y, g, d, 0)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bY = m.G1
	if bY == aO {
		r = n
		s = g
		t = X
		u = y
		v = Y
		x = d
		w = aO
		goto b
	}
	goto r
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	c = b0
	goto t
u:
	if c != 0 {
		aY = n
		f = X
		ay = y
		goto al
	}
	A = E - 42
	goto v
w:
	switch A {
	case 0:
	default:
		H = n
		R = A
		I = y
		goto d
	case 18, 20:
		aU = n
		aV = A
		aW = y
		goto ag
	case 19:
		aQ = A
		goto E
	case 29:
		F = n
		ab = A
		goto O
	case 34:
		G = n
		ad = A
		aT = y
		goto X
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[13]))
	N = b3
	goto x
y:
	aP = b4
	goto z
A:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 2) != 0 {
		goto az
	}
	ap = N
aA:
	b8 = m.G1
	if b8 == 0 {
		goto aB
	}
aC:
	Z = ap
	goto B
az:
	m.StepsLeft = b - 1
	b6 = Fn10027(m, 25332472, 3)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = n
		s = g
		t = N
		u = y
		v = c
		x = d
		w = 2
		goto b
	}
	ap = b6
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[13])) = ap
	goto aC
C:
	m.StepsLeft = b - 1
	ca = Fn7465(m, n, g, Z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		r = n
		s = g
		t = Z
		u = y
		v = c
		x = d
		w = 3
		goto b
	}
	aq = ca
	goto D
F:
	ce = *(*int32)(unsafe.Add(a, _consts[14]))
	O = ce
	goto G
H:
	aR = cf
	goto I
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(o == 4) != 0 {
		goto aD
	}
	ar = O
aE:
	cj = m.G1
	if cj == 0 {
		goto aF
	}
aG:
	aa = ar
	goto K
aD:
	m.StepsLeft = b - 1
	ch = Fn10027(m, 25333715, 2)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		r = n
		s = g
		t = O
		u = y
		v = c
		x = d
		w = 4
		goto b
	}
	ar = ch
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[14])) = ar
	goto aG
L:
	m.StepsLeft = b - 1
	cl = Fn7465(m, n, g, aa)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		r = n
		s = g
		t = aa
		u = y
		v = c
		x = d
		w = 5
		goto b
	}
	as = cl
	goto M
N:
	if as&-3 != 0 {
		goto aH
	}
	aS = 0
aI:
	q = aS
	goto c
aH:
	aS = 6
	goto aI
P:
	at = *(*int32)(unsafe.Add(a, _consts[15]))
	if at != 0 {
		H = F
		R = ab
		I = at
		goto d
	}
	ac = at
	goto Q
R:
	m.StepsLeft = b - 1
	cq = Fn10027(m, 25333617, 2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		r = F
		s = g
		t = ab
		u = ac
		v = c
		x = d
		w = 6
		goto b
	}
	P = cq
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[15])) = P
	goto U
V:
	m.StepsLeft = b - 1
	cu = Fn7466(m, F, g, P)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		r = F
		s = g
		t = P
		u = ac
		v = c
		x = d
		w = 7
		goto b
	}
	au = cu
	goto W
Y:
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	if av != 0 {
		H = G
		R = ad
		I = av
		goto d
	}
	ae = av
	goto Z
aa:
	m.StepsLeft = b - 1
	cz = Fn10027(m, 25333718, 2)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		r = G
		s = g
		t = ad
		u = ae
		v = c
		x = d
		w = 8
		goto b
	}
	Q = cz
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[16])) = Q
	goto ad
ae:
	m.StepsLeft = b - 1
	cD = Fn7466(m, G, g, Q)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		r = G
		s = g
		t = Q
		u = ae
		v = c
		x = d
		w = 9
		goto b
	}
	aw = cD
	goto af
ah:
	aX = aW
	goto ai
aj:
	m.StepsLeft = b - 1
	cI = Fn7466(m, H, g, I)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		r = H
		s = g
		t = R
		u = I
		v = c
		x = d
		w = 10
		goto b
	}
	ax = cI
	goto ak
am:
	aZ = 999
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f)+24)))
	if J == 0 {
		h = aZ
		i = f
		j = ay
		k = c
		l = d
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	if e == 0 {
		h = aZ
		i = f
		j = e
		k = c
		l = d
		goto a
	}
	S = base.I32_extend16_s(J)
	B = base.I32_extend16_s(e)
	if base.B2i32(J != 65533)&base.B2i32(J != 3) == 0 {
		goto aJ
	}
	if base.B2i32(e != 65533)&base.B2i32(e != 3) == 0 {
		goto aK
	}
	if base.B2i32(J != 65535)&base.B2i32(J != 1) == 0 {
		goto aL
	}
	if 0 < S {
		goto aM
	}
	K = -1
aN:
	if e == 1 {
		h = K
		i = f
		j = e
		k = c
		l = d
		goto a
	}
	if e == 65535 {
		h = K
		i = f
		j = e
		k = c
		l = d
		goto a
	}
	if S <= 0 {
		goto e
	}
	if 0 < B {
		goto e
	}
	h = 1
	i = f
	j = e
	k = c
	l = d
a:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 16
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 24
	if h == 999 {
		goto aO
	}
	C = h
	aE = E - 42
	aF = i
	bc = j
	bd = k
	bx = l
	goto an
aJ:
	if base.B2i32(e != 65533)&base.B2i32(e != 3) != 0 {
		goto aP
	}
	az = S - B
aQ:
	if 0 < az {
		h = 1
		i = f
		j = e
		k = c
		l = d
		goto a
	}
	if az != 0 {
		goto aR
	}
	a0 = 0
aS:
	h = a0
	i = f
	j = e
	k = c
	l = d
	goto a
aP:
	az = S
	goto aQ
aR:
	a0 = -1
	goto aS
aK:
	if B < 0 {
		goto aT
	}
	a1 = -1
aU:
	h = a1
	i = f
	j = e
	k = c
	l = d
	goto a
aT:
	a1 = 1
	goto aU
aL:
	a2 = 0
	if e == 1 {
		h = a2
		i = f
		j = e
		k = c
		l = d
		goto a
	}
	if e == 65535 {
		h = a2
		i = f
		j = e
		k = c
		l = d
		goto a
	}
	if 0 < B {
		goto aV
	}
	a3 = 1
aW:
	h = a3
	i = f
	j = e
	k = c
	l = d
	goto a
aV:
	a3 = -1
	goto aW
aM:
	K = 1
	goto aN
e:
	if 0 < S {
		goto aX
	}
	if !(B <= 0) {
		h = -1
		i = f
		j = e
		k = c
		l = d
		goto a
	}
aX:
	ag = *(*int64)(unsafe.Add(a, uint32(f)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if bw < ag {
		h = K
		i = f
		j = e
		k = c
		l = ag
		goto a
	}
	if ag < bw {
		goto aY
	}
	ah = *(*int64)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if uint64(ah) < uint64(ai) {
		goto aZ
	}
	aj = ai
a0:
	if aj == 0 {
		aB = f
		aC = e
		aD = c
		aJ = aj
		goto f
	}
	a5 = 28
	aA = c + a5
	T = f + a5
	ak = aj
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(aA)))
	if uint32(V) < uint32(U) {
		h = K
		i = T
		j = U
		k = V
		l = ak
		goto a
	}
	if uint32(V) <= uint32(U) {
		goto a2
	}
	if 0 < B {
		goto a3
	}
	a8 = 1
a4:
	h = a8
	i = T
	j = U
	k = V
	l = ak
	goto a
aY:
	if B <= 0 {
		goto a5
	}
	a4 = -1
a6:
	h = a4
	i = f
	j = e
	k = c
	l = ag
	goto a
a5:
	a4 = 1
	goto a6
f:
	if uint64(ai) <= uint64(ah) {
		goto a7
	}
	if 0 < B {
		goto a8
	}
	ba = 1
a9:
	h = ba
	i = aB
	j = aC
	k = aD
	l = aJ
	goto a
aZ:
	aj = ah
	goto a0
a2:
	a6 = 4
	a7 = T + a6
	aI = ak - 1
	if aI == 0 {
		aB = a7
		aC = U
		aD = V
		aJ = aI
		goto f
	}
	aA = aA + a6
	T = a7
	ak = aI
	goto a1
a3:
	a8 = -1
	goto a4
a7:
	if uint64(ai) < uint64(ah) {
		goto ba
	}
	a9 = 0
bb:
	h = a9
	i = aB
	j = aC
	k = aD
	l = aJ
	goto a
ba:
	a9 = K
	goto bb
a8:
	ba = -1
	goto a9
aO:
	if E == 42 {
		goto bc
	}
	bb = 0
bd:
	q = bb
	goto c
bc:
	bb = 2
	goto bd
ao:
	switch aE {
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
	q = C >> 31 & 6
	goto c
bi:
	bj = 0
	if C <= bj {
		goto bj
	}
	bk = bj
bk:
	q = bk
	goto c
bg:
	bh = 0
	if bh < C {
		goto bl
	}
	bi = bh
bm:
	q = bi
	goto c
bh:
	bf = 0
	if bf <= C {
		goto bn
	}
	bg = bf
bo:
	q = bg
	goto c
bf:
	if C != 0 {
		goto bp
	}
	be = 6
bq:
	q = be
	goto c
bp:
	be = 0
	goto bq
bn:
	bg = 6
	goto bo
bl:
	bi = 6
	goto bm
bj:
	bk = 6
	goto bk
aq:
	bl = 0
	cO = m.G1
	if cO == 2 {
		goto br
	}
	aG = 25365466
	af = bl
bs:
	cV = m.G1
	if cV == 2 {
		goto bt
	}
	bn = bl
bu:
	c2 = m.G1
	if c2 == 0 {
		goto bv
	}
bw:
	c4 = m.G1
	bp = 0
	if base.B2i32(c4 == bp)|base.B2i32(bn == bp) != 0 {
		goto bx
	}
by:
	c6 = m.G1
	if c6 == 0 {
		goto bz
	}
bA:
	dg = m.G1
	if dg == 1 {
		r = C
		s = aE
		t = aF
		u = bc
		v = bd
		x = bx
		w = 11
		goto b
	}
	goto ar
br:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	cU = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aG = cT
	af = cU
	goto bs
bB:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = aG
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = af
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	goto bA
bt:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bn = c1
	goto bu
bv:
	c3 = m.G0
	bo = c3 - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = af
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5127(m, aG, af)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto bB
	}
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	bs = aF
	goto av
aw:
	m.G0 = p + 32
	m.StepsLeft = b
	return q
}
func Fn842(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, b, B, r, s int32
	var t, ar, as, at, au, av, aw, ax, u, ay, az, v, aA, aB, C, l int32
	var h, aC, D, E, w, aD, aE, x, aF, F, y, z, aG, G, H, n int32
	var I, c, J, aH, aI, aJ, o, aK, K, aL, aM, L, aN, N, aO, aP int32
	var p, e, O, aQ, P, Q, aR, R, aS, S, A, aT, T, aU, U, aV int32
	var i, q, V, j, W, aW, aX, X, Y, aY, Z, aZ, aa, ab, a0, ac int32
	var ad, ae, af, ag, a1, a2, a3, a4, a5, a6, k, a7, a8, a9 int32
	f = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	b = l0
	B = f
	r = f
	s = f
	t = f
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	u = f
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	v = B
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	l = v
	h = r
k:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(u == D) != 0 {
		goto l
	}
	x = l
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	y = x
	z = s
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	H = h
	n = t
q:
	I = y
	c = H
	J = z
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aH = m.G1
	if aH == 0 {
		goto s
	}
	o = I
t:
	aK = m.G1
	if o != 0 {
		goto u
	}
	K = 1
v:
	if K == 0 {
		goto b
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	N = o
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	X = c
A:
	Y = X
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
D:
	Z = Y
E:
	aZ = m.G1
	if aZ != 0 {
		goto F
	}
	aa = 1
G:
	ab = aa
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = am
	B = aq
	r = an
	s = ao
	t = ap
	goto e
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = d
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto g
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+184))
	v = base.B2i32(az == 0)
	goto i
j:
	if v != 0 {
		Z = r
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aB != 0 {
		goto J
	}
	C = 25371822
K:
	l = C
	h = 0
	goto k
J:
	C = 25349769
	goto K
l:
	E = 1
	w = 0
	m.StepsLeft = d - 1
	aD = Fn834(m, b, l, E, w, w)
	a = m.M
	d = m.StepsLeft
	aE = m.G1
	if aE == E {
		ac = l
		ad = h
		ae = s
		af = t
		ag = w
		goto c
	}
	x = aD
	goto m
n:
	if x == 0 {
		ab = h
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = base.B2i32(F == 0)
	z = F
	goto o
p:
	if y != 0 {
		Y = h
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	H = G
	n = z + G
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = base.B2i32(uint32(aJ+5) < uint32(aI))
	goto t
u:
	K = aK
	goto v
w:
	m.StepsLeft = d - 1
	aM = Fn1788(m, b)
	a = m.M
	d = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		ac = o
		ad = c
		ae = J
		af = n
		ag = L
		goto c
	}
	N = aM
	goto x
y:
	if N != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
z:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = base.I32_extend8_s(p)
	if 0 <= e {
		i = e
		q = c + 1
		goto a
	}
	if p&224 == 192 {
		goto L
	}
	if p&240 == 224 {
		goto M
	}
	if p&248 != 240 {
		j = c
		W = e
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + A
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(e)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + A
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + A
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	i = aV
	q = c + 4
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(i)
	j = q
	W = i
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW + 1
	aX = base.B2i32(j != n)
	if j != n {
		I = aX
		c = j
		J = W
		goto r
	}
	X = j
	goto A
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(e)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = aQ
	q = c + 2
	goto a
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + Q
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = aS
	q = c + 3
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	goto D
F:
	aa = Z
	goto G
I:
	m.StepsLeft = d
	return ab
}
func Fn1086(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ds, dt, du, dv, dw, x, dx, dy, dz, dA, dB, dC, dD, c, n int32
	var bU, bV, ak, bW, G, dE, dF, dG, dH, dI, dJ, dK, e, dL, bX, bY int32
	var aW, aX, s, dM, bZ, al, Y, dN, H, dO, b0, b1, dP, dQ, Z, dR int32
	var aY, b2, b3, b4, dS, am, b5, an, dT, ao, ap, aq, aa, dU, dV, b6 int32
	var dW, aZ, dX, a0, ar, as, b7, a1, dY, I, b8, b9, ca, a2, at, cb int32
	var cc, cd, ce, cf, J, y, t, ab, o, dZ, cg, ch, d0, au, d, d1 int32
	var d2, d3, ci, av, z, d4, aw, cj, a3, d5, ax, d6, d7, d8, d9, ea int32
	var a4, eb, ec, ed, q, ck, cl, ee, ef, eg, eh, ei, ej, ek, cm, el int32
	var cn, ay, a5, co, em, cp, cq, a6, az, en, cr, a7, eo, cs, ep, eq int32
	var a8, er, es, et, eu, ct, cu, K, a9, ev, cv, ew, ba, cw, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, bb, eG, eH, eI, ac, eJ, ad, eK, cx int32
	var eL, cy, cz, bc, bd, u, eM, cA, aA, ae, eN, cB, eO, cC, eP, eQ int32
	var af, eR, be, cD, cE, eS, bf, cF, bg, aB, aC, ag, eT, eU, eV, bh int32
	var eW, bi, aD, cG, bj, eX, L, aE, cH, cI, cJ, cK, A, N, B, C int32
	var eY, bk, aF, eZ, aG, e0, e1, e2, e3, e4, bl, e5, e6, e7, r, cL int32
	var cM, e8, e9, fa, fb, fc, fd, fe, cN, ff, cO, aH, bm, cP, fg, cQ int32
	var cR, bn, aI, fh, cS, bo, fi, cT, fj, fk, bp, fl, fm, fn, fo, cU int32
	var cV, O, bq, fp, cW, fq, br, cX, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, bs, fA, fB, fC, ah, fD, aJ, fE, fF, bt, bu, bv, bw, fG, fH int32
	var cY, cZ, aK, w, p, fI, aL, fJ, fK, c0, c1, P, aM, fL, c2, fM int32
	var fN, fO, c3, aN, fP, c4, c5, fQ, fR, Q, fS, fT, bx, by, c6, fU int32
	var c7, c8, bz, aO, fV, c9, da, db, dc, bA, bB, v, fW, dd, aP, ai int32
	var fX, de, fY, df, fZ, f0, aQ, f1, dg, dh, f2, bC, di, bD, aR, aS int32
	var aj, f3, f4, f5, f6, bE, aT, bF, f7, R, bG, dj, dk, D, S, T int32
	var f8, bH, f9, bI, ga, gb, U, V, W, X, gc, bJ, bK, bL, bM, bN int32
	var gd, ge, aU, gf, gg, gh, dl, bO, bP, bQ, bR, bS, gi, gj, aV, gk int32
	var gl, gm, dm, dn, do, dp, dq, dr, gn, gp, bT, gq, gr, gs, f, g int32
	var h, i, j, k, l, gt, gu, gv, gw, gx, gy, E, gz, gA, gB int32
	var gC, gD, gE, gF, gG int64
	_ = f4
	F = 0
	ds = m.G1
	if ds == 2 {
		goto m
	}
	c = l0
	n = l1
	bU = F
	bV = F
	ak = F
	bW = F
	G = F
n:
	dE = m.G1
	if dE == 2 {
		goto o
	}
	e = F
p:
	dL = m.G1
	if dL == 0 {
		goto q
	}
	aW = bU
	aX = bV
	s = bW
r:
	dM = m.G1
	if dM == 0 {
		goto s
	}
	al = aW
	Y = aX
t:
	dN = m.G1
	if dN == 0 {
		goto u
	}
	H = ak
v:
	dO = m.G1
	b0 = 0
	if base.B2i32(dO == b0)|base.B2i32(e == b0) != 0 {
		goto w
	}
	Z = Y
x:
	dR = m.G1
	if dR == 0 {
		goto y
	}
	b3 = Z
	b4 = H
z:
	dS = m.G1
	if dS == 0 {
		goto A
	}
	ao = al
	ap = b3
	aq = b4
	aa = G
B:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	aZ = aq
D:
	dX = m.G1
	if dX == 0 {
		J = ao
		y = ap
		t = aZ
		ab = s
		o = aa
		goto e
	}
	a0 = ao
	ar = ap
	as = aZ
	b7 = s
	a1 = aa
E:
	dY = m.G1
	if dY == 0 {
		goto F
	}
	cc = a0
	cd = ar
	ce = as
	cf = b7
G:
	J = cc
	y = cd
	t = ce
	ab = cf
	o = a1
e:
	dZ = m.G1
	if dZ == 0 {
		goto H
	}
	au = J
	d = ab
I:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	av = au
	z = y
M:
	d4 = m.G1
	if d4 == 0 {
		goto N
	}
	a3 = av
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto P
	}
	ad = z
Q:
	eK = m.G1
	if eK == 0 {
		goto R
	}
	bc = a3
	bd = ad
	u = t
S:
	eM = m.G1
	if eM == 0 {
		goto T
	}
	aA = bc
	ae = bd
U:
	eN = m.G1
	if aA != 0 {
		goto V
	}
	cB = 1
W:
	if cB != 0 {
		goto X
	}
	cE = ae
Y:
	eS = m.G1
	if eS == 0 {
		goto Z
	}
	aB = aA
	aC = cE
	ag = o
aa:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bh = u
ac:
	eW = m.G1
	if eW == 0 {
		A = aB
		N = aC
		B = bh
		C = ag
		goto f
	}
	bi = aB
	aD = aC
	cG = bh
	bj = ag
ad:
	eX = m.G1
	if eX == 0 {
		goto ae
	}
	cI = bi
	cJ = aD
	cK = cG
af:
	A = cI
	N = cJ
	B = cK
	C = bj
f:
	eY = m.G1
	if eY == 0 {
		goto ag
	}
	aF = N
ah:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
	aJ = A
aj:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	bt = aJ
	bu = aF
	bv = B
	bw = C
j:
	fG = m.G1
	if fG == 0 {
		goto am
	}
	cY = bu
an:
	cZ = bt
	aK = cY
	w = bv
	p = bw
ao:
	fI = m.G1
	if fI != 0 {
		goto ap
	}
	aL = base.B2i32(aK == 0)
aq:
	fJ = m.G1
	if fJ == 0 {
		goto ar
	}
	P = aL
	aM = aK
as:
	fL = m.G1
	if P != 0 {
		goto at
	}
	c2 = 1
au:
	if c2 != 0 {
		goto av
	}
	aN = aM
aw:
	fP = m.G1
	if fP == 0 {
		goto ax
	}
	bA = P
	bB = aN
	v = w
ay:
	fW = m.G1
	if fW == 0 {
		goto az
	}
	aP = bA
	ai = bB
aA:
	fX = m.G1
	if aP != 0 {
		goto aB
	}
	de = 1
aC:
	if de != 0 {
		goto aD
	}
	dh = ai
aE:
	f2 = m.G1
	if f2 == 0 {
		goto aF
	}
	aR = aP
	aS = dh
	aj = p
aG:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 10) != 0 {
		goto aH
	}
aI:
	f6 = m.G1
	if f6 == 0 {
		D = aR
		S = aS
		T = aj
		goto g
	}
	bE = aR
	aT = aS
	bF = aj
aJ:
	f7 = m.G1
	if f7 == 0 {
		goto aK
	}
	dj = bE
	dk = aT
aL:
	D = dj
	S = dk
	T = bF
g:
	f8 = m.G1
	if f8 == 0 {
		goto aM
	}
	bI = S
aN:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(e == 11) != 0 {
		goto aO
	}
aP:
	U = D
	V = bI
	W = v
	X = T
b:
	gc = m.G1
	if gc == 0 {
		goto aQ
	}
	bJ = U
	bK = V
	bL = W
	bM = d
	bN = X
aR:
	gd = m.G1
	if gd == 0 {
		goto aS
	}
	aU = c
aT:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(e == 12) != 0 {
		goto aU
	}
aV:
	gh = m.G1
	if gh == 0 {
		goto aW
	}
	dl = aU
	bO = bJ
	bP = bK
	bQ = bL
	bR = bM
	bS = bN
aX:
	gi = m.G1
	if gi == 0 {
		goto aY
	}
	aV = dl
aZ:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
a1:
	gm = m.G1
	if gm == 0 {
		goto a2
	}
	dm = aV
	dn = bO
	do = bP
	dp = bQ
	dq = bR
	dr = bS
a3:
	gn = m.G1
	if gn == 0 {
		goto a4
	}
	bT = dm
a5:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(e == 14) != 0 {
		goto a6
	}
a7:
	gs = m.G1
	if gs == 0 {
		goto a8
	}
	m.StepsLeft = b
	return
m:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 28
	dw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = dx
	n = dD
	bU = dy
	bV = dz
	ak = dA
	bW = dB
	G = dC
	goto n
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = l
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = k
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 28
	m.StepsLeft = b
	return
o:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	e = dK
	goto p
q:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bY = bX + 13
	aW = base.B2i32(4096 <= uint32(bY))
	aX = bY
	s = bX
	goto r
s:
	if aW != 0 {
		bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
		al = base.B2i32(bZ == 0)
		Y = bZ
		goto t
	}
	J = s
	y = aX
	t = ak
	ab = s
	o = G
	goto e
u:
	if al != 0 {
		b3 = Y
		b4 = ak
		goto z
	}
	H = c + 56
	goto v
w:
	b1 = 1
	m.StepsLeft = b - 1
	dP = Fn12712(m, H, b1, s, Y)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == b1 {
		f = c
		g = al
		h = Y
		i = H
		j = s
		k = G
		l = 0
		goto a
	}
	Z = dP
	goto x
y:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	b2 = base.B2i32(uint32(Z) < uint32(aY))
	if uint32(Z) < uint32(aY) {
		a0 = aY
		ar = Z
		as = H
		b7 = b2
		a1 = G
		goto E
	}
	J = 0
	y = 13
	t = H
	ab = b2
	o = G
	goto e
A:
	am = 0
	b5 = 13
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dT = base.B2i32(an == am)
	if an == am {
		J = am
		y = b5
		t = an
		ab = s
		o = dT
		goto e
	}
	ao = am
	ap = b5
	aq = an
	aa = c + 56
	goto B
C:
	m.StepsLeft = b - 1
	dV = Fn9599(m, aq, aa, s)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dW = m.G1
	if dW == b6 {
		f = c
		g = ao
		h = ap
		i = aq
		j = s
		k = aa
		l = b6
		goto a
	}
	aZ = dV
	goto D
F:
	I = a0 - ar
	b8 = 0
	b9 = base.B2i32(I == b8)
	if b9 == b8 {
		goto a9
	}
	a2 = b9
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	at = I + 13
	cb = base.B2i32(4096 <= uint32(at))
	if 4096 <= uint32(at) {
		bJ = I
		bK = at
		bL = cb
		bM = a2
		bN = a1
		goto aR
	}
	cc = I
	cd = at
	ce = cb
	cf = a2
	goto G
a9:
	ca = ar + as
	base.MemoryCopy(m, as, ca, I)
	a2 = ca
	goto ba
H:
	cg = c + 56
	ch = cg + J
	gC = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(ch)+5)) = gC
	gD = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(ch))) = gD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = d0
	d = cg
	goto I
J:
	m.StepsLeft = b - 1
	Fn1083(m, c, au)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		f = c
		g = au
		h = y
		i = t
		j = d
		k = o
		l = 2
		goto a
	}
	goto K
L:
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	av = base.B2i32(ci&8192 == 0)
	z = ci
	goto M
N:
	if av != 0 {
		bt = av
		bu = z
		bv = t
		bw = o
		goto j
	}
	aw = 12288
	cj = base.B2i32(z&aw == aw)
	if z&aw == aw {
		bt = cj
		bu = z
		bv = t
		bw = o
		goto j
	}
	a3 = cj
	goto O
P:
	ax = 0
	d6 = m.G1
	if d6 == 2 {
		goto bb
	}
	q = n
	ck = ax
	cl = ax
bc:
	ee = m.G1
	if ee == 2 {
		goto bd
	}
	cm = ax
be:
	el = m.G1
	if el == 0 {
		goto bf
	}
	ay = ck
	a5 = cl
	co = ax
bg:
	em = m.G1
	if em == 0 {
		goto bh
	}
	a6 = ay
	az = a5
bi:
	en = m.G1
	if az != 0 {
		goto bj
	}
	cr = 1
bk:
	a7 = 0
	eo = m.G1
	if base.B2i32(eo == a7)|base.B2i32(cm == a7) != 0 {
		goto bl
	}
	cs = a7
bm:
	if cs != 0 {
		goto bn
	}
	a8 = a6
bo:
	er = m.G1
	if er == 0 {
		goto bp
	}
	ct = a8
	cu = az
bq:
	K = ct
	a9 = cu
br:
	ev = m.G1
	if ev == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eJ = m.G1
	if eJ == 1 {
		f = c
		g = a3
		h = z
		i = t
		j = d
		k = o
		l = 3
		goto a
	}
	ad = ac
	goto Q
bb:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 12
	ea = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(a4)))
	ec = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	q = eb
	ck = ec
	cl = ed
	goto bc
bt:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = q
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = az
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	ac = 0
	goto c
bd:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	cm = ek
	goto be
bf:
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = cn
	a5 = -17
	co = base.B2i32(uint32(cn&532676608) < 12582912)
	goto bg
bh:
	if co != 0 {
		K = ay
		a9 = a5
		goto br
	}
	cp = 127
	cq = int32(uint32(ay)>>22) & cp
	a6 = cq
	az = base.B2i32(cq != cp)
	goto bi
bj:
	cr = en
	goto bk
bl:
	cs = cr
	goto bm
bn:
	m.StepsLeft = b - 1
	ep = Fn4623(m, q)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bt
	}
	a8 = ep
	goto bo
bp:
	m.StepsLeft = b - 1
	es = Fn4630(m, a8)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(es+12)))
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	ct = eu
	cu = -16 - et
	goto bq
bs:
	if K&8192 == 0 {
		goto bu
	}
	if K&1073745920 != 0 {
		goto bv
	}
	ez = *(*int32)(unsafe.Add(a, uint32(q+20)))
	ac = ez
	goto c
bu:
	if q == 0 {
		goto h
	}
	if q&3 != 0 {
		goto h
	}
	if K&31 != 26 {
		goto h
	}
	if K&118810 == 53274 {
		goto h
	}
	if K&131072 != 0 {
		goto bw
	}
	cv = 1610612736
bx:
	ba = cv
by:
	cw = 66584576
	if ba&cw != cw {
		goto bz
	}
	m.StepsLeft = b - 1
	ex = Fn5660(m, q)
	a = m.M
	b = m.StepsLeft
	ac = ex + a9
	goto c
h:
	ew = *(*int32)(unsafe.Add(a, uint32(q+8)))
	ba = ew
	goto by
bw:
	cv = 1879048193
	goto bx
bz:
	ac = a9 + (int32(uint32(ba)>>17)&508 + 12)
	goto c
bv:
	ey = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ac = ey
	goto c
R:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eL = base.B2i32(ad == cx)
	if ad == cx {
		cZ = eL
		aK = ad
		w = t
		p = o
		goto ao
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cz = cy + 13
	bc = base.B2i32(4096 <= uint32(cz))
	bd = cz
	u = cy
	goto S
T:
	if bc != 0 {
		cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aA = base.B2i32(cA == 0)
		ae = cA
		goto U
	}
	A = u
	N = bd
	B = u
	C = o
	goto f
V:
	cB = eN
	goto W
X:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 4) != 0 {
		goto bA
	}
	af = ae
bB:
	eR = m.G1
	if eR == 0 {
		goto bC
	}
	cE = af
	goto Y
bA:
	cC = 1
	m.StepsLeft = b - 1
	eP = Fn12712(m, d, cC, u, ae)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == cC {
		f = c
		g = aA
		h = ae
		i = u
		j = d
		k = o
		l = 4
		goto a
	}
	af = eP
	goto bB
bC:
	be = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cD = base.B2i32(uint32(af) < uint32(be))
	if uint32(af) < uint32(be) {
		bi = be
		aD = af
		cG = cD
		bj = o
		goto ad
	}
	A = 0
	N = 13
	B = cD
	C = o
	goto f
Z:
	bf = 0
	cF = 13
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bg == bf {
		A = bf
		N = cF
		B = u
		C = bg
		goto f
	}
	aB = bf
	aC = cF
	ag = bg
	goto aa
ab:
	m.StepsLeft = b - 1
	eU = Fn9599(m, ag, d, u)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = c
		g = aB
		h = aC
		i = u
		j = d
		k = ag
		l = 5
		goto a
	}
	bh = eU
	goto ac
ae:
	L = bi - aD
	if L != 0 {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = L
	aE = L + 13
	cH = base.B2i32(4096 <= uint32(aE))
	if 4096 <= uint32(aE) {
		dl = c
		bO = L
		bP = aE
		bQ = cH
		bR = d
		bS = bj
		goto aX
	}
	cI = L
	cJ = aE
	cK = cH
	goto af
bD:
	base.MemoryCopy(m, d, aD+d, L)
	goto bE
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	bk = A + d
	gE = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(bk)+5)) = gE
	gF = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(bk))) = gF
	aF = bk
	goto ah
ai:
	aG = 0
	e0 = m.G1
	if e0 == 2 {
		goto bF
	}
	r = n
	cL = aG
	cM = aG
bG:
	e8 = m.G1
	if e8 == 2 {
		goto bH
	}
	cN = aG
bI:
	ff = m.G1
	if ff == 0 {
		goto bJ
	}
	aH = cL
	bm = cM
	cP = aG
bK:
	fg = m.G1
	if fg == 0 {
		goto bL
	}
	bn = aH
	aI = bm
bM:
	fh = m.G1
	if aI != 0 {
		goto bN
	}
	cS = 1
bO:
	bo = 0
	fi = m.G1
	if base.B2i32(fi == bo)|base.B2i32(cN == bo) != 0 {
		goto bP
	}
	cT = bo
bQ:
	if cT != 0 {
		goto bR
	}
	bp = bn
bS:
	fl = m.G1
	if fl == 0 {
		goto bT
	}
	cU = bp
	cV = aI
bU:
	O = cU
	bq = cV
bV:
	fp = m.G1
	if fp == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fD = m.G1
	if fD == 1 {
		f = c
		g = A
		h = aF
		i = B
		j = d
		k = C
		l = 6
		goto a
	}
	aJ = ah
	goto aj
bF:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	r = e5
	cL = e6
	cM = e7
	goto bG
bX:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = r
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aI
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	ah = 0
	goto d
bH:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	cN = fe
	goto bI
bJ:
	cO = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = cO
	bm = -17
	cP = base.B2i32(uint32(cO&532676608) < 12582912)
	goto bK
bL:
	if cP != 0 {
		O = aH
		bq = bm
		goto bV
	}
	cQ = 127
	cR = int32(uint32(aH)>>22) & cQ
	bn = cR
	aI = base.B2i32(cR != cQ)
	goto bM
bN:
	cS = fh
	goto bO
bP:
	cT = cS
	goto bQ
bR:
	m.StepsLeft = b - 1
	fj = Fn4623(m, r)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bX
	}
	bp = fj
	goto bS
bT:
	m.StepsLeft = b - 1
	fm = Fn4630(m, bp)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(fm+12)))
	fo = *(*int32)(unsafe.Add(a, uint32(r)))
	cU = fo
	cV = -16 - fn
	goto bU
bW:
	if O&8192 == 0 {
		goto bY
	}
	if O&1073745920 != 0 {
		goto bZ
	}
	ft = *(*int32)(unsafe.Add(a, uint32(r+20)))
	ah = ft
	goto d
bY:
	if r == 0 {
		goto i
	}
	if r&3 != 0 {
		goto i
	}
	if O&31 != 26 {
		goto i
	}
	if O&118810 == 53274 {
		goto i
	}
	if O&131072 != 0 {
		goto b0
	}
	cW = 1610612736
b1:
	br = cW
b2:
	cX = 66584576
	if br&cX != cX {
		goto b3
	}
	m.StepsLeft = b - 1
	fr = Fn5660(m, r)
	a = m.M
	b = m.StepsLeft
	ah = fr + bq
	goto d
i:
	fq = *(*int32)(unsafe.Add(a, uint32(r+8)))
	br = fq
	goto b2
b0:
	cW = 1879048193
	goto b1
b3:
	ah = bq + (int32(uint32(br)>>17)&508 + 12)
	goto d
bZ:
	fs = *(*int32)(unsafe.Add(a, uint32(r+12)))
	ah = fs
	goto d
ak:
	m.StepsLeft = b - 1
	Fn1083(m, c, aJ)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		f = c
		g = aJ
		h = aF
		i = B
		j = d
		k = C
		l = 7
		goto a
	}
	goto al
am:
	fH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = fH
	goto an
ap:
	aL = cZ
	goto aq
ar:
	if aL != 0 {
		U = aL
		V = aK
		W = w
		X = p
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	c0 = 127
	c1 = int32(uint32(fK)>>22) & c0
	P = base.B2i32(c1 != c0)
	aM = c1
	goto as
at:
	c2 = fL
	goto au
av:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 8) != 0 {
		goto b4
	}
	c3 = aM
b5:
	aN = c3
	goto aw
b4:
	m.StepsLeft = b - 1
	fN = Fn4623(m, n)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		f = c
		g = P
		h = aM
		i = w
		j = d
		k = p
		l = 8
		goto a
	}
	c3 = fN
	goto b5
ax:
	c4 = 0
	if aN < c4 {
		Q = c4
		goto k
	}
	c5 = aN & 16777215
	fQ = *(*int32)(unsafe.Add(a, _consts[21]))
	if fQ <= c5 {
		Q = 0
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c5<<4)+uint32(_consts[22])))
	Q = fR
k:
	fS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if fS != 1 {
		U = P
		V = Q
		W = w
		X = p
		goto b
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(Q+71))))
	if fT&1 != 0 {
		U = P
		V = Q
		W = w
		X = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	by = bx & 3145728
	if by == 1048576 {
		goto l
	}
	if by != 0 {
		U = bx
		V = by
		W = w
		X = p
		goto b
	}
	c6 = n + 16
	if bx&8192 != 0 {
		goto b6
	}
	c7 = c6
b7:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if c8 <= 0 {
		goto l
	}
	bz = c8
	aO = c7
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = int32(*(*int8)(unsafe.Add(a, uint32(aO))))
	if fV < 0 {
		U = bz
		V = aO
		W = w
		X = p
		goto b
	}
	c9 = 1
	da = bz - c9
	if da != 0 {
		bz = da
		aO = aO + c9
		goto b8
	}
l:
	db = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dc = db + 10
	bA = base.B2i32(4096 <= uint32(dc))
	bB = dc
	v = db
	goto ay
b6:
	fU = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = fU
	goto b7
az:
	if bA != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
		aP = base.B2i32(dd == 0)
		ai = dd
		goto aA
	}
	D = v
	S = bB
	T = p
	goto g
aB:
	de = fX
	goto aC
aD:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 9) != 0 {
		goto b9
	}
	aQ = ai
ca:
	f1 = m.G1
	if f1 == 0 {
		goto cb
	}
	dh = aQ
	goto aE
b9:
	df = 1
	m.StepsLeft = b - 1
	fZ = Fn12712(m, d, df, v, ai)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == df {
		f = c
		g = aP
		h = ai
		i = v
		j = d
		k = p
		l = 9
		goto a
	}
	aQ = fZ
	goto ca
cb:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if uint32(aQ) < uint32(dg) {
		bE = dg
		aT = aQ
		bF = p
		goto aJ
	}
	D = 0
	S = 10
	T = p
	goto g
aF:
	bC = 0
	di = 10
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bD == bC {
		D = bC
		S = di
		T = bD
		goto g
	}
	aR = bC
	aS = di
	aj = bD
	goto aG
aH:
	m.StepsLeft = b - 1
	f4 = Fn9599(m, aj, d, v)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		f = c
		g = aR
		h = aS
		i = v
		j = d
		k = aj
		l = 10
		goto a
	}
	goto aI
aK:
	R = bE - aT
	if R != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	bG = R + 10
	if 4096 <= uint32(bG) {
		dm = c
		dn = R
		do = bG
		dp = v
		dq = d
		dr = bF
		goto a3
	}
	dj = R
	dk = bG
	goto aL
cc:
	base.MemoryCopy(m, d, aT+d, R)
	goto cd
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = S
	bH = D + d
	f9 = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+8)) = uint16(f9)
	gG = *(*int64)(unsafe.Add(a, _consts[24]))
	*(*int64)(unsafe.Add(a, uint32(bH))) = gG
	bI = bH
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1088(m, c, n)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = c
		g = D
		h = bI
		i = v
		j = d
		k = T
		l = 11
		goto a
	}
	goto aP
aQ:
	m.StepsLeft = b
	return
aS:
	ge = *(*int32)(unsafe.Add(a, _consts[25]))
	aU = ge
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5099(m, aU, 25219207, 0)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		f = aU
		g = bJ
		h = bK
		i = bL
		j = bM
		k = bN
		l = 12
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	gj = *(*int32)(unsafe.Add(a, _consts[25]))
	aV = gj
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5099(m, aV, 25219207, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		f = aV
		g = bO
		h = bP
		i = bQ
		j = bR
		k = bS
		l = 13
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	gp = *(*int32)(unsafe.Add(a, _consts[25]))
	bT = gp
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5099(m, bT, 25219207, 0)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		f = bT
		g = dn
		h = do
		i = dp
		j = dq
		k = dr
		l = 14
		goto a
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ci = *(*int32)(unsafe.Add(a, uint32((ch^G)&255<<2)+uint32(_consts[26])))
	R = ci ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	ck = *(*int32)(unsafe.Add(a, uint32((cj^R)&255<<(uint(a4)%32))+uint32(_consts[26])))
	S = ck ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cm = *(*int32)(unsafe.Add(a, uint32((cl^S)&255<<2)+uint32(_consts[26])))
	T = cm ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	co = *(*int32)(unsafe.Add(a, uint32((cn^T)&255<<2)+uint32(_consts[26])))
	U = co ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^U)&255<<2)+uint32(_consts[26])))
	V = cq ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cs = *(*int32)(unsafe.Add(a, uint32((cr^V)&255<<2)+uint32(_consts[26])))
	W = cs ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cu = *(*int32)(unsafe.Add(a, uint32((ct^W)&255<<2)+uint32(_consts[26])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32((a5^z)&255<<2)+uint32(_consts[26])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32((a7^H)&255<<(uint(I)%32))+uint32(_consts[26])))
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
	ba = *(*int32)(unsafe.Add(a, uint32((a9^J)&255<<2)+uint32(_consts[26])))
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
	bc = *(*int32)(unsafe.Add(a, uint32((bb^K)&255<<2)+uint32(_consts[26])))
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
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[27])))
	v = 14
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[28])))
	w = 6
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[29])))
	x = 255
	y = 2
	bh = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[30])))
	an = be ^ (bf ^ (bg ^ bh))
	bi = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bi ^ al
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[27])))
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[28])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[29])))
	bm = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[30])))
	ao = bj ^ (bk ^ (bl ^ bm))
	bn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bn ^ ak
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[27])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[28])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[29])))
	br = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[30])))
	ap = bo ^ (bp ^ (bq ^ br))
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bs ^ ai
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[27])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[28])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[29])))
	bw = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[30])))
	aq = bt ^ (bu ^ (bv ^ bw))
	bx = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = bx ^ aj
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[27])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[28])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[29])))
	bB = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[30])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[26])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[26])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[26])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[26])))
	aD = bF ^ (bK ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[26])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[26])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[26])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[26])))
	aH = bE ^ (bO ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[26])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[26])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[26])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[26])))
	aL = bD ^ (bS ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[26])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[26])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[26])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[26])))
	aP = bC ^ (bW ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[26])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[26])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[26])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[26])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32((b1^P)&k<<(uint(j)%32))+uint32(_consts[26])))
	g = 8
	aU = b2 ^ int32(uint32(P)>>(uint(g)%32))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b4 = *(*int32)(unsafe.Add(a, uint32((b3^aU)&k<<(uint(j)%32))+uint32(_consts[26])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	b6 = *(*int32)(unsafe.Add(a, uint32((b5^aV)&k<<(uint(j)%32))+uint32(_consts[26])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b8 = *(*int32)(unsafe.Add(a, uint32((b7^aW)&k<<(uint(j)%32))+uint32(_consts[26])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	ca = *(*int32)(unsafe.Add(a, uint32((b9^aX)&k<<(uint(j)%32))+uint32(_consts[26])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cc = *(*int32)(unsafe.Add(a, uint32((cb^aY)&k<<(uint(j)%32))+uint32(_consts[26])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	ce = *(*int32)(unsafe.Add(a, uint32((cd^aZ)&k<<(uint(j)%32))+uint32(_consts[26])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ ce
	a1 = 7
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	cg = *(*int32)(unsafe.Add(a, uint32((cf^a0)&k<<(uint(j)%32))+uint32(_consts[26])))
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
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, cg, ch, ci, cj, ck, x, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var c, f, e, t, bp, a3, a4, bq, w, cu, cv, cw, cx, cy, cz, cA int32
	var h, cB, br, bs, a5, u, cC, an, cD, bt, cE, cF, bu, cG, bv, cH int32
	var cI, cJ, J, U, ao, cK, cL, bw, cM, ap, cN, aq, cO, cP, cQ, ar int32
	var as, r, cR, cS, cT, a6, cU, bx, at, a7, cV, by, K, cW, bz, a8 int32
	var au, cX, av, cY, a9, bA, cZ, c0, L, aw, N, c1, c2, c3, V, c4 int32
	var W, X, D, c5, c6, c7, ax, ay, az, c8, c9, da, Y, db, bB, bC int32
	var bD, bE, g, v, dc, Z, aA, dd, de, s, df, dg, aa, dh, aB, bF int32
	var di, dj, dk, ab, d, ba, dl, ac, aC, dm, dn, do, y, ad, dp, dq int32
	var dr, bb, ds, bG, dt, du, aD, dv, bH, aE, bI, aF, aG, bc, dw, dx int32
	var dy, z, O, aH, dz, aI, dA, bJ, aJ, C, dB, bK, dC, dD, dE, dF int32
	var aK, dG, dH, aL, dI, dJ, dK, bL, bd, dL, E, dM, dN, dO, dP, dQ int32
	var F, dR, dS, dT, dU, dV, dW, dX, ae, aM, bM, bN, bO, bP, bQ, dY int32
	var dZ, d0, d1, d2, d3, d4, bR, d5, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var be, aN, bf, af, d6, d7, b0, d8, b1, aO, d9, ea, aP, eb, b2, ec int32
	var ed, bg, ee, ef, b3, b4, aQ, b5, eg, bh, eh, ei, ej, ek, el, em int32
	var en, G, eo, ep, eq, er, es, aR, b6, aS, bi, et, eu, bj, bk, bl int32
	var ev, bm, b7, ew, b8, aT, aU, bn, ex, ey, b9, aV, ez, eA, eB, aW int32
	var eC, aX, ag, aY, ah, eD, A, eE, P, eF, H, eG, aZ, eH, eI, eJ int32
	var a0, a1, a2, bo, eK, ca, eL, Q, R, ai, aj, S, ak, al, eM, eN int32
	var eO, cb, cc, eP, eQ, eR, T, eS, i, j, k, l, n, o, p, q int32
	var eT, eU, eV, eW, eX, eY, B, eZ, e0, e1 int32
	var e2, cd, am, e3, ce, e4, e5, cf, e6, e7, e8 int64
	I = 0
	cg = m.G1
	if cg == 2 {
		goto m
	}
	c = l0
	f = l1
	e = l2
	t = l3
	bp = I
	a3 = I
	a4 = I
	bq = I
	w = I
n:
	cu = m.G1
	if cu == 2 {
		goto o
	}
	h = I
p:
	cB = m.G1
	if cB == 0 {
		goto q
	}
	a5 = bp
	u = bq
r:
	cC = m.G1
	if cC == 0 {
		goto s
	}
	an = a3
t:
	cD = m.G1
	bt = 0
	if base.B2i32(cD == bt)|base.B2i32(h == bt) != 0 {
		goto u
	}
v:
	cF = m.G1
	if cF == 0 {
		T = an
		goto b
	}
	bu = an
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	J = a5
	U = bu
	ao = a4
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
	ap = ao
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	ar = J
	as = U
	r = ap
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	a6 = ar
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	at = a6
	a7 = as
G:
	cV = m.G1
	if cV == 0 {
		goto H
	}
	L = at
	aw = a7
	N = w
I:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	V = aw
K:
	c4 = m.G1
	if c4 == 0 {
		goto L
	}
	W = L
	X = V
	D = N
c:
	c5 = m.G1
	if c5 == 0 {
		goto M
	}
	ax = W
	ay = X
	az = r
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	Y = az
P:
	db = m.G1
	if db == 0 {
		goto Q
	}
	bC = ax
R:
	bD = bC
	bE = ay
	g = Y
	v = D
S:
	dc = m.G1
	if dc == 0 {
		goto T
	}
	ab = t
	d = bD
	ba = bE
U:
	dl = m.G1
	if dl == 0 {
		goto V
	}
	ac = f
	aC = ba
W:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	do = m.G1
	if do == 0 {
		aX = ac
		ag = e
		aY = ab
		ah = aC
		goto e
	}
	y = ac
	ad = aC
Z:
	dp = m.G1
	if dp == 0 {
		goto aa
	}
	bb = ab
ab:
	ds = m.G1
	if ds == 0 {
		goto ac
	}
	aD = bb
ad:
	dv = m.G1
	if dv == 0 {
		goto ae
	}
	aF = y
	aG = aD
	bc = ad
af:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 6) != 0 {
		goto ag
	}
ah:
	dy = m.G1
	if dy == 0 {
		goto ai
	}
	z = aF
	O = aG
	aH = bc
aj:
	dz = m.G1
	if dz != 0 {
		goto ak
	}
	aI = base.B2i32(aH == 0)
al:
	dA = m.G1
	if dA == 0 {
		goto am
	}
	aJ = aI
	C = aH
an:
	dB = m.G1
	if aJ != 0 {
		goto ao
	}
	bK = 1
ap:
	if bK != 0 {
		goto aq
	}
ar:
	dE = m.G1
	if dE == 0 {
		goto as
	}
	aK = aJ
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
	aL = aK
av:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 8) != 0 {
		goto aw
	}
	bL = aL
ax:
	bd = bL
ay:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
aA:
	es = m.G1
	if es == 0 {
		goto aB
	}
	aS = z
	bi = bd
aC:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(h == 10) != 0 {
		goto aD
	}
aE:
	bj = aS
	bk = bi
	bl = C
h:
	ev = m.G1
	if ev == 0 {
		goto aF
	}
	b8 = bj
	aT = bk
	aU = O
	bn = bl
aG:
	ex = m.G1
	if ex == 0 {
		goto aH
	}
	aV = b8
aI:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 11) != 0 {
		goto aJ
	}
	aW = bn
aK:
	eC = m.G1
	if eC == 0 {
		goto aL
	}
	aX = aV
	ag = aT
	aY = aU
	ah = aW
e:
	eD = m.G1
	if eD == 0 {
		goto aM
	}
	a0 = aX
	a1 = aY
	a2 = d
	bo = g
aN:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(h == 12) != 0 {
		goto aO
	}
aP:
	Q = a0
	R = ag
	ai = a1
	aj = a2
	S = ah
	ak = bo
	al = v
d:
	eM = m.G1
	eN = m.G1
	if eN != 0 {
		goto aQ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(c)+228))
	e8 = *(*int64)(unsafe.Add(a, uint32(eO)+16))
	cb = base.B2i32(e8 != 0)
aR:
	if cb != 0 {
		goto aS
	}
	cc = 1
aT:
	if cc != 0 {
		goto aU
	}
aV:
	eR = m.G1
	if eR == 0 {
		goto aW
	}
aX:
	T = S
b:
	eS = m.G1
	if eS == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 36
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	co = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(x)+32))
	ct = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = cl
	f = ct
	e = cm
	t = cn
	bp = co
	a3 = cp
	a4 = cq
	bq = cr
	w = cs
	goto n
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = q
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = p
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 36
	m.StepsLeft = b
	return 0
o:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	h = cA
	goto p
q:
	br = m.G0
	bs = br - 32
	m.G0 = bs
	a5 = br
	u = bs
	goto r
s:
	if f != 0 {
		bu = a3
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 65924
	*(*int32)(unsafe.Add(a, uint32(u))) = 25228376
	an = 11
	goto t
u:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, u)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = f
		j = e
		k = t
		l = a5
		n = an
		o = a4
		p = w
		q = 0
		goto a
	}
	goto v
x:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cH = *(*int32)(unsafe.Add(a, uint32(bv)+52))
	cI = *(*int32)(unsafe.Add(a, _consts[31]))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+41)))
	J = cJ & 3
	U = cH
	ao = cI
	goto y
z:
	m.StepsLeft = b - 1
	cL = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, U, f, J)
	a = m.M
	b = m.StepsLeft
	bw = 1
	cM = m.G1
	if cM == bw {
		i = f
		j = e
		k = t
		l = J
		n = U
		o = ao
		p = w
		q = bw
		goto a
	}
	ap = cL
	goto A
B:
	if ap != 0 {
		bD = J
		bE = U
		g = ap
		v = w
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+228))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+41)))
	if cO == 2 {
		Q = f
		R = e
		ai = t
		aj = J
		S = 7
		ak = aq
		al = w
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, _consts[32]))
	cQ = *(*int32)(unsafe.Add(a, uint32(aq)+52))
	ar = cQ
	as = cP
	r = aq
	goto C
D:
	m.StepsLeft = b - 1
	cS = m.T0[as].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		i = f
		j = e
		k = t
		l = ar
		n = as
		o = r
		p = w
		q = 2
		goto a
	}
	a6 = cS
	goto E
F:
	bx = *(*int32)(unsafe.Add(a, uint32(r)+28))
	at = base.B2i32(a6 <= bx)
	a7 = bx
	goto G
H:
	if at != 0 {
		W = at
		X = a7
		D = w
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if by != 0 {
		goto aZ
	}
a0:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a8
	au = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cX = base.B2i32(au == a8)
	if au == a8 {
		W = au
		X = cX
		D = w
		goto c
	}
	av = au
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int64)(unsafe.Add(a, uint32(av)+32))
	cY = base.B2i32(cd == 0)
	if cd == 0 {
		bA = av
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(av)+44))
	if a9 != 0 {
		av = a9
		goto a1
	}
	W = a9
	X = cY
	D = w
	goto c
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+44))
	c0 = *(*int32)(unsafe.Add(a, uint32(r)+48))
	L = bA
	aw = c0
	N = cZ
	goto I
a2:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = K
	bA = K
	goto i
aZ:
	K = by
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(K)+32))
	if e2 == 0 {
		goto a4
	}
a5:
	bz = *(*int32)(unsafe.Add(a, uint32(K)+44))
	if bz != 0 {
		K = bz
		goto a3
	}
	goto a0
a4:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(K)+28)))
	if cW&8 == 0 {
		goto a2
	}
	goto a5
J:
	m.StepsLeft = b - 1
	c2 = m.T0[N].(func(*base.Module, int32, int32) int32)(m, aw, L)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = f
		j = e
		k = t
		l = L
		n = aw
		o = r
		p = N
		q = 3
		goto a
	}
	V = c2
	goto K
L:
	switch V {
	case 0, 5:
		W = L
		X = V
		D = N
		goto c
	default:
		Q = f
		R = e
		ai = t
		aj = L
		S = V
		ak = r
		al = N
		goto d
	}
M:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+52))
	c7 = *(*int32)(unsafe.Add(a, _consts[31]))
	ax = c6
	ay = 7
	az = c7
	goto N
O:
	m.StepsLeft = b - 1
	c9 = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, f, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = f
		j = e
		k = t
		l = ax
		n = ay
		o = az
		p = D
		q = 4
		goto a
	}
	Y = c9
	goto P
Q:
	bB = base.B2i32(Y == 0)
	if Y == 0 {
		Q = f
		R = e
		ai = t
		aj = bB
		S = ay
		ak = Y
		al = D
		goto d
	}
	bC = bB
	goto R
T:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+228))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dd == 0 {
		goto a6
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	cf = 1
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = e5 + cf
	e6 = *(*int64)(unsafe.Add(a, uint32(aA)+32))
	*(*int64)(unsafe.Add(a, uint32(aA)+32)) = e6 + cf
	aB = aA
a7:
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	bF = t & 1
	if bF != 0 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if di == 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dj + 1
	T = 0
	goto b
a6:
	de = *(*int32)(unsafe.Add(a, uint32(g)+4))
	s = de
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 0
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = am
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = am
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = am
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 48
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+28)) = uint16(dg)
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = df
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dh == 0 {
		s = aa
		goto a8
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	ce = 1
	*(*int64)(unsafe.Add(a, uint32(Z)+16)) = e3 + ce
	e4 = *(*int64)(unsafe.Add(a, uint32(aa)+32))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = e4 + ce
	aB = aa
	goto a7
j:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+164))
	ab = base.B2i32(dk != f)
	d = aB
	ba = bF
	goto U
V:
	if ab != 0 {
		y = f
		ad = ba
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 65956
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 25228376
	ac = u + 16
	aC = 11
	goto W
X:
	m.StepsLeft = b - 1
	Fn2284(m, 11, 25303715, ac)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = ac
		j = e
		k = ab
		l = d
		n = aC
		o = g
		p = v
		q = 5
		goto a
	}
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	dq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bb = base.B2i32(dr == 0)
	goto ab
ac:
	if bb != 0 {
		goto k
	}
	if ad != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dt = base.B2i32(uint32(y) <= uint32(bG))
	if uint32(y) <= uint32(bG) {
		b8 = y
		aT = e
		aU = dt
		bn = ad
		goto aG
	}
k:
	du = *(*int32)(unsafe.Add(a, uint32(c)+160))
	aD = base.B2i32(uint32(y) <= uint32(du))
	goto ad
ae:
	if aD != 0 {
		z = y
		O = aD
		aH = ad
		goto aj
	}
	bH = 13
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = base.B2i32(uint32(aE) < uint32(y))
	if uint32(aE) < uint32(y) {
		aX = bI
		ag = e
		aY = aE
		ah = bH
		goto e
	}
	aF = bI
	aG = aE
	bc = bH
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2355(m, d)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = aF
		j = e
		k = aG
		l = d
		n = bc
		o = g
		p = v
		q = 6
		goto a
	}
	goto ah
ai:
	Q = aF
	R = e
	ai = aG
	aj = d
	S = 13
	ak = g
	al = v
	goto d
ak:
	aI = e
	goto al
am:
	if aI != 0 {
		bj = z
		bk = aI
		bl = aH
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[33]))
	aJ = base.B2i32(bJ == 0)
	C = bJ
	goto an
ao:
	bK = dB
	goto ap
aq:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 7) != 0 {
		goto a9
	}
ba:
	goto ar
a9:
	m.StepsLeft = b - 1
	m.T0[C].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		i = z
		j = aJ
		k = O
		l = d
		n = C
		o = g
		p = v
		q = 7
		goto a
	}
	goto ba
as:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = base.B2i32(uint32(dF) < uint32(z))
	goto at
au:
	if aK != 0 {
		bd = aK
		goto ay
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aL = dH
	goto av
aw:
	m.StepsLeft = b - 1
	dJ = Fn2625(m, aL, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = z
		j = aL
		k = O
		l = d
		n = C
		o = g
		p = v
		q = 8
		goto a
	}
	bL = dJ
	goto ax
az:
	E = 0
	dM = m.G1
	if dM == 2 {
		goto bb
	}
	ae = c
	aM = z
	bM = E
	bN = E
	bO = E
	bP = E
	bQ = E
bc:
	dY = m.G1
	if dY == 2 {
		goto bd
	}
	bR = E
be:
	d5 = m.G1
	if d5 == 0 {
		goto bf
	}
	bU = bN
	bV = bO
	bW = bP
	bX = bQ
bg:
	bY = E
	bZ = bM
	be = bU
	aN = bV
	bf = bW
	af = bX
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = m.G1
	if d6 == 0 {
		goto bi
	}
	b1 = bY
	aO = bZ
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
	aP = be
bl:
	eb = m.G1
	b2 = 0
	if base.B2i32(eb == b2)|base.B2i32(bR == b2) != 0 {
		goto bm
	}
	bg = aP
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	b3 = bg
	b4 = af
bp:
	aQ = b3
	b5 = b4
bq:
	eg = m.G1
	if eg == 0 {
		goto br
	}
f:
	er = m.G1
	if er == 1 {
		i = z
		j = bd
		k = O
		l = d
		n = C
		o = g
		p = v
		q = 9
		goto a
	}
	goto aA
bb:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 28
	dQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	dS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dX = *(*int32)(unsafe.Add(a, uint32(F)+24))
	ae = dR
	aM = dS
	bM = dX
	bN = dT
	bO = dU
	bP = dV
	bQ = dW
	goto bc
bs:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aO
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 28
	goto f
bd:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bR = d4
	goto be
bf:
	bS = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	if bS <= 0 {
		goto f
	}
	bT = 0
	bU = bS
	bV = 16
	bW = bT
	bX = bT
	goto bg
bi:
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)+100))
	b0 = aN + d7
	d8 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = b0
	aO = base.B2i32(uint32(d8) < uint32(aM))
	goto bj
bk:
	if aO != 0 {
		aQ = be
		b5 = af
		goto bq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b1)))
	aP = ea
	goto bl
bm:
	m.StepsLeft = b - 1
	ec = Fn2625(m, aP, aM)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bs
	}
	bg = ec
	goto bn
bo:
	ef = *(*int32)(unsafe.Add(a, uint32(ae)+104))
	b3 = ef
	b4 = bg | af
	goto bp
br:
	bh = bf + 1
	eh = base.B2i32(bh < aQ)
	if bh < aQ {
		bY = eh
		bZ = aO
		be = aQ
		aN = aN + 48
		bf = bh
		af = b5
		goto bh
	}
	goto f
aB:
	aR = *(*int32)(unsafe.Add(a, _consts[34]))
	b6 = base.B2i32(aR == 0)
	if aR == 0 {
		bj = aR
		bk = b6
		bl = C
		goto h
	}
	aS = aR
	bi = b6
	goto aC
aD:
	m.StepsLeft = b - 1
	m.T0[aS].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		i = aS
		j = bi
		k = O
		l = d
		n = C
		o = g
		p = v
		q = 10
		goto a
	}
	goto aE
aF:
	bm = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if b7 == bm {
		T = bm
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryFill(m, ew, int32(0), b7)
	T = bm
	goto b
aH:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+204))
	b9 = ey + 1
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = b9
	aV = b9
	goto aI
aJ:
	m.StepsLeft = b - 1
	eA = Fn2710(m, d)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		i = aV
		j = aT
		k = aU
		l = d
		n = bn
		o = g
		p = v
		q = 11
		goto a
	}
	aW = eA
	goto aK
aL:
	if aW != 0 {
		aX = aV
		ag = aT
		aY = aU
		ah = aW
		goto e
	}
	T = 0
	goto b
aM:
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if eE&2 == 0 {
		aZ = g
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if d == eF {
		goto bt
	}
bu:
	H = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if H == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = P
	if P != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H
	aZ = H
g:
	e7 = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = e7 - 1
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	eI = *(*int32)(unsafe.Add(a, _consts[35]))
	eJ = *(*int32)(unsafe.Add(a, uint32(A)+52))
	a0 = eJ
	a1 = eH
	a2 = eI
	bo = aZ
	goto aN
bt:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = P
	goto bu
l:
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = H
	aZ = H
	goto g
bw:
	eG = 2
	*(*uint8)(unsafe.Add(a, uint32(A)+41)) = uint8(eG)
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	aZ = H
	goto g
bv:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	if P == 0 {
		goto bw
	}
	goto l
aO:
	ca = 1
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32, int32, int32))(m, a0, a1, ca)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == ca {
		i = a0
		j = ag
		k = a1
		l = a2
		n = ah
		o = bo
		p = v
		q = 12
		goto a
	}
	goto aP
aQ:
	cb = Q
	goto aR
aS:
	cc = eM
	goto aT
aU:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(h == 13) != 0 {
		goto bx
	}
by:
	goto aV
bx:
	m.StepsLeft = b - 1
	Fn2424(m, c)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = Q
		j = R
		k = ai
		l = aj
		n = S
		o = ak
		p = al
		q = 13
		goto a
	}
	goto by
aW:
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	goto aX
aY:
	m.G0 = u + 32
	m.StepsLeft = b
	return T
}
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, dF, dG, dH, dI, dJ, j, dK, dL, dM, dN, dO, dP, dQ, dR, c int32
	var ao, Q, bK, bL, bM, bd, be, dS, dT, dU, dV, dW, dX, dY, k, dZ int32
	var d0, d, ap, bN, d1, bO, bP, bQ, d2, d3, d4, d5, R, i, d6, S int32
	var bf, d7, bR, bg, bS, aq, bT, bU, d8, bV, bW, bX, bY, bZ, b0, d9 int32
	var ea, ar, as, bh, at, b1, bi, b2, au, bj, b3, b4, bk, b5, b6, av int32
	var b7, bl, eb, bm, ec, b8, b9, e, ca, bn, ed, ee, cb, cc, ef, eg int32
	var cd, ce, eh, ei, cf, cg, ej, ek, ch, ci, el, em, cj, ck, en, eo int32
	var cl, cm, ep, eq, cn, co, er, es, bo, cp, cq, bp, bq, cr, aw, cs int32
	var ct, cu, cv, cw, cx, cy, cz, cA, ax, br, D, T, h, I, l, et int32
	var ay, eu, bs, cB, ev, cC, ew, ex, n, az, U, ey, cD, ez, eA, aA int32
	var eB, eC, V, eD, cE, cF, eE, eF, aB, aC, eG, eH, cG, eI, cH, cI int32
	var aD, W, eJ, bt, cJ, cK, cL, aE, cM, cN, aF, eK, cO, eL, eM, aG int32
	var aH, eN, eO, eP, cP, bu, X, Y, Z, eQ, eR, J, aI, eS, eT, cQ int32
	var eU, eV, aJ, K, aa, eW, eX, eY, aK, eZ, e0, aL, ab, e1, cR, cS int32
	var e2, e3, aM, aN, e4, e5, e6, cT, cU, cV, ac, e7, cW, ad, bv, aO int32
	var ae, aP, aQ, e8, cX, e9, fa, aR, aS, fb, fc, fd, bw, fe, bx, cY int32
	var cZ, c0, c1, c2, c3, ff, fg, c4, o, c5, aT, c6, aU, af, ag, fh int32
	var c7, fi, fj, aV, G, fk, fl, fm, aW, fn, aX, aY, aZ, fo, fp, c8 int32
	var fq, fr, a0, a1, E, fs, ft, fu, a2, fv, c9, by, ah, fw, da, db int32
	var fx, fy, a3, a4, fz, fA, fB, dc, dd, de, ai, fC, fD, df, dg, dh int32
	var bz, aj, bA, a5, fE, di, fF, fG, bB, bC, fH, fI, fJ, dj, p, fK int32
	var s, t, u, v, w, x, y, z, fL, fM, fN, fO, fP, fQ, q, fR int32
	var fS, fT int32
	var dk, fU, fV, fW, f, bD, dl, dm, dn, do, dp, bE, F, ak, g, dq int64
	var L, dr, ds, dt, a6, bF, bG, a7, du, N, a8, dv, al, a9, dw, dx int64
	var dy, ba, am, bb, bH, dz, dA, dB, r, H, bI, dC, O, dD, an, dE int64
	var bc, bJ, A, B, C int64
	P = 0
	dk = 0
	dF = m.G1
	if dF == 2 {
		goto g
	}
	c = l0
	ao = l1
	Q = l2
	f = l3
	bK = P
	bL = P
	bM = P
	bd = P
	bD = dk
	dl = dk
	be = P
h:
	dS = m.G1
	if dS == 2 {
		goto i
	}
	k = P
j:
	dZ = m.G1
	if dZ == 0 {
		goto k
	}
	ax = ao
	br = Q
	D = bK
	T = bL
	h = bM
	I = bd
	bE = bD
	F = dl
	l = be
l:
	et = m.G1
	if et == 0 {
		goto m
	}
	bs = ax
	cB = br
	g = bE
n:
	ev = m.G1
	if ev == 0 {
		goto o
	}
	n = bs
	az = cB
	U = T
	L = F
p:
	ey = m.G1
	cD = 0
	if base.B2i32(ey == cD)|base.B2i32(k == cD) != 0 {
		goto q
	}
	aA = az
r:
	eB = m.G1
	if eB == 0 {
		goto s
	}
	V = aA
t:
	eD = m.G1
	if eD == 0 {
		goto u
	}
	aB = U
	aC = I
v:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	cH = V
x:
	cI = aB
	aD = aC
	W = cH
y:
	eJ = m.G1
	if eJ != 0 {
		goto z
	}
	bt = base.B2i32(n == 24)
	if n == 24 {
		bu = n
		X = W
		bG = f
		Y = bt
		Z = aD
		a7 = L
		goto c
	}
	if W != 0 {
		bu = n
		X = W
		bG = f
		Y = bt
		Z = aD
		a7 = L
		goto c
	}
	dr = base.I64_extend32_s(L)
	cJ = 24 - n
	ds = dr + f
	cK = bt
	dt = dr
	cL = n + D
A:
	aE = cJ
	a6 = ds
	cM = cK
	cN = aD
	bF = dt
	aF = cL
B:
	eK = m.G1
	if eK == 0 {
		goto C
	}
	aG = cM
	aH = cN
D:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
	cP = aE
F:
	bu = aF
	X = cP
	bG = a6
	Y = aG
	Z = aH
	a7 = bF
c:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	J = bu
	aI = X
	N = bG
H:
	eS = m.G1
	if eS == 0 {
		goto I
	}
	aJ = aI
	al = N
	K = Y
	aa = Z
	a9 = a7
J:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
	aK = aJ
L:
	eZ = m.G1
	if eZ == 0 {
		goto M
	}
	aL = J
	ab = aK
N:
	e1 = m.G1
	if e1 == 0 {
		goto O
	}
	aM = aa
	aN = l
P:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	cT = ab
R:
	cU = aM
	cV = aN
	ac = cT
S:
	e7 = m.G1
	if e7 == 0 {
		goto T
	}
	dx = al
	cW = h
	dy = g
U:
	ad = aL
	bv = ac
	ba = dx
	aO = K
	ae = cW
	aP = cU
	am = dy
	bb = a9
	aQ = cV
d:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
	aR = c
	aS = bv
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
	bw = aS
Y:
	fe = m.G1
	if fe == 0 {
		p = bw
		goto a
	}
	bx = aR
	cY = ad
	cZ = bw
	bH = ba
	c0 = aO
	c1 = ae
	c2 = aP
	dz = am
	dA = bb
	c3 = aQ
Z:
	ff = m.G1
	if ff == 0 {
		goto aa
	}
	c4 = cZ
	dB = dz
ab:
	o = bx
	c5 = cY
	aT = c4
	r = bH
	c6 = c0
	aU = c1
	af = c2
	H = dB
	bI = dA
	ag = c3
ac:
	fh = m.G1
	if fh == 0 {
		goto ad
	}
	aV = c5
	G = c6
ae:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(k == 6) != 0 {
		goto af
	}
	aW = aT
ag:
	fn = m.G1
	if fn == 0 {
		goto ah
	}
	aX = aV
	aY = aW
	aZ = aU
	O = bI
ai:
	fo = m.G1
	if fo == 0 {
		goto aj
	}
	a0 = aX
	a1 = aY
	E = aZ
	an = H
ak:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(k == 7) != 0 {
		goto al
	}
	a2 = a1
am:
	fv = m.G1
	if fv == 0 {
		goto an
	}
	by = a0
	ah = a2
ao:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	a3 = by
	a4 = G
aq:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(k == 8) != 0 {
		goto ar
	}
	dc = ah
as:
	dd = a3
	de = a4
	ai = dc
at:
	fC = m.G1
	if fC == 0 {
		goto au
	}
	df = dd
	dg = ai
	dE = r
	dh = E
av:
	bz = df
	aj = dg
	bc = dE
	bA = de
	a5 = dh
	bJ = an
e:
	fE = m.G1
	if fE == 0 {
		goto aw
	}
	bB = o
	bC = bz
ax:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(k == 9) != 0 {
		goto ay
	}
	dj = aj
az:
	p = dj
a:
	fK = m.G1
	if fK == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 56
	dJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	dL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fU = *(*int64)(unsafe.Add(a, uint32(j)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dP = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fV = *(*int64)(unsafe.Add(a, uint32(j)+36))
	fW = *(*int64)(unsafe.Add(a, uint32(j)+44))
	dQ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	dR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = dK
	ao = dR
	Q = dL
	f = fU
	bK = dM
	bL = dN
	bM = dO
	bd = dP
	bD = fV
	dl = fW
	be = dQ
	goto h
b:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = z
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(q)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = y
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 56
	m.StepsLeft = b
	return 0
i:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	k = dY
	goto j
k:
	d0 = m.G0
	d = d0 - 32
	m.G0 = d
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(ap)
	*(*uint8)(unsafe.Add(a, uint32(d)+7)) = uint8(Q)
	bN = 8
	d1 = int32(uint32(Q) >> (uint(bN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+6)) = uint8(d1)
	bO = 16
	bP = int32(uint32(Q) >> (uint(bO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+5)) = uint8(bP)
	bQ = 24
	d2 = int32(uint32(Q) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(d2)
	d3 = int32(uint32(ap) >> (uint(bN) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(d3)
	d4 = int32(uint32(ap) >> (uint(bO) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(d4)
	d5 = int32(uint32(ap) >> (uint(bQ) % 32))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(d5)
	R = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if d6 == 0 {
		goto aB
	}
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dn
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dn
	cx = i
	cy = bP
	cz = bd
	do = bD
	cA = be
aC:
	dp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ax = base.B2i32(dp <= f)
	br = cx
	D = d
	T = cy
	h = R
	I = cz
	bE = do
	F = dp
	l = cA
	goto l
aB:
	dm = *(*int64)(unsafe.Add(a, uint32(i)+84))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dm
	S = i + 76
	bf = *(*int32)(unsafe.Add(a, uint32(i)+80))
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+76))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(i)+65)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR != 0 {
		goto aD
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = bg
	bW = d8
aE:
	bX = bV + (bf + d7)
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = bX
	bY = bW + bf
	*(*int32)(unsafe.Add(a, uint32(i)+80)) = bY + bX
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b0 = 0
	if S == b0 {
		goto aF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(S)))
	ar = d9
	as = ea
aG:
	bh = R + bZ
	if base.B2i32(bR == 0) == 0 {
		goto aH
	}
	if bZ&63 != 0 {
		goto aI
	}
	e = R
	ca = as
	bn = ar
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ee = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = ee + (ca + bn)
	cc = ed + bn + cb
	ef = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eg = *(*int32)(unsafe.Add(a, uint32(e+8)))
	cd = cb + eg + cc
	ce = cc + ef + cd
	eh = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ei = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cf = cd + ei + ce
	cg = ce + eh + cf
	ej = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(e+24)))
	ch = cf + ek + cg
	ci = cg + ej + ch
	el = *(*int32)(unsafe.Add(a, uint32(e+36)))
	em = *(*int32)(unsafe.Add(a, uint32(e+32)))
	cj = ch + em + ci
	ck = ci + el + cj
	en = *(*int32)(unsafe.Add(a, uint32(e+44)))
	eo = *(*int32)(unsafe.Add(a, uint32(e+40)))
	cl = cj + eo + ck
	cm = ck + en + cl
	ep = *(*int32)(unsafe.Add(a, uint32(e+52)))
	eq = *(*int32)(unsafe.Add(a, uint32(e+48)))
	cn = cl + eq + cm
	co = cm + ep + cn
	er = *(*int32)(unsafe.Add(a, uint32(e+60)))
	es = *(*int32)(unsafe.Add(a, uint32(e+56)))
	bo = cn + es + co
	cp = co + er + bo
	cq = e - -64
	if uint32(cq) < uint32(bh) {
		e = cq
		ca = bo
		bn = cp
		goto aJ
	}
	bp = bo
	bq = cp
f:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	cr = *(*int32)(unsafe.Add(a, uint32(i)+76))
	aw = 16711935
	cs = 8
	ct = base.I32_rotr(cr&aw, cs)
	cu = 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ct | base.I32_rotr(cr, cu)&aw
	cv = *(*int32)(unsafe.Add(a, uint32(i)+80))
	cw = base.I32_rotr(cv, cu) & aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_rotr(cv&aw, cs) | cw
	cx = cw
	cy = ct
	cz = bY
	do = dm
	cA = bf
	goto aC
aD:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = 16711935
	bT = 8
	bU = 24
	bV = base.I32_rotr(bg, bU)&aq | base.I32_rotr(bg&aq, bT)
	bW = base.I32_rotr(bS&aq, bT) | base.I32_rotr(bS, bU)&aq
	goto aE
aF:
	ar = b0
	as = 0
	goto aG
aH:
	at = R
	b1 = as
	bi = ar
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(at+4)))
	au = 16711935
	bj = 8
	b3 = 24
	b4 = *(*int32)(unsafe.Add(a, uint32(at)))
	bk = b1 + bi + (base.I32_rotr(b4&au, bj) | base.I32_rotr(b4, b3)&au)
	b5 = base.I32_rotr(b2&au, bj) | base.I32_rotr(b2, b3)&au + bi + bk
	b6 = at + bj
	if uint32(b6) < uint32(bh) {
		at = b6
		b1 = bk
		bi = b5
		goto aK
	}
	bp = bk
	bq = b5
	goto f
aI:
	av = R
	b7 = as
	bl = ar
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = *(*int32)(unsafe.Add(a, uint32(av)))
	bm = eb + (b7 + bl)
	ec = *(*int32)(unsafe.Add(a, uint32(av+4)))
	b8 = bm + (ec + bl)
	b9 = av + 8
	if uint32(b9) < uint32(bh) {
		av = b9
		b7 = bm
		bl = b8
		goto aL
	}
	bp = bm
	bq = b8
	goto f
m:
	if ax != 0 {
		bx = c
		cY = ax
		cZ = br
		bH = f
		c0 = T
		c1 = h
		c2 = I
		dz = bE
		dA = F
		c3 = l
		goto Z
	}
	ak = f + 24
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eu = base.B2i32(ak+base.I64_extend_i32_s(ay) < F)
	if ak+base.I64_extend_i32_s(ay) < F {
		o = c
		c5 = eu
		aT = ay
		r = f
		c6 = T
		aU = h
		af = I
		H = ak
		bI = F
		ag = l
		goto ac
	}
	bs = base.B2i32(F <= ak)
	cB = ay
	g = ak
	goto n
o:
	if bs != 0 {
		cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
		ew = *(*int32)(unsafe.Add(a, uint32(cC)))
		ex = *(*int32)(unsafe.Add(a, uint32(ew)+12))
		dq = F - f
		n = base.I32_wrap_i64(dq)
		az = cC
		U = ex
		L = dq
		goto p
	}
	aE = 24
	a6 = f
	cM = T
	cN = I
	bF = F
	aF = D
	goto B
q:
	m.StepsLeft = b - 1
	ez = m.T0[U].(func(*base.Module, int32, int32, int32, int64) int32)(m, az, D, n, f)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		s = c
		t = n
		u = az
		A = f
		v = U
		w = h
		x = I
		B = g
		C = L
		y = l
		z = 0
		goto b
	}
	aA = ez
	goto r
s:
	if aA != 0 {
		p = aA
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = eC & 3
	goto t
u:
	cE = 0
	if V == cE {
		cI = U
		aD = I
		W = cE
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(cF)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+20))
	aB = cF
	aC = eF
	goto v
w:
	m.StepsLeft = b - 1
	eH = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, aB, V)
	a = m.M
	b = m.StepsLeft
	cG = 1
	eI = m.G1
	if eI == cG {
		s = c
		t = n
		u = V
		A = f
		v = aB
		w = h
		x = aC
		B = g
		C = L
		y = l
		z = cG
		goto b
	}
	cH = eH
	goto x
z:
	cJ = W
	ds = f
	cK = cI
	dt = L
	cL = n
	goto A
C:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(cO)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+12))
	aG = cO
	aH = eM
	goto D
E:
	m.StepsLeft = b - 1
	eO = m.T0[aH].(func(*base.Module, int32, int32, int32, int64) int32)(m, aG, aF, aE, a6)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		s = c
		t = aF
		u = aE
		A = a6
		v = aG
		w = h
		x = aH
		B = g
		C = bF
		y = l
		z = 2
		goto b
	}
	cP = eO
	goto F
G:
	if X != 0 {
		p = X
		goto a
	}
	du = *(*int64)(unsafe.Add(a, uint32(c)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = eR
	aI = base.B2i32(du <= g)
	N = du
	goto H
I:
	if aI != 0 {
		ad = J
		bv = aI
		ba = N
		aO = Y
		ae = h
		aP = Z
		am = g
		bb = a7
		aQ = l
		goto d
	}
	a8 = base.I64_extend_i32_s(J) + g
	eT = base.B2i32(a8 < N)
	if a8 < N {
		ad = J
		bv = eT
		ba = N
		aO = Y
		ae = h
		aP = Z
		am = g
		bb = a8
		aQ = l
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	dv = N - g
	aJ = cQ
	al = dv
	K = base.I32_wrap_i64(dv)
	aa = eV
	a9 = a8
	goto J
K:
	m.StepsLeft = b - 1
	eX = m.T0[aa].(func(*base.Module, int32, int32, int32, int64) int32)(m, aJ, h, K, g)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		s = c
		t = J
		u = aJ
		A = al
		v = K
		w = h
		x = aa
		B = g
		C = a9
		y = l
		z = 3
		goto b
	}
	aK = eX
	goto L
M:
	if aK != 0 {
		p = aK
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = J - K
	ab = e0 & 3
	goto N
O:
	cR = 0
	if ab == cR {
		cU = aa
		cV = l
		ac = cR
		goto S
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+20))
	aM = e3
	aN = cS
	goto P
Q:
	m.StepsLeft = b - 1
	e5 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, aN, ab)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		s = c
		t = aL
		u = ab
		A = al
		v = K
		w = h
		x = aM
		B = g
		C = a9
		y = aN
		z = 4
		goto b
	}
	cT = e5
	goto R
T:
	if aL == 0 {
		p = ac
		goto a
	}
	if ac != 0 {
		p = ac
		goto a
	}
	dw = base.I64_extend32_s(al)
	dx = dw
	cW = K + h
	dy = g + dw
	goto U
V:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	aR = cX
	aS = fa
	goto W
X:
	m.StepsLeft = b - 1
	fc = m.T0[aS].(func(*base.Module, int32, int32, int32, int64) int32)(m, aR, ae, ad, am)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		s = aR
		t = ad
		u = aS
		A = ba
		v = aO
		w = ae
		x = aP
		B = am
		C = bb
		y = aQ
		z = 5
		goto b
	}
	bw = fc
	goto Y
aa:
	fg = *(*int32)(unsafe.Add(a, uint32(bx)+20))
	c4 = fg
	dB = bH + 24
	goto ab
ad:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(c7)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	aV = c7
	G = fj
	goto ae
af:
	m.StepsLeft = b - 1
	fl = m.T0[G].(func(*base.Module, int32, int32, int32, int64) int32)(m, aV, aU, aT, H)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		s = o
		t = aV
		u = aT
		A = r
		v = G
		w = aU
		x = af
		B = H
		C = bI
		y = ag
		z = 6
		goto b
	}
	aW = fl
	goto ag
ah:
	if aW != 0 {
		p = aW
		goto a
	}
	dC = *(*int64)(unsafe.Add(a, uint32(o)+8))
	aX = base.B2i32(dC <= r)
	aY = 24
	aZ = D
	O = dC
	goto ai
aj:
	if aX != 0 {
		bz = aX
		aj = aY
		bc = r
		bA = G
		a5 = aZ
		bJ = H
		goto e
	}
	fp = base.B2i32(H < O)
	if H < O {
		bz = fp
		aj = aY
		bc = r
		bA = G
		a5 = aZ
		bJ = H
		goto e
	}
	dD = O - r
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(c8)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+12))
	a0 = fr
	a1 = c8
	E = base.I32_wrap_i64(dD)
	an = dD
	goto ak
al:
	m.StepsLeft = b - 1
	ft = m.T0[a0].(func(*base.Module, int32, int32, int32, int64) int32)(m, a1, D, E, r)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		s = o
		t = a0
		u = a1
		A = r
		v = G
		w = E
		x = af
		B = an
		C = O
		y = ag
		z = 7
		goto b
	}
	a2 = ft
	goto am
an:
	if a2 != 0 {
		p = a2
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	by = c9
	ah = c9 & 3
	goto ao
ap:
	da = 0
	if ah == da {
		dd = by
		de = G
		ai = da
		goto at
	}
	db = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(db)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	a3 = db
	a4 = fy
	goto aq
ar:
	m.StepsLeft = b - 1
	fA = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, a3, ah)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		s = o
		t = a3
		u = ah
		A = r
		v = a4
		w = E
		x = af
		B = an
		C = O
		y = ag
		z = 8
		goto b
	}
	dc = fA
	goto as
au:
	fD = base.B2i32(E == 24)
	if E == 24 {
		p = ai
		goto a
	}
	if ai != 0 {
		p = ai
		goto a
	}
	df = fD
	dg = 24 - E
	dE = base.I64_extend32_s(an) + r
	dh = D + E
	goto av
aw:
	di = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(di)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+12))
	bB = di
	bC = fG
	goto ax
ay:
	m.StepsLeft = b - 1
	fI = m.T0[bC].(func(*base.Module, int32, int32, int32, int64) int32)(m, bB, a5, aj, bc)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		s = bB
		t = bC
		u = aj
		A = bc
		v = bA
		w = a5
		x = af
		B = bJ
		C = O
		y = ag
		z = 9
		goto b
	}
	dj = fI
	goto az
aA:
	m.G0 = D + 32
	m.StepsLeft = b
	return p
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, cc, cd, ce, cf, cg, e, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, F, d, p, bt, bu, bv, i, al, bw, aT int32
	var bx, by, V, bz, bA, cw, cx, cy, cz, cA, cB, cC, l, cD, cE, bB int32
	var aU, bC, bD, cF, bE, b, am, g, n, q, r, cG, bF, bG, aV, bH int32
	var cH, W, an, cI, cJ, G, cK, aW, X, Y, Z, cL, ao, ap, cM, bI int32
	var cN, cO, aa, bJ, cP, aq, cQ, bK, bL, H, j, bM, I, J, cR, cS int32
	var ar, bN, as, bO, at, au, aX, cT, av, aw, cU, bP, cV, cW, aY, ab int32
	var cX, aZ, cY, bQ, bR, ax, ac, ad, a0, cZ, ay, az, c0, c1, c2, bS int32
	var a1, c3, c4, c5, bT, bU, bV, bW, O, P, Q, ae, k, R, K, s int32
	var L, c6, c7, c8, aA, a2, a3, aB, bX, a4, a5, aC, aD, aE, c9, aF int32
	var aG, da, db, dc, bY, bZ, dd, b0, b1, S, T, aH, t, aI, b2, N int32
	var b3, U, aJ, de, df, dg, b4, dh, di, af, ag, dj, aK, dk, aL, dl int32
	var dm, dn, a6, do, ah, dp, aM, aN, dq, dr, ds, a7, ai, dt, a8, du int32
	var dv, b5, aj, aO, dw, aP, dx, ak, dy, dz, b6, aQ, b7, b8, b9, dA int32
	var dB, ca, a9, cb, ba, bb, bc, bd, be, bf, bg, dC, aR, aS, dD, dE int32
	var dF, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, dG, br, bs, dH, dI int32
	var o, dJ, u, v, w, x, y, z, A, B, C, D, E, dK, dL, dM int32
	var dN, dO, dP, f, dQ, dR, dS int32
	h = 0
	cc = m.G1
	if cc == 2 {
		goto h
	}
	F = l0
	d = l1
	p = l2
	bt = h
	bu = h
	bv = h
	i = h
	al = h
	bw = h
	aT = h
	bx = h
	by = h
	V = h
	bz = h
	bA = h
i:
	cw = m.G1
	if cw == 2 {
		goto j
	}
	l = h
k:
	cD = m.G1
	if cD == 0 {
		goto l
	}
	bE = bt
	b = bu
	am = bv
	g = bx
	n = by
	q = bz
	r = bA
m:
	cG = m.G1
	if cG == 0 {
		goto n
	}
	aV = bE
	bH = am
o:
	cH = m.G1
	if cH == 0 {
		goto p
	}
	aW = aV
	X = bH
	Y = bw
	Z = aT
q:
	cL = m.G1
	if cL == 0 {
		goto r
	}
	ao = F
	ap = aW
s:
	cM = m.G1
	bI = 0
	if base.B2i32(cM == bI)|base.B2i32(l == bI) != 0 {
		goto t
	}
u:
	cO = m.G1
	if cO == 0 {
		o = ap
		goto a
	}
	aa = ao
	bJ = ap
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	H = aa
	j = bJ
	bM = X
	I = Y
	J = Z
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	at = bM
	au = al
	aX = V
z:
	cT = m.G1
	if cT == 0 {
		goto A
	}
	av = H
	aw = j
B:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
D:
	cW = m.G1
	if cW == 0 {
		o = aw
		goto a
	}
	aY = av
	ab = aw
E:
	cX = m.G1
	if cX == 0 {
		goto F
	}
	ax = at
	ac = i
	ad = au
	a0 = aX
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	ay = aY
	az = ab
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
K:
	c2 = m.G1
	if c2 == 0 {
		o = az
		goto a
	}
	bS = ay
	a1 = az
L:
	c3 = m.G1
	if c3 != 0 {
		goto M
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bT = c4 | c5<<8
	bU = ad
	bV = a1 - g
	bW = ad - d
N:
	O = bS
	P = bT
	Q = ac
	ae = ad
	k = I
	R = J
	K = bU
	s = bV
	L = bW
c:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	a4 = d
	a5 = L
	aC = ae
	aD = R
	aE = s
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	aF = O
	aG = P
R:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(l == 3) != 0 {
		goto S
	}
T:
	dc = m.G1
	if dc == 0 {
		o = aG
		goto a
	}
	bY = aF
	bZ = aG
U:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	b1 = aC
W:
	S = bY
	T = a4
	aH = bZ
	t = a5
	aI = Q
	b2 = b1
	N = k
	b3 = aD
	U = K
	aJ = aE
X:
	de = m.G1
	if de == 0 {
		goto Y
	}
	af = b2
	ag = b3
Z:
	dj = m.G1
	if dj == 0 {
		goto aa
	}
	aK = T
ab:
	dk = m.G1
	if dk == 0 {
		goto ac
	}
	aL = aH
ad:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 4) != 0 {
		goto ae
	}
af:
	dn = m.G1
	if dn == 0 {
		o = aL
		goto a
	}
	a6 = aL
ag:
	do = m.G1
	if do != 0 {
		goto ah
	}
	ah = base.B2i32(N == q)
ai:
	dp = m.G1
	if dp == 0 {
		goto aj
	}
	aM = S
	aN = a6
ak:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
am:
	ds = m.G1
	if ds == 0 {
		o = aN
		goto a
	}
	a7 = aM
	ai = aN
an:
	dt = m.G1
	if dt == 0 {
		goto ao
	}
	b5 = a7
	aj = ah
	aO = ai
ap:
	dw = m.G1
	if dw == 0 {
		goto aq
	}
	b6 = N
ar:
	aQ = b5
	b7 = aj
	b8 = aO
	b9 = b6
as:
	dA = m.G1
	if dA == 0 {
		goto at
	}
	ca = aQ
	a9 = b7
	cb = b8
	ba = t
	bb = aI
	bc = af
	bd = b9
	be = ag
	bf = U
	bg = aJ
au:
	dC = m.G1
	if dC == 0 {
		goto av
	}
	aR = ca
	aS = cb
aw:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 6) != 0 {
		goto ax
	}
ay:
	dF = m.G1
	if dF == 0 {
		o = aS
		goto a
	}
	bh = aR
	bi = a9
	bj = aS
	bk = ba
	bl = bb
	bm = bc
	bn = bd
	bo = be
	bp = bf
	bq = bg
d:
	dG = m.G1
	if dG == 0 {
		goto az
	}
	br = bh
	bs = bj
aA:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(l == 7) != 0 {
		goto aB
	}
aC:
	o = bs
a:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 60
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	co = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+56))
	F = ch
	d = ci
	p = cj
	bt = ck
	bu = cl
	bv = cm
	i = cv
	al = cn
	bw = co
	aT = cp
	bx = cq
	by = cr
	V = cs
	bz = ct
	bA = cu
	goto i
b:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = E
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = y
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 60
	m.StepsLeft = c
	return 0
j:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	l = cC
	goto k
l:
	cE = m.G0
	bB = cE - 128
	m.G0 = bB
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+9)))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+56))
	bD = bC + aU
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+2)))
	bE = aU
	b = bB
	am = cF
	g = d + p
	n = bC
	q = aU + 1
	r = bD
	goto m
n:
	if am != 0 {
		bG = am
		goto e
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(n+q))))
	if bF != 0 {
		bG = bF
		goto e
	}
	S = F
	T = d
	aH = 0
	t = p
	aI = i
	b2 = al
	N = q
	b3 = aT
	U = g
	aJ = V
	goto X
e:
	aV = q
	bH = bG
	goto o
p:
	W = aV
aE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = W + n
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	G = cI<<8 | cJ
	cK = base.B2i32(d <= G)
	if d <= G {
		H = F
		j = G
		bM = cK
		I = W
		J = an
		goto x
	}
	if uint32(W) < uint32(G) {
		W = G
		goto aE
	}
	aW = G
	X = base.B2i32(G == 0)
	Y = W
	Z = an
	goto q
r:
	if X != 0 {
		aa = F
		bJ = aW
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 76105
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25228376
	ao = b + 80
	ap = 11
	goto s
t:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, ao)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		u = ao
		v = d
		w = ap
		x = X
		y = i
		z = al
		A = Y
		B = Z
		C = g
		D = V
		E = 0
		goto b
	}
	goto u
w:
	aq = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	bK = *(*int32)(unsafe.Add(a, uint32(cQ)+40))
	bL = base.B2i32(3 < bK)
	if 3 < bK {
		O = aa
		P = aq
		Q = i
		ae = bL
		k = Y
		R = Z
		K = g
		s = aq
		L = p
		goto c
	}
	bh = aa
	bi = d
	bj = aq
	bk = X
	bl = i
	bm = bL
	bn = Y
	bo = Z
	bp = g
	bq = aq
	goto d
y:
	cS = *(*int32)(unsafe.Add(a, uint32(H)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	bN = base.B2i32(ar-4 < j)
	if ar-4 < j {
		bh = H
		bi = d
		bj = j
		bk = ar
		bl = i
		bm = bN
		bn = I
		bo = J
		bp = g
		bq = V
		goto d
	}
	as = 0
	if j == as {
		goto aF
	}
	bO = base.B2i32(j <= g+3)
	if bO == 0 {
		O = H
		P = j
		Q = i
		ae = bO
		k = I
		R = J
		K = g
		s = as
		L = p
		goto c
	}
	at = ar
	au = base.B2i32(g <= j)
	aX = as
	goto z
aF:
	O = H
	P = 0
	Q = i
	ae = bN
	k = I
	R = J
	K = g
	s = as
	L = p
	goto c
A:
	if au != 0 {
		aY = H
		ab = j
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 76122
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 25228376
	av = b + 96
	aw = 11
	goto B
C:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, av)
	a = m.M
	c = m.StepsLeft
	bP = 1
	cV = m.G1
	if cV == bP {
		u = av
		v = d
		w = aw
		x = at
		y = i
		z = au
		A = I
		B = J
		C = g
		D = aX
		E = bP
		goto b
	}
	goto D
F:
	aZ = ab + n
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+2)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+3)))
	bR = ab + (cY<<8 | bQ)
	ax = base.B2i32(bR <= at)
	ac = aZ
	ad = bR
	a0 = bQ
	goto G
H:
	if ax != 0 {
		bS = aY
		a1 = ab
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 76125
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25228376
	ay = b + 112
	az = 11
	goto I
J:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, ay)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		u = ay
		v = d
		w = az
		x = ax
		y = ac
		z = ad
		A = I
		B = J
		C = g
		D = a0
		E = 2
		goto b
	}
	goto K
M:
	bT = a1
	bU = g
	bV = a0
	bW = ax
	goto N
O:
	if k <= q {
		a2 = d
		a3 = L
		aB = s
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+3)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	aA = k + (c7 | c8<<8)
	if aA+3 < d {
		a2 = d
		a3 = L
		aB = s
		goto f
	}
	if d < aA {
		ca = O
		a9 = d
		cb = P
		ba = L
		bb = Q
		bc = ae
		bd = k
		be = aA
		bf = K
		bg = s
		goto au
	}
	a2 = k
	a3 = K - k
	aB = d + s - aA
f:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(r)+7)))
	a4 = a2
	a5 = a3
	aC = base.B2i32(aB <= bX)
	aD = bX
	aE = aB
	goto P
Q:
	if aC != 0 {
		bY = O
		bZ = P
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 76144
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25228376
	aF = b + 48
	aG = 11
	goto R
S:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, aF)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = aF
		v = a4
		w = aG
		x = a5
		y = Q
		z = aC
		A = k
		B = aD
		C = K
		D = aE
		E = 3
		goto b
	}
	goto T
V:
	b0 = aD - aE
	*(*uint8)(unsafe.Add(a, uint32(r)+7)) = uint8(b0)
	b1 = b0
	goto W
Y:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(r)+6)))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	b4 = df | dg<<8
	dh = *(*int32)(unsafe.Add(a, uint32(S)+52))
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+24)))
	if di&12 == 0 {
		goto g
	}
	if t == 0 {
		goto g
	}
	base.MemoryFill(m, T+n, int32(0), t)
g:
	af = base.B2i32(b4 < T)
	ag = b4
	goto Z
aa:
	if af != 0 {
		b5 = S
		aj = T
		aO = aH
		goto ap
	}
	aK = base.B2i32(ag <= T)
	goto ab
ac:
	if aK != 0 {
		a6 = aH
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 76158
	*(*int32)(unsafe.Add(a, uint32(b))) = 25228376
	aL = 11
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, b)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		u = S
		v = aK
		w = aL
		x = t
		y = aI
		z = af
		A = N
		B = ag
		C = U
		D = aJ
		E = 4
		goto b
	}
	goto af
ah:
	ah = aK
	goto ai
aj:
	if ah != 0 {
		a7 = S
		ai = a6
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76159
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25228376
	aM = b + 16
	aN = 11
	goto ak
al:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, aM)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		u = aM
		v = ah
		w = aN
		x = t
		y = aI
		z = af
		A = N
		B = ag
		C = U
		D = aJ
		E = 5
		goto b
	}
	goto am
ao:
	*(*uint8)(unsafe.Add(a, uint32(r)+6)) = uint8(U)
	a8 = 8
	du = int32(uint32(U) >> (uint(a8) % 32))
	*(*uint8)(unsafe.Add(a, uint32(r)+5)) = uint8(du)
	dv = ai<<(uint(a8)%32) | int32(uint32(ai)>>(uint(a8)%32))
	*(*uint16)(unsafe.Add(a, uint32(n+q))) = uint16(dv)
	aQ = a7
	b7 = ah
	b8 = ai
	b9 = N
	goto as
aq:
	aP = 8
	dx = aj<<(uint(aP)%32) | int32(uint32(aj&65280)>>(uint(aP)%32))
	*(*uint16)(unsafe.Add(a, uint32(N+n))) = uint16(dx)
	ak = aj + n
	*(*uint8)(unsafe.Add(a, uint32(ak)+3)) = uint8(t)
	dy = int32(uint32(t) >> (uint(aP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ak)+2)) = uint8(dy)
	*(*uint8)(unsafe.Add(a, uint32(ak)+1)) = uint8(aO)
	dz = int32(uint32(aO) >> (uint(aP) % 32))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(dz)
	b6 = ak
	goto ar
at:
	dB = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	*(*int32)(unsafe.Add(a, uint32(aQ)+20)) = p + dB
	o = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 76138
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25228376
	aR = b - -64
	aS = 11
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, aR)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		u = aR
		v = a9
		w = aS
		x = ba
		y = bb
		z = bc
		A = bd
		B = be
		C = bf
		D = bg
		E = 6
		goto b
	}
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76110
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25228376
	br = b + 32
	bs = 11
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn2284(m, 11, 25303715, br)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		u = br
		v = bi
		w = bs
		x = bk
		y = bl
		z = bm
		A = bn
		B = bo
		C = bp
		D = bq
		E = 7
		goto b
	}
	goto aC
aD:
	m.G0 = b + 128
	m.StepsLeft = c
	return o
}
func Fn3153(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, cF, cG, cH, cI, cJ, g, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, f, aN, aO, aP, bo, bp, bq, br, aQ, bs, bt, bu, cW int32
	var cX, cY, cZ, c0, c1, c2, l, c3, c4, bv, bw, aR, c, aq, c5, bx int32
	var c6, Y, by, c7, bz, c8, c9, ar, aS, d, L, Z, aT, da, bA, db int32
	var dc, dd, bB, bC, bD, n, aU, bE, bF, j, bG, de, bH, df, N, as int32
	var o, at, dg, dh, au, di, bI, dj, aa, av, dk, dl, bJ, dm, aV, dn int32
	var ab, I, aW, do, aw, dp, bK, dq, aX, bL, bM, bN, dr, ds, bO, ax int32
	var ac, G, dt, du, ay, dv, bP, dw, dx, dy, dz, dA, az, dB, dC, dD int32
	var dE, aY, aZ, ad, bQ, dF, dG, dH, dI, dJ, dK, dL, bR, dM, dN, a0 int32
	var a1, dO, bS, dP, dQ, bT, dR, dS, dT, dU, dV, dW, dX, aA, dY, dZ int32
	var d0, bU, d1, ae, d2, d3, bV, d4, af, d5, d6, d7, a2, d8, bW, S int32
	var d9, ea, bX, eb, aB, ec, ed, ee, a3, ef, h, ag, ah, eg, eh, bY int32
	var ei, ej, ek, el, em, aC, en, eo, ep, eq, a4, a5, ai, bZ, er, es int32
	var et, eu, ev, ew, ex, b0, ey, ez, a6, a7, eA, b1, eB, eC, b2, eD int32
	var eE, eF, eG, eH, eI, eJ, aD, eK, eL, eM, b3, eN, a8, eO, b4, eP int32
	var eQ, aE, eR, aF, eS, b5, aG, eT, a9, T, b6, b7, b8, b9, ba, ca int32
	var cb, cc, bb, cd, ce, eU, aj, bc, cf, bd, O, eV, eW, eX, ak, eY int32
	var P, U, eZ, e0, cg, e1, aH, e2, e3, e4, ch, J, K, r, e5, ci int32
	var cj, ck, aI, cl, cm, cn, aJ, co, cp, e6, e7, be, e8, cq, cr, cs int32
	var ct, e, cu, cv, Q, V, cw, cx, H, e9, fa, bf, cy, fb, fc, fd int32
	var bg, R, bh, fe, ff, fg, fh, aK, al, fi, fj, fk, cz, fl, fm, fn int32
	var fo, fp, fq, aL, am, fr, fs, ft, cA, fu, fv, fw, fx, fy, fz, aM int32
	var an, fA, fB, fC, cB, fD, fE, fF, fG, cC, fH, bi, bj, fI, fJ, fK int32
	var ao, fL, bk, cD, fM, fN, s, t, u, v, w, x, y, z, A, fO int32
	var fP, fQ, fR, fS, fT, i, fU, fV, fW int32
	var bl, fX, fY, fZ, cE, bm, bn, f0, ap, p, q, k, W, X, B, C int64
	var D, E int64
	_ = fJ
	F = 0
	bl = 0
	cF = m.G1
	if cF == 2 {
		goto m
	}
	f = l0
	aN = l1
	aO = F
	aP = F
	bo = F
	bp = F
	bq = F
	br = F
	aQ = F
	bs = F
	bt = F
	cE = bl
	bm = bl
	bu = F
	bn = bl
n:
	cW = m.G1
	if cW == 2 {
		goto o
	}
	l = F
p:
	c3 = m.G1
	if c3 == 0 {
		goto q
	}
	aR = bo
	c = bp
	aq = br
r:
	c5 = m.G1
	if c5 == 0 {
		goto s
	}
	ar = aN
	aS = aR
	d = bq
	L = bs
	Z = bt
	ap = cE
	aT = bu
t:
	da = m.G1
	bA = 0
	if base.B2i32(da == bA)|base.B2i32(l == bA) != 0 {
		goto u
	}
v:
	dc = m.G1
	if dc == 0 {
		goto w
	}
	bB = ar
	bC = aO
	bD = aq
	p = ap
	q = bn
x:
	n = bB
	aU = bC
	bE = aP
	bF = aS
	j = bD
	bG = aQ
	k = bm
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto z
	}
	N = aU
	as = bE
	o = bF
	at = bG
A:
	dg = m.G1
	if dg == 0 {
		goto B
	}
	aa = as
	av = at
C:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aV = N
E:
	dn = m.G1
	if dn == 0 {
		J = aV
		K = aa
		r = av
		B = k
		goto b
	}
	ab = aV
	I = aa
	aW = av
h:
	do = m.G1
	if do != 0 {
		goto F
	}
	aw = base.B2i32(q == 0)
G:
	dp = m.G1
	if dp == 0 {
		goto H
	}
	ax = ab
	ac = I
	G = aw
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	ay = ax
K:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
	ae = ay
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	af = ac
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
	a2 = ae
Q:
	d8 = m.G1
	if d8 == 0 {
		J = a2
		K = af
		r = G
		B = k
		goto b
	}
	bW = a2
	S = af
R:
	d9 = m.G1
	if d9 == 0 {
		goto S
	}
	aB = bW
T:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	a3 = aB
V:
	ef = m.G1
	if ef == 0 {
		J = a3
		K = S
		r = G
		B = k
		goto b
	}
	h = a3
	ag = S
	ah = G
i:
	eg = m.G1
	if eg == 0 {
		goto W
	}
X:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	a8 = ag
Z:
	eO = m.G1
	if eO == 0 {
		P = a8
		U = ah
		X = k
		goto g
	}
	b4 = a8
aa:
	eP = m.G1
	if eP == 0 {
		goto ab
	}
	bd = b4
	O = ah
	W = k
ac:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
	ak = bd
ae:
	eY = m.G1
	if eY == 0 {
		goto af
	}
ag:
	P = ak
	U = O
	X = W
g:
	eZ = m.G1
	if eZ == 0 {
		goto ah
	}
	aH = h
ai:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(l == 7) != 0 {
		goto aj
	}
	ch = aH
ak:
	J = ch
	K = P
	r = U
	B = X
b:
	e5 = m.G1
	if e5 == 0 {
		goto al
	}
	cm = n
	cn = J
	aJ = K
	co = o
	cp = j
am:
	e6 = m.G1
	if e6 == 0 {
		goto an
	}
	cr = f
	cs = cm
	ct = cn
	e = co
	cu = cp
ao:
	cv = cr
	Q = cs
	V = ct
	cw = aJ
	cx = d
	H = cu
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = m.G1
	if e9 == 0 {
		goto aq
	}
	bg = cv
	R = cw
	bh = cx
ar:
	fe = m.G1
	if fe == 0 {
		goto as
	}
	aK = bg
	al = bh
at:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(l == 8) != 0 {
		goto au
	}
	cz = aK
av:
	fl = m.G1
	if fl == 0 {
		goto aw
	}
	aL = cz
	am = al
ax:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(l == 9) != 0 {
		goto ay
	}
	cA = aL
az:
	fu = m.G1
	if fu == 0 {
		goto aA
	}
	aM = cA
	an = am
aB:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(l == 10) != 0 {
		goto aC
	}
	cB = aM
aD:
	fD = m.G1
	if fD == 0 {
		goto aE
	}
	bi = cB
	bj = an
aF:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(l == 11) != 0 {
		goto aG
	}
aH:
	ao = bj
c:
	fL = m.G1
	if fL == 0 {
		goto aI
	}
d:
	fN = m.G1
	if fN == 0 {
		goto aJ
	}
aK:
	m.StepsLeft = b
	return
m:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 72
	cJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cT = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fX = *(*int64)(unsafe.Add(a, uint32(g)+44))
	fY = *(*int64)(unsafe.Add(a, uint32(g)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(g)+60))
	fZ = *(*int64)(unsafe.Add(a, uint32(g)+64))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = cK
	aN = cV
	aO = cL
	aP = cM
	bo = cN
	bp = cO
	bq = cP
	br = cQ
	aQ = cR
	bs = cS
	bt = cT
	cE = fX
	bm = fY
	bu = cU
	bn = fZ
	goto n
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = A
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(i)+44)) = C
	*(*int64)(unsafe.Add(a, uint32(i)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = aT
	*(*int64)(unsafe.Add(a, uint32(i)+64)) = E
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 72
	m.StepsLeft = b
	return
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	l = c2
	goto p
q:
	c4 = m.G0
	bv = c4 - 80
	m.G0 = bv
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(f)+27)))
	aR = bw & 32
	c = bv
	aq = bw
	goto r
s:
	if aR != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = aN
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(Y)+44))
	if by != 0 {
		Y = by
		goto aL
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	c8 = aq | 32
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(c8)
	f0 = *(*int64)(unsafe.Add(a, uint32(bx)+32))
	c9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	ar = c9
	aS = Y
	d = c6
	L = bz
	Z = bx
	ap = f0
	aT = c7
	goto t
u:
	m.StepsLeft = b - 1
	Fn3272(m, d, ar)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		s = f
		t = ar
		u = aO
		v = aP
		w = aS
		x = d
		y = aq
		z = aQ
		C = ap
		D = bm
		E = bn
		A = 0
		goto a
	}
	goto v
w:
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if dd <= 0 {
		goto d
	}
	bB = L + 17
	bC = 1
	bD = 0
	p = ap & 4
	q = ap & 68
	goto x
z:
	bH = *(*int32)(unsafe.Add(a, uint32(n-5)))
	df = *(*int32)(unsafe.Add(a, uint32(n-9)))
	N = bH
	as = df
	o = aU
	at = base.B2i32(bH == 0)
	goto A
B:
	if at != 0 {
		ab = N
		I = as
		aW = at
		goto h
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	au = dh & 3
	if au != 0 {
		ab = N
		I = as
		aW = au
		goto h
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(di)+83)))
	if bI != 0 {
		J = N
		K = bI
		r = au
		B = k
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aa = j + dj
	av = au
	goto C
D:
	m.StepsLeft = b - 1
	dl = Fn2452(m, aa, N, -1, -1)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dm = m.G1
	if dm == bJ {
		s = f
		t = n
		u = N
		v = aa
		w = o
		x = d
		y = j
		z = av
		C = p
		D = k
		E = q
		A = bJ
		goto a
	}
	aV = dl
	goto E
F:
	aw = aW
	goto G
H:
	if aw != 0 {
		h = ab
		ag = I
		ah = aw
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	dq = base.B2i32(bK != 168)
	if bK != 168 {
		h = ab
		ag = I
		ah = dq
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)+44))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(I)+32)))
	if 0 <= bL {
		bN = bL
		goto j
	}
	bM = int32(*(*int16)(unsafe.Add(a, uint32(aX)+32)))
	if 0 <= bM {
		bN = bM
		goto j
	}
	bO = 25285407
aM:
	ax = aX
	ac = bO
	G = base.B2i32(p == 0)
	goto I
j:
	dr = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bN*12)))
	bO = ds
	goto aM
J:
	if G != 0 {
		bW = ax
		S = ac
		goto R
	}
	du = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = du
	ay = c + 16
	goto K
L:
	bP = 0
	dw = m.G1
	if dw == 2 {
		goto aN
	}
	aY = Z
	aZ = 25201497
	ad = ay
	bQ = bP
aO:
	dF = m.G1
	if dF == 2 {
		goto aP
	}
	bR = bP
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	a1 = bQ
aS:
	dO = m.G1
	bS = 0
	if base.B2i32(dO == bS)|base.B2i32(bR == bS) != 0 {
		goto aT
	}
	bT = ad
aU:
	dR = m.G1
	if dR == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		s = f
		t = n
		u = ay
		v = ac
		w = o
		x = d
		y = j
		z = G
		C = p
		D = k
		E = q
		A = 2
		goto a
	}
	ae = bU
	goto M
aN:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	dC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aY = dB
	aZ = dC
	ad = dD
	bQ = dE
	goto aO
aW:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aY
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = a1
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bU = 0
	goto k
aP:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bR = dL
	goto aQ
aR:
	dN = m.G0
	a0 = dN - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = ad
	a1 = a0
	goto aS
aT:
	m.StepsLeft = b - 1
	dP = Fn2380(m, aY, aZ, ad)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aW
	}
	bT = dP
	goto aU
aV:
	m.G0 = a1 + 16
	bU = bT
	goto k
N:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+83)))
	if bV != 0 {
		J = ae
		K = bV
		r = G
		B = k
		goto b
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	af = j + d4
	goto O
P:
	m.StepsLeft = b - 1
	d6 = Fn2452(m, af, ae, -1, 1450)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		s = f
		t = n
		u = ae
		v = af
		w = o
		x = d
		y = j
		z = G
		C = p
		D = k
		E = q
		A = 3
		goto a
	}
	a2 = d6
	goto Q
S:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(ea)+83)))
	if bX != 0 {
		J = bX
		K = S
		r = G
		B = k
		goto b
	}
	eb = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aB = j + eb
	goto T
U:
	m.StepsLeft = b - 1
	ed = Fn2452(m, aB, S, -1, -1)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = f
		t = n
		u = aB
		v = S
		w = o
		x = d
		y = j
		z = G
		C = p
		D = k
		E = q
		A = 4
		goto a
	}
	a3 = ed
	goto V
W:
	if h != 0 {
		b4 = ag
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	goto X
Y:
	bY = 0
	ei = m.G1
	if ei == 2 {
		goto aX
	}
	a4 = Z
	a5 = 25294895
	ai = c
	bZ = bY
aY:
	er = m.G1
	if er == 2 {
		goto aZ
	}
	b0 = bY
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	a7 = bZ
a2:
	eA = m.G1
	b1 = 0
	if base.B2i32(eA == b1)|base.B2i32(b0 == b1) != 0 {
		goto a3
	}
	b2 = ai
a4:
	eD = m.G1
	if eD == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eN = m.G1
	if eN == 1 {
		s = f
		t = n
		u = h
		v = ag
		w = o
		x = d
		y = j
		z = ah
		C = p
		D = k
		E = q
		A = 5
		goto a
	}
	a8 = b3
	goto Z
aX:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 16
	em = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(aC)))
	eo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	a4 = en
	a5 = eo
	ai = ep
	bZ = eq
	goto aY
a6:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a4
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a7
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	b3 = 0
	goto l
aZ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	b0 = ex
	goto a0
a1:
	ez = m.G0
	a6 = ez - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = ai
	a7 = a6
	goto a2
a3:
	m.StepsLeft = b - 1
	eB = Fn2380(m, a4, a5, ai)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto a6
	}
	b2 = eB
	goto a4
a5:
	m.G0 = a7 + 16
	b3 = b2
	goto l
ab:
	if h&3 == 0 {
		T = h
		goto e
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if eQ == 0 {
		goto a7
	}
	aE = h + 1
	if aE&3 == 0 {
		T = aE
		goto e
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if eR == 0 {
		aj = aE
		goto f
	}
	aF = h + 2
	if aF&3 == 0 {
		T = aF
		goto e
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if eS == 0 {
		aj = aF
		goto f
	}
	b5 = 3
	aG = h + b5
	if aG&b5 == 0 {
		T = aG
		goto e
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if eT == 0 {
		aj = aG
		goto f
	}
	a9 = h + 4
	if a9&3 != 0 {
		aj = a9
		goto f
	}
	T = a9
e:
	b6 = T - 5
	b7 = T - 4
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = 4
	b9 = b6 + b8
	ba = b7 + b8
	ca = *(*int32)(unsafe.Add(a, uint32(ba)))
	cb = -2139062144
	if (16843008-ca|ca)&cb == cb {
		b6 = b9
		b7 = ba
		goto a8
	}
	cc = b9
	bb = ba
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = 1
	ce = cc + cd
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if eU != 0 {
		cc = ce
		bb = bb + cd
		goto a9
	}
	aj = ce
f:
	bc = aj - h
ba:
	cf = bc + 1
	bd = bc
	O = cf
	W = base.I64_extend_i32_u(cf)
	goto ac
a7:
	bc = 0
	goto ba
ad:
	m.StepsLeft = b - 1
	eW = Fn2318(m, Z, W)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		s = f
		t = n
		u = h
		v = bd
		w = o
		x = d
		y = j
		z = O
		C = p
		D = W
		E = q
		A = 6
		goto a
	}
	ak = eW
	goto ae
af:
	if ak == 0 {
		goto bb
	}
	if O == 0 {
		P = ak
		U = O
		X = W
		goto g
	}
	base.MemoryCopy(m, ak, h, O)
	goto ag
bb:
	P = 0
	U = O
	X = W
	goto g
ah:
	e0 = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+83)))
	if cg != 0 {
		J = cg
		K = P
		r = U
		B = X
		goto b
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	aH = j + e1
	goto ai
aj:
	m.StepsLeft = b - 1
	e3 = Fn2452(m, aH, P, -1, 1450)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		s = f
		t = n
		u = aH
		v = P
		w = o
		x = d
		y = j
		z = U
		C = p
		D = X
		E = q
		A = 7
		goto a
	}
	ch = e3
	goto ak
al:
	ci = j + 40
	cj = n + 16
	ck = o + 1
	aI = *(*int32)(unsafe.Add(a, uint32(L)))
	cl = base.B2i32(o < aI)
	if o < aI {
		n = cj
		aU = ck
		bE = aI
		bF = cl
		j = ci
		bG = r
		k = B
		goto y
	}
	cm = cj
	cn = ck
	aJ = aI
	co = cl
	cp = ci
	goto am
an:
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aT
	e8 = base.B2i32(aJ <= be)
	if aJ <= be {
		goto d
	}
	cq = 0
	cr = e8
	cs = L + 8
	ct = cq
	e = e7
	cu = cq
	goto ao
aq:
	fa = *(*int32)(unsafe.Add(a, uint32(Q)))
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bf
	cy = c + 40
	m.StepsLeft = b - 1
	fb = Fn3389(m, c+44, fa, cy, c+36, c+32)
	a = m.M
	b = m.StepsLeft
	fc = *(*int32)(unsafe.Add(a, uint32(e)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc)+83)))
	bg = fd
	R = fb
	bh = cy
	goto ar
as:
	if bg != 0 {
		ao = bh
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(e)+146)))
	aK = H + (fg + fh*80)
	al = ff
	goto at
au:
	m.StepsLeft = b - 1
	fj = Fn2452(m, aK, al, -1, -1)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		s = aK
		t = Q
		u = V
		v = R
		w = e
		x = al
		y = H
		z = r
		C = p
		D = B
		E = q
		A = 8
		goto a
	}
	cz = fj
	goto av
aw:
	fm = *(*int32)(unsafe.Add(a, uint32(e)))
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+83)))
	if fn != 0 {
		ao = al
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fp = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(e)+146)))
	aL = H + (fp + fq*120)
	am = fo
	goto ax
ay:
	m.StepsLeft = b - 1
	fs = Fn2452(m, aL, am, -1, -1)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		s = aL
		t = Q
		u = V
		v = R
		w = e
		x = am
		y = H
		z = r
		C = p
		D = B
		E = q
		A = 9
		goto a
	}
	cA = fs
	goto az
aA:
	fv = *(*int32)(unsafe.Add(a, uint32(e)))
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv)+83)))
	if fw != 0 {
		ao = am
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(e)+116))
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+146)))
	aM = H + (fy + fz*160)
	an = fx
	goto aB
aC:
	m.StepsLeft = b - 1
	fB = Fn2452(m, aM, an, -1, -1)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		s = aM
		t = Q
		u = V
		v = R
		w = e
		x = an
		y = H
		z = r
		C = p
		D = B
		E = q
		A = 10
		goto a
	}
	cB = fB
	goto aD
aE:
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+83)))
	if fF != 0 {
		ao = an
		goto c
	}
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(e)+146)))
	cC = fG * 40
	fH = *(*int32)(unsafe.Add(a, uint32(e)+116))
	bi = H + (cC + fH)
	bj = cC
	goto aF
aG:
	m.StepsLeft = b - 1
	fJ = Fn2452(m, bi, R, -1, -1)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		s = bi
		t = Q
		u = V
		v = R
		w = e
		x = bj
		y = H
		z = r
		C = p
		D = B
		E = q
		A = 11
		goto a
	}
	goto aH
aI:
	bk = V + 1
	cD = *(*int32)(unsafe.Add(a, uint32(L)))
	fM = base.B2i32(bk < cD)
	if bk < cD {
		cv = fM
		Q = Q + 16
		V = bk
		cw = R
		cx = ao
		H = H + 40
		goto ap
	}
	goto d
aJ:
	m.G0 = c + 80
	goto aK
}
func Fn3288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, cc, cd, ce, cf, cg, d, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, b, f, aj, ak, aa, N int32
	var av, W, aZ, bf, al, ab, aw, bg, ac, ad, ae, af, ag, cA, cB, cC int32
	var cD, cE, cF, cG, o, cH, cI, ax, p, cJ, bh, X, am, cK, cL, bi int32
	var bj, cM, cN, an, r, cO, bk, a0, cP, cQ, O, cR, cS, ah, cT, bl int32
	var cU, bm, cV, cW, cX, ay, bn, cY, cZ, c0, bo, a1, bp, bq, br, c1 int32
	var a2, ai, az, a3, aA, c2, c3, bs, Y, a4, c4, bt, a5, c5, a6, bu int32
	var a7, aB, ao, c6, bv, aC, a8, s, g, h, c7, bw, bx, by, bz, t int32
	var P, q, j, bA, bB, a9, u, n, k, l, c8, c9, aD, da, db, aE int32
	var dc, aF, dd, aG, de, aH, ba, bb, aI, aJ, df, dg, dh, di, v, ap int32
	var dj, dk, bC, dl, dm, bD, Q, dn, do, aK, dp, bE, dq, dr, ds, dt int32
	var aq, bF, du, dv, dw, bc, bG, bH, dx, dy, dz, aL, aM, aN, dA, dB int32
	var bI, bJ, ar, dC, dD, as, dE, dF, bK, dG, aO, dH, dI, bL, at, aP int32
	var bM, dJ, bd, bN, bO, dK, bP, dL, aQ, aR, aS, aT, aU, aV, dM, dN int32
	var dO, bQ, dP, Z, R, S, T, U, V, dQ, bR, bS, aW, bT, bU, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dR, aX, dS int32
	var dT, b9, dU, aY, ca, cb, dV, dW, dX, dY, dZ, d0, au, d1, be, d2 int32
	var d3, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, d4, d5, d6, d7, d8, d9, e, ea, eb, ec int32
	_ = dW
	i = 0
	cc = m.G1
	if cc == 2 {
		goto i
	}
	b = l0
	f = l1
	aj = l2
	ak = l3
	aa = l4
	N = l5
	av = l6
	W = l7
	aZ = i
	bf = i
	al = i
	ab = i
	aw = i
	bg = i
	ac = i
	ad = i
	ae = i
	af = i
	ag = i
j:
	cA = m.G1
	if cA == 2 {
		goto k
	}
	o = i
l:
	cH = m.G1
	if cH == 0 {
		goto m
	}
	ax = bf
	p = bg
n:
	cJ = m.G1
	if cJ == 0 {
		goto o
	}
	X = aZ
	am = ax
p:
	cK = m.G1
	if cK == 0 {
		goto q
	}
	an = av
	r = aw
r:
	cO = m.G1
	bk = 0
	if base.B2i32(cO == bk)|base.B2i32(o == bk) != 0 {
		goto s
	}
	O = N
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
	ah = am
v:
	cT = m.G1
	if ah != 0 {
		goto w
	}
	bl = 1
x:
	if bl != 0 {
		goto y
	}
z:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto A
	}
	ay = base.B2i32(O == 0)
B:
	if ay != 0 {
		goto C
	}
	bn = 1
D:
	if bn != 0 {
		goto E
	}
F:
	c0 = m.G1
	if c0 == 0 {
		goto G
	}
	a1 = O
	bp = ay
	bq = ah
	br = r
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
J:
	a2 = a1
	ai = bp
	az = X
	a3 = bq
	aA = br
f:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	aC = aa
	a8 = a2
	s = ai
	g = a3
	h = al
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	bx = aC
	by = a8
	bz = aA
	t = ae
	P = af
N:
	q = bx
	j = by
	bA = W
	bB = az
	a9 = ab
	u = bz
	n = ac
	k = ad
	l = ag
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c8 = m.G1
	if c8 == 0 {
		goto P
	}
	aD = bA
Q:
	da = m.G1
	if da == 0 {
		goto R
	}
	bb = aD
	aI = bB
	aJ = a9
S:
	df = m.G1
	if df == 0 {
		goto T
	}
	v = bb
	ap = aI
U:
	dj = m.G1
	if dj|ap != 0 {
		goto V
	}
	Q = 0
W:
	dn = m.G1
	if dn == 0 {
		goto X
	}
	aK = aJ
Y:
	dp = m.G1
	if aK != 0 {
		goto Z
	}
	bE = 1
aa:
	if bE != 0 {
		goto ab
	}
ac:
	ds = m.G1
	dt = m.G1
	if dt != 0 {
		goto ad
	}
	aq = base.B2i32(Q == 0)
ae:
	if aq != 0 {
		goto af
	}
	bF = 1
ag:
	if bF != 0 {
		goto ah
	}
ai:
	dw = m.G1
	if dw == 0 {
		goto aj
	}
	bc = v
	bG = Q
	bH = aq
ak:
	dx = m.G1
	if dx == 0 {
		goto al
	}
	aL = bc
	aM = bG
	aN = bH
am:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(o == 6) != 0 {
		goto an
	}
ao:
	bI = aL
	bJ = aM
	ar = aN
ap:
	dC = m.G1
	if dC == 0 {
		goto aq
	}
	aQ = bI
	aR = bJ
	aS = ar
	aT = n
	aU = k
	aV = l
ar:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(o == 7) != 0 {
		goto as
	}
at:
	dO = m.G1
	if dO == 0 {
		goto au
	}
av:
	Z = aQ
	R = aR
	S = aS
	T = aT
	U = aU
	V = aV
b:
	dQ = m.G1
	if dQ == 0 {
		goto aw
	}
	bU = q
	bV = j
	bW = Z
	bX = u
ax:
	bY = bU
	bZ = bV
	b0 = bW
	b1 = R
	b2 = S
	b3 = bX
	b4 = T
	b5 = U
	b6 = t
	b7 = P
	b8 = V
ay:
	dR = m.G1
	if dR != 0 {
		goto az
	}
	aX = base.B2i32(ak == 0)
aA:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aB
	}
	if aX != 0 {
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+108))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+112))
	aY = b9
	ca = base.B2i32(b9 < dU)
aC:
	if ca != 0 {
		goto aD
	}
	cb = 1
aE:
	if cb != 0 {
		goto aF
	}
aG:
	dZ = m.G1
	if dZ == 0 {
		goto aH
	}
c:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 76
	cg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	co = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = ch
	f = cz
	aj = ci
	ak = cj
	aa = ck
	N = cl
	av = cm
	W = cn
	aZ = co
	bf = cp
	al = cq
	ab = cr
	aw = cs
	bg = ct
	ac = cu
	ad = cv
	ae = cw
	af = cx
	ag = cy
	goto j
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = L
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = K
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 76
	m.StepsLeft = c
	return 0
k:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	o = cG
	goto l
m:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = base.B2i32(N == 0)
	p = cI
	goto n
o:
	if ax != 0 {
		a2 = N
		ai = av
		az = aZ
		a3 = ax
		aA = aw
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	X = bh
	am = base.B2i32(bh == 0)
	goto p
q:
	if am != 0 {
		a1 = N
		bp = av
		bq = am
		br = aw
		goto H
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bi = 1
	bj = cL - bi
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj + bi
	cM = *(*int32)(unsafe.Add(a, uint32(b)))
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	an = cN
	r = cM
	goto r
s:
	a0 = 0
	m.StepsLeft = c - 1
	cP = Fn3121(m, r, X, a0, a0)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		w = f
		x = aa
		y = N
		z = an
		A = W
		B = X
		C = am
		D = al
		E = ab
		F = r
		G = ac
		H = ad
		I = ae
		J = af
		K = ag
		L = a0
		goto a
	}
	O = cP
	goto t
u:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	ah = cS
	goto v
w:
	bl = cT
	goto x
y:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 1) != 0 {
		goto aJ
	}
aK:
	goto z
aJ:
	m.StepsLeft = c - 1
	Fn3205(m, b, O, an, 16)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cV = m.G1
	if cV == bm {
		w = f
		x = aa
		y = O
		z = an
		A = W
		B = X
		C = ah
		D = al
		E = ab
		F = r
		G = ac
		H = ad
		I = ae
		J = af
		K = ag
		L = bm
		goto a
	}
	goto aK
A:
	ay = an
	goto B
C:
	bn = cW
	goto D
E:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(o == 2) != 0 {
		goto aL
	}
aM:
	goto F
aL:
	m.StepsLeft = c - 1
	Fn2291(m, r, O)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		w = f
		x = aa
		y = O
		z = ay
		A = W
		B = X
		C = ah
		D = al
		E = ab
		F = r
		G = ac
		H = ad
		I = ae
		J = af
		K = ag
		L = 2
		goto a
	}
	goto aM
G:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	a2 = O
	ai = bo
	az = X
	a3 = ah
	aA = r
	goto f
I:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	goto J
K:
	if aa != 0 {
		goto aN
	}
aO:
	bs = 52
aP:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bs+f))))
	if Y == 1 {
		goto aQ
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Y <= a6 {
		goto aR
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + a7
	aB = a7
	ao = a7 + 1
d:
	if ai == 0 {
		goto g
	}
	if W != ao {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	if c6 == 0 {
		bv = ai
		goto aS
	}
g:
	bv = 0
aS:
	aC = base.B2i32(Y == 0)
	a8 = aB
	s = bv
	g = ao
	h = Y
	goto L
aN:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+55)))
	if c3&8 != 0 {
		bs = 50
		goto aP
	}
	goto aO
aQ:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if a4 != 0 {
		a5 = a4 - 1
		*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(a5)
		c5 = *(*int32)(unsafe.Add(a, uint32(a5&255<<2+b)+132))
		aB = a5
		ao = c5
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bt = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	aB = a4
	ao = bt
	goto d
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 - Y
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + bu
	aB = a6
	ao = bu
	goto d
M:
	if aC != 0 {
		bY = aC
		bZ = a8
		b0 = W
		b1 = az
		b2 = ab
		b3 = aA
		b4 = ac
		b5 = ad
		b6 = ae
		b7 = af
		b8 = ag
		goto ay
	}
	bw = 1
	bx = g
	by = 0
	bz = 8
	t = h << (uint(bw) % 32)
	P = aj + bw
	goto N
P:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = c9
	goto Q
R:
	if s == 0 {
		goto aT
	}
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(j+aD))))
	dc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(dc+j))))
	dd = base.B2i32(aF == 65534)
	if aF == 65534 {
		aH = aE
		ba = dd
		goto h
	}
	aG = aE & 65535
	de = base.B2i32(aG == aF)
	if aG == aF {
		Z = aE
		R = de
		S = aG
		T = n
		U = k
		V = l
		goto b
	}
	aH = aE
	ba = aG
h:
	bb = aH
	aI = base.B2i32(aH&65535 != 65534)
	aJ = ba
	goto S
aT:
	db = int32(*(*uint16)(unsafe.Add(a, uint32(j+aD))))
	aH = db
	ba = a9
	goto h
T:
	if aI != 0 {
		bc = bb
		bG = aI
		bH = aJ
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	dg = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(u+dg)))
	di = *(*int32)(unsafe.Add(a, uint32(b)))
	v = di
	ap = dh
	goto U
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(o == 3) != 0 {
		goto aU
	}
	bD = ap
aV:
	Q = bD
	goto W
aU:
	bC = 0
	m.StepsLeft = c - 1
	dl = Fn3121(m, v, ap, bC, bC)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		w = f
		x = q
		y = j
		z = s
		A = v
		B = ap
		C = g
		D = h
		E = aJ
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 3
		goto a
	}
	bD = dl
	goto aV
X:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+83)))
	aK = do
	goto Y
Z:
	bE = dp
	goto aa
ab:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(o == 4) != 0 {
		goto aW
	}
aX:
	goto ac
aW:
	m.StepsLeft = c - 1
	Fn3098(m, b, Q, q)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		w = f
		x = q
		y = j
		z = s
		A = v
		B = Q
		C = g
		D = h
		E = aK
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 4
		goto a
	}
	goto aX
ad:
	aq = aK
	goto ae
af:
	bF = ds
	goto ag
ah:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(o == 5) != 0 {
		goto aY
	}
aZ:
	goto ai
aY:
	m.StepsLeft = c - 1
	Fn2291(m, v, Q)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		w = f
		x = q
		y = j
		z = s
		A = v
		B = Q
		C = g
		D = h
		E = aq
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 5
		goto a
	}
	goto aZ
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bI = v
	bJ = Q
	ar = aq
	goto ap
al:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = base.I32_extend16_s(bc)
	aM = dy
	aN = dz
	goto am
an:
	m.StepsLeft = c - 1
	Fn3238(m, aM, aN, aj, aL, q)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		w = f
		x = q
		y = j
		z = s
		A = aL
		B = aM
		C = g
		D = h
		E = aN
		F = u
		G = n
		H = k
		I = t
		J = P
		K = l
		L = 6
		goto a
	}
	goto ao
aq:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = int32(*(*int16)(unsafe.Add(a, uint32(dD+j))))
	dE = base.B2i32(as < 0)
	if as < 0 {
		Z = as
		R = dE
		S = ar
		T = n
		U = k
		V = l
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(bK+as*12)+10)))
	if dG&32 != 0 {
		Z = as
		R = bK
		S = ar
		T = n
		U = k
		V = l
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)+108))
	dH = base.B2i32(aO <= 0)
	if aO <= 0 {
		Z = aO
		R = dH
		S = ar
		T = n
		U = k
		V = l
		goto b
	}
	dI = *(*int32)(unsafe.Add(a, uint32(p)+104))
	bL = 20
	at = dI + aO*bL
	aP = at - bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	dJ = base.B2i32(bM != 88)
	if bM != 88 {
		Z = at
		R = aP
		S = dJ
		T = n
		U = k
		V = l
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+83)))
	if bN != 0 {
		Z = at
		R = aP
		S = bd
		T = bN
		U = k
		V = l
		goto b
	}
	bO = at - 19
	dK = int32(*(*int8)(unsafe.Add(a, uint32(bO))))
	bP = at - 4
	dL = *(*int32)(unsafe.Add(a, uint32(bP)))
	aQ = bP
	aR = aP
	aS = bd
	aT = bO
	aU = dL
	aV = dK
	goto ar
as:
	m.StepsLeft = c - 1
	Fn2537(m, aS, aV, aU)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		w = f
		x = q
		y = j
		z = s
		A = aQ
		B = aR
		C = g
		D = h
		E = aS
		F = u
		G = aT
		H = aU
		I = t
		J = P
		K = aV
		L = 7
		goto a
	}
	goto at
au:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bQ
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(bQ)
	dP = 191
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(dP)
	goto av
aw:
	bR = u + 16
	bS = q + 1
	aW = j + 2
	bT = base.B2i32(t != aW)
	if t != aW {
		q = bS
		j = aW
		bA = bT
		bB = R
		a9 = S
		u = bR
		n = T
		k = U
		l = V
		goto O
	}
	bU = bS
	bV = aW
	bW = bT
	bX = bR
	goto ax
az:
	aX = f
	goto aA
aB:
	aY = bZ
	ca = aX
	goto aC
aD:
	cb = dS
	goto aE
aF:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 8) != 0 {
		goto a0
	}
a1:
	dY = m.G1
	if dY == 0 {
		goto c
	}
	goto aG
a0:
	m.StepsLeft = c - 1
	dW = Fn2533(m, p, 98, g, h, ak)
	a = m.M
	c = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		w = aX
		x = bY
		y = aY
		z = s
		A = b0
		B = b1
		C = g
		D = h
		E = b2
		F = b3
		G = b4
		H = b5
		I = b6
		J = b7
		K = b8
		L = 8
		goto a
	}
	goto a1
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+108)) = aY + 1
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+104))
	au = d0 + aY*20
	*(*int32)(unsafe.Add(a, uint32(au)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(au))) = 98
	goto c
aI:
	if h == 1 {
		goto a2
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if h <= d3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
e:
	m.StepsLeft = c
	return g
a2:
	if g == 0 {
		goto e
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b)+19)))
	if 7 < uint32(be) {
		goto e
	}
	d2 = be + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(be<<2+b)+132)) = g
	m.StepsLeft = c
	return g
}
func Fn3290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, r, t, l, aI, y, bb, bc, N, bd, O, be, bf, cB int32
	var cC, cD, cE, cF, cG, cH, z, cI, cJ, bg, cK, bh, P, e, d, Q int32
	var cL, aJ, aK, ak, cM, cN, al, am, aL, aM, cO, cP, bi, bj, cQ, an int32
	var aN, cR, bk, cS, cT, ao, cU, ap, A, c, R, aq, cV, bl, ar, as int32
	var cW, B, n, f, bm, cX, bn, cY, bo, bp, cZ, bq, br, C, D, bs int32
	var c0, bt, c1, c2, c3, at, au, aO, aP, bu, c4, bv, c5, bw, s, aQ int32
	var c6, aR, bx, k, c7, av, c8, aw, c9, by, ax, da, aS, E, bz, bA int32
	var bB, bC, aT, bD, bE, bF, aU, bG, bH, db, S, aV, F, ay, dc, az int32
	var dd, aA, de, aB, df, aW, G, bI, bJ, bK, bL, aX, bM, bN, bO, aY int32
	var bP, bQ, dg, T, bR, bS, aZ, bT, bU, dh, di, a0, aC, bV, a1, dj int32
	var aD, bW, dk, a2, U, V, a3, dl, bX, bY, bZ, dm, b0, b1, b2, dn int32
	var b3, W, H, I, do, X, J, Y, a4, b4, b5, b6, b7, dp, K, a5 int32
	var Z, j, L, dq, dr, b8, ds, a6, dt, b9, du, ca, dv, cb, aE, g int32
	var dw, dx, dy, dz, dA, dB, cc, cd, a7, dC, dD, dE, a8, dF, dG, aF int32
	var dH, dI, aG, dJ, dK, dL, a9, dM, dN, dO, dP, dQ, ce, cf, cg, ch int32
	var dR, dS, ba, dT, dU, dV, u, v, w, dW, ci, o, p, dX, aa, ab int32
	var ac, ad, ae, af, ag, ah, dY, dZ, d0, d1, d2, d3, i, d4, d5, d6 int32
	var cj int32
	var d7, ai, aH, x, aj int64
	_, _ = dN, dP
	q = 0
	ck = m.G1
	if ck == 2 {
		goto l
	}
	r = l0
	t = l1
	l = l2
	aI = l3
	y = l4
	bb = q
	bc = q
	N = q
	bd = q
	O = q
	be = q
	bf = q
	ai = 0
m:
	cB = m.G1
	if cB == 2 {
		goto n
	}
	z = q
o:
	cI = m.G1
	if cI == 0 {
		goto p
	}
	P = bb
	e = bd
	d = be
	Q = bf
q:
	cL = m.G1
	if cL == 0 {
		goto r
	}
	an = P
	aN = bc
	aH = ai
s:
	cR = m.G1
	bk = 0
	if base.B2i32(cR == bk)|base.B2i32(z == bk) != 0 {
		goto t
	}
	ao = aN
u:
	cU = m.G1
	if cU == 0 {
		goto v
	}
w:
	ap = y
	A = an
	c = ao
	R = N
	aq = O
	x = aH
j:
	cV = m.G1
	if cV == 0 {
		goto x
	}
	ar = ap
	as = aq
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	K = t
	a5 = ar
	Z = A
	j = R
	L = as
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	a6 = a5
C:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
E:
	ca = a6
F:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	aE = r
	g = ca
H:
	dw = m.G1
	if dw == 0 {
		goto I
	}
	a7 = aE
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(z == 2) != 0 {
		goto K
	}
L:
	dE = m.G1
	if dE == 0 {
		o = j
		p = d
		goto a
	}
	a8 = a7
k:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	aF = a8
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	aG = aF
P:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(z == 3) != 0 {
		goto Q
	}
	a9 = g
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	cf = aG
T:
	cg = cf
	ch = a9
U:
	dR = m.G1
	if dR == 0 {
		goto V
	}
	ba = cg
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(z == 4) != 0 {
		goto X
	}
Y:
	dV = m.G1
	if dV == 0 {
		o = j
		p = d
		goto a
	}
	u = j
	v = L
	w = d
b:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
	ci = u
aa:
	o = ci
	p = w
a:
	dX = m.G1
	if dX == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 56
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cz = *(*int32)(unsafe.Add(a, uint32(h)+44))
	d7 = *(*int64)(unsafe.Add(a, uint32(h)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = cp
	t = cA
	l = cq
	aI = cr
	y = cs
	bb = ct
	bc = cu
	N = cv
	bd = cw
	O = cx
	be = cy
	bf = cz
	ai = d7
	goto m
c:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ah
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = Q
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = aj
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 56
	m.StepsLeft = b
	return 0
n:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	z = cH
	goto o
p:
	cJ = m.G0
	bg = cJ - 16
	m.G0 = bg
	cK = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	P = base.B2i32(bh != 1)
	e = bh
	d = bg
	Q = cK
	goto q
r:
	if P == 0 {
		goto ac
	}
	if y == 0 {
		goto ad
	}
	bj = e << 2
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	an = cQ
	aN = bj
	aH = base.I64_extend_i32_u(bj)
	goto s
ac:
	aJ = 0
	aK = int32(*(*int16)(unsafe.Add(a, uint32(t)+32)))
	if aK < aJ {
		ap = aK
		A = P
		c = aJ
		R = N
		aq = O
		x = ai
		goto j
	}
	ak = 0
	if Q == ak {
		o = ak
		p = d
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+aK*12)))
	al = cN
	am = Q
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if aL == aM {
		goto af
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+uint32(_consts[36]))))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[36]))))
	if cO != cP {
		ap = al
		A = am
		c = aJ
		R = ak
		aq = aM
		x = ai
		goto j
	}
ag:
	bi = 1
	al = al + bi
	am = am + bi
	goto ae
af:
	if aL == 0 {
		o = ak
		p = d
		goto a
	}
	goto ag
ad:
	ap = y
	A = P
	c = 0
	R = N
	aq = O
	x = ai
	goto j
t:
	m.StepsLeft = b - 1
	cS = Fn2318(m, an, aH)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		aa = r
		ab = t
		ac = y
		ad = an
		ae = aN
		af = N
		ag = O
		aj = aH
		ah = 0
		goto c
	}
	ao = cS
	goto u
v:
	if ao != 0 {
		*(*int32)(unsafe.Add(a, uint32(y))) = ao
		goto w
	}
	o = 1
	p = d
	goto a
x:
	bl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = base.B2i32(bl == 0)
	as = bl
	goto y
z:
	if ar == 0 {
		goto ah
	}
	b4 = ar
	b5 = A
	b6 = as
ai:
	b7 = 1
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(r)+27)))
	K = dp & b7
	a5 = b4
	Z = b5
	j = b7
	L = b6
	goto A
ah:
	B = A
	n = R
	f = as
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	cX = base.B2i32(e != bm)
	if e != bm {
		X = cX
		J = B
		Y = n
		goto d
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(f)+54)))
	cY = base.B2i32(bn == 0)
	if bn == 0 {
		X = cY
		J = B
		Y = n
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if bo != 0 {
		X = bo
		J = B
		Y = n
		goto d
	}
	if Q != 0 {
		goto ak
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	cZ = base.B2i32(bp&3 != 2)
	if bp&3 != 2 {
		X = cZ
		J = B
		Y = n
		goto d
	}
	if c == 0 {
		u = n
		v = f
		w = d
		goto b
	}
	if e <= 0 {
		u = n
		v = f
		w = d
		goto b
	}
	bq = e & 3
	br = 0
	if 4 <= uint32(e) {
		goto al
	}
	au = br
am:
	aO = c + au<<2
	aP = l + au<<3 + 36
	bu = bq
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = c4
	bv = bu - 1
	if bv != 0 {
		aO = aO + 4
		aP = aP + 8
		bu = bv
		goto an
	}
	u = au
	v = f
	w = d
	goto b
ao:
	b4 = X
	b5 = J
	b6 = a4
	goto ai
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a4 != 0 {
		B = J
		n = Y
		f = a4
		goto aj
	}
	goto ao
e:
	do = base.B2i32(e == I)
	if e == I {
		u = H
		v = f
		w = d
		goto b
	}
	X = do
	J = W
	Y = H
	goto d
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bw = n
	s = 0
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*int16)(unsafe.Add(a, uint32(c5+s<<1))))
	if aQ < 0 {
		W = aQ
		H = bw
		I = s
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aR = c6 + aQ*12
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+10)))
	if bx&512 != 0 {
		goto ar
	}
	aZ = 0
as:
	if aZ != 0 {
		goto at
	}
	bT = 27722077
au:
	bU = s << 2
	dh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	di = *(*int32)(unsafe.Add(a, uint32(bU+dh)))
	a0 = bT
	aC = di
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if bV == a1 {
		goto aw
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+uint32(_consts[36]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[36]))))
	if b2 != dn {
		W = aC
		H = b2
		I = s
		goto e
	}
ax:
	b3 = 1
	a0 = a0 + b3
	aC = aC + b3
	goto av
ak:
	if base.B2i32(e <= 0) == 0 {
		goto ap
	}
	W = B
	H = n
	I = 0
	goto e
al:
	C = c
	D = l
	bs = br
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(D+36)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c0
	bt = 4
	c1 = *(*int32)(unsafe.Add(a, uint32(D+44)))
	*(*int32)(unsafe.Add(a, uint32(C+bt))) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(D+52)))
	*(*int32)(unsafe.Add(a, uint32(C+8))) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(D+60)))
	*(*int32)(unsafe.Add(a, uint32(C+12))) = c3
	at = bs + bt
	if e&2147483644 != at {
		C = C + 16
		D = D + 32
		bs = at
		goto ay
	}
	if bq == 0 {
		u = at
		v = f
		w = d
		goto b
	}
	au = at
	goto am
ar:
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	if k&3 == 0 {
		E = k
		goto f
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if c7 == 0 {
		goto az
	}
	av = k + 1
	if av&3 == 0 {
		E = av
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if c8 == 0 {
		S = av
		goto g
	}
	aw = k + 2
	if aw&3 == 0 {
		E = aw
		goto f
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if c9 == 0 {
		S = aw
		goto g
	}
	by = 3
	ax = k + by
	if ax&by == 0 {
		E = ax
		goto f
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if da == 0 {
		S = ax
		goto g
	}
	aS = k + 4
	if aS&3 != 0 {
		S = aS
		goto g
	}
	E = aS
f:
	bz = E - 5
	bA = E - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 4
	bC = bz + bB
	aT = bA + bB
	bD = *(*int32)(unsafe.Add(a, uint32(aT)))
	bE = -2139062144
	if (16843008-bD|bD)&bE == bE {
		bz = bC
		bA = aT
		goto aA
	}
	bF = bC
	aU = aT
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = 1
	bH = bF + bG
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if db != 0 {
		bF = bH
		aU = aU + bG
		goto aB
	}
	S = bH
g:
	aV = S - k
aC:
	F = k + aV
	if bx&4 != 0 {
		goto aD
	}
	bS = F
aE:
	aZ = bS + 1
	goto as
az:
	aV = 0
	goto aC
aD:
	ay = F + 1
	if ay&3 == 0 {
		G = ay
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if dc == 0 {
		goto aF
	}
	az = F + 2
	if az&3 == 0 {
		G = az
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dd == 0 {
		T = az
		goto i
	}
	cj = 3
	aA = F + cj
	if aA&cj == 0 {
		G = aA
		goto h
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if de == 0 {
		T = aA
		goto i
	}
	aB = F + 4
	if aB&3 == 0 {
		G = aB
		goto h
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if df == 0 {
		T = aB
		goto i
	}
	aW = F + 5
	if aW&3 != 0 {
		T = aW
		goto i
	}
	G = aW
h:
	bI = G - 5
	bJ = G - 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aX = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aX
		goto aG
	}
	bO = bL
	aY = aX
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if dg != 0 {
		bO = bQ
		aY = aY + bP
		goto aH
	}
	T = bQ
i:
	bR = T - ay
aI:
	bS = aV + (bR + k) + 1
	goto aE
aF:
	bR = 0
	goto aI
at:
	bT = aZ
	goto au
aw:
	if a1 != 0 {
		goto ax
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aR)))
	aD = 0
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = l + 36 + aD<<3
	dk = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	a2 = dk
	U = dj
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if V == a3 {
		goto aL
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[36]))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+uint32(_consts[36]))))
	dm = base.B2i32(bY != bZ)
	if bY != bZ {
		goto aM
	}
aN:
	b0 = 1
	a2 = a2 + b0
	U = U + b0
	goto aK
aO:
	W = U
	H = dm
	I = s
	goto e
aM:
	b1 = aD + 1
	if b1 != e {
		aD = b1
		goto aJ
	}
	goto aO
aL:
	if a3 != 0 {
		goto aN
	}
	if c != 0 {
		goto aP
	}
aQ:
	if e == aD {
		W = U
		H = V
		I = s
		goto e
	}
	bX = s + 1
	if bX != e {
		bw = V
		s = bX
		goto aq
	}
	u = V
	v = f
	w = d
	goto b
aP:
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(c+bU))) = dl
	goto aQ
B:
	if K != 0 {
		ca = a5
		goto F
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l)))
	b8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ds
	*(*int32)(unsafe.Add(a, uint32(d))) = b8
	a6 = b8
	goto C
D:
	m.StepsLeft = b - 1
	Fn2362(m, r, 25372148, d)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	du = m.G1
	if du == b9 {
		aa = r
		ab = K
		ac = a6
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = b9
		goto c
	}
	goto E
G:
	if c == 0 {
		o = j
		p = d
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	aE = base.B2i32(cb == 0)
	g = cb
	goto H
I:
	if aE != 0 {
		a8 = aE
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(dx) <= uint32(c) {
		goto aR
	}
	dy = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(dy) <= uint32(c) {
		goto aS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(c) < uint32(dA)) {
		dB = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = dB
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = c
		o = j
		p = d
		goto a
	}
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+552))
	cd = base.B2i32(cc == 0)
	if cc == 0 {
		a8 = cd
		goto k
	}
	a7 = cd
	goto J
aS:
	dz = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = c
	o = j
	p = d
	goto a
K:
	m.StepsLeft = b - 1
	Fn2290(m, g, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aa = a7
		ab = K
		ac = g
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = 2
		goto c
	}
	goto L
M:
	dG = *(*int32)(unsafe.Add(a, _consts[37]))
	aF = base.B2i32(dG == 0)
	goto N
O:
	if aF != 0 {
		cg = aF
		ch = g
		goto U
	}
	dI = *(*int32)(unsafe.Add(a, _consts[38]))
	aG = dI
	goto P
Q:
	m.StepsLeft = b - 1
	dK = m.T0[aG].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		aa = aG
		ab = K
		ac = g
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = 3
		goto c
	}
	a9 = dK
	goto R
S:
	dN = 28492568
	dO = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = dO - a9
	dP = 28492604
	dQ = *(*int32)(unsafe.Add(a, _consts[40]))
	ce = dQ - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = ce
	cf = ce
	goto T
V:
	dS = *(*int32)(unsafe.Add(a, _consts[41]))
	ba = dS
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[ba].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aa = ba
		ab = K
		ac = ch
		ad = Z
		ae = c
		af = j
		ag = L
		aj = x
		ah = 4
		goto c
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(aI))) = v
	ci = 0
	goto aa
ab:
	m.G0 = p + 16
	m.StepsLeft = b
	return o
}
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ce, cf, cg, ch, ci, h, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, A, c, au, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, cw, cx, cy, cz, cA, cB, cC, W, cD, cE, bq, br, cF, cG, av int32
	var aw, u, cH, cI, bs, bt, ax, cJ, bu, cK, bv, bw, ay, J, K, f int32
	var L, d, B, t, bx, cL, az, N, cM, cN, by, cO, aA, aB, O, cP int32
	var aC, aD, cQ, bz, cR, P, aE, cS, cT, bA, y, C, X, z, cU, cV int32
	var Y, cW, cX, aF, Z, bB, cY, aa, ab, ac, cZ, bC, c0, c1, ad, c2 int32
	var c3, c4, bD, bE, aG, aH, aI, c5, aJ, Q, ae, c6, c7, c8, c9, da int32
	var db, dc, bF, bG, bH, bI, dd, de, df, dg, dh, af, aK, e, di, dj int32
	var dk, dl, ag, ah, D, dm, aL, dn, do, aM, dp, dq, bJ, ai, bK, dr int32
	var ds, bL, aj, ak, dt, du, dv, dw, bM, v, E, bN, bO, bP, dx, bQ int32
	var bR, R, S, F, dy, aN, bS, dz, al, aO, aP, bT, dA, dB, am, aQ int32
	var aR, bU, dC, dD, an, aS, aT, aU, aV, bV, dE, G, H, ao, aW, dF int32
	var aX, aY, dG, ap, aq, T, U, dH, dI, dJ, bW, dK, aZ, dL, bX, dM int32
	var a0, ar, as, at, dN, i, j, k, g, l, n, dO, bY, a1, dP, bZ int32
	var dQ, b0, b1, dR, b2, dS, dT, a2, a3, a4, a5, a6, a7, a8, dU, dV int32
	var dW, dX, dY, dZ, o, d0, d1, d2 int32
	var a9, d3, d4, d5, b3, b4, b5, d6, d7, ba, bb, b6, b7, bc, b8, b9 int64
	var ca, cb, x, bd, I, V, d8, d9, cc, cd, p, q, r, s, be, bf int64
	w = 0
	a9 = 0
	ce = m.G1
	if ce == 2 {
		goto k
	}
	A = l0
	c = l1
	au = l2
	bg = w
	bh = w
	bi = w
	bj = w
	bk = w
	bl = w
	b3 = a9
	bm = w
	bn = w
	bo = w
	b4 = a9
	bp = w
	b5 = a9
l:
	cw = m.G1
	if cw == 2 {
		goto m
	}
	W = w
n:
	cD = m.G1
	if cD == 0 {
		goto o
	}
	av = bg
	aw = bj
	u = bk
	ba = b3
	bb = b4
p:
	cH = m.G1
	if cH == 0 {
		goto q
	}
	bt = av
	ax = bm
r:
	cJ = m.G1
	if cJ == 0 {
		goto s
	}
	bv = aw
	b7 = ba
	bw = ax
	bc = bb
t:
	ay = bt
	J = bh
	K = bi
	f = bv
	L = bl
	b8 = b7
	d = bw
	B = bn
	t = bo
	bx = bp
	b9 = b5
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto v
	}
	az = ay
	x = b8
	N = bx
	bd = b9
w:
	cM = m.G1
	if cM == 0 {
		goto x
	}
	y = az
	C = J
	X = K
	z = L
	V = bd
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	Y = X
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aa = C
	ab = Y
	ac = B
C:
	cZ = m.G1
	bC = 0
	if base.B2i32(cZ == bC)|base.B2i32(W == bC) != 0 {
		goto D
	}
	ad = aa
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	bE = ad
G:
	aG = bE
	aH = ab
	aI = ac
e:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	cc = x
	cd = V
I:
	aJ = aG
	Q = aH
	p = cc
	ae = aI
	q = cd
f:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	af = y
	aK = aJ
	e = ae
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	ag = af
	ah = aK
	D = Q
M:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(W == 1) != 0 {
		goto N
	}
	aM = ag
O:
	dp = m.G1
	if dp == 0 {
		goto P
	}
	bL = aM
	aj = ah
	ak = D
Q:
	dt = m.G1
	if dt == 0 {
		goto R
	}
	bM = bL
	v = z
S:
	E = bM
	bN = aj
	bO = ak
	bP = t
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto U
	}
	R = bN
	S = bO
	F = bP
V:
	dy = m.G1
	if dy == 0 {
		goto W
	}
	ap = E
	aq = R
	T = S
	U = F
X:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(W == 2) != 0 {
		goto Y
	}
	bW = ap
Z:
	dK = m.G1
	if dK == 0 {
		goto aa
	}
	a0 = bW
	ar = aq
	as = T
	at = U
g:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	i = ar
	j = as
	k = v
	r = p
	g = d
	l = e
	n = at
	s = q
a:
	dO = m.G1
	if dO == 0 {
		goto ac
	}
	bZ = f
ad:
	dQ = m.G1
	if dQ != 0 {
		goto ae
	}
	b0 = g & 65535
af:
	b1 = b0
ag:
	dR = m.G1
	if dR == 0 {
		goto ah
	}
b:
	dT = m.G1
	if dT == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 76
	ci = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	co = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+32))
	d3 = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+48))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+52))
	d4 = *(*int64)(unsafe.Add(a, uint32(h)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+64))
	d5 = *(*int64)(unsafe.Add(a, uint32(h)+68))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	A = cj
	c = cv
	au = ck
	bg = cl
	bh = cm
	bi = cn
	bj = co
	bk = cp
	bl = cq
	b3 = d3
	bm = cr
	bn = cs
	bo = ct
	b4 = d4
	bp = cu
	b5 = d5
	goto l
c:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a8
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = be
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = a6
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = a7
	*(*int64)(unsafe.Add(a, uint32(o)+56)) = bc
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = N
	*(*int64)(unsafe.Add(a, uint32(o)+68)) = bf
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 76
	m.StepsLeft = b
	return
m:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	W = cC
	goto n
o:
	cE = m.G0
	bq = cE - 32
	m.G0 = bq
	d6 = *(*int64)(unsafe.Add(a, uint32(c)))
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	cF = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	av = base.B2i32(1 < cG)
	aw = br
	u = bq
	ba = d6
	bb = d7
	goto p
q:
	if av == 0 {
		goto ak
	}
al:
	bs = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bt = bs
	ax = base.B2i32(0 < bs)
	goto r
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if cI == 0 {
		goto b
	}
	goto al
s:
	bu = 0
	if ax == bu {
		b1 = bu
		goto ag
	}
	b6 = ba | bb
	cK = *(*int32)(unsafe.Add(a, uint32(A)+24))
	bv = cK
	b7 = b6
	bw = 0
	bc = b6 ^ -1
	goto t
v:
	ca = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cb = bc & ca
	az = base.B2i32(cb != 0)
	x = ca
	N = ay
	bd = cb
	goto w
x:
	if az != 0 {
		i = J
		j = K
		k = L
		r = x
		g = d
		l = B
		n = t
		s = bd
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if I&x == 0 {
		i = J
		j = K
		k = L
		r = x
		g = d
		l = B
		n = t
		s = I
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if cN&2 != 0 {
		i = J
		j = K
		k = L
		r = x
		g = d
		l = B
		n = t
		s = I
		goto a
	}
	by = int32(*(*uint16)(unsafe.Add(a, uint32(c)+44)))
	if by != 0 {
		goto am
	}
an:
	cR = *(*int32)(unsafe.Add(a, uint32(A)))
	P = *(*int32)(unsafe.Add(a, uint32(cR)))
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	cS = *(*int32)(unsafe.Add(a, uint32(aE)+320))
	if cS != 0 {
		goto ao
	}
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+396))
	y = P
	C = aE
	X = base.B2i32(bA == 0)
	z = bA
	V = I
	goto y
am:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aA = cO - 4
	aB = by << 2
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(aB+aA)))
	if O == 0 {
		goto h
	}
	cP = base.B2i32(O == f)
	if O == f {
		i = O
		j = cP
		k = aA
		r = x
		g = d
		l = B
		n = t
		s = I
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if aC < 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cQ = base.B2i32(f == aD+aC*48)
	if f == aD+aC*48 {
		i = cQ
		j = aD
		k = aA
		r = x
		g = d
		l = B
		n = t
		s = I
		goto a
	}
h:
	bz = aB - 4
	if bz != 0 {
		aB = bz
		goto aq
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 9
	cT = *(*int32)(unsafe.Add(a, uint32(P)+40))
	*(*int32)(unsafe.Add(a, uint32(P)+40)) = cT + 1
	goto ap
z:
	if X != 0 {
		aJ = C
		Q = X
		p = x
		ae = B
		q = V
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = base.B2i32(cV == 9)
	goto A
B:
	if Y != 0 {
		aG = C
		aH = Y
		aI = B
		goto e
	}
	cX = *(*int32)(unsafe.Add(a, uint32(y)+104))
	aF = cX + 1
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = aF
	Z = *(*int32)(unsafe.Add(a, uint32(C)+404))
	bB = base.B2i32(uint32(aF) < uint32(Z))
	if uint32(aF) < uint32(Z) {
		aJ = C
		Q = bB
		p = x
		ae = Z
		q = V
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C)+400))
	aa = cY
	ab = bB
	ac = Z
	goto C
D:
	m.StepsLeft = b - 1
	c0 = m.T0[z].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		a2 = y
		a3 = aa
		a4 = ab
		a5 = z
		be = x
		a6 = ac
		a7 = t
		bf = V
		a8 = 0
		goto c
	}
	ad = c0
	goto E
F:
	c3 = base.B2i32(ad == 0)
	if ad == 0 {
		aG = c3
		aH = ab
		aI = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 9
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bD = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = bD
	bE = bD
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = 0
	d8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	d9 = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cc = d9
	cd = d8
	goto I
J:
	if p != q {
		goto i
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if c7&63 == 0 {
		goto ar
	}
as:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dc | 8388608
i:
	bF = int32(*(*int16)(unsafe.Add(a, uint32(f)+8)))
	bG = 0
	bH = base.B2i32(bG < bF)
	if bH == bG {
		goto at
	}
	de = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	df = de - 1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(df)
	dg = *(*int32)(unsafe.Add(a, uint32(f)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	af = base.B2i32(dh&130 == 0)
	aK = bH
	e = dg
	goto K
ar:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(c9+da*48)+20)))
	if db&72 != 0 {
		goto i
	}
	goto as
at:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	dd = bI + bF
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dd)
	i = bI
	j = Q
	k = z
	r = p
	g = d
	l = ae
	n = t
	s = q
	goto a
L:
	if af != 0 {
		bL = af
		aj = aK
		ak = Q
		goto Q
	}
	dj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(A)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 0
	ag = dj
	ah = dl
	D = u + 4
	goto M
N:
	aL = 1
	m.StepsLeft = b - 1
	dn = Fn3228(m, ag, D, ah, aL)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == aL {
		a2 = ag
		a3 = ah
		a4 = D
		a5 = z
		be = p
		a6 = e
		a7 = t
		bf = q
		a8 = aL
		goto c
	}
	aM = dn
	goto O
P:
	dq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if uint32(dq+1) < 3 {
		goto au
	}
	bJ = 20
av:
	if aM != 0 {
		goto aw
	}
	ai = 20
ax:
	bK = base.B2i32(uint32(ai) <= uint32(d&65535))
	if uint32(ai) <= uint32(d&65535) {
		i = bK
		j = D
		k = z
		r = p
		g = d
		l = e
		n = t
		s = q
		goto a
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	ds = dr | 8192
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(ds)
	i = bK
	j = D
	k = z
	r = p
	g = ai
	l = e
	n = t
	s = q
	goto a
au:
	bJ = 10
	goto av
aw:
	ai = bJ
	goto ax
R:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if du&1 == 0 {
		i = aj
		j = ak
		k = z
		r = p
		g = d
		l = e
		n = t
		s = q
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dv != 172 {
		i = aj
		j = ak
		k = z
		r = p
		g = d
		l = e
		n = t
		s = q
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = 0
	v = dw
	goto S
U:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+v))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))))
	R = bQ
	S = bR
	F = base.B2i32(bQ != bR)
	goto V
W:
	if F == 0 {
		goto ay
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[36]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[36]))))
	dz = base.B2i32(aN == bS)
	if aN == bS {
		a0 = E
		ar = dz
		as = aN
		at = F
		goto g
	}
	al = 0
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(al+v))))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[43]))))
	bT = base.B2i32(aO == aP)
	if bT == 0 {
		goto aA
	}
	if aO != 0 {
		goto j
	}
	G = aP
	H = bT
	ao = 27740936
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if aW == 0 {
		i = aW
		j = G
		k = v
		r = p
		g = d
		l = e
		n = H
		s = q
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(base.B2i32(aW == 65))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1462
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1543
	dG = base.B2i32(aX == aY)
	if aX == aY {
		i = dG
		j = G
		k = v
		r = p
		g = d
		l = e
		n = H
		s = q
		goto a
	}
	ap = aX
	aq = u + 4
	T = G
	U = H
	goto X
ay:
	if R != 0 {
		a0 = E
		ar = R
		as = S
		at = F
		goto g
	}
	G = S
	H = F
	ao = 27740928
	goto d
aB:
	am = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(am+v))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[44]))))
	bU = base.B2i32(aQ == aR)
	if bU == 0 {
		goto aD
	}
	if aQ == 0 {
		goto aE
	}
aF:
	am = am + 1
	goto aC
j:
	al = al + 1
	goto az
aA:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[36]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[36]))))
	if dA == dB {
		goto j
	}
	goto aB
aE:
	G = aR
	H = bU
	ao = 27740944
	goto d
aD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[36]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[36]))))
	if dC == dD {
		goto aF
	}
	an = 0
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(an+v))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[45]))))
	aU = base.B2i32(aS == aT)
	if aU == 0 {
		goto aH
	}
	if aS == 0 {
		G = aT
		H = aU
		ao = 27740952
		goto d
	}
aI:
	an = an + 1
	goto aG
aH:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[36]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[36]))))
	dE = base.B2i32(aV != bV)
	if aV != bV {
		i = dE
		j = aV
		k = v
		r = p
		g = d
		l = e
		n = aU
		s = q
		goto a
	}
	goto aI
Y:
	m.StepsLeft = b - 1
	dI = Fn2517(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a2 = ap
		a3 = aq
		a4 = T
		a5 = v
		be = p
		a6 = e
		a7 = U
		bf = q
		a8 = 2
		goto c
	}
	bW = dI
	goto Z
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dL = base.B2i32(aZ <= 0)
	if aZ <= 0 {
		i = dL
		j = T
		k = v
		r = p
		g = d
		l = e
		n = U
		s = q
		goto a
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	dM = bX - aZ<<1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dM)
	i = bX
	j = T
	k = v
	r = p
	g = d
	l = e
	n = U
	s = q
	goto a
ab:
	E = a0 + 1
	bN = ar
	bO = as
	bP = at
	goto T
ac:
	bY = f + 48
	a1 = 1
	dP = base.B2i32(a1 < N)
	if a1 < N {
		ay = N - a1
		J = i
		K = j
		f = bY
		L = k
		b8 = r
		d = g
		B = l
		t = n
		bx = dP
		b9 = s
		goto u
	}
	bZ = bY
	goto ad
ae:
	b0 = bZ
	goto af
ah:
	b2 = au - b1
	dS = int32(*(*int16)(unsafe.Add(a, uint32(c)+22)))
	if dS <= b2 {
		goto b
	}
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(b2)
	goto b
ai:
	m.G0 = u + 32
	goto aj
}
func Fn3541(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dn, do, dp, dq, dr, j, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, e, am, o, bG, bH, bI, bJ, an, Q, ay, dC, dD, dE, dF, dG int32
	var dH, dI, k, dJ, bK, bL, bM, H, az, aW, dK, bN, dL, dM, bO, aX int32
	var aY, aZ, dN, bP, bQ, dO, dP, bR, dQ, dR, bS, h, a0, c, dS, bT int32
	var R, a1, dT, dU, dV, bU, bV, bW, bX, a2, a3, a4, dW, dX, dY, dZ int32
	var d0, d1, bY, d2, d3, aA, aB, d4, d5, d6, d7, d8, d9, ea, eb, bZ int32
	var ec, ed, b0, ee, ef, eg, eh, ei, ej, ek, el, b1, em, en, eo, a5 int32
	var b2, ep, b3, U, ao, d, eq, aC, V, a6, er, b4, b5, b6, aD, I int32
	var aE, es, b7, b8, et, a7, b9, a8, a9, ba, bb, eu, ca, ev, ew, cb int32
	var ex, ey, cc, bc, f, J, K, ez, p, cd, eA, eB, ce, eC, cf, bd int32
	var be, bf, eD, eE, eF, eG, eH, eI, cg, eJ, eK, aF, aG, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, ch, eT, eU, ci, eV, eW, eX, eY, eZ, e0, e1 int32
	var e2, cj, e3, e4, e5, bg, e6, ck, W, X, Y, i, F, g, e7, bh int32
	var e8, cl, cm, e9, fa, ap, q, L, fb, aH, fc, cn, fd, fe, bi, ff int32
	var co, bj, fg, cp, bk, fh, fi, fj, r, fk, Z, fl, bl, fm, cq, fn int32
	var fo, fp, fq, fr, cr, fs, ft, aa, bm, fu, fv, fw, fx, fy, fz, fA int32
	var bn, fB, fC, cs, fD, aq, ct, cu, fE, cv, fF, fG, fH, fI, fJ, bo int32
	var fK, cw, fL, l, bp, fM, fN, fO, fP, cx, fQ, cy, bq, fR, cz, fS int32
	var fT, cA, cB, ar, fU, cC, cD, cE, cF, fV, fW, fX, fY, fZ, f0, cG int32
	var f1, f2, f3, f4, f5, cH, br, f6, bs, ab, aI, ac, ad, N, as, f7 int32
	var cI, bt, cJ, cK, cL, cM, bu, bv, cN, aJ, cO, cP, cQ, cR, aK, cS int32
	var at, cT, au, bw, cU, S, bx, cV, by, cW, cX, cY, cZ, bz, bA, aL int32
	var c0, c1, c2, c3, c4, av, c5, bB, bC, ae, f8, c6, c7, c8, c9, da int32
	var bD, db, dc, dd, de, df, dg, dh, di, aw, af, ag, ah, ai, aj, T int32
	var O, f9, aM, ga, gb, gc, aN, aO, ax, aP, aQ, aR, aS, ak, gd, ge int32
	var aT, gf, gg, aU, gh, gi, gj, bE, gk, gl, gm, gn, gp, dj, dk, dl int32
	var dm, gq, gr, bF, gs, gt, s, t, u, v, w, x, y, z, A, B int32
	var C, gu, gv, gw, gx, gy, gz, n, gA, gB, gC int32
	var gD, P, D, al, aV, E int64
	_, _ = gl, gn
	G = 0
	dn = m.G1
	if dn == 2 {
		goto o
	}
	e = l0
	am = l1
	o = l2
	bG = G
	bH = G
	bI = G
	bJ = G
	an = G
	Q = G
	ay = G
	P = 0
p:
	dC = m.G1
	if dC == 2 {
		goto q
	}
	k = G
r:
	dJ = m.G1
	if dJ == 0 {
		goto s
	}
	H = bG
	az = bH
	aW = bI
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	aY = aW
	aZ = bJ
v:
	dN = m.G1
	bP = 0
	if base.B2i32(dN == bP)|base.B2i32(k == bP) != 0 {
		goto w
	}
	bR = aZ
x:
	dQ = m.G1
	if dQ == 0 {
		goto y
	}
	bS = H
z:
	h = bS
	a0 = aY
	c = bR
i:
	dS = m.G1
	if dS == 0 {
		goto A
	}
	R = az
	a1 = a0
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	a3 = R
	a4 = a1
D:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 1) != 0 {
		goto E
	}
	b3 = a4
F:
	U = h
	ao = a3
	d = b3
d:
	eq = m.G1
	if eq == 0 {
		goto G
	}
	aC = am
	V = ao
	a6 = ay
H:
	er = m.G1
	if er == 0 {
		goto I
	}
	aD = aC
	I = U
	aE = an
J:
	es = m.G1
	if es == 0 {
		goto K
	}
	a9 = aD
	ba = aE
	bb = a6
L:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(k == 2) != 0 {
		goto M
	}
	cb = bb
N:
	ex = m.G1
	if ex == 0 {
		goto O
	}
	cc = I
P:
	bc = a9
	f = cc
	J = ba
	K = cb
j:
	ez = m.G1
	if ez == 0 {
		goto Q
	}
	be = bc
	bf = o
R:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(k == 3) != 0 {
		goto S
	}
	ck = V
T:
	W = be
	X = bf
	Y = f
	i = ck
	F = J
	g = K
c:
	e7 = m.G1
	if e7 != 0 {
		goto U
	}
	bh = base.B2i32(c == 0)
V:
	e8 = m.G1
	if e8 == 0 {
		goto W
	}
	ap = bh
	q = X
	L = Y
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	aH = Q
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(k == 4) != 0 {
		goto aa
	}
	bi = ap
ab:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	co = bi
	bj = aH
ad:
	fg = m.G1
	if fg == 0 {
		goto ae
	}
	bk = co
	D = P
af:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(k == 5) != 0 {
		goto ag
	}
	r = bj
ah:
	fk = m.G1
	if fk != 0 {
		goto ai
	}
	Z = base.B2i32(r == 0)
aj:
	fl = m.G1
	if Z|fl == 0 {
		goto ak
	}
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(k == 6) != 0 {
		goto al
	}
am:
	f5 = m.G1
	if f5 == 0 {
		goto an
	}
	br = L
ao:
	f6 = m.G1
	if f6 == 0 {
		goto ap
	}
	dc = Z
	dd = q
	de = br
	df = i
	dg = d
	dh = c
	di = F
aq:
	aw = dc
	af = dd
	ag = de
	ah = df
	ai = dg
	aj = dh
	T = di
	O = r
	al = D
e:
	f9 = m.G1
	if f9 != 0 {
		goto ar
	}
	aM = T - O
as:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(k == 7) != 0 {
		goto at
	}
au:
	gc = m.G1
	if gc == 0 {
		goto av
	}
	aN = aM
	aO = af
	ax = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = T
	ak = O
	aV = al
k:
	gd = m.G1
	if gd == 0 {
		goto aw
	}
	aT = e
ax:
	gf = m.G1
	if gf == 0 {
		goto ay
	}
	aU = aT
az:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(k == 8) != 0 {
		goto aA
	}
	bE = ax
aB:
	gk = m.G1
	if gk == 0 {
		goto aC
	}
	dk = aU
aD:
	dl = dk
	dm = bE
aE:
	gq = m.G1
	if gq == 0 {
		goto aF
	}
	bF = dl
aG:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(k == 9) != 0 {
		goto aH
	}
f:
	m.StepsLeft = b
	return
o:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 48
	dr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(j)))
	dt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	du = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+36))
	gD = *(*int64)(unsafe.Add(a, uint32(j)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = ds
	am = dB
	o = dt
	bG = du
	bH = dv
	bI = dw
	bJ = dx
	an = dy
	Q = dz
	ay = dA
	P = gD
	goto p
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = C
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = E
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 48
	m.StepsLeft = b
	return
q:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	k = dI
	goto r
s:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK)+16)))
	bM = 514
	H = bK
	az = bL
	aW = base.B2i32(bL&bM != bM)
	goto t
u:
	if aW != 0 {
		goto aI
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	dL = base.B2i32(bN != 1)
	if bN == 1 {
		dM = *(*int32)(unsafe.Add(a, uint32(H)+8))
		h = H
		a0 = dL
		c = dM
		goto i
	}
aI:
	bO = 0
	aX = az & 1
	if aX != 0 {
		h = H
		a0 = aX
		c = bO
		goto i
	}
	aY = aX
	aZ = bO
	goto v
w:
	bQ = 1
	m.StepsLeft = b - 1
	dO = Fn2311(m, H, bQ)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bQ {
		s = e
		t = am
		u = o
		v = H
		w = az
		x = aY
		y = aZ
		z = an
		A = Q
		B = ay
		E = P
		C = 0
		goto a
	}
	bR = dO
	goto x
y:
	dR = *(*int32)(unsafe.Add(a, uint32(o)))
	bS = dR
	goto z
A:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	R = bT
	a1 = base.B2i32(bT&2 == 0)
	goto B
C:
	if a1 != 0 {
		goto aJ
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dU == 1 {
		dV = *(*int32)(unsafe.Add(a, uint32(h)+12))
		U = h
		ao = R
		d = dV
		goto d
	}
aJ:
	if R&16 != 0 {
		goto aK
	}
	bX = 0
	a2 = R & 1
	if a2 != 0 {
		U = h
		ao = a2
		d = bX
		goto d
	}
	a3 = a2
	a4 = bX
	goto D
aK:
	bU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bV = base.B2i32(R&1024 == 0)
	if R&1024 == 0 {
		U = h
		ao = bV
		d = bU
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	U = bW
	ao = bV
	d = bU + bW
	goto d
E:
	dX = m.G1
	if dX == 2 {
		goto aL
	}
	aA = h
	aB = 1
aM:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto aN
	}
	bZ = 0
aO:
	if base.B2i32(d4 == 0)|base.B2i32(bZ == 0) != 0 {
		goto aP
	}
	b0 = aB
aQ:
	ee = m.G1
	if ee == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = 1
	ep = m.G1
	if ep == b2 {
		s = e
		t = am
		u = o
		v = h
		w = a3
		x = a4
		y = c
		z = an
		A = Q
		B = ay
		E = P
		C = b2
		goto a
	}
	b3 = a5
	goto F
aL:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	aA = d2
	aB = d3
	goto aM
aS:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aA
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = aB
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	a5 = 0
	goto g
aN:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bZ = eb
	goto aO
aP:
	m.StepsLeft = b - 1
	ec = Fn2311(m, aA, aB)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto aS
	}
	b0 = ec
	goto aQ
aR:
	if b0 != 0 {
		ef = *(*int32)(unsafe.Add(a, uint32(aA)+12))
		a5 = ef
		goto g
	}
	a5 = 0
	goto g
G:
	aC = base.B2i32(am != 2)
	V = 0
	a6 = 25404899
	goto H
I:
	if aC != 0 {
		W = aC
		X = o
		Y = U
		i = V
		F = an
		g = a6
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4)+16)))
	b6 = 514
	aD = b5
	I = b4
	aE = base.B2i32(b5&b6 != b6)
	goto J
K:
	if aE != 0 {
		a7 = aE
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+18)))
	b8 = base.B2i32(b7 != 1)
	if b7 != 1 {
		a7 = b8
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bc = aD
	f = I
	J = b8
	K = et
	goto j
l:
	b9 = 0
	a8 = aD & 1
	if a8 != 0 {
		bc = a8
		f = I
		J = a7
		K = b9
		goto j
	}
	a9 = a8
	ba = a7
	bb = b9
	goto L
M:
	ca = 1
	m.StepsLeft = b - 1
	ev = Fn2311(m, I, ca)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == ca {
		s = e
		t = a9
		u = o
		v = I
		w = V
		x = d
		y = c
		z = ba
		A = Q
		B = bb
		E = P
		C = 2
		goto a
	}
	cb = ev
	goto N
O:
	ey = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cc = ey
	goto P
Q:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if p&2 == 0 {
		goto aT
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	eA = base.B2i32(cd != 1)
	if cd == 1 {
		eB = *(*int32)(unsafe.Add(a, uint32(f)+12))
		W = eA
		X = p
		Y = f
		i = eB
		F = J
		g = K
		goto c
	}
aT:
	if p&16 != 0 {
		goto aU
	}
	bd = p & 1
	if bd != 0 {
		W = bd
		X = p
		Y = f
		i = V
		F = J
		g = K
		goto c
	}
	be = bd
	bf = p
	goto R
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eC = base.B2i32(p&1024 == 0)
	if p&1024 == 0 {
		W = eC
		X = p
		Y = f
		i = ce
		F = J
		g = K
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	W = cf
	X = p
	Y = f
	i = ce + cf
	F = J
	g = K
	goto c
S:
	eE = m.G1
	if eE == 2 {
		goto aV
	}
	aF = f
	aG = 1
aW:
	eL = m.G1
	eM = m.G1
	if eM == 2 {
		goto aX
	}
	ch = 0
aY:
	if base.B2i32(eL == 0)|base.B2i32(ch == 0) != 0 {
		goto aZ
	}
	ci = aG
a0:
	eV = m.G1
	if eV == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e6 = m.G1
	if e6 == 1 {
		s = e
		t = be
		u = bf
		v = f
		w = V
		x = d
		y = c
		z = J
		A = Q
		B = K
		E = P
		C = 3
		goto a
	}
	ck = bg
	goto T
aV:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	eK = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aF = eJ
	aG = eK
	goto aW
a2:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aG
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bg = 0
	goto h
aX:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ch = eS
	goto aY
aZ:
	m.StepsLeft = b - 1
	eT = Fn2311(m, aF, aG)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a2
	}
	ci = eT
	goto a0
a1:
	if ci != 0 {
		eW = *(*int32)(unsafe.Add(a, uint32(aF)+12))
		bg = eW
		goto h
	}
	bg = 0
	goto h
U:
	bh = W
	goto V
W:
	if bh != 0 {
		goto f
	}
	if g == 0 {
		goto f
	}
	cl = base.I32_div_s(d, int32(2))
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+128))
	ap = base.B2i32(cl < fa)
	q = cm
	L = cl
	goto X
Y:
	if ap != 0 {
		co = ap
		bj = Q
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	aH = 0
	goto Z
aa:
	cn = 1
	m.StepsLeft = b - 1
	fd = Fn2366(m, q, 25253090, -1, cn, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == cn {
		s = e
		t = ap
		u = q
		v = L
		w = i
		x = d
		y = c
		z = F
		A = aH
		B = g
		E = P
		C = 4
		goto a
	}
	bi = fd
	goto ab
ac:
	aw = bi
	af = q
	ag = L
	ah = i
	ai = d
	aj = c
	T = 0
	O = aH
	al = P
	goto e
ae:
	cp = L + 1
	bk = cp
	D = base.I64_extend_i32_s(cp)
	goto af
ag:
	m.StepsLeft = b - 1
	fi = Fn2302(m, D)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		s = e
		t = bk
		u = q
		v = L
		w = i
		x = d
		y = c
		z = F
		A = bj
		B = g
		E = D
		C = 5
		goto a
	}
	r = fi
	goto ah
ai:
	Z = bk
	goto aj
ak:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bl != 0 {
		br = bl
		goto ao
	}
	aw = Z
	af = q
	ag = bl
	ah = i
	ai = d
	aj = c
	T = r
	O = r
	al = D
	goto e
al:
	cq = 0
	fn = m.G1
	if fn == 2 {
		goto a3
	}
	aa = e
	bm = cq
a4:
	fu = m.G1
	if fu == 2 {
		goto a5
	}
	bn = cq
a6:
	fB = m.G1
	fC = m.G1
	if fC != 0 {
		goto a7
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+17)))
	aq = cs
	ct = base.B2i32(fD&144 == 0)
a8:
	if ct != 0 {
		goto a9
	}
	cu = 1
ba:
	if cu != 0 {
		goto bb
	}
bc:
	fI = m.G1
	if fI == 0 {
		goto bd
	}
be:
	bo = aq
bf:
	fK = m.G1
	if fK == 0 {
		goto bg
	}
	l = aa
	bp = bo
bh:
	fM = m.G1
	if fM == 0 {
		goto bi
	}
	bq = bp
bj:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bn == 1) != 0 {
		goto bk
	}
bl:
	fT = m.G1
	if fT == 0 {
		goto bm
	}
b:
	f4 = m.G1
	if f4 == 1 {
		s = e
		t = Z
		u = q
		v = L
		w = i
		x = d
		y = c
		z = F
		A = r
		B = g
		E = D
		C = 6
		goto a
	}
	goto am
a3:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 8
	fr = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ft = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aa = fs
	bm = ft
	goto a4
m:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = cF
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cD
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = cE
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 8
	goto b
a5:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bn = fA
	goto a6
a7:
	aq = bm
	ct = bm
	goto a8
a9:
	cu = fB
	goto ba
bb:
	fE = m.G1
	cv = 0
	if base.B2i32(fE == cv)|base.B2i32(bn == cv) != 0 {
		goto bn
	}
bo:
	fG = m.G1
	if fG == 0 {
		goto bp
	}
	goto bc
bn:
	m.StepsLeft = b - 1
	Fn2367(m, aq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		cD = aa
		cE = aq
		cF = 0
		goto m
	}
	goto bo
bp:
	fH = *(*int32)(unsafe.Add(a, uint32(aa)))
	bo = fH
	goto bf
bd:
	fJ = 1
	*(*uint16)(unsafe.Add(a, uint32(aq)+16)) = uint16(fJ)
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+83)))
	l = cw
	bp = fL
	goto bh
bi:
	if bp != 0 {
		goto b
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l)+84)))
	if fN != 0 {
		goto b
	}
	fO = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+83)) = uint8(fO)
	fP = *(*int32)(unsafe.Add(a, uint32(l)+220))
	if 0 < fP {
		goto bq
	}
br:
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+332)) = uint16(cx)
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+328))
	*(*int32)(unsafe.Add(a, uint32(l)+328)) = fQ + 1
	cy = *(*int32)(unsafe.Add(a, uint32(l)+288))
	if cy == cx {
		goto b
	}
	bq = cy
	goto bj
bq:
	*(*int32)(unsafe.Add(a, uint32(l)+320)) = 1
	goto br
bk:
	m.StepsLeft = b - 1
	Fn2362(m, bq, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fS = m.G1
	if fS == cz {
		cD = l
		cE = bq
		cF = cz
		goto m
	}
	goto bl
bm:
	cA = *(*int32)(unsafe.Add(a, uint32(l)+288))
	*(*int32)(unsafe.Add(a, uint32(cA)+12)) = 7
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+164))
	if cB == 0 {
		goto b
	}
	ar = cB
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = 7
	fU = *(*int32)(unsafe.Add(a, uint32(ar)+40))
	*(*int32)(unsafe.Add(a, uint32(ar)+40)) = fU + 1
	cC = *(*int32)(unsafe.Add(a, uint32(ar)+164))
	if cC != 0 {
		ar = cC
		goto bs
	}
	goto b
an:
	cH = 0
	aw = Z
	af = q
	ag = L
	ah = i
	ai = d
	aj = c
	T = cH
	O = cH
	al = D
	goto e
ap:
	bs = q
	ab = br
	aI = d
	ac = c
	ad = r
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = ac + 1
	as = ab & 255
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[46]))))
	if f7&8 == 0 {
		goto bt
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[46]))))
	if f8&8 == 0 {
		aN = as
		aO = ae
		ax = ab
		aP = N
		aQ = aI
		aR = ac
		aS = ad
		ak = r
		aV = D
		goto k
	}
	c6 = 25
	c7 = 31
	c8 = 9
	c9 = (ae<<(uint(c6)%32)>>(uint(c7)%32)&c8+ae)&15 | (ab+as<<(uint(c6)%32)>>(uint(c7)%32)&c8)<<4
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(c9)
	da = ad + 1
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+2)))
	db = ac + 2
	if bD != 0 {
		bs = ae
		ab = bD
		ac = db
		ad = da
		goto n
	}
	dc = c9
	dd = ae
	de = bD
	df = N
	dg = aI
	dh = db
	di = da
	goto aq
bt:
	if uint32(ab&255) < 192 {
		goto bu
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[47]))))
	bt = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if -65 < bt {
		goto bv
	}
	cJ = bt
	cK = cI
	cL = N
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = cJ&63 | cK<<6
	bu = cL + 1
	bv = int32(*(*int8)(unsafe.Add(a, uint32(bu))))
	if bv < -64 {
		cJ = bv
		cK = cM
		cL = bu
		goto bw
	}
	cN = bv
	aJ = cM
	cO = bu
bx:
	cP = 65533
	if aJ&-2048 == 55296 {
		goto by
	}
	cQ = aJ
bz:
	if uint32(aJ) < 128 {
		goto bA
	}
	cR = cQ
bB:
	aK = cR
	cS = cN
	at = cO
bC:
	cT = cS
	au = g
	bw = N
	cU = aI
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i+g) <= uint32(au) {
		aN = aK
		aO = cT
		ax = au
		aP = bw
		aQ = cU
		aR = at
		aS = ad
		ak = r
		aV = D
		goto k
	}
	S = au + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if uint32(bx) < 192 {
		goto bE
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[47]))))
	by = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if -65 < by {
		goto bF
	}
	cW = cV
	cX = S
	cY = by
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = cY&63 | cW<<6
	bz = cX + 1
	bA = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	if bA < -64 {
		cW = cZ
		cX = bz
		cY = bA
		goto bG
	}
	aL = cZ
	c0 = bz
	c1 = bA
bH:
	c2 = 65533
	if aL&-2048 == 55296 {
		goto bI
	}
	c3 = aL
bJ:
	if uint32(aL) < 128 {
		goto bK
	}
	c4 = c3
bL:
	av = c4
	c5 = c0
	bB = c1
bM:
	if aK != av {
		cT = av
		au = c5
		bw = bB
		cU = S
		goto bD
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bC != 0 {
		bs = av
		ab = bC
		aI = S
		ac = at
		goto n
	}
	aw = aK
	af = av
	ag = bC
	ah = bB
	ai = S
	aj = at
	T = ad
	O = r
	al = D
	goto e
bu:
	aK = as
	cS = bs
	at = N
	goto bC
bv:
	cN = bt
	aJ = cI
	cO = N
	goto bx
by:
	cQ = cP
	goto bz
bA:
	cR = cP
	goto bB
bE:
	av = bx
	c5 = S
	bB = bw
	goto bM
bF:
	aL = cV
	c0 = S
	c1 = by
	goto bH
bI:
	c3 = c2
	goto bJ
bK:
	c4 = c2
	goto bL
ar:
	aM = aw
	goto as
at:
	m.StepsLeft = b - 1
	Fn2451(m, e, O, aM, 0, 1448)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		s = e
		t = aM
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = T
		A = O
		B = g
		E = al
		C = 7
		goto a
	}
	goto au
av:
	m.StepsLeft = b
	return
aw:
	ge = *(*int32)(unsafe.Add(a, _consts[37]))
	aT = base.B2i32(ge == 0)
	goto ax
ay:
	if aT != 0 {
		dl = aT
		dm = ax
		goto aE
	}
	gg = *(*int32)(unsafe.Add(a, _consts[38]))
	aU = gg
	goto az
aA:
	m.StepsLeft = b - 1
	gi = m.T0[aU].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		s = aU
		t = aN
		u = aO
		v = ax
		w = aP
		x = aQ
		y = aR
		z = aS
		A = ak
		B = g
		E = aV
		C = 8
		goto a
	}
	bE = gi
	goto aB
aC:
	gl = 28492568
	gm = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = gm - bE
	gn = 28492604
	gp = *(*int32)(unsafe.Add(a, _consts[40]))
	dj = gp - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = dj
	dk = dj
	goto aD
aF:
	gr = *(*int32)(unsafe.Add(a, _consts[41]))
	bF = gr
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[bF].(func(*base.Module, int32))(m, ak)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		s = bF
		t = aN
		u = aO
		v = dm
		w = aP
		x = aQ
		y = aR
		z = aS
		A = ak
		B = g
		E = aV
		C = 9
		goto a
	}
	goto f
	goto f
}
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var a7, cu, cv, ar, as, cw, a8, a9, N, at, cx, ba, O, cy, bb, C int64
	var au, cz, j, bc, av, bd, be, bf, D, aw, bg, P, bh, o, cA, bi int64
	var cB, E, Q, R, u, ax, bj, cC, bk, cD, h, bl, cE, cF, cG, bm int64
	var cH, i, S, bn, bo, cI, T, U int64
	var ay, cJ, cK, cL, cM, cN, k, cO, cP, cQ, cR, cS, v, bp, l, bq int32
	var br, cT, cU, cV, cW, cX, cY, cZ, F, c0, c1, bs, bt, c2, e, V int32
	var W, c3, bu, c4, bv, az, c5, c6, c7, c8, c9, X, da, db, dc, dd int32
	var Y, p, bw, bx, de, df, dg, dh, di, dj, dk, aA, dl, dm, Z, g int32
	var dn, do, aa, dp, by, dq, bz, dr, ds, dt, du, dv, bA, aB, dw, dx int32
	var G, dy, bB, dz, dA, bC, dB, bD, dC, dD, bE, dE, bF, bG, aC, dF int32
	var dG, dH, dI, bH, bI, bJ, dJ, dK, dL, dM, dN, dO, ab, dP, dQ, dR int32
	var ac, dS, aD, dT, bK, dU, dV, bL, b, dW, bM, H, w, dX, bN, dY int32
	var bO, dZ, d0, d1, aE, d2, d3, ad, d4, ae, d5, d6, bP, bQ, x, y int32
	var af, d7, bR, ag, aF, aG, aH, d8, d9, ah, ai, ea, bS, bT, bU, I int32
	var bV, bW, eb, q, aI, ec, ed, bX, J, ee, ef, eg, eh, aj, bY, bZ int32
	var ei, r, aJ, ej, ek, b0, K, el, em, en, eo, ep, c, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, eq, ca, cb, cc, z, ak, aK, er, es, et int32
	var eu, cd, ce, cf, aL, ev, s, aM, ew, ex, cg, L, ey, ez, eA, eB int32
	var eC, eD, eE, d, ch, ci, cj, ck, cl, cm, cn, co, cp, eF, al, am int32
	var an, ao, ap, eG, eH, eI, eJ, eK, eL, n, eM, eN, eO int32
	var eP, A, aN, aO, eQ, eR, cq, t, aP, eS, eT, eU, eV, eW, cr, aQ float64
	var aR, aS, aT, aU, eX, eY, eZ, e0, e1, aV, aW, e2, e3, e4, e5, e6 float64
	var aX, aY, e7, e8, e9, fa, fb, fc, fd, cs, B, aZ, fe, ff, fg, fh float64
	var fi, a0, ct, a1, a2, fj, fk, fl, fm, fn, a3, a4, fo, fp, fq, fr float64
	var fs, a5, a6, ft, fu, fv, fw, fx, aq float64
	_, _, _ = eh, eo, eB
	a7 = 0
	ay = 0
	cJ = m.G1
	if cJ == 2 {
		goto n
	}
	v = l0
	bp = l1
	l = l2
	ar = a7
	bq = ay
	A = float64(0)
	as = a7
	br = ay
o:
	cT = m.G1
	if cT == 2 {
		goto p
	}
	F = ay
q:
	c0 = m.G1
	if c0 == 0 {
		goto r
	}
	e = bp
	V = bq
	W = br
s:
	c3 = m.G1
	if W != 0 {
		goto t
	}
	bu = 1
u:
	if bu != 0 {
		goto v
	}
	bK = v
w:
	dU = m.G1
	if dU == 0 {
		goto x
	}
	bL = bK
y:
	b = bL
z:
	dW = m.G1
	if dW == 0 {
		goto A
	}
	N = ar
	H = V
	at = as
	w = W
B:
	dX = m.G1
	if w != 0 {
		goto C
	}
	bN = 1
D:
	if bN != 0 {
		goto E
	}
	O = N
F:
	d1 = m.G1
	if d1 != 0 {
		goto G
	}
	aE = base.B2i32(b == 0)
H:
	d2 = m.G1
	if d2 == 0 {
		goto I
	}
	C = O
	ad = aE
	au = at
J:
	d4 = m.G1
	if d4 == 0 {
		goto K
	}
	ae = ad
	j = au
L:
	d5 = m.G1
	if d5 == 0 {
		goto M
	}
	x = l
	D = C
	y = ae
	aO = A
	aw = j
	af = w
N:
	d7 = m.G1
	if d7 == 0 {
		goto O
	}
	aG = y
	aH = af
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(F == 2) != 0 {
		goto Q
	}
	cq = aO
R:
	P = D
	ah = aG
	ai = aH
	t = cq
g:
	ea = m.G1
	if ea == 0 {
		goto S
	}
	I = x
	bh = P
	bV = ah
	cr = t
	o = aw
	bW = ai
T:
	eb = m.G1
	if eb == 0 {
		goto U
	}
	aj = I
	ax = bh
	bY = bV
	aR = cr
	bj = o
	bZ = bW
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
	z = aj
	ak = bY
	aK = bZ
X:
	er = m.G1
	if er == 0 {
		goto Y
	}
Z:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(F == 3) != 0 {
		goto aa
	}
	cs = aR
ab:
	B = cs
h:
	eu = m.G1
	if eu == 0 {
		goto ac
	}
	aL = z
i:
	ev = m.G1
	if ev == 0 {
		goto ad
	}
a:
	eF = m.G1
	if eF == 0 {
		goto ae
	}
af:
	m.StepsLeft = f
	return
n:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 44
	cN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(k)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	eP = *(*float64)(unsafe.Add(a, uint32(k)+24))
	cv = *(*int64)(unsafe.Add(a, uint32(k)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	v = cO
	bp = cS
	l = cP
	ar = cu
	bq = cQ
	A = eP
	as = cv
	br = cR
	goto o
e:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = ap
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = an
	*(*float64)(unsafe.Add(a, uint32(n)+24)) = aq
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = ao
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 44
	m.StepsLeft = f
	return
p:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	F = cZ
	goto q
r:
	c1 = m.G0
	bs = c1 - 32
	m.G0 = bs
	bt = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c2 = int32(*(*int16)(unsafe.Add(a, uint32(bt)+16)))
	e = bs
	V = bt
	W = base.B2i32(c2 < 0)
	goto s
t:
	bu = c3
	goto u
v:
	c4 = m.G1
	bv = 0
	if base.B2i32(c4 == bv)|base.B2i32(F == bv) != 0 {
		goto ag
	}
	aD = v
ah:
	dT = m.G1
	if dT == 0 {
		b = aD
		goto z
	}
	bK = aD
	goto w
ag:
	az = 0
	c5 = m.G1
	if c5 == 2 {
		goto ai
	}
	Y = v
	p = 40
	bw = az
	bx = az
aj:
	de = m.G1
	if de == 2 {
		goto ak
	}
	aA = az
al:
	dl = m.G1
	if dl == 0 {
		goto am
	}
	Z = bw
	g = bx
an:
	dn = m.G1
	if dn == 0 {
		goto ao
	}
	aa = Y
ap:
	dp = m.G1
	if aa != 0 {
		goto aq
	}
	by = 1
ar:
	if by != 0 {
		goto as
	}
at:
	dt = m.G1
	if dt == 0 {
		goto au
	}
j:
	dv = m.G1
	if dv == 0 {
		goto av
	}
	aB = aa
aw:
	dw = m.G1
	if dw == 0 {
		goto ax
	}
	G = Z
ay:
	dy = m.G1
	if G != 0 {
		goto az
	}
	bB = 1
aA:
	if bB != 0 {
		goto aB
	}
	bE = G
aC:
	dE = m.G1
	if dE == 0 {
		goto aD
	}
	bG = bE
aE:
	aC = bG
aF:
	dF = m.G1
	if dF == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dS = m.G1
	if dS == 1 {
		al = v
		am = l
		T = ar
		an = V
		aq = A
		U = as
		ao = W
		ap = 0
		goto e
	}
	aD = ac
	goto ah
ai:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(X)))
	db = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = da
	p = db
	bw = dd
	bx = dc
	goto aj
k:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bJ
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bI
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	ac = 0
	goto f
ak:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aA = dk
	goto al
am:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = base.B2i32(0 < p)
	g = dm
	goto an
ao:
	if Z != 0 {
		aB = Y
		goto aw
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
	aa = base.B2i32(do&144 == 0)
	goto ap
aq:
	by = dp
	goto ar
as:
	dq = m.G1
	bz = 0
	if base.B2i32(dq == bz)|base.B2i32(aA == bz) != 0 {
		goto aH
	}
aI:
	ds = m.G1
	if ds == 0 {
		goto j
	}
	goto at
aH:
	m.StepsLeft = f - 1
	Fn2367(m, g)
	a = m.M
	f = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bH = aa
		bI = Z
		bJ = 0
		goto k
	}
	goto aI
au:
	du = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(du)
	goto j
av:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bA
	ac = bA
	goto f
ax:
	dx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	G = base.B2i32(p <= dx)
	goto ay
az:
	bB = dy
	goto aA
aB:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(aA == 1) != 0 {
		goto aJ
	}
	bD = G
aK:
	dC = m.G1
	if dC == 0 {
		goto aL
	}
	bE = bD
	goto aC
aJ:
	m.StepsLeft = f - 1
	dA = Fn2363(m, g, p, 0)
	a = m.M
	f = m.StepsLeft
	bC = 1
	dB = m.G1
	if dB == bC {
		bH = aB
		bI = G
		bJ = bC
		goto k
	}
	bD = dA
	goto aK
aL:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aC = dD
	goto aF
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bF
	bG = bF
	goto aE
aG:
	dG = 32768
	*(*uint16)(unsafe.Add(a, uint32(g)+16)) = uint16(dG)
	dH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = dH
	if aC == 0 {
		goto aM
	}
	if p != 0 {
		goto aN
	}
aO:
	dI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = dI
	goto f
aM:
	ac = 0
	goto f
aN:
	base.MemoryFill(m, aC, int32(0), p)
	goto aO
x:
	dV = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bL = dV
	goto y
A:
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = int64(*(*uint16)(unsafe.Add(a, uint32(bM)+16)))
	a8 = int64(1) << (uint(cw) % 64)
	a9 = a8 & 1125899907104772
	N = a8
	H = bM
	at = a9
	w = base.B2i32(a9 == 0)
	goto B
C:
	bN = dX
	goto D
E:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(F == 1) != 0 {
		goto aP
	}
aQ:
	d0 = m.G1
	if d0 != 0 {
		goto aR
	}
	cx = int64(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	ba = int64(1) << (uint(cx) % 64)
aS:
	O = ba
	goto F
aP:
	m.StepsLeft = f - 1
	Fn2509(m, H, 0)
	a = m.M
	f = m.StepsLeft
	bO = 1
	dZ = m.G1
	if dZ == bO {
		al = b
		am = l
		T = N
		an = H
		aq = A
		U = at
		ao = w
		ap = bO
		goto e
	}
	goto aQ
aR:
	ba = N
	goto aS
G:
	aE = H
	goto H
I:
	if aE != 0 {
		goto a
	}
	if O&6148914691236517205 == 0 {
		goto a
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bb = cy + 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bb
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	C = O & 1347440720
	ad = d3
	au = bb
	goto J
K:
	if ad != 0 {
		aj = l
		ax = C
		bY = ad
		aR = A
		bj = au
		bZ = w
		goto V
	}
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ae = base.B2i32(C != 0)
	j = cz
	goto L
M:
	if ae != 0 {
		I = l
		bh = C
		bV = ae
		cr = A
		o = j
		bW = w
		goto T
	}
	bc = j - 4503599627370496
	if uint64(bc) <= 18437736874454810624 {
		goto aT
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(j)
	be = bc
	bf = j
	aN = float64(0)
aU:
	d6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(d6)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = aN
	bP = *(*int32)(unsafe.Add(a, uint32(l)))
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(bP)+16)))
	x = bP
	D = be
	y = bQ
	aO = aN
	aw = bf
	af = base.B2i32(bQ&8 == 0)
	goto N
aT:
	av = base.I64_rem_s(j, int64(16384))
	bd = j - av
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(bd)
	be = av
	bf = bd
	aN = base.F64_convert_i64_s(av)
	goto aU
O:
	if af == 0 {
		goto aV
	}
	bR = 0
	ag = base.B2i32(y&36 == bR)
	if ag == bR {
		goto aW
	}
	aF = y & 18
	if aF == 0 {
		P = D
		ah = aF
		ai = ag
		t = float64(0)
		goto g
	}
	aG = aF
	aH = ag
	goto P
aV:
	eQ = *(*float64)(unsafe.Add(a, uint32(x)))
	P = D
	ah = y
	ai = af
	t = eQ
	goto g
aW:
	bg = *(*int64)(unsafe.Add(a, uint32(x)))
	P = bg
	ah = y
	ai = ag
	t = base.F64_convert_i64_s(bg)
	goto g
Q:
	m.StepsLeft = f - 1
	eR = Fn2310(m, x)
	a = m.M
	f = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		al = b
		am = x
		T = D
		an = aG
		aq = aO
		U = aw
		ao = aH
		ap = 2
		goto e
	}
	cq = eR
	goto R
S:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = t
	aP = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aP
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aP, t)
	bS = base.F64_gt(base.F64_abs(aP), base.F64_abs(t))
	if bS != 0 {
		goto aX
	}
	bT = e + 24
aY:
	eS = *(*float64)(unsafe.Add(a, uint32(bT)))
	eT = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if bS != 0 {
		goto aZ
	}
	bU = e + 16
a0:
	eU = *(*float64)(unsafe.Add(a, uint32(bU)))
	eV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eT, base.F64_add(eU, base.F64_sub(eS, eV)))
	eW = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = eW
	goto a
aX:
	bT = e + 16
	goto aY
aZ:
	bU = e + 24
	goto a0
U:
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(q)+16)))
	if aI&36 != 0 {
		goto a1
	}
	if aI&8 != 0 {
		goto a2
	}
	bi = 0
	if aI&18 == 0 {
		u = bi
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ec == 0 {
		u = bi
		goto b
	}
	ed = m.G0
	bX = 16
	J = ed - bX
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(q)+18)))
	m.StepsLeft = f - 1
	eh = Fn2511(m, ee, J+8, ef, eg)
	a = m.M
	f = m.StepsLeft
	cB = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + bX
	E = cB
l:
	if E < 0 {
		R = E
		goto m
	}
	Q = E
a3:
	if o <= 0 {
		u = Q
		goto b
	}
	if uint64(Q) <= uint64(o^9223372036854775807) {
		u = Q
		goto b
	}
	aL = I
	goto i
b:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u + o
	goto a
m:
	if 0 <= o {
		u = R
		goto b
	}
	if R+1 < -9223372036854775807-o {
		aL = I
		goto i
	}
	u = R
	goto b
a1:
	cA = *(*int64)(unsafe.Add(a, uint32(q)))
	E = cA
	goto l
a2:
	aQ = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(aQ, float64(-9.223372036854775e+18)) != 0 {
		R = int64(-9223372036854775807 - 1)
		goto m
	}
	if base.F64_gt(aQ, float64(9.223372036854775e+18)) != 0 {
		Q = 9223372036854775807
		goto a3
	}
	E = base.I64_trunc_sat_f64_s(aQ)
	goto l
W:
	if ax == 0 {
		ca = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(ca)
		cb = *(*int32)(unsafe.Add(a, uint32(aj)))
		cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+16)))
		z = cb
		ak = cc
		aK = base.B2i32(cc&8 == ca)
		goto X
	}
	r = *(*int32)(unsafe.Add(a, uint32(aj)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+16)))
	if aJ&36 != 0 {
		goto a4
	}
	if aJ&8 != 0 {
		goto a5
	}
	bk = 0
	if aJ&18 == 0 {
		h = bk
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ej == 0 {
		h = bk
		goto c
	}
	ek = m.G0
	b0 = 16
	K = ek - b0
	m.G0 = K
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = 0
	el = *(*int32)(unsafe.Add(a, uint32(r)+8))
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r)+18)))
	m.StepsLeft = f - 1
	eo = Fn2511(m, el, K+8, em, en)
	a = m.M
	f = m.StepsLeft
	cD = *(*int64)(unsafe.Add(a, uint32(K)+8))
	m.G0 = K + b0
	h = cD
c:
	ep = m.G0
	c = ep - 32
	if uint64(h-4503599627370496) <= 18437736874454810624 {
		goto a6
	}
	aX = base.F64_convert_i64_s(h)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aX
	aY = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aY
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aY, aX)
	b7 = base.F64_gt(base.F64_abs(aY), base.F64_abs(aX))
	if b7 != 0 {
		goto a7
	}
	b8 = c + 24
a8:
	e7 = *(*float64)(unsafe.Add(a, uint32(b8)))
	e8 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b7 != 0 {
		goto a9
	}
	b9 = c + 16
ba:
	e9 = *(*float64)(unsafe.Add(a, uint32(b9)))
	fa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e8, base.F64_add(e9, base.F64_sub(e7, fa)))
	fb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fb
bb:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if eq == 0 {
		goto a
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cE + h
	goto a
a4:
	cC = *(*int64)(unsafe.Add(a, uint32(r)))
	h = cC
	goto c
a5:
	aS = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(aS, float64(-9.223372036854775e+18)) != 0 {
		goto bc
	}
	if base.F64_gt(aS, float64(9.223372036854775e+18)) != 0 {
		goto bd
	}
	h = base.I64_trunc_sat_f64_s(aS)
	goto c
bc:
	h = int64(-9223372036854775807 - 1)
	goto c
bd:
	h = 9223372036854775807
	goto c
a6:
	bl = base.I64_rem_s(h, int64(16384))
	aT = base.F64_convert_i64_s(h - bl)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aT
	aU = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aU
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aU, aT)
	b1 = base.F64_gt(base.F64_abs(aU), base.F64_abs(aT))
	if b1 != 0 {
		goto be
	}
	b2 = c + 24
bf:
	eX = *(*float64)(unsafe.Add(a, uint32(b2)))
	eY = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b1 != 0 {
		goto bg
	}
	b3 = c + 16
bh:
	eZ = *(*float64)(unsafe.Add(a, uint32(b3)))
	e0 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(eY, base.F64_add(eZ, base.F64_sub(eX, e0)))
	e1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e1
	aV = base.F64_convert_i64_s(bl)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aV
	aW = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = aW
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(aW, aV)
	b4 = base.F64_gt(base.F64_abs(aW), base.F64_abs(aV))
	if b4 != 0 {
		goto bi
	}
	b5 = c + 24
bj:
	e2 = *(*float64)(unsafe.Add(a, uint32(b5)))
	e3 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if b4 != 0 {
		goto bk
	}
	b6 = c + 16
bl:
	e4 = *(*float64)(unsafe.Add(a, uint32(b6)))
	e5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(e3, base.F64_add(e4, base.F64_sub(e2, e5)))
	e6 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = e6
	goto bb
be:
	b2 = c + 16
	goto bf
bg:
	b3 = c + 24
	goto bh
bi:
	b5 = c + 16
	goto bj
bk:
	b6 = c + 24
	goto bl
a7:
	b8 = c + 16
	goto a8
a9:
	b9 = c + 24
	goto ba
Y:
	if aK == 0 {
		goto bm
	}
	if ak&36 != 0 {
		goto bn
	}
	if ak&18 == 0 {
		B = float64(0)
		goto h
	}
	goto Z
bm:
	fc = *(*float64)(unsafe.Add(a, uint32(z)))
	B = fc
	goto h
bn:
	cF = *(*int64)(unsafe.Add(a, uint32(z)))
	B = base.F64_convert_i64_s(cF)
	goto h
aa:
	m.StepsLeft = f - 1
	fd = Fn2310(m, z)
	a = m.M
	f = m.StepsLeft
	et = m.G1
	if et == 1 {
		al = b
		am = z
		T = ax
		an = ak
		aq = aR
		U = bj
		ao = aK
		ap = 3
		goto e
	}
	cs = fd
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = B
	aZ = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(e)+16)) = aZ
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = base.F64_add(aZ, B)
	cd = base.F64_gt(base.F64_abs(aZ), base.F64_abs(B))
	if cd != 0 {
		goto bo
	}
	ce = e + 24
bp:
	fe = *(*float64)(unsafe.Add(a, uint32(ce)))
	ff = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cd != 0 {
		goto bq
	}
	cf = e + 16
br:
	fg = *(*float64)(unsafe.Add(a, uint32(cf)))
	fh = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(ff, base.F64_add(fg, base.F64_sub(fe, fh)))
	fi = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fi
	goto a
bo:
	ce = e + 16
	goto bp
bq:
	cf = e + 24
	goto br
ad:
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(s)+16)))
	if aM&36 != 0 {
		goto bs
	}
	if aM&8 != 0 {
		goto bt
	}
	bm = 0
	if aM&18 == 0 {
		i = bm
		goto d
	}
	ew = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ew == 0 {
		i = bm
		goto d
	}
	ex = m.G0
	cg = 16
	L = ex - cg
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(s)+12))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(s)+18)))
	m.StepsLeft = f - 1
	eB = Fn2511(m, ey, L+8, ez, eA)
	a = m.M
	f = m.StepsLeft
	cH = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + cg
	i = cH
d:
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+33)) = uint8(eC)
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(S-4503599627370496) <= 18437736874454810624 {
		goto bu
	}
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(S)
	ct = float64(0)
bv:
	eD = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(eD)
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = ct
	eE = m.G0
	d = eE - 32
	if uint64(i-4503599627370496) <= 18437736874454810624 {
		goto bw
	}
	a5 = base.F64_convert_i64_s(i)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a5
	a6 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a6
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a6, a5)
	cn = base.F64_gt(base.F64_abs(a6), base.F64_abs(a5))
	if cn != 0 {
		goto bx
	}
	co = d + 24
by:
	ft = *(*float64)(unsafe.Add(a, uint32(co)))
	fu = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if cn != 0 {
		goto bz
	}
	cp = d + 16
bA:
	fv = *(*float64)(unsafe.Add(a, uint32(cp)))
	fw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fu, base.F64_add(fv, base.F64_sub(ft, fw)))
	fx = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fx
bB:
	cI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cI + i
	goto a
bs:
	cG = *(*int64)(unsafe.Add(a, uint32(s)))
	i = cG
	goto d
bt:
	a0 = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(a0, float64(-9.223372036854775e+18)) != 0 {
		goto bC
	}
	if base.F64_gt(a0, float64(9.223372036854775e+18)) != 0 {
		goto bD
	}
	i = base.I64_trunc_sat_f64_s(a0)
	goto d
bC:
	i = int64(-9223372036854775807 - 1)
	goto d
bD:
	i = 9223372036854775807
	goto d
bu:
	bn = base.I64_rem_s(S, int64(16384))
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i64_s(S - bn)
	ct = base.F64_convert_i64_s(bn)
	goto bv
bw:
	bo = base.I64_rem_s(i, int64(16384))
	a1 = base.F64_convert_i64_s(i - bo)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a1
	a2 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a2
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a2, a1)
	ch = base.F64_gt(base.F64_abs(a2), base.F64_abs(a1))
	if ch != 0 {
		goto bE
	}
	ci = d + 24
bF:
	fj = *(*float64)(unsafe.Add(a, uint32(ci)))
	fk = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ch != 0 {
		goto bG
	}
	cj = d + 16
bH:
	fl = *(*float64)(unsafe.Add(a, uint32(cj)))
	fm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fk, base.F64_add(fl, base.F64_sub(fj, fm)))
	fn = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fn
	a3 = base.F64_convert_i64_s(bo)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = a3
	a4 = *(*float64)(unsafe.Add(a, uint32(b)))
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = a4
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_add(a4, a3)
	ck = base.F64_gt(base.F64_abs(a4), base.F64_abs(a3))
	if ck != 0 {
		goto bI
	}
	cl = d + 24
bJ:
	fo = *(*float64)(unsafe.Add(a, uint32(cl)))
	fp = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if ck != 0 {
		goto bK
	}
	cm = d + 16
bL:
	fq = *(*float64)(unsafe.Add(a, uint32(cm)))
	fr = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = base.F64_add(fp, base.F64_add(fq, base.F64_sub(fo, fr)))
	fs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b))) = fs
	goto bB
bE:
	ci = d + 16
	goto bF
bG:
	cj = d + 24
	goto bH
bI:
	cl = d + 16
	goto bJ
bK:
	cm = d + 24
	goto bL
bx:
	co = d + 16
	goto by
bz:
	cp = d + 24
	goto bA
ae:
	m.G0 = e + 32
	goto af
}
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d8, d9, ea, eb, ec, d, ed, ee, ef, eg, eh, ei, ej, ek, el int32
	var em, en, eo, ep, eq, er, es, et, eu, g, c, ci, bu, cj, an, ao int32
	var ap, aq, ar, as, bv, at, au, av, aw, ax, ay, ev, ew, ex, ey, ez int32
	var eA, eB, l, eC, ck, bw, ac, eD, cl, cm, az, bx, i, eE, cn, n int32
	var co, aA, cp, aB, aC, cq, aD, j, aE, cr, aF, aG, aH, aI, eF, cs int32
	var by, aJ, ct, aK, bz, q, k, eG, cu, r, cv, cw, cx, cy, cz, cA int32
	var o, cB, cC, cD, eH, cE, cF, cG, p, h, cH, cI, cJ, O, bA, ad int32
	var ae, eI, cK, s, t, aL, eJ, eK, eL, u, af, eM, cL, eN, eO, cM int32
	var eP, eQ, cN, ag, aM, eR, eS, eT, eU, cO, cP, eV, cQ, cR, cS, cT int32
	var eW, eX, eY, cU, eZ, cV, e0, e1, e2, aN, P, Q, R, S, e3, e4 int32
	var e5, T, e6, e7, bB, bC, bD, cW, aO, V, e8, e9, aP, cX, cY, cZ int32
	var c0, fa, fb, c1, c2, ah, bE, bF, bG, bH, bI, bJ, bK, bL, bM, fc int32
	var aQ, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, fd, dl, aR, aS, aT, aU, aV, ai, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, fe, bN, dm, dn, do, dp, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, ff, fg, a5, fh, bZ, dq, dr, ds, dt, du, W int32
	var b0, X, a6, dv, fi, fj, aj, fk, fl, fm, a7, fn, fo, b1, a8, dw int32
	var dx, dy, dz, dA, dB, dC, dD, dE, dF, fp, fq, dG, b2, a9, dH, Y int32
	var ba, fr, b3, dI, dJ, fs, b4, dK, ft, dL, fu, dM, dN, fv, b5, dO int32
	var fw, dP, fx, b6, fy, Z, dQ, fz, fA, b7, dR, fB, dS, fC, b8, fD int32
	var b9, dT, fE, dU, fF, aa, fG, dV, dW, dX, dY, dZ, bb, bc, bd, ak int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, fH, d0, fI, al, am, fJ int32
	var fK, fL, fM, ca, fN, cb, fO, fP, cc, cd, d1, fQ, fR, fS, d2, bo int32
	var fT, fU, fV, ce, fW, cf, fX, d3, d4, cg, d5, U, bp, fY, fZ, f0 int32
	var f1, ab, d6, bq, f2, f3, ch, f4, f5, f6, d7, br, f7, v, w, x int32
	var y, z, A, B, C, D, E, F, G, H, I, J, K, L, N, f8 int32
	var f9, ga, gb, gc, gd, e, ge, gf, gg int32
	var gh, gi, bs, bt, gj int64
	f = 0
	d8 = m.G1
	if d8 == 2 {
		goto h
	}
	g = l0
	c = l1
	ci = f
	bu = f
	cj = f
	an = f
	ao = f
	ap = f
	aq = f
	ar = f
	as = f
	bv = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
i:
	ev = m.G1
	if ev == 2 {
		goto j
	}
	l = f
k:
	eC = m.G1
	if eC == 0 {
		goto l
	}
	bw = ci
	ac = cj
m:
	eD = m.G1
	if eD == 0 {
		goto n
	}
	az = bw
	bx = bu
	i = bv
o:
	eE = m.G1
	if eE == 0 {
		goto p
	}
	cn = ar
	n = au
q:
	co = az
	aA = bx
	cp = ac
	aB = an
	aC = ao
	cq = ap
	aD = aq
	j = cn
	aE = as
	cr = at
	aF = av
	aG = aw
	aH = ax
	aI = ay
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = m.G1
	if eF == 0 {
		goto s
	}
	aK = co
	bz = cp
	q = cq
	k = cr
t:
	eG = m.G1
	if eG == 0 {
		goto u
	}
	cu = aE
	r = aF
v:
	cv = aK
	cw = aA
	cx = bz
	cy = aB
	cz = aC
	cA = aD
	o = cu
	cB = aG
	cC = aH
	cD = aI
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eH = m.G1
	if eH == 0 {
		goto x
	}
	cF = cv
	cG = cz
	p = cB
y:
	h = cF
	cH = cw
	cI = cx
	cJ = cy
	O = cG
	bA = cA
	ad = cC
	ae = cD
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = m.G1
	if eI == 0 {
		goto A
	}
	s = cH
	t = cI
	aL = cJ
B:
	eJ = m.G1
	if eJ == 0 {
		goto C
	}
	u = aL
	af = bA
D:
	eM = m.G1
	cL = 0
	if base.B2i32(eM == cL)|base.B2i32(l == cL) != 0 {
		goto E
	}
F:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(l == 1) != 0 {
		goto G
	}
H:
	eQ = m.G1
	if eQ == 0 {
		goto I
	}
	ag = s
	aM = af
J:
	eR = m.G1
	if eR == 0 {
		goto K
	}
L:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	cO = ag
N:
	cP = cO
O:
	eV = m.G1
	if eV == 0 {
		goto P
	}
Q:
	cR = cP
	cS = u
	cT = aM
R:
	eW = m.G1
	if eW == 0 {
		goto S
	}
	aN = cR
	P = cS
	Q = cT
	R = ad
	S = ae
T:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(l == 3) != 0 {
		goto U
	}
	T = aN
V:
	e6 = m.G1
	if e6 == 0 {
		goto W
	}
	cW = h
	aO = t
	V = O
X:
	e8 = m.G1
	if e8 == 0 {
		goto Y
	}
	cZ = cW
	c0 = o
Z:
	fa = m.G1
	if fa == 0 {
		goto aa
	}
	c1 = T
ab:
	c2 = cZ
	ah = c1
	bE = aO
	bF = P
	bG = V
	bH = Q
	bI = c0
	bJ = r
	bK = p
	bL = R
	bM = S
ac:
	fc = m.G1
	if fc == 0 {
		goto ad
	}
	c4 = c2
	c5 = j
ae:
	c6 = c4
	c7 = ah
	c8 = bE
	c9 = bF
	da = bG
	db = q
	dc = bH
	dd = c5
	de = bI
	df = k
	dg = n
	dh = bJ
	di = bK
	dj = bL
	dk = bM
af:
	fd = m.G1
	if fd != 0 {
		goto ag
	}
	dl = 0
ah:
	aR = c6
	aS = c7
	aT = c8
	aU = c9
	aV = da
	ai = dl
	aW = dc
	aX = dd
	aY = de
	aZ = df
	a0 = dg
	a1 = dh
	a2 = di
	a3 = dj
	a4 = dk
g:
	fe = m.G1
	if fe == 0 {
		goto ai
	}
	bN = aR
	dm = aS
	dn = aT
	do = aU
	dp = aV
	bO = ai
	bP = aW
	bQ = aX
	bR = aY
	bS = i
	bT = aZ
	bU = a0
	bV = a1
	bW = a2
	bX = a3
	bY = a4
aj:
	ff = m.G1
	if ff == 0 {
		goto ak
	}
	a5 = dn
al:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	dr = bN
	ds = a5
	dt = do
	du = dp
an:
	W = dr
	b0 = dm
	X = ds
	a6 = dt
	dv = du
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = m.G1
	if fi == 0 {
		goto ap
	}
	aj = dv
aq:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(l == 4) != 0 {
		goto ar
	}
	a7 = b0
as:
	fn = m.G1
	if fn == 0 {
		goto at
	}
	dy = W
	dz = X
	dA = a6
	dB = aj
au:
	dC = dy
	dD = dz
	dE = dA
	dF = dB
av:
	fp = m.G1
	if fp == 0 {
		goto aw
	}
	dG = dC
ax:
	b2 = dG
	a9 = a7
	dH = dD
	Y = dE
	ba = dF
ay:
	fr = m.G1
	if fr == 0 {
		goto az
	}
	dV = b2
	dW = dH
	dX = bO
aA:
	dY = dV
	dZ = a9
	bb = dW
	bc = Y
	bd = ba
	ak = dX
	be = bP
	bf = bQ
	bg = bR
	bh = bS
	bi = bT
	bj = bU
	bk = bV
	bl = bW
	bm = bX
	bn = bY
aB:
	fH = m.G1
	if fH == 0 {
		goto aC
	}
	al = dY
	am = dZ
aD:
	fJ = m.G1
	if fJ == 0 {
		goto aE
	}
aF:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(l == 5) != 0 {
		goto aG
	}
	ca = g
aH:
	fN = m.G1
	if fN == 0 {
		goto aI
	}
	cb = ca
aJ:
	fO = m.G1
	if fO == 0 {
		goto aK
	}
	bo = cb
aL:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 6) != 0 {
		goto aM
	}
	ce = bo
aN:
	fW = m.G1
	if fW == 0 {
		goto aO
	}
	cf = ce
aP:
	fX = m.G1
	if fX == 0 {
		goto aQ
	}
	ch = cf
aR:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(l == 7) != 0 {
		goto aS
	}
	d7 = am
aT:
	br = d7
d:
	f7 = m.G1
	if f7 == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 72
	ec = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(d)))
	ee = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ej = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+32))
	el = *(*int32)(unsafe.Add(a, uint32(d)+36))
	em = *(*int32)(unsafe.Add(a, uint32(d)+40))
	en = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ep = *(*int32)(unsafe.Add(a, uint32(d)+52))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	er = *(*int32)(unsafe.Add(a, uint32(d)+60))
	es = *(*int32)(unsafe.Add(a, uint32(d)+64))
	et = *(*int32)(unsafe.Add(a, uint32(d)+68))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ed
	c = eu
	ci = ee
	bu = ef
	cj = eg
	an = eh
	ao = ei
	ap = ej
	aq = ek
	ar = el
	as = em
	bv = en
	at = eo
	au = ep
	av = eq
	aw = er
	ax = es
	ay = et
	goto i
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = N
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = L
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 72
	m.StepsLeft = b
	return 0
j:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	l = eB
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = ck
	ac = ck - 4
	goto m
n:
	switch ac {
	case 0, 5:
	default:
		bN = bw
		dm = bu
		dn = ac
		do = an
		dp = ao
		bO = ap
		bP = aq
		bQ = ar
		bR = as
		bS = bv
		bT = at
		bU = au
		bV = av
		bW = aw
		bX = ax
		bY = ay
		goto aj
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	az = base.B2i32(cm <= 0)
	bx = cm
	i = cl
	goto o
p:
	if az != 0 {
		c6 = az
		c7 = bx
		c8 = ac
		c9 = an
		da = ao
		db = ap
		dc = aq
		dd = ar
		de = as
		df = at
		dg = au
		dh = av
		di = aw
		dj = ax
		dk = ay
		goto af
	}
	cn = 0
	n = i + 12
	goto q
s:
	cs = 1
	by = *(*int32)(unsafe.Add(a, uint32(n+j<<2)))
	aJ = *(*int32)(unsafe.Add(a, uint32(by)+16))
	ct = base.B2i32(aJ == 0)
	if aJ == 0 {
		aR = aJ
		aS = aA
		aT = ct
		aU = aB
		aV = aC
		ai = cs
		aW = aD
		aX = j
		aY = aE
		aZ = by
		a0 = n
		a1 = aF
		a2 = aG
		a3 = aH
		a4 = aI
		goto g
	}
	aK = base.B2i32(aJ <= 0)
	bz = ct
	q = cs
	k = by
	goto t
u:
	if aK != 0 {
		c2 = aK
		ah = aA
		bE = bz
		bF = aB
		bG = aC
		bH = aD
		bI = aE
		bJ = aF
		bK = aG
		bL = aH
		bM = aI
		goto ac
	}
	cu = 0
	r = k + 20
	goto v
x:
	cE = r + o*24
	cF = cE
	cG = 0
	p = cE
	goto y
A:
	cK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	s = cK
	t = h + 16
	aL = base.B2i32(cK == 0)
	goto B
C:
	if aL != 0 {
		cR = s
		cS = aL
		cT = bA
		goto R
	}
	eK = *(*int32)(unsafe.Add(a, uint32(s)+24))
	eL = *(*int32)(unsafe.Add(a, uint32(s)+28))
	u = eL
	af = eK
	goto D
E:
	m.StepsLeft = b - 1
	Fn3800(m, af)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		v = g
		w = h
		x = s
		y = t
		z = u
		A = O
		B = q
		C = af
		D = j
		E = o
		F = i
		G = k
		H = n
		I = r
		J = p
		K = ad
		L = ae
		N = 0
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn3801(m, s)
	a = m.M
	b = m.StepsLeft
	cM = 1
	eP = m.G1
	if eP == cM {
		v = g
		w = h
		x = s
		y = t
		z = u
		A = O
		B = q
		C = af
		D = j
		E = o
		F = i
		G = k
		H = n
		I = r
		J = p
		K = ad
		L = ae
		N = cM
		goto a
	}
	goto H
I:
	cN = *(*int32)(unsafe.Add(a, uint32(u)+56))
	ag = cN
	aM = base.B2i32(cN == 0)
	goto J
K:
	if aM != 0 {
		cP = ag
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u)+56)) = 0
	goto L
M:
	m.StepsLeft = b - 1
	eT = Fn2540(m, ag)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		v = g
		w = h
		x = ag
		y = t
		z = u
		A = O
		B = q
		C = aM
		D = j
		E = o
		F = i
		G = k
		H = n
		I = r
		J = p
		K = ad
		L = ae
		N = 2
		goto a
	}
	cO = eT
	goto N
P:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = cQ
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = cQ
	goto Q
S:
	eX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	cU = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if eZ != 0 {
		goto aV
	}
	cV = cU
aW:
	e0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(g)))
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aN = e2
	P = e1
	Q = eX
	R = base.B2i32(eY != cU) | cV
	S = e0
	goto T
aV:
	cV = 2
	goto aW
U:
	m.StepsLeft = b - 1
	e4 = Fn3845(m, P, aN, Q, R, S, t)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		v = g
		w = h
		x = aN
		y = t
		z = P
		A = O
		B = q
		C = Q
		D = j
		E = o
		F = i
		G = k
		H = n
		I = r
		J = p
		K = R
		L = S
		N = 3
		goto a
	}
	T = e4
	goto V
W:
	if T != 0 {
		br = T
		goto d
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e7)+16)))
	if bB != 0 {
		goto aX
	}
	bC = 1
aY:
	bD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bD != 0 {
		h = bD
		cH = T
		cI = bB
		cJ = P
		O = bC
		bA = Q
		ad = R
		ae = S
		goto z
	}
	cW = bD
	aO = bB
	V = bC
	goto X
aX:
	bC = O
	goto aY
Y:
	e9 = base.B2i32(V == 0)
	if V == 0 {
		aR = e9
		aS = T
		aT = aO
		aU = P
		aV = V
		ai = q
		aW = Q
		aX = j
		aY = o
		aZ = k
		a0 = n
		a1 = r
		a2 = p
		a3 = R
		a4 = S
		goto g
	}
	aP = o + 1
	cX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cY = base.B2i32(aP < cX)
	if aP < cX {
		cv = cY
		cw = T
		cx = aO
		cy = P
		cz = V
		cA = Q
		o = aP
		cB = p
		cC = R
		cD = S
		goto w
	}
	cZ = cY
	c0 = aP
	goto Z
aa:
	fb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c1 = fb
	goto ab
ad:
	aQ = j + 1
	c3 = base.B2i32(aQ < ah)
	if aQ < ah {
		co = c3
		aA = ah
		cp = bE
		aB = bF
		aC = bG
		cq = q
		aD = bH
		j = aQ
		aE = bI
		cr = k
		aF = bJ
		aG = bK
		aH = bL
		aI = bM
		goto r
	}
	c4 = c3
	c5 = aQ
	goto ae
ag:
	dl = db
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	dY = aR
	dZ = aS
	bb = aT
	bc = aU
	bd = aV
	ak = ai
	be = aW
	bf = aX
	bg = aY
	bh = i
	bi = aZ
	bj = a0
	bk = a1
	bl = a2
	bm = a3
	bn = a4
	goto aB
ak:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a5 = base.B2i32(fg == 0)
	goto al
am:
	if a5 == 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	m.StepsLeft = b
	return 0
a0:
	dr = c + 40
	ds = 1
	dt = 0
	du = bZ
	goto an
aZ:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 0 < bZ {
		goto a0
	}
	dq = 0
	b2 = bN
	a9 = dq
	dH = a5
	Y = dq
	ba = bZ
	goto ay
ap:
	fj = *(*int32)(unsafe.Add(a, uint32(W)))
	aj = fj
	goto aq
ar:
	m.StepsLeft = b - 1
	fl = Fn3733(m, g, aj)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		v = g
		w = W
		x = b0
		y = X
		z = a6
		A = aj
		B = bO
		C = bP
		D = bQ
		E = bR
		F = bS
		G = bT
		H = bU
		I = bV
		J = bW
		K = bX
		L = bY
		N = 4
		goto a
	}
	a7 = fl
	goto as
at:
	fo = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	b1 = a6 + fo
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if a8 <= X {
		dC = W
		dD = X
		dE = b1
		dF = a8
		goto av
	}
	dw = W + 4
	dx = X + 1
	if a7 == 0 {
		W = dw
		b0 = a7
		X = dx
		a6 = b1
		dv = a8
		goto ao
	}
	dy = dw
	dz = dx
	dA = b1
	dB = a8
	goto au
aw:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	dG = fq
	goto ax
az:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gh = *(*int64)(unsafe.Add(a, uint32(b3)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gh
	switch b2 - 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	default:
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b6
	fy = base.B2i32(b6 == 0)
	if b6 == 0 {
		aa = fy
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dQ = 0
	fz = *(*int32)(unsafe.Add(a, uint32(Z)))
	switch fz - 4 {
	case 0, 5:
		goto a3
	default:
	}
	fA = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	if fA <= 0 {
		goto e
	}
	b7 = Z + 40
	dR = dQ
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	Fn3844(m, fB)
	a = m.M
	b = m.StepsLeft
	dS = dR + 1
	fC = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	if dS < fC {
		b7 = b7 + 4
		dR = dS
		goto a4
	}
e:
	aa = Z
b:
	if a9 != 0 {
		br = a9
		goto d
	}
	fG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = aa
	dW = b3
	dX = fG
	goto aA
a1:
	dM = base.B2i32(Y != ba)
	if Y != ba {
		aa = dM
		goto b
	}
	dN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	fv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dN < fv {
		goto a5
	}
a6:
	aa = dM
	goto b
a2:
	dI = base.B2i32(Y <= 0)
	if Y <= 0 {
		aa = dI
		goto b
	}
	dJ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	fs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dJ < fs {
		goto a7
	}
a8:
	aa = dI
	goto b
a7:
	b4 = c + 40
	dK = dJ
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b4)))
	m.StepsLeft = b - 1
	Fn3842(m, ft)
	a = m.M
	b = m.StepsLeft
	dL = dK + 1
	fu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dL < fu {
		b4 = b4 + 4
		dK = dL
		goto a9
	}
	goto a8
a5:
	b5 = c + 40
	dO = dN
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.StepsLeft = b - 1
	Fn3842(m, fw)
	a = m.M
	b = m.StepsLeft
	dP = dO + 1
	fx = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if dP < fx {
		b5 = b5 + 4
		dO = dP
		goto ba
	}
	goto a6
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	fD = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if fD <= 0 {
		goto e
	}
	b9 = b8 + 12
	dT = dQ
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(fE)+8)) = 0
	dU = dT + 1
	fF = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if dU < fF {
		b9 = b9 + 4
		dT = dU
		goto bb
	}
	goto e
aC:
	d0 = 0
	if ak != 0 {
		br = d0
		goto d
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c)))
	al = fI - 1
	am = d0
	goto aD
aE:
	switch al {
	case 0:
		cf = g
		goto aP
	case 1:
		bo = g
		goto aL
	default:
		ch = g
		goto aR
	case 3:
		cb = g
		goto aJ
	case 8:
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	fL = Fn3823(m, g, c)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		v = g
		w = al
		x = am
		y = bb
		z = bc
		A = bd
		B = ak
		C = be
		D = bf
		E = bg
		F = bh
		G = bi
		H = bj
		I = bk
		J = bl
		K = bm
		L = bn
		N = 5
		goto a
	}
	ca = fL
	goto aH
aI:
	m.StepsLeft = b
	return ca
aK:
	fP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cc = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = d1
	fQ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+68))
	if fR == 0 {
		goto bc
	}
bd:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(d1 == d2)
	gi = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gi
	m.StepsLeft = b
	return d2
bc:
	fS = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = fS
	goto bd
aM:
	m.StepsLeft = b - 1
	fU = Fn3824(m, bo, c)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		v = bo
		w = al
		x = am
		y = bb
		z = bc
		A = bd
		B = ak
		C = be
		D = bf
		E = bg
		F = bh
		G = bi
		H = bj
		I = bk
		J = bl
		K = bm
		L = bn
		N = 6
		goto a
	}
	ce = fU
	goto aN
aO:
	m.StepsLeft = b
	return ce
aQ:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if 2 <= d4 {
		goto be
	}
	bq = d3
bf:
	f2 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f2
	gj = *(*int64)(unsafe.Add(a, uint32(bq)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gj
	f3 = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f3
	m.StepsLeft = b
	return 0
be:
	cg = c + 44
	d5 = d4 - 1
	U = d3
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cg)))
	fY = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if fY != 0 {
		ab = U
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if fZ != 0 {
		goto f
	}
	bs = *(*int64)(unsafe.Add(a, uint32(bp)+24))
	bt = *(*int64)(unsafe.Add(a, uint32(U)+24))
	f0 = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if f0 == 0 {
		goto bh
	}
	if bs < bt {
		ab = U
		goto c
	}
	if bt < bs {
		goto f
	}
bi:
	f1 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if f1 != 0 {
		ab = U
		goto c
	}
f:
	ab = bp
c:
	d6 = d5 - 1
	if d6 != 0 {
		cg = cg + 4
		d5 = d6
		U = ab
		goto bg
	}
	bq = ab
	goto bf
bh:
	if bt < bs {
		ab = U
		goto c
	}
	if bt <= bs {
		goto bi
	}
	goto f
aS:
	m.StepsLeft = b - 1
	f5 = Fn3825(m, ch, c)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		v = ch
		w = al
		x = am
		y = bb
		z = bc
		A = bd
		B = ak
		C = be
		D = bf
		E = bg
		F = bh
		G = bi
		H = bj
		I = bk
		J = bl
		K = bm
		L = bn
		N = 7
		goto a
	}
	d7 = f5
	goto aT
aU:
	m.StepsLeft = b
	return br
}
func Fn3806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, cW, cX, cY, cZ, c0, i, c1, c2, c3, c4, c5, c6, c7, c8, c9 int32
	var da, d, e, ab, bP, a5, N, k, E, F, bQ, db, dc, dd, de, df int32
	var dg, dh, l, di, dj, bR, dk, ay, f, dl, n, bS, dm, az, dn, aA int32
	var do, bT, aB, dp, a6, O, bU, bV, bW, bX, a7, bY, bZ, b0, a8, b1 int32
	var b2, dq, ac, b3, b4, dr, o, G, ad, ds, b5, dt, b6, du, dv, aC int32
	var dw, b7, aD, dx, dy, dz, b8, dA, aE, dB, b9, a9, ba, dC, ca, c int32
	var dD, cb, aF, dE, cc, cd, H, aG, bb, dF, P, bc, aH, aI, bd, dG int32
	var ce, aJ, cf, cg, ch, be, bf, bg, bh, dH, bi, bj, bk, ci, bl, bm int32
	var aK, cj, aL, g, dI, bn, ck, aM, bo, dJ, bp, ae, cl, aN, dK, cm int32
	var cn, dL, co, cp, bq, aO, dM, cq, cr, af, br, dN, dO, dP, bs, dQ int32
	var ag, ah, Q, R, S, dR, cs, dS, dT, dU, aP, dV, ct, aQ, dW, cu int32
	var bt, dX, dY, dZ, aR, d0, cv, cw, bu, d1, aS, ai, aj, ak, al, d2 int32
	var d3, d4, d5, I, bv, h, T, cx, d6, aT, bw, bx, am, by, cy, cz int32
	var J, bz, bA, cA, cB, cC, aU, cD, d7, cE, cF, cG, aV, an, cH, cI int32
	var bB, bC, bD, bE, cJ, cK, cL, cM, cN, aW, C, U, V, W, X, Y int32
	var d8, d9, aX, ea, eb, aY, ec, ed, ee, bF, ef, eg, eh, ei, ej, cO int32
	var cP, cQ, bG, ek, el, aZ, em, en, eo, cR, a0, D, a1, Z, ao, ap int32
	var aq, ar, as, K, ep, bH, eq, a2, a3, er, es, a4, et, eu, ev, bI int32
	var ew, ex, ey, ez, eA, cS, cT, cU, cV, eB, eC, bJ, eD, eE, bK, bL int32
	var eF, p, q, r, s, t, u, v, w, x, y, z, eG, eH, eI, eJ int32
	var eK, eL, j, eM, eN, eO int32
	var eP, at, au, bM, L, av, bN, aw, bO, eQ, eR, aa, ax, A int64
	_, _, _, _ = eg, ei, ex, ez
	B = 0
	cW = m.G1
	if cW == 2 {
		goto o
	}
	d = l0
	e = l1
	ab = l2
	bP = B
	a5 = B
	N = B
	k = B
	E = B
	F = B
	at = 0
	bQ = B
p:
	db = m.G1
	if db == 2 {
		goto q
	}
	l = B
r:
	di = m.G1
	if di == 0 {
		goto s
	}
	ay = bP
	f = bQ
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	o = ab
	G = ay
	ad = a5
v:
	ds = m.G1
	if ad != 0 {
		goto w
	}
	b5 = 1
x:
	if b5 != 0 {
		goto y
	}
	aD = ad
z:
	dx = m.G1
	if dx != 0 {
		goto A
	}
	au = base.I64_extend_i32_s(o) + 1
B:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	aE = N
D:
	dB = m.G1
	if aE != 0 {
		goto E
	}
	b9 = 1
F:
	if b9 == 0 {
		ca = aD
		c = aE
		L = au
		goto G
	}
	a9 = aD
	ba = aE
	bM = au
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	ca = a9
	c = ba
	L = bM
G:
	dD = m.G1
	if dD == 0 {
		goto J
	}
	bl = o
	bm = G
	aK = ca
	cj = k
	aL = E
	g = F
K:
	dI = m.G1
	if dI == 0 {
		goto L
	}
	ag = bl
	ah = bm
	Q = aK
	R = cj
	S = aL
M:
	dR = m.G1
	if ah != 0 {
		goto N
	}
	cs = 1
O:
	if cs != 0 {
		goto P
	}
	aQ = ah
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bt = ag
	av = L
S:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(l == 3) != 0 {
		goto T
	}
	aR = bt
U:
	d0 = m.G1
	if aR != 0 {
		goto V
	}
	cv = 1
W:
	if cv == 0 {
		I = aR
		bv = aQ
		h = Q
		T = R
		cx = S
		bO = av
		goto X
	}
	cw = aR
	bu = aQ
	bN = av
Y:
	d1 = m.G1
	if d1 == 0 {
		goto Z
	}
	aS = cw
	ai = bu
	aj = Q
	ak = R
	al = S
	aw = bN
f:
	d2 = m.G1
	if d2 == 0 {
		goto aa
	}
ab:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 4) != 0 {
		goto ac
	}
ad:
	d5 = m.G1
	if d5 == 0 {
		goto ae
	}
	I = aS
	bv = ai
	h = aj
	T = ak
	cx = al
	bO = aw
X:
	d6 = m.G1
	if d6 == 0 {
		goto af
	}
	cK = d
	cL = bv
	cM = cx
	cN = g
ag:
	aW = cK
	C = I
	U = cL
	V = h
	W = T
	X = cM
	Y = cN
	aa = bO
d:
	d8 = m.G1
	if d8 == 0 {
		goto ah
	}
	aX = aW
ai:
	ea = m.G1
	if ea == 0 {
		goto aj
	}
	aY = aX
ak:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(l == 5) != 0 {
		goto al
	}
	bF = U
am:
	ef = m.G1
	if ef == 0 {
		goto an
	}
	cP = aY
ao:
	cQ = cP
	bG = bF
ap:
	ek = m.G1
	if ek == 0 {
		goto aq
	}
	aZ = cQ
ar:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(l == 6) != 0 {
		goto as
	}
at:
	eo = m.G1
	if C != 0 {
		goto au
	}
	cR = 1
av:
	if cR == 0 {
		bK = C
		bL = f
		goto g
	}
	a0 = aZ
	D = e
	a1 = C
	Z = bG
	ao = V
	ap = c
	aq = W
	ar = X
	as = Y
	ax = aa
	K = f
e:
	ep = m.G1
	if ep == 0 {
		goto aw
	}
	a2 = a0
	a3 = a1
ax:
	er = m.G1
	if er == 0 {
		goto ay
	}
	a4 = a2
az:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 7) != 0 {
		goto aA
	}
	bI = Z
aB:
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	cT = a4
aD:
	cU = cT
	cV = bI
aE:
	eB = m.G1
	if eB == 0 {
		goto aF
	}
	bJ = cU
aG:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(l == 8) != 0 {
		goto aH
	}
aI:
	bK = a3
	bL = K
g:
	eF = m.G1
	if eF == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 48
	c0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	eP = *(*int64)(unsafe.Add(a, uint32(i)+36))
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	da = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = c1
	e = da
	ab = c2
	bP = c3
	a5 = c4
	N = c5
	k = c6
	E = c7
	F = c8
	at = eP
	bQ = c9
	goto p
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = z
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = y
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 48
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
	l = dh
	goto r
s:
	dj = m.G0
	bR = dj - 16
	m.G0 = bR
	dk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = dk
	f = bR
	goto t
u:
	if ay != 0 {
		a0 = d
		D = e
		a1 = ab
		Z = ay
		ao = a5
		ap = N
		aq = k
		ar = E
		as = F
		ax = at
		K = f
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(ab)))
	bS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if bS < 0 {
		goto aK
	}
	b4 = bS
aL:
	dr = *(*int32)(unsafe.Add(a, _consts[48]))
	o = b4
	G = n
	ad = dr
	goto v
aK:
	if n&3 == 0 {
		O = n
		goto b
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if dm == 0 {
		goto aM
	}
	az = n + 1
	if az&3 == 0 {
		O = az
		goto b
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dn == 0 {
		ac = az
		goto c
	}
	aA = n + 2
	if aA&3 == 0 {
		O = aA
		goto b
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if do == 0 {
		ac = aA
		goto c
	}
	bT = 3
	aB = n + bT
	if aB&bT == 0 {
		O = aB
		goto b
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dp == 0 {
		ac = aB
		goto c
	}
	a6 = n + 4
	if a6&3 != 0 {
		ac = a6
		goto c
	}
	O = a6
b:
	bU = O - 5
	bV = O - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 4
	bX = bU + bW
	a7 = bV + bW
	bY = *(*int32)(unsafe.Add(a, uint32(a7)))
	bZ = -2139062144
	if (16843008-bY|bY)&bZ == bZ {
		bU = bX
		bV = a7
		goto aN
	}
	b0 = bX
	a8 = a7
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 1
	b2 = b0 + b1
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if dq != 0 {
		b0 = b2
		a8 = a8 + b1
		goto aO
	}
	ac = b2
c:
	b3 = ac - n
aP:
	b4 = b3
	goto aL
aM:
	b3 = 0
	goto aP
w:
	b5 = ds
	goto x
y:
	dt = m.G1
	b6 = 0
	if base.B2i32(dt == b6)|base.B2i32(l == b6) != 0 {
		goto aQ
	}
	aC = ad
aR:
	dw = m.G1
	if aC != 0 {
		goto aS
	}
	b7 = 1
aT:
	if b7 == 0 {
		a9 = aC
		ba = N
		bM = at
		goto H
	}
	aD = aC
	goto z
aQ:
	m.StepsLeft = b - 1
	du = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = d
		q = e
		r = o
		s = G
		t = ad
		u = N
		v = k
		w = E
		x = F
		A = at
		y = f
		z = 0
		goto a
	}
	aC = du
	goto aR
aS:
	b7 = dw
	goto aT
A:
	au = at
	goto B
C:
	m.StepsLeft = b - 1
	dz = Fn2302(m, au)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	dA = m.G1
	if dA == b8 {
		p = d
		q = e
		r = o
		s = G
		t = aD
		u = N
		v = k
		w = E
		x = F
		A = au
		y = f
		z = b8
		goto a
	}
	aE = dz
	goto D
E:
	b9 = dB
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	a0 = d
	D = e
	a1 = o
	Z = G
	ao = a9
	ap = ba
	aq = k
	ar = E
	as = F
	ax = bM
	K = f
	goto e
J:
	cb = 0
	aF = base.B2i32(o == cb)
	if aF == cb {
		goto aU
	}
aV:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(o+c))) = uint8(dE)
	cc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cc != 0 {
		a0 = d
		D = e
		a1 = cc
		Z = G
		ao = aF
		ap = c
		aq = k
		ar = E
		as = F
		ax = L
		K = f
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch H - 34 {
	case 0, 5:
		goto h
	case 1, 2, 3, 4:
		bi = H
		bj = aF
		bk = k
		goto i
	default:
	}
	switch H - 91 {
	case 0, 5:
		goto h
	default:
		bi = H
		bj = aF
		bk = k
	}
i:
	ci = *(*int32)(unsafe.Add(a, uint32(cd)+16))
	bl = base.B2i32(0 < ci)
	bm = bi
	aK = bj
	cj = bk
	aL = cd
	g = ci
	goto K
aU:
	base.MemoryCopy(m, c, G, o)
	goto aV
h:
	aG = 0
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	dF = base.B2i32(bb == aG)
	if bb == aG {
		be = aG
		bf = H
		bg = dF
		bh = k
		goto j
	}
	if H == 91 {
		goto aW
	}
	P = H
aX:
	bc = bb
	aH = aG
	aI = 1
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = aI + 1
	if P != bc&255 {
		goto aZ
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c+bd))))
	if P != dG {
		be = aH
		bf = aI
		bg = P
		bh = bd
		goto j
	}
	ce = P
	aJ = aI + 2
a0:
	cf = aH + c
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(ce)
	cg = aH + 1
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+c))))
	if ch != 0 {
		bc = ch
		aH = cg
		aI = aJ
		goto aY
	}
	be = cg
	bf = aJ
	bg = P
	bh = cf
j:
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(be+c))) = uint8(dH)
	bi = bf
	bj = bg
	bk = bh
	goto i
aW:
	P = 93
	goto aX
aZ:
	ce = bc
	aJ = bd
	goto a0
L:
	if bl == 0 {
		goto a1
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	ck = aK
	aM = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(bn+aM<<2)))
	dJ = base.B2i32(bo == 0)
	if bo == 0 {
		cp = dJ
		bq = ck
		goto k
	}
	bp = bo
	ae = c
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cl == aN {
		goto a4
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cl)+uint32(_consts[36]))))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+uint32(_consts[36]))))
	dL = base.B2i32(cm != cn)
	if cm != cn {
		cp = ae
		bq = dL
		goto k
	}
a5:
	co = 1
	bp = bp + co
	ae = ae + co
	goto a3
l:
	dN = base.B2i32(af == g)
	if af == g {
		aS = dN
		ai = cq
		aj = cr
		ak = af
		al = br
		aw = L
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, _consts[48]))
	if e != 0 {
		goto a6
	}
	bs = 0
a7:
	dQ = base.I32_div_s(bs+3, int32(2))
	ag = dQ
	ah = dO
	Q = bs
	R = af
	S = br
	goto M
a1:
	cq = bm
	cr = aK
	af = 0
	br = aL
	goto l
a8:
	aS = dM
	ai = cp
	aj = bq
	ak = aO
	al = bn
	aw = L
	goto f
k:
	aO = aM + 1
	dM = base.B2i32(aO != g)
	if aO != g {
		ck = bq
		aM = aO
		goto a2
	}
	goto a8
a4:
	dK = base.B2i32(aN == 0)
	if aN == 0 {
		cq = ae
		cr = dK
		af = aM
		br = bn
		goto l
	}
	goto a5
a6:
	dP = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = dP
	goto a7
N:
	cs = dR
	goto O
P:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(l == 2) != 0 {
		goto a9
	}
	aP = ah
ba:
	dV = m.G1
	if aP != 0 {
		goto bb
	}
	ct = 1
bc:
	if ct == 0 {
		cw = ag
		bu = aP
		bN = L
		goto Y
	}
	aQ = aP
	goto Q
a9:
	m.StepsLeft = b - 1
	dT = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		p = d
		q = e
		r = ag
		s = ah
		t = Q
		u = c
		v = R
		w = S
		x = g
		A = L
		y = f
		z = 2
		goto a
	}
	aP = dT
	goto ba
bb:
	ct = dV
	goto bc
R:
	cu = ag << 3
	bt = cu
	av = base.I64_extend_i32_u(cu)
	goto S
T:
	m.StepsLeft = b - 1
	dY = Fn2305(m, e, av)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		p = d
		q = e
		r = bt
		s = aQ
		t = Q
		u = c
		v = R
		w = S
		x = g
		A = av
		y = f
		z = 3
		goto a
	}
	aR = dY
	goto U
V:
	cv = d0
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
	aW = d
	C = 0
	U = bu
	V = Q
	W = R
	X = S
	Y = g
	aa = bN
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3803(m, d, 25205836, f)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = d
		q = e
		r = aS
		s = ai
		t = aj
		u = c
		v = ak
		w = al
		x = g
		A = aw
		y = f
		z = 4
		goto a
	}
	goto ad
ae:
	aW = d
	C = 0
	U = ai
	V = aj
	W = ak
	X = al
	Y = g
	aa = aw
	goto d
af:
	aT = I + 4
	bw = 0
	if h <= bw {
		J = bw
		bz = bv
		goto m
	}
	bx = bw
	am = aT
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if T == by {
		aW = by
		C = I
		U = am
		V = h
		W = T
		X = aT
		Y = g
		aa = bO
		goto d
	}
	if T < by {
		J = bx
		bz = am
		goto m
	}
	cy = am + 4
	cz = bx + 1
	if cz != h {
		bx = cz
		am = cy
		goto bd
	}
	J = h
	bz = cy
m:
	if h <= J {
		bD = bz
		bE = g
		goto n
	}
	bA = (h - J) & 3
	cA = 0
	cB = base.B2i32(bA == cA)
	if cB == cA {
		goto be
	}
	cG = cB
	aV = h
bf:
	if 4294967292 < uint32(J-h) {
		bD = cG
		bE = aV
		goto n
	}
	an = I + aV<<2 + 4
	cH = aV
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = 4
	eQ = *(*int64)(unsafe.Add(a, uint32(an-8)))
	*(*int64)(unsafe.Add(a, uint32(an-cI))) = eQ
	bB = an - 16
	eR = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(an-12))) = eR
	bC = cH - cI
	if J < bC {
		an = bB
		cH = bC
		goto bg
	}
	bD = bB
	bE = bC
n:
	*(*int32)(unsafe.Add(a, uint32(I))) = h + 1
	cJ = aT + J<<2
	*(*int32)(unsafe.Add(a, uint32(cJ))) = T
	cK = cJ
	cL = bD
	cM = aT
	cN = bE
	goto ag
be:
	cC = bA
	aU = h<<2 + I
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU+cD))) = d7
	cE = aU - cD
	cF = cC - 1
	if cF != 0 {
		cC = cF
		aU = cE
		goto bh
	}
	cG = cE
	aV = h - bA
	goto bf
ah:
	d9 = *(*int32)(unsafe.Add(a, _consts[37]))
	aX = base.B2i32(d9 == 0)
	goto ai
aj:
	if aX != 0 {
		cQ = aX
		bG = U
		goto ap
	}
	eb = *(*int32)(unsafe.Add(a, _consts[38]))
	aY = eb
	goto ak
al:
	m.StepsLeft = b - 1
	ed = m.T0[aY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		p = aY
		q = e
		r = C
		s = U
		t = V
		u = c
		v = W
		w = X
		x = Y
		A = aa
		y = f
		z = 5
		goto a
	}
	bF = ed
	goto am
an:
	eg = 28492568
	eh = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = eh - bF
	ei = 28492604
	ej = *(*int32)(unsafe.Add(a, _consts[40]))
	cO = ej - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = cO
	cP = cO
	goto ao
aq:
	el = *(*int32)(unsafe.Add(a, _consts[41]))
	aZ = el
	goto ar
as:
	m.StepsLeft = b - 1
	m.T0[aZ].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		p = aZ
		q = e
		r = C
		s = bG
		t = V
		u = c
		v = W
		w = X
		x = Y
		A = aa
		y = f
		z = 6
		goto a
	}
	goto at
au:
	cR = eo
	goto av
aw:
	bH = 0
	if D == bH {
		bK = bH
		bL = K
		goto g
	}
	eq = *(*int32)(unsafe.Add(a, _consts[37]))
	a2 = base.B2i32(eq == 0)
	a3 = bH
	goto ax
ay:
	if a2 != 0 {
		cU = a2
		cV = Z
		goto aE
	}
	es = *(*int32)(unsafe.Add(a, _consts[38]))
	a4 = es
	goto az
aA:
	m.StepsLeft = b - 1
	eu = m.T0[a4].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		p = a4
		q = D
		r = a3
		s = Z
		t = ao
		u = ap
		v = aq
		w = ar
		x = as
		A = ax
		y = K
		z = 7
		goto a
	}
	bI = eu
	goto aB
aC:
	ex = 28492568
	ey = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = ey - bI
	ez = 28492604
	eA = *(*int32)(unsafe.Add(a, _consts[40]))
	cS = eA - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = cS
	cT = cS
	goto aD
aF:
	eC = *(*int32)(unsafe.Add(a, _consts[41]))
	bJ = eC
	goto aG
aH:
	m.StepsLeft = b - 1
	m.T0[bJ].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		p = bJ
		q = D
		r = a3
		s = cV
		t = ao
		u = ap
		v = aq
		w = ar
		x = as
		A = ax
		y = K
		z = 8
		goto a
	}
	goto aI
aJ:
	m.G0 = bL + 16
	m.StepsLeft = b
	return bK
}
func Fn3852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dJ, dK, dL, dM, dN, g, dO, dP, dQ, dR, dS, dT, dU, dV, dW int32
	var f, n, aF, aG, b7, bq, br, bs, bt, dX, dY, dZ, d0, d1, d2, d3 int32
	var o, d4, d5, aH, d6, b8, b9, ca, I, cb, J, K, aI, ai, d7, d8 int32
	var aj, d9, cc, ea, cd, eb, ec, aJ, ed, ce, bu, ee, ef, eg, cf, eh int32
	var aK, ei, cg, bv, ej, ch, ab, ek, ak, aL, el, em, en, al, eo, ep int32
	var eq, ci, er, cj, ck, cl, cm, cn, d, p, q, es, co, cp, cq, bw int32
	var L, aM, et, F, e, cr, eu, ac, bx, am, cs, ev, an, ct, ew, cu int32
	var ao, cv, by, cw, cx, cy, cz, ex, ey, ap, ez, eA, cA, eB, cB, bz int32
	var eC, aN, cC, cD, cE, G, cF, bA, cG, bB, bC, ad, eD, c, eE, ae int32
	var bD, aq, cH, eF, ar, cI, eG, cJ, as, cK, bE, cL, cM, cN, cO, eH int32
	var eI, at, eJ, eK, cP, eL, eM, cQ, cR, aO, H, j, E, eN, eO, aP int32
	var eP, eQ, aQ, eR, eS, eT, bF, eU, eV, eW, eX, eY, cS, cT, cU, bG int32
	var eZ, e0, aR, e1, e2, bH, au, e3, e4, e5, e6, bI, e7, cV, cW, bJ int32
	var e8, bK, bL, bM, bN, bO, bP, e9, cX, cY, cZ, c0, c1, c2, c3, c4 int32
	var fa, aS, aT, aU, aV, aW, aX, aY, fb, fc, c5, aZ, a0, a1, av, aw int32
	var a2, a3, fd, N, ax, a4, ay, k, az, O, fe, c6, a5, bQ, ff, c7 int32
	var c8, c9, af, aA, aB, da, fg, db, a6, P, fh, fi, a7, fj, fk, a8 int32
	var fl, fm, fn, bR, fo, fp, fq, fr, fs, dc, dd, de, bS, ft, fu, a9 int32
	var fv, fw, fx, fy, df, dg, aC, fz, dh, ba, di, dj, dk, dl, dm, bb int32
	var bT, bU, bV, fA, fB, bc, fC, fD, bd, fE, fF, fG, bW, fH, fI, fJ int32
	var fK, fL, dn, do, dp, dq, fM, fN, bX, fO, fP, fQ, r, s, t, u int32
	var v, w, x, y, z, fR, fS, fT, fU, fV, fW, h, fX, fY, fZ int32
	var be, f0, f1, f2, f3, bY, bZ, b0, b1, dr, ds, dt, Q, R, S, bf int64
	var aD, b2, b3, bg, i, du, dv, dw, T, U, l, dx, f4, dy, dz, f5 int64
	var f6, dA, dB, ag, b4, dC, f7, dD, dE, f8, f9, aE, V, bh, ga, gb int64
	var ah, b5, b6, dF, dG, dH, dI, bi, bj, bk, bl, bm, bn, bo, bp, W int64
	var X, Y, Z, A, B, C, D int64
	_, _, _, _, _, _ = eV, eX, fp, fr, fI, fK
	aa = 0
	be = 0
	dJ = m.G1
	if dJ == 2 {
		goto i
	}
	f = l0
	n = l1
	aF = l2
	aG = l3
	b7 = aa
	bq = aa
	br = aa
	bs = aa
	bt = aa
	bY = be
	bZ = be
	b0 = be
	b1 = be
j:
	dX = m.G1
	if dX == 2 {
		goto k
	}
	o = aa
l:
	d4 = m.G1
	if d4 == 0 {
		goto m
	}
	aH = b7
n:
	d6 = m.G1
	if d6 == 0 {
		goto o
	}
	b8 = aG
	b9 = bq
	ca = br
	dr = bY
	ds = bZ
	dt = b0
p:
	I = b8
	cb = aH
	J = b9
	K = ca
	aI = bs
	ai = bt
	Q = dr
	R = ds
	S = dt
	bf = b1
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto r
	}
	aj = cb
s:
	d9 = m.G1
	if aj != 0 {
		goto t
	}
	cc = 1
u:
	if cc != 0 {
		goto v
	}
	bu = aj
w:
	ee = m.G1
	if ee != 0 {
		goto x
	}
	aD = Q&4294967264 | 8
y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	aK = bu
A:
	ei = m.G1
	if aK != 0 {
		goto B
	}
	cg = 1
C:
	if cg == 0 {
		ab = aK
		b3 = aD
		goto D
	}
	bv = aK
	b2 = aD
E:
	ej = m.G1
	if ej == 0 {
		goto F
	}
	ab = bv
	b3 = b2
D:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	aL = aI
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	al = ai
J:
	eo = m.G1
	if eo == 0 {
		goto K
	}
	ck = K
	cl = aL
	cm = al
L:
	cn = ab
	d = ck
	p = cl
	q = cm
	i = b3
M:
	es = m.G1
	if es == 0 {
		goto N
	}
	bw = I
	L = cn
	aM = J
	T = Q
	U = R
	l = S
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	cD = n
	cE = bw
	G = L
	cF = aM
	dA = U
Q:
	bA = cD
	cG = cE
	bB = cF
	bC = p
	ad = q
	dB = T
	ag = dA
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = m.G1
	if eD == 0 {
		goto S
	}
	aO = bA
	H = cG
	j = bB
	E = bC
	aE = dB
	V = ag
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	aP = aO
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	aQ = aP
X:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(o == 3) != 0 {
		goto Y
	}
	bF = ad
Z:
	eU = m.G1
	if eU == 0 {
		goto aa
	}
	cT = aQ
ab:
	cU = cT
	bG = bF
ac:
	eZ = m.G1
	if eZ == 0 {
		goto ad
	}
	aR = cU
ae:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(o == 4) != 0 {
		goto af
	}
ag:
	bH = aR
	au = bG
ah:
	e3 = m.G1
	if e3 == 0 {
		goto ai
	}
	ah = aE
aj:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(o == 5) != 0 {
		goto ak
	}
	bI = bH
al:
	e7 = m.G1
	if e7 == 0 {
		goto am
	}
	bJ = bI
an:
	e8 = m.G1
	if e8 == 0 {
		N = bJ
		ax = H
		a4 = G
		ay = j
		k = d
		az = E
		O = au
		W = ah
		X = V
		Y = l
		Z = i
		goto b
	}
	bK = bJ
	bL = H
	bM = G
	bN = j
	bO = E
	bP = au
	b5 = ah
	b6 = V
ao:
	e9 = m.G1
	if d != 0 {
		goto ap
	}
	cX = 1
aq:
	if cX == 0 {
		N = bK
		ax = bL
		a4 = bM
		ay = bN
		k = d
		az = bO
		O = bP
		W = b5
		X = b6
		Y = l
		Z = i
		goto b
	}
	cY = bK
	cZ = bL
	c0 = bM
	c1 = bN
	c2 = d
	c3 = bO
	c4 = bP
	dF = b5
	dG = b6
	dH = l
	dI = i
ar:
	fa = m.G1
	if fa == 0 {
		goto as
	}
	aS = cY
	aT = cZ
	aU = c0
	aV = c1
	aW = c2
	aX = c3
	aY = c4
	bi = dF
	bj = dG
	bk = dH
	bl = dI
c:
	fb = m.G1
	if fb == 0 {
		goto at
	}
	c5 = aV
au:
	aZ = aS
	a0 = aT
	a1 = aU
	av = c5
	aw = aW
	a2 = aX
	a3 = aY
	bm = bi
	bn = bj
	bo = bk
	bp = bl
f:
	fd = m.G1
	if fd == 0 {
		goto av
	}
	N = aZ
	ax = a0
	a4 = a1
	ay = av
	k = aw
	az = a2
	O = a3
	W = bm
	X = bn
	Y = bo
	Z = bp
b:
	fe = m.G1
	if fe == 0 {
		goto aw
	}
	a5 = f
	bQ = a4
ax:
	ff = m.G1
	if ff == 0 {
		goto ay
	}
	c7 = ax
	c8 = ay
az:
	c9 = a5
	af = c7
	aA = bQ
	aB = c8
	da = az
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = m.G1
	if fg == 0 {
		goto aB
	}
	a6 = c9
	P = da
aC:
	fh = m.G1
	if fh == 0 {
		goto aD
	}
	a7 = a6
aE:
	fj = m.G1
	if fj == 0 {
		goto aF
	}
	a8 = a7
aG:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(o == 6) != 0 {
		goto aH
	}
	bR = aA
aI:
	fo = m.G1
	if fo == 0 {
		goto aJ
	}
	dd = a8
aK:
	de = dd
	bS = bR
aL:
	ft = m.G1
	if ft == 0 {
		goto aM
	}
	a9 = de
aN:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(o == 7) != 0 {
		goto aO
	}
aP:
	fx = m.G1
	if fx == 0 {
		goto aQ
	}
	df = bS
aR:
	dg = a9
	aC = df
aS:
	fz = m.G1
	if fz == 0 {
		goto aT
	}
	dj = dg
	dk = af
	dl = aB
aU:
	dm = dj
	bb = dk
	bT = aC
	bU = dl
	bV = P
aV:
	fA = m.G1
	if fA == 0 {
		goto aW
	}
	bc = dm
aX:
	fC = m.G1
	if fC == 0 {
		goto aY
	}
	bd = bc
aZ:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(o == 8) != 0 {
		goto a0
	}
	bW = bb
a1:
	fH = m.G1
	if fH == 0 {
		goto a2
	}
	do = bd
a3:
	dp = do
	dq = bW
a4:
	fM = m.G1
	if fM == 0 {
		goto a5
	}
	bX = dp
a6:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(o == 9) != 0 {
		goto a7
	}
a8:
	fQ = m.G1
	if fQ == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 68
	dN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+28))
	f0 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+40))
	f1 = *(*int64)(unsafe.Add(a, uint32(g)+44))
	f2 = *(*int64)(unsafe.Add(a, uint32(g)+52))
	f3 = *(*int64)(unsafe.Add(a, uint32(g)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = dO
	n = dW
	aF = dP
	aG = dQ
	b7 = dR
	bq = dS
	br = dT
	bs = dU
	bt = dV
	bY = f0
	bZ = f1
	b0 = f2
	b1 = f3
	goto j
a:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = z
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = B
	*(*int64)(unsafe.Add(a, uint32(h)+52)) = C
	*(*int64)(unsafe.Add(a, uint32(h)+60)) = D
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 68
	m.StepsLeft = b
	return 0
k:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	o = d3
	goto l
m:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	aH = d5
	goto n
o:
	if aH != 0 {
		cY = n
		cZ = aG
		c0 = aH
		c1 = bq
		c2 = br
		c3 = bs
		c4 = bt
		dF = bY
		dG = bZ
		dH = b0
		dI = b1
		goto ar
	}
	b8 = 8
	b9 = 1
	ca = 0
	dr = 32
	ds = base.I64_extend_i32_s(aG) + base.I64_extend_i32_u(aF)<<37 + 68719476736
	dt = 0
	goto p
r:
	d8 = *(*int32)(unsafe.Add(a, _consts[48]))
	aj = d8
	goto s
t:
	cc = d9
	goto u
v:
	ea = m.G1
	cd = 0
	if base.B2i32(ea == cd)|base.B2i32(o == cd) != 0 {
		goto ba
	}
	aJ = aj
bb:
	ed = m.G1
	if aJ != 0 {
		goto bc
	}
	ce = 1
bd:
	if ce == 0 {
		bv = aJ
		b2 = bf
		goto E
	}
	bu = aJ
	goto w
ba:
	m.StepsLeft = b - 1
	eb = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		r = f
		s = n
		t = I
		u = aj
		v = J
		w = K
		x = aI
		y = ai
		A = Q
		B = R
		C = S
		D = bf
		z = 0
		goto a
	}
	aJ = eb
	goto bb
bc:
	ce = ed
	goto bd
x:
	aD = bf
	goto y
z:
	m.StepsLeft = b - 1
	eg = Fn2305(m, K, aD)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eh = m.G1
	if eh == cf {
		r = f
		s = n
		t = I
		u = bu
		v = J
		w = K
		x = aI
		y = ai
		A = Q
		B = R
		C = S
		D = aD
		z = cf
		goto a
	}
	aK = eg
	goto A
B:
	cg = ei
	goto C
F:
	ch = 7
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ch
	cn = bv
	d = K
	p = ch
	q = 0
	i = b2
	goto M
G:
	ak = I + ab
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = bg
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = bg
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = bg
	*(*int64)(unsafe.Add(a, uint32(ak))) = bg
	aL = ak
	goto H
I:
	m.StepsLeft = b - 1
	em = Fn3837(m, f, R)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		r = f
		s = n
		t = I
		u = ab
		v = J
		w = K
		x = aL
		y = ai
		A = Q
		B = R
		C = S
		D = b3
		z = 2
		goto a
	}
	al = em
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(aL))) = al
	if al != 0 {
		goto be
	}
	ci = 0
bf:
	*(*int32)(unsafe.Add(a, uint32(ab))) = J
	if uint64(S) <= 31 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 267
	cj = 7
bh:
	ck = ab
	cl = cj
	cm = ci
	goto L
be:
	ep = *(*int32)(unsafe.Add(a, uint32(al)))
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	ci = (eq ^ -1) & 1
	goto bf
bg:
	er = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cj = er
	goto bh
N:
	du = S + 1
	co = J + 1
	dv = Q + 32
	cp = I + 32
	dw = R + 2147483648
	cq = base.B2i32(p|q == 0)
	if p|q == 0 {
		I = cp
		cb = cq
		J = co
		K = d
		aI = p
		ai = q
		Q = dv
		R = dw
		S = du
		bf = i
		goto q
	}
	bw = cp
	L = cq
	aM = co
	T = dv
	U = dw
	l = du
	goto O
P:
	if p != 0 {
		bK = n
		bL = bw
		bM = L
		bN = aM
		bO = p
		bP = q
		b5 = T
		b6 = U
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aF
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if n == 0 {
		goto bi
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if aN != 0 {
		aZ = n
		a0 = F
		a1 = L
		av = aN
		aw = d
		a2 = p
		a3 = q
		bm = T
		bn = U
		bo = l
		bp = i
		goto f
	}
	cC = base.B2i32(F <= 0)
	if F <= 0 {
		aZ = cC
		a0 = F
		a1 = L
		av = aN
		aw = d
		a2 = p
		a3 = q
		bm = T
		bn = U
		bo = l
		bp = i
		goto f
	}
	cD = cC
	cE = F
	G = d + 8
	cF = aN
	dA = base.I64_extend_i32_u(F)
	goto Q
bi:
	if F <= 0 {
		aS = n
		aT = F
		aU = L
		aV = aM
		aW = d
		aX = p
		aY = q
		bi = T
		bj = U
		bk = l
		bl = i
		goto c
	}
	e = d + 8
	cr = 0
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = m.G0
	ac = eu - 16
	m.G0 = ac
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am != 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)))
	cv = int32(*(*int8)(unsafe.Add(a, uint32(ao)+1)))
	by = cv & 255
	if 0 <= cv {
		goto bl
	}
	cw = int32(*(*int8)(unsafe.Add(a, uint32(ao)+2)))
	cx = cw & 255
	if 0 <= cw {
		goto bm
	}
	cy = int32(*(*int8)(unsafe.Add(a, uint32(ao)+3)))
	if 0 <= cy {
		goto bn
	}
	cz = 1
	m.StepsLeft = b - 1
	ex = Fn3829(m, ao+cz, ac+8)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ey & 2147483647
	ap = (ex + cz) & 255
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ap
	m.StepsLeft = b - 1
	ez = Fn3829(m, ap+ao, e+24)
	a = m.M
	b = m.StepsLeft
	eA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cA = ez + eA
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cA
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cA
g:
	m.G0 = ac + 16
	cB = e + 32
	bz = cr + 1
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bz < eC {
		e = cB
		cr = bz
		goto bj
	}
	aS = n
	aT = cB
	aU = L
	aV = bz
	aW = d
	aX = p
	aY = q
	bi = T
	bj = U
	bk = l
	bl = i
	goto c
bo:
	dx = 2147483393
	f4 = int64(*(*int32)(unsafe.Add(a, uint32(e)+16)))
	dy = f4 + base.I64_extend_i32_s(an+1)
	if dx <= dy {
		goto bp
	}
	dz = dy
bq:
	*(*uint32)(unsafe.Add(a, uint32(e)+16)) = uint32(dz)
	m.StepsLeft = b - 1
	eB = Fn3829(m, ct, ac+8)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	f6 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = f5 + f6
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eB + am + an
	goto g
bk:
	cs = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if am < cs {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1
	goto g
br:
	ev = *(*int32)(unsafe.Add(a, uint32(bx)))
	an = 0
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = an + (ev + am)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if ew != 0 {
		goto bo
	}
	cu = an + 1
	if am-cs+cu != 0 {
		an = cu
		goto bt
	}
	goto bs
bl:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = by
	ap = 2
	goto d
bm:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = by<<7&16256 | cx
	ap = 3
	goto d
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = cx<<7&16256 | by<<14&2080768 | cy
	ap = 4
	goto d
bp:
	dz = dx
	goto bq
S:
	b4 = ag - 1
	c = G + base.I32_wrap_i64(b4)<<5
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G0
	ae = eE - 16
	m.G0 = ae
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aq != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1
	as = *(*int32)(unsafe.Add(a, uint32(bD)))
	cK = int32(*(*int8)(unsafe.Add(a, uint32(as)+1)))
	bE = cK & 255
	if 0 <= cK {
		goto bw
	}
	cL = int32(*(*int8)(unsafe.Add(a, uint32(as)+2)))
	cM = cL & 255
	if 0 <= cL {
		goto bx
	}
	cN = int32(*(*int8)(unsafe.Add(a, uint32(as)+3)))
	if 0 <= cN {
		goto by
	}
	cO = 1
	m.StepsLeft = b - 1
	eH = Fn3829(m, as+cO, ae+8)
	a = m.M
	b = m.StepsLeft
	eI = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eI & 2147483647
	at = (eH + cO) & 255
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = at
	m.StepsLeft = b - 1
	eJ = Fn3829(m, at+as, c+24)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = eJ + eK
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cP
h:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.G0 = ae + 16
	if eM == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	if uint64(ag) < 2 {
		aS = bA
		aT = c
		aU = G
		aV = bB
		aW = d
		aX = bC
		aY = ad
		bi = ag
		bj = b4
		bk = l
		bl = i
		goto c
	}
	cQ = c - 32
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = base.B2i32(cR == 0)
	H = c
	j = cQ
	E = cR
	aE = ag
	V = b4
	goto T
bz:
	dC = 2147483393
	f7 = int64(*(*int32)(unsafe.Add(a, uint32(c)+16)))
	dD = f7 + base.I64_extend_i32_s(ar+1)
	if dC <= dD {
		goto bA
	}
	dE = dD
bB:
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(dE)
	m.StepsLeft = b - 1
	eL = Fn3829(m, cI, ae+8)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	f9 = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f8 + f9
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = eL + aq + ar
	goto h
bv:
	cH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if aq < cH {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto h
bC:
	eF = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = 0
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = ar + (eF + aq)
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if eG != 0 {
		goto bz
	}
	cJ = ar + 1
	if aq-cH+cJ != 0 {
		ar = cJ
		goto bE
	}
	goto bD
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE
	at = 2
	goto e
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bE<<7&16256 | cM
	at = 3
	goto e
by:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cM<<7&16256 | bE<<14&2080768 | cN
	at = 4
	goto e
bA:
	dE = dC
	goto bB
U:
	if aO != 0 {
		bH = aO
		au = ad
		goto ah
	}
	eO = *(*int32)(unsafe.Add(a, _consts[37]))
	aP = base.B2i32(eO == 0)
	goto V
W:
	if aP != 0 {
		cU = aP
		bG = ad
		goto ac
	}
	eQ = *(*int32)(unsafe.Add(a, _consts[38]))
	aQ = eQ
	goto X
Y:
	m.StepsLeft = b - 1
	eS = m.T0[aQ].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		r = f
		s = aQ
		t = H
		u = G
		v = j
		w = d
		x = E
		y = ad
		A = aE
		B = V
		C = l
		D = i
		z = 3
		goto a
	}
	bF = eS
	goto Z
aa:
	eV = 28492568
	eW = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = eW - bF
	eX = 28492604
	eY = *(*int32)(unsafe.Add(a, _consts[40]))
	cS = eY - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = cS
	cT = cS
	goto ab
ad:
	e0 = *(*int32)(unsafe.Add(a, _consts[41]))
	aR = e0
	goto ae
af:
	m.StepsLeft = b - 1
	m.T0[aR].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		r = f
		s = aR
		t = H
		u = G
		v = j
		w = d
		x = E
		y = bG
		A = aE
		B = V
		C = l
		D = i
		z = 4
		goto a
	}
	goto ag
ai:
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = bh
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = bh
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = bh
	*(*int64)(unsafe.Add(a, uint32(j))) = bh
	ga = int64(*(*int32)(unsafe.Add(a, uint32(H)+16)))
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(d)+4)))
	ah = ga + (gb<<37 + aE<<31) + 64424509440
	goto aj
ak:
	m.StepsLeft = b - 1
	e5 = Fn3837(m, f, ah)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		r = f
		s = bH
		t = H
		u = G
		v = j
		w = d
		x = E
		y = au
		A = ah
		B = V
		C = l
		D = i
		z = 5
		goto a
	}
	bI = e5
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	cV = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cW = base.B2i32(cV == 0)
	if cV == 0 {
		bA = cW
		cG = H
		bB = j
		bC = E
		ad = au
		dB = ah
		ag = V
		goto R
	}
	bJ = cW
	goto an
ap:
	cX = e9
	goto aq
as:
	m.StepsLeft = b
	return 0
at:
	fc = *(*int32)(unsafe.Add(a, uint32(f)+44))
	c5 = fc
	goto au
av:
	if av != 0 {
		N = aZ
		ax = a0
		a4 = a1
		ay = av
		k = aw
		az = a2
		O = a3
		W = bm
		X = bn
		Y = bo
		Z = bp
		goto b
	}
	m.StepsLeft = b
	return aw
aw:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	a5 = base.B2i32(c6 <= 0)
	bQ = c6
	goto ax
ay:
	if a5 != 0 {
		dm = a5
		bb = ax
		bT = bQ
		bU = ay
		bV = az
		goto aV
	}
	c7 = k + 8
	c8 = 0
	goto az
aB:
	db = *(*int32)(unsafe.Add(a, uint32(af)))
	a6 = base.B2i32(db == 0)
	P = db
	goto aC
aD:
	if a6 != 0 {
		dg = a6
		aC = aA
		goto aS
	}
	fi = *(*int32)(unsafe.Add(a, _consts[37]))
	a7 = base.B2i32(fi == 0)
	goto aE
aF:
	if a7 != 0 {
		de = a7
		bS = aA
		goto aL
	}
	fk = *(*int32)(unsafe.Add(a, _consts[38]))
	a8 = fk
	goto aG
aH:
	m.StepsLeft = b - 1
	fm = m.T0[a8].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		r = a8
		s = N
		t = af
		u = aA
		v = aB
		w = k
		x = P
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 6
		goto a
	}
	bR = fm
	goto aI
aJ:
	fp = 28492568
	fq = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fq - bR
	fr = 28492604
	fs = *(*int32)(unsafe.Add(a, _consts[40]))
	dc = fs - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = dc
	dd = dc
	goto aK
aM:
	fu = *(*int32)(unsafe.Add(a, _consts[41]))
	a9 = fu
	goto aN
aO:
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		r = a9
		s = N
		t = af
		u = bS
		v = aB
		w = k
		x = P
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 7
		goto a
	}
	goto aP
aQ:
	fy = *(*int32)(unsafe.Add(a, uint32(k)))
	df = fy
	goto aR
aT:
	dh = af + 32
	ba = aB + 1
	di = base.B2i32(ba < aC)
	if ba < aC {
		c9 = di
		af = dh
		aA = aC
		aB = ba
		da = P
		goto aA
	}
	dj = di
	dk = dh
	dl = ba
	goto aU
aW:
	fB = *(*int32)(unsafe.Add(a, _consts[37]))
	bc = base.B2i32(fB == 0)
	goto aX
aY:
	if bc != 0 {
		dp = bc
		dq = bb
		goto a4
	}
	fD = *(*int32)(unsafe.Add(a, _consts[38]))
	bd = fD
	goto aZ
a0:
	m.StepsLeft = b - 1
	fF = m.T0[bd].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		r = bd
		s = N
		t = bb
		u = bT
		v = bU
		w = k
		x = bV
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 8
		goto a
	}
	bW = fF
	goto a1
a2:
	fI = 28492568
	fJ = *(*int32)(unsafe.Add(a, _consts[39]))
	*(*int32)(unsafe.Add(a, _consts[39])) = fJ - bW
	fK = 28492604
	fL = *(*int32)(unsafe.Add(a, _consts[40]))
	dn = fL - 1
	*(*int32)(unsafe.Add(a, _consts[40])) = dn
	do = dn
	goto a3
a5:
	fN = *(*int32)(unsafe.Add(a, _consts[41]))
	bX = fN
	goto a6
a7:
	m.StepsLeft = b - 1
	m.T0[bX].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		r = bX
		s = N
		t = dq
		u = bT
		v = bU
		w = k
		x = bV
		y = O
		A = W
		B = X
		C = Y
		D = Z
		z = 9
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b
	return 0
}
func Fn4066(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, bT, bU, bV, bW, bX, i, bY, bZ, b0, b1, b2, b3, b4, b, c int32
	var aV, T, j, k, aW, b5, b6, b7, b8, b9, ca, cb, g, cc, cd, aX int32
	var G, h, ce, al, am, H, U, cf, aY, an, cg, aZ, ch, ci, a0, cj int32
	var ck, ao, a1, cl, ap, f, D, I, e, cm, E, cn, a2, co, aq, a3 int32
	var a4, cp, cq, cr, a5, a6, cs, ct, ar, as, at, l, V, au, cu, a7 int32
	var cv, av, a8, cw, cx, a9, cy, cz, aw, ba, bb, W, ax, bc, cA, bd int32
	var X, ay, az, cB, cC, cD, cE, be, aA, bf, bg, cF, bh, cG, bi, bj int32
	var Y, aB, bk, bl, aC, bm, aD, aE, F, bn, bo, aF, aG, Z, bp, n int32
	var aa, ab, cH, bq, br, cI, aH, bs, bt, cJ, cK, bu, J, K, o, bv int32
	var cL, aI, bw, cM, cN, cO, bx, by, cP, cQ, L, aJ, N, aK, bz, bA int32
	var bB, ac, aL, cR, bC, cS, bD, cT, ad, ae, af, ag, cU, cV, cW, aM int32
	var cX, bE, bF, bG, bH, cY, p, q, r, s, t, cZ, O, P, Q, R int32
	var S, c0, c1, c2, ah, aN, aO, aP, aQ, c3, c4, ai, c5, c6, c7, bI int32
	var aR, bJ, bK, bL, bM, c8, bN, c9, da, db, dc, dd, bO, de, df, aS int32
	var bP, dg, dh, di, dj, dk, dl, dm, bQ, dn, do, aj, dp, aT, aU, dq int32
	var bR, dr, ds, dt, du, dv, dw, dx, dy, bS, dz, dA, dB, dC, dD, u int32
	var v, w, x, y, z, A, dE, dF, dG, dH, dI, dJ, B, dK, dL, dM int32
	var ak int64
	C = 0
	bT = m.G1
	if bT == 2 {
		goto i
	}
	b = l0
	c = l1
	aV = C
	T = C
	j = C
	k = C
	aW = C
j:
	b5 = m.G1
	if b5 == 2 {
		goto k
	}
	g = C
l:
	cc = m.G1
	if cc == 0 {
		goto m
	}
	G = aV
	h = aW
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	H = G
	U = T
p:
	cf = m.G1
	if H != 0 {
		goto q
	}
	aY = 1
r:
	an = 0
	cg = m.G1
	if base.B2i32(cg == an)|base.B2i32(g == an) != 0 {
		goto s
	}
	aZ = an
t:
	if aZ != 0 {
		goto u
	}
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	f = H
	D = U
	I = j
	e = k
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	E = I
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	l = f
	V = D
	au = E
D:
	cu = m.G1
	if cu == 0 {
		goto E
	}
	X = l
	ay = V
	az = au
F:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	be = X
J:
	aA = be
	bf = ay
	bg = az
K:
	cF = m.G1
	if cF == 0 {
		goto L
	}
	n = aA
	aa = bf
	ab = bg
M:
	cH = m.G1
	if cH == 0 {
		goto N
	}
	ac = n
	aL = aa
O:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	ad = ac
	ae = aL
	af = ab
	ag = e
Q:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aM = af
S:
	cX = m.G1
	if cX == 0 {
		goto T
	}
U:
	bE = ad
	bF = ae
	bG = aM
	bH = ag
V:
	cY = m.G1
	if cY == 0 {
		goto W
	}
X:
	p = c
	q = bE
	r = bF
	s = bG
	t = bH
b:
	cZ = m.G1
	if cZ == 0 {
		goto Y
	}
	O = p
	P = q
	Q = r
	R = s
	S = t
c:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	c2 = m.G1
	if c2 == 0 {
		goto ab
	}
	ah = O
	aN = P
	aO = Q
	aP = R
	aQ = S
ac:
	c3 = m.G1
	if c3 == 0 {
		goto ad
	}
	ai = b
ae:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	c7 = m.G1
	if c7 == 0 {
		goto ah
	}
	bI = ai
	aR = ah
	bJ = aN
	bK = aO
	bL = aP
	bM = aQ
ai:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
ak:
	dD = m.G1
	if dD == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 28
	bX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bY
	c = b4
	aV = bZ
	T = b0
	j = b1
	k = b2
	aW = b3
	goto j
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = A
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 28
	m.StepsLeft = d
	return 0
k:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	g = cb
	goto l
m:
	cd = m.G0
	aX = cd - 16
	m.G0 = aX
	G = base.B2i32(b == 0)
	h = aX
	goto n
o:
	if G != 0 {
		O = c
		P = G
		Q = T
		R = j
		S = k
		goto c
	}
	if b&3 != 0 {
		O = c
		P = G
		Q = T
		R = j
		S = k
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = al & 2048
	if am != 0 {
		O = c
		P = al
		Q = am
		R = j
		S = k
		goto c
	}
	H = base.B2i32(al&16415 != 16389)
	U = am
	goto p
q:
	aY = cf
	goto r
s:
	aZ = aY
	goto t
u:
	m.StepsLeft = d - 1
	Fn9598(m, b)
	a = m.M
	d = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		u = b
		v = c
		w = H
		x = U
		y = j
		z = k
		A = 0
		goto a
	}
	goto v
w:
	m.StepsLeft = d - 1
	Fn4019(m, b)
	a = m.M
	d = m.StepsLeft
	a0 = 1
	cj = m.G1
	if cj == a0 {
		u = b
		v = c
		w = H
		x = U
		y = j
		z = k
		A = a0
		goto a
	}
	goto x
y:
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = ao & 8192
	if a1 != 0 {
		goto am
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ap = cl
an:
	f = ao
	D = a1
	I = base.B2i32(ap == c)
	e = ap
	goto z
am:
	ap = int32(uint32(ao)>>15) & 127
	goto an
A:
	if I != 0 {
		p = c
		q = f
		r = D
		s = I
		t = e
		goto b
	}
	if 536870912 <= c {
		ah = c
		aN = f
		aO = D
		aP = I
		aQ = e
		goto ac
	}
	E = base.B2i32(c <= e)
	goto B
C:
	if E != 0 {
		n = f
		aa = D
		ab = E
		goto M
	}
	if D != 0 {
		goto ao
	}
	if f&16777216 != 0 {
		goto ap
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ar = f
	as = E
	at = ct
d:
	l = ar
	V = base.B2i32(c <= at)
	au = as
	goto D
ao:
	if f&31 == 26 {
		goto aq
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = co
ar:
	a3 = 66584576
	a4 = base.B2i32(aq&a3 == a3)
	if a4 == 0 {
		goto as
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(cp+16))))
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = cr
	a6 = cq - 12
at:
	ar = a5
	as = a4
	at = int32(uint32(a6) >> 2)
	goto d
aq:
	if f&131072 != 0 {
		goto au
	}
	a2 = 1610612736
av:
	aq = a2
	goto ar
au:
	a2 = 1879048193
	goto av
as:
	a5 = f
	a6 = int32(uint32(aq)>>17) & 508
	goto at
ap:
	cs = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ar = f
	as = E
	at = cs
	goto d
E:
	if V != 0 {
		aA = l
		bf = V
		bg = au
		goto K
	}
	if l&8192 != 0 {
		goto aw
	}
	if l&16777216 != 0 {
		goto ax
	}
	cz = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = cz
e:
	ba = base.I32_div_s(aw, int32(2))
	bb = 16
	if bb < ba {
		goto ay
	}
	W = bb
az:
	ax = 536870911 - c
	bc = base.I32_div_s(ax, int32(2))
	cA = base.B2i32(W < ax)
	if W < ax {
		goto aA
	}
	bd = bc
aB:
	X = bd + c
	ay = cA
	az = bc
	goto F
aw:
	if l&31 == 26 {
		goto aC
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = cv
aD:
	a8 = 66584576
	if av&a8 != a8 {
		goto aE
	}
	cw = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cw+16))))
	a9 = cx - 12
aF:
	aw = int32(uint32(a9) >> 2)
	goto e
aC:
	if l&131072 != 0 {
		goto aG
	}
	a7 = 1610612736
aH:
	av = a7
	goto aD
aG:
	a7 = 1879048193
	goto aH
aE:
	a9 = int32(uint32(av)>>17) & 508
	goto aF
ax:
	cy = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aw = cy
	goto e
ay:
	W = ba
	goto az
aA:
	bd = W
	goto aB
G:
	m.StepsLeft = d - 1
	Fn4044(m, b, X)
	a = m.M
	d = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		u = b
		v = c
		w = X
		x = ay
		y = az
		z = e
		A = 2
		goto a
	}
	goto H
I:
	cE = *(*int32)(unsafe.Add(a, uint32(b)))
	be = cE
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	bh = c - e
	if aA&8192 != 0 {
		goto aI
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bi = cG
aJ:
	bj = bi + e<<2
	Y = bh & 7
	if Y != 0 {
		goto aK
	}
	bm = bj
	aD = Y
	aE = bh
aL:
	if uint32(e-c) <= 4294967288 {
		goto aM
	}
	aG = aE
aN:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 12
	Z = *(*int32)(unsafe.Add(a, uint32(b)))
	if Z&8192 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	p = c
	q = Z
	r = aD
	s = aG
	t = e
	goto b
aI:
	bi = b + 12
	goto aJ
aK:
	aB = bj
	bk = Y
aP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = 2
	bl = aB + 4
	aC = bk - 1
	if aC != 0 {
		aB = bl
		bk = aC
		goto aP
	}
	bm = bl
	aD = aC
	aE = c - e - Y
	goto aL
aM:
	F = bm
	bn = aE
aQ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ak = 8589934594
	*(*int64)(unsafe.Add(a, uint32(F))) = ak
	*(*int64)(unsafe.Add(a, uint32(F+24))) = ak
	*(*int64)(unsafe.Add(a, uint32(F+16))) = ak
	bo = 8
	*(*int64)(unsafe.Add(a, uint32(F+bo))) = ak
	aF = bn - bo
	if aF != 0 {
		F = F + 32
		bn = aF
		goto aQ
	}
	aG = aF
	goto aN
aO:
	bp = Z&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	p = bp
	q = Z
	r = aD
	s = aG
	t = e
	goto b
N:
	if aa != 0 {
		goto aR
	}
	if n&31 != 26 {
		goto f
	}
	if n&118810 == 53274 {
		goto f
	}
	if n&131072 != 0 {
		goto aS
	}
	br = 1610612736
aT:
	aH = br
aU:
	bs = 66584576
	bt = base.B2i32(aH&bs == bs)
	if bt == 0 {
		goto aV
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(cJ+16))))
	bu = cK - 12
aW:
	if c <= int32(uint32(bu)>>2) {
		goto aX
	}
	ac = base.B2i32(e <= c+16)
	aL = bt
	goto O
aR:
	bq = n&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	p = bq
	q = n
	r = aa
	s = ab
	t = e
	goto b
f:
	cI = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aH = cI
	goto aU
aS:
	br = 1879048193
	goto aT
aV:
	bu = int32(uint32(aH)>>17) & 508
	goto aW
aX:
	J = b + 12
	K = *(*int32)(unsafe.Add(a, uint32(b+20)))
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&8192 != 0 {
		goto aY
	}
	if o&16777216 != 0 {
		goto aZ
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = o
	aJ = cQ
g:
	N = L | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if 1073741824 <= uint32(c) {
		bI = b
		aR = c
		bJ = L
		bK = N
		bL = K
		bM = J
		goto ai
	}
	aK = L & 4096
	if c == 0 {
		goto h
	}
	bz = c << 2
	if bz == 0 {
		goto h
	}
	base.MemoryCopy(m, J, K, bz)
h:
	bA = N&-4161537 | c<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	if aK != 0 {
		p = bA
		q = aK
		r = N
		s = K
		t = J
		goto b
	}
	bB = aJ << 2
	m.StepsLeft = d - 1
	Fn5863(m, K, bB)
	a = m.M
	d = m.StepsLeft
	p = bB
	q = aK
	r = N
	s = K
	t = J
	goto b
aY:
	if o&31 == 26 {
		goto a0
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aI = cL
a1:
	bw = 66584576
	if aI&bw != bw {
		goto a2
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(cM+16))))
	cO = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = cO
	by = cN - 12
a3:
	L = bx
	aJ = int32(uint32(by) >> 2)
	goto g
a0:
	if o&131072 != 0 {
		goto a4
	}
	bv = 1610612736
a5:
	aI = bv
	goto a1
a4:
	bv = 1879048193
	goto a5
a2:
	bx = o
	by = int32(uint32(aI)>>17) & 508
	goto a3
aZ:
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	L = o
	aJ = cP
	goto g
P:
	if ac != 0 {
		bE = ac
		bF = aL
		bG = ab
		bH = e
		goto V
	}
	bC = b + 20
	cS = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = b + 16
	cT = *(*int32)(unsafe.Add(a, uint32(bD)))
	ad = bC
	ae = bD
	af = cT
	ag = cS
	goto Q
R:
	m.StepsLeft = d - 1
	cV = Fn5861(m, ag, c, 4, af)
	a = m.M
	d = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = b
		v = c
		w = ad
		x = ae
		y = af
		z = ag
		A = 3
		goto a
	}
	aM = cV
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	*(*int32)(unsafe.Add(a, uint32(ad))) = aM
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	goto X
Y:
	m.G0 = h + 16
	m.StepsLeft = d
	return b
Z:
	m.StepsLeft = d - 1
	Fn5243(m, b)
	a = m.M
	d = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		u = b
		v = O
		w = P
		x = Q
		y = R
		z = S
		A = 4
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	c4 = *(*int32)(unsafe.Add(a, _consts[49]))
	ai = c4
	goto ae
af:
	m.StepsLeft = d - 1
	Fn5099(m, ai, 25253059, h)
	a = m.M
	d = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		u = ai
		v = ah
		w = aN
		x = aO
		y = aP
		z = aQ
		A = 5
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	bN = 0
	c9 = m.G1
	if c9 == 2 {
		goto a6
	}
	aS = 4
	bP = bN
a7:
	dg = m.G1
	if dg == 2 {
		goto a8
	}
	bQ = bN
a9:
	dn = m.G1
	if dn == 0 {
		goto ba
	}
	aT = aS
	aU = bP
bb:
	dq = m.G1
	bR = 0
	if base.B2i32(dq == bR)|base.B2i32(bQ == bR) != 0 {
		goto bc
	}
bd:
	ds = m.G1
	if ds == 0 {
		goto be
	}
bf:
	dC = m.G1
	if dC == 1 {
		u = bI
		v = aR
		w = bJ
		x = bK
		y = bL
		z = bM
		A = 6
		goto a
	}
	goto ak
a6:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bO)))
	df = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aS = de
	bP = df
	goto a7
bg:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = aU
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	goto bf
a8:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bQ = dm
	goto a9
ba:
	do = m.G0
	aj = do - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aR
	dp = *(*int32)(unsafe.Add(a, _consts[50]))
	aT = dp
	aU = aj
	goto bb
bc:
	m.StepsLeft = d - 1
	Fn5099(m, aT, 25350671, aU)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto bg
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, e9, fa, fb, fc, fd, d, fe, ff, fg, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, x, a1, cW, S, T, b5, U, V, as, D, E int32
	var cX, F, G, fs, ft, fu, fv, fw, fx, fy, h, fz, cY, cZ, b6, a2 int32
	var fA, c0, fB, fC, c, fD, fE, O, at, fF, c1, fG, a3, fH, fI, fJ int32
	var fK, fL, W, fM, fN, fO, fP, fQ, fR, X, a4, a5, c2, c3, c4, fS int32
	var fT, fU, fV, fW, fX, fY, b7, fZ, f0, a6, c5, c6, f1, f2, f3, a7 int32
	var au, b8, f4, c7, c8, f5, f6, H, f7, f8, c9, Y, b9, a8, ca, f9 int32
	var da, db, dc, dd, ga, de, df, dg, dh, di, gb, dj, gc, gd, dk, dl int32
	var dm, dn, do, ge, gf, gg, gh, gi, gj, Z, gk, gl, gm, dp, dq, gn int32
	var cb, gp, cc, gq, dr, av, gr, cd, gs, gt, gu, gv, gw, aa, gx, gy int32
	var gz, gA, gB, gC, ce, a9, ba, bb, ds, dt, gD, gE, gF, gG, gH, gI int32
	var gJ, cf, gK, gL, cg, du, gM, gN, gO, bc, bd, ch, gP, dv, dw, gQ int32
	var gR, I, gS, gT, dx, be, bf, ci, gU, dy, dz, dA, gV, dB, dC, dD int32
	var dE, gW, dF, gX, gY, dG, dH, dI, dJ, gZ, g0, g1, g2, g3, g4, ab int32
	var g5, g6, g7, dK, g8, aw, g9, dL, dM, bg, bh, ha, hb, hc, cj, hd int32
	var dN, dO, dP, e, he, ck, hf, cl, bi, cm, ax, hg, cn, dQ, hh, co int32
	var ay, bj, bk, az, hi, dR, cp, dS, J, dT, K, P, ac, bl, dU, dV int32
	var dW, dX, y, hj, dY, hk, hl, dZ, hm, d0, d1, d2, d3, z, A, d4 int32
	var ad, d5, hn, aA, d6, ho, hp, d7, d8, d9, hq, bm, bn, bo, bp, hr int32
	var hs, ht, bq, hu, ea, eb, hv, ec, ed, ee, B, ef, ae, eg, hw, eh int32
	var cq, af, hx, ei, hy, hz, ej, ek, el, br, bs, hA, hB, hC, cr, hD int32
	var bt, bu, aB, hE, hF, bv, bw, bx, hG, hH, hI, by, hJ, em, en, bz int32
	var aC, aD, aE, hK, hL, cs, bA, ct, aF, aG, cu, ag, bB, ah, ai, hM int32
	var hN, eo, bC, cv, cw, hO, cx, hP, hQ, hR, hS, hT, cy, hU, hV, hW int32
	var cz, ep, cA, hX, hY, hZ, h0, h1, h2, h3, cB, h4, h5, bD, h6, eq int32
	var h7, h8, aH, h9, er, ia, ib, es, cC, ic, id, et, ie, ig, eu, ev int32
	var ew, ih, ii, ij, ik, il, im, cD, in, io, ip, ex, iq, aj, ir, ey int32
	var ak, aI, L, bE, ez, aJ, eA, Q, is, eB, bF, bG, it, eC, iu, iv int32
	var iw, eD, eE, eF, eG, eH, al, aK, N, am, eI, eJ, ix, bH, iy, iz int32
	var iA, eK, eL, iB, cE, R, iC, bI, iD, iE, iF, iG, iH, aL, iI, iJ int32
	var iK, iL, iM, i, cF, eM, eN, aM, iN, iO, iP, iQ, iR, iS, iT, bJ int32
	var iU, eO, cG, an, bK, aN, iV, iW, eP, eQ, cH, aO, aP, iX, bL, cI int32
	var cJ, iY, eR, iZ, i0, eS, i1, eT, i2, eU, bM, bN, i3, i4, eV, i5 int32
	var cK, i6, aQ, bO, bP, bQ, i7, i8, i9, cL, cM, cN, cO, cP, ja, jb int32
	var jc, jd, je, jf, aR, jg, jh, ji, eW, jj, cQ, jk, jl, aS, eX, jm int32
	var jn, jo, eY, cR, jp, bR, aT, aU, bS, cS, bT, jq, jr, bU, js, bV int32
	var jt, ju, jv, jw, jx, aV, jy, jz, jA, jB, jC, C, ao, aW, eZ, aX int32
	var jD, jE, jF, jG, jH, jI, jJ, aY, jK, ap, jL, jM, e0, e1, cT, aq int32
	var ar, jN, bW, cU, cV, jO, e2, jP, jQ, e3, jR, e4, jS, e5, bX, jT int32
	var jU, e6, jV, aZ, jW, jX, jY, jZ, bY, bZ, b0, j0, j1, j2, b1, b2 int32
	var b3, b4, j3, j4, j5, j6, j7, j8, a0, j9, ka, kb, e7, kc, e8, kd int32
	var ke, j, k, l, n, o, p, q, r, s, t, u, v, w, kf, kg int32
	var kh, ki, kj, kk, f, kl, km, kn int32
	_ = id
	g = 0
	e9 = m.G1
	if e9 == 2 {
		goto w
	}
	x = l0
	a1 = l1
	cW = g
	S = g
	T = g
	b5 = g
	U = g
	V = g
	as = g
	D = g
	E = g
	cX = g
	F = g
	G = g
x:
	fs = m.G1
	if fs == 2 {
		goto y
	}
	h = g
z:
	fz = m.G1
	if fz == 0 {
		goto A
	}
	b6 = cW
	a2 = cX
B:
	fA = m.G1
	c0 = 0
	if base.B2i32(fA == c0)|base.B2i32(h == c0) != 0 {
		goto C
	}
	c = b5
D:
	fD = m.G1
	if fD == 0 {
		goto E
	}
	O = a1
	at = b6
F:
	fF = m.G1
	if at != 0 {
		goto G
	}
	c1 = 1
H:
	if c1 != 0 {
		goto I
	}
	cc = as
J:
	gq = m.G1
	if gq == 0 {
		goto K
	}
	av = at
L:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aw = cc
N:
	g9 = m.G1
	if g9 == 0 {
		goto O
	}
	bg = O
	bh = S
P:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	cj = av
R:
	hd = m.G1
	if hd == 0 {
		goto S
	}
T:
	dN = bg
	dO = cj
	dP = bh
	e = aw
U:
	he = m.G1
	if he == 0 {
		goto V
	}
	bi = dN
	cm = dO
	ax = dP
W:
	hg = m.G1
	if hg == 0 {
		goto X
	}
	ay = cm
	bj = T
	bk = U
	az = V
Y:
	hi = m.G1
	if hi == 0 {
		goto Z
	}
	dS = ay
	J = az
	dT = D
	K = E
	P = F
	ac = G
aa:
	bl = bi
	dU = dS
	dV = ax
	dW = bj
	dX = bk
	y = dT
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj == 0 {
		goto ac
	}
	d1 = bl
	d2 = dU
	d3 = dV
	z = dW
ad:
	A = d1
	d4 = d2
	ad = d3
	d5 = dX
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hn = m.G1
	if hn == 0 {
		goto af
	}
	bm = A
	bn = d4
	bo = ad
	bp = d5
ag:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 4) != 0 {
		goto ah
	}
	bq = bn
ai:
	hu = m.G1
	if hu == 0 {
		goto aj
	}
	eb = bq
ak:
	hv = m.G1
	if hv == 0 {
		goto al
	}
	ed = bm
	ee = bo
am:
	B = ed
	ef = eb
	ae = ee
	eg = bp
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = m.G1
	if hw == 0 {
		goto ao
	}
	cq = ef
	af = eg
ap:
	hx = m.G1
	if hx == 0 {
		goto aq
	}
	br = cq
	bs = af
ar:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
	cr = B
at:
	hD = m.G1
	if hD == 0 {
		bz = cr
		aC = br
		aD = ae
		aE = bs
		goto e
	}
	bt = cr
	bu = br
	aB = bs
k:
	hE = m.G1
	if hE == 0 {
		goto au
	}
	bv = bt
	bw = bu
	bx = ae
av:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(h == 6) != 0 {
		goto aw
	}
	by = bw
ax:
	hJ = m.G1
	if hJ == 0 {
		goto ay
	}
	en = by
az:
	bz = bv
	aC = en
	aD = bx
	aE = aB
e:
	hK = m.G1
	if hK == 0 {
		goto aA
	}
	cs = bz
	bA = aC
	ct = aD
	aF = z
	aG = aE
	cu = J
	ag = y
	bB = K
	ah = P
	ai = ac
l:
	hM = m.G1
	if hM == 0 {
		goto aB
	}
	bC = cs
	cv = ct
	cw = cu
aC:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(h == 7) != 0 {
		goto aD
	}
	aj = bC
aE:
	ir = m.G1
	if ir == 0 {
		goto aF
	}
	ey = aj
	ak = bA
	aI = bB
aG:
	L = ey
	bE = cv
	ez = aF
	aJ = c
	eA = aG
	Q = cw
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = m.G1
	if is == 0 {
		goto aI
	}
	bF = ez
	bG = eA
aJ:
	it = m.G1
	if it == 0 {
		goto aK
	}
	eF = L
	eG = bE
	eH = bF
	al = bG
	aK = Q
aL:
	N = eF
	am = eG
	eI = eH
	eJ = aJ
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = m.G1
	if ix == 0 {
		goto aN
	}
	cE = eI
	R = eJ
aO:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(h == 8) != 0 {
		goto aP
	}
	cQ = cE
aQ:
	jk = m.G1
	jl = m.G1
	if jl != 0 {
		goto aR
	}
	aS = base.B2i32(cQ == 0)
aS:
	if aS != 0 {
		goto aT
	}
	eX = 1
aU:
	if eX != 0 {
		goto aV
	}
	cR = R
aW:
	jp = m.G1
	if jp == 0 {
		goto aX
	}
	bR = N
	aT = am
	aU = aS
	bS = cR
	cS = al
	bT = aK
m:
	jq = m.G1
	if jq == 0 {
		goto aY
	}
	bU = cS
aZ:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(h == 10) != 0 {
		goto a0
	}
	e8 = bU
a1:
	kd = m.G1
	if kd == 0 {
		goto a2
	}
b:
	ke = m.G1
	if ke == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 56
	fd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(d)))
	ff = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(d)+48))
	fq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = fe
	a1 = fr
	cW = ff
	S = fg
	T = fh
	b5 = fj
	U = fi
	V = fk
	as = fl
	D = fm
	E = fn
	cX = fo
	F = fp
	G = fq
	goto x
a:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = w
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = v
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 56
	m.StepsLeft = b
	return 0
y:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	h = fy
	goto z
A:
	cY = m.G0
	cZ = cY - 16
	m.G0 = cZ
	b6 = cY
	a2 = cZ
	goto B
C:
	m.StepsLeft = b - 1
	fB = Fn7699(m, a1, 7, 25170190, 3361)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		j = a1
		k = b6
		l = S
		n = T
		o = b5
		p = U
		q = V
		r = as
		s = D
		t = E
		u = F
		v = G
		w = 0
		goto a
	}
	c = fB
	goto D
E:
	fE = *(*int32)(unsafe.Add(a, _consts[51]))
	O = fE
	at = 0
	goto F
G:
	c1 = fF
	goto H
I:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 1) != 0 {
		goto a4
	}
	cb = as
a5:
	gp = m.G1
	if gp == 0 {
		dN = O
		dO = at
		dP = S
		e = cb
		goto U
	}
	cc = cb
	goto J
a4:
	a3 = 0
	fH = m.G1
	if fH == 2 {
		goto a6
	}
	X = O
	a4 = 8199
	a5 = 24
	c2 = a3
	c3 = a3
	c4 = a3
a7:
	fS = m.G1
	if fS == 2 {
		goto a8
	}
	b7 = a3
a9:
	fZ = m.G1
	if fZ == 0 {
		goto ba
	}
	a7 = c2
	au = c3
	b8 = c4
bb:
	f4 = m.G1
	c7 = 0
	if base.B2i32(f4 == c7)|base.B2i32(b7 == c7) != 0 {
		goto bc
	}
	H = a5
bd:
	f7 = m.G1
	f8 = m.G1
	if f8 != 0 {
		goto be
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if H&3 != 0 {
		b9 = X
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if Y&31 != 26 {
		b9 = Y
		goto f
	}
	if Y&127002 == 53274 {
		b9 = Y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y & -131078
	db = Y
	dc = c9
	dd = au
bf:
	ga = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	de = db
	df = dc
	dg = dd
	dh = base.B2i32(ga&64 == 0)
bg:
	if dh != 0 {
		goto bh
	}
	di = 1
bi:
	if di != 0 {
		goto bj
	}
bk:
	gd = m.G1
	if gd == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dq = 1
	gn = m.G1
	if gn == dq {
		j = O
		k = at
		l = S
		n = T
		o = c
		p = U
		q = V
		r = as
		s = D
		t = E
		u = F
		v = G
		w = dq
		goto a
	}
	cb = dp
	goto a5
a6:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 24
	fL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(W)))
	fN = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(W)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(W)+20))
	fR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = fM
	a4 = fR
	a5 = fN
	c2 = fO
	c3 = fP
	c4 = fQ
	goto a7
o:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = do
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = dl
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = dm
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = dn
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = b8
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 24
	dp = 0
	goto n
a8:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 4
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	b7 = fY
	goto a9
ba:
	f0 = m.G0
	a6 = f0 - 16
	m.G0 = a6
	m.StepsLeft = b - 1
	c5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = c5
	c6 = 12
	f1 = *(*int32)(unsafe.Add(a, uint32(c5+28)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1+c6)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+328)))
	a7 = a6
	au = f3
	b8 = a6 + c6
	goto bb
bc:
	c8 = 1
	m.StepsLeft = b - 1
	f5 = Fn5662(m, au, X, a4, c8, a5, b8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == c8 {
		dk = X
		dl = a4
		dm = a5
		dn = au
		do = 0
		goto o
	}
	H = f5
	goto bd
be:
	de = X
	df = a4
	dg = au
	dh = X
	goto bg
f:
	a8 = int32(uint32(c9-12) >> 2)
	ca = 127
	f9 = base.B2i32(uint32(a8) < uint32(ca))
	if uint32(a8) < uint32(ca) {
		goto bm
	}
	da = ca
bn:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = da<<19 | 1610612736
	db = b9
	dc = a8
	dd = f9
	goto bf
bm:
	da = a8
	goto bn
bh:
	di = f7
	goto bi
bj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(b7 == 1) != 0 {
		goto bo
	}
bp:
	goto bk
bo:
	m.StepsLeft = b - 1
	Fn5663(m, H)
	a = m.M
	b = m.StepsLeft
	dj = 1
	gc = m.G1
	if gc == dj {
		dk = de
		dl = df
		dm = H
		dn = dg
		do = dj
		goto o
	}
	goto bp
bl:
	m.G0 = a7 + 16
	dp = H
	goto n
K:
	dr = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = dr
	av = dr
	goto L
M:
	cd = 0
	gs = m.G1
	if gs == 2 {
		goto bq
	}
	ce = av
	a9 = O
	ba = 7
	bb = 24
	ds = cd
	dt = cd
br:
	gD = m.G1
	if gD == 2 {
		goto bs
	}
	cf = cd
bt:
	gK = m.G1
	if gK == 0 {
		goto bu
	}
	bc = ce
	bd = ds
	ch = dt
bv:
	gP = m.G1
	dv = 0
	if base.B2i32(gP == dv)|base.B2i32(cf == dv) != 0 {
		goto bw
	}
	I = bc
bx:
	gS = m.G1
	gT = m.G1
	if gT != 0 {
		goto by
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if I&3 != 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if be&31 != 26 {
		goto g
	}
	if be&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = be & -131078
	dz = be
	dA = dx
bz:
	gV = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	dB = dz
	dC = dA
	dD = base.B2i32(gV&64 == 0)
bA:
	if dD != 0 {
		goto bB
	}
	dE = 1
bC:
	if dE != 0 {
		goto bD
	}
bE:
	gY = m.G1
	if gY == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g8 = m.G1
	if g8 == 1 {
		j = O
		k = av
		l = S
		n = T
		o = c
		p = U
		q = V
		r = cc
		s = D
		t = E
		u = F
		v = G
		w = 2
		goto a
	}
	aw = dK
	goto N
bq:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 24
	gw = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(aa)))
	gy = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ce = gx
	a9 = gC
	ba = gy
	bb = gz
	ds = gA
	dt = gB
	goto br
q:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = dJ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = dG
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = dI
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = ch
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	dK = 0
	goto p
bs:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	cf = gJ
	goto bt
bu:
	gL = m.G0
	cg = gL - 16
	m.G0 = cg
	du = 12
	gM = *(*int32)(unsafe.Add(a, uint32(ce+28)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM+du)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN+328)))
	bc = gO
	bd = cg
	ch = cg + du
	goto bv
bw:
	dw = 1
	m.StepsLeft = b - 1
	gQ = Fn5662(m, bc, a9, ba, dw, bb, ch)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == dw {
		dG = bc
		dH = ba
		dI = bb
		dJ = 0
		goto q
	}
	I = gQ
	goto bx
by:
	dB = ba
	dC = bb
	dD = a9
	goto bA
g:
	bf = int32(uint32(dx-12) >> 2)
	ci = 127
	gU = base.B2i32(uint32(bf) < uint32(ci))
	if uint32(bf) < uint32(ci) {
		goto bG
	}
	dy = ci
bH:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = dy<<19 | 1610612736
	dz = gU
	dA = bf
	goto bz
bG:
	dy = bf
	goto bH
bB:
	dE = gS
	goto bC
bD:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(cf == 1) != 0 {
		goto bI
	}
bJ:
	goto bE
bI:
	m.StepsLeft = b - 1
	Fn5663(m, I)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gX = m.G1
	if gX == dF {
		dG = I
		dH = dB
		dI = dC
		dJ = dF
		goto q
	}
	goto bJ
bF:
	m.G0 = bd + 16
	dK = I
	goto p
O:
	dL = aw + 20
	*(*int32)(unsafe.Add(a, uint32(dL))) = 0
	dM = aw + 12
	*(*int64)(unsafe.Add(a, uint32(dM))) = 0
	bg = dL
	bh = dM
	goto P
Q:
	m.StepsLeft = b - 1
	hb = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		j = bg
		k = av
		l = bh
		n = T
		o = c
		p = U
		q = V
		r = aw
		s = D
		t = E
		u = F
		v = G
		w = 3
		goto a
	}
	cj = hb
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	*(*int32)(unsafe.Add(a, uint32(bg))) = cj
	goto T
V:
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if ck&8192 != 0 {
		goto bK
	}
	hf = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cl = hf
bL:
	bi = ck
	cm = base.B2i32(cl == 0)
	ax = cl
	goto W
bK:
	cl = int32(uint32(ck)>>15) & 127
	goto bL
X:
	if cm != 0 {
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	dQ = cn & 8192
	if dQ != 0 {
		goto bM
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	co = hh
bN:
	if co == 0 {
		goto b
	}
	ay = co
	bj = cn
	bk = dQ
	az = base.B2i32(16 < ax)
	goto Y
bM:
	co = int32(uint32(cn)>>15) & 127
	goto bN
Z:
	if az != 0 {
		cs = bi
		bA = ay
		ct = ax
		aF = bj
		aG = bk
		cu = az
		ag = D
		bB = E
		ah = F
		ai = G
		goto l
	}
	dR = base.B2i32(16 < ay)
	if 16 < ay {
		cs = bi
		bA = dR
		ct = ax
		aF = bj
		aG = bk
		cu = az
		ag = D
		bB = E
		ah = F
		ai = G
		goto l
	}
	cp = 12
	dS = dR
	J = c + cp
	dT = 0
	K = e + cp
	P = x + cp
	ac = x + 20
	goto aa
ac:
	dY = bl & 8192
	if dY == 0 {
		goto bO
	}
	if int32(uint32(bl)>>15)&127 <= y {
		goto b
	}
	dZ = P
bP:
	hm = *(*int32)(unsafe.Add(a, uint32(dZ+y<<2)))
	d0 = 0
	d1 = d0
	d2 = dY
	d3 = d0
	z = hm
	goto ad
bO:
	hk = *(*int32)(unsafe.Add(a, uint32(P)))
	if hk <= y {
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ac)))
	dZ = hl
	goto bP
af:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&8192 == 0 {
		goto bQ
	}
	d7 = base.B2i32(uint32(int32(uint32(aA)>>15)&127) <= uint32(A))
	if uint32(int32(uint32(aA)>>15)&127) <= uint32(A) {
		bz = A
		aC = J
		aD = ad
		aE = d7
		goto e
	}
	d8 = J
	d9 = d7
bR:
	hq = *(*int32)(unsafe.Add(a, uint32(d8+ad)))
	bm = A + 1
	bn = hq
	bo = ad + 4
	bp = d9
	goto ag
bQ:
	d6 = *(*int32)(unsafe.Add(a, uint32(J)))
	ho = base.B2i32(d6 <= A)
	if d6 <= A {
		bz = A
		aC = ho
		aD = ad
		aE = aA
		goto e
	}
	hp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d8 = hp
	d9 = aA
	goto bR
ah:
	m.StepsLeft = b - 1
	hs = Fn4108(m, z, bn)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		j = bm
		k = bn
		l = bo
		n = z
		o = c
		p = bp
		q = J
		r = e
		s = y
		t = K
		u = P
		v = ac
		w = 4
		goto a
	}
	bq = hs
	goto ai
aj:
	ea = base.B2i32(bq == 0)
	if bq == 0 {
		A = bm
		d4 = ea
		ad = bo
		d5 = bp
		goto ae
	}
	eb = ea
	goto ak
al:
	ec = 0
	ed = ec
	ee = ec
	goto am
ao:
	eh = *(*int32)(unsafe.Add(a, uint32(e)))
	cq = eh & 8192
	af = eh
	goto ap
aq:
	if cq == 0 {
		goto bS
	}
	ej = base.B2i32(uint32(B) < uint32(int32(uint32(af)>>15)&127))
	if uint32(B) < uint32(int32(uint32(af)>>15)&127) {
		bt = B
		bu = K
		aB = ej
		goto k
	}
	ek = K
	el = ej
bT:
	br = ek
	bs = el
	goto ar
bS:
	ei = *(*int32)(unsafe.Add(a, uint32(K)))
	hy = base.B2i32(ei <= B)
	if ei <= B {
		ek = hy
		el = af
		goto bT
	}
	hz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bt = B
	bu = hz
	aB = af
	goto k
as:
	m.StepsLeft = b - 1
	hB = Fn4046(m, e, z)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		j = B
		k = br
		l = ae
		n = z
		o = c
		p = bs
		q = J
		r = e
		s = y
		t = K
		u = P
		v = ac
		w = 5
		goto a
	}
	cr = hB
	goto at
au:
	hF = *(*int32)(unsafe.Add(a, uint32(bu+ae)))
	bv = bt + 1
	bw = hF
	bx = ae + 4
	goto av
aw:
	m.StepsLeft = b - 1
	hH = Fn4108(m, z, bw)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		j = bv
		k = bw
		l = bx
		n = z
		o = c
		p = aB
		q = J
		r = e
		s = y
		t = K
		u = P
		v = ac
		w = 6
		goto a
	}
	by = hH
	goto ax
ay:
	em = base.B2i32(by == 0)
	if by == 0 {
		B = bv
		ef = em
		ae = bx
		eg = aB
		goto an
	}
	en = em
	goto az
aA:
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	bl = hL
	dU = aC
	dV = aD
	dW = z
	dX = aE
	y = y + 1
	goto ab
aB:
	if aG != 0 {
		goto bU
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eo = hN
bV:
	bC = eo
	cv = 0
	cw = c + 12
	goto aC
bU:
	eo = int32(uint32(aF)>>15) & 127
	goto bV
aD:
	cx = 0
	hP = m.G1
	if hP == 2 {
		goto bW
	}
	cz = bC
	ep = cx
	cA = cx
bX:
	hX = m.G1
	if hX == 2 {
		goto bY
	}
	cB = cx
bZ:
	h4 = m.G1
	if h4 == 0 {
		goto b0
	}
	bD = ep
b1:
	h6 = m.G1
	eq = 0
	if base.B2i32(h6 == eq)|base.B2i32(cB == eq) != 0 {
		goto b2
	}
	aH = bD
b3:
	h9 = m.G1
	if h9 == 0 {
		goto b4
	}
	cC = cA
b5:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(cB == 1) != 0 {
		goto b6
	}
b7:
	ig = m.G1
	if ig == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iq = m.G1
	if iq == 1 {
		j = bC
		k = bA
		l = cv
		n = aF
		o = c
		p = aG
		q = cw
		r = e
		s = ag
		t = bB
		u = ah
		v = ai
		w = 7
		goto a
	}
	aj = ex
	goto aE
bW:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 12
	hT = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(cy)))
	hV = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	cz = hU
	ep = hW
	cA = hV
	goto bX
s:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ew
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cz
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = eu
	*(*int32)(unsafe.Add(a, uint32(cD)+8)) = ev
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 12
	ex = 0
	goto r
bY:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	cB = h3
	goto bZ
b0:
	h5 = *(*int32)(unsafe.Add(a, _consts[54]))
	bD = h5
	goto b1
b2:
	m.StepsLeft = b - 1
	h7 = Fn5675(m, bD, 24, 27874220)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		eu = bD
		ev = cA
		ew = 0
		goto s
	}
	aH = h7
	goto b3
b4:
	er = aH + 20
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(aH+16))))
	if ia&1 != 0 {
		goto b9
	}
	ib = *(*int32)(unsafe.Add(a, uint32(er)))
	es = ib
ca:
	cC = es
	goto b5
b9:
	es = er
	goto ca
b6:
	m.StepsLeft = b - 1
	id = Fn9503(m, cC, 27874292, cz)
	a = m.M
	b = m.StepsLeft
	et = 1
	ie = m.G1
	if ie == et {
		eu = aH
		ev = cC
		ew = et
		goto s
	}
	goto b7
b8:
	ex = aH
	goto r
aF:
	if aj == 0 {
		goto t
	}
	if aj&3 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
t:
	ey = 0
	ak = aj
	aI = c + 20
	goto aG
aI:
	eB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bF = eB & 8192
	bG = eB
	goto aJ
aK:
	if bF == 0 {
		goto cb
	}
	iw = base.B2i32(uint32(L) < uint32(int32(uint32(bG)>>15)&127))
	if uint32(L) < uint32(int32(uint32(bG)>>15)&127) {
		bR = L
		aT = bE
		aU = Q
		bS = aJ
		cS = iw
		bT = Q
		goto m
	}
	eD = Q
cc:
	eE = 0
	eF = eE
	eG = eE
	eH = eD
	al = x + 12
	aK = x + 20
	goto aL
cb:
	eC = *(*int32)(unsafe.Add(a, uint32(Q)))
	iu = base.B2i32(eC <= L)
	if eC <= L {
		eD = bF
		goto cc
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aI)))
	bR = L
	aT = bE
	aU = iv
	bS = aJ
	cS = iu
	bT = Q
	goto m
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if bH&8192 == 0 {
		goto cd
	}
	iA = base.B2i32(uint32(int32(uint32(bH)>>15)&127) <= uint32(N))
	if uint32(int32(uint32(bH)>>15)&127) <= uint32(N) {
		goto b
	}
	eK = iA
	eL = al
ce:
	iB = *(*int32)(unsafe.Add(a, uint32(am+eL)))
	cE = eK
	R = iB
	goto aO
cd:
	iy = *(*int32)(unsafe.Add(a, uint32(al)))
	if iy <= N {
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aK)))
	eK = bH
	eL = iz
	goto ce
aP:
	bI = 0
	iD = m.G1
	if iD == 2 {
		goto cf
	}
	i = ak
	cF = R
	eM = bI
	eN = bI
	aM = bI
cg:
	iN = m.G1
	if iN == 2 {
		goto ch
	}
	bJ = bI
ci:
	iU = m.G1
	if iU == 0 {
		goto cj
	}
	an = cF
	bK = eM
	aN = eN
ck:
	iV = m.G1
	if iV == 0 {
		goto cl
	}
	cH = an
	aO = aN
	aP = aM
cm:
	iX = m.G1
	if iX == 0 {
		goto cn
	}
	cJ = cH
co:
	iY = m.G1
	eR = 0
	if base.B2i32(iY == eR)|base.B2i32(bJ == eR) != 0 {
		goto cp
	}
cq:
	i0 = m.G1
	if i0 == 0 {
		goto cr
	}
	eS = cJ
cs:
	i1 = m.G1
	if i1 == 0 {
		goto ct
	}
	bM = i
	bN = eS
cu:
	i3 = m.G1
	if base.B2i32(i3 == 0)|base.B2i32(bJ == 1) != 0 {
		goto cv
	}
	cK = bM
cw:
	i6 = m.G1
	if i6 == 0 {
		goto cx
	}
	aQ = cK
	bO = bN
	bP = aO
	bQ = aP
h:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bJ == 2) != 0 {
		goto cy
	}
cz:
	i9 = m.G1
	if i9 == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jj = m.G1
	if jj == 1 {
		j = N
		k = ak
		l = am
		n = cE
		o = R
		p = al
		q = aK
		r = e
		s = ag
		t = aI
		u = ah
		v = ai
		w = 8
		goto a
	}
	cQ = eW
	goto aQ
cf:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 20
	iH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(aL)))
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	iM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	i = iI
	cF = iM
	eM = iJ
	eN = iK
	aM = iL
	goto cg
i:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = cP
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = cL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cM
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = cN
	*(*int32)(unsafe.Add(a, uint32(aR)+16)) = cO
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 20
	eW = 0
	goto u
ch:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 4
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	bJ = iT
	goto ci
cj:
	eO = m.G0
	cG = eO - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = cF
	an = base.B2i32(i == 0)
	bK = cG
	aN = eO
	goto ck
cl:
	if an != 0 {
		aQ = i
		bO = an
		bP = aN
		bQ = aM
		goto h
	}
	if i&3 != 0 {
		aQ = i
		bO = an
		bP = aN
		bQ = aM
		goto h
	}
	iW = *(*int32)(unsafe.Add(a, uint32(i)))
	if iW&31 != 12 {
		aQ = i
		bO = an
		bP = aN
		bQ = aM
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, uint32(i+16)))
	eQ = eP & -2
	cH = eQ
	aO = eQ
	aP = eP
	goto cm
cn:
	bL = cH
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL == 27874220 {
		eS = bL
		goto cs
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bL+52)))
	if cI != 0 {
		bL = cI
		goto cB
	}
	cJ = cI
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5139(m, aO, 27874220)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		cL = i
		cM = cJ
		cN = aO
		cO = aP
		cP = 0
		goto i
	}
	goto cq
cr:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	eT = i + 20
	if aP&1 != 0 {
		goto cC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = i2
cD:
	bM = eU
	bN = bK + 12
	goto cu
cC:
	eU = eT
	goto cD
cv:
	m.StepsLeft = b - 1
	i4 = Fn9516(m, bM, bN)
	a = m.M
	b = m.StepsLeft
	eV = 1
	i5 = m.G1
	if i5 == eV {
		cL = bM
		cM = bN
		cN = aO
		cO = aP
		cP = eV
		goto i
	}
	cK = i4
	goto cw
cx:
	m.G0 = bK + 16
	eW = base.B2i32(cK != 0)
	goto u
cy:
	m.StepsLeft = b - 1
	Fn5140(m, aQ, 25185429)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cL = aQ
		cM = bO
		cN = bP
		cO = bQ
		cP = 2
		goto i
	}
	goto cz
cA:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	aS = cQ
	goto aS
aT:
	eX = jk
	goto aU
aV:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(h == 9) != 0 {
		goto cE
	}
	eY = R
cF:
	cR = eY
	goto aW
cE:
	m.StepsLeft = b - 1
	jn = Fn4046(m, e, R)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		j = N
		k = ak
		l = am
		n = aS
		o = R
		p = al
		q = aK
		r = e
		s = ag
		t = aI
		u = ah
		v = ai
		w = 9
		goto a
	}
	eY = jn
	goto cF
aX:
	N = N + 1
	am = am + 4
	eI = aS
	eJ = cR
	goto aM
aY:
	jr = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	bU = jr
	goto aZ
a0:
	bV = 0
	jt = m.G1
	if jt == 2 {
		goto cG
	}
	C = ak
	ao = bU
	aW = bV
	eZ = bV
	aX = bV
cH:
	jD = m.G1
	if jD == 2 {
		goto cI
	}
	aY = bV
cJ:
	jK = m.G1
	if jK != 0 {
		goto cK
	}
	ap = base.B2i32(C == 0)
cL:
	jL = m.G1
	if jL == 0 {
		goto cM
	}
	cT = aW
	aq = ap
	ar = aX
cN:
	jN = m.G1
	if jN == 0 {
		goto cO
	}
	cV = cT
cP:
	jO = m.G1
	e2 = 0
	if base.B2i32(jO == e2)|base.B2i32(aY == e2) != 0 {
		goto cQ
	}
cR:
	jQ = m.G1
	if jQ == 0 {
		goto cS
	}
	e3 = cV
cT:
	jR = m.G1
	if jR == 0 {
		goto cU
	}
	bX = e3
cV:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(aY == 1) != 0 {
		goto cW
	}
	aZ = bX
cX:
	jW = m.G1
	if jW == 0 {
		goto cY
	}
cZ:
	jX = m.G1
	if base.B2i32(jX == 0)|base.B2i32(aY == 2) != 0 {
		goto c0
	}
c:
	jZ = m.G1
	if jZ == 0 {
		goto c1
	}
	bY = aZ
	bZ = aq
	b0 = ar
j:
	j0 = m.G1
	if base.B2i32(j0 == 0)|base.B2i32(aY == 3) != 0 {
		goto c2
	}
c3:
	j2 = m.G1
	if j2 == 0 {
		goto c4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	kc = m.G1
	if kc == 1 {
		j = bR
		k = ak
		l = aT
		n = aU
		o = bS
		p = bU
		q = bT
		r = e
		s = ag
		t = aI
		u = ah
		v = ai
		w = 10
		goto a
	}
	e8 = e7
	goto a1
cG:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 20
	jx = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(aV)))
	jz = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	jB = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	jC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	C = jy
	ao = jC
	aW = jz
	eZ = jA
	aX = jB
	goto cH
d:
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = b4
	j5 = m.G2
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j7 + 4
	j8 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = C
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = b2
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = b3
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 20
	e7 = 0
	goto v
cI:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	aY = jJ
	goto cJ
cK:
	ap = eZ
	goto cL
cM:
	if ap != 0 {
		bY = aW
		bZ = ap
		b0 = aX
		goto j
	}
	if C&3 != 0 {
		bY = aW
		bZ = ap
		b0 = aX
		goto j
	}
	jM = *(*int32)(unsafe.Add(a, uint32(C)))
	if jM&31 != 12 {
		bY = aW
		bZ = ap
		b0 = aX
		goto j
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	e1 = e0 & -2
	cT = e1
	aq = e1
	ar = e0
	goto cN
cO:
	bW = cT
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bW == 27874220 {
		e3 = bW
		goto cT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bW+52)))
	if cU != 0 {
		bW = cU
		goto c5
	}
	cV = cU
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5139(m, aq, 27874220)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		b1 = cV
		b2 = aq
		b3 = ar
		b4 = 0
		goto d
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	e4 = C + 20
	if ar&1 != 0 {
		goto c6
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = jS
c7:
	bX = e5
	goto cV
c6:
	e5 = e4
	goto c7
cW:
	m.StepsLeft = b - 1
	jU = Fn9513(m, bX, ao)
	a = m.M
	b = m.StepsLeft
	e6 = 1
	jV = m.G1
	if jV == e6 {
		b1 = bX
		b2 = aq
		b3 = ar
		b4 = e6
		goto d
	}
	aZ = jU
	goto cX
cY:
	if aZ != 0 {
		goto c
	}
	if ao == 0 {
		goto c
	}
	if ao&3 != 0 {
		goto c
	}
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn5669(m, C, ao)
	a = m.M
	b = m.StepsLeft
	jY = m.G1
	if jY == 1 {
		b1 = aZ
		b2 = aq
		b3 = ar
		b4 = 2
		goto d
	}
	goto c
c1:
	e7 = base.B2i32(aZ == 0)
	goto v
c2:
	m.StepsLeft = b - 1
	Fn5140(m, C, 25185429)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		b1 = bY
		b2 = bZ
		b3 = b0
		b4 = 3
		goto d
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	L = bR + 1
	bE = aT + 4
	ez = aU
	aJ = bS
	eA = e8
	Q = bT
	goto aH
a3:
	m.G0 = a2 + 16
	m.StepsLeft = b
	return e
}
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, c7, c8, c9, da, db, v, dc, dd, de, df, dg, dh, di, dj, dk int32
	var c, f, bW, ab, R, ac, ad, bX, ae, dl, dm, dn, do, dp, dq, dr int32
	var h, ds, dt, bY, S, w, du, bZ, dv, b0, dw, dx, aG, dy, b1, dz int32
	var aH, b2, dA, dB, b3, aI, af, ag, T, H, e, dC, aJ, A, b4, dD int32
	var aK, dE, U, b5, aL, aM, ah, aN, dF, b6, dG, dH, dI, b7, aO, aP int32
	var B, aQ, g, dJ, dK, dL, b8, aR, aS, aT, ai, dM, aj, aU, aV, b9 int32
	var aW, ak, al, aX, dN, ca, dO, dP, dQ, dR, dS, aY, dT, dU, dV, am int32
	var aZ, cb, dW, dX, dY, dZ, d0, d1, d2, cc, d3, d4, a0, d5, cd, d6 int32
	var d7, ce, d8, d9, ea, eb, ec, ed, ee, a1, ef, eg, eh, cf, ei, a2 int32
	var ej, an, s, t, ek, V, el, u, em, en, eo, d, ep, eq, W, er int32
	var ao, es, ap, et, eu, ev, ew, ex, aq, ey, ez, eA, eB, ar, a3, cg int32
	var ch, eC, eD, eE, eF, eG, eH, eI, ci, eJ, eK, eL, a4, a5, eM, cj int32
	var eN, eO, ck, eP, eQ, eR, eS, eT, eU, eV, as, eW, eX, eY, cl, eZ int32
	var X, e0, cm, e1, e2, a6, e3, a7, cn, at, e4, co, a8, e5, au, e6 int32
	var e7, e8, e9, fa, av, fb, fc, fd, fe, aw, a9, cp, cq, ff, fg, fh int32
	var fi, fj, fk, fl, cr, fm, fn, fo, ba, bb, fp, cs, fq, fr, ct, fs int32
	var ft, fu, fv, fw, fx, fy, ax, fz, fA, fB, cu, fC, Y, fD, cv, cw int32
	var cx, fE, cy, cz, ay, C, x, fF, fG, fH, fI, bc, fJ, cA, cB, D int32
	var cC, cD, bd, be, bf, fK, fL, bg, bh, bi, bj, az, Z, aa, E, I int32
	var fM, cE, fN, fO, cF, fP, fQ, bk, aA, cG, fR, fS, cH, cI, bl, bm int32
	var bn, cJ, fT, cK, F, fU, fV, cL, fW, fX, cM, fY, fZ, bo, f0, cN int32
	var cO, cP, bp, aB, aC, bq, br, bs, bt, bu, bv, f1, f2, f3, cQ, J int32
	var K, L, N, O, G, P, Q, f4, bw, aD, bx, by, bz, bA, bB, bC int32
	var f5, cR, f6, f7, f8, f9, ga, cS, gb, gc, bD, cT, gd, ge, gf, gg int32
	var gh, gi, gj, cU, gk, gl, bE, gm, bF, bG, gn, cV, gp, gq, gr, gs int32
	var gt, gu, gv, gw, cW, gx, gy, gz, gA, gB, cX, bH, bI, bJ, bK, bL int32
	var bM, bN, gC, gD, aE, gE, gF, gG, cY, bO, bP, bQ, bR, bS, bT, bU int32
	var gH, gI, aF, gJ, gK, gL, cZ, c0, c1, c2, c3, c4, c5, c6, gM, gN int32
	var bV, gO, gP, gQ, i, j, k, l, n, o, p, q, r, gR, gS, gT int32
	var gU, gV, gW, y, gX, gY, gZ int32
	z = 0
	c7 = m.G1
	if c7 == 2 {
		goto i
	}
	c = l0
	f = l1
	bW = z
	ab = z
	R = z
	ac = z
	ad = z
	bX = z
	ae = z
j:
	dl = m.G1
	if dl == 2 {
		goto k
	}
	h = z
l:
	ds = m.G1
	if ds == 0 {
		goto m
	}
	S = bW
	w = bX
n:
	du = m.G1
	if S != 0 {
		goto o
	}
	bZ = 1
p:
	if bZ != 0 {
		goto q
	}
	b1 = ac
r:
	dz = m.G1
	if dz == 0 {
		goto s
	}
	af = S
	ag = ab
	T = b1
	H = ad
	e = ae
t:
	dC = m.G1
	if dC == 0 {
		goto u
	}
	aL = af
	aM = ag
	ah = R
	aN = T
v:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	b7 = H
z:
	aO = aL
	aP = aM
	B = ah
	aQ = aN
	g = b7
c:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	aS = aO
	aT = aP
	ai = aQ
B:
	dM = m.G1
	if dM|aS == 0 {
		goto C
	}
	ak = aS
	al = aT
	aX = ai
D:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 2) != 0 {
		goto E
	}
	a2 = aX
F:
	ej = m.G1
	if ej == 0 {
		J = c
		K = f
		L = ak
		N = al
		O = B
		G = a2
		P = g
		Q = e
		goto b
	}
	an = ak
	s = al
	t = a2
G:
	ek = m.G1
	if ek == 0 {
		goto H
	}
	V = an
I:
	el = m.G1
	if el == 0 {
		goto J
	}
	u = B
K:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	d = f
M:
	ep = m.G1
	if ep == 0 {
		goto N
	}
	W = V
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	ao = W
Q:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	X = t
S:
	e0 = m.G1
	if e0 == 0 {
		goto T
	}
	cn = ao
	at = X
U:
	e4 = m.G1
	if e4 == 0 {
		goto V
	}
	a8 = cn
W:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
	Y = at
Y:
	fD = m.G1
	if fD != 0 {
		goto Z
	}
	cv = Y + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	cx = base.B2i32(cw&32 == 0)
	if cw&32 == 0 {
		ay = cx
		C = Y
		x = cv
		goto d
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cv)))
	cy = cx
	cz = fE
aa:
	ay = cy
	C = Y
	x = cz
d:
	fF = m.G1
	if fF == 0 {
		goto ab
	}
ac:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 6) != 0 {
		goto ad
	}
	bc = ay
ae:
	fJ = m.G1
	if fJ == 0 {
		goto af
	}
	az = c
	Z = bc
	aa = u
	E = g
	I = e
ag:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 7) != 0 {
		goto ah
	}
	cF = az
ai:
	fP = m.G1
	if fP == 0 {
		goto aj
	}
	aB = cF
	aC = d
	bq = Z
	br = x
	bs = aa
	bt = C
	bu = E
	bv = I
ak:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(h == 8) != 0 {
		goto al
	}
	cQ = bt
am:
	J = aB
	K = aC
	L = bq
	N = br
	O = bs
	G = cQ
	P = bu
	Q = bv
b:
	f4 = m.G1
	if f4 == 0 {
		goto an
	}
	bw = J
	aD = K
	bx = L
	by = N
	bz = O
	bA = G
	bB = P
	bC = Q
ao:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 9) != 0 {
		goto ap
	}
aq:
	gB = m.G1
	if gB == 0 {
		goto ar
	}
	cX = bw
	bH = aD
	bI = bx
	bJ = by
	bK = bz
	bL = bA
	bM = bB
	bN = bC
as:
	gC = m.G1
	if gC == 0 {
		goto at
	}
	aE = cX
au:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(h == 10) != 0 {
		goto av
	}
aw:
	gG = m.G1
	if gG == 0 {
		goto ax
	}
	cY = aE
	bO = bH
	bP = bI
	bQ = bJ
	bR = bK
	bS = bL
	bT = bM
	bU = bN
ay:
	gH = m.G1
	if gH == 0 {
		goto az
	}
	aF = cY
aA:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 11) != 0 {
		goto aB
	}
aC:
	gL = m.G1
	if gL == 0 {
		goto aD
	}
	cZ = aF
	c0 = bO
	c1 = bP
	c2 = bQ
	c3 = bR
	c4 = bS
	c5 = bT
	c6 = bU
aE:
	gM = m.G1
	if gM == 0 {
		goto aF
	}
	bV = cZ
aG:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(h == 12) != 0 {
		goto aH
	}
aI:
	gQ = m.G1
	if gQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 36
	db = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(v)))
	dd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	de = *(*int32)(unsafe.Add(a, uint32(v)+12))
	df = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+24))
	di = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = dc
	f = dk
	bW = dd
	ab = de
	R = df
	ac = dg
	ad = dh
	bX = di
	ae = dj
	goto j
a:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = r
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = q
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 36
	m.StepsLeft = b
	return 0
k:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	h = dr
	goto l
m:
	dt = m.G0
	bY = dt - 16
	m.G0 = bY
	S = base.B2i32(c&1 == 0)
	w = bY
	goto n
o:
	bZ = du
	goto p
q:
	dv = m.G1
	b0 = 0
	if base.B2i32(dv == b0)|base.B2i32(h == b0) != 0 {
		goto aK
	}
	aG = ac
aL:
	dy = m.G1
	if dy == 0 {
		J = c
		K = f
		L = S
		N = ab
		O = R
		G = aG
		P = ad
		Q = ae
		goto b
	}
	b1 = aG
	goto r
aK:
	m.StepsLeft = b - 1
	dw = Fn7522(m, c, f)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		i = c
		j = f
		k = S
		l = ab
		n = R
		o = ac
		p = ad
		q = ae
		r = 0
		goto a
	}
	aG = dw
	goto aL
s:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	b2 = aH & 16384
	if b2 != 0 {
		goto aM
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b3 = dA
	aI = dB
aN:
	af = base.B2i32(aI == 0)
	ag = b3
	T = aI
	H = aH
	e = b2
	goto t
aM:
	b3 = c + 12
	aI = int32(uint32(aH)>>15) & 511
	goto aN
u:
	if af != 0 {
		aO = af
		aP = ag
		B = R
		aQ = T
		g = H
		goto c
	}
	aJ = ag + T<<2 - 4
	A = T
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != 1 {
		goto aP
	}
	aK = A
aQ:
	if e == 0 {
		goto aR
	}
	U = int32(uint32(H)>>15) & 511
aS:
	b5 = base.B2i32(uint32(U) <= uint32(A))
	if uint32(U) <= uint32(A) {
		aO = b5
		aP = U
		B = A
		aQ = aK
		g = H
		goto c
	}
	aL = b5
	aM = U
	ah = A
	aN = aK
	goto v
aP:
	b4 = A - 1
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dD == 0 {
		aJ = aJ - 4
		A = b4
		goto aO
	}
	aK = b4
	goto aQ
aR:
	dE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = dE
	goto aS
w:
	m.StepsLeft = b - 1
	Fn4247(m, c, ah)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dG = m.G1
	if dG == b6 {
		i = c
		j = f
		k = aL
		l = aM
		n = ah
		o = aN
		p = H
		q = e
		r = b6
		goto a
	}
	goto x
y:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = dI
	goto z
A:
	if g&16384 == 0 {
		goto aT
	}
	b8 = c + 12
	aR = int32(uint32(g)>>15) & 511
aU:
	aS = base.B2i32(aR == 0)
	aT = b8
	ai = aR
	goto B
aT:
	dK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b8 = dK
	aR = dL
	goto aU
C:
	aj = aT + ai<<2 - 4
	aU = ai
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aV != 0 {
		an = aV
		s = aj
		t = aU
		goto G
	}
	b9 = aj - 4
	aW = aU - 1
	if aW != 0 {
		aj = b9
		aU = aW
		goto aV
	}
	ak = aV
	al = b9
	aX = aW
	goto D
E:
	ca = 0
	dO = m.G1
	if dO == 2 {
		goto aW
	}
	am = 25343632
	aZ = 1
	cb = ca
aX:
	dW = m.G1
	if dW == 2 {
		goto aY
	}
	cc = ca
aZ:
	d3 = m.G1
	if d3 == 0 {
		goto a0
	}
	a0 = cb
a1:
	d5 = m.G1
	cd = 0
	if base.B2i32(d5 == cd)|base.B2i32(cc == cd) != 0 {
		goto a2
	}
	ce = am
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ei = m.G1
	if ei == 1 {
		i = c
		j = f
		k = ak
		l = al
		n = B
		o = aX
		p = g
		q = e
		r = 2
		goto a
	}
	a2 = cf
	goto F
aW:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aY)))
	dU = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	am = dT
	aZ = dU
	cb = dV
	goto aX
a5:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = am
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	cf = 0
	goto e
aY:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	cc = d2
	goto aZ
a0:
	d4 = *(*int32)(unsafe.Add(a, _consts[55]))
	a0 = d4
	goto a1
a2:
	m.StepsLeft = b - 1
	d6 = Fn9585(m, a0, am, aZ, 2)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto a5
	}
	ce = d6
	goto a3
a4:
	cf = ce
	goto e
H:
	if uint32(f-37) <= 4294967260 {
		bw = c
		aD = f
		bx = an
		by = s
		bz = B
		bA = t
		bB = g
		bC = e
		goto ao
	}
	if 67108863 <= uint32(t) {
		cX = c
		bH = f
		bI = an
		bJ = s
		bK = B
		bL = t
		bM = g
		bN = e
		goto as
	}
	V = (f - 1) & f
	goto I
J:
	if V != 0 {
		aB = c
		aC = f
		bq = V
		br = s
		bs = B
		bt = t
		bu = g
		bv = e
		goto ak
	}
	u = base.I32_ctz(f)
	goto K
L:
	m.StepsLeft = b - 1
	en = Fn4266(m, c, u, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = c
		j = f
		k = V
		l = s
		n = u
		o = t
		p = g
		q = e
		r = 3
		goto a
	}
	d = en
	goto M
N:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	W = eq & 32
	goto O
P:
	if W != 0 {
		cn = W
		at = t
		goto U
	}
	if 2147483647 <= uint32(d) {
		cY = c
		bO = d
		bP = W
		bQ = s
		bR = u
		bS = t
		bT = g
		bU = e
		goto ay
	}
	ao = d + 1
	goto Q
R:
	ap = 0
	et = m.G1
	if et == 2 {
		goto a6
	}
	ar = ap
	a3 = ao
	cg = ap
	ch = ap
a7:
	eC = m.G1
	if eC == 2 {
		goto a8
	}
	ci = ap
a9:
	eJ = m.G1
	if eJ == 0 {
		goto ba
	}
	a4 = cg
	a5 = ch
bb:
	eM = m.G1
	cj = 0
	if base.B2i32(eM == cj)|base.B2i32(ci == cj) != 0 {
		goto bc
	}
	ck = ar
bd:
	eP = m.G1
	if eP == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eZ = m.G1
	if eZ == 1 {
		i = c
		j = d
		k = ao
		l = s
		n = u
		o = t
		p = g
		q = e
		r = 4
		goto a
	}
	X = cl
	goto S
a6:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aq)))
	ez = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ey
	a3 = ez
	cg = eB
	ch = eA
	goto a7
bf:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = a4
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	cl = 0
	goto f
a8:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	ci = eI
	goto a9
ba:
	eK = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	eL = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	a4 = eK
	a5 = eL
	goto bb
bc:
	m.StepsLeft = b - 1
	eN = Fn9554(m, a4, ar, a3, a5)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bf
	}
	ck = eN
	goto bd
be:
	cl = ck
	goto f
T:
	cm = X + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if e1&32 != 0 {
		goto bg
	}
	a6 = cm
bh:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e3&8192 != 0 {
		goto bi
	}
	a7 = 45
bj:
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	ay = a7
	C = X
	x = a6 + 1
	goto d
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	a6 = e2
	goto bh
bi:
	a7 = 43
	goto bj
V:
	co = base.B2i32(d < 0)
	if d < 0 {
		cZ = c
		c0 = d
		c1 = co
		c2 = s
		c3 = u
		c4 = at
		c5 = g
		c6 = e
		goto aE
	}
	a8 = co
	goto W
X:
	au = 0
	e6 = m.G1
	if e6 == 2 {
		goto bk
	}
	aw = au
	a9 = d
	cp = au
	cq = au
bl:
	ff = m.G1
	if ff == 2 {
		goto bm
	}
	cr = au
bn:
	fm = m.G1
	if fm == 0 {
		goto bo
	}
	ba = cp
	bb = cq
bp:
	fp = m.G1
	cs = 0
	if base.B2i32(fp == cs)|base.B2i32(cr == cs) != 0 {
		goto bq
	}
	ct = aw
br:
	fs = m.G1
	if fs == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fC = m.G1
	if fC == 1 {
		i = c
		j = d
		k = a8
		l = s
		n = u
		o = at
		p = g
		q = e
		r = 5
		goto a
	}
	Y = cu
	goto Y
bk:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 16
	fa = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(av)))
	fc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = fb
	a9 = fc
	cp = fe
	cq = fd
	goto bl
bt:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ba
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	cu = 0
	goto g
bm:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cr = fl
	goto bn
bo:
	fn = *(*int32)(unsafe.Add(a, _consts[55]))
	m.StepsLeft = b - 1
	fo = Fn4676(m)
	a = m.M
	b = m.StepsLeft
	ba = fn
	bb = fo
	goto bp
bq:
	m.StepsLeft = b - 1
	fq = Fn9554(m, ba, aw, a9, bb)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bt
	}
	ct = fq
	goto br
bs:
	cu = ct
	goto g
Z:
	cy = a8
	cz = s
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	goto ac
ad:
	m.StepsLeft = b - 1
	fH = Fn7704(m, c)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		i = c
		j = d
		k = ay
		l = x
		n = u
		o = C
		p = g
		q = e
		r = 6
		goto a
	}
	bc = fH
	goto ae
af:
	cA = w + 12
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(cA))) = bc
	cB = 1
	D = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if D&cB != 0 {
		goto bu
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if be&8192 != 0 {
		goto bv
	}
	bf = -1
bw:
	if be&16384 == 0 {
		goto bx
	}
	bg = int32(uint32(be)>>15) & 511
	bh = bf
	bi = e
	bj = D + 12
h:
	az = 8 - u
	Z = bg
	aa = bj
	E = bh
	I = bi
	goto ag
bu:
	cC = 1
	cD = D >> (uint(cC) % 32)
	bd = D >> 31
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cD ^ bd - bd
	bg = cB
	bh = bd | cC
	bi = cD
	bj = w + 8
	goto h
bv:
	bf = 1
	goto bw
bx:
	fK = *(*int32)(unsafe.Add(a, uint32(D+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(D+16)))
	bg = fK
	bh = bf
	bi = e
	bj = fL
	goto h
ah:
	cE = 1
	m.StepsLeft = b - 1
	fN = Fn4260(m, E, aa, Z, x, d, cE, az, 17)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == cE {
		i = az
		j = d
		k = Z
		l = x
		n = aa
		o = C
		p = E
		q = I
		r = 7
		goto a
	}
	cF = fN
	goto ai
aj:
	fQ = base.B2i32(d == 0)
	if d == 0 {
		J = fQ
		K = d
		L = Z
		N = x
		O = aa
		G = C
		P = E
		Q = I
		goto b
	}
	bk = d & 3
	if bk == 0 {
		goto by
	}
	aA = x
	cG = bk
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(fS)
	cH = 1
	cI = aA + cH
	bl = cG - cH
	if bl != 0 {
		aA = cI
		cG = bl
		goto bz
	}
	bm = d & -4
	bn = cI
	cJ = bl
bA:
	fT = base.B2i32(uint32(d) < 4)
	if uint32(d) < 4 {
		J = fT
		K = d
		L = bm
		N = bn
		O = cJ
		G = C
		P = E
		Q = I
		goto b
	}
	cK = bm
	F = bn
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(fV)
	cL = F + 1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(fW)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(cL))) = uint8(fX)
	cM = F + 2
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(fZ)
	bo = F + 3
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f0)+uint32(_consts[56]))))
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(cN)
	cO = 4
	cP = F + cO
	bp = cK - cO
	if bp != 0 {
		cK = bp
		F = cP
		goto bB
	}
	J = cN
	K = d
	L = bp
	N = cP
	O = bo
	G = C
	P = E
	Q = I
	goto b
by:
	bm = d
	bn = x
	cJ = bk
	goto bA
al:
	m.StepsLeft = b - 1
	f2 = Fn4284(m, aB, aC)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		i = aB
		j = aC
		k = bq
		l = br
		n = bs
		o = bt
		p = bu
		q = bv
		r = 8
		goto a
	}
	cQ = f2
	goto am
an:
	m.G0 = w + 16
	m.StepsLeft = b
	return G
ap:
	cR = 0
	f6 = m.G1
	if f6 == 2 {
		goto bC
	}
	bD = aD
	cT = cR
bD:
	gd = m.G1
	if gd == 2 {
		goto bE
	}
	cU = cR
bF:
	gk = m.G1
	if gk == 0 {
		goto bG
	}
	bF = bD
	bG = cT
bH:
	gn = m.G1
	cV = 0
	if base.B2i32(gn == cV)|base.B2i32(cU == cV) != 0 {
		goto bI
	}
bJ:
	gq = m.G1
	if gq == 0 {
		goto bK
	}
bL:
	gA = m.G1
	if gA == 1 {
		i = bw
		j = aD
		k = bx
		l = by
		n = bz
		o = bA
		p = bB
		q = bC
		r = 9
		goto a
	}
	goto aq
bC:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 8
	ga = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(cS)))
	gc = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	bD = gb
	cT = gc
	goto bD
bM:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = 0
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bF
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = bG
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 8
	goto bL
bE:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cU = gj
	goto bF
bG:
	gl = m.G0
	bE = gl - 16
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD
	gm = *(*int32)(unsafe.Add(a, _consts[50]))
	bF = gm
	bG = bE
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5099(m, bF, 25295794, bG)
	a = m.M
	b = m.StepsLeft
	gp = m.G1
	if gp == 1 {
		goto bM
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	gD = *(*int32)(unsafe.Add(a, _consts[12]))
	aE = gD
	goto au
av:
	m.StepsLeft = b - 1
	Fn5099(m, aE, 25369629, 0)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		i = aE
		j = bH
		k = bI
		l = bJ
		n = bK
		o = bL
		p = bM
		q = bN
		r = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	gI = *(*int32)(unsafe.Add(a, _consts[50]))
	aF = gI
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5099(m, aF, 25220052, 0)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		i = aF
		j = bO
		k = bP
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	gN = *(*int32)(unsafe.Add(a, _consts[50]))
	bV = gN
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5099(m, bV, 25220052, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		i = bV
		j = c0
		k = c1
		l = c2
		n = c3
		o = c4
		p = c5
		q = c6
		r = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4448(m *base.Module, l0 int32) int32 {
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
	dm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	do = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(x)+4))
	d = dl
	bE = dr
	ak = dq
	bF = dm
	O = dn
	P = do
	bG = dp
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
	dC = *(*int32)(unsafe.Add(a, _consts[57]))
	Q = dC
	al = int32(uint32(dB&65536) >> (uint(bH) % 32))
	y = bI
	goto A
B:
	bK = 0
	m.StepsLeft = b - 1
	dE = Fn4430(m, 2, Q, al, bK)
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
	dN = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	z = dM
	a6 = dO
	a7 = dN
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
	dX = Fn5838(m, 16)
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
	d2 = Fn5677(m, bb, an)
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
	Fn4429(m, c)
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
	Fn5669(m, c, d)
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
	Fn5669(m, d, c)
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
	Fn5669(m, c, c)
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
	Fn5669(m, d, c)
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
	eD = Fn4448(m, o)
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
	Fn5669(m, c, q)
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
	e3 = *(*int32)(unsafe.Add(a, _consts[58]))
	ay = e3
	az = cr
	goto bL
bM:
	if ay == 0 {
		goto bS
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[59]))
	if e5 == 0 {
		bq = ay
		goto p
	}
	m.StepsLeft = b - 1
	cs = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cs
	aA = cs
	goto bN
bS:
	bq = 28502544
	goto p
bO:
	m.StepsLeft = b - 1
	e7 = Fn11228(m, aA)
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
	fr = Fn9464(m, T, aD, U)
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
	fR = *(*int32)(unsafe.Add(a, _consts[58]))
	aP = fR
	aQ = cQ
	goto b1
b2:
	if aP == 0 {
		goto b8
	}
	fT = *(*int32)(unsafe.Add(a, _consts[59]))
	if fT == 0 {
		by = aP
		goto s
	}
	m.StepsLeft = b - 1
	cR = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cR
	aR = cR
	goto b3
b8:
	by = 28502544
	goto s
b4:
	m.StepsLeft = b - 1
	fV = Fn11228(m, aR)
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
	gf = Fn9464(m, Y, aU, Z)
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
	gr = Fn4448(m, v)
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
	gv = *(*int32)(unsafe.Add(a, _consts[57]))
	dc = gv
	goto bf
bg:
	dd = 1
	m.StepsLeft = b - 1
	gx = Fn4428(m, c, aj, dd)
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
	Fn4429(m, bD)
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
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, fW, fX, fY, fZ, f0, D, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var t, u, W, dt, aj, du, P, z, v, ga, gb, gc, gd, ge, gf, gg int32
	var d, gh, dv, dw, bM, c, gi, dx, aL, gj, gk, gl, gm, gn, ak, gp int32
	var gq, gr, gs, gt, Q, al, dy, dz, dA, gu, gv, gw, gx, gy, gz, gA int32
	var aM, gB, gC, dB, dC, am, aN, an, gD, dD, gE, dE, gF, gG, aO, gH int32
	var gI, gJ, aP, bN, gK, X, gL, gM, dF, gN, bO, gO, dG, gP, gQ, gR int32
	var dH, gS, bP, gT, dI, aQ, gU, bQ, bR, bS, gV, gW, gX, gY, gZ, g0 int32
	var ao, g1, g2, g3, dJ, g4, bT, g5, g6, ap, dK, g7, g8, g9, ha, hb int32
	var hc, dL, hd, he, aR, bU, hf, hg, hh, hi, hj, hk, hl, hm, dM, dN int32
	var bV, hn, ho, dO, hp, hq, hr, hs, ht, hu, hv, dP, hw, hx, hy, dQ int32
	var dR, hz, w, hA, bW, hB, bX, dS, aS, dT, dU, dV, aT, hC, bY, aq int32
	var hD, bZ, dW, hE, hF, b0, dX, hG, hH, b1, dY, hI, hJ, dZ, aU, hK int32
	var b2, b3, d0, ar, aV, hL, d1, b4, hM, d2, b5, aW, b6, aX, b7, b8 int32
	var b9, hN, hO, hP, A, E, y, p, ca, aY, hQ, cb, hR, d3, cc, hS int32
	var cd, hT, hU, hV, hW, hX, d4, hY, hZ, d5, d6, h0, h1, h2, h3, h4 int32
	var h5, h6, d7, h7, h8, d8, h9, aZ, a0, ia, ib, d9, a1, ic, ea, id int32
	var ie, eb, ce, ig, ih, ii, ij, ik, il, im, ec, in, io, ip, ed, iq int32
	var F, ir, is, it, iu, ee, Y, a2, iv, cf, iw, a3, as, at, ix, iy int32
	var iz, a4, iA, ef, iB, eg, eh, Z, a5, a6, a7, iC, ei, ej, ek, el int32
	var a8, R, S, a9, iD, ba, iE, em, cg, iF, en, ch, iG, eo, ep, eq int32
	var bb, iH, ci, au, iI, cj, er, iJ, iK, ck, es, iL, iM, cl, et, iN int32
	var iO, eu, bc, iP, cm, ev, av, aw, bd, iQ, aa, iR, iS, iT, iU, iV int32
	var ab, iW, iX, iY, iZ, i0, i1, B, ew, cn, ex, co, cp, i2, i3, i4 int32
	var i5, i6, i7, i8, cq, i9, ja, ey, jb, cr, ax, jc, ez, cs, jd, eA int32
	var je, jf, ac, jg, jh, ji, jj, eB, ad, ct, jk, eC, jl, be, cu, cv int32
	var jm, jn, eD, jo, eE, jp, jq, eF, ay, eG, jr, eH, cw, js, eI, eJ int32
	var eK, eL, eM, jt, ju, jv, jw, jx, jy, ae, jz, jA, jB, eN, jC, cx int32
	var jD, eO, bf, cy, jE, jF, jG, I, J, bg, cz, af, K, q, r, jH int32
	var eP, eQ, eR, bh, az, jI, bi, jJ, jK, jL, jM, jN, bj, jO, jP, jQ int32
	var jR, bk, eS, eT, eU, jS, jT, jU, jV, jW, jX, jY, cA, jZ, j0, cB int32
	var bl, bm, cC, j1, eV, j2, j3, bn, j4, j5, eW, eX, j6, j7, eY, j8 int32
	var eZ, e0, j9, e1, e2, ka, kb, kc, kd, ke, kf, bo, kg, kh, ki, e3 int32
	var kj, cD, kk, bp, kl, cE, aA, km, cF, e4, kn, ko, cG, e5, kp, kq int32
	var cH, e6, kr, ks, e7, bq, kt, cI, cJ, br, cK, ku, kv, kw, C, s int32
	var x, cL, kx, ky, kz, o, kA, kB, aB, kC, e8, kD, kE, kF, cM, kG int32
	var cN, kH, T, kI, kJ, kK, G, kL, kM, kN, bs, L, kO, bt, kP, cO int32
	var aC, kQ, cP, e9, kR, kS, cQ, fa, kT, kU, cR, fb, kV, kW, fc, bu int32
	var kX, cS, fd, U, kY, kZ, k0, fe, k1, k2, k3, k4, k5, bv, k6, k7 int32
	var k8, k9, bw, V, bx, ff, la, lb, lc, ld, le, lf, lg, cT, lh, li int32
	var fg, aD, lj, fh, lk, ll, lm, ln, cU, lo, lp, fi, cV, lq, cW, lr int32
	var ls, lt, fj, fk, fl, lu, lv, lw, lx, ly, lz, by, lA, lB, lC, lD int32
	var lE, lF, aE, lG, fm, lH, lI, lJ, cX, lK, bz, lL, bA, lM, fn, lN int32
	var lO, fo, fp, fq, fr, cY, fs, ft, fu, fv, lP, fw, aF, bB, N, cZ int32
	var c0, c1, c2, lQ, bC, lR, c3, aG, lS, c4, fx, lT, lU, c5, fy, lV int32
	var lW, c6, fz, lX, lY, fA, bD, c7, c8, fB, lZ, l3, ag, fC, aH, bE int32
	var l4, fD, c9, l5, fE, da, bF, db, l6, l7, l8, fF, ah, dc, dd, bG int32
	var de, df, dg, l9, bH, ma, dh, aI, mb, di, fG, mc, md, dj, fH, me int32
	var mf, dk, fI, mg, mh, fJ, bI, dl, dm, fK, mi, mj, ai, bJ, mk, ml int32
	var mm, fL, aJ, fM, dn, fN, fO, fP, fQ, mn, bK, mo, do, aK, mp, dp int32
	var fR, mq, mr, dq, fS, ms, mt, dr, fT, mu, mv, fU, bL, mw, ds, fV int32
	var mx, my, mz, e, f, g, h, i, j, k, l, n, mA, mB, mC, mD int32
	var mE, mF, H, mG, mH, mI int32
	_ = lr
	O = 0
	fW = m.G1
	if fW == 2 {
		goto P
	}
	t = l0
	u = l1
	W = l2
	dt = O
	aj = O
	du = O
	P = O
	z = O
	v = O
Q:
	ga = m.G1
	if ga == 2 {
		goto R
	}
	d = O
S:
	gh = m.G1
	if gh == 0 {
		goto T
	}
	bM = dt
	c = du
U:
	gi = m.G1
	dx = 0
	if base.B2i32(gi == dx)|base.B2i32(d == dx) != 0 {
		goto V
	}
	bT = bM
W:
	g5 = m.G1
	g6 = m.G1
	if g6 != 0 {
		goto X
	}
	ap = base.B2i32(bT == 0)
Y:
	if ap != 0 {
		goto Z
	}
	dK = 1
aa:
	if dK != 0 {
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
	jH = m.G1
	if jH == 0 {
		goto ad
	}
	bh = bg
	az = cz
ae:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 7) != 0 {
		goto af
	}
	cD = I
ag:
	kk = m.G1
	if kk == 0 {
		goto ah
	}
	br = cD
	cK = J
ai:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
ak:
	kw = m.G1
	if kw == 0 {
		goto al
	}
	C = br
	s = cK
	x = bh
	cL = az
am:
	kx = m.G1
	if base.B2i32(kx == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
	o = cL
ao:
	kA = m.G1
	if kA == 0 {
		goto ap
	}
	aB = af
aq:
	kC = m.G1
	if aB != 0 {
		goto ar
	}
	e8 = 1
as:
	if e8 != 0 {
		goto at
	}
	cN = aB
au:
	kH = m.G1
	if kH != 0 {
		goto av
	}
	T = o + 4
aw:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	G = cN
ay:
	kL = m.G1
	if kL == 0 {
		goto az
	}
aA:
	kM = m.G1
	if base.B2i32(kM == 0)|base.B2i32(d == 12) != 0 {
		goto aB
	}
aC:
	bs = G
	L = T
f:
	kO = m.G1
	if kO == 0 {
		goto aD
	}
	U = bs
aE:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(d == 13) != 0 {
		goto aF
	}
aG:
	k0 = m.G1
	if base.B2i32(k0 == 0)|base.B2i32(d == 14) != 0 {
		goto aH
	}
aI:
	lE = m.G1
	if lE == 0 {
		goto aJ
	}
	aE = C
aK:
	lG = m.G1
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
	lL = m.G1
	if lL != 0 {
		goto aP
	}
	bA = c + 108
aQ:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(d == 16) != 0 {
		goto aR
	}
	fo = bz
aS:
	fp = fo
	fq = bA
	fr = x
	cY = o
	fs = U
	ft = L
	fu = q
	fv = r
aT:
	lP = m.G1
	if lP == 0 {
		goto aU
	}
	fw = fp
	aF = fq
	bB = fr
	N = cY
	cZ = fs
	c0 = ft
	c1 = fu
	c2 = fv
aV:
	lQ = m.G1
	if lQ == 0 {
		goto aW
	}
	bF = fw
	db = aF
aX:
	l6 = m.G1
	if base.B2i32(l6 == 0)|base.B2i32(d == 17) != 0 {
		goto aY
	}
aZ:
	l8 = m.G1
	if l8 == 0 {
		goto a0
	}
	fF = bF
	ah = db
	dc = bB
	dd = N
	bG = cZ
	de = c0
	df = c1
	dg = c2
a1:
	l9 = m.G1
	if l9 == 0 {
		goto a2
	}
	bJ = fF
a3:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
a5:
	mm = m.G1
	if mm == 0 {
		goto a6
	}
	fL = bJ
	aJ = ah
	fM = dc
	dn = dd
	fN = bG
	fO = de
	fP = df
	fQ = dg
a7:
	mn = m.G1
	if mn == 0 {
		goto a8
	}
a9:
	mx = m.G1
	if base.B2i32(mx == 0)|base.B2i32(d == 19) != 0 {
		goto ba
	}
bb:
	mz = m.G1
	if mz == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
P:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 36
	f0 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(D)))
	f2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(D)+24))
	f7 = *(*int32)(unsafe.Add(a, uint32(D)+28))
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t = f1
	u = f9
	W = f2
	dt = f3
	aj = f4
	du = f5
	P = f6
	z = f7
	v = f8
	goto Q
a:
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mB))) = n
	mC = m.G2
	mD = m.G2
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mE + 4
	mF = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = l
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 36
	m.StepsLeft = b
	return 0
R:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	d = gg
	goto S
T:
	dv = m.G0
	dw = dv - 112
	m.G0 = dw
	bM = dv
	c = dw
	goto U
V:
	aL = 0
	gj = m.G1
	if gj == 2 {
		goto bd
	}
	Q = t
	al = u
	dy = aL
	dz = aL
	dA = aL
be:
	gu = m.G1
	if gu == 2 {
		goto bf
	}
	aM = aL
bg:
	gB = m.G1
	if gB == 0 {
		goto bh
	}
	am = dy
	aN = dz
	an = dA
bi:
	gD = m.G1
	if aN != 0 {
		goto bj
	}
	dD = 1
bk:
	if dD == 0 {
		aQ = am
		goto g
	}
	gE = m.G1
	dE = 0
	if base.B2i32(gE == dE)|base.B2i32(aM == dE) != 0 {
		goto bl
	}
	aO = aN
bm:
	gH = m.G1
	if gH == 0 {
		goto bn
	}
	aP = am
	bN = aO
bo:
	gK = m.G1
	if gK == 0 {
		goto bp
	}
	X = aP
bq:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(aM == 1) != 0 {
		goto br
	}
	bO = bN
bs:
	gO = m.G1
	if bO != 0 {
		goto bt
	}
	dG = 1
bu:
	if dG == 0 {
		bP = X
		goto k
	}
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(aM == 2) != 0 {
		goto bv
	}
	dH = Q
bw:
	gS = m.G1
	if dH|gS == 0 {
		aQ = X
		goto g
	}
	bP = X
k:
	gT = m.G1
	if gT != 0 {
		goto bx
	}
	dI = 6
by:
	aQ = dI
g:
	gU = m.G1
	if gU == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g4 = m.G1
	if g4 == 1 {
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
	bT = dJ
	goto W
bd:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 20
	gn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(ak)))
	gq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	Q = gp
	al = gt
	dy = gq
	dz = gr
	dA = gs
	goto be
h:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = bS
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = Q
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bQ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = an
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 20
	dJ = 0
	goto l
bf:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	aM = gA
	goto bg
bh:
	gC = m.G0
	dB = gC - 16
	m.G0 = dB
	dC = 0
	am = dC
	aN = base.B2i32(Q == dC)
	an = dB
	goto bi
bj:
	dD = gD
	goto bk
bl:
	m.StepsLeft = b - 1
	gF = Fn10803(m, Q, al, an)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		bQ = am
		bR = aN
		bS = 0
		goto h
	}
	aO = gF
	goto bm
bn:
	gI = base.B2i32(aO == 0)
	if aO == 0 {
		aQ = am
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aP = base.B2i32(gJ != 10)
	bN = gI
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
	gM = Fn10783(m, Q, al, 0)
	a = m.M
	b = m.StepsLeft
	dF = 1
	gN = m.G1
	if gN == dF {
		bQ = X
		bR = bN
		bS = dF
		goto h
	}
	bO = gM
	goto bs
bt:
	dG = gO
	goto bu
bv:
	m.StepsLeft = b - 1
	gQ = Fn10781(m, Q, al)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		bQ = X
		bR = bO
		bS = 2
		goto h
	}
	dH = gQ
	goto bw
bx:
	dI = bP
	goto by
bz:
	m.G0 = an + 16
	dJ = aQ
	goto l
X:
	ap = bT
	goto Y
Z:
	dK = g5
	goto aa
ab:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(d == 1) != 0 {
		goto bA
	}
	w = ap
bB:
	hA = m.G1
	if hA != 0 {
		goto bC
	}
	bW = base.B2i32(w == 0)
bD:
	hB = m.G1
	if hB == 0 {
		goto bE
	}
	aW = t
	b6 = u
	aX = W
	b7 = w
	b8 = bW
	b9 = P
bF:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(d == 2) != 0 {
		goto bG
	}
bH:
	hP = m.G1
	if hP == 0 {
		goto bI
	}
	A = aW
	E = b6
	y = aX
	p = b7
	ca = b8
	aY = b9
bJ:
	hQ = m.G1
	if hQ != 0 {
		goto bK
	}
	cb = base.B2i32(ca&65536 == 0)
bL:
	hR = m.G1
	if hR == 0 {
		goto bM
	}
	cc = cb
bN:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 3) != 0 {
		goto bO
	}
	F = aY
bP:
	ir = m.G1
	if ir == 0 {
		goto bQ
	}
	Y = cc
	a2 = z
bR:
	iv = m.G1
	if iv == 0 {
		goto bS
	}
	a3 = F
	as = a2
	at = v
bT:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(d == 4) != 0 {
		goto bU
	}
	a4 = a3
bV:
	iA = m.G1
	if iA == 0 {
		goto bW
	}
	eg = Y
	eh = a4
bX:
	Z = eg
	a5 = eh
	a6 = as
	a7 = at
i:
	iC = m.G1
	if iC != 0 {
		goto bY
	}
	ei = p + 16
	if Z != 0 {
		goto bZ
	}
	ej = ei
b0:
	ek = ei
	el = ej
b1:
	a8 = ek
	R = a6
	S = a7
	a9 = el
m:
	iD = m.G1
	if iD == 0 {
		goto b2
	}
	av = E
	aw = a9
	bd = a8
b3:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 5) != 0 {
		goto b4
	}
	cx = p
b5:
	jD = m.G1
	if jD == 0 {
		goto b6
	}
	bf = A
	cy = cx
b7:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(d == 6) != 0 {
		goto b8
	}
b9:
	jG = m.G1
	if jG == 0 {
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
	g8 = m.G1
	if g8 == 2 {
		goto cb
	}
	aR = t
	bU = u
cc:
	hf = m.G1
	hg = m.G1
	if hg == 2 {
		goto cd
	}
	dM = 0
ce:
	if base.B2i32(hf == 0)|base.B2i32(dM == 0) != 0 {
		goto cf
	}
	dO = aR
cg:
	hp = m.G1
	if hp == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dR = 1
	hz = m.G1
	if hz == dR {
		e = t
		f = u
		g = W
		h = ap
		i = aj
		j = P
		k = z
		l = v
		n = dR
		goto a
	}
	w = dQ
	goto bB
cb:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(dL)))
	he = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	aR = hd
	bU = he
	goto cc
ci:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = bV
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = aR
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = bU
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 8
	dQ = 0
	goto n
cd:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	dM = hm
	goto ce
cf:
	dN = 1
	bV = 0
	m.StepsLeft = b - 1
	hn = Fn10792(m, aR, bU, dN, bV, bV)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == dN {
		goto ci
	}
	dO = hn
	goto cg
ch:
	dQ = dO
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
	dS = base.B2i32(bX&31 == 2)
	if bX&31 == 2 {
		A = t
		E = u
		y = W
		p = w
		ca = bX
		aY = dS
		goto bJ
	}
	aS = dS
o:
	dT = *(*int32)(unsafe.Add(a, _consts[1]))
	dU = *(*int32)(unsafe.Add(a, _consts[60]))
	dV = base.B2i32(dU == t)
	if dU == t {
		fw = t
		aF = u
		bB = dT
		N = w
		cZ = dV
		c0 = aS
		c1 = z
		c2 = v
		goto aV
	}
	aT = 0
	hC = m.G0
	bY = hC - 16
	if 174 < uint32(u) {
		goto cj
	}
	aq = u
ck:
	if aq == 0 {
		b2 = aT
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(hD) <= uint32(aq) {
		b2 = aT
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = bZ
	dW = bZ + 20
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+16))))
	if hE&1 == 0 {
		goto cl
	}
	b0 = dW
cm:
	dX = int32(uint32(aq) >> 9)
	hG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(hG) <= uint32(dX) {
		aU = aT
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	b1 = *(*int32)(unsafe.Add(a, uint32(hH+dX<<2)))
	if b1 == 0 {
		aU = aT
		goto q
	}
	dY = b1 + 20
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(b1+16))))
	if hI&1 == 0 {
		goto cn
	}
	dZ = dY
co:
	aU = dZ + aq&511<<3 + 8
q:
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bY + 12
	if aU == 0 {
		goto cp
	}
	hK = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	b2 = hK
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
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if hL&8220 != 0 {
		goto cs
	}
	d2 = aV
ct:
	b5 = d2
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = t
	aW = c + 48
	b6 = b3
	aX = dT
	b7 = b5
	b8 = dV
	b9 = aS
	goto bF
cj:
	aq = int32(uint32(u) >> 4)
	goto ck
cl:
	hF = *(*int32)(unsafe.Add(a, uint32(dW)))
	b0 = hF
	goto cm
cn:
	hJ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = hJ
	goto co
cp:
	b3 = 0
	goto cq
r:
	switch w {
	case 0:
		ar = 28518452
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
	d0 = 28520028
cy:
	ar = d0
	goto d
cw:
	ar = 28518448
	goto d
cv:
	ar = 28518444
	goto d
cx:
	d0 = 28518380
	goto cy
cr:
	b5 = 0
	goto cu
cs:
	d1 = aV
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d1+20)))
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(b4))))
	if hM&8220 != 0 {
		d1 = b4
		goto cz
	}
	d2 = b4
	goto ct
bG:
	m.StepsLeft = b - 1
	Fn5099(m, aX, 25366980, aW)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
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
	cc = d3
	goto bN
cA:
	d3 = *(*int32)(unsafe.Add(a, uint32(p+96)))
	if d3 != 0 {
		goto cC
	}
	goto cB
bO:
	cd = 0
	hT = m.G1
	if hT == 2 {
		goto cD
	}
	d5 = cd
	d6 = cd
cE:
	h0 = m.G1
	if h0 == 2 {
		goto cF
	}
	d7 = cd
cG:
	h7 = m.G1
	if h7 == 0 {
		goto cH
	}
	aZ = d5
	a0 = d6
cI:
	ia = m.G1
	if ia == 0 {
		goto cJ
	}
	a1 = aZ
cK:
	ic = m.G1
	ea = 0
	if base.B2i32(ic == ea)|base.B2i32(d7 == ea) != 0 {
		goto cL
	}
	eb = a1
cM:
	ce = eb
s:
	ig = m.G1
	if ig == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iq = m.G1
	if iq == 1 {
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
	F = ed
	goto bP
cD:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 8
	hX = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(d4)))
	hZ = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	d5 = hY
	d6 = hZ
	goto cE
cO:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = a1
	*(*int32)(unsafe.Add(a, uint32(ec)+4)) = a0
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 8
	ed = 0
	goto t
cF:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	d7 = h6
	goto cG
cH:
	h8 = m.G0
	d8 = h8 - 16
	m.G0 = d8
	h9 = *(*int32)(unsafe.Add(a, _consts[58]))
	aZ = h9
	a0 = d8
	goto cI
cJ:
	if aZ == 0 {
		goto cP
	}
	ib = *(*int32)(unsafe.Add(a, _consts[59]))
	if ib == 0 {
		ce = aZ
		goto s
	}
	m.StepsLeft = b - 1
	d9 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = d9
	a1 = d9
	goto cK
cP:
	ce = 28502544
	goto s
cL:
	m.StepsLeft = b - 1
	id = Fn11228(m, a1)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		goto cO
	}
	eb = id
	goto cM
cN:
	m.G0 = a0 + 16
	ed = ce
	goto t
bQ:
	if F == 0 {
		goto u
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(F+72))))
	if is != 0 {
		goto u
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(F+73))))
	if it == 0 {
		a8 = F
		R = z
		S = v
		a9 = p + 16
		goto m
	}
u:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ee = 0
	Y = ee
	a2 = base.B2i32(iu&1 == ee)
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
	iw = *(*int32)(unsafe.Add(a, uint32(F)))
	a3 = iw
	as = cf
	at = c + 108
	goto bT
bU:
	m.StepsLeft = b - 1
	iy = Fn9464(m, as, a3, at)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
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
	a4 = iy
	goto bV
bW:
	ef = base.B2i32(a4 == 0)
	if a4 == 0 {
		Z = Y
		a5 = ef
		a6 = as
		a7 = at
		goto i
	}
	iB = *(*int32)(unsafe.Add(a, uint32(c)+108))
	eg = iB
	eh = ef
	goto bX
bY:
	ek = a5
	el = Z
	goto b1
bZ:
	ej = Z
	goto b0
b2:
	ba = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	if ba == 0 {
		goto cQ
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(ba))))
	if iE&8220 != 0 {
		goto cR
	}
	en = ba
cS:
	ch = en
cT:
	iG = base.B2i32(ch == y)
	if ch == y {
		fp = A
		fq = E
		fr = y
		cY = p
		fs = iG
		ft = a8
		fu = R
		fv = S
		goto aT
	}
	eo = *(*int32)(unsafe.Add(a, _consts[1]))
	ep = *(*int32)(unsafe.Add(a, _consts[60]))
	eq = base.B2i32(ep == A)
	if ep == A {
		fF = A
		ah = E
		dc = y
		dd = p
		bG = eo
		de = eq
		df = R
		dg = S
		goto a1
	}
	bb = 0
	iH = m.G0
	ci = iH - 16
	if 174 < uint32(E) {
		goto cU
	}
	au = E
cV:
	if au == 0 {
		cm = bb
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(iI) <= uint32(au) {
		cm = bb
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = cj
	er = cj + 20
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(cj+16))))
	if iJ&1 == 0 {
		goto cW
	}
	ck = er
cX:
	es = int32(uint32(au) >> 9)
	iL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if uint32(iL) <= uint32(es) {
		bc = bb
		goto w
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(iM+es<<2)))
	if cl == 0 {
		bc = bb
		goto w
	}
	et = cl + 20
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(cl+16))))
	if iN&1 == 0 {
		goto cY
	}
	eu = et
cZ:
	bc = eu + au&511<<3 + 8
w:
	*(*int32)(unsafe.Add(a, uint32(ci)+8)) = ci + 12
	if bc == 0 {
		goto c0
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	cm = iP
v:
	ev = cm
c1:
	av = ev
	aw = eo
	bd = eq
	goto b3
cQ:
	ch = 0
	goto cT
cR:
	em = ba
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(em+20)))
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if iF&8220 != 0 {
		em = cg
		goto c2
	}
	en = cg
	goto cS
cU:
	au = int32(uint32(E) >> 4)
	goto cV
cW:
	iK = *(*int32)(unsafe.Add(a, uint32(er)))
	ck = iK
	goto cX
cY:
	iO = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = iO
	goto cZ
c0:
	ev = 0
	goto c1
b4:
	aa = 0
	iR = m.G1
	if iR == 2 {
		goto c3
	}
	B = p
	ew = aa
	cn = aa
	ex = aa
	co = aa
	cp = aa
c4:
	i2 = m.G1
	if i2 == 2 {
		goto c5
	}
	cq = aa
c6:
	i9 = m.G1
	if i9 == 0 {
		goto c7
	}
	cr = ew
	ax = ex
c8:
	jc = m.G1
	if jc == 0 {
		goto c9
	}
	cs = cr
da:
	jd = m.G1
	eA = 0
	if base.B2i32(jd == eA)|base.B2i32(cq == eA) != 0 {
		goto db
	}
	ac = cs
dc:
	jg = m.G1
	if jg == 0 {
		goto dd
	}
	ad = cn
	ct = co
de:
	jk = m.G1
	if jk == 0 {
		goto df
	}
	be = ac
	cu = ct
	cv = cp
dg:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(cq == 1) != 0 {
		goto dh
	}
	eE = be
di:
	jp = m.G1
	if jp == 0 {
		goto dj
	}
	eF = ad
dk:
	ay = eF
j:
	if ay != 0 {
		goto dl
	}
	eG = B + 16
dm:
	jr = m.G1
	if jr != 0 {
		goto dn
	}
	eH = eG
do:
	cw = eH
x:
	js = m.G1
	if js == 0 {
		goto dp
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jC = m.G1
	if jC == 1 {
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
	cx = eN
	goto b5
c3:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 24
	iV = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(iV)))
	iW = *(*int32)(unsafe.Add(a, uint32(ab)))
	iX = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iY = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	i1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	B = iW
	ew = i1
	cn = iX
	ex = iY
	co = iZ
	cp = i0
	goto c4
z:
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = eM
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 4
	jy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eI
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = eK
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = eL
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 24
	eN = 0
	goto y
c5:
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 - 4
	i6 = m.G2
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	cq = i8
	goto c6
c7:
	ja = m.G0
	ey = ja - 16
	m.G0 = ey
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	cr = base.B2i32(jb&1 == 0)
	ax = ey
	goto c8
c9:
	if cr == 0 {
		goto dq
	}
dr:
	cw = B + 16
	goto x
ds:
	cs = ez
	goto da
dq:
	ez = *(*int32)(unsafe.Add(a, uint32(B+96)))
	if ez != 0 {
		goto ds
	}
	goto dr
db:
	m.StepsLeft = b - 1
	je = Fn4363(m)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		eI = cs
		eJ = cn
		eK = co
		eL = cp
		eM = 0
		goto z
	}
	ac = je
	goto dc
dd:
	if ac == 0 {
		goto A
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(ac+72))))
	if jh != 0 {
		goto A
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(ac+73))))
	if ji == 0 {
		cw = B + 16
		goto x
	}
A:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	eB = 0
	ad = eB
	ct = base.B2i32(jj&1 == eB)
	goto de
df:
	if ct != 0 {
		ay = ad
		goto j
	}
	eC = *(*int32)(unsafe.Add(a, uint32(B+96)))
	if eC == 0 {
		ay = ad
		goto j
	}
	jl = *(*int32)(unsafe.Add(a, uint32(ac)))
	be = jl
	cu = eC
	cv = ax + 12
	goto dg
dh:
	m.StepsLeft = b - 1
	jn = Fn9464(m, cu, be, cv)
	a = m.M
	b = m.StepsLeft
	eD = 1
	jo = m.G1
	if jo == eD {
		eI = be
		eJ = ad
		eK = cu
		eL = cv
		eM = eD
		goto z
	}
	eE = jn
	goto di
dj:
	if eE == 0 {
		ay = ad
		goto j
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	eF = jq
	goto dk
dl:
	eG = ay
	goto dm
dn:
	eH = B
	goto do
dp:
	m.G0 = ax + 16
	eN = cw
	goto y
b6:
	eO = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = eO
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = A
	bf = c + 80
	cy = eO
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn5099(m, aw, 25367261, bf)
	a = m.M
	b = m.StepsLeft
	jF = m.G1
	if jF == 1 {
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
	eP = *(*int32)(unsafe.Add(a, _consts[50]))
	eQ = *(*int32)(unsafe.Add(a, _consts[60]))
	eR = base.B2i32(eQ == I)
	if eQ == I {
		fL = I
		aJ = J
		fM = eR
		dn = eP
		fN = af
		fO = K
		fP = q
		fQ = r
		goto a7
	}
	bh = eR
	az = eP
	goto ae
af:
	bi = 0
	jJ = m.G1
	if jJ == 2 {
		goto dt
	}
	bk = I
	eS = bi
	eT = bi
	eU = bi
du:
	jS = m.G1
	if jS == 2 {
		goto dv
	}
	cA = bi
dw:
	jZ = m.G1
	if jZ == 0 {
		goto dx
	}
	bl = eS
	bm = eT
	cC = eU
dy:
	j1 = m.G1
	eV = 0
	if base.B2i32(j1 == eV)|base.B2i32(cA == eV) != 0 {
		goto dz
	}
	bn = bk
dA:
	j4 = m.G1
	j5 = m.G1
	if j5 != 0 {
		goto dB
	}
	eW = base.B2i32(bn == 2)
dC:
	if eW != 0 {
		goto dD
	}
	eX = 1
dE:
	if eX != 0 {
		goto dF
	}
	e0 = bl
dG:
	j9 = m.G1
	if j9 == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	kj = m.G1
	if kj == 1 {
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
	cD = e3
	goto ag
dt:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(bj)))
	jP = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = jO
	eS = jQ
	eT = jR
	eU = jP
	goto du
C:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = e2
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = e1
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cC
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = bl
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	e3 = 0
	goto B
dv:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	cA = jY
	goto dw
dx:
	j0 = m.G0
	cB = j0 - 16
	m.G0 = cB
	bl = 2
	bm = cB + 15
	cC = cB
	goto dy
dz:
	m.StepsLeft = b - 1
	j2 = Fn10640(m, bk, bm, 4972)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		e1 = bk
		e2 = 0
		goto C
	}
	bn = j2
	goto dA
dB:
	eW = bm
	goto dC
dD:
	eX = j4
	goto dE
dF:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(cA == 1) != 0 {
		goto dI
	}
	eZ = bl
dJ:
	e0 = eZ
	goto dG
dI:
	m.StepsLeft = b - 1
	j7 = Fn9594(m, bn)
	a = m.M
	b = m.StepsLeft
	eY = 1
	j8 = m.G1
	if j8 == eY {
		e1 = bn
		e2 = eY
		goto C
	}
	eZ = j7
	goto dJ
dH:
	m.G0 = cC + 16
	e3 = e0
	goto B
ah:
	bp = 0
	kl = m.G0
	cE = kl - 16
	if 174 < uint32(J) {
		goto dK
	}
	aA = J
dL:
	if aA == 0 {
		cI = bp
		goto D
	}
	km = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(km) <= uint32(aA) {
		cI = bp
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = cF
	e4 = cF + 20
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(cF+16))))
	if kn&1 == 0 {
		goto dM
	}
	cG = e4
dN:
	e5 = int32(uint32(aA) >> 9)
	kp = *(*int32)(unsafe.Add(a, uint32(cG)))
	if uint32(kp) <= uint32(e5) {
		bq = bp
		goto E
	}
	kq = *(*int32)(unsafe.Add(a, uint32(cG+4)))
	cH = *(*int32)(unsafe.Add(a, uint32(kq+e5<<2)))
	if cH == 0 {
		bq = bp
		goto E
	}
	e6 = cH + 20
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(cH+16))))
	if kr&1 == 0 {
		goto dO
	}
	e7 = e6
dP:
	bq = e7 + aA&511<<3 + 8
E:
	*(*int32)(unsafe.Add(a, uint32(cE)+8)) = cE + 12
	if bq == 0 {
		goto dQ
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	cI = kt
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
	ko = *(*int32)(unsafe.Add(a, uint32(e4)))
	cG = ko
	goto dN
dO:
	ks = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = ks
	goto dP
dQ:
	cJ = 0
	goto dR
aj:
	m.StepsLeft = b - 1
	Fn5099(m, az, 25371436, br)
	a = m.M
	b = m.StepsLeft
	kv = m.G1
	if kv == 1 {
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
	ky = Fn4433(m, x, 0)
	a = m.M
	b = m.StepsLeft
	kz = m.G1
	if kz == 1 {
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
	o = ky
	goto ao
ap:
	kB = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = base.B2i32(kB&31 != 2)
	goto aq
ar:
	e8 = kC
	goto as
at:
	kD = m.G1
	if base.B2i32(kD == 0)|base.B2i32(d == 10) != 0 {
		goto dS
	}
	cM = aB
dT:
	kG = m.G1
	if kG == 0 {
		bs = cM
		L = K
		goto f
	}
	cN = cM
	goto au
dS:
	m.StepsLeft = b - 1
	kE = Fn4448(m, o)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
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
	cM = kE
	goto dT
av:
	T = K
	goto aw
ax:
	m.StepsLeft = b - 1
	kJ = Fn4450(m, o)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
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
	G = kJ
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
	Fn5669(m, o, G)
	a = m.M
	b = m.StepsLeft
	kN = m.G1
	if kN == 1 {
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
	kP = m.G0
	cO = kP - 16
	if 174 < uint32(s) {
		goto dU
	}
	aC = s
dV:
	if aC == 0 {
		cS = bt
		goto F
	}
	kQ = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(kQ) <= uint32(aC) {
		cS = bt
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cO)+12)) = cP
	e9 = cP + 20
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(cP+16))))
	if kR&1 == 0 {
		goto dW
	}
	cQ = e9
dX:
	fa = int32(uint32(aC) >> 9)
	kT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if uint32(kT) <= uint32(fa) {
		bu = bt
		goto G
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cQ+4)))
	cR = *(*int32)(unsafe.Add(a, uint32(kU+fa<<2)))
	if cR == 0 {
		bu = bt
		goto G
	}
	fb = cR + 20
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cR+16))))
	if kV&1 == 0 {
		goto dY
	}
	fc = fb
dZ:
	bu = fc + aC&511<<3 + 8
G:
	*(*int32)(unsafe.Add(a, uint32(cO)+8)) = cO + 12
	if bu == 0 {
		goto d0
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bu+4)))
	cS = kX
F:
	fd = cS
d1:
	U = fd
	goto aE
dU:
	aC = int32(uint32(s) >> 4)
	goto dV
dW:
	kS = *(*int32)(unsafe.Add(a, uint32(e9)))
	cQ = kS
	goto dX
dY:
	kW = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = kW
	goto dZ
d0:
	fd = 0
	goto d1
aF:
	m.StepsLeft = b - 1
	Fn10644(m, o, C, U)
	a = m.M
	b = m.StepsLeft
	kZ = m.G1
	if kZ == 1 {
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
	fe = 0
	k1 = m.G1
	if k1 == 2 {
		goto d2
	}
	bw = C
	V = s
	bx = o
	ff = fe
d3:
	la = m.G1
	if la == 2 {
		goto d4
	}
	cT = fe
d5:
	lh = m.G1
	if lh == 0 {
		goto d6
	}
	aD = ff
d7:
	lj = m.G1
	fh = 0
	if base.B2i32(lj == fh)|base.B2i32(cT == fh) != 0 {
		goto d8
	}
d9:
	ll = m.G1
	if ll == 0 {
		goto ea
	}
	cU = bx
eb:
	lo = m.G1
	if lo == 0 {
		goto ec
	}
	cV = V
ed:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(cT == 1) != 0 {
		goto ee
	}
H:
	lt = m.G1
	if lt == 0 {
		goto ef
	}
I:
	lD = m.G1
	if lD == 1 {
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
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 - 16
	k5 = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(k5)))
	k6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	k7 = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	k9 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	bw = k6
	V = k7
	bx = k8
	ff = k9
	goto d3
J:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = fl
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bw
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = fj
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fk
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = aD
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 16
	goto I
d4:
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld - 4
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	cT = lg
	goto d5
d6:
	li = m.G0
	fg = li - 16
	m.G0 = fg
	aD = fg
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn10775(m, bw, V, bx)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == 1 {
		fj = V
		fk = bx
		fl = 0
		goto J
	}
	goto d9
ea:
	lm = *(*int32)(unsafe.Add(a, _consts[63]))
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(lm+200))))
	cU = base.B2i32(ln&1 == 0)
	goto eb
ec:
	if cU != 0 {
		goto H
	}
	if V&1 != 0 {
		goto eg
	}
	m.StepsLeft = b - 1
	lp = Fn10035(m, V)
	a = m.M
	b = m.StepsLeft
	fi = lp
eh:
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = fi
	cV = aD + 12
	goto ed
eg:
	fi = V<<8 | 14
	goto eh
ee:
	cW = 1
	m.StepsLeft = b - 1
	lr = Fn10999(m, bw, 2929, cW, cV)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == cW {
		fj = cV
		fk = cU
		fl = cW
		goto J
	}
	goto H
ef:
	m.G0 = aD + 16
	goto I
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o
	lF = *(*int32)(unsafe.Add(a, _consts[64]))
	aE = lF
	goto aK
aL:
	fm = lG
	goto aM
aN:
	lH = m.G1
	if base.B2i32(lH == 0)|base.B2i32(d == 15) != 0 {
		goto ei
	}
	cX = aE
ej:
	lK = m.G1
	if lK == 0 {
		goto ek
	}
el:
	bz = cX
	goto aO
ei:
	m.StepsLeft = b - 1
	lI = Fn10027(m, 25287943, 9)
	a = m.M
	b = m.StepsLeft
	lJ = m.G1
	if lJ == 1 {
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
	cX = lI
	goto ej
ek:
	*(*int32)(unsafe.Add(a, _consts[64])) = cX
	goto el
aP:
	bA = s
	goto aQ
aR:
	fn = 1
	m.StepsLeft = b - 1
	lN = Fn10999(m, x, bz, fn, bA)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == fn {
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
	fo = lN
	goto aS
aU:
	m.G0 = c + 112
	m.StepsLeft = b
	return cY
aW:
	bC = 0
	lR = m.G0
	c3 = lR - 16
	if 174 < uint32(aF) {
		goto em
	}
	aG = aF
en:
	if aG == 0 {
		ag = bC
		goto b
	}
	lS = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(lS) <= uint32(aG) {
		ag = bC
		goto b
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(c3)+12)) = c4
	fx = c4 + 20
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(c4+16))))
	if lT&1 == 0 {
		goto eo
	}
	c5 = fx
ep:
	fy = int32(uint32(aG) >> 9)
	lV = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(lV) <= uint32(fy) {
		bD = bC
		goto K
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c5+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(lW+fy<<2)))
	if c6 == 0 {
		bD = bC
		goto K
	}
	fz = c6 + 20
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c6+16))))
	if lX&1 == 0 {
		goto eq
	}
	fA = fz
er:
	bD = fA + aG&511<<3 + 8
K:
	*(*int32)(unsafe.Add(a, uint32(c3)+8)) = c3 + 12
	c7 = 0
	if bD == c7 {
		ag = c7
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	if c8 == 0 {
		ag = c7
		goto b
	}
	fB = c8 + 16
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(c8)+1)))
	if lZ&32 == 0 {
		ag = fB
		goto b
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	ag = l3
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
	l4 = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if l4&8220 != 0 {
		goto et
	}
	fE = bE
eu:
	da = fE
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = da
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	bF = c + 32
	db = da
	goto aX
em:
	aG = int32(uint32(aF) >> 4)
	goto en
eo:
	lU = *(*int32)(unsafe.Add(a, uint32(fx)))
	c5 = lU
	goto ep
eq:
	lY = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = lY
	goto er
L:
	switch N {
	case 0:
		aH = 28518452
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
	fC = 28520028
ez:
	aH = fC
	goto e
ex:
	aH = 28518448
	goto e
ew:
	aH = 28518444
	goto e
ey:
	fC = 28518380
	goto ez
es:
	da = 0
	goto ev
et:
	fD = bE
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(fD+20)))
	l5 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if l5&8220 != 0 {
		fD = c9
		goto eA
	}
	fE = c9
	goto eu
aY:
	m.StepsLeft = b - 1
	Fn5099(m, bB, 25366955, bF)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		e = bF
		f = db
		g = bB
		h = N
		i = cZ
		j = c0
		k = c1
		l = c2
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
	ma = m.G0
	dh = ma - 16
	if 174 < uint32(ah) {
		goto eB
	}
	aI = ah
eC:
	if aI == 0 {
		ai = bH
		goto c
	}
	mb = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(mb) <= uint32(aI) {
		ai = bH
		goto c
	}
	di = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(dh)+12)) = di
	fG = di + 20
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(di+16))))
	if mc&1 == 0 {
		goto eD
	}
	dj = fG
eE:
	fH = int32(uint32(aI) >> 9)
	me = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(me) <= uint32(fH) {
		bI = bH
		goto M
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dj+4)))
	dk = *(*int32)(unsafe.Add(a, uint32(mf+fH<<2)))
	if dk == 0 {
		bI = bH
		goto M
	}
	fI = dk + 20
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(dk+16))))
	if mg&1 == 0 {
		goto eF
	}
	fJ = fI
eG:
	bI = fJ + aI&511<<3 + 8
M:
	*(*int32)(unsafe.Add(a, uint32(dh)+8)) = dh + 12
	dl = 0
	if bI == dl {
		ai = dl
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	if dm == 0 {
		ai = dl
		goto c
	}
	fK = dm + 16
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+1)))
	if mi&32 == 0 {
		ai = fK
		goto c
	}
	mj = *(*int32)(unsafe.Add(a, uint32(fK)))
	ai = mj
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	bJ = c - -64
	goto a3
eB:
	aI = int32(uint32(ah) >> 4)
	goto eC
eD:
	md = *(*int32)(unsafe.Add(a, uint32(fG)))
	dj = md
	goto eE
eF:
	mh = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = mh
	goto eG
a4:
	m.StepsLeft = b - 1
	Fn5099(m, bG, 25202186, bJ)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		e = bJ
		f = ah
		g = dc
		h = dd
		i = bG
		j = de
		k = df
		l = dg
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
	mo = m.G0
	do = mo - 16
	if 174 < uint32(aJ) {
		goto eH
	}
	aK = aJ
eI:
	if aK == 0 {
		ds = bK
		goto N
	}
	mp = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(mp) <= uint32(aK) {
		ds = bK
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(do)+12)) = dp
	fR = dp + 20
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(dp+16))))
	if mq&1 == 0 {
		goto eJ
	}
	dq = fR
eK:
	fS = int32(uint32(aK) >> 9)
	ms = *(*int32)(unsafe.Add(a, uint32(dq)))
	if uint32(ms) <= uint32(fS) {
		bL = bK
		goto O
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dq+4)))
	dr = *(*int32)(unsafe.Add(a, uint32(mt+fS<<2)))
	if dr == 0 {
		bL = bK
		goto O
	}
	fT = dr + 20
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(dr+16))))
	if mu&1 == 0 {
		goto eL
	}
	fU = fT
eM:
	bL = fU + aK&511<<3 + 8
O:
	*(*int32)(unsafe.Add(a, uint32(do)+8)) = do + 12
	if bL == 0 {
		goto eN
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	ds = mw
N:
	fV = ds
eO:
	*(*int32)(unsafe.Add(a, uint32(c))) = fV
	goto a9
eH:
	aK = int32(uint32(aJ) >> 4)
	goto eI
eJ:
	mr = *(*int32)(unsafe.Add(a, uint32(fR)))
	dq = mr
	goto eK
eL:
	mv = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = mv
	goto eM
eN:
	fV = 0
	goto eO
ba:
	m.StepsLeft = b - 1
	Fn5099(m, dn, 25371517, c)
	a = m.M
	b = m.StepsLeft
	my = m.G1
	if my == 1 {
		e = fL
		f = aJ
		g = fM
		h = dn
		i = fN
		j = fO
		k = fP
		l = fQ
		n = 19
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dr, ds, dt, du, dv, E, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, ad, Q, N, w, x, b2, F, b3, B, y, ae, S int32
	var z, dJ, dK, dL, dM, dN, dO, dP, g, dQ, dR, b4, G, L, dS, aI int32
	var dT, dU, aJ, dV, b5, dW, dX, bm, dY, dZ, b6, bn, b7, d0, d1, b8 int32
	var b9, aK, d2, d3, ca, bo, cb, d4, d5, cc, cd, d6, bp, ce, d7, cf int32
	var d8, d9, aL, cg, ch, ea, ci, af, aM, eb, aN, ec, ed, ee, ef, eg int32
	var T, eh, ei, ej, ek, el, em, aO, bq, br, bs, bt, cj, en, eo, ep int32
	var eq, er, es, et, ck, eu, ev, bu, ew, cl, ex, ey, cm, ez, eA, eB int32
	var eC, eD, eE, eF, U, eG, eH, eI, cn, co, eJ, bv, eK, aP, bw, bx int32
	var by, eL, cp, eM, eN, eO, eP, eQ, bz, eR, eS, eT, aQ, bA, bB, eU int32
	var eV, eW, eX, eY, eZ, e0, bC, e1, cq, e2, e3, bD, e4, cr, e5, e6 int32
	var cs, ct, e7, e8, e9, fa, fb, fc, bE, fd, fe, ff, fg, fh, ag, V int32
	var c, d, e, fi, aR, aS, aT, fj, cu, fk, fl, fm, fn, cv, R, fo int32
	var aU, fp, aV, cw, ah, cx, cy, aW, W, aX, fq, ai, fr, fs, ft, fu int32
	var fv, X, fw, fx, fy, fz, fA, fB, Y, aY, aZ, cz, cA, cB, fC, fD int32
	var fE, fF, fG, fH, fI, bF, fJ, fK, a0, cC, cD, fL, fM, fN, a1, aj int32
	var bG, fO, cE, cF, fP, fQ, O, fR, fS, cG, Z, bH, a2, bI, fT, cH int32
	var cI, cJ, cK, fU, cL, cM, cN, cO, cP, fV, cQ, fW, fX, cR, cS, cT int32
	var cU, cV, fY, fZ, f0, f1, f2, f3, aa, f4, f5, f6, cW, f7, f, f8 int32
	var a3, f9, ga, cX, a4, a5, gb, gc, gd, cY, ge, gf, cZ, c0, c1, a6 int32
	var gg, c2, c3, gh, c4, ak, a7, gi, gj, gk, gl, gm, gn, gp, gq, a8 int32
	var gr, gs, gt, gu, gv, gw, gx, gy, c5, c6, gz, gA, c7, gB, gC, gD int32
	var gE, gF, gG, c8, gH, gI, gJ, gK, gL, c9, gM, h, gN, gO, gP, da int32
	var db, C, dc, H, dd, D, ab, a9, A, gQ, bJ, de, gR, gS, gT, df int32
	var dg, al, ba, gU, am, gV, gW, gX, bK, gY, bL, dh, bM, di, dj, dk int32
	var bb, bN, gZ, g0, g1, dl, K, bO, g2, g3, g4, g5, dm, g6, bc, P int32
	var g7, g8, g9, bd, ha, bP, be, hb, dn, hc, hd, he, bf, hf, hg, hh int32
	var do, an, hi, hj, hk, bg, hl, hm, hn, bQ, ho, bh, bi, bj, hp, hq int32
	var hr, dp, hs, ht, dq, ao, ap, aq, ar, as, at, au, av, aw, hu, bk int32
	var hv, hw, bR, bS, bl, bT, bU, bV, bW, bX, bY, bZ, b0, b1, hx, ax int32
	var ay, ac, az, aA, aB, aC, aD, aE, aF, aG, aH, hy, hz, hA, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, hB, hC, hD, hE, hF int32
	var hG, I, hH, hI, hJ int32
	J = 0
	dr = m.G1
	if dr == 2 {
		goto o
	}
	ad = l0
	Q = l1
	N = l2
	w = J
	x = J
	b2 = J
	F = J
	b3 = J
	B = J
	y = J
	ae = J
	S = J
	z = J
p:
	dJ = m.G1
	if dJ == 2 {
		goto q
	}
	g = J
r:
	dQ = m.G1
	if dQ == 0 {
		goto s
	}
	G = b2
	L = b3
t:
	dS = m.G1
	if dS == 0 {
		goto u
	}
	aI = ad
v:
	dT = m.G1
	if dT == 0 {
		goto w
	}
	aJ = aI
x:
	dV = m.G1
	b5 = 0
	if base.B2i32(dV == b5)|base.B2i32(g == b5) != 0 {
		goto y
	}
	bm = ae
z:
	dY = m.G1
	if dY == 0 {
		goto A
	}
	b9 = aJ
	aK = bm
B:
	d2 = m.G1
	if d2 == 0 {
		goto C
	}
	af = b9
	aM = Q
D:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	bv = N
F:
	eK = m.G1
	if eK == 0 {
		bR = af
		bS = aM
		bl = bv
		bT = w
		bU = x
		bV = G
		bW = F
		bX = B
		bY = y
		bZ = aK
		b0 = S
		b1 = z
		goto d
	}
	aP = af
	bw = aM
	bx = bv
	by = aK
G:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	fh = m.G1
	if fh == 0 {
		goto J
	}
	ag = aP
	V = bw
	c = bx
	d = by
	e = S
e:
	fi = m.G1
	if fi == 0 {
		goto K
	}
	aS = ag
	aT = V
L:
	fj = m.G1
	if aT != 0 {
		goto M
	}
	cu = 1
N:
	if cu != 0 {
		goto O
	}
	R = aS
P:
	fo = m.G1
	if fo != 0 {
		goto Q
	}
	aU = R & 32768
R:
	fp = m.G1
	if fp == 0 {
		goto S
	}
	aW = R
	W = aU
	aX = G
T:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	f = F
V:
	f8 = m.G1
	if f8 == 0 {
		goto W
	}
	a3 = aW
X:
	f9 = m.G1
	if f9 == 0 {
		goto Y
	}
	a4 = a3
	a5 = aX
Z:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	cY = a4
ab:
	ge = m.G1
	if ge == 0 {
		goto ac
	}
	c0 = cY
ad:
	c1 = c0
	a6 = a5
ae:
	gg = m.G1
	if gg == 0 {
		goto af
	}
	ak = c1
	a7 = W
ag:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	h = B
ai:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
ak:
	gP = m.G1
	if gP == 0 {
		goto al
	}
	db = a7
	C = a6
	dc = y
	H = z
am:
	dd = ak
	D = db
	ab = w
	a9 = x
	A = dc
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = m.G1
	if gQ == 0 {
		goto ao
	}
	al = dd
	ba = a9
ap:
	gU = m.G1
	if gU == 0 {
		goto aq
	}
	am = ba
ar:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
	bK = al
at:
	gY = m.G1
	if gY == 0 {
		goto au
	}
	dj = bK
	dk = am
av:
	bb = dj
	bN = dk
aw:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(g == 9) != 0 {
		goto ax
	}
	dl = bb
ay:
	K = dl
	bO = bN
f:
	g2 = m.G1
	if g2 == 0 {
		goto az
	}
	bc = ab
	P = bO
aA:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 10) != 0 {
		goto aB
	}
	bd = bc
aC:
	ha = m.G1
	if ha == 0 {
		goto aD
	}
	be = bd
aE:
	hb = m.G1
	if be != 0 {
		goto aF
	}
	dn = 1
aG:
	if dn != 0 {
		goto aH
	}
aI:
	he = m.G1
	if he != 0 {
		goto aJ
	}
	bf = L + 8
aK:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(g == 12) != 0 {
		goto aL
	}
	do = bf
aM:
	an = do
aN:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(g == 13) != 0 {
		goto aO
	}
	bg = P
aP:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 14) != 0 {
		goto aQ
	}
	bQ = K
aR:
	ho = m.G1
	if ho == 0 {
		goto aS
	}
	bh = bQ
	bi = an
	bj = bg
g:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(g == 15) != 0 {
		goto aT
	}
	dp = bh
aU:
	hs = m.G1
	if hs == 0 {
		goto aV
	}
	dq = dp
aW:
	ao = dq
	ap = D
	aq = bi
	ar = bj
	as = C
	at = f
	au = h
	av = A
	aw = H
h:
	hu = m.G1
	if hu == 0 {
		goto aX
	}
	bk = ao
aY:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(g == 16) != 0 {
		goto aZ
	}
a0:
	bR = bk
	bS = ap
	bl = c
	bT = aq
	bU = ar
	bV = as
	bW = at
	bX = au
	bY = av
	bZ = d
	b0 = e
	b1 = aw
d:
	hx = m.G1
	if hx == 0 {
		goto a1
	}
	ax = bR
	ay = bS
	ac = bl
	az = bT
	aA = bU
	aB = bV
	aC = bW
	aD = bX
	aE = bY
	aF = bZ
	aG = b0
	aH = b1
b:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(g == 17) != 0 {
		goto a2
	}
a3:
	hA = m.G1
	if hA == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 52
	dv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dC = *(*int32)(unsafe.Add(a, uint32(E)+28))
	dD = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dE = *(*int32)(unsafe.Add(a, uint32(E)+36))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+40))
	dG = *(*int32)(unsafe.Add(a, uint32(E)+44))
	dH = *(*int32)(unsafe.Add(a, uint32(E)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dw
	Q = dI
	N = dx
	w = dz
	x = dy
	b2 = dA
	F = dC
	b3 = dB
	B = dD
	y = dE
	ae = dF
	S = dG
	z = dH
	goto p
a:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = v
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+48)) = u
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 52
	m.StepsLeft = b
	return 0
q:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	g = dP
	goto r
s:
	dR = m.G0
	b4 = dR - 16
	m.G0 = b4
	G = base.B2i32(2 <= uint32(ad))
	L = b4
	goto t
u:
	if G != 0 {
		aP = ad
		bw = Q
		bx = N
		by = ae
		goto G
	}
	aI = base.B2i32(ad == 0)
	goto v
w:
	if aI != 0 {
		b9 = aI
		aK = ae
		goto B
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Q)))
	aJ = dU
	goto x
y:
	m.StepsLeft = b - 1
	dW = Fn7699(m, aJ, 8, 25247948, 3409)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		i = aJ
		j = Q
		k = N
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = ae
		t = S
		u = z
		v = 0
		goto a
	}
	bm = dW
	goto z
A:
	dZ = m.G0
	b6 = 16
	bn = dZ - b6
	m.G0 = bn
	m.StepsLeft = b - 1
	b7 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b7
	d0 = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	m.StepsLeft = b - 1
	d1 = Fn10862(m, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = bn + b6
	b8 = base.B2i32(d1 != 0)
	ag = b8
	V = Q
	c = N
	d = bm
	e = base.B2i32(b8 == 0)
	goto e
C:
	d3 = m.G0
	ca = 16
	bo = d3 - ca
	m.G0 = bo
	m.StepsLeft = b - 1
	cb = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cb
	d4 = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	d5 = Fn10862(m, d4)
	a = m.M
	b = m.StepsLeft
	m.G0 = bo + ca
	cc = 0
	cd = base.B2i32(base.B2i32(d5 != 0) == cc)
	if cd == cc {
		goto a5
	}
	d6 = m.G0
	bp = d6 - 16
	m.G0 = bp
	m.StepsLeft = b - 1
	ce = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ce
	d7 = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	m.StepsLeft = b - 1
	cf = Fn10886(m, d7)
	a = m.M
	b = m.StepsLeft
	if cf != 0 {
		goto a6
	}
	aL = 0
a7:
	m.G0 = bp + 16
	cg = 0
	ch = base.B2i32(aL&1 == cg)
	if ch == cg {
		goto a8
	}
	m.StepsLeft = b - 1
	ea = Fn10035(m, aL)
	a = m.M
	b = m.StepsLeft
	ci = ea
a9:
	af = ci
	aM = ch
	goto D
a5:
	ag = cd
	V = Q
	c = N
	d = 0
	e = 1
	goto e
a6:
	d8 = *(*int32)(unsafe.Add(a, uint32(cf+8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+32)))
	aL = d9
	goto a7
a8:
	ci = aL<<8 | 14
	goto a9
E:
	aN = 0
	ec = m.G1
	if ec == 2 {
		goto ba
	}
	aO = N
	bq = af
	br = aN
	bs = aN
	bt = 2944
	cj = aN
bb:
	en = m.G1
	if en == 2 {
		goto bc
	}
	ck = aN
bd:
	eu = m.G1
	if eu == 0 {
		goto be
	}
	bu = cj
bf:
	ew = m.G1
	cl = 0
	if base.B2i32(ew == cl)|base.B2i32(ck == cl) != 0 {
		goto bg
	}
	cm = aO
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	co = 1
	eJ = m.G1
	if eJ == co {
		i = af
		j = aM
		k = N
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = aK
		t = S
		u = z
		v = co
		goto a
	}
	bv = cn
	goto F
ba:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(T)))
	ei = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+12))
	el = *(*int32)(unsafe.Add(a, uint32(T)+16))
	em = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aO = eh
	bq = ei
	br = ej
	bs = ek
	bt = el
	cj = em
	goto bb
bj:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aO
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = bu
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 24
	cn = 0
	goto i
bc:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ck = et
	goto bd
be:
	m.StepsLeft = b - 1
	ev = Fn5310(m)
	a = m.M
	b = m.StepsLeft
	bu = ev
	goto bf
bg:
	m.StepsLeft = b - 1
	ex = Fn4933(m, aO, bq, br, bs, bt, bu)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto bj
	}
	cm = ex
	goto bh
bi:
	cn = cm
	goto i
H:
	cp = 0
	eM = m.G1
	if eM == 2 {
		goto bk
	}
	aQ = aP
	bA = cp
	bB = 1
bl:
	eU = m.G1
	if eU == 2 {
		goto bm
	}
	bC = cp
bn:
	e1 = m.G1
	cq = 0
	if base.B2i32(e1 == cq)|base.B2i32(bC == cq) != 0 {
		goto bo
	}
	bD = aQ
bp:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(bC == 1) != 0 {
		goto bq
	}
br:
	e6 = m.G1
	if e6 == 0 {
		goto bs
	}
bt:
	fg = m.G1
	if fg == 1 {
		i = aP
		j = bw
		k = bx
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = by
		t = S
		u = z
		v = 2
		goto a
	}
	goto I
bk:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(bz)))
	eS = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	aQ = eR
	bA = eS
	bB = eT
	goto bl
j:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = ct
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = cs
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = bB
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	goto bt
bm:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bC = e0
	goto bn
bo:
	m.StepsLeft = b - 1
	e2 = Fn10881(m, aQ, bA, bB)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cs = aQ
		ct = 0
		goto j
	}
	bD = e2
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5273(m, bD)
	a = m.M
	b = m.StepsLeft
	cr = 1
	e5 = m.G1
	if e5 == cr {
		cs = bD
		ct = cr
		goto j
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if c == 0 {
		ax = ag
		ay = V
		ac = c
		az = w
		aA = x
		aB = G
		aC = F
		aD = B
		aE = y
		aF = d
		aG = e
		aH = z
		goto b
	}
	if c&3 != 0 {
		ax = ag
		ay = V
		ac = c
		az = w
		aA = x
		aB = G
		aC = F
		aD = B
		aE = y
		aF = d
		aG = e
		aH = z
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&2048 != 0 {
		ax = aR
		ay = V
		ac = c
		az = w
		aA = x
		aB = G
		aC = F
		aD = B
		aE = y
		aF = d
		aG = e
		aH = z
		goto b
	}
	aS = aR
	aT = base.B2i32(aR&16415 != 16389)
	goto L
M:
	cu = fj
	goto N
O:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(g == 3) != 0 {
		goto bu
	}
bv:
	fm = m.G1
	if fm != 0 {
		goto bw
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = fn
bx:
	R = cv
	goto P
bu:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = aS
		j = aT
		k = c
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 3
		goto a
	}
	goto bv
bw:
	cv = aS
	goto bx
Q:
	aU = aT
	goto R
S:
	if aU == 0 {
		goto by
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cw = base.B2i32(aV == 0)
	if aV == 0 {
		ao = R
		ap = aV
		aq = w
		ar = x
		as = cw
		at = F
		au = B
		av = y
		aw = z
		goto h
	}
	ah = aV
	cx = cw
bz:
	if 4 < uint32(ah) {
		goto k
	}
	if uint32(ah) <= 2 {
		goto k
	}
	cy = ah<<3 + 20
bA:
	aW = cy
	W = ah
	aX = cx
	goto T
by:
	if R&983040 == 0 {
		ao = R
		ap = aU
		aq = w
		ar = x
		as = G
		at = F
		au = B
		av = y
		aw = z
		goto h
	}
	ah = int32(uint32(R)>>16) & 15
	cx = G
	goto bz
k:
	cy = 40
	goto bA
U:
	ai = 0
	fr = m.G1
	if fr == 2 {
		goto bB
	}
	Y = ai
	aY = 8
	aZ = aW
	cz = ai
	cA = ai
	cB = ai
bC:
	fC = m.G1
	if fC == 2 {
		goto bD
	}
	bF = ai
bE:
	fJ = m.G1
	if fJ == 0 {
		goto bF
	}
	a1 = cz
	aj = cA
	bG = cB
bG:
	fO = m.G1
	cE = 0
	if base.B2i32(fO == cE)|base.B2i32(bF == cE) != 0 {
		goto bH
	}
	O = aZ
bI:
	fR = m.G1
	fS = m.G1
	if fS != 0 {
		goto bJ
	}
	cG = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if O&3 != 0 {
		bH = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if Z&31 != 26 {
		bH = Z
		goto c
	}
	if Z&127002 == 53274 {
		bH = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z & -131078
	cI = Z
	cJ = cG
	cK = aj
bK:
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	cL = cI
	cM = cJ
	cN = cK
	cO = base.B2i32(fU&64 == 0)
bL:
	if cO != 0 {
		goto bM
	}
	cP = 1
bN:
	if cP != 0 {
		goto bO
	}
bP:
	fX = m.G1
	if fX == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f7 = m.G1
	if f7 == 1 {
		i = aW
		j = W
		k = c
		l = w
		n = x
		o = aX
		p = F
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 4
		goto a
	}
	f = cW
	goto V
bB:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 24
	fv = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(X)))
	fx = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(X)+16))
	fA = *(*int32)(unsafe.Add(a, uint32(X)+20))
	fB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = fw
	aY = fB
	aZ = fx
	cz = fy
	cA = fz
	cB = fA
	goto bC
m:
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cV
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 4
	f3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cU
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = bG
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 24
	cW = 0
	goto l
bD:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bF = fI
	goto bE
bF:
	fK = m.G0
	a0 = fK - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	cC = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cC
	cD = 12
	fL = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL+cD)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM+328)))
	a1 = a0
	aj = fN
	bG = a0 + cD
	goto bG
bH:
	cF = 1
	m.StepsLeft = b - 1
	fP = Fn5662(m, aj, Y, aY, cF, aZ, bG)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == cF {
		cR = Y
		cS = aY
		cT = aZ
		cU = aj
		cV = 0
		goto m
	}
	O = fP
	goto bI
bJ:
	cL = Y
	cM = aY
	cN = aj
	cO = Y
	goto bL
c:
	a2 = int32(uint32(cG-12) >> 2)
	bI = 127
	fT = base.B2i32(uint32(a2) < uint32(bI))
	if uint32(a2) < uint32(bI) {
		goto bR
	}
	cH = bI
bS:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = cH<<19 | 1610612736
	cI = bH
	cJ = a2
	cK = fT
	goto bK
bR:
	cH = a2
	goto bS
bM:
	cP = fR
	goto bN
bO:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(bF == 1) != 0 {
		goto bT
	}
bU:
	goto bP
bT:
	m.StepsLeft = b - 1
	Fn5663(m, O)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fW = m.G1
	if fW == cQ {
		cR = cL
		cS = cM
		cT = O
		cU = cN
		cV = cQ
		goto m
	}
	goto bU
bQ:
	m.G0 = a1 + 16
	cW = O
	goto l
W:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	a3 = base.B2i32(uint32(W) < 5)
	goto X
Y:
	if a3 != 0 {
		c1 = a3
		a6 = aX
		goto ae
	}
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	if ga&16777216 != 0 {
		goto bV
	}
	cX = 27761744
bW:
	a4 = f + 16
	a5 = cX
	goto Z
bV:
	cX = 27761632
	goto bW
aa:
	m.StepsLeft = b - 1
	gc = Fn9448(m, a4, a5, W)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		i = a4
		j = W
		k = c
		l = w
		n = x
		o = a5
		p = f
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 5
		goto a
	}
	cY = gc
	goto ab
ac:
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	cZ = gf | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = cZ
	c0 = cZ
	goto ad
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	c3 = c2 & 32768
	if c3 == 0 {
		goto bX
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+28)))
	c4 = gh
bY:
	ak = c4 << 1
	a7 = c3
	goto ag
bX:
	c4 = int32(uint32(c2)>>16) & 15
	goto bY
ah:
	gj = m.G1
	if gj == 2 {
		goto bZ
	}
	a8 = ak
b0:
	gr = m.G1
	gs = m.G1
	if gs == 2 {
		goto b1
	}
	c5 = 0
b2:
	if base.B2i32(gr == 0)|base.B2i32(c5 == 0) != 0 {
		goto b3
	}
	c7 = a8
b4:
	gB = m.G1
	if gB == 0 {
		goto b5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gM = m.G1
	if gM == 1 {
		i = ak
		j = a7
		k = c
		l = w
		n = x
		o = a6
		p = f
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 6
		goto a
	}
	h = c9
	goto ai
bZ:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	a8 = gq
	goto b0
b6:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = c6
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + c8
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = a8
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + c8
	c9 = 0
	goto n
b1:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	c5 = gy
	goto b2
b3:
	c6 = 0
	m.StepsLeft = b - 1
	gz = Fn4026(m, c6, a8)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto b6
	}
	c7 = gz
	goto b4
b5:
	c9 = c7
	goto n
aj:
	m.StepsLeft = b - 1
	Fn6021(m, c, 3076, h)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		i = ak
		j = a7
		k = c
		l = w
		n = x
		o = a6
		p = f
		q = h
		r = y
		s = d
		t = e
		u = z
		v = 7
		goto a
	}
	goto ak
al:
	da = 0
	db = da
	C = h + 12
	dc = da
	H = h + 20
	goto am
ao:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if bJ&8192 == 0 {
		goto b7
	}
	gT = base.B2i32(int32(uint32(bJ)>>15)&127 <= A)
	if int32(uint32(bJ)>>15)&127 <= A {
		bh = gT
		bi = ab
		bj = a9
		goto g
	}
	df = C
b8:
	dg = *(*int32)(unsafe.Add(a, uint32(df+D)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = dg
	al = dg
	ba = base.B2i32(d == 0)
	goto ap
b7:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	gR = base.B2i32(de <= A)
	if de <= A {
		bh = gR
		bi = ab
		bj = a9
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(H)))
	df = gS
	goto b8
aq:
	if ba != 0 {
		bb = al
		bN = ba
		goto aw
	}
	am = L + 12
	goto ar
as:
	m.StepsLeft = b - 1
	gW = Fn6050(m, d, al, am)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		i = al
		j = D
		k = c
		l = ab
		n = am
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 8
		goto a
	}
	bK = gW
	goto at
au:
	if bK != 0 {
		goto b9
	}
	bM = am
ca:
	di = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if e != 0 {
		K = di
		bO = bM
		goto f
	}
	dj = di
	dk = bM
	goto av
b9:
	bL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dh = base.B2i32(bL != 10)
	if bL != 10 {
		K = bL
		bO = dh
		goto f
	}
	bM = dh
	goto ca
ax:
	m.StepsLeft = b - 1
	g0 = Fn11114(m, bb)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		i = bb
		j = D
		k = c
		l = ab
		n = bN
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 9
		goto a
	}
	dl = g0
	goto ay
az:
	g3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if g4&32 != 0 {
		goto cb
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	dm = g5
cc:
	g6 = *(*int32)(unsafe.Add(a, uint32(dm+D+4)))
	bc = g3
	P = g6
	goto aA
cb:
	dm = C
	goto cc
aB:
	m.StepsLeft = b - 1
	g8 = Fn6050(m, f, bc, 0)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		i = K
		j = D
		k = c
		l = bc
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 10
		goto a
	}
	bd = g8
	goto aC
aD:
	if bd != 0 {
		an = bd
		goto aN
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if bP&2048 != 0 {
		ax = K
		ay = D
		ac = c
		az = bP
		aA = P
		aB = C
		aC = f
		aD = h
		aE = A
		aF = d
		aG = e
		aH = H
		goto b
	}
	be = base.B2i32(bP&16415 != 16389)
	goto aE
aF:
	dn = hb
	goto aG
aH:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(g == 11) != 0 {
		goto cd
	}
ce:
	goto aI
cd:
	m.StepsLeft = b - 1
	Fn9598(m, c)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		i = K
		j = D
		k = c
		l = be
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 11
		goto a
	}
	goto ce
aJ:
	bf = be
	goto aK
aL:
	m.StepsLeft = b - 1
	hg = Fn6058(m, c, bf, 0)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		i = K
		j = D
		k = c
		l = bf
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 12
		goto a
	}
	do = hg
	goto aM
aO:
	m.StepsLeft = b - 1
	hj = Fn6067(m, c, K, P)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		i = K
		j = D
		k = c
		l = an
		n = P
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 13
		goto a
	}
	bg = hj
	goto aP
aQ:
	m.StepsLeft = b - 1
	hm = Fn6067(m, f, K, 2)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		i = K
		j = D
		k = c
		l = an
		n = bg
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 14
		goto a
	}
	bQ = hm
	goto aR
aS:
	dd = bQ
	D = D + 8
	ab = an
	a9 = bg
	A = A + 2
	goto an
aT:
	m.StepsLeft = b - 1
	hq = Fn4096(m, h)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		i = bh
		j = D
		k = c
		l = bi
		n = bj
		o = C
		p = f
		q = h
		r = A
		s = d
		t = e
		u = H
		v = 15
		goto a
	}
	dp = hq
	goto aU
aV:
	ht = *(*int32)(unsafe.Add(a, uint32(c)))
	dq = ht
	goto aW
aX:
	if ao&-33521664 != 32768 {
		bR = ao
		bS = ap
		bl = c
		bT = aq
		bU = ar
		bV = as
		bW = at
		bX = au
		bY = av
		bZ = d
		b0 = e
		b1 = aw
		goto d
	}
	bk = c + 16
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn9502(m, bk)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		i = bk
		j = ap
		k = c
		l = aq
		n = ar
		o = as
		p = at
		q = au
		r = av
		s = d
		t = e
		u = aw
		v = 16
		goto a
	}
	goto a0
a1:
	m.G0 = L + 16
	m.StepsLeft = b
	return bl
a2:
	m.StepsLeft = b - 1
	Fn5243(m, ac)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		i = ax
		j = ay
		k = ac
		l = az
		n = aA
		o = aB
		p = aC
		q = aD
		r = aE
		s = aF
		t = aG
		u = aH
		v = 17
		goto a
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ei, ej, ek, el, em, A, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, f, ak, d, e, cK, J, K, cL, al, z, ex, ey, ez, eA, eB int32
	var eC, eD, i, eE, cM, cN, c, L, eF, cO, eG, eH, eI, eJ, eK, eL int32
	var eM, am, eN, eO, eP, eQ, eR, eS, eT, eU, cP, eV, eW, cQ, eX, eY int32
	var eZ, e0, e1, e2, cR, e3, e4, e5, e6, e7, cS, e8, an, e9, cT, fa int32
	var fb, fc, fd, fe, cU, ff, fg, ao, cV, fh, fi, fj, fk, fl, fm, fn int32
	var cW, fo, fp, ap, fq, fr, aq, fs, cX, cY, ft, fu, cZ, fv, c0, c1 int32
	var fw, fx, fy, fz, fA, fB, c2, fC, fD, fE, c3, c4, fF, h, fG, Q int32
	var fH, fI, c5, c6, a6, R, ar, fJ, aa, c7, a7, a8, a9, fK, fL, fM int32
	var c8, c9, fN, ba, fO, da, D, as, j, fP, fQ, fR, ab, fS, S, db int32
	var dc, bb, y, fT, fU, bc, dd, de, fV, fW, bd, N, x, fX, df, fY int32
	var fZ, f0, ac, f1, f2, dg, dh, be, at, O, f3, au, bf, bg, f4, f5 int32
	var f6, di, f7, f8, dj, av, P, f9, ga, gb, aw, gc, gd, dk, dl, dm int32
	var dn, B, E, ge, ax, gf, gg, gh, ay, gi, gj, gk, az, gl, gm, gn int32
	var G, gp, do, bh, gq, dp, gr, gs, gt, gu, gv, gw, gx, H, gy, gz int32
	var gA, gB, gC, gD, gE, bi, gF, bj, gG, gH, dq, dr, ds, bk, gI, dt int32
	var gJ, gK, gL, du, gM, gN, dv, gO, gP, gQ, gR, gS, dw, gT, gU, gV int32
	var gW, gX, dx, gY, bl, gZ, g0, T, g1, dy, g2, g3, g4, g5, g6, g7 int32
	var g8, aA, g9, ha, hb, hc, hd, he, hf, aB, hg, dz, hh, dA, hi, hj int32
	var aC, hk, dB, dC, hl, hm, bm, hn, dD, ho, hp, hq, bn, hr, hs, ht int32
	var bo, bp, hu, hv, hw, hx, hy, dE, hz, hA, hB, hC, hD, hE, hF, hG int32
	var aD, hH, hI, hJ, hK, hL, aE, hM, hN, hO, hP, aF, bq, dF, br, hQ int32
	var hR, hS, hT, hU, hV, hW, aG, hX, hY, aH, hZ, dG, bs, U, V, W int32
	var h0, F, h1, dH, dI, aI, ad, aJ, bt, h2, aK, bu, bv, h3, dJ, h4 int32
	var h5, bw, h6, dK, h7, aL, h8, bx, dL, dM, by, dN, dO, dP, h9, dQ int32
	var bz, bA, bB, ia, ib, aM, ic, dR, id, ie, ae, aN, aO, aP, ig, ih int32
	var ii, bC, bD, bE, bF, bG, ij, ik, il, im, in, io, aQ, ip, iq, ir int32
	var dS, is, bH, it, bI, bJ, dT, aR, aS, iu, bK, iv, iw, ix, iy, iz int32
	var X, iA, iB, iC, iD, iE, iF, bL, bM, bN, aT, dU, dV, iG, iH, iI int32
	var iJ, iK, iL, iM, dW, iN, iO, bO, dX, bP, bQ, iP, dY, iQ, iR, dZ int32
	var iS, iT, iU, iV, iW, iX, iY, Y, iZ, i0, i1, d0, i2, d1, bR, aU int32
	var bS, bT, bU, i3, Z, af, ag, ah, ai, aj, i4, i5, i6, d2, bV, bW int32
	var bX, bY, bZ, i7, i8, aV, i9, ja, jb, b0, aW, aX, aY, aZ, a0, jc int32
	var jd, a1, je, jf, jg, a2, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var jh, ji, jj, d3, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, jk, jl int32
	var a3, jm, jn, jo, d4, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, jp int32
	var jq, a4, jr, js, jt, d5, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var ju, jv, a5, jw, jx, jy, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, jz, jA, cF, jB, jC, jD, k, l, n, o, p, q, r, s, t int32
	var u, v, jE, jF, jG, jH, jI, jJ, C, jK, jL, jM int32
	var jN, g, cG, cH, cI, cJ, eh, w int64
	I = 0
	ei = m.G1
	if ei == 2 {
		goto p
	}
	f = l0
	ak = l1
	g = l2
	d = l3
	e = l4
	cK = I
	J = I
	K = I
	cL = I
	al = I
	z = I
q:
	ex = m.G1
	if ex == 2 {
		goto r
	}
	i = I
s:
	eE = m.G1
	if eE == 0 {
		goto t
	}
	c = cK
	L = cL
u:
	eF = m.G1
	cO = 0
	if base.B2i32(eF == cO)|base.B2i32(i == cO) != 0 {
		goto v
	}
	an = ak
w:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	h = al
y:
	fG = m.G1
	if fG != 0 {
		goto z
	}
	Q = base.B2i32(f == 0)
A:
	fH = m.G1
	if fH == 0 {
		goto B
	}
	a6 = Q
	R = K
	ar = L
C:
	fJ = m.G1
	if fJ == 0 {
		goto D
	}
	a8 = a6
	a9 = J
E:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
G:
	fM = m.G1
	if fM == 0 {
		goto H
	}
	c8 = a8
	c9 = a9
I:
	fN = m.G1
	if fN == 0 {
		goto J
	}
	D = c8
	as = c9
	j = ar
K:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	ab = as
M:
	fS = m.G1
	if fS == 0 {
		goto N
	}
	bb = ab
	y = R
O:
	fT = m.G1
	if fT == 0 {
		goto P
	}
	N = bb
	x = z
Q:
	fX = m.G1
	df = 0
	if x&base.B2i32(fX == df) == df {
		goto R
	}
	dn = f
	B = D
	E = N
S:
	ge = m.G1
	if ge == 0 {
		goto T
	}
	ax = dn
U:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(i == 7) != 0 {
		goto V
	}
	ay = ax
W:
	gi = m.G1
	if gi == 0 {
		goto X
	}
	az = ay
Y:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(i == 8) != 0 {
		goto Z
	}
	G = y
aa:
	gp = m.G1
	if gp == 0 {
		goto ab
	}
	bh = az
ac:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(i == 9) != 0 {
		goto ad
	}
	bl = bh
ae:
	gZ = m.G1
	if gZ == 0 {
		goto af
	}
	T = bl
ag:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 10) != 0 {
		goto ah
	}
ai:
	hF = m.G1
	if hF == 0 {
		goto aj
	}
ak:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(i == 11) != 0 {
		goto al
	}
	bH = T
am:
	it = m.G1
	if it == 0 {
		goto an
	}
	aR = bH
	aS = B
ao:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(i == 12) != 0 {
		goto ap
	}
	d1 = aS
aq:
	bR = aR
	aU = d1
	bS = E
	bT = G
	bU = x
g:
	i3 = m.G1
	if i3 == 0 {
		goto ar
	}
	Z = bR
	af = aU
	ag = bS
	ah = bT
	ai = j
	aj = bU
b:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(i == 13) != 0 {
		goto as
	}
at:
	i6 = m.G1
	if i6 == 0 {
		goto au
	}
	d2 = Z
	bV = af
	bW = ag
	bX = ah
	bY = ai
	bZ = aj
av:
	i7 = m.G1
	if i7 == 0 {
		goto aw
	}
	aV = d2
ax:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(i == 14) != 0 {
		goto ay
	}
az:
	jb = m.G1
	if jb == 0 {
		goto aA
	}
	b0 = aV
	aW = bV
	aX = bW
	aY = bX
	aZ = bY
	a0 = bZ
h:
	jc = m.G1
	if jc == 0 {
		goto aB
	}
	a1 = b0
aC:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(i == 15) != 0 {
		goto aD
	}
aE:
	jg = m.G1
	if jg == 0 {
		goto aF
	}
	a2 = a1
	b1 = aW
	cG = g
	b2 = d
	b3 = e
	b4 = c
	b5 = i
	b6 = aX
	b7 = aY
	b8 = aZ
	b9 = h
	ca = a0
aG:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(b5 == 16) != 0 {
		goto aH
	}
aI:
	jj = m.G1
	if jj == 0 {
		goto aJ
	}
	d3 = a2
	cb = b1
	cH = cG
	cc = b2
	cd = b3
	ce = b4
	cf = b5
	cg = b6
	ch = b7
	ci = b8
	cj = b9
	ck = ca
aK:
	jk = m.G1
	if jk == 0 {
		goto aL
	}
	a3 = d3
aM:
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(cf == 17) != 0 {
		goto aN
	}
aO:
	jo = m.G1
	if jo == 0 {
		goto aP
	}
	d4 = a3
	cl = cb
	cI = cH
	cm = cc
	cn = cd
	co = ce
	cp = cf
	cq = cg
	cr = ch
	cs = ci
	ct = cj
	cu = ck
aQ:
	jp = m.G1
	if jp == 0 {
		goto aR
	}
	a4 = d4
aS:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(cp == 18) != 0 {
		goto aT
	}
aU:
	jt = m.G1
	if jt == 0 {
		goto aV
	}
	d5 = a4
	cv = cl
	cJ = cI
	cw = cm
	cx = cn
	cy = co
	cz = cp
	cA = cq
	cB = cr
	cC = cs
	cD = ct
	cE = cu
aW:
	ju = m.G1
	if ju == 0 {
		goto aX
	}
	a5 = d5
aY:
	jw = m.G1
	if base.B2i32(jw == 0)|base.B2i32(cz == 19) != 0 {
		goto aZ
	}
a0:
	jy = m.G1
	if jy == 0 {
		goto a1
	}
	d6 = a5
	d7 = cv
	eh = cJ
	d8 = cw
	d9 = cx
	ea = cy
	eb = cz
	ec = cA
	ed = cB
	ee = cC
	ef = cD
	eg = cE
a2:
	jz = m.G1
	if jz == 0 {
		goto a3
	}
	cF = d6
a4:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(eb == 20) != 0 {
		goto a5
	}
a6:
	jD = m.G1
	if jD == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 48
	em = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	jN = *(*int64)(unsafe.Add(a, uint32(A)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(A)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(A)+24))
	er = *(*int32)(unsafe.Add(a, uint32(A)+28))
	es = *(*int32)(unsafe.Add(a, uint32(A)+32))
	et = *(*int32)(unsafe.Add(a, uint32(A)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(A)+40))
	ev = *(*int32)(unsafe.Add(a, uint32(A)+44))
	ew = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f = en
	ak = ew
	g = jN
	d = eo
	e = ep
	cK = eq
	J = er
	K = es
	cL = et
	al = eu
	z = ev
	goto q
a:
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = v
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI + 4
	jJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = u
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 48
	m.StepsLeft = b
	return 0
r:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	i = eD
	goto s
t:
	cM = m.G0
	cN = cM - 48
	m.G0 = cN
	c = cN
	L = cM
	goto u
v:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	am = ak
a9:
	eN = m.G1
	eO = m.G1
	if eO == 2 {
		goto ba
	}
	cP = 0
bb:
	if base.B2i32(eN == 0)|base.B2i32(cP == 0) != 0 {
		goto bc
	}
	cQ = am
bd:
	eX = m.G1
	if eX == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e8 = m.G1
	if e8 == 1 {
		k = f
		l = ak
		w = g
		n = d
		o = e
		p = c
		q = J
		r = K
		s = L
		t = al
		u = z
		v = 0
		goto a
	}
	an = cS
	goto w
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	am = eM
	goto a9
bf:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = 0
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cR = 4
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + cR
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = am
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + cR
	cS = 0
	goto i
ba:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	cP = eU
	goto bb
bc:
	m.StepsLeft = b - 1
	eV = Fn7699(m, am, 11, 25314182, 3441)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		goto bf
	}
	cQ = eV
	goto bd
be:
	cS = cQ
	goto i
x:
	cT = 0
	fa = m.G1
	if fa == 2 {
		goto bg
	}
	ao = an
	cV = cT
bh:
	fh = m.G1
	if fh == 2 {
		goto bi
	}
	cW = cT
bj:
	fo = m.G1
	if fo == 0 {
		goto bk
	}
	ap = cV
bl:
	fq = m.G1
	if fq == 0 {
		goto bm
	}
	aq = ao
bn:
	fs = m.G1
	cX = 0
	if base.B2i32(fs == cX)|base.B2i32(cW == cX) != 0 {
		goto bo
	}
bp:
	fu = m.G1
	if fu == 0 {
		goto bq
	}
	cZ = aq
br:
	fv = m.G1
	if fv == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c4 = 1
	fF = m.G1
	if fF == c4 {
		k = f
		l = an
		w = g
		n = d
		o = e
		p = c
		q = J
		r = K
		s = L
		t = al
		u = z
		v = c4
		goto a
	}
	h = c3
	goto y
bg:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 8
	fe = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(cU)))
	fg = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	ao = ff
	cV = fg
	goto bh
bt:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cY
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aq
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = ap
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 8
	c3 = 0
	goto j
bi:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	cW = fn
	goto bj
bk:
	fp = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	ap = fp
	goto bl
bm:
	if ap != 0 {
		cZ = ao
		goto br
	}
	fr = *(*int32)(unsafe.Add(a, _consts[25]))
	aq = fr
	goto bn
bo:
	cY = 0
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25238697, cY)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		goto bt
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	c0 = *(*int32)(unsafe.Add(a, uint32(ap - -64)))
	if c0 != 0 {
		goto bu
	}
	c1 = cZ
bv:
	c3 = c1
	goto j
bu:
	c1 = c0
	goto bv
z:
	Q = an
	goto A
B:
	if Q != 0 {
		Z = f
		af = Q
		ag = J
		ah = K
		ai = L
		aj = z
		goto b
	}
	if f&3 != 0 {
		Z = f
		af = Q
		ag = J
		ah = K
		ai = L
		aj = z
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	if fI&31 != 12 {
		Z = f
		af = Q
		ag = J
		ah = K
		ai = L
		aj = z
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c6 = c5 & -2
	a6 = c6
	R = c5
	ar = c6
	goto C
D:
	aa = a6
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = base.B2i32(aa == 27762592)
	if aa == 27762592 {
		c8 = aa
		c9 = c7
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if a7 != 0 {
		aa = a7
		goto bw
	}
	a8 = a7
	a9 = c7
	goto E
F:
	m.StepsLeft = b - 1
	Fn5139(m, ar, 27762592)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		k = f
		l = a8
		w = g
		n = d
		o = e
		p = c
		q = a9
		r = R
		s = ar
		t = h
		u = z
		v = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ba = f + 20
	if R&1 != 0 {
		goto bx
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ba)))
	da = fO
by:
	D = da
	as = c + 32
	j = ba
	goto K
bx:
	da = ba
	goto by
L:
	m.StepsLeft = b - 1
	fQ = Fn6674(m, D, c, as)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		k = f
		l = D
		w = g
		n = d
		o = e
		p = c
		q = as
		r = R
		s = j
		t = h
		u = z
		v = 3
		goto a
	}
	ab = fQ
	goto M
N:
	if ab == 0 {
		d2 = f
		bV = D
		bW = ab
		bX = R
		bY = j
		bZ = z
		goto av
	}
	S = d + e
	if uint32(S) < uint32(d) {
		b0 = f
		aW = D
		aX = ab
		aY = S
		aZ = j
		a0 = z
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(D+4)))
	dc = base.B2i32(uint32(db) < uint32(S))
	if uint32(db) < uint32(S) {
		b0 = f
		aW = D
		aX = dc
		aY = S
		aZ = j
		a0 = z
		goto h
	}
	bb = dc
	y = S
	goto O
P:
	if e == 0 {
		goto bz
	}
	fU = m.G0
	bc = fU - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	dd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(dd+28)))
	fV = *(*int32)(unsafe.Add(a, uint32(de+248)))
	if fV == 0 {
		goto bA
	}
	bd = 2
bB:
	m.G0 = bc + 16
	N = bd
	x = base.B2i32(bd == 2)
	goto Q
bz:
	bR = f
	aU = 1
	bS = bb
	bT = y
	bU = z
	goto g
bA:
	fW = *(*int32)(unsafe.Add(a, uint32(de+244)))
	bd = fW
	goto bB
R:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(i == 4) != 0 {
		goto bC
	}
	ac = D
bD:
	f1 = m.G1
	if f1 == 0 {
		goto bE
	}
	be = f
	at = ac
	O = N
bF:
	f3 = m.G1
	if f3 == 0 {
		goto bG
	}
	bg = be
bH:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(i == 5) != 0 {
		goto bI
	}
bJ:
	f6 = m.G1
	if f6 == 0 {
		goto bK
	}
	di = bg
bL:
	f7 = m.G1
	if f7 == 0 {
		goto bM
	}
	av = di
	P = at
bN:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(i == 6) != 0 {
		goto bO
	}
	aw = av
bP:
	gc = m.G1
	if gc == 0 {
		goto bQ
	}
	dm = aw
bR:
	dn = dm
	B = P
	E = O
	goto S
bC:
	m.StepsLeft = b - 1
	fZ = Fn9247(m, N, h, g, f, d, e)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		k = f
		l = D
		w = g
		n = d
		o = e
		p = c
		q = N
		r = y
		s = j
		t = h
		u = x
		v = 4
		goto a
	}
	ac = fZ
	goto bD
bE:
	if ac != 10 {
		bR = f
		aU = ac
		bS = N
		bT = y
		bU = x
		goto g
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f2&31 != 12 {
		a2 = f
		b1 = ac
		cG = g
		b2 = d
		b3 = e
		b4 = c
		b5 = i
		b6 = N
		b7 = y
		b8 = j
		b9 = h
		ca = x
		goto aG
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dh = dg & -2
	be = dh
	at = dg
	O = dh
	goto bF
bG:
	au = be
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au == 27762592 {
		di = au
		goto bL
	}
	bf = *(*int32)(unsafe.Add(a, uint32(au+52)))
	if bf != 0 {
		au = bf
		goto bS
	}
	bg = bf
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5139(m, O, 27762592)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		k = bg
		l = at
		w = g
		n = d
		o = e
		p = c
		q = O
		r = y
		s = j
		t = h
		u = x
		v = 5
		goto a
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	if at&1 != 0 {
		goto bT
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(j)))
	dj = f8
bU:
	av = c + 32
	P = dj
	goto bN
bT:
	dj = j
	goto bU
bO:
	m.StepsLeft = b - 1
	ga = Fn6674(m, P, c, av)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		k = av
		l = P
		w = g
		n = d
		o = e
		p = c
		q = O
		r = y
		s = j
		t = h
		u = x
		v = 6
		goto a
	}
	aw = ga
	goto bP
bQ:
	gd = base.B2i32(aw == 0)
	if aw == 0 {
		d3 = gd
		cb = P
		cH = g
		cc = d
		cd = e
		ce = c
		cf = i
		cg = O
		ch = y
		ci = j
		cj = h
		ck = x
		goto aK
	}
	dk = *(*int32)(unsafe.Add(a, uint32(P+4)))
	dl = base.B2i32(uint32(dk) < uint32(y))
	if uint32(dk) < uint32(y) {
		d4 = dl
		cl = P
		cI = g
		cm = d
		cn = e
		co = c
		cp = i
		cq = O
		cr = y
		cs = j
		ct = h
		cu = x
		goto aQ
	}
	dm = dl
	goto bR
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ax = c + 28
	goto U
V:
	m.StepsLeft = b - 1
	gg = Fn6674(m, B, c, ax)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		k = ax
		l = B
		w = g
		n = d
		o = e
		p = c
		q = E
		r = y
		s = j
		t = h
		u = x
		v = 7
		goto a
	}
	ay = gg
	goto W
X:
	gj = base.B2i32(ay == 0)
	if ay == 0 {
		d5 = gj
		cv = B
		cJ = g
		cw = d
		cx = e
		cy = c
		cz = i
		cA = E
		cB = y
		cC = j
		cD = h
		cE = x
		goto aW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	az = gk
	goto Y
Z:
	m.StepsLeft = b - 1
	gm = Fn6361(m, h)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		k = az
		l = B
		w = g
		n = d
		o = e
		p = c
		q = E
		r = y
		s = j
		t = h
		u = x
		v = 8
		goto a
	}
	G = gm
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	do = az + d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	bh = do
	goto ac
ad:
	dp = 0
	gr = m.G1
	if gr == 2 {
		goto bV
	}
	H = h
bW:
	gy = m.G1
	if gy == 2 {
		goto bX
	}
	bi = dp
bY:
	gF = m.G1
	if gF != 0 {
		goto bZ
	}
	bj = base.B2i32(H == 0)
b0:
	gG = m.G1
	gH = m.G1
	if gH != 0 {
		goto b1
	}
	if bj != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if dq&2048 != 0 {
		goto c
	}
	dr = base.B2i32(dq&16415 != 16389)
b2:
	if dr != 0 {
		goto b3
	}
	ds = 1
b4:
	bk = 0
	gI = m.G1
	if base.B2i32(gI == bk)|base.B2i32(bi == bk) != 0 {
		goto b5
	}
	dt = bk
b6:
	if dt != 0 {
		goto b7
	}
b8:
	gK = m.G1
	if gK == 0 {
		goto b9
	}
c:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(bi == 1) != 0 {
		goto ca
	}
cb:
	gN = m.G1
	if gN == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gY = m.G1
	if gY == 1 {
		k = bh
		l = B
		w = g
		n = d
		o = e
		p = c
		q = E
		r = G
		s = j
		t = h
		u = x
		v = 9
		goto a
	}
	bl = dx
	goto ae
bV:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	H = gx
	goto bW
l:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = dv
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	dw = 4
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + dw
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = H
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + dw
	dx = 0
	goto k
bX:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	bi = gE
	goto bY
bZ:
	bj = dp
	goto b0
b1:
	dr = bj
	goto b2
b3:
	ds = gG
	goto b4
b5:
	dt = ds
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn9598(m, H)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		dv = 0
		goto l
	}
	goto b8
b9:
	dx = H
	goto k
ca:
	m.StepsLeft = b - 1
	Fn5243(m, H)
	a = m.M
	b = m.StepsLeft
	du = 1
	gM = m.G1
	if gM == du {
		dv = du
		goto l
	}
	goto cb
cc:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	g0 = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	T = g0
	goto ag
ah:
	dy = 0
	g2 = m.G1
	if g2 == 2 {
		goto cd
	}
	aA = T
ce:
	g9 = m.G1
	if g9 == 2 {
		goto cf
	}
	aB = dy
cg:
	hg = m.G1
	if hg != 0 {
		goto ch
	}
	dz = base.B2i32(aA == 0)
ci:
	hh = m.G1
	if hh == 0 {
		goto cj
	}
	aC = aA
ck:
	hk = m.G1
	dB = 0
	if base.B2i32(hk == dB)|base.B2i32(aB == dB) != 0 {
		goto cl
	}
cm:
	hm = m.G1
	if hm == 0 {
		goto cn
	}
	bm = aC
co:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(aB == 1) != 0 {
		goto cp
	}
cq:
	hp = m.G1
	if hp == 0 {
		goto cr
	}
	bn = bm
cs:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aB == 2) != 0 {
		goto ct
	}
cu:
	ht = m.G1
	if ht == 0 {
		goto cv
	}
m:
	hE = m.G1
	if hE == 1 {
		k = T
		l = B
		w = g
		n = d
		o = e
		p = c
		q = E
		r = G
		s = j
		t = h
		u = x
		v = 10
		goto a
	}
	goto ai
cd:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 4
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	aA = g8
	goto ce
d:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bp
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dE = 4
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + dE
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bo
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + dE
	goto m
cf:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aB = hf
	goto cg
ch:
	dz = dy
	goto ci
cj:
	if dz != 0 {
		hj = *(*int32)(unsafe.Add(a, _consts[25]))
		aC = hj
		goto ck
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	hi = base.B2i32(dA < 0)
	if dA < 0 {
		bm = hi
		goto co
	}
	goto m
cl:
	dC = 0
	m.StepsLeft = b - 1
	Fn5099(m, aC, 25238697, dC)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		bo = aC
		bp = dC
		goto d
	}
	goto cm
cn:
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn10227(m)
	a = m.M
	b = m.StepsLeft
	dD = 1
	ho = m.G1
	if ho == dD {
		bo = bm
		bp = dD
		goto d
	}
	goto cq
cr:
	hq = *(*int32)(unsafe.Add(a, _consts[25]))
	bn = hq
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5099(m, bn, 27762368, 0)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		bo = bn
		bp = 2
		goto d
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 3363
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	goto ak
al:
	aD = 0
	hH = m.G1
	if hH == 2 {
		goto cw
	}
	aF = B
	bq = aD
	dF = aD
	br = aD
cx:
	hQ = m.G1
	if hQ == 2 {
		goto cy
	}
	aG = aD
cz:
	hX = m.G1
	if hX == 0 {
		goto cA
	}
	aH = dF
cB:
	hZ = m.G1
	if aH != 0 {
		goto cC
	}
	dG = 1
cD:
	if dG != 0 {
		goto cE
	}
	by = aF
	dN = bq
	dO = aH
	dP = br
cF:
	h9 = m.G1
	if h9 == 0 {
		goto cG
	}
	dQ = by
	bz = dN
	bA = dO
	bB = dP
cH:
	ia = m.G1
	if ia == 0 {
		goto cI
	}
	aM = dQ
cJ:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(aG == 1) != 0 {
		goto cK
	}
cL:
	ie = m.G1
	if ie == 0 {
		goto cM
	}
	ae = aM
	aN = bz
	aO = bA
	aP = bB
e:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(aG == 2) != 0 {
		goto cN
	}
cO:
	ii = m.G1
	if ii == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	is = m.G1
	if is == 1 {
		k = T
		l = B
		w = g
		n = d
		o = e
		p = c
		q = E
		r = G
		s = j
		t = h
		u = x
		v = 11
		goto a
	}
	bH = dS
	goto am
cw:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aE)))
	hN = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = hM
	bq = hP
	dF = hN
	br = hO
	goto cx
f:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = bG
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bD
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	dS = 0
	goto n
cy:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	aG = hW
	goto cz
cA:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(aF+9))))
	aH = base.B2i32(hY&2 == 0)
	goto cB
cC:
	dG = hZ
	goto cD
cE:
	bs = aF
	U = bq
	V = aH
	W = br
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = m.G1
	if h0 == 0 {
		goto cR
	}
	aI = bs
	ad = U
	aJ = V
	bt = W
cS:
	h2 = m.G1
	if h2 == 0 {
		goto cT
	}
	bv = bt
cU:
	h3 = m.G1
	dJ = 0
	if base.B2i32(h3 == dJ)|base.B2i32(aG == dJ) != 0 {
		goto cV
	}
cW:
	h5 = m.G1
	if h5 == 0 {
		goto cX
	}
	bw = bv
cY:
	h6 = m.G1
	if h6 == 0 {
		goto cZ
	}
	dL = aI
	dM = aJ
c0:
	by = dL
	dN = ad
	dO = dM
	dP = bw
	goto cF
cR:
	F = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	if F == 2 {
		dQ = F
		bz = U
		bA = V
		bB = W
		goto cH
	}
	if F == 0 {
		ae = F
		aN = U
		aO = V
		aP = W
		goto e
	}
	if F&3 != 0 {
		ae = F
		aN = U
		aO = V
		aP = W
		goto e
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if h1&31 != 12 {
		ae = F
		aN = U
		aO = V
		aP = W
		goto e
	}
	dH = *(*int32)(unsafe.Add(a, uint32(F+16)))
	dI = dH & -2
	aI = F
	ad = dH
	aJ = dI
	bt = dI
	goto cS
cT:
	aK = bt
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK == 27762592 {
		bw = aK
		goto cY
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aK+52)))
	if bu != 0 {
		aK = bu
		goto c1
	}
	bv = bu
	goto cU
cV:
	m.StepsLeft = b - 1
	Fn5139(m, aJ, 27762592)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		bC = aI
		bD = ad
		bE = aJ
		bF = bv
		bG = 0
		goto f
	}
	goto cW
cX:
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	dK = aI + 20
	if ad&1 == 0 {
		goto c2
	}
	aL = dK
c3:
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(aL+9))))
	bx = h8 & 2
	if bx != 0 {
		bs = aL
		U = ad
		V = bx
		W = bw
		goto cQ
	}
	dL = aL
	dM = bx
	goto c0
c2:
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	aL = h7
	goto c3
cG:
	dS = by
	goto n
cI:
	ib = *(*int32)(unsafe.Add(a, _consts[65]))
	aM = ib
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn5099(m, aM, 25377408, 0)
	a = m.M
	b = m.StepsLeft
	dR = 1
	id = m.G1
	if id == dR {
		bC = aM
		bD = bz
		bE = bA
		bF = bB
		bG = dR
		goto f
	}
	goto cL
cM:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	Fn5140(m, ae, 25219230)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		bC = ae
		bD = aN
		bE = aO
		bF = aP
		bG = 2
		goto f
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bI = bH + 16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ == -1 {
		d6 = bI
		d7 = bJ
		eh = g
		d8 = d
		d9 = e
		ea = c
		eb = i
		ec = E
		ed = G
		ee = j
		ef = h
		eg = x
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ + 1
	dT = c + 32
	aR = dT
	aS = dT
	goto ao
ap:
	bK = 0
	iv = m.G1
	if iv == 2 {
		goto c4
	}
	bL = 3359
	bM = aR
	bN = 3360
	aT = aS
	dU = bK
	dV = bK
c5:
	iG = m.G1
	if iG == 2 {
		goto c6
	}
	dW = bK
c7:
	iN = m.G1
	if iN == 0 {
		goto c8
	}
	bP = dU
	bQ = dV
c9:
	iP = m.G1
	dY = 0
	if base.B2i32(iP == dY)|base.B2i32(dW == dY) != 0 {
		goto da
	}
	dZ = aT
db:
	iS = m.G1
	if iS == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	i2 = m.G1
	if i2 == 1 {
		k = aR
		l = aS
		w = g
		n = d
		o = e
		p = c
		q = E
		r = G
		s = j
		t = h
		u = x
		v = 12
		goto a
	}
	d1 = d0
	goto aq
c4:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 24
	iz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(X)))
	iB = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(X)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(X)+16))
	iF = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bL = iA
	bM = iB
	bN = iC
	aT = iD
	dU = iF
	dV = iE
	goto c5
dd:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = 0
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bQ
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = bP
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 24
	d0 = 0
	goto o
c6:
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ - 4
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	dW = iM
	goto c7
c8:
	iO = m.G0
	bO = iO - 16
	m.G0 = bO
	m.StepsLeft = b - 1
	dX = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = dX
	bP = dX
	bQ = bO
	goto c9
da:
	m.StepsLeft = b - 1
	iQ = Fn5316(m, bP, bL, bM, bN, aT)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		goto dd
	}
	dZ = iQ
	goto db
dc:
	m.G0 = bQ + 16
	d0 = dZ
	goto o
ar:
	m.G0 = c + 48
	m.StepsLeft = b
	return aU
as:
	m.StepsLeft = b - 1
	Fn5140(m, Z, 25219230)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		k = Z
		l = af
		w = g
		n = d
		o = e
		p = c
		q = ag
		r = ah
		s = ai
		t = h
		u = aj
		v = 13
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	i8 = *(*int32)(unsafe.Add(a, _consts[65]))
	aV = i8
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5099(m, aV, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		k = aV
		l = bV
		w = g
		n = d
		o = e
		p = c
		q = bW
		r = bX
		s = bY
		t = h
		u = bZ
		v = 14
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	jd = *(*int32)(unsafe.Add(a, _consts[50]))
	a1 = jd
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5099(m, a1, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		k = a1
		l = aW
		w = g
		n = d
		o = e
		p = c
		q = aX
		r = aY
		s = aZ
		t = h
		u = a0
		v = 15
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	Fn5140(m, a2, 25219230)
	a = m.M
	b = m.StepsLeft
	ji = m.G1
	if ji == 1 {
		k = a2
		l = b1
		w = cG
		n = b2
		o = b3
		p = b4
		q = b6
		r = b7
		s = b8
		t = b9
		u = ca
		v = 16
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	jl = *(*int32)(unsafe.Add(a, _consts[65]))
	a3 = jl
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5099(m, a3, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		k = a3
		l = cb
		w = cH
		n = cc
		o = cd
		p = ce
		q = cg
		r = ch
		s = ci
		t = cj
		u = ck
		v = 17
		goto a
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	jq = *(*int32)(unsafe.Add(a, _consts[50]))
	a4 = jq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5099(m, a4, 25376680, 0)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		k = a4
		l = cl
		w = cI
		n = cm
		o = cn
		p = co
		q = cq
		r = cr
		s = cs
		t = ct
		u = cu
		v = 18
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	jv = *(*int32)(unsafe.Add(a, _consts[65]))
	a5 = jv
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5099(m, a5, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		k = a5
		l = cv
		w = cJ
		n = cw
		o = cx
		p = cy
		q = cA
		r = cB
		s = cC
		t = cD
		u = cE
		v = 19
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jA = *(*int32)(unsafe.Add(a, _consts[66]))
	cF = jA
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5099(m, cF, 25376316, 0)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		k = cF
		l = d7
		w = eh
		n = d8
		o = d9
		p = ea
		q = ec
		r = ed
		s = ee
		t = ef
		u = eg
		v = 20
		goto a
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cg, ch, ci, cj, ck, i, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, f, s, d, g, p, bb, at, bc, bd, Q, cv, cw, cx, cy, cz int32
	var cA, cB, t, cC, cD, au, be, R, av, c, cE, aw, S, ax, cF, h int32
	var bf, bg, J, ay, cG, cH, bh, az, cI, aA, cJ, bi, cK, K, bj, cL int32
	var T, w, aB, U, bk, bl, bm, V, cM, cN, aC, cO, aD, bn, aE, bo int32
	var aF, cP, W, cQ, cR, aG, cS, aH, bp, aI, bq, aJ, br, aK, L, aL int32
	var q, j, k, l, r, cT, X, cU, cV, aM, cW, aN, bs, aO, bt, bu int32
	var Y, cX, bv, cY, Z, aP, bw, n, aa, bx, cZ, u, c0, by, c1, c2 int32
	var aQ, bz, bA, c3, c4, c5, bB, c6, bC, c7, bD, c8, aR, aS, bE, N int32
	var bF, c9, da, ab, ac, db, bG, dc, dd, aT, de, bH, bI, df, bJ, bK int32
	var bL, bM, O, x, dg, dh, aU, di, aV, ad, bN, dj, bO, bP, aW, dk int32
	var aX, aY, ae, aZ, dl, bQ, dm, dn, do, bR, v, a0, P, y, dp, dq int32
	var dr, af, ds, dt, bS, du, dv, bT, ag, dw, bU, dx, dy, z, dz, bV int32
	var bW, ah, dA, dB, dC, bX, bY, a1, dD, ai, a2, bZ, aj, dE, b0, b1 int32
	var a3, b2, b3, b4, b5, dF, b6, b7, b8, A, dG, ak, al, am, dH, dI int32
	var dJ, an, dK, b9, a4, ca, dL, dM, ao, ap, a5, aq, ar, a6, dN, as int32
	var dO, dP, dQ, cb, a7, a8, a9, dR, cc, ba, dS, cd, ce, B, dT, C int32
	var D, E, F, G, H, I, dU, dV, dW, dX, dY, dZ, o, d0, d1, d2 int32
	var cf int64
	e = 0
	cg = m.G1
	if cg == 2 {
		goto p
	}
	f = l0
	s = l1
	d = l2
	g = l3
	p = l4
	bb = e
	at = e
	bc = e
	bd = e
	Q = e
q:
	cv = m.G1
	if cv == 2 {
		goto r
	}
	t = e
s:
	cC = m.G1
	if cC == 0 {
		goto t
	}
	R = bb
	av = bc
	c = bd
u:
	cE = m.G1
	if cE == 0 {
		goto v
	}
	Z = R
	aP = at
	bw = e
	n = av
	aa = Q
	bx = e
w:
	cZ = m.G1
	if cZ == 0 {
		goto x
	}
	aR = Z
	aS = aP
	bE = bw
	N = aa
	bF = bx
y:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	ab = aR
	ac = aS
A:
	db = m.G1
	bG = 0
	if base.B2i32(db == bG)|base.B2i32(t == bG) != 0 {
		goto B
	}
	aT = p
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	bJ = aT
	bK = ab
	bL = ac
E:
	bM = bJ
	O = bK
	x = bL
F:
	dg = m.G1
	if dg == 0 {
		goto G
	}
	ae = bM
	aZ = O
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	v = ae
	a0 = aZ
	P = x
	y = N
f:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	af = a0
M:
	ds = m.G1
	if ds == 0 {
		goto N
	}
	ag = af
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(t == 2) != 0 {
		goto P
	}
	z = ag
Q:
	dz = m.G1
	if dz == 0 {
		goto R
	}
	ah = z
S:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 3) != 0 {
		goto T
	}
	bX = ah
U:
	bY = bX
	a1 = P
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	ak = d
	al = bY
	am = a1
X:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(t == 4) != 0 {
		goto Y
	}
	an = al
Z:
	dK = m.G1
	if dK == 0 {
		goto aa
	}
	ao = ak
	ap = v
	a5 = an
	aq = am
	ar = n
	a6 = y
g:
	dN = m.G1
	if dN != 0 {
		goto ab
	}
	as = c + 28
ac:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(t == 5) != 0 {
		goto ad
	}
	cb = as
ae:
	a7 = cb
	a8 = aq
	a9 = ar
h:
	dR = m.G1
	if dR == 0 {
		goto af
	}
	ce = a8
ag:
	B = ce
c:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 40
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f = cl
	s = cm
	d = cn
	g = co
	p = cp
	bb = cq
	at = cr
	bc = cu
	bd = cs
	Q = ct
	goto q
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = I
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = G
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 40
	m.StepsLeft = b
	return 0
r:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	t = cB
	goto s
t:
	cD = m.G0
	au = cD - 32
	m.G0 = au
	be = 1
	*(*int32)(unsafe.Add(a, uint32(au)+28)) = be
	R = base.B2i32(d == 0)
	av = be
	c = au
	goto u
v:
	if R != 0 {
		ao = d
		ap = p
		a5 = R
		aq = at
		ar = av
		a6 = Q
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	S = aw & 32512
	if S == 20224 {
		goto ai
	}
	h = d
	bf = aw
aj:
	bg = 0
	J = 1
	ay = int32(uint32(bf)>>8)&127 - 76
	switch ay {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		aK = ay
		L = bg
		aL = e
		goto e
	default:
		q = h
		j = ay
		k = J
		l = bg
		r = e
	}
a:
	if d == q {
		Y = k
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d+28)))
	X = cT
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	switch int32(uint32(cU)>>8)&127 - 43 {
	case 0:
		goto an
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto ao
	case 45:
		goto ap
	}
	aO = 1
j:
	bt = aO
aq:
	if bt == 0 {
		Y = k
		goto i
	}
	bu = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bu
	Y = bu
i:
	cX = base.B2i32(S != 20224)
	if S != 20224 {
		ao = d
		ap = p
		a5 = cX
		aq = j
		ar = Y
		a6 = l
		goto g
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(d+32))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	Z = base.B2i32(cY&1 == bv)
	aP = j
	bw = S
	n = Y
	aa = l
	bx = r
	goto w
ai:
	ax = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if ax != 0 {
		cF = *(*int32)(unsafe.Add(a, uint32(ax)))
		h = ax
		bf = cF
		goto aj
	}
	q = 0
	j = aw
	k = 1
	l = Q
	r = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	q = h
	j = aK
	k = L
	l = L
	r = aL
	goto a
al:
	az = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = int32(uint32(cI)>>8)&127 - 76
	switch aA {
	case 0:
		goto ar
	default:
		q = h
		j = az
		k = J
		l = aA
		r = e
		goto a
	case 2:
		goto k
	}
ak:
	cG = *(*int32)(unsafe.Add(a, uint32(h+24)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	bh = cH & 32512
	aK = bh
	L = base.B2i32(bh != 11008)
	aL = e
	goto e
k:
	K = *(*int32)(unsafe.Add(a, uint32(h+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	cL = base.B2i32(bj&32512 != 11520)
	if bj&32512 != 11520 {
		q = h
		j = K
		k = J
		l = cL
		r = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(K+28)))
	w = base.B2i32(T != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = w
	if T != 0 {
		q = h
		j = K
		k = J
		l = T
		r = w
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(K+24)))
	if aB == 0 {
		goto as
	}
	U = aB
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(U+24)))
	bl = 0
	bm = base.B2i32(bk == bl)
	if bm == bl {
		goto au
	}
av:
	aF = *(*int32)(unsafe.Add(a, uint32(U+32)))
	cP = *(*int32)(unsafe.Add(a, uint32(aF+24)))
	W = cP
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(W)))
	switch int32(uint32(cQ)>>8)&127 - 43 {
	case 0:
		goto ax
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto ay
	case 45:
		goto az
	}
	aI = 1
l:
	bq = aI
aA:
	if bq != 0 {
		br = aF
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	if aJ != 0 {
		U = aJ
		goto at
	}
	q = h
	j = aJ
	k = w
	l = bm
	r = w
	goto a
ar:
	cJ = *(*int32)(unsafe.Add(a, uint32(az+24)))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = base.B2i32(bi&32512 != 11008)
	if bi&32512 != 11008 {
		q = h
		j = cK
		k = J
		l = aA
		r = e
		goto a
	}
	goto k
as:
	q = h
	j = aB
	k = 0
	l = T
	r = w
	goto a
m:
	aK = br
	L = 1
	aL = w
	goto e
au:
	V = bk
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	switch int32(uint32(cM)>>8)&127 - 43 {
	case 0:
		goto aC
	default:
	case 5, 6, 7, 8, 9, 10, 11, 12, 16, 17, 18, 19, 20, 25, 46, 51, 52, 53, 54, 58, 61:
		goto aD
	case 45:
		goto aE
	}
	aE = 1
n:
	bo = aE
aF:
	if bo != 0 {
		br = U
		goto m
	}
	goto av
aD:
	bo = 0
	goto aF
aC:
	aC = V
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aC+24)))
	m.StepsLeft = b - 1
	aD = Fn7045(m, cO)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		aE = aD
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aC+32)))
	if bn != 0 {
		aC = bn
		goto aG
	}
	aE = aD
	goto n
aE:
	cN = *(*int32)(unsafe.Add(a, uint32(V+24)))
	V = cN
	goto aB
ay:
	bq = 0
	goto aA
ax:
	aG = W
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG+24)))
	m.StepsLeft = b - 1
	aH = Fn7045(m, cS)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		aI = aH
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aG+32)))
	if bp != 0 {
		aG = bp
		goto aH
	}
	aI = aH
	goto l
az:
	cR = *(*int32)(unsafe.Add(a, uint32(W+24)))
	W = cR
	goto aw
ao:
	bt = 0
	goto aq
an:
	aM = X
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aM+24)))
	m.StepsLeft = b - 1
	aN = Fn7045(m, cW)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		aO = aN
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(aM+32)))
	if bs != 0 {
		aM = bs
		goto aI
	}
	aO = aN
	goto j
ap:
	cV = *(*int32)(unsafe.Add(a, uint32(X+24)))
	X = cV
	goto am
x:
	if Z != 0 {
		v = p
		a0 = Z
		P = aP
		y = aa
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(u+86))))
	by = c0 & 32
	if by != 0 {
		goto aJ
	}
	aQ = u
aK:
	cf = *(*int64)(unsafe.Add(a, uint32(aQ+16)))
	if cf&1 == 0 {
		goto aL
	}
	bz = aQ + 17
aM:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+1)))
	c3 = base.B2i32(bA&32 == 0)
	if bA&32 == 0 {
		v = p
		a0 = u
		P = c3
		y = aa
		goto f
	}
	if by != 0 {
		goto aN
	}
	bB = u
aO:
	c6 = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	bC = 24
	c7 = *(*int32)(unsafe.Add(a, uint32(d+bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c7+bC)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bD)))
	aR = u
	aS = 1
	bE = bD
	N = c6
	bF = base.B2i32(c8&32512 != 19456)
	goto y
aJ:
	c1 = *(*int32)(unsafe.Add(a, uint32(u+108)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	aQ = c2
	goto aK
aL:
	bz = base.I32_wrap_i64(cf)
	goto aM
aN:
	c4 = *(*int32)(unsafe.Add(a, uint32(u+108)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+4)))
	bB = c5
	goto aO
z:
	if bF != 0 {
		bM = p
		O = aR
		x = aS
		goto F
	}
	da = *(*int32)(unsafe.Add(a, uint32(bE+24)))
	ab = da
	ac = c + 28
	goto A
B:
	m.StepsLeft = b - 1
	dc = Fn7046(m, f, s, ab, ac, g, p)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		C = d
		D = p
		E = ab
		F = ac
		G = n
		H = N
		I = 0
		goto b
	}
	aT = dc
	goto C
D:
	bH = 1
	bI = f + 4
	df = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = bI
	bK = df
	bL = aT<<(uint(bH)%32) | bH
	goto E
G:
	dh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dh | 8192
	aU = 0
	di = int32(*(*uint8)(unsafe.Add(a, uint32(O+86))))
	if di&32 == aU {
		aX = aU
		aY = O
		goto o
	}
	aV = aU
	ad = O
	bN = f
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ad+108)))
	if dj == bN {
		aX = aV
		aY = ad
		goto o
	}
	bO = aV + 1
	bP = *(*int32)(unsafe.Add(a, uint32(ad+104)))
	aW = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aW+86))))
	if dk&32 != 0 {
		aV = bO
		ad = aW
		bN = bP
		goto aP
	}
	aX = bO
	aY = aW
o:
	ae = aX
	aZ = aY
	goto H
I:
	m.StepsLeft = b - 1
	Fn6822(m, f, s, d, N, ae)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	dm = m.G1
	if dm == bQ {
		C = d
		D = ae
		E = aZ
		F = x
		G = n
		H = N
		I = bQ
		goto b
	}
	goto J
K:
	do = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if n == do {
		B = x
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(g)))
	if bR&1 == 0 {
		B = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bR | 4096
	B = x
	goto c
L:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dq | 2
	dr = *(*int32)(unsafe.Add(a, uint32(d+28)))
	af = dr
	goto M
N:
	if af != 0 {
		ah = af
		goto S
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(dt - -64)))
	if bS != 0 {
		goto aQ
	}
	du = *(*int32)(unsafe.Add(a, uint32(f+4)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+36)))
	bT = dv
aR:
	ag = bT
	goto O
aQ:
	bT = bS
	goto aR
P:
	bU = 0
	m.StepsLeft = b - 1
	dx = Fn6810(m, f, ag, -1, 14, bU, bU)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		C = d
		D = v
		E = ag
		F = P
		G = n
		H = y
		I = 2
		goto b
	}
	z = dx
	goto Q
R:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(z+8))) = bV
	bW = bV + 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	bY = z
	a1 = bW
	goto V
T:
	m.StepsLeft = b - 1
	dB = Fn6820(m, f, c, ah, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		C = d
		D = v
		E = ah
		F = P
		G = n
		H = y
		I = 3
		goto b
	}
	bX = dB
	goto U
W:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ai == 0 {
		A = a1
		goto d
	}
	a2 = ai
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	aj = *(*int32)(unsafe.Add(a, uint32(a2+4)))
	dE = base.B2i32(bZ&-2 == 2)
	if bZ&-2 == 2 {
		goto aT
	}
	if aj != 0 {
		a2 = aj
		goto aS
	}
	A = dE
d:
	dG = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ak = dG
	al = c + 28
	am = A
	goto X
aT:
	b0 = 0
	b1 = base.B2i32(aj == b0)
	if b1 == b0 {
		goto aU
	}
	b5 = b1
aV:
	dF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dF != 2 {
		A = b5
		goto d
	}
	b6 = ai + 12
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = base.B2i32(b7 != 30)
	if b7 != 30 {
		A = b8
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = 32
	A = b8
	goto d
aU:
	a3 = aj
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	b3 = base.B2i32(b2&-2 == 2)
	if b2&-2 == 2 {
		A = b3
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	if b4 != 0 {
		a3 = b4
		goto aW
	}
	b5 = b3
	goto aV
Y:
	m.StepsLeft = b - 1
	dI = Fn7046(m, f, s, ak, al, g, v)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		C = ak
		D = v
		E = al
		F = am
		G = n
		H = y
		I = 4
		goto b
	}
	an = dI
	goto Z
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b9 == 0 {
		a7 = an
		a8 = am
		a9 = n
		goto h
	}
	a4 = s + 12
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(ca+4))) = b9
	dL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a4))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dM+8))) = ca
	a7 = an
	a8 = a4
	a9 = n
	goto h
ab:
	as = a5
	goto ac
ad:
	m.StepsLeft = b - 1
	dP = Fn7046(m, f, s, ao, as, g, ap)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		C = ao
		D = ap
		E = as
		F = aq
		G = ar
		H = a6
		I = 5
		goto b
	}
	cb = dP
	goto ae
af:
	cc = 1
	ba = a7<<(uint(cc)%32) | cc
	dS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a9 == dS {
		B = ba
		goto c
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if cd&1 == 0 {
		B = ba
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cd | 4096
	ce = ba
	goto ag
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
}
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bH = Fn6814(m, P, 36)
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
	bQ = Fn6810(m, g, R, Q, 18, aM, aM)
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
	bW = Fn6813(m, g, S, T, 21, aP, U)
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
	b3 = Fn6813(m, g, V, W, 16, aS, v)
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
	b9 = Fn6813(m, g, X, Z, 7, aU, Y)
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
	cf = Fn6813(m, g, aa, ac, 59, aW, ab)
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
	cl = Fn6877(m, g, ad, ae, 173, 5, aY, aZ, aY)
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
	cr = Fn6813(m, g, af, ah, 60, a2, ag)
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
	cx = Fn6813(m, g, ai, ak, 7, a4, aj)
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
	cC = Fn6813(m, g, al, am, 60, a7, h)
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
	cI = Fn6810(m, g, an, ao, 9, a8, a8)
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
	cO = Fn6810(m, g, ay, az, 9, ba, ba)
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
func Fn7249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, gJ, gK, gL, gM, gN, B, gO, gP, gQ, gR, gS, gT, gU, t, v int32
	var dI, dJ, bJ, bK, bL, gV, gW, gX, gY, gZ, g0, g1, d, g2, g3, dK int32
	var az, c, g4, bM, dL, g5, dM, bN, dN, g6, dO, dP, bO, bP, Z, aA int32
	var g7, dQ, bQ, g8, g9, ha, hb, hc, dR, hd, he, I, dS, hf, hg, hh int32
	var hi, hj, hk, hl, bR, hm, dT, aB, dU, hn, aC, ho, dV, hp, hq, bS int32
	var hr, aa, dW, hs, ht, bT, hu, hv, dX, hw, dY, hx, dZ, d0, d1, hy int32
	var hz, hA, hB, hC, hD, d2, hE, hF, hG, bU, hH, bV, hI, bW, d3, d4 int32
	var aD, bX, bY, bZ, b0, hJ, hK, hL, hM, hN, hO, b1, hP, hQ, hR, aE int32
	var b2, b3, hS, hT, hU, hV, hW, hX, hY, b4, hZ, d5, h0, h1, b5, h2 int32
	var d6, h3, h4, d7, d8, h5, h6, h7, h8, h9, ia, b6, ib, ic, id, d9 int32
	var ie, ig, ab, q, C, b7, b8, ih, ea, w, e, ii, eb, ec, ij, ed int32
	var ik, b9, ca, cb, x, il, cc, im, in, io, ip, iq, cd, ir, is, it int32
	var u, ee, ef, iu, iv, iw, ix, iy, iz, iA, ac, iB, iC, eg, aF, J int32
	var iD, iE, iF, ad, iG, eh, iH, ei, iI, iJ, ce, iK, ae, iL, ej, iM int32
	var ek, iN, cf, iO, aG, iP, iQ, iR, el, iS, iT, em, aH, en, iU, iV int32
	var iW, eo, iX, aI, aJ, aK, iY, iZ, i0, i1, i2, i3, cg, i4, i5, i6 int32
	var ep, i7, ch, i8, ci, i9, aL, cj, ja, jb, jc, ck, jd, eq, je, aM int32
	var f, jf, af, jg, jh, ji, jj, jk, K, jl, jm, jn, jo, jp, jq, aN int32
	var aO, cl, cm, cn, co, jr, js, jt, ju, jv, jw, jx, cp, jy, er, jz int32
	var jA, aP, jB, jC, es, cq, et, eu, ev, y, ag, aQ, cr, ew, ex, jD int32
	var ey, jE, jF, jG, ez, cs, jH, eA, eB, eC, eD, eE, eF, eG, jI, jJ int32
	var jK, jL, jM, jN, L, jO, jP, jQ, eH, jR, ct, jS, aR, jT, jU, jV int32
	var aS, jW, N, jX, jY, jZ, j0, j1, O, j2, j3, j4, j5, j6, j7, P int32
	var cu, eI, eJ, aT, aU, j8, j9, ka, kb, kc, kd, ke, aV, kf, kg, eK int32
	var eL, aW, ah, kh, eM, ki, kj, aX, kk, ai, kl, km, eN, kn, aY, ko int32
	var eO, cv, cw, kp, kq, kr, ks, kt, eP, eQ, ku, kv, kw, cx, cy, cz int32
	var cA, cB, kx, ky, kz, kA, kB, kC, Q, kD, kE, kF, kG, kH, cC, eR int32
	var R, aZ, D, a0, kI, eS, cD, kJ, kK, kL, kM, kN, kO, eT, kP, kQ int32
	var cE, a1, kR, kS, kT, kU, kV, kW, kX, eU, kY, kZ, eV, k0, eW, k1 int32
	var k2, k3, k4, k5, k6, k7, k8, eX, k9, la, lb, lc, ld, eY, le, eZ int32
	var cF, lf, e0, e1, e2, e3, e4, lg, lh, li, e5, a2, a3, S, lj, cG int32
	var lk, ll, lm, ln, lo, aj, lp, lq, lr, ls, lt, a4, a5, cH, cI, cJ int32
	var lu, lv, lw, lx, ly, lz, lA, cK, lB, e6, e7, lC, lD, ak, lE, lF int32
	var e8, e9, lG, lH, fa, lI, fb, fc, lJ, fd, fe, lK, lL, lM, lN, lO int32
	var lP, al, lQ, lR, lS, ff, lT, a6, lU, am, lV, a7, E, lW, cL, lX int32
	var lY, lZ, a8, a9, l3, l4, fg, an, ba, ao, l5, l6, l7, bb, l8, l9 int32
	var ma, fh, ap, aq, T, mb, fi, mc, md, me, mf, mg, cM, mh, mi, mj int32
	var bc, F, fj, mk, ml, mm, mn, mo, mp, mq, bd, mr, ms, cN, r, mt int32
	var fk, cO, mu, fl, mv, mw, be, mx, my, mz, bf, mA, mB, fm, mC, cP int32
	var mD, bg, cQ, mE, mF, mG, fn, mH, cR, cS, cT, mI, mJ, mK, mL, mM int32
	var mN, cU, mO, mP, mQ, fo, mR, bh, mS, mT, U, mU, fp, fq, mV, mW int32
	var mX, mY, mZ, bi, m0, m1, m2, m3, bj, bk, bl, cV, m4, m5, m6, m7 int32
	var m8, m9, na, cW, nb, fr, nc, nd, cX, fs, ne, cY, nf, ng, ft, nh int32
	var fu, ni, fv, fw, fx, nj, nk, nl, nm, nn, no, bm, np, nq, nr, fy int32
	var ns, z, nt, bn, bo, nu, nv, nw, fz, nx, ny, nz, ar, G, bp, nA int32
	var cZ, nB, nC, nD, nE, nF, c0, nG, nH, nI, o, fA, fB, nJ, nK, nL int32
	var nM, nN, nO, nP, c1, nQ, nR, nS, nT, nU, nV, nW, fC, nX, fD, nY int32
	var fE, bq, br, nZ, n0, bs, n1, fF, n2, fG, n3, fH, c2, c3, n4, n5 int32
	var c4, n6, fI, n7, fJ, fK, fL, fM, n8, n9, oa, ob, oc, od, c5, oe int32
	var of, og, oh, oi, c6, fN, bt, bu, oj, c7, ok, ol, om, on, oo, c8 int32
	var op, oq, or, A, fO, c9, os, ot, ou, ov, ow, ox, oy, as, oz, oA int32
	var bv, oB, fP, oC, oD, s, oE, fQ, oF, oG, fR, at, oH, oI, fS, oJ int32
	var oK, bw, oL, oM, oN, oO, oP, oQ, oR, oS, bx, by, bz, bA, oT, oU int32
	var oV, oW, oX, oY, da, oZ, o0, o1, fT, o2, bB, o3, bC, o4, o5, o6 int32
	var o7, o8, db, o9, pa, pb, V, fU, fV, pc, pd, pe, pf, pg, ph, pi int32
	var fW, pj, pk, pl, fX, pm, dc, dd, fY, pn, po, de, pp, fZ, f0, pq int32
	var pr, ps, pt, pu, pv, pw, px, py, df, pz, pA, pB, pC, pD, f1, W int32
	var au, av, pE, aw, pF, dg, pG, pH, pI, pJ, pK, dh, pL, pM, pN, p int32
	var f2, f3, pO, pP, pQ, pR, pS, pT, pU, di, pV, pW, pX, pY, pZ, p0 int32
	var p1, f4, p2, f5, p3, f6, bD, bE, p4, p5, bF, p6, f7, p7, f8, p8 int32
	var f9, dj, dk, p9, qa, dl, qb, ga, qc, gb, gc, gd, ge, qd, qe, qf int32
	var qg, qh, qi, dm, qj, qk, ql, qm, qn, bG, qo, qp, qq, qr, qs, dn int32
	var qt, qu, qv, X, gf, gg, qw, qx, qy, qz, qA, qB, qC, gh, qD, qE int32
	var qF, gi, qG, do, dp, gj, qH, qI, dq, qJ, gk, gl, qK, qL, qM, qN int32
	var qO, qP, qQ, qR, qS, dr, qT, qU, qV, qW, qX, gm, qY, ds, qZ, q0 int32
	var q1, q2, q3, q4, q5, q6, dt, q7, q8, q9, ra, rb, rc, rd, re, gn int32
	var rf, rg, rh, ri, rj, rk, rl, gp, rm, rn, ro, rp, rq, rr, rs, bH int32
	var du, dv, dw, dx, rt, gq, ru, rv, rw, rx, ry, dy, rz, rA, rB, bI int32
	var dz, dA, rC, rD, rE, rF, rG, rH, rI, dB, rJ, gr, rK, rL, dC, rM int32
	var gs, rN, rO, gt, gu, rP, rQ, rR, rS, rT, rU, dD, rV, rW, rX, rY int32
	var rZ, gv, gw, gx, dE, gy, r0, dF, r1, r2, r3, r4, r5, gz, r6, r7 int32
	var ax, gA, r8, r9, sa, sb, sc, sd, se, dG, sf, sg, gB, ay, gC, sh int32
	var si, gD, sj, sk, sl, sm, dH, sn, gE, so, sp, gF, gG, sq, sr, ss int32
	var st, su, sv, gH, sw, sx, sy, sz, sA, g, h, i, j, k, l, n int32
	var sB, sC, sD, sE, sF, sG, H, sH, sI, sJ int32
	var gI int64
	_, _, _ = oQ, pq, qK
	Y = 0
	gJ = m.G1
	if gJ == 2 {
		goto M
	}
	t = l0
	v = l1
	dI = l2
	dJ = Y
	bJ = Y
	bK = Y
	bL = Y
N:
	gV = m.G1
	if gV == 2 {
		goto O
	}
	d = Y
P:
	g2 = m.G1
	if g2 == 0 {
		goto Q
	}
	az = dI
	c = dJ
R:
	g4 = m.G1
	if g4 == 0 {
		goto S
	}
	bO = az
	bP = bJ
	Z = bK
	aA = bL
T:
	g7 = m.G1
	dQ = 0
	if base.B2i32(g7 == dQ)|base.B2i32(d == dQ) != 0 {
		goto U
	}
	bV = bP
V:
	hI = m.G1
	if hI == 0 {
		goto W
	}
	d3 = t
	d4 = bO
X:
	aD = d3
	bX = d4
	bY = bV
	bZ = Z
	b0 = aA
Y:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(d == 1) != 0 {
		goto Z
	}
aa:
	ig = m.G1
	if ig == 0 {
		goto ab
	}
	ab = aD
	q = bX
	C = bY
	b7 = bZ
	b8 = b0
l:
	ih = m.G1
	if ih == 0 {
		goto ac
	}
	w = b7
	e = b8
ad:
	ii = m.G1
	if ii == 0 {
		goto ae
	}
	cb = ab
	x = C
af:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 2) != 0 {
		goto ag
	}
	ch = cb
ah:
	i8 = m.G1
	if i8 == 0 {
		goto ai
	}
	aL = ch
	cj = v
aj:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	ck = aL
al:
	jd = m.G1
	if jd == 0 {
		goto am
	}
	aM = ck
	f = cj
an:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(d == 4) != 0 {
		goto ao
	}
	ct = aM
ap:
	jS = m.G1
	if jS == 0 {
		goto aq
	}
	aR = ct
ar:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(d == 5) != 0 {
		goto as
	}
at:
	jV = m.G1
	if jV != 0 {
		goto au
	}
	aS = c + 24
av:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(d == 6) != 0 {
		goto aw
	}
ax:
	kH = m.G1
	if kH == 0 {
		goto ay
	}
	R = aS
	aZ = q
	D = x
	a0 = w
az:
	kI = m.G1
	if kI == 0 {
		goto aA
	}
	cD = aZ
aB:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 7) != 0 {
		goto aC
	}
aD:
	ld = m.G1
	if ld == 0 {
		goto aE
	}
	eY = cD
aF:
	le = m.G1
	if le != 0 {
		goto aG
	}
	eZ = 1
aH:
	cF = eZ
aI:
	lf = m.G1
	if lf == 0 {
		goto aJ
	}
	e2 = D
aK:
	e3 = cF
	e4 = e2
aL:
	lg = m.G1
	if lg == 0 {
		goto aM
	}
	a2 = e3
	a3 = e4
	S = a0
aN:
	lj = m.G1
	if base.B2i32(lj == 0)|base.B2i32(d == 8) != 0 {
		goto aO
	}
	a6 = a2
aP:
	lU = m.G1
	if lU != 0 {
		goto aQ
	}
	am = base.B2i32(a6 != 2)
aR:
	lV = m.G1
	if lV == 0 {
		goto aS
	}
	a7 = R
	E = a6
aT:
	lW = m.G1
	if lW == 0 {
		goto aU
	}
	an = a7
	ba = am
	ao = S
aV:
	l5 = m.G1
	if base.B2i32(l5 == 0)|base.B2i32(d == 9) != 0 {
		goto aW
	}
	bb = ba
aX:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(d == 10) != 0 {
		goto aY
	}
	fh = an
aZ:
	ap = fh
	aq = bb
	T = ao
e:
	mb = m.G1
	if base.B2i32(mb == 0)|base.B2i32(d == 11) != 0 {
		goto a0
	}
	bh = ap
a1:
	mS = m.G1
	if mS == 0 {
		goto a2
	}
	U = aq
a3:
	mU = m.G1
	if base.B2i32(mU == 0)|base.B2i32(d == 12) != 0 {
		goto a4
	}
	z = T
a5:
	nt = m.G1
	if nt == 0 {
		goto a6
	}
	bn = bh
	bo = E
a7:
	nu = m.G1
	if base.B2i32(nu == 0)|base.B2i32(d == 13) != 0 {
		goto a8
	}
	fz = bn
a9:
	nx = m.G1
	if nx == 0 {
		goto ba
	}
	ar = fz
	G = bo
	bp = U
bb:
	nA = m.G1
	if base.B2i32(nA == 0)|base.B2i32(d == 14) != 0 {
		goto bc
	}
bd:
	oi = m.G1
	if oi == 0 {
		goto be
	}
	bt = ar
	bu = bp
bf:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 15) != 0 {
		goto bg
	}
	bB = bt
bh:
	o3 = m.G1
	if base.B2i32(o3 == 0)|base.B2i32(d == 16) != 0 {
		goto bi
	}
bj:
	pD = m.G1
	if pD == 0 {
		goto bk
	}
	f1 = bB
	W = G
	au = bu
	av = z
bl:
	pE = m.G1
	if pE != 0 {
		goto bm
	}
	aw = c + 24
bn:
	pF = m.G1
	if base.B2i32(pF == 0)|base.B2i32(d == 17) != 0 {
		goto bo
	}
bp:
	qn = m.G1
	if base.B2i32(qn == 0)|base.B2i32(d == 18) != 0 {
		goto bq
	}
br:
	qX = m.G1
	if qX == 0 {
		goto bs
	}
	ds = aw
bt:
	qZ = m.G1
	if base.B2i32(qZ == 0)|base.B2i32(d == 19) != 0 {
		goto bu
	}
bv:
	rs = m.G1
	if rs == 0 {
		goto bw
	}
	bH = ds
	du = f
	dv = W
	dw = au
	dx = av
bx:
	rt = m.G1
	if base.B2i32(rt == 0)|base.B2i32(d == 20) != 0 {
		goto by
	}
bz:
	rZ = m.G1
	if rZ == 0 {
		goto bA
	}
	gv = bH
	gw = du
	gx = dv
	dE = dw
	gy = dx
bB:
	r0 = m.G1
	if base.B2i32(r0 == 0)|base.B2i32(d == 21) != 0 {
		goto bC
	}
bD:
	sA = m.G1
	if sA == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
M:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 28
	gN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(B)))
	gP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(B)+24))
	gU = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = gO
	v = gU
	dI = gP
	dJ = gQ
	bJ = gR
	bK = gS
	bL = gT
	goto N
a:
	sB = m.G2
	sC = *(*int32)(unsafe.Add(a, uint32(sB)))
	*(*int32)(unsafe.Add(a, uint32(sC))) = n
	sD = m.G2
	sE = m.G2
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	*(*int32)(unsafe.Add(a, uint32(sD))) = sF + 4
	sG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(sG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = l
	sH = m.G2
	sI = m.G2
	sJ = *(*int32)(unsafe.Add(a, uint32(sI)))
	*(*int32)(unsafe.Add(a, uint32(sH))) = sJ + 28
	m.StepsLeft = b
	return 0
O:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	d = g1
	goto P
Q:
	g3 = m.G0
	dK = g3 - 240
	m.G0 = dK
	az = base.B2i32(t <= 0)
	c = dK
	goto R
S:
	if az != 0 {
		aD = t
		bX = az
		bY = bJ
		bZ = bK
		b0 = bL
		goto Y
	}
	bM = 2
	dL = *(*int32)(unsafe.Add(a, uint32(t<<(uint(bM)%32)+v-4)))
	g5 = m.G0
	dM = 16
	bN = g5 - dM
	m.G0 = bN
	m.StepsLeft = b - 1
	dN = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dN
	g6 = *(*int32)(unsafe.Add(a, uint32(dN+8)))
	m.StepsLeft = b - 1
	dO = Fn10861(m, g6)
	a = m.M
	b = m.StepsLeft
	m.G0 = bN + dM
	dP = base.B2i32(dO == 0)
	if dO == 0 {
		ab = t
		q = t
		C = bM
		b7 = dL
		b8 = dP
		goto l
	}
	bO = t
	bP = bM
	Z = dL
	aA = dP
	goto T
U:
	bQ = 0
	g8 = m.G1
	if g8 == 2 {
		goto bF
	}
	I = Z
	dS = bQ
bG:
	hf = m.G1
	if hf == 2 {
		goto bH
	}
	bR = bQ
bI:
	hm = m.G1
	if hm == 0 {
		goto bJ
	}
	aB = dS
	dU = bQ
bK:
	hn = m.G1
	if hn == 0 {
		goto bL
	}
	aC = aB
bM:
	ho = m.G1
	dV = 0
	if base.B2i32(ho == dV)|base.B2i32(bR == dV) != 0 {
		goto bN
	}
	bS = I
bO:
	hr = m.G1
	if hr == 0 {
		goto bP
	}
	aa = bS
	dW = aC
bQ:
	hs = m.G1
	if hs == 0 {
		goto bR
	}
	bT = dW
bS:
	hu = m.G1
	if base.B2i32(hu == 0)|base.B2i32(bR == 1) != 0 {
		goto bT
	}
	dY = aa
bU:
	hx = m.G1
	if hx == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	hH = m.G1
	if hH == 1 {
		g = t
		h = v
		i = bO
		j = bP
		k = Z
		l = aA
		n = 0
		goto a
	}
	bV = bU
	goto V
bF:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(dR)))
	he = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	I = hd
	dS = he
	goto bG
m:
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = d1
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 4
	hD = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = dZ
	*(*int32)(unsafe.Add(a, uint32(d2)+4)) = d0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 8
	bU = 0
	goto f
bH:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	bR = hl
	goto bI
bJ:
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = dT
	dU = dT & 32768
	goto bK
bL:
	if dU != 0 {
		aa = I
		dW = aB
		goto bQ
	}
	aC = int32(uint32(aB)>>16) & 15
	goto bM
bN:
	m.StepsLeft = b - 1
	hp = Fn6033(m, I, aC)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		dZ = I
		d0 = aC
		d1 = 0
		goto m
	}
	bS = hp
	goto bO
bP:
	bU = bS
	goto f
bR:
	ht = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bT = ht
	goto bS
bT:
	m.StepsLeft = b - 1
	hv = Fn6033(m, aa, bT)
	a = m.M
	b = m.StepsLeft
	dX = 1
	hw = m.G1
	if hw == dX {
		dZ = aa
		d0 = bT
		d1 = dX
		goto m
	}
	dY = hv
	goto bU
bV:
	bU = dY
	goto f
W:
	bW = t - 1
	if bW != 0 {
		ab = t
		q = bW
		C = bV
		b7 = Z
		b8 = aA
		goto l
	}
	d3 = 0
	d4 = bW
	goto X
Z:
	hK = m.G1
	if hK == 2 {
		goto bW
	}
	aE = aD
	b2 = 1
	b3 = -1
bX:
	hS = m.G1
	if hS == 2 {
		goto bY
	}
	b4 = 0
bZ:
	hZ = m.G1
	d5 = 0
	if base.B2i32(hZ == d5)|base.B2i32(b4 == d5) != 0 {
		goto b0
	}
	b5 = aE
b1:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(b4 == 1) != 0 {
		goto b2
	}
b3:
	h4 = m.G1
	if h4 == 0 {
		goto b4
	}
b5:
	d9 = 1
	ie = m.G1
	if ie == d9 {
		g = aD
		h = v
		i = bX
		j = bY
		k = bZ
		l = b0
		n = d9
		goto a
	}
	goto aa
bW:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 12
	hO = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(b1)))
	hQ = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	aE = hP
	b2 = hQ
	b3 = hR
	goto bX
n:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = d8
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = d7
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b3
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto b5
bY:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	b4 = hY
	goto bZ
b0:
	m.StepsLeft = b - 1
	h0 = Fn10881(m, aE, b2, b3)
	a = m.M
	b = m.StepsLeft
	h1 = m.G1
	if h1 == 1 {
		d7 = aE
		d8 = 0
		goto n
	}
	b5 = h0
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5273(m, b5)
	a = m.M
	b = m.StepsLeft
	d6 = 1
	h3 = m.G1
	if h3 == d6 {
		d7 = b5
		d8 = d6
		goto n
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ea = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ea
	w = ea
	e = base.B2i32(uint32(q) <= 1)
	goto ad
ae:
	if e != 0 {
		b9 = ab
		ca = C
		goto o
	}
	eb = 2
	if C == eb {
		goto b6
	}
	ec = 1
b7:
	if uint32(ec) < uint32(q) {
		bH = ab
		du = v
		dv = q
		dw = C
		dx = w
		goto bx
	}
	ij = base.B2i32(q != 2)
	if q != 2 {
		b9 = ij
		ca = C
		goto o
	}
	ed = v + 4
	ik = *(*int32)(unsafe.Add(a, uint32(ed)))
	b9 = ed
	ca = ik
o:
	cb = b9
	x = ca
	goto af
b6:
	ec = eb
	goto b7
ag:
	cc = 0
	im = m.G1
	if im == 2 {
		goto b8
	}
	u = w
	ee = cc
	ef = cc
b9:
	iu = m.G1
	if iu == 2 {
		goto ca
	}
	ac = cc
cb:
	iB = m.G1
	if iB == 0 {
		goto cc
	}
	aF = ee
	J = ef
cd:
	iD = m.G1
	if iD == 0 {
		goto ce
	}
	ad = aF
cf:
	iG = m.G1
	if ad != 0 {
		goto cg
	}
	eh = 1
ch:
	if eh != 0 {
		goto ci
	}
	ae = ad
cj:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(ac == 1) != 0 {
		goto ck
	}
	cf = u
cl:
	iO = m.G1
	if iO == 0 {
		goto cm
	}
	aG = cf
cn:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ac == 2) != 0 {
		goto co
	}
	el = aG
cp:
	iS = m.G1
	if iS == 0 {
		goto cq
	}
	em = el
cr:
	aH = em
	en = ae
cs:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(ac == 3) != 0 {
		goto ct
	}
	eo = aH
cu:
	iX = m.G1
	if iX == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i7 = m.G1
	if i7 == 1 {
		g = cb
		h = v
		i = q
		j = x
		k = w
		l = e
		n = 2
		goto a
	}
	ch = ep
	goto ah
b8:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(cd)))
	is = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	u = ir
	ee = it
	ef = is
	goto b9
b:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = aK
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aI
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = J
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	ep = 0
	goto p
ca:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	ac = iA
	goto cb
cc:
	iC = m.G0
	eg = iC - 16
	m.G0 = eg
	aF = base.B2i32(u == 0)
	J = eg
	goto cd
ce:
	if aF != 0 {
		goto q
	}
	if u&3 != 0 {
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(u)))
	if iE&31 == 5 {
		aH = u
		en = aF
		goto cs
	}
q:
	iF = *(*int32)(unsafe.Add(a, _consts[67]))
	ad = iF
	goto cf
cg:
	eh = iG
	goto ch
ci:
	iH = m.G1
	ei = 0
	if base.B2i32(iH == ei)|base.B2i32(ac == ei) != 0 {
		goto cw
	}
	ce = ad
cx:
	iK = m.G1
	if iK == 0 {
		goto cy
	}
cz:
	ae = ce
	goto cj
cw:
	m.StepsLeft = b - 1
	iI = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		aI = u
		aJ = ad
		aK = 0
		goto b
	}
	ce = iI
	goto cx
cy:
	*(*int32)(unsafe.Add(a, _consts[67])) = ce
	goto cz
ck:
	ej = 0
	m.StepsLeft = b - 1
	iM = Fn11096(m, u, ae, ej, ej, u)
	a = m.M
	b = m.StepsLeft
	ek = 1
	iN = m.G1
	if iN == ek {
		aI = u
		aJ = ae
		aK = ek
		goto b
	}
	cf = iM
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = cf
	aG = J + 12
	goto cn
co:
	m.StepsLeft = b - 1
	iQ = Fn9649(m, aG)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		aI = aG
		aJ = ae
		aK = 2
		goto b
	}
	el = iQ
	goto cp
cq:
	iT = *(*int32)(unsafe.Add(a, uint32(J)+12))
	em = iT
	goto cr
ct:
	m.StepsLeft = b - 1
	iV = Fn5460(m, aH)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		aI = aH
		aJ = en
		aK = 3
		goto b
	}
	eo = iV
	goto cu
cv:
	m.G0 = J + 16
	ep = eo
	goto p
ai:
	ci = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ci
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aL = i9
	cj = ci
	goto aj
ak:
	m.StepsLeft = b - 1
	jb = Fn9553(m, aL)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		g = aL
		h = cj
		i = q
		j = x
		k = w
		l = e
		n = 3
		goto a
	}
	ck = jb
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ck
	eq = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eq
	je = *(*int32)(unsafe.Add(a, uint32(c)+196))
	aM = je
	f = eq
	goto an
ao:
	af = 0
	jg = m.G1
	if jg == 2 {
		goto cA
	}
	aN = f
	aO = aM
	cl = af
	cm = af
	cn = af
	co = af
cB:
	jr = m.G1
	if jr == 2 {
		goto cC
	}
	cp = af
cD:
	jy = m.G1
	er = 0
	if base.B2i32(jy == er)|base.B2i32(cp == er) != 0 {
		goto cE
	}
	aP = cm
cF:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto cG
	}
	es = aN + 8
	cq = *(*int32)(unsafe.Add(a, uint32(es)))
	et = 28
	eu = cq - et
	ev = *(*int32)(unsafe.Add(a, uint32(cq+4)))
	y = cq
	ag = ev
	aQ = eu
	cr = es
	ew = base.B2i32(uint32(ev+et) < uint32(eu))
cH:
	if ew != 0 {
		goto cI
	}
	ex = 1
cJ:
	if ex != 0 {
		goto cK
	}
cL:
	jG = m.G1
	if jG == 0 {
		goto cM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jR = m.G1
	if jR == 1 {
		g = aM
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 4
		goto a
	}
	ct = eH
	goto ap
cA:
	jh = m.G2
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jh))) = jj - 24
	jk = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(jk)))
	jl = *(*int32)(unsafe.Add(a, uint32(K)))
	jm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jo = *(*int32)(unsafe.Add(a, uint32(K)+16))
	jp = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aN = jl
	aO = jq
	cl = jm
	cm = jn
	cn = jo
	co = jp
	goto cB
s:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eG
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(L))) = eB
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = eD
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = eE
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cn
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = eF
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 24
	eH = 0
	goto r
cC:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 4
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	cp = jx
	goto cD
cE:
	m.StepsLeft = b - 1
	jz = Fn7159(m, aO)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		eB = aN
		eC = aO
		eD = cl
		eE = cm
		eF = co
		eG = 0
		goto s
	}
	aP = jz
	goto cF
cG:
	y = aN
	ag = aO
	aQ = cl
	cr = co
	ew = cn
	goto cH
cI:
	ex = jB
	goto cJ
cK:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(cp == 1) != 0 {
		goto cN
	}
cO:
	jF = m.G1
	if jF == 0 {
		goto cP
	}
	goto cL
cN:
	m.StepsLeft = b - 1
	Fn10878(m)
	a = m.M
	b = m.StepsLeft
	ey = 1
	jE = m.G1
	if jE == ey {
		eB = y
		eC = ag
		eD = aQ
		eE = aP
		eF = cr
		eG = ey
		goto s
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	ez = 8
	gI = 0
	*(*int64)(unsafe.Add(a, uint32(y-ez))) = gI
	cs = 12
	jH = *(*int32)(unsafe.Add(a, uint32(y+cs)))
	eA = ag + ez
	*(*int32)(unsafe.Add(a, uint32(eA))) = 2040070179
	*(*int64)(unsafe.Add(a, uint32(ag))) = gI
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	*(*int32)(unsafe.Add(a, uint32(y-cs))) = eA
	*(*int32)(unsafe.Add(a, uint32(y-20))) = aP
	*(*int32)(unsafe.Add(a, uint32(y-24))) = ag + cs
	*(*int32)(unsafe.Add(a, uint32(cr))) = aQ
	*(*int32)(unsafe.Add(a, uint32(y-16))) = jH
	eH = aP
	goto r
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ct
	aR = c + 188
	goto ar
as:
	m.StepsLeft = b - 1
	Fn7185(m, aR, x)
	a = m.M
	b = m.StepsLeft
	jU = m.G1
	if jU == 1 {
		g = aR
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 5
		goto a
	}
	goto at
au:
	aS = aR
	goto av
aw:
	N = 0
	jX = m.G1
	if jX == 2 {
		goto cQ
	}
	P = aS
	cu = N
	eI = N
	eJ = N
	aT = N
	aU = N
cR:
	j8 = m.G1
	if j8 == 2 {
		goto cS
	}
	aV = N
cT:
	kf = m.G1
	if kf == 0 {
		goto cU
	}
	aW = eI
	ah = eJ
cV:
	kh = m.G1
	eM = 0
	if base.B2i32(kh == eM)|base.B2i32(aV == eM) != 0 {
		goto cW
	}
	aX = cu
cX:
	kk = m.G1
	if kk == 0 {
		goto cY
	}
	ai = P
cZ:
	kl = m.G1
	if base.B2i32(kl == 0)|base.B2i32(aV == 1) != 0 {
		goto c0
	}
	aY = aX
c1:
	ko = m.G1
	if ko == 0 {
		goto c2
	}
	cv = aT
	cw = aU
c3:
	kp = m.G1
	if kp == 0 {
		goto c4
	}
c5:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(aV == 2) != 0 {
		goto c6
	}
c7:
	ks = m.G1
	if ks == 0 {
		goto c8
	}
c9:
	kt = m.G1
	if kt != 0 {
		goto da
	}
	eP = 1
db:
	eQ = eP
dc:
	ku = m.G1
	if ku == 0 {
		goto dd
	}
t:
	kv = m.G1
	if kv == 0 {
		goto de
	}
u:
	kG = m.G1
	if kG == 1 {
		g = aS
		h = f
		i = q
		j = x
		k = w
		l = e
		n = 6
		goto a
	}
	goto ax
cQ:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 24
	j1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(j1)))
	j2 = *(*int32)(unsafe.Add(a, uint32(O)))
	j3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	j6 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	j7 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = j2
	cu = j7
	eI = j3
	eJ = j4
	aT = j5
	aU = j6
	goto cR
g:
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = cB
	kz = m.G2
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kB + 4
	kC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cy
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cz
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = cA
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + 24
	goto u
cS:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 4
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	aV = ke
	goto cT
cU:
	kg = m.G0
	eK = kg - 16
	m.G0 = eK
	eL = 0
	base.MemoryFill(m, P, eL, int32(160))
	aW = eL
	ah = eK
	goto cV
cW:
	m.StepsLeft = b - 1
	ki = Fn11647(m)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		cx = P
		cy = cu
		cz = aT
		cA = aU
		cB = 0
		goto g
	}
	aX = ki
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(P))) = aX
	ai = P + 8
	goto cZ
c0:
	m.StepsLeft = b - 1
	km = Fn11904(m)
	a = m.M
	b = m.StepsLeft
	eN = 1
	kn = m.G1
	if kn == eN {
		cx = ai
		cy = aX
		cz = aT
		cA = aU
		cB = eN
		goto g
	}
	aY = km
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY
	m.StepsLeft = b - 1
	eO = Fn7164(m)
	a = m.M
	b = m.StepsLeft
	cv = eO + 1
	cw = eO
	goto c3
c4:
	switch cv {
	case 0:
		goto t
	case 1:
		eQ = aW
		goto dc
	case 2:
		goto c9
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cw
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn5129(m, 25295066, ah)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		cx = ai
		cy = aY
		cz = cv
		cA = cw
		cB = 2
		goto g
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
da:
	eP = aW
	goto db
dd:
	m.StepsLeft = b - 1
	Fn11912(m, aY, eQ)
	a = m.M
	b = m.StepsLeft
	goto t
de:
	kw = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.StepsLeft = b - 1
	Fn11911(m, kw, 1)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + 16
	goto u
ay:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+188)))
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = int32(uint32(cC)>>9) & 1
	eR = base.I32_extend16_s(cC<<8) >> 14
	R = cC
	aZ = 0
	D = eR & 65535
	a0 = eR
	goto az
aA:
	switch D {
	case 0:
		cF = aZ
		goto aI
	case 1:
		eY = aZ
		goto aF
	default:
	}
	eS = base.B2i32(D == 65535)
	if D == 65535 {
		e3 = eS
		e4 = D
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	cD = eS
	goto aB
aC:
	kK = m.G1
	if kK == 2 {
		goto df
	}
	cE = 25295200
	a1 = c
dg:
	kR = m.G1
	if kR == 2 {
		goto dh
	}
	eU = 0
di:
	kY = m.G1
	if kY == 0 {
		goto dj
	}
dk:
	k0 = m.G1
	eW = 0
	if base.B2i32(k0 == eW)|base.B2i32(eU == eW) != 0 {
		goto dl
	}
dm:
	k2 = m.G1
	if k2 == 0 {
		goto dn
	}
do:
	lc = m.G1
	if lc == 1 {
		g = R
		h = f
		i = cD
		j = D
		k = a0
		l = e
		n = 7
		goto a
	}
	goto aD
df:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 8
	kO = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(eT)))
	kQ = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	cE = kP
	a1 = kQ
	goto dg
dp:
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = 0
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 + 4
	k8 = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = cE
	*(*int32)(unsafe.Add(a, uint32(eX)+4)) = a1
	k9 = m.G2
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(k9))) = lb + 8
	goto do
dh:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 4
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	eU = kX
	goto di
dj:
	kZ = m.G0
	eV = kZ - 16
	m.G0 = eV
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = a1
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn5127(m, cE, a1)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == 1 {
		goto dp
	}
	goto dm
dn:
	m.StepsLeft = b - 1
	Fn5130(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	eZ = eY
	goto aH
aJ:
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cF != 0 {
		goto dq
	}
	e1 = -1
dr:
	*(*uint8)(unsafe.Add(a, uint32(e0+45))) = uint8(e1)
	e2 = e0
	goto aK
dq:
	e1 = 1
	goto dr
aM:
	lh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	li = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if li != 0 {
		goto ds
	}
	e5 = 0
dt:
	a2 = c + 24
	a3 = lh
	S = e5
	goto aN
ds:
	e5 = c + 20
	goto dt
aO:
	cG = 0
	lk = m.G1
	if lk == 2 {
		goto du
	}
	a4 = a2
	a5 = a3
	cH = S
	cI = cG
	cJ = cG
dv:
	lu = m.G1
	if lu == 2 {
		goto dw
	}
	cK = cG
dx:
	lB = m.G1
	e6 = 0
	if base.B2i32(lB == e6)|base.B2i32(cK == e6) != 0 {
		goto dy
	}
	ak = cI
dz:
	lE = m.G1
	lF = m.G1
	if lF != 0 {
		goto dA
	}
	e8 = base.B2i32(ak != 2)
dB:
	if e8 != 0 {
		goto dC
	}
	e9 = 1
dD:
	if e9 != 0 {
		goto dE
	}
	fc = ak
dF:
	lJ = m.G1
	if lJ == 0 {
		goto dG
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lT = m.G1
	if lT == 1 {
		g = R
		h = f
		i = a2
		j = a3
		k = S
		l = e
		n = 8
		goto a
	}
	a6 = ff
	goto aP
du:
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln - 20
	lo = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(lo)))
	lp = *(*int32)(unsafe.Add(a, uint32(aj)))
	lq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	lr = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a4 = lp
	a5 = lt
	cH = lq
	cI = lr
	cJ = ls
	goto dv
w:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = fe
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + 4
	lP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a4
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = fd
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = cJ
	lQ = m.G2
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lS + 20
	ff = 0
	goto v
dw:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 4
	ly = m.G2
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	cK = lA
	goto dx
dy:
	e7 = 0
	m.StepsLeft = b - 1
	lC = Fn6926(m, a4, a5, e7)
	a = m.M
	b = m.StepsLeft
	lD = m.G1
	if lD == 1 {
		fd = cI
		fe = e7
		goto w
	}
	ak = lC
	goto dz
dA:
	e8 = cJ
	goto dB
dC:
	e9 = lE
	goto dD
dE:
	lG = m.G1
	if base.B2i32(lG == 0)|base.B2i32(cK == 1) != 0 {
		goto dH
	}
	fb = ak
dI:
	fc = fb
	goto dF
dH:
	m.StepsLeft = b - 1
	lH = Fn6929(m, a4, a5, cH)
	a = m.M
	b = m.StepsLeft
	fa = 1
	lI = m.G1
	if lI == fa {
		fd = ak
		fe = fa
		goto w
	}
	fb = lH
	goto dI
dG:
	ff = fc
	goto v
aQ:
	am = a3
	goto aR
aS:
	if am != 0 {
		f1 = R
		W = a6
		au = am
		av = S
		goto bl
	}
	a7 = base.B2i32(R&512 == 0)
	E = c + 56
	goto aT
aU:
	if a7 != 0 {
		ap = a7
		aq = am
		T = S
		goto e
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	lX = *(*int32)(unsafe.Add(a, uint32(c)+96))
	lY = *(*int32)(unsafe.Add(a, uint32(lX+380)))
	lZ = *(*int32)(unsafe.Add(a, _consts[63]))
	a8 = *(*int32)(unsafe.Add(a, uint32(lZ+560)))
	a9 = lY - 1
	if a9 < 0 {
		ap = a8
		aq = a9
		T = cL
		goto e
	}
	if a8&-3 == 0 {
		ap = a8
		aq = a9
		T = cL
		goto e
	}
	l3 = *(*int32)(unsafe.Add(a, _consts[63]))
	l4 = *(*int32)(unsafe.Add(a, uint32(l3+572)))
	if l4&8 != 0 {
		goto dJ
	}
	fg = a9
dK:
	an = a8
	ba = fg
	ao = cL
	goto aV
dJ:
	fg = 0
	goto dK
aW:
	m.StepsLeft = b - 1
	l6 = Fn10368(m, ba)
	a = m.M
	b = m.StepsLeft
	l7 = m.G1
	if l7 == 1 {
		g = an
		h = f
		i = E
		j = ba
		k = ao
		l = e
		n = 9
		goto a
	}
	bb = l6
	goto aX
aY:
	m.StepsLeft = b - 1
	l9 = Fn6067(m, an, ao, bb)
	a = m.M
	b = m.StepsLeft
	ma = m.G1
	if ma == 1 {
		g = an
		h = f
		i = E
		j = bb
		k = ao
		l = e
		n = 10
		goto a
	}
	fh = l9
	goto aZ
a0:
	fi = 0
	mc = m.G1
	if mc == 2 {
		goto dL
	}
	bc = 25331995
	F = 6
	fj = fi
dM:
	mk = m.G1
	if mk == 2 {
		goto dN
	}
	bd = fi
dO:
	mr = m.G1
	if mr == 0 {
		goto dP
	}
	r = fj
dQ:
	mt = m.G1
	if mt == 0 {
		goto dR
	}
	cO = bc
dS:
	mu = m.G1
	fl = 0
	if base.B2i32(mu == fl)|base.B2i32(bd == fl) != 0 {
		goto dT
	}
dU:
	mw = m.G1
	if mw == 0 {
		goto dV
	}
	be = cO
x:
	mx = m.G1
	if mx == 0 {
		goto dW
	}
	bf = be
dX:
	mA = m.G1
	if base.B2i32(mA == 0)|base.B2i32(bd == 1) != 0 {
		goto dY
	}
	cP = bf
dZ:
	mD = m.G1
	if mD == 0 {
		goto d0
	}
	bg = cP
	cQ = F
d1:
	mE = m.G1
	if base.B2i32(mE == 0)|base.B2i32(bd == 2) != 0 {
		goto d2
	}
	fn = bg
d3:
	mH = m.G1
	if mH == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	mR = m.G1
	if mR == 1 {
		g = ap
		h = f
		i = E
		j = aq
		k = T
		l = e
		n = 11
		goto a
	}
	bh = fo
	goto a1
dL:
	md = m.G2
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(md))) = mf - 12
	mg = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(mg)))
	mh = *(*int32)(unsafe.Add(a, uint32(cM)))
	mi = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	mj = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	bc = mh
	F = mj
	fj = mi
	goto dM
h:
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mJ))) = cT
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 4
	mN = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = r
	mO = m.G2
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mQ + 12
	fo = 0
	goto y
dN:
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn - 4
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	bd = mq
	goto dO
dP:
	ms = m.G0
	cN = ms - 32
	m.G0 = cN
	*(*int32)(unsafe.Add(a, uint32(cN)+12)) = 1610612736
	r = cN
	goto dQ
dR:
	if bc != 0 {
		be = bc
		goto x
	}
	fk = 25404899
	if F == 0 {
		be = fk
		goto x
	}
	cO = fk
	goto dS
dT:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
	a = m.M
	b = m.StepsLeft
	mv = m.G1
	if mv == 1 {
		cR = cO
		cS = F
		cT = 0
		goto h
	}
	goto dU
dV:
	base.Wasm_trap_unreachable()
	for {
	}
dW:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = F
	my = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = my
	mz = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+30)) = uint16(mz)
	bf = r + 4
	goto dX
dY:
	m.StepsLeft = b - 1
	mB = Fn9558(m, bf)
	a = m.M
	b = m.StepsLeft
	fm = 1
	mC = m.G1
	if mC == fm {
		cR = bf
		cS = F
		cT = fm
		goto h
	}
	cP = mB
	goto dZ
d0:
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cP
	bg = r + 4
	cQ = r + 30
	goto d1
d2:
	m.StepsLeft = b - 1
	mF = Fn9532(m, 28519984, bg, cQ)
	a = m.M
	b = m.StepsLeft
	mG = m.G1
	if mG == 1 {
		cR = bg
		cS = cQ
		cT = 2
		goto h
	}
	fn = mF
	goto d3
d4:
	m.G0 = r + 32
	fo = fn
	goto y
a2:
	mT = *(*int32)(unsafe.Add(a, uint32(c)+196))
	U = mT
	goto a3
a4:
	fp = 2
	fq = 0
	mV = m.G1
	if mV == fp {
		goto d5
	}
	bj = fp
	bk = U
	bl = 1
	cV = fq
d6:
	m4 = m.G1
	if m4 == 2 {
		goto d7
	}
	cW = fq
d8:
	nb = m.G1
	fr = 0
	if base.B2i32(nb == fr)|base.B2i32(cW == fr) != 0 {
		goto d9
	}
	cX = cV
ea:
	if bl != 0 {
		goto eb
	}
	fs = 1
ec:
	ne = m.G1
	if ne != 0 {
		goto ed
	}
	cY = fs
ee:
	nf = m.G1
	if base.B2i32(nf == 0)|base.B2i32(cW == 1) != 0 {
		goto ef
	}
	fu = bj
eg:
	ni = m.G1
	if ni == 0 {
		goto eh
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ns = m.G1
	if ns == 1 {
		g = bh
		h = f
		i = E
		j = U
		k = T
		l = e
		n = 12
		goto a
	}
	z = fy
	goto a5
d5:
	mW = m.G2
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = mY - 16
	mZ = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	m1 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	m2 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	m3 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bj = m0
	bk = m3
	bl = m1
	cV = m2
	goto d6
A:
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(nk))) = fx
	nl = m.G2
	nm = m.G2
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	*(*int32)(unsafe.Add(a, uint32(nl))) = nn + 4
	no = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(no)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bj
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = fv
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = fw
	np = m.G2
	nq = m.G2
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(np))) = nr + 16
	fy = 0
	goto z
d7:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 4
	m8 = m.G2
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)))
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	cW = na
	goto d8
d9:
	m.StepsLeft = b - 1
	nc = Fn4625(m, bk)
	a = m.M
	b = m.StepsLeft
	nd = m.G1
	if nd == 1 {
		fv = bl
		fw = cV
		fx = 0
		goto A
	}
	cX = nc
	goto ea
eb:
	fs = 2
	goto ec
ed:
	cY = bl
	goto ee
ef:
	m.StepsLeft = b - 1
	ng = Fn5488(m, bj, bk, cX, cY)
	a = m.M
	b = m.StepsLeft
	ft = 1
	nh = m.G1
	if nh == ft {
		fv = cY
		fw = cX
		fx = ft
		goto A
	}
	fu = ng
	goto eg
eh:
	fy = fu
	goto z
a6:
	*(*int64)(unsafe.Add(a, uint32(c)+228)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+220)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = c + 188
	bn = c + 200
	bo = c + 16
	goto a7
a8:
	m.StepsLeft = b - 1
	nv = Fn5315(m, 3487, bn, bo)
	a = m.M
	b = m.StepsLeft
	nw = m.G1
	if nw == 1 {
		g = bn
		h = f
		i = bo
		j = U
		k = z
		l = e
		n = 13
		goto a
	}
	fz = nv
	goto a9
ba:
	ny = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+200))
	ar = nz
	G = ny
	bp = c + 24
	goto bb
bc:
	cZ = 0
	nB = m.G1
	if nB == 2 {
		goto ei
	}
	o = bp
	fA = cZ
	fB = cZ
ej:
	nJ = m.G1
	if nJ == 2 {
		goto ek
	}
	c1 = cZ
el:
	nQ = m.G1
	if nQ == 0 {
		goto em
	}
	bq = fA
	br = fB
en:
	nZ = m.G1
	if nZ == 0 {
		goto eo
	}
	bs = br
ep:
	n1 = m.G1
	fF = 0
	if base.B2i32(n1 == fF)|base.B2i32(c1 == fF) != 0 {
		goto eq
	}
er:
	fG = bs
es:
	n3 = m.G1
	if n3 == 0 {
		goto et
	}
	c2 = bq
	c3 = fG
eu:
	n4 = m.G1
	if n4 == 0 {
		goto ev
	}
	c4 = o
ew:
	n6 = m.G1
	if base.B2i32(n6 == 0)|base.B2i32(c1 == 1) != 0 {
		goto ex
	}
i:
	oh = m.G1
	if oh == 1 {
		g = ar
		h = f
		i = G
		j = bp
		k = z
		l = e
		n = 14
		goto a
	}
	goto bd
ei:
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE - 12
	nF = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(nF)))
	nG = *(*int32)(unsafe.Add(a, uint32(c0)))
	nH = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	o = nG
	fA = nI
	fB = nH
	goto ej
B:
	n8 = m.G2
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	*(*int32)(unsafe.Add(a, uint32(n9))) = fM
	oa = m.G2
	ob = m.G2
	oc = *(*int32)(unsafe.Add(a, uint32(ob)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = oc + 4
	od = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(od)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fJ
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = fL
	*(*int32)(unsafe.Add(a, uint32(c5)+8)) = fK
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og + 12
	goto i
ek:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 4
	nN = m.G2
	nO = *(*int32)(unsafe.Add(a, uint32(nN)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	c1 = nP
	goto el
em:
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(o+152))))
	if nR != 1 {
		goto C
	}
	nS = *(*int32)(unsafe.Add(a, uint32(o+116)))
	nT = *(*int32)(unsafe.Add(a, uint32(o+72)))
	m.StepsLeft = b - 1
	nU = Fn11973(m, nT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, nS, nU<<2)
	a = m.M
	b = m.StepsLeft
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(o+128))))
	if nV != 1 {
		goto C
	}
	nW = *(*int32)(unsafe.Add(a, uint32(o+120)))
	m.StepsLeft = b - 1
	Fn5766(m, nW)
	a = m.M
	b = m.StepsLeft
C:
	fC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if fC != 0 {
		goto ey
	}
ez:
	nX = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn11649(m, nX)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if fD != 0 {
		goto eA
	}
eB:
	nY = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	Fn11905(m, nY)
	a = m.M
	b = m.StepsLeft
	fE = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bq = fE
	br = base.B2i32(fE == 0)
	goto en
ey:
	m.StepsLeft = b - 1
	Fn12015(m, fC)
	a = m.M
	b = m.StepsLeft
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn12307(m, fD)
	a = m.M
	b = m.StepsLeft
	goto eB
eo:
	if br != 0 {
		fG = br
		goto es
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(o+24)))
	bs = n0
	goto ep
eq:
	m.StepsLeft = b - 1
	Fn9614(m, bs, bq)
	a = m.M
	b = m.StepsLeft
	n2 = m.G1
	if n2 == 1 {
		fJ = o
		fK = bq
		fL = bs
		fM = 0
		goto B
	}
	goto er
et:
	fH = *(*int32)(unsafe.Add(a, uint32(o+20)))
	c2 = fH
	c3 = base.B2i32(fH == 0)
	goto eu
ev:
	if c3 != 0 {
		goto i
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	c4 = n5
	goto ew
ex:
	m.StepsLeft = b - 1
	Fn9614(m, c4, c2)
	a = m.M
	b = m.StepsLeft
	fI = 1
	n7 = m.G1
	if n7 == fI {
		fJ = c4
		fK = c2
		fL = c3
		fM = fI
		goto B
	}
	goto i
be:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if c6 != 0 {
		gv = ar
		gw = f
		gx = G
		dE = c6
		gy = z
		goto bB
	}
	if G != 0 {
		goto eC
	}
	fN = ar
eD:
	bt = fN
	bu = c6
	goto bf
eC:
	fN = 0
	goto eD
bg:
	c7 = 0
	ok = m.G1
	if ok == 2 {
		goto eE
	}
	A = bt
	fO = c7
	c9 = c7
eF:
	os = m.G1
	if os == 2 {
		goto eG
	}
	as = c7
eH:
	oz = m.G1
	if oz == 0 {
		goto eI
	}
	bv = fO
eJ:
	oB = m.G1
	fP = 0
	if base.B2i32(oB == fP)|base.B2i32(as == fP) != 0 {
		goto eK
	}
	s = bv
eL:
	oE = m.G1
	if oE == 0 {
		goto eM
	}
	at = c9
eN:
	oH = m.G1
	if oH == 0 {
		goto eO
	}
eP:
	oI = m.G1
	if base.B2i32(oI == 0)|base.B2i32(as == 1) != 0 {
		goto eQ
	}
j:
	oK = m.G1
	if oK != 0 {
		goto eR
	}
	bw = base.B2i32(s == 0)
eS:
	oL = m.G1
	if oL == 0 {
		goto eT
	}
eU:
	oN = m.G1
	if base.B2i32(oN == 0)|base.B2i32(as == 2) != 0 {
		goto eV
	}
c:
	oP = m.G1
	if base.B2i32(oP == 0)|base.B2i32(as == 3) != 0 {
		goto eW
	}
eX:
	oS = m.G1
	if oS == 0 {
		goto eY
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	o2 = m.G1
	if o2 == 1 {
		g = bt
		h = f
		i = G
		j = bu
		k = z
		l = e
		n = 15
		goto a
	}
	bB = fT
	goto bh
eE:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 12
	oo = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = *(*int32)(unsafe.Add(a, uint32(c8)))
	oq = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	or = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	A = op
	fO = or
	c9 = oq
	goto eF
d:
	oT = m.G2
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	*(*int32)(unsafe.Add(a, uint32(oU))) = bA
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX + 4
	oY = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(oY)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bx
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(da)+8)) = bz
	oZ = m.G2
	o0 = m.G2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	*(*int32)(unsafe.Add(a, uint32(oZ))) = o1 + 12
	fT = 0
	goto D
eG:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	as = oy
	goto eH
eI:
	oA = *(*int32)(unsafe.Add(a, _consts[69]))
	bv = oA
	goto eJ
eK:
	m.StepsLeft = b - 1
	oC = Fn5675(m, bv, 4, 27768804)
	a = m.M
	b = m.StepsLeft
	oD = m.G1
	if oD == 1 {
		bx = A
		by = bv
		bz = c9
		bA = 0
		goto d
	}
	s = oC
	goto eL
eM:
	fQ = s + 20
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if oF&1 != 0 {
		goto eZ
	}
	oG = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = oG
e0:
	*(*int32)(unsafe.Add(a, uint32(fR))) = A
	at = base.B2i32(A == 0)
	goto eN
eZ:
	fR = fQ
	goto e0
eO:
	if at != 0 {
		goto j
	}
	if A&3 != 0 {
		goto j
	}
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn5669(m, s, A)
	a = m.M
	b = m.StepsLeft
	fS = 1
	oJ = m.G1
	if oJ == fS {
		bx = A
		by = s
		bz = at
		bA = fS
		goto d
	}
	goto j
eR:
	bw = A
	goto eS
eT:
	if bw != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if oM&8 != 0 {
		goto c
	}
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn10641(m, s)
	a = m.M
	b = m.StepsLeft
	oO = m.G1
	if oO == 1 {
		bx = bw
		by = s
		bz = at
		bA = 2
		goto d
	}
	goto c
eW:
	m.StepsLeft = b - 1
	oQ = Fn8396(m, s)
	a = m.M
	b = m.StepsLeft
	oR = m.G1
	if oR == 1 {
		bx = bw
		by = s
		bz = at
		bA = 3
		goto d
	}
	goto eX
eY:
	fT = s
	goto D
bi:
	bC = 0
	o4 = m.G1
	if o4 == 2 {
		goto e1
	}
	V = f
	fU = bC
	fV = bC
e2:
	pc = m.G1
	if pc == 2 {
		goto e3
	}
	fW = bC
e4:
	pj = m.G1
	if pj == 0 {
		goto e5
	}
	dc = fU
	dd = fV
	fY = bC
e6:
	pn = m.G1
	if pn == 0 {
		goto e7
	}
	de = V
e8:
	pp = m.G1
	fZ = 0
	if base.B2i32(pp == fZ)|base.B2i32(fW == fZ) != 0 {
		goto e9
	}
E:
	ps = m.G1
	if ps == 0 {
		goto fa
	}
F:
	pC = m.G1
	if pC == 1 {
		g = bB
		h = f
		i = G
		j = bu
		k = z
		l = e
		n = 16
		goto a
	}
	goto bj
e1:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 12
	o8 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(o8)))
	o9 = *(*int32)(unsafe.Add(a, uint32(db)))
	pa = *(*int32)(unsafe.Add(a, uint32(db)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(db)+8))
	V = o9
	fU = pb
	fV = pa
	goto e2
fb:
	pt = m.G2
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = f0
	pv = m.G2
	pw = m.G2
	px = *(*int32)(unsafe.Add(a, uint32(pw)))
	*(*int32)(unsafe.Add(a, uint32(pv))) = px + 4
	py = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(py)))
	*(*int32)(unsafe.Add(a, uint32(df))) = de
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = dc
	pz = m.G2
	pA = m.G2
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	*(*int32)(unsafe.Add(a, uint32(pz))) = pB + 12
	goto F
e3:
	pd = m.G2
	pe = m.G2
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	*(*int32)(unsafe.Add(a, uint32(pd))) = pf - 4
	pg = m.G2
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = *(*int32)(unsafe.Add(a, uint32(ph)))
	fW = pi
	goto e4
e5:
	pk = *(*int32)(unsafe.Add(a, uint32(V+16)))
	pl = *(*int32)(unsafe.Add(a, uint32(V+20)))
	fX = V + 8
	pm = *(*int32)(unsafe.Add(a, uint32(fX)))
	dc = pm
	dd = fX
	fY = base.B2i32(pk&(pl^-1) == 0)
	goto e6
e7:
	if fY != 0 {
		goto E
	}
	po = *(*int32)(unsafe.Add(a, uint32(V+28)))
	de = po
	goto e8
e9:
	f0 = 0
	m.StepsLeft = b - 1
	pq = Fn10111(m, de, f0)
	a = m.M
	b = m.StepsLeft
	pr = m.G1
	if pr == 1 {
		goto fb
	}
	goto E
fa:
	*(*int32)(unsafe.Add(a, uint32(dd))) = dc + 28
	goto F
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = c + 184
	m.G0 = c + 240
	m.StepsLeft = b
	return bB
bm:
	aw = f1
	goto bn
bo:
	dg = 0
	pG = m.G1
	if pG == 2 {
		goto fc
	}
	p = aw
	f2 = dg
	f3 = dg
fd:
	pO = m.G1
	if pO == 2 {
		goto fe
	}
	di = dg
ff:
	pV = m.G1
	if pV == 0 {
		goto fg
	}
	bD = f2
	bE = f3
fh:
	p4 = m.G1
	if p4 == 0 {
		goto fi
	}
	bF = bE
fj:
	p6 = m.G1
	f7 = 0
	if base.B2i32(p6 == f7)|base.B2i32(di == f7) != 0 {
		goto fk
	}
fl:
	f8 = bF
fm:
	p8 = m.G1
	if p8 == 0 {
		goto fn
	}
	dj = bD
	dk = f8
fo:
	p9 = m.G1
	if p9 == 0 {
		goto fp
	}
	dl = p
fq:
	qb = m.G1
	if base.B2i32(qb == 0)|base.B2i32(di == 1) != 0 {
		goto fr
	}
k:
	qm = m.G1
	if qm == 1 {
		g = aw
		h = f
		i = W
		j = au
		k = av
		l = e
		n = 17
		goto a
	}
	goto bp
fc:
	pH = m.G2
	pI = m.G2
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	*(*int32)(unsafe.Add(a, uint32(pH))) = pJ - 12
	pK = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(pK)))
	pL = *(*int32)(unsafe.Add(a, uint32(dh)))
	pM = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	p = pL
	f2 = pN
	f3 = pM
	goto fd
G:
	qd = m.G2
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	*(*int32)(unsafe.Add(a, uint32(qe))) = ge
	qf = m.G2
	qg = m.G2
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	*(*int32)(unsafe.Add(a, uint32(qf))) = qh + 4
	qi = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(qi)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = gb
	*(*int32)(unsafe.Add(a, uint32(dm)+4)) = gd
	*(*int32)(unsafe.Add(a, uint32(dm)+8)) = gc
	qj = m.G2
	qk = m.G2
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	*(*int32)(unsafe.Add(a, uint32(qj))) = ql + 12
	goto k
fe:
	pP = m.G2
	pQ = m.G2
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	*(*int32)(unsafe.Add(a, uint32(pP))) = pR - 4
	pS = m.G2
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	di = pU
	goto ff
fg:
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(p+152))))
	if pW != 1 {
		goto H
	}
	pX = *(*int32)(unsafe.Add(a, uint32(p+116)))
	pY = *(*int32)(unsafe.Add(a, uint32(p+72)))
	m.StepsLeft = b - 1
	pZ = Fn11973(m, pY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5863(m, pX, pZ<<2)
	a = m.M
	b = m.StepsLeft
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+128))))
	if p0 != 1 {
		goto H
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(p+120)))
	m.StepsLeft = b - 1
	Fn5766(m, p1)
	a = m.M
	b = m.StepsLeft
H:
	f4 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if f4 != 0 {
		goto fs
	}
ft:
	p2 = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn11649(m, p2)
	a = m.M
	b = m.StepsLeft
	f5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if f5 != 0 {
		goto fu
	}
fv:
	p3 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	m.StepsLeft = b - 1
	Fn11905(m, p3)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bD = f6
	bE = base.B2i32(f6 == 0)
	goto fh
fs:
	m.StepsLeft = b - 1
	Fn12015(m, f4)
	a = m.M
	b = m.StepsLeft
	goto ft
fu:
	m.StepsLeft = b - 1
	Fn12307(m, f5)
	a = m.M
	b = m.StepsLeft
	goto fv
fi:
	if bE != 0 {
		f8 = bE
		goto fm
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	bF = p5
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn9614(m, bF, bD)
	a = m.M
	b = m.StepsLeft
	p7 = m.G1
	if p7 == 1 {
		gb = p
		gc = bD
		gd = bF
		ge = 0
		goto G
	}
	goto fl
fn:
	f9 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	dj = f9
	dk = base.B2i32(f9 == 0)
	goto fo
fp:
	if dk != 0 {
		goto k
	}
	qa = *(*int32)(unsafe.Add(a, uint32(p+16)))
	dl = qa
	goto fq
fr:
	m.StepsLeft = b - 1
	Fn9614(m, dl, dj)
	a = m.M
	b = m.StepsLeft
	ga = 1
	qc = m.G1
	if qc == ga {
		gb = dl
		gc = dj
		gd = dk
		ge = ga
		goto G
	}
	goto k
bq:
	bG = 0
	qo = m.G1
	if qo == 2 {
		goto fw
	}
	X = f
	gf = bG
	gg = bG
fx:
	qw = m.G1
	if qw == 2 {
		goto fy
	}
	gh = bG
fz:
	qD = m.G1
	if qD == 0 {
		goto fA
	}
	do = gf
	dp = gg
	gj = bG
fB:
	qH = m.G1
	if qH == 0 {
		goto fC
	}
	dq = X
fD:
	qJ = m.G1
	gk = 0
	if base.B2i32(qJ == gk)|base.B2i32(gh == gk) != 0 {
		goto fE
	}
I:
	qM = m.G1
	if qM == 0 {
		goto fF
	}
J:
	qW = m.G1
	if qW == 1 {
		g = aw
		h = f
		i = W
		j = au
		k = av
		l = e
		n = 18
		goto a
	}
	goto br
fw:
	qp = m.G2
	qq = m.G2
	qr = *(*int32)(unsafe.Add(a, uint32(qq)))
	*(*int32)(unsafe.Add(a, uint32(qp))) = qr - 12
	qs = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(qs)))
	qt = *(*int32)(unsafe.Add(a, uint32(dn)))
	qu = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	X = qt
	gf = qv
	gg = qu
	goto fx
fG:
	qN = m.G2
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	*(*int32)(unsafe.Add(a, uint32(qO))) = gl
	qP = m.G2
	qQ = m.G2
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	*(*int32)(unsafe.Add(a, uint32(qP))) = qR + 4
	qS = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(qS)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	*(*int32)(unsafe.Add(a, uint32(dr)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(dr)+8)) = do
	qT = m.G2
	qU = m.G2
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	*(*int32)(unsafe.Add(a, uint32(qT))) = qV + 12
	goto J
fy:
	qx = m.G2
	qy = m.G2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	*(*int32)(unsafe.Add(a, uint32(qx))) = qz - 4
	qA = m.G2
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	gh = qC
	goto fz
fA:
	qE = *(*int32)(unsafe.Add(a, uint32(X+16)))
	qF = *(*int32)(unsafe.Add(a, uint32(X+20)))
	gi = X + 8
	qG = *(*int32)(unsafe.Add(a, uint32(gi)))
	do = qG
	dp = gi
	gj = base.B2i32(qE&(qF^-1) == 0)
	goto fB
fC:
	if gj != 0 {
		goto I
	}
	qI = *(*int32)(unsafe.Add(a, uint32(X+28)))
	dq = qI
	goto fD
fE:
	gl = 0
	m.StepsLeft = b - 1
	qK = Fn10111(m, dq, gl)
	a = m.M
	b = m.StepsLeft
	qL = m.G1
	if qL == 1 {
		goto fG
	}
	goto I
fF:
	*(*int32)(unsafe.Add(a, uint32(dp))) = do + 28
	goto J
bs:
	gm = c + 184
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = gm
	qY = *(*int32)(unsafe.Add(a, uint32(gm)))
	ds = qY
	goto bt
bu:
	q0 = m.G1
	if q0 == 2 {
		goto fH
	}
	dt = W
fI:
	q7 = m.G1
	q8 = m.G1
	if q8 == 2 {
		goto fJ
	}
	gn = 0
fK:
	if base.B2i32(q7 == 0)|base.B2i32(gn == 0) != 0 {
		goto fL
	}
fM:
	rg = m.G1
	if rg == 0 {
		goto fN
	}
fO:
	rr = m.G1
	if rr == 1 {
		g = ds
		h = f
		i = W
		j = au
		k = av
		l = e
		n = 19
		goto a
	}
	goto bv
fH:
	q1 = m.G2
	q2 = m.G2
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	*(*int32)(unsafe.Add(a, uint32(q1))) = q3 - 4
	q4 = m.G2
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)))
	dt = q6
	goto fI
fP:
	rh = m.G2
	ri = *(*int32)(unsafe.Add(a, uint32(rh)))
	*(*int32)(unsafe.Add(a, uint32(ri))) = 0
	rj = m.G2
	rk = m.G2
	rl = *(*int32)(unsafe.Add(a, uint32(rk)))
	gp = 4
	*(*int32)(unsafe.Add(a, uint32(rj))) = rl + gp
	rm = m.G2
	rn = *(*int32)(unsafe.Add(a, uint32(rm)))
	*(*int32)(unsafe.Add(a, uint32(rn))) = dt
	ro = m.G2
	rp = m.G2
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(ro))) = rq + gp
	goto fO
fJ:
	q9 = m.G2
	ra = m.G2
	rb = *(*int32)(unsafe.Add(a, uint32(ra)))
	*(*int32)(unsafe.Add(a, uint32(q9))) = rb - 4
	rc = m.G2
	rd = *(*int32)(unsafe.Add(a, uint32(rc)))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	gn = re
	goto fK
fL:
	m.StepsLeft = b - 1
	Fn5297(m, dt, 6, 10)
	a = m.M
	b = m.StepsLeft
	rf = m.G1
	if rf == 1 {
		goto fP
	}
	goto fM
fN:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	gq = 2
	ru = m.G1
	if ru == gq {
		goto fQ
	}
	bI = bH
	dz = 1
	dA = gq
fR:
	rC = m.G1
	if rC == 2 {
		goto fS
	}
	dB = 0
fT:
	rJ = m.G1
	gr = 0
	if base.B2i32(rJ == gr)|base.B2i32(dB == gr) != 0 {
		goto fU
	}
	dC = bI
fV:
	rM = m.G1
	if base.B2i32(rM == 0)|base.B2i32(dB == 1) != 0 {
		goto fW
	}
fX:
	rO = m.G1
	if rO == 0 {
		goto fY
	}
fZ:
	rY = m.G1
	if rY == 1 {
		g = bH
		h = du
		i = dv
		j = dw
		k = dx
		l = e
		n = 20
		goto a
	}
	goto bz
fQ:
	rv = m.G2
	rw = m.G2
	rx = *(*int32)(unsafe.Add(a, uint32(rw)))
	*(*int32)(unsafe.Add(a, uint32(rv))) = rx - 12
	ry = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(ry)))
	rz = *(*int32)(unsafe.Add(a, uint32(dy)))
	rA = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	bI = rz
	dz = rA
	dA = rB
	goto fR
K:
	rP = m.G2
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	*(*int32)(unsafe.Add(a, uint32(rQ))) = gu
	rR = m.G2
	rS = m.G2
	rT = *(*int32)(unsafe.Add(a, uint32(rS)))
	*(*int32)(unsafe.Add(a, uint32(rR))) = rT + 4
	rU = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(rU)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = gt
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = dz
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = dA
	rV = m.G2
	rW = m.G2
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	*(*int32)(unsafe.Add(a, uint32(rV))) = rX + 12
	goto fZ
fS:
	rD = m.G2
	rE = m.G2
	rF = *(*int32)(unsafe.Add(a, uint32(rE)))
	*(*int32)(unsafe.Add(a, uint32(rD))) = rF - 4
	rG = m.G2
	rH = *(*int32)(unsafe.Add(a, uint32(rG)))
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	dB = rI
	goto fT
fU:
	m.StepsLeft = b - 1
	rK = Fn10881(m, bI, dz, dA)
	a = m.M
	b = m.StepsLeft
	rL = m.G1
	if rL == 1 {
		gt = bI
		gu = 0
		goto K
	}
	dC = rK
	goto fV
fW:
	m.StepsLeft = b - 1
	Fn5273(m, dC)
	a = m.M
	b = m.StepsLeft
	gs = 1
	rN = m.G1
	if rN == gs {
		gt = dC
		gu = gs
		goto K
	}
	goto fX
fY:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	dF = 0
	r1 = m.G1
	if r1 == 2 {
		goto f0
	}
	ax = dE
	gA = dF
f1:
	r8 = m.G1
	if r8 == 2 {
		goto f2
	}
	dG = dF
f3:
	sf = m.G1
	if sf == 0 {
		goto f4
	}
	ay = gA
	gC = dF
f5:
	sh = m.G1
	if sh == 0 {
		goto f6
	}
f7:
	si = m.G1
	gD = 0
	if base.B2i32(si == gD)|base.B2i32(dG == gD) != 0 {
		goto f8
	}
f9:
	sk = m.G1
	if sk == 0 {
		goto ga
	}
gb:
	sl = m.G1
	if sl == 0 {
		goto gc
	}
	dH = ay
gd:
	sn = m.G1
	if base.B2i32(sn == 0)|base.B2i32(dG == 1) != 0 {
		goto ge
	}
gf:
	sp = m.G1
	if sp == 0 {
		goto gg
	}
gh:
	sz = m.G1
	if sz == 1 {
		g = gv
		h = gw
		i = gx
		j = dE
		k = gy
		l = e
		n = 21
		goto a
	}
	goto bD
f0:
	r2 = m.G2
	r3 = m.G2
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	*(*int32)(unsafe.Add(a, uint32(r2))) = r4 - 8
	r5 = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(r5)))
	r6 = *(*int32)(unsafe.Add(a, uint32(gz)))
	r7 = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	ax = r6
	gA = r7
	goto f1
L:
	sq = m.G2
	sr = *(*int32)(unsafe.Add(a, uint32(sq)))
	*(*int32)(unsafe.Add(a, uint32(sr))) = gG
	ss = m.G2
	st = m.G2
	su = *(*int32)(unsafe.Add(a, uint32(st)))
	*(*int32)(unsafe.Add(a, uint32(ss))) = su + 4
	sv = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(sv)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = ax
	*(*int32)(unsafe.Add(a, uint32(gH)+4)) = gF
	sw = m.G2
	sx = m.G2
	sy = *(*int32)(unsafe.Add(a, uint32(sx)))
	*(*int32)(unsafe.Add(a, uint32(sw))) = sy + 8
	goto gh
f2:
	r9 = m.G2
	sa = m.G2
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	*(*int32)(unsafe.Add(a, uint32(r9))) = sb - 4
	sc = m.G2
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	se = *(*int32)(unsafe.Add(a, uint32(sd)))
	dG = se
	goto f3
f4:
	sg = m.G0
	gB = sg - 16
	m.G0 = gB
	ay = gB
	gC = base.B2i32(4294967287 < uint32(ax-9))
	goto f5
f6:
	if gC != 0 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	goto f7
f8:
	m.StepsLeft = b - 1
	Fn5129(m, 25296024, ay)
	a = m.M
	b = m.StepsLeft
	sj = m.G1
	if sj == 1 {
		gF = ay
		gG = 0
		goto L
	}
	goto f9
ga:
	base.Wasm_trap_unreachable()
	for {
	}
gc:
	m.StepsLeft = b - 1
	sm = Fn5283(m)
	a = m.M
	b = m.StepsLeft
	dH = sm
	goto gd
ge:
	m.StepsLeft = b - 1
	Fn5308(m, dH, ax)
	a = m.M
	b = m.StepsLeft
	gE = 1
	so = m.G1
	if so == gE {
		gF = dH
		gG = gE
		goto L
	}
	goto gf
gg:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, eo, ep, eq, er, es, q, et, eu, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, eF, n, t, j, l, g, ae, z, cp, Z, an, cq, cr int32
	var cs, eG, eH, eI, eJ, eK, eL, eM, y, eN, eO, ct, cu, eP, eQ, cv int32
	var ao, d, k, af, eR, bi, aa, eS, aF, bj, eT, bk, cw, bl, cx, cy int32
	var cz, cA, o, cB, U, aG, eU, eV, aH, eW, ap, eX, cC, eY, eZ, aq int32
	var e0, cD, bm, e1, aI, cE, bn, bo, bp, bq, e2, aJ, cF, cG, br, bs int32
	var e3, bt, cH, aK, cI, e4, aL, e5, ag, bu, e6, e7, cJ, e8, ar, e9 int32
	var aM, as, at, bv, fa, fb, bw, h, fc, aN, bx, cK, fd, by, cL, bz int32
	var cM, cN, cO, cP, cQ, V, aO, fe, ff, aP, fg, au, fh, fi, fj, av int32
	var fk, cR, bA, fl, aQ, cS, bB, bC, bD, bE, fm, ah, cT, cU, bF, bG int32
	var fn, aR, fo, aS, cV, fp, aT, fq, ai, bH, fr, fs, ft, aw, fu, aU int32
	var aV, aW, fv, cW, s, A, B, u, fw, bI, cX, cY, cZ, bJ, bK, fx int32
	var fy, fz, c0, c, p, f, i, e, fA, c1, c2, aX, ax, fB, fC, c3 int32
	var ay, fD, c4, c5, c6, c7, c8, aY, aZ, a0, a1, aj, ak, al, fE, c9 int32
	var fF, W, fG, fH, fI, fJ, fK, C, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, v, az, bL, a2, bM, da, db, dc, bN, fU, fV, fW, fX, fY, fZ int32
	var f0, bO, f1, f2, dd, f3, f4, f5, de, df, f6, f7, a3, a4, bP, bQ int32
	var f8, dg, f9, ga, dh, gb, di, gc, gd, dj, ge, gf, gg, a5, bR, bS int32
	var bT, gh, gi, dk, gj, dl, gk, dm, dn, do, dp, dq, gl, gm, gn, gp int32
	var gq, gr, D, gs, gt, gu, gv, gw, gx, dr, a6, gy, ds, dt, aA, ab int32
	var E, gz, du, gA, X, gB, gC, gD, gE, gF, F, gG, gH, gI, gJ, gK int32
	var gL, gM, gN, gO, w, aB, bU, a7, bV, dv, dw, dx, bW, gP, gQ, gR int32
	var gS, gT, gU, gV, bX, gW, gX, dy, gY, gZ, g0, dz, dA, g1, g2, a8 int32
	var a9, bY, bZ, g3, dB, g4, g5, dC, g6, dD, g7, g8, dE, g9, ha, hb int32
	var ba, b0, b1, b2, hc, hd, dF, he, dG, hf, dH, dI, dJ, dK, dL, hg int32
	var hh, hi, hj, hk, hl, G, hm, hn, ho, hp, hq, hr, dM, dN, hs, ac int32
	var am, aC, bb, ht, hu, hv, hw, hx, hy, b3, hz, hA, hB, bc, b4, b5 int32
	var hC, hD, hE, hF, hG, hH, hI, hJ, dO, dP, hK, hL, dQ, hM, hN, hO int32
	var hP, hQ, hR, hS, b6, hT, hU, hV, dR, hW, aD, hX, dS, dT, bd, dU int32
	var dV, hY, dW, hZ, dX, dY, b7, b8, b9, ca, cb, cc, h0, cd, ce, dZ int32
	var d0, d1, d2, d3, cf, h1, d4, d5, h2, d6, h3, ad, h4, h5, h6, h7 int32
	var h8, H, h9, ia, ib, ic, id, ie, ig, ih, ii, x, aE, cg, be, ch int32
	var d7, d8, d9, ci, ij, ik, il, im, in, io, ip, cj, iq, ir, ea, is int32
	var it, iu, eb, ec, iv, iw, bf, bg, ck, cl, ix, ed, iy, iz, ee, iA int32
	var ef, iB, iC, eg, iD, iE, iF, bh, cm, cn, co, iG, iH, eh, iI, ei int32
	var iJ, ej, ek, el, em, en, iK, iL, iM, iN, iO, iP, I, iQ, iR, iS int32
	var iT, iU, J, K, L, N, O, P, Q, R, S, T, iV, iW, iX, iY int32
	var iZ, i0, r, i1, i2, i3 int32
	Y = 0
	eo = m.G1
	if eo == 2 {
		goto q
	}
	n = l0
	t = l1
	j = l2
	l = l3
	g = l4
	ae = l5
	z = l6
	cp = Y
	Z = Y
	an = Y
	cq = Y
	cr = Y
	cs = Y
r:
	eG = m.G1
	if eG == 2 {
		goto s
	}
	y = Y
t:
	eN = m.G1
	if eN == 0 {
		goto u
	}
	ao = cp
	d = cq
	k = cr
	af = cs
v:
	eR = m.G1
	if eR == 0 {
		goto w
	}
	cy = ae
	cz = ao
	cA = Z
	o = an
x:
	cB = cy
	U = cz
	aG = cA
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = m.G1
	if eU == 0 {
		goto z
	}
	aH = cB
A:
	eW = m.G1
	if eW == 0 {
		goto B
	}
	ap = aH
C:
	eX = m.G1
	cC = 0
	if base.B2i32(eX == cC)|base.B2i32(y == cC) != 0 {
		goto D
	}
	aq = aG
E:
	e0 = m.G1
	if e0 == 0 {
		goto F
	}
	cD = ap
	bm = aq
G:
	e1 = m.G1
	if e1 == 0 {
		goto H
	}
	bo = cD
	bp = U
	bq = bm
I:
	e2 = m.G1
	if e2 == 0 {
		c = bo
		p = bp
		f = bq
		i = o
		e = d
		goto a
	}
	aJ = bo
	cF = bp
	cG = bq
J:
	br = cF
	bs = cG
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = m.G1
	if e3 == 0 {
		goto L
	}
	ag = br
	bu = bs
M:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(y == 1) != 0 {
		goto N
	}
	ar = bu
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
	aM = aJ
	as = ag
	at = ar
	bv = o
Q:
	fa = m.G1
	if fa == 0 {
		goto R
	}
	bw = aM
	h = bv
S:
	fc = m.G1
	if fc == 0 {
		goto T
	}
	cN = bw
	cO = as
	cP = at
U:
	cQ = cN
	V = cO
	aO = cP
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto W
	}
	aP = cQ
X:
	fg = m.G1
	if fg == 0 {
		goto Y
	}
	au = aP
Z:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(y == 2) != 0 {
		goto aa
	}
	av = aO
ab:
	fk = m.G1
	if fk == 0 {
		goto ac
	}
	cR = au
	bA = av
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	bC = cR
	bD = V
	bE = bA
af:
	fm = m.G1
	if fm == 0 {
		s = bC
		A = bD
		B = bE
		u = h
		goto c
	}
	ah = bC
	cT = bD
	cU = bE
ag:
	bF = cT
	bG = cU
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto ai
	}
	ai = bF
	bH = bG
aj:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(y == 3) != 0 {
		goto ak
	}
	aw = bH
al:
	fu = m.G1
	if fu == 0 {
		goto am
	}
	aU = ah
	aV = ai
	aW = aw
d:
	fv = m.G1
	if fv != 0 {
		goto an
	}
	cW = 2
ao:
	s = cW
	A = aV
	B = aW
	u = h
c:
	fw = m.G1
	if fw == 0 {
		goto ap
	}
	bJ = A
	bK = B
aq:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(y == 4) != 0 {
		goto ar
	}
	c0 = d
as:
	c = s
	p = bJ
	f = bK
	i = u
	e = c0
a:
	fA = m.G1
	if fA == 0 {
		goto at
	}
	aX = z
	ax = p
au:
	fB = m.G1
	if fB == 0 {
		goto av
	}
	a1 = g
	aj = aX
	ak = e
	al = k
aw:
	fE = m.G1
	if a1 != 0 {
		goto ax
	}
	c9 = 1
ay:
	if c9 != 0 {
		goto az
	}
aA:
	gx = m.G1
	if gx == 0 {
		goto aB
	}
	a6 = a1
aC:
	gy = m.G1
	if gy == 0 {
		goto aD
	}
	aA = a6
	ab = c
	E = ax
aE:
	gz = m.G1
	if aA != 0 {
		goto aF
	}
	du = 1
aG:
	if du != 0 {
		goto aH
	}
aI:
	hr = m.G1
	if hr == 0 {
		goto aJ
	}
	ac = n
	am = aA
	aC = aj
	bb = f
aK:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(y == 7) != 0 {
		goto aL
	}
	aD = bb
aM:
	hX = m.G1
	if hX == 0 {
		goto aN
	}
	dX = ac
	dY = E
aO:
	b7 = dX
	b8 = am
	b9 = ab
	ca = aC
	cb = dY
	cc = aD
g:
	h0 = m.G1
	if h0 == 0 {
		goto aP
	}
	cd = b7
	ce = b8
	dZ = b9
	d0 = ca
	d1 = cb
	d2 = cc
	d3 = ak
	cf = al
aQ:
	h1 = m.G1
	if h1 == 0 {
		goto aR
	}
	d6 = dZ
aS:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(y == 8) != 0 {
		goto aT
	}
e:
	iU = m.G1
	if iU == 0 {
		goto aU
	}
aV:
	m.StepsLeft = b
	return
q:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 52
	es = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(q)))
	eu = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(q)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(q)+36))
	eC = *(*int32)(unsafe.Add(a, uint32(q)+40))
	eD = *(*int32)(unsafe.Add(a, uint32(q)+44))
	eE = *(*int32)(unsafe.Add(a, uint32(q)+48))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n = et
	t = eF
	j = eu
	l = ev
	g = ew
	ae = ex
	z = ey
	cp = ez
	Z = eA
	an = eB
	cq = eC
	cr = eD
	cs = eE
	goto r
b:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = T
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = af
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 52
	m.StepsLeft = b
	return
s:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	y = eM
	goto t
u:
	eO = m.G0
	ct = eO - 16
	m.G0 = ct
	cu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	eP = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if eP != 0 {
		goto aW
	}
	cv = 1
aX:
	ao = base.B2i32(g != cu)
	d = cv
	k = cu
	af = ct
	goto v
aW:
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cv = eQ
	goto aX
w:
	if ao != 0 {
		aM = ae
		as = ao
		at = Z
		bv = an
		goto Q
	}
	if ae != 0 {
		c = ae
		p = ao
		f = Z
		i = an
		e = d
		goto a
	}
	bi = base.B2i32(d == 0)
	if d == 0 {
		c = ae
		p = bi
		f = Z
		i = an
		e = d
		goto a
	}
	aa = j + l
	eS = *(*int32)(unsafe.Add(a, _consts[70]))
	if eS == g {
		goto aY
	}
	cx = base.B2i32(uint32(j) < uint32(aa))
	if cx == 0 {
		goto aZ
	}
	cy = cx
	cz = j
	cA = l
	o = aa
	goto x
aY:
	if uint32(aa) <= uint32(j) {
		goto a0
	}
	aF = j
	bj = l
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	if eT < 0 {
		goto a2
	}
	bk = 1
	cw = aF + bk
	bl = bj - bk
	if bl != 0 {
		aF = cw
		bj = bl
		goto a1
	}
	c = bk
	p = cw
	f = bl
	i = aa
	e = d
	goto a
a0:
	c = 1
	p = bi
	f = Z
	i = aa
	e = d
	goto a
a2:
	c = 2
	p = aF
	f = bj
	i = aa
	e = d
	goto a
aZ:
	c = 1
	p = bi
	f = Z
	i = aa
	e = d
	goto a
z:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	aH = base.B2i32(0 <= eV)
	goto A
B:
	if aH != 0 {
		cD = aH
		bm = aG
		goto G
	}
	ap = 3
	goto C
D:
	m.StepsLeft = b - 1
	eY = Fn4668(m, U, o, g)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		J = n
		K = g
		L = ap
		N = z
		O = U
		P = aG
		Q = o
		R = d
		S = k
		T = 0
		goto b
	}
	aq = eY
	goto E
F:
	if aq <= 0 {
		c = ap
		p = U
		f = aq
		i = o
		e = d
		goto a
	}
	aJ = ap
	cF = U
	cG = aq
	goto J
H:
	aI = 1
	cE = U + aI
	bn = bm - aI
	if bn != 0 {
		cB = aI
		U = cE
		aG = bn
		goto y
	}
	bo = aI
	bp = cE
	bq = bn
	goto I
L:
	bt = br + bs
	cH = base.B2i32(uint32(bt) < uint32(o))
	if cH == 0 {
		goto a3
	}
	aK = bt
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	e4 = base.B2i32(cI < 0)
	if cI < 0 {
		goto a5
	}
	aL = aK + 1
	e5 = base.B2i32(o != aL)
	if o != aL {
		aK = aL
		goto a4
	}
	c = 2
	p = aL
	f = e5
	i = o
	e = d
	goto a
a3:
	c = 2
	p = bt
	f = cH
	i = o
	e = d
	goto a
a5:
	ag = aK
	bu = e4
	goto M
N:
	m.StepsLeft = b - 1
	e7 = Fn4668(m, ag, o, g)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	e8 = m.G1
	if e8 == cJ {
		J = n
		K = g
		L = aJ
		N = z
		O = ag
		P = bu
		Q = o
		R = d
		S = k
		T = cJ
		goto b
	}
	ar = e7
	goto O
P:
	if ar <= 0 {
		c = aJ
		p = ag
		f = ar
		i = o
		e = d
		goto a
	}
	br = ag
	bs = ar
	goto K
R:
	if aM != 0 {
		s = aM
		A = as
		B = at
		u = bv
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, _consts[70]))
	bw = base.B2i32(fb != g)
	h = j + l
	goto S
T:
	if bw == 0 {
		goto a6
	}
	cM = base.B2i32(uint32(j) < uint32(h))
	if cM == 0 {
		goto a7
	}
	cN = cM
	cO = j
	cP = l
	goto U
a6:
	if uint32(h) <= uint32(j) {
		goto a8
	}
	aN = j
	bx = l
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = int32(*(*int8)(unsafe.Add(a, uint32(aN))))
	fd = base.B2i32(cK < 0)
	if cK < 0 {
		aU = fd
		aV = aN
		aW = bx
		goto d
	}
	by = 1
	cL = aN + by
	bz = bx - by
	if bz != 0 {
		aN = cL
		bx = bz
		goto a9
	}
	s = by
	A = cL
	B = bz
	u = h
	goto c
a8:
	s = 1
	A = as
	B = at
	u = h
	goto c
a7:
	s = 1
	A = as
	B = at
	u = h
	goto c
W:
	ff = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	aP = base.B2i32(0 <= ff)
	goto X
Y:
	if aP != 0 {
		cR = aP
		bA = aO
		goto ad
	}
	au = 3
	goto Z
aa:
	m.StepsLeft = b - 1
	fi = Fn4668(m, V, h, g)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		J = n
		K = g
		L = au
		N = z
		O = V
		P = aO
		Q = h
		R = d
		S = k
		T = 2
		goto b
	}
	av = fi
	goto ab
ac:
	if av <= 0 {
		s = au
		A = V
		B = av
		u = h
		goto c
	}
	ah = au
	cT = V
	cU = av
	goto ag
ae:
	aQ = 1
	cS = V + aQ
	bB = bA - aQ
	if bB != 0 {
		cQ = aQ
		V = cS
		aO = bB
		goto V
	}
	bC = aQ
	bD = cS
	bE = bB
	goto af
ai:
	aR = bF + bG
	fo = base.B2i32(uint32(h) <= uint32(aR))
	if uint32(h) <= uint32(aR) {
		aU = ah
		aV = aR
		aW = fo
		goto d
	}
	aS = aR
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	fp = base.B2i32(cV < 0)
	if cV < 0 {
		goto bb
	}
	aT = aS + 1
	fq = base.B2i32(h != aT)
	if h != aT {
		aS = aT
		goto ba
	}
	aU = ah
	aV = aT
	aW = fq
	goto d
bb:
	ai = aS
	bH = fp
	goto aj
ak:
	m.StepsLeft = b - 1
	fs = Fn4668(m, ai, h, g)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		J = n
		K = g
		L = ah
		N = z
		O = ai
		P = bH
		Q = h
		R = d
		S = k
		T = 3
		goto b
	}
	aw = fs
	goto al
am:
	if aw <= 0 {
		s = ah
		A = ai
		B = aw
		u = h
		goto c
	}
	bF = ai
	bG = aw
	goto ah
an:
	cW = aU
	goto ao
ap:
	if d != 0 {
		c = s
		p = A
		f = B
		i = u
		e = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, _consts[70]))
	cX = base.B2i32(s != 1)
	if s != 1 {
		cZ = bI
		goto h
	}
	cY = base.B2i32(bI == k)
	if bI == k {
		cZ = cY
		goto h
	}
	c = 1
	p = cY
	f = cX
	i = u
	e = 0
	goto a
h:
	bJ = cZ
	bK = cX
	goto aq
ar:
	m.StepsLeft = b - 1
	fy = Fn8043(m, t)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		J = n
		K = g
		L = s
		N = z
		O = bJ
		P = bK
		Q = u
		R = d
		S = k
		T = 4
		goto b
	}
	c0 = fy
	goto as
at:
	c1 = 0
	c2 = base.B2i32(z == c1)
	if c2 == c1 {
		goto bc
	}
bd:
	aX = base.B2i32(c == 1)
	ax = c2
	goto au
bc:
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	goto bd
av:
	if aX != 0 {
		ay = aX
		goto i
	}
	fC = base.B2i32(g == k)
	if g == k {
		ay = fC
		goto i
	}
	c3 = base.B2i32(e != 1)
	if e != 1 {
		cd = n
		ce = g
		dZ = c
		d0 = c3
		d1 = ax
		d2 = f
		d3 = e
		cf = k
		goto aQ
	}
	ay = c3
i:
	switch e {
	case 0:
		aY = ay
		aZ = e
		a0 = k
		goto f
	case 1:
		goto be
	case 2:
		goto bf
	default:
	}
	c7 = 0
	if l <= c7 {
		goto bg
	}
	c8 = c7
bh:
	aY = ay
	aZ = c8
	a0 = k
f:
	a1 = base.B2i32(0 <= l)
	aj = aY
	ak = aZ
	al = a0
	goto aw
bf:
	c5 = 2
	if uint32(c-1) < uint32(c5) {
		goto bi
	}
	c6 = c
bj:
	aY = ay
	aZ = c6
	a0 = k
	goto f
be:
	fD = base.B2i32(c == 1)
	if c == 1 {
		goto bk
	}
	c4 = g
bl:
	aY = fD
	aZ = c
	a0 = c4
	goto f
bk:
	c4 = k
	goto bl
bi:
	c6 = c5
	goto bj
bg:
	c8 = e
	goto bh
ax:
	c9 = fE
	goto ay
az:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(y == 5) != 0 {
		goto bm
	}
bn:
	gw = m.G1
	if gw == 0 {
		goto e
	}
	goto aA
bm:
	W = 0
	fG = m.G1
	if fG == 2 {
		goto bo
	}
	v = n
	az = W
	bL = 25357574
	a2 = W
	bM = W
	da = W
	db = W
	dc = W
	bN = W
bp:
	fU = m.G1
	if fU == 2 {
		goto bq
	}
	bO = W
br:
	f1 = m.G1
	if f1 == 0 {
		goto bs
	}
	a3 = az
	a4 = da
	bP = db
	bQ = dc
bt:
	f8 = m.G1
	dg = 0
	if base.B2i32(f8 == dg)|base.B2i32(bO == dg) != 0 {
		goto bu
	}
	dh = a3
bv:
	gb = m.G1
	if gb == 0 {
		goto bw
	}
	a5 = v
	bR = dh
	bS = bM
	bT = bN
bx:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(bO == 1) != 0 {
		goto by
	}
	dl = a5
bz:
	gk = m.G1
	if gk == 0 {
		goto bA
	}
j:
	gv = m.G1
	if gv == 1 {
		J = n
		K = a1
		L = c
		N = aj
		O = ax
		P = f
		Q = i
		R = ak
		S = al
		T = 5
		goto b
	}
	goto bn
bo:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 36
	fK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(C)))
	fM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fP = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fQ = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fR = *(*int32)(unsafe.Add(a, uint32(C)+28))
	fS = *(*int32)(unsafe.Add(a, uint32(C)+32))
	fT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = fL
	az = fT
	bL = fM
	a2 = fN
	bM = fO
	da = fP
	db = fQ
	dc = fR
	bN = fS
	goto bp
k:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = dq
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dm
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = do
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = a4
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bP
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bQ
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = dp
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 36
	goto j
bq:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	bO = f0
	goto br
bs:
	f2 = m.G0
	dd = f2 - 16
	m.G0 = dd
	if az != 0 {
		goto bB
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(v+40)))
	f5 = *(*int32)(unsafe.Add(a, uint32(v+36)))
	de = f4 - f5
	df = v + 144
bC:
	f6 = *(*int32)(unsafe.Add(a, uint32(df)))
	f7 = *(*int32)(unsafe.Add(a, uint32(v+180)))
	a3 = f7
	a4 = dd
	bP = de
	bQ = f6
	goto bt
bB:
	f3 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	de = f3
	df = az + 8
	goto bC
bu:
	m.StepsLeft = b - 1
	f9 = Fn6355(m, a3)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		dm = v
		dn = a3
		do = bM
		dp = bN
		dq = 0
		goto k
	}
	dh = f9
	goto bv
bw:
	di = v + 240
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	gd = gc | 4096
	*(*uint16)(unsafe.Add(a, uint32(di))) = uint16(gd)
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = a2
	dj = v + 260
	ge = *(*int32)(unsafe.Add(a, uint32(dj)))
	gf = *(*int32)(unsafe.Add(a, uint32(v+152)))
	gg = *(*int32)(unsafe.Add(a, uint32(v+156)))
	a5 = gg
	bR = dj
	bS = ge
	bT = gf
	goto bx
by:
	m.StepsLeft = b - 1
	gi = Fn5098(m, bS, bT, bQ, bP, a5, bL, a2)
	a = m.M
	b = m.StepsLeft
	dk = 1
	gj = m.G1
	if gj == dk {
		dm = a5
		dn = bR
		do = bS
		dp = bT
		dq = dk
		goto k
	}
	dl = gi
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dl
	m.G0 = a4 + 16
	goto j
aB:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	a6 = base.B2i32(l == dr)
	goto aC
aD:
	if a6 != 0 {
		b7 = n
		b8 = a6
		b9 = c
		ca = aj
		cb = ax
		cc = f
		goto g
	}
	ds = t + 8
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aA = base.B2i32(dt <= l^2147483647)
	ab = ds
	E = dt
	goto aE
aF:
	du = gz
	goto aG
aH:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(y == 6) != 0 {
		goto bD
	}
bE:
	hq = m.G1
	if hq == 0 {
		b7 = n
		b8 = aA
		b9 = ab
		ca = aj
		cb = E
		cc = f
		goto g
	}
	goto aI
bD:
	X = 0
	gB = m.G1
	if gB == 2 {
		goto bF
	}
	w = n
	aB = X
	bU = 25252856
	a7 = X
	bV = X
	dv = X
	dw = X
	dx = X
	bW = X
bG:
	gP = m.G1
	if gP == 2 {
		goto bH
	}
	bX = X
bI:
	gW = m.G1
	if gW == 0 {
		goto bJ
	}
	a8 = aB
	a9 = dv
	bY = dw
	bZ = dx
bK:
	g3 = m.G1
	dB = 0
	if base.B2i32(g3 == dB)|base.B2i32(bX == dB) != 0 {
		goto bL
	}
	dC = a8
bM:
	g6 = m.G1
	if g6 == 0 {
		goto bN
	}
	ba = w
	b0 = dC
	b1 = bV
	b2 = bW
bO:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(bX == 1) != 0 {
		goto bP
	}
	dG = ba
bQ:
	hf = m.G1
	if hf == 0 {
		goto bR
	}
l:
	hp = m.G1
	if hp == 1 {
		J = n
		K = aA
		L = ab
		N = aj
		O = E
		P = f
		Q = i
		R = ak
		S = al
		T = 6
		goto b
	}
	goto bE
bF:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 36
	gF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(F)))
	gH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(F)+20))
	gL = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gM = *(*int32)(unsafe.Add(a, uint32(F)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+32))
	gO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	w = gG
	aB = gO
	bU = gH
	a7 = gI
	bV = gJ
	dv = gK
	dw = gL
	dx = gM
	bW = gN
	goto bG
m:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = dL
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dH
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a7
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = dJ
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(G)+28)) = bZ
	*(*int32)(unsafe.Add(a, uint32(G)+32)) = dK
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 36
	goto l
bH:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	bX = gV
	goto bI
bJ:
	gX = m.G0
	dy = gX - 16
	m.G0 = dy
	if aB != 0 {
		goto bS
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(w+40)))
	g0 = *(*int32)(unsafe.Add(a, uint32(w+36)))
	dz = gZ - g0
	dA = w + 144
bT:
	g1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	g2 = *(*int32)(unsafe.Add(a, uint32(w+180)))
	a8 = g2
	a9 = dy
	bY = dz
	bZ = g1
	goto bK
bS:
	gY = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dz = gY
	dA = aB + 8
	goto bT
bL:
	m.StepsLeft = b - 1
	g4 = Fn6355(m, a8)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		dH = w
		dI = a8
		dJ = bV
		dK = bW
		dL = 0
		goto m
	}
	dC = g4
	goto bM
bN:
	dD = w + 240
	g7 = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	g8 = g7 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(g8)
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	dE = w + 260
	g9 = *(*int32)(unsafe.Add(a, uint32(dE)))
	ha = *(*int32)(unsafe.Add(a, uint32(w+152)))
	hb = *(*int32)(unsafe.Add(a, uint32(w+156)))
	ba = hb
	b0 = dE
	b1 = g9
	b2 = ha
	goto bO
bP:
	m.StepsLeft = b - 1
	hd = Fn5098(m, b1, b2, bZ, bY, ba, bU, a7)
	a = m.M
	b = m.StepsLeft
	dF = 1
	he = m.G1
	if he == dF {
		dH = ba
		dI = b0
		dJ = b1
		dK = b2
		dL = dF
		goto m
	}
	dG = hd
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b0))) = dG
	m.G0 = a9 + 16
	goto l
aJ:
	dM = l + E
	dN = t + 12
	hs = *(*int32)(unsafe.Add(a, uint32(dN)))
	ac = hs
	am = dM
	aC = dN
	bb = dM + 1
	goto aK
aL:
	hu = m.G1
	if hu == 2 {
		goto bU
	}
	bc = ac
	b4 = bb
	b5 = 1
bV:
	hC = m.G1
	hD = m.G1
	if hD == 2 {
		goto bW
	}
	dO = 0
bX:
	if base.B2i32(hC == 0)|base.B2i32(dO == 0) != 0 {
		goto bY
	}
	dQ = bc
bZ:
	hM = m.G1
	if hM == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hW = m.G1
	if hW == 1 {
		J = ac
		K = am
		L = ab
		N = aC
		O = E
		P = bb
		Q = i
		R = ak
		S = al
		T = 7
		goto b
	}
	aD = dR
	goto aM
bU:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(b3)))
	hA = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	bc = hz
	b4 = hA
	b5 = hB
	goto bV
b1:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = dP
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = bc
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = b5
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	dR = 0
	goto n
bW:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	dO = hJ
	goto bX
bY:
	dP = 0
	m.StepsLeft = b - 1
	hK = Fn5861(m, bc, b4, b5, dP)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto b1
	}
	dQ = hK
	goto bZ
b0:
	dR = dQ
	goto n
aN:
	*(*int32)(unsafe.Add(a, uint32(ab))) = am
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	if l != 0 {
		goto b2
	}
	dV = E
b3:
	*(*int32)(unsafe.Add(a, uint32(ab))) = am
	hY = *(*int32)(unsafe.Add(a, uint32(aC)))
	dW = am + hY
	hZ = 0
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(hZ)
	dX = dW
	dY = dV
	goto aO
b2:
	dS = -1
	if uint32(ac+E) < uint32(j) {
		goto b4
	}
	dT = j - ac
b5:
	if uint32(j) < uint32(ac) {
		goto b6
	}
	bd = dT
b7:
	if bd == -1 {
		goto b8
	}
	dU = aD + bd
b9:
	base.MemoryCopy(m, E+aD, dU, l)
	dV = bd
	goto b3
b4:
	dT = dS
	goto b5
b6:
	bd = dS
	goto b7
b8:
	dU = j
	goto b9
aP:
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	*(*int32)(unsafe.Add(a, uint32(t+4))) = al
	goto e
aR:
	d4 = 4
	d5 = *(*int32)(unsafe.Add(a, uint32(cf+d4)))
	h2 = *(*int32)(unsafe.Add(a, uint32(ce+d4)))
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(af))) = d5
	d6 = d5
	goto aS
aT:
	ad = 0
	h4 = m.G1
	if h4 == 2 {
		goto ca
	}
	x = cd
	aE = ad
	cg = 25203963
	be = af
	ch = ad
	d7 = ad
	d8 = ad
	d9 = ad
	ci = ad
cb:
	ij = m.G1
	if ij == 2 {
		goto cc
	}
	cj = ad
cd:
	iq = m.G1
	if iq == 0 {
		goto ce
	}
	bf = aE
	bg = d7
	ck = d8
	cl = d9
cf:
	ix = m.G1
	ed = 0
	if base.B2i32(ix == ed)|base.B2i32(cj == ed) != 0 {
		goto cg
	}
	ee = bf
ch:
	iA = m.G1
	if iA == 0 {
		goto ci
	}
	bh = x
	cm = ee
	cn = ch
	co = ci
cj:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(cj == 1) != 0 {
		goto ck
	}
	ei = bh
cl:
	iJ = m.G1
	if iJ == 0 {
		goto cm
	}
o:
	iT = m.G1
	if iT == 1 {
		J = cd
		K = ce
		L = d6
		N = d0
		O = d1
		P = d2
		Q = i
		R = d3
		S = cf
		T = 8
		goto b
	}
	goto e
ca:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 36
	h8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(h8)))
	h9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ia = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(H)+16))
	id = *(*int32)(unsafe.Add(a, uint32(H)+20))
	ie = *(*int32)(unsafe.Add(a, uint32(H)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(H)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(H)+32))
	ii = *(*int32)(unsafe.Add(a, uint32(H)+4))
	x = h9
	aE = ii
	cg = ia
	be = ib
	ch = ic
	d7 = id
	d8 = ie
	d9 = ig
	ci = ih
	goto cb
p:
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = en
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 4
	iP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ek
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = el
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bg
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+32)) = em
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS + 36
	goto o
cc:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	cj = ip
	goto cd
ce:
	ir = m.G0
	ea = ir - 16
	m.G0 = ea
	if aE != 0 {
		goto cn
	}
	it = *(*int32)(unsafe.Add(a, uint32(x+40)))
	iu = *(*int32)(unsafe.Add(a, uint32(x+36)))
	eb = it - iu
	ec = x + 144
co:
	iv = *(*int32)(unsafe.Add(a, uint32(ec)))
	iw = *(*int32)(unsafe.Add(a, uint32(x+180)))
	bf = iw
	bg = ea
	ck = eb
	cl = iv
	goto cf
cn:
	is = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	eb = is
	ec = aE + 8
	goto co
cg:
	m.StepsLeft = b - 1
	iy = Fn6355(m, bf)
	a = m.M
	b = m.StepsLeft
	iz = m.G1
	if iz == 1 {
		ej = x
		ek = bf
		el = ch
		em = ci
		en = 0
		goto p
	}
	ee = iy
	goto ch
ci:
	ef = x + 240
	iB = int32(*(*uint16)(unsafe.Add(a, uint32(ef))))
	iC = iB | 4096
	*(*uint16)(unsafe.Add(a, uint32(ef))) = uint16(iC)
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = be
	eg = x + 260
	iD = *(*int32)(unsafe.Add(a, uint32(eg)))
	iE = *(*int32)(unsafe.Add(a, uint32(x+152)))
	iF = *(*int32)(unsafe.Add(a, uint32(x+156)))
	bh = iF
	cm = eg
	cn = iD
	co = iE
	goto cj
ck:
	m.StepsLeft = b - 1
	iH = Fn5098(m, cn, co, cl, ck, bh, cg, be)
	a = m.M
	b = m.StepsLeft
	eh = 1
	iI = m.G1
	if iI == eh {
		ej = bh
		ek = cm
		el = cn
		em = co
		en = eh
		goto p
	}
	ei = iH
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(cm))) = ei
	m.G0 = bg + 16
	goto o
aU:
	m.G0 = af + 16
	goto aV
}
func Fn8930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(l2)+23)) = a9
	bx = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bz
	k = -1
b:
	m.G0 = x + 16
	m.StepsLeft = p
	return k
f:
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(l2)+24)) = uint16(bf)
	bH = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[78]))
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
	be = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = be
	bF = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[81]))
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
	aa = int32(*(*int8)(unsafe.Add(a, uint32(bc)+uint32(_consts[82]))))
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
	bA = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l2)+14)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[85]))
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
	T = int32(*(*int8)(unsafe.Add(a, uint32(ba)+uint32(_consts[82]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a8)
	bu = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bw
	k = -1
	goto b
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a7)
	br = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bt
	k = -1
	goto b
k:
	bo = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(l2)+14)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[92]))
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
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a6)
	bl = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[96]))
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
	bg = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(l2)+30)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[101]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(l2)+15)) = bd
	bD = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[104]))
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
func Fn9142(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cS, cT, cU, cV, cW, d, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, db, dc, dd, de, df, dg, aJ, c, k, bx, by int32
	var bz, bA, bB, aK, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, dh int32
	var di, dj, dk, dl, dm, dn, l, do, dp, aL, dq, dr, ds, dt, du, dv int32
	var dw, dx, dy, aM, Y, F, dz, dA, h, aN, bN, v, j, Z, aa, ab int32
	var ac, ad, ae, af, ag, aO, aP, dB, ah, dC, ai, dD, aj, dE, bO, ak int32
	var dF, aQ, B, bP, bQ, bR, bS, aR, bT, bU, bV, aS, bW, bX, dG, G int32
	var aT, bY, bZ, al, H, aU, aV, dH, b0, b1, dI, dJ, dK, dL, dM, b2 int32
	var dN, dO, am, b3, dP, dQ, dR, dS, dT, dU, dV, b4, dW, dX, aW, dY int32
	var b5, aX, dZ, d0, b6, d1, d2, d3, d4, d5, d6, d7, b7, d8, d9, ea int32
	var b8, eb, i, ec, I, ed, aY, ee, ef, eg, eh, ei, b9, ej, ek, an int32
	var ca, el, em, en, eo, ep, eq, er, cb, es, et, aZ, eu, cc, a0, ev int32
	var ew, cd, ex, ey, ez, eA, eB, eC, eD, ce, eE, eF, eG, cf, cg, eH int32
	var g, eI, eJ, eK, ao, eL, ap, aq, J, ar, eM, eN, eO, ch, eP, eQ int32
	var as, eR, ci, cj, K, a1, eS, at, eT, eU, eV, ck, eW, C, L, eX int32
	var eY, a2, N, D, cl, cm, cn, co, a3, a4, O, eZ, cp, e0, w, au int32
	var e1, cq, e2, e3, cr, e4, a5, e5, cs, av, aw, e6, P, e7, e8, e9 int32
	var fa, fb, x, fc, fd, fe, ff, fg, fh, fi, a6, Q, a7, ct, cu, ax int32
	var ay, fj, fk, fl, fm, fn, fo, fp, az, fq, fr, cv, aA, aB, fs, ft int32
	var aC, fu, cw, cx, fv, fw, R, fx, cy, aD, fy, cz, fz, cA, fA, y int32
	var fB, cB, fC, cC, a8, a9, fD, fE, fF, ba, fG, bb, bc, bd, be, bf int32
	var fH, fI, fJ, fK, fL, fM, z, fN, fO, fP, cD, fQ, cE, A, cF, fR int32
	var cG, fS, fT, bg, bh, bi, E, aE, fU, fV, fW, S, fX, aF, fY, T int32
	var aG, bj, fZ, bk, bl, bm, f0, bn, f1, cH, cI, cJ, bo, bp, U, V int32
	var f2, cK, f3, f4, aH, f5, aI, W, X, f6, cL, f7, cM, f8, cN, cO int32
	var bq, br, cP, bs, f9, bt, cQ, ga, cR, gb, bu, bv, bw, gc, gd, ge int32
	var gf, gg, gh, gi, n, o, p, q, r, s, t, u, gj, gk, gl, gm int32
	var gn, gp, e, gq, gr, gs int32
	_, _ = gd, gg
	f = 0
	cS = m.G1
	if cS == 2 {
		goto p
	}
	aJ = l0
	c = l1
	k = l2
	bx = f
	by = f
	bz = f
	bA = f
	bB = f
	aK = f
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
	bM = f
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
	aN = bx
	bN = by
	v = bz
	j = bA
	Z = bB
	aa = bC
	ab = bD
	ac = bE
	ad = bF
	ae = bG
	af = bH
	ag = bI
	aO = bJ
	aP = bK
u:
	dB = m.G1
	if dB == 0 {
		goto v
	}
	al = aN
	H = bN
	aU = bL
	aV = bM
w:
	dH = m.G1
	b0 = 0
	if base.B2i32(dH == b0)|base.B2i32(l == b0) != 0 {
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
	ch = aq
G:
	eP = m.G1
	if eP == 0 {
		goto H
	}
	as = ch
I:
	eR = m.G1
	if as != 0 {
		goto J
	}
	ci = 1
K:
	if ci == 0 {
		a3 = as
		a4 = J
		O = ar
		goto f
	}
	cj = as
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
	at = cj
N:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(l == 3) != 0 {
		goto O
	}
	ck = at
P:
	eW = m.G1
	if eW == 0 {
		goto Q
	}
	cm = ck
	cn = K
	co = a1
R:
	a3 = cm
	a4 = cn
	O = co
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
	cr = au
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
	cE = av
ab:
	A = cE
	cF = aw
ac:
	fR = m.G1
	if fR == 0 {
		goto ad
	}
	bi = w
	E = O
	aE = cF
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
	aG = A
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
	bu = aI
	bv = aF
	bw = aE
ar:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(l == 8) != 0 {
		goto as
	}
at:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(l == 9) != 0 {
		goto au
	}
g:
	gi = m.G1
	if gi == 0 {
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
	bx = cZ
	by = c0
	bz = c1
	bA = c2
	bB = c3
	aK = c4
	bC = c5
	bD = c6
	bE = c7
	bF = c8
	bG = c9
	bH = da
	bI = db
	bJ = dc
	bK = dd
	bL = de
	bM = df
	goto q
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = u
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gp)))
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
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 80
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
	bN = dA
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
		B = h
		goto b
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if dC == 0 {
		goto ax
	}
	ai = h + 1
	if ai&3 == 0 {
		B = ai
		goto b
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dD == 0 {
		G = ai
		goto c
	}
	aj = h + 2
	if aj&3 == 0 {
		B = aj
		goto b
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if dE == 0 {
		G = aj
		goto c
	}
	bO = 3
	ak = h + bO
	if ak&bO == 0 {
		B = ak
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
	B = aQ
b:
	bP = B - 5
	bQ = B - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = 4
	bS = bP + bR
	aR = bQ + bR
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	bU = -2139062144
	if (16843008-bT|bT)&bU == bU {
		bP = bS
		bQ = aR
		goto ay
	}
	bV = bS
	aS = aR
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = 1
	bX = bV + bW
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if dG != 0 {
		bV = bX
		aS = aS + bW
		goto az
	}
	G = bX
c:
	aT = G - h
aA:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bZ = base.B2i32(bY != 45)
	al = aT + bZ
	H = aT
	aU = bY
	aV = bZ
	goto w
ax:
	aT = 0
	goto aA
x:
	b1 = 0
	dI = m.G1
	if dI == 2 {
		goto aB
	}
	am = al
	b3 = b1
aC:
	dP = m.G1
	if dP == 2 {
		goto aD
	}
	b4 = b1
aE:
	dW = m.G1
	if dW == 0 {
		goto aF
	}
	aW = b3
aG:
	dY = m.G1
	b5 = 0
	if base.B2i32(dY == b5)|base.B2i32(b4 == b5) != 0 {
		goto aH
	}
	b6 = am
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
	i = b8
	goto y
aB:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(b2)))
	dO = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	am = dN
	b3 = dO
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
	b7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = am
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = aW
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	b8 = 0
	goto i
aD:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	b4 = dV
	goto aE
aF:
	m.StepsLeft = b - 1
	dX = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aW = dX
	goto aG
aH:
	aX = 0
	m.StepsLeft = b - 1
	dZ = Fn9554(m, aX, aX, am, aW)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aK
	}
	b6 = dZ
	goto aI
aJ:
	b8 = b6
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
	ca = aY
aM:
	el = m.G1
	if el == 2 {
		goto aN
	}
	cb = aY
aO:
	es = m.G1
	if es == 0 {
		goto aP
	}
	aZ = ca
aQ:
	eu = m.G1
	cc = 0
	if base.B2i32(eu == cc)|base.B2i32(cb == cc) != 0 {
		goto aR
	}
	cd = an
aS:
	ex = m.G1
	if ex == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cg = 1
	eH = m.G1
	if eH == cg {
		n = h
		o = k
		p = I
		q = H
		r = v
		s = Z
		t = i
		u = cg
		goto a
	}
	g = cf
	goto C
aL:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(b9)))
	ek = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	an = ej
	ca = ek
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
	ce = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = aZ
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	cf = 0
	goto j
aN:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	cb = er
	goto aO
aP:
	m.StepsLeft = b - 1
	et = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	aZ = et
	goto aQ
aR:
	a0 = 0
	m.StepsLeft = b - 1
	ev = Fn9554(m, a0, a0, an, aZ)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto aU
	}
	cd = ev
	goto aS
aT:
	cf = cd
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
	eN = Fn9599(m, g, aq, 4)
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
	ch = eN
	goto G
H:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	as = base.B2i32(eQ == 0)
	goto I
J:
	ci = eR
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	at = j + 12
	goto N
O:
	m.StepsLeft = b - 1
	eU = Fn9599(m, g, at, 4)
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
	ck = eU
	goto P
Q:
	C = K
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	eX = base.B2i32(L == 0)
	if L == 0 {
		a3 = L
		a4 = C
		O = eX
		goto f
	}
	if L&255 == 32 {
		goto l
	}
	if 4294967290 < uint32(base.I32_extend8_s(L)-14) {
		goto l
	}
	C = C + 1
	goto aZ
a0:
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(eY)
	a2 = C
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = a2 + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if D == 32 {
		a2 = N
		goto m
	}
	cl = base.B2i32(4294967291 <= uint32(base.I32_extend8_s(D)-14))
	if 4294967291 <= uint32(base.I32_extend8_s(D)-14) {
		a2 = N
		goto m
	}
	if D != 0 {
		cj = D
		K = N
		a1 = cl
		goto L
	}
	cm = D
	cn = N
	co = cl
	goto R
l:
	goto a0
S:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	cp = 12
	e0 = *(*int32)(unsafe.Add(a, uint32(g+cp)))
	w = e0
	au = j + cp
	goto T
U:
	cq = 4
	m.StepsLeft = b - 1
	e2 = Fn9599(m, g, au, cq)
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
		u = cq
		goto a
	}
	cr = e2
	goto V
W:
	a5 = cr
	goto X
Y:
	if a5 != 0 {
		av = w & -4
		aw = j + 8
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	cs = v - (w&1020+15)&2032
	m.G0 = cs
	A = cs
	cF = v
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
	ct = P
	cu = P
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
	aA = ct
	aB = cu
a6:
	fs = m.G1
	if fs == 0 {
		goto a7
	}
	aC = a6
a8:
	fu = m.G1
	cw = 0
	if base.B2i32(fu == cw)|base.B2i32(az == cw) != 0 {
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
	y = aD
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
	cE = cD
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
	ct = fe
	cu = ff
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
	z = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = be
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 28
	cD = 0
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
	cv = fr - 16
	m.G0 = cv
	aA = base.B2i32(0 <= Q)
	aB = cv
	goto a6
a7:
	if aA != 0 {
		R = a6
		goto bc
	}
	ft = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = ft
	goto a8
a9:
	cx = 0
	m.StepsLeft = b - 1
	Fn5099(m, aC, 25357498, cx)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bb = aC
		bc = aA
		bd = ax
		be = ay
		bf = cx
		goto e
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	m.StepsLeft = b - 1
	cy = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cy
	aD = cy
	goto be
bf:
	cz = 0
	m.StepsLeft = b - 1
	fz = Fn5661(m, aD, cz, 32794, 1610612736, cz, 16)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fA = m.G1
	if fA == cA {
		bb = R
		bc = aD
		bd = ax
		be = ay
		bf = cA
		goto e
	}
	y = fz
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5671(m, y)
	a = m.M
	b = m.StepsLeft
	cB = y + 12
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(cB))) = uint8(fC)
	cC = y + 4
	*(*int64)(unsafe.Add(a, uint32(cC))) = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	a8 = cB
	a9 = cC
	goto bi
bj:
	m.StepsLeft = b - 1
	fE = Fn5838(m, Q)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bb = R
		bc = y
		bd = a8
		be = a9
		bf = 2
		goto e
	}
	ba = fE
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = Q
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(a7)
	m.G0 = aB + 16
	cD = ba
	goto n
ad:
	cG = g + 16
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if fS&32 != 0 {
		goto bm
	}
	bg = cG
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
	fT = *(*int32)(unsafe.Add(a, uint32(cG)))
	bg = fT
	goto bn
bo:
	base.MemoryCopy(m, A, bg, bh)
	goto bp
af:
	m.StepsLeft = b - 1
	fV = Fn9140(m, E, A, c, k)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		n = bi
		o = k
		p = A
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
		W = A
		X = E
		goto d
	}
	if S < 2 {
		aI = S
		W = A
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
	cH = bm
br:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(cH+1))))
	cJ = 0
	if cI != 0 {
		goto bs
	}
	bo = cJ
bt:
	bp = bo
	U = bl + bo
	V = bk + base.B2i32(cI != cJ)
	goto an
bq:
	bn = bm - 1
	f1 = 45
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(f1)
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn
	cH = bn
	goto br
bs:
	bo = -4
	goto bt
ao:
	cK = 1
	m.StepsLeft = b - 1
	f3 = Fn9140(m, V, U, c, cK)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cK {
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
	cL = c + 40
	f7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ad | f7
	cM = c + 48
	f8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = ac | f8
	cN = c + 44
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cO ^ ad&(aP^cO)
	bq = c + 52
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	cP = ac & (aO ^ br)
	*(*int32)(unsafe.Add(a, uint32(bq))) = br ^ cP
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
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = cQ
	if bt == cQ {
		goto o
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	cR = bt + 4
	gb = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(cR))) = 0
	m.StepsLeft = b - 1
	Fn5863(m, gb, ga)
	a = m.M
	b = m.StepsLeft
o:
	bu = br
	bv = bq
	bw = cP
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
	gd = Fn9557(m, g, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		n = bu
		o = bv
		p = W
		q = X
		r = bw
		s = g
		t = i
		u = 8
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	gg = Fn9557(m, i, 0)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		n = bu
		o = bv
		p = W
		q = X
		r = bw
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
func Fn9612(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, c5, c6, c7, c8, c9, j, da, db, dc, dd, de, df, dg, dh, di int32
	var b, bq, br, aM, X, K, o, L, bs, dj, dk, dl, dm, dn, do, dp int32
	var k, dq, dr, bt, bu, Y, f, Z, ds, z, bv, dt, du, bw, dv, dw int32
	var aa, dx, C, D, bx, ab, ac, ad, dy, dz, by, dA, dB, aN, aO, bz int32
	var aP, bA, aQ, aR, dC, bB, aS, dD, dE, aT, dF, N, ae, dG, bC, af int32
	var dH, ag, dI, dJ, dK, dL, dM, E, dN, dO, dP, dQ, dR, dS, aU, ah int32
	var ai, aj, bD, bE, dT, dU, dV, dW, dX, dY, dZ, aV, d0, d1, aW, bF int32
	var d2, d3, d4, ak, al, aX, d5, bG, bH, d6, d7, p, d8, d9, bI, am int32
	var an, aY, ea, bJ, bK, bL, eb, bM, bN, bO, bP, ec, bQ, ed, ee, bR int32
	var bS, bT, bU, ef, eg, eh, ei, ej, ek, F, el, em, en, bV, bW, eo int32
	var c, ep, aZ, bX, bY, a0, a1, G, eq, bZ, ao, ap, er, b0, es, et int32
	var eu, ev, b1, a2, ew, b2, b3, b4, b5, ex, ey, b6, aq, ar, as, g int32
	var ez, b7, b8, at, au, eA, b9, eB, eC, eD, ca, av, eE, cb, cc, eF int32
	var eG, a3, eH, eI, cd, ce, h, cf, e, eJ, cg, eK, a4, ch, ci, eL int32
	var eM, eN, cj, ck, eO, eP, a5, a6, a7, O, A, H, eQ, aw, eR, ax int32
	var P, eS, eT, eU, eV, eW, ay, eX, eY, eZ, e0, B, cl, cm, az, e1 int32
	var e2, e3, e4, e5, e6, e7, aA, e8, e9, cn, fa, a8, l, co, fb, cp int32
	var a9, aB, fc, ba, fd, cq, fe, ff, aC, fg, fh, cr, fi, bb, fj, cs int32
	var ct, fk, fl, fm, bc, bd, be, fn, fo, fp, fq, fr, fs, aD, ft, fu int32
	var fv, cu, fw, Q, fx, cv, fy, fz, R, S, fA, fB, cw, cx, I, fC int32
	var cy, fD, fE, fF, cz, cA, bf, J, fG, fH, cB, bg, fI, cC, fJ, fK int32
	var fL, fM, fN, bh, fO, fP, aE, cD, cE, cF, aF, cG, cH, fQ, cI, cJ int32
	var cK, cL, aG, aH, bi, fR, bj, cM, cN, bk, bl, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, aI, f0, f1, f2, f3, f4, f5, f6, f7, cO, f8, f9, ga int32
	var gb, gc, gd, ge, cP, gf, gg, gh, gi, gj, cQ, gk, cR, T, U, V int32
	var W, gl, cS, bm, aJ, bn, gm, gn, cT, cU, aK, cV, cW, gp, gq, gr int32
	var cX, aL, gs, cY, cZ, gt, gu, bo, gv, c0, c1, gw, bp, gx, q, r int32
	var s, t, u, v, w, x, y, gy, gz, gA, gB, gC, gD, n, gE, gF int32
	var gG int32
	var c2, c3, c4 int64
	i = 0
	c5 = m.G1
	if c5 == 2 {
		goto t
	}
	b = l0
	bq = i
	br = i
	aM = i
	X = i
	K = i
	o = i
	L = i
	bs = i
u:
	dj = m.G1
	if dj == 2 {
		goto v
	}
	k = i
w:
	dq = m.G1
	if dq == 0 {
		goto x
	}
	Y = bq
	f = br
	Z = bs
y:
	ds = m.G1
	if ds == 0 {
		goto z
	}
	ab = Y
	ac = f
	ad = aM
A:
	dy = m.G1
	if dy == 0 {
		goto B
	}
	aQ = ab
	aR = ac
C:
	dC = m.G1
	bB = 0
	if base.B2i32(dC == bB)|base.B2i32(k == bB) != 0 {
		goto D
	}
	aT = aR
E:
	dF = m.G1
	if dF == 0 {
		bp = aT
		goto i
	}
	N = aQ
	ae = aT
e:
	dG = m.G1
	if dG == 0 {
		goto F
	}
	af = ae
G:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(k == 1) != 0 {
		goto H
	}
	c = af
I:
	ep = m.G1
	if ep == 0 {
		goto J
	}
	a0 = N
	a1 = ad
	G = X
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	ao = a0
	ap = a1
M:
	er = m.G1
	if ap != 0 {
		goto N
	}
	b0 = 1
O:
	if b0 != 0 {
		goto P
	}
	a2 = ao
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	b3 = a2
S:
	b4 = b3
	b5 = ap
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	aq = b4
	ar = b5
	as = K
	g = L
V:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	at = aq
	au = ar
X:
	eA = m.G1
	if au != 0 {
		goto Y
	}
	b9 = 1
Z:
	if b9 != 0 {
		goto aa
	}
	av = at
ab:
	eE = m.G1
	if eE == 0 {
		goto ac
	}
	cd = av
	ce = as
ad:
	h = cd
	cf = au
	e = ce
ae:
	eJ = m.G1
	if eJ == 0 {
		goto af
	}
	O = h
	A = cf
	H = o
ag:
	eQ = m.G1
	if eQ == 0 {
		goto ah
	}
	aw = G
ai:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(k == 4) != 0 {
		goto aj
	}
	Q = O
ak:
	fx = m.G1
	if fx == 0 {
		goto al
	}
	cx = Q
	I = aw
am:
	fC = m.G1
	if fC == 0 {
		goto an
	}
	bf = cx
	J = H
ao:
	fG = m.G1
	if fG == 0 {
		goto ap
	}
	bg = bf
aq:
	fI = m.G1
	if I != 0 {
		goto ar
	}
	cC = 1
as:
	if cC != 0 {
		goto at
	}
au:
	fL = m.G1
	if fL != 0 {
		goto av
	}
	if J == 0 {
		goto aw
	}
ax:
	fN = m.G0
	bh = fN - 16
	m.G0 = bh
	fO = *(*int32)(unsafe.Add(a, _consts[105]))
	if fO == 0 {
		goto ay
	}
az:
	m.G0 = bh + 16
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	cD = 131072
	cE = aE | cD
	if int32(uint32(aE&cD)>>17) != 0 {
		goto aA
	}
	cF = cE
aB:
	if I != 0 {
		goto aC
	}
	aF = cF
aD:
	cG = 262144
	cH = aF | cG
	fQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if fQ|aF&cG != 0 {
		goto aE
	}
	cI = cH
aF:
	cJ = cH
	cK = cE
	cL = cI
aG:
	aG = cJ
	aH = cK
	bi = cL
aH:
	fR = m.G1
	if fR == 0 {
		goto aI
	}
	bk = b
	bl = bi
aJ:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(k == 6) != 0 {
		goto aK
	}
	cR = bk
aL:
	T = cR
	U = bl
	V = aG
	W = aH
c:
	gl = m.G1
	if gl == 0 {
		goto aM
	}
	bm = T
	aJ = U
	bn = V
aN:
	gm = m.G1
	gn = m.G1
	if gn != 0 {
		goto aO
	}
	if bn != 0 {
		c1 = bm
		goto aP
	}
	cT = 127
	cU = int32(uint32(aJ)>>22) & cT
	aK = cU
	cV = base.B2i32(cU != cT)
aQ:
	if cV != 0 {
		goto aR
	}
	cW = 1
aS:
	if cW != 0 {
		goto aT
	}
	aL = aK
aU:
	gs = m.G1
	if gs == 0 {
		goto aV
	}
	c0 = aL
aW:
	c1 = c0
aP:
	gw = m.G1
	if gw == 0 {
		goto aX
	}
aY:
	bp = c
i:
	gx = m.G1
	if gx == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 36
	c9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	db = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	de = *(*int32)(unsafe.Add(a, uint32(j)+24))
	df = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	di = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b = da
	bq = di
	br = dh
	aM = db
	X = dc
	K = dd
	o = de
	L = df
	bs = dg
	goto u
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = y
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = Z
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 36
	m.StepsLeft = d
	return 0
v:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	k = dp
	goto w
x:
	dr = m.G0
	bt = dr - 16
	m.G0 = bt
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	Y = base.B2i32(bu&2048 == 0)
	f = bu
	Z = bt
	goto y
z:
	if Y != 0 {
		C = Y
		D = aM
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[55]))
	bv = *(*int32)(unsafe.Add(a, uint32(b+4)))
	dt = base.B2i32(z != bv)
	if z != bv {
		C = dt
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
		goto a0
	}
f:
	du = base.B2i32(f&8192 == 0)
	if f&8192 == 0 {
		C = du
		D = z
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+8)))
	dv = base.B2i32(bw&67633150 == 0)
	if bw&67633150 == 0 {
		goto j
	}
	C = dv
	D = z
b:
	bx = 12288
	ab = C
	ac = base.B2i32(f&bx != bx)
	ad = D
	goto A
j:
	aa = 12288
	dx = base.B2i32(f&aa == aa)
	if f&aa == aa {
		C = dx
		D = z
		goto b
	}
	bp = b
	goto i
a0:
	dw = base.B2i32(f&8192 == 0)
	if f&8192 == 0 {
		C = dw
		D = z
		goto b
	}
	goto j
B:
	if ac != 0 {
		N = ab
		ae = ac
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b+20)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dz)+1)))
	dA = base.B2i32(by&32 == 0)
	if by&32 == 0 {
		N = ab
		ae = dA
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aN = dB + 17
	aO = 24
	bz = base.B2i32(uint32(aO) < uint32(aN))
	if uint32(aO) < uint32(aN) {
		goto a1
	}
	aP = aO
a2:
	bA = base.B2i32(uint32(aP) < 513)
	if uint32(aP) < 513 {
		N = bz
		ae = bA
		goto e
	}
	aQ = bz
	aR = bA
	goto C
a1:
	aP = aN
	goto a2
D:
	aS = 0
	m.StepsLeft = d - 1
	dD = Fn9561(m, aS, b, aS)
	a = m.M
	d = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		q = b
		r = aQ
		s = aR
		t = ad
		u = X
		v = K
		w = o
		x = L
		y = aS
		goto a
	}
	aT = dD
	goto E
F:
	bC = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bC
	af = bC
	goto G
H:
	ag = 0
	dI = m.G1
	if dI == 2 {
		goto a3
	}
	aU = af
	ah = ag
	ai = 8197
	aj = 24
	bD = ag
	bE = ag
a4:
	dT = m.G1
	if dT == 2 {
		goto a5
	}
	aV = ag
a6:
	d0 = m.G1
	if d0 == 0 {
		goto a7
	}
	ak = aU
	al = bD
	aX = bE
a8:
	d5 = m.G1
	bG = 0
	if base.B2i32(d5 == bG)|base.B2i32(aV == bG) != 0 {
		goto a9
	}
	p = ak
ba:
	d8 = m.G1
	d9 = m.G1
	if d9 != 0 {
		goto bb
	}
	bI = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if p&3 != 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if am&31 != 26 {
		goto g
	}
	if am&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am & -131078
	bK = am
	bL = bI
bc:
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bM = bK
	bN = bL
	bO = base.B2i32(eb&64 == 0)
bd:
	if bO != 0 {
		goto be
	}
	bP = 1
bf:
	if bP != 0 {
		goto bg
	}
bh:
	ee = m.G1
	if ee == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bW = 1
	eo = m.G1
	if eo == bW {
		q = b
		r = N
		s = af
		t = ad
		u = X
		v = K
		w = o
		x = L
		y = bW
		goto a
	}
	c = bV
	goto I
a3:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 24
	dM = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(E)))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aU = dN
	ah = dS
	ai = dO
	aj = dP
	bD = dQ
	bE = dR
	goto a4
l:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bU
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(F))) = bR
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = aX
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 24
	bV = 0
	goto k
a5:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aV = dZ
	goto a6
a7:
	d1 = m.G0
	aW = d1 - 16
	m.G0 = aW
	bF = 12
	d2 = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+bF)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+328)))
	ak = d4
	al = aW
	aX = aW + bF
	goto a8
a9:
	bH = 1
	m.StepsLeft = d - 1
	d6 = Fn5662(m, ak, ah, ai, bH, aj, aX)
	a = m.M
	d = m.StepsLeft
	d7 = m.G1
	if d7 == bH {
		bR = ak
		bS = ai
		bT = aj
		bU = 0
		goto l
	}
	p = d6
	goto ba
bb:
	bM = ai
	bN = aj
	bO = ah
	goto bd
g:
	an = int32(uint32(bI-12) >> 2)
	aY = 127
	ea = base.B2i32(uint32(an) < uint32(aY))
	if uint32(an) < uint32(aY) {
		goto bj
	}
	bJ = aY
bk:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = bJ<<19 | 1610612736
	bK = ea
	bL = an
	goto bc
bj:
	bJ = an
	goto bk
be:
	bP = d8
	goto bf
bg:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aV == 1) != 0 {
		goto bl
	}
bm:
	goto bh
bl:
	m.StepsLeft = d - 1
	Fn5663(m, p)
	a = m.M
	d = m.StepsLeft
	bQ = 1
	ed = m.G1
	if ed == bQ {
		bR = p
		bS = bM
		bT = bN
		bU = bQ
		goto l
	}
	goto bm
bi:
	m.G0 = al + 16
	bV = p
	goto k
J:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aZ
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	bX = base.B2i32(c == aZ)
	bY = base.B2i32(c&3 != aZ)
	a0 = bX
	a1 = bY
	G = bX | bY
	goto K
L:
	if G != 0 {
		b4 = a0
		b5 = a1
		goto T
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bZ
	ap = bZ & 2048
	goto M
N:
	b0 = er
	goto O
P:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(k == 2) != 0 {
		goto bn
	}
bo:
	eu = m.G1
	if eu != 0 {
		goto bp
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = ev
bq:
	a2 = b1
	goto Q
bn:
	m.StepsLeft = d - 1
	Fn10641(m, c)
	a = m.M
	d = m.StepsLeft
	et = m.G1
	if et == 1 {
		q = b
		r = ao
		s = c
		t = ap
		u = G
		v = K
		w = o
		x = L
		y = 2
		goto a
	}
	goto bo
bp:
	b1 = ao
	goto bq
R:
	b2 = a2 | 131072
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	b3 = b2
	goto S
U:
	ey = *(*int32)(unsafe.Add(a, uint32(b+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = b6
	ar = base.B2i32(uint32(b6&532676608) < 12582912)
	as = 1
	g = ey
	goto V
W:
	if ar != 0 {
		h = aq
		cf = ar
		e = as
		goto ae
	}
	b7 = 127
	b8 = int32(uint32(aq)>>22) & b7
	at = b8
	au = base.B2i32(b8 != b7)
	goto X
Y:
	b9 = eA
	goto Z
aa:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(k == 3) != 0 {
		goto br
	}
	ca = at
bs:
	av = ca
	goto ab
br:
	m.StepsLeft = d - 1
	eC = Fn4623(m, b)
	a = m.M
	d = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		q = b
		r = at
		s = c
		t = au
		u = G
		v = as
		w = o
		x = g
		y = 3
		goto a
	}
	ca = eC
	goto bs
ac:
	cb = 0
	if av < cb {
		a3 = cb
		goto m
	}
	cc = av & 16777215
	eF = *(*int32)(unsafe.Add(a, _consts[21]))
	if eF <= cc {
		a3 = 0
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cc<<4)+uint32(_consts[22])))
	a3 = eG
m:
	eH = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	eI = *(*int32)(unsafe.Add(a, uint32(b)))
	cd = eI
	ce = eH
	goto ad
af:
	if h&8192 == 0 {
		goto bt
	}
	if h&1073745920 != 0 {
		goto bu
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a5 = h
	a6 = o
	a7 = eP
n:
	O = base.B2i32(a5&537014272 == 8192)
	A = a7
	H = a6
	goto ag
bt:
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
		goto bv
	}
	cg = 1610612736
bw:
	a4 = cg
bx:
	ch = 66584576
	ci = base.B2i32(a4&ch == ch)
	if ci == 0 {
		goto by
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(eL+16))))
	eN = *(*int32)(unsafe.Add(a, uint32(b)))
	cj = eN
	ck = eM
bz:
	a5 = cj
	a6 = ci
	a7 = ck - e - 16
	goto n
d:
	eK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a4 = eK
	goto bx
bv:
	cg = 1879048193
	goto bw
by:
	cj = h
	ck = int32(uint32(a4)>>17)&508 + 12
	goto bz
bu:
	eO = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a5 = h
	a6 = o
	a7 = eO
	goto n
ah:
	if O != 0 {
		cx = O
		I = G
		goto am
	}
	aw = c + 16
	goto ai
aj:
	ax = 1
	P = 0
	eS = m.G1
	if eS == 2 {
		goto bA
	}
	B = A
	cl = P
	cm = P
	az = P
bB:
	e1 = m.G1
	if e1 == 2 {
		goto bC
	}
	aA = P
bD:
	e8 = m.G1
	if e8 == 0 {
		goto bE
	}
	a8 = cl
	l = cm
	co = P
	c3 = 0
bF:
	fb = m.G1
	if fb == 0 {
		goto bG
	}
	ba = az
bH:
	fd = m.G1
	cq = 0
	if base.B2i32(fd == cq)|base.B2i32(aA == cq) != 0 {
		goto bI
	}
bJ:
	ff = m.G1
	if ff == 0 {
		goto bK
	}
	aC = ba
bL:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aA == 1) != 0 {
		goto bM
	}
	bb = B
bN:
	fj = m.G1
	if fj == 0 {
		goto bO
	}
	cs = bb
	ct = aC
bP:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(aA == 2) != 0 {
		goto bQ
	}
bR:
	fm = m.G1
	if fm == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fw = m.G1
	if fw == 1 {
		q = b
		r = O
		s = c
		t = A
		u = aw
		v = e
		w = H
		x = g
		y = 4
		goto a
	}
	Q = cu
	goto ak
bA:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 16
	eW = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	eY = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	B = eX
	cl = e0
	cm = eY
	az = eZ
	goto bB
h:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = be
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bc
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = a8
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	cu = 0
	goto o
bC:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aA = e7
	goto bD
bE:
	e9 = m.G0
	cn = e9 - 32
	m.G0 = cn
	c2 = base.I64_extend_i32_u(B) * base.I64_extend_i32_u(ax)
	fa = *(*int32)(unsafe.Add(a, _consts[50]))
	a8 = fa
	l = cn
	co = base.I32_wrap_i64(int64(uint64(c2) >> 32))
	c3 = c2
	goto bF
bG:
	if co != 0 {
		aB = az
		goto p
	}
	c4 = base.I64_extend_i32_u(ax) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(c4)>>32)) != 0 {
		aB = az
		goto p
	}
	cp = base.I32_wrap_i64(c3)
	a9 = cp + base.I32_wrap_i64(c4)
	if uint32(cp) <= uint32(a9) {
		aC = a9
		goto bL
	}
	aB = a9
p:
	m.StepsLeft = d - 1
	fc = Fn5648(m)
	a = m.M
	d = m.StepsLeft
	if fc != 0 {
		cs = B
		ct = aB
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(l+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ba = aB
	goto bH
bI:
	m.StepsLeft = d - 1
	Fn5649(m, a8, 25281600, l)
	a = m.M
	d = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		bc = B
		bd = ba
		be = 0
		goto h
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	m.StepsLeft = d - 1
	fh = Fn5838(m, aC)
	a = m.M
	d = m.StepsLeft
	cr = 1
	fi = m.G1
	if fi == cr {
		bc = B
		bd = aC
		be = cr
		goto h
	}
	bb = fh
	goto bN
bO:
	m.G0 = l + 32
	cu = bb
	goto o
bQ:
	m.StepsLeft = d - 1
	Fn5650(m)
	a = m.M
	d = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bc = cs
		bd = ct
		be = 2
		goto h
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, uint32(aw))) = Q
	cv = b + 16
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if fy&32 != 0 {
		goto bT
	}
	R = cv
bU:
	if g == 0 {
		goto q
	}
	if g == 0 {
		goto q
	}
	base.MemoryCopy(m, Q, R, g)
q:
	S = Q + g
	fA = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(fA)
	fB = base.B2i32(e < 2)
	if e < 2 {
		T = S
		U = fB
		V = R
		W = H
		goto c
	}
	cw = base.B2i32(e == 0)
	if e == 0 {
		T = S
		U = cw
		V = R
		W = H
		goto c
	}
	base.MemoryFill(m, S, int32(0), e)
	T = S
	U = cw
	V = R
	W = H
	goto c
bT:
	fz = *(*int32)(unsafe.Add(a, uint32(cv)))
	R = fz
	goto bU
an:
	cy = 16
	fD = *(*int32)(unsafe.Add(a, uint32(b+cy)))
	*(*int32)(unsafe.Add(a, uint32(c+cy))) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)))
	fF = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fE | fF&1073741824
	cz = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cz & -1073741825
	cA = 0
	bf = cz
	J = base.B2i32(b == cA) | base.B2i32(b&3 != cA)
	goto ao
ap:
	if J != 0 {
		goto bV
	}
	if !(0 <= bf) {
		fH = *(*int32)(unsafe.Add(a, uint32(c)))
		aG = I
		aH = J
		bi = fH
		goto aH
	}
bV:
	cB = b + 20
	*(*int32)(unsafe.Add(a, uint32(cB))) = c
	bg = cB
	goto aq
ar:
	cC = fI
	goto as
at:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(k == 5) != 0 {
		goto bW
	}
bX:
	goto au
bW:
	m.StepsLeft = d - 1
	Fn5669(m, b, c)
	a = m.M
	d = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		q = b
		r = bg
		s = c
		t = A
		u = I
		v = e
		w = J
		x = g
		y = 5
		goto a
	}
	goto bX
av:
	cJ = I
	cK = J
	cL = bg
	goto aG
aw:
	fM = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = fM | 4096
	goto ax
ay:
	m.StepsLeft = d - 1
	fP = Fn11174(m)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = fP
	goto az
aA:
	cF = aE
	goto aB
aC:
	aF = aE
	goto aD
aE:
	cI = aF
	goto aF
aI:
	bj = bi & -262145
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	cN = base.B2i32(cM&1 == 0)
	if cM&1 == 0 {
		T = cN
		U = bj
		V = aG
		W = aH
		goto c
	}
	bk = cN
	bl = bj
	goto aJ
aK:
	fT = m.G1
	if fT == 2 {
		goto bY
	}
	aI = c
bZ:
	f0 = m.G1
	f1 = m.G1
	if f1 == 2 {
		goto b0
	}
	cO = 0
b1:
	if base.B2i32(f0 == 0)|base.B2i32(cO == 0) != 0 {
		goto b2
	}
b3:
	f9 = m.G1
	if f9 == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gk = m.G1
	if gk == 1 {
		q = bk
		r = bl
		s = c
		t = A
		u = aG
		v = e
		w = aH
		x = g
		y = 6
		goto a
	}
	cR = cQ
	goto aL
bY:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	aI = fZ
	goto bZ
b5:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cP = 4
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + cP
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aI
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + cP
	cQ = 0
	goto r
b0:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cO = f7
	goto b1
b2:
	m.StepsLeft = d - 1
	Fn8395(m, aI)
	a = m.M
	d = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto b5
	}
	goto b3
b4:
	cQ = aI
	goto r
aM:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	bm = 1
	aJ = cS
	bn = base.B2i32(uint32(cS&532676608) < 12582912)
	goto aN
aO:
	aK = bm
	cV = aJ
	goto aQ
aR:
	cW = gm
	goto aS
aT:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(k == 7) != 0 {
		goto b6
	}
	cX = aK
b7:
	aL = cX
	goto aU
b6:
	m.StepsLeft = d - 1
	gq = Fn4623(m, c)
	a = m.M
	d = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		q = aK
		r = aJ
		s = c
		t = A
		u = bn
		v = e
		w = W
		x = g
		y = 7
		goto a
	}
	cX = gq
	goto b7
aV:
	cY = 0
	if aL < cY {
		bo = cY
		goto s
	}
	cZ = aL & 16777215
	gt = *(*int32)(unsafe.Add(a, _consts[21]))
	if gt <= cZ {
		bo = 0
		goto s
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cZ<<4)+uint32(_consts[22])))
	bo = gu
s:
	gv = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	c0 = gv
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = A + e - c1
	goto aY
aZ:
	m.G0 = Z + 16
	m.StepsLeft = d
	return bp
}
func Fn9708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dk, dl, dm, dn, do, s, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, o, K, L, b1, a9, b2, V, b3, D, t, r, dA, dB, dC int32
	var dD, dE, dF, dG, e, dH, b4, b5, dI, ba, c, W, dJ, b6, dK, b7 int32
	var dL, dM, bb, dN, d, dO, b8, ag, ah, dP, b9, ca, ai, aj, dQ, cb int32
	var dR, dS, cc, dT, cd, ak, dU, ce, cf, cg, dV, dW, bc, dX, dY, dZ int32
	var ch, al, am, an, d0, d1, d2, bd, d3, d4, ci, cj, ao, be, X, d5 int32
	var ap, d6, aq, ck, d7, bf, cl, d8, bg, bh, cm, cn, bi, bj, ar, co int32
	var d9, cp, cq, bk, cr, cs, ct, ea, eb, as, bl, N, Y, ec, ed, ee int32
	var bm, ef, Z, aa, eg, eh, ei, p, ej, ek, q, el, ab, em, en, eo int32
	var ep, eq, O, er, es, et, eu, ev, ew, bn, P, at, cu, au, av, ex int32
	var ey, ez, eA, eB, eC, eD, ac, eE, eF, aw, ax, E, eG, cv, eH, eI int32
	var cw, eJ, eK, ay, eL, cx, eM, eN, bo, cy, eO, eP, cz, cA, eQ, az int32
	var aA, aB, eR, eS, eT, ad, eU, bp, eV, eW, aC, eX, eY, eZ, aD, e0 int32
	var cB, aE, aF, aG, aH, aI, e1, e2, e3, e4, e5, e6, Q, e7, e8, e9 int32
	var cC, fa, R, fb, aJ, fc, fd, cD, cE, F, G, S, bq, fe, ff, cF int32
	var fg, fh, fi, fj, fk, aK, fl, fm, fn, fo, br, bs, ae, cG, fp, fq int32
	var fr, fs, ft, fu, fv, cH, fw, fx, bt, bu, fy, cI, fz, fA, cJ, fB int32
	var fC, fD, fE, fF, fG, fH, aL, fI, fJ, fK, cK, fL, aM, fM, fN, fO int32
	var aN, fP, cL, aO, cM, bv, bw, bx, fQ, by, fR, fS, fT, fU, fV, bz int32
	var fW, fX, fY, af, cN, cO, fZ, f0, f1, f2, f3, f4, f5, cP, f6, cQ int32
	var f7, aP, aQ, f8, cR, bA, f9, ga, H, gb, bB, cS, gc, cT, cU, gd int32
	var ge, gf, gg, gh, gi, bC, gj, gk, gl, cV, gm, cW, bD, I, x, y int32
	var gn, cX, aR, gp, cY, gq, gr, gs, gt, gu, bE, gv, gw, gx, aS, bF int32
	var bG, gy, gz, gA, gB, gC, gD, gE, gF, cZ, c0, gG, gH, c1, gI, gJ int32
	var gK, gL, gM, gN, gO, bH, gP, gQ, gR, c2, gS, aT, gT, gU, gV, aU int32
	var gW, c3, bI, aV, gX, bJ, gY, gZ, g0, g1, g2, aW, g3, g4, g5, g6 int32
	var aX, bK, bL, bM, g7, g8, g9, ha, hb, hc, hd, he, c4, c5, hf, hg int32
	var c6, hh, hi, hj, hk, hl, hm, hn, aY, ho, hp, hq, c7, hr, T, hs int32
	var aZ, ht, c8, hu, hv, hw, hx, hy, bN, hz, hA, hB, a0, bO, bP, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, c9, da, hK, hL, db, hM, hN, hO, hP int32
	var hQ, hR, hS, bQ, hT, hU, hV, dc, hW, a1, hX, hY, hZ, a2, h0, dd int32
	var de, U, J, z, A, B, C, h1, h2, a3, h3, h4, h5, bR, h6, bS int32
	var a4, h7, bT, h8, h9, ia, ib, ic, a5, id, ie, ig, ih, a6, bU, bV int32
	var bW, ii, ij, ik, il, im, in, io, ip, df, dg, iq, ir, dh, is, it int32
	var iu, iv, iw, ix, iy, a7, iz, iA, iB, di, iC, v, iD, iE, a8, iF int32
	var iG, iH, bX, iI, bY, iJ, iK, iL, iM, iN, bZ, iO, b0, iP, dj, iQ int32
	var f, g, h, i, j, k, l, n, iR, iS, iT, iU, iV, iW, u, iX int32
	var iY, iZ int32
	w = 0
	dk = m.G1
	if dk == 2 {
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
	dA = m.G1
	if dA == 2 {
		goto r
	}
	e = w
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	ba = b1
	c = b2
	W = b3
u:
	dJ = m.G1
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
	dO = m.G1
	if dO == 0 {
		goto z
	}
	ag = ba
	ah = a9
A:
	dP = m.G1
	if dP == 0 {
		goto B
	}
	ai = ag
	aj = ah
C:
	dQ = m.G1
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
	dU = m.G1
	if dU == 0 {
		goto H
	}
	al = ak
	am = aj
	an = V
I:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	bd = am
K:
	d3 = m.G1
	if d3 == 0 {
		goto L
	}
	cj = al
M:
	ao = cj
	be = bd
	X = an
N:
	d5 = m.G1
	if d5 != 0 {
		goto O
	}
	ap = base.B2i32(be != 1048576)
P:
	d6 = m.G1
	if d6 == 0 {
		goto Q
	}
	as = ao
	bl = ap
	N = X
	Y = D
R:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	bm = as
T:
	ef = m.G1
	if ef == 0 {
		goto U
	}
	Z = bm
	aa = bl
V:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	p = t
X:
	ej = m.G1
	if ej == 0 {
		goto Y
	}
	q = Y
Z:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	R = aa
ab:
	fb = m.G1
	if fb != 0 {
		goto ac
	}
	aJ = base.B2i32(R&1 == 0)
ad:
	fc = m.G1
	if fc == 0 {
		goto ae
	}
	cD = aJ
	cE = R
	F = r
af:
	G = cD
	S = cE
	bq = N
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = m.G1
	if fe == 0 {
		goto ah
	}
ai:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	aM = bq
ak:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 7) != 0 {
		goto al
	}
	aN = aM
am:
	fP = m.G1
	if fP == 0 {
		goto an
	}
	bv = G
	bw = S
	bx = aN
ao:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 8) != 0 {
		goto ap
	}
	cW = bw
aq:
	bD = bv
	I = cW
	x = bx
	y = F
d:
	gn = m.G1
	if gn == 0 {
		goto ar
	}
	aR = bD
as:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
	aT = aR
au:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(e == 10) != 0 {
		goto av
	}
	aU = aT
aw:
	gW = m.G1
	if aU != 0 {
		goto ax
	}
	c3 = 1
ay:
	if c3 == 0 {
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
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(e == 11) != 0 {
		goto aA
	}
	T = aV
aB:
	hs = m.G1
	if hs == 0 {
		goto aC
	}
	aZ = bI
aD:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(e == 12) != 0 {
		goto aE
	}
	a1 = aZ
aF:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 13) != 0 {
		goto aG
	}
	a2 = a1
aH:
	h0 = m.G1
	if h0 == 0 {
		goto aI
	}
	de = a2
aJ:
	U = de
	J = T
	z = x
	A = q
	B = p
	C = y
b:
	h1 = m.G1
	if h1 == 0 {
		goto aK
	}
	a3 = U
aL:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(e == 14) != 0 {
		goto aM
	}
	bR = J
aN:
	h6 = m.G1
	if h6 == 0 {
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
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 15) != 0 {
		goto aR
	}
	v = a4
aS:
	iD = m.G1
	if iD == 0 {
		goto aT
	}
	a8 = bS
aU:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
	bX = a8
aW:
	iI = m.G1
	if iI == 0 {
		goto aX
	}
	bY = bX
aY:
	iJ = m.G1
	if iJ == 0 {
		goto aZ
	}
a0:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
	bZ = v
a2:
	iO = m.G1
	if iO == 0 {
		goto a3
	}
a4:
	b0 = bZ
a5:
	iP = m.G1
	if iP == 0 {
		goto a6
	}
e:
	iQ = m.G1
	if iQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 44
	do = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(s)))
	dq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(s)+20))
	du = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = dp
	K = dz
	L = dq
	b1 = dr
	a9 = ds
	b2 = dt
	V = du
	b3 = dv
	D = dw
	t = dx
	r = dy
	goto q
a:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = n
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iW)))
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
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 44
	m.StepsLeft = b
	return 0
r:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	e = dG
	goto s
t:
	b4 = m.G0
	b5 = b4 - 48
	m.G0 = b5
	dI = *(*int32)(unsafe.Add(a, _consts[106]))
	ba = b4
	c = b5
	W = dI
	goto u
v:
	b6 = dJ
	goto w
x:
	dK = m.G1
	b7 = 0
	if base.B2i32(dK == b7)|base.B2i32(e == b7) != 0 {
		goto a8
	}
	bb = W
a9:
	dN = m.G1
	if dN == 0 {
		goto ba
	}
bb:
	d = bb
	goto y
a8:
	m.StepsLeft = b - 1
	dL = Fn10027(m, 25299083, 4)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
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
	bb = dL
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
	cb = dQ
	goto E
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 1) != 0 {
		goto bc
	}
	cd = ai
bd:
	ak = cd
	goto G
bc:
	m.StepsLeft = b - 1
	dS = Fn4623(m, o)
	a = m.M
	b = m.StepsLeft
	cc = 1
	dT = m.G1
	if dT == cc {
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
	cd = dS
	goto bd
H:
	ce = o + 16
	cf = 0
	if ak < cf {
		bc = cf
		goto f
	}
	cg = ak & 16777215
	dV = *(*int32)(unsafe.Add(a, _consts[21]))
	if dV <= cg {
		bc = 0
		goto f
	}
	dW = *(*int32)(unsafe.Add(a, uint32(cg<<4)+uint32(_consts[22])))
	bc = dW
f:
	dX = *(*int32)(unsafe.Add(a, uint32(o+12)))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if dY&32 != 0 {
		goto be
	}
	ch = ce
bf:
	al = bc
	am = ch
	an = dX
	goto I
be:
	dZ = *(*int32)(unsafe.Add(a, uint32(ce)))
	ch = dZ
	goto bf
J:
	m.StepsLeft = b - 1
	d1 = Fn9573(m, am, an, al)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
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
	bd = d1
	goto K
L:
	d4 = *(*int32)(unsafe.Add(a, uint32(o)))
	ci = bd | d4&-3145729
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
	d8 = base.B2i32(uint32(cl-58) < 4294967286)
	if uint32(cl-58) < 4294967286 {
		U = d8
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25294872
	ea = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ea
	eb = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+46)) = uint16(eb)
	as = c + 20
	bl = cs
	N = ct
	Y = bh
	goto R
bg:
	ck = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	d7 = base.B2i32(4294967286 <= uint32(ck-58))
	if 4294967286 <= uint32(ck-58) {
		bg = aq
		goto bh
	}
	U = d7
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
	d9 = int32(*(*int8)(unsafe.Add(a, uint32(ar))))
	if uint32(d9-58) < 4294967286 {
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
	ed = Fn9558(m, as)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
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
	bm = ed
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bm
	Z = c + 46
	aa = c + 20
	goto V
W:
	m.StepsLeft = b - 1
	eh = Fn9532(m, 28519984, aa, Z)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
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
	p = eh
	goto X
Y:
	ek = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = ek
	goto Z
aa:
	ab = 0
	em = m.G1
	if em == 2 {
		goto bl
	}
	bn = o
	P = 10
	at = ab
	cu = ab
	au = ab
	av = ab
bm:
	ex = m.G1
	if ex == 2 {
		goto bn
	}
	ac = ab
bo:
	eE = m.G1
	if eE == 0 {
		goto bp
	}
	ax = bn
	E = cu
bq:
	eG = m.G1
	cv = 0
	if base.B2i32(eG == cv)|base.B2i32(ac == cv) != 0 {
		goto br
	}
	cw = ax
bs:
	eJ = m.G1
	if eJ == 0 {
		goto bt
	}
	ay = cw
bu:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(ac == 1) != 0 {
		goto bv
	}
bw:
	eN = m.G1
	if eN == 0 {
		goto bx
	}
	az = ay
	aA = au
	aB = av
by:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ac == 2) != 0 {
		goto bz
	}
	ad = az
bA:
	eU = m.G1
	if eU != 0 {
		goto bB
	}
	bp = base.B2i32(at == 0)
bC:
	eV = m.G1
	if eV == 0 {
		goto bD
	}
	aC = ad
bE:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ac == 3) != 0 {
		goto bF
	}
bG:
	eZ = m.G1
	if eZ == 0 {
		goto bH
	}
	aD = aC
g:
	e0 = m.G1
	if e0 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fa = m.G1
	if fa == 1 {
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
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 24
	eq = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(O)))
	es = *(*int32)(unsafe.Add(a, uint32(O)+8))
	et = *(*int32)(unsafe.Add(a, uint32(O)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+20))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bn = er
	P = ew
	at = es
	cu = et
	au = eu
	av = ev
	goto bm
c:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aI
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = aH
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 24
	cC = 0
	goto h
bn:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ac = eD
	goto bo
bp:
	eF = m.G0
	aw = eF - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bn
	ax = aw + 12
	E = aw
	goto bq
br:
	m.StepsLeft = b - 1
	eH = Fn9649(m, ax)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		aE = ax
		aF = P
		aG = au
		aH = av
		aI = 0
		goto c
	}
	cw = eH
	goto bs
bt:
	eK = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ay = eK
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn9654(m, ay)
	a = m.M
	b = m.StepsLeft
	cx = 1
	eM = m.G1
	if eM == cx {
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
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+1)))
	if eO&32 != 0 {
		goto bJ
	}
	cz = cy
bK:
	if at != 0 {
		goto bL
	}
	cA = E + 8
bM:
	eQ = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	az = eQ
	aA = cz
	aB = cA
	goto by
bJ:
	eP = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = eP
	goto bK
bL:
	cA = 0
	goto bM
bz:
	m.StepsLeft = b - 1
	eS = Fn4270(m, aA, az, aB, 0, P, 7)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		aE = az
		aF = P
		aG = aA
		aH = aB
		aI = 2
		goto c
	}
	ad = eS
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
	eW = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aC = eW
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn4277(m, aC)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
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
	fd = *(*int32)(unsafe.Add(a, _consts[107]))
	cD = R | 1
	cE = R >> 1
	F = fd
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	goto ai
aj:
	cF = 0
	fg = m.G1
	if fg == 2 {
		goto bP
	}
	br = F
	bs = 25284521
	ae = c
	cG = cF
bQ:
	fp = m.G1
	if fp == 2 {
		goto bR
	}
	cH = cF
bS:
	fw = m.G1
	if fw == 0 {
		goto bT
	}
	bu = cG
bU:
	fy = m.G1
	cI = 0
	if base.B2i32(fy == cI)|base.B2i32(cH == cI) != 0 {
		goto bV
	}
	cJ = ae
bW:
	fB = m.G1
	if fB == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fL = m.G1
	if fL == 1 {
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
	aM = cK
	goto ak
bP:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aK)))
	fm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	br = fl
	bs = fm
	ae = fn
	cG = fo
	goto bQ
bY:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = br
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bu
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	cK = 0
	goto i
bR:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cH = fv
	goto bS
bT:
	fx = m.G0
	bt = fx - 16
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = ae
	bu = bt
	goto bU
bV:
	m.StepsLeft = b - 1
	fz = Fn9437(m, br, bs, ae)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bY
	}
	cJ = fz
	goto bW
bX:
	m.G0 = bu + 16
	cK = cJ
	goto i
al:
	m.StepsLeft = b - 1
	fN = m.T0[K].(func(*base.Module, int32, int32) int32)(m, aM, L)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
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
	aN = fN
	goto am
an:
	if aN != 0 {
		goto bZ
	}
	cL = G + 2
	aO = S + 1
	cM = base.B2i32(aO != 1073741824)
	if aO != 1073741824 {
		G = cL
		S = aO
		bq = cM
		goto ag
	}
	bv = cL
	bw = aO
	bx = cM
	goto ao
bZ:
	bD = G
	I = G
	x = aN
	y = F
	goto d
ap:
	by = 0
	fR = m.G1
	if fR == 2 {
		goto b0
	}
	af = 1073741824
	cN = by
	cO = by
b1:
	fZ = m.G1
	if fZ == 2 {
		goto b2
	}
	cP = by
b3:
	f6 = m.G1
	if f6 == 0 {
		goto b4
	}
	aP = cN
	aQ = cO
b5:
	f8 = m.G1
	cR = 0
	if base.B2i32(f8 == cR)|base.B2i32(cP == cR) != 0 {
		goto b6
	}
	H = aP
b7:
	gb = m.G1
	if gb == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gm = m.G1
	if gm == 1 {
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
	cW = cV
	goto aq
b0:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bz)))
	fX = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	af = fW
	cN = fX
	cO = fY
	goto b1
b9:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = 0
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = af
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = aQ
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 12
	cV = 0
	goto j
b2:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cP = f5
	goto b3
b4:
	cQ = af >> 31
	f7 = *(*int32)(unsafe.Add(a, _consts[108]))
	aP = f7
	aQ = cQ ^ af - cQ
	goto b5
b6:
	bA = 1
	m.StepsLeft = b - 1
	f9 = Fn4236(m, aP, bA, bA)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == bA {
		goto b9
	}
	H = f9
	goto b7
b8:
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB&16384 != 0 {
		goto ca
	}
	gc = *(*int32)(unsafe.Add(a, uint32(H+16)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = aQ
	cT = bB
	cU = 1
cb:
	*(*int32)(unsafe.Add(a, uint32(H+12))) = cU
	if af < 0 {
		goto cc
	}
cd:
	cV = H
	goto j
ca:
	cS = bB&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(H))) = cS
	cT = cS
	cU = aQ
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(H))) = cT & -8193
	goto cd
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q<<(uint(cX)%32) | cX
	aR = c + 20
	goto as
at:
	cY = 2
	gq = m.G1
	if gq == cY {
		goto ce
	}
	aS = cY
	bF = aR
	bG = p
cf:
	gy = m.G1
	gz = m.G1
	if gz == 2 {
		goto cg
	}
	cZ = 0
ch:
	if base.B2i32(gy == 0)|base.B2i32(cZ == 0) != 0 {
		goto ci
	}
	c1 = aS
cj:
	gI = m.G1
	if gI == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gS = m.G1
	if gS == 1 {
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
	aT = c2
	goto au
ce:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bE)))
	gw = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	aS = gv
	bF = gw
	bG = gx
	goto cf
cl:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = c0
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aS
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = bG
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	c2 = 0
	goto k
cg:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cZ = gF
	goto ch
ci:
	c0 = 0
	m.StepsLeft = b - 1
	gG = Fn9432(m, aS, bF, bG, c0)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		goto cl
	}
	c1 = gG
	goto cj
ck:
	c2 = c1
	goto k
av:
	m.StepsLeft = b - 1
	gU = m.T0[K].(func(*base.Module, int32, int32) int32)(m, aT, L)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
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
	aU = gU
	goto aw
ax:
	c3 = gW
	goto ay
aA:
	bJ = 0
	gY = m.G1
	if gY == 2 {
		goto cm
	}
	aX = aV
	bK = d
	bL = bJ
	bM = bJ
cn:
	g7 = m.G1
	g8 = m.G1
	if g8 == 2 {
		goto co
	}
	c4 = bJ
cp:
	if base.B2i32(g7 == 0)|base.B2i32(c4 == 0) != 0 {
		goto cq
	}
	c6 = aX
cr:
	hh = m.G1
	if hh == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hr = m.G1
	if hr == 1 {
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
	T = c7
	goto aB
cm:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 16
	g2 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	g4 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = g3
	bK = g4
	bL = g5
	bM = g6
	goto cn
ct:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bM
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 16
	c7 = 0
	goto l
co:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	c4 = he
	goto cp
cq:
	c5 = 1
	m.StepsLeft = b - 1
	hf = Fn10948(m, aX, bK, bL, bM, c5)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == c5 {
		goto ct
	}
	c6 = hf
	goto cr
cs:
	c7 = c6
	goto l
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	aZ = c + 20
	goto aD
aE:
	c8 = 2
	hu = m.G1
	if hu == c8 {
		goto cu
	}
	a0 = c8
	bO = aZ
	bP = p
cv:
	hC = m.G1
	hD = m.G1
	if hD == 2 {
		goto cw
	}
	c9 = 0
cx:
	if base.B2i32(hC == 0)|base.B2i32(c9 == 0) != 0 {
		goto cy
	}
	db = a0
cz:
	hM = m.G1
	if hM == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hW = m.G1
	if hW == 1 {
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
	a1 = dc
	goto aF
cu:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 12
	hy = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	hA = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	a0 = hz
	bO = hA
	bP = hB
	goto cv
cB:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = da
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a0
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bP
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 12
	dc = 0
	goto m
cw:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 4
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	c9 = hJ
	goto cx
cy:
	da = 0
	m.StepsLeft = b - 1
	hK = Fn9432(m, a0, bO, bP, da)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto cB
	}
	db = hK
	goto cz
cA:
	dc = db
	goto m
aG:
	m.StepsLeft = b - 1
	hY = m.T0[K].(func(*base.Module, int32, int32) int32)(m, a1, L)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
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
	a2 = hY
	goto aH
aI:
	dd = base.B2i32(a2 == 0)
	if a2 == 0 {
		bI = dd
		aV = T
		goto az
	}
	de = dd
	goto aJ
aK:
	h2 = *(*int32)(unsafe.Add(a, _consts[55]))
	a3 = h2
	goto aL
aM:
	m.StepsLeft = b - 1
	h4 = Fn9591(m, a3, o)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == 1 {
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
	bR = h4
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR
	goto aP
aR:
	bT = 0
	h8 = m.G1
	if h8 == 2 {
		goto cC
	}
	a6 = a4
	bU = d
	bV = bT
	bW = bT
cD:
	ii = m.G1
	ij = m.G1
	if ij == 2 {
		goto cE
	}
	df = bT
cF:
	if base.B2i32(ii == 0)|base.B2i32(df == 0) != 0 {
		goto cG
	}
	dh = a6
cH:
	is = m.G1
	if is == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	iC = m.G1
	if iC == 1 {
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
	v = di
	goto aS
cC:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 16
	ic = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(a5)))
	ie = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	a6 = id
	bU = ie
	bV = ig
	bW = ih
	goto cD
cJ:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = 0
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bW
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 16
	di = 0
	goto n
cE:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	df = ip
	goto cF
cG:
	dg = 1
	m.StepsLeft = b - 1
	iq = Fn10948(m, a6, bU, bV, bW, dg)
	a = m.M
	b = m.StepsLeft
	ir = m.G1
	if ir == dg {
		goto cJ
	}
	dh = iq
	goto cH
cI:
	di = dh
	goto n
aT:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = iE
	goto aU
aV:
	m.StepsLeft = b - 1
	iG = m.T0[K].(func(*base.Module, int32, int32) int32)(m, a8, L)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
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
	bX = iG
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
	iK = *(*int32)(unsafe.Add(a, uint32(v)))
	if iK&31 == 5 {
		b0 = v
		goto a5
	}
o:
	goto a0
a1:
	m.StepsLeft = b - 1
	iM = Fn7699(m, v, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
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
	bZ = iM
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bZ
	goto a4
a6:
	dj = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	if dj != 0 {
		bS = dj
		a4 = b0
		goto aQ
	}
	goto e
a7:
	m.G0 = c + 48
	m.StepsLeft = b
	return o
}
func Fn9766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dS, dT, dU, dV, dW, y, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var s, z, q, cc, au, cd, ce, t, bh, d6, d7, d8, d9, ea, eb, ec int32
	var e, ed, ee, cf, ef, cg, ch, bi, av, A, eg, ci, bj, eh, cj, ei int32
	var ej, ad, ek, ck, cl, el, em, bk, aw, d, en, ax, cm, eo, cn, co int32
	var ep, bl, J, u, K, eq, er, cp, es, X, et, ay, eu, ev, ew, ex int32
	var cq, F, ey, cr, az, aA, ez, eA, cs, aB, ct, eB, bm, bn, aC, bo int32
	var eC, cu, aD, eD, eE, eF, eG, eH, aE, eI, eJ, eK, eL, bp, cv, cw int32
	var cx, eM, eN, eO, eP, eQ, eR, eS, cy, eT, eU, bq, ae, eV, L, eW int32
	var eX, eY, eZ, e0, e1, cz, e2, e3, br, e4, cA, e5, bs, e6, aF, bt int32
	var bu, bv, e7, cB, cC, e8, e9, fa, fb, fc, fd, fe, ff, aG, fg, fh int32
	var fi, fj, fk, af, aH, aI, aJ, aK, aL, fl, cD, fm, fn, fo, fp, fq int32
	var bw, fr, fs, ft, aM, bx, by, fu, fv, fw, fx, fy, fz, fA, bz, fB int32
	var cE, fC, fD, bA, fE, cF, fF, fG, cG, cH, fH, fI, fJ, fK, fL, fM int32
	var bB, fN, fO, fP, fQ, fR, aN, N, c, v, r, O, fS, aO, fT, cI int32
	var cJ, fU, bC, fV, fW, fX, cK, G, aP, w, fY, fZ, f0, bD, f1, P int32
	var B, f2, aQ, f3, f4, f5, cL, f6, f7, cM, ag, ah, f8, cN, aR, bE int32
	var aS, Y, bF, f9, cO, ga, gb, gc, gd, ge, aT, gf, gg, gh, gi, aU int32
	var bG, bH, bI, gj, gk, gl, gm, gn, gp, gq, gr, cP, cQ, cR, gs, gt int32
	var cS, gu, gv, gw, gx, gy, gz, gA, aV, gB, gC, gD, cT, gE, bJ, gF int32
	var gG, Z, gH, Q, gI, gJ, gK, gL, cU, gM, gN, bK, gO, cV, gP, bL int32
	var gQ, gR, cW, aa, gS, gT, cX, gU, gV, cY, cZ, bM, gW, gX, ai, gY int32
	var c0, c1, c2, gZ, c3, c4, g0, bN, R, g1, g2, g3, aj, g4, ak, g5 int32
	var bO, g6, bP, c5, c6, al, aW, aX, aY, am, g7, c7, g8, g9, ha, c8 int32
	var an, hb, c9, da, hc, hd, bQ, he, aZ, a0, hf, hg, hh, db, bR, a1 int32
	var a2, S, a3, a4, hi, dc, dd, de, bS, hj, bT, hk, hl, hm, hn, ho int32
	var bU, hp, hq, hr, ao, df, dg, hs, ht, hu, hv, hw, hx, hy, dh, hz int32
	var di, hA, a5, a6, hB, dj, bV, hC, hD, T, hE, bW, dk, hF, dl, dm int32
	var hG, hH, hI, hJ, hK, hL, bX, hM, hN, hO, dn, hP, bY, hQ, a7, H int32
	var p, U, a8, C, D, hR, do, a9, V, hS, dp, dq, dr, bZ, b0, hT int32
	var hU, hV, b1, hW, b2, ab, hX, hY, hZ, ac, h0, ds, dt, b3, h1, h2 int32
	var h3, ba, h4, du, dv, h5, b4, dw, dx, bb, ap, bc, aq, h6, dy, h7 int32
	var h8, h9, dz, ar, ia, dA, dB, ib, ic, b5, id, bd, be, ie, ig, ih int32
	var dC, dD, dE, b6, as, dF, ii, dG, dH, ij, b7, ik, il, im, in, io int32
	var b8, ip, iq, ir, at, dI, dJ, is, it, iu, iv, iw, ix, iy, dK, iz int32
	var dL, iA, bf, bg, iB, dM, b9, iC, iD, W, iE, ca, dN, iF, dO, dP int32
	var iG, iH, iI, iJ, iK, iL, cb, iM, iN, iO, dQ, iP, dR, x, iQ, f int32
	var g, h, i, j, k, l, n, o, iR, iS, iT, iU, iV, iW, E, iX int32
	var iY, iZ int32
	I = 0
	dS = m.G1
	if dS == 2 {
		goto u
	}
	s = l0
	z = l1
	q = l2
	cc = I
	au = I
	cd = I
	ce = I
	t = I
	bh = I
v:
	d6 = m.G1
	if d6 == 2 {
		goto w
	}
	e = I
x:
	ed = m.G1
	if ed == 0 {
		goto y
	}
	bi = cc
	av = cd
	A = ce
z:
	eg = m.G1
	if av != 0 {
		goto A
	}
	ci = 1
B:
	bj = 0
	eh = m.G1
	if base.B2i32(eh == bj)|base.B2i32(e == bj) != 0 {
		goto C
	}
	cj = bj
D:
	if cj != 0 {
		goto E
	}
	ad = bi
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	aw = av
	d = bh
H:
	en = m.G1
	if en == 0 {
		goto I
	}
	bl = s
	J = ad
	u = au
	K = aw
J:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 1) != 0 {
		goto K
	}
	X = bl
L:
	et = m.G1
	if et != 0 {
		goto M
	}
	ay = base.B2i32(J&1 == 0)
N:
	eu = m.G1
	if ay|eu != 0 {
		goto O
	}
	F = J >> 1
P:
	ey = m.G1
	if ey == 0 {
		goto Q
	}
	bm = X
	bn = ay
	aC = q
	bo = F
R:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	fk = m.G1
	if fk == 0 {
		x = aC
		goto b
	}
	af = bm
	aH = bn
	aI = aC
	aJ = bo
	aK = u
	aL = K
h:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
V:
	fR = m.G1
	if fR == 0 {
		goto W
	}
	aN = af
	N = aH
	c = aI
	v = aJ
	r = aK
	O = aL
c:
	fS = m.G1
	if fS != 0 {
		goto X
	}
	aO = base.B2i32(r == 0)
Y:
	fT = m.G1
	if fT == 0 {
		goto Z
	}
	G = aO
	aP = N
	w = O
aa:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	bD = t
ac:
	f1 = m.G1
	if f1 == 0 {
		goto ad
	}
	P = aP
	B = bD
ae:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
	aQ = v
ag:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	cL = aQ
ai:
	f6 = m.G1
	if f6 == 0 {
		goto aj
	}
	cM = r
ak:
	ag = cL
	ah = cM
al:
	f8 = m.G1
	if f8 == 0 {
		goto am
	}
	aS = G
	Y = P
	bF = ag
an:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 7) != 0 {
		goto ao
	}
	bJ = aS
ap:
	gF = m.G1
	if gF == 0 {
		goto aq
	}
	bN = bJ
	R = bF
ar:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 8) != 0 {
		goto as
	}
	aj = ah
at:
	g4 = m.G1
	if g4 != 0 {
		goto au
	}
	ak = base.B2i32(R < 0)
av:
	g5 = m.G1
	if g5 == 0 {
		goto aw
	}
	al = ak
	aW = Y
	aX = R
	aY = aj
	am = w
ax:
	g7 = m.G1
	if aW != 0 {
		goto ay
	}
	c7 = 1
az:
	if c7 != 0 {
		goto aA
	}
	an = aX
aB:
	hb = m.G1
	if hb == 0 {
		goto aC
	}
	aZ = aW
	a0 = c
aD:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 10) != 0 {
		goto aE
	}
	db = an
aF:
	bR = al
	a1 = aZ
	a2 = a0
	S = db
	a3 = aY
	a4 = am
i:
	hi = m.G1
	if hi == 0 {
		goto aG
	}
	bS = bR
aH:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 11) != 0 {
		goto aI
	}
	bY = a2
aJ:
	hQ = m.G1
	if hQ == 0 {
		x = bY
		goto b
	}
	a7 = bS
	H = a1
	p = bY
	U = S
	a8 = a3
	C = a4
	D = B
d:
	hR = m.G1
	if hR == 0 {
		goto aK
	}
	a9 = a7
	V = a8
aL:
	hS = m.G1
	if hS == 0 {
		goto aM
	}
	b0 = a9
aN:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(e == 12) != 0 {
		goto aO
	}
	b1 = V
aP:
	hW = m.G1
	if hW == 0 {
		goto aQ
	}
aR:
	b2 = b0
	ab = b1
aS:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 13) != 0 {
		goto aT
	}
	ac = U
aU:
	h0 = m.G1
	if h0 == 0 {
		goto aV
	}
	b3 = b2
aW:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 14) != 0 {
		goto aX
	}
	ba = b3
aY:
	h4 = m.G1
	if h4 == 0 {
		goto aZ
	}
	bb = ba
	ap = H
	bc = ac
	aq = ab
a0:
	h6 = m.G1
	if bb != 0 {
		goto a1
	}
	dy = 1
a2:
	if dy != 0 {
		goto a3
	}
	ar = bc
a4:
	ia = m.G1
	if ia == 0 {
		goto a5
	}
	bd = bb
	be = p
a6:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 16) != 0 {
		goto a7
	}
	dC = ar
a8:
	dD = bd
	dE = ap
	b6 = be
	as = dC
	dF = aq
a9:
	ii = m.G1
	dG = 0
	if base.B2i32(ii == dG)&base.B2i32(dG <= as+1073741824) != 0 {
		goto ba
	}
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(e == 17) != 0 {
		goto bb
	}
	dR = b6
bc:
	x = dR
b:
	iQ = m.G1
	if iQ == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 36
	dW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	dY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(y)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(y)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	d4 = *(*int32)(unsafe.Add(a, uint32(y)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = dX
	z = d5
	q = dY
	cc = dZ
	au = d0
	cd = d1
	ce = d2
	t = d3
	bh = d4
	goto v
a:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = o
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = n
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 36
	m.StepsLeft = b
	return 0
w:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	e = ec
	goto x
y:
	ee = m.G0
	cf = ee - 16
	m.G0 = cf
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	cg = 127
	ch = int32(uint32(ef)>>22) & cg
	bi = ch
	av = base.B2i32(ch != cg)
	A = cf
	goto z
A:
	ci = eg
	goto B
C:
	cj = ci
	goto D
E:
	m.StepsLeft = b - 1
	ei = Fn4623(m, q)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = s
		g = z
		h = q
		i = bi
		j = au
		k = av
		l = t
		n = bh
		o = 0
		goto a
	}
	ad = ei
	goto F
G:
	ck = 0
	if ad < ck {
		bk = ck
		goto j
	}
	cl = ad & 16777215
	el = *(*int32)(unsafe.Add(a, _consts[21]))
	if el <= cl {
		bk = 0
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(cl<<4)+uint32(_consts[22])))
	bk = em
j:
	aw = base.B2i32(s <= 0)
	d = bk
	goto H
I:
	if aw != 0 {
		af = s
		aH = z
		aI = q
		aJ = ad
		aK = au
		aL = aw
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ax
	cm = 0
	eo = base.B2i32(s == 1)
	if s == 1 {
		aN = s
		N = z
		c = q
		v = cm
		r = ax
		O = eo
		goto c
	}
	cn = base.B2i32(s != 2)
	if s != 2 {
		af = s
		aH = z
		aI = q
		aJ = cm
		aK = ax
		aL = cn
		goto h
	}
	co = z + 4
	ep = *(*int32)(unsafe.Add(a, uint32(co)))
	bl = co
	J = ep
	u = ax
	K = cn
	goto J
K:
	m.StepsLeft = b - 1
	er = Fn9644(m, q, d)
	a = m.M
	b = m.StepsLeft
	cp = 1
	es = m.G1
	if es == cp {
		f = bl
		g = z
		h = q
		i = J
		j = u
		k = K
		l = t
		n = d
		o = cp
		goto a
	}
	X = er
	goto L
M:
	ay = z
	goto N
O:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 2) != 0 {
		goto be
	}
	cq = J
bf:
	F = cq
	goto P
be:
	m.StepsLeft = b - 1
	ew = Fn7484(m, J)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		f = X
		g = ay
		h = q
		i = J
		j = u
		k = K
		l = t
		n = d
		o = 2
		goto a
	}
	cq = ew
	goto bf
Q:
	cr = 0
	az = base.B2i32(cr <= F)
	if az == cr {
		goto bg
	}
	eA = base.B2i32(F <= X)
	if F <= X {
		aN = eA
		N = az
		c = q
		v = F
		r = u
		O = K
		goto c
	}
	cs = F
bh:
	aB = 2
	if u == 0 {
		x = aB
		goto b
	}
	if u&3 != 0 {
		x = aB
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(u)))
	eB = base.B2i32(ct&31 != 6)
	if ct&31 != 6 {
		x = aB
		goto b
	}
	bm = eB
	bn = az
	aC = aB
	bo = cs
	goto R
bg:
	aA = X + F
	ez = base.B2i32(aA < 0)
	if aA < 0 {
		cs = aA
		goto bh
	}
	aN = ez
	N = az
	c = q
	v = aA
	r = u
	O = K
	goto c
S:
	cu = 2
	aD = 0
	eD = m.G1
	if eD == cu {
		goto bi
	}
	bp = cu
	cv = aD
	cw = aD
	cx = aD
bj:
	eM = m.G1
	if eM == 2 {
		goto bk
	}
	cy = aD
bl:
	eT = m.G1
	if eT == 0 {
		goto bm
	}
	bt = cv
	bu = cw
	bv = cx
bn:
	e7 = m.G1
	cB = 0
	if base.B2i32(e7 == cB)|base.B2i32(cy == cB) != 0 {
		goto bo
	}
bp:
	e9 = m.G1
	if e9 == 0 {
		goto bq
	}
k:
	fj = m.G1
	if fj == 1 {
		f = bm
		g = bn
		h = aC
		i = bo
		j = u
		k = K
		l = t
		n = d
		o = 3
		goto a
	}
	goto T
bi:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aE)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bp = eI
	cv = eJ
	cw = eL
	cx = eK
	goto bj
br:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bu
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	goto k
bk:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cy = eS
	goto bl
bm:
	eU = m.G0
	bq = eU - 16
	m.G0 = bq
	ae = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = ae
	eV = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	L = eV
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(L)))
	if eW != 0 {
		goto bt
	}
bu:
	eY = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if eZ&2147418113 == 1717960705 {
		goto bv
	}
	cz = L + 28
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(cz) < uint32(e2+e3<<2) {
		L = cz
		goto bs
	}
	aF = 0
e:
	bt = aF
	bu = ae
	bv = bq
	goto bn
bw:
	br = *(*int32)(unsafe.Add(a, uint32(L+16)))
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if e4&2 != 0 {
		aF = br
		goto e
	}
	cA = br
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cA-4)))
	bs = e5 & -4
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	if e6&2 == 0 {
		cA = bs
		goto bx
	}
	aF = bs
	goto e
bt:
	eX = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eX != 0 {
		goto bw
	}
	goto bu
bv:
	e0 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+4)))
	aF = e1
	goto e
bo:
	cC = 1
	m.StepsLeft = b - 1
	Fn10956(m, bu, bt, cC, bp)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == cC {
		goto br
	}
	goto bp
bq:
	m.G0 = bv + 16
	goto k
U:
	cD = 2
	fm = m.G1
	if fm == cD {
		goto by
	}
	aM = af
	bx = 1
	by = cD
bz:
	fu = m.G1
	if fu == 2 {
		goto bA
	}
	bz = 0
bB:
	fB = m.G1
	cE = 0
	if base.B2i32(fB == cE)|base.B2i32(bz == cE) != 0 {
		goto bC
	}
	bA = aM
bD:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(bz == 1) != 0 {
		goto bE
	}
bF:
	fG = m.G1
	if fG == 0 {
		goto bG
	}
bH:
	fQ = m.G1
	if fQ == 1 {
		f = af
		g = aH
		h = aI
		i = aJ
		j = aK
		k = aL
		l = t
		n = d
		o = 4
		goto a
	}
	goto V
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bw)))
	fs = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aM = fr
	bx = fs
	by = ft
	goto bz
l:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cH
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cG
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = by
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	goto bH
bA:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bz = fA
	goto bB
bC:
	m.StepsLeft = b - 1
	fC = Fn10881(m, aM, bx, by)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		cG = aM
		cH = 0
		goto l
	}
	bA = fC
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5273(m, bA)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fF = m.G1
	if fF == cF {
		cG = bA
		cH = cF
		goto l
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aO = aN
	goto Y
Z:
	if aO != 0 {
		a7 = aO
		H = N
		p = c
		U = v
		a8 = r
		C = O
		D = t
		goto d
	}
	cI = r & 3
	if cI != 0 {
		a7 = cI
		H = N
		p = c
		U = v
		a8 = r
		C = O
		D = t
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)))
	fU = base.B2i32(cJ&31 != 6)
	if cJ&31 != 6 {
		a7 = fU
		H = N
		p = c
		U = v
		a8 = r
		C = O
		D = t
		goto d
	}
	bC = c + 16
	fV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fW&32 != 0 {
		goto bI
	}
	cK = bC
bJ:
	G = cK
	aP = fV
	w = bC
	goto aa
bI:
	fX = *(*int32)(unsafe.Add(a, uint32(bC)))
	cK = fX
	goto bJ
ab:
	m.StepsLeft = b - 1
	fZ = Fn9645(m, c)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = G
		g = aP
		h = c
		i = v
		j = r
		k = w
		l = t
		n = d
		o = 5
		goto a
	}
	bD = fZ
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = v
	P = G + aP
	B = base.B2i32(bD == 0)
	goto ae
af:
	if B != 0 {
		aQ = A + 12
		goto ag
	}
	ag = G + v
	ah = r
	goto al
ah:
	m.StepsLeft = b - 1
	f4 = Fn9668(m, G, P, aQ, d)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		f = G
		g = P
		h = c
		i = aQ
		j = r
		k = w
		l = B
		n = d
		o = 6
		goto a
	}
	cL = f4
	goto ai
aj:
	f7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cM = f7
	goto ak
am:
	if uint32(P) < uint32(ag) {
		goto bK
	}
	cN = ag
bL:
	if ag != 0 {
		goto bM
	}
	aR = 0
bN:
	if aR != 0 {
		goto bO
	}
	bE = P
bP:
	aS = bE - G
	Y = bE
	bF = aR
	goto an
bK:
	cN = P
	goto bL
bM:
	aR = cN
	goto bN
bO:
	bE = aR
	goto bP
ao:
	cO = 0
	ga = m.G1
	if ga == 2 {
		goto bQ
	}
	aU = ah
	bG = c
	bH = aS
	bI = cO
bR:
	gj = m.G1
	gk = m.G1
	if gk == 2 {
		goto bS
	}
	cP = cO
bT:
	if base.B2i32(gj == 0)|base.B2i32(cP == 0) != 0 {
		goto bU
	}
	cS = aU
bV:
	gu = m.G1
	if gu == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gE = m.G1
	if gE == 1 {
		f = aS
		g = Y
		h = c
		i = bF
		j = ah
		k = w
		l = B
		n = d
		o = 7
		goto a
	}
	bJ = cT
	goto ap
bQ:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 16
	ge = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)))
	gg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	aU = gf
	bG = gg
	bH = gh
	bI = gi
	goto bR
bX:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = cR
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bI
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 16
	cT = 0
	goto m
bS:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cP = gr
	goto bT
bU:
	cQ = 1
	cR = 0
	m.StepsLeft = b - 1
	gs = Fn8822(m, aU, bG, bH, bI, cQ, cR)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == cQ {
		goto bX
	}
	cS = gs
	goto bV
bW:
	cT = cS
	goto m
aq:
	if bJ < 0 {
		goto bY
	}
	gG = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(gG-16)+12)) = Z
	gH = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Q = gH
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if gI != 0 {
		goto b0
	}
b1:
	gK = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	if gL&2147418113 == 1717960705 {
		goto b2
	}
	cU = Q + 28
	gM = *(*int32)(unsafe.Add(a, uint32(Z)))
	gN = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(cU) < uint32(gM+gN<<2) {
		Q = cU
		goto bZ
	}
f:
	cY = Z + 68
b3:
	cZ = 2
	bM = *(*int32)(unsafe.Add(a, uint32(cY)))
	if bM == 0 {
		ai = cZ
		goto n
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bM)))
	if gW&126976 != 8192 {
		ai = cZ
		goto n
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	ai = gX
n:
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	c0 = 0
	c1 = base.B2i32(gY&32 == c0)
	if c1 == c0 {
		goto b4
	}
	c3 = c1
	c4 = ai + 36
b5:
	g0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bN = c3
	R = g0
	goto ar
bY:
	x = 2
	goto b
o:
	cY = aa - 8
	goto b3
g:
	gS = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	if gS == aa {
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aa)))
	cX = 5
	if gT&cX != cX {
		goto o
	}
	gU = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+1)))
	if gV&1 == 0 {
		goto o
	}
	goto f
b2:
	gR = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cW = *(*int32)(unsafe.Add(a, uint32(gR+4)))
	if cW == 0 {
		goto f
	}
	aa = cW
	goto g
b6:
	bK = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if gO&2 != 0 {
		aa = bK
		goto g
	}
	cV = bK
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gP = *(*int32)(unsafe.Add(a, uint32(cV-4)))
	bL = gP & -4
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if gQ&2 == 0 {
		cV = bL
		goto b7
	}
	aa = bL
	goto g
b0:
	gJ = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if gJ != 0 {
		goto b6
	}
	goto b1
b4:
	c2 = ai + 44
	gZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = c2
	c4 = gZ
	goto b5
as:
	m.StepsLeft = b - 1
	g2 = Fn9645(m, c)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		f = bN
		g = Y
		h = c
		i = R
		j = ah
		k = w
		l = B
		n = d
		o = 8
		goto a
	}
	aj = g2
	goto at
au:
	ak = bN
	goto av
aw:
	if ak != 0 {
		bR = ak
		a1 = Y
		a2 = c
		S = R
		a3 = aj
		a4 = w
		goto i
	}
	if aj != 0 {
		bR = ak
		a1 = Y
		a2 = c
		S = R
		a3 = aj
		a4 = w
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO&8192 != 0 {
		goto b8
	}
	bP = w
b9:
	c5 = 127
	c6 = int32(uint32(bO)>>22) & c5
	al = R + bP
	aW = base.B2i32(c6 != c5)
	aX = c6
	aY = bO
	am = bP
	goto ax
b8:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = g6
	goto b9
ay:
	c7 = g7
	goto az
aA:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(e == 9) != 0 {
		goto ca
	}
	c8 = aX
cb:
	an = c8
	goto aB
ca:
	m.StepsLeft = b - 1
	g9 = Fn4623(m, c)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		f = al
		g = aW
		h = c
		i = aX
		j = aY
		k = am
		l = B
		n = d
		o = 9
		goto a
	}
	c8 = g9
	goto cb
aC:
	c9 = 0
	if an < c9 {
		bQ = c9
		goto p
	}
	da = an & 16777215
	hc = *(*int32)(unsafe.Add(a, _consts[21]))
	if hc <= da {
		bQ = 0
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(da<<4)+uint32(_consts[22])))
	bQ = hd
p:
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = bQ
	a0 = he & 3145728
	goto aD
aE:
	m.StepsLeft = b - 1
	hg = Fn9642(m, am, al, aZ, a0)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		f = al
		g = aZ
		h = a0
		i = an
		j = aY
		k = am
		l = B
		n = d
		o = 10
		goto a
	}
	db = hg
	goto aF
aG:
	dc = 0
	dd = base.B2i32(S+1073741824 < dc)
	if dd != dc {
		bS = dd
		goto aH
	}
	de = 1
	x = S<<(uint(de)%32) | de
	goto b
aI:
	bT = 0
	hk = m.G1
	if hk == 2 {
		goto cc
	}
	ao = S
	df = bT
	dg = bT
cd:
	hs = m.G1
	if hs == 2 {
		goto ce
	}
	dh = bT
cf:
	hz = m.G1
	if hz == 0 {
		goto cg
	}
	a5 = df
	a6 = dg
ch:
	hB = m.G1
	dj = 0
	if base.B2i32(hB == dj)|base.B2i32(dh == dj) != 0 {
		goto ci
	}
	T = a5
cj:
	hE = m.G1
	if hE == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hP = m.G1
	if hP == 1 {
		f = bS
		g = a1
		h = a2
		i = S
		j = a3
		k = a4
		l = B
		n = d
		o = 11
		goto a
	}
	bY = dn
	goto aJ
cc:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bU)))
	hq = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	ao = hp
	df = hq
	dg = hr
	goto cd
cl:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = 0
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = ao
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = a6
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 12
	dn = 0
	goto q
ce:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	dh = hy
	goto cf
cg:
	di = ao >> 31
	hA = *(*int32)(unsafe.Add(a, _consts[108]))
	a5 = hA
	a6 = di ^ ao - di
	goto ch
ci:
	bV = 1
	m.StepsLeft = b - 1
	hC = Fn4236(m, a5, bV, bV)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == bV {
		goto cl
	}
	T = hC
	goto cj
ck:
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if bW&16384 != 0 {
		goto cm
	}
	hF = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = a6
	dl = bW
	dm = 1
cn:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = dm
	if ao < 0 {
		goto co
	}
cp:
	dn = T
	goto q
cm:
	dk = bW&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = dk
	dl = dk
	dm = a6
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(T))) = dl & -8193
	goto cp
aK:
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a9 = base.B2i32(do == 0)
	V = do
	goto aL
aM:
	if a9 != 0 {
		bZ = a9
		goto r
	}
	dp = V & 3
	if dp != 0 {
		bZ = dp
		goto r
	}
	dq = *(*int32)(unsafe.Add(a, uint32(V)))
	dr = base.B2i32(dq&31 == 5)
	if dq&31 == 5 {
		b2 = dr
		ab = V
		goto aS
	}
	bZ = dr
r:
	b0 = bZ
	goto aN
aO:
	m.StepsLeft = b - 1
	hU = Fn7699(m, V, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		f = b0
		g = H
		h = p
		i = U
		j = V
		k = C
		l = D
		n = d
		o = 12
		goto a
	}
	b1 = hU
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b1
	goto aR
aT:
	m.StepsLeft = b - 1
	hY = Fn9718(m, p, ab, U, 0)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		f = b2
		g = H
		h = p
		i = U
		j = ab
		k = C
		l = D
		n = d
		o = 13
		goto a
	}
	ac = hY
	goto aU
aV:
	ds = 0
	dt = base.B2i32(ds <= ac)
	if dt != ds {
		b3 = dt
		goto aW
	}
	x = 2
	goto b
aX:
	m.StepsLeft = b - 1
	h2 = Fn9645(m, p)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		f = b3
		g = H
		h = p
		i = ac
		j = ab
		k = C
		l = D
		n = d
		o = 14
		goto a
	}
	ba = h2
	goto aY
aZ:
	if ba != 0 {
		dD = ba
		dE = H
		b6 = p
		as = ac
		dF = ab
		goto a9
	}
	du = p + 16
	dv = *(*int32)(unsafe.Add(a, uint32(p)))
	if dv&8192 != 0 {
		goto cq
	}
	b4 = du
cr:
	dw = 127
	dx = int32(uint32(dv)>>22) & dw
	bb = base.B2i32(dx != dw)
	ap = ac + b4
	bc = dx
	aq = b4
	goto a0
cq:
	h5 = *(*int32)(unsafe.Add(a, uint32(du)))
	b4 = h5
	goto cr
a1:
	dy = h6
	goto a2
a3:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 15) != 0 {
		goto cs
	}
	dz = bc
ct:
	ar = dz
	goto a4
cs:
	m.StepsLeft = b - 1
	h8 = Fn4623(m, p)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		f = bb
		g = ap
		h = p
		i = bc
		j = aq
		k = C
		l = D
		n = d
		o = 15
		goto a
	}
	dz = h8
	goto ct
a5:
	dA = 0
	if ar < dA {
		b5 = dA
		goto s
	}
	dB = ar & 16777215
	ib = *(*int32)(unsafe.Add(a, _consts[21]))
	if ib <= dB {
		b5 = 0
		goto s
	}
	ic = *(*int32)(unsafe.Add(a, uint32(dB<<4)+uint32(_consts[22])))
	b5 = ic
s:
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = b5
	be = id & 3145728
	goto a6
a7:
	m.StepsLeft = b - 1
	ig = Fn9642(m, aq, ap, bd, be)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		f = bd
		g = ap
		h = be
		i = ar
		j = aq
		k = C
		l = D
		n = d
		o = 16
		goto a
	}
	dC = ig
	goto a8
ba:
	dH = 1
	x = as<<(uint(dH)%32) | dH
	goto b
bb:
	b7 = 0
	ik = m.G1
	if ik == 2 {
		goto cu
	}
	at = as
	dI = b7
	dJ = b7
cv:
	is = m.G1
	if is == 2 {
		goto cw
	}
	dK = b7
cx:
	iz = m.G1
	if iz == 0 {
		goto cy
	}
	bf = dI
	bg = dJ
cz:
	iB = m.G1
	dM = 0
	if base.B2i32(iB == dM)|base.B2i32(dK == dM) != 0 {
		goto cA
	}
	W = bf
cB:
	iE = m.G1
	if iE == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iP = m.G1
	if iP == 1 {
		f = dD
		g = dE
		h = b6
		i = as
		j = dF
		k = C
		l = D
		n = d
		o = 17
		goto a
	}
	dR = dQ
	goto bc
cu:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 12
	io = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(io)))
	ip = *(*int32)(unsafe.Add(a, uint32(b8)))
	iq = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	at = ip
	dI = iq
	dJ = ir
	goto cv
cD:
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = 0
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 4
	iL = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = at
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(cb)+8)) = bg
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO + 12
	dQ = 0
	goto t
cw:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 4
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dK = iy
	goto cx
cy:
	dL = at >> 31
	iA = *(*int32)(unsafe.Add(a, _consts[108]))
	bf = iA
	bg = dL ^ at - dL
	goto cz
cA:
	b9 = 1
	m.StepsLeft = b - 1
	iC = Fn4236(m, bf, b9, b9)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == b9 {
		goto cD
	}
	W = iC
	goto cB
cC:
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if ca&16384 != 0 {
		goto cE
	}
	iF = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = bg
	dO = ca
	dP = 1
cF:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = dP
	if at < 0 {
		goto cG
	}
cH:
	dQ = W
	goto t
cE:
	dN = ca&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(W))) = dN
	dO = dN
	dP = bg
	goto cF
cG:
	*(*int32)(unsafe.Add(a, uint32(W))) = dO & -8193
	goto cH
bd:
	m.G0 = A + 16
	m.StepsLeft = b
	return x
}
func Fn9979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ex, ey, ez, eA, eB, C, eC, eD, eE, eF, eG, eH, eI, eJ, D int32
	var t, Q, cs, ct, bc, cu, v, eK, eL, eM, eN, eO, eP, eQ, c, eR int32
	var eS, bd, cv, an, W, u, eT, eU, eV, cw, be, cx, eW, eX, X, ao int32
	var eY, cy, eZ, cz, bf, e0, e1, e2, e3, e4, cA, e5, e6, R, cB, e7 int32
	var e8, e9, fa, fb, fc, fd, bg, fe, cC, ap, cD, ff, aq, fg, cE, fh int32
	var fi, bh, fj, Y, cF, fk, fl, bi, fm, fn, cG, fo, cH, fp, cI, cJ int32
	var cK, fq, fr, fs, ft, fu, fv, cL, fw, fx, fy, bj, fz, ar, fA, cM int32
	var E, F, fB, G, cN, fC, cO, cP, cQ, S, as, Z, at, fD, cR, au int32
	var fE, bk, fF, fG, fH, fI, fJ, cS, fK, fL, cT, bl, fM, fN, fO, fP int32
	var fQ, fR, fS, bm, fT, fU, av, fV, cU, fW, fX, w, fY, fZ, bn, f0 int32
	var f1, cV, f2, f3, f4, cW, cX, cY, f5, f6, f7, f8, f9, ga, cZ, gb int32
	var gc, gd, c0, c1, ge, aw, gf, c2, aa, ab, ax, ay, az, gg, c3, c4 int32
	var x, H, aA, A, l, gh, aB, gi, gj, aC, gk, gl, ac, gm, c5, gn int32
	var gp, gq, bo, gr, bp, gs, c6, gt, aD, gu, c7, gv, gw, c8, gx, aE int32
	var c9, gy, bq, da, db, aF, aG, gz, br, gA, gB, gC, gD, gE, dc, gF int32
	var gG, dd, bs, gH, gI, gJ, gK, gL, gM, gN, bt, gO, gP, aH, gQ, de int32
	var gR, gS, y, gT, gU, bu, gV, gW, df, gX, gY, gZ, dg, dh, di, g0 int32
	var g1, g2, g3, g4, g5, dj, g6, g7, g8, dk, g9, q, ha, bv, dl, dm int32
	var L, I, dn, bw, hb, hc, aI, hd, bx, he, hf, hg, hh, hi, by, hj int32
	var hk, hl, n, do, dp, hm, hn, ho, hp, hq, hr, hs, aJ, ht, hu, dq int32
	var aK, ad, hv, aL, hw, bz, hx, dr, hy, bA, bB, hz, ds, hA, hB, aM int32
	var hC, aN, hD, hE, dt, hF, du, aO, bC, hG, bD, dv, hH, hI, bE, hJ int32
	var hK, hL, bF, bG, bH, hM, hN, hO, hP, hQ, hR, bI, hS, hT, hU, dw int32
	var hV, r, hW, hX, dx, aP, bJ, hY, hZ, h0, h1, h2, h3, dy, h4, h5 int32
	var aQ, bK, h6, h7, h8, h9, ia, ib, ic, id, dz, dA, ie, ig, dB, ih int32
	var dC, ii, ij, ik, il, im, in, dD, io, ip, iq, dE, ir, bL, is, bM int32
	var ae, it, iu, iv, dF, iw, dG, aR, dH, aS, bN, ix, iy, aT, aU, iz int32
	var iA, iB, dI, bO, aV, bP, iC, iD, aW, iE, iF, iG, af, ag, z, N int32
	var k, o, iH, iI, iJ, s, iK, dJ, aX, iL, dK, iM, bQ, bR, iN, iO int32
	var ah, iP, iQ, iR, iS, iT, iU, iV, iW, aY, iX, iY, iZ, i0, i1, i2 int32
	var i3, i4, dL, dM, i5, i6, dN, i7, i8, i9, ja, jb, jc, dO, jd, je int32
	var jf, jg, jh, dP, ji, T, jj, jk, aZ, jl, dQ, jm, jn, jo, jp, jq int32
	var bS, jr, js, jt, U, dR, bT, ju, jv, jw, jx, jy, jz, jA, a0, jB int32
	var jC, ai, jD, dS, jE, dT, jF, jG, bU, jH, V, jI, a1, jJ, jK, dU int32
	var jL, O, jM, bV, jN, jO, jP, jQ, bW, bX, bY, bZ, jR, jS, jT, jU int32
	var jV, jW, b0, jX, jY, jZ, b1, j0, b2, j1, j2, j3, p, j4, j5, dV int32
	var b3, dW, j6, j7, dX, b4, a2, J, B, j8, j9, ka, kb, kc, aj, dY int32
	var kd, ke, kf, kg, kh, ki, kj, kk, a3, kl, km, kn, ko, kp, kq, kr int32
	var ks, dZ, kt, ku, d0, kv, kw, kx, ky, kz, kA, d1, kB, kC, kD, kE int32
	var kF, d2, kG, a4, kH, kI, b5, kJ, b6, kK, kL, kM, kN, kO, a5, kP int32
	var kQ, kR, kS, ak, b7, d3, d4, kT, kU, kV, kW, kX, kY, kZ, b8, k0 int32
	var k1, b9, k2, k3, al, a6, a7, k4, d5, k5, d6, k6, k7, ca, k8, cb int32
	var k9, d7, a8, cc, la, cd, lb, lc, d8, ld, d9, ea, eb, ec, le, lf int32
	var lg, lh, li, lj, a9, lk, ll, lm, ed, ln, ee, lo, lp, ef, ce, eg int32
	var lq, lr, am, ls, eh, lt, cf, lu, lv, lw, lx, ly, cg, lz, lA, lB int32
	var ba, ch, ci, lC, lD, lE, lF, lG, lH, lI, lJ, ei, cj, lK, lL, ej int32
	var lM, lN, lO, lP, lQ, lR, lS, ck, lT, lU, lV, ek, lW, el, em, lX int32
	var cl, en, eo, ep, eq, er, lY, es, lZ, l3, l4, l5, l6, cm, l7, l8 int32
	var l9, bb, cn, co, ma, mb, mc, md, me, mf, mg, cp, mh, et, mi, mj int32
	var cq, mk, eu, ml, mm, ev, ew, mn, mo, mp, mq, mr, ms, cr, mt, mu int32
	var mv, mw, mx, d, e, f, g, h, i, j, my, mz, mA, mB, mC, mD int32
	var K, mE, mF, mG int32
	_, _ = f1, gW
	P = 0
	ex = m.G1
	if ex == 2 {
		goto C
	}
	D = l0
	t = l1
	Q = l2
	cs = P
	ct = P
	bc = P
	cu = P
	v = P
D:
	eK = m.G1
	if eK == 2 {
		goto E
	}
	c = P
F:
	eR = m.G1
	if eR == 0 {
		goto G
	}
	an = cs
	W = ct
	u = cu
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	X = an
	ao = bc
J:
	eY = m.G1
	if ao != 0 {
		goto K
	}
	cy = 1
L:
	if cy == 0 {
		E = D
		F = W
		goto m
	}
	eZ = m.G1
	cz = 0
	if base.B2i32(eZ == cz)|base.B2i32(c == cz) != 0 {
		goto M
	}
	ar = W
N:
	fA = m.G1
	if fA == 0 {
		goto O
	}
	E = D
	F = ar
m:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	S = E
	as = X
	Z = F
	at = ao
Q:
	fD = m.G1
	if fD == 0 {
		goto R
	}
	au = t
S:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(c == 1) != 0 {
		goto T
	}
	aw = as
U:
	gf = m.G1
	if gf == 0 {
		goto V
	}
	aa = S
	ab = au
	ax = aw
	ay = Z
	az = at
b:
	gg = m.G1
	if gg == 0 {
		goto W
	}
	c3 = aa
	c4 = ab
X:
	x = c3
	H = c4
	aA = ax
	A = ay
	l = az
c:
	gh = m.G1
	if gh != 0 {
		goto Y
	}
	aB = base.B2i32(A == 2)
Z:
	gi = m.G1
	if gi == 0 {
		goto aa
	}
	aC = aB
ab:
	gk = m.G1
	if gk == 0 {
		goto ac
	}
	ac = aC
ad:
	gm = m.G1
	if ac != 0 {
		goto ae
	}
	c5 = 1
af:
	if c5 != 0 {
		goto ag
	}
	bp = ac
ah:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
aj:
	c6 = bp
ak:
	gt = m.G1
	if gt != 0 {
		goto al
	}
	aD = u + 28
am:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(c == 3) != 0 {
		goto an
	}
	c8 = A
ao:
	gx = m.G1
	if gx == 0 {
		goto ap
	}
	da = aD
	db = c8
aq:
	aF = da
	aG = db
n:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(c == 4) != 0 {
		goto ar
	}
	q = aF
as:
	ha = m.G1
	if ha == 0 {
		goto at
	}
	dm = aG
au:
	L = x
	I = H
	dn = dm
	bw = v
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = m.G1
	if hb == 0 {
		goto aw
	}
	aI = dn
ax:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(c == 5) != 0 {
		goto ay
	}
	r = aI
az:
	hW = m.G1
	if hW == 0 {
		goto aA
	}
	bJ = bw
aB:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 6) != 0 {
		goto aC
	}
	bL = bJ
aD:
	is = m.G1
	if is == 0 {
		goto aE
	}
	ae = bL
aF:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(c == 7) != 0 {
		goto aG
	}
	dF = r
aH:
	iw = m.G1
	if iw == 0 {
		goto aI
	}
	aS = dF
	bN = ae
aJ:
	ix = m.G1
	if ix == 0 {
		goto aK
	}
	aT = L
	aU = I
aL:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 8) != 0 {
		goto aM
	}
aN:
	iB = m.G1
	if iB == 0 {
		goto aO
	}
	dI = aT
	bO = aU
	aV = aS
	bP = bN
aP:
	iC = m.G1
	if iC == 0 {
		goto aQ
	}
	aW = dI
aR:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(c == 9) != 0 {
		goto aS
	}
aT:
	iG = m.G1
	if iG == 0 {
		goto aU
	}
	af = aW
	ag = bO
	z = q
	N = aV
	k = l
	o = bP
d:
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(c == 10) != 0 {
		goto aV
	}
	s = ag
aW:
	iK = m.G1
	if iK == 0 {
		goto aX
	}
	aX = af
aY:
	iL = m.G1
	if iL == 0 {
		goto aZ
	}
	bR = aX
a0:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(c == 11) != 0 {
		goto a1
	}
a2:
	ah = bR
e:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(c == 12) != 0 {
		goto a3
	}
	T = N
a4:
	jj = m.G1
	if jj == 0 {
		goto a5
	}
	aZ = ah
a6:
	jl = m.G1
	if base.B2i32(jl == 0)|base.B2i32(c == 13) != 0 {
		goto a7
	}
	b2 = aZ
a8:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(c == 14) != 0 {
		goto a9
	}
	p = s
ba:
	j4 = m.G1
	if j4 == 0 {
		goto bb
	}
	a2 = b2
	J = z
	B = T
bc:
	j8 = m.G1
	if j8 == 0 {
		goto bd
	}
be:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(c == 15) != 0 {
		goto bf
	}
f:
	kb = m.G1
	kc = m.G1
	if kc != 0 {
		goto bg
	}
	aj = base.B2i32(k == 2)
bh:
	if aj != 0 {
		goto bi
	}
	dY = 1
bj:
	if dY != 0 {
		goto bk
	}
	b5 = aj
bl:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(c == 18) != 0 {
		goto bm
	}
	ee = b5
bn:
	lo = m.G1
	if lo == 0 {
		goto bo
	}
	am = ee
bp:
	ls = m.G1
	if am != 0 {
		goto bq
	}
	eh = 1
br:
	if eh != 0 {
		goto bs
	}
	em = am
bt:
	lX = m.G1
	if lX == 0 {
		goto bu
	}
	cl = em
	en = p
	eo = J
	ep = B
	eq = k
	er = o
bv:
	lY = m.G1
	if base.B2i32(lY == 0)|base.B2i32(c == 20) != 0 {
		goto bw
	}
bx:
	mx = m.G1
	if mx == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 32
	eB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	eD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(C)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(C)+20))
	eH = *(*int32)(unsafe.Add(a, uint32(C)+24))
	eI = *(*int32)(unsafe.Add(a, uint32(C)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	D = eC
	t = eJ
	Q = eD
	cs = eE
	ct = eF
	bc = eG
	cu = eH
	v = eI
	goto D
a:
	my = m.G2
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = j
	mA = m.G2
	mB = m.G2
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mC + 4
	mD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(mD)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = i
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG + 32
	m.StepsLeft = b
	return 0
E:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	c = eQ
	goto F
G:
	eS = m.G0
	bd = eS - 32
	m.G0 = bd
	cv = 2
	*(*int32)(unsafe.Add(a, uint32(bd)+28)) = cv
	an = base.B2i32(D <= 0)
	W = cv
	u = bd
	goto H
I:
	if an != 0 {
		S = D
		as = an
		Z = W
		at = bc
		goto Q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(D<<2+t-4)))
	eV = m.G0
	cw = 16
	be = eV - cw
	m.G0 = be
	m.StepsLeft = b - 1
	cx = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cx
	eW = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	m.StepsLeft = b - 1
	eX = Fn10861(m, eW)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + cw
	X = eU
	ao = base.B2i32(eX == 0)
	goto J
K:
	cy = eY
	goto L
M:
	bf = 0
	e0 = m.G1
	if e0 == 2 {
		goto bz
	}
	R = X
	cB = bf
bA:
	e7 = m.G1
	if e7 == 2 {
		goto bB
	}
	bg = bf
bC:
	fe = m.G1
	if fe == 0 {
		goto bD
	}
	ap = cB
	cD = bf
bE:
	ff = m.G1
	if ff == 0 {
		goto bF
	}
	aq = ap
bG:
	fg = m.G1
	cE = 0
	if base.B2i32(fg == cE)|base.B2i32(bg == cE) != 0 {
		goto bH
	}
	bh = R
bI:
	fj = m.G1
	if fj == 0 {
		goto bJ
	}
	Y = bh
	cF = aq
bK:
	fk = m.G1
	if fk == 0 {
		goto bL
	}
	bi = cF
bM:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bg == 1) != 0 {
		goto bN
	}
	cH = Y
bO:
	fp = m.G1
	if fp == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fz = m.G1
	if fz == 1 {
		d = D
		e = t
		f = X
		g = W
		h = ao
		i = v
		j = 0
		goto a
	}
	ar = bj
	goto N
bz:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	R = e5
	cB = e6
	goto bA
o:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cI
	*(*int32)(unsafe.Add(a, uint32(cL)+4)) = cJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	bj = 0
	goto g
bB:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bg = fd
	goto bC
bD:
	cC = *(*int32)(unsafe.Add(a, uint32(R)))
	ap = cC
	cD = cC & 32768
	goto bE
bF:
	if cD != 0 {
		Y = R
		cF = ap
		goto bK
	}
	aq = int32(uint32(ap)>>16) & 15
	goto bG
bH:
	m.StepsLeft = b - 1
	fh = Fn6033(m, R, aq)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		cI = R
		cJ = aq
		cK = 0
		goto o
	}
	bh = fh
	goto bI
bJ:
	bj = bh
	goto g
bL:
	fl = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	bi = fl
	goto bM
bN:
	m.StepsLeft = b - 1
	fn = Fn6033(m, Y, bi)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fo = m.G1
	if fo == cG {
		cI = Y
		cJ = bi
		cK = cG
		goto o
	}
	cH = fn
	goto bO
bP:
	bj = cH
	goto g
O:
	cM = D - 1
	if cM != 0 {
		E = cM
		F = ar
		goto m
	}
	x = 0
	H = t
	aA = X
	A = ar
	l = 2
	goto c
P:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	cN = base.B2i32(G&255 != 14)
	if cN == 0 {
		goto bQ
	}
	fC = base.B2i32(G == 0)
	if G == 0 {
		aa = E
		ab = t
		ax = fC
		ay = F
		az = G
		goto b
	}
	cO = G & 3
	if cO != 0 {
		aa = E
		ab = t
		ax = cO
		ay = F
		az = G
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	cQ = base.B2i32(cP&31 != 20)
	if cP&31 != 20 {
		aa = E
		ab = t
		ax = cQ
		ay = F
		az = G
		goto b
	}
	x = E
	H = t
	aA = cQ
	A = F
	l = 2
	goto c
bQ:
	x = E
	H = t
	aA = cN
	A = F
	l = 2
	goto c
R:
	cR = base.B2i32(S < 0)
	if S < 0 {
		cl = S
		en = cR
		eo = as
		ep = Z
		eq = at
		er = v
		goto bv
	}
	au = cR
	goto S
T:
	bk = 0
	fF = m.G1
	if fF == 2 {
		goto bR
	}
	cT = bk
	bl = bk
bS:
	fM = m.G1
	if fM == 2 {
		goto bT
	}
	bm = bk
bU:
	fT = m.G1
	if fT == 0 {
		goto bV
	}
	av = cT
bW:
	fV = m.G1
	cU = 0
	if base.B2i32(fV == cU)|base.B2i32(bm == cU) != 0 {
		goto bX
	}
	w = av
bY:
	fY = m.G1
	if fY == 0 {
		goto bZ
	}
	bn = bl
b0:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(bm == 1) != 0 {
		goto b1
	}
b2:
	f3 = m.G1
	if f3 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c1 = 1
	ge = m.G1
	if ge == c1 {
		d = S
		e = au
		f = as
		g = Z
		h = at
		i = v
		j = c1
		goto a
	}
	aw = c0
	goto U
bR:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 8
	fJ = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(cS)))
	fL = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	cT = fK
	bl = fL
	goto bS
q:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = cY
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cW
	*(*int32)(unsafe.Add(a, uint32(cZ)+4)) = cX
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 8
	c0 = 0
	goto p
bT:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	bm = fS
	goto bU
bV:
	fU = *(*int32)(unsafe.Add(a, _consts[109]))
	av = fU
	goto bW
bX:
	m.StepsLeft = b - 1
	fW = Fn5665(m, av, 8, 40)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		cW = av
		cX = bl
		cY = 0
		goto q
	}
	w = fW
	goto bY
bZ:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	fZ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = fZ | 16777216
	bn = w + 16
	goto b0
b1:
	m.StepsLeft = b - 1
	f1 = Fn9448(m, bn, 27761632, 0)
	a = m.M
	b = m.StepsLeft
	cV = 1
	f2 = m.G1
	if f2 == cV {
		cW = w
		cX = bn
		cY = cV
		goto q
	}
	goto b2
b3:
	f4 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = f4 | 32768
	m.StepsLeft = b - 1
	Fn5671(m, w)
	a = m.M
	b = m.StepsLeft
	c0 = w
	goto p
V:
	c2 = aw + 4
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	af = c2
	ag = au
	z = aw
	N = Z
	k = 2
	o = v
	goto d
W:
	c3 = aa - 1
	c4 = ab + 4
	goto X
Y:
	aB = aA
	goto Z
aa:
	if aB != 0 {
		aF = aB
		aG = A
		goto n
	}
	gj = *(*int32)(unsafe.Add(a, _consts[110]))
	aC = gj
	goto ab
ac:
	if aC != 0 {
		c6 = aC
		goto ak
	}
	gl = *(*int32)(unsafe.Add(a, _consts[111]))
	ac = gl
	goto ad
ae:
	c5 = gm
	goto af
ag:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(c == 2) != 0 {
		goto b4
	}
	bo = ac
b5:
	gr = m.G1
	if gr == 0 {
		goto b6
	}
b7:
	bp = bo
	goto ah
b4:
	m.StepsLeft = b - 1
	gp = Fn10027(m, 25183211, 12)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		d = x
		e = H
		f = ac
		g = A
		h = l
		i = v
		j = 2
		goto a
	}
	bo = gp
	goto b5
b6:
	*(*int32)(unsafe.Add(a, _consts[111])) = bo
	goto b7
ai:
	*(*int32)(unsafe.Add(a, _consts[110])) = bp
	goto aj
al:
	aD = c6
	goto am
an:
	c7 = 1
	m.StepsLeft = b - 1
	gv = Fn4514(m, A, 28520064, 0, c7, aD)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == c7 {
		d = x
		e = H
		f = aD
		g = A
		h = l
		i = v
		j = 3
		goto a
	}
	c8 = gv
	goto ao
ap:
	aE = *(*int32)(unsafe.Add(a, uint32(u)+28))
	c9 = base.B2i32(aE != 10)
	if aE != 10 {
		goto b8
	}
	bq = 2
b9:
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = bq
	da = c9
	db = bq
	goto aq
b8:
	gy = base.B2i32(aE&-3 == 0)
	if aE&-3 == 0 {
		aF = c9
		aG = gy
		goto n
	}
	bq = 6
	goto b9
ar:
	br = 0
	gA = m.G1
	if gA == 2 {
		goto ca
	}
	dd = br
	bs = br
cb:
	gH = m.G1
	if gH == 2 {
		goto cc
	}
	bt = br
cd:
	gO = m.G1
	if gO == 0 {
		goto ce
	}
	aH = dd
cf:
	gQ = m.G1
	de = 0
	if base.B2i32(gQ == de)|base.B2i32(bt == de) != 0 {
		goto cg
	}
	y = aH
ch:
	gT = m.G1
	if gT == 0 {
		goto ci
	}
	bu = bs
cj:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(bt == 1) != 0 {
		goto ck
	}
cl:
	gY = m.G1
	if gY == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	g9 = m.G1
	if g9 == 1 {
		d = x
		e = H
		f = aF
		g = aG
		h = l
		i = v
		j = 4
		goto a
	}
	q = dk
	goto as
ca:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 8
	gE = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dc)))
	gG = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	dd = gF
	bs = gG
	goto cb
s:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = di
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dg
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = dh
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	dk = 0
	goto r
cc:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	bt = gN
	goto cd
ce:
	gP = *(*int32)(unsafe.Add(a, _consts[109]))
	aH = gP
	goto cf
cg:
	m.StepsLeft = b - 1
	gR = Fn5665(m, aH, 8, 40)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		dg = aH
		dh = bs
		di = 0
		goto s
	}
	y = gR
	goto ch
ci:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 2
	gU = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gU | 16777216
	bu = y + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	gW = Fn9448(m, bu, 27761632, 0)
	a = m.M
	b = m.StepsLeft
	df = 1
	gX = m.G1
	if gX == df {
		dg = y
		dh = bu
		di = df
		goto s
	}
	goto cl
cm:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = gZ | 32768
	m.StepsLeft = b - 1
	Fn5671(m, y)
	a = m.M
	b = m.StepsLeft
	dk = y
	goto r
at:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(q+4))) = bv
	dl = base.B2i32(x <= bv)
	if x <= bv {
		af = x
		ag = H
		z = q
		N = dl
		k = l
		o = v
		goto d
	}
	dm = dl
	goto au
aw:
	hc = *(*int32)(unsafe.Add(a, uint32(I)))
	aI = hc
	goto ax
ay:
	bx = 0
	he = m.G1
	if he == 2 {
		goto cn
	}
	n = aI
	do = bx
	dp = bx
co:
	hm = m.G1
	if hm == 2 {
		goto cp
	}
	aJ = bx
cq:
	ht = m.G1
	if ht == 0 {
		goto cr
	}
	aK = do
	ad = dp
cs:
	hv = m.G1
	if hv == 0 {
		goto ct
	}
	aL = aK
cu:
	hw = m.G1
	if hw == 0 {
		goto cv
	}
	bB = aL
cw:
	hz = m.G1
	ds = 0
	if base.B2i32(hz == ds)|base.B2i32(aJ == ds) != 0 {
		goto cx
	}
	aM = bB
cy:
	hC = m.G1
	if base.B2i32(hC == 0)&base.B2i32(aM == 2) != 0 {
		bD = n
		dv = aM
		goto cz
	}
	aN = aM
cA:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aJ == 1) != 0 {
		goto cB
	}
	du = n
cC:
	aO = du
	bC = aN
t:
	hG = m.G1
	if hG == 0 {
		goto cD
	}
	bD = aO
	dv = bC
cz:
	hH = m.G1
	if hH == 0 {
		goto cE
	}
	bE = bD
cF:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(aJ == 2) != 0 {
		goto cG
	}
cH:
	hL = m.G1
	if hL == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hV = m.G1
	if hV == 1 {
		d = L
		e = I
		f = q
		g = aI
		h = l
		i = bw
		j = 5
		goto a
	}
	r = dw
	goto az
cn:
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh - 12
	hi = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hi)))
	hj = *(*int32)(unsafe.Add(a, uint32(by)))
	hk = *(*int32)(unsafe.Add(a, uint32(by)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(by)+4))
	n = hj
	do = hl
	dp = hk
	goto co
h:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = bH
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = ad
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	dw = 0
	goto u
cp:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aJ = hs
	goto cq
cr:
	hu = m.G0
	dq = hu - 16
	m.G0 = dq
	aK = base.B2i32(n&255 == 14)
	ad = dq
	goto cs
ct:
	if aK != 0 {
		aO = n
		bC = aK
		goto t
	}
	aL = base.B2i32(n == 0)
	goto cu
cv:
	if aL != 0 {
		bA = aL
		goto i
	}
	bz = n & 3
	if bz != 0 {
		bA = bz
		goto i
	}
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if hx&31 == 20 {
		aO = n
		bC = bz
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(n)))
	hy = base.B2i32(dr&31 != 5)
	if dr&31 != 5 {
		bA = hy
		goto i
	}
	aN = n
	goto cA
i:
	bB = bA
	goto cw
cx:
	m.StepsLeft = b - 1
	hA = Fn7702(m, n, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		bF = n
		bG = bB
		bH = 0
		goto h
	}
	aM = hA
	goto cy
cB:
	m.StepsLeft = b - 1
	hE = Fn10034(m, aN)
	a = m.M
	b = m.StepsLeft
	dt = 1
	hF = m.G1
	if hF == dt {
		bF = n
		bG = aN
		bH = dt
		goto h
	}
	du = hE
	goto cC
cD:
	m.G0 = ad + 16
	dw = aO
	goto u
cE:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bD
	hI = *(*int32)(unsafe.Add(a, _consts[1]))
	bE = hI
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5099(m, bE, 25250964, ad)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		bF = bE
		bG = dv
		bH = 2
		goto h
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if r&255 == 14 {
		goto cJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(r+20)))
	dx = hX
cK:
	aP = base.B2i32(dx&14 == 8)
cL:
	if aP != 0 {
		aS = r
		bN = aP
		goto aJ
	}
	bJ = aP
	goto aB
cJ:
	if uint32(r) < 44800 {
		aP = 0
		goto cL
	}
	dx = int32(uint32(r) >> 8)
	goto cK
aC:
	hZ = m.G1
	if hZ == 2 {
		goto cM
	}
	aQ = q
	bK = r
cN:
	h6 = m.G1
	h7 = m.G1
	if h7 == 2 {
		goto cO
	}
	dz = 0
cP:
	if base.B2i32(h6 == 0)|base.B2i32(dz == 0) != 0 {
		goto cQ
	}
	dB = aQ
cR:
	ih = m.G1
	if ih == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ir = m.G1
	if ir == 1 {
		d = L
		e = I
		f = q
		g = r
		h = l
		i = bJ
		j = 6
		goto a
	}
	bL = dE
	goto aD
cM:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(dy)))
	h5 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	aQ = h4
	bK = h5
	goto cN
cT:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dA
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aQ
	*(*int32)(unsafe.Add(a, uint32(dD)+4)) = bK
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 8
	dE = 0
	goto v
cO:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dz = id
	goto cP
cQ:
	dA = 0
	m.StepsLeft = b - 1
	ie = Fn6050(m, aQ, bK, dA)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cT
	}
	dB = ie
	goto cR
cS:
	if dB != 0 {
		goto cU
	}
	dC = 0
cV:
	dE = dC
	goto v
cU:
	dC = 6
	goto cV
aE:
	bM = bL & -3
	if bM != 0 {
		dI = L
		bO = I
		aV = r
		bP = bM
		goto aP
	}
	ae = bM
	goto aF
aG:
	m.StepsLeft = b - 1
	iu = Fn6067(m, q, r, 6)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		d = L
		e = I
		f = q
		g = r
		h = l
		i = ae
		j = 7
		goto a
	}
	dF = iu
	goto aH
aI:
	dG = I + 4
	aR = L - 1
	dH = base.B2i32(aR == 0)
	if aR == 0 {
		af = aR
		ag = dG
		z = q
		N = dH
		k = l
		o = ae
		goto d
	}
	L = aR
	I = dG
	dn = dH
	bw = ae
	goto av
aK:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aS
	iy = *(*int32)(unsafe.Add(a, _consts[50]))
	aT = iy
	aU = u + 16
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5099(m, aT, 25387625, aU)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == 1 {
		d = aT
		e = aU
		f = q
		g = aS
		h = l
		i = bN
		j = 8
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	iD = *(*int32)(unsafe.Add(a, _consts[50]))
	aW = iD
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5099(m, aW, 25387653, u)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		d = aW
		e = bO
		f = q
		g = aV
		h = l
		i = bP
		j = 9
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	iI = Fn6078(m, z)
	a = m.M
	b = m.StepsLeft
	iJ = m.G1
	if iJ == 1 {
		d = af
		e = ag
		f = z
		g = N
		h = k
		i = o
		j = 10
		goto a
	}
	s = iI
	goto aW
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = dJ
	aX = base.B2i32(s == dJ)
	goto aY
aZ:
	if aX != 0 {
		ah = aX
		goto e
	}
	dK = s & 3
	if dK != 0 {
		ah = dK
		goto e
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	bQ = iM & 8
	if bQ != 0 {
		ah = bQ
		goto e
	}
	bR = bQ
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn10641(m, s)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		d = bR
		e = s
		f = z
		g = N
		h = k
		i = o
		j = 11
		goto a
	}
	goto a2
a3:
	iQ = m.G1
	if iQ == 2 {
		goto cW
	}
	aY = Q
cX:
	iX = m.G1
	iY = m.G1
	if iY == 2 {
		goto cY
	}
	dL = 0
cZ:
	if base.B2i32(iX == 0)|base.B2i32(dL == 0) != 0 {
		goto c0
	}
	dN = aY
c1:
	i7 = m.G1
	if i7 == 0 {
		goto c2
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ji = m.G1
	if ji == 1 {
		d = ah
		e = s
		f = z
		g = N
		h = k
		i = o
		j = 12
		goto a
	}
	T = dP
	goto a4
cW:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 4
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	aY = iW
	goto cX
c3:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	dO = 4
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + dO
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = aY
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + dO
	dP = 0
	goto w
cY:
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 - 4
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	dL = i4
	goto cZ
c0:
	dM = 1
	m.StepsLeft = b - 1
	i5 = Fn4433(m, aY, dM)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == dM {
		goto c3
	}
	dN = i5
	goto c1
c2:
	dP = dN
	goto w
a5:
	jk = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aZ = jk
	goto a6
a7:
	dQ = 0
	jm = m.G1
	if jm == 2 {
		goto c4
	}
	U = T
	dR = aZ
	bT = dQ
c5:
	ju = m.G1
	if ju == 2 {
		goto c6
	}
	a0 = dQ
c7:
	jB = m.G1
	if jB == 0 {
		goto c8
	}
	ai = dR
c9:
	jD = m.G1
	if ai != 0 {
		goto da
	}
	dS = 1
db:
	if dS != 0 {
		goto dc
	}
	V = U
dd:
	jI = m.G1
	if jI != 0 {
		goto de
	}
	a1 = V + 4
df:
	jJ = m.G1
	if base.B2i32(jJ == 0)|base.B2i32(a0 == 1) != 0 {
		goto dg
	}
	O = ai
dh:
	jM = m.G1
	if jM == 0 {
		goto di
	}
	bV = a1
dj:
	jN = m.G1
	if jN == 0 {
		goto dk
	}
dl:
	jO = m.G1
	if base.B2i32(jO == 0)|base.B2i32(a0 == 2) != 0 {
		goto dm
	}
j:
	jQ = m.G1
	if jQ == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	j0 = m.G1
	if j0 == 1 {
		d = aZ
		e = s
		f = z
		g = T
		h = k
		i = o
		j = 13
		goto a
	}
	b2 = b1
	goto a8
c4:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 12
	jq = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(jq)))
	jr = *(*int32)(unsafe.Add(a, uint32(bS)))
	js = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	U = jr
	dR = jt
	bT = js
	goto c5
l:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bZ
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = bW
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = bY
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 12
	b1 = 0
	goto k
c6:
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx - 4
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	a0 = jA
	goto c7
c8:
	jC = *(*int32)(unsafe.Add(a, uint32(U)))
	ai = base.B2i32(jC&31 != 2)
	goto c9
da:
	dS = jD
	goto db
dc:
	jE = m.G1
	dT = 0
	if base.B2i32(jE == dT)|base.B2i32(a0 == dT) != 0 {
		goto do
	}
	bU = U
dp:
	jH = m.G1
	if jH == 0 {
		goto dq
	}
	V = bU
	goto dd
do:
	m.StepsLeft = b - 1
	jF = Fn4448(m, U)
	a = m.M
	b = m.StepsLeft
	jG = m.G1
	if jG == 1 {
		bW = U
		bX = ai
		bY = bT
		bZ = 0
		goto l
	}
	bU = jF
	goto dp
dq:
	b1 = bU
	goto k
de:
	a1 = bT
	goto df
dg:
	m.StepsLeft = b - 1
	jK = Fn4450(m, V)
	a = m.M
	b = m.StepsLeft
	dU = 1
	jL = m.G1
	if jL == dU {
		bW = V
		bX = ai
		bY = a1
		bZ = dU
		goto l
	}
	O = jK
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	bV = base.B2i32(O == 0)
	goto dj
dk:
	if bV != 0 {
		goto j
	}
	if O&3 != 0 {
		goto j
	}
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn5669(m, V, O)
	a = m.M
	b = m.StepsLeft
	jP = m.G1
	if jP == 1 {
		bW = V
		bX = O
		bY = bV
		bZ = 2
		goto l
	}
	goto j
dn:
	b1 = O
	goto k
a9:
	m.StepsLeft = b - 1
	j2 = Fn9959(m, T, s)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		d = b2
		e = s
		f = z
		g = T
		h = k
		i = o
		j = 14
		goto a
	}
	p = j2
	goto ba
bb:
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	if j5&1 != 0 {
		goto dr
	}
	dV = 96
ds:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+dV)))
	dW = b3 + 20
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(b3+16))))
	if j6&1 != 0 {
		goto dt
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = j7
du:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(dX+8))) = b4
	a2 = b3
	J = base.B2i32(b4 == 0)
	B = b4
	goto bc
dr:
	dV = 104
	goto ds
dt:
	dX = dW
	goto du
bd:
	if J != 0 {
		goto f
	}
	if B&3 != 0 {
		goto f
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5669(m, a2, B)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		d = a2
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 15
		goto a
	}
	goto f
bg:
	aj = a2
	goto bh
bi:
	dY = kb
	goto bj
bk:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(c == 16) != 0 {
		goto dv
	}
	a4 = aj
dw:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(c == 17) != 0 {
		goto dx
	}
dy:
	b5 = a4
	goto bl
dv:
	ke = m.G1
	if ke == 2 {
		goto dz
	}
	a3 = k
dA:
	kl = m.G1
	km = m.G1
	if km == 2 {
		goto dB
	}
	dZ = 0
dC:
	if base.B2i32(kl == 0)|base.B2i32(dZ == 0) != 0 {
		goto dD
	}
	d0 = a3
dE:
	kv = m.G1
	if kv == 0 {
		goto dF
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kG = m.G1
	if kG == 1 {
		d = aj
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 16
		goto a
	}
	a4 = d2
	goto dw
dz:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 4
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	a3 = kk
	goto dA
dG:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + d1
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = a3
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF + d1
	d2 = 0
	goto x
dB:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	dZ = ks
	goto dC
dD:
	m.StepsLeft = b - 1
	kt = Fn7699(m, a3, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dG
	}
	d0 = kt
	goto dE
dF:
	d2 = d0
	goto x
dx:
	m.StepsLeft = b - 1
	Fn9956(m, Q, a4, p)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		d = a4
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 17
		goto a
	}
	goto dy
bm:
	b6 = 0
	kK = m.G1
	if kK == 2 {
		goto dH
	}
	ak = Q
	b7 = p
	d3 = b6
	d4 = b6
dI:
	kT = m.G1
	if kT == 2 {
		goto dJ
	}
	b8 = b6
dK:
	k0 = m.G1
	if k0 == 0 {
		goto dL
	}
	al = b7
	a6 = d3
	a7 = d4
dM:
	k4 = m.G1
	if al != 0 {
		goto dN
	}
	d5 = 1
dO:
	if d5 != 0 {
		goto dP
	}
	cb = al
dQ:
	k9 = m.G1
	if k9 == 0 {
		goto dR
	}
	a8 = ak
	cc = a6
dS:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(b8 == 1) != 0 {
		goto dT
	}
	d8 = a8
dU:
	ld = m.G1
	if ld == 0 {
		goto dV
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ln = m.G1
	if ln == 1 {
		d = b5
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 18
		goto a
	}
	ee = ed
	goto bn
dH:
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN - 16
	kO = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(kO)))
	kP = *(*int32)(unsafe.Add(a, uint32(a5)))
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kR = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	kS = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	ak = kP
	b7 = kS
	d3 = kQ
	d4 = kR
	goto dI
z:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = ec
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = d9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ea
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = eb
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = a7
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 16
	ed = 0
	goto y
dJ:
	kU = m.G2
	kV = m.G2
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kW - 4
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	b8 = kZ
	goto dK
dL:
	k1 = m.G0
	b9 = k1 - 16
	m.G0 = b9
	*(*int32)(unsafe.Add(a, uint32(b9)+12)) = b7
	k2 = *(*int32)(unsafe.Add(a, _consts[60]))
	k3 = *(*int32)(unsafe.Add(a, _consts[64]))
	al = k3
	a6 = k2
	a7 = b9
	goto dM
dN:
	d5 = k4
	goto dO
dP:
	k5 = m.G1
	d6 = 0
	if base.B2i32(k5 == d6)|base.B2i32(b8 == d6) != 0 {
		goto dW
	}
	ca = al
dX:
	k8 = m.G1
	if k8 == 0 {
		goto dY
	}
dZ:
	cb = ca
	goto dQ
dW:
	m.StepsLeft = b - 1
	k6 = Fn10027(m, 25287943, 9)
	a = m.M
	b = m.StepsLeft
	k7 = m.G1
	if k7 == 1 {
		d9 = ak
		ea = al
		eb = a6
		ec = 0
		goto z
	}
	ca = k6
	goto dX
dY:
	*(*int32)(unsafe.Add(a, _consts[64])) = ca
	goto dZ
dR:
	if ak != 0 {
		goto d0
	}
	d7 = a6
d1:
	a8 = d7
	cc = a7 + 12
	goto dS
d0:
	d7 = ak
	goto d1
dT:
	cd = 1
	m.StepsLeft = b - 1
	lb = Fn10999(m, a8, cb, cd, cc)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == cd {
		d9 = a8
		ea = cb
		eb = cc
		ec = cd
		goto z
	}
	d8 = lb
	goto dU
dV:
	m.G0 = a7 + 16
	ed = d8
	goto y
bo:
	lp = m.G0
	ef = 16
	ce = lp - ef
	m.G0 = ce
	m.StepsLeft = b - 1
	eg = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = eg
	lq = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	m.StepsLeft = b - 1
	lr = Fn10862(m, lq)
	a = m.M
	b = m.StepsLeft
	m.G0 = ce + ef
	am = base.B2i32(base.B2i32(lr != 0) == 0)
	goto bp
bq:
	eh = ls
	goto br
bs:
	lt = m.G1
	if base.B2i32(lt == 0)|base.B2i32(c == 19) != 0 {
		goto d2
	}
	el = am
d3:
	em = el
	goto bt
d2:
	cf = 0
	lu = m.G1
	if lu == 2 {
		goto d4
	}
	ba = cf
	ch = cf
	ci = p
d5:
	lC = m.G1
	lD = m.G1
	if lD == 2 {
		goto d6
	}
	ei = cf
d7:
	if base.B2i32(lC == 0)|base.B2i32(ei == 0) != 0 {
		goto d8
	}
	ej = ba
d9:
	lM = m.G1
	if lM == 0 {
		goto ea
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	lW = m.G1
	if lW == 1 {
		d = am
		e = p
		f = J
		g = B
		h = k
		i = o
		j = 19
		goto a
	}
	el = ek
	goto d3
d4:
	lv = m.G2
	lw = m.G2
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lx - 12
	ly = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(ly)))
	lz = *(*int32)(unsafe.Add(a, uint32(cg)))
	lA = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	ba = lz
	ch = lA
	ci = lB
	goto d5
eb:
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = cj
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR + 4
	lS = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = ba
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = ch
	*(*int32)(unsafe.Add(a, uint32(ck)+8)) = ci
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + 12
	ek = 0
	goto A
d6:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 4
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	ei = lJ
	goto d7
d8:
	cj = 0
	m.StepsLeft = b - 1
	lK = Fn11138(m, ba, ch, ci, cj, cj)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		goto eb
	}
	ej = lK
	goto d9
ea:
	ek = ej
	goto A
bu:
	m.G0 = u + 32
	m.StepsLeft = b
	return p
bw:
	es = 0
	lZ = m.G1
	if lZ == 2 {
		goto ec
	}
	bb = cl
	cn = es
	co = -1
ed:
	ma = m.G1
	if ma == 2 {
		goto ee
	}
	cp = es
ef:
	mh = m.G1
	et = 0
	if base.B2i32(mh == et)|base.B2i32(cp == et) != 0 {
		goto eg
	}
	cq = bb
eh:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(cp == 1) != 0 {
		goto ei
	}
ej:
	mm = m.G1
	if mm == 0 {
		goto ek
	}
el:
	mw = m.G1
	if mw == 1 {
		d = cl
		e = en
		f = eo
		g = ep
		h = eq
		i = er
		j = 20
		goto a
	}
	goto bx
ec:
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 - 12
	l6 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(l6)))
	l7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	l8 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	bb = l7
	cn = l8
	co = l9
	goto ed
B:
	mn = m.G2
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	*(*int32)(unsafe.Add(a, uint32(mo))) = ew
	mp = m.G2
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mp))) = mr + 4
	ms = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(ms)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ev
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = co
	mt = m.G2
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mv + 12
	goto el
ee:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cp = mg
	goto ef
eg:
	m.StepsLeft = b - 1
	mi = Fn10881(m, bb, cn, co)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		ev = bb
		ew = 0
		goto B
	}
	cq = mi
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn5273(m, cq)
	a = m.M
	b = m.StepsLeft
	eu = 1
	ml = m.G1
	if ml == eu {
		ev = cq
		ew = eu
		goto B
	}
	goto ej
ek:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ds, dt, du, dv, dw, A, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, c, d, r, b4, B, aX, v, t, b5, x, dH, dI, dJ, dK, dL int32
	var dM, dN, f, dO, b6, b7, aY, L, dP, b8, aZ, dQ, dR, dS, dT, dU int32
	var b9, dV, dW, ca, cb, dX, dY, dZ, d0, d1, d2, d3, cc, d4, d5, cd int32
	var d6, ap, aq, d7, d8, ce, ar, d9, cf, ea, eb, cg, a0, ec, ed, ee int32
	var ef, eg, eh, ei, ch, ej, ek, el, ci, em, a1, en, eo, G, e, ep int32
	var cj, eq, a2, er, es, et, eu, ev, a3, ew, ex, ey, R, ck, cl, ez int32
	var eA, eB, eC, eD, eE, eF, a4, eG, eH, a5, eI, eJ, eK, eL, as, a6 int32
	var eM, cm, eN, eO, a7, eP, eQ, cn, eR, eS, co, cp, eT, eU, eV, eW int32
	var eX, eY, a8, eZ, e0, e1, cq, e2, e3, e4, cr, cs, a9, e5, e6, e7 int32
	var at, e8, H, e9, ct, cu, S, fa, fb, fc, fd, fe, u, ff, fg, fh int32
	var y, fi, fj, au, fk, fl, fm, T, fn, fo, U, cv, fp, av, fq, fr int32
	var fs, ft, fu, V, fv, fw, fx, fy, fz, ba, bb, aw, cw, cx, fA, fB int32
	var fC, fD, fE, fF, fG, cy, fH, fI, bc, cz, fJ, fK, fL, bd, be, fM int32
	var cA, fN, fO, cB, fP, fQ, fR, fS, fT, fU, fV, W, fW, fX, fY, cC int32
	var fZ, D, f0, cD, f1, f2, bf, ax, I, f3, bg, bh, f4, f5, bi, f6 int32
	var cE, bj, f7, X, ay, f8, f9, ga, bk, gb, bl, bm, az, bn, bo, gc int32
	var aA, gd, ge, gf, gg, gh, aB, gi, gj, gk, gl, J, O, Y, cF, gm int32
	var gn, gp, gq, gr, gs, gt, bp, gu, P, gv, gw, cG, cH, cI, aC, aD int32
	var gx, bq, cJ, gy, cK, gz, gA, gB, cL, gC, cM, aE, aF, gD, gE, br int32
	var gF, cN, gG, gH, cO, cP, cQ, cR, gI, gJ, gK, gL, gM, gN, aG, gO int32
	var gP, gQ, cS, gR, cT, bs, bt, z, E, bu, gS, aH, gT, gU, gV, gW int32
	var gX, Z, gY, gZ, g0, g1, g2, bv, bw, aI, cU, cV, g3, g4, g5, g6 int32
	var g7, g8, g9, cW, ha, hb, bx, cX, hc, hd, he, by, bz, hf, cY, hg int32
	var hh, cZ, hi, hj, hk, hl, hm, hn, ho, aa, hp, hq, hr, c0, hs, s int32
	var ht, c1, hu, hv, bA, w, aJ, hw, bB, bC, hx, hy, aK, hz, aL, hA int32
	var bD, bE, hB, hC, bF, hD, bG, ab, K, hE, hF, hG, hH, N, hI, hJ int32
	var hK, hL, bH, bI, aM, ac, ad, hM, bJ, bK, hN, hO, bL, hP, hQ, c2 int32
	var hR, hS, bM, aN, bN, hT, c3, hU, hV, c4, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, hW, bX, ae, c5, aO, aP, aQ, aR, aS, aT, hX, hY, af int32
	var hZ, h0, h1, h2, h3, h4, h5, h6, aU, h7, h8, h9, ia, ib, ic, id int32
	var ie, c6, ig, ih, c7, ii, ij, ik, il, im, in, c8, io, ip, iq, ir int32
	var is, c9, it, aV, iu, iv, iw, ix, ag, ah, Q, ai, aj, ak, al, am int32
	var an, iy, da, iz, iA, iB, iC, iD, bY, iE, iF, iG, ao, bZ, db, iH int32
	var iI, iJ, iK, iL, iM, iN, b0, iO, iP, aW, dc, iQ, dd, de, iR, iS int32
	var iT, iU, b1, iV, df, iW, iX, dg, dh, iY, iZ, i0, i1, i2, i3, b2 int32
	var i4, i5, i6, i7, i8, di, dj, dk, dl, dm, dn, do, dp, dq, i9, ja int32
	var b3, jb, jc, jd, g, h, i, j, k, l, n, o, p, q, je, jf int32
	var jg, jh, ji, jj, C, jk, jl, jm int32
	var dr int64
	F = 0
	ds = m.G1
	if ds == 2 {
		goto w
	}
	c = l0
	d = l1
	r = l2
	b4 = F
	B = F
	aX = F
	v = F
	t = F
	b5 = F
	x = F
x:
	dH = m.G1
	if dH == 2 {
		goto y
	}
	f = F
z:
	dO = m.G1
	if dO == 0 {
		goto A
	}
	aY = b4
	L = b5
B:
	dP = m.G1
	b8 = 0
	if base.B2i32(dP == b8)|base.B2i32(f == b8) != 0 {
		goto C
	}
	a1 = aY
D:
	en = m.G1
	if en == 0 {
		goto E
	}
	G = a1
	e = aX
F:
	ep = m.G1
	if G != 0 {
		goto G
	}
	cj = 1
H:
	if cj != 0 {
		goto I
	}
	bX = c
	ae = d
	c5 = r
	aO = G
	aP = B
	aQ = e
	aR = v
	aS = t
	aT = x
J:
	hX = m.G1
	if hX == 0 {
		goto K
	}
	af = c5
L:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(f == 18) != 0 {
		goto M
	}
	aV = bX
N:
	iu = m.G1
	if iu == 0 {
		goto O
	}
P:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 19) != 0 {
		goto Q
	}
R:
	ix = m.G1
	if ix == 0 {
		goto S
	}
	ag = aV
	ah = ae
	Q = af
	ai = aO
	aj = aP
	ak = aQ
	al = aR
	am = aS
	an = aT
b:
	iy = m.G1
	if base.B2i32(iy == 0)|base.B2i32(f == 20) != 0 {
		goto T
	}
U:
	i8 = m.G1
	if i8 == 0 {
		goto V
	}
	di = ag
	dj = ah
	dk = Q
	dl = ai
	dm = aj
	dn = ak
	do = al
	dp = am
	dq = an
W:
	i9 = m.G1
	if i9 == 0 {
		goto X
	}
	b3 = di
Y:
	jb = m.G1
	if base.B2i32(jb == 0)|base.B2i32(f == 21) != 0 {
		goto Z
	}
aa:
	jd = m.G1
	if jd == 0 {
		goto ab
	}
	m.StepsLeft = b
	return
w:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 40
	dw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = dx
	d = dG
	r = dy
	b4 = dz
	B = dB
	aX = dA
	v = dC
	t = dD
	b5 = dE
	x = dF
	goto x
a:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = q
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(jj)))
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
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 40
	m.StepsLeft = b
	return
y:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	f = dN
	goto z
A:
	b6 = m.G0
	b7 = b6 - 16
	m.G0 = b7
	aY = b6
	L = b7
	goto B
C:
	aZ = 0
	dQ = m.G1
	if dQ == 2 {
		goto ac
	}
	ca = aZ
	cb = aZ
ad:
	dX = m.G1
	if dX == 2 {
		goto ae
	}
	cc = aZ
af:
	d4 = m.G1
	if d4 == 0 {
		goto ag
	}
	ap = ca
	aq = cb
ah:
	d7 = m.G1
	if d7 == 0 {
		goto ai
	}
	ar = ap
aj:
	d9 = m.G1
	cf = 0
	if base.B2i32(d9 == cf)|base.B2i32(cc == cf) != 0 {
		goto ak
	}
	cg = ar
al:
	a0 = cg
f:
	ec = m.G1
	if ec == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	em = m.G1
	if em == 1 {
		g = c
		h = d
		i = r
		j = aY
		k = B
		l = aX
		n = v
		o = t
		p = x
		q = 0
		goto a
	}
	a1 = ci
	goto D
ac:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	dW = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	ca = dV
	cb = dW
	goto ad
an:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ar
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aq
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	ci = 0
	goto g
ae:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	cc = d3
	goto af
ag:
	d5 = m.G0
	cd = d5 - 16
	m.G0 = cd
	d6 = *(*int32)(unsafe.Add(a, _consts[58]))
	ap = d6
	aq = cd
	goto ah
ai:
	if ap == 0 {
		goto ao
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[59]))
	if d8 == 0 {
		a0 = ap
		goto f
	}
	m.StepsLeft = b - 1
	ce = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = ce
	ar = ce
	goto aj
ao:
	a0 = 28502544
	goto f
ak:
	m.StepsLeft = b - 1
	ea = Fn11228(m, ar)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto an
	}
	cg = ea
	goto al
am:
	m.G0 = aq + 16
	ci = a0
	goto g
E:
	eo = *(*int32)(unsafe.Add(a, uint32(a1)))
	G = base.B2i32(base.B2i32(d&14 == 10)&base.B2i32(174 < uint32(d)) == 0)
	e = eo
	goto F
G:
	cj = ep
	goto H
I:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 1) != 0 {
		goto ap
	}
aq:
	e3 = m.G1
	if e3 == 0 {
		goto ar
	}
	a9 = G
as:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 2) != 0 {
		goto at
	}
	at = a9
au:
	e8 = m.G1
	if e8 != 0 {
		goto av
	}
	H = base.B2i32(at == 0)
aw:
	e9 = m.G1
	if H|e9 == 0 {
		goto ax
	}
	S = at
ay:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 3) != 0 {
		goto az
	}
aA:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 4) != 0 {
		goto aB
	}
	u = x
aC:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(f == 5) != 0 {
		goto aD
	}
	y = r
aE:
	fi = m.G1
	if fi == 0 {
		goto aF
	}
	au = S
aG:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 6) != 0 {
		goto aH
	}
	T = H
aI:
	fn = m.G1
	fo = m.G1
	if fo != 0 {
		goto aJ
	}
	U = base.B2i32(T != 2)
aK:
	if U != 0 {
		goto aL
	}
	cv = 1
aM:
	if cv != 0 {
		goto aN
	}
	bl = y
	bm = U
	az = T
	bn = v
	bo = t
aO:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(f == 10) != 0 {
		goto aP
	}
	cT = bn
aQ:
	bs = bl
	bt = bm
	z = az
	E = cT
	bu = bo
aR:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 11) != 0 {
		goto aS
	}
	s = bt
aT:
	ht = m.G1
	if ht == 0 {
		goto aU
	}
	w = bs
	aJ = bu
aV:
	hw = m.G1
	if hw == 0 {
		goto aW
	}
	bC = aJ
aX:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
aZ:
	aK = bC
h:
	hz = m.G1
	if hz == 0 {
		goto a0
	}
	aL = e
a1:
	hA = m.G1
	if hA == 0 {
		goto a2
	}
	bE = aL
a3:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(f == 13) != 0 {
		goto a4
	}
a5:
	bF = bE
i:
	hD = m.G1
	if hD == 0 {
		goto a6
	}
	ab = bF
	K = aK
a7:
	hE = m.G1
	if hE == 0 {
		goto a8
	}
a9:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 14) != 0 {
		goto ba
	}
c:
	hH = m.G1
	if hH == 0 {
		goto bb
	}
	N = ab
bc:
	hI = m.G1
	if hI == 0 {
		goto bd
	}
be:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 15) != 0 {
		goto bf
	}
d:
	hL = m.G1
	if hL == 0 {
		goto bg
	}
	aM = w
	ac = z
	ad = E
bh:
	hM = m.G1
	if hM == 0 {
		goto bi
	}
	bK = aM
bj:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(f == 16) != 0 {
		goto bk
	}
bl:
	bL = bK
j:
	hP = m.G1
	if hP == 0 {
		goto bm
	}
	aN = d
	bN = bL
bn:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(f == 17) != 0 {
		goto bo
	}
	c4 = c
bp:
	bO = c4
	bP = aN
	bQ = bN
	bR = s
	bS = ac
	bT = N
	bU = ad
	bV = K
	bW = u
k:
	hW = m.G1
	if hW == 0 {
		goto bq
	}
	bX = bO
	ae = bP
	c5 = bQ
	aO = bR
	aP = bS
	aQ = bT
	aR = bU
	aS = bV
	aT = bW
	goto J
ap:
	a2 = 0
	er = m.G1
	if er == 2 {
		goto br
	}
	R = c
	ck = a2
	cl = a2
bs:
	ez = m.G1
	if ez == 2 {
		goto bt
	}
	a4 = a2
bu:
	eG = m.G1
	if eG == 0 {
		goto bv
	}
	as = ck
	a6 = cl
bw:
	eM = m.G1
	cm = 0
	if base.B2i32(eM == cm)|base.B2i32(a4 == cm) != 0 {
		goto bx
	}
	a7 = R
by:
	eP = m.G1
	if eP == 0 {
		goto bz
	}
bA:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(a4 == 1) != 0 {
		goto bB
	}
bC:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
l:
	cq = 1
	e2 = m.G1
	if e2 == cq {
		g = c
		h = d
		i = r
		j = G
		k = B
		l = e
		n = v
		o = t
		p = x
		q = cq
		goto a
	}
	goto aq
br:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(a3)))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	R = ew
	ck = ey
	cl = ex
	goto bs
m:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = cp
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = co
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a6
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	goto l
bt:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	a4 = eF
	goto bu
bv:
	eH = m.G0
	a5 = eH - 16
	m.G0 = a5
	dr = *(*int64)(unsafe.Add(a, uint32(R+80)))
	if dr == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	eK = Fn4423(m, dr)
	a = m.M
	b = m.StepsLeft
	if eK == 0 {
		goto n
	}
o:
	m.G0 = a5 + 16
	goto l
n:
	eL = *(*int32)(unsafe.Add(a, _consts[112]))
	as = a5
	a6 = eL
	goto bw
bE:
	eI = *(*int32)(unsafe.Add(a, _consts[105]))
	if eI != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	eJ = Fn8409(m)
	a = m.M
	b = m.StepsLeft
	if eJ != 0 {
		goto o
	}
	goto n
bx:
	m.StepsLeft = b - 1
	eN = Fn4426(m, R)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		co = R
		cp = 0
		goto m
	}
	a7 = eN
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(as))) = a7
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn5099(m, a6, 25210213, as)
	a = m.M
	b = m.StepsLeft
	cn = 1
	eR = m.G1
	if eR == cn {
		co = a7
		cp = cn
		goto m
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if r == 0 {
		ag = c
		ah = d
		Q = r
		ai = G
		aj = B
		ak = e
		al = v
		am = t
		an = x
		goto b
	}
	if r&3 != 0 {
		ag = c
		ah = d
		Q = r
		ai = G
		aj = B
		ak = e
		al = v
		am = t
		an = x
		goto b
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if e4&31 != 5 {
		ag = c
		ah = d
		Q = r
		ai = G
		aj = B
		ak = e
		al = v
		am = t
		an = x
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cs = base.B2i32(cr == 0)
	if cr == 0 {
		di = c
		dj = d
		dk = r
		dl = cs
		dm = B
		dn = e
		do = v
		dp = t
		dq = x
		goto W
	}
	a9 = cs
	goto as
at:
	m.StepsLeft = b - 1
	e6 = Fn10774(m, c, d)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		g = c
		h = d
		i = r
		j = a9
		k = B
		l = e
		n = v
		o = t
		p = x
		q = 2
		goto a
	}
	at = e6
	goto au
av:
	H = B
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, uint32(at+8)))
	cu = base.B2i32(ct != 10)
	if ct != 10 {
		bO = c
		bP = d
		bQ = r
		bR = cu
		bS = H
		bT = e
		bU = v
		bV = t
		bW = x
		goto k
	}
	S = cu
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10775(m, c, d, 10)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		g = c
		h = d
		i = r
		j = S
		k = H
		l = e
		n = v
		o = t
		p = x
		q = 3
		goto a
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	fd = Fn10774(m, c, d)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = c
		h = d
		i = r
		j = S
		k = H
		l = e
		n = v
		o = t
		p = x
		q = 4
		goto a
	}
	u = fd
	goto aC
aD:
	m.StepsLeft = b - 1
	fg = Fn9553(m, r)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		g = c
		h = d
		i = r
		j = S
		k = H
		l = e
		n = v
		o = t
		p = u
		q = 5
		goto a
	}
	y = fg
	goto aE
aF:
	fj = *(*int32)(unsafe.Add(a, _consts[113]))
	au = fj
	goto aG
aH:
	m.StepsLeft = b - 1
	fl = Fn6051(m, au, y)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		g = c
		h = d
		i = y
		j = au
		k = H
		l = e
		n = v
		o = t
		p = u
		q = 6
		goto a
	}
	T = fl
	goto aI
aJ:
	U = au
	goto aK
aL:
	cv = fn
	goto aM
aN:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 7) != 0 {
		goto bF
	}
	D = T
bG:
	f0 = m.G1
	if f0 == 0 {
		goto bH
	}
	ax = U
	I = v
bI:
	f3 = m.G1
	if f3 == 0 {
		goto bJ
	}
	bh = ax
bK:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 8) != 0 {
		goto bL
	}
bM:
	bi = bh
p:
	f6 = m.G1
	if f6 == 0 {
		goto bN
	}
	X = bi
	ay = t
bO:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(f == 9) != 0 {
		goto bP
	}
	bk = y
bQ:
	gb = m.G1
	if gb == 0 {
		bs = bk
		bt = X
		z = D
		E = I
		bu = ay
		goto aR
	}
	bl = bk
	bm = X
	az = D
	bn = I
	bo = ay
	goto aO
bF:
	av = 0
	fq = m.G1
	if fq == 2 {
		goto bR
	}
	ba = av
	bb = 24
	aw = 27881752
	cw = av
	cx = av
bS:
	fA = m.G1
	if fA == 2 {
		goto bT
	}
	cy = av
bU:
	fH = m.G1
	if fH == 0 {
		goto bV
	}
	bd = cw
	be = cx
bW:
	fM = m.G1
	cA = 0
	if base.B2i32(fM == cA)|base.B2i32(cy == cA) != 0 {
		goto bX
	}
	cB = aw
bY:
	fP = m.G1
	if fP == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fZ = m.G1
	if fZ == 1 {
		g = c
		h = d
		i = y
		j = U
		k = T
		l = e
		n = v
		o = t
		p = u
		q = 7
		goto a
	}
	D = cC
	goto bG
bR:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(V)))
	fw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ba = fv
	bb = fw
	aw = fx
	cw = fz
	cx = fy
	goto bS
b0:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ba
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bd
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	cC = 0
	goto q
bT:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cy = fG
	goto bU
bV:
	fI = m.G0
	bc = fI - 16
	m.G0 = bc
	m.StepsLeft = b - 1
	cz = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = cz
	fJ = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+12)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK+328)))
	bd = fL
	be = bc
	goto bW
bX:
	m.StepsLeft = b - 1
	fN = Fn5676(m, bd, ba, bb, aw)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		goto b0
	}
	cB = fN
	goto bY
bZ:
	m.G0 = be + 16
	cC = cB
	goto q
bH:
	cD = D + 20
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if f1&1 == 0 {
		goto b1
	}
	bf = cD
b2:
	*(*int32)(unsafe.Add(a, uint32(bf))) = y
	ax = base.B2i32(y == 0)
	I = bf
	goto bI
b1:
	f2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	bf = f2
	goto b2
bJ:
	if ax != 0 {
		bi = ax
		goto p
	}
	bg = y & 3
	if bg != 0 {
		bi = bg
		goto p
	}
	bh = bg
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5669(m, D, y)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		g = c
		h = d
		i = y
		j = bh
		k = D
		l = e
		n = I
		o = t
		p = u
		q = 8
		goto a
	}
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 2
	cE = I + 20
	bj = I + 16
	*(*int32)(unsafe.Add(a, uint32(cE))) = bj
	*(*int32)(unsafe.Add(a, uint32(bj))) = bj
	f7 = *(*int32)(unsafe.Add(a, _consts[113]))
	X = f7
	ay = cE
	goto bO
bP:
	m.StepsLeft = b - 1
	f9 = Fn6067(m, X, y, D)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		g = c
		h = d
		i = y
		j = X
		k = D
		l = e
		n = I
		o = ay
		p = u
		q = 9
		goto a
	}
	bk = f9
	goto bQ
aP:
	aA = 0
	gd = m.G1
	if gd == 2 {
		goto b3
	}
	J = az
	O = 27881752
	Y = aA
	cF = aA
b4:
	gm = m.G1
	if gm == 2 {
		goto b5
	}
	bp = aA
b6:
	gu = m.G1
	if gu != 0 {
		goto b7
	}
	P = base.B2i32(J == 0)
b8:
	gv = m.G1
	if gv == 0 {
		goto b9
	}
	cI = aA
	aC = Y
	aD = P
ca:
	gx = m.G1
	if gx == 0 {
		goto cb
	}
cc:
	gy = m.G1
	cK = 0
	if base.B2i32(gy == cK)|base.B2i32(bp == cK) != 0 {
		goto cd
	}
ce:
	gA = m.G1
	if gA == 0 {
		goto cf
	}
cg:
	gB = m.G1
	if gB == 0 {
		goto ch
	}
	aE = aC
	aF = aD
e:
	gD = m.G1
	if gD == 0 {
		goto ci
	}
	br = O
cj:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(bp == 1) != 0 {
		goto ck
	}
cl:
	gH = m.G1
	if gH == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gR = m.G1
	if gR == 1 {
		g = c
		h = d
		i = bl
		j = bm
		k = az
		l = e
		n = bn
		o = bo
		p = u
		q = 10
		goto a
	}
	cT = cS
	goto aQ
b3:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 16
	gh = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = *(*int32)(unsafe.Add(a, uint32(aB)))
	gj = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = gi
	O = gj
	Y = gl
	cF = gk
	goto b4
s:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = cR
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = J
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cP
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 16
	cS = 0
	goto r
b5:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	bp = gt
	goto b6
b7:
	P = cF
	goto b8
b9:
	if P != 0 {
		aE = Y
		aF = P
		goto e
	}
	if J&3 != 0 {
		aE = Y
		aF = P
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	if gw&31 != 12 {
		aE = Y
		aF = P
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(J+16)))
	cH = cG & -2
	cI = cH
	aC = cG
	aD = cH
	goto ca
cb:
	bq = cI
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == bq {
		goto cg
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bq+52)))
	if cJ != 0 {
		bq = cJ
		goto cn
	}
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5139(m, aD, O)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		cO = O
		cP = aC
		cQ = aD
		cR = 0
		goto s
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	cL = J + 20
	if aC&1 != 0 {
		goto co
	}
	gC = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = gC
cp:
	cS = cM
	goto r
co:
	cM = cL
	goto cp
ci:
	gE = *(*int32)(unsafe.Add(a, uint32(O)))
	br = gE
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5140(m, J, br)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gG = m.G1
	if gG == cN {
		cO = br
		cP = aE
		cQ = aF
		cR = cN
		goto s
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	aH = 0
	gT = m.G1
	if gT == 2 {
		goto cq
	}
	bv = aH
	bw = 44
	aI = 27881688
	cU = aH
	cV = aH
cr:
	g3 = m.G1
	if g3 == 2 {
		goto cs
	}
	cW = aH
ct:
	ha = m.G1
	if ha == 0 {
		goto cu
	}
	by = cU
	bz = cV
cv:
	hf = m.G1
	cY = 0
	if base.B2i32(hf == cY)|base.B2i32(cW == cY) != 0 {
		goto cw
	}
	cZ = aI
cx:
	hi = m.G1
	if hi == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hs = m.G1
	if hs == 1 {
		g = c
		h = d
		i = bs
		j = bt
		k = z
		l = e
		n = E
		o = bu
		p = u
		q = 11
		goto a
	}
	s = c0
	goto aT
cq:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 20
	gX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = *(*int32)(unsafe.Add(a, uint32(Z)))
	gZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bv = gY
	bw = gZ
	aI = g0
	cU = g2
	cV = g1
	goto cr
cz:
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = 0
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 4
	ho = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bz
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = by
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 20
	c0 = 0
	goto t
cs:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cW = g9
	goto ct
cu:
	hb = m.G0
	bx = hb - 16
	m.G0 = bx
	m.StepsLeft = b - 1
	cX = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cX
	hc = *(*int32)(unsafe.Add(a, uint32(cX+28)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+12)))
	he = *(*int32)(unsafe.Add(a, uint32(hd+328)))
	by = he
	bz = bx
	goto cv
cw:
	m.StepsLeft = b - 1
	hg = Fn5676(m, by, bv, bw, aI)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		goto cz
	}
	cZ = hg
	goto cx
cy:
	m.G0 = bz + 16
	c0 = cZ
	goto t
aU:
	c1 = s + 20
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if hu&1 == 0 {
		goto cA
	}
	bA = c1
cB:
	*(*int32)(unsafe.Add(a, uint32(bA+12))) = e
	w = bA
	aJ = base.B2i32(e == 0)
	goto aV
cA:
	hv = *(*int32)(unsafe.Add(a, uint32(c1)))
	bA = hv
	goto cB
aW:
	if aJ != 0 {
		aK = aJ
		goto h
	}
	bB = e & 3
	if bB != 0 {
		aK = bB
		goto h
	}
	bC = bB
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5669(m, s, e)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = e
		n = E
		o = bC
		p = u
		q = 12
		goto a
	}
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(w+16))) = c
	aL = base.B2i32(c == 0)
	goto a1
a2:
	if aL != 0 {
		bF = aL
		goto i
	}
	bD = c & 3
	if bD != 0 {
		bF = bD
		goto i
	}
	bE = bD
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5669(m, s, c)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = bE
		n = E
		o = aK
		p = u
		q = 13
		goto a
	}
	goto a5
a6:
	bG = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(w+20))) = bG
	ab = bG
	K = base.B2i32(bG == 0)
	goto a7
a8:
	if K != 0 {
		goto c
	}
	if ab&3 != 0 {
		goto c
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5669(m, s, ab)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		g = c
		h = d
		i = w
		j = s
		k = z
		l = ab
		n = E
		o = K
		p = u
		q = 14
		goto a
	}
	goto c
bb:
	*(*int64)(unsafe.Add(a, uint32(w+28))) = 10
	*(*int32)(unsafe.Add(a, uint32(w+24))) = d
	*(*int32)(unsafe.Add(a, uint32(w+8))) = z
	N = base.B2i32(z == 0)
	goto bc
bd:
	if N != 0 {
		goto d
	}
	if z&3 != 0 {
		goto d
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn5669(m, s, z)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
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
bg:
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 16
	bH = E + 20
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w+4))) = bI
	*(*int32)(unsafe.Add(a, uint32(u+12))) = s
	*(*int32)(unsafe.Add(a, uint32(bI))) = w
	*(*int32)(unsafe.Add(a, uint32(bH))) = w
	aM = base.B2i32(s == 0)
	ac = bH
	ad = bI
	goto bh
bi:
	if aM != 0 {
		bL = aM
		goto j
	}
	bJ = s & 3
	if bJ != 0 {
		bL = bJ
		goto j
	}
	bK = bJ
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5669(m, c, s)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		g = c
		h = d
		i = bK
		j = s
		k = ac
		l = N
		n = ad
		o = K
		p = u
		q = 16
		goto a
	}
	goto bl
bm:
	hQ = *(*int32)(unsafe.Add(a, _consts[63]))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(hQ+200))))
	hR = base.B2i32(c2&1 == 0)
	if c2&1 == 0 {
		bO = c
		bP = d
		bQ = hR
		bR = s
		bS = ac
		bT = N
		bU = ad
		bV = K
		bW = u
		goto k
	}
	if d&1 != 0 {
		goto cC
	}
	m.StepsLeft = b - 1
	hS = Fn10035(m, d)
	a = m.M
	b = m.StepsLeft
	bM = hS
cD:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bM
	aN = L + 12
	bN = bM
	goto bn
cC:
	bM = d<<8 | 14
	goto cD
bo:
	c3 = 1
	m.StepsLeft = b - 1
	hU = Fn10999(m, c, 2929, c3, aN)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == c3 {
		g = c
		h = aN
		i = bN
		j = s
		k = ac
		l = N
		n = ad
		o = K
		p = u
		q = 17
		goto a
	}
	c4 = hU
	goto bp
bq:
	m.G0 = L + 16
	m.StepsLeft = b
	return
K:
	hY = *(*int32)(unsafe.Add(a, _consts[114]))
	af = hY
	goto L
M:
	h0 = m.G1
	if h0 == 2 {
		goto cE
	}
	aU = ae
cF:
	h7 = m.G1
	h8 = m.G1
	if h8 == 2 {
		goto cG
	}
	c6 = 0
cH:
	if base.B2i32(h7 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cI
	}
	c7 = aU
cJ:
	ii = m.G1
	if ii == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	it = m.G1
	if it == 1 {
		g = bX
		h = ae
		i = af
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = 18
		goto a
	}
	aV = c9
	goto N
cE:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 4
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	aU = h6
	goto cF
cL:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(il))) = in + c8
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = aU
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + c8
	c9 = 0
	goto u
cG:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	c6 = ie
	goto cH
cI:
	m.StepsLeft = b - 1
	ig = Fn9738(m, aU)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto cL
	}
	c7 = ig
	goto cJ
cK:
	c9 = c7
	goto u
O:
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5099(m, af, 25388167, L)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		g = aV
		h = ae
		i = af
		j = aO
		k = aP
		l = aQ
		n = aR
		o = aS
		p = aT
		q = 19
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	da = 0
	iz = m.G1
	if iz == 2 {
		goto cM
	}
	ao = Q
	bZ = 5
	db = da
cN:
	iH = m.G1
	if iH == 2 {
		goto cO
	}
	b0 = da
cP:
	iO = m.G1
	iP = m.G1
	if iP != 0 {
		goto cQ
	}
	aW = base.B2i32(ao != 10)
cR:
	if aW != 0 {
		goto cS
	}
	dc = 1
cT:
	if dc != 0 {
		goto cU
	}
cV:
	iT = m.G1
	if iT == 0 {
		goto cW
	}
	b1 = aW
cX:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(b0 == 1) != 0 {
		goto cY
	}
cZ:
	iX = m.G1
	if iX == 0 {
		goto c0
	}
c1:
	i7 = m.G1
	if i7 == 1 {
		g = ag
		h = ah
		i = Q
		j = ai
		k = aj
		l = ak
		n = al
		o = am
		p = an
		q = 20
		goto a
	}
	goto U
cM:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 12
	iD = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	iF = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	ao = iE
	bZ = iF
	db = iG
	goto cN
v:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dh
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ao
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = dg
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 12
	goto c1
cO:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 4
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	b0 = iN
	goto cP
cQ:
	aW = db
	goto cR
cS:
	dc = iO
	goto cT
cU:
	iQ = m.G1
	dd = 0
	if base.B2i32(iQ == dd)|base.B2i32(b0 == dd) != 0 {
		goto c2
	}
c3:
	iS = m.G1
	if iS == 0 {
		goto c4
	}
	goto cV
c2:
	de = 0
	m.StepsLeft = b - 1
	Fn5129(m, 25281270, de)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		dg = aW
		dh = de
		goto v
	}
	goto c3
c4:
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	iU = Fn5143(m, ao)
	a = m.M
	b = m.StepsLeft
	b1 = iU
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn5142(m, ao, b1, bZ)
	a = m.M
	b = m.StepsLeft
	df = 1
	iW = m.G1
	if iW == df {
		dg = b1
		dh = df
		goto v
	}
	goto cZ
c0:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	ja = *(*int32)(unsafe.Add(a, _consts[50]))
	b3 = ja
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5099(m, b3, 25268305, 0)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		g = b3
		h = dj
		i = dk
		j = dl
		k = dm
		l = dn
		n = do
		o = dp
		p = dq
		q = 21
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn11326(m, w, z, k, G, g, H, Z)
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
	a7 = B
	bU = k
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
	O = B
	bQ = k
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
	a7 = O
	bU = bQ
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
	O = eu
	bQ = bI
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
	dA = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = dA
	aD = L
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5099(m, aC, 25350671, aD)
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
	cn = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = cn
	aR = cn
	goto ak
al:
	cp = 1
	m.StepsLeft = b - 1
	Fn10873(m, aR, cp)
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
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, c1, c2, c3, c4, c5, e, c6, c7, c8, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, dk, d, g, h, n, T, bx, aK, aL, by, K int32
	var bz, U, V, W, X, dl, dm, dn, do, dp, dq, dr, L, ds, dt, bA int32
	var du, Y, b, Z, dv, bB, dw, dx, dy, bC, bD, dz, dA, bE, dB, aM int32
	var dC, dD, dE, dF, N, aa, bF, bG, dG, bH, bI, dH, bJ, bK, ab, aN int32
	var aO, aP, ac, ad, bL, bM, aQ, aR, ae, aS, aT, aU, aV, dI, bN, dJ int32
	var bO, bP, bQ, bR, F, O, bS, i, z, bT, bU, j, P, dK, bV, bW int32
	var k, p, o, dL, aW, aX, dM, bX, bY, bZ, dN, b0, Q, q, A, dO int32
	var dP, dQ, G, B, b1, af, dR, aY, b2, ag, dS, ah, dT, R, S, b3 int32
	var b4, b5, dU, b6, dV, ai, aj, ak, dW, al, dX, dY, dZ, d0, d1, H int32
	var d2, d3, d4, d5, d6, d7, am, aZ, a0, a1, a2, b7, d8, d9, ea, eb int32
	var ec, ed, ee, b8, ef, b9, C, ca, eg, eh, a3, cb, cc, an, ei, cd int32
	var ej, ek, ce, D, el, em, en, eo, ep, eq, er, es, I, et, eu, ev int32
	var cf, cg, ew, a4, ex, ch, ci, a5, a6, a7, a8, ey, ao, ap, aq, ar int32
	var ez, cj, eA, eB, eC, eD, eE, eF, eG, ck, eH, eI, eJ, eK, eL, eM int32
	var eN, cl, eO, eP, J, a9, eQ, cm, eR, eS, eT, eU, eV, eW, eX, eY int32
	var cn, eZ, e0, e1, e2, e3, e4, e5, ba, co, cp, cq, e6, as, bb, bc int32
	var cr, cs, ct, cu, cv, r, s, t, w, u, e7, cw, at, cx, cy, cz int32
	var cA, cB, cC, bd, cD, cE, cF, cG, cH, cI, cJ, e8, cK, e9, cL, be int32
	var fa, cM, fb, cN, bf, fc, fd, cO, fe, bg, bh, bi, bj, bk, bl, cP int32
	var bm, bn, bo, cQ, ff, bp, fg, fh, fi, fj, fk, x, fl, fm, fn, fo int32
	var fp, fq, fr, fs, au, bq, br, bs, bt, bu, bv, cR, ft, fu, fv, fw int32
	var fx, fy, fz, cS, fA, cT, E, cU, fB, fC, bw, cV, cW, av, fD, cX int32
	var fE, fF, cY, v, fG, fH, fI, fJ, fK, fL, fM, fN, y, fO, fP, fQ int32
	var cZ, fR, c0, fS, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, fT, fU, fV, fW, fX, fY, f, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb int64
	_ = eR
	l = 0
	c1 = m.G1
	if c1 == 2 {
		goto p
	}
	d = l0
	g = l1
	h = l2
	n = l3
	T = l4
	bx = l
	aK = l
	aL = l
	by = l
	K = l
	bz = l
	U = l
	V = l
	W = l
	X = l
q:
	dl = m.G1
	if dl == 2 {
		goto r
	}
	L = l
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	Y = bx
	b = by
	Z = bz
u:
	dv = m.G1
	bB = 0
	if base.B2i32(dv == bB)|base.B2i32(L == bB) != 0 {
		goto v
	}
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	ae = Y
	aS = aK
	aT = aL
	aU = K
	aV = Z
y:
	dI = m.G1
	if dI == 0 {
		goto z
	}
	bP = aT
	bQ = U
	bR = V
	F = W
	O = X
A:
	bS = ae
	i = aS
	z = bP
	bT = aU
	bU = aV
	j = bQ
	P = bR
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dK = m.G1
	if dK == 0 {
		goto C
	}
	k = bS
	p = bT
	o = bU
D:
	dL = m.G1
	if dL == 0 {
		goto E
	}
	ai = p
	aj = o
	ak = j
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(L == 1) != 0 {
		goto G
	}
	a4 = k
H:
	ex = m.G1
	if ex == 0 {
		goto I
	}
	ci = ak
J:
	a5 = a4
	a6 = ai
	a7 = aj
	a8 = ci
K:
	ey = m.G1
	if ey == 0 {
		goto L
	}
	ao = a5
	ap = a6
	aq = a7
	ar = a8
d:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(L == 2) != 0 {
		goto M
	}
N:
	e5 = m.G1
	if e5 == 0 {
		goto O
	}
	ba = ao
	co = ap
	cp = aq
	cq = ar
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	ct = ba
	cu = i
	cv = co
R:
	r = ct
	s = cu
	t = cv
	w = cp
	u = cq
a:
	e7 = m.G1
	if e7 == 0 {
		goto S
	}
	cz = z
	cA = w
	cB = P
T:
	cC = r
	bd = s
	cD = cz
	cE = t
	cF = cA
	cG = u
	cH = cB
	cI = F
	cJ = O
U:
	e8 = m.G1
	if e8 == 0 {
		goto V
	}
	bi = d
	bj = g
	bk = h
	bl = n
	cP = cC
	bm = cD
	bn = cE
	bo = cG
	cQ = cH
W:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(L == 3) != 0 {
		goto X
	}
	c0 = bm
Y:
	fS = m.G1
	if fS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 60
	c5 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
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
	dk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = c6
	g = dk
	h = c7
	n = c8
	T = c9
	bx = da
	aK = db
	aL = dc
	by = dd
	K = df
	bz = de
	U = dg
	V = dh
	W = di
	X = dj
	goto q
c:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = aJ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aB
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aE
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = aF
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aG
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aH
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aI
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 60
	m.StepsLeft = c
	return 0
r:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	L = dr
	goto s
t:
	dt = m.G0
	bA = dt + -64
	m.G0 = bA
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = d + 156
	b = bA
	Z = du
	goto u
v:
	m.StepsLeft = c - 1
	Fn11755(m, Y, Z, h)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aw = d
		ax = g
		ay = h
		az = n
		aA = Y
		aB = aK
		aC = aL
		aD = K
		aE = Z
		aF = U
		aG = V
		aH = W
		aI = X
		aJ = 0
		goto c
	}
	goto w
x:
	if n == 0 {
		goto aa
	}
	dy = *(*int32)(unsafe.Add(a, uint32(n+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bD = dy - bC
	if g == 0 {
		aM = bD
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = bD
	aa = dz - bC
f:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if bF == 0 {
		ab = aa
		aN = N
		aO = K
		aP = 1
		goto g
	}
	bG = 4
	dG = *(*int32)(unsafe.Add(a, uint32(h+bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(dG+bF<<2-bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	dH = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	bJ = bI + dH
	if uint32(N) < uint32(bJ) {
		goto ab
	}
	bK = N
ac:
	ab = aa
	aN = bK
	aO = bI
	aP = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN - ab
	if T != 0 {
		goto ad
	}
	ac = 50
ae:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d+477))))
	bL = base.B2i32(ad == 1)
	if bL == 0 {
		goto af
	}
	aQ = ac | 4
	aR = bL
h:
	ae = aP
	aS = aQ
	aT = ad
	aU = aO
	aV = aR
	goto y
e:
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if dC == 0 {
		goto ag
	}
	dD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+8)))
	N = aM
	aa = dF
	goto f
ah:
	dA = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(d+172)))
	dB = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = dA - bE
	aa = dB - bE
	goto f
aa:
	if g != 0 {
		goto ah
	}
	aM = 0
	goto e
ag:
	ab = 0
	aN = aM
	aO = K
	aP = 1
	goto g
ab:
	bK = bJ
	goto ac
ad:
	ac = 114
	goto ae
af:
	bM = base.B2i32(ad != 255)
	if ad != 255 {
		aQ = ac
		aR = bM
		goto h
	}
	aQ = ac | 8
	aR = bM
	goto h
z:
	if ae != 0 {
		cC = ae
		bd = aS
		cD = aT
		cE = aU
		cF = aV
		cG = U
		cH = V
		cI = W
		cJ = X
		goto U
	}
	bN = h + 4
	dJ = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = 0
	bP = bO
	bQ = dJ
	bR = bO
	F = d + 28
	O = bN
	goto A
C:
	bV = *(*int32)(unsafe.Add(a, uint32(z+j)))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	k = bV
	p = bW
	o = bW - 48
	goto D
E:
	switch o {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		ao = k
		ap = p
		aq = o
		ar = j
		goto d
	case 3:
		a5 = k
		a6 = p
		a7 = o
		a8 = j
		goto K
	case 38:
		ba = k
		co = p
		cp = o
		cq = j
		goto P
	case 39, 40:
		goto ak
	default:
	}
	switch p - 142 {
	case 0:
		goto al
	default:
		ao = k
		ap = p
		aq = o
		ar = j
		goto d
	case 2, 9:
	}
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(F)))
	b6 = dU + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = b6
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	f2 = *(*int64)(unsafe.Add(a, uint32(k+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f2
	ai = dV
	aj = b + 32
	ak = b6
	goto F
aj:
	r = k
	s = i & 65473
	t = p
	w = o
	u = j
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if A == 0 {
		R = A
		S = Q
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if dO != 1 {
		R = A
		S = Q
		goto b
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(A+2))))
	if dP&8 != 0 {
		R = A
		S = Q
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(A+20)))
	G = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if G == 0 {
		R = G
		S = Q
		goto b
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if B != 86 {
		goto am
	}
	b2 = 2
	ag = G + b2
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dS&b2 == 0 {
		goto an
	}
	if q&2 == 0 {
		ah = q
		goto j
	}
	ah = q&-13 | 8
j:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dT&32 == 0 {
		b3 = ag
		b4 = ah
		b5 = B
		goto k
	}
	r = ag
	s = ah
	t = B
	w = o
	u = j
	goto a
ao:
	bZ = i & -17
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if dN&4 != 0 {
		goto ap
	}
	b0 = bZ
aq:
	Q = bZ
	q = b0
	goto i
al:
	aW = k + 2
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	dM = aX&65485 | 18
	*(*uint16)(unsafe.Add(a, uint32(aW))) = uint16(dM)
	bX = i & -3
	if aX&16 != 0 {
		goto ar
	}
	bY = bX
as:
	r = aX
	s = bY
	t = bX
	w = aW
	u = j
	goto a
ai:
	if T != 0 {
		goto ao
	}
	Q = p
	q = i & 65519
	goto i
ar:
	bY = i
	goto as
ap:
	b0 = i
	goto aq
k:
	r = b3
	s = b4 & 65503
	t = b5
	w = o
	u = j
	goto a
b:
	b3 = R
	b4 = q & 65521
	b5 = S
	goto k
am:
	if B != 142 {
		R = G
		S = B
		goto b
	}
	b1 = 2
	af = G + b1
	dR = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	aY = dR&65485 | 18
	*(*uint16)(unsafe.Add(a, uint32(af))) = uint16(aY)
	if q&b1 == 0 {
		r = af
		s = q
		t = B
		w = aY
		u = j
		goto a
	}
	r = af
	s = q&-13 | 8
	t = B
	w = aY
	u = j
	goto a
an:
	ah = q & 65521
	goto j
G:
	al = 0
	dX = m.G1
	if dX == 2 {
		goto at
	}
	am = ai
	aZ = ak
	a0 = al
	a1 = aj
	a2 = k
	b7 = al
au:
	d8 = m.G1
	if d8 == 2 {
		goto av
	}
	b8 = al
aw:
	ef = m.G1
	if ef == 0 {
		goto ax
	}
	C = b7
	ca = al
ay:
	eg = m.G1
	if eg == 0 {
		goto az
	}
aA:
	ei = m.G1
	cd = 0
	if base.B2i32(ei == cd)|base.B2i32(b8 == cd) != 0 {
		goto aB
	}
	ce = C
aC:
	D = ce
aD:
	el = m.G1
	if el == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = 1
	ew = m.G1
	if ew == cg {
		aw = d
		ax = g
		ay = h
		az = n
		aA = k
		aB = i
		aC = z
		aD = ai
		aE = aj
		aF = ak
		aG = P
		aH = F
		aI = O
		aJ = cg
		goto c
	}
	a4 = cf
	goto H
at:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	am = d2
	aZ = d7
	a0 = d3
	a1 = d4
	a2 = d5
	b7 = d6
	goto au
aF:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = C
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 24
	cf = 0
	goto l
av:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	b8 = ee
	goto aw
ax:
	b9 = *(*int32)(unsafe.Add(a, uint32(am)))
	C = b9
	ca = base.B2i32(b9 == 0)
	goto ay
az:
	if ca != 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C+8)))
	cb = eh - a3
	cc = C + a3
	an = (-12 - cc) & 3
	if uint32(cb) < uint32(an) {
		goto m
	}
	if !(uint32(cb-an) < 20) {
		*(*int32)(unsafe.Add(a, uint32(C+8))) = an + a3 + 20
		D = an + (cc + 12)
		goto aD
	}
m:
	goto aA
aB:
	m.StepsLeft = c - 1
	ej = Fn11646(m, am, 20, 4)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aF
	}
	ce = ej
	goto aC
aE:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(D)+2)) = uint16(a0)
	em = 51
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(em)
	f3 = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = f3
	cf = D
	goto l
I:
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(ch+z))) = a4
	ci = ch
	goto J
L:
	r = a5
	s = i & 65473
	t = a6
	w = a7
	u = a8
	goto a
M:
	cj = 0
	eA = m.G1
	if eA == 2 {
		goto aG
	}
	ck = cj
aH:
	eH = m.G1
	if eH == 2 {
		goto aI
	}
	cl = cj
aJ:
	eO = m.G1
	if eO == 0 {
		goto aK
	}
	a9 = ck
aL:
	eQ = m.G1
	cm = 0
	if base.B2i32(eQ == cm)|base.B2i32(cl == cm) != 0 {
		goto aM
	}
aN:
	eT = m.G1
	if eT == 0 {
		goto aO
	}
aP:
	e4 = m.G1
	if e4 == 1 {
		aw = d
		ax = g
		ay = h
		az = n
		aA = ao
		aB = i
		aC = z
		aD = ap
		aE = aq
		aF = ar
		aG = P
		aH = F
		aI = O
		aJ = 2
		goto c
	}
	goto N
aG:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ck = eG
	goto aH
aQ:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cn = 4
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + cn
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = a9
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + cn
	goto aP
aI:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	cl = eN
	goto aJ
aK:
	eP = m.G0
	J = eP - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 5241
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = 25260225
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(J))) = 25373942
	a9 = J
	goto aL
aM:
	m.StepsLeft = c - 1
	eR = Fn12706(m, 28487104, 25402922, a9)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto aQ
	}
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn12559(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(ba+2))))
	if as&16 != 0 {
		goto aR
	}
	bb = i & -17
aS:
	if as&2 != 0 {
		goto aT
	}
	bc = bb & -15
aU:
	cr = bc & -33
	if as&32 != 0 {
		goto aV
	}
	cs = cr
aW:
	ct = as
	cu = cs
	cv = cr
	goto R
aR:
	bb = i
	goto aS
aT:
	bc = bb
	goto aU
aV:
	cs = bc
	goto aW
S:
	cw = z + 4
	at = P + 1
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	cy = base.B2i32(uint32(at) < uint32(cx))
	if uint32(at) < uint32(cx) {
		bS = r
		i = s
		z = cw
		bT = t
		bU = cy
		j = u
		P = at
		goto B
	}
	cz = cw
	cA = cy
	cB = at
	goto T
V:
	cK = d + 28
	e9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	be = 0
	if g != 0 {
		goto aX
	}
	cN = be
	bf = be
aY:
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	if n != 0 {
		goto aZ
	}
	bg = 0
	bh = be
a0:
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bh
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(h)))
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = f7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f6
	bi = b + 8
	bj = b + 16
	bk = b + 24
	bl = bd & 65535
	cP = bg
	bm = bh
	bn = fc
	bo = cL
	cQ = bf
	goto W
aX:
	fa = *(*int32)(unsafe.Add(a, uint32(g+8)))
	cM = *(*int32)(unsafe.Add(a, uint32(g+4)))
	fb = *(*int32)(unsafe.Add(a, uint32(d+172)))
	cN = cM - fb
	bf = fa - cM
	goto aY
aZ:
	fd = *(*int32)(unsafe.Add(a, uint32(n+8)))
	cO = *(*int32)(unsafe.Add(a, uint32(n+4)))
	fe = *(*int32)(unsafe.Add(a, uint32(d+172)))
	bg = fd - cO
	bh = cO - fe
	goto a0
X:
	bp = 0
	fg = m.G1
	if fg == 2 {
		goto a1
	}
	au = bn
	bq = bo
	br = bl
	bs = bk
	bt = bj
	bu = bi
	bv = b
	cR = bp
a2:
	ft = m.G1
	if ft == 2 {
		goto a3
	}
	cS = bp
a4:
	fA = m.G1
	if fA == 0 {
		goto a5
	}
	E = cR
	cU = bp
a6:
	fB = m.G1
	if fB == 0 {
		goto a7
	}
a8:
	fD = m.G1
	cX = 0
	if base.B2i32(fD == cX)|base.B2i32(cS == cX) != 0 {
		goto a9
	}
	cY = E
ba:
	v = cY
bb:
	fG = m.G1
	if fG == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fR = m.G1
	if fR == 1 {
		aw = bi
		ax = bj
		ay = bk
		az = bl
		aA = cP
		aB = bd
		aC = bm
		aD = bn
		aE = cF
		aF = bo
		aG = cQ
		aH = cI
		aI = cJ
		aJ = 3
		goto c
	}
	c0 = cZ
	goto Y
a1:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(x)))
	fm = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(x)+20))
	fq = *(*int32)(unsafe.Add(a, uint32(x)+24))
	fr = *(*int32)(unsafe.Add(a, uint32(x)+28))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+4))
	au = fl
	bq = fs
	br = fm
	bs = fn
	bt = fo
	bu = fp
	bv = fq
	cR = fr
	goto a2
bd:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = au
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = E
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 32
	cZ = 0
	goto n
a3:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cS = fz
	goto a4
a5:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	E = cT
	cU = base.B2i32(cT == 0)
	goto a6
a7:
	if cU != 0 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(E+4)))
	bw = *(*int32)(unsafe.Add(a, uint32(E+8)))
	cV = fC - bw
	cW = E + bw
	av = (-12 - cW) & 3
	if uint32(cV) < uint32(av) {
		goto o
	}
	if !(uint32(cV-av) < 40) {
		*(*int32)(unsafe.Add(a, uint32(E+8))) = av + bw + 40
		v = av + (cW + 12)
		goto bb
	}
o:
	goto a8
a9:
	m.StepsLeft = c - 1
	fE = Fn11646(m, au, 40, 4)
	a = m.M
	c = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bd
	}
	cY = fE
	goto ba
bc:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bq
	*(*uint16)(unsafe.Add(a, uint32(v)+2)) = uint16(br)
	fH = 86
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(fH)
	f8 = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(bs)))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = gb
	cZ = v
	goto n
Z:
	m.G0 = b - -64
	m.StepsLeft = c
	return c0
}
