package p87

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p77"
	"unsafe"
)

func Fn433(m *base.Module, l0 int32, l1 int32) int32 {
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
	ds = Fn7620(m, ak, al, aj)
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
	Fn3992(m, bh, 16909890, 0)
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
	dO = Fn7938(m, 16820206, 4)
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
	dS = Fn7944(m, bj)
	a = m.M
	b = m.StepsLeft
	an = dS
	goto B
C:
	m.StepsLeft = b - 1
	dU = Fn4759(m, t, an)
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
	d1 = Fn7938(m, 16781491, 4)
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
	d5 = Fn7944(m, bm)
	a = m.M
	b = m.StepsLeft
	ap = d5
	goto N
O:
	m.StepsLeft = b - 1
	d7 = Fn4759(m, t, ap)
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
	ew = Fn7605(m, av)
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
	Fn7609(m, aw)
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
	eH = Fn3280(m, ay, ax, az, 0, H, 7)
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
	Fn3285(m, aA)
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
	e4 = Fn7938(m, 16941691, 2)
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
	e9 = Fn8624(m, l, aH, co, J)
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
	fg = Fn7938(m, 16941792, 2)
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
	fl = Fn8624(m, l, aJ, cq, x)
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
	fs = Fn7938(m, 16781491, 4)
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
	fw = Fn7944(m, bu)
	a = m.M
	b = m.StepsLeft
	aL = fw
	goto av
aw:
	m.StepsLeft = b - 1
	fy = Fn4774(m, t, aL, l)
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
	fE = Fn7938(m, 16781491, 4)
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
	fI = Fn7944(m, bw)
	a = m.M
	b = m.StepsLeft
	aM = fI
	goto aF
aG:
	m.StepsLeft = b - 1
	fK = Fn4759(m, t, aM)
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
	fR = Fn7938(m, 16820206, 4)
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
	fV = Fn7944(m, bA)
	a = m.M
	b = m.StepsLeft
	aN = fV
	goto aR
aS:
	m.StepsLeft = b - 1
	fX = Fn4759(m, t, aN)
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
	gn = Fn7605(m, aT)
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
	Fn7609(m, aU)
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
	gz = Fn3280(m, aW, aV, aX, 0, L, 7)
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
	Fn3285(m, aY)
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
	gW = Fn7938(m, 16941691, 2)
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
	g1 = Fn8624(m, r, a5, cF, z)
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
	g7 = Fn7938(m, 16941792, 2)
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
	hc = Fn8624(m, r, a6, cH, o)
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
	hi = Fn7938(m, 16820206, 4)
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
	hm = Fn7944(m, bK)
	a = m.M
	b = m.StepsLeft
	bL = hm
	goto bp
bq:
	m.StepsLeft = b - 1
	ho = Fn4774(m, t, bL, r)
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
func Fn704(m *base.Module, l0 int32, l1 int32) {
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
	dP = Fn9813(m, H, b1, s, Y)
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
	dV = Fn7564(m, aq, aa, s)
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
	gC = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(ch)+5)) = gC
	gD = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(ch))) = gD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = d0
	d = cg
	goto I
J:
	m.StepsLeft = b - 1
	Fn701(m, c, au)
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
	ep = Fn3567(m, q)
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
	es = Fn3574(m, a8)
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
	ex = Fn4457(m, q)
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
	eP = Fn9813(m, d, cC, u, ae)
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
	eU = Fn7564(m, ag, d, u)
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
	gE = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(bk)+5)) = gE
	gF = *(*int64)(unsafe.Add(a, _consts[14]))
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
	fj = Fn3567(m, r)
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
	fm = Fn3574(m, bp)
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
	fr = Fn4457(m, r)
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
	Fn701(m, c, aJ)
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
	fN = Fn3567(m, n)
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
	fQ = *(*int32)(unsafe.Add(a, _consts[15]))
	if fQ <= c5 {
		Q = 0
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c5<<4)+uint32(_consts[16])))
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
	fZ = Fn9813(m, d, df, v, ai)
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
	f4 = Fn7564(m, aj, d, v)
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
	f9 = int32(*(*uint16)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+8)) = uint16(f9)
	gG = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(bH))) = gG
	bI = bH
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn706(m, c, n)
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
	ge = *(*int32)(unsafe.Add(a, _consts[19]))
	aU = ge
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3992(m, aU, 16829751, 0)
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
	gj = *(*int32)(unsafe.Add(a, _consts[19]))
	aV = gj
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3992(m, aV, 16829751, 0)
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
	gp = *(*int32)(unsafe.Add(a, _consts[19]))
	bT = gp
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3992(m, bT, 16829751, 0)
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
func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e7 = Fn5900(m, T)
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
	fc = Fn5900(m, d)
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
	fz = Fn6093(m, I, 5, 16860609, 3377)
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
	Fn7563(m, az)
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
	V = 17316220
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
	Fn4018(m, aD, V)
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
	Fn4019(m, y, bC)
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
	Y = 17316220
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
	Fn4018(m, aM, Y)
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
	Fn4019(m, z, bH)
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
	aR = 17012825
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
	hD = *(*int32)(unsafe.Add(a, _consts[20]))
	bL = hD
	goto cA
cB:
	dL = 0
	m.StepsLeft = b - 1
	hF = Fn7551(m, bL, aR, bK, dL)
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
	hU = Fn7527(m, ah, 0)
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
	h1 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	im = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	in = Fn3563(m, bV)
	a = m.M
	b = m.StepsLeft
	bW = in
	bX = im
	goto cO
cP:
	m.StepsLeft = b - 1
	ip = Fn7551(m, bX, aV, bU, bW)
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
	iE = Fn1075(m, L, c, K, aX)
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
	iJ = Fn7527(m, v, w)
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
	iM = *(*int32)(unsafe.Add(a, _consts[21]))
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
	i4 = Fn3596(m, al, d1)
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
	ja = Fn3596(m, b2, b3)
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
	Fn8600(m, ap, 2, 3)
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
	jx = *(*int32)(unsafe.Add(a, _consts[22]))
	a7 = jx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3992(m, a7, 16996352, r)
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
	jC = *(*int32)(unsafe.Add(a, _consts[19]))
	a8 = jC
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3992(m, a8, 16848342, 0)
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
	jH = *(*int32)(unsafe.Add(a, _consts[22]))
	a9 = jH
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn3992(m, a9, 16859764, 0)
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
	jM = *(*int32)(unsafe.Add(a, _consts[19]))
	ba = jM
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn3992(m, ba, 16848342, 0)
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
	jR = *(*int32)(unsafe.Add(a, _consts[19]))
	bh = jR
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn3992(m, bh, 16862152, 0)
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
	cu = 16995407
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
	kg = Fn7557(m, 120)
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
	Fn7444(m, ae, cA, cu, bp)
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
	kO = Fn4093(m, br, cB)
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
	Fn4121(m, cD)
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
	lk = *(*int32)(unsafe.Add(a, _consts[23]))
	cL = lk
	goto dH
dI:
	eE = 0
	m.StepsLeft = b - 1
	Fn3992(m, cL, 16902398, eE)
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
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ci = *(*int32)(unsafe.Add(a, uint32((ch^G)&255<<2)+uint32(_consts[24])))
	R = ci ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	ck = *(*int32)(unsafe.Add(a, uint32((cj^R)&255<<(uint(a4)%32))+uint32(_consts[24])))
	S = ck ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cm = *(*int32)(unsafe.Add(a, uint32((cl^S)&255<<2)+uint32(_consts[24])))
	T = cm ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	co = *(*int32)(unsafe.Add(a, uint32((cn^T)&255<<2)+uint32(_consts[24])))
	U = co ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cq = *(*int32)(unsafe.Add(a, uint32((cp^U)&255<<2)+uint32(_consts[24])))
	V = cq ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	cs = *(*int32)(unsafe.Add(a, uint32((cr^V)&255<<2)+uint32(_consts[24])))
	W = cs ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cu = *(*int32)(unsafe.Add(a, uint32((ct^W)&255<<2)+uint32(_consts[24])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32((a5^z)&255<<2)+uint32(_consts[24])))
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
	a8 = *(*int32)(unsafe.Add(a, uint32((a7^H)&255<<(uint(I)%32))+uint32(_consts[24])))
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
	ba = *(*int32)(unsafe.Add(a, uint32((a9^J)&255<<2)+uint32(_consts[24])))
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
	bc = *(*int32)(unsafe.Add(a, uint32((bb^K)&255<<2)+uint32(_consts[24])))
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
	be = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[25])))
	v = 14
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[26])))
	w = 6
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[27])))
	x = 255
	y = 2
	bh = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[28])))
	an = be ^ (bf ^ (bg ^ bh))
	bi = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bi ^ al
	bj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[25])))
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[26])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[27])))
	bm = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[28])))
	ao = bj ^ (bk ^ (bl ^ bm))
	bn = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bn ^ ak
	bo = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[25])))
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[26])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[27])))
	br = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[28])))
	ap = bo ^ (bp ^ (bq ^ br))
	bs = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bs ^ ai
	bt = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[25])))
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[26])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[27])))
	bw = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[28])))
	aq = bt ^ (bu ^ (bv ^ bw))
	bx = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = bx ^ aj
	by = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[25])))
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[26])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[27])))
	bB = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[28])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[24])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bH
	bI = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[24])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[24])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[24])))
	aD = bF ^ (bK ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bL = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[24])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bL
	bM = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[24])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[24])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[24])))
	aH = bE ^ (bO ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bP = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[24])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bP
	bQ = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[24])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[24])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[24])))
	aL = bD ^ (bS ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bT = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[24])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bT
	bU = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[24])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[24])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[24])))
	aP = bC ^ (bW ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bX = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[24])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bX
	bY = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[24])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[24])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[24])))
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
	b2 = *(*int32)(unsafe.Add(a, uint32((b1^P)&k<<(uint(j)%32))+uint32(_consts[24])))
	g = 8
	aU = b2 ^ int32(uint32(P)>>(uint(g)%32))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b4 = *(*int32)(unsafe.Add(a, uint32((b3^aU)&k<<(uint(j)%32))+uint32(_consts[24])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f+j))))
	b6 = *(*int32)(unsafe.Add(a, uint32((b5^aV)&k<<(uint(j)%32))+uint32(_consts[24])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b8 = *(*int32)(unsafe.Add(a, uint32((b7^aW)&k<<(uint(j)%32))+uint32(_consts[24])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b8
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	ca = *(*int32)(unsafe.Add(a, uint32((b9^aX)&k<<(uint(j)%32))+uint32(_consts[24])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cc = *(*int32)(unsafe.Add(a, uint32((cb^aY)&k<<(uint(j)%32))+uint32(_consts[24])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	ce = *(*int32)(unsafe.Add(a, uint32((cd^aZ)&k<<(uint(j)%32))+uint32(_consts[24])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ ce
	a1 = 7
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	cg = *(*int32)(unsafe.Add(a, uint32((cf^a0)&k<<(uint(j)%32))+uint32(_consts[24])))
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
func Fn1361(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, cP, cQ, cR, cS, cT, w, cU, cV, cW, cX, cY, cZ, c0, c1, J int32
	var bu, aV, aW, bv, bw, Q, ad, c2, c3, c4, c5, c6, c7, c8, f, c9 int32
	var da, bx, by, u, aX, q, db, dc, bz, bA, dd, x, R, b, ae, de int32
	var bB, bC, df, dg, dh, di, dj, dk, dl, y, dm, dn, do, dp, dq, dr int32
	var ds, bD, dt, bE, du, dv, dw, bF, dx, dy, bG, bH, dz, dA, dB, dC int32
	var dD, dE, bI, dF, dG, dH, dI, dJ, bJ, dK, d, dL, af, dM, S, ag int32
	var dN, aY, dO, dP, bK, dQ, bL, dR, T, ah, ai, dS, aj, dT, aZ, dU int32
	var dV, dW, dX, dY, bM, dZ, d0, ak, bN, d1, d2, d3, d4, d5, d6, d7 int32
	var bO, d8, bP, C, bQ, d9, ea, eb, bR, ec, ed, a0, ee, bS, ef, eg int32
	var eh, ei, ej, ek, el, bT, em, en, eo, bU, ep, bV, a1, a2, eq, s int32
	var e, bW, p, er, es, et, al, t, eu, am, ev, a3, ew, ex, ey, ez int32
	var eA, bX, eB, eC, an, bY, eD, eE, eF, eG, eH, eI, eJ, bZ, eK, b0 int32
	var D, b1, eL, eM, eN, b2, eO, eP, a4, eQ, b3, eR, eS, eT, eU, eV int32
	var eW, eX, b4, eY, eZ, e0, b5, e1, b6, b7, e2, ao, e3, b8, e4, e5 int32
	var a5, e6, b9, e7, ca, U, K, e8, cb, e9, fa, fb, fc, ap, fd, fe int32
	var a6, ff, fg, fh, cc, aq, E, fi, ar, fj, cd, ce, fk, fl, cf, as int32
	var a7, at, fm, fn, fo, cg, a8, au, av, fp, fq, ch, aw, ax, ay, fr int32
	var fs, ft, ci, a9, ba, fu, V, fv, bb, cj, az, W, bc, aA, fw, ck int32
	var cl, fx, fy, cm, aB, bd, fz, fA, cn, co, fB, cp, fC, cq, aC, aD int32
	var z, r, fD, fE, fF, aE, L, fG, X, fH, cr, fI, fJ, fK, be, fL int32
	var bf, fM, aF, fN, bg, fO, fP, fQ, fR, fS, cs, fT, fU, aG, ct, fV int32
	var fW, fX, fY, fZ, f0, f1, cu, f2, cv, F, cw, f3, f4, f5, cx, f6 int32
	var f7, bh, f8, cy, f9, ga, gb, gc, gd, ge, gf, cz, gg, gh, gi, cA int32
	var gj, cB, gk, aH, cC, gl, gm, cD, gn, aI, Y, A, gp, gq, gr, gs int32
	var G, gt, cE, gu, gv, gw, bi, gx, bj, gy, aJ, gz, gA, gB, gC, gD int32
	var bk, gE, gF, gG, aK, bl, cF, gH, gI, gJ, gK, gL, gM, gN, cG, gO int32
	var gP, bm, gQ, cH, cI, gR, gS, cJ, gT, gU, gV, gW, gX, gY, gZ, bn int32
	var g0, g1, g2, cK, g3, bo, g4, aL, Z, aa, g5, g6, g7, g8, g9, ab int32
	var ha, cL, hb, H, hc, cM, hd, he, hf, cN, aM, bp, aN, hg, hh, hi int32
	var N, I, O, P, hj, cO, bq, br, bs, hk, hl, aO, hm, hn, ho, aP int32
	var aQ, aR, aS, ac, aT, aU, hp, bt, hq, hr, g, h, i, j, k, l int32
	var n, o, hs, ht, hu, hv, hw, hx, B, hy, hz, hA int32
	v = 0
	cP = m.G1
	if cP == 2 {
		goto o
	}
	J = l0
	bu = v
	aV = v
	aW = v
	bv = v
	bw = v
	Q = v
	ad = v
p:
	c2 = m.G1
	if c2 == 2 {
		goto q
	}
	f = v
r:
	c9 = m.G1
	if c9 == 0 {
		goto s
	}
	u = bu
	aX = bv
	q = bw
t:
	db = m.G1
	if db == 0 {
		goto u
	}
	x = J
	R = aV
	b = aW
	ae = aX
v:
	de = m.G1
	bB = 0
	if base.B2i32(de == bB)|base.B2i32(f == bB) != 0 {
		goto w
	}
	d = ad
x:
	dL = m.G1
	if dL != 0 {
		goto y
	}
	af = base.B2i32(d == 2)
z:
	dM = m.G1
	if dM == 0 {
		goto A
	}
	S = af
	ag = Q
B:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	bK = ag
D:
	dQ = m.G1
	if dQ == 0 {
		goto E
	}
	T = u
	ah = R
	ai = bK
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	aj = ai
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	bV = ah
J:
	a1 = bV
	a2 = aj
K:
	eq = m.G1
	if eq|T == 0 {
		aP = x
		aQ = T
		aR = a1
		aS = b
		ac = S
		aT = a2
		aU = d
		goto c
	}
	s = T
	e = a1
	bW = S
	p = a2
L:
	er = m.G1
	if er == 0 {
		goto M
	}
	al = x
	t = bW
N:
	eu = m.G1
	if eu == 0 {
		goto O
	}
	am = al
P:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	b6 = am
R:
	b7 = b6
S:
	e2 = m.G1
	if e2 != 0 {
		goto T
	}
	ao = base.B2i32(e == 2)
U:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	a5 = ao
W:
	e6 = m.G1
	if e6 == 0 {
		goto X
	}
	U = a5
	K = s
Y:
	e8 = m.G1
	if U != 0 {
		goto Z
	}
	cb = 1
aa:
	if cb != 0 {
		goto ab
	}
ac:
	fc = m.G1
	if fc != 0 {
		goto ad
	}
	ap = 16384 - K
ae:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
ag:
	a6 = ap
ah:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	fh = m.G1
	if fh == 0 {
		goto ak
	}
	aq = a6
	E = K
al:
	fi = m.G1
	if fi == 0 {
		goto am
	}
	as = aq
	a7 = E
	at = t
an:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 7) != 0 {
		goto ao
	}
	cg = as
ap:
	a8 = cg
	au = a7
	av = at
e:
	fp = m.G1
	if fp == 0 {
		goto aq
	}
	aw = a8
	ax = au
	ay = av
ar:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 8) != 0 {
		goto as
	}
at:
	ft = m.G1
	if ft == 0 {
		aC = aw
		aD = ax
		z = e
		r = ay
		goto d
	}
	ci = aw
	a9 = ax
	ba = ay
au:
	fu = m.G1
	if fu == 0 {
		goto av
	}
	az = ci
	W = a9
	bc = e
	aA = ba
aw:
	fw = m.G1
	if fw == 0 {
		goto ax
	}
	aB = bc
	bd = aA
ay:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
aA:
	cn = aB
	co = bd
aB:
	fB = m.G1
	if fB == 0 {
		goto aC
	}
	cq = az
aD:
	aC = cq
	aD = W
	z = cn
	r = co
d:
	fD = m.G1
	if fD == 0 {
		goto aE
	}
	aE = aC
	L = aD
aF:
	fG = m.G1
	if fG == 0 {
		goto aG
	}
	X = aE
aH:
	fH = m.G1
	if X != 0 {
		goto aI
	}
	cr = 1
aJ:
	if cr != 0 {
		goto aK
	}
	bf = L
aL:
	fM = m.G1
	if fM != 0 {
		goto aM
	}
	aF = q + 12
aN:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(f == 11) != 0 {
		goto aO
	}
	cB = aF
aP:
	gk = m.G1
	if gk == 0 {
		goto aQ
	}
	aI = cB
	Y = bf
	A = z
aR:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 12) != 0 {
		goto aS
	}
aT:
	gr = m.G1
	if gr == 0 {
		goto aU
	}
	G = aI
aV:
	gt = m.G1
	if G != 0 {
		goto aW
	}
	cE = 1
aX:
	if cE != 0 {
		goto aY
	}
	bj = Y
aZ:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(f == 14) != 0 {
		goto a0
	}
	bo = bj
a1:
	g4 = m.G1
	if g4 == 0 {
		N = G
		I = bo
		O = A
		P = r
		goto b
	}
	aL = G
	Z = bo
	aa = A
a2:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(f == 15) != 0 {
		goto a3
	}
a4:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 16) != 0 {
		goto a5
	}
	ab = Z
a6:
	ha = m.G1
	if ha == 0 {
		goto a7
	}
	aM = aL
	bp = aa
	aN = r
a8:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 17) != 0 {
		goto a9
	}
ba:
	hi = m.G1
	if hi == 0 {
		goto bb
	}
bc:
	N = aM
	I = ab
	O = bp
	P = aN
b:
	hj = m.G1
	if hj == 0 {
		goto bd
	}
	cO = N
	bq = I
	br = O
	bs = P
be:
	hk = m.G1
	if hk == 0 {
		goto bf
	}
	aO = cO
bg:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(f == 18) != 0 {
		goto bh
	}
bi:
	ho = m.G1
	if ho == 0 {
		goto bj
	}
	aP = aO
	aQ = bq
	aR = br
	aS = b
	ac = bs
	aT = p
	aU = d
c:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 19) != 0 {
		goto bk
	}
bl:
	hr = m.G1
	if hr == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 32
	cT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(w)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = cU
	bu = c1
	aV = cV
	aW = cW
	bv = cX
	bw = cY
	Q = cZ
	ad = c0
	goto p
a:
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = o
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 4
	hx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + 32
	m.StepsLeft = c
	return 0
q:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	f = c8
	goto r
s:
	da = m.G0
	bx = da - 16
	m.G0 = bx
	by = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = by
	aX = base.B2i32(0 < by)
	q = bx
	goto t
u:
	if aX != 0 {
		dc = *(*int32)(unsafe.Add(a, uint32(J)))
		bz = 2
		bA = *(*int32)(unsafe.Add(a, uint32(J)+8))
		dd = *(*int32)(unsafe.Add(a, uint32(bA+u<<(uint(bz)%32)-4)))
		x = bA
		R = bz
		b = dc
		ae = dd
		goto v
	}
	aP = J
	aQ = u
	aR = aV
	aS = aW
	ac = u
	aT = Q
	aU = ad
	goto c
w:
	bC = 0
	df = m.G1
	if df == 2 {
		goto bn
	}
	y = ae
bo:
	dm = m.G1
	if dm == 2 {
		goto bp
	}
	bD = bC
bq:
	dt = m.G1
	if dt != 0 {
		goto br
	}
	bE = base.B2i32(y == 0)
bs:
	du = m.G1
	if du == 0 {
		goto bt
	}
bu:
	dw = m.G1
	bF = 0
	if base.B2i32(dw == bF)|base.B2i32(bD == bF) != 0 {
		goto bv
	}
	bG = y
bw:
	bH = bG
bx:
	dz = m.G1
	if dz == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dK = m.G1
	if dK == 1 {
		g = x
		h = u
		i = R
		j = b
		k = ae
		l = Q
		n = ad
		o = 0
		goto a
	}
	d = bJ
	goto x
bn:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	y = dl
	goto bo
bz:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bI
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = y
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + bI
	bJ = 0
	goto f
bp:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bD = ds
	goto bq
br:
	bE = bC
	goto bs
bt:
	if bE != 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	dv = *(*int32)(unsafe.Add(a, uint32(y)))
	if dv&31 == 8 {
		bH = y
		goto bx
	}
g:
	goto bu
bv:
	m.StepsLeft = c - 1
	dx = Fn6095(m, y, 8, 16857536, 3409)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto bz
	}
	bG = dx
	goto bw
by:
	bJ = bH
	goto f
y:
	af = ae
	goto z
A:
	if af != 0 {
		s = u
		e = R
		bW = af
		p = Q
		goto L
	}
	S = 0
	ag = q + 12
	goto B
C:
	aY = 1
	m.StepsLeft = c - 1
	dO = Fn3476(m, d, 18697764, aY, ag)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == aY {
		g = x
		h = u
		i = R
		j = b
		k = S
		l = ag
		n = d
		o = aY
		goto a
	}
	bK = dO
	goto D
E:
	bL = 2
	dR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	T = u - 1
	ah = bL
	ai = base.B2i32(dR&-9 == bL)
	goto F
G:
	if ai != 0 {
		a1 = ah
		a2 = ai
		goto K
	}
	aj = q + 12
	goto H
I:
	aZ = 0
	dU = m.G1
	if dU == 2 {
		goto bA
	}
	ak = aj
	bN = aZ
bB:
	d1 = m.G1
	if d1 == 2 {
		goto bC
	}
	bO = aZ
bD:
	d8 = m.G1
	if d8 == 0 {
		goto bE
	}
	C = bN
	bQ = aZ
bF:
	d9 = m.G1
	if d9 == 0 {
		goto bG
	}
bH:
	eb = m.G1
	bR = 0
	if base.B2i32(eb == bR)|base.B2i32(bO == bR) != 0 {
		goto bI
	}
	a0 = C
bJ:
	ee = m.G1
	if ee == 0 {
		goto bK
	}
bL:
	bS = a0
bM:
	ef = m.G1
	if ef == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ep = m.G1
	if ep == 1 {
		g = x
		h = T
		i = ah
		j = b
		k = S
		l = aj
		n = d
		o = 2
		goto a
	}
	bV = bU
	goto J
bA:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ak = dZ
	bN = d0
	goto bB
bO:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ak
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = C
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	bU = 0
	goto h
bC:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bO = d7
	goto bD
bE:
	bP = *(*int32)(unsafe.Add(a, uint32(ak)))
	C = bP
	bQ = base.B2i32(bP == 0)
	goto bF
bG:
	if bQ != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	if ea&31 == 5 {
		bS = C
		goto bM
	}
i:
	goto bH
bI:
	m.StepsLeft = c - 1
	ec = Fn6093(m, C, 5, 16860609, 3377)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bO
	}
	a0 = ec
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0
	goto bL
bN:
	bU = bS
	goto h
M:
	es = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = es
	if s != 1 {
		aP = x
		aQ = s
		aR = e
		aS = b
		ac = s
		aT = p
		aU = d
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = base.B2i32(et == 2)
	t = s
	goto N
O:
	if al != 0 {
		b7 = al
		goto S
	}
	am = q + 12
	goto P
Q:
	a3 = 0
	ew = m.G1
	if ew == 2 {
		goto bP
	}
	an = am
	bY = a3
bQ:
	eD = m.G1
	if eD == 2 {
		goto bR
	}
	bZ = a3
bS:
	eK = m.G1
	if eK == 0 {
		goto bT
	}
	D = bY
	b1 = a3
bU:
	eL = m.G1
	if eL == 0 {
		goto bV
	}
bW:
	eN = m.G1
	b2 = 0
	if base.B2i32(eN == b2)|base.B2i32(bZ == b2) != 0 {
		goto bX
	}
	a4 = D
bY:
	eQ = m.G1
	if eQ == 0 {
		goto bZ
	}
b0:
	b3 = a4
b1:
	eR = m.G1
	if eR == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e1 = m.G1
	if e1 == 1 {
		g = am
		h = s
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 3
		goto a
	}
	b6 = b5
	goto R
bP:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(bX)))
	eC = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	an = eB
	bY = eC
	goto bQ
b3:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = 0
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = an
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = D
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 8
	b5 = 0
	goto j
bR:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bZ = eJ
	goto bS
bT:
	b0 = *(*int32)(unsafe.Add(a, uint32(an)))
	D = b0
	b1 = base.B2i32(b0 == 0)
	goto bU
bV:
	if b1 != 0 {
		goto k
	}
	if D&3 != 0 {
		goto k
	}
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if eM&31 == 5 {
		b3 = D
		goto b1
	}
k:
	goto bW
bX:
	m.StepsLeft = c - 1
	eO = Fn6093(m, D, 5, 16860609, 3377)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto b3
	}
	a4 = eO
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(an))) = a4
	goto b0
b2:
	b5 = b3
	goto j
T:
	ao = b7
	goto U
V:
	if ao != 0 {
		ci = ao
		a9 = s
		ba = t
		goto au
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e4 = base.B2i32(e == b8)
	if e == b8 {
		cO = e4
		bq = s
		br = e
		bs = t
		goto be
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	a5 = base.B2i32(e5&32 == 0)
	goto W
X:
	if a5 == 0 {
		goto b4
	}
b5:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = base.B2i32(ca < 16384)
	K = ca
	goto Y
b4:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e7 = base.B2i32(e == b9)
	if e == b9 {
		aw = e7
		ax = s
		ay = t
		goto ar
	}
	goto b5
Z:
	cb = e8
	goto aa
ab:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 4) != 0 {
		goto b6
	}
b7:
	fb = m.G1
	if fb == 0 {
		a6 = U
		goto ah
	}
	goto ac
b6:
	m.StepsLeft = c - 1
	Fn7563(m, e)
	a = m.M
	c = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		g = U
		h = K
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 4
		goto a
	}
	goto b7
ad:
	ap = U
	goto ae
af:
	m.StepsLeft = c - 1
	Fn7608(m, e, ap)
	a = m.M
	c = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = ap
		h = K
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 5
		goto a
	}
	goto ag
ai:
	m.StepsLeft = c - 1
	Fn7560(m, e, 0)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		g = a6
		h = K
		i = e
		j = b
		k = t
		l = p
		n = d
		o = 6
		goto a
	}
	goto aj
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = base.B2i32(cc == 2)
	E = cc
	goto al
am:
	if aq != 0 {
		a8 = aq
		au = E
		av = t
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fj = base.B2i32(ar <= 0)
	if ar <= 0 {
		a8 = fj
		au = E
		av = ar
		goto e
	}
	cd = E + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	fk = base.B2i32(ce&32 == 0)
	if ce&32 == 0 {
		goto b8
	}
	fl = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = fl
b9:
	as = cf
	a7 = fk
	at = ar
	goto an
b8:
	cf = cd
	goto b9
ao:
	m.StepsLeft = c - 1
	fn = Fn7564(m, e, as, at)
	a = m.M
	c = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = as
		h = a7
		i = e
		j = b
		k = at
		l = p
		n = d
		o = 7
		goto a
	}
	cg = fn
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	fq = *(*int32)(unsafe.Add(a, uint32(b)))
	ch = fq | 32
	*(*int32)(unsafe.Add(a, uint32(b))) = ch
	aC = ch
	aD = au
	z = e
	r = av
	goto d
as:
	m.StepsLeft = c - 1
	Fn7563(m, e)
	a = m.M
	c = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		g = aw
		h = ax
		i = e
		j = b
		k = ay
		l = p
		n = d
		o = 8
		goto a
	}
	goto at
av:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	fv = base.B2i32(V&32 == 0)
	if V&32 == 0 {
		aC = fv
		aD = a9
		z = V
		r = ba
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(b))) = V & -33
	cj = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	az = cj
	W = bb
	bc = V
	aA = base.B2i32(cj <= 0)
	goto aw
ax:
	if aA != 0 {
		cn = bc
		co = aA
		goto aB
	}
	ck = W + 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	fx = base.B2i32(cl&32 == 0)
	if cl&32 == 0 {
		goto ca
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = fy
cb:
	aB = cm
	bd = fx
	goto ay
ca:
	cm = ck
	goto cb
az:
	m.StepsLeft = c - 1
	Fn1362(m, b, aB, az)
	a = m.M
	c = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		g = az
		h = W
		i = aB
		j = b
		k = bd
		l = p
		n = d
		o = 9
		goto a
	}
	goto aA
aC:
	cp = q + 8
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cp
	fC = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = fC
	goto aD
aE:
	fE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aE = base.B2i32(fF&4 == 0)
	L = fE
	goto aF
aG:
	if aE != 0 {
		aL = aE
		Z = L
		aa = z
		goto a2
	}
	X = base.B2i32(L != 2)
	goto aH
aI:
	cr = fH
	goto aJ
aK:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(f == 10) != 0 {
		goto cc
	}
	be = L
cd:
	fL = m.G1
	if fL == 0 {
		N = X
		I = be
		O = z
		P = r
		goto b
	}
	bf = be
	goto aL
cc:
	m.StepsLeft = c - 1
	fJ = Fn1352(m, b)
	a = m.M
	c = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		g = X
		h = L
		i = z
		j = b
		k = r
		l = p
		n = d
		o = 10
		goto a
	}
	be = fJ
	goto cd
aM:
	aF = X
	goto aN
aO:
	bg = 0
	fO = m.G1
	if fO == 2 {
		goto ce
	}
	aG = aF
	ct = bg
cf:
	fV = m.G1
	if fV == 2 {
		goto cg
	}
	cu = bg
ch:
	f2 = m.G1
	if f2 == 0 {
		goto ci
	}
	F = ct
	cw = bg
cj:
	f3 = m.G1
	if f3 == 0 {
		goto ck
	}
cl:
	f5 = m.G1
	cx = 0
	if base.B2i32(f5 == cx)|base.B2i32(cu == cx) != 0 {
		goto cm
	}
	bh = F
cn:
	f8 = m.G1
	if f8 == 0 {
		goto co
	}
cp:
	cy = bh
cq:
	f9 = m.G1
	if f9 == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gj = m.G1
	if gj == 1 {
		g = aF
		h = bf
		i = z
		j = b
		k = r
		l = p
		n = d
		o = 11
		goto a
	}
	cB = cA
	goto aP
ce:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(cs)))
	fU = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aG = fT
	ct = fU
	goto cf
cs:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = aG
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = F
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 8
	cA = 0
	goto l
cg:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cu = f1
	goto ch
ci:
	cv = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = cv
	cw = base.B2i32(cv == 0)
	goto cj
ck:
	if cw != 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if f4&31 == 5 {
		cy = F
		goto cq
	}
m:
	goto cl
cm:
	m.StepsLeft = c - 1
	f6 = Fn6093(m, F, 5, 16860609, 3377)
	a = m.M
	c = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		goto cs
	}
	bh = f6
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bh
	goto cp
cr:
	cA = cy
	goto l
aQ:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = aH + 16
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if gl&32 != 0 {
		goto ct
	}
	cD = cC
cu:
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gn
	Y = aH
	A = cD
	goto aR
ct:
	gm = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = gm
	goto cu
aS:
	m.StepsLeft = c - 1
	Fn1362(m, b, A, aI)
	a = m.M
	c = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		g = aI
		h = Y
		i = A
		j = b
		k = r
		l = p
		n = d
		o = 12
		goto a
	}
	goto aT
aU:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.B2i32(gs&32 == 0)
	goto aV
aW:
	cE = gt
	goto aX
aY:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(f == 13) != 0 {
		goto cv
	}
	bi = Y
cw:
	gx = m.G1
	if gx == 0 {
		N = G
		I = bi
		O = A
		P = r
		goto b
	}
	bj = bi
	goto aZ
cv:
	m.StepsLeft = c - 1
	gv = Fn1352(m, b)
	a = m.M
	c = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		g = G
		h = Y
		i = A
		j = b
		k = r
		l = p
		n = d
		o = 13
		goto a
	}
	bi = gv
	goto cw
a0:
	aJ = 0
	gz = m.G1
	if gz == 2 {
		goto cx
	}
	aK = aJ
	bl = aJ
	cF = aJ
cy:
	gH = m.G1
	if gH == 2 {
		goto cz
	}
	cG = aJ
cA:
	gO = m.G1
	if gO == 0 {
		goto cB
	}
	bm = cF
cC:
	gQ = m.G1
	cH = 0
	if base.B2i32(gQ == cH)|base.B2i32(cG == cH) != 0 {
		goto cD
	}
	cJ = aK
cE:
	gT = m.G1
	if gT == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g3 = m.G1
	if g3 == 1 {
		g = G
		h = bj
		i = A
		j = b
		k = r
		l = p
		n = d
		o = 14
		goto a
	}
	bo = cK
	goto a1
cx:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bk)))
	gF = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	aK = gE
	bl = gF
	cF = gG
	goto cy
cG:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = cI
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 4
	gZ = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = aK
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bm
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 + 12
	cK = 0
	goto n
cz:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cG = gN
	goto cA
cB:
	gP = *(*int32)(unsafe.Add(a, _consts[20]))
	bm = gP
	goto cC
cD:
	cI = 0
	m.StepsLeft = c - 1
	gR = Fn7551(m, bm, aK, bl, cI)
	a = m.M
	c = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto cG
	}
	cJ = gR
	goto cE
cF:
	cK = cJ
	goto n
a3:
	m.StepsLeft = c - 1
	Fn1363(m, b, Z)
	a = m.M
	c = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		g = aL
		h = Z
		i = aa
		j = b
		k = r
		l = p
		n = d
		o = 15
		goto a
	}
	goto a4
a5:
	m.StepsLeft = c - 1
	g8 = Fn1352(m, b)
	a = m.M
	c = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		g = aL
		h = Z
		i = aa
		j = b
		k = r
		l = p
		n = d
		o = 16
		goto a
	}
	ab = g8
	goto a6
a7:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	hb = base.B2i32(cL&4 == 0)
	if cL&4 == 0 {
		N = hb
		I = ab
		O = aa
		P = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	hc = base.B2i32(H == 2)
	if H == 2 {
		N = hc
		I = ab
		O = H
		P = r
		goto b
	}
	cM = H + 16
	hd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if he&32 != 0 {
		goto cH
	}
	cN = cM
cI:
	aM = cN
	bp = H
	aN = hd
	goto a8
cH:
	hf = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = hf
	goto cI
a9:
	m.StepsLeft = c - 1
	Fn1362(m, b, aM, aN)
	a = m.M
	c = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		g = aM
		h = ab
		i = bp
		j = b
		k = aN
		l = p
		n = d
		o = 17
		goto a
	}
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	goto bc
bd:
	m.G0 = q + 16
	m.StepsLeft = c
	return I
bf:
	hl = *(*int32)(unsafe.Add(a, _consts[22]))
	aO = hl
	goto bg
bh:
	m.StepsLeft = c - 1
	Fn3992(m, aO, 16859441, 0)
	a = m.M
	c = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		g = aO
		h = bq
		i = br
		j = b
		k = bs
		l = p
		n = d
		o = 18
		goto a
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bt = 1
	m.StepsLeft = c - 1
	Fn8600(m, ac, bt, bt)
	a = m.M
	c = m.StepsLeft
	hq = m.G1
	if hq == bt {
		g = aP
		h = aQ
		i = aR
		j = aS
		k = ac
		l = aT
		n = aU
		o = 19
		goto a
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, cB, cC, cD, cE, cF, d, cG, cH, cI, cJ, cK, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, b, k, i, bF, aD, aE, ah, aF, bG int32
	var bH, aG, aH, aI, aJ, aK, T, cW, cX, cY, cZ, c0, c1, c2, l, c3 int32
	var c4, bI, bJ, aL, p, h, c5, c6, bK, bL, c7, c8, c9, da, db, dc int32
	var ai, ab, q, N, n, r, o, s, t, dd, bM, bN, de, df, aj, dg int32
	var aM, dh, bO, bP, aN, ac, bQ, bR, di, dj, dk, bS, U, aO, O, dl int32
	var dm, bT, dn, V, do, bh, bU, bV, bW, W, aP, dp, dq, dr, P, aQ int32
	var ds, dt, aR, du, dv, dw, bi, dx, dy, bX, dz, dA, bY, bZ, b0, b1 int32
	var aS, dB, dC, ak, dD, dE, dF, b2, b3, bj, bk, bl, bm, bn, dG, dH int32
	var dI, aT, dJ, dK, dL, bo, dM, bp, aU, al, am, an, aV, dN, b4, aW int32
	var ad, aX, dO, dP, aY, dQ, dR, dS, b5, b6, dT, ao, X, bq, aZ, Y int32
	var a0, a1, ap, aq, ar, as, at, au, dU, a2, dV, b7, br, dW, dX, dY int32
	var bs, dZ, b8, d0, d1, a3, d2, av, aw, d3, b9, ca, cb, ax, ae, cc int32
	var cd, ce, a4, cf, bt, d4, d5, cg, bu, af, ay, d6, d7, ag, az, a5 int32
	var d8, ch, d9, ea, eb, bv, ec, ci, cj, a6, ed, bw, a7, ee, ef, eg int32
	var Z, eh, ck, cl, cm, ei, bx, cn, aa, co, cp, a8, by, ej, cq, Q int32
	var ek, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var el, em, en, eo, ep, eq, e, er, es, et int32
	var cr, eu, ev, ew, f, bz, a9, bA, cs, R, ex, ey, ez, aA, j, ct int64
	var S, cu, ba, bB, bb, eA, eB, eC, bc, aB, bd, be, bf, aC, eD, cv int64
	var cw, bC, cx, cy, bD, bg, bE, cz, cA, J, K, L int64
	_, _ = dy, dz
	g = 0
	cr = 0
	cB = m.G1
	if cB == 2 {
		goto f
	}
	b = l0
	k = l1
	i = l2
	f = l3
	bF = g
	aD = g
	aE = g
	ah = g
	aF = g
	bG = g
	bH = g
	aG = g
	aH = g
	aI = g
	aJ = g
	aK = g
	T = g
	bz = cr
	a9 = cr
g:
	cW = m.G1
	if cW == 2 {
		goto h
	}
	l = g
i:
	c3 = m.G1
	if c3 == 0 {
		goto j
	}
	aL = bF
	p = bG
	h = bH
k:
	c5 = m.G1
	if c5 == 0 {
		goto l
	}
	ai = aL
	ab = aD
	q = aE
	N = aF
	n = aG
	r = aH
	o = aI
	s = aJ
	t = aK
	aA = bz
	j = a9
m:
	dd = m.G1
	bM = 0
	if base.B2i32(dd == bM)|base.B2i32(l == bM) != 0 {
		goto n
	}
	aj = ah
o:
	dg = m.G1
	if dg == 0 {
		goto p
	}
	aM = ai
q:
	dh = m.G1
	if dh == 0 {
		goto r
	}
	bO = aM
	bP = ab
	ct = aA
s:
	aN = bO
	ac = bP
	bQ = aj
	bR = T
	S = ct
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	di = m.G1
	if di == 0 {
		goto u
	}
	U = aN
	aO = bQ
	O = bR
v:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	V = aO
x:
	do = m.G1
	if do == 0 {
		goto y
	}
	bU = ac
	ba = S
z:
	bV = U
	bW = bU
	W = q
	aP = N
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dp = m.G1
	if dp == 0 {
		goto B
	}
	P = bV
	aQ = bW
C:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	aR = aQ
E:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	bi = aR
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	bZ = bi
	b0 = aP
I:
	b1 = bZ
	aS = b0
J:
	dB = m.G1
	if dB == 0 {
		goto K
	}
	ak = b1
L:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	dF = m.G1
	if dF == 0 {
		goto O
	}
	b2 = W
P:
	b3 = P
	bj = ak
	bk = b2
	bl = V
	bm = aS
	bn = O
	bB = ba
Q:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	aT = b3
S:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(l == 4) != 0 {
		goto T
	}
	bo = bl
U:
	dM = m.G1
	if dM == 0 {
		Q = bo
		goto b
	}
	bp = aT
	aU = bj
	al = bk
	am = bo
	an = bm
	aV = bn
	bb = bB
d:
	dN = m.G1
	if dN == 0 {
		goto V
	}
	aW = k
	ad = i
	aX = bp
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	aY = aW
Y:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	b5 = aY
aa:
	b6 = b5
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	ao = b6
	X = ad
	bq = aX
	aZ = aU
	Y = al
	a0 = am
	a1 = an
	ap = n
	aq = r
	ar = o
	as = s
	at = t
	au = aV
	bc = bb
	aB = j
e:
	dU = m.G1
	if dU != 0 {
		goto ad
	}
	a2 = base.B2i32(f <= 0)
ae:
	dV = m.G1
	if dV == 0 {
		goto af
	}
	br = a2
	be = bc
ag:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(l == 6) != 0 {
		goto ah
	}
	bs = br
ai:
	dZ = m.G1
	if dZ == 0 {
		av = bs
		aw = Y
		aC = be
		goto c
	}
	b8 = bs
	bf = be
aj:
	d0 = m.G1
	if d0 == 0 {
		goto ak
	}
	av = b8
	aw = Y
	aC = bf
c:
	d3 = m.G1
	if d3 == 0 {
		goto al
	}
	cb = av
	cv = aC
am:
	ax = ao
	ae = X
	cw = f
	cc = cb
	cd = aZ
	ce = aw
	a4 = a0
	cf = a1
	bt = h
	bC = cv
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d4 = m.G1
	if d4 == 0 {
		goto ao
	}
	bD = cw
	bu = cc
	af = cd
	ay = ce
	bg = bC
ap:
	d6 = m.G1
	if d6 == 0 {
		goto aq
	}
	ag = bu
	az = cf
	a5 = bt
ar:
	d8 = m.G1
	if az != 0 {
		goto as
	}
	ch = 1
at:
	if ch != 0 {
		goto au
	}
	cj = az
	a6 = a5
av:
	ed = m.G1
	if ed == 0 {
		goto aw
	}
	bE = bD
	a7 = a4
ax:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(l == 8) != 0 {
		goto ay
	}
	Z = ag
az:
	eh = m.G1
	if eh == 0 {
		goto aA
	}
aB:
	ck = Z
	cl = a7
	cm = a6
aC:
	ei = m.G1
	if ei == 0 {
		goto aD
	}
	cq = cl
aE:
	Q = cq
b:
	ek = m.G1
	if ek == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 88
	cF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eu = *(*int64)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ev = *(*int64)(unsafe.Add(a, uint32(d)+32))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cM = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+52))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ew = *(*int64)(unsafe.Add(a, uint32(d)+60))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+68))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+72))
	cS = *(*int32)(unsafe.Add(a, uint32(d)+76))
	cT = *(*int32)(unsafe.Add(a, uint32(d)+80))
	cU = *(*int32)(unsafe.Add(a, uint32(d)+84))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = cG
	k = cV
	i = cH
	f = eu
	bF = cI
	aD = cJ
	aE = cK
	ah = cL
	aF = cM
	bG = cN
	bH = cO
	aG = cP
	aH = cQ
	aI = cR
	aJ = cS
	aK = cT
	T = cU
	bz = ev
	a9 = ew
	goto g
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = I
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = H
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 88
	m.StepsLeft = c
	return 0
h:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	l = c2
	goto i
j:
	c4 = m.G0
	bI = c4 - 32
	m.G0 = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aL = base.B2i32(bJ <= 0)
	p = bI
	h = bJ
	goto k
l:
	if aL != 0 {
		ao = k
		X = i
		bq = aL
		aZ = aD
		Y = aE
		a0 = ah
		a1 = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = T
		bc = bz
		aB = a9
		goto e
	}
	bA = base.I64_extend_i32_s(i) + f
	c6 = base.B2i32(bA <= base.I64_extend_i32_u(h))
	if bA <= base.I64_extend_i32_u(h) {
		ao = k
		X = i
		bq = c6
		aZ = aD
		Y = aE
		a0 = ah
		a1 = aF
		ap = aG
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = T
		bc = bA
		aB = a9
		goto e
	}
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	ex = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	ey = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	bK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	db = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	ez = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = ex
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ey
	dc = *(*int32)(unsafe.Add(a, uint32(bK)+24))
	ai = bL & 17334143
	ab = dc
	q = db
	N = c9
	n = bK
	r = bL
	o = c8
	s = c7
	t = da
	aA = cs
	j = ez
	goto m
n:
	bN = 0
	m.StepsLeft = c - 1
	de = m.T0[ab].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, o, b, ai, bN)
	a = m.M
	c = m.StepsLeft
	df = m.G1
	if df == 1 {
		u = k
		v = i
		J = f
		w = ai
		x = ab
		y = q
		z = ah
		A = N
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = T
		K = aA
		L = j
		I = bN
		goto a
	}
	aj = de
	goto o
p:
	if aj != 0 {
		bp = ai
		aU = ab
		al = q
		am = aj
		an = N
		aV = T
		bb = aA
		goto d
	}
	aM = base.B2i32(q == 0)
	goto q
r:
	if aM != 0 {
		b3 = aM
		bj = ab
		bk = q
		bl = aj
		bm = N
		bn = T
		bB = aA
		goto Q
	}
	bO = N
	bP = q
	ct = 0
	goto s
u:
	dj = *(*int32)(unsafe.Add(a, uint32(b)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	if j < base.I64_extend_i32_s(aN)+S {
		goto aG
	}
	bS = aN
aH:
	U = bS
	aO = ac + 4
	O = dk
	goto v
aG:
	bS = base.I32_wrap_i64(j - S)
	goto aH
w:
	m.StepsLeft = c - 1
	dm = m.T0[O].(func(*base.Module, int32, int32, int32, int64) int32)(m, b, aO, U, S)
	a = m.M
	c = m.StepsLeft
	bT = 1
	dn = m.G1
	if dn == bT {
		u = k
		v = i
		J = f
		w = U
		x = ac
		y = q
		z = aO
		A = N
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = O
		K = S
		L = j
		I = bT
		goto a
	}
	V = dm
	goto x
y:
	if V != 0 {
		bp = U
		aU = ac
		al = q
		am = V
		an = N
		aV = O
		bb = S
		goto d
	}
	cu = base.I64_extend_i32_s(U) + S
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bh != 0 {
		aN = U
		ac = bh
		bQ = V
		bR = O
		S = cu
		goto t
	}
	bU = bh
	ba = cu
	goto z
B:
	dq = *(*int32)(unsafe.Add(a, _consts[29]))
	dr = *(*int32)(unsafe.Add(a, uint32(W)))
	P = dr
	aQ = base.B2i32(dq == 0)
	goto C
D:
	if aQ != 0 {
		b1 = aQ
		aS = aP
		goto J
	}
	dt = *(*int32)(unsafe.Add(a, _consts[30]))
	aR = dt
	goto E
F:
	m.StepsLeft = c - 1
	dv = m.T0[aR].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		u = k
		v = i
		J = f
		w = P
		x = aR
		y = W
		z = V
		A = aP
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = O
		K = ba
		L = j
		I = 2
		goto a
	}
	bi = dv
	goto G
H:
	dy = 18698216
	bX = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = bX - bi
	dz = 18698252
	dA = *(*int32)(unsafe.Add(a, _consts[32]))
	bY = dA - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bY
	bZ = bY
	b0 = bX
	goto I
K:
	dC = *(*int32)(unsafe.Add(a, _consts[33]))
	ak = dC
	goto L
M:
	m.StepsLeft = c - 1
	m.T0[ak].(func(*base.Module, int32))(m, W)
	a = m.M
	c = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		u = k
		v = i
		J = f
		w = P
		x = ak
		y = W
		z = V
		A = aS
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = O
		K = ba
		L = j
		I = 3
		goto a
	}
	goto N
O:
	if P != 0 {
		bV = P
		bW = ak
		W = P
		aP = aS
		goto A
	}
	b2 = P
	goto P
R:
	dH = *(*int32)(unsafe.Add(a, uint32(b)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	aT = dI
	goto S
T:
	m.StepsLeft = c - 1
	dK = m.T0[aT].(func(*base.Module, int32, int32, int32, int64) int32)(m, b, k, i, f)
	a = m.M
	c = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		u = k
		v = i
		J = f
		w = aT
		x = bj
		y = bk
		z = bl
		A = bm
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = bn
		K = bB
		L = j
		I = 4
		goto a
	}
	bo = dK
	goto U
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)))
	aW = b4
	ad = b + 24
	aX = base.B2i32(b4 == 0)
	goto W
X:
	if aX != 0 {
		b6 = aW
		goto ab
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aY = dP
	goto Y
Z:
	m.StepsLeft = c - 1
	dR = m.T0[aY].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		u = aY
		v = ad
		J = f
		w = aX
		x = aU
		y = al
		z = am
		A = an
		B = h
		C = n
		D = r
		E = o
		F = s
		G = t
		H = aV
		K = bb
		L = j
		I = 5
		goto a
	}
	b5 = dR
	goto aa
ac:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	eA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(ad))) = eA
	eB = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(p)+24))
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = r
	Q = am
	goto b
ad:
	a2 = bq
	goto ae
af:
	if a2 != 0 {
		b8 = a2
		bf = bc
		goto aj
	}
	bd = *(*int64)(unsafe.Add(a, uint32(b)+16))
	b7 = base.B2i32(bd == f)
	if bd == f {
		av = b7
		aw = Y
		aC = bd
		goto c
	}
	br = b7
	be = bd
	goto ag
ah:
	m.StepsLeft = c - 1
	dX = Fn1982(m, b, f)
	a = m.M
	c = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		u = ao
		v = X
		J = f
		w = br
		x = aZ
		y = Y
		z = a0
		A = a1
		B = h
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		K = be
		L = aB
		I = 6
		goto a
	}
	bs = dX
	goto ai
ak:
	d1 = base.B2i32(f != 0)
	if f != 0 {
		av = d1
		aw = Y
		aC = bf
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d2 = base.B2i32(a3 == 0)
	if a3 == 0 {
		av = d2
		aw = a3
		aC = bf
		goto c
	}
	if X != 0 {
		goto aI
	}
aJ:
	Q = 0
	goto b
aI:
	base.MemoryCopy(m, a3+4, ao, X)
	goto aJ
al:
	b9 = 0
	ca = base.B2i32(b9 < X)
	if ca != b9 {
		eD = *(*int64)(unsafe.Add(a, uint32(b)+16))
		cb = ca
		cv = eD
		goto am
	}
	Q = 0
	goto b
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cx = base.I64_extend_i32_s(cg)
	cy = base.I64_rem_s(bC, cx)
	bD = cx
	bu = base.B2i32(cy == 0)
	af = d5
	ay = cg
	bg = cy
	goto ap
aq:
	if bu != 0 {
		d7 = *(*int32)(unsafe.Add(a, _consts[34]))
		ag = ay + 4
		az = d7
		a5 = 0
		goto ar
	}
	ck = af
	cl = a4
	cm = bt
	goto aC
as:
	ch = d8
	goto at
au:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 7) != 0 {
		goto aK
	}
	bv = az
aL:
	ec = m.G1
	if ec != 0 {
		goto aM
	}
	ci = base.B2i32(bv != 0)
aN:
	cj = bv
	a6 = ci
	goto av
aK:
	m.StepsLeft = c - 1
	ea = Fn1667(m)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		u = ax
		v = ae
		J = bD
		w = ag
		x = af
		y = ay
		z = a4
		A = az
		B = a5
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		K = bg
		L = aB
		I = 7
		goto a
	}
	bv = ea
	goto aL
aM:
	ci = a5
	goto aN
aw:
	bw = 3082
	if ag <= 0 {
		Q = bw
		goto b
	}
	if a6 != 0 {
		Q = bw
		goto b
	}
	bE = base.I64_extend_i32_u(ag)
	a7 = bw
	goto ax
ay:
	m.StepsLeft = c - 1
	ef = Fn1668(m, bE)
	a = m.M
	c = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		u = ax
		v = ae
		J = bE
		w = ag
		x = af
		y = ay
		z = a7
		A = cj
		B = a6
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		K = bg
		L = aB
		I = 8
		goto a
	}
	Z = ef
	goto az
aA:
	if Z == 0 {
		Q = a7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	if af != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	goto aB
aO:
	*(*int32)(unsafe.Add(a, uint32(af))) = Z
	goto aP
aD:
	bx = base.I32_wrap_i64(bg)
	cn = ay - bx
	if ae < cn {
		goto aQ
	}
	aa = cn
aR:
	co = 0
	cp = base.B2i32(aa == co)
	if cp == co {
		goto aS
	}
aT:
	cz = *(*int64)(unsafe.Add(a, uint32(b)+16))
	cA = cz + base.I64_extend_i32_s(aa)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cA
	a8 = 0
	by = ae - aa
	ej = base.B2i32(a8 < by)
	if a8 < by {
		ax = ax + aa
		ae = by
		cw = cz
		cc = ej
		cd = bx
		ce = aa
		a4 = a8
		cf = cp
		bt = cm
		bC = cA
		goto an
	}
	cq = a8
	goto aE
aQ:
	aa = ae
	goto aR
aS:
	base.MemoryCopy(m, ck+bx+4, ax, aa)
	goto aT
aF:
	m.G0 = p + 32
	m.StepsLeft = c
	return Q
}
func Fn2003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	be = P
	bD = dk
	dl = dk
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
	l = be
	bE = bD
	F = dl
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
	aQ = cV
	am = dy
	bb = a9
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
	c3 = aQ
	dz = am
	dA = bb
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
	ag = c3
	H = dB
	bI = dA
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
	be = dQ
	bD = fV
	dl = fW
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
	cA = be
	do = bD
aC:
	dp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ax = base.B2i32(dp <= f)
	br = cx
	D = d
	T = cy
	h = R
	I = cz
	l = cA
	bE = do
	F = dp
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
	cA = bf
	do = dm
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
		c3 = l
		dz = bE
		dA = F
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
		ag = l
		H = ak
		bI = F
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
		y = l
		B = g
		C = L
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
		y = l
		B = g
		C = L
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
		y = l
		B = g
		C = bF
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
		aQ = l
		am = g
		bb = a7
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
		aQ = l
		am = g
		bb = a8
		goto d
	}
	dv = N - g
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(cQ)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+12))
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
		y = l
		B = g
		C = a9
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
		y = aN
		B = g
		C = a9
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
		y = aQ
		B = am
		C = bb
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
		y = ag
		B = H
		C = bI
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
		y = ag
		B = an
		C = O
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
		y = ag
		B = an
		C = O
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
		y = ag
		B = bJ
		C = O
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
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, cc, cd, ce, cf, cg, e, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, F, d, p, bt, bu, i, bv, al, bw, aT int32
	var bx, by, V, bz, bA, cw, cx, cy, cz, cA, cB, cC, l, cD, cE, bB int32
	var aU, bC, bD, cF, bE, b, am, g, n, q, r, cG, bF, bG, aV, bH int32
	var cH, W, an, cI, cJ, G, cK, aW, X, Y, Z, cL, ao, ap, cM, bI int32
	var cN, cO, aa, bJ, cP, aq, cQ, bK, bL, H, j, bM, I, J, cR, cS int32
	var ar, bN, as, bO, at, au, aX, cT, av, aw, cU, bP, cV, cW, aY, ab int32
	var cX, aZ, cY, bQ, bR, ac, ax, ad, a0, cZ, ay, az, c0, c1, c2, bS int32
	var a1, c3, c4, c5, bT, bU, bV, bW, O, P, Q, ae, k, R, K, s int32
	var L, c6, c7, c8, aA, a2, a3, aB, bX, a4, a5, aC, aD, aE, c9, aF int32
	var aG, da, db, dc, bY, bZ, dd, b0, b1, S, T, aH, aI, t, b2, N int32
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
	i = h
	bv = h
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
	ac = i
	ax = at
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
	aI = Q
	t = a5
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
	ba = aI
	bb = t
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
	i = cv
	bv = cm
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
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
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
	aI = i
	t = p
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 76105
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 16838025
	ao = b + 80
	ap = 11
	goto s
t:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, ao)
	a = m.M
	c = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		u = ao
		v = d
		w = ap
		x = i
		y = X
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
	bk = i
	bl = X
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
		bk = i
		bl = ar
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
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 76122
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 16838025
	av = b + 96
	aw = 11
	goto B
C:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, av)
	a = m.M
	c = m.StepsLeft
	bP = 1
	cV = m.G1
	if cV == bP {
		u = av
		v = d
		w = aw
		x = i
		y = at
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
	ac = aZ
	ax = base.B2i32(bR <= at)
	ad = bR
	a0 = bQ
	goto G
H:
	if ax != 0 {
		bS = aY
		a1 = ab
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 76125
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 16838025
	ay = b + 112
	az = 11
	goto I
J:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, ay)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		u = ay
		v = d
		w = az
		x = ac
		y = ax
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
		ba = Q
		bb = L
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 76144
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 16838025
	aF = b + 48
	aG = 11
	goto R
S:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, aF)
	a = m.M
	c = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = aF
		v = a4
		w = aG
		x = Q
		y = a5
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 76158
	*(*int32)(unsafe.Add(a, uint32(b))) = 16838025
	aL = 11
	goto ad
ae:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, b)
	a = m.M
	c = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		u = S
		v = aK
		w = aL
		x = aI
		y = t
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 76159
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16838025
	aM = b + 16
	aN = 11
	goto ak
al:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, aM)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		u = aM
		v = ah
		w = aN
		x = aI
		y = t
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 76138
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 16838025
	aR = b - -64
	aS = 11
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, aR)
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
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 76110
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16838025
	br = b + 32
	bs = 11
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn1657(m, 11, 16912874, br)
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
func Fn2335(m *base.Module, l0 int32, l1 int32) {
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
	bu = F
	cE = bl
	bm = bl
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
	aT = bu
	ap = cE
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
	bu = cU
	cE = fX
	bm = fY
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
	aT = c7
	ap = f0
	goto t
u:
	m.StepsLeft = b - 1
	Fn2426(m, d, ar)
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
	dl = Fn1800(m, aa, N, -1, -1)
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
	bO = 16894692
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
	aZ = 16812148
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
	dP = Fn1739(m, aY, aZ, ad)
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
	d6 = Fn1800(m, af, ae, -1, 1148)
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
	ed = Fn1800(m, aB, S, -1, -1)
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
	a5 = 16904071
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
	eB = Fn1739(m, a4, a5, ai)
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
	eW = Fn1683(m, Z, W)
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
	e3 = Fn1800(m, aH, P, -1, 1148)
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
	fb = Fn2514(m, c+44, fa, cy, c+36, c+32)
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
	fj = Fn1800(m, aK, al, -1, -1)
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
	fs = Fn1800(m, aL, am, -1, -1)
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
	fB = Fn1800(m, aM, an, -1, -1)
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
	fJ = Fn1800(m, bi, R, -1, -1)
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
func Fn2576(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bm = w
	bn = w
	bo = w
	bp = w
	b3 = a9
	b4 = a9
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
	bw = ax
	b7 = ba
	bc = bb
t:
	ay = bt
	J = bh
	K = bi
	f = bv
	L = bl
	d = bw
	B = bn
	t = bo
	bx = bp
	b8 = b7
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
	N = bx
	x = b8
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
	ae = aI
	p = cc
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
	g = d
	l = e
	n = at
	r = p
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
	bm = cr
	bn = cs
	bo = ct
	bp = cu
	b3 = d3
	b4 = d4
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
	bw = 0
	b7 = b6
	bc = b6 ^ -1
	goto t
v:
	ca = *(*int64)(unsafe.Add(a, uint32(f)+40))
	cb = bc & ca
	az = base.B2i32(cb != 0)
	N = ay
	x = ca
	bd = cb
	goto w
x:
	if az != 0 {
		i = J
		j = K
		k = L
		g = d
		l = B
		n = t
		r = x
		s = bd
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if I&x == 0 {
		i = J
		j = K
		k = L
		g = d
		l = B
		n = t
		r = x
		s = I
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	if cN&2 != 0 {
		i = J
		j = K
		k = L
		g = d
		l = B
		n = t
		r = x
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
		g = d
		l = B
		n = t
		r = x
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
		g = d
		l = B
		n = t
		r = x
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
		ae = B
		p = x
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
		ae = Z
		p = x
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
		a6 = ac
		a7 = t
		be = x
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
	g = d
	l = ae
	n = t
	r = p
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
	dn = Fn2389(m, ag, D, ah, aL)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == aL {
		a2 = ag
		a3 = ah
		a4 = D
		a5 = z
		a6 = e
		a7 = t
		be = p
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
		g = d
		l = e
		n = t
		r = p
		s = q
		goto a
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	ds = dr | 8192
	*(*uint16)(unsafe.Add(a, uint32(f)+10)) = uint16(ds)
	i = bK
	j = D
	k = z
	g = ai
	l = e
	n = t
	r = p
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
		g = d
		l = e
		n = t
		r = p
		s = q
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dv != 172 {
		i = aj
		j = ak
		k = z
		g = d
		l = e
		n = t
		r = p
		s = q
		goto a
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = 0
	v = dw
	goto S
U:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(E+v))))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[35]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[37]))))
	bT = base.B2i32(aO == aP)
	if bT == 0 {
		goto aA
	}
	if aO != 0 {
		goto j
	}
	G = aP
	H = bT
	ao = 17946840
d:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if aW == 0 {
		i = aW
		j = G
		k = v
		g = d
		l = e
		n = H
		r = p
		s = q
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(dF)+8))
	*(*uint16)(unsafe.Add(a, uint32(u)+24)) = uint16(base.B2i32(aW == 65))
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aY
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1160
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1241
	dG = base.B2i32(aX == aY)
	if aX == aY {
		i = dG
		j = G
		k = v
		g = d
		l = e
		n = H
		r = p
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
	ao = 17946832
	goto d
aB:
	am = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(am+v))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[38]))))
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
	ao = 17946848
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
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[39]))))
	aU = base.B2i32(aS == aT)
	if aU == 0 {
		goto aH
	}
	if aS == 0 {
		G = aT
		H = aU
		ao = 17946856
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
		g = d
		l = e
		n = aU
		r = p
		s = q
		goto a
	}
	goto aI
Y:
	m.StepsLeft = b - 1
	dI = Fn1843(m, aq, ap)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		a2 = ap
		a3 = aq
		a4 = T
		a5 = v
		a6 = e
		a7 = U
		be = p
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
		g = d
		l = e
		n = U
		r = p
		s = q
		goto a
	}
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+22)))
	dM = bX - aZ<<1
	*(*uint16)(unsafe.Add(a, uint32(c)+22)) = uint16(dM)
	i = bX
	j = T
	k = v
	g = d
	l = e
	n = U
	r = p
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
		d = g
		B = l
		t = n
		bx = dP
		b8 = r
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
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dO = Fn1676(m, H, bQ)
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
	ec = Fn1676(m, aA, aB)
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
	a6 = 17012825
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
	ev = Fn1676(m, I, ca)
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
	eT = Fn1676(m, aF, aG)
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
	fd = Fn1728(m, q, 16862593, -1, cn, 0)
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
	fi = Fn1668(m, D)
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
	Fn1729(m, aq)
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
	Fn1724(m, bq, 16779118, 0)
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
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[40]))))
	if f7&8 == 0 {
		goto bt
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[40]))))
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
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[41]))))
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
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+uint32(_consts[41]))))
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
	Fn1799(m, e, O, aM, 0, 1146)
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
	ge = *(*int32)(unsafe.Add(a, _consts[29]))
	aT = base.B2i32(ge == 0)
	goto ax
ay:
	if aT != 0 {
		dl = aT
		dm = ax
		goto aE
	}
	gg = *(*int32)(unsafe.Add(a, _consts[30]))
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
	gl = 18698216
	gm = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = gm - bE
	gn = 18698252
	gp = *(*int32)(unsafe.Add(a, _consts[32]))
	dj = gp - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = dj
	dk = dj
	goto aD
aF:
	gr = *(*int32)(unsafe.Add(a, _consts[33]))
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
func Fn2816(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2875(m, af)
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
	Fn2876(m, s)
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
	eT = Fn1864(m, ag)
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
	e4 = Fn2915(m, P, aN, Q, R, S, t)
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
	fl = Fn2816(m, g, aj)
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
	Fn2914(m, fB)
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
	Fn2912(m, ft)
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
	Fn2912(m, fw)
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
	fL = Fn2895(m, g, c)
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
	fU = Fn2896(m, bo, c)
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
	f5 = Fn2897(m, ch, c)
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
func Fn2940(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cK, cL, cM, cN, cO, e, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var cY, cZ, y, K, aH, z, bh, L, N, bi, D, A, E, c0, c1, c2 int32
	var c3, c4, c5, c6, h, c7, c8, bj, c9, al, c, da, db, dc, i, S int32
	var dd, bk, de, bl, df, dg, am, dh, bm, aI, di, dj, dk, bn, dl, an int32
	var dm, bo, bp, dn, do, d, dp, bq, aJ, br, ao, O, aK, dq, aL, bs int32
	var ap, k, bt, B, aq, bu, bv, bw, bx, aM, by, aN, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, l, F, bI, G, bJ, H, bK, dr, bL, ds, bM int32
	var ar, C, f, dt, du, as, dv, dw, T, dx, bN, dy, dz, dA, at, dB int32
	var bO, au, dC, dD, dE, dF, av, dG, bP, bQ, bR, dH, dI, bS, aO, aw int32
	var dJ, bT, ax, dK, bU, bV, P, bW, U, V, bX, dL, bY, ay, I, dM int32
	var dN, az, dO, dP, aA, dQ, dR, dS, aP, dT, dU, dV, dW, dX, bZ, b0 int32
	var b1, aQ, dY, dZ, aB, d0, d1, d2, d3, b2, b3, W, d4, b4, aC, b5 int32
	var b6, b7, b8, b9, X, Y, Z, aa, d5, d6, aD, d7, d8, aE, d9, ea int32
	var eb, aR, ec, ed, ee, ef, eg, ca, cb, cc, eh, ei, ab, ej, ek, el int32
	var aS, cd, ac, ad, ce, em, cf, aT, en, eo, cg, ch, aU, ci, ae, aV int32
	var aW, ep, cj, aF, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, eq int32
	var er, cv, cw, cx, aX, aY, aZ, a0, a1, a2, a3, a4, es, cy, et, cz int32
	var cA, aG, a5, cB, a6, cC, af, a7, a8, a9, eu, ev, ew, ag, ah, ex int32
	var cD, ey, ez, eA, ba, eB, cE, cF, eC, eD, eE, eF, Q, eG, cG, eH int32
	var eI, n, o, p, q, r, s, t, u, v, w, eJ, eK, eL, eM, eN int32
	var eO, g, eP, eQ, eR int32
	var eS, ai, aj, bb, bc, R, ak, cH, J, cI, bd, cJ, be, bf, bg, x int64
	_, _, _, _ = dU, dW, ed, ef
	j = 0
	cK = m.G1
	if cK == 2 {
		goto e
	}
	y = l0
	K = l1
	aH = j
	z = j
	bh = j
	L = j
	N = j
	bi = j
	D = j
	A = j
	E = j
	ai = 0
f:
	c0 = m.G1
	if c0 == 2 {
		goto g
	}
	h = j
h:
	c7 = m.G1
	if c7 == 0 {
		goto i
	}
	al = bh
	c = bi
j:
	da = m.G1
	if da == 0 {
		goto k
	}
	i = aH
	S = al
l:
	dd = m.G1
	if S != 0 {
		goto m
	}
	bk = 1
n:
	if bk != 0 {
		goto o
	}
	aI = S
p:
	di = m.G1
	if di != 0 {
		goto q
	}
	aj = base.I64_extend_i32_u(i)
r:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	an = aI
t:
	dm = m.G1
	if an != 0 {
		goto u
	}
	bo = 1
v:
	if bo == 0 {
		d = an
		bc = aj
		goto w
	}
	bp = an
	bb = aj
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	d = bp
	bc = bb
w:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	ao = i
	O = L
	aK = N
A:
	dq = m.G1
	if dq == 0 {
		goto B
	}
	bD = ao
	bE = z
	bF = aK
	bG = D
	bH = A
	l = E
C:
	F = bD
	bI = bE
	G = O
	bJ = bF
	H = bG
	bK = bH
	R = bc
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = m.G1
	if dr == 0 {
		goto E
	}
	ar = bI
	C = bJ
	f = bK
F:
	dt = m.G1
	if dt == 0 {
		goto G
	}
	as = ar
H:
	dv = m.G1
	if dv == 0 {
		goto I
	}
	T = as
J:
	dx = m.G1
	if T != 0 {
		goto K
	}
	bN = 1
L:
	if bN != 0 {
		goto M
	}
	au = T
N:
	dC = m.G1
	if dC != 0 {
		goto O
	}
	ak = base.I64_extend_i32_u(C)
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	av = G
R:
	dG = m.G1
	if av != 0 {
		goto S
	}
	bP = 1
T:
	if bP == 0 {
		aS = F
		cd = au
		ac = av
		ad = C
		ce = H
		cI = ak
		goto U
	}
	bQ = au
	bR = av
	cH = ak
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	bS = bR
X:
	aO = bQ
	aw = bS
	J = cH
Y:
	dJ = m.G1
	if dJ == 0 {
		goto Z
	}
	ax = F
aa:
	dK = m.G1
	if dK == 0 {
		goto ab
	}
	bU = ax
	bV = C
ac:
	P = bU
	bW = aO
	U = aw
	V = bV
	bX = H
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto ae
	}
	ay = bW
	I = bX
af:
	dM = m.G1
	if dM == 0 {
		goto ag
	}
	az = ay
ah:
	dO = m.G1
	if dO == 0 {
		goto ai
	}
	aA = az
aj:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 4) != 0 {
		goto ak
	}
	aP = U
al:
	dT = m.G1
	if dT == 0 {
		goto am
	}
	b0 = aA
an:
	b1 = b0
	aQ = aP
ao:
	dY = m.G1
	if dY == 0 {
		goto ap
	}
	aB = b1
aq:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 5) != 0 {
		goto ar
	}
as:
	d2 = m.G1
	if d2 == 0 {
		goto at
	}
	b2 = aQ
au:
	b3 = aB
	W = b2
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	b6 = P
	b7 = b3
	b8 = V
ax:
	b9 = b6
	X = b7
	Y = W
	Z = b8
	aa = I
ay:
	d5 = m.G1
	if d5 == 0 {
		goto az
	}
	aD = b9
aA:
	d7 = m.G1
	if d7 == 0 {
		goto aB
	}
	aE = aD
aC:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(h == 6) != 0 {
		goto aD
	}
	aR = aE
aE:
	ec = m.G1
	if ec == 0 {
		goto aF
	}
	cb = aR
aG:
	cc = cb
aH:
	eh = m.G1
	if eh == 0 {
		goto aI
	}
	ab = cc
aJ:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 7) != 0 {
		goto aK
	}
aL:
	el = m.G1
	if el == 0 {
		aX = ab
		aY = X
		aZ = d
		a0 = Y
		a1 = Z
		a2 = aa
		a3 = f
		a4 = l
		be = J
		goto c
	}
	aS = ab
	cd = X
	ac = Y
	ad = Z
	ce = aa
	cI = J
U:
	em = m.G1
	if em == 0 {
		goto aM
	}
	cg = cd
	ch = ac
aN:
	aU = aS
	ci = cg
	ae = ch
	aV = ad
	aW = ce
	bd = cI
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	cl = aU
	cm = ci
	cn = aW
aQ:
	co = cl
	cp = cm
	cq = ae
	cr = aV
	cs = cn
	ct = f
	cu = l
	cJ = bd
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	cx = co
aT:
	aX = cx
	aY = cp
	aZ = d
	a0 = cq
	a1 = cr
	a2 = cs
	a3 = ct
	a4 = cu
	be = cJ
c:
	es = m.G1
	if es == 0 {
		goto aU
	}
	cz = aZ
	cA = c
aV:
	aG = aX
	a5 = aY
	cB = cz
	a6 = a0
	cC = a1
	af = cA
	a7 = a2
	a8 = a3
	a9 = a4
	bf = be
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	ag = cB
	ah = cC
aY:
	ex = m.G1
	if ag != 0 {
		goto aZ
	}
	cD = 1
a0:
	if cD != 0 {
		goto a1
	}
	cF = ag
a2:
	eC = m.G1
	if eC == 0 {
		goto a3
	}
	bg = bf
a4:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 9) != 0 {
		goto a5
	}
	Q = aG
a6:
	eG = m.G1
	if eG == 0 {
		goto a7
	}
d:
	eI = m.G1
	if eI == 0 {
		goto a8
	}
b:
	m.StepsLeft = b
	return
e:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 52
	cO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eS = *(*int64)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = cP
	K = cZ
	aH = cQ
	z = cR
	bh = cS
	L = cT
	N = cU
	bi = cV
	D = cW
	A = cX
	E = cY
	ai = eS
	goto f
a:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = w
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = v
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 52
	m.StepsLeft = b
	return
g:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	h = c6
	goto h
i:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if c8 != 0 {
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = base.B2i32(c9 < 2)
	c = bj
	goto j
k:
	if al != 0 {
		aG = aH
		a5 = z
		cB = al
		a6 = L
		cC = N
		af = c
		a7 = D
		a8 = A
		a9 = E
		bf = ai
		goto aW
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dc = *(*int32)(unsafe.Add(a, _consts[34]))
	i = db*12 + 32
	S = dc
	goto l
m:
	bk = dd
	goto n
o:
	de = m.G1
	bl = 0
	if base.B2i32(de == bl)|base.B2i32(h == bl) != 0 {
		goto a9
	}
	am = S
ba:
	dh = m.G1
	if am != 0 {
		goto bb
	}
	bm = 1
bc:
	if bm == 0 {
		bp = am
		bb = ai
		goto x
	}
	aI = am
	goto p
a9:
	m.StepsLeft = b - 1
	df = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		n = i
		o = z
		p = S
		q = L
		r = N
		s = c
		t = D
		u = A
		v = E
		x = ai
		w = 0
		goto a
	}
	am = df
	goto ba
bb:
	bm = dh
	goto bc
q:
	aj = ai
	goto r
s:
	m.StepsLeft = b - 1
	dk = Fn1668(m, aj)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dl = m.G1
	if dl == bn {
		n = i
		o = z
		p = aI
		q = L
		r = N
		s = c
		t = D
		u = A
		v = E
		x = aj
		w = bn
		goto a
	}
	an = dk
	goto t
u:
	bo = dm
	goto v
y:
	do = base.B2i32(i == 0)
	if i == 0 {
		aX = i
		aY = z
		aZ = do
		a0 = L
		a1 = N
		a2 = D
		a3 = A
		a4 = E
		be = bb
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	m.StepsLeft = b
	return
z:
	bq = 0
	aJ = base.B2i32(i == bq)
	if aJ == bq {
		goto bd
	}
be:
	if aJ == 0 {
		goto bf
	}
bg:
	br = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ao = base.B2i32(br <= 0)
	O = br
	aK = aJ
	goto A
bd:
	base.MemoryFill(m, d, int32(0), i)
	goto be
bf:
	base.MemoryCopy(m, d, c, i)
	goto bg
B:
	if ao != 0 {
		co = ao
		cp = z
		cq = O
		cr = aK
		cs = D
		ct = A
		cu = E
		cJ = bc
		goto aR
	}
	aL = O & 7
	bs = 0
	if 8 <= uint32(O) {
		goto bh
	}
	bv = z
	bw = bs
	bx = A
bi:
	aM = d + bw*12 + 40
	by = aL
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = by - 1
	if aN != 0 {
		aM = aM + 12
		by = aN
		goto bj
	}
	bz = bv
	bA = aN
	bB = bx
bk:
	bC = 0
	bD = bC
	bE = bz
	bF = bA
	bG = bC
	bH = bB
	l = c + 40
	goto C
bh:
	ap = O & 2147483640
	k = d
	bt = bs
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(k+124))) = B
	*(*int32)(unsafe.Add(a, uint32(k+112))) = B
	*(*int32)(unsafe.Add(a, uint32(k+100))) = B
	*(*int32)(unsafe.Add(a, uint32(k+88))) = B
	*(*int32)(unsafe.Add(a, uint32(k+76))) = B
	*(*int32)(unsafe.Add(a, uint32(k - -64))) = B
	*(*int32)(unsafe.Add(a, uint32(k+52))) = B
	*(*int32)(unsafe.Add(a, uint32(k+40))) = B
	aq = bt + 8
	bu = base.B2i32(ap != aq)
	if ap != aq {
		k = k + 96
		bt = aq
		goto bl
	}
	if aL == 0 {
		bz = bu
		bA = aL
		bB = ap
		goto bk
	}
	bv = bu
	bw = aq
	bx = ap
	goto bi
E:
	bL = F + d
	ds = *(*int32)(unsafe.Add(a, uint32(bL+36)))
	bM = ds * 56
	ar = base.B2i32(bM == 0)
	C = bM
	f = bL
	goto F
G:
	if ar != 0 {
		aU = F
		ci = ar
		ae = G
		aV = C
		aW = H
		bd = R
		goto aO
	}
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	as = du
	goto H
I:
	if as != 0 {
		aO = as
		aw = G
		J = R
		goto Y
	}
	dw = *(*int32)(unsafe.Add(a, _consts[34]))
	T = dw
	goto J
K:
	bN = dx
	goto L
M:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 2) != 0 {
		goto bm
	}
	at = T
bn:
	dB = m.G1
	if at != 0 {
		goto bo
	}
	bO = 1
bp:
	if bO == 0 {
		bQ = at
		bR = G
		cH = R
		goto V
	}
	au = at
	goto N
bm:
	m.StepsLeft = b - 1
	dz = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		n = F
		o = T
		p = d
		q = G
		r = C
		s = c
		t = H
		u = f
		v = l
		x = R
		w = 2
		goto a
	}
	at = dz
	goto bn
bo:
	bO = dB
	goto bp
O:
	ak = R
	goto P
Q:
	m.StepsLeft = b - 1
	dE = Fn1668(m, ak)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		n = F
		o = au
		p = d
		q = G
		r = C
		s = c
		t = H
		u = f
		v = l
		x = ak
		w = 3
		goto a
	}
	av = dE
	goto R
S:
	bP = dG
	goto T
W:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	dI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bS = dI
	goto X
Z:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(f+40))) = bT
	ax = base.B2i32(aw <= bT)
	goto aa
ab:
	if ax != 0 {
		b9 = ax
		X = aO
		Y = aw
		Z = C
		aa = H
		goto ay
	}
	bU = d + 40
	bV = 0
	goto ac
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(P)))
	ay = base.B2i32(bY == 0)
	I = bY
	goto af
ag:
	if ay != 0 {
		b3 = ay
		W = U
		goto av
	}
	dN = *(*int32)(unsafe.Add(a, _consts[29]))
	az = base.B2i32(dN == 0)
	goto ah
ai:
	if az != 0 {
		b1 = az
		aQ = U
		goto ao
	}
	dP = *(*int32)(unsafe.Add(a, _consts[30]))
	aA = dP
	goto aj
ak:
	m.StepsLeft = b - 1
	dR = m.T0[aA].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		n = P
		o = aA
		p = d
		q = U
		r = V
		s = c
		t = I
		u = f
		v = l
		x = J
		w = 4
		goto a
	}
	aP = dR
	goto al
am:
	dU = 18698216
	dV = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = dV - aP
	dW = 18698252
	dX = *(*int32)(unsafe.Add(a, _consts[32]))
	bZ = dX - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = bZ
	b0 = bZ
	goto an
ap:
	dZ = *(*int32)(unsafe.Add(a, _consts[33]))
	aB = dZ
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[aB].(func(*base.Module, int32))(m, I)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		n = P
		o = aB
		p = d
		q = aQ
		r = V
		s = c
		t = I
		u = f
		v = l
		x = J
		w = 5
		goto a
	}
	goto as
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = d3
	goto au
aw:
	b4 = P + 12
	aC = V + 1
	b5 = base.B2i32(aC < W)
	if aC < W {
		P = b4
		bW = b5
		U = W
		V = aC
		bX = I
		goto ad
	}
	b6 = b4
	b7 = b5
	b8 = aC
	goto ax
az:
	d6 = *(*int32)(unsafe.Add(a, _consts[29]))
	aD = base.B2i32(d6 == 0)
	goto aA
aB:
	if aD != 0 {
		cc = aD
		goto aH
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[30]))
	aE = d8
	goto aC
aD:
	m.StepsLeft = b - 1
	ea = m.T0[aE].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		n = aE
		o = X
		p = d
		q = Y
		r = Z
		s = c
		t = aa
		u = f
		v = l
		x = J
		w = 6
		goto a
	}
	aR = ea
	goto aE
aF:
	ed = 18698216
	ee = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ee - aR
	ef = 18698252
	eg = *(*int32)(unsafe.Add(a, _consts[32]))
	ca = eg - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = ca
	cb = ca
	goto aG
aI:
	ei = *(*int32)(unsafe.Add(a, _consts[33]))
	ab = ei
	goto aJ
aK:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		n = ab
		o = X
		p = d
		q = Y
		r = Z
		s = c
		t = aa
		u = f
		v = l
		x = J
		w = 7
		goto a
	}
	goto aL
aM:
	cf = 0
	aT = base.B2i32(ad == cf)
	if aT == cf {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(f+40))) = ac
	if aT == 0 {
		goto bs
	}
bt:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = aT
	ch = eo
	goto aN
bq:
	base.MemoryFill(m, ac, int32(0), ad)
	goto br
bs:
	en = *(*int32)(unsafe.Add(a, uint32(aS+l)))
	base.MemoryCopy(m, ac, en, ad)
	goto bt
aP:
	cj = aU + 12
	aF = aW + 1
	ck = base.B2i32(aF < ae)
	if aF < ae {
		F = cj
		bI = ck
		G = ae
		bJ = aV
		H = aF
		bK = f
		R = bd
		goto D
	}
	cl = cj
	cm = ck
	cn = aF
	goto aQ
aS:
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	cv = 1
	cw = er - cv
	*(*int32)(unsafe.Add(a, uint32(c))) = cw
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	cx = cw
	goto aT
aU:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if cy != 0 {
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	cz = cy
	cA = et
	goto aV
aX:
	ev = *(*int32)(unsafe.Add(a, uint32(af)+28))
	ew = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = ew
	ah = ev
	goto aY
aZ:
	cD = ex
	goto a0
a1:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 8) != 0 {
		goto bu
	}
	ba = ag
bv:
	eB = m.G1
	if ba != 0 {
		goto bw
	}
	cE = 1
bx:
	if cE == 0 {
		goto d
	}
	cF = ba
	goto a2
bu:
	m.StepsLeft = b - 1
	ez = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		n = aG
		o = a5
		p = ag
		q = a6
		r = ah
		s = af
		t = a7
		u = a8
		v = a9
		x = bf
		w = 8
		goto a
	}
	ba = ez
	goto bv
bw:
	cE = eB
	goto bx
a3:
	bg = base.I64_extend_i32_u(ah*12 + 56)
	goto a4
a5:
	m.StepsLeft = b - 1
	eE = Fn1671(m, af, bg)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		n = aG
		o = a5
		p = cF
		q = a6
		r = ah
		s = af
		t = a7
		u = a8
		v = a9
		x = bg
		w = 9
		goto a
	}
	Q = eE
	goto a6
a7:
	if Q == 0 {
		goto d
	}
	cG = Q + ah*12
	*(*int32)(unsafe.Add(a, uint32(cG+40))) = 0
	*(*int64)(unsafe.Add(a, uint32(cG+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = Q
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = eH + 1
	m.StepsLeft = b
	return
a8:
	*(*int32)(unsafe.Add(a, uint32(y))) = 7
	goto b
}
func Fn3096(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, bS, bT, bU, bV, bW, i, bX, bY, bZ, b0, b1, b2, b3, b, c int32
	var aV, T, j, k, aW, b4, b5, b6, b7, b8, b9, ca, g, cb, cc, aX int32
	var G, h, cd, al, am, H, U, ce, aY, an, cf, aZ, cg, ch, a0, ci int32
	var cj, ao, a1, ck, ap, f, D, I, e, cl, E, cm, a2, cn, aq, a3 int32
	var a4, co, cp, cq, a5, a6, cr, cs, ar, as, at, l, V, au, ct, a7 int32
	var cu, av, a8, cv, cw, a9, cx, cy, aw, ba, bb, W, ax, bc, cz, bd int32
	var X, ay, az, cA, cB, cC, cD, be, aA, bf, bg, cE, bh, cF, bi, bj int32
	var Y, aB, bk, bl, aC, bm, aD, aE, F, bn, bo, aF, aG, Z, bp, n int32
	var aa, ab, cG, bq, br, cH, aH, bs, bt, cI, cJ, bu, J, K, o, bv int32
	var cK, aI, bw, cL, cM, cN, bx, by, cO, cP, L, aJ, N, aK, bz, bA int32
	var ac, aL, cQ, bB, cR, bC, cS, ad, ae, af, ag, cT, cU, cV, aM, cW int32
	var bD, bE, bF, bG, cX, p, q, r, s, t, cY, O, P, Q, R, S int32
	var cZ, c0, c1, ah, aN, aO, aP, aQ, c2, c3, ai, c4, c5, c6, bH, aR int32
	var bI, bJ, bK, bL, c7, bM, c8, c9, da, db, dc, bN, dd, de, aS, bO int32
	var df, dg, dh, di, dj, dk, dl, bP, dm, dn, aj, do, aT, aU, dp, bQ int32
	var dq, dr, ds, dt, du, dv, dw, dx, bR, dy, dz, dA, dB, dC, u, v int32
	var w, x, y, z, A, dD, dE, dF, dG, dH, dI, B, dJ, dK, dL int32
	var ak int64
	C = 0
	bS = m.G1
	if bS == 2 {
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
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	g = C
l:
	cb = m.G1
	if cb == 0 {
		goto m
	}
	G = aV
	h = aW
n:
	cd = m.G1
	if cd == 0 {
		goto o
	}
	H = G
	U = T
p:
	ce = m.G1
	if H != 0 {
		goto q
	}
	aY = 1
r:
	an = 0
	cf = m.G1
	if base.B2i32(cf == an)|base.B2i32(g == an) != 0 {
		goto s
	}
	aZ = an
t:
	if aZ != 0 {
		goto u
	}
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	f = H
	D = U
	I = j
	e = k
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	E = I
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	l = f
	V = D
	au = E
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	X = l
	ay = V
	az = au
F:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	be = X
J:
	aA = be
	bf = ay
	bg = az
K:
	cE = m.G1
	if cE == 0 {
		goto L
	}
	n = aA
	aa = bf
	ab = bg
M:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	ac = n
	aL = aa
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	ad = ac
	ae = aL
	af = ab
	ag = e
Q:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	aM = af
S:
	cW = m.G1
	if cW == 0 {
		goto T
	}
U:
	bD = ad
	bE = ae
	bF = aM
	bG = ag
V:
	cX = m.G1
	if cX == 0 {
		goto W
	}
X:
	p = c
	q = bD
	r = bE
	s = bF
	t = bG
b:
	cY = m.G1
	if cY == 0 {
		goto Y
	}
	O = p
	P = q
	Q = r
	R = s
	S = t
c:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	c1 = m.G1
	if c1 == 0 {
		goto ab
	}
	ah = O
	aN = P
	aO = Q
	aP = R
	aQ = S
ac:
	c2 = m.G1
	if c2 == 0 {
		goto ad
	}
	ai = b
ae:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	c6 = m.G1
	if c6 == 0 {
		goto ah
	}
	bH = ai
	aR = ah
	bI = aN
	bJ = aO
	bK = aP
	bL = aQ
ai:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	bY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = bX
	c = b3
	aV = bY
	T = bZ
	j = b0
	k = b1
	aW = b2
	goto j
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = A
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(B))) = u
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = h
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	m.StepsLeft = d
	return 0
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	g = ca
	goto l
m:
	cc = m.G0
	aX = cc - 16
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
	aY = ce
	goto r
s:
	aZ = aY
	goto t
u:
	m.StepsLeft = d - 1
	Fn7563(m, b)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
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
	Fn3057(m, b)
	a = m.M
	d = m.StepsLeft
	a0 = 1
	ci = m.G1
	if ci == a0 {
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
	ck = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ap = ck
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
	cs = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ar = f
	as = E
	at = cs
d:
	l = ar
	V = base.B2i32(c <= at)
	au = as
	goto D
ao:
	if f&31 == 26 {
		goto aq
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aq = cn
ar:
	a3 = 66584576
	a4 = base.B2i32(aq&a3 == a3)
	if a4 == 0 {
		goto as
	}
	co = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(co+16))))
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = cq
	a6 = cp - 12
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
	cr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ar = f
	as = E
	at = cr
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
	cy = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = cy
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
	cz = base.B2i32(W < ax)
	if W < ax {
		goto aA
	}
	bd = bc
aB:
	X = bd + c
	ay = cz
	az = bc
	goto F
aw:
	if l&31 == 26 {
		goto aC
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = cu
aD:
	a8 = 66584576
	if av&a8 != a8 {
		goto aE
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(cv+16))))
	a9 = cw - 12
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
	cx = *(*int32)(unsafe.Add(a, uint32(b+12)))
	aw = cx
	goto e
ay:
	W = ba
	goto az
aA:
	bd = W
	goto aB
G:
	m.StepsLeft = d - 1
	Fn3075(m, b, X)
	a = m.M
	d = m.StepsLeft
	cB = m.G1
	if cB == 1 {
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
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	be = cD
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	bh = c - e
	if aA&8192 != 0 {
		goto aI
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	bi = cF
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
	cI = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cI+16))))
	bu = cJ - 12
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
	cH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aH = cH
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
	cP = *(*int32)(unsafe.Add(a, uint32(b+16)))
	L = o
	aJ = cP
g:
	N = L | 8192
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if 1073741824 <= uint32(c) {
		bH = b
		aR = c
		bI = L
		bJ = N
		bK = K
		bL = J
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
	m.StepsLeft = d - 1
	Fn4614(m, K)
	a = m.M
	d = m.StepsLeft
	p = aJ << 2
	q = aK
	r = N
	s = K
	t = J
	goto b
aY:
	if o&31 == 26 {
		goto a0
	}
	cK = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aI = cK
a1:
	bw = 66584576
	if aI&bw != bw {
		goto a2
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(cL+16))))
	cN = *(*int32)(unsafe.Add(a, uint32(b)))
	bx = cN
	by = cM - 12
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
	cO = *(*int32)(unsafe.Add(a, uint32(J)))
	L = o
	aJ = cO
	goto g
P:
	if ac != 0 {
		bD = ac
		bE = aL
		bF = ab
		bG = e
		goto V
	}
	bB = b + 20
	cR = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = b + 16
	cS = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bB
	ae = bC
	af = cS
	ag = cR
	goto Q
R:
	m.StepsLeft = d - 1
	cU = Fn4612(m, ag, c, 4, af)
	a = m.M
	d = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		u = b
		v = c
		w = ad
		x = ae
		y = af
		z = ag
		A = 3
		goto a
	}
	aM = cU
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
	Fn4102(m, b)
	a = m.M
	d = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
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
	c3 = *(*int32)(unsafe.Add(a, _consts[42]))
	ai = c3
	goto ae
af:
	m.StepsLeft = d - 1
	Fn3992(m, ai, 16862562, h)
	a = m.M
	d = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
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
	bM = 0
	c8 = m.G1
	if c8 == 2 {
		goto a6
	}
	aS = 4
	bO = bM
a7:
	df = m.G1
	if df == 2 {
		goto a8
	}
	bP = bM
a9:
	dm = m.G1
	if dm == 0 {
		goto ba
	}
	aT = aS
	aU = bO
bb:
	dp = m.G1
	bQ = 0
	if base.B2i32(dp == bQ)|base.B2i32(bP == bQ) != 0 {
		goto bc
	}
bd:
	dr = m.G1
	if dr == 0 {
		goto be
	}
bf:
	dB = m.G1
	if dB == 1 {
		u = bH
		v = aR
		w = bI
		x = bJ
		y = bK
		z = bL
		A = 6
		goto a
	}
	goto ak
a6:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 8
	dc = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(bN)))
	de = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	aS = dd
	bO = de
	goto a7
bg:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = aT
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aU
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto bf
a8:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bP = dl
	goto a9
ba:
	dn = m.G0
	aj = dn - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aR
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	aT = do
	aU = aj
	goto bb
bc:
	m.StepsLeft = d - 1
	Fn3992(m, aT, 16958657, aU)
	a = m.M
	d = m.StepsLeft
	dq = m.G1
	if dq == 1 {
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
func Fn3417(m *base.Module, l0 int32) int32 {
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
	dC = *(*int32)(unsafe.Add(a, _consts[43]))
	Q = dC
	al = int32(uint32(dB&65536) >> (uint(bH) % 32))
	y = bI
	goto A
B:
	bK = 0
	m.StepsLeft = b - 1
	dE = Fn3404(m, 2, Q, al, bK)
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
	dX = Fn4591(m, 16)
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
	d2 = Fn4474(m, bb, an)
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
	Fn3403(m, c)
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
	Fn4466(m, c, d)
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
	Fn4466(m, d, c)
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
	Fn4466(m, c, c)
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
	Fn4466(m, d, c)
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
	eD = Fn3417(m, o)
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
	Fn4466(m, c, q)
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
	e3 = *(*int32)(unsafe.Add(a, _consts[44]))
	ay = e3
	az = cr
	goto bL
bM:
	if ay == 0 {
		goto bS
	}
	e5 = *(*int32)(unsafe.Add(a, _consts[45]))
	if e5 == 0 {
		bq = ay
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = cs
	aA = cs
	goto bN
bS:
	bq = 18708096
	goto p
bO:
	m.StepsLeft = b - 1
	e7 = Fn8864(m, aA)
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
	fr = Fn7463(m, T, aD, U)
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
	fR = *(*int32)(unsafe.Add(a, _consts[44]))
	aP = fR
	aQ = cQ
	goto b1
b2:
	if aP == 0 {
		goto b8
	}
	fT = *(*int32)(unsafe.Add(a, _consts[45]))
	if fT == 0 {
		by = aP
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = cR
	aR = cR
	goto b3
b8:
	by = 18708096
	goto s
b4:
	m.StepsLeft = b - 1
	fV = Fn8864(m, aR)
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
	gf = Fn7463(m, Y, aU, Z)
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
	gr = Fn3417(m, v)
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
	gv = *(*int32)(unsafe.Add(a, _consts[43]))
	dc = gv
	goto bf
bg:
	dd = 1
	m.StepsLeft = b - 1
	gx = Fn3402(m, c, aj, dd)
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
	Fn3403(m, bD)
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
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	gE = Fn8547(m, Q, al, an)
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
	gL = Fn8528(m, Q, al, 0)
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
	gP = Fn8526(m, Q, al)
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
	hm = Fn8537(m, aR, bU, dM, bV, bV)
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
	dS = *(*int32)(unsafe.Add(a, _consts[1]))
	dT = *(*int32)(unsafe.Add(a, _consts[47]))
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
	hC = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(hC) <= uint32(aq) {
		b2 = aT
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[49]))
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
		ar = 18723972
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
	dZ = 18725468
cy:
	ar = dZ
	goto d
cw:
	ar = 18723968
	goto d
cv:
	ar = 18723964
	goto d
cx:
	dZ = 18723900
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
	Fn3992(m, aX, 16974951, aW)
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
	h8 = *(*int32)(unsafe.Add(a, _consts[44]))
	aZ = h8
	a0 = d7
	goto cI
cJ:
	if aZ == 0 {
		goto cP
	}
	ia = *(*int32)(unsafe.Add(a, _consts[45]))
	if ia == 0 {
		ce = aZ
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = d8
	a1 = d8
	goto cK
cP:
	ce = 18708096
	goto s
cL:
	m.StepsLeft = b - 1
	ic = Fn8864(m, a1)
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
	ix = Fn7463(m, as, a3, at)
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
	en = *(*int32)(unsafe.Add(a, _consts[1]))
	eo = *(*int32)(unsafe.Add(a, _consts[47]))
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
	iH = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(iH) <= uint32(au) {
		cm = bb
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, _consts[49]))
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
	jd = Fn3353(m)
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
	jm = Fn7463(m, cu, be, cv)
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
	Fn3992(m, aw, 16975232, bf)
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
	eO = *(*int32)(unsafe.Add(a, _consts[22]))
	eP = *(*int32)(unsafe.Add(a, _consts[47]))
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
	j1 = Fn8429(m, bk, bm, 4643)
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
	j6 = Fn7559(m, bn)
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
	kl = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(kl) <= uint32(aA) {
		cI = bp
		goto D
	}
	cF = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn3992(m, az, 16979407, br)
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
	kx = Fn3406(m, x, 0)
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
	kD = Fn3417(m, o)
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
	kI = Fn3419(m, o)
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
	Fn4466(m, o, G)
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
	kP = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(kP) <= uint32(aC) {
		cS = bt
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn8432(m, o, C, U)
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
	Fn8522(m, bw, V, bx)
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
	ll = *(*int32)(unsafe.Add(a, _consts[50]))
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
	lo = Fn7944(m, V)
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
	lq = Fn8685(m, bw, 2929, cV)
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
	lE = *(*int32)(unsafe.Add(a, _consts[51]))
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
	lH = Fn7938(m, 16897201, 9)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = cW
	goto el
aP:
	bA = s
	goto aQ
aR:
	m.StepsLeft = b - 1
	lM = Fn8685(m, x, bz, bA)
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
	lR = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(lR) <= uint32(aG) {
		ag = bC
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, _consts[49]))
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
		aH = 18723972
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
	fB = 18725468
ez:
	aH = fB
	goto e
ex:
	aH = 18723968
	goto e
ew:
	aH = 18723964
	goto e
ey:
	fB = 18723900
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
	Fn3992(m, bB, 16974926, bF)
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
	ma = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(ma) <= uint32(aI) {
		ai = bH
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn3992(m, bG, 16812837, bJ)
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
	mo = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(mo) <= uint32(aK) {
		dr = bK
		goto N
	}
	do = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn3992(m, dm, 16979488, c)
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
func Fn3429(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eq, er, es, et, eu, w, ev, ew, ex, ey, ez, eA, eB, eC, eD int32
	var eE, eF, eG, c, D, x, cv, J, E, cw, y, h, e, f, g, eH int32
	var eI, eJ, eK, eL, eM, eN, i, eO, cx, cy, bO, K, eP, cz, bP, eQ int32
	var eR, eS, eT, eU, eV, eW, F, eX, eY, eZ, e0, e1, e2, e3, aR, e4 int32
	var bQ, e5, cA, cB, cC, e6, e7, cD, aS, e8, cE, e9, fa, aT, fb, cF int32
	var fc, fd, aU, fe, cG, ff, fg, bR, bS, fh, fi, fj, fk, fl, cH, fm int32
	var fn, fo, fp, fq, fr, fs, ar, ft, cI, cJ, bT, fu, cK, fv, fw, fx int32
	var fy, fz, cL, fA, fB, aV, cM, fC, fD, fE, fF, fG, fH, fI, bU, fJ int32
	var fK, as, fL, cN, fM, cO, fN, fO, bV, fP, bW, fQ, fR, cP, fS, cQ int32
	var fT, cR, cS, fU, fV, fW, fX, fY, fZ, cT, f0, f1, f2, cU, cV, f3 int32
	var aW, f4, f5, aX, f6, bX, cW, bY, f7, bZ, f8, f9, ga, gb, gc, cX int32
	var gd, ge, cY, cZ, gf, gg, gh, gi, gj, gk, gl, c0, gm, gn, c1, gp int32
	var aY, aZ, gq, gr, c2, a0, gs, c3, gt, gu, c4, b0, gv, gw, gx, gy int32
	var gz, gA, gB, c5, gC, gD, gE, c6, gF, L, gG, gH, c7, c8, gI, a1 int32
	var Y, gJ, a2, gK, gL, a3, at, au, gM, gN, gO, a4, gP, c9, gQ, da int32
	var db, a5, Z, a6, a7, gR, dc, dd, de, df, b1, G, H, A, gS, gT int32
	var I, gU, b2, gV, gW, a8, gX, V, gY, gZ, Q, dg, g0, g1, b3, dh int32
	var di, dj, dk, R, dl, S, dm, a9, dn, ba, bb, bc, N, bd, g2, do int32
	var be, d, g3, av, g4, b4, dp, b5, dq, g5, bf, g6, b6, g7, g8, bg int32
	var bh, g9, ha, hb, hc, hd, bi, he, hf, dr, hg, W, ds, dt, j, du int32
	var bj, b7, aw, ax, hh, hi, hj, dv, b8, hk, bk, B, hl, b9, ca, dw int32
	var dx, cb, aa, hm, cc, hn, ho, hp, hq, hr, dy, hs, ht, dz, dA, hu int32
	var hv, hw, hx, hy, hz, hA, dB, hB, hC, dC, hD, bl, bm, hE, hF, dD int32
	var bn, hG, dE, hH, hI, dF, cd, hJ, hK, hL, hM, hN, hO, hP, dG, hQ int32
	var hR, hS, dH, hT, O, hU, hV, dI, hW, dJ, ab, bo, hX, bp, hY, hZ int32
	var bq, ay, az, h0, h1, h2, br, h3, dK, h4, dL, dM, ac, bs, bt, bu int32
	var dN, h5, dO, X, ad, T, U, bv, h6, ce, dP, h7, h8, h9, cf, ia int32
	var cg, dQ, dR, ch, ae, ib, ci, ic, id, ie, ig, ih, dS, ii, ij, dT int32
	var dU, ik, il, im, in, io, ip, iq, dV, ir, is, dW, it, bw, bx, iu int32
	var iv, dX, by, iw, dY, ix, iy, dZ, cj, iz, iA, iB, iC, iD, iE, iF int32
	var d0, iG, iH, iI, d1, iJ, P, iK, iL, iM, iN, d2, af, bz, iO, bA int32
	var iP, iQ, bB, aA, aB, iR, iS, iT, bC, iU, d3, iV, d4, d5, ag, bD int32
	var bE, bF, iW, d6, d7, d8, d9, bG, bH, bI, bJ, iX, iY, bK, iZ, ck int32
	var i0, i1, ea, bL, aC, aD, aE, aF, aG, i2, bM, eb, ec, ed, ee, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, i3, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, i4, i5, i6, ef, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, i7, i8, bN, i9, ja, jb, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, jc, jd, cu, je, jf, jg, k, l, n, o, p, q, r, s, t int32
	var u, v, jh, ji, jj, jk, jl, jm, z, jn, jo, jp int32
	var jq int64
	C = 0
	eq = m.G1
	if eq == 2 {
		goto C
	}
	c = l0
	D = l1
	x = l2
	cv = C
	J = C
	E = C
	cw = C
	y = C
	h = C
	e = C
	f = C
	g = C
D:
	eH = m.G1
	if eH == 2 {
		goto E
	}
	i = C
F:
	eO = m.G1
	if eO == 0 {
		goto G
	}
	bO = cv
	K = cw
H:
	eP = m.G1
	cz = 0
	if base.B2i32(eP == cz)|base.B2i32(i == cz) != 0 {
		goto I
	}
J:
	fs = m.G1
	if fs != 0 {
		goto K
	}
	ar = base.B2i32(D == 0)
L:
	ft = m.G1
	if ft == 0 {
		goto M
	}
	bT = ar
N:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	aW = bT
P:
	f4 = m.G1
	if f4 == 0 {
		goto Q
	}
	aX = aW
R:
	f6 = m.G1
	if f6 == 0 {
		goto S
	}
	bY = aX
T:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	L = E
V:
	gG = m.G1
	if gG == 0 {
		goto W
	}
	a1 = bY
	Y = J
X:
	gJ = m.G1
	if gJ == 0 {
		goto Y
	}
	a3 = a1
	at = L
	au = y
Z:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(i == 3) != 0 {
		goto aa
	}
	a4 = a3
ab:
	gP = m.G1
	if gP == 0 {
		goto ac
	}
	da = a4
	db = Y
ad:
	a5 = da
	Z = db
	a6 = at
	a7 = au
d:
	gR = m.G1
	if gR != 0 {
		goto ae
	}
	dc = c + 16
	if Z != 0 {
		goto af
	}
	dd = dc
ag:
	de = dc
	df = dd
ah:
	b1 = de
	G = a6
	H = a7
	A = df
j:
	gS = m.G1
	if gS == 0 {
		goto ai
	}
	I = b1
aj:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(i == 4) != 0 {
		goto ak
	}
	a8 = x
al:
	gX = m.G1
	if gX == 0 {
		goto am
	}
	V = a8
an:
	gY = m.G1
	if gY == 0 {
		goto ao
	}
	dj = c
	dk = V
	R = h
	dl = e
	S = g
ap:
	dm = dj
	a9 = dk
	dn = I
	ba = A
	bb = G
	bc = H
	N = dl
	bd = f
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = m.G1
	if g2 == 0 {
		goto ar
	}
	be = dm
	d = dn
as:
	g3 = m.G1
	if g3 == 0 {
		goto at
	}
	ds = be
	dt = bc
au:
	j = ds
	du = a9
	bj = ba
	b7 = bb
	aw = dt
	ax = bd
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = m.G1
	if hh == 0 {
		goto aw
	}
	bk = du
	B = aw
ax:
	hl = m.G1
	if hl == 0 {
		goto ay
	}
	cb = bk
	aa = b7
az:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(i == 5) != 0 {
		goto aA
	}
	O = bj
aB:
	hU = m.G1
	if hU == 0 {
		goto aC
	}
	ab = cb
	bo = ax
aD:
	hX = m.G1
	if hX == 0 {
		goto aE
	}
	bq = O
	ay = aa
	az = bo
aF:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(i == 6) != 0 {
		goto aG
	}
	br = bq
aH:
	h3 = m.G1
	if h3 == 0 {
		goto aI
	}
	dL = ab
	dM = br
aJ:
	ac = dL
	bs = dM
	bt = ay
	bu = az
e:
	if ac != 0 {
		goto aK
	}
	dN = j + 16
aL:
	h5 = m.G1
	if h5 != 0 {
		goto aM
	}
	dO = dN
aN:
	X = ac
	ad = bs
	T = bt
	U = bu
	bv = dO
k:
	h6 = m.G1
	if h6 == 0 {
		goto aO
	}
	dP = bv
aP:
	h7 = m.G1
	if h7 == 0 {
		goto aQ
	}
	cf = dP
aR:
	ia = m.G1
	if ia == 0 {
		goto aS
	}
	ch = cf
	ae = ad
aT:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(i == 7) != 0 {
		goto aU
	}
	P = X
aV:
	iK = m.G1
	if iK == 0 {
		goto aW
	}
	af = ch
	bz = T
aX:
	iO = m.G1
	if iO == 0 {
		goto aY
	}
	bB = P
	aA = ae
	aB = bz
aZ:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(i == 8) != 0 {
		goto a0
	}
	bC = bB
a1:
	iU = m.G1
	if iU == 0 {
		goto a2
	}
	d4 = af
	d5 = bC
a3:
	ag = d4
	bD = d5
	bE = aA
	bF = aB
f:
	iW = m.G1
	if iW != 0 {
		goto a4
	}
	d6 = d + 16
	if ag != 0 {
		goto a5
	}
	d7 = d6
a6:
	d8 = d6
	d9 = d7
a7:
	bG = d8
	bH = bE
	bI = bF
	bJ = d9
l:
	iX = m.G1
	if iX == 0 {
		goto a8
	}
	bK = bJ
a9:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(i == 9) != 0 {
		goto ba
	}
	ea = bK
bb:
	bL = ea
	aC = bG
	aD = bH
	aE = bI
	aF = B
	aG = U
g:
	i2 = m.G1
	if i2 == 0 {
		goto bc
	}
	ed = bL
	ee = N
bd:
	ah = ed
	ai = aC
	aj = d
	ak = aD
	al = aE
	am = aF
	an = R
	ao = ee
	ap = aG
	aq = S
b:
	i3 = m.G1
	if i3 == 0 {
		goto be
	}
	aH = ah
	aI = ai
	aJ = aj
	aK = ak
	aL = al
	aM = am
	aN = an
	aO = ao
	aP = ap
	aQ = aq
h:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(i == 10) != 0 {
		goto bf
	}
bg:
	i6 = m.G1
	if i6 == 0 {
		goto bh
	}
	ef = aH
	cl = aI
	cm = aJ
	cn = aK
	co = aL
	cp = aM
	cq = aN
	cr = aO
	cs = aP
	ct = aQ
bi:
	i7 = m.G1
	if i7 == 0 {
		goto bj
	}
	bN = ef
bk:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(i == 11) != 0 {
		goto bl
	}
bm:
	jb = m.G1
	if jb == 0 {
		goto bn
	}
	eg = bN
	eh = cl
	ei = cm
	ej = cn
	ek = co
	el = cp
	em = cq
	en = cr
	eo = cs
	ep = ct
bo:
	jc = m.G1
	if jc == 0 {
		goto bp
	}
	cu = eg
bq:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(i == 12) != 0 {
		goto br
	}
bs:
	jg = m.G1
	if jg == 0 {
		goto bt
	}
	m.StepsLeft = b
	return
C:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 48
	eu = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(w)))
	ew = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(w)+32))
	eD = *(*int32)(unsafe.Add(a, uint32(w)+36))
	eE = *(*int32)(unsafe.Add(a, uint32(w)+40))
	eF = *(*int32)(unsafe.Add(a, uint32(w)+44))
	eG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ev
	D = eG
	x = ew
	cv = ex
	J = ey
	E = ez
	cw = eA
	y = eB
	h = eC
	e = eD
	f = eE
	g = eF
	goto D
a:
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = v
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 4
	jm = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 48
	m.StepsLeft = b
	return
E:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	i = eN
	goto F
G:
	cx = m.G0
	cy = cx - 16
	m.G0 = cy
	bO = cx
	K = cy
	goto H
I:
	bP = 0
	eQ = m.G1
	if eQ == 2 {
		goto bu
	}
	F = c
bv:
	eX = m.G1
	if eX == 2 {
		goto bw
	}
	aR = bP
bx:
	e4 = m.G1
	if e4 != 0 {
		goto by
	}
	bQ = base.B2i32(F == 0)
bz:
	e5 = m.G1
	if e5 == 0 {
		goto bA
	}
	cB = bQ
	cC = bP
bB:
	e6 = m.G1
	if e6 == 0 {
		goto bC
	}
	aS = F
bD:
	e8 = m.G1
	cE = 0
	if base.B2i32(e8 == cE)|base.B2i32(aR == cE) != 0 {
		goto bE
	}
bF:
	fa = m.G1
	if fa == 0 {
		goto bG
	}
	aT = aS
bH:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(aR == 1) != 0 {
		goto bI
	}
bJ:
	fd = m.G1
	if fd == 0 {
		goto m
	}
	aU = aT
n:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(aR == 2) != 0 {
		goto bK
	}
bL:
	fg = m.G1
	if fg == 0 {
		goto bM
	}
m:
	fr = m.G1
	if fr == 1 {
		k = c
		l = x
		n = bO
		o = J
		p = E
		q = y
		r = h
		s = e
		t = f
		u = g
		v = 0
		goto a
	}
	goto J
bu:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	F = eW
	goto bv
i:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = bS
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + cH
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = bR
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + cH
	goto m
bw:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aR = e3
	goto bx
by:
	bQ = bP
	goto bz
bA:
	if bQ != 0 {
		aU = F
		goto n
	}
	if F&3 != 0 {
		aU = F
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(F)))
	cB = cA
	cC = base.B2i32(cA&2048 == 0)
	goto bB
bC:
	if cC != 0 {
		aT = F
		goto bH
	}
	if cB&8223 == 8194 {
		goto bN
	}
	cD = F
bO:
	aS = cD
	goto bD
bN:
	e7 = *(*int32)(unsafe.Add(a, uint32(F+68)))
	cD = e7
	goto bO
bE:
	m.StepsLeft = b - 1
	Fn4102(m, aS)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		bR = aS
		bS = 0
		goto i
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn3400(m, aT)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fc = m.G1
	if fc == cF {
		bR = aT
		bS = cF
		goto i
	}
	goto bJ
bK:
	cG = 2
	m.StepsLeft = b - 1
	Fn3995(m, aU, cG)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		bR = aU
		bS = cG
		goto i
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ar = bO
	goto L
M:
	if ar != 0 {
		aH = c
		aI = x
		aJ = ar
		aK = J
		aL = E
		aM = y
		aN = h
		aO = e
		aP = f
		aQ = g
		goto h
	}
	if D&3 != 0 {
		aH = c
		aI = x
		aJ = ar
		aK = J
		aL = E
		aM = y
		aN = h
		aO = e
		aP = f
		aQ = g
		goto h
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	cJ = base.B2i32(cI&31 != 3)
	if cI&31 != 3 {
		aH = c
		aI = x
		aJ = cJ
		aK = J
		aL = E
		aM = y
		aN = h
		aO = e
		aP = f
		aQ = g
		goto h
	}
	bT = cJ
	goto N
O:
	cK = 0
	fv = m.G1
	if fv == 2 {
		goto bP
	}
	aV = D
	cM = cK
bQ:
	fC = m.G1
	if fC == 2 {
		goto bR
	}
	bU = cK
bS:
	fJ = m.G1
	if fJ == 0 {
		goto bT
	}
	as = cM
bU:
	fL = m.G1
	if as != 0 {
		goto bV
	}
	cN = 1
bW:
	if cN != 0 {
		goto bX
	}
	bW = as
bY:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(bU == 1) != 0 {
		goto bZ
	}
	cQ = aV
b0:
	fT = m.G1
	if fT == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cV = 1
	f3 = m.G1
	if f3 == cV {
		k = c
		l = x
		n = bT
		o = J
		p = E
		q = y
		r = h
		s = e
		t = f
		u = g
		v = cV
		goto a
	}
	aW = cU
	goto P
bP:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 8
	fz = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(cL)))
	fB = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	aV = fA
	cM = fB
	goto bQ
p:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cS
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aV
	*(*int32)(unsafe.Add(a, uint32(cT)+4)) = cR
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 8
	cU = 0
	goto o
bR:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	bU = fI
	goto bS
bT:
	fK = *(*int32)(unsafe.Add(a, _consts[52]))
	as = fK
	goto bU
bV:
	cN = fL
	goto bW
bX:
	fM = m.G1
	cO = 0
	if base.B2i32(fM == cO)|base.B2i32(bU == cO) != 0 {
		goto b2
	}
	bV = as
b3:
	fP = m.G1
	if fP == 0 {
		goto b4
	}
b5:
	bW = bV
	goto bY
b2:
	m.StepsLeft = b - 1
	fN = Fn7938(m, 16912363, 17)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		cR = as
		cS = 0
		goto p
	}
	bV = fN
	goto b3
b4:
	*(*int32)(unsafe.Add(a, _consts[52])) = bV
	goto b5
bZ:
	m.StepsLeft = b - 1
	fR = Fn8486(m, aV, bW)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fS = m.G1
	if fS == cP {
		cR = bW
		cS = cP
		goto p
	}
	cQ = fR
	goto b0
b1:
	cU = cQ
	goto o
Q:
	if aW != 2 {
		ef = c
		cl = x
		cm = aW
		cn = J
		co = E
		cp = y
		cq = h
		cr = e
		cs = f
		ct = g
		goto bi
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aX = base.B2i32(f5&1 == 0)
	goto R
S:
	if aX == 0 {
		goto b6
	}
	cW = aX
b7:
	b1 = cW
	G = E
	H = y
	A = c + 16
	goto j
b8:
	bY = bX
	goto T
b6:
	bX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bX != 0 {
		goto b8
	}
	cW = bX
	goto b7
U:
	bZ = 0
	f8 = m.G1
	if f8 == 2 {
		goto b9
	}
	cY = bZ
	cZ = bZ
ca:
	gf = m.G1
	if gf == 2 {
		goto cb
	}
	c0 = bZ
cc:
	gm = m.G1
	if gm == 0 {
		goto cd
	}
	aY = cY
	aZ = cZ
ce:
	gq = m.G1
	if gq == 0 {
		goto cf
	}
	a0 = aY
cg:
	gs = m.G1
	c3 = 0
	if base.B2i32(gs == c3)|base.B2i32(c0 == c3) != 0 {
		goto ch
	}
	c4 = a0
ci:
	b0 = c4
q:
	gv = m.G1
	if gv == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gF = m.G1
	if gF == 1 {
		k = c
		l = x
		n = bY
		o = J
		p = E
		q = y
		r = h
		s = e
		t = f
		u = g
		v = 2
		goto a
	}
	L = c6
	goto V
b9:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 8
	gc = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gc)))
	gd = *(*int32)(unsafe.Add(a, uint32(cX)))
	ge = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	cY = gd
	cZ = ge
	goto ca
ck:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = a0
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = aZ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 8
	c6 = 0
	goto r
cb:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	c0 = gl
	goto cc
cd:
	gn = m.G0
	c1 = gn - 16
	m.G0 = c1
	gp = *(*int32)(unsafe.Add(a, _consts[44]))
	aY = gp
	aZ = c1
	goto ce
cf:
	if aY == 0 {
		goto cl
	}
	gr = *(*int32)(unsafe.Add(a, _consts[45]))
	if gr == 0 {
		b0 = aY
		goto q
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = c2
	a0 = c2
	goto cg
cl:
	b0 = 18708096
	goto q
ch:
	m.StepsLeft = b - 1
	gt = Fn8864(m, a0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto ck
	}
	c4 = gt
	goto ci
cj:
	m.G0 = aZ + 16
	c6 = b0
	goto r
W:
	if L == 0 {
		goto s
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(L+72))))
	if gH != 0 {
		goto s
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(L+73))))
	if c7 == 0 {
		b1 = c7
		G = L
		H = y
		A = c + 16
		goto j
	}
s:
	c8 = 0
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a1 = base.B2i32(gI&1 == c8)
	Y = c8
	goto X
Y:
	if a1 != 0 {
		a5 = a1
		Z = Y
		a6 = L
		a7 = y
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	gK = base.B2i32(a2 == 0)
	if a2 == 0 {
		a5 = gK
		Z = Y
		a6 = L
		a7 = a2
		goto d
	}
	gL = *(*int32)(unsafe.Add(a, uint32(L)))
	a3 = gL
	at = K + 4
	au = a2
	goto Z
aa:
	m.StepsLeft = b - 1
	gN = Fn7463(m, au, a3, at)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		k = c
		l = x
		n = a3
		o = Y
		p = at
		q = au
		r = h
		s = e
		t = f
		u = g
		v = 3
		goto a
	}
	a4 = gN
	goto ab
ac:
	c9 = base.B2i32(a4 == 0)
	if a4 == 0 {
		a5 = c9
		Z = Y
		a6 = at
		a7 = au
		goto d
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	da = c9
	db = gQ
	goto ad
ae:
	de = a5
	df = Z
	goto ah
af:
	dd = Z
	goto ag
ai:
	gT = *(*int32)(unsafe.Add(a, uint32(A+44)))
	I = gT
	goto aj
ak:
	b2 = 1
	m.StepsLeft = b - 1
	gV = Fn3430(m, c, I, D, b2, b2, x)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == b2 {
		k = c
		l = x
		n = I
		o = A
		p = G
		q = H
		r = h
		s = e
		t = f
		u = g
		v = 4
		goto a
	}
	a8 = gV
	goto al
am:
	if a8 < 0 {
		eg = c
		eh = a8
		ei = I
		ej = A
		ek = G
		el = H
		em = h
		en = e
		eo = f
		ep = g
		goto bo
	}
	V = base.B2i32(c == 0)
	goto an
ao:
	if V != 0 {
		ah = c
		ai = V
		aj = I
		ak = A
		al = G
		am = H
		an = h
		ao = e
		ap = f
		aq = g
		goto b
	}
	if c&3 != 0 {
		ah = c
		ai = V
		aj = I
		ak = A
		al = G
		am = H
		an = h
		ao = e
		ap = f
		aq = g
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if gZ&31 != 3 {
		ah = c
		ai = V
		aj = I
		ak = A
		al = G
		am = H
		an = h
		ao = e
		ap = f
		aq = g
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+56)))
	switch Q {
	case 0, 6:
		ah = Q
		ai = V
		aj = I
		ak = A
		al = G
		am = H
		an = h
		ao = e
		ap = f
		aq = g
		goto b
	default:
	}
	dg = Q + 12
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if g0&4 != 0 {
		goto cm
	}
	b3 = dg
cn:
	dh = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	di = base.B2i32(dh == 0)
	if dh == 0 {
		ah = Q
		ai = di
		aj = I
		ak = A
		al = G
		am = H
		an = b3
		ao = e
		ap = f
		aq = g
		goto b
	}
	dj = Q
	dk = di
	R = b3
	dl = 0
	S = Q + 4
	goto ap
cm:
	g1 = *(*int32)(unsafe.Add(a, uint32(dg)))
	b3 = g1
	goto cn
ar:
	do = *(*int32)(unsafe.Add(a, uint32(R+N<<2)))
	be = base.B2i32(do == 0)
	d = do
	goto as
at:
	if be != 0 {
		bL = be
		aC = a9
		aD = ba
		aE = bb
		aF = bc
		aG = bd
		goto g
	}
	av = 0
	g4 = m.G0
	b4 = g4 - 16
	m.G0 = b4
	if d == av {
		W = av
		goto c
	}
	if d&3 != 0 {
		W = av
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
	if dp == 0 {
		goto co
	}
	bf = dp
cp:
	if bf != 0 {
		goto cq
	}
cr:
	b6 = bf
t:
	m.StepsLeft = b - 1
	g7 = Fn4447(m, b6)
	a = m.M
	b = m.StepsLeft
	bg = g7
cs:
	bh = 0
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if g9 == bh {
		goto u
	}
	ha = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha+36)))
	if hb == bg {
		goto u
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(bg+16))))
	if hc&128 == 0 {
		W = bh
		goto c
	}
u:
	hd = *(*int32)(unsafe.Add(a, uint32(bg+1340)))
	if hd == 0 {
		W = bh
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bi+28))))
	if he&1 == 0 {
		W = bh
		goto c
	}
	jq = *(*int64)(unsafe.Add(a, uint32(bi+8)))
	hf = *(*int32)(unsafe.Add(a, uint32(bi+4)))
	dr = base.I32_wrap_i64(int64(uint64(jq*base.I64_extend_i32_u(d-hf)) >> 48))
	hg = *(*int32)(unsafe.Add(a, uint32(bi+int32(uint32(dr)>>3)&8188+316)))
	W = int32(uint32(hg^-1)>>(uint(dr)%32)) & 1
c:
	m.G0 = b4 + 16
	if W != 0 {
		bL = W
		aC = a9
		aD = ba
		aE = bb
		aF = bc
		aG = bd
		goto g
	}
	ds = d
	dt = 1
	goto au
ct:
	g8 = *(*int32)(unsafe.Add(a, uint32(bf+328)))
	bg = g8
	goto cs
co:
	b5 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b4)+12)) = b5
	if b5 == 0 {
		b6 = av
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b5+28)))
	if dq == 0 {
		b6 = av
		goto t
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(dq+12)))
	bf = g5
	goto cp
cq:
	g6 = *(*int32)(unsafe.Add(a, _consts[55]))
	if g6 == 0 {
		goto ct
	}
	goto cr
aw:
	if j&3 != 0 {
		b8 = aw
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(j)))
	if hi&31 != 28 {
		b8 = aw
		goto v
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if hj != D {
		goto cu
	}
	dv = 0
cv:
	b8 = dv
v:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bk = base.B2i32(hk&1 == 0)
	B = b8
	goto ax
cu:
	dv = aw
	goto cv
ay:
	if bk == 0 {
		goto cw
	}
	dw = bk
	dx = b7
cx:
	X = dw
	ad = bj
	T = dx
	U = ax
	bv = j + 16
	goto k
cy:
	cb = ca
	aa = b9
	goto az
cw:
	b9 = j + 96
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if ca != 0 {
		goto cy
	}
	dw = ca
	dx = b9
	goto cx
aA:
	cc = 0
	hn = m.G1
	if hn == 2 {
		goto cz
	}
	dz = cc
	dA = cc
cA:
	hu = m.G1
	if hu == 2 {
		goto cB
	}
	dB = cc
cC:
	hB = m.G1
	if hB == 0 {
		goto cD
	}
	bl = dz
	bm = dA
cE:
	hE = m.G1
	if hE == 0 {
		goto cF
	}
	bn = bl
cG:
	hG = m.G1
	dE = 0
	if base.B2i32(hG == dE)|base.B2i32(dB == dE) != 0 {
		goto cH
	}
	dF = bn
cI:
	cd = dF
w:
	hJ = m.G1
	if hJ == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hT = m.G1
	if hT == 1 {
		k = j
		l = cb
		n = d
		o = bj
		p = aa
		q = B
		r = R
		s = N
		t = ax
		u = S
		v = 5
		goto a
	}
	O = dH
	goto aB
cz:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 8
	hr = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(dy)))
	ht = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	dz = hs
	dA = ht
	goto cA
cK:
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
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bm
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 8
	dH = 0
	goto x
cB:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	dB = hA
	goto cC
cD:
	hC = m.G0
	dC = hC - 16
	m.G0 = dC
	hD = *(*int32)(unsafe.Add(a, _consts[44]))
	bl = hD
	bm = dC
	goto cE
cF:
	if bl == 0 {
		goto cL
	}
	hF = *(*int32)(unsafe.Add(a, _consts[45]))
	if hF == 0 {
		cd = bl
		goto w
	}
	dD = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = dD
	bn = dD
	goto cG
cL:
	cd = 18708096
	goto w
cH:
	m.StepsLeft = b - 1
	hH = Fn8864(m, bn)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto cK
	}
	dF = hH
	goto cI
cJ:
	m.G0 = bm + 16
	dH = cd
	goto x
aC:
	if O == 0 {
		goto y
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(O+72))))
	if hV != 0 {
		goto y
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(O+73))))
	if dI == 0 {
		X = dI
		ad = O
		T = aa
		U = ax
		bv = j + 16
		goto k
	}
y:
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	dJ = 0
	ab = dJ
	bo = base.B2i32(hW&1 == dJ)
	goto aD
aE:
	if bo != 0 {
		ac = ab
		bs = O
		bt = aa
		bu = bo
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aa)))
	hY = base.B2i32(bp == 0)
	if bp == 0 {
		ac = ab
		bs = O
		bt = bp
		bu = hY
		goto e
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(O)))
	bq = hZ
	ay = bp
	az = K + 8
	goto aF
aG:
	m.StepsLeft = b - 1
	h1 = Fn7463(m, ay, bq, az)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		k = j
		l = ab
		n = d
		o = bq
		p = ay
		q = B
		r = R
		s = N
		t = az
		u = S
		v = 6
		goto a
	}
	br = h1
	goto aH
aI:
	dK = base.B2i32(br == 0)
	if br == 0 {
		ac = ab
		bs = dK
		bt = ay
		bu = az
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dL = h4
	dM = dK
	goto aJ
aK:
	dN = ac
	goto aL
aM:
	dO = j
	goto aN
aO:
	ce = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	if ce != 0 {
		j = ce
		du = X
		bj = ad
		b7 = T
		aw = B
		ax = U
		goto av
	}
	dP = ce
	goto aP
aQ:
	h8 = base.B2i32(B == 0)
	if B == 0 {
		bL = h8
		aC = X
		aD = ad
		aE = T
		aF = B
		aG = U
		goto g
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	cf = base.B2i32(h9&1 == 0)
	goto aR
aS:
	if cf == 0 {
		goto cM
	}
	dR = ad
cN:
	bG = X
	bH = dR
	bI = T
	bJ = d + 16
	goto l
cO:
	ch = dQ
	ae = cg
	goto aT
cM:
	cg = d + 96
	dQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dQ != 0 {
		goto cO
	}
	dR = cg
	goto cN
aU:
	ci = 0
	ic = m.G1
	if ic == 2 {
		goto cP
	}
	dT = ci
	dU = ci
cQ:
	ik = m.G1
	if ik == 2 {
		goto cR
	}
	dV = ci
cS:
	ir = m.G1
	if ir == 0 {
		goto cT
	}
	bw = dT
	bx = dU
cU:
	iu = m.G1
	if iu == 0 {
		goto cV
	}
	by = bw
cW:
	iw = m.G1
	dY = 0
	if base.B2i32(iw == dY)|base.B2i32(dV == dY) != 0 {
		goto cX
	}
	dZ = by
cY:
	cj = dZ
z:
	iz = m.G1
	if iz == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iJ = m.G1
	if iJ == 1 {
		k = ch
		l = X
		n = d
		o = ae
		p = T
		q = B
		r = R
		s = N
		t = U
		u = S
		v = 7
		goto a
	}
	P = d1
	goto aV
cP:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 8
	ih = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(dS)))
	ij = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	dT = ii
	dU = ij
	goto cQ
c0:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = 0
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = by
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = bx
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 8
	d1 = 0
	goto A
cR:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	dV = iq
	goto cS
cT:
	is = m.G0
	dW = is - 16
	m.G0 = dW
	it = *(*int32)(unsafe.Add(a, _consts[44]))
	bw = it
	bx = dW
	goto cU
cV:
	if bw == 0 {
		goto c1
	}
	iv = *(*int32)(unsafe.Add(a, _consts[45]))
	if iv == 0 {
		cj = bw
		goto z
	}
	dX = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = dX
	by = dX
	goto cW
c1:
	cj = 18708096
	goto z
cX:
	m.StepsLeft = b - 1
	ix = Fn8864(m, by)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto c0
	}
	dZ = ix
	goto cY
cZ:
	m.G0 = bx + 16
	d1 = cj
	goto A
aW:
	if P == 0 {
		goto B
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(P+72))))
	if iL != 0 {
		goto B
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(P+73))))
	if iM == 0 {
		bG = P
		bH = ae
		bI = T
		bJ = d + 16
		goto l
	}
B:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	d2 = 0
	af = d2
	bz = base.B2i32(iN&1 == d2)
	goto aX
aY:
	if bz != 0 {
		ag = af
		bD = P
		bE = ae
		bF = bz
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ae)))
	iP = base.B2i32(bA == 0)
	if bA == 0 {
		ag = af
		bD = P
		bE = bA
		bF = iP
		goto f
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(P)))
	bB = iQ
	aA = bA
	aB = K + 12
	goto aZ
a0:
	m.StepsLeft = b - 1
	iS = Fn7463(m, aA, bB, aB)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		k = af
		l = bB
		n = d
		o = aA
		p = aB
		q = B
		r = R
		s = N
		t = U
		u = S
		v = 8
		goto a
	}
	bC = iS
	goto a1
a2:
	d3 = base.B2i32(bC == 0)
	if bC == 0 {
		ag = af
		bD = d3
		bE = aA
		bF = aB
		goto f
	}
	iV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d4 = iV
	d5 = d3
	goto a3
a4:
	d8 = bD
	d9 = ag
	goto a7
a5:
	d7 = ag
	goto a6
a8:
	iY = *(*int32)(unsafe.Add(a, uint32(bJ+44)))
	bK = iY
	goto a9
ba:
	ck = 1
	m.StepsLeft = b - 1
	i0 = Fn3430(m, d, bK, D, ck, ck, 0)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == ck {
		k = bK
		l = bG
		n = d
		o = bH
		p = bI
		q = B
		r = R
		s = N
		t = U
		u = S
		v = 9
		goto a
	}
	ea = i0
	goto bb
bc:
	bM = N + 1
	eb = *(*int32)(unsafe.Add(a, uint32(S)))
	ec = base.B2i32(uint32(bM) < uint32(eb))
	if uint32(bM) < uint32(eb) {
		dm = ec
		a9 = aC
		dn = d
		ba = aD
		bb = aE
		bc = aF
		N = bM
		bd = aG
		goto aq
	}
	ed = ec
	ee = bM
	goto bd
be:
	m.G0 = K + 16
	m.StepsLeft = b
	return
bf:
	m.StepsLeft = b - 1
	Fn3995(m, D, 3)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		k = aH
		l = aI
		n = aJ
		o = aK
		p = aL
		q = aM
		r = aN
		s = aO
		t = aP
		u = aQ
		v = 10
		goto a
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	i8 = *(*int32)(unsafe.Add(a, _consts[22]))
	bN = i8
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn3992(m, bN, 16896247, 0)
	a = m.M
	b = m.StepsLeft
	ja = m.G1
	if ja == 1 {
		k = bN
		l = cl
		n = cm
		o = cn
		p = co
		q = cp
		r = cq
		s = cr
		t = cs
		u = ct
		v = 11
		goto a
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	jd = *(*int32)(unsafe.Add(a, _consts[22]))
	cu = jd
	goto bq
br:
	m.StepsLeft = b - 1
	Fn3992(m, cu, 16897452, 0)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		k = cu
		l = eh
		n = ei
		o = ej
		p = ek
		q = el
		r = em
		s = en
		t = eo
		u = ep
		v = 12
		goto a
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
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
	a1 = base.B2i32(a0 != 18089912)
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
	ck = base.B2i32(aC == 18089912)
	if aC == 18089912 {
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
	ea = *(*int32)(unsafe.Add(a, _consts[56]))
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
	aV = 18089976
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
	cr = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = cr
	ev = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev+12)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+328)))
	bw = ex
	bx = bv
	goto a1
a2:
	m.StepsLeft = b - 1
	ez = Fn4473(m, bw, bt, bu, aV)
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
	cx = base.B2i32(aF == 18089976)
	if aF == 18089976 {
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
	Fn4018(m, aW, 18089976)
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
	cO = base.B2i32(aI == 18089912)
	if aI == 18089912 {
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
	Fn4018(m, ah, 18089912)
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
	Fn4466(m, c, aK)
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
	Fn4466(m, c, aj)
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
	Fn4019(m, aL, 16890445)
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
	Fn8497(m, bl)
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
	fX = Fn8500(m, bl, b0, b1)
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
	Fn8497(m, bm)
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
	gu = Fn8500(m, bm, b5, bn)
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
	gJ = Fn4026(m, ab)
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
	Fn8497(m, bo)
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
	g4 = Fn8500(m, bo, ca, bp)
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
func Fn4825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, dg, dh, di, dj, dk, E, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, dx, ad, Q, N, w, x, bV, F, bW, B, y, ae, S int32
	var z, dy, dz, dA, dB, dC, dD, dE, g, dF, dG, bX, G, L, dH, aI int32
	var dI, dJ, aJ, dK, bY, dL, dM, bl, dN, dO, bZ, bm, b0, dP, dQ, b1 int32
	var b2, aK, dR, dS, b3, bn, b4, dT, dU, b5, b6, dV, bo, b7, dW, b8 int32
	var dX, dY, aL, b9, ca, dZ, cb, af, aM, d0, aN, d1, d2, d3, d4, d5 int32
	var T, d6, d7, d8, d9, ea, eb, aO, bp, bq, br, bs, cc, ec, ed, ee int32
	var ef, eg, eh, ei, cd, ej, ek, bt, el, ce, em, en, cf, eo, ep, eq int32
	var er, es, et, eu, U, ev, ew, ex, cg, ch, ey, bu, ez, aP, bv, bw int32
	var bx, eA, ci, eB, eC, ag, V, c, d, e, eD, aQ, aR, aS, eE, cj int32
	var eF, eG, eH, eI, ck, R, eJ, aT, eK, aU, cl, ah, cm, cn, aV, W int32
	var aW, eL, ai, eM, eN, eO, eP, eQ, X, eR, eS, eT, eU, eV, eW, Y int32
	var aX, aY, co, cp, cq, eX, eY, eZ, e0, e1, e2, e3, by, e4, e5, aZ int32
	var cr, cs, e6, e7, e8, a0, aj, bz, e9, ct, cu, fa, fb, O, fc, fd int32
	var cv, Z, bA, a1, bB, fe, cw, cx, cy, cz, ff, cA, cB, cC, cD, cE int32
	var fg, cF, fh, fi, cG, cH, cI, cJ, cK, fj, fk, fl, fm, fn, fo, aa int32
	var fp, fq, fr, cL, fs, f, ft, a2, fu, fv, cM, a3, a4, fw, fx, fy int32
	var cN, fz, fA, cO, cP, cQ, a5, fB, cR, cS, fC, cT, ak, a6, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, a7, fL, fM, fN, fO, fP, fQ, fR, fS, cU int32
	var cV, fT, fU, cW, fV, fW, fX, fY, fZ, f0, cX, f1, f2, f3, f4, f5 int32
	var cY, f6, h, f7, f8, f9, cZ, c0, C, c1, H, c2, D, ab, a8, A int32
	var ga, bC, c3, gb, gc, gd, c4, c5, al, a9, ge, am, gf, gg, gh, bD int32
	var gi, bE, c6, bF, c7, c8, c9, ba, bG, gj, gk, gl, da, K, bH, gm int32
	var gn, gp, gq, db, gr, bb, P, gs, gt, gu, bc, gv, bI, bd, gw, dc int32
	var gx, gy, gz, be, gA, gB, gC, dd, an, gD, gE, gF, bf, gG, gH, gI int32
	var bJ, gJ, bg, bh, bi, gK, gL, gM, de, gN, gO, df, ao, ap, aq, ar int32
	var as, at, au, av, aw, gP, bj, gQ, gR, bK, bL, bk, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, gS, ax, ay, ac, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, gT, gU, gV, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, gW, gX, gY, gZ, g0, g1, I, g2, g3, g4 int32
	J = 0
	dg = m.G1
	if dg == 2 {
		goto n
	}
	ad = l0
	Q = l1
	N = l2
	w = J
	x = J
	bV = J
	F = J
	bW = J
	B = J
	y = J
	ae = J
	S = J
	z = J
o:
	dy = m.G1
	if dy == 2 {
		goto p
	}
	g = J
q:
	dF = m.G1
	if dF == 0 {
		goto r
	}
	G = bV
	L = bW
s:
	dH = m.G1
	if dH == 0 {
		goto t
	}
	aI = ad
u:
	dI = m.G1
	if dI == 0 {
		goto v
	}
	aJ = aI
w:
	dK = m.G1
	bY = 0
	if base.B2i32(dK == bY)|base.B2i32(g == bY) != 0 {
		goto x
	}
	bl = ae
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
	b2 = aJ
	aK = bl
A:
	dR = m.G1
	if dR == 0 {
		goto B
	}
	af = b2
	aM = Q
C:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	bu = N
E:
	ez = m.G1
	if ez == 0 {
		bK = af
		bL = aM
		bk = bu
		bM = w
		bN = x
		bO = G
		bP = F
		bQ = B
		bR = y
		bS = aK
		bT = S
		bU = z
		goto d
	}
	aP = af
	bv = aM
	bw = bu
	bx = aK
F:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
H:
	eC = m.G1
	if eC == 0 {
		goto I
	}
	ag = aP
	V = bv
	c = bw
	d = bx
	e = S
e:
	eD = m.G1
	if eD == 0 {
		goto J
	}
	aR = ag
	aS = V
K:
	eE = m.G1
	if aS != 0 {
		goto L
	}
	cj = 1
M:
	if cj != 0 {
		goto N
	}
	R = aR
O:
	eJ = m.G1
	if eJ != 0 {
		goto P
	}
	aT = R & 32768
Q:
	eK = m.G1
	if eK == 0 {
		goto R
	}
	aV = R
	W = aT
	aW = G
S:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	f = F
U:
	ft = m.G1
	if ft == 0 {
		goto V
	}
	a2 = aV
W:
	fu = m.G1
	if fu == 0 {
		goto X
	}
	a3 = a2
	a4 = aW
Y:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 5) != 0 {
		goto Z
	}
	cN = a3
aa:
	fz = m.G1
	if fz == 0 {
		goto ab
	}
	cP = cN
ac:
	cQ = cP
	a5 = a4
ad:
	fB = m.G1
	if fB == 0 {
		goto ae
	}
	ak = cQ
	a6 = W
af:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 6) != 0 {
		goto ag
	}
	h = B
ah:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
aj:
	f9 = m.G1
	if f9 == 0 {
		goto ak
	}
	c0 = a6
	C = a5
	c1 = y
	H = z
al:
	c2 = ak
	D = c0
	ab = w
	a8 = x
	A = c1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = m.G1
	if ga == 0 {
		goto an
	}
	al = c2
	a9 = a8
ao:
	ge = m.G1
	if ge == 0 {
		goto ap
	}
	am = a9
aq:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
	bD = al
as:
	gi = m.G1
	if gi == 0 {
		goto at
	}
	c8 = bD
	c9 = am
au:
	ba = c8
	bG = c9
av:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 9) != 0 {
		goto aw
	}
	da = ba
ax:
	K = da
	bH = bG
f:
	gm = m.G1
	if gm == 0 {
		goto ay
	}
	bb = ab
	P = bH
az:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 10) != 0 {
		goto aA
	}
	bc = bb
aB:
	gv = m.G1
	if gv == 0 {
		goto aC
	}
	bd = bc
aD:
	gw = m.G1
	if bd != 0 {
		goto aE
	}
	dc = 1
aF:
	if dc != 0 {
		goto aG
	}
aH:
	gz = m.G1
	if gz != 0 {
		goto aI
	}
	be = L + 8
aJ:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 12) != 0 {
		goto aK
	}
	dd = be
aL:
	an = dd
aM:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 13) != 0 {
		goto aN
	}
	bf = P
aO:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(g == 14) != 0 {
		goto aP
	}
	bJ = K
aQ:
	gJ = m.G1
	if gJ == 0 {
		goto aR
	}
	bg = bJ
	bh = an
	bi = bf
g:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(g == 15) != 0 {
		goto aS
	}
	de = bg
aT:
	gN = m.G1
	if gN == 0 {
		goto aU
	}
	df = de
aV:
	ao = df
	ap = D
	aq = bh
	ar = bi
	as = C
	at = f
	au = h
	av = A
	aw = H
h:
	gP = m.G1
	if gP == 0 {
		goto aW
	}
	bj = ao
aX:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 16) != 0 {
		goto aY
	}
aZ:
	bK = bj
	bL = ap
	bk = c
	bM = aq
	bN = ar
	bO = as
	bP = at
	bQ = au
	bR = av
	bS = d
	bT = e
	bU = aw
d:
	gS = m.G1
	if gS == 0 {
		goto a0
	}
	ax = bK
	ay = bL
	ac = bk
	az = bM
	aA = bN
	aB = bO
	aC = bP
	aD = bQ
	aE = bR
	aF = bS
	aG = bT
	aH = bU
b:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(g == 17) != 0 {
		goto a1
	}
a2:
	gV = m.G1
	if gV == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 52
	dk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+12))
	do = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dr = *(*int32)(unsafe.Add(a, uint32(E)+28))
	ds = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dt = *(*int32)(unsafe.Add(a, uint32(E)+36))
	du = *(*int32)(unsafe.Add(a, uint32(E)+40))
	dv = *(*int32)(unsafe.Add(a, uint32(E)+44))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+48))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dl
	Q = dx
	N = dm
	w = do
	x = dn
	bV = dp
	F = dr
	bW = dq
	B = ds
	y = dt
	ae = du
	S = dv
	z = dw
	goto o
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = v
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(g1)))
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
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 52
	m.StepsLeft = b
	return 0
p:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	g = dE
	goto q
r:
	dG = m.G0
	bX = dG - 16
	m.G0 = bX
	G = base.B2i32(2 <= uint32(ad))
	L = bX
	goto s
t:
	if G != 0 {
		aP = ad
		bv = Q
		bw = N
		bx = ae
		goto F
	}
	aI = base.B2i32(ad == 0)
	goto u
v:
	if aI != 0 {
		b2 = aI
		aK = ae
		goto A
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aJ = dJ
	goto w
x:
	m.StepsLeft = b - 1
	dL = Fn6093(m, aJ, 8, 16857536, 3409)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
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
	bl = dL
	goto y
z:
	dO = m.G0
	bZ = 16
	bm = dO - bZ
	m.G0 = bm
	b0 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = b0
	dP = *(*int32)(unsafe.Add(a, uint32(b0+8)))
	m.StepsLeft = b - 1
	dQ = Fn8587(m, dP)
	a = m.M
	b = m.StepsLeft
	m.G0 = bm + bZ
	b1 = base.B2i32(dQ != 0)
	ag = b1
	V = Q
	c = N
	d = bl
	e = base.B2i32(b1 == 0)
	goto e
B:
	dS = m.G0
	b3 = 16
	bn = dS - b3
	m.G0 = bn
	b4 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b4
	dT = *(*int32)(unsafe.Add(a, uint32(b4+8)))
	m.StepsLeft = b - 1
	dU = Fn8587(m, dT)
	a = m.M
	b = m.StepsLeft
	m.G0 = bn + b3
	b5 = 0
	b6 = base.B2i32(base.B2i32(dU != 0) == b5)
	if b6 == b5 {
		goto a4
	}
	dV = m.G0
	bo = dV - 16
	m.G0 = bo
	b7 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = b7
	dW = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	m.StepsLeft = b - 1
	b8 = Fn8604(m, dW)
	a = m.M
	b = m.StepsLeft
	if b8 != 0 {
		goto a5
	}
	aL = 0
a6:
	m.G0 = bo + 16
	b9 = 0
	ca = base.B2i32(aL&1 == b9)
	if ca == b9 {
		goto a7
	}
	m.StepsLeft = b - 1
	dZ = Fn7944(m, aL)
	a = m.M
	b = m.StepsLeft
	cb = dZ
a8:
	af = cb
	aM = ca
	goto C
a4:
	ag = b6
	V = Q
	c = N
	d = 0
	e = 1
	goto e
a5:
	dX = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX+32)))
	aL = dY
	goto a6
a7:
	cb = aL<<8 | 14
	goto a8
D:
	aN = 0
	d1 = m.G1
	if d1 == 2 {
		goto a9
	}
	aO = N
	bp = af
	bq = aN
	br = aN
	bs = 2621
	cc = aN
ba:
	ec = m.G1
	if ec == 2 {
		goto bb
	}
	cd = aN
bc:
	ej = m.G1
	if ej == 0 {
		goto bd
	}
	bt = cc
be:
	el = m.G1
	ce = 0
	if base.B2i32(el == ce)|base.B2i32(cd == ce) != 0 {
		goto bf
	}
	cf = aO
bg:
	eo = m.G1
	if eo == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = 1
	ey = m.G1
	if ey == ch {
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
		v = ch
		goto a
	}
	bu = cg
	goto E
a9:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 24
	d5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(T)))
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(T)+20))
	aO = d6
	bp = d7
	bq = d8
	br = d9
	bs = ea
	cc = eb
	goto ba
bi:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aO
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = bt
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	cg = 0
	goto i
bb:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	cd = ei
	goto bc
bd:
	m.StepsLeft = b - 1
	ek = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	bt = ek
	goto be
bf:
	m.StepsLeft = b - 1
	em = Fn3842(m, aO, bp, bq, br, bs, bt)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto bi
	}
	cf = em
	goto bg
bh:
	cg = cf
	goto i
G:
	ci = 1
	m.StepsLeft = b - 1
	Fn8600(m, aP, 0, ci)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == ci {
		i = aP
		j = bv
		k = bw
		l = w
		n = x
		o = G
		p = F
		q = B
		r = y
		s = bx
		t = S
		u = z
		v = 2
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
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
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&2048 != 0 {
		ax = aQ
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
	aR = aQ
	aS = base.B2i32(aQ&16415 != 16389)
	goto K
L:
	cj = eE
	goto M
N:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 3) != 0 {
		goto bj
	}
bk:
	eH = m.G1
	if eH != 0 {
		goto bl
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = eI
bm:
	R = ck
	goto O
bj:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = aR
		j = aS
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
	goto bk
bl:
	ck = aR
	goto bm
P:
	aT = aS
	goto Q
R:
	if aT == 0 {
		goto bn
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cl = base.B2i32(aU == 0)
	if aU == 0 {
		ao = R
		ap = aU
		aq = w
		ar = x
		as = cl
		at = F
		au = B
		av = y
		aw = z
		goto h
	}
	ah = aU
	cm = cl
bo:
	if 4 < uint32(ah) {
		goto j
	}
	if uint32(ah) <= 2 {
		goto j
	}
	cn = ah<<3 + 20
bp:
	aV = cn
	W = ah
	aW = cm
	goto S
bn:
	if R&983040 == 0 {
		ao = R
		ap = aT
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
	cm = G
	goto bo
j:
	cn = 40
	goto bp
T:
	ai = 0
	eM = m.G1
	if eM == 2 {
		goto bq
	}
	Y = ai
	aX = 8
	aY = aV
	co = ai
	cp = ai
	cq = ai
br:
	eX = m.G1
	if eX == 2 {
		goto bs
	}
	by = ai
bt:
	e4 = m.G1
	if e4 == 0 {
		goto bu
	}
	a0 = co
	aj = cp
	bz = cq
bv:
	e9 = m.G1
	ct = 0
	if base.B2i32(e9 == ct)|base.B2i32(by == ct) != 0 {
		goto bw
	}
	O = aY
bx:
	fc = m.G1
	fd = m.G1
	if fd != 0 {
		goto by
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if O&3 != 0 {
		bA = Y
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if Z&31 != 26 {
		bA = Z
		goto c
	}
	if Z&127002 == 53274 {
		bA = Z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z & -131078
	cx = Z
	cy = cv
	cz = aj
bz:
	ff = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	cA = cx
	cB = cy
	cC = cz
	cD = base.B2i32(ff&64 == 0)
bA:
	if cD != 0 {
		goto bB
	}
	cE = 1
bC:
	if cE != 0 {
		goto bD
	}
bE:
	fi = m.G1
	if fi == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fs = m.G1
	if fs == 1 {
		i = aV
		j = W
		k = c
		l = w
		n = x
		o = aW
		p = F
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 4
		goto a
	}
	f = cL
	goto U
bq:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 24
	eQ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(X)))
	eS = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(X)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(X)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Y = eR
	aX = eW
	aY = eS
	co = eT
	cp = eU
	cq = eV
	goto br
l:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cK
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = cG
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = bz
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 24
	cL = 0
	goto k
bs:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	by = e3
	goto bt
bu:
	e5 = m.G0
	aZ = e5 - 16
	m.G0 = aZ
	cr = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cr
	cs = 12
	e6 = *(*int32)(unsafe.Add(a, uint32(cr+28)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6+cs)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7+328)))
	a0 = aZ
	aj = e8
	bz = aZ + cs
	goto bv
bw:
	cu = 1
	m.StepsLeft = b - 1
	fa = Fn4459(m, aj, Y, aX, cu, aY, bz)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == cu {
		cG = Y
		cH = aX
		cI = aY
		cJ = aj
		cK = 0
		goto l
	}
	O = fa
	goto bx
by:
	cA = Y
	cB = aX
	cC = aj
	cD = Y
	goto bA
c:
	a1 = int32(uint32(cv-12) >> 2)
	bB = 127
	fe = base.B2i32(uint32(a1) < uint32(bB))
	if uint32(a1) < uint32(bB) {
		goto bG
	}
	cw = bB
bH:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = cw<<19 | 1610612736
	cx = bA
	cy = a1
	cz = fe
	goto bz
bG:
	cw = a1
	goto bH
bB:
	cE = fc
	goto bC
bD:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(by == 1) != 0 {
		goto bI
	}
bJ:
	goto bE
bI:
	m.StepsLeft = b - 1
	Fn4460(m, O)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fh = m.G1
	if fh == cF {
		cG = cA
		cH = cB
		cI = O
		cJ = cC
		cK = cF
		goto l
	}
	goto bJ
bF:
	m.G0 = a0 + 16
	cL = O
	goto k
V:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	a2 = base.B2i32(uint32(W) < 5)
	goto W
X:
	if a2 != 0 {
		cQ = a2
		a5 = aW
		goto ad
	}
	fv = *(*int32)(unsafe.Add(a, uint32(f)))
	if fv&16777216 != 0 {
		goto bK
	}
	cM = 17967648
bL:
	a3 = f + 16
	a4 = cM
	goto Y
bK:
	cM = 17967536
	goto bL
Z:
	m.StepsLeft = b - 1
	fx = Fn7449(m, a3, a4, W)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		i = a3
		j = W
		k = c
		l = w
		n = x
		o = a4
		p = f
		q = B
		r = y
		s = d
		t = e
		u = z
		v = 5
		goto a
	}
	cN = fx
	goto aa
ab:
	fA = *(*int32)(unsafe.Add(a, uint32(f)))
	cO = fA | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	cP = cO
	goto ac
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = cR & 32768
	if cS == 0 {
		goto bM
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	cT = fC
bN:
	ak = cT << 1
	a6 = cS
	goto af
bM:
	cT = int32(uint32(cR)>>16) & 15
	goto bN
ag:
	fE = m.G1
	if fE == 2 {
		goto bO
	}
	a7 = ak
bP:
	fL = m.G1
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	cU = 0
bR:
	if base.B2i32(fL == 0)|base.B2i32(cU == 0) != 0 {
		goto bS
	}
	cW = a7
bT:
	fV = m.G1
	if fV == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f6 = m.G1
	if f6 == 1 {
		i = ak
		j = a6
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
		v = 6
		goto a
	}
	h = cY
	goto ah
bO:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	a7 = fK
	goto bP
bV:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cV
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cX
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = a7
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + cX
	cY = 0
	goto m
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	cU = fS
	goto bR
bS:
	cV = 0
	m.StepsLeft = b - 1
	fT = Fn3062(m, cV, a7)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		goto bV
	}
	cW = fT
	goto bT
bU:
	cY = cW
	goto m
ai:
	m.StepsLeft = b - 1
	Fn4733(m, c, 2753, h)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		i = ak
		j = a6
		k = c
		l = w
		n = x
		o = a5
		p = f
		q = h
		r = y
		s = d
		t = e
		u = z
		v = 7
		goto a
	}
	goto aj
ak:
	cZ = 0
	c0 = cZ
	C = h + 12
	c1 = cZ
	H = h + 20
	goto al
an:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if bC&8192 == 0 {
		goto bW
	}
	gd = base.B2i32(int32(uint32(bC)>>15)&127 <= A)
	if int32(uint32(bC)>>15)&127 <= A {
		bg = gd
		bh = ab
		bi = a8
		goto g
	}
	c4 = C
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+D)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c5
	al = c5
	a9 = base.B2i32(d == 0)
	goto ao
bW:
	c3 = *(*int32)(unsafe.Add(a, uint32(C)))
	gb = base.B2i32(c3 <= A)
	if c3 <= A {
		bg = gb
		bh = ab
		bi = a8
		goto g
	}
	gc = *(*int32)(unsafe.Add(a, uint32(H)))
	c4 = gc
	goto bX
ap:
	if a9 != 0 {
		ba = al
		bG = a9
		goto av
	}
	am = L + 12
	goto aq
ar:
	m.StepsLeft = b - 1
	gg = Fn4758(m, d, al, am)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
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
	bD = gg
	goto as
at:
	if bD != 0 {
		goto bY
	}
	bF = am
bZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if e != 0 {
		K = c7
		bH = bF
		goto f
	}
	c8 = c7
	c9 = bF
	goto au
bY:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	c6 = base.B2i32(bE != 10)
	if bE != 10 {
		K = bE
		bH = c6
		goto f
	}
	bF = c6
	goto bZ
aw:
	m.StepsLeft = b - 1
	gk = Fn8776(m, ba)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		i = ba
		j = D
		k = c
		l = ab
		n = bG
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
	da = gk
	goto ax
ay:
	gn = *(*int32)(unsafe.Add(a, uint32(L)+8))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if gp&32 != 0 {
		goto b0
	}
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	db = gq
b1:
	gr = *(*int32)(unsafe.Add(a, uint32(db+D+4)))
	bb = gn
	P = gr
	goto az
b0:
	db = C
	goto b1
aA:
	m.StepsLeft = b - 1
	gt = Fn4758(m, f, bb, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		i = K
		j = D
		k = c
		l = bb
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
	bc = gt
	goto aB
aC:
	if bc != 0 {
		an = bc
		goto aM
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI&2048 != 0 {
		ax = K
		ay = D
		ac = c
		az = bI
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
	bd = base.B2i32(bI&16415 != 16389)
	goto aD
aE:
	dc = gw
	goto aF
aG:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(g == 11) != 0 {
		goto b2
	}
b3:
	goto aH
b2:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		i = K
		j = D
		k = c
		l = bd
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
	goto b3
aI:
	be = bd
	goto aJ
aK:
	m.StepsLeft = b - 1
	gB = Fn4766(m, c, be, 0)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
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
		v = 12
		goto a
	}
	dd = gB
	goto aL
aN:
	m.StepsLeft = b - 1
	gE = Fn4774(m, c, K, P)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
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
	bf = gE
	goto aO
aP:
	m.StepsLeft = b - 1
	gH = Fn4774(m, f, K, 2)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = K
		j = D
		k = c
		l = an
		n = bf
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
	bJ = gH
	goto aQ
aR:
	c2 = bJ
	D = D + 8
	ab = an
	a8 = bf
	A = A + 2
	goto am
aS:
	m.StepsLeft = b - 1
	gL = Fn3125(m, h)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		i = bg
		j = D
		k = c
		l = bh
		n = bi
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
	de = gL
	goto aT
aU:
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	df = gO
	goto aV
aW:
	if ao&-33521664 != 32768 {
		bK = ao
		bL = ap
		bk = c
		bM = aq
		bN = ar
		bO = as
		bP = at
		bQ = au
		bR = av
		bS = d
		bT = e
		bU = aw
		goto d
	}
	bj = c + 16
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn7490(m, bj)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		i = bj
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
	goto aZ
a0:
	m.G0 = L + 16
	m.StepsLeft = b
	return bk
a1:
	m.StepsLeft = b - 1
	Fn4102(m, ac)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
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
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5296(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, dI, dJ, dK, dL, dM, g, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, o, bj, bk, b8, b9, bl, bm, bn, bo, ca, bp, bq int32
	var br, d0, d1, d2, d3, d4, d5, d6, p, d7, d8, cb, ar, d, d9, cc int32
	var ea, cd, eb, ec, as, ac, ed, ce, cf, ee, ef, eg, cg, eh, bs, bt int32
	var ei, bu, j, ej, ek, ch, ci, e, k, ad, bv, bw, ae, bx, af, ag int32
	var ah, el, by, em, cj, Q, at, au, en, ck, eo, ep, cl, eq, R, er int32
	var es, bz, et, eu, ev, av, ew, ex, cm, cn, l, ey, co, cp, cq, bA int32
	var n, aw, ax, q, cr, ez, eA, eB, ay, h, eC, cs, eD, eE, eF, eG int32
	var eH, az, eI, eJ, eK, eL, bB, bC, bD, ct, eM, eN, eO, eP, eQ, eR int32
	var eS, cu, eT, eU, S, bE, aA, aB, eV, cv, cw, eW, eX, aC, eY, cx int32
	var eZ, cy, e0, e1, e2, e3, e4, e5, aD, e6, e7, e8, cz, e9, aE, fa int32
	var fb, aF, cA, cB, K, c, J, fc, fd, aG, fe, ff, aH, fg, fh, fi int32
	var fj, fk, fl, fm, fn, aI, fo, fp, fq, fr, fs, ft, fu, fv, cC, fw int32
	var fx, cD, fy, cE, fz, fA, fB, fC, fD, fE, fF, cF, fG, fH, fI, fJ int32
	var fK, cG, fL, aJ, fM, fN, fO, aK, fP, fQ, fR, bF, fS, cH, fT, fU int32
	var aL, fV, fW, fX, aM, aN, fY, cI, fZ, f0, f1, f2, f3, cJ, f4, f5 int32
	var aO, cK, f6, bG, f7, f8, f9, ga, gb, gc, gd, ge, cL, gf, gg, bH int32
	var gh, gi, gj, cM, gk, gl, gm, gn, gp, gq, cN, gr, gs, gt, cO, gu int32
	var aP, gv, gw, aQ, cP, cQ, bI, bJ, gx, cR, bK, I, gy, gz, cS, aR int32
	var ai, gA, T, gB, gC, gD, gE, gF, U, gG, gH, gI, gJ, gK, gL, aS int32
	var aT, aU, aV, V, cT, gM, gN, gO, gP, gQ, gR, gS, bL, gT, gU, cU int32
	var L, cV, gV, cW, bM, gW, cX, gX, gY, bN, gZ, bO, g0, g1, cY, g2 int32
	var cZ, bP, g3, c0, c1, g4, g5, g6, g7, g8, g9, W, ha, hb, hc, c2 int32
	var hd, aW, he, c3, c4, c5, X, hf, hg, c6, hh, aX, hi, hj, hk, hl int32
	var hm, hn, ho, hp, aY, hq, hr, hs, ht, hu, hv, hw, hx, c7, hy, hz int32
	var c8, hA, c9, hB, hC, hD, hE, hF, hG, hH, da, hI, hJ, hK, hL, hM int32
	var db, hN, bQ, hO, aZ, hP, hQ, a0, hR, hS, hT, dc, dd, hU, hV, hW int32
	var a1, a2, hX, de, hY, hZ, h0, h1, h2, df, h3, h4, a3, dg, h5, bR int32
	var h6, h7, h8, h9, ia, ib, ic, id, dh, ie, ig, bS, ih, ii, ij, di int32
	var ik, il, im, in, io, ip, dj, iq, ir, is, dk, it, aj, iu, dl, dm int32
	var dn, ak, al, iv, a4, iw, ix, iy, bT, iz, bU, bV, a5, bW, iA, am int32
	var Y, N, O, iB, iC, iD, a6, iE, do, iF, iG, iH, iI, iJ, a7, iK int32
	var iL, iM, iN, bX, bY, bZ, dp, iO, iP, iQ, iR, iS, iT, iU, dq, iV int32
	var iW, Z, b0, a8, a9, iX, dr, ds, iY, iZ, ba, i0, dt, i1, du, i2 int32
	var i3, i4, i5, i6, i7, bb, i8, i9, ja, dv, jb, an, jc, dw, dx, bc int32
	var ao, bd, be, jd, dy, b1, dz, b2, je, dA, jf, jg, b3, jh, ji, ap int32
	var jj, s, t, u, v, w, x, y, z, A, B, C, D, jk, jl, jm int32
	var jn, jo, jp, i, jq, jr, js int32
	var b4, jt, ju, jv, dB, bf, dC, dD, jw, aa, H, aq, jx, ab, bg, b5 int64
	var dE, b6, b7, dF, f, P, E, dG, jy, jz, bh, dH, bi, F, G int64
	r = 0
	b4 = 0
	dI = m.G1
	if dI == 2 {
		goto r
	}
	o = l0
	bj = r
	bk = r
	b8 = r
	b9 = r
	bl = r
	bm = r
	bn = r
	bo = r
	ca = r
	bp = r
	bq = r
	br = r
	dB = b4
	bf = b4
	dC = b4
s:
	d0 = m.G1
	if d0 == 2 {
		goto t
	}
	p = r
u:
	d7 = m.G1
	if d7 == 0 {
		goto v
	}
	ar = b8
	d = b9
	aa = dB
	H = dC
w:
	d9 = m.G1
	if d9 == 0 {
		goto x
	}
	as = ar
	ac = ca
	aq = bf
y:
	ed = m.G1
	ce = 0
	if base.B2i32(ed == ce)|base.B2i32(p == ce) != 0 {
		goto z
	}
	ab = aa
A:
	ef = m.G1
	if ef == 0 {
		goto B
	}
	bs = as
	bt = ac
	bg = ab
	b5 = aq
d:
	ei = m.G1
	if ei != 0 {
		goto C
	}
	dE = bg
D:
	bu = bs
	j = bt
	b6 = bg
	b7 = dE
e:
	ej = m.G1
	if ej == 0 {
		goto E
	}
	ch = bu
	ci = bl
	e = bo
	k = bq
	dF = b6
F:
	ad = bj
	bv = bk
	bw = ch
	ae = ci
	bx = bm
	af = bn
	ag = bp
	ah = br
	f = dF
	P = b7
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto G
	}
	Q = bv
	at = bw
	au = bx
H:
	en = m.G1
	ck = 0
	if j&base.B2i32(en == ck) == ck {
		goto I
	}
	bz = au
J:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(p == 2) != 0 {
		goto K
	}
	av = bz
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	cm = at
N:
	cn = cm
	l = av
	E = P
O:
	ey = m.G1
	if ey == 0 {
		goto P
	}
	co = cn
	cp = ag
Q:
	cq = ad
	bA = Q
	n = co
	aw = ae
	ax = af
	q = cp
	cr = ah
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = m.G1
	if ez == 0 {
		goto S
	}
	ay = cq
	h = cr
T:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(p == 3) != 0 {
		goto U
	}
	aE = bA
V:
	fa = m.G1
	fb = m.G1
	if fb != 0 {
		goto W
	}
	aF = base.B2i32(0 <= aE)
X:
	if aF != 0 {
		goto Y
	}
	cA = 1
Z:
	if cA != 0 {
		goto aa
	}
	bc = aF
	ao = aE
	bd = aw
	be = ax
ab:
	jd = m.G1
	if jd == 0 {
		goto ac
	}
	dz = n
	b2 = q
ad:
	je = m.G1
	if je == 0 {
		goto ae
	}
af:
	jg = m.G1
	if jg == 0 {
		ap = d
		goto b
	}
	b3 = d
g:
	jh = m.G1
	if jh == 0 {
		goto ag
	}
ah:
	ap = b3
b:
	jj = m.G1
	if jj == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 76
	dM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	dO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	jt = *(*int64)(unsafe.Add(a, uint32(g)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dS = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ju = *(*int64)(unsafe.Add(a, uint32(g)+40))
	jv = *(*int64)(unsafe.Add(a, uint32(g)+48))
	dU = *(*int32)(unsafe.Add(a, uint32(g)+56))
	dV = *(*int32)(unsafe.Add(a, uint32(g)+60))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+64))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+68))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+72))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = dN
	bj = dZ
	bk = dP
	b8 = dO
	b9 = dQ
	bl = dR
	bm = dS
	bn = dT
	bo = dU
	ca = dV
	bp = dW
	bq = dX
	br = dY
	dB = jt
	bf = ju
	dC = jv
	goto s
a:
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = D
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo + 4
	jp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = x
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = C
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 76
	m.StepsLeft = b
	return 0
t:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	p = d6
	goto u
v:
	d8 = m.G0
	cb = d8 - 20496
	m.G0 = cb
	dD = *(*int64)(unsafe.Add(a, uint32(o+24)))
	jw = *(*int64)(unsafe.Add(a, uint32(o+16)))
	ar = base.B2i32(0 <= dD)
	d = cb
	aa = dD
	H = jw
	goto w
x:
	if ar == 0 {
		goto aj
	}
	cc = 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(o+40))))
	cd = ea & cc
	if cd == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	eb = *(*int32)(unsafe.Add(a, uint32(o+32)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb+8)))
	as = ec
	ac = cc
	aq = -1
	goto y
aj:
	bs = ar
	bt = 1
	bg = aa
	b5 = bf
	goto d
ak:
	bs = cd
	bt = 0
	bg = aa
	b5 = bf
	goto d
z:
	cf = 0
	m.StepsLeft = b - 1
	jx = Fn9700(m, as, aa, cf)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		s = bj
		t = bk
		u = as
		v = bl
		w = bm
		x = bn
		y = bo
		z = ac
		A = bp
		B = bq
		C = br
		F = aa
		G = aq
		D = cf
		goto a
	}
	ab = jx
	goto A
B:
	eg = base.B2i32(0 <= ab)
	if 0 <= ab {
		bu = eg
		j = ac
		b6 = ab
		b7 = aq
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, _consts[58]))
	eh = base.B2i32(cg == 0)
	if cg == 0 {
		bu = eh
		j = ac
		b6 = ab
		b7 = aq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o+56))) = 16852700
	b3 = d
	goto g
C:
	dE = b5
	goto D
E:
	ek = base.B2i32(H == 0)
	if H == 0 {
		ap = d
		goto b
	}
	ch = ek
	ci = o - -64
	e = o + 36
	k = o + 48
	dF = H
	goto F
G:
	if 16384 <= f {
		goto al
	}
	by = base.I32_wrap_i64(f)
am:
	em = base.B2i32(0 <= H)
	if 0 <= H {
		goto an
	}
	cj = 16384
ao:
	Q = cj
	at = em
	au = by
	goto H
al:
	by = 16384
	goto am
an:
	cj = by
	goto ao
I:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(p == 1) != 0 {
		goto ap
	}
	R = au
aq:
	er = m.G1
	if er == 0 {
		goto ar
	}
	bz = R
	goto J
ap:
	m.StepsLeft = b - 1
	ep = Fn5298(m, 0, o, d, Q, P)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eq = m.G1
	if eq == cl {
		s = ad
		t = Q
		u = at
		v = ae
		w = au
		x = af
		y = e
		z = j
		A = ag
		B = k
		C = ah
		F = f
		G = P
		D = cl
		goto a
	}
	R = ep
	goto aq
ar:
	es = base.B2i32(R <= 0)
	if R <= 0 {
		ap = d
		goto b
	}
	cn = es
	l = R
	E = P + base.I64_extend_i32_u(R)
	goto O
K:
	m.StepsLeft = b - 1
	eu = Fn5298(m, 0, o, d, Q, -1)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		s = ad
		t = Q
		u = at
		v = ae
		w = bz
		x = af
		y = e
		z = j
		A = ag
		B = k
		C = ah
		F = f
		G = P
		D = 2
		goto a
	}
	av = eu
	goto L
M:
	ex = base.B2i32(av <= 0)
	if av <= 0 {
		ap = d
		goto b
	}
	cm = ex
	goto N
P:
	co = l
	cp = 0
	goto Q
S:
	eA = *(*int32)(unsafe.Add(a, uint32(e)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA+8)))
	ay = eB
	h = d + q
	goto T
U:
	cs = 0
	eD = m.G1
	if eD == 2 {
		goto as
	}
	bB = ay
	bC = h
	bD = n
	ct = cs
at:
	eM = m.G1
	if eM == 2 {
		goto au
	}
	cu = cs
av:
	eT = m.G1
	if eT == 0 {
		goto aw
	}
	bE = bC
	aA = bD
	aB = ct
ax:
	eV = m.G1
	cv = 0
	if base.B2i32(eV == cv)|base.B2i32(cu == cv) != 0 {
		goto ay
	}
	aC = aA
az:
	eY = m.G1
	if eY == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e9 = m.G1
	if e9 == 1 {
		s = ay
		t = bA
		u = n
		v = aw
		w = l
		x = ax
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 3
		goto a
	}
	aE = cz
	goto V
as:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(az)))
	eJ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(az)+12))
	bB = eI
	bC = eJ
	bD = eK
	ct = eL
	goto at
aB:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bB
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 16
	cz = 0
	goto h
au:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	cu = eS
	goto av
aw:
	eU = m.G0
	S = eU - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bC
	bE = S + 8
	aA = S + 4
	aB = S
	goto ax
ay:
	cw = 1
	m.StepsLeft = b - 1
	eW = Fn9714(m, bB, bE, cw, aA)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cw {
		goto aB
	}
	aC = eW
	goto az
aA:
	if aC != 0 {
		goto aC
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cy = eZ
aD:
	m.G0 = aB + 16
	cz = cy
	goto h
aC:
	if aC == 76 {
		goto aE
	}
	cx = aC
aF:
	*(*int32)(unsafe.Add(a, _consts[58])) = cx
	cy = -1
	goto aD
aE:
	cx = 8
	goto aF
W:
	aF = ay
	goto X
Y:
	cA = fa
	goto Z
aa:
	cB = aF
	K = aE
	c = aw
	J = ax
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = m.G1
	if fc == 0 {
		goto aH
	}
	aG = cB
aI:
	fe = m.G1
	if fe == 0 {
		goto aJ
	}
	aH = aG
aK:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(p == 4) != 0 {
		goto aL
	}
	aJ = aH
aM:
	fM = m.G1
	if fM == 0 {
		goto aN
	}
	aK = aJ
aO:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(p == 5) != 0 {
		goto aP
	}
	bF = aK
aQ:
	fS = m.G1
	if fS == 0 {
		am = bF
		Y = K
		N = c
		O = J
		goto c
	}
	cH = bF
aR:
	fT = m.G1
	if fT == 0 {
		goto aS
	}
	aL = cH
aT:
	fV = m.G1
	if fV == 0 {
		goto aU
	}
	aM = aL
	aN = K
aV:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(p == 6) != 0 {
		goto aW
	}
	aP = J
aX:
	gv = m.G1
	gw = m.G1
	if gw != 0 {
		goto aY
	}
	aQ = base.B2i32(aP != 2)
aZ:
	if aQ != 0 {
		goto a0
	}
	cP = 1
a1:
	if cP != 0 {
		goto a2
	}
	dn = aQ
	ak = aN
	al = aP
a3:
	iv = m.G1
	if iv == 0 {
		goto a4
	}
	a4 = dn
a5:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(p == 11) != 0 {
		goto a6
	}
	bT = a4
a7:
	iz = m.G1
	if iz == 0 {
		am = bT
		Y = ak
		N = c
		O = al
		goto c
	}
	bU = bT
	bV = ak
	a5 = c
	bW = al
i:
	iA = m.G1
	if iA == 0 {
		goto a8
	}
	am = bU
	Y = bV
	N = a5
	O = bW
c:
	iB = m.G1
	if iB == 0 {
		goto a9
	}
	a6 = am
ba:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(p == 12) != 0 {
		goto bb
	}
	an = Y
bc:
	jc = m.G1
	if jc == 0 {
		goto bd
	}
	dx = a6
be:
	bc = dx
	ao = an
	bd = N
	be = O
	goto ab
aH:
	fd = *(*int32)(unsafe.Add(a, _consts[58]))
	aG = base.B2i32(fd != 27)
	goto aI
aJ:
	if aG != 0 {
		cH = aG
		goto aR
	}
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = ff
	goto aK
aL:
	fh = m.G1
	if fh == 2 {
		goto bf
	}
	aI = aH
bg:
	fo = m.G1
	fp = m.G1
	if fp == 2 {
		goto bh
	}
	cC = 0
bi:
	if base.B2i32(fo == 0)|base.B2i32(cC == 0) != 0 {
		goto bj
	}
	cD = aI
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fL = m.G1
	if fL == 1 {
		s = aH
		t = K
		u = n
		v = c
		w = l
		x = J
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 4
		goto a
	}
	aJ = cG
	goto aM
bf:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aI = fn
	goto bg
bm:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	cF = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cF
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = aI
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + cF
	cG = 0
	goto j
bh:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cC = fv
	goto bi
bj:
	m.StepsLeft = b - 1
	fw = Fn4020(m, aI, 18088272)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		goto bm
	}
	cD = fw
	goto bk
bl:
	cE = *(*int32)(unsafe.Add(a, uint32(cD+24)))
	fz = *(*int32)(unsafe.Add(a, uint32(cE+16)))
	fA = *(*int32)(unsafe.Add(a, uint32(cE+20)))
	cG = base.B2i32(fz&(fA^-1)&10 != 0)
	goto j
aN:
	fN = base.B2i32(aJ == 0)
	if aJ == 0 {
		am = fN
		Y = K
		N = c
		O = J
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = fO
	goto aO
aP:
	m.StepsLeft = b - 1
	fQ = Fn8104(m, 3024, aK)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		s = aK
		t = K
		u = n
		v = c
		w = l
		x = J
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 5
		goto a
	}
	bF = fQ
	goto aQ
aS:
	fU = *(*int32)(unsafe.Add(a, _consts[58]))
	aL = base.B2i32(fU == 6)
	goto aT
aU:
	if aL != 0 {
		fW = *(*int32)(unsafe.Add(a, uint32(e)))
		fX = *(*int32)(unsafe.Add(a, uint32(c)))
		aM = fX
		aN = fW
		goto aV
	}
	bU = aL
	bV = K
	a5 = 16868285
	bW = J
	goto i
aW:
	cI = 0
	fZ = m.G1
	if fZ == 2 {
		goto bn
	}
	aO = aM
	cK = cI
bo:
	f6 = m.G1
	if f6 != 0 {
		goto bp
	}
	bG = 2
bq:
	f7 = m.G1
	f8 = m.G1
	if f8 == 2 {
		goto br
	}
	cL = cI
bs:
	if base.B2i32(f7 == 0)|base.B2i32(cL == 0) != 0 {
		goto bt
	}
	bH = aO
bu:
	gh = m.G1
	if gh == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gu = m.G1
	if gu == 1 {
		s = aM
		t = aN
		u = n
		v = c
		w = l
		x = J
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 6
		goto a
	}
	aP = cO
	goto aX
bw:
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = 0
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 4
	gq = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	*(*int32)(unsafe.Add(a, uint32(cN)+4)) = bG
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 8
	cO = 0
	goto k
bn:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aO = f4
	cK = f5
	goto bo
bp:
	bG = cK
	goto bq
br:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	cL = ge
	goto bs
bt:
	m.StepsLeft = b - 1
	gf = Fn4020(m, aO, 18088272)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bw
	}
	bH = gf
	goto bu
bv:
	gi = *(*int32)(unsafe.Add(a, uint32(bH+248)))
	if gi != 0 {
		goto bx
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bH+244)))
	cM = gj
by:
	cO = cM
	goto k
bx:
	cM = bG
	goto by
aY:
	aQ = aM
	goto aZ
a0:
	cP = gv
	goto a1
a2:
	cQ = aQ
	bI = aN
	bJ = aP
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = m.G1
	if gx == 0 {
		goto bA
	}
	bK = cQ
	I = bI
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	aR = bK
	ai = bJ
bD:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(p == 7) != 0 {
		goto bE
	}
	aW = aR
bF:
	he = m.G1
	if he == 0 {
		goto bG
	}
	c4 = aW
bH:
	c5 = c4
	X = ai
bI:
	hf = m.G1
	if hf == 0 {
		goto bJ
	}
	aX = c5
bK:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(p == 8) != 0 {
		goto bL
	}
	bQ = aX
bM:
	hO = m.G1
	if hO != 0 {
		goto bN
	}
	aZ = base.B2i32(bQ == 0)
bO:
	hP = m.G1
	if hP == 0 {
		goto bP
	}
	a0 = aZ
bQ:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(p == 9) != 0 {
		goto bR
	}
	dc = a0
bS:
	dd = dc
bT:
	hU = m.G1
	if hU == 0 {
		goto bU
	}
	a1 = dd
	a2 = I
bV:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(p == 10) != 0 {
		goto bW
	}
	aj = X
bX:
	iu = m.G1
	if iu == 0 {
		goto bY
	}
	dm = a1
bZ:
	dn = dm
	ak = a2
	al = aj
	goto a3
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	bK = base.B2i32(cR != -1)
	I = cR
	goto bB
bC:
	if bK != 0 {
		cS = 1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = cS
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = I
		aR = d + 16396
		ai = I + cS
		goto bD
	}
	gz = 18889332
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	c5 = gz
	X = bJ
	goto bI
bE:
	T = 0
	gB = m.G1
	if gB == 2 {
		goto b0
	}
	aS = ai
	aT = T
	aU = aR
	aV = T
	V = T
	cT = T
b1:
	gM = m.G1
	if gM == 2 {
		goto b2
	}
	bL = T
b3:
	gT = m.G1
	if gT == 0 {
		goto b4
	}
	L = cT
	cV = T
b5:
	gV = m.G1
	if gV == 0 {
		goto b6
	}
	bM = V
b7:
	gW = m.G1
	cX = 0
	if base.B2i32(gW == cX)|base.B2i32(bL == cX) != 0 {
		goto b8
	}
	bN = bM
b9:
	gZ = m.G1
	if gZ == 0 {
		bP = bN
		goto l
	}
	bO = bN
ca:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(bL == 1) != 0 {
		goto cb
	}
	cZ = bO
cc:
	bP = cZ
l:
	g3 = m.G1
	if g3 == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hd = m.G1
	if hd == 1 {
		s = aR
		t = I
		u = n
		v = c
		w = l
		x = ai
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 7
		goto a
	}
	aW = c2
	goto bF
b0:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 24
	gF = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(U)))
	gH = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aS = gG
	aT = gH
	aU = gI
	aV = gJ
	V = gK
	cT = gL
	goto b1
n:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = c1
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = c0
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = L
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 24
	c2 = 0
	goto m
b2:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	bL = gS
	goto b3
b4:
	gU = m.G0
	cU = gU - 16
	m.G0 = cU
	L = cU
	cV = base.B2i32(V == 0)
	goto b5
b6:
	if cV != 0 {
		bO = V
		goto ca
	}
	dG = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if !(1000000 <= uint64(dG)) {
		*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
		jy = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(L))) = jy
		cW = base.I32_wrap_i64(dG) * 1000
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = cW
		bM = cW
		goto b7
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
	bP = -1
	goto l
b8:
	m.StepsLeft = b - 1
	gX = Fn9689(m, aS, aT, aU, aV, L)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		c0 = bM
		c1 = 0
		goto n
	}
	bN = gX
	goto b9
cb:
	m.StepsLeft = b - 1
	g1 = Fn9689(m, aS, aT, aU, aV, 0)
	a = m.M
	b = m.StepsLeft
	cY = 1
	g2 = m.G1
	if g2 == cY {
		c0 = bO
		c1 = cY
		goto n
	}
	cZ = g1
	goto cc
cd:
	m.G0 = L + 16
	c2 = bP
	goto m
bG:
	c3 = base.B2i32(0 <= aW)
	if 0 <= aW {
		am = c3
		Y = I
		N = c
		O = ai
		goto c
	}
	c4 = c3
	goto bH
bJ:
	hg = *(*int32)(unsafe.Add(a, _consts[58]))
	c6 = base.B2i32(hg == 27)
	if c6 != 0 {
		hh = *(*int32)(unsafe.Add(a, uint32(c)))
		aX = hh
		goto bK
	}
	bU = c6
	bV = I
	a5 = 16797435
	bW = X
	goto i
bL:
	hj = m.G1
	if hj == 2 {
		goto ce
	}
	aY = aX
cf:
	hq = m.G1
	hr = m.G1
	if hr == 2 {
		goto cg
	}
	c7 = 0
ch:
	if base.B2i32(hq == 0)|base.B2i32(c7 == 0) != 0 {
		goto ci
	}
	c8 = aY
cj:
	hA = m.G1
	if hA == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hN = m.G1
	if hN == 1 {
		s = aX
		t = I
		u = n
		v = c
		w = l
		x = X
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 8
		goto a
	}
	bQ = db
	goto bM
ce:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	aY = hp
	goto cf
cl:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = 0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + da
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = aY
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + da
	db = 0
	goto o
cg:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	c7 = hx
	goto ch
ci:
	m.StepsLeft = b - 1
	hy = Fn4020(m, aY, 18088272)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		goto cl
	}
	c8 = hy
	goto cj
ck:
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+24)))
	hB = *(*int32)(unsafe.Add(a, uint32(c9+16)))
	hC = *(*int32)(unsafe.Add(a, uint32(c9+20)))
	db = base.B2i32(hB&(hC^-1)&10 != 0)
	goto o
bN:
	aZ = bQ
	goto bO
bP:
	if aZ != 0 {
		dd = aZ
		goto bT
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = hQ
	goto bQ
bR:
	m.StepsLeft = b - 1
	hS = Fn8104(m, 3024, a0)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		s = a0
		t = I
		u = n
		v = c
		w = l
		x = X
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 9
		goto a
	}
	dc = hS
	goto bS
bU:
	hV = *(*int32)(unsafe.Add(a, uint32(e)))
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = hW
	a2 = hV
	goto bV
bW:
	de = 0
	hY = m.G1
	if hY == 2 {
		goto cm
	}
	a3 = a1
	dg = de
cn:
	h5 = m.G1
	if h5 != 0 {
		goto co
	}
	bR = 2
cp:
	h6 = m.G1
	h7 = m.G1
	if h7 == 2 {
		goto cq
	}
	dh = de
cr:
	if base.B2i32(h6 == 0)|base.B2i32(dh == 0) != 0 {
		goto cs
	}
	bS = a3
ct:
	ih = m.G1
	if ih == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	it = m.G1
	if it == 1 {
		s = a1
		t = a2
		u = n
		v = c
		w = l
		x = X
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 10
		goto a
	}
	aj = dk
	goto bX
cv:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = 0
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a3
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bR
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	dk = 0
	goto p
cm:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 8
	h2 = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(df)))
	h4 = *(*int32)(unsafe.Add(a, uint32(df)+4))
	a3 = h3
	dg = h4
	goto cn
co:
	bR = dg
	goto cp
cq:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	dh = id
	goto cr
cs:
	m.StepsLeft = b - 1
	ie = Fn4020(m, a3, 18088272)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cv
	}
	bS = ie
	goto ct
cu:
	ii = *(*int32)(unsafe.Add(a, uint32(bS+248)))
	if ii != 0 {
		goto cw
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bS+244)))
	di = ij
cx:
	dk = di
	goto p
cw:
	di = bR
	goto cx
bY:
	dl = base.B2i32(aj == 2)
	if aj == 2 {
		cQ = dl
		bI = a2
		bJ = aj
		goto bz
	}
	dm = dl
	goto bZ
a4:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = al
	a4 = d + 16396
	goto a5
a6:
	m.StepsLeft = b - 1
	ix = Fn8104(m, 3021, a4)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		s = a4
		t = ak
		u = n
		v = c
		w = l
		x = al
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 11
		goto a
	}
	bT = ix
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(o+56))) = a5
	b3 = d
	goto g
a9:
	iC = *(*int32)(unsafe.Add(a, uint32(e)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+8)))
	a6 = iD
	goto ba
bb:
	do = 0
	iF = m.G1
	if iF == 2 {
		goto cy
	}
	bX = a6
	bY = h
	bZ = n
	dp = do
cz:
	iO = m.G1
	if iO == 2 {
		goto cA
	}
	dq = do
cB:
	iV = m.G1
	if iV == 0 {
		goto cC
	}
	b0 = bY
	a8 = bZ
	a9 = dp
cD:
	iX = m.G1
	dr = 0
	if base.B2i32(iX == dr)|base.B2i32(dq == dr) != 0 {
		goto cE
	}
	ba = a8
cF:
	i0 = m.G1
	if i0 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jb = m.G1
	if jb == 1 {
		s = a6
		t = Y
		u = n
		v = N
		w = l
		x = O
		y = e
		z = j
		A = q
		B = k
		C = h
		F = f
		G = E
		D = 12
		goto a
	}
	an = dv
	goto bc
cy:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 16
	iJ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(a7)))
	iL = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	bX = iK
	bY = iL
	bZ = iM
	dp = iN
	goto cz
cH:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = 0
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bX
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 16
	dv = 0
	goto q
cA:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	dq = iU
	goto cB
cC:
	iW = m.G0
	Z = iW - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bZ
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bY
	b0 = Z + 8
	a8 = Z + 4
	a9 = Z
	goto cD
cE:
	ds = 1
	m.StepsLeft = b - 1
	iY = Fn9714(m, bX, b0, ds, a8)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == ds {
		goto cH
	}
	ba = iY
	goto cF
cG:
	if ba != 0 {
		goto cI
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	du = i1
cJ:
	m.G0 = a9 + 16
	dv = du
	goto q
cI:
	if ba == 76 {
		goto cK
	}
	dt = ba
cL:
	*(*int32)(unsafe.Add(a, _consts[58])) = dt
	du = -1
	goto cJ
cK:
	dt = 8
	goto cL
bd:
	dw = base.B2i32(an < 0)
	if an < 0 {
		cB = dw
		K = an
		c = N
		J = O
		goto aG
	}
	dx = dw
	goto be
ac:
	jz = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = jz + base.I64_extend_i32_u(ao)
	dy = ao + q
	b1 = n - ao
	if b1 != 0 {
		cq = bc
		bA = ao
		n = b1
		aw = bd
		ax = be
		q = dy
		cr = h
		goto R
	}
	dz = b1
	b2 = dy
	goto ad
ae:
	bh = 0
	dA = base.B2i32(H < bh)
	if H < bh {
		goto cM
	}
	dH = base.I64_extend_i32_u(l)
cN:
	bi = f - dH
	if H < bh {
		ad = bc
		bv = dA
		bw = dz
		ae = bd
		bx = l
		af = be
		ag = b2
		ah = h
		f = bi
		P = E
		goto f
	}
	jf = base.B2i32(0 < bi)
	if 0 < bi {
		ad = bc
		bv = dA
		bw = jf
		ae = bd
		bx = l
		af = be
		ag = b2
		ah = h
		f = bi
		P = E
		goto f
	}
	goto af
cM:
	dH = bh
	goto cN
ag:
	ji = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(o+44))) = ji
	goto ah
ai:
	m.G0 = ap + 20496
	m.StepsLeft = b
	return 0
}
func Fn5551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bH = Fn5417(m, P, 36)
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
	bQ = Fn5413(m, g, R, Q, 18, aM, aM)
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
	bW = Fn5416(m, g, S, T, 21, aP, U)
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
	b3 = Fn5416(m, g, V, W, 16, aS, v)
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
	b9 = Fn5416(m, g, X, Z, 7, aU, Y)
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
	cf = Fn5416(m, g, aa, ac, 59, aW, ab)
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
	cl = Fn5454(m, g, ad, ae, 173, 5, aY, aZ, aY)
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
	cr = Fn5416(m, g, af, ah, 60, a2, ag)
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
	cx = Fn5416(m, g, ai, ak, 7, a4, aj)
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
	cC = Fn5416(m, g, al, am, 60, a7, h)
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
	cI = Fn5413(m, g, an, ao, 9, a8, a8)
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
	cO = Fn5413(m, g, ay, az, 9, ba, ba)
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
func Fn5706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dx = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = dx
	gC = *(*int32)(unsafe.Add(a, uint32(dx+8)))
	m.StepsLeft = b - 1
	dy = Fn8586(m, gC)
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
	gV = Fn4744(m, I, aD)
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
	g1 = Fn4744(m, aa, bQ)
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
	Fn8600(m, aE, bY, -1)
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
	hG = *(*int32)(unsafe.Add(a, _consts[62]))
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
	hJ = Fn7938(m, 16856475, 7)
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
	*(*int32)(unsafe.Add(a, _consts[62])) = b6
	goto cn
b8:
	dY = 0
	m.StepsLeft = b - 1
	hN = Fn8762(m, u, ae, dY, dY, u)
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
	hR = Fn7605(m, aG)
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
	hW = Fn4282(m, aH)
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
	ic = Fn7525(m, aL)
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
	d5 = *(*int32)(unsafe.Add(a, _consts[46]))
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
	iA = Fn5649(m, aN)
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
	Fn8598(m)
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
	Fn5665(m, aQ, x)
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
	jj = Fn9182(m)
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
	jn = Fn9298(m)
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
	et = Fn5653(m)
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
	Fn4012(m, 16904242, ai)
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
	Fn9305(m, aX, ev)
	a = m.M
	b = m.StepsLeft
	goto s
c2:
	jx = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.StepsLeft = b - 1
	Fn9304(m, jx, 1)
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
	Fn4012(m, 16904376, c)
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
	jR = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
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
	kb = Fn5486(m, a2, a3, eH)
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
	kg = Fn5489(m, a2, a3, cx)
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
	ky = *(*int32)(unsafe.Add(a, _consts[50]))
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
	kz = *(*int32)(unsafe.Add(a, _consts[50]))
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
	kC = Fn8192(m, a8)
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
	kF = Fn4774(m, ao, ap, a9)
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
	ba = 16940079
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
	eU = 17012825
	if F == 0 {
		bc = eU
		goto w
	}
	cE = eU
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn4016(m, 16908723, 755, 16820251, 16951081)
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
	k4 = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k4
	k5 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+30)) = uint16(k5)
	bd = r + 4
	goto dA
dB:
	m.StepsLeft = b - 1
	k7 = Fn7528(m, bd)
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
	lb = Fn7512(m, 18725424, be, cG)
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
	lI = Fn3569(m, bh)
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
	lM = Fn4306(m, bj, bh, cN, cO)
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
	l4 = Fn4147(m, 3164, bl, bm)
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
	mt = Fn9339(m, ms)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, mr)
	a = m.M
	b = m.StepsLeft
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(o+128))))
	if mu != 1 {
		goto B
	}
	mv = *(*int32)(unsafe.Add(a, uint32(o+120)))
	m.StepsLeft = b - 1
	Fn4540(m, mv)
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
	Fn9184(m, mw)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if fd != 0 {
		goto ed
	}
ee:
	mx = *(*int32)(unsafe.Add(a, uint32(o+8)))
	m.StepsLeft = b - 1
	Fn9299(m, mx)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(o+28)))
	bo = fe
	bp = base.B2i32(fe == 0)
	goto d0
eb:
	m.StepsLeft = b - 1
	Fn9368(m, fc)
	a = m.M
	b = m.StepsLeft
	goto ec
ed:
	m.StepsLeft = b - 1
	Fn9578(m, fd)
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
	Fn7577(m, bq, bo)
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
	Fn7577(m, cU, cS)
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
	m9 = *(*int32)(unsafe.Add(a, _consts[64]))
	bt = m9
	goto em
en:
	m.StepsLeft = b - 1
	nb = Fn4472(m, bt, 4, 17974708)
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
	Fn4466(m, s, A)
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
	Fn8430(m, s)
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
	np = Fn6630(m, s)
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
	nZ = Fn8012(m, c4, fA)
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
	oy = Fn9339(m, ox)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4614(m, ow)
	a = m.M
	b = m.StepsLeft
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(p+128))))
	if oz != 1 {
		goto G
	}
	oA = *(*int32)(unsafe.Add(a, uint32(p+120)))
	m.StepsLeft = b - 1
	Fn4540(m, oA)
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
	Fn9184(m, oB)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if fF != 0 {
		goto e7
	}
e8:
	oC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	m.StepsLeft = b - 1
	Fn9299(m, oC)
	a = m.M
	b = m.StepsLeft
	fG = *(*int32)(unsafe.Add(a, uint32(p+28)))
	bB = fG
	bC = base.B2i32(fG == 0)
	goto eU
e5:
	m.StepsLeft = b - 1
	Fn9368(m, fE)
	a = m.M
	b = m.StepsLeft
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn9578(m, fF)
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
	Fn7577(m, bD, bB)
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
	Fn7577(m, db, c9)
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
	pj = Fn8012(m, dg, fV)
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
	Fn4133(m, dj, 6, 10)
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
	Fn8600(m, bF, fZ, 2)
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
	Fn4012(m, 16905189, az)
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
	qr = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	dr = qr
	goto fG
fH:
	m.StepsLeft = b - 1
	Fn4141(m, dr, ay)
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
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	eS = *(*int32)(unsafe.Add(a, _consts[21]))
	if g == eS {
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
	eY = Fn3608(m, U, o, g)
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
	e7 = Fn3608(m, ag, o, g)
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
	fb = *(*int32)(unsafe.Add(a, _consts[21]))
	bw = base.B2i32(g != fb)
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
	fi = Fn3608(m, V, h, g)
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
	fs = Fn3608(m, ai, h, g)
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
	bI = *(*int32)(unsafe.Add(a, _consts[21]))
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
	fy = Fn6357(m, t)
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
	bL = 16965545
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
	f9 = Fn5031(m, a3)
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
	gi = Fn3991(m, bS, bT, bQ, bP, a5, bL, a2)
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
	bU = 16862359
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
	g4 = Fn5031(m, a8)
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
	hd = Fn3991(m, b1, b2, bZ, bY, ba, bU, a7)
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
	hK = Fn4612(m, bc, b4, b5, dP)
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
	cg = 16814591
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
	iy = Fn5031(m, bf)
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
	iH = Fn3991(m, cn, co, cl, ck, bh, cg, be)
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
func Fn6533(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cm, cn, co, cp, cq, j, cr, cs, ct, cu, cv, cw, y, k, a8 int32
	var a9, ba, l, cx, cy, cz, cA, cB, cC, cD, e, cE, cF, bb, cG, ap int32
	var bc, bd, cH, cI, aq, c, z, A, cJ, be, cK, bf, cL, cM, cN, cO int32
	var cP, K, cQ, cR, cS, cT, n, ar, f, as, cU, cV, cW, cX, cY, cZ int32
	var c0, L, c1, c2, bg, o, bh, c3, c4, bi, at, c5, c6, c7, c8, c9 int32
	var au, da, db, dc, B, bj, bk, dd, de, df, dg, dh, di, dj, bl, dk int32
	var bm, dl, N, O, dm, bn, av, dn, do, g, dp, aw, bo, dq, bp, bq int32
	var dr, ds, dt, du, dv, dw, ax, dx, dy, dz, br, dA, bs, bt, ay, dB int32
	var P, dC, dD, az, dE, dF, dG, dH, dI, aA, dJ, dK, dL, C, bu, bv int32
	var dM, dN, dO, dP, dQ, dR, dS, bw, dT, bx, dU, Q, R, dV, by, aB int32
	var dW, dX, h, dY, aC, bz, dZ, bA, bB, d0, d1, d2, d3, d4, d5, aD int32
	var d6, d7, d8, bC, bD, d9, bE, bF, aE, ea, eb, S, aF, ec, bG, ed int32
	var ee, ef, eg, eh, T, ei, ej, ek, el, U, aG, aH, aI, em, en, eo int32
	var ep, eq, er, es, et, bH, bI, eu, ev, bJ, ew, ex, ey, ez, eA, eB int32
	var eC, V, eD, eE, eF, bK, eG, bL, eH, aJ, aK, aL, eI, eJ, eK, eL int32
	var eM, eN, W, eO, eP, eQ, bM, eR, D, eS, eT, bN, X, E, eU, aM int32
	var bO, Y, eV, eW, eX, eY, eZ, e0, Z, e1, e2, e3, e4, aa, aN, aO int32
	var aP, e5, e6, e7, e8, e9, fa, fb, fc, bP, bQ, fd, fe, bR, ff, fg int32
	var fh, fi, fj, fk, fl, ab, fm, fn, fo, bS, bT, fp, bU, fq, bV, ac int32
	var aQ, fr, bW, bX, aR, aS, fs, bY, ft, aT, fu, bZ, fv, ad, F, p int32
	var fw, fx, ae, fy, fz, fA, b0, b1, fB, af, fC, fD, fE, fF, fG, fH int32
	var ag, fI, fJ, fK, fL, ah, aU, aV, aW, fM, fN, fO, fP, fQ, fR, fS int32
	var fT, b2, b3, fU, fV, b4, fW, fX, fY, fZ, f0, f1, f2, ai, f3, f4 int32
	var f5, b5, f6, b6, f7, aj, b7, aX, aY, f8, b8, b9, aZ, f9, a0, ga int32
	var ca, gb, cb, cc, ak, i, G, gc, gd, ge, gf, al, am, an, gg, a1 int32
	var gh, gi, gj, gk, gl, H, gm, gn, gp, gq, gr, a2, a3, ao, cd, ce int32
	var gs, gt, gu, gv, gw, gx, gy, cf, gz, gA, a4, cg, gB, gC, gD, a5 int32
	var a6, gE, ch, gF, gG, ci, gH, gI, gJ, gK, gL, gM, gN, I, gO, gP int32
	var gQ, cj, gR, q, gS, ck, gT, gU, J, cl, gV, gW, gX, a7, gY, r int32
	var s, t, u, v, w, gZ, g0, g1, g2, g3, g4, x, g5, g6, g7 int32
	_ = gW
	d = 0
	cm = m.G1
	if cm == 2 {
		goto l
	}
	y = l0
	k = l1
	a8 = d
	a9 = d
	ba = d
	l = d
m:
	cx = m.G1
	if cx == 2 {
		goto n
	}
	e = d
o:
	cE = m.G1
	if cE == 0 {
		goto p
	}
	c = a8
	z = a9
	A = ba
q:
	cJ = m.G1
	if A != 0 {
		goto r
	}
	be = 1
s:
	if be != 0 {
		goto t
	}
	X = z
	E = A
u:
	eU = m.G1
	if eU == 0 {
		goto v
	}
	Y = y
w:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	bU = Y
y:
	fq = m.G1
	if fq == 0 {
		goto z
	}
	ac = bU
	aQ = k
A:
	fr = m.G1
	if ac != 0 {
		goto B
	}
	bW = 1
C:
	if bW == 0 {
		ak = ac
		i = aQ
		G = X
		goto b
	}
	bX = ac
	aR = aQ
	aS = X
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = m.G1
	if fs == 0 {
		goto E
	}
	ad = bX
	F = aR
	p = aS
F:
	fw = m.G1
	if fw == 0 {
		goto G
	}
	ae = ad
H:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	b0 = ae
J:
	b1 = b0
K:
	fB = m.G1
	if fB != 0 {
		goto L
	}
	af = c + 8
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b6 = af
O:
	f7 = m.G1
	if f7 == 0 {
		goto P
	}
	aX = b6
	aY = F
Q:
	f8 = m.G1
	if f8 == 0 {
		ak = aX
		i = aY
		G = p
		goto b
	}
	b8 = aX
	b9 = aY
	aZ = p
R:
	f9 = m.G1
	if f9 == 0 {
		goto S
	}
	cb = b8
	cc = b9
T:
	ak = cb
	i = cc
	G = aZ
b:
	gc = m.G1
	if gc == 0 {
		goto U
	}
	al = ak
	am = E
	an = l
V:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 4) != 0 {
		goto W
	}
	q = G
X:
	gS = m.G1
	if gS == 0 {
		goto Y
	}
	cl = al
Z:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
ab:
	a7 = q
d:
	gY = m.G1
	if gY == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(j)))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	y = cr
	k = cw
	a8 = cs
	a9 = ct
	ba = cu
	l = cv
	goto m
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = w
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 24
	m.StepsLeft = b
	return 0
n:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	e = cD
	goto o
p:
	cF = m.G0
	bb = cF - 48
	m.G0 = bb
	cG = m.G0
	ap = cG - 16
	m.G0 = ap
	bc = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(bc+28)))
	cH = *(*int32)(unsafe.Add(a, uint32(bd+248)))
	if cH == 0 {
		goto ad
	}
	aq = 2
ae:
	m.G0 = ap + 16
	c = bb
	z = aq
	A = base.B2i32(aq == 2)
	goto q
ad:
	cI = *(*int32)(unsafe.Add(a, uint32(bd+244)))
	aq = cI
	goto ae
r:
	be = cJ
	goto s
t:
	cK = m.G1
	bf = 0
	if base.B2i32(cK == bf)|base.B2i32(e == bf) != 0 {
		goto af
	}
	D = z
ag:
	eS = m.G1
	if eS == 0 {
		goto ah
	}
	bN = A
ai:
	X = D
	E = bN
	goto u
af:
	cL = m.G1
	if cL == 2 {
		goto aj
	}
	n = y
	ar = d
	f = k
	as = z
ak:
	cU = m.G1
	if cU == 2 {
		goto al
	}
	L = d
am:
	c1 = m.G1
	if c1 != 0 {
		goto an
	}
	c2 = m.G0
	bg = c2 - 16
	m.G0 = bg
	o = bg
	bh = base.B2i32(n+1073741824 < 0)
ao:
	c3 = m.G1
	if bh|c3 != 0 {
		goto ap
	}
	bt = 1
	ay = n<<(uint(bt)%32) | bt
aq:
	dB = m.G1
	if dB == 0 {
		goto ar
	}
	P = ay
as:
	dC = m.G1
	if dC|P != 0 {
		goto at
	}
	bF = 1
	aE = f<<(uint(bF)%32) | bF
au:
	ea = m.G1
	if ea == 0 {
		goto av
	}
	S = aE
	aF = f
aw:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(L == 2) != 0 {
		goto ax
	}
	bL = S
ay:
	eH = m.G1
	if eH == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eR = m.G1
	if eR == 1 {
		r = y
		s = k
		t = z
		u = A
		v = l
		w = 0
		goto a
	}
	D = bM
	goto ag
aj:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)))
	cR = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(K)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	n = cT
	ar = cS
	f = cR
	as = cQ
	goto ak
c:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aL
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(W))) = as
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = o
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 16
	bM = 0
	goto e
al:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	L = c0
	goto am
an:
	o = ar
	bh = ar
	goto ao
ap:
	c4 = m.G1
	bi = 0
	if base.B2i32(c4 == bi)|base.B2i32(L == bi) != 0 {
		goto aA
	}
	bs = n
aB:
	ay = bs
	goto aq
aA:
	at = 0
	c5 = m.G1
	if c5 == 2 {
		goto aC
	}
	B = n
	bj = at
	bk = at
aD:
	dd = m.G1
	if dd == 2 {
		goto aE
	}
	bl = at
aF:
	dk = m.G1
	if dk == 0 {
		goto aG
	}
	N = bj
	O = bk
aH:
	dm = m.G1
	bn = 0
	if base.B2i32(dm == bn)|base.B2i32(bl == bn) != 0 {
		goto aI
	}
	g = N
aJ:
	dp = m.G1
	if dp == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dA = m.G1
	if dA == 1 {
		aJ = n
		aK = f
		aL = 0
		goto c
	}
	bs = br
	goto aB
aC:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(au)))
	db = *(*int32)(unsafe.Add(a, uint32(au)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	B = da
	bj = db
	bk = dc
	goto aD
aL:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = B
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = O
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	br = 0
	goto f
aE:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bl = dj
	goto aF
aG:
	bm = B >> 31
	dl = *(*int32)(unsafe.Add(a, _consts[65]))
	N = dl
	O = bm ^ B - bm
	goto aH
aI:
	av = 1
	m.StepsLeft = b - 1
	dn = Fn3251(m, N, av, av)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == av {
		goto aL
	}
	g = dn
	goto aJ
aK:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if aw&16384 != 0 {
		goto aM
	}
	dq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = O
	bp = aw
	bq = 1
aN:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bq
	if B < 0 {
		goto aO
	}
aP:
	br = g
	goto f
aM:
	bo = aw&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = bo
	bq = O
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(g))) = bp & -8193
	goto aP
ar:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay
	P = base.B2i32(f+1073741824 < 0)
	goto as
at:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(L == 1) != 0 {
		goto aQ
	}
	bE = P
aR:
	aE = bE
	goto au
aQ:
	az = 0
	dE = m.G1
	if dE == 2 {
		goto aS
	}
	C = f
	bu = az
	bv = az
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bw = az
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	Q = bu
	R = bv
aX:
	dV = m.G1
	by = 0
	if base.B2i32(dV == by)|base.B2i32(bw == by) != 0 {
		goto aY
	}
	h = Q
aZ:
	dY = m.G1
	if dY == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = 1
	d9 = m.G1
	if d9 == bD {
		aJ = P
		aK = f
		aL = bD
		goto c
	}
	bE = bC
	goto aR
aS:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	dK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = dJ
	bu = dK
	bv = dL
	goto aT
a1:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = C
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = R
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 12
	bC = 0
	goto g
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bw = dS
	goto aV
aW:
	bx = C >> 31
	dU = *(*int32)(unsafe.Add(a, _consts[65]))
	Q = dU
	R = bx ^ C - bx
	goto aX
aY:
	aB = 1
	m.StepsLeft = b - 1
	dW = Fn3251(m, Q, aB, aB)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == aB {
		goto a1
	}
	h = dW
	goto aZ
a0:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC&16384 != 0 {
		goto a2
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = R
	bA = aC
	bB = 1
a3:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bB
	if C < 0 {
		goto a4
	}
a5:
	bC = h
	goto g
a2:
	bz = aC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	bA = bz
	bB = R
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(h))) = bA & -8193
	goto a5
av:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aE
	eb = *(*int32)(unsafe.Add(a, _consts[66]))
	S = eb
	aF = o + 8
	goto aw
ax:
	bG = 2
	ed = m.G1
	if ed == bG {
		goto a6
	}
	U = as
	aG = S
	aH = bG
	aI = aF
a7:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto a8
	}
	bH = 0
a9:
	if base.B2i32(em == 0)|base.B2i32(bH == 0) != 0 {
		goto ba
	}
	bJ = U
bb:
	ew = m.G1
	if ew == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eG = m.G1
	if eG == 1 {
		aJ = S
		aK = aF
		aL = 2
		goto c
	}
	bL = bK
	goto ay
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	ej = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+8))
	el = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = ei
	aG = ej
	aH = ek
	aI = el
	goto a7
bd:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bI
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bK = 0
	goto h
a8:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bH = et
	goto a9
ba:
	bI = 0
	m.StepsLeft = b - 1
	eu = Fn8636(m, U, aG, aH, aI, 10, bI)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto bd
	}
	bJ = eu
	goto bb
bc:
	bK = bJ
	goto h
az:
	m.G0 = o + 16
	bM = bL
	goto e
ah:
	eT = base.B2i32(D != 10)
	if D != 10 {
		a7 = D
		goto d
	}
	bN = eT
	goto ai
v:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aM
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	Y = c + 8
	goto w
x:
	eW = m.G1
	if eW == 2 {
		goto be
	}
	aa = 3630
	aN = Y
	aO = -1
	aP = 0
bf:
	e5 = m.G1
	e6 = m.G1
	if e6 == 2 {
		goto bg
	}
	bP = 0
bh:
	if base.B2i32(e5 == 0)|base.B2i32(bP == 0) != 0 {
		goto bi
	}
	bR = aa
bj:
	ff = m.G1
	if ff == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = 1
	fp = m.G1
	if fp == bT {
		r = Y
		s = k
		t = X
		u = E
		v = l
		w = bT
		goto a
	}
	bU = bS
	goto y
be:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = e1
	aN = e2
	aO = e3
	aP = e4
	goto bf
bl:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bQ
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aP
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	bS = 0
	goto i
bg:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bP = fc
	goto bh
bi:
	bQ = 0
	m.StepsLeft = b - 1
	fd = Fn8091(m, aa, aN, aO, aP, bQ)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		goto bl
	}
	bR = fd
	goto bj
bk:
	bS = bR
	goto i
z:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ac = base.B2i32(0 <= bV)
	aQ = bV
	goto A
B:
	bW = fr
	goto C
E:
	bY = *(*int32)(unsafe.Add(a, _consts[58]))
	ft = base.B2i32(bY != 27)
	if bY != 27 {
		b8 = ft
		b9 = aR
		aZ = aS
		goto R
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fu = *(*int32)(unsafe.Add(a, uint32(aT+20)))
	bZ = fu ^ -1
	fv = *(*int32)(unsafe.Add(a, uint32(aT+16)))
	ad = base.B2i32(bZ&fv == 0)
	F = aT
	p = bZ
	goto F
G:
	if ad != 0 {
		b1 = ad
		goto K
	}
	fx = *(*int32)(unsafe.Add(a, uint32(F+28)))
	ae = fx
	goto H
I:
	m.StepsLeft = b - 1
	fz = Fn8012(m, ae, 0)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		r = ae
		s = F
		t = p
		u = E
		v = l
		w = 2
		goto a
	}
	b0 = fz
	goto J
L:
	af = b1
	goto M
N:
	fD = m.G1
	if fD == 2 {
		goto bm
	}
	ah = 3630
	aU = af
	aV = -1
	aW = 0
bn:
	fM = m.G1
	fN = m.G1
	if fN == 2 {
		goto bo
	}
	b2 = 0
bp:
	if base.B2i32(fM == 0)|base.B2i32(b2 == 0) != 0 {
		goto bq
	}
	b4 = ah
br:
	fW = m.G1
	if fW == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f6 = m.G1
	if f6 == 1 {
		r = af
		s = F
		t = p
		u = E
		v = l
		w = 3
		goto a
	}
	b6 = b5
	goto O
bm:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	fJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ah = fI
	aU = fJ
	aV = fK
	aW = fL
	goto bn
bt:
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = b3
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 4
	f2 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 16
	b5 = 0
	goto j
bo:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	b2 = fT
	goto bp
bq:
	b3 = 0
	m.StepsLeft = b - 1
	fU = Fn8091(m, ah, aU, aV, aW, b3)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		goto bt
	}
	b4 = fU
	goto br
bs:
	b5 = b4
	goto j
P:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b7 = base.B2i32(aj < 0)
	if aj < 0 {
		bX = b7
		aR = aj
		aS = p
		goto D
	}
	aX = b7
	aY = aj
	goto Q
S:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ga = base.B2i32(a0 != -1)
	if a0 != -1 {
		ak = ga
		i = a0
		G = aZ
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ca
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cb = ca
	cc = gb
	goto T
U:
	if i != 0 {
		gd = *(*int32)(unsafe.Add(a, uint32(c)+40))
		ge = *(*int32)(unsafe.Add(a, uint32(c)+32))
		gf = *(*int32)(unsafe.Add(a, _consts[67]))
		al = gf
		am = gd
		an = ge
		goto V
	}
	a7 = 2
	goto d
W:
	a1 = 0
	gh = m.G1
	if gh == 2 {
		goto bu
	}
	a2 = al
	a3 = 12
	ao = 18073772
	cd = a1
	ce = a1
bv:
	gs = m.G1
	if gs == 2 {
		goto bw
	}
	cf = a1
bx:
	gz = m.G1
	if gz == 0 {
		goto by
	}
	a5 = cd
	a6 = ce
bz:
	gE = m.G1
	ch = 0
	if base.B2i32(gE == ch)|base.B2i32(cf == ch) != 0 {
		goto bA
	}
	ci = ao
bB:
	gH = m.G1
	if gH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gR = m.G1
	if gR == 1 {
		r = al
		s = i
		t = G
		u = am
		v = an
		w = 4
		goto a
	}
	q = cj
	goto X
bu:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 20
	gl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(H)))
	gn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	a2 = gm
	a3 = gn
	ao = gp
	cd = gr
	ce = gq
	goto bv
bD:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	cj = 0
	goto k
bw:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	cf = gy
	goto bx
by:
	gA = m.G0
	a4 = gA - 16
	m.G0 = a4
	cg = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = cg
	gB = *(*int32)(unsafe.Add(a, uint32(cg+28)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC+328)))
	a5 = gD
	a6 = a4
	goto bz
bA:
	m.StepsLeft = b - 1
	gF = Fn4473(m, a5, a2, a3, ao)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bD
	}
	ci = gF
	goto bB
bC:
	m.G0 = a6 + 16
	cj = ci
	goto k
Y:
	ck = q + 20
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if gT&1 == 0 {
		goto bE
	}
	J = ck
bF:
	*(*int32)(unsafe.Add(a, uint32(J))) = i
	*(*int32)(unsafe.Add(a, uint32(J+8))) = am
	*(*int32)(unsafe.Add(a, uint32(J+4))) = an
	cl = J
	goto Z
bE:
	gU = *(*int32)(unsafe.Add(a, uint32(ck)))
	J = gU
	goto bF
aa:
	m.StepsLeft = b - 1
	gW = Fn6076(m, q)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		r = cl
		s = i
		t = q
		u = am
		v = an
		w = 5
		goto a
	}
	goto ab
ac:
	m.G0 = c + 48
	m.StepsLeft = b
	return a7
}
func Fn6567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, ca, cb, cc, cd, ce, a4, cf, cg, e, f, ch, ci, cj, ck, cl int32
	var cm, cn, co, a5, cp, cq, cr, cs, ct, z, cu, cv, cw, cx, cy, cz int32
	var D, an, a6, a7, ao, u, cA, cB, cC, cD, cE, cF, cG, h, cH, cI int32
	var ap, a8, aq, d, cJ, a9, V, cK, cL, cM, cN, cO, E, cP, cQ, cR int32
	var cS, cT, ar, as, W, ba, bb, cU, cV, cW, cX, cY, cZ, c0, bc, c1 int32
	var c2, at, bd, c3, c4, c5, au, av, c6, be, c7, c8, bf, c9, da, db int32
	var dc, dd, de, df, F, dg, dh, di, bg, dj, c, dk, aw, dl, dm, bh int32
	var y, s, dn, ax, do, dp, dq, X, dr, ds, bi, bj, dt, bk, bl, Y int32
	var ay, v, du, Z, az, aA, dv, dw, dx, G, dy, dz, bm, aa, t, dA int32
	var dB, dC, bn, dD, bo, dE, ab, A, dF, dG, dH, dI, dJ, dK, H, dL int32
	var dM, dN, dO, dP, bp, g, bq, ac, ad, dQ, dR, dS, dT, dU, dV, dW int32
	var aB, dX, br, bs, aC, I, dY, bt, dZ, d0, aD, d1, d2, d3, bu, bv int32
	var d4, d5, ae, bw, d6, w, aE, d7, d8, d9, bx, by, aF, bz, ea, eb int32
	var bA, bB, ec, J, K, aG, bC, ed, ee, bD, ef, eg, bE, bF, bG, eh int32
	var ei, ej, ek, el, em, L, en, eo, ep, bH, eq, N, er, af, es, bI int32
	var et, eu, ev, ew, ex, aH, ey, ez, eA, ag, O, bJ, eB, eC, eD, eE int32
	var eF, eG, eH, aI, eI, eJ, ah, eK, eL, bK, ai, eM, bL, eN, eO, bM int32
	var eP, aJ, eQ, eR, aK, eS, bN, eT, eU, bO, bP, bQ, eV, eW, eX, eY int32
	var eZ, e0, aL, e1, e2, e3, e4, e5, bR, e6, aM, e7, e8, e9, fa, fb int32
	var fc, bS, fd, fe, aj, aN, ff, fg, fh, fi, fj, fk, fl, aO, fm, bT int32
	var fn, fo, aP, fp, bU, fq, fr, bV, bW, fs, ft, fu, fv, fw, fx, bX int32
	var fy, fz, fA, fB, fC, bY, aQ, aR, aS, aT, fD, fE, ak, fF, fG, fH int32
	var P, B, Q, R, S, fI, fJ, fK, aU, aV, aW, al, aX, am, aY, aZ int32
	var fL, fM, fN, bZ, fO, fP, a0, fQ, a1, fR, fS, fT, fU, fV, b0, fW int32
	var fX, T, b1, fY, fZ, f0, f1, f2, f3, f4, a2, f5, f6, b2, U, b3 int32
	var f7, f8, b4, f9, ga, gb, gc, a3, gd, b5, ge, gf, b6, b7, gg, gh int32
	var gi, gj, gk, gl, b8, gm, gn, gp, gq, gr, i, j, k, l, n, o int32
	var p, q, r, gs, gt, gu, gv, gw, gx, C, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, gI, b9, gJ, gK, gL int32
	_ = ee
	x = 0
	ca = m.G1
	if ca == 2 {
		goto k
	}
	e = l0
	f = l1
l:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto m
	}
	a5 = 0
n:
	if base.B2i32(ch == 0)|base.B2i32(a5 == 0) != 0 {
		goto o
	}
p:
	gC = m.G1
	if gC == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(a4)))
	cg = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	e = cf
	f = cg
	goto l
r:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = 0
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = i
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = j
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 8
	m.StepsLeft = b
	return 0
m:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	a5 = co
	goto n
o:
	cp = m.G1
	if cp == 2 {
		goto s
	}
	D = e
	an = x
	a6 = x
	a7 = x
	ao = x
	u = f
t:
	cA = m.G1
	if cA == 2 {
		goto u
	}
	h = x
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	aq = a6
	d = a7
x:
	cJ = m.G1
	a9 = 0
	if base.B2i32(cJ == a9)|base.B2i32(h == a9) != 0 {
		goto y
	}
	c = an
z:
	dk = m.G1
	if dk == 0 {
		goto A
	}
	y = aq
	s = ao
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 1) != 0 {
		goto C
	}
D:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	X = D
F:
	dr = m.G1
	if dr == 0 {
		goto G
	}
	Y = X
	ay = y
	v = u
H:
	du = m.G1
	if du == 0 {
		goto I
	}
	aA = ay
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	dx = m.G1
	if dx == 0 {
		goto M
	}
	G = aA
N:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	aa = Y
	t = s
P:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 3) != 0 {
		goto Q
	}
	bn = aa
R:
	dD = m.G1
	if dD == 0 {
		goto S
	}
	ab = bn
	A = c
T:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	N = G
V:
	er = m.G1
	if er != 0 {
		goto W
	}
	af = d + 16
X:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	e5 = m.G1
	if e5 == 0 {
		goto aa
	}
	aM = af
ab:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 6) != 0 {
		goto ac
	}
ad:
	fC = m.G1
	if fC == 0 {
		goto ae
	}
	bY = aM
	aQ = A
	aR = N
	aS = t
	aT = v
af:
	fD = m.G1
	if fD == 0 {
		goto ag
	}
	ak = bY
ah:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	fH = m.G1
	if fH == 0 {
		goto ak
	}
	P = ak
	B = aQ
	Q = aR
	R = aS
	S = aT
c:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 8) != 0 {
		goto al
	}
am:
	fK = m.G1
	if fK == 0 {
		goto an
	}
	aU = e
	aV = f
	aW = P
	al = B
	aX = Q
	am = d
	aY = R
	aZ = S
ao:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(h == 9) != 0 {
		goto ap
	}
	bZ = aW
aq:
	fO = m.G1
	if fO == 0 {
		goto ar
	}
	a0 = bZ
as:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 10) != 0 {
		goto at
	}
au:
	gr = m.G1
	if gr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 24
	ct = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(z)))
	cv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+12))
	D = cu
	an = cz
	a6 = cv
	a7 = cw
	ao = cx
	u = cy
	goto t
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = r
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = p
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 24
	gB = m.G1
	if gB == 1 {
		goto r
	}
	goto p
u:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	h = cG
	goto v
w:
	cI = m.G0
	ap = cI - 112
	m.G0 = ap
	a8 = ap + 16
	base.MemoryFill(m, a8, int32(0), int32(80))
	aq = a8
	d = ap
	goto x
y:
	V = 0
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	ar = V
	as = 96
	W = 18073836
	ba = V
	bb = V
ax:
	cU = m.G1
	if cU == 2 {
		goto ay
	}
	bc = V
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	au = ba
	av = bb
aB:
	c6 = m.G1
	be = 0
	if base.B2i32(c6 == be)|base.B2i32(bc == be) != 0 {
		goto aC
	}
	bf = W
aD:
	c9 = m.G1
	if c9 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dj = m.G1
	if dj == 1 {
		i = e
		j = f
		k = D
		l = an
		n = aq
		o = d
		p = ao
		q = u
		r = 0
		goto a
	}
	c = bg
	goto z
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	cQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ar = cP
	as = cQ
	W = cR
	ba = cT
	bb = cS
	goto ax
aF:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bg = 0
	goto d
ay:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bc = c0
	goto az
aA:
	c2 = m.G0
	at = c2 - 16
	m.G0 = at
	bd = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bd
	c3 = *(*int32)(unsafe.Add(a, uint32(bd+28)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+12)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+328)))
	au = c5
	av = at
	goto aB
aC:
	m.StepsLeft = b - 1
	c7 = Fn4473(m, au, ar, as, W)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aF
	}
	bf = c7
	goto aD
aE:
	m.G0 = av + 16
	bg = bf
	goto d
A:
	aw = c + 20
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if dl&1 != 0 {
		goto aG
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	bh = dm
aH:
	y = bh
	s = aw
	goto B
aG:
	bh = aw
	goto aH
C:
	ax = 1
	m.StepsLeft = b - 1
	Fn6544(m, D, u, ax, c)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == ax {
		i = e
		j = f
		k = D
		l = c
		n = y
		o = d
		p = s
		q = u
		r = ax
		goto a
	}
	goto D
E:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(y+33))))
	X = dq & 32
	goto F
G:
	if X != 0 {
		bY = X
		aQ = c
		aR = y
		aS = s
		aT = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = c
	ds = base.B2i32(c == 0)
	if c == 0 {
		P = ds
		B = c
		Q = y
		R = s
		S = u
		goto c
	}
	bi = c & 3
	if bi != 0 {
		P = bi
		B = c
		Q = y
		R = s
		S = u
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	dt = base.B2i32(bj&31 != 12)
	if bj&31 != 12 {
		P = dt
		B = c
		Q = y
		R = s
		S = u
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bl = bk & -2
	Y = bl
	ay = bl
	v = bk
	goto H
I:
	Z = ay
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18073836 {
		G = Z
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if az != 0 {
		Z = az
		goto aI
	}
	aA = az
	goto J
K:
	m.StepsLeft = b - 1
	Fn4018(m, Y, 18073836)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = e
		j = f
		k = Y
		l = c
		n = aA
		o = d
		p = s
		q = v
		r = 2
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if v&1 == 0 {
		goto aJ
	}
	bm = s
aK:
	aa = d + 12
	t = bm
	goto P
aJ:
	dz = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = dz
	goto aK
Q:
	m.StepsLeft = b - 1
	dB = Fn4147(m, 3635, c, aa)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = e
		j = f
		k = aa
		l = c
		n = G
		o = d
		p = t
		q = v
		r = 3
		goto a
	}
	bn = dB
	goto R
S:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bo != 0 {
		aU = e
		aV = f
		aW = bo
		al = c
		aX = G
		am = d
		aY = t
		aZ = v
		goto ao
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	ab = d + 16
	A = dE
	goto T
U:
	dG = m.G1
	if dG == 2 {
		goto aL
	}
	bp = x
	g = t
	bq = x
	ac = ab
	ad = 80
aM:
	dQ = m.G1
	if dQ == 2 {
		goto aN
	}
	aB = x
aO:
	dX = m.G1
	if dX == 0 {
		goto aP
	}
	aC = bp
	I = bq
aQ:
	dY = m.G1
	bt = 0
	if base.B2i32(dY == bt)|base.B2i32(aB == bt) != 0 {
		goto aR
	}
	aD = aC
aS:
	d1 = m.G1
	if d1 == 0 {
		goto aT
	}
	aG = aD
	bC = g
aU:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aB == 1) != 0 {
		goto aV
	}
aW:
	eg = m.G1
	if eg == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eq = m.G1
	if eq == 1 {
		i = e
		j = f
		k = ab
		l = A
		n = G
		o = d
		p = t
		q = v
		r = 4
		goto a
	}
	N = bH
	goto V
aL:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(H)))
	dM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bp = dP
	g = dL
	bq = dN
	ac = dO
	ad = dM
	goto aM
f:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bG
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = I
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	bH = 0
	goto e
aN:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aB = dW
	goto aO
aP:
	br = m.G0
	bs = br - 96
	m.G0 = bs
	aC = br
	I = bs
	goto aQ
aR:
	m.StepsLeft = b - 1
	dZ = Fn6555(m, g, I, ac, ad)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bE = aC
		bF = g
		bG = 0
		goto f
	}
	aD = dZ
	goto aS
aT:
	if aD < 0 {
		goto aY
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(g+32))))
	if d3&1 != 0 {
		goto aZ
	}
	by = 44
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF == 2 {
		J = by
		K = g
		goto b
	}
	bz = aF + 16
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if ea&32 != 0 {
		goto a0
	}
	bA = bz
a1:
	if bA == 0 {
		J = by
		K = g
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if bB != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
a3:
	ec = *(*int32)(unsafe.Add(a, _consts[58]))
	J = ec
	K = bB
b:
	aG = J
	bC = K
	goto aU
aY:
	d2 = *(*int32)(unsafe.Add(a, _consts[58]))
	J = d2
	K = g
	goto b
aZ:
	bu = *(*int32)(unsafe.Add(a, uint32(g)))
	bv = bu + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+1)))
	if d4&32 != 0 {
		goto a4
	}
	ae = bv
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(g+20)))
	d6 = m.G0
	w = d6 - 32
	m.G0 = w
	aE = ae
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	switch d7 {
	case 0:
		goto a7
	default:
	case 9, 10, 32:
		goto a8
	}
	if bw != 0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w))) = 16908811
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
ba:
	d9 = *(*int32)(unsafe.Add(a, _consts[58]))
	bx = d9
bb:
	m.G0 = w + 32
	J = bx
	K = g
	goto b
a4:
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	ae = d5
	goto a5
a7:
	bx = 44
	goto bb
a8:
	aE = aE + 1
	goto a6
a9:
	d8 = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = d8
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 16908811
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	goto ba
a0:
	eb = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = eb
	goto a1
a2:
	*(*int32)(unsafe.Add(a, _consts[58])) = 58
	goto a3
aV:
	m.StepsLeft = b - 1
	ee = Fn6555(m, I, 0, ac, ad)
	a = m.M
	b = m.StepsLeft
	bD = 1
	ef = m.G1
	if ef == bD {
		bE = aG
		bF = bC
		bG = bD
		goto f
	}
	goto aW
aX:
	m.G0 = I + 96
	bH = aG
	goto e
W:
	af = ab
	goto X
Y:
	bI = 0
	et = m.G1
	if et == 2 {
		goto bc
	}
	ag = t
	O = af
	bJ = bI
bd:
	eB = m.G1
	if eB == 2 {
		goto be
	}
	aI = bI
bf:
	eI = m.G1
	if eI == 0 {
		goto bg
	}
	ah = bJ
bh:
	eK = m.G1
	if eK == 0 {
		goto bi
	}
	ai = ah
bj:
	eM = m.G1
	bL = 0
	if base.B2i32(eM == bL)|base.B2i32(aI == bL) != 0 {
		goto bk
	}
bl:
	eO = m.G1
	if eO == 0 {
		goto bm
	}
	bM = ai
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	aJ = bM
bp:
	eQ = m.G1
	if eQ == 0 {
		goto bq
	}
	aK = ag
br:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aI == 1) != 0 {
		goto bs
	}
bt:
	eU = m.G1
	if eU == 0 {
		goto bu
	}
g:
	e4 = m.G1
	if e4 == 1 {
		i = e
		j = f
		k = af
		l = A
		n = N
		o = d
		p = t
		q = v
		r = 5
		goto a
	}
	goto Z
bc:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 12
	ex = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(aH)))
	ez = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ag = ey
	O = ez
	bJ = eA
	goto bd
h:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bQ
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bO
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bP
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto g
be:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aI = eH
	goto bf
bg:
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	ah = base.B2i32(eJ == 0)
	goto bh
bi:
	if ah != 0 {
		bM = ah
		goto bn
	}
	m.StepsLeft = b - 1
	eL = Fn9834(m, O, 16825621)
	a = m.M
	b = m.StepsLeft
	bK = *(*int32)(unsafe.Add(a, _consts[58]))
	if eL == 0 {
		aJ = bK
		goto bp
	}
	ai = bK
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn4094(m, ai, O)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bO = ag
		bP = ai
		bQ = 0
		goto h
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	goto g
bq:
	eR = *(*int32)(unsafe.Add(a, uint32(ag+92)))
	aK = eR
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4095(m, aJ, aK)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eT = m.G1
	if eT == bN {
		bO = aK
		bP = aJ
		bQ = bN
		goto h
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bR = d + 108
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bR
	e6 = *(*int32)(unsafe.Add(a, uint32(bR)))
	aM = e6
	goto ab
ac:
	e8 = m.G1
	if e8 == 2 {
		goto bv
	}
	aj = N
	aN = A
bw:
	ff = m.G1
	if ff == 2 {
		goto bx
	}
	aO = 0
by:
	fm = m.G1
	bT = 0
	if base.B2i32(fm == bT)|base.B2i32(aO == bT) != 0 {
		goto bz
	}
	aP = aj
bA:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aO == 1) != 0 {
		goto bB
	}
bC:
	fr = m.G1
	if fr == 0 {
		goto bD
	}
bE:
	fB = m.G1
	if fB == 1 {
		i = e
		j = f
		k = aM
		l = A
		n = N
		o = d
		p = t
		q = v
		r = 6
		goto a
	}
	goto ad
bv:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 8
	fc = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bS)))
	fe = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	aj = fd
	aN = fe
	goto bw
i:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bW
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = aN
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	goto bE
bx:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aO = fl
	goto by
bz:
	m.StepsLeft = b - 1
	fn = Fn4093(m, aj, aN)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bV = aj
		bW = 0
		goto i
	}
	aP = fn
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4121(m, aP)
	a = m.M
	b = m.StepsLeft
	bU = 1
	fq = m.G1
	if fq == bU {
		bV = aP
		bW = bU
		goto i
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	fE = *(*int32)(unsafe.Add(a, _consts[22]))
	ak = fE
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3992(m, ak, 16896166, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		i = e
		j = f
		k = ak
		l = aQ
		n = aR
		o = d
		p = aS
		q = aT
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	Fn4019(m, B, 16858555)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = e
		j = f
		k = P
		l = B
		n = Q
		o = d
		p = R
		q = S
		r = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	m.StepsLeft = b - 1
	fM = Fn6553(m, al)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = aU
		j = aV
		k = aW
		l = al
		n = aX
		o = am
		p = aY
		q = aZ
		r = 9
		goto a
	}
	bZ = fM
	goto aq
ar:
	fP = *(*int32)(unsafe.Add(a, uint32(am)+12))
	a0 = fP
	goto as
at:
	a1 = 0
	fR = m.G1
	if fR == 2 {
		goto bF
	}
	T = a0
	b1 = a1
bG:
	fY = m.G1
	if fY == 2 {
		goto bH
	}
	a2 = a1
bI:
	f5 = m.G1
	if f5 == 0 {
		goto bJ
	}
	U = b1
	b3 = a1
bK:
	f7 = m.G1
	if f7 == 0 {
		goto bL
	}
bM:
	f8 = m.G1
	b4 = 0
	if base.B2i32(f8 == b4)|base.B2i32(a2 == b4) != 0 {
		goto bN
	}
bO:
	ga = m.G1
	if ga == 0 {
		goto bP
	}
bQ:
	gb = m.G1
	if gb == 0 {
		goto bR
	}
	a3 = U
bS:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(a2 == 1) != 0 {
		goto bT
	}
bU:
	gf = m.G1
	if gf == 0 {
		goto bV
	}
bW:
	gq = m.G1
	if gq == 1 {
		i = aU
		j = aV
		k = a0
		l = al
		n = aX
		o = am
		p = aY
		q = aZ
		r = 10
		goto a
	}
	goto au
bF:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 8
	fV = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(b0)))
	fX = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	T = fW
	b1 = fX
	goto bG
j:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = b7
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = T
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = b6
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 8
	goto bW
bH:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	a2 = f4
	goto bI
bJ:
	f6 = m.G0
	b2 = f6 - 16
	m.G0 = b2
	U = b2
	b3 = base.B2i32(4294967287 < uint32(T-9))
	goto bK
bL:
	if b3 != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn4012(m, 16905189, U)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		b6 = U
		b7 = 0
		goto j
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	gc = Fn4126(m)
	a = m.M
	b = m.StepsLeft
	a3 = gc
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn4141(m, a3, T)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	ge = m.G1
	if ge == b5 {
		b6 = a3
		b7 = b5
		goto j
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6629(m *base.Module, l0 int32) {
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
	y = 4167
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
	dw = Fn3399(m, cu)
	a = m.M
	d = m.StepsLeft
	if dw == 0 {
		goto x
	}
d:
	goto aO
aV:
	du = *(*int32)(unsafe.Add(a, _consts[53]))
	if du != 0 {
		goto d
	}
	m.StepsLeft = d - 1
	dv = Fn6637(m)
	a = m.M
	d = m.StepsLeft
	if dv != 0 {
		goto d
	}
	goto x
aP:
	bg = 1
	m.StepsLeft = d - 1
	Fn8492(m, k, y, K, bg)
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
	Fn8492(m, k, 4671, au, av)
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
	Fn6629(m, P)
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
		bs = 16929022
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
	c = 16837002
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	goto aD
D:
	c = bs
	goto a
bu:
	ep = *(*int32)(unsafe.Add(a, uint32(ay<<2)+uint32(_consts[68])))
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
	br = 16936913
bx:
	c = br
	goto a
bs:
	c = 16929868
	goto a
bt:
	c = 16935485
	goto a
br:
	c = 16917962
	goto a
bq:
	c = 16922349
	goto a
bp:
	c = 16927736
	goto a
bo:
	c = 16924541
	goto a
bn:
	c = 16924734
	goto a
bm:
	c = 16928626
	goto a
bl:
	c = 16928257
	goto a
bk:
	c = 16925098
	goto a
bj:
	c = 16925806
	goto a
bi:
	c = 16914295
	goto a
bh:
	c = 16926566
	goto a
bf:
	c = 16929576
	goto a
be:
	c = 16924550
	goto a
bd:
	c = 16916942
	goto a
bc:
	c = 16926534
	goto a
bb:
	c = 16914009
	goto a
ba:
	c = 16922032
	goto a
a9:
	c = 16926946
	goto a
a8:
	c = 16917082
	goto a
a7:
	c = 16929499
	goto a
a6:
	c = 16917906
	goto a
a5:
	c = 16917066
	goto a
bv:
	c = 16936913
	goto a
bw:
	br = bq
	goto bx
aE:
	m.StepsLeft = d - 1
	Fn4012(m, 16815433, p)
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
	e1 = Fn3567(m, n)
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
	e4 = Fn3574(m, aH)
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
	e9 = Fn7539(m, T, aJ, aI)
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
	fr = *(*int32)(unsafe.Add(a, _consts[53]))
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
	fs = *(*int32)(unsafe.Add(a, _consts[46]))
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
	fV = Fn8477(m, ad)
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
	gb = *(*int32)(unsafe.Add(a, _consts[53]))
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
	gc = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn8492(m, ah, 4668, ah, cs)
	a = m.M
	d = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		goto cy
	}
	goto s
	goto s
}
func Fn6644(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, b1, b2, b3, b4, b5, o, b6, b7, b8, b9, ca, cb, d, aD, aE int32
	var aF, aG, aH, cc, cd, ce, cf, cg, ch, ci, p, cj, ck, aI, aJ, aK int32
	var cl, cm, R, S, T, k, U, cn, aL, co, cp, q, cq, cr, A, cs int32
	var ct, V, r, cu, cv, cw, cx, cy, cz, B, cA, cB, cC, cD, cE, aj int32
	var aM, aN, l, W, cF, cG, cH, cI, cJ, cK, cL, aO, cM, aP, aQ, cN int32
	var h, C, aR, cO, ak, aS, cP, al, am, aT, cQ, X, cR, aU, cS, cT int32
	var an, cU, aV, cV, s, Y, D, Z, aW, cW, aX, aY, E, aZ, a0, a1 int32
	var cX, a2, a3, a4, a5, ao, cY, a6, a7, a8, a9, ba, cZ, c0, bb, c1 int32
	var f, c2, c3, bc, aa, c4, c5, c6, c7, c8, c9, da, F, db, dc, dd int32
	var bd, be, de, ap, df, bf, g, ab, dg, bg, dh, bh, G, di, dj, dk int32
	var ac, dl, dm, bi, t, ad, dn, do, dp, dq, ae, u, af, dr, bj, ds int32
	var dt, du, dv, dw, v, dx, dy, dz, dA, dB, dC, bk, w, H, i, bl int32
	var bm, dD, dE, dF, dG, dH, dI, dJ, aq, dK, dL, bn, bo, bp, e, bq int32
	var I, ar, dM, ag, br, as, dN, dO, bs, bt, at, au, bu, dP, bv, av int32
	var bw, dQ, bx, x, ah, J, ai, by, dR, bz, bA, K, bB, bC, bD, dS int32
	var bE, bF, bG, bH, aw, dT, bI, bJ, bK, bL, bM, dU, dV, bN, dW, n int32
	var dX, bO, ax, dY, bP, dZ, d0, j, d1, d2, d3, bQ, d4, d5, bR, bS int32
	var d6, d7, d8, d9, ea, eb, y, ec, ed, ee, ef, eg, eh, bT, ay, bU int32
	var bV, ei, bW, ej, az, ek, bX, bY, bZ, b0, el, aA, em, aB, en, eo int32
	var ep, aC, eq, er, L, N, O, P, Q, es, et, eu, ev, ew, ex, z int32
	var ey, ez, eA int32
	_, _ = d3, eo
	c = 0
	b1 = m.G1
	if b1 == 2 {
		goto v
	}
	d = l0
	aD = c
	aE = c
	aF = c
	aG = c
	aH = c
w:
	cc = m.G1
	if cc == 2 {
		goto x
	}
	p = c
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	R = aD
	S = aE
	T = aF
	k = aG
	U = aH
A:
	cn = m.G1
	aL = 0
	if base.B2i32(cn == aL)|base.B2i32(p == aL) != 0 {
		goto B
	}
	q = T
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
	A = S
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	V = R
	r = U
G:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	ap = V
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	g = ap
	ab = A
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	G = ab
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	ac = g
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	bi = ac
Q:
	t = bi
	ad = G
f:
	dn = m.G1
	if dn == 0 {
		goto R
	}
	ae = ad
	u = q
	af = r
S:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	bT = t
	ay = ae
	bU = u
	bV = af
W:
	ei = m.G1
	if ei == 0 {
		goto X
	}
	aB = bT
Y:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(p == 4) != 0 {
		goto Z
	}
aa:
	aC = aB
l:
	eq = m.G1
	if eq == 0 {
		goto ab
	}
g:
	er = m.G1
	if er == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(o)))
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = b6
	aD = cb
	aE = b7
	aF = ca
	aG = b8
	aH = b9
	goto w
d:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = Q
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = O
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
x:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	p = ci
	goto y
z:
	ck = m.G0
	aI = ck - 16
	m.G0 = aI
	aJ = d + 12
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 10
	aK = d + 4
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	R = aK
	S = cm
	T = cl
	k = aI
	U = aJ
	goto A
B:
	m.StepsLeft = b - 1
	co = Fn8469(m, S, T)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		L = R
		N = S
		O = T
		P = U
		Q = 0
		goto d
	}
	q = co
	goto C
D:
	cr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	A = cr
	goto E
F:
	if A != 0 {
		ct = *(*int32)(unsafe.Add(a, uint32(R)))
		V = ct
		r = k + 12
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = q
	goto g
H:
	cv = m.G1
	if cv == 2 {
		goto ad
	}
	aj = V
	aM = c
	aN = c
	l = A
	W = r
ae:
	cF = m.G1
	if cF == 2 {
		goto af
	}
	aO = c
ag:
	cM = m.G1
	if cM == 0 {
		goto ah
	}
	h = aj
	C = aM
	aR = aN
ai:
	cO = m.G1
	if cO == 0 {
		goto aj
	}
	am = aR
	aT = c
ak:
	cQ = m.G1
	if cQ == 0 {
		goto al
	}
	X = h
am:
	cR = m.G1
	aU = 0
	if base.B2i32(cR == aU)|base.B2i32(aO == aU) != 0 {
		goto an
	}
	an = X
ao:
	cU = m.G1
	if cU == 0 {
		goto ap
	}
	aV = an
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
	bc = l
as:
	aa = bc
h:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	be = 1
	de = m.G1
	if de == be {
		L = V
		N = A
		O = q
		P = r
		Q = be
		goto d
	}
	ap = bd
	goto I
ad:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(B)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+16))
	aj = cA
	aM = cE
	aN = cD
	l = cB
	W = cC
	goto ae
au:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(F))) = X
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = C
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bd = 0
	goto m
af:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aO = cL
	goto ag
ah:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	cN = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	h = cN
	C = aQ
	aR = aP
	goto ai
aj:
	if h == 0 {
		goto av
	}
	if h&3 != 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&31 != 26 {
		goto i
	}
	if ak&127002 == 53274 {
		goto i
	}
	if ak&131072 != 0 {
		goto aw
	}
	aS = 1610612736
ax:
	al = aS
ay:
	am = al
	aT = base.B2i32(al&67108864 == 0)
	goto ak
av:
	aa = 0
	goto h
i:
	cP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	al = cP
	goto ay
aw:
	aS = 1879048193
	goto ax
al:
	if aT != 0 {
		aV = h
		goto aq
	}
	X = h + 12
	goto am
an:
	m.StepsLeft = b - 1
	cS = Fn7463(m, X, l, W)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto au
	}
	an = cS
	goto ao
ap:
	aa = base.B2i32(an != 0)
	goto h
ar:
	s = 0
	if 174 < uint32(l) {
		goto az
	}
	Y = l
aA:
	D = *(*int32)(unsafe.Add(a, _consts[69]))
	Z = D + am&524287*20
	aW = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if aW == 0 {
		goto n
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if uint32(cW) < 10 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, _consts[70]))
	aY = aX + aW<<4 - 16
	if aY == 0 {
		f = s
		goto a
	}
	E = aY
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if Y != aZ {
		goto aC
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E+4)))
	a9 = D + cX&524287*20
aD:
	ba = 20
	cZ = base.I32_div_s(a9-D, ba)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(D+cZ&524287*ba+16))))
	bb = 1
	c1 = c0 - bb
	*(*uint8)(unsafe.Add(a, uint32(C+15))) = uint8(c1)
	f = bb
a:
	if f == 0 {
		aa = f
		goto h
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+15)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2<<2+aV+12)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c3
	bc = f
	goto as
az:
	Y = int32(uint32(l) >> 4)
	goto aA
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if a4 == 524287 {
		f = s
		goto a
	}
	a5 = a4
	ao = Z
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if cY == Y {
		a9 = ao
		goto aD
	}
	a6 = 524287
	a7 = D + a5&a6*20
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	if a8 != a6 {
		a5 = a8
		ao = a7
		goto aE
	}
	f = s
	goto a
aF:
	f = s
	goto a
o:
	a3 = aX + a2<<4 - 16
	if a3 != 0 {
		E = a3
		goto aB
	}
	goto aF
aC:
	if uint32(Y) < uint32(aZ) {
		goto aG
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if a1 != 0 {
		a2 = a1
		goto o
	}
	f = s
	goto a
aG:
	a0 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if a0 == 0 {
		f = s
		goto a
	}
	a2 = a0
	goto o
at:
	m.G0 = C + 16
	bd = aa
	goto m
J:
	if ap == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = bf
	ab = base.B2i32(bf == 0)
	goto K
L:
	if ab != 0 {
		t = g
		ad = ab
		goto f
	}
	bg = g & 3
	if bg != 0 {
		t = g
		ad = bg
		goto f
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	bh = dh & 1
	if bh != 0 {
		t = g
		ad = bh
		goto f
	}
	G = d + 20
	goto M
N:
	m.StepsLeft = b - 1
	dj = Fn6659(m, g, 3715, G, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		L = g
		N = G
		O = q
		P = r
		Q = 2
		goto d
	}
	ac = dj
	goto O
P:
	if ac != 0 {
		bT = ac
		ay = G
		bU = q
		bV = r
		goto W
	}
	dm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = dm
	goto Q
R:
	do = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dp = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = dq
	u = dp
	af = do
	goto S
T:
	bj = 0
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	bk = bj
	w = t
	H = af
	i = ae
	bl = c
	bm = c
aI:
	dD = m.G1
	if dD == 2 {
		goto aJ
	}
	aq = c
aK:
	dK = m.G1
	if dK == 0 {
		goto aL
	}
	e = bk
	bq = bj
	I = bl
	ar = bm
aM:
	dM = m.G1
	if dM == 0 {
		goto aN
	}
	ax = i
aO:
	dY = m.G1
	bP = 0
	if base.B2i32(dY == bP)|base.B2i32(aq == bP) != 0 {
		goto aP
	}
aQ:
	d0 = m.G1
	if d0 == 0 {
		goto e
	}
	j = ax
b:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
aS:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aq == 1) != 0 {
		goto aT
	}
e:
	d5 = m.G1
	if d5 == 0 {
		goto aU
	}
p:
	ef = m.G1
	if ef == 1 {
		L = t
		N = ae
		O = u
		P = af
		Q = 3
		goto d
	}
	goto U
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 24
	dw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bk = dy
	w = dC
	H = dB
	i = dx
	bl = dz
	bm = dA
	goto aI
q:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bS
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bR
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = ar
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto p
aJ:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aq = dJ
	goto aK
aL:
	dL = m.G0
	bn = dL - 16
	m.G0 = bn
	bo = H + 12
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	bq = base.B2i32(bp == 0)
	I = bn
	ar = bo
	goto aM
aN:
	if bq != 0 {
		j = i
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ag == 0 {
		j = i
		goto b
	}
	br = e & 3
	if br == 0 {
		goto aV
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bt&67108864 != 0 {
		j = i
		goto b
	}
	at = bt
r:
	if ag&3 != 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if au&31 != 26 {
		goto j
	}
	if au&127002 == 53274 {
		goto j
	}
	if au&131072 != 0 {
		goto aW
	}
	bu = 1610612736
aX:
	bv = bu
aY:
	if at != bv {
		j = i
		goto b
	}
	if br != 0 {
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av&31 != 26 {
		goto k
	}
	if av&127002 == 53274 {
		goto k
	}
	if av&131072 != 0 {
		goto aZ
	}
	bw = 1610612736
a0:
	bx = bw
a1:
	x = 0
	if 174 < uint32(u) {
		goto a2
	}
	ah = u
a3:
	J = *(*int32)(unsafe.Add(a, _consts[69]))
	ai = J + bx&524287*20
	by = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	if by == 0 {
		goto s
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if uint32(dR) < 10 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, _consts[70]))
	bA = bz + by<<4 - 16
	if bA == 0 {
		n = x
		goto c
	}
	K = bA
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah != bB {
		goto a5
	}
	dS = *(*int32)(unsafe.Add(a, uint32(K+4)))
	bL = J + dS&524287*20
a6:
	bM = 20
	dU = base.I32_div_s(bL-J, bM)
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(J+dU&524287*bM+16))))
	bN = 1
	dW = dV - bN
	*(*uint8)(unsafe.Add(a, uint32(I+15))) = uint8(dW)
	n = bN
c:
	if n == 0 {
		j = i
		goto b
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(I)+15)))
	*(*int32)(unsafe.Add(a, uint32(e+dX<<2+12))) = w
	if w == 0 {
		goto e
	}
	bO = w & 3
	if bO != 0 {
		goto e
	}
	ax = bO
	goto aO
aV:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if base.B2i32(as&31 == 26)&base.B2i32(as&127002 != 53274) == 0 {
		goto a7
	}
	if as&131072 != 0 {
		goto a8
	}
	bs = 1610612736
a9:
	at = bs
	goto r
a7:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	if dN&4 != 0 {
		j = i
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(e+8)))
	at = dO
	goto r
a8:
	bs = 1879048193
	goto a9
j:
	dP = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	bv = dP
	goto aY
aW:
	bu = 1879048193
	goto aX
k:
	dQ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bx = dQ
	goto a1
aZ:
	bw = 1879048193
	goto a0
a2:
	ah = int32(uint32(u) >> 4)
	goto a3
s:
	bG = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	if bG == 524287 {
		n = x
		goto c
	}
	bH = bG
	aw = ai
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	if dT == ah {
		bL = aw
		goto a6
	}
	bI = 524287
	bJ = J + bH&bI*20
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	if bK != bI {
		bH = bK
		aw = bJ
		goto ba
	}
	n = x
	goto c
bb:
	n = x
	goto c
t:
	bF = bz + bE<<4 - 16
	if bF != 0 {
		K = bF
		goto a4
	}
	goto bb
a5:
	if uint32(ah) < uint32(bB) {
		goto bc
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if bD != 0 {
		bE = bD
		goto t
	}
	n = x
	goto c
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if bC == 0 {
		n = x
		goto c
	}
	bE = bC
	goto t
aP:
	m.StepsLeft = b - 1
	Fn4466(m, e, w)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bR = ax
		bS = 0
		goto q
	}
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = 0
	goto aS
aT:
	m.StepsLeft = b - 1
	d3 = Fn8469(m, j, H)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	d4 = m.G1
	if d4 == bQ {
		bR = j
		bS = bQ
		goto q
	}
	goto e
aU:
	m.G0 = I + 16
	goto p
V:
	eh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = eh
	aC = 1
	goto l
X:
	bW = 2
	ej = m.G0
	az = ej - 16
	m.G0 = az
	ek = *(*int32)(unsafe.Add(a, _consts[50]))
	bX = *(*int32)(unsafe.Add(a, _consts[53]))
	if bX != 0 {
		aA = bX
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if b0 == bZ {
		aA = bZ
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	aA = el
u:
	em = *(*int32)(unsafe.Add(a, uint32(ek+44)))
	m.G0 = az + 16
	if em == aA {
		aC = bW
		goto l
	}
	aB = bW
	goto Y
Z:
	m.StepsLeft = b - 1
	eo = Fn6660(m, ay)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		L = aB
		N = ay
		O = bU
		P = bV
		Q = 4
		goto d
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aC
	goto g
ac:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
}
func Fn7046(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ea, eb, ec, ed, ee, f, ef, eg, eh, ei, ej, ek, el, em, en int32
	var eo, ep, eq, er, es, et, c, b5, p, b6, T, q, r, be, s, t int32
	var b7, u, an, k, l, eu, ev, ew, ex, ey, ez, eA, n, eB, eC, ao int32
	var eD, ap, v, o, eE, eF, eG, aq, d, eH, b8, b9, eI, eJ, eK, eL int32
	var eM, ca, eN, eO, ar, cb, eP, bf, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var cc, eY, eZ, bg, e0, cd, e1, e2, bh, e3, e4, e5, e6, e7, e8, ce int32
	var e9, fa, fb, cf, fc, i, fd, fe, as, ff, cg, fg, fh, ch, fi, X int32
	var fj, fk, bi, fl, ci, cj, ck, cl, Y, Z, cm, fm, fn, fo, fp, fq int32
	var cn, fr, co, cp, bj, cq, fs, cr, at, aa, ft, cs, ct, au, av, fu int32
	var ab, fv, fw, fx, fy, fz, N, fA, fB, fC, fD, fE, fF, fG, bk, ac int32
	var bl, cu, cv, aw, ax, fH, fI, fJ, fK, fL, fM, fN, ay, fO, fP, cw int32
	var az, aA, fQ, fR, aB, fS, cx, cy, fT, fU, ad, fV, cz, aC, fW, cA int32
	var fX, cB, fY, U, fZ, cC, f0, cD, bm, bn, f1, f2, f3, bo, f4, bp int32
	var bq, br, bs, bt, f5, f6, f7, f8, f9, ga, O, gb, gc, gd, cE, ge int32
	var cF, cG, bu, h, gf, cH, cI, bv, gg, cJ, cK, cL, cM, cN, ae, P int32
	var cO, aD, gh, gi, gj, aE, gk, gl, cP, cQ, cR, aF, bw, bx, cS, by int32
	var cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, bz, aG, j, aH, aI, aJ int32
	var bA, aK, aL, V, gm, gn, gp, c3, c4, gq, gr, c5, aM, Q, gs, c6 int32
	var c7, c8, c9, W, aN, da, aO, aP, db, dc, gt, dd, bB, R, af, gu int32
	var gv, gw, gx, gy, gz, bC, gA, gB, gC, aQ, bD, bE, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, de, df, gL, gM, dg, gN, gO, gP, gQ, gR, gS, gT int32
	var bF, gU, gV, gW, dh, gX, aR, gY, bG, di, bH, dj, dk, dl, dm, bI int32
	var aS, bJ, aT, aU, aV, ag, gZ, g0, g1, ah, g2, aW, g3, dn, do, dp int32
	var ai, aj, ak, al, K, dq, am, L, g4, g5, bK, g6, dr, g7, ds, dt int32
	var du, aX, g8, g9, ha, bL, hb, hc, hd, he, hf, dv, hg, aY, hh, hi int32
	var hj, bM, hk, hl, dw, aZ, hm, dx, dy, dz, bN, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, hn, a0, ho, dL, dM, dN, hp, dO, bO, a1 int32
	var a2, S, a3, a4, a5, a6, a7, a8, a9, ba, hq, dP, bb, dQ, dR, bc int32
	var bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, hr, b1, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, hs, d4, ht, hu, hv, hw int32
	var hx, d5, hy, hz, b2, d6, hA, hB, hC, hD, hE, hF, hG, d7, hH, hI int32
	var bd, hJ, b3, b4, hK, d8, hL, hM, hN, hO, hP, hQ, hR, hS, d9, hT int32
	var hU, hV, hW, hX, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, hY, hZ, h0, h1, h2, h3, g, h4, h5, h6 int32
	e = 0
	ea = m.G1
	if ea == 2 {
		goto l
	}
	c = l0
	b5 = e
	p = e
	b6 = e
	T = e
	q = e
	r = e
	be = e
	s = e
	t = e
	b7 = e
	u = e
	an = e
	k = e
	l = e
m:
	eu = m.G1
	if eu == 2 {
		goto n
	}
	n = e
o:
	eB = m.G1
	if eB == 0 {
		goto p
	}
	ap = b5
	v = b6
	o = b7
q:
	eE = m.G1
	if eE == 0 {
		goto r
	}
	aq = ap
	d = be
s:
	eH = m.G1
	b8 = 0
	if base.B2i32(eH == b8)|base.B2i32(n == b8) != 0 {
		goto t
	}
	i = an
u:
	fd = m.G1
	if fd == 0 {
		goto v
	}
	as = aq
w:
	ff = m.G1
	if as != 0 {
		goto x
	}
	cg = 1
y:
	if cg != 0 {
		goto z
	}
	cq = T
A:
	fs = m.G1
	if fs == 0 {
		goto B
	}
	at = as
	aa = cq
C:
	ft = m.G1
	if ft == 0 {
		goto D
	}
	au = at
	av = aa
E:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	cF = u
G:
	cG = au
	bu = av
	h = cF
H:
	gf = m.G1
	if gf == 0 {
		goto I
	}
	bz = cG
	aG = p
	j = v
	aH = bu
	aI = q
	aJ = r
	bA = s
	aK = t
	aL = k
	V = l
J:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
L:
	gp = m.G1
	if gp == 0 {
		goto M
	}
	aM = bz
	Q = bA
N:
	gs = m.G1
	if gs == 0 {
		goto O
	}
	c6 = aM
	c7 = aG
	c8 = aI
	c9 = aJ
P:
	W = c6
	aN = c7
	da = aH
	aO = c8
	aP = c9
	db = aK
	dc = aL
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = m.G1
	if gt == 0 {
		goto R
	}
	bB = da
	R = db
	af = dc
S:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(n == 4) != 0 {
		goto T
	}
	aR = bB
U:
	gY = m.G1
	if gY == 0 {
		goto V
	}
	dj = W
	dk = aN
	dl = aO
	dm = aP
W:
	bI = dj
	aS = dk
	bJ = aR
	aT = dl
	aU = dm
	aV = R
	ag = af
X:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(n == 5) != 0 {
		goto Y
	}
	ah = bJ
Z:
	g2 = m.G1
	if g2 != 0 {
		goto aa
	}
	aW = base.B2i32(d <= 0)
ab:
	g3 = m.G1
	if g3 == 0 {
		goto ac
	}
	dn = aW
	do = aT
	dp = aU
	ai = Q
	aj = aV
	ak = i
	al = V
ad:
	K = dn
	dq = aS
	am = do
	L = dp
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = m.G1
	if g4 == 0 {
		goto af
	}
	bK = dq
ag:
	g6 = m.G1
	if g6 == 0 {
		goto ah
	}
	aX = bK
ai:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(n == 6) != 0 {
		goto aj
	}
	bL = aX
ak:
	hb = m.G1
	if hb == 0 {
		goto al
	}
	aY = bL
am:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(n == 7) != 0 {
		goto an
	}
	bM = aY
ao:
	hk = m.G1
	if hk != 0 {
		goto ap
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	dw = hl
aq:
	aZ = dw
ar:
	hm = m.G1
	if hm == 0 {
		goto as
	}
	dA = K
	dB = am
	dC = L
at:
	dD = dA
	dE = aZ
	dF = dB
	dG = dC
	dH = ai
	dI = aj
	dJ = ak
	dK = al
au:
	hn = m.G1
	if hn == 0 {
		goto av
	}
	dO = dD
aw:
	bO = dO
	a1 = dE
	a2 = j
	S = ah
	a3 = dF
	a4 = dG
	a5 = dH
	a6 = dI
	a7 = h
	a8 = dJ
	a9 = ag
	ba = dK
c:
	hq = m.G1
	if hq == 0 {
		goto ax
	}
	dR = bO
ay:
	bc = dR
	bP = a1
	bQ = a2
	bR = S
	bS = a3
	bT = a4
	bU = d
	bV = a5
	bW = a6
	bX = a7
	bY = a8
	bZ = a9
	b0 = ba
d:
	hr = m.G1
	if hr == 0 {
		goto az
	}
	b1 = bc
	dS = bP
	dT = bQ
	dU = bR
	dV = bS
	dW = bT
	dX = bU
	dY = bV
	dZ = bW
	d0 = bX
	d1 = bY
	d2 = bZ
	d3 = b0
aA:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(n == 8) != 0 {
		goto aB
	}
aC:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 60
	ee = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(f)+24))
	el = *(*int32)(unsafe.Add(a, uint32(f)+28))
	em = *(*int32)(unsafe.Add(a, uint32(f)+32))
	en = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+44))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	er = *(*int32)(unsafe.Add(a, uint32(f)+52))
	es = *(*int32)(unsafe.Add(a, uint32(f)+56))
	et = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c = ef
	b5 = eg
	p = eh
	b6 = ei
	T = et
	q = ej
	r = ek
	be = el
	s = em
	t = en
	b7 = eo
	u = ep
	an = eq
	k = er
	l = es
	goto m
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = J
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = I
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 60
	m.StepsLeft = b
	return 0
n:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	n = eA
	goto o
p:
	eC = m.G0
	ao = eC - 16
	m.G0 = ao
	eD = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 2
	ap = eD
	v = ao
	o = ao
	goto q
r:
	if ap != 0 {
		bc = ap
		bP = p
		bQ = v
		bR = T
		bS = q
		bT = r
		bU = be
		bV = s
		bW = t
		bX = u
		bY = an
		bZ = k
		b0 = l
		goto d
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	eG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aq = eF
	d = eG
	goto s
t:
	b9 = 0
	eI = m.G1
	if eI == 2 {
		goto aE
	}
	ar = aq
	cb = b9
aF:
	eP = m.G1
	if eP != 0 {
		goto aG
	}
	bf = 0
aH:
	eQ = m.G1
	eR = m.G1
	if eR == 2 {
		goto aI
	}
	cc = b9
aJ:
	if base.B2i32(eQ == 0)|base.B2i32(cc == 0) != 0 {
		goto aK
	}
	bg = ar
aL:
	e0 = m.G1
	if e0 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fc = m.G1
	if fc == 1 {
		w = aq
		x = p
		y = v
		z = T
		A = q
		B = r
		C = d
		D = s
		E = t
		F = u
		G = an
		H = k
		I = l
		J = 0
		goto a
	}
	i = cf
	goto u
aN:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ar
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bf
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 8
	cf = 0
	goto e
aE:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(ca)))
	eO = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	ar = eN
	cb = eO
	goto aF
aG:
	bf = cb
	goto aH
aI:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cc = eX
	goto aJ
aK:
	m.StepsLeft = b - 1
	eY = Fn3567(m, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto aN
	}
	bg = eY
	goto aL
aM:
	if bg < 0 {
		bh = bf
		goto f
	}
	cd = bg & 16777215
	e1 = *(*int32)(unsafe.Add(a, _consts[15]))
	if e1 <= cd {
		bh = 0
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(cd<<4)+uint32(_consts[16])))
	bh = e2
f:
	cf = bh
	goto e
v:
	fe = *(*int32)(unsafe.Add(a, uint32(i+8)))
	as = base.B2i32(fe != 1)
	goto w
x:
	cg = ff
	goto y
z:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(n == 1) != 0 {
		goto aO
	}
	X = T
aP:
	fj = m.G1
	if fj == 0 {
		goto aQ
	}
	cq = X
	goto A
aO:
	m.StepsLeft = b - 1
	fh = Fn4536(m, d, 8)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fi = m.G1
	if fi == ch {
		w = as
		x = p
		y = v
		z = T
		A = q
		B = r
		C = d
		D = s
		E = t
		F = u
		G = i
		H = k
		I = l
		J = ch
		goto a
	}
	X = fh
	goto aP
aQ:
	fk = base.B2i32(d <= 0)
	if d <= 0 {
		bO = fk
		a1 = p
		a2 = v
		S = X
		a3 = q
		a4 = r
		a5 = s
		a6 = t
		a7 = u
		a8 = i
		a9 = k
		ba = l
		goto c
	}
	bi = c + 36
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = fl & 8192
	cj = c + 28
	ck = c + 44
	cl = c + 48
	Y = 0
	Z = X
	cm = d
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ci != 0 {
		goto aS
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y+bi)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(cj)))
	cn = fq<<2 + bi
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(cn+Y)))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = fr
	co = Y + 4
	cp = Z + 8
	bj = cm - 1
	if bj != 0 {
		Y = co
		Z = cp
		cm = bj
		goto aR
	}
	bO = co
	a1 = ci
	a2 = cp
	S = X
	a3 = bi
	a4 = bj
	a5 = ck
	a6 = cj
	a7 = u
	a8 = cl
	a9 = k
	ba = l
	goto c
aS:
	fm = *(*int32)(unsafe.Add(a, uint32(ck)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm+Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = fo
	goto aT
B:
	cr = d << 1
	at = cr
	aa = base.B2i32(127 < uint32(cr))
	goto C
D:
	if aa == 0 {
		goto aU
	}
	if 536870912 <= uint32(at) {
		b1 = at
		dS = p
		dT = v
		dU = aa
		dV = q
		dW = r
		dX = d
		dY = s
		dZ = t
		d0 = u
		d1 = i
		d2 = k
		d3 = l
		goto aA
	}
	au = d << 4
	av = o + 12
	goto E
aU:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cs = d << 4
	ct = v - cs
	m.G0 = ct
	cG = cs
	bu = aa
	h = ct
	goto H
F:
	ab = 0
	fv = m.G1
	if fv == 2 {
		goto aV
	}
	bk = av
	ac = au
	bl = 1
	cu = ab
	cv = ab
	aw = ab
	ax = ab
aW:
	fH = m.G1
	if fH == 2 {
		goto aX
	}
	ay = ab
aY:
	fO = m.G1
	if fO == 0 {
		goto aZ
	}
	az = cu
	aA = cv
a0:
	fQ = m.G1
	if fQ == 0 {
		goto a1
	}
	aB = bk
a2:
	fS = m.G1
	cx = 0
	if base.B2i32(fS == cx)|base.B2i32(ay == cx) != 0 {
		goto a3
	}
a4:
	fU = m.G1
	if fU == 0 {
		goto a5
	}
	ad = aB
a6:
	fV = m.G1
	if fV == 0 {
		goto a7
	}
	aC = az
a8:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(ay == 1) != 0 {
		goto a9
	}
	U = aC
ba:
	fZ = m.G1
	if fZ == 0 {
		goto bb
	}
	bm = aw
	bn = ax
bc:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ay == 2) != 0 {
		goto bd
	}
	bo = ad
be:
	f4 = m.G1
	if f4 == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ge = m.G1
	if ge == 1 {
		w = au
		x = p
		y = v
		z = av
		A = q
		B = r
		C = d
		D = s
		E = t
		F = u
		G = i
		H = k
		I = l
		J = 2
		goto a
	}
	cF = cE
	goto G
aV:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 28
	fz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	fB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fD = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(N)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bk = fA
	ac = fG
	bl = fB
	cu = fC
	cv = fD
	aw = fE
	ax = fF
	goto aW
b:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = bt
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bp
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(O)+24)) = bs
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 28
	cE = 0
	goto g
aX:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	ay = fN
	goto aY
aZ:
	fP = m.G0
	cw = fP - 16
	m.G0 = cw
	az = base.B2i32(0 <= ac)
	aA = cw
	goto a0
a1:
	if az != 0 {
		ad = bk
		goto a6
	}
	fR = *(*int32)(unsafe.Add(a, _consts[22]))
	aB = fR
	goto a2
a3:
	cy = 0
	m.StepsLeft = b - 1
	Fn3992(m, aB, 16965469, cy)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		bp = aB
		bq = az
		br = aw
		bs = ax
		bt = cy
		goto b
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	cz = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cz
	aC = cz
	goto a8
a9:
	cA = 0
	m.StepsLeft = b - 1
	fX = Fn4458(m, aC, cA, 32794, 1610612736, cA, 16)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fY = m.G1
	if fY == cB {
		bp = ad
		bq = aC
		br = aw
		bs = ax
		bt = cB
		goto b
	}
	U = fX
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	cC = U + 12
	f0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(f0)
	cD = U + 4
	*(*int64)(unsafe.Add(a, uint32(cD))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = U
	bm = cC
	bn = cD
	goto bc
bd:
	m.StepsLeft = b - 1
	f2 = Fn4591(m, ac)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bp = ad
		bq = U
		br = bm
		bs = bn
		bt = 2
		goto b
	}
	bo = f2
	goto be
bf:
	*(*int32)(unsafe.Add(a, uint32(U+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(bn))) = bo
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(bl)
	m.G0 = aA + 16
	cE = bo
	goto g
I:
	cH = 0
	cI = base.B2i32(cH < d)
	if cI == cH {
		goto bg
	}
	bv = c + 36
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = gg & 8192
	cK = c + 28
	cL = c + 44
	cM = c + 48
	cN = 0
	ae = cN
	P = cN
	cO = d
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == 0 {
		goto bi
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cL)))
	aE = *(*int32)(unsafe.Add(a, uint32(gj+ae)))
	gk = base.B2i32(aE < 0)
	if aE < 0 {
		aF = P
		bw = aE
		bx = gk
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P<<3+h))) = aE
	gl = *(*int32)(unsafe.Add(a, uint32(cM)))
	cP = gl
bj:
	cQ = P<<3 + h + 8
	cR = *(*int32)(unsafe.Add(a, uint32(ae+cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	aF = P + 2
	bw = cR
	bx = cQ
h:
	cS = ae + 4
	by = cO - 1
	if by != 0 {
		ae = cS
		P = aF
		cO = by
		goto bh
	}
	cT = cS
	cU = cJ
	cV = aF
	cW = cK
	cX = bw
	cY = by
	cZ = cL
	c0 = bv
	c1 = bx
	c2 = cM
bk:
	bz = cT
	aG = cU
	j = cV
	aH = cW
	aI = cX
	aJ = cY
	bA = cZ
	aK = c0
	aL = c1
	V = c2
	goto J
bg:
	cT = cI
	cU = p
	cV = 0
	cW = bu
	cX = q
	cY = r
	cZ = s
	c0 = t
	c1 = k
	c2 = l
	goto bk
bi:
	aD = *(*int32)(unsafe.Add(a, uint32(ae+bv)))
	gh = base.B2i32(aD < 0)
	if aD < 0 {
		aF = P
		bw = aD
		bx = gh
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(P<<3+h))) = aD
	gi = *(*int32)(unsafe.Add(a, uint32(cK)))
	cP = bv + gi<<2
	goto bj
K:
	m.StepsLeft = b - 1
	Fn9823(m, h, j, 8, 3993)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		w = bz
		x = aG
		y = j
		z = aH
		A = aI
		B = aJ
		C = d
		D = bA
		E = aK
		F = h
		G = i
		H = aL
		I = V
		J = 3
		goto a
	}
	goto L
M:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = c3 + 16
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(c3)+1)))
	if gq&32 != 0 {
		goto bl
	}
	c5 = c4
bm:
	aM = base.B2i32(j <= 0)
	Q = c5
	goto N
bl:
	gr = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = gr
	goto bm
O:
	if aM != 0 {
		bI = aM
		aS = aG
		bJ = aH
		aT = aI
		aU = aJ
		aV = aK
		ag = aL
		goto X
	}
	c6 = h
	c7 = Q
	c8 = j
	c9 = 0
	goto P
R:
	dd = *(*int32)(unsafe.Add(a, uint32(W)))
	bB = dd
	R = Q + dd
	af = W + 4
	goto S
T:
	gv = m.G1
	if gv == 2 {
		goto bn
	}
	aQ = aN
	bD = R
	bE = i
bo:
	gD = m.G1
	gE = m.G1
	if gE == 2 {
		goto bp
	}
	de = 0
bq:
	if base.B2i32(gD == 0)|base.B2i32(de == 0) != 0 {
		goto br
	}
	dg = aQ
bs:
	gN = m.G1
	if gN == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gX = m.G1
	if gX == 1 {
		w = W
		x = aN
		y = j
		z = bB
		A = aO
		B = aP
		C = d
		D = Q
		E = R
		F = h
		G = i
		H = af
		I = V
		J = 4
		goto a
	}
	aR = dh
	goto U
bn:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 12
	gz = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(bC)))
	gB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	aQ = gA
	bD = gB
	bE = gC
	goto bo
bu:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = df
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bE
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 12
	dh = 0
	goto i
bp:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	de = gK
	goto bq
br:
	df = 0
	m.StepsLeft = b - 1
	gL = Fn7599(m, aQ, bD, bE, df)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bu
	}
	dg = gL
	goto bs
bt:
	dh = dg
	goto i
V:
	bG = aR + aP
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	di = W + 8
	bH = aO - 1
	if bH != 0 {
		W = di
		aN = R
		da = aR
		aO = bH
		aP = bG
		db = R
		dc = af
		goto Q
	}
	dj = di
	dk = R
	dl = bH
	dm = bG
	goto W
Y:
	m.StepsLeft = b - 1
	g0 = Fn4536(m, d, 8)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		w = bI
		x = aS
		y = j
		z = bJ
		A = aT
		B = aU
		C = d
		D = Q
		E = aV
		F = h
		G = i
		H = ag
		I = V
		J = 5
		goto a
	}
	ah = g0
	goto Z
aa:
	aW = bI
	goto ab
ac:
	if aW != 0 {
		dD = aW
		dE = aS
		dF = aT
		dG = aU
		dH = Q
		dI = aV
		dJ = i
		dK = V
		goto au
	}
	dn = ah
	do = d
	dp = 0
	ai = c + 36
	aj = c + 44
	ak = c + 28
	al = c + 48
	goto ad
af:
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bK = g5 & 32
	goto ag
ah:
	if bK == 0 {
		goto bv
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ds = *(*int32)(unsafe.Add(a, uint32(L+g7)))
	if 0 <= ds {
		du = ds
		goto j
	}
bw:
	dt = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	aZ = dt
	goto ar
j:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = du
	aX = o + 4
	goto ai
bv:
	dr = *(*int32)(unsafe.Add(a, uint32(c+L+36)))
	if dr < 0 {
		goto bw
	}
	du = dr
	goto j
aj:
	m.StepsLeft = b - 1
	g9 = Fn9820(m, aX, h, j, 8, 3993)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		w = K
		x = aX
		y = j
		z = ah
		A = am
		B = L
		C = d
		D = ai
		E = aj
		F = h
		G = ak
		H = ag
		I = al
		J = 6
		goto a
	}
	bL = g9
	goto ak
al:
	hc = *(*int32)(unsafe.Add(a, uint32(bL+4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = hc
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if hd&32 != 0 {
		goto bx
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ak)))
	dv = ai + hf<<2
by:
	hg = *(*int32)(unsafe.Add(a, uint32(dv+L)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hg
	aY = o + 4
	goto am
bx:
	he = *(*int32)(unsafe.Add(a, uint32(al)))
	dv = he
	goto by
an:
	m.StepsLeft = b - 1
	hi = Fn9820(m, aY, h, j, 8, 3993)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		w = K
		x = aY
		y = j
		z = ah
		A = am
		B = L
		C = d
		D = ai
		E = aj
		F = h
		G = ak
		H = ag
		I = al
		J = 7
		goto a
	}
	bM = hi
	goto ao
ap:
	dw = bM
	goto aq
as:
	dx = 4
	*(*int32)(unsafe.Add(a, uint32(K+dx))) = aZ
	dy = L + dx
	dz = K + 8
	bN = am - 1
	if bN != 0 {
		K = dz
		dq = aZ
		am = bN
		L = dy
		goto ae
	}
	dA = dz
	dB = bN
	dC = dy
	goto at
av:
	a0 = o + 12
	ho = *(*int32)(unsafe.Add(a, uint32(a0)))
	if ho == 0 {
		goto k
	}
	dL = *(*int32)(unsafe.Add(a, uint32(a0)))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = dM
	if dL == dM {
		goto k
	}
	dN = dL + 4
	hp = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int64)(unsafe.Add(a, uint32(dN))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, hp)
	a = m.M
	b = m.StepsLeft
k:
	dO = a0
	goto aw
ax:
	dP = c + 24
	bb = *(*int32)(unsafe.Add(a, uint32(dP)))
	if bb != 0 {
		goto bz
	}
	dQ = S
bA:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dQ
	if bb != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = d
	dR = S
	goto ay
bz:
	dQ = bb
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn4614(m, S)
	a = m.M
	b = m.StepsLeft
	bc = bb
	bP = a1
	bQ = a2
	bR = S
	bS = a3
	bT = a4
	bU = d
	bV = a5
	bW = a6
	bX = a7
	bY = a8
	bZ = a9
	b0 = ba
	goto d
az:
	m.G0 = o + 16
	m.StepsLeft = b
	return bc
aB:
	d4 = 0
	ht = m.G1
	if ht == 2 {
		goto bC
	}
	b2 = b1
	d6 = d4
bD:
	hA = m.G1
	if hA == 2 {
		goto bE
	}
	d7 = d4
bF:
	hH = m.G1
	if hH == 0 {
		goto bG
	}
	b3 = b2
	b4 = d6
bH:
	hK = m.G1
	d8 = 0
	if base.B2i32(hK == d8)|base.B2i32(d7 == d8) != 0 {
		goto bI
	}
bJ:
	hM = m.G1
	if hM == 0 {
		goto bK
	}
bL:
	hW = m.G1
	if hW == 1 {
		w = b1
		x = dS
		y = dT
		z = dU
		A = dV
		B = dW
		C = dX
		D = dY
		E = dZ
		F = d0
		G = d1
		H = d2
		I = d3
		J = 8
		goto a
	}
	goto aC
bC:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 8
	hx = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = *(*int32)(unsafe.Add(a, uint32(d5)))
	hz = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	b2 = hy
	d6 = hz
	goto bD
bM:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = b3
	*(*int32)(unsafe.Add(a, uint32(d9)+4)) = b4
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 8
	goto bL
bE:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	d7 = hG
	goto bF
bG:
	hI = m.G0
	bd = hI - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd))) = b2
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = 8
	hJ = *(*int32)(unsafe.Add(a, _consts[22]))
	b3 = hJ
	b4 = bd
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn3992(m, b3, 16958657, b4)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		goto bM
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7214(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dX = *(*int32)(unsafe.Add(a, _consts[21]))
	aW = dX
	goto aG
aH:
	aX = 0
	m.StepsLeft = b - 1
	dZ = Fn7526(m, aX, aX, am, aW)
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
	et = *(*int32)(unsafe.Add(a, _consts[21]))
	aZ = et
	goto aQ
aR:
	a0 = 0
	m.StepsLeft = b - 1
	ev = Fn7526(m, a0, a0, an, aZ)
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
	eN = Fn7564(m, g, aq, 4)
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
	eU = Fn7564(m, g, at, 4)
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
	e2 = Fn7564(m, g, au, cp)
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
	ft = *(*int32)(unsafe.Add(a, _consts[22]))
	aC = ft
	goto a8
a9:
	cw = 0
	m.StepsLeft = b - 1
	Fn3992(m, aC, 16965469, cw)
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
	cx = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cx
	aD = cx
	goto be
bf:
	cy = 0
	m.StepsLeft = b - 1
	fz = Fn4458(m, aD, cy, 32794, 1610612736, cy, 16)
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
	Fn4468(m)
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
	fE = Fn4591(m, Q)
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
	fV = Fn7212(m, E, z, c, k)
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
	f3 = Fn7212(m, V, U, c, cJ)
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
	Fn4614(m, ga)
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
	gc = Fn7527(m, g, 0)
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
	gf = Fn7527(m, i, 0)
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
func Fn7575(m *base.Module, l0 int32) int32 {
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
	fK = *(*int32)(unsafe.Add(a, _consts[53]))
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
	z = *(*int32)(unsafe.Add(a, _consts[20]))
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
	dz = Fn7531(m, aQ, b, aQ)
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
	bz = *(*int32)(unsafe.Add(a, _consts[46]))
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
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	d2 = Fn4459(m, aj, ag, ah, bE, ai, aV)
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
	Fn4460(m, p)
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
	Fn8430(m, c)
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
	ey = Fn3567(m, b)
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
	eB = *(*int32)(unsafe.Add(a, _consts[15]))
	if eB <= b9 {
		a1 = 0
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b9<<4)+uint32(_consts[16])))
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
	e6 = *(*int32)(unsafe.Add(a, _consts[22]))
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
	e8 = Fn4449(m)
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
	Fn4450(m, a6, 16890970, l)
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
	fd = Fn4591(m, aA)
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
	Fn4451(m)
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
	Fn4466(m, b, c)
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
	fL = *(*int32)(unsafe.Add(a, _consts[46]))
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
	Fn6629(m, aG)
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
	gl = Fn3567(m, c)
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
	gp = *(*int32)(unsafe.Add(a, _consts[15]))
	if gp <= cX {
		bl = 0
		goto r
	}
	gq = *(*int32)(unsafe.Add(a, uint32(cX<<4)+uint32(_consts[16])))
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
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dJ = *(*int32)(unsafe.Add(a, _consts[105]))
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
	dM = Fn7938(m, 16908248, 4)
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
	*(*int32)(unsafe.Add(a, _consts[105])) = bb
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
	dT = Fn3567(m, o)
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
	dW = *(*int32)(unsafe.Add(a, _consts[15]))
	if dW <= cg {
		bc = 0
		goto f
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cg<<4)+uint32(_consts[16])))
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
	d2 = Fn7539(m, am, an, al)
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16904048
	eb = *(*int32)(unsafe.Add(a, _consts[20]))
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
	ee = Fn7528(m, as)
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
	ei = Fn7512(m, 18725424, aa, Z)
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
	eI = Fn7605(m, ax)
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
	Fn7609(m, ay)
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
	eT = Fn3280(m, aA, az, aB, 0, P, 7)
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
	Fn3285(m, aC)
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
	fe = *(*int32)(unsafe.Add(a, _consts[106]))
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
	bs = 16893806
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
	fA = Fn7438(m, br, bs, ae)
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
	f8 = *(*int32)(unsafe.Add(a, _consts[65]))
	aP = f8
	aQ = cR ^ af - cR
	goto b5
b6:
	bA = 1
	m.StepsLeft = b - 1
	ga = Fn3251(m, aP, bA, bA)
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
	gH = Fn7434(m, aS, bF, bG, c1)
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
	hg = Fn8648(m, aX, bK, bL, bM, c6)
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
	hL = Fn7434(m, a0, bO, bP, db)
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
	h3 = *(*int32)(unsafe.Add(a, _consts[20]))
	a3 = h3
	goto aL
aM:
	m.StepsLeft = b - 1
	h5 = Fn7556(m, a3, o)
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
	ir = Fn8648(m, a6, bU, bV, bW, dh)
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
	iN = Fn6093(m, v, 5, 16860609, 3377)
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
func Fn7700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, dH, dI, dJ, dK, dL, y, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var s, z, q, b5, au, b6, b7, t, bg, dV, dW, dX, dY, dZ, d0, d1 int32
	var e, d2, d3, b8, d4, b9, ca, bh, av, A, d5, cb, bi, d6, cc, d7 int32
	var d8, ad, d9, cd, ce, ea, eb, bj, aw, d, ec, ax, cf, ed, cg, ch int32
	var ee, bk, J, u, K, ef, eg, ci, eh, X, ei, ay, ej, ek, el, em int32
	var cj, F, en, ck, az, aA, eo, ep, cl, aB, cm, eq, bl, bm, aC, bn int32
	var er, cn, aD, es, et, eu, ev, ew, aE, ex, ey, ez, eA, bo, co, cp int32
	var cq, eB, eC, eD, eE, eF, eG, eH, cr, eI, eJ, bp, ae, eK, L, eL int32
	var eM, eN, eO, eP, eQ, cs, eR, eS, bq, eT, ct, eU, br, eV, aF, bs int32
	var bt, bu, eW, cu, cv, eX, eY, eZ, e0, e1, e2, e3, e4, aG, e5, e6 int32
	var e7, e8, e9, af, aH, aI, aJ, aK, aL, fa, cw, fb, fc, aM, N, c int32
	var v, r, O, fd, aN, fe, cx, cy, ff, bv, fg, fh, fi, cz, G, aO int32
	var w, fj, fk, fl, bw, fm, P, B, fn, aP, fo, fp, fq, cA, fr, fs int32
	var cB, ag, ah, ft, cC, aQ, bx, aR, Y, by, fu, cD, fv, fw, fx, fy int32
	var fz, aS, fA, fB, fC, fD, aT, bz, bA, bB, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, cE, cF, cG, fM, fN, cH, fO, fP, fQ, fR, fS, fT, fU, aU int32
	var fV, fW, fX, cI, fY, bC, fZ, f0, Z, f1, Q, f2, f3, f4, f5, cJ int32
	var f6, f7, bD, f8, cK, f9, bE, ga, gb, cL, aa, gc, gd, cM, ge, gf int32
	var cN, cO, bF, gg, gh, ai, gi, cP, cQ, cR, gj, cS, cT, gk, bG, R int32
	var gl, gm, gn, aj, gp, ak, gq, bH, gr, bI, cU, cV, al, aV, aW, aX int32
	var am, gs, cW, gt, gu, gv, cX, an, gw, cY, cZ, gx, gy, bJ, gz, aY int32
	var aZ, gA, gB, gC, c0, bK, a0, a1, S, a2, a3, gD, c1, c2, c3, bL int32
	var gE, bM, gF, gG, gH, gI, gJ, bN, gK, gL, gM, ao, c4, c5, gN, gO int32
	var gP, gQ, gR, gS, gT, c6, gU, c7, gV, a4, a5, gW, c8, bO, gX, gY int32
	var T, gZ, bP, c9, g0, da, db, g1, g2, g3, g4, g5, g6, bQ, g7, g8 int32
	var g9, dc, ha, bR, hb, a6, H, p, U, a7, C, D, hc, dd, a8, V int32
	var hd, de, df, dg, bS, bT, he, hf, hg, bU, hh, bV, ab, hi, hj, hk int32
	var ac, hl, dh, di, bW, hm, hn, ho, a9, hp, dj, dk, hq, bX, dl, dm int32
	var ba, ap, bb, aq, hr, dn, hs, ht, hu, do, ar, hv, dp, dq, hw, hx int32
	var bY, hy, bc, bd, hz, hA, hB, dr, ds, dt, bZ, as, du, hC, dv, dw int32
	var hD, b0, hE, hF, hG, hH, hI, b1, hJ, hK, hL, at, dx, dy, hM, hN int32
	var hO, hP, hQ, hR, hS, dz, hT, dA, hU, be, bf, hV, dB, b2, hW, hX int32
	var W, hY, b3, dC, hZ, dD, dE, h0, h1, h2, h3, h4, h5, b4, h6, h7 int32
	var h8, dF, h9, dG, x, ia, f, g, h, i, j, k, l, n, o, ib int32
	var ic, id, ie, ig, ih, E, ii, ij, ik int32
	I = 0
	dH = m.G1
	if dH == 2 {
		goto t
	}
	s = l0
	z = l1
	q = l2
	b5 = I
	au = I
	b6 = I
	b7 = I
	t = I
	bg = I
u:
	dV = m.G1
	if dV == 2 {
		goto v
	}
	e = I
w:
	d2 = m.G1
	if d2 == 0 {
		goto x
	}
	bh = b5
	av = b6
	A = b7
y:
	d5 = m.G1
	if av != 0 {
		goto z
	}
	cb = 1
A:
	bi = 0
	d6 = m.G1
	if base.B2i32(d6 == bi)|base.B2i32(e == bi) != 0 {
		goto B
	}
	cc = bi
C:
	if cc != 0 {
		goto D
	}
	ad = bh
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aw = av
	d = bg
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
	bk = s
	J = ad
	u = au
	K = aw
I:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 1) != 0 {
		goto J
	}
	X = bk
K:
	ei = m.G1
	if ei != 0 {
		goto L
	}
	ay = base.B2i32(J&1 == 0)
M:
	ej = m.G1
	if ay|ej != 0 {
		goto N
	}
	F = J >> 1
O:
	en = m.G1
	if en == 0 {
		goto P
	}
	bl = X
	bm = ay
	aC = q
	bn = F
Q:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
S:
	e9 = m.G1
	if e9 == 0 {
		x = aC
		goto b
	}
	af = bl
	aH = bm
	aI = aC
	aJ = bn
	aK = u
	aL = K
h:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
U:
	fc = m.G1
	if fc == 0 {
		goto V
	}
	aM = af
	N = aH
	c = aI
	v = aJ
	r = aK
	O = aL
c:
	fd = m.G1
	if fd != 0 {
		goto W
	}
	aN = base.B2i32(r == 0)
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	G = aN
	aO = N
	w = O
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bw = t
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	P = aO
	B = bw
ad:
	fn = m.G1
	if fn == 0 {
		goto ae
	}
	aP = v
af:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	cA = aP
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
	cB = r
aj:
	ag = cA
	ah = cB
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	aR = G
	Y = P
	by = ag
am:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(e == 7) != 0 {
		goto an
	}
	bC = aR
ao:
	fZ = m.G1
	if fZ == 0 {
		goto ap
	}
	bG = bC
	R = by
aq:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	aj = ah
as:
	gp = m.G1
	if gp != 0 {
		goto at
	}
	ak = base.B2i32(R < 0)
au:
	gq = m.G1
	if gq == 0 {
		goto av
	}
	al = ak
	aV = Y
	aW = R
	aX = aj
	am = w
aw:
	gs = m.G1
	if aV != 0 {
		goto ax
	}
	cW = 1
ay:
	if cW != 0 {
		goto az
	}
	an = aW
aA:
	gw = m.G1
	if gw == 0 {
		goto aB
	}
	aY = aV
	aZ = c
aC:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(e == 10) != 0 {
		goto aD
	}
	c0 = an
aE:
	bK = al
	a0 = aY
	a1 = aZ
	S = c0
	a2 = aX
	a3 = am
i:
	gD = m.G1
	if gD == 0 {
		goto aF
	}
	bL = bK
aG:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 11) != 0 {
		goto aH
	}
	bR = a1
aI:
	hb = m.G1
	if hb == 0 {
		x = bR
		goto b
	}
	a6 = bL
	H = a0
	p = bR
	U = S
	a7 = a2
	C = a3
	D = B
d:
	hc = m.G1
	if hc == 0 {
		goto aJ
	}
	a8 = a6
	V = a7
aK:
	hd = m.G1
	if hd == 0 {
		goto aL
	}
	bT = a8
aM:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 12) != 0 {
		goto aN
	}
	bU = V
aO:
	hh = m.G1
	if hh == 0 {
		goto aP
	}
aQ:
	bV = bT
	ab = bU
aR:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(e == 13) != 0 {
		goto aS
	}
	ac = U
aT:
	hl = m.G1
	if hl == 0 {
		goto aU
	}
	bW = bV
aV:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(e == 14) != 0 {
		goto aW
	}
	a9 = bW
aX:
	hp = m.G1
	if hp == 0 {
		goto aY
	}
	ba = a9
	ap = H
	bb = ac
	aq = ab
aZ:
	hr = m.G1
	if ba != 0 {
		goto a0
	}
	dn = 1
a1:
	if dn != 0 {
		goto a2
	}
	ar = bb
a3:
	hv = m.G1
	if hv == 0 {
		goto a4
	}
	bc = ba
	bd = p
a5:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 16) != 0 {
		goto a6
	}
	dr = ar
a7:
	ds = bc
	dt = ap
	bZ = bd
	as = dr
	du = aq
a8:
	hC = m.G1
	dv = 0
	if base.B2i32(hC == dv)&base.B2i32(dv <= as+1073741824) != 0 {
		goto a9
	}
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(e == 17) != 0 {
		goto ba
	}
	dG = bZ
bb:
	x = dG
b:
	ia = m.G1
	if ia == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 36
	dL = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	s = dM
	z = dU
	q = dN
	b5 = dO
	au = dP
	b6 = dQ
	b7 = dR
	t = dS
	bg = dT
	goto u
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = o
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = n
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 36
	m.StepsLeft = b
	return 0
v:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	e = d1
	goto w
x:
	d3 = m.G0
	b8 = d3 - 16
	m.G0 = b8
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b9 = 127
	ca = int32(uint32(d4)>>22) & b9
	bh = ca
	av = base.B2i32(ca != b9)
	A = b8
	goto y
z:
	cb = d5
	goto A
B:
	cc = cb
	goto C
D:
	m.StepsLeft = b - 1
	d7 = Fn3567(m, q)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		f = s
		g = z
		h = q
		i = bh
		j = au
		k = av
		l = t
		n = bg
		o = 0
		goto a
	}
	ad = d7
	goto E
F:
	cd = 0
	if ad < cd {
		bj = cd
		goto j
	}
	ce = ad & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[15]))
	if ea <= ce {
		bj = 0
		goto j
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ce<<4)+uint32(_consts[16])))
	bj = eb
j:
	aw = base.B2i32(s <= 0)
	d = bj
	goto G
H:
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
	cf = 0
	ed = base.B2i32(s == 1)
	if s == 1 {
		aM = s
		N = z
		c = q
		v = cf
		r = ax
		O = ed
		goto c
	}
	cg = base.B2i32(s != 2)
	if s != 2 {
		af = s
		aH = z
		aI = q
		aJ = cf
		aK = ax
		aL = cg
		goto h
	}
	ch = z + 4
	ee = *(*int32)(unsafe.Add(a, uint32(ch)))
	bk = ch
	J = ee
	u = ax
	K = cg
	goto I
J:
	m.StepsLeft = b - 1
	eg = Fn7600(m, q, d)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eh = m.G1
	if eh == ci {
		f = bk
		g = z
		h = q
		i = J
		j = u
		k = K
		l = t
		n = d
		o = ci
		goto a
	}
	X = eg
	goto K
L:
	ay = z
	goto M
N:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(e == 2) != 0 {
		goto bd
	}
	cj = J
be:
	F = cj
	goto O
bd:
	m.StepsLeft = b - 1
	el = Fn5900(m, J)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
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
	cj = el
	goto be
P:
	ck = 0
	az = base.B2i32(ck <= F)
	if az == ck {
		goto bf
	}
	ep = base.B2i32(F <= X)
	if F <= X {
		aM = ep
		N = az
		c = q
		v = F
		r = u
		O = K
		goto c
	}
	cl = F
bg:
	aB = 2
	if u == 0 {
		x = aB
		goto b
	}
	if u&3 != 0 {
		x = aB
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(u)))
	eq = base.B2i32(cm&31 != 6)
	if cm&31 != 6 {
		x = aB
		goto b
	}
	bl = eq
	bm = az
	aC = aB
	bn = cl
	goto Q
bf:
	aA = X + F
	eo = base.B2i32(aA < 0)
	if aA < 0 {
		cl = aA
		goto bg
	}
	aM = eo
	N = az
	c = q
	v = aA
	r = u
	O = K
	goto c
R:
	cn = 2
	aD = 0
	es = m.G1
	if es == cn {
		goto bh
	}
	bo = cn
	co = aD
	cp = aD
	cq = aD
bi:
	eB = m.G1
	if eB == 2 {
		goto bj
	}
	cr = aD
bk:
	eI = m.G1
	if eI == 0 {
		goto bl
	}
	bs = co
	bt = cp
	bu = cq
bm:
	eW = m.G1
	cu = 0
	if base.B2i32(eW == cu)|base.B2i32(cr == cu) != 0 {
		goto bn
	}
bo:
	eY = m.G1
	if eY == 0 {
		goto bp
	}
k:
	e8 = m.G1
	if e8 == 1 {
		f = bl
		g = bm
		h = aC
		i = bn
		j = u
		k = K
		l = t
		n = d
		o = 3
		goto a
	}
	goto S
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 16
	ew = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(aE)))
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	bo = ex
	co = ey
	cp = eA
	cq = ez
	goto bi
bq:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bo
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bt
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 16
	goto k
bj:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	cr = eH
	goto bk
bl:
	eJ = m.G0
	bp = eJ - 16
	m.G0 = bp
	ae = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ae
	eK = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	L = eK
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(L)))
	if eL != 0 {
		goto bs
	}
bt:
	eN = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if eO&2147418113 == 1717960705 {
		goto bu
	}
	cs = L + 28
	eR = *(*int32)(unsafe.Add(a, uint32(ae)))
	eS = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(cs) < uint32(eR+eS<<2) {
		L = cs
		goto br
	}
	aF = 0
e:
	bs = aF
	bt = ae
	bu = bp
	goto bm
bv:
	bq = *(*int32)(unsafe.Add(a, uint32(L+16)))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if eT&2 != 0 {
		aF = bq
		goto e
	}
	ct = bq
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	br = eU & -4
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if eV&2 == 0 {
		ct = br
		goto bw
	}
	aF = br
	goto e
bs:
	eM = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if eM != 0 {
		goto bv
	}
	goto bt
bu:
	eP = *(*int32)(unsafe.Add(a, uint32(L+8)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP+4)))
	aF = eQ
	goto e
bn:
	cv = 1
	m.StepsLeft = b - 1
	Fn8652(m, bt, bs, cv, bo)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cv {
		goto bq
	}
	goto bo
bp:
	m.G0 = bu + 16
	goto k
T:
	cw = 1
	m.StepsLeft = b - 1
	Fn8600(m, af, cw, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == cw {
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
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aN = aM
	goto X
Y:
	if aN != 0 {
		a6 = aN
		H = N
		p = c
		U = v
		a7 = r
		C = O
		D = t
		goto d
	}
	cx = r & 3
	if cx != 0 {
		a6 = cx
		H = N
		p = c
		U = v
		a7 = r
		C = O
		D = t
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	ff = base.B2i32(cy&31 != 6)
	if cy&31 != 6 {
		a6 = ff
		H = N
		p = c
		U = v
		a7 = r
		C = O
		D = t
		goto d
	}
	bv = c + 16
	fg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if fh&32 != 0 {
		goto bx
	}
	cz = bv
by:
	G = cz
	aO = fg
	w = bv
	goto Z
bx:
	fi = *(*int32)(unsafe.Add(a, uint32(bv)))
	cz = fi
	goto by
aa:
	m.StepsLeft = b - 1
	fk = Fn7601(m, c)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		f = G
		g = aO
		h = c
		i = v
		j = r
		k = w
		l = t
		n = d
		o = 5
		goto a
	}
	bw = fk
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = v
	P = G + aO
	B = base.B2i32(bw == 0)
	goto ad
ae:
	if B != 0 {
		aP = A + 12
		goto af
	}
	ag = G + v
	ah = r
	goto ak
ag:
	m.StepsLeft = b - 1
	fp = Fn7618(m, G, P, aP, d)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		f = G
		g = P
		h = c
		i = aP
		j = r
		k = w
		l = B
		n = d
		o = 6
		goto a
	}
	cA = fp
	goto ah
ai:
	fs = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cB = fs
	goto aj
al:
	if uint32(P) < uint32(ag) {
		goto bz
	}
	cC = ag
bA:
	if ag != 0 {
		goto bB
	}
	aQ = 0
bC:
	if aQ != 0 {
		goto bD
	}
	bx = P
bE:
	aR = bx - G
	Y = bx
	by = aQ
	goto am
bz:
	cC = P
	goto bA
bB:
	aQ = cC
	goto bC
bD:
	bx = aQ
	goto bE
an:
	cD = 0
	fv = m.G1
	if fv == 2 {
		goto bF
	}
	aT = ah
	bz = c
	bA = aR
	bB = cD
bG:
	fE = m.G1
	fF = m.G1
	if fF == 2 {
		goto bH
	}
	cE = cD
bI:
	if base.B2i32(fE == 0)|base.B2i32(cE == 0) != 0 {
		goto bJ
	}
	cH = aT
bK:
	fO = m.G1
	if fO == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fY = m.G1
	if fY == 1 {
		f = aR
		g = Y
		h = c
		i = by
		j = ah
		k = w
		l = B
		n = d
		o = 7
		goto a
	}
	bC = cI
	goto ao
bF:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 16
	fz = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(aS)))
	fB = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = fA
	bz = fB
	bA = fC
	bB = fD
	goto bG
bM:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cG
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bB
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 16
	cI = 0
	goto l
bH:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 4
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	cE = fL
	goto bI
bJ:
	cF = 1
	cG = 0
	m.StepsLeft = b - 1
	fM = Fn6955(m, aT, bz, bA, bB, cF, cG)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == cF {
		goto bM
	}
	cH = fM
	goto bK
bL:
	cI = cH
	goto l
ap:
	if bC < 0 {
		goto bN
	}
	f0 = m.G0
	Z = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(f0-16)+12)) = Z
	f1 = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	Q = f1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if f2 != 0 {
		goto bP
	}
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if f5&2147418113 == 1717960705 {
		goto bR
	}
	cJ = Q + 28
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	f7 = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if uint32(cJ) < uint32(f6+f7<<2) {
		Q = cJ
		goto bO
	}
f:
	cN = Z + 68
bS:
	cO = 2
	bF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if bF == 0 {
		ai = cO
		goto m
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if gg&126976 != 8192 {
		ai = cO
		goto m
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	ai = gh
m:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	cP = 0
	cQ = base.B2i32(gi&32 == cP)
	if cQ == cP {
		goto bT
	}
	cS = cQ
	cT = ai + 36
bU:
	gk = *(*int32)(unsafe.Add(a, uint32(cT)))
	bG = cS
	R = gk
	goto aq
bN:
	x = 2
	goto b
n:
	cN = aa - 8
	goto bS
g:
	gc = *(*int32)(unsafe.Add(a, uint32(Z - -64)))
	if gc == aa {
		goto f
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aa)))
	cM = 5
	if gd&cM != cM {
		goto n
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge)+1)))
	if gf&1 == 0 {
		goto n
	}
	goto f
bR:
	gb = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cL = *(*int32)(unsafe.Add(a, uint32(gb+4)))
	if cL == 0 {
		goto f
	}
	aa = cL
	goto g
bV:
	bD = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if f8&2 != 0 {
		aa = bD
		goto g
	}
	cK = bD
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cK-4)))
	bE = f9 & -4
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if ga&2 == 0 {
		cK = bE
		goto bW
	}
	aa = bE
	goto g
bP:
	f3 = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if f3 != 0 {
		goto bV
	}
	goto bQ
bT:
	cR = ai + 44
	gj = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = cR
	cT = gj
	goto bU
ar:
	m.StepsLeft = b - 1
	gm = Fn7601(m, c)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		f = bG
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
	aj = gm
	goto as
at:
	ak = bG
	goto au
av:
	if ak != 0 {
		bK = ak
		a0 = Y
		a1 = c
		S = R
		a2 = aj
		a3 = w
		goto i
	}
	if aj != 0 {
		bK = ak
		a0 = Y
		a1 = c
		S = R
		a2 = aj
		a3 = w
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if bH&8192 != 0 {
		goto bX
	}
	bI = w
bY:
	cU = 127
	cV = int32(uint32(bH)>>22) & cU
	al = R + bI
	aV = base.B2i32(cV != cU)
	aW = cV
	aX = bH
	am = bI
	goto aw
bX:
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	bI = gr
	goto bY
ax:
	cW = gs
	goto ay
az:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(e == 9) != 0 {
		goto bZ
	}
	cX = aW
b0:
	an = cX
	goto aA
bZ:
	m.StepsLeft = b - 1
	gu = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		f = al
		g = aV
		h = c
		i = aW
		j = aX
		k = am
		l = B
		n = d
		o = 9
		goto a
	}
	cX = gu
	goto b0
aB:
	cY = 0
	if an < cY {
		bJ = cY
		goto o
	}
	cZ = an & 16777215
	gx = *(*int32)(unsafe.Add(a, _consts[15]))
	if gx <= cZ {
		bJ = 0
		goto o
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cZ<<4)+uint32(_consts[16])))
	bJ = gy
o:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = bJ
	aZ = gz & 3145728
	goto aC
aD:
	m.StepsLeft = b - 1
	gB = Fn7599(m, am, al, aY, aZ)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		f = al
		g = aY
		h = aZ
		i = an
		j = aX
		k = am
		l = B
		n = d
		o = 10
		goto a
	}
	c0 = gB
	goto aE
aF:
	c1 = 0
	c2 = base.B2i32(S+1073741824 < c1)
	if c2 != c1 {
		bL = c2
		goto aG
	}
	c3 = 1
	x = S<<(uint(c3)%32) | c3
	goto b
aH:
	bM = 0
	gF = m.G1
	if gF == 2 {
		goto b1
	}
	ao = S
	c4 = bM
	c5 = bM
b2:
	gN = m.G1
	if gN == 2 {
		goto b3
	}
	c6 = bM
b4:
	gU = m.G1
	if gU == 0 {
		goto b5
	}
	a4 = c4
	a5 = c5
b6:
	gW = m.G1
	c8 = 0
	if base.B2i32(gW == c8)|base.B2i32(c6 == c8) != 0 {
		goto b7
	}
	T = a4
b8:
	gZ = m.G1
	if gZ == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ha = m.G1
	if ha == 1 {
		f = bL
		g = a0
		h = a1
		i = S
		j = a2
		k = a3
		l = B
		n = d
		o = 11
		goto a
	}
	bR = dc
	goto aI
b1:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 12
	gJ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(bN)))
	gL = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	ao = gK
	c4 = gL
	c5 = gM
	goto b2
ca:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = 0
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ao
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = a5
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 12
	dc = 0
	goto p
b3:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	c6 = gT
	goto b4
b5:
	c7 = ao >> 31
	gV = *(*int32)(unsafe.Add(a, _consts[65]))
	a4 = gV
	a5 = c7 ^ ao - c7
	goto b6
b7:
	bO = 1
	m.StepsLeft = b - 1
	gX = Fn3251(m, a4, bO, bO)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == bO {
		goto ca
	}
	T = gX
	goto b8
b9:
	bP = *(*int32)(unsafe.Add(a, uint32(T)))
	if bP&16384 != 0 {
		goto cb
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = a5
	da = bP
	db = 1
cc:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = db
	if ao < 0 {
		goto cd
	}
ce:
	dc = T
	goto p
cb:
	c9 = bP&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = c9
	da = c9
	db = a5
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(T))) = da & -8193
	goto ce
aJ:
	dd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a8 = base.B2i32(dd == 0)
	V = dd
	goto aK
aL:
	if a8 != 0 {
		bS = a8
		goto q
	}
	de = V & 3
	if de != 0 {
		bS = de
		goto q
	}
	df = *(*int32)(unsafe.Add(a, uint32(V)))
	dg = base.B2i32(df&31 == 5)
	if df&31 == 5 {
		bV = dg
		ab = V
		goto aR
	}
	bS = dg
q:
	bT = bS
	goto aM
aN:
	m.StepsLeft = b - 1
	hf = Fn6093(m, V, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		f = bT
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
	bU = hf
	goto aO
aP:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bU
	goto aQ
aS:
	m.StepsLeft = b - 1
	hj = Fn7657(m, p, ab, U, 0)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		f = bV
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
	ac = hj
	goto aT
aU:
	dh = 0
	di = base.B2i32(dh <= ac)
	if di != dh {
		bW = di
		goto aV
	}
	x = 2
	goto b
aW:
	m.StepsLeft = b - 1
	hn = Fn7601(m, p)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		f = bW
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
	a9 = hn
	goto aX
aY:
	if a9 != 0 {
		ds = a9
		dt = H
		bZ = p
		as = ac
		du = ab
		goto a8
	}
	dj = p + 16
	dk = *(*int32)(unsafe.Add(a, uint32(p)))
	if dk&8192 != 0 {
		goto cf
	}
	bX = dj
cg:
	dl = 127
	dm = int32(uint32(dk)>>22) & dl
	ba = base.B2i32(dm != dl)
	ap = ac + bX
	bb = dm
	aq = bX
	goto aZ
cf:
	hq = *(*int32)(unsafe.Add(a, uint32(dj)))
	bX = hq
	goto cg
a0:
	dn = hr
	goto a1
a2:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(e == 15) != 0 {
		goto ch
	}
	do = bb
ci:
	ar = do
	goto a3
ch:
	m.StepsLeft = b - 1
	ht = Fn3567(m, p)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		f = ba
		g = ap
		h = p
		i = bb
		j = aq
		k = C
		l = D
		n = d
		o = 15
		goto a
	}
	do = ht
	goto ci
a4:
	dp = 0
	if ar < dp {
		bY = dp
		goto r
	}
	dq = ar & 16777215
	hw = *(*int32)(unsafe.Add(a, _consts[15]))
	if hw <= dq {
		bY = 0
		goto r
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dq<<4)+uint32(_consts[16])))
	bY = hx
r:
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	bc = bY
	bd = hy & 3145728
	goto a5
a6:
	m.StepsLeft = b - 1
	hA = Fn7599(m, aq, ap, bc, bd)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == 1 {
		f = bc
		g = ap
		h = bd
		i = ar
		j = aq
		k = C
		l = D
		n = d
		o = 16
		goto a
	}
	dr = hA
	goto a7
a9:
	dw = 1
	x = as<<(uint(dw)%32) | dw
	goto b
ba:
	b0 = 0
	hE = m.G1
	if hE == 2 {
		goto cj
	}
	at = as
	dx = b0
	dy = b0
ck:
	hM = m.G1
	if hM == 2 {
		goto cl
	}
	dz = b0
cm:
	hT = m.G1
	if hT == 0 {
		goto cn
	}
	be = dx
	bf = dy
co:
	hV = m.G1
	dB = 0
	if base.B2i32(hV == dB)|base.B2i32(dz == dB) != 0 {
		goto cp
	}
	W = be
cq:
	hY = m.G1
	if hY == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	h9 = m.G1
	if h9 == 1 {
		f = ds
		g = dt
		h = bZ
		i = as
		j = du
		k = C
		l = D
		n = d
		o = 17
		goto a
	}
	dG = dF
	goto bb
cj:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(b1)))
	hK = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	at = hJ
	dx = hK
	dy = hL
	goto ck
cs:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = 0
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = at
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = bf
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	dF = 0
	goto s
cl:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	dz = hS
	goto cm
cn:
	dA = at >> 31
	hU = *(*int32)(unsafe.Add(a, _consts[65]))
	be = hU
	bf = dA ^ at - dA
	goto co
cp:
	b2 = 1
	m.StepsLeft = b - 1
	hW = Fn3251(m, be, b2, b2)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == b2 {
		goto cs
	}
	W = hW
	goto cq
cr:
	b3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b3&16384 != 0 {
		goto ct
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(W+16)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = bf
	dD = b3
	dE = 1
cu:
	*(*int32)(unsafe.Add(a, uint32(W+12))) = dE
	if at < 0 {
		goto cv
	}
cw:
	dF = W
	goto s
ct:
	dC = b3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(W))) = dC
	dD = dC
	dE = bf
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(W))) = dD & -8193
	goto cw
bc:
	m.G0 = A + 16
	m.StepsLeft = b
	return x
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	co = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = co
	eK = *(*int32)(unsafe.Add(a, uint32(co+8)))
	m.StepsLeft = b - 1
	eL = Fn8586(m, eK)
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
	e5 = Fn4744(m, R, aq)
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
	fb = Fn4744(m, Y, bh)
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
	fI = *(*int32)(unsafe.Add(a, _consts[107]))
	av = fI
	goto bV
bW:
	m.StepsLeft = b - 1
	fK = Fn4462(m, av, 8, 40)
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
	fP = Fn7449(m, bm, 17967536, 0)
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
	Fn4468(m)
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
	f7 = *(*int32)(unsafe.Add(a, _consts[108]))
	aC = f7
	goto aa
ab:
	if aC != 0 {
		cX = aC
		goto aj
	}
	f9 = *(*int32)(unsafe.Add(a, _consts[109]))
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
	gc = Fn7938(m, 16794240, 12)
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
	*(*int32)(unsafe.Add(a, _consts[109])) = bn
	goto b6
ah:
	*(*int32)(unsafe.Add(a, _consts[108])) = bo
	goto ai
ak:
	aD = cX
	goto al
am:
	cY = 1
	m.StepsLeft = b - 1
	gi = Fn3476(m, z, 18725504, cY, aD)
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
	gD = *(*int32)(unsafe.Add(a, _consts[107]))
	aH = gD
	goto ce
cf:
	m.StepsLeft = b - 1
	gF = Fn4462(m, aH, 8, 40)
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
	gK = Fn7449(m, bt, 17967536, 0)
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
	Fn4468(m)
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
	ho = Fn6095(m, n, 5, 16860609, 3377)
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
	hs = Fn7943(m, aN)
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
	hw = *(*int32)(unsafe.Add(a, _consts[1]))
	bD = hw
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn3992(m, bD, 16860552, ad)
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
	h2 = Fn4758(m, aQ, bJ, dr)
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
	ii = Fn4774(m, q, r, 6)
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
	im = *(*int32)(unsafe.Add(a, _consts[22]))
	aT = im
	aU = u + 16
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3992(m, aT, 16995596, aU)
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
	ir = *(*int32)(unsafe.Add(a, _consts[22]))
	aW = ir
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3992(m, aW, 16995624, u)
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
	iw = Fn4784(m, x)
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
	Fn8430(m, s)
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
	iT = Fn3406(m, aY, dD)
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
	jt = Fn3417(m, U)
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
	jy = Fn3419(m, V)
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
	Fn4466(m, V, O)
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
	jQ = Fn7882(m, T, s)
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
	Fn4466(m, a2, B)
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
	kh = Fn6093(m, a3, 5, 16860609, 3377)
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
	Fn7881(m, Q, a4, p)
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
	kQ = *(*int32)(unsafe.Add(a, _consts[47]))
	kR = *(*int32)(unsafe.Add(a, _consts[51]))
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
	kU = Fn7938(m, 16897201, 9)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = b9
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
	kZ = Fn8685(m, a8, ca, cb)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(cc)+12)) = d8
	le = *(*int32)(unsafe.Add(a, uint32(d8+8)))
	m.StepsLeft = b - 1
	lf = Fn8587(m, le)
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
	ly = Fn8795(m, ba, cf, ce, cg, cg)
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
	Fn8600(m, ci, 0, -1)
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
func Fn8203(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dR, dS, dT, dU, dV, d, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int32
	var d5, d6, d7, d8, d9, aa, b7, b8, bd, b9, be, ca, bf, cb, ab, ac int32
	var ad, ae, af, ea, eb, ec, ed, ee, ef, eg, h, eh, ei, cc, cd, ej int32
	var ek, ce, el, cf, em, as, bg, I, P, J, S, en, eo, cg, ep, eq int32
	var er, ch, ci, es, cj, ck, cl, bh, cm, cn, et, co, E, bi, cp, at int32
	var K, eu, bj, ev, bk, cq, ew, ex, bl, ey, cr, cs, ct, bm, T, ez int32
	var bn, eA, eB, bo, eC, eD, bp, cu, eE, eF, eG, ag, cv, au, bq, eH int32
	var av, eI, eJ, eK, eL, eM, aw, eN, eO, eP, eQ, ax, cw, cx, br, eR int32
	var eS, eT, eU, eV, eW, eX, bs, eY, eZ, cy, e0, ay, ah, e1, cz, bt int32
	var e2, e3, az, e4, bu, e5, e6, aA, e7, bv, e8, e9, cA, cB, fa, cC int32
	var cD, cE, fb, fc, fd, fe, ff, fg, aB, fh, fi, fj, cF, fk, cG, aC int32
	var aD, aE, fl, cH, fm, cI, bw, B, i, fn, c, j, k, C, D, cJ int32
	var cK, ai, aj, fo, cL, fp, fq, fr, cM, bx, Q, fs, aF, ft, fu, aG int32
	var fv, cN, cO, fw, fx, fy, fz, fA, by, fB, fC, fD, bz, bA, cP, fE int32
	var fF, fG, fH, fI, fJ, fK, cQ, fL, fM, aH, fN, aI, aJ, fO, cR, fP int32
	var fQ, cS, fR, fS, fT, fU, fV, fW, fX, bB, fY, fZ, f0, cT, f1, bC int32
	var f2, cU, f3, cV, f4, cW, bD, f5, cX, ak, al, aK, am, f6, f7, f8 int32
	var cY, f9, ga, cZ, gb, gc, c0, gd, c1, c2, ge, c3, bE, F, an, R int32
	var gf, gg, gh, ao, gi, gj, aL, gk, gl, gm, gn, gp, aM, gq, gr, gs int32
	var c4, c5, c6, gt, gu, gv, gw, gx, gy, gz, bF, gA, gB, bG, c7, gC int32
	var aN, aO, bH, gD, c8, gE, gF, L, gG, bI, gH, gI, gJ, c9, gK, gL int32
	var da, db, dc, gM, gN, gO, gP, gQ, gR, aP, gS, gT, gU, dd, gV, aQ int32
	var gW, gX, ap, gY, de, gZ, g0, g1, g2, g3, bJ, g4, g5, g6, bK, bL int32
	var df, g7, g8, g9, ha, hb, hc, hd, dg, he, hf, aR, hg, aS, aT, hh int32
	var dh, hi, hj, di, hk, hl, hm, hn, ho, hp, hq, bM, hr, hs, ht, dj int32
	var hu, bN, hv, dk, bO, hw, hx, dl, bP, hy, hz, hA, dm, aU, aV, aW int32
	var aX, hB, dn, do, dp, bQ, hC, dq, bR, G, dr, N, hD, bS, hE, ds int32
	var dt, hF, hG, bT, hH, du, dv, dw, bU, U, hI, dx, hJ, hK, bV, hL int32
	var hM, dy, hN, hO, aY, aZ, hP, a0, hQ, hR, hS, hT, hU, a1, hV, hW int32
	var hX, hY, a2, dz, dA, bW, hZ, h0, h1, h2, h3, h4, h5, bX, h6, h7 int32
	var dB, h8, a3, aq, h9, dC, bY, ia, ib, bZ, ic, b0, id, ie, b1, ig int32
	var b2, ih, ii, ij, dD, dE, dF, ik, il, im, in, io, ip, a4, iq, ir int32
	var is, it, a5, a6, iu, iv, iw, dG, a7, ix, a8, iy, l, n, o, p int32
	var q, r, s, t, u, v, w, x, iz, iA, iB, iC, iD, iE, e, iF int32
	var iG, iH int32
	var dH, iI, iJ, a9, dI, iK, V, iL, b3, ba, dJ, dK, dL, bb, g, O int64
	var iM, bc, dM, W, dN, dO, dP, dQ, b4, X, y, z int64
	var iN, ar, H, Y, iO, b5, b6, Z, A float64
	_ = ih
	f = 0
	dH = 0
	dR = m.G1
	if dR == 2 {
		goto p
	}
	aa = l0
	b7 = f
	b8 = f
	bd = f
	b9 = f
	be = f
	ca = f
	bf = f
	cb = f
	ab = f
	ac = f
	ad = f
	ae = f
	af = f
	a9 = dH
	dI = dH
	ar = float64(0)
q:
	ea = m.G1
	if ea == 2 {
		goto r
	}
	h = f
s:
	eh = m.G1
	if eh == 0 {
		goto t
	}
	as = aa
	bg = b7
	I = b8
	P = b9
	J = ca
	S = cb
u:
	en = m.G1
	if en == 0 {
		goto v
	}
	V = dI
w:
	eo = m.G1
	cg = 0
	if base.B2i32(eo == cg)|base.B2i32(h == cg) != 0 {
		goto x
	}
	b3 = a9
y:
	eq = m.G1
	if eq != 0 {
		goto z
	}
	ba = b3 + V
	er = base.B2i32(uint64(ba) < uint64(V))
	if uint64(ba) < uint64(V) {
		goto A
	}
	dJ = ba
B:
	ch = er
	dK = ba
	dL = dJ
C:
	ci = ch
	bb = dK
	g = dL
D:
	es = m.G1
	if es == 0 {
		goto E
	}
	E = ci
	bi = bg
	cp = bd
	at = be
	K = bf
F:
	eu = m.G1
	if eu == 0 {
		goto G
	}
	bm = bi
	T = cp
H:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
	bo = bm
J:
	eC = m.G1
	if eC == 0 {
		goto K
	}
	au = E
	bq = bo
L:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	cG = au
N:
	aC = cG
	aD = bq
	aE = T
c:
	fl = m.G1
	if fl == 0 {
		goto O
	}
	bw = aC
	B = K
	i = ab
P:
	fn = m.G1
	if fn == 0 {
		goto Q
	}
	c = bw
	j = ac
	k = ad
	C = ae
	D = af
R:
	cJ = aD
	cK = I
	ai = aE
	aj = at
	O = bb
	H = ar
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = m.G1
	if fo == 0 {
		goto T
	}
	bx = cJ
	Q = cK
U:
	fs = m.G1
	if fs == 0 {
		goto V
	}
	aF = bx
W:
	ft = m.G1
	if ft == 0 {
		goto X
	}
	aG = aF
Y:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
	bC = aG
aa:
	f2 = m.G1
	if f2 == 0 {
		aU = bC
		aV = Q
		aW = ai
		aX = aj
		X = O
		Z = H
		goto d
	}
	cU = bC
ab:
	f3 = m.G1
	if f3 == 0 {
		goto ac
	}
	ak = cU
	al = Q
	aK = ai
	am = aj
ad:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(h == 4) != 0 {
		goto ae
	}
af:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 5) != 0 {
		goto ag
	}
	cZ = ak
ah:
	gb = m.G1
	if gb == 0 {
		goto ai
	}
	bE = cZ
	F = al
	an = aK
	R = am
aj:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(h == 6) != 0 {
		goto ak
	}
	bc = O
al:
	gh = m.G1
	if gh == 0 {
		goto am
	}
	ao = bE
	W = bc
an:
	gi = m.G1
	if gi == 0 {
		goto ao
	}
	Y = H
ap:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
	aQ = ao
ar:
	gW = m.G1
	if gW == 0 {
		goto as
	}
	ap = an
at:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(h == 8) != 0 {
		goto au
	}
	bN = aQ
av:
	hv = m.G1
	if hv == 0 {
		aU = bN
		aV = F
		aW = ap
		aX = R
		X = W
		Z = Y
		goto d
	}
	dk = bN
	bO = ap
	b6 = Y
aw:
	hw = m.G1
	if hw == 0 {
		goto ax
	}
	bP = dk
	b4 = W
ay:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(h == 9) != 0 {
		goto az
	}
	dm = bP
aA:
	aU = dm
	aV = F
	aW = bO
	aX = R
	X = b4
	Z = b6
d:
	hB = m.G1
	if hB == 0 {
		goto aB
	}
	bR = aU
	G = aV
	dr = aW
	N = aX
aC:
	hD = m.G1
	if hD == 0 {
		goto aD
	}
	bU = bR
	U = dr
aE:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(h == 10) != 0 {
		goto aF
	}
	bV = bU
aG:
	hL = m.G1
	if hL == 0 {
		goto aH
	}
	aZ = G
aI:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(h == 11) != 0 {
		goto aJ
	}
aK:
	a5 = aZ
	a6 = U
e:
	iu = m.G1
	if iu == 0 {
		goto aL
	}
aM:
	a8 = i
f:
	iy = m.G1
	if iy == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 80
	dV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iI = *(*int64)(unsafe.Add(a, uint32(d)+16))
	iJ = *(*int64)(unsafe.Add(a, uint32(d)+24))
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	iN = *(*float64)(unsafe.Add(a, uint32(d)+64))
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+76))
	d9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = dW
	b7 = d9
	b8 = dX
	bd = dY
	b9 = dZ
	be = d0
	ca = d1
	bf = d2
	cb = d3
	ab = d4
	ac = d5
	ad = d6
	ae = d7
	af = d8
	a9 = iI
	dI = iJ
	ar = iN
	goto q
a:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = x
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = u
	*(*float64)(unsafe.Add(a, uint32(e)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = w
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 80
	m.StepsLeft = b
	return 0
r:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	h = eg
	goto s
t:
	ei = m.G0
	cc = ei - 16
	m.G0 = cc
	cd = 4
	ej = *(*int32)(unsafe.Add(a, uint32(aa+cd)))
	ek = *(*int32)(unsafe.Add(a, uint32(aa)))
	ce = ek + cd
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = aa + 12
	em = *(*int32)(unsafe.Add(a, uint32(cf)))
	as = cf
	bg = ce
	I = ej
	P = em
	J = el
	S = cc
	goto u
v:
	if P == 0 {
		ci = as
		bb = a9
		g = 0
		goto D
	}
	iK = *(*int64)(unsafe.Add(a, uint32(P)))
	V = iK
	goto w
x:
	m.StepsLeft = b - 1
	iL = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		l = as
		n = bg
		o = I
		p = bd
		q = be
		r = bf
		s = ab
		t = ac
		u = ad
		v = ae
		w = af
		y = a9
		z = V
		A = ar
		x = 0
		goto a
	}
	b3 = iL
	goto y
z:
	ch = as
	dK = b3
	dL = V
	goto C
A:
	dJ = -1
	goto B
E:
	cj = *(*int32)(unsafe.Add(a, uint32(J+24)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+180)))
	bh = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = 0
	cn = base.B2i32(bh&8192 == cm)
	if cn == cm {
		goto aO
	}
	et = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	co = et
aP:
	E = cj
	bi = co
	cp = bh
	at = cn
	K = ck
	goto F
aO:
	co = int32(uint32(bh)>>15) & 127
	goto aP
G:
	if bi == 0 {
		goto aQ
	}
	cq = K + 160
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	ex = ew & 127
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(ex)
	bl = E + 16
	ey = *(*int32)(unsafe.Add(a, uint32(bl)))
	cr = ey | 2
	*(*int32)(unsafe.Add(a, uint32(bl))) = cr
	cs = bl
	ct = cr
aR:
	bm = cs
	T = ct
	goto H
aQ:
	bj = *(*int32)(unsafe.Add(a, uint32(E+16)))
	ev = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bk = bj & (ev ^ -1)
	if bk != 0 {
		cs = bk
		ct = bj
		goto aR
	}
	aC = E
	aD = bk
	aE = bj
	goto c
I:
	bn = 1
	m.StepsLeft = b - 1
	eA = Fn8012(m, K, bn)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bn {
		l = E
		n = bm
		o = I
		p = T
		q = at
		r = K
		s = ab
		t = ac
		u = ad
		v = ae
		w = af
		y = bb
		z = g
		A = ar
		x = bn
		goto a
	}
	bo = eA
	goto J
K:
	if bo == 0 {
		goto aS
	}
aT:
	eF = *(*int32)(unsafe.Add(a, uint32(K+248)))
	if eF != 0 {
		goto aU
	}
	eG = *(*int32)(unsafe.Add(a, uint32(K+244)))
	ag = eG
aV:
	cv = base.B2i32(ag == 2)
	if ag == 2 {
		aC = ag
		aD = cv
		aE = T
		goto c
	}
	au = ag
	bq = cv
	goto L
aS:
	eD = *(*int32)(unsafe.Add(a, uint32(E+20)))
	bp = eD ^ -1
	cu = *(*int32)(unsafe.Add(a, uint32(E+16)))
	eE = base.B2i32(bp&cu&10 == 0)
	if bp&cu&10 == 0 {
		aC = eE
		aD = bp
		aE = T
		goto c
	}
	goto aT
aU:
	ag = 2
	goto aV
M:
	av = 0
	eI = m.G1
	if eI == 2 {
		goto aW
	}
	ax = au
	cw = av
	cx = av
	br = av
aX:
	eR = m.G1
	if eR == 2 {
		goto aY
	}
	bs = av
aZ:
	eY = m.G1
	if eY == 0 {
		goto a0
	}
	ay = cw
	ah = cx
a1:
	e1 = m.G1
	cz = 0
	if base.B2i32(e1 == cz)|base.B2i32(bs == cz) != 0 {
		goto a2
	}
	az = ay
a3:
	e4 = m.G1
	if e4 != 0 {
		goto a4
	}
	bu = base.B2i32(az != 10)
a5:
	e5 = m.G1
	if e5 == 0 {
		goto a6
	}
	aA = az
a7:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(bs == 1) != 0 {
		goto a8
	}
	cA = aA
a9:
	cB = cA
ba:
	fa = m.G1
	if fa == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fk = m.G1
	if fk == 1 {
		l = au
		n = bq
		o = I
		p = T
		q = at
		r = K
		s = ab
		t = ac
		u = ad
		v = ae
		w = af
		y = bb
		z = g
		A = ar
		x = 2
		goto a
	}
	cG = cF
	goto N
aW:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aw)))
	eO = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = eN
	cw = eQ
	cx = eO
	br = eP
	goto aX
h:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = cE
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = cC
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cD
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 16
	cF = 0
	goto g
aY:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bs = eX
	goto aZ
a0:
	eZ = m.G0
	cy = eZ - 16
	m.G0 = cy
	e0 = *(*int32)(unsafe.Add(a, _consts[110]))
	ay = e0
	ah = cy
	goto a1
a2:
	bt = 0
	m.StepsLeft = b - 1
	e2 = Fn8761(m, ax, ay, bt, bt)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cC = ay
		cD = br
		cE = bt
		goto h
	}
	az = e2
	goto a3
a4:
	bu = br
	goto a5
a6:
	if bu != 0 {
		cB = az
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 1
	e6 = *(*int32)(unsafe.Add(a, _consts[111]))
	aA = e6
	goto a7
a8:
	bv = 1
	m.StepsLeft = b - 1
	e8 = Fn8624(m, ax, aA, bv, ah)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bv {
		cC = aA
		cD = bu
		cE = bv
		goto h
	}
	cA = e8
	goto a9
bb:
	m.G0 = ah + 16
	cF = cB
	goto g
O:
	cH = I + 160
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	cI = 3
	bw = base.B2i32(fm&cI == cI)
	B = cH
	i = 6
	goto P
Q:
	if bw != 0 {
		a8 = i
		goto f
	}
	c = J + 160
	j = J + 12
	k = I + 8
	C = I + 176
	D = J + 24
	goto R
T:
	cL = *(*int32)(unsafe.Add(a, uint32(C)))
	fp = base.B2i32(cL != 10)
	if cL != 10 {
		a8 = i
		goto f
	}
	fq = *(*int32)(unsafe.Add(a, uint32(J+248)))
	if fq != 0 {
		goto bc
	}
	fr = *(*int32)(unsafe.Add(a, uint32(J+244)))
	cM = fr
bd:
	bx = fp
	Q = cM
	goto U
bc:
	cM = 2
	goto bd
V:
	if P != 0 {
		bE = bx
		F = Q
		an = ai
		R = aj
		goto aj
	}
	aF = base.B2i32(Q == 2)
	goto W
X:
	if aF != 0 {
		cU = aF
		goto ab
	}
	fu = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = fu
	goto Y
Z:
	cN = 2
	cO = 0
	fw = m.G1
	if fw == cN {
		goto be
	}
	bz = Q
	bA = aG
	cP = cO
bf:
	fE = m.G1
	if fE == 2 {
		goto bg
	}
	cQ = cO
bh:
	fL = m.G1
	if fL == 0 {
		goto bi
	}
	aI = bA
	aJ = cP
bj:
	fO = m.G1
	cR = 0
	if base.B2i32(fO == cR)|base.B2i32(cQ == cR) != 0 {
		goto bk
	}
	cS = aI
bl:
	fR = m.G1
	if fR == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f1 = m.G1
	if f1 == 1 {
		l = c
		n = aG
		o = Q
		p = ai
		q = aj
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 3
		goto a
	}
	bC = cT
	goto aa
be:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 12
	fA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(fA)))
	fB = *(*int32)(unsafe.Add(a, uint32(by)))
	fC = *(*int32)(unsafe.Add(a, uint32(by)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = fB
	bA = fC
	cP = fD
	goto bf
bn:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = 0
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bz
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = aJ
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 12
	cT = 0
	goto i
bg:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	cQ = fK
	goto bh
bi:
	fM = m.G0
	aH = fM - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH))) = bA
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = cN
	fN = *(*int32)(unsafe.Add(a, _consts[112]))
	aI = fN
	aJ = aH
	goto bj
bk:
	m.StepsLeft = b - 1
	fP = Fn8624(m, bz, aI, 2, aJ)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bn
	}
	cS = fP
	goto bl
bm:
	m.G0 = aJ + 16
	cT = cS
	goto i
ac:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	f4 = cV&252 | 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f4)
	cW = *(*int32)(unsafe.Add(a, uint32(j)))
	bD = cW + 176
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	cX = f5 + 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = cX
	ak = cW
	al = cV
	aK = bD
	am = cX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn8021(m, ak)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		l = c
		n = ak
		o = al
		p = aK
		q = am
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 4
		goto a
	}
	goto af
ag:
	cY = 0
	m.StepsLeft = b - 1
	f9 = Fn9695(m, cY, cY)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		l = c
		n = ak
		o = al
		p = aK
		q = am
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 5
		goto a
	}
	cZ = f9
	goto ah
ai:
	gc = *(*int32)(unsafe.Add(a, uint32(j)))
	c0 = gc + 176
	gd = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = gd - 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = al & 3
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	c3 = c2 | ge&252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c3)
	aU = c3
	aV = c2
	aW = c1
	aX = am
	X = O
	Z = H
	goto d
ak:
	m.StepsLeft = b - 1
	iM = Fn8052(m)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		l = c
		n = bE
		o = F
		p = an
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = O
		z = g
		A = H
		x = 6
		goto a
	}
	bc = iM
	goto al
am:
	if !(uint64(g) < uint64(bc)) {
		dM = g - bc
		*(*int64)(unsafe.Add(a, uint32(P))) = dM
		ao = base.B2i32(F == 2)
		W = dM
		goto an
	}
	a8 = 0
	goto f
ao:
	if ao != 0 {
		dk = ao
		bO = an
		b6 = H
		goto aw
	}
	Y = base.F64_div(base.F64_convert_i64_u(W), float64(1e+09))
	goto ap
aq:
	aL = 0
	gk = m.G1
	if gk == 2 {
		goto bo
	}
	b5 = Y
	c4 = aL
	c5 = aL
	c6 = aL
bp:
	gt = m.G1
	if gt == 2 {
		goto bq
	}
	bF = aL
br:
	gA = m.G1
	if gA == 0 {
		goto bs
	}
	aN = c4
	aO = c5
	bH = c6
bt:
	gD = m.G1
	c8 = 0
	if base.B2i32(gD == c8)|base.B2i32(bF == c8) != 0 {
		goto bu
	}
	L = aN
bv:
	gG = m.G1
	if gG == 0 {
		goto bw
	}
	bI = aO
bx:
	gH = m.G1
	if gH == 0 {
		goto by
	}
bz:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
b:
	gL = m.G1
	if gL == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gV = m.G1
	if gV == 1 {
		l = c
		n = ao
		o = F
		p = an
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = W
		z = g
		A = Y
		x = 7
		goto a
	}
	aQ = dd
	goto ar
bo:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 20
	gp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gp)))
	iO = *(*float64)(unsafe.Add(a, uint32(aM)))
	gq = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	gs = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	b5 = iO
	c4 = gs
	c5 = gq
	c6 = gr
	goto bp
k:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = dc
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*float64)(unsafe.Add(a, uint32(aP))) = b5
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = da
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = db
	*(*int32)(unsafe.Add(a, uint32(aP)+16)) = bH
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 20
	dd = 0
	goto j
bq:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	bF = gz
	goto br
bs:
	gB = m.G0
	bG = gB - 16
	m.G0 = bG
	c7 = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = c7
	gC = *(*int32)(unsafe.Add(a, _consts[113]))
	aN = c7
	aO = gC
	bH = bG
	goto bt
bu:
	m.StepsLeft = b - 1
	gE = Fn4461(m, aN, aO, 4, 20)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		da = aN
		db = aO
		dc = 0
		goto k
	}
	L = gE
	goto bv
bw:
	*(*float64)(unsafe.Add(a, uint32(L+12))) = b5
	bI = base.B2i32(L == 0)
	goto bx
by:
	if bI != 0 {
		goto b
	}
	if L&3 != 0 {
		goto b
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if gI&8 != 0 {
		goto b
	}
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn8430(m, L)
	a = m.M
	b = m.StepsLeft
	c9 = 1
	gK = m.G1
	if gK == c9 {
		da = L
		db = bI
		dc = c9
		goto k
	}
	goto b
bB:
	m.G0 = bH + 16
	dd = L
	goto j
as:
	gX = *(*int32)(unsafe.Add(a, uint32(k)))
	ap = gX
	goto at
au:
	de = 0
	gZ = m.G1
	if gZ == 2 {
		goto bC
	}
	bK = F
	bL = ap
	df = de
bD:
	g7 = m.G1
	if g7 == 2 {
		goto bE
	}
	dg = de
bF:
	he = m.G1
	if he == 0 {
		goto bG
	}
	aS = bL
	aT = df
bH:
	hh = m.G1
	dh = 0
	if base.B2i32(hh == dh)|base.B2i32(dg == dh) != 0 {
		goto bI
	}
	di = aS
bJ:
	hk = m.G1
	if hk == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hu = m.G1
	if hu == 1 {
		l = c
		n = aQ
		o = F
		p = ap
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = W
		z = g
		A = Y
		x = 8
		goto a
	}
	bN = dj
	goto av
bC:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	bK = g4
	bL = g5
	df = g6
	goto bD
bL:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = 0
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bK
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = aT
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	dj = 0
	goto l
bE:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	dg = hd
	goto bF
bG:
	hf = m.G0
	aR = hf - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR))) = bL
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aQ
	hg = *(*int32)(unsafe.Add(a, _consts[112]))
	aS = hg
	aT = aR
	goto bH
bI:
	m.StepsLeft = b - 1
	hi = Fn8624(m, bK, aS, 2, aT)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto bL
	}
	di = hi
	goto bJ
bK:
	m.G0 = aT + 16
	dj = di
	goto l
ax:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dl = hx&252 | 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dl)
	dN = *(*int64)(unsafe.Add(a, uint32(P)))
	dO = 1000000000
	dP = base.I64_div_u_s(dN, dO)
	*(*int64)(unsafe.Add(a, uint32(S))) = dP
	dQ = dN - dP*dO
	*(*uint32)(unsafe.Add(a, uint32(S)+8)) = uint32(dQ)
	bP = dl
	b4 = dQ
	goto ay
az:
	m.StepsLeft = b - 1
	hz = Fn9695(m, S, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		l = c
		n = bP
		o = F
		p = bO
		q = R
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = b4
		z = g
		A = b6
		x = 9
		goto a
	}
	dm = hz
	goto aA
aB:
	dn = *(*int32)(unsafe.Add(a, uint32(D)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+28)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+180)))
	bQ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if bQ&8192 != 0 {
		goto bM
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dp+12)))
	dq = hC
bN:
	bR = dq
	G = dn
	dr = bQ
	N = do
	goto aC
bM:
	dq = int32(uint32(bQ)>>15) & 127
	goto bN
aD:
	if bR == 0 {
		goto bO
	}
	dt = N + 160
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	hG = hF & 127
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(hG)
	bT = G + 16
	hH = *(*int32)(unsafe.Add(a, uint32(bT)))
	du = hH | 2
	*(*int32)(unsafe.Add(a, uint32(bT))) = du
	dv = bT
	dw = du
bP:
	bU = dv
	U = dw
	goto aE
bO:
	bS = *(*int32)(unsafe.Add(a, uint32(G+16)))
	hE = *(*int32)(unsafe.Add(a, uint32(G+20)))
	ds = bS & (hE ^ -1)
	if ds != 0 {
		dv = ds
		dw = bS
		goto bP
	}
	a5 = G
	a6 = bS
	goto e
aF:
	dx = 1
	m.StepsLeft = b - 1
	hJ = Fn8012(m, N, dx)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == dx {
		l = c
		n = bU
		o = G
		p = U
		q = N
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = X
		z = g
		A = Z
		x = 10
		goto a
	}
	bV = hJ
	goto aG
aH:
	if bV == 0 {
		goto bQ
	}
bR:
	hN = *(*int32)(unsafe.Add(a, uint32(N+248)))
	if hN != 0 {
		goto bS
	}
	hO = *(*int32)(unsafe.Add(a, uint32(N+244)))
	aY = hO
bT:
	if aY == 2 {
		a5 = aY
		a6 = U
		goto e
	}
	aZ = aY
	goto aI
bQ:
	hM = *(*int32)(unsafe.Add(a, uint32(G+20)))
	dy = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if (hM^-1)&dy&10 == 0 {
		a5 = dy
		a6 = U
		goto e
	}
	goto bR
bS:
	aY = 2
	goto bT
aJ:
	a0 = 0
	hQ = m.G1
	if hQ == 2 {
		goto bU
	}
	a2 = aZ
	dz = a0
	dA = a0
	bW = a0
bV:
	hZ = m.G1
	if hZ == 2 {
		goto bW
	}
	bX = a0
bX:
	h6 = m.G1
	if h6 == 0 {
		goto bY
	}
	a3 = dz
	aq = dA
bZ:
	h9 = m.G1
	dC = 0
	if base.B2i32(h9 == dC)|base.B2i32(bX == dC) != 0 {
		goto b0
	}
	bZ = a3
b1:
	ic = m.G1
	if ic != 0 {
		goto b2
	}
	b0 = base.B2i32(bZ != 10)
b3:
	id = m.G1
	if id == 0 {
		goto b4
	}
	b1 = bZ
b5:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(bX == 1) != 0 {
		goto b6
	}
m:
	ij = m.G1
	if ij == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	it = m.G1
	if it == 1 {
		l = c
		n = bV
		o = aZ
		p = U
		q = N
		r = B
		s = i
		t = j
		u = k
		v = C
		w = D
		y = X
		z = g
		A = Z
		x = 11
		goto a
	}
	goto aK
bU:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 16
	hU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(a1)))
	hW = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = hV
	dz = hY
	dA = hW
	bW = hX
	goto bV
o:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = dF
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = dE
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 16
	goto n
bW:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 4
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	bX = h5
	goto bX
bY:
	h7 = m.G0
	dB = h7 - 16
	m.G0 = dB
	h8 = *(*int32)(unsafe.Add(a, _consts[110]))
	a3 = h8
	aq = dB
	goto bZ
b0:
	bY = 0
	m.StepsLeft = b - 1
	ia = Fn8761(m, a2, a3, bY, bY)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		dD = a3
		dE = bW
		dF = bY
		goto o
	}
	bZ = ia
	goto b1
b2:
	b0 = bW
	goto b3
b4:
	if b0 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	ie = *(*int32)(unsafe.Add(a, _consts[111]))
	b1 = ie
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	ih = Fn8624(m, a2, b1, b2, aq)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == b2 {
		dD = b1
		dE = b0
		dF = b2
		goto o
	}
	goto m
b7:
	m.G0 = aq + 16
	goto n
aL:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	iw = iv & 252
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(iw)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	a7 = 3
	ix = base.B2i32(dG&a7 != a7)
	if dG&a7 != a7 {
		cJ = ix
		cK = a5
		ai = a6
		aj = N
		O = X
		H = Z
		goto S
	}
	goto aM
aN:
	m.G0 = S + 16
	m.StepsLeft = b
	return a8
}
func Fn8520(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dA = *(*int32)(unsafe.Add(a, _consts[44]))
	an = dA
	ao = bX
	goto ac
ad:
	if an == 0 {
		goto aj
	}
	dC = *(*int32)(unsafe.Add(a, _consts[45]))
	if dC == 0 {
		aW = an
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bY
	ap = bY
	goto ae
aj:
	aW = 18708096
	goto f
af:
	m.StepsLeft = b - 1
	dE = Fn8864(m, ap)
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
	Fn3400(m, c)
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
	dZ = Fn8521(m, c, d)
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
	Fn8522(m, c, d, 10)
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
	d6 = Fn8521(m, c, d)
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
	d9 = Fn7525(m, r)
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
	ec = *(*int32)(unsafe.Add(a, _consts[114]))
	ar = ec
	goto aB
aC:
	m.StepsLeft = b - 1
	ee = Fn4759(m, ar, y)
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
	at = 18087656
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
	cd = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = cd
	eC = *(*int32)(unsafe.Add(a, uint32(cd+28)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC+12)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD+328)))
	a2 = eE
	a3 = a1
	goto bD
bE:
	m.StepsLeft = b - 1
	eG = Fn4473(m, a2, aZ, a0, at)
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
	Fn4466(m, D, y)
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
	e0 = *(*int32)(unsafe.Add(a, _consts[114]))
	W = e0
	av = ci
	goto bv
bw:
	m.StepsLeft = b - 1
	e2 = Fn4774(m, W, y, D)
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
	O = 18087656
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
	Fn4018(m, aA, O)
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
	Fn4019(m, J, bg)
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
	aF = 18087592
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
	cB = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cB
	f4 = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4+12)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5+328)))
	bn = f6
	bo = bm
	goto cc
cd:
	m.StepsLeft = b - 1
	f8 = Fn4473(m, bn, bk, bl, aF)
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
	Fn4466(m, s, e)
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
	Fn4466(m, s, c)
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
	Fn4466(m, s, aa)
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
	Fn4466(m, s, z)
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
	Fn4466(m, c, s)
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
	gJ = *(*int32)(unsafe.Add(a, _consts[50]))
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
	gL = Fn7944(m, d)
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
	gN = Fn8685(m, c, 2929, aK)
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
	gR = *(*int32)(unsafe.Add(a, _consts[115]))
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
	g8 = Fn7673(m, aR)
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
	Fn3992(m, ae, 16996138, L)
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
	Fn3995(m, Q, 5)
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
	hu = *(*int32)(unsafe.Add(a, _consts[22]))
	bN = hu
	goto T
U:
	m.StepsLeft = b - 1
	Fn3992(m, bN, 16877764, 0)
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
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn9355(m, r, p, ab, g, c)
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
	Fn9347(m, aU, aV, ao, aS, ap, aQ)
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
	Fn9355(m, d, f, q, g, c)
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
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(T))) = 16788918
	bo = T
	goto aP
aQ:
	m.StepsLeft = b - 1
	ff = Fn9808(m, 18692992, 17010848, bo)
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
	fK = *(*int32)(unsafe.Add(a, _consts[116]))
	bp = fK
	goto a0
a1:
	cS = 1
	m.StepsLeft = b - 1
	fM = Fn9813(m, 17002014, 33, cS, bp)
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
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(U))) = 16788918
	bD = U
	goto bb
bc:
	m.StepsLeft = b - 1
	gj = Fn9808(m, 18692992, 17010848, bD)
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
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = 16787742
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 16908552
	*(*int32)(unsafe.Add(a, uint32(V))) = 16964770
	bR = V
	goto bm
bn:
	m.StepsLeft = b - 1
	gR = Fn9808(m, 18692992, 17010848, bR)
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
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = 16882923
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 16858105
	*(*int32)(unsafe.Add(a, uint32(W))) = 16788918
	bS = W
	goto bx
by:
	m.StepsLeft = b - 1
	ho = Fn9808(m, 18692992, 17010848, bS)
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
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	r = 5065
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
	Fn9821(m, p, d, r, q, g, ai)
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
	Fn9822(m, p, d, r, q, X, g, 0, W)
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
	Fn9821(m, p, d, r, q, g, ak)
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
	Fn9822(m, aa, d, r, q, av, z, 0, au)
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
	Fn9822(m, aC, d, r, q, aB, aA, cv, C)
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
	Fn9822(m, s, d, r, q, aD, B, cz, aE)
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
