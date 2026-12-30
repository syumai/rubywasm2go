package p115

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p105"
	"math"
	"unsafe"
)

func Fn383(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a8, a9, ba, bb, bc, f, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, d, F, aB, aC, G, i, H, j, p, k, q, bo, bp, bq int32
	var br, bs, bt, bu, l, bv, bw, aD, r, g, bx, by, aE, aF, ak, U int32
	var I, bz, J, aG, al, am, an, bA, aH, bB, bC, aI, aJ, bD, aK, aL int32
	var aM, bE, aN, aO, K, V, bF, aP, ao, bG, aQ, aR, bH, c, W, ap int32
	var n, o, bI, bJ, aS, bK, s, bL, aq, aT, X, t, u, ar, bM, bN int32
	var as, aU, bO, aV, L, aW, aX, at, aY, aZ, bP, N, O, P, bQ, bR int32
	var bS, a0, bT, au, bU, bV, Q, R, Y, S, bW, a1, av, bX, a2, bY int32
	var bZ, b0, b1, b2, Z, b3, b4, b5, b6, aw, ax, T, a3, b7, b8, b9 int32
	var ca, cb, cc, cd, a4, ce, cf, ay, az, cg, a5, ch, ci, a6, cj, ck int32
	var cl, cm, cn, co, cp, aa, cq, cr, cs, a7, ct, aA, cu, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, cv, cw, cx, v, w, x, y, z, A, B int32
	var C, D, E, cy, cz, cA, cB, cC, cD, h, cE, cF, cG int32
	var cH float32
	e = 0
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	d = l0
	F = e
	aB = e
	aC = e
	G = e
	i = e
	H = e
	j = e
	p = e
	k = e
	q = e
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	l = e
j:
	bv = m.G1
	if bv == 0 {
		goto k
	}
	r = aB
	g = aC
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	ak = F
	U = r
	I = G
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	am = ak
	an = H
p:
	bA = m.G1
	aH = 0
	if base.B2i32(bA == aH)|base.B2i32(l == aH) != 0 {
		goto q
	}
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aI = am
	aJ = an
t:
	bD = m.G1
	if bD == 0 {
		goto u
	}
	c = aI
	W = U
	ap = aJ
	n = p
	o = q
v:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	s = k
x:
	bL = m.G1
	if bL == 0 {
		goto y
	}
	X = I
	t = i
	u = ap
	ar = j
z:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	N = W
	O = t
	P = ar
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	au = X
F:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	Q = N
	R = au
	Y = O
	S = P
d:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	av = c
J:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
	aA = av
L:
	cu = m.G1
	if cu == 0 {
		goto M
	}
	ab = aA
	ac = Q
	ad = R
	ae = Y
	af = u
	ag = S
	ah = n
	ai = s
	aj = o
c:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 5) != 0 {
		goto N
	}
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 44
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bd
	F = bn
	aB = be
	aC = bf
	G = bg
	i = bi
	H = bh
	j = bj
	p = bk
	k = bm
	q = bl
	goto h
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = E
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = C
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 44
	m.StepsLeft = b
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	l = bu
	goto j
k:
	bw = m.G0
	aD = bw - 32
	m.G0 = aD
	r = base.B2i32(d == 0)
	g = aD
	goto l
m:
	if r != 0 {
		ab = F
		ac = r
		ad = G
		ae = i
		af = H
		ag = j
		ah = p
		ai = k
		aj = q
		goto c
	}
	if d&3 != 0 {
		ab = F
		ac = r
		ad = G
		ae = i
		af = H
		ag = j
		ah = p
		ai = k
		aj = q
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if by&31 != 12 {
		ab = F
		ac = r
		ad = G
		ae = i
		af = H
		ag = j
		ah = p
		ai = k
		aj = q
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = aE & -2
	ak = aF
	U = aF
	I = aE
	goto n
o:
	J = ak
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = base.B2i32(J == 17210948)
	if J == 17210948 {
		aI = J
		aJ = aG
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if al != 0 {
		J = al
		goto Q
	}
	am = al
	an = aG
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, U, 17210948)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		v = am
		w = U
		x = I
		y = i
		z = an
		A = j
		B = p
		C = k
		D = q
		E = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aK = d + 20
	aL = 1
	aM = I & aL
	if aM == 0 {
		goto R
	}
	aN = aK
S:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	K = d + 4
b:
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if V == 0 {
		goto T
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if bF&8220 != 0 {
		goto U
	}
	aQ = V
V:
	aR = aQ
W:
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	c = aN
	W = aL
	ap = aM
	n = bH
	o = aR
	goto v
R:
	bE = *(*int32)(unsafe.Add(a, uint32(aK)))
	aN = bE
	goto S
e:
	switch d {
	case 0:
		K = 20116356
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if d&1 != 0 {
		goto Z
	}
	aO = 20117852
aa:
	K = aO
	goto b
Y:
	K = 20116352
	goto b
X:
	K = 20116348
	goto b
Z:
	aO = 20116284
	goto aa
T:
	aR = 0
	goto W
U:
	aP = V
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aP+20)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if bG&8220 != 0 {
		aP = ao
		goto ab
	}
	aQ = ao
	goto V
w:
	m.StepsLeft = b - 1
	bJ = Fn443(m, c)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bK = m.G1
	if bK == aS {
		v = c
		w = W
		x = I
		y = i
		z = ap
		A = j
		B = n
		C = k
		D = o
		E = aS
		goto a
	}
	s = bJ
	goto x
y:
	aq = 0
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aq
	t = aT
	u = base.B2i32(aT&128 == aq)
	ar = aq
	goto z
A:
	if u != 0 {
		Q = W
		R = X
		Y = t
		S = ar
		goto d
	}
	if t&2 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t | 2
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = 63
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = as&aU - bO
	L = aV + int32(uint32(as)>>12)&31*3600 + int32(uint32(as)>>6)&aU*60
	aW = 86400
	if 86399 < uint32(L) {
		goto ad
	}
	aX = L
ae:
	if L < 0 {
		goto af
	}
	at = aX
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = at
	aY = aV
	aZ = at
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = bP
	O = aY
	P = aZ
	goto B
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aY = t
	aZ = bN
	goto ah
ad:
	aX = L - aW
	goto ae
af:
	at = L + aW
	goto ag
C:
	m.StepsLeft = b - 1
	Fn455(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		v = c
		w = N
		x = X
		y = O
		z = u
		A = P
		B = n
		C = s
		D = o
		E = 2
		goto a
	}
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bT&128 == 0 {
		Q = N
		R = a0
		Y = O
		S = P
		goto d
	}
	au = a0
	goto F
G:
	m.StepsLeft = b - 1
	Fn455(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		v = c
		w = N
		x = au
		y = O
		z = u
		A = P
		B = n
		C = s
		D = o
		E = 3
		goto a
	}
	goto H
I:
	cH = *(*float32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = R
	a1 = g + 16
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q
	*(*float64)(unsafe.Add(a, uint32(g+24))) = base.F64_promote_f32(cH)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	av = a1
	goto J
K:
	a2 = 0
	bY = m.G1
	if bY == 2 {
		goto ai
	}
	aw = n
	ax = 16942300
	T = g
	a3 = a2
aj:
	b7 = m.G1
	if b7 == 2 {
		goto ak
	}
	a4 = a2
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
	az = a3
an:
	cg = m.G1
	a5 = 0
	if base.B2i32(cg == a5)|base.B2i32(a4 == a5) != 0 {
		goto ao
	}
	a6 = T
ap:
	cj = m.G1
	if cj == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G1
	if ct == 1 {
		v = av
		w = Q
		x = R
		y = Y
		z = u
		A = S
		B = n
		C = s
		D = o
		E = 4
		goto a
	}
	aA = a7
	goto L
ai:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aw = b3
	ax = b4
	T = b5
	a3 = b6
	goto aj
ar:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = az
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	a7 = 0
	goto f
ak:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	a4 = cd
	goto al
am:
	cf = m.G0
	ay = cf - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = T
	az = ay
	goto an
ao:
	m.StepsLeft = b - 1
	ch = Fn9271(m, aw, ax, T)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto ar
	}
	a6 = ch
	goto ap
aq:
	m.G0 = az + 16
	a7 = a6
	goto f
M:
	m.G0 = g + 32
	m.StepsLeft = b
	return aA
N:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16872165)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		v = ab
		w = ac
		x = ad
		y = ae
		z = af
		A = ag
		B = ah
		C = ai
		D = aj
		E = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cQ, cR, cS, cT, cU, aa, cV, cW, cX, cY, c, g, bR, bS, cZ int32
	var c0, c1, c2, c3, c4, c5, f, c6, c7, bT, bU, s, bV, t, F, c8 int32
	var a6, c9, da, bW, db, bX, dc, bY, a7, bZ, dd, de, df, ab, ac, ad int32
	var dg, b0, b1, dh, di, dj, dk, dl, a8, dm, dn, do, ae, af, b2, dp int32
	var dq, dr, ds, dt, du, dv, b3, dw, dx, b4, G, dy, b5, dz, dA, a9 int32
	var dB, dC, dD, dE, b6, dF, dG, b7, ba, dH, dI, dJ, dK, dL, dM, bb int32
	var dN, dO, dP, b8, dQ, ag, dR, ah, dS, dT, b9, bc, ca, dU, dV, dW int32
	var ai, aj, ak, dX, bd, dY, dZ, d0, d1, d2, H, d3, d4, d5, d6, d7 int32
	var d, I, h, cb, v, d8, d9, ea, eb, ec, ed, ee, J, ef, K, eg int32
	var eh, be, bf, ei, cc, ej, ek, w, el, cd, em, i, L, en, eo, ep int32
	var ce, eq, er, cf, es, bg, et, eu, al, ev, ew, ex, cg, ch, ey, N int32
	var am, an, ez, eA, eB, ao, ap, aq, ar, eC, eD, eE, eF, eG, eH, O int32
	var eI, eJ, eK, as, ci, eL, cj, eM, at, au, av, eN, bh, eO, eP, eQ int32
	var eR, eS, bi, eT, eU, eV, aw, ck, cl, eW, eX, eY, eZ, e0, e1, e2 int32
	var ax, e3, e4, bj, j, ay, e5, cm, e6, e7, x, e8, e9, az, fa, fb int32
	var aA, aB, fc, cn, fd, fe, P, y, ff, fg, aC, fh, fi, fj, bk, bl int32
	var fk, bm, bn, bo, bp, fl, fm, fn, fo, fp, fq, bq, fr, fs, ft, co int32
	var fu, br, fv, fw, aD, aE, fx, fy, fz, u, bs, bt, fA, cp, fB, cq int32
	var fC, cr, bu, cs, fD, fE, fF, aF, aG, aH, fG, ct, fH, fI, fJ, fK int32
	var fL, bv, fM, fN, fO, aI, aJ, cu, fP, fQ, fR, fS, fT, fU, fV, cv int32
	var fW, fX, cw, Q, fY, cx, fZ, f0, bw, f1, f2, f3, f4, cy, f5, f6 int32
	var cz, bx, f7, f8, f9, ga, gb, gc, by, gd, ge, gf, cA, gg, aK, gh int32
	var aL, gi, gj, cB, bz, cC, gk, gl, gm, aM, aN, aO, gn, bA, gp, gq int32
	var gr, gs, gt, R, gu, gv, gw, gx, gy, e, S, k, cD, z, gz, gA int32
	var gB, gC, gD, gE, gF, T, gG, U, gH, gI, bB, bC, gJ, cE, gK, gL int32
	var A, gM, cF, gN, l, V, gO, gP, gQ, cG, gR, gS, cH, gT, bD, gU int32
	var gV, aP, gW, gX, gY, cI, cJ, gZ, W, aQ, aR, g0, g1, g2, aS, aT int32
	var aU, aV, g3, g4, g5, g6, g7, g8, X, g9, ha, hb, aW, hc, cK, hd int32
	var aX, Y, bE, he, bF, hf, hg, hh, hi, hj, bG, hk, hl, hm, aY, cL int32
	var cM, hn, ho, hp, hq, hr, hs, ht, aZ, hu, hv, bH, n, a0, hw, cN int32
	var hx, hy, B, hz, hA, a1, hB, hC, a2, a3, hD, cO, hE, hF, Z, C int32
	var hG, hH, a4, hI, hJ, hK, bI, bJ, hL, bK, bL, bM, bN, hM, hN, hO int32
	var hP, hQ, hR, bO, hS, hT, hU, cP, hV, bP, hW, hX, bQ, hY, hZ, h0 int32
	var D, h1, o, p, q, r, h2, h3, h4, h5, h6, h7, a5, h8, h9, ia int32
	_, _ = eo, gP
	E = 0
	cQ = m.G1
	if cQ == 2 {
		goto w
	}
	c = l0
	g = l1
	bR = E
	bS = E
x:
	cZ = m.G1
	if cZ == 2 {
		goto y
	}
	f = E
z:
	c6 = m.G1
	if c6 == 0 {
		goto A
	}
	s = bR
	bV = E
	t = bS
	F = E
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	ab = c
	ac = g
	ad = s
D:
	dg = m.G1
	b0 = 0
	if base.B2i32(dg == b0)|base.B2i32(f == b0) != 0 {
		goto E
	}
	ag = ab
F:
	dR = m.G1
	if dR != 0 {
		goto G
	}
	ah = base.B2i32(ag != 2)
H:
	dS = m.G1
	if dS == 0 {
		goto I
	}
	ai = ag
	aj = ac
	ak = ah
J:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto K
	}
	cj = ai
L:
	eM = m.G1
	if eM == 0 {
		D = aj
		goto b
	}
	at = cj
	au = aj
	av = ak
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
	br = at
O:
	fv = m.G1
	if fv == 0 {
		goto P
	}
	aD = br
	aE = au
Q:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
S:
	fz = m.G1
	if fz == 0 {
		goto T
	}
	u = aD
	bs = aE
	bt = av
l:
	fA = m.G1
	if fA == 0 {
		goto U
	}
	aF = u
	aG = bs
	aH = bt
V:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(f == 4) != 0 {
		goto W
	}
	aK = aF
X:
	gh = m.G1
	if gh != 0 {
		goto Y
	}
	aL = base.B2i32(aK != 2)
Z:
	gi = m.G1
	if gi == 0 {
		goto aa
	}
	aM = aK
	aN = aG
	aO = aL
ab:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
	cK = aM
ad:
	hd = m.G1
	if hd == 0 {
		D = aN
		goto b
	}
	aX = cK
	Y = aN
	bE = aO
ae:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	bP = aX
ag:
	hW = m.G1
	if hW == 0 {
		goto ah
	}
	bQ = bP
ai:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
ak:
	h0 = m.G1
	if h0 == 0 {
		goto al
	}
	D = Y
b:
	h1 = m.G1
	if h1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aa)))
	cW = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	c = cV
	g = cW
	bR = cX
	bS = cY
	goto x
a:
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = r
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 4
	h7 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = o
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = t
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia + 16
	m.StepsLeft = b
	return 0
y:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	f = c5
	goto z
A:
	c7 = m.G0
	bT = c7 - 32
	m.G0 = bT
	bU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = bU
	bV = base.B2i32(g <= 0)
	t = bT
	F = bU + g
	goto B
C:
	if bV != 0 {
		goto m
	}
	if s <= 0 {
		goto m
	}
	a6 = 238609294 - s
	c9 = base.B2i32(g <= a6)
	if g <= a6 {
		goto g
	}
	u = c
	bs = c9
	bt = a6
	goto l
n:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bW
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	db = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if db <= bW {
		goto an
	}
	bX = 1
ao:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bX)
	dc = m.G0
	bY = 16
	a7 = dc - bY
	m.G0 = a7
	m.StepsLeft = b - 1
	bZ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bZ
	dd = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+8)))
	m.G0 = a7 + bY
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = de
	ac = 0
	ad = df
	goto D
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	D = 1
	goto b
m:
	if g&s < 0 {
		goto ap
	}
	da = base.B2i32(238609294 < F)
	if 238609294 < F {
		u = c
		bs = da
		bt = s
		goto l
	}
	if F < -238609293 {
		goto n
	}
	goto g
ap:
	if -238609293-s <= g {
		goto g
	}
	goto n
an:
	bX = -1
	goto ao
E:
	b1 = 0
	dh = m.G1
	if dh == 2 {
		goto aq
	}
	ae = ab
	af = ad
	b2 = b1
ar:
	dp = m.G1
	if dp == 2 {
		goto as
	}
	b3 = b1
at:
	dw = m.G1
	if dw == 0 {
		goto au
	}
	G = b2
av:
	dy = m.G1
	b5 = 0
	if base.B2i32(dy == b5)|base.B2i32(b3 == b5) != 0 {
		goto aw
	}
	a9 = ae
ax:
	dB = m.G1
	if dB == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	dQ = m.G1
	if dQ == 1 {
		o = ab
		p = ac
		q = ad
		r = 0
		goto a
	}
	ag = b8
	goto F
aq:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(a8)))
	dn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	do = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	ae = dm
	af = dn
	b2 = do
	goto ar
az:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ae
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = G
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	b8 = 0
	goto o
as:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	b3 = dv
	goto at
au:
	dx = m.G0
	b4 = dx - 16
	m.G0 = b4
	G = b4
	goto av
aw:
	m.StepsLeft = b - 1
	dz = Fn5004(m, ae, 19480624)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto az
	}
	a9 = dz
	goto ax
ay:
	if af == 3249 {
		goto aA
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	b6 = *(*int32)(unsafe.Add(a, uint32(dE+48)))
	if b6 == 0 {
		ba = 2
		goto p
	}
	m.StepsLeft = b - 1
	dF = Fn9902(m, b6, af, G+12)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if dF != 0 {
		goto aB
	}
	b7 = 2
aC:
	ba = b7
p:
	m.G0 = G + 16
	b8 = ba
	goto o
aA:
	dC = *(*int32)(unsafe.Add(a, uint32(a9+24)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+52)))
	ba = dD
	goto p
aB:
	b7 = dG
	goto aC
G:
	ah = ad
	goto H
I:
	if ah != 0 {
		at = ag
		au = ac
		av = ah
		goto M
	}
	dT = m.G0
	b9 = 16
	bc = dT - b9
	m.G0 = bc
	m.StepsLeft = b - 1
	ca = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ca
	dU = *(*int32)(unsafe.Add(a, uint32(ca+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+8)))
	m.G0 = bc + b9
	dW = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = dV
	aj = 0
	ak = dW
	goto J
K:
	bd = 0
	dY = m.G1
	if dY == 2 {
		goto aD
	}
	d = ai
	I = ak
	h = 1
	cb = bd
	v = bd
aE:
	d8 = m.G1
	if d8 == 2 {
		goto aF
	}
	J = bd
aG:
	ef = m.G1
	if ef != 0 {
		goto aH
	}
	K = base.B2i32(d == 0)
aI:
	eg = m.G1
	if eg == 0 {
		goto aJ
	}
	bf = K
aK:
	ei = m.G1
	cc = 0
	if base.B2i32(ei == cc)|base.B2i32(J == cc) != 0 {
		goto aL
	}
	w = bf
aM:
	el = m.G1
	if el == 0 {
		goto aN
	}
	i = d
	L = v
aO:
	en = m.G1
	if en|L == 0 {
		goto aP
	}
	ep = m.G1
	if i != 0 {
		goto aQ
	}
	ce = 1
aR:
	if ce != 0 {
		goto aS
	}
	al = i
aT:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(J == 2) != 0 {
		goto aU
	}
	cg = al
aV:
	ch = cg
aW:
	ey = m.G1
	if ey == 0 {
		goto aX
	}
	N = ch
	am = w
	an = L
h:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(J == 3) != 0 {
		goto aY
	}
aZ:
	eB = m.G1
	if eB == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = 1
	eL = m.G1
	if eL == ci {
		o = ai
		p = aj
		q = ak
		r = ci
		goto a
	}
	cj = as
	goto L
aD:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 20
	d2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d = d3
	I = d7
	h = d4
	cb = d5
	v = d6
	goto aE
d:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = ar
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ao
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aq
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 20
	as = 0
	goto c
aF:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	J = ee
	goto aG
aH:
	K = cb
	goto aI
aJ:
	if K != 0 {
		N = d
		am = K
		an = v
		goto h
	}
	if d&3 != 0 {
		N = d
		am = K
		an = v
		goto h
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	be = eh & 8
	if be != 0 {
		N = d
		am = be
		an = v
		goto h
	}
	bf = be
	goto aK
aL:
	m.StepsLeft = b - 1
	ej = Fn5004(m, d, 19480624)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		ao = d
		ap = bf
		aq = v
		ar = 0
		goto d
	}
	w = ej
	goto aM
aN:
	cd = *(*int32)(unsafe.Add(a, uint32(w+24)))
	if I != 3249 {
		em = *(*int32)(unsafe.Add(a, uint32(cd+48)))
		i = em
		L = base.B2i32(h != 2)
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cd+52))) = h
	as = h
	goto c
aP:
	if i == 0 {
		ch = i
		goto aW
	}
	m.StepsLeft = b - 1
	eo = Fn9905(m, i, I)
	a = m.M
	b = m.StepsLeft
	as = h
	goto c
aQ:
	ce = ep
	goto aR
aS:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(J == 1) != 0 {
		goto a1
	}
	bg = i
a2:
	et = m.G1
	if et == 0 {
		goto a3
	}
a4:
	al = bg
	goto aT
a1:
	m.StepsLeft = b - 1
	er = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	cf = 1
	es = m.G1
	if es == cf {
		ao = i
		ap = w
		aq = L
		ar = cf
		goto d
	}
	bg = er
	goto a2
a3:
	eu = *(*int32)(unsafe.Add(a, uint32(w+24)))
	*(*int32)(unsafe.Add(a, uint32(eu+48))) = bg
	goto a4
aU:
	m.StepsLeft = b - 1
	ew = Fn9903(m, al, I, h)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ao = al
		ap = w
		aq = L
		ar = 2
		goto d
	}
	cg = ew
	goto aV
aX:
	as = h
	goto c
aY:
	m.StepsLeft = b - 1
	Fn5099(m, N, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		ao = N
		ap = am
		aq = an
		ar = 3
		goto d
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bh = 0
	eO = m.G1
	if eO == 2 {
		goto a5
	}
	aw = at
	ck = bh
	cl = bh
a6:
	eW = m.G1
	if eW == 2 {
		goto a7
	}
	ax = bh
a8:
	e3 = m.G1
	if e3 == 0 {
		goto a9
	}
	j = ck
	ay = cl
ba:
	e5 = m.G1
	cm = 0
	if base.B2i32(e5 == cm)|base.B2i32(ax == cm) != 0 {
		goto bb
	}
	x = aw
bc:
	e8 = m.G1
	if e8 == 0 {
		goto bd
	}
	az = ay
be:
	fa = m.G1
	if fa == 0 {
		goto bf
	}
	aA = x
	aB = j
bg:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(ax == 1) != 0 {
		goto bh
	}
bi:
	fe = m.G1
	if fe == 0 {
		goto bj
	}
	P = aA
	y = aB
bk:
	ff = m.G1
	if ff == 0 {
		goto bl
	}
	aC = P
bm:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(ax == 2) != 0 {
		goto bn
	}
bo:
	fj = m.G1
	if fj == 0 {
		goto bp
	}
	bk = aC
	bl = y
q:
	fk = m.G1
	if fk == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fu = m.G1
	if fu == 1 {
		o = at
		p = au
		q = av
		r = 2
		goto a
	}
	br = co
	goto O
a5:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bi)))
	eU = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	aw = eT
	ck = eV
	cl = eU
	goto a6
i:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = bp
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bo
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 12
	co = 0
	goto r
a7:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ax = e2
	goto a8
a9:
	e4 = m.G0
	bj = e4 - 32
	m.G0 = bj
	j = bj
	ay = bj + 28
	goto ba
bb:
	m.StepsLeft = b - 1
	e6 = Fn7348(m, aw, ay)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bm = aw
		bn = j
		bo = ay
		bp = 0
		goto i
	}
	x = e6
	goto bc
bd:
	e9 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	az = base.B2i32(e9 == 0)
	goto be
bf:
	if az != 0 {
		P = x
		y = j
		goto bk
	}
	if 4294934527 < uint32(x) {
		bk = x
		bl = j
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	fb = *(*int32)(unsafe.Add(a, _consts[2]))
	aA = fb
	aB = j + 16
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn4959(m, aA, 16977963, aB)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fd = m.G1
	if fd == cn {
		bm = aA
		bn = aB
		bo = az
		bp = cn
		goto i
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	if uint32(P) < 65536 {
		bk = P
		bl = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P
	fg = *(*int32)(unsafe.Add(a, _consts[2]))
	aC = fg
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4959(m, aC, 16978016, y)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bm = aC
		bn = y
		bo = az
		bp = 2
		goto i
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = bl + 32
	co = bk & 65535
	goto r
P:
	if br&4 == 0 {
		D = au
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16783449
	fw = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = fw
	aE = t + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, aD, 16819720, aE)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		o = aD
		p = aE
		q = av
		r = 3
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = cp
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = 1
	fB = int32(*(*int16)(unsafe.Add(a, uint32(u)+12)))
	if cp < fB {
		goto br
	}
	cq = -3
bs:
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(cq)
	fC = m.G0
	cr = 16
	bu = fC - cr
	m.G0 = bu
	m.StepsLeft = b - 1
	cs = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cs
	fD = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+8)))
	m.G0 = bu + cr
	fF = *(*int32)(unsafe.Add(a, _consts[1]))
	aF = fE
	aG = 0
	aH = fF
	goto V
br:
	cq = 3
	goto bs
W:
	ct = 0
	fH = m.G1
	if fH == 2 {
		goto bt
	}
	aI = aF
	aJ = aH
	cu = ct
bu:
	fP = m.G1
	if fP == 2 {
		goto bv
	}
	cv = ct
bw:
	fW = m.G1
	if fW == 0 {
		goto bx
	}
	Q = cu
by:
	fY = m.G1
	cx = 0
	if base.B2i32(fY == cx)|base.B2i32(cv == cx) != 0 {
		goto bz
	}
	bw = aI
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gg = m.G1
	if gg == 1 {
		o = aF
		p = aG
		q = aH
		r = 4
		goto a
	}
	aK = cA
	goto X
bt:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bv)))
	fN = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aI = fM
	aJ = fN
	cu = fO
	goto bu
bC:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = 0
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aI
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = Q
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 12
	cA = 0
	goto s
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cv = fV
	goto bw
bx:
	fX = m.G0
	cw = fX - 16
	m.G0 = cw
	Q = cw
	goto by
bz:
	m.StepsLeft = b - 1
	fZ = Fn5004(m, aI, 19480624)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bC
	}
	bw = fZ
	goto bA
bB:
	if aJ == 3249 {
		goto bD
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	cy = *(*int32)(unsafe.Add(a, uint32(f4+48)))
	if cy == 0 {
		bx = 2
		goto t
	}
	m.StepsLeft = b - 1
	f5 = Fn9902(m, cy, aJ, Q+12)
	a = m.M
	b = m.StepsLeft
	f6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if f5 != 0 {
		goto bE
	}
	cz = 2
bF:
	bx = cz
t:
	m.G0 = Q + 16
	cA = bx
	goto s
bD:
	f2 = *(*int32)(unsafe.Add(a, uint32(bw+24)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2+52)))
	bx = f3
	goto t
bE:
	cz = f6
	goto bF
Y:
	aL = aH
	goto Z
aa:
	if aL != 0 {
		aX = aK
		Y = aG
		bE = aL
		goto ae
	}
	gj = m.G0
	cB = 16
	bz = gj - cB
	m.G0 = bz
	m.StepsLeft = b - 1
	cC = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+8)))
	m.G0 = bz + cB
	gm = *(*int32)(unsafe.Add(a, _consts[1]))
	aM = gl
	aN = 0
	aO = gm
	goto ab
ac:
	bA = 0
	gp = m.G1
	if gp == 2 {
		goto bG
	}
	e = aM
	S = aO
	k = 1
	cD = bA
	z = bA
bH:
	gz = m.G1
	if gz == 2 {
		goto bI
	}
	T = bA
bJ:
	gG = m.G1
	if gG != 0 {
		goto bK
	}
	U = base.B2i32(e == 0)
bL:
	gH = m.G1
	if gH == 0 {
		goto bM
	}
	bC = U
bN:
	gJ = m.G1
	cE = 0
	if base.B2i32(gJ == cE)|base.B2i32(T == cE) != 0 {
		goto bO
	}
	A = bC
bP:
	gM = m.G1
	if gM == 0 {
		goto bQ
	}
	l = e
	V = z
bR:
	gO = m.G1
	if gO|V == 0 {
		goto bS
	}
	gQ = m.G1
	if l != 0 {
		goto bT
	}
	cG = 1
bU:
	if cG != 0 {
		goto bV
	}
	aP = l
bW:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(T == 2) != 0 {
		goto bX
	}
	cI = aP
bY:
	cJ = cI
bZ:
	gZ = m.G1
	if gZ == 0 {
		goto b0
	}
	W = cJ
	aQ = A
	aR = V
j:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(T == 3) != 0 {
		goto b1
	}
b2:
	g2 = m.G1
	if g2 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	hc = m.G1
	if hc == 1 {
		o = aM
		p = aN
		q = aO
		r = 5
		goto a
	}
	cK = aW
	goto ad
bG:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 20
	gt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	gv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	e = gu
	S = gy
	k = gv
	cD = gw
	z = gx
	goto bH
f:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = aV
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aS
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aU
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 20
	aW = 0
	goto e
bI:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	T = gF
	goto bJ
bK:
	U = cD
	goto bL
bM:
	if U != 0 {
		W = e
		aQ = U
		aR = z
		goto j
	}
	if e&3 != 0 {
		W = e
		aQ = U
		aR = z
		goto j
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bB = gI & 8
	if bB != 0 {
		W = e
		aQ = bB
		aR = z
		goto j
	}
	bC = bB
	goto bN
bO:
	m.StepsLeft = b - 1
	gK = Fn5004(m, e, 19480624)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		aS = e
		aT = bC
		aU = z
		aV = 0
		goto f
	}
	A = gK
	goto bP
bQ:
	cF = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if S != 3249 {
		gN = *(*int32)(unsafe.Add(a, uint32(cF+48)))
		l = gN
		V = base.B2i32(k != 2)
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cF+52))) = k
	aW = k
	goto e
bS:
	if l == 0 {
		cJ = l
		goto bZ
	}
	m.StepsLeft = b - 1
	gP = Fn9905(m, l, S)
	a = m.M
	b = m.StepsLeft
	aW = k
	goto e
bT:
	cG = gQ
	goto bU
bV:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(T == 1) != 0 {
		goto b4
	}
	bD = l
b5:
	gU = m.G1
	if gU == 0 {
		goto b6
	}
b7:
	aP = bD
	goto bW
b4:
	m.StepsLeft = b - 1
	gS = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gT = m.G1
	if gT == cH {
		aS = l
		aT = A
		aU = V
		aV = cH
		goto f
	}
	bD = gS
	goto b5
b6:
	gV = *(*int32)(unsafe.Add(a, uint32(A+24)))
	*(*int32)(unsafe.Add(a, uint32(gV+48))) = bD
	goto b7
bX:
	m.StepsLeft = b - 1
	gX = Fn9903(m, aP, S, k)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		aS = aP
		aT = A
		aU = V
		aV = 2
		goto f
	}
	cI = gX
	goto bY
b0:
	aW = k
	goto e
b1:
	m.StepsLeft = b - 1
	Fn5099(m, W, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		aS = W
		aT = aQ
		aU = aR
		aV = 3
		goto f
	}
	goto b2
b3:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bF = 0
	hf = m.G1
	if hf == 2 {
		goto b8
	}
	aY = aX
	cL = bF
	cM = bF
b9:
	hn = m.G1
	if hn == 2 {
		goto ca
	}
	aZ = bF
cb:
	hu = m.G1
	if hu == 0 {
		goto cc
	}
	n = cL
	a0 = cM
cd:
	hw = m.G1
	cN = 0
	if base.B2i32(hw == cN)|base.B2i32(aZ == cN) != 0 {
		goto ce
	}
	B = aY
cf:
	hz = m.G1
	if hz == 0 {
		goto cg
	}
	a1 = a0
ch:
	hB = m.G1
	if hB == 0 {
		goto ci
	}
	a2 = B
	a3 = n
cj:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aZ == 1) != 0 {
		goto ck
	}
cl:
	hF = m.G1
	if hF == 0 {
		goto cm
	}
	Z = a2
	C = a3
cn:
	hG = m.G1
	if hG == 0 {
		goto co
	}
	a4 = Z
cp:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(aZ == 2) != 0 {
		goto cq
	}
cr:
	hK = m.G1
	if hK == 0 {
		goto cs
	}
	bI = a4
	bJ = C
u:
	hL = m.G1
	if hL == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hV = m.G1
	if hV == 1 {
		o = aX
		p = Y
		q = bE
		r = 6
		goto a
	}
	bP = cP
	goto ag
b8:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 12
	hj = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(bG)))
	hl = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aY = hk
	cL = hm
	cM = hl
	goto b9
k:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = bN
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bK
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bO)+8)) = bM
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	cP = 0
	goto v
ca:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	aZ = ht
	goto cb
cc:
	hv = m.G0
	bH = hv - 32
	m.G0 = bH
	n = bH
	a0 = bH + 28
	goto cd
ce:
	m.StepsLeft = b - 1
	hx = Fn7348(m, aY, a0)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		bK = aY
		bL = n
		bM = a0
		bN = 0
		goto k
	}
	B = hx
	goto cf
cg:
	hA = *(*int32)(unsafe.Add(a, uint32(n)+28))
	a1 = base.B2i32(hA == 0)
	goto ch
ci:
	if a1 != 0 {
		Z = B
		C = n
		goto cn
	}
	if 4294934527 < uint32(B) {
		bI = B
		bJ = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	hC = *(*int32)(unsafe.Add(a, _consts[2]))
	a2 = hC
	a3 = n + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn4959(m, a2, 16977963, a3)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hE = m.G1
	if hE == cO {
		bK = a2
		bL = a3
		bM = a1
		bN = cO
		goto k
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	if uint32(Z) < 65536 {
		bI = Z
		bJ = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	hH = *(*int32)(unsafe.Add(a, _consts[2]))
	a4 = hH
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn4959(m, a4, 16978016, C)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		bK = a4
		bL = C
		bM = a1
		bN = 2
		goto k
	}
	goto cr
cs:
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.G0 = bJ + 32
	cP = bI & 65535
	goto v
ah:
	if bP&1 == 0 {
		D = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 16783293
	hX = *(*int32)(unsafe.Add(a, _consts[3]))
	bQ = hX
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4959(m, bQ, 16819720, t)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		o = bQ
		p = Y
		q = bE
		r = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.G0 = t + 32
	m.StepsLeft = b
	return D
}
func Fn615(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, as, at, au, av, aw, r, ax, ay, az, aA, aB, aC, D, ab, E int32
	var s, ac, K, aD, aE, aF, aG, aH, aI, aJ, n, aK, aL, L, d, o int32
	var aM, ad, ae, af, aN, aO, N, aP, aQ, ag, aR, F, e, aS, aT, ah int32
	var aU, f, aV, C, aW, aX, ai, aj, O, G, h, aY, H, P, Q, aZ int32
	var a0, a1, ak, a2, al, a3, t, a4, am, b, i, g, a5, a6, a7, a8 int32
	var a9, ba, bb, an, R, S, ao, u, I, ap, T, U, V, bc, bd, be int32
	var aq, p, j, k, l, bf, ar, bg, W, bh, bi, bj, X, bk, Y, J int32
	var Z, aa, bl, bm, bn, v, w, x, y, z, A, bo, bp, bq, br, bs int32
	var bt, B, bu, bv, bw int32
	var bx int64
	q = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	D = l0
	ab = q
	E = q
	s = q
	ac = q
	K = q
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	n = q
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	d = ab
	o = ac
k:
	aM = m.G1
	ad = 0
	if base.B2i32(aM == ad)|base.B2i32(n == ad) != 0 {
		goto l
	}
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	F = D
	e = K
o:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	f = E
q:
	aV = m.G1
	if aV != 0 {
		goto r
	}
	C = f & 3
s:
	aW = m.G1
	if aW == 0 {
		goto t
	}
	O = C
	G = s
	h = o
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	Q = O
w:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	a1 = m.G1
	if a1 == 0 {
		goto z
	}
	ak = Q
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	b = ak
	i = f
	g = G
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	T = i
	U = g
	V = h
E:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(n == 3) != 0 {
		goto F
	}
	aq = b
G:
	p = aq
	j = T
	k = U
	l = V
a:
	bf = m.G1
	if bf == 0 {
		goto H
	}
	W = p
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 4) != 0 {
		goto J
	}
	X = W
K:
	bk = m.G1
	if bk == 0 {
		goto L
	}
	Y = X
	J = j
	Z = k
	aa = l
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(n == 5) != 0 {
		goto M
	}
N:
	bn = m.G1
	if bn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+12))
	az = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	D = ax
	ab = aC
	E = aB
	s = ay
	ac = az
	K = aA
	goto g
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(B))) = v
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = z
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = c
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	n = aJ
	goto i
j:
	aL = m.G0
	L = aL - 32
	m.G0 = L
	d = L
	o = L + 24
	goto k
l:
	ae = 0
	af = 1
	m.StepsLeft = c - 1
	Fn555(m, o, D, ae, af)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == af {
		v = D
		w = E
		x = s
		y = o
		z = K
		A = ae
		goto b
	}
	goto m
n:
	N = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ag = 9
	aR = base.I32_div_u_s(aQ*ag+17, ag)
	F = aR
	e = N
	goto o
p:
	m.StepsLeft = c - 1
	aT = Fn556(m, F)
	a = m.M
	c = m.StepsLeft
	ah = 1
	aU = m.G1
	if aU == ah {
		v = F
		w = E
		x = s
		y = o
		z = e
		A = ah
		goto b
	}
	f = aT
	goto q
r:
	C = F
	goto s
t:
	if C != 0 {
		Y = C
		J = f
		Z = s
		aa = o
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if aX&31 != 12 {
		Y = C
		J = f
		Z = s
		aa = o
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aj = ai & -2
	O = aj
	G = ai
	h = aj
	goto u
v:
	H = O
P:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if H == 17222656 {
		ak = H
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if P != 0 {
		H = P
		goto P
	}
	Q = P
	goto w
x:
	m.StepsLeft = c - 1
	Fn4999(m, h, 17222656)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		v = Q
		w = f
		x = G
		y = h
		z = e
		A = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	al = f + 20
	if G&1 == 0 {
		goto Q
	}
	t = al
R:
	a4 = 1
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(a4)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	am = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	b = t
	i = am
	g = base.I32_extend16_s(am)
	goto C
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a3
	goto R
D:
	switch i {
	case 0:
		goto S
	case 1:
		goto d
	case 2:
		goto T
	case 3:
		goto e
	default:
	}
	switch i - 65533 {
	case 0:
		goto e
	default:
	case 2:
		goto d
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if 0 < g {
		goto U
	}
	an = -2
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(an)
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	ao = base.B2i32(uint32(R) < uint32(S))
	if uint32(R) < uint32(S) {
		goto W
	}
	u = S
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	I = u << 2
	if I != 0 {
		goto Y
	}
Z:
	if uint32(u*9) < 2 {
		p = b
		j = u
		k = I
		l = ao
		goto a
	}
	T = u
	U = I
	V = ao
	goto E
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < g {
		goto aa
	}
	ba = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ba)
	p = b
	j = i
	k = g
	l = h
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	if 0 < g {
		goto ab
	}
	a8 = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a8)
	p = b
	j = i
	k = g
	l = h
	goto a
S:
	a6 = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	p = b
	j = i
	k = g
	l = h
	goto a
ab:
	a7 = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a7)
	p = b
	j = i
	k = g
	l = h
	goto a
aa:
	a9 = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a9)
	p = b
	j = i
	k = g
	l = h
	goto a
U:
	an = 2
	goto V
W:
	u = R
	goto X
Y:
	ap = 16
	base.MemoryCopy(m, b+ap, e+ap, I)
	goto Z
F:
	m.StepsLeft = c - 1
	bd = Fn654(m, b, 2, 0)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		v = b
		w = T
		x = U
		y = V
		z = e
		A = 3
		goto b
	}
	aq = bd
	goto G
H:
	ar = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	bx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = bx
	W = bg
	goto I
J:
	m.StepsLeft = c - 1
	bi = Fn646(m, d)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		v = W
		w = j
		x = k
		y = l
		z = e
		A = 4
		goto b
	}
	X = bi
	goto K
L:
	m.G0 = d + 32
	m.StepsLeft = c
	return X
M:
	m.StepsLeft = c - 1
	Fn5000(m, J, 16852811)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = Y
		w = J
		x = Z
		y = aa
		z = e
		A = 5
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, av, aw, ax, ay, az, h, aA, aB, aC, aD, aE, aF, b, c, p int32
	var X, Y, x, aG, aH, aI, aJ, aK, aL, aM, q, aN, aO, Z, aP, j int32
	var e, aQ, aa, aR, ab, aS, aT, r, aU, y, aV, s, k, aW, z, ac int32
	var ad, aX, A, l, B, aY, C, aZ, ae, D, g, a0, a1, af, a2, E int32
	var a3, F, a4, ag, a5, G, H, a6, t, u, I, ah, a7, J, ai, K int32
	var aj, L, a8, a9, n, ba, bb, ak, bc, bd, N, be, v, O, bf, al int32
	var bg, bh, P, bi, am, Q, bj, w, R, bk, bl, an, S, ao, ap, aq int32
	var f, bm, T, U, V, W, bn, bo, bp, bq, br, bs, i, bt, bu, bv int32
	var bw, ar, as, bx, at, au int64
	o = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	b = l0
	c = l1
	p = l2
	X = o
	Y = o
	x = o
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	q = o
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	j = X
	e = Y
k:
	aQ = m.G1
	if j != 0 {
		goto l
	}
	aa = 1
m:
	if aa == 0 {
		y = j
		goto c
	}
	aR = m.G1
	ab = 0
	if base.B2i32(aR == ab)|base.B2i32(q == ab) != 0 {
		goto n
	}
	r = j
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	y = r
c:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	A = p
	l = y
	B = x
r:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	D = A
	g = B
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
	E = D
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	G = E
	H = l
x:
	a6 = m.G1
	if a6 == 0 {
		goto y
	}
	O = H
z:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
	P = g
B:
	bi = m.G1
	if bi == 0 {
		f = P
		goto a
	}
	am = O
	Q = P
C:
	bj = m.G1
	if bj == 0 {
		goto D
	}
	w = am
	R = Q
d:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	aq = R
F:
	f = aq
a:
	bm = m.G1
	if bm == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 24
	az = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = aA
	c = aF
	p = aB
	X = aC
	Y = aD
	x = aE
	goto g
b:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = W
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 24
	m.StepsLeft = d
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = aM
	goto i
j:
	aO = m.G0
	Z = aO - 16
	m.G0 = Z
	aP = *(*int32)(unsafe.Add(a, uint32(b)+156))
	j = aP
	e = Z
	goto k
l:
	aa = aQ
	goto m
n:
	m.StepsLeft = d - 1
	aS = Fn1348(m, b)
	a = m.M
	d = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		T = p
		U = j
		V = x
		W = 0
		goto b
	}
	r = aS
	goto o
p:
	if r != 0 {
		y = r
		goto c
	}
	f = 0
	goto a
q:
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if k == s {
		f = s
		goto a
	}
	if p == 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(k)))
		A = base.B2i32(aX != 17)
		l = k
		B = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 20
	aW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bw
	m.StepsLeft = d - 1
	z = Fn12589(m, 1)
	a = m.M
	d = m.StepsLeft
	if z != 0 {
		ac = 0
		*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ac)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		ar = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = ar
		ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = ar
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad
		as = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = as
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	f = s
	goto a
s:
	if A != 0 {
		w = l
		R = B
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l + 40
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ae = aZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	D = ae
	g = C
	goto t
u:
	m.StepsLeft = d - 1
	a1 = Fn1348(m, b)
	a = m.M
	d = m.StepsLeft
	af = 1
	a2 = m.G1
	if a2 == af {
		T = D
		U = l
		V = g
		W = af
		goto b
	}
	E = a1
	goto v
w:
	if E == 0 {
		f = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if F == 0 {
		f = g
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	switch a4 - 13 {
	case 0, 2:
		w = F
		R = g
		goto d
	default:
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+200))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	G = base.B2i32(ag != a5)
	H = ag
	goto x
y:
	if G == 0 {
		goto H
	}
	v = H
I:
	*(*int32)(unsafe.Add(a, uint32(v))) = 20
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = v + 4
	O = v
	goto z
H:
	t = b + 192
	u = b + 200
	I = b + 196
	ah = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = a7 - J
	if 1073741822 < ai {
		N = ah
		goto e
	}
	K = 1
	aj = ai << (uint(K) % 32)
	if uint32(aj) <= uint32(K) {
		goto J
	}
	L = aj
K:
	if J != 0 {
		goto L
	}
	m.StepsLeft = d - 1
	a9 = Fn12589(m, L)
	a = m.M
	d = m.StepsLeft
	n = a9
M:
	if n == 0 {
		N = ah
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n + (ba - bb)
	ak = 1
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	bd = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(I))) = n + (bc-bd)<<(uint(ak)%32)
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	N = ak
e:
	if N == 0 {
		am = u
		Q = g
		goto C
	}
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	v = be
	goto I
J:
	L = K
	goto K
L:
	m.StepsLeft = d - 1
	a8 = Fn12595(m, J, L)
	a = m.M
	d = m.StepsLeft
	n = a8
	goto M
A:
	al = 0
	m.StepsLeft = d - 1
	bg = Fn988(m, b, c, al, al)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		T = G
		U = O
		V = g
		W = 2
		goto b
	}
	P = bg
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	f = Q
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 20
	bl = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bl
	bx = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bx
	an = 1
	m.StepsLeft = d - 1
	S = Fn12589(m, an)
	a = m.M
	d = m.StepsLeft
	if S != 0 {
		ao = 0
		*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(ao)
		*(*int64)(unsafe.Add(a, uint32(c))) = 6
		at = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
		ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = ap
		*(*int64)(unsafe.Add(a, uint32(c)+44)) = at
		*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
		au = 4294967296
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = au
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = S
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
		aq = an
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	f = 0
	goto a
G:
	m.G0 = e + 16
	m.StepsLeft = d
	return f
}
func Fn1055(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, as, at, au, av, aw, q, ax, ay, az, aA, aB, aC, d, P, z int32
	var D, w, Q, aD, aE, aF, aG, aH, aI, aJ, e, aK, aL, R, S, T int32
	var U, aM, E, V, aN, F, G, aO, W, aP, aQ, c, aR, X, H, aS int32
	var aT, Y, aU, k, aV, l, aW, aX, aY, x, aZ, a0, a1, a2, n, a3 int32
	var a4, Z, a5, a6, o, a7, aa, r, a8, ab, a9, ba, bb, s, bc, bd int32
	var be, bf, I, bg, ac, J, bh, ad, t, A, bi, bj, K, y, bk, bl int32
	var bm, bn, ae, bo, L, af, u, N, bp, bq, br, ag, B, ah, ai, bs int32
	var bt, bu, aj, ak, bv, al, bw, bx, by, bz, bA, am, bB, bC, O, C int32
	var bD, bE, bF, bG, bH, bI, bJ, an, bK, bL, ao, bM, ap, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, aq, bV, bW, bX, bY, bZ, f, g, h, i, j int32
	var b0, b1, b2, b3, b4, b5, v, b6, b7, b8 int32
	var ar int64
	p = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	d = l0
	P = p
	z = p
	D = p
	w = p
	Q = p
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	e = p
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	F = P
	G = Q
i:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(e == W) != 0 {
		goto j
	}
	c = D
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	H = F
m:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	k = H
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	l = z
q:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	x = w
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
	}
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	n = k
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
y:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 4) != 0 {
		goto z
	}
	o = x
A:
	a7 = m.G1
	if a7 == 0 {
		goto B
	}
	r = n
C:
	a8 = m.G1
	if r != 0 {
		goto D
	}
	ab = 1
E:
	if ab != 0 {
		goto F
	}
	ac = r
	J = l
G:
	bh = m.G1
	if bh == 0 {
		goto H
	}
	t = ac
	A = J
I:
	bi = m.G1
	if bi == 0 {
		goto J
	}
	y = A
K:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 7) != 0 {
		goto L
	}
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	ae = y
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	af = ae
Q:
	u = t
	N = af
b:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto R
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ag = br << 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ag
	B = ag
	ah = base.B2i32(u&256 == 0)
S:
	if ah != 0 {
		goto T
	}
	ai = 1
U:
	if ai != 0 {
		goto V
	}
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	aj = u
	ak = B
Y:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	bZ = m.G1
	if bZ == 0 {
		goto ab
	}
	m.StepsLeft = b
	return
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+8))
	az = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = ax
	P = aC
	z = ay
	D = az
	w = aA
	Q = aB
	goto e
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = j
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = G
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	e = aJ
	goto g
h:
	aL = m.G0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if R != 0 {
		E = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aL-16)+12)) = S
	T = 0
	U = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if U == T {
		E = T
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U+12)))
	E = aM
c:
	V = E + 312
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	F = V
	G = aN
	goto i
j:
	m.StepsLeft = b - 1
	aP = Fn5695(m, 32)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		f = F
		g = z
		h = D
		i = w
		j = 0
		goto a
	}
	c = aP
	goto k
l:
	X = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = X
	H = X
	goto m
n:
	m.StepsLeft = b - 1
	aT = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aU = m.G1
	if aU == Y {
		f = H
		g = z
		h = c
		i = w
		j = Y
		goto a
	}
	k = aT
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 34359738368
	l = 0
	goto q
r:
	m.StepsLeft = b - 1
	aX = Fn5619(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		f = k
		g = l
		h = c
		i = w
		j = 2
		goto a
	}
	x = aX
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto u
v:
	m.StepsLeft = b - 1
	a1 = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		f = k
		g = l
		h = c
		i = x
		j = 3
		goto a
	}
	n = a1
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 34359738368
	goto y
z:
	Z = 4
	m.StepsLeft = b - 1
	a5 = Fn5619(m, 8, Z)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		f = n
		g = l
		h = c
		i = x
		j = Z
		goto a
	}
	o = a5
	goto A
B:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	r = base.B2i32(G&-3 == aa)
	goto C
D:
	ab = a8
	goto E
F:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	s = l
ad:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
af:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	I = r
ah:
	bg = m.G1
	if bg == 0 {
		goto ai
	}
aj:
	ac = I
	J = s
	goto G
ac:
	m.StepsLeft = b - 1
	ba = Fn5695(m, 16)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		f = r
		g = l
		h = c
		i = o
		j = 5
		goto a
	}
	s = ba
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 34359738368
	goto af
ag:
	m.StepsLeft = b - 1
	be = Fn5619(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		f = r
		g = s
		h = c
		i = o
		j = 6
		goto a
	}
	I = be
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	goto aj
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	t = ad
	A = ad & 16384
	goto I
J:
	if A != 0 {
		ae = A
		goto O
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+92))
	K = bj << 1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = K
	if t&256 == 0 {
		u = t
		N = K
		goto b
	}
	y = K
	goto K
L:
	m.StepsLeft = b - 1
	Fn7672(m, d, y, 16966666, 694)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		f = t
		g = y
		h = c
		i = o
		j = 7
		goto a
	}
	goto M
N:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	u = bn
	N = y
	goto b
P:
	L = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if L != 0 {
		aj = t
		ak = L
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 1
	af = L
	goto Q
R:
	B = N
	ah = u
	goto S
T:
	ai = bp
	goto U
V:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	goto W
ak:
	m.StepsLeft = b - 1
	Fn7672(m, d, B, 16966685, 15437)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = u
		g = B
		h = c
		i = o
		j = 8
		goto a
	}
	goto al
X:
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = c
	m.StepsLeft = b
	return
Z:
	al = 0
	bw = m.G1
	if bw == 2 {
		goto am
	}
	O = 16847353
	C = al
an:
	bD = m.G1
	if bD == 2 {
		goto ao
	}
	an = al
ap:
	bK = m.G1
	if bK == 0 {
		goto aq
	}
ar:
	bM = m.G1
	ap = 0
	if base.B2i32(bM == ap)|base.B2i32(an == ap) != 0 {
		goto as
	}
at:
	bO = m.G1
	if bO == 0 {
		goto au
	}
av:
	bY = m.G1
	if bY == 1 {
		f = aj
		g = ak
		h = c
		i = o
		j = 9
		goto a
	}
	goto aa
am:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	bC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	O = bB
	C = bC
	goto an
aw:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = O
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	goto av
ao:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	an = bJ
	goto ap
aq:
	bL = m.G0
	ao = bL - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = C
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4987(m, O, C)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var z, R, S, T, U, V, n, W, X, Y, Z, aa, h, j, d, t int32
	var A, ab, ac, ad, ae, af, ag, ah, k, ai, aj, l, ak, E, F, al int32
	var am, i, an, u, ao, ap, v, aq, B, ar, w, as, at, au, g, av int32
	var G, aw, ax, b, H, C, ay, az, aA, aB, aC, aD, aE, aF, aG, x int32
	var aH, aI, aJ, e, aK, D, I, aL, aM, aN, y, J, aO, K, aP, aQ int32
	var f, aR, L, N, aS, aT, o, p, q, r, aU, aV, aW, aX, aY, aZ int32
	var s, a0, a1, a2 int32
	var O, a3, a4, a5, a6, a7, a8, P, a9, ba, Q, bb, bc int64
	z = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	h = l0
	j = l1
	d = l2
	t = z
	A = z
c:
	ab = m.G1
	if ab == 2 {
		goto d
	}
	k = z
e:
	ai = m.G1
	if ai == 0 {
		goto f
	}
	l = A
g:
	ak = m.G1
	E = 0
	if base.B2i32(ak == E)|base.B2i32(k == E) != 0 {
		goto h
	}
	i = t
i:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	v = j
k:
	aq = m.G1
	if aq == 0 {
		goto l
	}
	w = v
m:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
	g = w
o:
	av = m.G1
	if av == 0 {
		goto p
	}
	b = g
	H = i
	C = l
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	x = H
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 3) != 0 {
		goto t
	}
	e = x
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	y = b
	J = C
w:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(k == 4) != 0 {
		goto x
	}
	f = y
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 20
	V = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(n)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = W
	j = aa
	d = X
	t = Y
	A = Z
	goto c
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = r
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 20
	m.StepsLeft = c
	return 0
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	k = ah
	goto e
f:
	if j != 0 {
		b = j
		H = t
		C = A
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+156))
	l = aj
	goto g
h:
	F = 1
	m.StepsLeft = c - 1
	al = Fn5534(m, F, 16)
	a = m.M
	c = m.StepsLeft
	am = m.G1
	if am == F {
		o = j
		p = t
		q = l
		r = 0
		goto a
	}
	i = al
	goto i
j:
	u = 1
	m.StepsLeft = c - 1
	ao = Fn5534(m, u, u)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == u {
		o = j
		p = i
		q = l
		r = u
		goto a
	}
	v = ao
	goto k
l:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	ar = *(*int32)(unsafe.Add(a, uint32(h)+204))
	w = ar
	goto m
n:
	m.StepsLeft = c - 1
	at = Fn7281(m, w, 65, 28, 4)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		o = w
		p = i
		q = l
		r = 2
		goto a
	}
	g = at
	goto o
p:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = O
	*(*int64)(unsafe.Add(a, uint32(g+12))) = O
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 16640
	a3 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	G = *(*int32)(unsafe.Add(a, uint32(h)+208))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = G + 1
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aw&32767 | ax<<15
	m.StepsLeft = c
	return g
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	switch int32(uint32(az)>>8)&127 - 63 {
	case 0:
		goto A
	case 1:
		goto B
	default:
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)+204))
	x = aG
	goto s
B:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD&-32513 | 16896
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a8
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aE&32767 | aF<<15
	m.StepsLeft = c
	return b
A:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA&-32513 | 16640
	a5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = a6
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aB&32767 | aC<<15
	m.StepsLeft = c
	return b
t:
	m.StepsLeft = c - 1
	aI = Fn7281(m, x, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		o = b
		p = x
		q = C
		r = 3
		goto a
	}
	e = aI
	goto u
v:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = P
	*(*int64)(unsafe.Add(a, uint32(e+12))) = P
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	a9 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ba
	D = *(*int32)(unsafe.Add(a, uint32(h)+208))
	I = 1
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = D + I
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aM&32767 | aL<<15
	aN = *(*int32)(unsafe.Add(a, uint32(h)+204))
	y = aN
	J = D
	goto w
x:
	K = 4
	m.StepsLeft = c - 1
	aP = Fn7281(m, y, 66, 36, K)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		o = y
		p = e
		q = J
		r = K
		goto a
	}
	f = aP
	goto y
z:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = Q
	*(*int64)(unsafe.Add(a, uint32(f+12))) = Q
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 16896
	bb = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bc
	L = *(*int32)(unsafe.Add(a, uint32(h)+208))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(h)+208)) = L + N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aS&32767 | aT<<15
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	m.StepsLeft = c
	return f
}
func Fn1353(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, b, aH, u, aI, X, Y, Z, aJ, aa, ab, aK, v, ac, E, ad int32
	var aL, F, ae, G, af, H, aM, aN, s, aO, aP, ag, aQ, aR, I, aS int32
	var aT, ah, J, aU, d, ai, aV, h, o, w, K, x, p, aW, L, aj int32
	var N, aX, aY, i, aZ, a0, a1, a2, a3, a4, a5, a6, j, y, O, P int32
	var ak, a7, a8, a9, al, am, an, ba, ao, bb, e, bc, Q, ap, bd, be int32
	var aq, bf, bg, ar, t, bh, as, bi, at, au, z, av, A, bj, bk, f int32
	var aw, bl, k, q, B, R, C, r, bm, S, ax, T, bn, bo, l, bp int32
	var bq, br, bs, bt, bu, bv, bw, n, D, U, V, ay, bx, by, bz, az int32
	var aA, aB, bA, aC, bB, g, bC, W int32
	var aD, bD, aE, bE, bF, bG, bH, bI, bJ, bK, bL, aF, bM, bN, bO, bP int64
	var bQ, bR int64
	aG = m.G0
	b = aG - 80
	m.G0 = b
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aH != 0 {
		goto b
	}
	u = l0 + 112
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aI == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bD
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if Z <= aa {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ab == aK {
		goto k
	}
	ah = aa
	J = ab
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = J + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = Z
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bE
	d = l0 + 148
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ai == aV {
		goto m
	}
	e = ai
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	bF = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bI
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bc
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	ap = Q - 24
	bd = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bd == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q-20)))
	if be == 0 {
		goto c
	}
	aq = Q - 12
	bf = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bJ = *(*int64)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780539
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16980093
	bK = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bK
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bg
d:
	W = 0
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return W
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785259
	aD = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	Y = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Y
	W = X
	goto e
k:
	v = l0 + 160
	ac = l0 + 168
	E = l0 + 164
	ad = 0
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(v)))
	ae = aL - F
	if 1073741822 < ae {
		I = ad
		goto g
	}
	G = 1
	af = ae << (uint(G) % 32)
	if uint32(af) <= uint32(G) {
		goto o
	}
	H = af
p:
	if F != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	aN = Fn12589(m, H)
	a = m.M
	c = m.StepsLeft
	s = aN
r:
	if s == 0 {
		I = ad
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = s + (aO - aP)
	ag = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s + (aQ-aR)<<(uint(ag)%32)
	*(*int32)(unsafe.Add(a, uint32(v))) = s
	I = ag
g:
	if I == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ah = aT
	J = aS
	goto l
o:
	H = G
	goto p
q:
	m.StepsLeft = c - 1
	aM = Fn12595(m, F, H)
	a = m.M
	c = m.StepsLeft
	s = aM
	goto r
m:
	h = l0 + 136
	o = l0 + 144
	w = l0 + 140
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != aW {
		j = K
		y = p
		O = x
		goto h
	}
	if K != x {
		j = K
		y = p
		O = x
		goto h
	}
	L = 1
	aj = (x - p) << (uint(L) % 32)
	if uint32(aj) <= uint32(L) {
		goto s
	}
	N = aj
t:
	if p != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	aY = Fn12589(m, N)
	a = m.M
	c = m.StepsLeft
	i = aY
v:
	if i == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i + (aZ - a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + (a1 - a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i + (a3-a4)<<1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	j = a5
	y = i
	O = a6
h:
	if j == O {
		goto x
	}
y:
	ao = 1
z:
	if ao == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bb
	goto n
s:
	N = L
	goto t
u:
	m.StepsLeft = c - 1
	aX = Fn12595(m, p, N)
	a = m.M
	c = m.StepsLeft
	i = aX
	goto v
w:
	ao = 0
	goto z
x:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == P {
		goto A
	}
	ak = j - P
	if ak != 0 {
		goto B
	}
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	al = a8
	am = a7
	an = a9
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = an - al + am
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	goto y
A:
	al = j
	am = y
	an = j
	goto D
B:
	base.MemoryCopy(m, y, P, ak)
	goto C
c:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = t
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bh + t
	as = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = as + t
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bi - t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = l0 + 112
	au = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if ar <= base.I32_extend8_s(z) {
		A = t
		goto a
	}
	if z&224 == 192 {
		A = 2
		goto a
	}
	if z&240 == 224 {
		A = 3
		goto a
	}
	if z&248 == 240 {
		goto E
	}
	av = 0
F:
	A = av
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A + au
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	bj = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bj
	bM = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bk = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	bN = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bN
	f = l0 + 148
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aw == bl {
		goto G
	}
	g = aw
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 40
	*(*int32)(unsafe.Add(a, uint32(g))) = 14
	bO = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bR
	bC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bC
	W = 1
	goto e
E:
	av = 4
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
G:
	k = l0 + 136
	q = l0 + 144
	B = l0 + 140
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != bm {
		n = R
		D = r
		U = C
		goto i
	}
	if R != C {
		n = R
		D = r
		U = C
		goto i
	}
	S = 1
	ax = (C - r) << (uint(S) % 32)
	if uint32(ax) <= uint32(S) {
		goto J
	}
	T = ax
K:
	if r != 0 {
		goto L
	}
	m.StepsLeft = c - 1
	bo = Fn12589(m, T)
	a = m.M
	c = m.StepsLeft
	l = bo
M:
	if l == 0 {
		goto N
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l + (bp - bq)
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + (br - bs)
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l + (bt-bu)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bv
	D = l
	U = bw
i:
	if n == U {
		goto O
	}
P:
	aC = 1
Q:
	if aC == 0 {
		goto I
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	g = bB
	goto H
J:
	T = S
	goto K
L:
	m.StepsLeft = c - 1
	bn = Fn12595(m, r, T)
	a = m.M
	c = m.StepsLeft
	l = bn
	goto M
N:
	aC = 0
	goto Q
O:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if n == V {
		goto R
	}
	ay = n - V
	if ay != 0 {
		goto S
	}
T:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	az = by
	aA = bx
	aB = bz
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = aB - az + aA
	bA = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	goto P
R:
	az = n
	aA = D
	aB = n
	goto U
S:
	base.MemoryCopy(m, D, V, ay)
	goto T
}
func Fn1354(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aG, b, aH, t, aI, Y, Z, aa, aJ, ab, ac, aK, u, ad, E, ae int32
	var aL, F, af, G, ag, H, aM, aN, s, aO, aP, ah, aQ, aR, I, aS int32
	var aT, ai, J, aU, d, aj, aV, h, o, v, K, w, p, aW, L, ak int32
	var N, aX, aY, i, aZ, a0, a1, a2, a3, a4, a5, a6, j, x, O, P int32
	var al, a7, a8, a9, am, an, ao, ba, ap, bb, e, bc, Q, aq, bd, be int32
	var ar, bf, bg, R, bh, y, bi, as, bj, at, au, z, av, A, bk, bl int32
	var f, aw, bm, k, q, B, S, C, r, bn, T, ax, U, bo, bp, l int32
	var bq, br, bs, bt, bu, bv, bw, bx, n, D, V, W, ay, by, bz, bA int32
	var az, aA, aB, bB, aC, bC, g, bD, X int32
	var aD, bE, aE, bF, bG, bH, bI, bJ, bK, bL, bM, aF, bN, bO, bP, bQ int64
	var bR, bS int64
	aG = m.G0
	b = aG - 80
	m.G0 = b
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aH != 0 {
		goto b
	}
	t = l0 + 112
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if aI == 0 {
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	bE = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bE
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aa <= ab {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	if ac == aK {
		goto k
	}
	ai = ab
	J = ac
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = J + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = aa
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	bF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bF
	d = l0 + 148
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aj == aV {
		goto m
	}
	e = aj
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e))) = 8
	bG = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bJ
	bc = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bc
b:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	aq = Q - 24
	bd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bd == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(Q-20)))
	if be == 0 {
		goto c
	}
	ar = Q - 12
	bf = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bK = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780539
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16980093
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bL
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = bg
d:
	X = 0
e:
	m.G0 = b + 80
	m.StepsLeft = c
	return X
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
j:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16785110
	aD = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aD
	Z = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	X = Y
	goto e
k:
	u = l0 + 160
	ad = l0 + 168
	E = l0 + 164
	ae = 0
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	af = aL - F
	if 1073741822 < af {
		I = ae
		goto g
	}
	G = 1
	ag = af << (uint(G) % 32)
	if uint32(ag) <= uint32(G) {
		goto o
	}
	H = ag
p:
	if F != 0 {
		goto q
	}
	m.StepsLeft = c - 1
	aN = Fn12589(m, H)
	a = m.M
	c = m.StepsLeft
	s = aN
r:
	if s == 0 {
		I = ae
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(ad)))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = s + (aO - aP)
	ah = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	aR = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(E))) = s + (aQ-aR)<<(uint(ah)%32)
	*(*int32)(unsafe.Add(a, uint32(u))) = s
	I = ah
g:
	if I == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	ai = aT
	J = aS
	goto l
o:
	H = G
	goto p
q:
	m.StepsLeft = c - 1
	aM = Fn12595(m, F, H)
	a = m.M
	c = m.StepsLeft
	s = aM
	goto r
m:
	h = l0 + 136
	o = l0 + 144
	v = l0 + 140
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != aW {
		j = K
		x = p
		O = w
		goto h
	}
	if K != w {
		j = K
		x = p
		O = w
		goto h
	}
	L = 1
	ak = (w - p) << (uint(L) % 32)
	if uint32(ak) <= uint32(L) {
		goto s
	}
	N = ak
t:
	if p != 0 {
		goto u
	}
	m.StepsLeft = c - 1
	aY = Fn12589(m, N)
	a = m.M
	c = m.StepsLeft
	i = aY
v:
	if i == 0 {
		goto w
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i + (aZ - a0)
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + (a1 - a2)
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i + (a3-a4)<<1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	j = a5
	x = i
	O = a6
h:
	if j == O {
		goto x
	}
y:
	ap = 1
z:
	if ap == 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	e = bb
	goto n
s:
	N = L
	goto t
u:
	m.StepsLeft = c - 1
	aX = Fn12595(m, p, N)
	a = m.M
	c = m.StepsLeft
	i = aX
	goto v
w:
	ap = 0
	goto z
x:
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == P {
		goto A
	}
	al = j - P
	if al != 0 {
		goto B
	}
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	am = a8
	an = a7
	ao = a9
D:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao - am + an
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	goto y
A:
	am = j
	an = x
	ao = j
	goto D
B:
	base.MemoryCopy(m, x, P, al)
	goto C
c:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = R
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = bh + y
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = base.B2i32(bi == R)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = as + y
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bj - y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as
	at = l0 + 112
	au = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if R <= base.I32_extend8_s(z) {
		A = y
		goto a
	}
	if z&224 == 192 {
		A = 2
		goto a
	}
	if z&240 == 224 {
		A = 3
		goto a
	}
	if z&248 == 240 {
		goto E
	}
	av = 0
F:
	A = av
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A + au
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	bk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	bN = *(*int64)(unsafe.Add(a, uint32(at)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bN
	bl = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bl
	bO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bO
	f = l0 + 148
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if aw == bm {
		goto G
	}
	g = aw
H:
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 40
	*(*int32)(unsafe.Add(a, uint32(g))) = 16
	bP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bS
	bD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bD
	X = 1
	goto e
E:
	av = 4
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto d
G:
	k = l0 + 136
	q = l0 + 144
	B = l0 + 140
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != bn {
		n = S
		D = r
		V = C
		goto i
	}
	if S != C {
		n = S
		D = r
		V = C
		goto i
	}
	T = 1
	ax = (C - r) << (uint(T) % 32)
	if uint32(ax) <= uint32(T) {
		goto J
	}
	U = ax
K:
	if r != 0 {
		goto L
	}
	m.StepsLeft = c - 1
	bp = Fn12589(m, U)
	a = m.M
	c = m.StepsLeft
	l = bp
M:
	if l == 0 {
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l + (bq - br)
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + (bs - bt)
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l + (bu-bv)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bw
	D = l
	V = bx
i:
	if n == V {
		goto O
	}
P:
	aC = 1
Q:
	if aC == 0 {
		goto I
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	g = bC
	goto H
J:
	U = T
	goto K
L:
	m.StepsLeft = c - 1
	bo = Fn12595(m, r, U)
	a = m.M
	c = m.StepsLeft
	l = bo
	goto M
N:
	aC = 0
	goto Q
O:
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if n == W {
		goto R
	}
	ay = n - W
	if ay != 0 {
		goto S
	}
T:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	az = bz
	aA = by
	aB = bA
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = aB - az + aA
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	goto P
R:
	az = n
	aA = D
	aB = n
	goto U
S:
	base.MemoryCopy(m, D, W, ay)
	goto T
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var aj, ak, n, al, am, r, s, l, an, t, ao, u, ap, v, aq, ar int32
	var as, at, w, au, av, x, o, aw, y, ax, i, b, z, A, B, ay int32
	var az, C, aA, aB, D, E, aC, aD, aE, aF, F, G, H, f, aG, aH int32
	var aI, aJ, aK, aL, I, aM, aN, aO, J, p, aP, K, aQ, aR, j, c int32
	var L, N, O, aS, aT, P, aU, aV, Q, R, aW, aX, aY, aZ, S, T int32
	var U, g, a0, a1, a2, a3, a4, a5, V, a6, a7, a8, W, a9, X, q int32
	var ba, Y, bb, bc, k, d, Z, aa, ab, bd, be, ac, bf, bg, ad, ae int32
	var bh, bi, bj, bk, af, ag, ah, h, bl, bm, bn, bo, bp, bq, ai, br int32
	var bs, bt int32
a:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if aj != 0 {
		goto b
	}
	m.StepsLeft = e - 1
	Fn1678(m, l0)
	a = m.M
	e = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ak != 0 {
		goto b
	}
	if l1 == 0 {
		m.StepsLeft = e
		return 0
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = J
	if l1 == 4 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	if a9 == 0 {
		goto c
	}
	X = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if X <= q {
		goto h
	}
	Y = X
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = e - 1
	Fn1707(m, l0, Y, bb-q, 0)
	a = m.M
	e = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bc
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	if Z == 16 {
		goto j
	}
	if Z < 8 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+bh))) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	af = bk - 8
l:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8]))) = af
k:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if uint32(ag) < uint32(ah) {
		goto m
	}
	h = ah
n:
	if h == 0 {
		goto d
	}
	if h != 0 {
		goto o
	}
p:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = bn + h
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bo + h
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bp + h
	bq = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bq - h
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ai - h
	if h != ai {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = br
d:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+16))
	if bt != 0 {
		goto c
	}
	m.StepsLeft = e
	return 0
q:
	m.StepsLeft = e
	return 0
b:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = n
	al = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(al+am))))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = s + l
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(s+an))) = uint8(n)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = t + l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(t+ao))) = uint8(n)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7]))) = u + l
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(u+ap))) = uint8(r)
	v = l0 + 148 + r<<2
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	ar = aq + l
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = as - l
	at = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	w = at + l
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = w
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[7])))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	if au != av {
		goto a
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x <= o {
		goto r
	}
	y = x
s:
	m.StepsLeft = e - 1
	Fn1707(m, l0, y, w-o, 0)
	a = m.M
	e = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ax
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(i)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if z == 16 {
		goto t
	}
	if z < 8 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(E+aC))) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	F = aF - 8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = F
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	H = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if uint32(G) < uint32(H) {
		goto w
	}
	f = H
x:
	if f == 0 {
		goto e
	}
	if f != 0 {
		goto y
	}
z:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aI + f
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + f
	aK = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aK + f
	aL = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aL - f
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I - f
	if f != I {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
e:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	if aO != 0 {
		goto a
	}
	goto q
r:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = aw + o
	goto s
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+20))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + B
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(A+ay))) = uint8(az)
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + B
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(C+aA))) = uint8(aB)
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))) = uint16(D)
	F = D
	goto v
w:
	f = G
	goto x
y:
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, aG, aH, f)
	goto z
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if 0 <= p {
		goto A
	}
	K = J
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	m.StepsLeft = e - 1
	Fn1707(m, l0, K, aQ-p, 1)
	a = m.M
	e = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aR
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	if L == 16 {
		goto C
	}
	if L < 8 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R + 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(R+aW))) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	S = aZ - 8
E:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = S
D:
	T = *(*int32)(unsafe.Add(a, uint32(c)+20))
	U = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(T) < uint32(U) {
		goto F
	}
	g = U
G:
	if g == 0 {
		goto f
	}
	if g != 0 {
		goto H
	}
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = a2 + g
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a3 + g
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = a4 + g
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a5 - g
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V - g
	if g != V {
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if a8 != 0 {
		goto J
	}
	W = 2
K:
	m.StepsLeft = e
	return W
A:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = aP + p
	goto B
C:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = N + O
	aS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(N+aS))) = uint8(aT)
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P + O
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(P+aU))) = uint8(aV)
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = uint16(Q)
	S = Q
	goto E
F:
	g = T
	goto G
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, a0, a1, g)
	goto I
J:
	W = 3
	goto K
c:
	m.StepsLeft = e
	return 1
h:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	Y = ba + q
	goto i
j:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa + ab
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bd))) = uint8(be)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac + ab
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+bf))) = uint8(bg)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = uint16(ad)
	af = ad
	goto l
m:
	h = ag
	goto n
o:
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, bl, bm, h)
	goto p
}
func Fn1891(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, bn, bo, bp, bq, br, q, bs, bt, bu, bv, e, c, k, ar, bw int32
	var bx, by, bz, bA, bB, bC, d, bD, r, bE, as, bF, s, bG, at, S int32
	var bH, bI, bJ, bK, bL, t, bM, bN, bO, bP, T, u, au, av, bQ, bR int32
	var bS, bT, bU, bV, bW, aw, bX, bY, U, ax, V, W, bZ, ay, az, b0 int32
	var b1, aA, b2, b3, b4, b5, b6, b7, b8, v, b9, ca, cb, aB, cc, X int32
	var cd, aC, ce, cf, w, cg, Y, ch, ci, cj, ck, cl, x, cm, cn, co int32
	var cp, Z, y, aD, aE, cq, cr, cs, ct, cu, cv, cw, aF, cx, cy, aa int32
	var aG, ab, ac, cz, aH, aI, cA, cB, aJ, cC, cD, cE, cF, cG, cH, cI int32
	var z, cJ, cK, cL, aK, aL, cM, A, cN, cO, n, cP, ad, cQ, cR, cS int32
	var cT, cU, B, cV, cW, cX, cY, ae, C, aM, aN, cZ, c0, c1, c2, c3 int32
	var c4, c5, aO, c6, c7, af, aP, ag, ah, c8, aQ, aR, c9, da, aS, db int32
	var dc, dd, de, df, dg, dh, D, di, dj, dk, aT, dl, E, dm, dn, F int32
	var G, do, aU, ai, aj, dp, dq, ak, dr, ds, H, dt, du, dv, i, dw int32
	var I, dx, J, dy, dz, dA, dB, dC, dD, dE, dF, dG, K, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, aV, aW, dP, dQ, aX, dR, dS, dT, dU, dV, dW int32
	var aY, dX, dY, dZ, d0, d1, aZ, d2, a0, p, d3, al, d4, am, a1, a2 int32
	var a3, an, d5, d6, L, d7, d8, d9, j, ea, o, eb, a4, ec, ed, ee int32
	var ef, eg, eh, ei, ej, ek, N, el, em, en, eo, ep, eq, er, es, a5 int32
	var a6, et, eu, a7, ev, ew, ex, ey, ez, eA, a8, eB, eC, eD, eE, eF int32
	var a9, eG, ba, O, eH, bb, ao, bc, bd, eI, eJ, P, eK, eL, eM, l int32
	var eN, be, eO, eP, eQ, eR, eS, eT, eU, eV, eW, Q, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, bf, bg, e5, e6, bh, e7, e8, e9, fa, fb, fc, bi int32
	var fd, fe, ff, fg, fh, bj, fi, bk, ap, fj, bl, bm, f, g, h, fk int32
	var fl, fm, fn, fo, fp, R, fq, fr, fs int32
	aq = 0
	bn = m.G1
	if bn == 2 {
		goto j
	}
	e = l0
	c = l1
	k = l2
	ar = aq
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	d = aq
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	r = ar
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	s = r
q:
	bG = m.G1
	at = 0
	if base.B2i32(bG == at)|base.B2i32(d == at) != 0 {
		goto r
	}
	X = s
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	w = X
u:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	A = w
w:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	n = A
y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	E = c
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	F = E
	G = n
b:
	do = m.G1
	if do != 0 {
		goto C
	}
	aU = 20090248
D:
	ai = G
	aj = aU
E:
	dp = m.G1
	if dp == 0 {
		goto F
	}
	ak = aj
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	H = ak
I:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	i = H
K:
	dw = m.G1
	if dw != 0 {
		goto L
	}
	I = base.B2i32(i == 2)
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	J = I
O:
	dy = m.G1
	if dy|J != 0 {
		goto P
	}
	p = i >> 1
Q:
	d3 = m.G1
	if d3 == 0 {
		goto R
	}
	a1 = p
	a2 = J
S:
	a3 = a1
	an = a2
T:
	d5 = m.G1
	if d5 == 0 {
		goto U
	}
	L = a3
V:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	j = L
X:
	ea = m.G1
	if ea != 0 {
		goto Y
	}
	o = base.B2i32(j == 2)
Z:
	eb = m.G1
	if eb != 0 {
		goto aa
	}
	if o != 0 {
		bd = j
		goto ab
	}
	a4 = base.B2i32(j&1 == 0)
ac:
	ec = m.G1
	if a4|ec != 0 {
		goto ad
	}
	O = j >> 1
ae:
	eH = m.G1
	if eH == 0 {
		goto af
	}
	bc = O
ag:
	bd = bc
ab:
	eI = m.G1
	if eI == 0 {
		goto ah
	}
	P = bd
ai:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	l = P
ak:
	eN = m.G1
	if eN != 0 {
		goto al
	}
	if l == 2 {
		goto c
	}
	be = base.B2i32(l&1 == 0)
am:
	eO = m.G1
	if be|eO != 0 {
		goto an
	}
	ap = l >> 1
ao:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
c:
	m.StepsLeft = b
	return
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = bs
	c = bv
	k = bt
	ar = bu
	goto k
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = h
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = g
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	m.StepsLeft = b
	return
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	d = bC
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = c
	r = base.B2i32(c != 2)
	goto o
p:
	if r != 0 {
		bF = *(*int32)(unsafe.Add(a, _consts[16]))
		s = bF
		goto q
	}
	as = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = as
	F = as
	G = r
	goto b
r:
	S = 0
	bH = m.G1
	if bH == 2 {
		goto aq
	}
	T = c
	u = s
	au = S
	av = S
ar:
	bQ = m.G1
	if bQ == 2 {
		goto as
	}
	aw = S
at:
	bX = m.G1
	if bX == 0 {
		goto au
	}
	V = au
	W = av
av:
	bZ = m.G1
	ay = 0
	if base.B2i32(bZ == ay)|base.B2i32(aw == ay) != 0 {
		goto aw
	}
	aA = u
ax:
	b2 = m.G1
	if b2 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		f = c
		g = s
		h = 0
		goto a
	}
	X = aB
	goto s
aq:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	T = bM
	u = bN
	au = bP
	av = bO
	goto ar
az:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = az
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	aB = 0
	goto d
as:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aw = bW
	goto at
au:
	bY = m.G0
	U = bY - 16
	m.G0 = U
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ax
	V = ax
	W = U
	goto av
aw:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn10750(m, V, T, u, az)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto az
	}
	aA = b0
	goto ax
ay:
	m.G0 = W + 16
	aB = aA
	goto d
t:
	if X != 0 {
		goto aA
	}
	aC = 20090232
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, _consts[17]))
	w = cf
	goto u
aA:
	aC = 20090240
	goto aB
v:
	Y = 0
	ch = m.G1
	if ch == 2 {
		goto aC
	}
	Z = c
	y = w
	aD = Y
	aE = Y
aD:
	cq = m.G1
	if cq == 2 {
		goto aE
	}
	aF = Y
aF:
	cx = m.G1
	if cx == 0 {
		goto aG
	}
	ab = aD
	ac = aE
aH:
	cz = m.G1
	aH = 0
	if base.B2i32(cz == aH)|base.B2i32(aF == aH) != 0 {
		goto aI
	}
	aJ = y
aJ:
	cC = m.G1
	if cC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = 1
	cM = m.G1
	if cM == aL {
		f = c
		g = w
		h = aL
		goto a
	}
	A = aK
	goto w
aC:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 16
	cl = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	co = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(x)+12))
	Z = cm
	y = cn
	aD = cp
	aE = co
	goto aD
aL:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aI
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ab
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	aK = 0
	goto e
aE:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aF = cw
	goto aF
aG:
	cy = m.G0
	aa = cy - 16
	m.G0 = aa
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aG
	ab = aG
	ac = aa
	goto aH
aI:
	aI = 0
	m.StepsLeft = b - 1
	cA = Fn10750(m, ab, Z, y, aI)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aL
	}
	aJ = cA
	goto aJ
aK:
	m.G0 = ac + 16
	aK = aJ
	goto e
x:
	if A != 0 {
		F = c
		G = A
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, _consts[18]))
	n = cO
	goto y
z:
	ad = 0
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	ae = c
	C = n
	aM = ad
	aN = ad
aN:
	cZ = m.G1
	if cZ == 2 {
		goto aO
	}
	aO = ad
aP:
	c6 = m.G1
	if c6 == 0 {
		goto aQ
	}
	ag = aM
	ah = aN
aR:
	c8 = m.G1
	aQ = 0
	if base.B2i32(c8 == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aS
	}
	aS = C
aT:
	db = m.G1
	if db == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		f = c
		g = n
		h = 2
		goto a
	}
	E = aT
	goto A
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(B)))
	cW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ae = cV
	C = cW
	aM = cY
	aN = cX
	goto aN
aV:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aR
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	aT = 0
	goto f
aO:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aO = c5
	goto aP
aQ:
	c7 = m.G0
	af = c7 - 16
	m.G0 = af
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aP
	ag = aP
	ah = af
	goto aR
aS:
	aR = 0
	m.StepsLeft = b - 1
	c9 = Fn10750(m, ag, ae, C, aR)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aV
	}
	aS = c9
	goto aT
aU:
	m.G0 = ah + 16
	aT = aS
	goto f
B:
	dn = base.B2i32(E == 0)
	if E == 0 {
		F = dn
		G = n
		goto b
	}
	ai = n
	aj = 20090256
	goto E
C:
	aU = F
	goto D
F:
	dq = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = dq
	ak = base.B2i32(k == 2)
	goto G
H:
	if ak != 0 {
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, _consts[14]))
	H = ds
	goto I
J:
	m.StepsLeft = b - 1
	du = Fn5894(m, k, H)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		f = H
		g = ai
		h = 3
		goto a
	}
	i = du
	goto K
L:
	I = ai
	goto M
N:
	if I != 0 {
		a3 = i
		an = I
		goto T
	}
	J = base.B2i32(i&1 == 0)
	goto O
P:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 4) != 0 {
		goto aW
	}
	a0 = i
aX:
	p = a0
	goto Q
aW:
	dA = m.G1
	if dA == 2 {
		goto aY
	}
	K = i
aZ:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto a0
	}
	aV = 0
a1:
	if base.B2i32(dH == 0)|base.B2i32(aV == 0) != 0 {
		goto a2
	}
	aX = K
a3:
	dR = m.G1
	if dR == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		f = i
		g = J
		h = 4
		goto a
	}
	a0 = aZ
	goto aX
aY:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	K = dG
	goto aZ
a5:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aW
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + aY
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = K
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + aY
	aZ = 0
	goto g
a0:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aV = dO
	goto a1
a2:
	aW = 0
	m.StepsLeft = b - 1
	dP = Fn7348(m, K, aW)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a5
	}
	aX = dP
	goto a3
a4:
	aZ = aX
	goto g
R:
	al = 256
	d4 = base.B2i32(uint32(al) < uint32(p))
	if uint32(al) < uint32(p) {
		goto a6
	}
	am = al
a7:
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = am
	a1 = am
	a2 = d4
	goto S
a6:
	am = p
	goto a7
U:
	d6 = *(*int32)(unsafe.Add(a, _consts[15]))
	L = d6
	goto V
W:
	m.StepsLeft = b - 1
	d8 = Fn5894(m, k, L)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		f = L
		g = an
		h = 5
		goto a
	}
	j = d8
	goto X
Y:
	o = an
	goto Z
aa:
	a4 = o
	goto ac
ad:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 6) != 0 {
		goto a8
	}
	ba = j
a9:
	O = ba
	goto ae
a8:
	ee = m.G1
	if ee == 2 {
		goto ba
	}
	N = j
bb:
	el = m.G1
	em = m.G1
	if em == 2 {
		goto bc
	}
	a5 = 0
bd:
	if base.B2i32(el == 0)|base.B2i32(a5 == 0) != 0 {
		goto be
	}
	a7 = N
bf:
	ev = m.G1
	if ev == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eG = m.G1
	if eG == 1 {
		f = j
		g = o
		h = 6
		goto a
	}
	ba = a9
	goto a9
ba:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	N = ek
	goto bb
bh:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a6
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + a8
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = N
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + a8
	a9 = 0
	goto h
bc:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	a5 = es
	goto bd
be:
	a6 = 0
	m.StepsLeft = b - 1
	et = Fn7348(m, N, a6)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bh
	}
	a7 = et
	goto bf
bg:
	a9 = a7
	goto h
af:
	bb = 256
	if uint32(O) <= uint32(bb) {
		goto bi
	}
	ao = O
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = ao
	bc = ao
	goto ag
bi:
	ao = bb
	goto bj
ah:
	eJ = *(*int32)(unsafe.Add(a, _consts[19]))
	P = eJ
	goto ai
aj:
	m.StepsLeft = b - 1
	eL = Fn5894(m, k, P)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		f = P
		g = o
		h = 7
		goto a
	}
	l = eL
	goto ak
al:
	be = k
	goto am
an:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(d == 8) != 0 {
		goto bk
	}
	bk = l
bl:
	ap = bk
	goto ao
bk:
	eQ = m.G1
	if eQ == 2 {
		goto bm
	}
	Q = l
bn:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bo
	}
	bf = 0
bp:
	if base.B2i32(eX == 0)|base.B2i32(bf == 0) != 0 {
		goto bq
	}
	bh = Q
br:
	e7 = m.G1
	if e7 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fi = m.G1
	if fi == 1 {
		f = l
		g = o
		h = 8
		goto a
	}
	bk = bj
	goto bl
bm:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	Q = eW
	goto bn
bt:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bg
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bi
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = Q
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bi
	bj = 0
	goto i
bo:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bf = e4
	goto bp
bq:
	bg = 0
	m.StepsLeft = b - 1
	e5 = Fn7348(m, Q, bg)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bt
	}
	bh = e5
	goto br
bs:
	bj = bh
	goto i
ap:
	bl = 1024
	if uint32(ap) <= uint32(bl) {
		goto bu
	}
	bm = ap
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = bm
	goto c
bu:
	bm = bl
	goto bv
}
func Fn1900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, n, a7, a8, a9, ba, bb, bc, bd, c, h int32
	var ak, T, y, al, z, be, bf, bg, bh, bi, bj, bk, j, bl, bm, am int32
	var bn, G, i, bo, an, bp, bq, br, bs, bt, ao, bu, bv, H, U, bw int32
	var bx, by, bz, bA, bB, bC, bD, ap, bE, bF, aq, bG, bH, bI, bJ, bK int32
	var bL, bM, ar, bN, bO, bP, as, bQ, V, bR, at, A, k, bS, bT, au int32
	var av, I, W, f, bU, J, X, Y, bV, aw, bW, bX, K, bY, ax, ay int32
	var L, az, aA, aB, N, Z, d, bZ, aa, b0, b1, b2, b3, b4, aC, b5 int32
	var b6, O, aD, b7, b8, b9, ca, cb, cc, cd, aE, ce, aF, o, aG, cf int32
	var cg, ch, aH, ci, cj, ab, ck, aI, cl, cm, cn, co, cp, cq, cr, aJ int32
	var cs, ct, cu, aK, cv, aL, cw, ac, aM, cx, e, l, g, cy, aN, cz int32
	var cA, cB, cC, cD, cE, cF, aO, aP, cG, aQ, cH, cI, aR, cJ, cK, ad int32
	var P, B, cL, Q, cM, ae, cN, aS, cO, aT, aU, aV, aW, af, ag, ah int32
	var ai, cP, R, D, C, E, F, cQ, cR, S, cS, cT, cU, aX, aY, aZ int32
	var a0, a1, cV, cW, aj, cX, cY, cZ, p, q, r, s, t, u, v, c0 int32
	var c1, c2, c3, c4, c5, w, c6, c7, c8 int32
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	c = l0
	h = l1
	ak = x
	T = x
	y = x
	al = x
	z = x
i:
	be = m.G1
	if be == 2 {
		goto j
	}
	j = x
k:
	bl = m.G1
	if bl == 0 {
		goto l
	}
	G = ak
	i = al
m:
	bo = m.G1
	an = 0
	if base.B2i32(bo == an)|base.B2i32(j == an) != 0 {
		goto n
	}
	V = G
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	A = V
	k = T
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	I = A
	W = y
	f = z
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	Y = W
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	bX = m.G1
	if bX == 0 {
		goto x
	}
	K = Y
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	N = h
	Z = I
	d = k
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	aL = N
C:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	e = aL
	l = Z
	g = K
E:
	cy = m.G1
	if l != 0 {
		goto F
	}
	aN = 1
G:
	if aN != 0 {
		goto H
	}
I:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto J
	}
	if e == 0 {
		af = e
		ag = l
		ah = g
		ai = f
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = base.B2i32(uint32(e) <= uint32(cE-cF))
K:
	if aO != 0 {
		goto L
	}
	aP = 1
M:
	if aP != 0 {
		goto N
	}
O:
	cI = m.G1
	if cI == 0 {
		goto P
	}
	aT = e
	aU = l
	aV = g
	aW = f
Q:
	af = aT
	ag = aU
	ah = aV
	ai = aW
c:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	R = af
	D = ag
	C = d
	E = ah
	F = ai
b:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	S = R
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
V:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	aX = S
	aY = D
	aZ = C
	a0 = E
	a1 = F
X:
	cV = m.G1
	if cV == 0 {
		goto Y
	}
	aj = c
Z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 6) != 0 {
		goto aa
	}
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = a7
	h = bd
	ak = a8
	T = a9
	y = ba
	al = bb
	z = bc
	goto i
a:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = v
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 28
	m.StepsLeft = b
	return 0
j:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto k
l:
	bm = m.G0
	am = bm - 16
	m.G0 = am
	bn = *(*int32)(unsafe.Add(a, _consts[20]))
	G = bn
	i = am
	goto m
n:
	bp = m.G1
	if bp == 2 {
		goto ad
	}
	H = c
	U = G
ae:
	bw = m.G1
	bx = m.G1
	if bx == 2 {
		goto af
	}
	ap = 0
ag:
	if base.B2i32(bw == 0)|base.B2i32(ap == 0) != 0 {
		goto ah
	}
	aq = H
ai:
	bG = m.G1
	if bG == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		p = c
		q = h
		r = G
		s = T
		t = y
		u = z
		v = 0
		goto a
	}
	V = as
	goto o
ad:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(ao)))
	bv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	H = bu
	U = bv
	goto ae
ak:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = H
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = U
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	as = 0
	goto d
af:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ap = bD
	goto ag
ah:
	m.StepsLeft = b - 1
	bE = Fn10545(m, H, U, 2)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ak
	}
	aq = bE
	goto ai
aj:
	as = aq
	goto d
p:
	if V&-3 != 0 {
		goto al
	}
	at = 19316084
am:
	A = base.B2i32(c == 0)
	k = at
	goto q
al:
	at = 19316020
	goto am
r:
	if A != 0 {
		R = h
		D = A
		C = k
		E = y
		F = z
		goto b
	}
	if c&3 != 0 {
		R = h
		D = A
		C = k
		E = y
		F = z
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&31 != 12 {
		R = h
		D = A
		C = k
		E = y
		F = z
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = au & -2
	I = av
	W = av
	f = au
	goto s
t:
	J = W
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == J {
		K = J
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if X != 0 {
		J = X
		goto an
	}
	Y = X
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, I, k)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bW = m.G1
	if bW == aw {
		p = c
		q = h
		r = I
		s = k
		t = Y
		u = f
		v = aw
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ax = c + 20
	ay = f & 1
	if ay == 0 {
		goto ao
	}
	aA = ay
	aB = ax
ap:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	N = i + 4
	Z = aA
	d = aB
	goto A
ao:
	L = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = base.B2i32(L == 0)
	if L == 0 {
		aX = h
		aY = az
		aZ = L
		a0 = K
		a1 = f
		goto X
	}
	aA = az
	aB = L
	goto ap
B:
	aa = 0
	b0 = m.G1
	if b0 == 2 {
		goto aq
	}
	O = N
	aD = aa
ar:
	b7 = m.G1
	if b7 == 2 {
		goto as
	}
	aE = aa
at:
	ce = m.G1
	if ce == 0 {
		goto au
	}
	o = aD
	aG = aa
av:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
ax:
	ch = m.G1
	aH = 0
	if base.B2i32(ch == aH)|base.B2i32(aE == aH) != 0 {
		goto ay
	}
	ab = o
az:
	ck = m.G1
	if ck == 0 {
		goto aA
	}
aB:
	aI = ab
aC:
	cl = m.G1
	if cl == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cv = m.G1
	if cv == 1 {
		p = c
		q = N
		r = Z
		s = d
		t = K
		u = f
		v = 2
		goto a
	}
	aL = aK
	goto C
aq:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	O = b5
	aD = b6
	goto ar
aE:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = O
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = o
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 8
	aK = 0
	goto e
as:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aE = cd
	goto at
au:
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	o = aF
	aG = base.B2i32(aF == 0)
	goto av
aw:
	if aG != 0 {
		goto f
	}
	if o&3 != 0 {
		goto f
	}
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if cg&31 == 5 {
		aI = o
		goto aC
	}
f:
	goto ax
ay:
	m.StepsLeft = b - 1
	ci = Fn7537(m, o, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aE
	}
	ab = ci
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(O))) = ab
	goto aB
aD:
	aK = aI
	goto e
D:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	aM = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+68))
	e = aM
	l = base.B2i32(uint32(aM) <= uint32(cx))
	g = ac
	goto E
F:
	aN = cy
	goto G
H:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(j == 3) != 0 {
		goto aF
	}
aG:
	cB = m.G1
	if cB == 0 {
		af = e
		ag = l
		ah = g
		ai = f
		goto c
	}
	goto I
aF:
	m.StepsLeft = b - 1
	Fn1883(m, d, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		p = c
		q = e
		r = l
		s = d
		t = g
		u = f
		v = 3
		goto a
	}
	goto aG
J:
	aO = l
	goto K
L:
	aP = cC
	goto M
N:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(j == 4) != 0 {
		goto aH
	}
aI:
	goto O
aH:
	aQ = 1
	m.StepsLeft = b - 1
	Fn1885(m, d, 0, e, aQ)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aQ {
		p = c
		q = e
		r = l
		s = d
		t = g
		u = f
		v = 4
		goto a
	}
	goto aI
P:
	aR = g + 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cJ&32 != 0 {
		goto aJ
	}
	ad = aR
aK:
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(P) < uint32(e) {
		goto aL
	}
	B = e
aM:
	if B != 0 {
		goto aN
	}
aO:
	if uint32(e) <= uint32(P) {
		ae = P
		goto g
	}
	Q = e - B
	if Q == 0 {
		ae = Q
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryFill(m, cM+B, int32(0), Q)
	ae = Q
g:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cN + e
	aS = i + 12
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aS
	cO = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = cO
	aU = B
	aV = ae
	aW = ad
	goto Q
aJ:
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	ad = cK
	goto aK
aL:
	B = P
	goto aM
aN:
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, cL, ad, B)
	goto aO
R:
	m.G0 = i + 16
	m.StepsLeft = b
	return c
S:
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	S = cR
	goto T
U:
	m.StepsLeft = b - 1
	Fn5000(m, c, S)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		p = c
		q = S
		r = D
		s = C
		t = E
		u = F
		v = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cW = *(*int32)(unsafe.Add(a, _consts[21]))
	aj = cW
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, aj, 16797869, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		p = aj
		q = aX
		r = aY
		s = aZ
		t = a0
		u = a1
		v = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2151(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bR, bS, bT, bU, bV, h, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, L, X, Y, Z, aa, ab, ac, ad, ax, ae, b6, b7, b8, b9, ca int32
	var cb, cc, e, cd, aY, G, ce, cf, cg, ch, ci, N, cj, ck, cl, cm int32
	var cn, aZ, a0, a1, ay, af, co, cp, cq, cr, cs, ct, cu, ag, cv, cw int32
	var a2, cx, cy, O, ah, ai, cz, a3, cA, a4, cB, cC, az, cD, aj, cE int32
	var a5, ak, cF, cG, a6, cH, P, cI, a7, a8, aA, aB, cJ, cK, cL, a9 int32
	var cM, ba, cN, aC, aD, aE, aF, cO, cP, cQ, cR, cS, cT, Q, cU, cV int32
	var cW, bb, cX, d, cY, cZ, bc, c0, aG, c1, aH, c2, bd, aI, D, al int32
	var w, x, y, z, aJ, c3, be, c4, c5, c6, c7, c8, c9, da, bf, db int32
	var dc, dd, de, df, dg, dh, bg, di, dj, am, dk, bh, dl, dm, aK, dn int32
	var do, dp, dq, dr, ds, bi, dt, du, dv, dw, dx, bj, dy, f, dz, A int32
	var dA, dB, R, dC, bk, dD, dE, dF, aL, dG, E, dH, bl, dI, dJ, B int32
	var dK, bm, bn, bo, bp, i, bq, dL, br, bs, bt, bu, C, c, bv, bw int32
	var F, v, dM, bx, aM, H, dN, by, dO, dP, bz, bA, bB, I, J, dQ int32
	var dR, dS, an, dT, aN, dU, dV, dW, dX, dY, bC, dZ, d0, bD, bE, d1 int32
	var d2, d3, d4, d5, d6, d7, bF, d8, d9, aO, bG, aP, aQ, ea, bH, eb int32
	var ec, ed, ee, ef, eg, eh, ei, bI, ej, ek, el, em, en, eo, ep, S int32
	var eq, er, T, ao, aR, K, es, et, eu, ap, U, ev, ew, ex, aS, ey int32
	var aq, V, ar, as, at, au, av, ez, bJ, eA, eB, eC, eD, eE, aT, eF int32
	var eG, eH, W, aU, bK, eI, eJ, eK, eL, eM, eN, eO, aV, eP, eQ, aw int32
	var bL, eR, bM, bN, eS, eT, eU, eV, aW, eW, bO, eX, eY, bP, bQ, eZ int32
	var e0, e1, e2, e3, e4, aX, e5, e6, e7, e8, e9, fa, j, k, l, n int32
	var o, p, q, r, s, t, fb, fc, fd, fe, ff, fg, u, fh, fi, fj int32
	g = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	L = l0
	X = g
	Y = g
	Z = g
	aa = g
	ab = g
	ac = g
	ad = g
	ax = g
	ae = g
k:
	b6 = m.G1
	if b6 == 2 {
		goto l
	}
	e = g
m:
	cd = m.G1
	aY = 0
	if base.B2i32(cd == aY)|base.B2i32(e == aY) != 0 {
		goto n
	}
	d = ax
o:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	aG = ac
q:
	c1 = m.G1
	if c1 != 0 {
		goto r
	}
	aH = base.B2i32(aG == 2)
s:
	c2 = m.G1
	if c2 == 0 {
		goto t
	}
	bd = Y
u:
	aI = aH
	D = bd
	al = Z
	w = aa
	x = ab
	y = aG
	z = ad
	aJ = ae
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	f = aJ
x:
	dz = m.G1
	if dz != 0 {
		goto y
	}
	A = base.B2i32(D != 2)
z:
	dA = m.G1
	if dA == 0 {
		goto A
	}
	R = al
B:
	dC = m.G1
	if R != 0 {
		goto C
	}
	bk = 1
D:
	if bk != 0 {
		goto E
	}
	E = R
F:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	B = D
H:
	dK = m.G1
	if dK == 0 {
		goto I
	}
	bo = A
J:
	bp = bo
	i = B
	bq = E
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	bs = bp
	bt = bq
	bu = z
M:
	C = bs
	c = bt
	bv = w
	bw = x
	F = y
	v = bu
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = m.G1
	if dM == 0 {
		goto O
	}
	aM = bv
	H = bw
P:
	dN = m.G1
	if dN == 0 {
		goto Q
	}
	I = aM
	J = H
R:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
	an = C
T:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
	S = F
X:
	eq = m.G1
	if eq == 0 {
		goto Y
	}
	T = an
	ao = I
	aR = J
	K = S
d:
	es = m.G1
	if es == 0 {
		goto Z
	}
	ap = ao
	U = aR
aa:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	aS = ap
ac:
	ey = m.G1
	if ey == 0 {
		goto ad
	}
	aq = T
	V = i
	ar = c
	as = aS
	at = U
	au = K
	av = v
b:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 9) != 0 {
		goto ae
	}
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
e:
	fa = m.G1
	if fa == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 40
	bV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	L = bW
	X = b5
	Y = bX
	Z = bY
	aa = bZ
	ab = b0
	ac = b1
	ad = b2
	ax = b3
	ae = b4
	goto k
a:
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = t
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 4
	fg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = s
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 40
	m.StepsLeft = b
	return 0
l:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e = cc
	goto m
n:
	G = 0
	ce = m.G1
	if ce == 2 {
		goto ai
	}
	aZ = G
	a0 = G
	a1 = G
	ay = G
	af = G
aj:
	co = m.G1
	if co == 2 {
		goto ak
	}
	ag = G
al:
	cv = m.G1
	if cv == 0 {
		goto am
	}
	O = aZ
	ah = a0
	ai = a1
an:
	cz = m.G1
	if ah != 0 {
		goto ao
	}
	a3 = 1
ap:
	if a3 != 0 {
		goto aq
	}
	aj = O
ar:
	cE = m.G1
	if cE == 0 {
		goto as
	}
	ak = ah
at:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(ag == 1) != 0 {
		goto au
	}
	P = aj
av:
	cI = m.G1
	if cI == 0 {
		goto aw
	}
	aA = ak
	aB = af
ax:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ag == 2) != 0 {
		goto ay
	}
	a9 = ay
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
aB:
	ba = P
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		j = X
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = ad
		r = ax
		s = ae
		t = 0
		goto a
	}
	d = bb
	goto o
ai:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aZ = cj
	a0 = cn
	a1 = ck
	ay = cm
	af = cl
	goto aj
c:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aF
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = ay
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	bb = 0
	goto f
ak:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ag = cu
	goto al
am:
	cw = m.G0
	a2 = cw - 16
	m.G0 = a2
	cx = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	cy = Fn5675(m, 24)
	a = m.M
	b = m.StepsLeft
	O = cx
	ah = base.B2i32(cy == 0)
	ai = a2
	goto an
ao:
	a3 = cz
	goto ap
aq:
	cA = m.G1
	a4 = 0
	if base.B2i32(cA == a4)|base.B2i32(ag == a4) != 0 {
		goto aE
	}
	az = O
aF:
	cD = m.G1
	if cD == 0 {
		ba = az
		goto aC
	}
	aj = az
	goto ar
aE:
	m.StepsLeft = b - 1
	cB = Fn5522(m, O, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		aC = O
		aD = ah
		aE = af
		aF = 0
		goto c
	}
	az = cB
	goto aF
as:
	m.StepsLeft = b - 1
	a5 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = a5
	ak = a5
	goto at
au:
	m.StepsLeft = b - 1
	cG = Fn5521(m, ak, aj, 7, 24)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cH = m.G1
	if cH == a6 {
		aC = aj
		aD = ak
		aE = af
		aF = a6
		goto c
	}
	P = cG
	goto av
aw:
	a7 = P + 20
	*(*int32)(unsafe.Add(a, uint32(a7))) = 0
	a8 = P + 12
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	aA = a7
	aB = a8
	goto ax
ay:
	m.StepsLeft = b - 1
	cK = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aC = P
		aD = aA
		aE = aB
		aF = 2
		goto c
	}
	a9 = cK
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9
	goto aB
aD:
	m.G0 = ai + 16
	bb = ba
	goto f
p:
	m.StepsLeft = b - 1
	cZ = Fn2137(m, L)
	a = m.M
	b = m.StepsLeft
	bc = 1
	c0 = m.G1
	if c0 == bc {
		j = X
		k = Y
		l = Z
		n = aa
		o = ab
		p = ac
		q = ad
		r = d
		s = ae
		t = bc
		goto a
	}
	aG = cZ
	goto q
r:
	aH = X
	goto s
t:
	if aH != 0 {
		goto e
	}
	bd = 2
	goto u
w:
	be = 0
	c4 = m.G1
	if c4 == 2 {
		goto aG
	}
	bf = be
aH:
	db = m.G1
	if db == 2 {
		goto aI
	}
	bg = be
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	am = bf
aL:
	dk = m.G1
	bh = 0
	if base.B2i32(dk == bh)|base.B2i32(bg == bh) != 0 {
		goto aM
	}
	aK = am
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dy = m.G1
	if dy == 1 {
		j = aI
		k = D
		l = al
		n = w
		o = x
		p = y
		q = z
		r = d
		s = aJ
		t = 2
		goto a
	}
	f = bj
	goto x
aG:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bf = da
	goto aH
aP:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bi
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = am
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + bi
	bj = 0
	goto g
aI:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bg = dh
	goto aJ
aK:
	dj = *(*int32)(unsafe.Add(a, _consts[23]))
	am = dj
	goto aL
aM:
	m.StepsLeft = b - 1
	dl = Fn5522(m, am, 8, 40)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aP
	}
	aK = dl
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint32(aK+12))) = 2
	bj = aK
	goto g
y:
	A = aI
	goto z
A:
	if A != 0 {
		bp = A
		i = D
		bq = al
		goto K
	}
	dB = *(*int32)(unsafe.Add(a, _consts[24]))
	R = dB
	goto B
C:
	bk = dC
	goto D
E:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(e == 3) != 0 {
		goto aQ
	}
	aL = R
aR:
	dG = m.G1
	if dG == 0 {
		goto aS
	}
aT:
	E = aL
	goto F
aQ:
	m.StepsLeft = b - 1
	dE = Fn9860(m, 16806829, 7)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		j = A
		k = D
		l = R
		n = w
		o = x
		p = y
		q = z
		r = d
		s = f
		t = 3
		goto a
	}
	aL = dE
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[24])) = aL
	goto aT
G:
	bl = 0
	m.StepsLeft = b - 1
	dI = Fn10737(m, L, E, bl, bl)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		j = A
		k = D
		l = E
		n = w
		o = x
		p = y
		q = z
		r = d
		s = f
		t = 4
		goto a
	}
	B = dI
	goto H
I:
	if B == 0 {
		aq = A
		V = B
		ar = E
		as = w
		at = x
		au = y
		av = z
		goto b
	}
	if B&3 != 0 {
		aq = A
		V = B
		ar = E
		as = w
		at = x
		au = y
		av = z
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = base.B2i32(bm&31 != 7)
	if bm&31 != 7 {
		aq = bn
		V = B
		ar = E
		as = w
		at = x
		au = y
		av = z
		goto b
	}
	bo = bn
	goto J
L:
	br = 0
	bs = i + 12
	bt = br
	bu = br
	goto M
O:
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = bx & 8192
	H = bx
	goto P
Q:
	if aM == 0 {
		goto aU
	}
	bz = base.B2i32(uint32(c) < uint32(int32(uint32(H)>>15)&127))
	if uint32(c) < uint32(int32(uint32(H)>>15)&127) {
		T = C
		ao = C
		aR = bz
		K = F
		goto d
	}
	bA = C
	bB = bz
aV:
	I = bA
	J = bB
	goto R
aU:
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	dO = base.B2i32(by <= c)
	if by <= c {
		bA = dO
		bB = H
		goto aV
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	T = C
	ao = dP
	aR = H
	K = F
	goto d
S:
	m.StepsLeft = b - 1
	dR = Fn3907(m, d, f)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = C
		k = i
		l = c
		n = I
		o = J
		p = F
		q = v
		r = d
		s = f
		t = 5
		goto a
	}
	an = dR
	goto T
U:
	aN = 0
	dU = m.G1
	if dU == 2 {
		goto aW
	}
	bD = aN
	bE = aN
aX:
	d1 = m.G1
	if d1 == 2 {
		goto aY
	}
	bF = aN
aZ:
	d8 = m.G1
	if d8 == 0 {
		goto a0
	}
	aP = bD
	aQ = bE
a1:
	ea = m.G1
	bH = 0
	if base.B2i32(ea == bH)|base.B2i32(bF == bH) != 0 {
		goto a2
	}
a3:
	ec = m.G1
	if ec == 0 {
		goto a4
	}
h:
	em = m.G1
	if em == 1 {
		j = an
		k = i
		l = c
		n = I
		o = J
		p = F
		q = v
		r = d
		s = f
		t = 6
		goto a
	}
	goto V
aW:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	bD = d0
	bE = dZ
	goto aX
a5:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aP
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	goto h
aY:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bF = d7
	goto aZ
a0:
	d9 = m.G0
	aO = d9 - 16
	m.G0 = aO
	m.StepsLeft = b - 1
	bG = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bG
	aP = bG
	aQ = aO
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn10059(m, aP)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a5
	}
	goto a3
a4:
	m.G0 = aQ + 16
	goto h
W:
	m.StepsLeft = b - 1
	eo = Fn2137(m, L)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		j = an
		k = i
		l = c
		n = I
		o = J
		p = F
		q = v
		r = d
		s = f
		t = 7
		goto a
	}
	S = eo
	goto X
Y:
	er = base.B2i32(S != 2)
	if S != 2 {
		aI = er
		D = i
		al = c
		w = I
		x = J
		y = S
		z = v
		aJ = f
		goto v
	}
	goto e
Z:
	et = *(*int32)(unsafe.Add(a, uint32(ao+v)))
	m.StepsLeft = b - 1
	eu = Fn3917(m, K, c)
	a = m.M
	b = m.StepsLeft
	ap = et
	U = eu
	goto aa
ab:
	m.StepsLeft = b - 1
	ew = Fn5910(m, f, ap, U)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		j = T
		k = i
		l = c
		n = ap
		o = U
		p = K
		q = v
		r = d
		s = f
		t = 8
		goto a
	}
	aS = ew
	goto ac
ad:
	C = T
	c = c + 1
	bv = aS
	bw = U
	F = K
	v = v + 4
	goto N
ae:
	bJ = 0
	eA = m.G1
	if eA == 2 {
		goto a6
	}
	W = V
	aU = 7
	bK = bJ
a7:
	eI = m.G1
	if eI == 2 {
		goto a8
	}
	aV = bJ
a9:
	eP = m.G1
	eQ = m.G1
	if eQ != 0 {
		goto ba
	}
	aw = base.B2i32(W != 10)
bb:
	if aw != 0 {
		goto bc
	}
	bL = 1
bd:
	if bL != 0 {
		goto be
	}
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
	aW = aw
bh:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(aV == 1) != 0 {
		goto bi
	}
bj:
	eY = m.G1
	if eY == 0 {
		goto bk
	}
bl:
	e8 = m.G1
	if e8 == 1 {
		j = aq
		k = V
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = d
		s = f
		t = 9
		goto a
	}
	goto af
a6:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 12
	eE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(aT)))
	eG = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	W = eF
	aU = eG
	bK = eH
	goto a7
i:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bQ
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = W
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = bP
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto bl
a8:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	aV = eO
	goto a9
ba:
	aw = bK
	goto bb
bc:
	bL = eP
	goto bd
be:
	eR = m.G1
	bM = 0
	if base.B2i32(eR == bM)|base.B2i32(aV == bM) != 0 {
		goto bm
	}
bn:
	eT = m.G1
	if eT == 0 {
		goto bo
	}
	goto bf
bm:
	bN = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bN)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bP = aw
		bQ = bN
		goto i
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	eV = Fn5003(m, W)
	a = m.M
	b = m.StepsLeft
	aW = eV
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5002(m, W, aW, aU)
	a = m.M
	b = m.StepsLeft
	bO = 1
	eX = m.G1
	if eX == bO {
		bP = aW
		bQ = bO
		goto i
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b
	return d
}
func Fn2361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ag, ah, ai, aj, ak, p, al, am, an, ao, ap, q, H, P, x int32
	var I, aq, ar, as, at, au, av, aw, e, ax, ay, Q, c, az, J, R int32
	var S, r, s, y, aA, T, U, aB, aC, aD, V, aE, aF, l, K, d int32
	var aG, aH, z, aI, n, o, aJ, aK, aL, aM, aN, aO, aP, A, aQ, aR int32
	var aS, B, aT, aU, aV, f, C, W, aW, aX, D, aY, X, E, aZ, a0 int32
	var a1, t, a2, a3, F, Y, L, a4, a5, a6, a7, N, u, a8, Z, aa int32
	var O, a9, ba, bb, bc, ab, ac, ad, bd, ae, be, af, G, bf, g, h int32
	var i, j, k, bg, bh, bi, bj, bk, bl, v, bm, bn, bo int32
	var bp int64
	w = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = l0
	H = l1
	P = w
	x = w
	I = w
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	e = w
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	c = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	r = q
	s = H
	y = I
k:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(e == T) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		goto n
	}
o:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
q:
	aF = m.G1
	if aF == 0 {
		G = s
		goto c
	}
	l = r
	K = s
	d = y
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	z = x
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	n = K
	o = z
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
z:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	A = l
D:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	B = A
H:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	aV = m.G1
	if aV == 0 {
		G = n
		goto c
	}
	f = B
	C = n
	W = o
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	D = W
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	E = C
O:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	a1 = m.G1
	if a1 == 0 {
		G = E
		goto c
	}
	t = E
R:
	a2 = m.G1
	if a2 == 0 {
		goto S
	}
	N = t
	u = D
T:
	a8 = m.G1
	if a8|N == 0 {
		goto U
	}
	O = N
V:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 7) != 0 {
		goto W
	}
X:
	bb = m.G1
	if bb == 0 {
		goto Y
	}
	ab = d
Z:
	ac = O
	ad = ab
aa:
	bd = m.G1
	if bd == 0 {
		goto ab
	}
	af = ac
ac:
	G = af
c:
	bf = m.G1
	if bf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	am = *(*int32)(unsafe.Add(a, uint32(p)+4))
	an = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+16))
	q = al
	H = am
	P = an
	x = ao
	I = ap
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	e = aw
	goto g
h:
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	c = Q
	goto i
j:
	if q != 0 {
		goto ae
	}
	R = I
	S = 16792154
af:
	r = S
	s = 21
	y = R
	goto k
ae:
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J != 0 {
		l = q
		K = H
		d = J
		goto r
	}
	R = J
	S = 16792109
	goto af
l:
	U = 0
	m.StepsLeft = b - 1
	Fn2159(m, 21, r, U)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		g = r
		h = s
		i = x
		j = y
		k = U
		goto a
	}
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 96601
	*(*int32)(unsafe.Add(a, uint32(c))) = 16872197
	goto o
p:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, c)
	a = m.M
	b = m.StepsLeft
	V = 1
	aE = m.G1
	if aE == V {
		g = r
		h = s
		i = x
		j = y
		k = V
		goto a
	}
	goto q
s:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l)+151)))
	z = base.B2i32(aH == 1)
	goto t
u:
	if z != 0 {
		f = l
		C = K
		W = z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 96605
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16872197
	n = 21
	o = c + 48
	goto v
w:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, o)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		g = l
		h = n
		i = o
		j = d
		k = 2
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 21
	goto z
A:
	m.StepsLeft = b - 1
	Fn2242(m, d, 21)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = l
		h = n
		i = o
		j = d
		k = 3
		goto a
	}
	goto B
C:
	aP = *(*int32)(unsafe.Add(a, uint32(l)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aP
	A = c + 32
	goto D
E:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913815, A)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		g = A
		h = n
		i = o
		j = d
		k = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 96609
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16872197
	B = c + 16
	goto H
I:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, B)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		g = B
		h = n
		i = o
		j = d
		k = 5
		goto a
	}
	goto J
L:
	aX = int32(*(*int16)(unsafe.Add(a, uint32(f)+16)))
	D = base.B2i32(uint32(C) < uint32(aX))
	goto M
N:
	if D != 0 {
		t = C
		goto R
	}
	X = 25
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = X
	E = X
	goto O
P:
	m.StepsLeft = b - 1
	Fn2242(m, d, 25)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = f
		h = E
		i = D
		j = d
		k = 6
		goto a
	}
	goto Q
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+100))
	F = a3 + t*40
	Y = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if Y == 0 {
		goto b
	}
	if 30 < uint32(t) {
		goto ag
	}
	L = int32(1) << (uint(t) % 32)
ah:
	if Y&L == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+224))
	if a4&L != 0 {
		goto ai
	}
aj:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+152)) = uint8(a6)
b:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+17)))
	N = a7 & 144
	u = F
	goto T
ag:
	L = -2147483648
	goto ah
ai:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if a5&4 == 0 {
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(F)))
	if 1 < uint64(bp) {
		goto b
	}
	goto aj
U:
	Z = *(*int32)(unsafe.Add(a, uint32(u)+24))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		ac = aa
		ad = d
		goto aa
	}
	O = aa
	goto V
W:
	m.StepsLeft = b - 1
	Fn2307(m, u)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		g = f
		h = O
		i = u
		j = d
		k = 7
		goto a
	}
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = bc
	goto Z
ab:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ae
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(u)+16)) = uint16(be)
	af = ae
	goto ac
ad:
	m.G0 = c - -64
	m.StepsLeft = b
	return G
}
func Fn2536(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aq, ar, as, at, au, s, av, aw, ax, ay, K, t, V, u, az int32
	var aA, aB, aC, aD, aE, aF, e, aG, W, aH, v, c, aI, w, aJ, f int32
	var g, X, aK, Y, L, Z, aL, q, aM, aN, x, y, h, aO, aP, z int32
	var aQ, aa, aR, aS, N, aT, aU, ab, aV, aW, ac, ad, ae, af, O, aX int32
	var aY, A, aZ, ag, a0, a1, i, j, d, a2, ah, ai, aj, P, B, a3 int32
	var a4, C, a5, Q, a6, k, D, a7, a8, E, a9, ba, bb, R, bc, bd int32
	var be, bf, bg, ak, al, am, bh, bi, F, bj, bk, S, G, bl, bm, H int32
	var bn, bo, I, bp, bq, br, T, bs, bt, bu, bv, bw, an, ao, ap, bx int32
	var by, U, bz, bA, bB, l, n, o, p, bC, bD, bE, bF, bG, bH, J int32
	var bI, bJ, bK int32
	_, _, _, _, _, _ = aU, aV, bd, bf, bt, bv
	r = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	K = l0
	t = r
	V = r
	u = r
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	e = r
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	v = K
	c = V
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	x = v
	y = t
	h = u
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	z = x
n:
	aQ = m.G1
	aa = 0
	if base.B2i32(aQ == aa)|base.B2i32(e == aa) != 0 {
		goto o
	}
	N = z
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	ad = N
	ae = y
r:
	af = ad
	O = ae
s:
	aX = m.G1
	if aX == 0 {
		goto t
	}
	A = af
u:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
y:
	i = A
	j = O
	d = h
b:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	P = i
	B = j
A:
	a3 = m.G1
	if a3 == 0 {
		goto B
	}
	C = P
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	k = C
	D = B
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	E = D
G:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	R = E
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	al = R
K:
	am = al
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
	F = am
N:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	S = k
	G = F
c:
	bl = m.G1
	if bl == 0 {
		goto Q
	}
	H = S
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	I = H
T:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 4) != 0 {
		goto U
	}
	T = I
V:
	bs = m.G1
	if bs == 0 {
		goto W
	}
	ao = T
X:
	ap = ao
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	U = ap
aa:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
d:
	bB = m.G1
	if bB == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 16
	au = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = av
	t = ay
	V = aw
	u = ax
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = p
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto h
i:
	W = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(W)+52))
	v = base.B2i32(aH == 0)
	c = W
	goto j
k:
	if v != 0 {
		i = v
		j = t
		d = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	aJ = base.B2i32(w <= 0)
	if w <= 0 {
		i = aJ
		j = t
		d = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[26]))
	g = f
	X = w
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != aK {
		goto ae
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aL = base.B2i32(Z != 1)
	if Z != 1 {
		i = g
		j = aL
		d = f
		goto b
	}
	q = w - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = q
	aM = *(*int32)(unsafe.Add(a, uint32(f+q<<2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if q != 0 {
		i = g
		j = q
		d = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[27]))
	x = base.B2i32(aN == 0)
	y = q
	h = f
	goto l
ae:
	Y = g + 4
	L = X - 1
	if L != 0 {
		g = Y
		X = L
		goto ad
	}
	i = Y
	j = L
	d = f
	goto b
m:
	if x != 0 {
		af = x
		O = y
		goto s
	}
	aP = *(*int32)(unsafe.Add(a, _consts[28]))
	z = aP
	goto n
o:
	m.StepsLeft = b - 1
	aR = m.T0[z].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		l = z
		n = y
		o = h
		p = 0
		goto a
	}
	N = aR
	goto p
q:
	aU = 20090600
	ab = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = ab - N
	aV = 20090636
	aW = *(*int32)(unsafe.Add(a, _consts[30]))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = ac
	ad = ac
	ae = ab
	goto r
t:
	aY = *(*int32)(unsafe.Add(a, _consts[31]))
	A = aY
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a0 = m.G1
	if a0 == ag {
		l = A
		n = O
		o = h
		p = ag
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, _consts[26])) = 0
	goto y
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ai = 1
	aj = ah - ai
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aj
	P = base.B2i32(ai < ah)
	B = aj
	goto A
B:
	if P != 0 {
		goto d
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	C = base.B2i32(a4&1 == 0)
	goto C
D:
	if C != 0 {
		S = C
		G = B
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if Q == 0 {
		S = Q
		G = B
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[27]))
	k = Q
	D = base.B2i32(a6 == 0)
	goto E
F:
	if D != 0 {
		am = D
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[28]))
	E = a8
	goto G
H:
	m.StepsLeft = b - 1
	ba = m.T0[E].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		l = k
		n = E
		o = d
		p = 2
		goto a
	}
	R = ba
	goto I
J:
	bd = 20090600
	be = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = be - R
	bf = 20090636
	bg = *(*int32)(unsafe.Add(a, _consts[30]))
	ak = bg - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = ak
	al = ak
	goto K
M:
	bi = *(*int32)(unsafe.Add(a, _consts[31]))
	F = bi
	goto N
O:
	m.StepsLeft = b - 1
	m.T0[F].(func(*base.Module, int32))(m, k)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		l = k
		n = F
		o = d
		p = 3
		goto a
	}
	goto P
Q:
	bm = *(*int32)(unsafe.Add(a, _consts[27]))
	H = base.B2i32(bm == 0)
	goto R
S:
	if H != 0 {
		ap = H
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, _consts[28]))
	I = bo
	goto T
U:
	m.StepsLeft = b - 1
	bq = m.T0[I].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		l = I
		n = G
		o = d
		p = 4
		goto a
	}
	T = bq
	goto V
W:
	bt = 20090600
	bu = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = bu - T
	bv = 20090636
	bw = *(*int32)(unsafe.Add(a, _consts[30]))
	an = bw - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = an
	ao = an
	goto X
Z:
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	U = by
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		l = U
		n = G
		o = d
		p = 5
		goto a
	}
	goto d
ac:
	m.StepsLeft = b
	return 0
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, d, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, b, f, q, S, ak, T, U, al, V, W, a2, a3, a4, a5, a6 int32
	var a7, a8, w, a9, ba, am, bb, x, g, bc, y, j, an, z, ao, X int32
	var ap, bd, be, bf, aq, bg, bh, Y, ar, Z, bi, bj, A, as, bk, B int32
	var C, l, n, o, bl, at, bm, bn, r, bo, au, bp, av, bq, D, aw int32
	var ax, E, F, G, H, I, br, ay, az, aA, bs, J, K, L, s, t int32
	var bt, bu, aB, bv, N, bw, aa, h, bx, by, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, O, p, k, u, P, Q, bz, ab, bA, v, bB, R int32
	var bC, bD, ac, bE, bF, bG, aM, ad, ae, af, ag, ah, ai, aj, bH, bI int32
	var bJ, bK, bL, bM, e, bN, bO, bP int32
	i = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	b = l0
	f = l1
	q = l2
	S = l3
	ak = i
	T = i
	U = i
	al = i
	V = i
	W = i
i:
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	w = i
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	x = ak
	g = al
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	B = x
	C = T
	l = U
	n = V
	o = W
o:
	bl = m.G1
	at = 0
	if base.B2i32(bl == at)|base.B2i32(w == at) != 0 {
		goto p
	}
	r = B
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	aw = C
	ax = l
s:
	E = r
	F = aw
	G = ax
	H = n
	I = o
b:
	br = m.G1
	if br == 0 {
		goto t
	}
	J = E
	K = F
	L = G
	s = H
	t = I
u:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
	N = J
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	aI = b
	aJ = N
	aK = K
	aL = L
y:
	O = aI
	p = aJ
	k = aK
	u = aL
	P = s
	Q = t
c:
	bz = m.G1
	if bz == 0 {
		goto z
	}
	ab = O
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	ac = u
C:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(w == 2) != 0 {
		goto D
	}
a:
	bG = m.G1
	if bG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 40
	aR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aS
	f = a1
	q = aT
	S = aU
	ak = aV
	T = aW
	U = aX
	al = aY
	V = aZ
	W = a0
	goto i
d:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = aj
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ai
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 40
	m.StepsLeft = c
	return 0
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	w = a8
	goto k
l:
	ba = m.G0
	am = ba - 16
	m.G0 = am
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	x = base.B2i32(bb == 0)
	g = am
	goto m
n:
	if x != 0 {
		E = x
		F = T
		G = U
		H = V
		I = W
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	j = f
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	an = 0
	z = j + 1
	ao = base.B2i32(uint32(z) < 2)
	if ao == an {
		goto F
	}
	ar = an
	Z = ao
G:
	if z == ar {
		j = z
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bj = base.I32_div_u_s(y, bi)
	if j == bj {
		j = z
		goto e
	}
	A = j + 1
	as = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bk = base.B2i32(uint32(as) < uint32(A))
	if uint32(as) < uint32(A) {
		E = bk
		F = j
		G = A
		H = Z
		I = y
		goto b
	}
	B = g + 7
	C = g + 8
	l = A
	n = Z
	o = y
	goto o
F:
	X = 1
	ap = j - X
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = base.I32_div_u_s(bd, int32(5))
	bf = base.I32_rem_u_s(ap, be+X)
	aq = ap - bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bh = base.I32_div_u_s(y, bg)
	if aq+X == bh {
		goto H
	}
	Y = 2
I:
	ar = aq + Y
	Z = Y
	goto G
H:
	Y = 3
	goto I
p:
	m.StepsLeft = c - 1
	bm = Fn2607(m, b, l, B, C)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ad = b
		ae = B
		af = C
		ag = l
		ah = n
		ai = o
		aj = 0
		goto d
	}
	r = bm
	goto q
r:
	if r != 0 {
		goto f
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	bp = base.B2i32(au != 4)
	if au != 4 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = base.B2i32(av != f)
	if av != f {
		E = bq
		F = bp
		G = l
		H = n
		I = o
		goto b
	}
	O = b
	p = 101
	k = 0
	u = l
	P = n
	Q = o
	goto c
f:
	D = 0
	if r != 0 {
		O = b
		p = r
		k = D
		u = D
		P = n
		Q = o
		goto c
	}
	aw = D
	ax = D
	goto s
t:
	ay = 0
	if q != 0 {
		goto J
	}
	az = 2
K:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	bs = *(*int32)(unsafe.Add(a, uint32(aA)+220))
	J = aA
	K = g + 12
	L = ay
	s = bs
	t = az
	goto u
J:
	az = ay
	goto K
v:
	m.StepsLeft = c - 1
	bu = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, f, K, t)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bv = m.G1
	if bv == aB {
		ad = b
		ae = J
		af = K
		ag = L
		ah = s
		ai = t
		aj = aB
		goto d
	}
	N = bu
	goto w
x:
	if N == 0 {
		goto L
	}
	O = b
	p = N
	k = 0
	u = L
	P = s
	Q = t
	goto c
g:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 16711935
	aH = base.I32_rotr(aF&aG, int32(8))
	aI = aH
	aJ = 0
	aK = h
	aL = aH | base.I32_rotr(aF, int32(24))&aG
	goto y
M:
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	aC = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = aC
	if f == 1 {
		goto N
	}
	aD = 0
O:
	*(*uint8)(unsafe.Add(a, uint32(h)+9)) = uint8(aD)
	aE = aC
	goto g
L:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	h = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bx != f {
		goto M
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+56))
	aE = by
	goto g
N:
	aD = 100
	goto O
z:
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	ab = base.B2i32(q == 0)
	goto A
B:
	if ab == 0 {
		goto P
	}
	if k == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(k)+72))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+28)))
	if bB&32 != 0 {
		goto Q
	}
	ac = v
	goto C
P:
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	goto a
Q:
	R = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(R)+144))
	*(*int32)(unsafe.Add(a, uint32(R)+144)) = v
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(R)+128))
	*(*int32)(unsafe.Add(a, uint32(R)+128)) = bD - 1
	goto a
D:
	m.StepsLeft = c - 1
	Fn2227(m, ac)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		ad = ab
		ae = p
		af = k
		ag = ac
		ah = P
		ai = Q
		aj = 2
		goto d
	}
	goto a
E:
	m.G0 = g + 16
	if p != 101 {
		goto R
	}
	aM = 0
S:
	m.StepsLeft = c
	return aM
R:
	aM = p
	goto S
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, a2, a3, a4, a5, a6, o, a7, a8, a9, ba, bb, bc, bd, d, ae int32
	var t, u, as, at, au, be, bf, bg, bh, bi, bj, bk, j, bl, bm, v int32
	var bn, bo, bp, i, J, b, K, bq, av, af, br, bs, bt, bu, bv, w int32
	var bw, bx, by, bz, bA, L, x, ag, N, aw, bB, bC, bD, bE, bF, bG int32
	var bH, ax, bI, bJ, ay, e, az, bK, aA, ah, bL, aB, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, y, bX, bY, bZ, aC, b0, p, b1, b2 int32
	var b3, O, b4, P, b5, aD, b6, aE, b7, Q, b8, ai, b9, ca, cb, cc int32
	var cd, z, ce, cf, cg, ch, ci, R, A, aj, S, aF, cj, ck, cl, cm int32
	var cn, co, cp, aG, cq, cr, aH, f, aI, cs, aJ, ak, ct, aK, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, B, cF, cG, cH, aL, cI, q int32
	var cJ, cK, cL, T, cM, U, cN, cO, aM, cP, V, cQ, al, cR, cS, cT int32
	var cU, cV, C, cW, cX, cY, cZ, c0, W, D, am, X, aN, c1, c2, c3 int32
	var c4, c5, c6, c7, aO, c8, c9, aP, g, aQ, da, aR, an, db, aS, dc int32
	var dd, de, df, dg, dh, di, dj, dk, dl, dm, E, dn, do, dp, aT, dq int32
	var r, dr, ds, dt, Y, du, Z, dv, dw, aU, dx, aa, dy, ao, dz, dA int32
	var dB, dC, dD, F, dE, dF, dG, dH, dI, ab, G, ap, ac, aV, dJ, dK int32
	var dL, dM, dN, dO, dP, aW, dQ, dR, aX, h, aY, dS, aZ, aq, dT, a0 int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, H, d5, d6, d7, a1 int32
	var d8, ad, d9, ea, eb, ar, ec, ed, ee, ef, k, l, n, eg, eh, ei int32
	var ej, ek, el, s, em, en, eo int32
	I = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	d = l0
	ae = l1
	t = l2
	u = l3
	as = I
	at = I
	au = I
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	j = I
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	i = ae
	J = as
	b = at
	K = au
p:
	bq = m.G1
	av = 0
	if base.B2i32(bq == av)|base.B2i32(j == av) != 0 {
		goto q
	}
	p = K
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	O = J
t:
	b4 = m.G1
	if b4 == 0 {
		goto u
	}
	P = O
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
x:
	aE = P
y:
	b7 = m.G1
	if b7 == 0 {
		goto z
	}
	Q = aE
A:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	q = p
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	T = Q
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	U = T
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	aM = U
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	V = aM
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
	r = q
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	Y = V
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	Z = Y
R:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 5) != 0 {
		goto S
	}
T:
	aU = Z
U:
	dx = m.G1
	if dx == 0 {
		goto V
	}
	aa = aU
W:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
	ad = r
Y:
	d9 = m.G1
	if d9 == 0 {
		goto Z
	}
	ar = aa
aa:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
ac:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
b:
	ef = m.G1
	if ef == 0 {
		goto ae
	}
af:
	m.StepsLeft = c
	return
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(o)+24))
	d = a7
	ae = a8
	t = a9
	u = ba
	as = bb
	at = bc
	au = bd
	goto l
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = n
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 28
	m.StepsLeft = c
	return
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto n
o:
	bm = m.G0
	v = bm - 160
	m.G0 = v
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(bo+ae<<4)))
	*(*int32)(unsafe.Add(a, uint32(v)+112)) = 1
	i = bp
	J = v + 112
	b = v
	K = v + 128
	goto p
q:
	af = 0
	br = m.G1
	if br == 2 {
		goto ag
	}
	L = 24
	x = K
	ag = 16904911
	N = J
	aw = af
ah:
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	ax = af
aj:
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	e = aw
	az = af
al:
	bK = m.G1
	if bK == 0 {
		goto am
	}
	ah = L
an:
	bL = m.G1
	aB = 0
	if base.B2i32(bL == aB)|base.B2i32(ax == aB) != 0 {
		goto ao
	}
ap:
	bN = m.G1
	if bN == 0 {
		goto aq
	}
c:
	bQ = m.G1
	if bQ == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b0 = m.G1
	if b0 == 1 {
		k = J
		l = K
		n = 0
		goto a
	}
	p = aC
	goto r
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	L = bw
	x = bx
	ag = by
	N = bz
	aw = bA
	goto ah
as:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = e
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	aC = 0
	goto d
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ax = bH
	goto aj
ak:
	bJ = m.G0
	ay = bJ - 32
	m.G0 = ay
	e = ay
	az = base.B2i32(L <= 0)
	goto al
am:
	if az != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aA
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aA)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ah = e + 8
	goto an
ao:
	m.StepsLeft = c - 1
	Fn2179(m, ah, ag, N)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto as
	}
	goto ap
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(x+bO))) = uint8(bP)
	goto c
ar:
	m.G0 = e + 32
	aC = x
	goto d
s:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	b3 = Fn2397(m, b2, p, i)
	a = m.M
	c = m.StepsLeft
	O = base.B2i32(b3 == 0)
	goto t
u:
	if O != 0 {
		aE = O
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	P = b + 96
	goto v
w:
	m.StepsLeft = c - 1
	Fn2990(m, d, 16922792, P)
	a = m.M
	c = m.StepsLeft
	aD = 1
	b6 = m.G1
	if b6 == aD {
		k = P
		l = p
		n = aD
		goto a
	}
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	Q = b + 80
	goto A
B:
	ai = 0
	b9 = m.G1
	if b9 == 2 {
		goto at
	}
	R = 24
	A = p
	aj = 16904911
	S = Q
	aF = ai
au:
	cj = m.G1
	if cj == 2 {
		goto av
	}
	aG = ai
aw:
	cq = m.G1
	if cq == 0 {
		goto ax
	}
	f = aF
	aI = ai
ay:
	cs = m.G1
	if cs == 0 {
		goto az
	}
	ak = R
aA:
	ct = m.G1
	aK = 0
	if base.B2i32(ct == aK)|base.B2i32(aG == aK) != 0 {
		goto aB
	}
aC:
	cv = m.G1
	if cv == 0 {
		goto aD
	}
e:
	cy = m.G1
	if cy == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		k = Q
		l = p
		n = 2
		goto a
	}
	q = aL
	goto C
at:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 20
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(z)+16))
	R = ce
	A = cf
	aj = cg
	S = ch
	aF = ci
	goto au
aF:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	aL = 0
	goto f
av:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aG = cp
	goto aw
ax:
	cr = m.G0
	aH = cr - 32
	m.G0 = aH
	f = aH
	aI = base.B2i32(R <= 0)
	goto ay
az:
	if aI != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = R
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aJ
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(aJ)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	ak = f + 8
	goto aA
aB:
	m.StepsLeft = c - 1
	Fn2179(m, ak, aj, S)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aF
	}
	goto aC
aD:
	cw = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(A+cw))) = uint8(cx)
	goto e
aE:
	m.G0 = f + 32
	aL = A
	goto f
D:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	cL = Fn2397(m, cK, q, i)
	a = m.M
	c = m.StepsLeft
	T = base.B2i32(cL == 0)
	goto E
F:
	if T != 0 {
		aM = T
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	U = b - -64
	goto G
H:
	m.StepsLeft = c - 1
	Fn2990(m, d, 16922792, U)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = U
		l = q
		n = 3
		goto a
	}
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	V = b + 48
	goto L
M:
	al = 0
	cR = m.G1
	if cR == 2 {
		goto aG
	}
	W = 24
	D = q
	am = 16904911
	X = V
	aN = al
aH:
	c1 = m.G1
	if c1 == 2 {
		goto aI
	}
	aO = al
aJ:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	g = aN
	aQ = al
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	an = W
aN:
	db = m.G1
	aS = 0
	if base.B2i32(db == aS)|base.B2i32(aO == aS) != 0 {
		goto aO
	}
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
g:
	dg = m.G1
	if dg == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dq = m.G1
	if dq == 1 {
		k = V
		l = q
		n = 4
		goto a
	}
	r = aT
	goto N
aG:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(C)))
	cX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	W = cW
	D = cX
	am = cY
	X = cZ
	aN = c0
	goto aH
aS:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(E))) = an
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = g
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	aT = 0
	goto h
aI:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aO = c7
	goto aJ
aK:
	c9 = m.G0
	aP = c9 - 32
	m.G0 = aP
	g = aP
	aQ = base.B2i32(W <= 0)
	goto aL
aM:
	if aQ != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = D
	an = g + 8
	goto aN
aO:
	m.StepsLeft = c - 1
	Fn2179(m, an, am, X)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aS
	}
	goto aP
aQ:
	de = *(*int32)(unsafe.Add(a, uint32(g)+24))
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(D+de))) = uint8(df)
	goto g
aR:
	m.G0 = g + 32
	aT = D
	goto h
O:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	dt = Fn2397(m, ds, r, i)
	a = m.M
	c = m.StepsLeft
	Y = base.B2i32(dt == 0)
	goto P
Q:
	if Y != 0 {
		aU = Y
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	Z = b + 32
	goto R
S:
	m.StepsLeft = c - 1
	Fn2990(m, d, 16922792, Z)
	a = m.M
	c = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Z
		l = r
		n = 5
		goto a
	}
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 4
	aa = b + 16
	goto W
X:
	ao = 0
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	ab = 24
	G = r
	ap = 16904911
	ac = aa
	aV = ao
aU:
	dJ = m.G1
	if dJ == 2 {
		goto aV
	}
	aW = ao
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	h = aV
	aY = ao
aY:
	dS = m.G1
	if dS == 0 {
		goto aZ
	}
	aq = ab
a0:
	dT = m.G1
	a0 = 0
	if base.B2i32(dT == a0)|base.B2i32(aW == a0) != 0 {
		goto a1
	}
a2:
	dV = m.G1
	if dV == 0 {
		goto a3
	}
i:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d8 = m.G1
	if d8 == 1 {
		k = aa
		l = r
		n = 6
		goto a
	}
	ad = a1
	goto Y
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 20
	dD = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	dF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+16))
	ab = dE
	G = dF
	ap = dG
	ac = dH
	aV = dI
	goto aU
a5:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	a1 = 0
	goto j
aV:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aW = dP
	goto aW
aX:
	dR = m.G0
	aX = dR - 32
	m.G0 = aX
	h = aX
	aY = base.B2i32(ab <= 0)
	goto aY
aZ:
	if aY != 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aZ
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	aq = h + 8
	goto a0
a1:
	m.StepsLeft = c - 1
	Fn2179(m, aq, ap, ac)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto a5
	}
	goto a2
a3:
	dW = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(G+dW))) = uint8(dX)
	goto i
a4:
	m.G0 = h + 32
	a1 = G
	goto j
Z:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	eb = Fn2397(m, ea, ad, i)
	a = m.M
	c = m.StepsLeft
	ar = base.B2i32(eb == 0)
	goto aa
ab:
	if ar != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2990(m, d, 16922792, b)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = ar
		l = ad
		n = 7
		goto a
	}
	goto b
ae:
	m.G0 = b + 160
	goto af
}
func Fn3181(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bf, bg, bh, bi, bj, e, bk, bl, bm, bn, bo, bp, bq, br, j int32
	var k, ag, ah, ai, aj, u, ak, bs, bt, bu, bv, bw, bx, by, al, bz int32
	var bA, I, am, J, an, ao, ap, aq, K, ar, bB, bC, as, v, L, at int32
	var au, av, aw, ax, ay, l, bD, bE, N, o, O, az, aA, aB, bF, aC int32
	var P, Q, aD, R, w, S, T, aE, U, aF, aG, aH, x, aI, bG, V int32
	var bH, bI, d, bJ, y, bK, z, bL, aJ, A, bM, W, n, aK, aL, aM int32
	var aN, X, aO, aP, aQ, Y, aR, aS, bN, p, aT, Z, bO, aa, bP, aU int32
	var aV, ab, q, aW, B, aX, r, bQ, aY, bR, g, C, bS, bT, aZ, D int32
	var s, bU, bV, E, a0, ac, a1, bW, a2, a3, F, ad, bX, bY, a4, a5 int32
	var a6, a7, ae, a8, af, a9, ba, bZ, b0, b1, G, t, b2, bb, b3, b4 int32
	var H, b5, b6, b7, bc, bd, h, i, b8, be, b9, ca, cb, cc, cd, ce int32
	var f, cf, cg, ch int32
	c = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	j = l0
	k = l1
	ag = c
	ah = c
	ai = c
	aj = c
	u = c
	ak = c
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	al = c
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	U = j
	aF = ag
	aG = ah
	aH = ai
	x = aj
	aI = u
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	aU = U
	aV = aF
	ab = aI
	q = ak
p:
	aW = aU
	B = aV
	aX = aG
	r = aH
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	g = aW
	C = aX
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	G = C
	t = r
u:
	b2 = m.G1
	bb = 0
	if base.B2i32(b2 == bb)|base.B2i32(al == bb) != 0 {
		goto v
	}
	H = G
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	bd = H
y:
	h = bd
	i = t
b:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
a:
	m.StepsLeft = b
	return
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 32
	bj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+28))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = bk
	k = br
	ag = bl
	ah = bm
	ai = bn
	aj = bo
	u = bp
	ak = bq
	goto j
A:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 32
	m.StepsLeft = b
	return
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	al = by
	goto l
m:
	bA = *(*int32)(unsafe.Add(a, uint32(k)+48))
	I = *(*int32)(unsafe.Add(a, uint32(bA)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 0 {
		goto B
	}
	J = I + 1
	an = am
	ao = c
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = (ao + an&223) * -1640531535
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aq != 0 {
		J = J + 1
		an = aq
		ao = ap
		goto C
	}
	K = ap
D:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+424))
	if ar != 0 {
		goto E
	}
	v = j + 416
	L = j + 420
F:
	at = 20090996
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au == 0 {
		R = v
		w = at
		S = L
		T = u
		goto e
	}
	av = v
	aw = L
	ax = au
	ay = u
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(aw)))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if K != bD {
		P = av
		Q = ay
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)+12))
	N = I
	o = bE
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aA = base.B2i32(O != az)
	if aA == 0 {
		goto I
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[33]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[33]))))
	if aB != bF {
		P = o
		Q = aB
		goto f
	}
J:
	aC = 1
	N = N + aC
	o = o + aC
	goto H
B:
	K = c
	goto D
E:
	bB = *(*int32)(unsafe.Add(a, uint32(j)+412))
	bC = base.I32_rem_u_s(K, bB)
	as = ar + bC<<3
	v = as
	L = as + 4
	goto F
e:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	U = base.B2i32(aE == 0)
	aF = R
	aG = w
	aH = S
	x = aE
	aI = T
	goto n
K:
	R = P
	w = at
	S = l
	T = Q
	goto e
f:
	aD = ax - 1
	if aD != 0 {
		av = P
		aw = l
		ax = aD
		ay = Q
		goto G
	}
	goto K
I:
	if O != 0 {
		goto J
	}
	R = o
	w = l
	S = l
	T = aA
	goto e
o:
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(x)))
	if V == 0 {
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if bH < 3 {
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(V)+92))
	if bI == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d != 0 {
		goto L
	}
	Z = 0
M:
	bO = *(*int32)(unsafe.Add(a, uint32(k)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(bO)+16))
	bP = base.B2i32(aa == 0)
	if aa == 0 {
		goto a
	}
	aU = bP
	aV = aa
	ab = Z + 1
	q = Z
	goto p
L:
	if d&3 == 0 {
		n = d
		goto c
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bJ == 0 {
		goto N
	}
	y = d + 1
	if y&3 == 0 {
		n = y
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bK == 0 {
		p = y
		goto d
	}
	z = d + 2
	if z&3 == 0 {
		n = z
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL == 0 {
		p = z
		goto d
	}
	aJ = 3
	A = d + aJ
	if A&aJ == 0 {
		n = A
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bM == 0 {
		p = A
		goto d
	}
	W = d + 4
	if W&3 != 0 {
		p = W
		goto d
	}
	n = W
c:
	aK = n - 5
	aL = n - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	X = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = X
		goto O
	}
	aQ = aN
	Y = X
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bN != 0 {
		aQ = aS
		Y = Y + aR
		goto P
	}
	p = aS
d:
	aT = p - d
Q:
	Z = aT & 1073741823
	goto M
N:
	aT = 0
	goto Q
r:
	aY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+43)))
	g = aY
	C = bR
	goto s
t:
	if C != 0 {
		h = C
		i = r
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+29)))
	aZ = bT & 16
	if aZ != 0 {
		h = aZ
		i = r
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s != 0 {
		goto R
	}
	if D != 0 {
		goto S
	}
	a7 = 0
T:
	ae = r
	a8 = a7
U:
	if a8 != 0 {
		h = s
		i = ae
		goto b
	}
	af = ae
g:
	a9 = s + q
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	bZ = base.B2i32(ba != 95)
	if ba != 95 {
		h = bZ
		i = af
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(x)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+92))
	G = b1
	t = a9 + 1
	goto u
R:
	bU = base.B2i32(D == 0)
	if D == 0 {
		h = s
		i = bU
		goto b
	}
	bV = base.B2i32(q == 0)
	if q == 0 {
		af = bV
		goto g
	}
	E = D
	a0 = ab
	ac = s
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a1 == 0 {
		goto W
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[33]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[33]))))
	if a2 != a3 {
		a4 = a3
		a5 = a2
		goto h
	}
	F = 1
	ad = a0 - F
	if uint32(F) < uint32(ad) {
		E = E + F
		a0 = ad
		ac = ac + F
		goto V
	}
	af = ad
	goto g
h:
	a6 = a5 & 255
	ae = a6
	a8 = a4 - a6
	goto U
W:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[33]))))
	a4 = 0
	a5 = bY
	goto h
S:
	a7 = -1
	goto T
v:
	m.StepsLeft = b - 1
	b3 = m.T0[G].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto A
	}
	H = b3
	goto w
x:
	b6 = base.B2i32(H == 0)
	if H == 0 {
		h = b6
		i = t
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bc = b7 | 4096
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bc
	bd = bc
	goto y
z:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if be != 0 {
		aW = g
		B = be
		aX = h
		r = i
		goto q
	}
	goto a
	goto a
}
func Fn3402(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, by, bz, bA, bB, bC, g, bD, bE, bF, bG, bH, h, aC, ab, K int32
	var aD, bI, bJ, bK, bL, bM, bN, bO, i, bP, aE, aF, bQ, c, d, s int32
	var bR, ac, bS, aG, bT, bU, aH, t, aI, aJ, aK, aL, ad, ae, af, ag int32
	var bV, aM, bW, bX, bY, bZ, b0, aN, b1, b2, L, N, b3, b4, b5, b6 int32
	var b7, b8, b9, ca, aO, cb, cc, aP, cd, ce, cf, cg, ch, ci, cj, ck int32
	var aQ, cl, cm, cn, ah, co, aR, j, u, k, f, cp, aS, cq, O, l int32
	var cr, aT, cs, aU, ct, cu, cv, cw, cx, aV, cy, n, cz, cA, cB, cC int32
	var cD, cE, cF, aW, cG, cH, cI, aX, aY, ai, cJ, aZ, cK, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, a0, cT, cU, cV, a1, cW, cX, cY, cZ, v, e int32
	var w, x, a2, c0, P, c1, a3, a4, c2, a5, a6, aj, Q, c3, a7, c4 int32
	var c5, ak, c6, al, am, a8, an, ao, c7, a9, c8, R, y, c9, ba, da int32
	var db, dc, dd, de, ap, aq, o, ar, as, df, dg, bb, bc, S, bd, T int32
	var be, U, dh, at, V, bf, bg, W, X, Y, di, au, bh, bi, bj, dj int32
	var bk, dk, Z, p, dl, bl, dm, bm, dn, do, dp, dq, dr, bn, ds, q int32
	var dt, du, dv, dw, dx, dy, dz, bo, dA, dB, dC, bp, bq, av, dD, br int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, bs, dN, dO, dP, dQ, dR, dS int32
	var dT, bt, aw, bu, bv, dU, bw, z, A, B, C, D, E, dV, dW, dX int32
	var dY, dZ, d0, r, d1, d2, d3 int32
	var d4, F, G, d5, ax, H, ay, az, aA, I, d6, aB, bx, J int64
	aa = 0
	by = m.G1
	if by == 2 {
		goto i
	}
	h = l0
	aC = l1
	ab = l2
	K = aa
	aD = aa
	F = 0
j:
	bI = m.G1
	if bI == 2 {
		goto k
	}
	i = aa
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	c = aC
	d = ab
	s = aD
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	ac = s
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	ae = d
	af = K
	ag = ac
r:
	bV = m.G1
	aM = 0
	if base.B2i32(bV == aM)|base.B2i32(i == aM) != 0 {
		goto s
	}
	aR = af
t:
	j = c
	u = ae
	k = ag
	f = aR
b:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	O = h
	l = u
	G = F
v:
	cr = m.G1
	if O != 0 {
		goto w
	}
	aT = 1
x:
	if aT != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	v = O
	e = j
	w = l
	x = f
	a2 = k
	H = G
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	aj = w
	Q = a2
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	ak = aj
F:
	c6 = m.G1
	if c6 == 0 {
		ap = v
		aq = e
		o = ak
		ar = x
		as = Q
		az = H
		goto e
	}
	al = v
	am = e
	a8 = ak
	an = x
	ao = Q
	ay = H
G:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	R = al
	y = a8
I:
	c9 = m.G1
	if R != 0 {
		goto J
	}
	ba = 1
K:
	if ba != 0 {
		goto L
	}
M:
	dd = m.G1
	if dd == 0 {
		goto N
	}
	ap = R
	aq = am
	o = y
	ar = an
	as = ao
	az = ay
e:
	df = m.G1
	if df == 0 {
		goto O
	}
	bb = aq
	bc = as
P:
	S = ap
	bd = bb
	T = o
	be = ar
	U = bc
	aA = az
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if dh == 0 {
		goto R
	}
	W = bd
	X = T
	Y = be
S:
	di = m.G1
	if di == 0 {
		goto T
	}
	Z = S
	p = X
	I = aA
U:
	dl = m.G1
	if Z != 0 {
		goto V
	}
	bl = 1
W:
	if bl != 0 {
		goto X
	}
Y:
	dS = m.G1
	if dS == 0 {
		goto Z
	}
	bt = Z
	aw = W
	bu = p
	bv = Y
	bx = I
aa:
	dU = m.G1
	if dU == 0 {
		goto ab
	}
c:
	m.StepsLeft = b
	return
i:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d4 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bD
	aC = bH
	ab = bE
	K = bF
	aD = bG
	F = d4
	goto j
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = E
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(r))) = z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = J
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 28
	m.StepsLeft = b
	return
k:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	i = bO
	goto l
m:
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE)+16)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF&63)+uint32(_consts[34]))))
	c = aE
	d = aF
	s = bQ - 1
	goto n
o:
	switch s {
	case 0, 1, 3:
	case 2:
		v = h
		e = c
		w = d
		x = K
		a2 = s
		H = F
		goto B
	default:
		al = h
		am = c
		a8 = d
		an = K
		ao = s
		ay = F
		goto G
	}
	ac = base.B2i32(d&2 == 0)
	goto p
q:
	if ac != 0 {
		goto ac
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	bT = base.B2i32(aG != 1)
	if aG == 1 {
		bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
		j = c
		u = d
		k = bT
		f = bU
		goto b
	}
ac:
	aH = 0
	t = base.B2i32(d&16 == aH)
	if t == aH {
		goto ad
	}
	aL = 0
	ad = d & 1
	if ad != 0 {
		j = c
		u = ad
		k = t
		f = aL
		goto b
	}
	ae = ad
	af = aL
	ag = t
	goto r
ad:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = base.B2i32(d&1024 == 0)
	if d&1024 == 0 {
		j = c
		u = aJ
		k = t
		f = aI
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aK
	u = aJ
	k = t
	f = aI + aK
	goto b
s:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	L = c
	N = 1
af:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ag
	}
	aO = 0
ah:
	if base.B2i32(b3 == 0)|base.B2i32(aO == 0) != 0 {
		goto ai
	}
	aP = N
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	co = m.G1
	if co == 1 {
		z = h
		A = c
		B = ae
		C = af
		D = ag
		J = F
		E = 0
		goto a
	}
	aR = ah
	goto t
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 8
	b0 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	L = b1
	N = b2
	goto af
al:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = L
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = N
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 8
	ah = 0
	goto d
ag:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aO = ca
	goto ah
ai:
	m.StepsLeft = b - 1
	cb = Fn2183(m, L, N)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto al
	}
	aP = cb
	goto aj
ak:
	if aP != 0 {
		ce = *(*int32)(unsafe.Add(a, uint32(L)+12))
		ah = ce
		goto d
	}
	ah = 0
	goto d
u:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+17)))
	O = base.B2i32(cq&144 == 0)
	l = aS
	G = base.I64_extend_i32_s(f)
	goto v
w:
	aT = cr
	goto x
y:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 1) != 0 {
		goto am
	}
an:
	cX = m.G1
	if cX == 0 {
		goto ao
	}
	goto z
am:
	aU = 0
	ct = m.G1
	if ct == 2 {
		goto ap
	}
	n = l
	ax = G
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	aW = aU
as:
	cG = m.G1
	cH = m.G1
	if cH != 0 {
		goto at
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+17)))
	aX = base.B2i32(cI&144 == 0)
au:
	if aX != 0 {
		goto av
	}
	aY = 1
aw:
	ai = 0
	cJ = m.G1
	if base.B2i32(cJ == ai)|base.B2i32(aW == ai) != 0 {
		goto ax
	}
	aZ = ai
ay:
	if aZ != 0 {
		goto az
	}
aA:
	cL = m.G1
	if cL == 0 {
		goto aB
	}
f:
	a1 = 1
	cW = m.G1
	if cW == a1 {
		z = O
		A = j
		B = l
		C = f
		D = k
		J = G
		E = a1
		goto a
	}
	goto an
ap:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aV)))
	d5 = *(*int64)(unsafe.Add(a, uint32(aV)+4))
	n = cy
	ax = d5
	goto aq
aC:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = n
	*(*int64)(unsafe.Add(a, uint32(a0)+4)) = ax
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	goto f
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aW = cF
	goto as
at:
	aX = aU
	goto au
av:
	aY = cG
	goto aw
ax:
	aZ = aY
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2239(m, n)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aC
	}
	goto aA
aB:
	cM = 4
	*(*uint16)(unsafe.Add(a, uint32(n)+16)) = uint16(cM)
	*(*int64)(unsafe.Add(a, uint32(n))) = ax
	goto f
ao:
	m.StepsLeft = b
	return
A:
	cZ = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+16)) = uint16(cZ)
	*(*int64)(unsafe.Add(a, uint32(l))) = G
	m.StepsLeft = b
	return
C:
	P = 514
	c1 = base.B2i32(w&P != P)
	if w&P != P {
		a5 = c1
		goto g
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	a4 = base.B2i32(a3 != 1)
	if a3 != 1 {
		a5 = a4
		goto g
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = v
	aq = e
	o = c2
	ar = x
	as = a4
	az = H
	goto e
g:
	a6 = w & 1
	if a6 != 0 {
		goto c
	}
	aj = a6
	Q = a5
	goto D
E:
	a7 = 1
	m.StepsLeft = b - 1
	c4 = Fn2183(m, e, a7)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a7 {
		z = v
		A = e
		B = aj
		C = x
		D = Q
		J = H
		E = 2
		goto a
	}
	ak = c4
	goto F
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+17)))
	R = base.B2i32(c8&144 == 0)
	y = a9
	goto I
J:
	ba = c9
	goto K
L:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 3) != 0 {
		goto aD
	}
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	goto M
aD:
	m.StepsLeft = b - 1
	Fn2239(m, y)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		z = R
		A = am
		B = y
		C = an
		D = ao
		J = ay
		E = 3
		goto a
	}
	goto aE
aF:
	m.StepsLeft = b
	return
N:
	de = 1
	*(*uint16)(unsafe.Add(a, uint32(y)+16)) = uint16(de)
	goto c
O:
	dg = base.B2i32(o == 0)
	if o == 0 {
		goto c
	}
	bb = dg
	bc = o
	goto P
R:
	at = T - U
	V = T
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(V))))
	if !(0 < bf) {
		W = at
		X = V
		Y = base.B2i32(bf == 0)
		goto S
	}
	bg = 1
	at = at + bg
	V = V + bg
	goto aG
T:
	if Y != 0 {
		bk = *(*int32)(unsafe.Add(a, uint32(S)))
		dk = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+17)))
		Z = base.B2i32(dk&144 == 0)
		p = bk
		I = base.I64_extend_i32_s(W)
		goto U
	}
	au = 0
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	bi = au + bh
	bj = int32(*(*int8)(unsafe.Add(a, uint32(au+X+bh))))
	dj = base.B2i32(bj < -64)
	if bj < -64 {
		au = bi
		goto aH
	}
	bt = S
	aw = bi
	bu = X
	bv = dj
	bx = aA
	goto aa
V:
	bl = dl
	goto W
X:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(i == 4) != 0 {
		goto aI
	}
aJ:
	dR = m.G1
	if dR == 0 {
		goto aK
	}
	goto Y
aI:
	bm = 0
	dn = m.G1
	if dn == 2 {
		goto aL
	}
	q = p
	aB = I
aM:
	dt = m.G1
	if dt == 2 {
		goto aN
	}
	bo = bm
aO:
	dA = m.G1
	dB = m.G1
	if dB != 0 {
		goto aP
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	bp = base.B2i32(dC&144 == 0)
aQ:
	if bp != 0 {
		goto aR
	}
	bq = 1
aS:
	av = 0
	dD = m.G1
	if base.B2i32(dD == av)|base.B2i32(bo == av) != 0 {
		goto aT
	}
	br = av
aU:
	if br != 0 {
		goto aV
	}
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
h:
	dQ = m.G1
	if dQ == 1 {
		z = Z
		A = W
		B = p
		C = Y
		D = U
		J = I
		E = 4
		goto a
	}
	goto aJ
aL:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 12
	dr = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bn)))
	d6 = *(*int64)(unsafe.Add(a, uint32(bn)+4))
	q = ds
	aB = d6
	goto aM
aY:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = q
	*(*int64)(unsafe.Add(a, uint32(bs)+4)) = aB
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	goto h
aN:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bo = dz
	goto aO
aP:
	bp = bm
	goto aQ
aR:
	bq = dA
	goto aS
aT:
	br = bq
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2239(m, q)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aY
	}
	goto aW
aX:
	dG = 4
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(dG)
	*(*int64)(unsafe.Add(a, uint32(q))) = aB
	goto h
aK:
	m.StepsLeft = b
	return
Z:
	dT = 4
	*(*uint16)(unsafe.Add(a, uint32(p)+16)) = uint16(dT)
	*(*int64)(unsafe.Add(a, uint32(p))) = I
	m.StepsLeft = b
	return
ab:
	bw = aw + U
	S = bt
	bd = bw
	T = aw + bu
	be = bv
	U = bw - 1
	aA = bx
	goto Q
}
func Fn3410(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, g, am, F int32
	var an, ao, k, bx, by, bz, bA, bB, bC, bD, l, bE, ap, aq, ar, h int32
	var as, P, bF, at, bG, bH, au, Q, R, S, bI, av, aw, bJ, bK, ax int32
	var bL, bM, ay, d, T, f, bN, az, n, U, bO, bP, bQ, aA, aB, aC int32
	var aD, V, W, X, bR, bS, bT, bU, bV, bW, aE, bX, bY, J, K, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aG, b9, ca, cb, cc, cd int32
	var ce, cf, cg, aH, ch, ci, cj, Y, aI, ck, aJ, G, r, c, cl, L int32
	var cm, aK, cn, co, o, p, cp, cq, aL, cr, cs, aM, ct, s, cu, cv int32
	var cw, cx, i, cy, aN, N, aO, aP, cz, aQ, aR, aS, cA, aT, Z, cB int32
	var cC, O, aa, aU, ab, cD, cE, ac, ad, ae, af, cF, aV, cG, aW, aX int32
	var aY, aZ, cH, ag, a0, a1, a2, cI, a3, cJ, cK, cL, cM, cN, a4, cO int32
	var cP, t, ah, cQ, cR, cS, cT, cU, cV, cW, ai, cX, cY, a5, cZ, H int32
	var a6, a7, c0, a8, c1, c2, c3, c4, c5, aj, c6, a9, c7, e, ak, c8 int32
	var c9, da, db, ba, dc, bb, al, dd, bc, de, df, bd, be, I, dg, bf int32
	var bg, bh, bi, dh, di, dj, dk, dl, dm, bj, dn, do, dp, dq, u, v int32
	var w, x, y, z, A, dr, ds, dt, du, dv, dw, q, dx, dy, dz int32
	var dA, B, C, bk, bl, D int64
	E = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	g = l0
	am = l1
	F = l2
	an = E
	ao = E
	k = E
	B = 0
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	l = E
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	h = am
	as = E
	P = an
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	R = P
	S = ao
o:
	bI = m.G1
	av = 0
	if base.B2i32(bI == av)|base.B2i32(l == av) != 0 {
		goto p
	}
	ax = S
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	ay = h
s:
	d = ay
	T = R
	f = ax
e:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	n = F
	U = T
u:
	bO = m.G1
	if bO == 0 {
		goto v
	}
	W = n
	X = U
w:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	aJ = X
y:
	G = d
	r = W
	c = aJ
c:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	L = base.B2i32(f == 0)
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	o = L
	p = r
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	aM = g
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	s = aM
I:
	cu = m.G1
	if cu != 0 {
		goto J
	}
	C = base.I64_extend_i32_s(c) + 1
K:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(l == 3) != 0 {
		goto L
	}
	i = k
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	ae = o
	af = p
O:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(l == 4) != 0 {
		goto P
	}
Q:
	aW = s
	aX = ae
	aY = af
	aZ = i
	bk = C
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	ag = aW
	a0 = aX
	a1 = aY
	a2 = aZ
	bl = bk
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(l == 5) != 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 32
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dA = *(*int64)(unsafe.Add(a, uint32(j)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g = br
	am = bw
	F = bs
	an = bt
	ao = bu
	k = bv
	B = dA
	goto i
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = A
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(q))) = u
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = D
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 32
	m.StepsLeft = b
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	l = bD
	goto k
l:
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+16)))
	ar = 514
	h = ap
	as = aq
	P = base.B2i32(aq&ar != ar)
	goto m
n:
	if P != 0 {
		goto W
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	bG = base.B2i32(at != 1)
	if at == 1 {
		bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
		d = h
		T = bG
		f = bH
		goto e
	}
W:
	au = 0
	Q = as & 1
	if Q != 0 {
		d = h
		T = Q
		f = au
		goto e
	}
	R = Q
	S = au
	goto o
p:
	aw = 1
	m.StepsLeft = b - 1
	bJ = Fn2183(m, h, aw)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == aw {
		u = g
		v = h
		w = F
		x = R
		y = S
		z = k
		D = B
		A = 0
		goto b
	}
	ax = bJ
	goto q
r:
	bM = *(*int32)(unsafe.Add(a, uint32(F)))
	ay = bM
	goto s
t:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	n = az
	U = base.B2i32(az&2 == 0)
	goto u
v:
	if U != 0 {
		goto X
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bP == 1 {
		bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = d
		r = n
		c = bQ
		goto c
	}
X:
	if n&16 != 0 {
		goto Y
	}
	aD = 0
	V = n & 1
	if V != 0 {
		G = d
		r = V
		c = aD
		goto c
	}
	W = V
	X = aD
	goto w
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aB = base.B2i32(n&1024 == 0)
	if n&1024 == 0 {
		G = d
		r = aB
		c = aA
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	G = aC
	r = aB
	c = aA + aC
	goto c
x:
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	J = d
	K = 1
aa:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	aF = 0
ac:
	if base.B2i32(bZ == 0)|base.B2i32(aF == 0) != 0 {
		goto ad
	}
	aG = K
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = 1
	ck = m.G1
	if ck == aI {
		u = g
		v = d
		w = W
		x = X
		y = f
		z = k
		D = B
		A = aI
		goto b
	}
	aJ = Y
	goto y
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 8
	bW = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = bX
	K = bY
	goto aa
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	Y = 0
	goto d
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn2183(m, J, K)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	aG = b7
	goto ae
af:
	if aG != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(J)+12))
		Y = ca
		goto d
	}
	Y = 0
	goto d
z:
	L = G
	goto A
B:
	if L != 0 {
		aW = g
		aX = L
		aY = r
		aZ = k
		bk = B
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	co = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	o = aK
	p = base.B2i32(c < co)
	goto C
D:
	if p != 0 {
		s = g
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 18
	goto E
F:
	aL = 1
	m.StepsLeft = b - 1
	cr = Fn2238(m, o, 16863410, -1, aL, 0)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aL {
		u = g
		v = o
		w = p
		x = c
		y = f
		z = k
		D = B
		A = 2
		goto b
	}
	aM = cr
	goto G
H:
	m.StepsLeft = b
	return
J:
	C = B
	goto K
L:
	m.StepsLeft = b - 1
	cw = Fn2174(m, C)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		u = s
		v = o
		w = p
		x = c
		y = f
		z = k
		D = C
		A = 3
		goto b
	}
	i = cw
	goto M
N:
	if i == 0 {
		ag = s
		a0 = o
		a1 = p
		a2 = i
		bl = C
		goto T
	}
	if c <= 0 {
		ac = o
		ad = p
		goto f
	}
	aN = 0
	if c != 1 {
		goto ah
	}
	aa = aN
ai:
	aU = aa + i
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+f))))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[35]))))
	cE = ab & (cD ^ -1 | 223)
	*(*uint8)(unsafe.Add(a, uint32(aU))) = uint8(cE)
	ac = ab
	ad = aU
f:
	ae = ac
	af = ad
	goto O
ah:
	N = aN
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = N + f
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[35]))))
	aQ = -1
	aR = 223
	aS = N + i
	cA = aP & (cz ^ aQ | aR)
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(cA)
	aT = 1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(aO+aT))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[35]))))
	cC = Z & (cB ^ aQ | aR)
	*(*uint8)(unsafe.Add(a, uint32(aS+aT))) = uint8(cC)
	O = N + 2
	if c&2147483646 != O {
		N = O
		goto aj
	}
	if c&1 == 0 {
		ac = O
		ad = Z
		goto f
	}
	aa = O
	goto ai
P:
	aV = 1
	m.StepsLeft = b - 1
	Fn2323(m, s, i, c, aV, 1353)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aV {
		u = s
		v = ae
		w = af
		x = c
		y = f
		z = i
		D = C
		A = 4
		goto b
	}
	goto Q
S:
	m.StepsLeft = b
	return
U:
	a3 = 0
	cJ = m.G1
	if cJ == 2 {
		goto ak
	}
	t = ag
	ah = a3
al:
	cQ = m.G1
	if cQ == 2 {
		goto am
	}
	ai = a3
an:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto ao
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(t)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+17)))
	H = a5
	a6 = base.B2i32(cZ&144 == 0)
ap:
	if a6 != 0 {
		goto aq
	}
	a7 = 1
ar:
	if a7 != 0 {
		goto as
	}
at:
	c4 = m.G1
	if c4 == 0 {
		goto au
	}
av:
	aj = H
aw:
	c6 = m.G1
	if c6 == 0 {
		goto ax
	}
	e = t
	ak = aj
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	al = ak
aA:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ai == 1) != 0 {
		goto aB
	}
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
a:
	dq = m.G1
	if dq == 1 {
		u = ag
		v = a0
		w = a1
		x = c
		y = f
		z = a2
		D = bl
		A = 5
		goto b
	}
	goto V
ak:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 8
	cN = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(a4)))
	cP = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	t = cO
	ah = cP
	goto al
g:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bi
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	goto a
am:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	ai = cW
	goto an
ao:
	H = ah
	a6 = ah
	goto ap
aq:
	a7 = cX
	goto ar
as:
	c0 = m.G1
	a8 = 0
	if base.B2i32(c0 == a8)|base.B2i32(ai == a8) != 0 {
		goto aE
	}
aF:
	c2 = m.G1
	if c2 == 0 {
		goto aG
	}
	goto at
aE:
	m.StepsLeft = b - 1
	Fn2239(m, H)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bg = t
		bh = H
		bi = 0
		goto g
	}
	goto aF
aG:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	aj = c3
	goto aw
au:
	c5 = 1
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(c5)
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 7
	a9 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+83)))
	e = a9
	ak = c7
	goto ay
az:
	if ak != 0 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if c9 != 0 {
		goto a
	}
	da = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(da)
	db = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < db {
		goto aH
	}
aI:
	ba = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ba)
	dc = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = dc + 1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if bb == ba {
		goto a
	}
	al = bb
	goto aA
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aI
aB:
	m.StepsLeft = b - 1
	Fn2234(m, al, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	de = m.G1
	if de == bc {
		bg = e
		bh = al
		bi = bc
		goto g
	}
	goto aC
aD:
	bd = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 7
	be = *(*int32)(unsafe.Add(a, uint32(bd)+164))
	if be == 0 {
		goto a
	}
	I = be
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	dg = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = dg + 1
	bf = *(*int32)(unsafe.Add(a, uint32(I)+164))
	if bf != 0 {
		I = bf
		goto aJ
	}
	goto a
	goto a
}
func Fn3498(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ag, ah, ai, aj, ak, g, al, am, an, ao, ap, h, k, l, H int32
	var I, aq, ar, as, at, au, av, aw, n, ax, J, K, b, o, ay, L int32
	var az, aA, s, aB, aC, aD, aE, N, aF, t, O, aG, P, Q, aH, R int32
	var u, S, v, T, U, V, W, aI, X, aJ, aK, w, x, i, Y, Z int32
	var c, aa, aL, e, aM, ab, aN, aO, aP, aQ, ac, p, y, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, q, z, A, a0, a1, a2, B, a3, a4, a5 int32
	var C, a6, ad, a7, a8, D, E, F, G, a9, ba, bb, bc, bd, be, j int32
	var bf, bg, bh int32
	var ae, f, af int64
	r = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	h = l0
	k = l1
	l = l2
	H = r
	I = r
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	n = r
f:
	ax = m.G1
	if ax == 0 {
		goto g
	}
	b = H
	o = I
h:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(n == L) != 0 {
		goto i
	}
	s = k
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	q = s
	z = l
	A = o
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
n:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	a4 = m.G1
	if a4 == 0 {
		goto a
	}
q:
	a5 = m.G1
	if a5 != 0 {
		goto r
	}
	C = b | 1
s:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto u
	}
v:
	m.StepsLeft = d
	return
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	an = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = al
	k = ap
	l = am
	H = an
	I = ao
	goto d
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = G
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = d
	return
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto f
g:
	J = m.G0
	K = J + -64
	m.G0 = K
	b = K
	o = J + -48
	goto h
i:
	m.StepsLeft = d - 1
	az = Fn3495(m, h, k, l, o)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		D = k
		E = l
		F = o
		G = 0
		goto b
	}
	s = az
	goto j
k:
	if s != 0 {
		goto a
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+57)))
	if aC != 0 {
		goto w
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+56)))
	if aE == 0 {
		goto x
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if 464269060800000 <= uint64(ae) {
		goto y
	}
	af = base.I64_div_u_s(ae+43200000, int64(86400000))
	O = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i64_u(af), float64(32044.75)), float64(36524.25)))
	aG = base.I32_div_s(O+48, int32(-4))
	P = base.I32_wrap_i64(af) + O + aG + 1498
	Q = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_add(base.F64_convert_i32_s(P), float64(-122.1)), float64(365.25)))
	aH = base.I32_div_u_s(Q&32767*36525, int32(100))
	R = P - aH
	u = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(R), float64(30.6001)))
	if u < 14 {
		goto z
	}
	S = -13
A:
	v = S + u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R - base.I32_trunc_sat_f64_s(base.F64_mul(base.F64_convert_i32_s(u), float64(30.6001)))
	if 2 < v {
		goto B
	}
	T = -4715
C:
	U = v
	V = Q + T
	W = b + 24
D:
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+57)) = uint8(aI)
	X = U
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	w = X
	x = aJ
	i = aK
F:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(Y)
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(Z)
	c = 10
	aa = base.I32_div_s(x, c)
	aL = base.I32_rem_s(aa, c)
	e = 48
	aM = aL + e
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(aM)
	ab = base.I32_div_s(w, c)
	aN = base.I32_rem_s(ab, c)
	aO = aN + e
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aO)
	aP = x - aa*c + e
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(aP)
	aQ = w - ab*c + e
	*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(aQ)
	ac = i >> 31
	p = i ^ ac - ac
	y = base.I32_div_u_s(p, c)
	aR = base.I32_rem_u_s(y, c)
	aS = aR | e
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(aS)
	aT = base.I32_div_u_s(p, int32(100))
	aU = base.I32_rem_u_s(aT, c)
	aV = aU | e
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aV)
	aW = base.I32_div_u_s(p, int32(1000))
	aX = base.I32_rem_u_s(aW, c)
	aY = aX | e
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aY)
	aZ = p - y*c | e
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(aZ)
	q = base.B2i32(Y <= i)
	z = i
	A = y
	goto l
w:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = aD
	goto E
x:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 4294969296
	N = 1
	U = N
	V = N
	W = b + 32
	goto D
y:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	aF = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(aF)
	t = 0
	w = t
	x = t
	i = t
	goto F
z:
	S = -1
	goto A
B:
	T = -4716
	goto C
m:
	if q != 0 {
		goto q
	}
	a1 = 45
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(a1)
	goto n
o:
	B = 1
	m.StepsLeft = d - 1
	Fn2323(m, h, b, 11, B, -1)
	a = m.M
	d = m.StepsLeft
	a3 = m.G1
	if a3 == B {
		D = q
		E = z
		F = A
		G = B
		goto b
	}
	goto p
r:
	C = q
	goto s
t:
	ad = 1
	m.StepsLeft = d - 1
	Fn2323(m, h, C, 10, ad, -1)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == ad {
		D = C
		E = z
		F = A
		G = 2
		goto b
	}
	goto a
u:
	m.G0 = b - -64
	goto v
}
func Fn3683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aN, aO, aP, aQ, aR, q, aS, aT, aU, aV, aW, aX, T, f, ai int32
	var p, aj, s, aY, aZ, a0, a1, a2, a3, a4, g, a5, a6, v, a7, c int32
	var t, a8, ak, a9, al, ba, bb, w, bc, am, an, bd, U, x, be, ao int32
	var bf, bg, ap, y, z, bh, A, V, aq, bi, bj, ar, B, C, bk, W int32
	var bl, bm, bn, bo, bp, D, bq, br, bs, d, as, at, bt, bu, bv, bw int32
	var bx, by, bz, E, bA, au, u, F, bB, av, bC, aw, bD, bE, X, bF int32
	var Y, bG, bH, ax, bI, ay, h, bJ, bK, bL, az, bM, bN, bO, bP, bQ int32
	var aA, aB, bR, bS, bT, Z, aa, bU, bV, bW, bX, bY, bZ, G, b0, b1 int32
	var b2, ab, b3, ac, b4, H, I, b5, b6, aC, e, aD, b7, b8, b9, J int32
	var K, ca, aE, cb, cc, i, cd, L, ce, cf, N, cg, ch, ci, O, cj int32
	var ck, cl, ad, cm, cn, P, co, cp, Q, cq, cr, cs, ae, ct, cu, cv int32
	var cw, cx, aF, aG, aH, cy, cz, af, cA, cB, cC, cD, ag, ah, cE, aI int32
	var aJ, aK, aL, cF, j, k, l, n, o, cG, cH, cI, cJ, cK, cL, r int32
	var cM, cN, cO int32
	var cP, aM, cQ, R int64
	_, _ = cu, cw
	S = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	T = l0
	f = l1
	ai = l2
	p = l3
	aj = S
	s = S
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	g = S
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	c = ai
	t = aj
k:
	a8 = m.G1
	if t != 0 {
		goto l
	}
	ak = 1
m:
	if ak != 0 {
		goto n
	}
	an = t
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	x = an
q:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	y = p
	z = x
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	B = y
	C = z
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	ac = B
y:
	b4 = m.G1
	if b4 == 0 {
		e = ac
		aD = C
		goto z
	}
	H = ac
	I = C
b:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	aC = H
B:
	e = aC
	aD = I
z:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	J = aD
	K = s
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	i = J
F:
	cd = m.G1
	if cd != 0 {
		goto G
	}
	L = base.B2i32(i == 0)
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	N = L
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	O = N
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
N:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	ad = O
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	P = f
S:
	co = m.G1
	if co == 0 {
		goto T
	}
	Q = P
U:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	ae = Q
W:
	ct = m.G1
	if ct == 0 {
		goto X
	}
	aG = ae
Y:
	aH = aG
Z:
	cy = m.G1
	if cy == 0 {
		goto aa
	}
	af = aH
ab:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	cC = m.G1
	if cC == 0 {
		goto ae
	}
	ag = e
	ah = i
e:
	cE = m.G1
	if cE != 0 {
		goto af
	}
	aI = 7
	aJ = 0
ag:
	aK = aI
	aL = aJ
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	T = aS
	f = aX
	ai = aT
	p = aU
	aj = aV
	s = aW
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto i
j:
	a6 = m.G0
	v = a6 - 128
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	a7 = *(*int32)(unsafe.Add(a, _consts[36]))
	c = v
	t = a7
	goto k
l:
	ak = a8
	goto m
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(g == al) != 0 {
		goto aj
	}
	w = t
ak:
	bc = m.G1
	if w != 0 {
		goto al
	}
	am = 1
am:
	if am == 0 {
		ag = p
		ah = w
		goto e
	}
	an = w
	goto o
aj:
	m.StepsLeft = b - 1
	ba = Fn2170(m)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = f
		k = p
		l = t
		n = s
		o = 0
		goto a
	}
	w = ba
	goto ak
al:
	am = bc
	goto am
p:
	U = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 4294967296000000070
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 48
	x = c + 24
	goto q
r:
	m.StepsLeft = b - 1
	Fn2179(m, x, 16819579, p)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bf = m.G1
	if bf == ao {
		j = f
		k = p
		l = x
		n = s
		o = ao
		goto a
	}
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = ap
	z = base.B2i32(ap == 0)
	goto u
v:
	if z != 0 {
		H = y
		I = z
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(A+y))) = uint8(V)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bi = base.B2i32(aq == V)
	if aq == V {
		H = bi
		I = A
		goto b
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	ar = bj & 4
	if ar != 0 {
		H = ar
		I = A
		goto b
	}
	B = c + 24
	C = A
	goto w
x:
	W = 0
	bl = m.G1
	if bl == 2 {
		goto an
	}
	d = B
	as = W
	at = W
	aM = 0
ao:
	bt = m.G1
	if bt == 2 {
		goto ap
	}
	E = W
aq:
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	u = as
	F = at
	R = aM
as:
	bB = m.G1
	if F != 0 {
		goto at
	}
	av = 1
au:
	if av != 0 {
		goto av
	}
	Y = u
aw:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(E == 1) != 0 {
		goto ax
	}
	ay = Y
ay:
	h = ay
az:
	bJ = m.G1
	bK = m.G1
	if bK != 0 {
		goto aA
	}
	if h != 0 {
		goto aB
	}
	bP = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = base.B2i32(bQ == 0)
aC:
	if aA != 0 {
		goto aD
	}
	aB = 1
aE:
	if aB != 0 {
		goto aF
	}
aG:
	bT = m.G1
	if bT == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		j = f
		k = B
		l = C
		n = s
		o = 2
		goto a
	}
	ac = ab
	goto y
an:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(D)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = bq
	as = bs
	at = br
	aM = cP
	goto ao
d:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aa
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(G)+12)) = R
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	ab = 0
	goto c
ap:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	E = bz
	goto aq
ar:
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	u = au
	F = base.B2i32(au == 0)
	R = cQ + 1
	goto as
at:
	av = bB
	goto au
av:
	bC = m.G1
	aw = 0
	if base.B2i32(bC == aw)|base.B2i32(E == aw) != 0 {
		goto aI
	}
	X = u
aJ:
	bF = m.G1
	if bF == 0 {
		h = X
		goto az
	}
	Y = X
	goto aw
aI:
	m.StepsLeft = b - 1
	bD = Fn2190(m, u, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Z = u
		aa = 0
		goto d
	}
	X = bD
	goto aJ
ax:
	m.StepsLeft = b - 1
	bH = Fn2174(m, R)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bI = m.G1
	if bI == ax {
		Z = Y
		aa = ax
		goto d
	}
	ay = bH
	goto ay
aA:
	aA = F
	goto aC
aB:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = bL + 1
	if az != 0 {
		goto aK
	}
aL:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bO = bN | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	ab = h
	goto c
aK:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, h, bM, az)
	goto aL
aD:
	aB = bJ
	goto aE
aF:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(E == 2) != 0 {
		goto aM
	}
aN:
	goto aG
aM:
	m.StepsLeft = b - 1
	Fn2186(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Z = h
		aa = 2
		goto d
	}
	goto aN
aH:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	ab = h
	goto c
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = b6
	goto B
C:
	b8 = base.B2i32(e == 0)
	if e == 0 {
		ag = e
		ah = b8
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	J = b9
	K = c + 20
	goto D
E:
	aE = 0
	m.StepsLeft = b - 1
	cb = Fn2221(m, J, e, -1, 129, aE, K, aE)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = f
		k = e
		l = J
		n = K
		o = 3
		goto a
	}
	i = cb
	goto F
G:
	L = K
	goto H
I:
	if L != 0 {
		ad = L
		goto Q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	N = cf
	goto J
K:
	m.StepsLeft = b - 1
	ch = Fn2245(m, N)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = f
		k = e
		l = i
		n = N
		o = 4
		goto a
	}
	O = ch
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	goto N
O:
	m.StepsLeft = b - 1
	Fn3637(m, f, 16819720, c)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		j = f
		k = e
		l = i
		n = O
		o = 5
		goto a
	}
	goto P
R:
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	P = base.B2i32(cn == 0)
	goto S
T:
	if P != 0 {
		aH = P
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, _consts[28]))
	Q = cp
	goto U
V:
	m.StepsLeft = b - 1
	cr = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		j = Q
		k = e
		l = i
		n = ad
		o = 6
		goto a
	}
	ae = cr
	goto W
X:
	cu = 20090600
	cv = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, _consts[29])) = cv - ae
	cw = 20090636
	cx = *(*int32)(unsafe.Add(a, _consts[30]))
	aF = cx - 1
	*(*int32)(unsafe.Add(a, _consts[30])) = aF
	aG = aF
	goto Y
aa:
	cz = *(*int32)(unsafe.Add(a, _consts[31]))
	af = cz
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = af
		k = e
		l = i
		n = ad
		o = 7
		goto a
	}
	goto ad
ae:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = i
	aL = cD
	goto ah
af:
	aI = ah
	aJ = ag
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(T))) = aL
	m.G0 = c + 128
	m.StepsLeft = b
	return aK
}
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, aV, aW, aX, aY, aZ, p, a0, a1, a2, a3, a4, O, P, q, au int32
	var av, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, Q, be, aw, bf, bg int32
	var d, b, x, r, bh, R, bi, ax, bj, bk, ay, y, bl, az, bm, s int32
	var bn, g, bo, bp, aA, bq, br, S, T, bs, aB, bt, bu, U, bv, aC int32
	var bw, bx, aD, aE, by, bz, V, W, bA, X, bB, bC, bD, bE, bF, z int32
	var bG, bH, bI, bJ, t, A, Y, Z, bK, bL, bM, bN, bO, bP, bQ, B int32
	var bR, aF, bS, bT, h, bU, C, bV, aG, aH, aa, bW, bX, aI, bY, ab int32
	var bZ, ac, b0, b1, b2, ad, ae, af, ag, b3, b4, b5, b6, b7, b8, D int32
	var b9, ca, cb, ah, aJ, cc, ai, cd, e, ce, E, cf, cg, ch, ci, cj int32
	var ck, F, cl, cm, cn, co, G, aj, ak, al, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aK, aL, cx, cy, aM, cz, cA, cB, cC, cD, cE, cF, H, cG int32
	var cH, cI, aN, cJ, n, cK, cL, I, cM, cN, cO, J, cP, am, aO, cQ int32
	var an, cR, ao, aP, u, v, o, cS, aQ, ap, aq, cT, cU, K, cV, cW int32
	var cX, aR, ar, as, cY, cZ, L, c0, c1, c2, aS, aT, aU, c3, c4, at int32
	var c5, c6, c7, i, j, k, l, c8, c9, da, db, dc, dd, w, de, df int32
	var dg int32
	N = 0
	aV = m.G1
	if aV == 2 {
		goto i
	}
	O = l0
	P = l1
	q = l2
	au = N
	av = N
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	f = N
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	d = O
	b = P
	x = au
	r = av
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	R = x
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	y = R
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	s = y
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	T = s
v:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(f == aB) != 0 {
		goto w
	}
	U = T
x:
	bv = m.G1
	if bv == 0 {
		u = d
		v = b
		o = U
		goto c
	}
	aC = U
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	W = aC
A:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	ai = W
C:
	cd = m.G1
	if cd == 0 {
		u = d
		v = b
		o = ai
		goto c
	}
	e = ai
a:
	ce = m.G1
	if ce != 0 {
		goto D
	}
	E = r + 12
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	n = E
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	I = e
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	J = I
K:
	cP = m.G1
	if cP == 0 {
		goto L
	}
	aP = d
M:
	u = aP
	v = n
	o = J
c:
	cS = m.G1
	if cS == 0 {
		goto N
	}
	aQ = u
	ap = v
	aq = o
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	K = aQ
Q:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
S:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	aR = K
	ar = ap
	as = aq
U:
	cY = m.G1
	if cY == 0 {
		goto V
	}
	L = aR
W:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	c2 = m.G1
	if c2 == 0 {
		goto Z
	}
	aS = L
	aT = ar
	aU = as
aa:
	c3 = m.G1
	if c3 == 0 {
		goto ab
	}
	at = aS
ac:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
ae:
	c7 = m.G1
	if c7 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = a0
	P = a4
	q = a1
	au = a2
	av = a3
	goto j
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = l
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	m.StepsLeft = c
	return 0
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto l
m:
	bd = m.G0
	Q = bd - 16
	m.G0 = Q
	be = *(*int32)(unsafe.Add(a, uint32(O)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+4)))
	d = be
	b = aw
	x = bg
	r = Q
	goto n
o:
	if x != 0 {
		aQ = d
		ap = b
		aq = x
		goto O
	}
	R = base.B2i32(d&1 == 0)
	goto p
q:
	if R != 0 {
		goto d
	}
	if b&1 == 0 {
		goto d
	}
	ax = 1
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if bj&ax != 0 {
		goto d
	}
	if b < d {
		u = d
		v = b
		o = ax
		goto c
	}
	bk = base.B2i32(d < b)
	if d < b {
		goto ag
	}
	ay = 0
ah:
	u = bk
	v = b
	o = ay
	goto c
d:
	y = base.B2i32(d == 0)
	goto r
ag:
	ay = -1
	goto ah
s:
	if y != 0 {
		e = y
		goto a
	}
	az = d & 3
	if az != 0 {
		e = az
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	s = bm&31 - 4
	goto t
u:
	switch s {
	case 0:
		aC = s
		goto y
	case 1:
	default:
		e = s
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bo = *(*int32)(unsafe.Add(a, _consts[40]))
	if g != bo {
		e = g
		goto a
	}
	if b == 0 {
		e = g
		goto a
	}
	if b&3 != 0 {
		e = g
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	if bp&31 != 5 {
		e = g
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bq = base.B2i32(aA != g)
	if aA != g {
		e = bq
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	S = br & 4
	if S != 0 {
		e = S
		goto a
	}
	T = S
	goto v
w:
	m.StepsLeft = c - 1
	bt = Fn9531(m, d, b)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		i = d
		j = b
		k = T
		l = 0
		goto b
	}
	U = bt
	goto x
z:
	bx = base.B2i32(b == 0)
	if b == 0 {
		e = bx
		goto a
	}
	aD = b & 3
	if aD != 0 {
		e = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	by = base.B2i32(aE&31 != 4)
	if aE&31 != 4 {
		e = by
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	V = bz & 2
	if V != 0 {
		e = V
		goto a
	}
	W = V
	goto A
B:
	X = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	t = d
	A = b
	Y = X
	Z = X
aj:
	bK = m.G1
	if bK == 2 {
		goto ak
	}
	B = X
al:
	bR = m.G1
	aF = 0
	if base.B2i32(bR == aF)|base.B2i32(B == aF) != 0 {
		goto am
	}
	h = Y
an:
	bU = m.G1
	if bU != 0 {
		goto ao
	}
	C = base.B2i32(h == 2)
ap:
	bV = m.G1
	if bV == 0 {
		goto aq
	}
	aa = t
ar:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(B == 1) != 0 {
		goto as
	}
	ab = aa
at:
	bZ = m.G1
	if bZ == 0 {
		goto au
	}
	ac = ab
av:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(B == 2) != 0 {
		goto aw
	}
ax:
	b2 = m.G1
	if b2 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = 1
	cc = m.G1
	if cc == aJ {
		i = d
		j = b
		k = W
		l = aJ
		goto b
	}
	ai = ah
	goto C
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 16
	bF = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	bH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	t = bG
	A = bJ
	Y = bH
	Z = bI
	goto aj
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = ag
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	ah = 0
	goto e
ak:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	B = bQ
	goto al
am:
	m.StepsLeft = c - 1
	bS = Fn7321(m, t, A)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		ad = t
		ae = Y
		af = Z
		ag = 0
		goto f
	}
	h = bS
	goto an
ao:
	C = Z
	goto ap
aq:
	if C != 0 {
		ac = t
		goto av
	}
	aG = 0
	aH = base.B2i32(h&1 == aG)
	if aH != aG {
		aa = aH
		goto ar
	}
	ah = h >> 1
	goto e
as:
	m.StepsLeft = c - 1
	bX = Fn7322(m, h)
	a = m.M
	c = m.StepsLeft
	aI = 1
	bY = m.G1
	if bY == aI {
		ad = aa
		ae = h
		af = C
		ag = aI
		goto f
	}
	ab = bX
	goto at
au:
	ah = ab
	goto e
aw:
	m.StepsLeft = c - 1
	Fn4379(m, ac, A, 16850887)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ad = ac
		ae = h
		af = C
		ag = 2
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	E = b
	goto E
F:
	cg = m.G1
	if cg == 2 {
		goto az
	}
	G = d
	aj = 135
	ak = 1
	al = E
aA:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	aK = 0
aC:
	if base.B2i32(cp == 0)|base.B2i32(aK == 0) != 0 {
		goto aD
	}
	aM = G
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cJ = m.G1
	if cJ == 1 {
		i = d
		j = E
		k = e
		l = 2
		goto b
	}
	n = aN
	goto G
az:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	co = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cl
	aj = cm
	ak = cn
	al = co
	goto aA
aG:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = al
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aN = 0
	goto g
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aK = cw
	goto aC
aD:
	aL = 1
	m.StepsLeft = c - 1
	cx = Fn10770(m, G, aj, ak, al, aL)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == aL {
		goto aG
	}
	aM = cx
	goto aE
aF:
	aN = aM
	goto g
H:
	cL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	I = cL
	goto I
J:
	m.StepsLeft = c - 1
	cN = Fn4112(m, n, d, I)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = n
		k = I
		l = 3
		goto b
	}
	J = cN
	goto K
L:
	am = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if am == 0 {
		goto h
	}
	if am&3 != 0 {
		goto h
	}
	aO = 0
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ&2048 == aO {
		an = aO
		goto aH
	}
h:
	an = 6
aH:
	if an != 0 {
		aR = an
		ar = n
		as = J
		goto U
	}
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	ao = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	if ao != 0 {
		aS = ao
		aT = n
		aU = J
		goto aa
	}
	aP = ao
	goto M
N:
	m.G0 = r + 16
	m.StepsLeft = c
	return o
P:
	cU = *(*int32)(unsafe.Add(a, _consts[37]))
	K = cU
	goto Q
R:
	m.StepsLeft = c - 1
	Fn4959(m, K, 16900487, 0)
	a = m.M
	c = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		i = K
		j = ap
		k = aq
		l = 4
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cZ = *(*int32)(unsafe.Add(a, _consts[38]))
	L = cZ
	goto W
X:
	m.StepsLeft = c - 1
	Fn4959(m, L, 16787489, 0)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = L
		j = ar
		k = as
		l = 5
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	c4 = *(*int32)(unsafe.Add(a, _consts[37]))
	at = c4
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn4959(m, at, 16900487, 0)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		i = at
		j = aT
		k = aU
		l = 6
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cg, ch, ci, cj, ck, e, cl, cm, cn, co, cp, cq, cr, cs, u int32
	var P, c, Q, R, bc, S, f, ct, cu, cv, cw, cx, cy, cz, k, cA int32
	var cB, v, bd, cC, cD, be, as, bf, cE, bg, cF, at, bh, bi, bj, g int32
	var w, l, n, au, x, cG, bk, cH, cI, bl, cJ, aa, ab, cK, bm, cL int32
	var cM, av, cN, bn, bo, ac, aw, ax, ay, bp, cO, cP, cQ, bq, az, br int32
	var cR, cS, ad, o, cT, bs, cU, T, cV, cW, cX, cY, cZ, U, c0, c1 int32
	var c2, c3, c4, V, y, bt, bu, aA, c5, c6, c7, c8, c9, da, db, ae int32
	var dc, dd, bv, de, df, aB, h, dg, af, dh, bw, di, dj, ag, dk, dl int32
	var ah, dm, dn, bx, do, aC, dp, dq, dr, aD, aE, aF, ds, by, dt, du int32
	var dv, aG, aH, aI, aJ, aK, dw, dx, dy, dz, dA, dB, W, dC, dD, dE int32
	var bz, dF, dG, aL, bA, bB, bC, i, z, p, q, aM, A, dH, bD, dI int32
	var dJ, bE, dK, ai, aj, dL, dM, dN, aN, dO, bF, X, B, C, d, D int32
	var E, F, dP, bG, bH, bI, aO, dQ, aP, dR, dS, dT, dU, dV, aQ, dW int32
	var dX, dY, Y, bJ, bK, dZ, d0, d1, d2, d3, d4, d5, bL, d6, bM, d7 int32
	var ak, al, d8, bN, aR, d9, ea, r, eb, aS, bO, ec, bP, bQ, ed, ee int32
	var ef, eg, eh, ei, aT, ej, ek, el, bR, em, aU, en, am, aV, aW, aX int32
	var aY, aZ, a0, eo, bS, ep, eq, er, es, et, a1, eu, ev, ew, an, a2 int32
	var a3, ex, ey, ez, eA, eB, eC, eD, a4, eE, bT, eF, eG, a5, eH, bU int32
	var eI, eJ, bV, bW, eK, eL, eM, eN, eO, eP, a6, eQ, eR, eS, eT, eU int32
	var bX, bY, bZ, b0, b1, b2, b3, eV, b4, eW, ao, b5, ap, eX, a7, eY int32
	var eZ, e0, e1, e2, a8, e3, e4, e5, Z, b6, b7, e6, e7, e8, e9, fa int32
	var fb, fc, b8, fd, b9, fe, aq, ar, ff, ca, a9, fg, fh, s, fi, ba int32
	var cb, fj, cc, cd, fk, fl, fm, fn, fo, fp, bb, fq, fr, fs, ce, ft int32
	var cf, fu, G, H, I, J, K, L, N, O, fv, fw, fx, fy, fz, fA int32
	var j, fB, fC, fD int32
	_ = dt
	t = 0
	cg = m.G1
	if cg == 2 {
		goto i
	}
	u = l0
	P = l1
	c = l2
	Q = t
	R = t
	bc = t
	S = t
	f = t
j:
	ct = m.G1
	if ct == 2 {
		goto k
	}
	k = t
l:
	cA = m.G1
	cB = m.G1
	if cB != 0 {
		goto m
	}
	v = base.B2i32(2 <= uint32(u))
n:
	if v != 0 {
		goto o
	}
	bd = 1
p:
	if bd != 0 {
		goto q
	}
	am = u
	aV = P
	aW = Q
	aX = R
	aY = v
	aZ = S
	a0 = f
r:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(k == 4) != 0 {
		goto s
	}
t:
	eU = m.G1
	if eU == 0 {
		goto u
	}
	bX = am
	bY = aV
	bZ = aW
	b0 = aX
	b1 = aY
	b2 = aZ
	b3 = a0
v:
	eV = m.G1
	if eV == 0 {
		goto w
	}
	ap = bX
x:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(k == 5) != 0 {
		goto y
	}
	cf = ap
z:
	fu = m.G1
	if fu == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	co = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = cl
	P = cs
	c = cm
	Q = cn
	R = co
	bc = cp
	S = cq
	f = cr
	goto j
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = O
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 32
	m.StepsLeft = b
	return 0
k:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	k = cz
	goto l
m:
	v = bc
	goto n
o:
	bd = cA
	goto p
q:
	cC = m.G1
	if cC == 0 {
		goto B
	}
	bh = u
	bi = P
	bj = R
	g = v
	w = S
C:
	l = bh
	n = bi
	au = Q
	x = bj
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = m.G1
	if cG == 0 {
		goto E
	}
	aa = l
	ab = au
F:
	cK = m.G1
	bm = 0
	if base.B2i32(cK == bm)|base.B2i32(k == bm) != 0 {
		goto G
	}
	av = ab
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	bo = aa
	ac = n
	aw = av
	ax = x
	ay = g
	bp = w
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	ad = bo
	o = bp
L:
	cT = m.G1
	if ad != 0 {
		goto M
	}
	bs = 1
N:
	if bs != 0 {
		goto O
	}
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	bA = ad
	bB = ac
	bC = ax
	i = ay
	z = f
R:
	p = bA
	q = bB
	aM = aw
	A = bC
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if dH == 0 {
		goto T
	}
	ai = p
	aj = aM
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(k == 2) != 0 {
		goto V
	}
	aN = aj
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	X = ai
	B = q
	C = aN
	d = A
	D = i
	E = o
	F = z
b:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	aO = X
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(k == 3) != 0 {
		goto aa
	}
	aU = aO
ab:
	en = m.G1
	if en == 0 {
		goto ac
	}
	am = aU
	aV = B
	aW = C
	aX = d
	aY = D
	aZ = E
	a0 = F
	goto r
B:
	if u != 0 {
		bo = u
		ac = P
		aw = Q
		ax = R
		ay = v
		bp = S
		goto J
	}
	cD = m.G0
	be = 16
	as = cD - be
	m.G0 = as
	m.StepsLeft = b - 1
	bf = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bf
	cE = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	bg = Fn10684(m, cE)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + be
	cF = base.B2i32(base.B2i32(bg != 0) == 0)
	if base.B2i32(bg != 0) == 0 {
		bX = cF
		bY = P
		bZ = Q
		b0 = R
		b1 = v
		b2 = S
		b3 = f
		goto v
	}
	at = 0
	bh = at
	bi = at
	bj = at
	g = c + 12
	w = c + 20
	goto C
E:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&8192 == 0 {
		goto ad
	}
	if uint32(int32(uint32(bk)>>15)&127) <= uint32(l) {
		X = l
		B = n
		C = g
		d = x
		D = g
		E = w
		F = f
		goto b
	}
	bl = g
ae:
	cJ = *(*int32)(unsafe.Add(a, uint32(n+bl)))
	aa = l + 1
	ab = cJ
	goto F
ad:
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH <= l {
		X = l
		B = n
		C = au
		d = x
		D = g
		E = w
		F = f
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = cI
	goto ae
G:
	m.StepsLeft = b - 1
	cL = Fn10936(m, ab)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		G = aa
		H = n
		I = ab
		J = x
		K = g
		L = w
		N = f
		O = 0
		goto a
	}
	av = cL
	goto H
I:
	bn = base.B2i32(av&-3 != 0)
	l = aa
	n = n + 4
	au = bn
	x = x + bn
	goto D
K:
	cP = *(*int32)(unsafe.Add(a, uint32(ac)))
	cQ = m.G0
	bq = 16
	az = cQ - bq
	m.G0 = az
	m.StepsLeft = b - 1
	br = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	cR = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	cS = Fn10684(m, cR)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + bq
	ad = base.B2i32(base.B2i32(cS != 0) == 0)
	o = cP
	goto L
M:
	bs = cT
	goto N
O:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 1) != 0 {
		goto af
	}
ag:
	goto P
af:
	T = 0
	cV = m.G1
	if cV == 2 {
		goto ah
	}
	V = 16899435
	y = T
	bt = T
	bu = T
	aA = T
ai:
	c5 = m.G1
	if c5 == 2 {
		goto aj
	}
	ae = T
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	aB = bt
	h = bu
am:
	dg = m.G1
	if dg == 0 {
		goto an
	}
	af = aB
ao:
	dh = m.G1
	bw = 0
	if base.B2i32(dh == bw)|base.B2i32(ae == bw) != 0 {
		goto ap
	}
	ag = af
aq:
	dk = m.G1
	if dk == 0 {
		goto ar
	}
	ah = aA
as:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ae == 1) != 0 {
		goto at
	}
	aC = y
au:
	dp = m.G1
	if dp == 0 {
		goto av
	}
	aD = V
	aE = aC
	aF = ag
aw:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ae == 2) != 0 {
		goto ax
	}
d:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
e:
	bz = 1
	dF = m.G1
	if dF == bz {
		G = ad
		H = ac
		I = aw
		J = ax
		K = ay
		L = o
		N = f
		O = bz
		goto a
	}
	goto ag
ah:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 20
	cZ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = c0
	y = c4
	bt = c1
	bu = c2
	aA = c3
	goto ai
c:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = aK
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aJ
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	goto e
aj:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ae = db
	goto ak
al:
	dd = m.G0
	bv = dd - 16
	m.G0 = bv
	m.StepsLeft = b - 1
	de = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	aB = base.B2i32(df == 2)
	h = bv
	goto am
an:
	if aB != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	af = h + 8
	goto ao
ap:
	m.StepsLeft = b - 1
	di = Fn11001(m, af)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aG = V
		aH = y
		aI = af
		aJ = aA
		aK = 0
		goto c
	}
	ag = di
	goto aq
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = dl
	goto as
at:
	m.StepsLeft = b - 1
	dn = Fn4967(m, 0, ag, ah, V, y)
	a = m.M
	b = m.StepsLeft
	bx = 1
	do = m.G1
	if do == bx {
		aG = V
		aH = y
		aI = ag
		aJ = ah
		aK = bx
		goto c
	}
	aC = dn
	goto au
av:
	dq = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	dr = *(*int32)(unsafe.Add(a, _consts[42]))
	aD = dq
	aE = dr
	aF = h + 12
	goto aw
ax:
	by = 1
	m.StepsLeft = b - 1
	dt = Fn10856(m, aD, aE, by, aF)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == by {
		aG = aD
		aH = aE
		aI = aF
		aJ = ah
		aK = 2
		goto c
	}
	goto d
ay:
	m.G0 = h + 16
	goto e
Q:
	aL = 0
	bA = aL
	bB = aL
	bC = aL
	i = c + 12
	z = c + 20
	goto R
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&8192 == 0 {
		goto az
	}
	if uint32(int32(uint32(bD)>>15)&127) <= uint32(p) {
		X = p
		B = q
		C = i
		d = A
		D = i
		E = o
		F = z
		goto b
	}
	bE = i
aA:
	dK = *(*int32)(unsafe.Add(a, uint32(q+bE)))
	ai = p + 1
	aj = dK
	goto U
az:
	dI = *(*int32)(unsafe.Add(a, uint32(i)))
	if dI <= p {
		X = p
		B = q
		C = aM
		d = A
		D = i
		E = o
		F = z
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = dJ
	goto aA
V:
	m.StepsLeft = b - 1
	dM = Fn3954(m, aj, o)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		G = ai
		H = q
		I = aj
		J = A
		K = i
		L = o
		N = z
		O = 2
		goto a
	}
	aN = dM
	goto W
X:
	bF = base.B2i32(aN != 0)
	p = ai
	q = q + 4
	aM = bF
	A = A + bF
	goto S
Y:
	bG = 0
	bH = base.B2i32(d+1073741824 < bG)
	if bH != bG {
		aO = bH
		goto Z
	}
	bI = 1
	m.StepsLeft = b
	return d<<(uint(bI)%32) | bI
aa:
	aP = 0
	dR = m.G1
	if dR == 2 {
		goto aB
	}
	Y = d
	bJ = aP
	bK = aP
aC:
	dZ = m.G1
	if dZ == 2 {
		goto aD
	}
	bL = aP
aE:
	d6 = m.G1
	if d6 == 0 {
		goto aF
	}
	ak = bJ
	al = bK
aG:
	d8 = m.G1
	bN = 0
	if base.B2i32(d8 == bN)|base.B2i32(bL == bN) != 0 {
		goto aH
	}
	r = ak
aI:
	eb = m.G1
	if eb == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	em = m.G1
	if em == 1 {
		G = aO
		H = B
		I = C
		J = d
		K = D
		L = E
		N = F
		O = 3
		goto a
	}
	aU = bR
	goto ab
aB:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 12
	dV = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	Y = dW
	bJ = dX
	bK = dY
	goto aC
aK:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = al
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	bR = 0
	goto f
aD:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bL = d5
	goto aE
aF:
	bM = Y >> 31
	d7 = *(*int32)(unsafe.Add(a, _consts[43]))
	ak = d7
	al = bM ^ Y - bM
	goto aG
aH:
	aR = 1
	m.StepsLeft = b - 1
	d9 = Fn4097(m, ak, aR, aR)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == aR {
		goto aK
	}
	r = d9
	goto aI
aJ:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if aS&16384 != 0 {
		goto aL
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = al
	bP = aS
	bQ = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bQ
	if Y < 0 {
		goto aN
	}
aO:
	bR = r
	goto f
aL:
	bO = aS&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	bP = bO
	bQ = al
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(r))) = bP & -8193
	goto aO
ac:
	m.StepsLeft = b
	return aU
s:
	bS = 0
	ep = m.G1
	if ep == 2 {
		goto aP
	}
	an = am
	a2 = bS
	a3 = 1
aQ:
	ex = m.G1
	if ex == 2 {
		goto aR
	}
	a4 = bS
aS:
	eE = m.G1
	bT = 0
	if base.B2i32(eE == bT)|base.B2i32(a4 == bT) != 0 {
		goto aT
	}
	a5 = an
aU:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(a4 == 1) != 0 {
		goto aV
	}
aW:
	eJ = m.G1
	if eJ == 0 {
		goto aX
	}
aY:
	eT = m.G1
	if eT == 1 {
		G = am
		H = aV
		I = aW
		J = aX
		K = aY
		L = aZ
		N = a0
		O = 4
		goto a
	}
	goto t
aP:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(a1)))
	ev = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	an = eu
	a2 = ev
	a3 = ew
	goto aQ
g:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bW
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = bV
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a3
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	goto aY
aR:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	a4 = eD
	goto aS
aT:
	m.StepsLeft = b - 1
	eF = Fn10703(m, an, a2, a3)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bV = an
		bW = 0
		goto g
	}
	a5 = eF
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5130(m, a5)
	a = m.M
	b = m.StepsLeft
	bU = 1
	eI = m.G1
	if eI == bU {
		bV = a5
		bW = bU
		goto g
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&8192 != 0 {
		goto aZ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ao = eW
a0:
	if 0 <= ao+1073741824 {
		goto a1
	}
	ap = ao
	goto x
aZ:
	ao = int32(uint32(b4)>>15) & 127
	goto a0
a1:
	b5 = 1
	m.StepsLeft = b
	return ao<<(uint(b5)%32) | b5
y:
	a7 = 0
	eY = m.G1
	if eY == 2 {
		goto a2
	}
	Z = ap
	b6 = a7
	b7 = a7
a3:
	e6 = m.G1
	if e6 == 2 {
		goto a4
	}
	b8 = a7
a5:
	fd = m.G1
	if fd == 0 {
		goto a6
	}
	aq = b6
	ar = b7
a7:
	ff = m.G1
	ca = 0
	if base.B2i32(ff == ca)|base.B2i32(b8 == ca) != 0 {
		goto a8
	}
	s = aq
a9:
	fi = m.G1
	if fi == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ft = m.G1
	if ft == 1 {
		G = ap
		H = bY
		I = bZ
		J = b0
		K = b1
		L = b2
		N = b3
		O = 5
		goto a
	}
	cf = ce
	goto z
a2:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	Z = e3
	b6 = e4
	b7 = e5
	goto a3
bb:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = Z
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = ar
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	ce = 0
	goto h
a4:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	b8 = fc
	goto a5
a6:
	b9 = Z >> 31
	fe = *(*int32)(unsafe.Add(a, _consts[43]))
	aq = fe
	ar = b9 ^ Z - b9
	goto a7
a8:
	a9 = 1
	m.StepsLeft = b - 1
	fg = Fn4097(m, aq, a9, a9)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == a9 {
		goto bb
	}
	s = fg
	goto a9
ba:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if ba&16384 != 0 {
		goto bc
	}
	fj = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = ar
	cc = ba
	cd = 1
bd:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = cd
	if Z < 0 {
		goto be
	}
bf:
	ce = s
	goto h
bc:
	cb = ba&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = cb
	cc = cb
	cd = ar
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(s))) = cc & -8193
	goto bf
A:
	m.StepsLeft = b
	return cf
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aU, aV, aW, aX, aY, f, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, aq, c, ag, P, ar, s, t, n, o, p, q, ba, bb, bc int32
	var bd, be, bf, bg, u, bh, bi, as, Q, v, bj, at, R, au, O, S int32
	var bk, av, ah, bl, aw, bm, bn, ax, bo, bp, ai, bq, br, aj, ay, T int32
	var ak, d, e, bs, az, aA, aB, aC, g, l, aD, h, j, al, bt, U int32
	var bu, bv, bw, r, bx, V, aE, by, bz, am, bA, aF, W, bB, aG, bC int32
	var bD, bE, bF, an, aH, ao, aI, X, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, bG, w, x, y, z, A, B, C, D, bH, bI, bJ, Y int32
	var Z, aa, ab, ac, ad, ae, af, bK, bL, ap, bM, bN, bO, E, F, G int32
	var H, I, J, K, L, N, bP, bQ, bR, bS, bT, bU, i, bV, bW, bX int32
	k = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	aq = l0
	c = l1
	ag = l2
	P = k
	ar = k
	s = k
	t = k
	n = k
	o = k
	p = k
	q = k
e:
	ba = m.G1
	if ba == 2 {
		goto f
	}
	u = k
g:
	bh = m.G1
	if bh == 0 {
		goto h
	}
	Q = aq
	v = ar
i:
	bj = m.G1
	if bj == 0 {
		goto j
	}
	O = Q
	S = P
k:
	bk = m.G1
	if O != 0 {
		goto l
	}
	av = 1
m:
	ah = 0
	bl = m.G1
	if base.B2i32(bl == ah)|base.B2i32(u == ah) != 0 {
		goto n
	}
	aw = ah
o:
	if aw != 0 {
		goto p
	}
q:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	T = O
	ak = S
	d = s
	e = t
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	aA = T
	aB = ak
	aC = n
	g = p
	l = q
w:
	aD = aA
	h = aB
	j = aC
	al = o
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = m.G1
	if bt != 0 {
		goto y
	}
	U = j - 2
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(u == 2) != 0 {
		goto A
	}
	r = al
B:
	bx = m.G1
	if bx == 0 {
		goto C
	}
	W = U
D:
	bB = m.G1
	if W != 0 {
		goto E
	}
	aG = 1
F:
	if aG != 0 {
		goto G
	}
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	aK = W
	aL = h
	aM = j
	aN = r
J:
	aO = aK
	aP = aL
	aQ = aM
	aR = aN
	aS = g
	aT = l
K:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	w = aO
	x = aP
	y = d
	z = e
	A = aQ
	B = aR
	C = aS
	D = aT
b:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(u == 4) != 0 {
		goto M
	}
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	Y = w
	Z = x
	aa = y
	ab = z
	ac = A
	ad = B
	ae = C
	af = D
c:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	ap = Y
Q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(u == 5) != 0 {
		goto R
	}
S:
	bO = m.G1
	if bO == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 44
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = aZ
	c = a9
	ag = a0
	P = a1
	ar = a2
	s = a3
	t = a4
	n = a5
	o = a7
	p = a6
	q = a8
	goto e
a:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = N
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = L
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 44
	m.StepsLeft = b
	return 0
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	u = bg
	goto g
h:
	bi = m.G0
	as = bi - 16
	m.G0 = as
	Q = base.B2i32(c == 0)
	v = as
	goto i
j:
	if Q != 0 {
		w = Q
		x = P
		y = s
		z = t
		A = n
		B = o
		C = p
		D = q
		goto b
	}
	at = c & 3
	if at != 0 {
		w = at
		x = P
		y = s
		z = t
		A = n
		B = o
		C = p
		D = q
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	au = R & 2048
	if au != 0 {
		w = au
		x = R
		y = s
		z = t
		A = n
		B = o
		C = p
		D = q
		goto b
	}
	O = base.B2i32(R&16415 != 16389)
	S = R
	goto k
l:
	av = bk
	goto m
n:
	aw = av
	goto o
p:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		E = O
		F = S
		G = s
		H = t
		I = n
		J = o
		K = p
		L = q
		N = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn3880(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bo = m.G1
	if bo == ax {
		E = O
		F = S
		G = s
		H = t
		I = n
		J = o
		K = p
		L = q
		N = ax
		goto a
	}
	goto s
t:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&8192 != 0 {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aj = bq
	ay = br
V:
	T = base.B2i32(aj < 2)
	ak = ai
	d = aj
	e = ay
	goto u
U:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = c
	aj = int32(uint32(ai)>>15) & 127
	ay = c + 12
	goto V
v:
	if T != 0 {
		aO = T
		aP = ak
		aQ = n
		aR = o
		aS = p
		aT = q
		goto K
	}
	az = e + d<<2
	aA = az
	aB = az - 4
	aC = d + 1
	g = c + 12
	l = c + 20
	goto w
y:
	U = aD
	goto z
A:
	m.StepsLeft = b - 1
	bv = Fn8424(m, ag, U)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		E = U
		F = h
		G = d
		H = e
		I = j
		J = al
		K = g
		L = l
		N = 2
		goto a
	}
	r = bv
	goto B
C:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&8192 == 0 {
		goto W
	}
	if int32(uint32(V)>>15)&127 != d {
		Y = g
		Z = h
		aa = d
		ab = e
		ac = j
		ad = r
		ae = g
		af = l
		goto c
	}
	am = g
X:
	bA = base.B2i32(am != e)
	if am != e {
		Y = bA
		Z = h
		aa = d
		ab = e
		ac = j
		ad = r
		ae = g
		af = l
		goto c
	}
	aF = V & 2048
	if aF != 0 {
		w = aF
		x = h
		y = d
		z = e
		A = j
		B = r
		C = g
		D = l
		goto b
	}
	W = base.B2i32(V&16415 != 16389)
	goto D
W:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	by = base.B2i32(d != aE)
	if d != aE {
		Y = by
		Z = h
		aa = d
		ab = e
		ac = j
		ad = r
		ae = g
		af = l
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	am = bz
	goto X
E:
	aG = bB
	goto F
G:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(u == 3) != 0 {
		goto Y
	}
Z:
	goto H
Y:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		E = W
		F = h
		G = d
		H = e
		I = j
		J = r
		K = g
		L = l
		N = 3
		goto a
	}
	goto Z
I:
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	an = 2
	aH = e + r<<(uint(an)%32)
	ao = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF
	aI = h - 4
	X = j - 1
	aJ = base.B2i32(uint32(an) < uint32(X))
	if uint32(an) < uint32(X) {
		aD = aJ
		h = aI
		j = X
		al = ao
		goto x
	}
	aK = aJ
	aL = aI
	aM = X
	aN = ao
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	m.G0 = v + 16
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		E = w
		F = x
		G = y
		H = z
		I = A
		J = B
		K = C
		L = D
		N = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bL = *(*int32)(unsafe.Add(a, _consts[37]))
	ap = bL
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16880677, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		E = ap
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = ae
		L = af
		N = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4464(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var b6, ew, ex, ey, ez, eA, b7, eB, eC, h, b8, eD, eE, eF, eG, eH int32
	var eI, eJ, c, eK, aM, eL, eM, b9, ca, cb, aN, eN, cc, aO, eO, eP int32
	var eQ, eR, eS, aP, eT, eU, eV, x, cd, aQ, eW, eX, eY, eZ, e0, e1 int32
	var e2, aR, e3, X, e4, ce, aS, cf, cg, aT, aU, e5, ch, e6, e7, aV int32
	var e8, y, ci, e9, z, aW, fa, fb, fc, fd, cj, fe, ck, Y, ff, cl int32
	var cm, cn, co, fg, fh, fi, fj, fk, fl, aX, fm, fn, fo, Z, fp, P int32
	var fq, cp, fr, fs, ft, fu, fv, fw, fx, l, fy, fz, fA, fB, fC, fD int32
	var fE, aY, fF, cq, fG, cr, aZ, a0, fH, a1, fI, cs, fJ, fK, aa, fL int32
	var a2, fM, ct, A, fN, fO, cu, fP, cv, fQ, cw, cx, fR, fS, fT, fU int32
	var fV, cy, fW, fX, fY, fZ, f0, B, cz, f1, ab, f2, cA, f3, f4, f5 int32
	var f6, f7, cB, f8, f9, ac, cC, ga, gb, gc, gd, ge, gf, gg, cD, gh int32
	var gi, ad, ae, gj, cE, gk, gl, cF, gm, gn, gp, gq, gr, gs, gt, cG int32
	var gu, gv, gw, cH, gx, a3, gy, o, cI, gz, gA, C, gB, gC, a4, gD int32
	var gE, gF, gG, gH, af, gI, gJ, gK, a5, cJ, cK, gL, gM, gN, gO, gP int32
	var gQ, gR, a6, gS, gT, a7, cL, gU, ag, ah, a8, gV, cM, gW, gX, p int32
	var gY, a9, gZ, g0, g1, cN, g2, g3, cO, cP, cQ, g4, g5, g6, g7, g8 int32
	var g9, ai, ha, hb, hc, cR, hd, Q, he, hf, hg, aj, hh, cS, hi, hj int32
	var hk, hl, hm, cT, hn, ho, ak, cU, hp, hq, hr, hs, ht, hu, hv, cV int32
	var hw, hx, al, am, hy, cW, hz, hA, cX, hB, hC, hD, hE, hF, hG, hH int32
	var cY, hI, hJ, hK, cZ, hL, ba, hM, D, bb, hN, bc, hO, hP, hQ, hR int32
	var hS, bd, hT, hU, hV, i, c0, c1, hW, hX, hY, hZ, h0, h1, h2, be int32
	var h3, c2, t, bf, h4, h5, h6, c3, c4, bg, h7, c5, h8, h9, bh, ia int32
	var c6, R, ib, ic, an, bi, id, ie, c7, ig, c8, bj, ih, c9, da, db int32
	var dc, ii, ij, ik, il, im, in, bk, io, ip, iq, dd, ir, S, is, de int32
	var it, iu, iv, iw, ix, iy, iz, n, iA, iB, iC, iD, iE, iF, iG, bl int32
	var iH, df, iI, dg, bm, bn, iJ, bo, iK, dh, iL, iM, ao, iN, bp, iO int32
	var di, E, iP, iQ, dj, iR, dk, iS, dl, dm, iT, iU, iV, iW, iX, dn int32
	var iY, iZ, i0, i1, i2, F, i3, ap, i4, do, i5, i6, i7, i8, i9, dp int32
	var ja, jb, aq, dq, jc, jd, je, jf, jg, jh, ji, dr, jj, jk, ar, as int32
	var jl, ds, jm, jn, dt, jo, jp, jq, jr, js, jt, ju, du, jv, jw, jx int32
	var dv, jy, bq, jz, d, dw, jA, jB, q, jC, jD, br, jE, jF, jG, jH int32
	var jI, bs, jJ, jK, jL, G, dx, bt, jM, jN, jO, jP, jQ, jR, jS, bu int32
	var jT, at, jU, dy, bv, dz, dA, bw, bx, jV, dB, jW, jX, by, jY, H int32
	var dC, jZ, I, bz, j0, j1, j2, j3, dD, j4, dE, au, j5, dF, dG, dH int32
	var dI, j6, j7, j8, j9, ka, kb, bA, kc, kd, ke, av, kf, bB, kg, bC int32
	var kh, bD, ki, kj, kk, kl, km, aw, kn, ko, kp, bE, dJ, dK, kq, kr int32
	var ks, kt, ku, kv, kw, bF, kx, ky, bG, dL, kz, ax, ay, bH, kA, dM int32
	var kB, kC, r, kD, bI, kE, kF, kG, dN, kH, kI, dO, dP, dQ, kJ, kK int32
	var kL, kM, kN, kO, az, kP, kQ, kR, dR, kS, bJ, kT, bK, kU, bL, kV int32
	var kW, kX, kY, kZ, bM, k0, k1, k2, j, dS, dT, k3, k4, k5, k6, k7 int32
	var k8, k9, bN, la, dU, u, bO, lb, lc, ld, dV, dW, bP, le, dX, lf int32
	var lg, bQ, lh, dY, T, li, lj, aA, bR, lk, ll, dZ, lm, d0, bS, ln int32
	var d1, d2, d3, d4, lo, lp, lq, lr, ls, lt, bT, lu, lv, lw, d5, lx int32
	var bU, ly, bV, lz, lA, lB, bW, lC, J, aB, lD, lE, aC, lF, d6, lG int32
	var lH, d7, v, w, lI, d8, lJ, lK, lL, lM, lN, d9, lO, lP, k, ea int32
	var lQ, lR, lS, lT, lU, lV, lW, K, lX, bX, lY, lZ, eb, ec, ed, bY int32
	var l1, ee, l2, l3, bZ, l4, s, ef, l5, l6, L, l7, l8, l9, eg, ma int32
	var b0, mb, aD, mc, md, me, b1, mf, aE, mg, mh, mi, aF, aG, mj, mk int32
	var ml, b2, mm, N, aH, mn, mo, b3, mp, eh, mq, mr, ei, ms, U, V int32
	var W, mt, mu, mv, mw, mx, my, ej, mz, mA, mB, O, mC, aI, mD, ek int32
	var mE, mF, mG, mH, mI, el, mJ, mK, aJ, em, mL, mM, mN, mO, mP, mQ int32
	var mR, en, mS, mT, aK, aL, mU, eo, mV, mW, ep, mX, mY, mZ, m0, m1 int32
	var m2, m3, eq, m4, m5, m6, er, m7, es, m8, e, f, g, m9, na, nb int32
	var nc, nd, ne, et, nf, ng, nh int32
	var ni, nj, eu, nk, b4, nl, nm, ev, nn, b5 float64
	b6 = 0
	ew = m.G1
	if ew == 2 {
		goto O
	}
	h = l0
	b8 = b6
P:
	eD = m.G1
	if eD == 2 {
		goto Q
	}
	c = b6
R:
	eK = m.G1
	if eK != 0 {
		goto S
	}
	aM = h & 1
T:
	eL = m.G1
	if aM|eL == 0 {
		goto U
	}
	aN = aM
V:
	eN = m.G1
	cc = 0
	if base.B2i32(eN == cc)|base.B2i32(c == cc) != 0 {
		goto W
	}
	P = aN
X:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(c == 1) != 0 {
		goto Y
	}
	ab = h
Z:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(c == 2) != 0 {
		goto aa
	}
	a3 = ab
ab:
	gy = m.G1
	if gy == 0 {
		goto ac
	}
	o = a3
	cI = P
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	C = cI
af:
	gB = m.G1
	if gB == 0 {
		goto ag
	}
ah:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(c == 3) != 0 {
		goto ai
	}
	Q = C
aj:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 4) != 0 {
		goto ak
	}
	aj = o
al:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(c == 5) != 0 {
		goto am
	}
	ba = aj
an:
	hM = m.G1
	if hM == 0 {
		goto ao
	}
	D = ba
	bb = Q
ap:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(c == 6) != 0 {
		goto aq
	}
	S = bb
ar:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 7) != 0 {
		goto as
	}
	ap = D
at:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 8) != 0 {
		goto au
	}
	bq = ap
av:
	jz = m.G1
	if jz == 0 {
		goto aw
	}
	d = bq
	dw = S
ax:
	jA = m.G1
	if jA == 0 {
		goto ay
	}
	q = dw
az:
	jC = m.G1
	if jC == 0 {
		goto aA
	}
aB:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(c == 9) != 0 {
		goto aC
	}
	bB = q
aD:
	kg = m.G1
	if kg == 0 {
		v = d
		w = bB
		goto f
	}
	bC = bB
aE:
	kh = m.G1
	if base.B2i32(kh == 0)|base.B2i32(c == 10) != 0 {
		goto aF
	}
	bJ = bC
aG:
	kT = m.G1
	if kT == 0 {
		v = d
		w = bJ
		goto f
	}
	bK = bJ
aH:
	kU = m.G1
	if base.B2i32(kU == 0)|base.B2i32(c == 11) != 0 {
		goto aI
	}
	bU = bK
aJ:
	ly = m.G1
	if ly == 0 {
		v = d
		w = bU
		goto f
	}
	bV = bU
aK:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 12) != 0 {
		goto aL
	}
	bW = bV
aM:
	lC = m.G1
	if lC == 0 {
		v = d
		w = bW
		goto f
	}
	J = d
	aB = bW
o:
	lD = m.G1
	if lD == 0 {
		goto aN
	}
	aC = aB
aO:
	lF = m.G1
	if base.B2i32(lF == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
	d7 = aC
aQ:
	v = J
	w = d7
f:
	lI = m.G1
	if base.B2i32(lI == 0)|base.B2i32(c == 14) != 0 {
		goto aR
	}
	aI = v
aS:
	mD = m.G1
	if base.B2i32(mD == 0)|base.B2i32(c == 15) != 0 {
		goto aT
	}
	es = aI
aU:
	m8 = m.G1
	if m8 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 8
	eA = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(b7)))
	eC = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	h = eB
	b8 = eC
	goto P
a:
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(na))) = g
	nb = m.G2
	nc = m.G2
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	*(*int32)(unsafe.Add(a, uint32(nb))) = nd + 4
	ne = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(et))) = e
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = f
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 8
	m.StepsLeft = b
	return 0
Q:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	c = eJ
	goto R
S:
	aM = b8
	goto T
U:
	eM = base.B2i32(h == 0)
	if h == 0 {
		J = h
		aB = eM
		goto o
	}
	b9 = h & 2
	if b9 != 0 {
		J = h
		aB = b9
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	cb = base.B2i32(ca&31 != 10)
	if ca&31 != 10 {
		o = h
		cI = cb
		goto ad
	}
	aN = cb
	goto V
W:
	aO = 0
	eO = m.G1
	if eO == 2 {
		goto aW
	}
	x = h
	cd = aO
	aQ = aO
aX:
	eW = m.G1
	if eW == 2 {
		goto aY
	}
	aR = aO
aZ:
	e3 = m.G1
	if e3 != 0 {
		goto a0
	}
	X = base.B2i32(x&1 == 0)
a1:
	e4 = m.G1
	if e4 == 0 {
		goto a2
	}
	aT = x
	aU = X
a3:
	e5 = m.G1
	ch = 0
	if base.B2i32(e5 == ch)|base.B2i32(aR == ch) != 0 {
		goto a4
	}
	aV = aT
a5:
	e8 = m.G1
	if e8 == 0 {
		goto a6
	}
	y = aV
	ci = aU
a7:
	e9 = m.G1
	if e9 == 0 {
		goto a8
	}
	z = ci
	aW = aQ
a9:
	fa = m.G1
	if fa == 0 {
		goto ba
	}
bb:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aR == 1) != 0 {
		goto bc
	}
	ck = z
bd:
	Y = ck
p:
	ff = m.G1
	if ff == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fp = m.G1
	if fp == 1 {
		e = h
		f = aN
		g = 0
		goto a
	}
	P = Z
	goto X
aW:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	x = eT
	cd = eV
	aQ = eU
	goto aX
u:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = co
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cl
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = cn
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	Z = 0
	goto g
aY:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aR = e2
	goto aZ
a0:
	X = cd
	goto a1
a2:
	if X != 0 {
		y = x
		ci = X
		goto a7
	}
	ce = x >> 31
	aS = x>>1 ^ ce - ce
	cf = base.B2i32(1073741823 < uint32(aS))
	if cf != 0 {
		aT = aS
		aU = cf
		goto a3
	}
	cg = 1
	Z = aS<<(uint(cg)%32) | cg
	goto g
a4:
	m.StepsLeft = b - 1
	e6 = Fn4118(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		cl = aT
		cm = aU
		cn = aQ
		co = 0
		goto u
	}
	aV = e6
	goto a5
a6:
	Z = aV
	goto g
a8:
	z = 2
	aW = base.B2i32(y == 0)
	goto a9
ba:
	if aW != 0 {
		Y = z
		goto p
	}
	if y&2 != 0 {
		Y = z
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(y)))
	if fb&31 != 10 {
		Y = z
		goto p
	}
	goto bb
bc:
	m.StepsLeft = b - 1
	fd = Fn4203(m, y)
	a = m.M
	b = m.StepsLeft
	cj = 1
	fe = m.G1
	if fe == cj {
		cl = y
		cm = z
		cn = aW
		co = cj
		goto u
	}
	ck = fd
	goto bd
be:
	Z = Y
	goto g
Y:
	cp = 0
	fr = m.G1
	if fr == 2 {
		goto bf
	}
	l = h
bg:
	fy = m.G1
	if fy == 2 {
		goto bh
	}
	aY = cp
bi:
	fF = m.G1
	if fF != 0 {
		goto bj
	}
	cq = l & 1
bk:
	fG = m.G1
	if fG == 0 {
		goto bl
	}
bm:
	fI = m.G1
	cs = 0
	if base.B2i32(fI == cs)|base.B2i32(aY == cs) != 0 {
		goto bn
	}
	aa = l
bo:
	fL = m.G1
	if fL == 0 {
		goto bp
	}
	a2 = aa
bq:
	fM = m.G1
	if fM == 0 {
		goto br
	}
	A = a2
h:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aY == 1) != 0 {
		goto bs
	}
	cv = A
bt:
	fQ = m.G1
	if fQ == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = 1
	f1 = m.G1
	if f1 == cz {
		e = h
		f = P
		g = cz
		goto a
	}
	ab = B
	goto Z
bf:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	l = fx
	goto bg
v:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = cx
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + cy
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = cw
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + cy
	B = 0
	goto b
bh:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aY = fE
	goto bi
bj:
	cq = cp
	goto bk
bl:
	if cq == 0 {
		goto bv
	}
	aZ = int32(uint32(l) >> 31)
bw:
	if aZ != 0 {
		A = aZ
		goto h
	}
	B = 1
	goto b
q:
	goto bm
bx:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a0&1 != 0 {
		goto by
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+1)))
	a1 = base.B2i32(fH&32 == 0)
bz:
	if a1 != 0 {
		A = a1
		goto h
	}
	B = 1
	goto b
bA:
	aZ = base.B2i32(cr&8192 == 0)
	goto bw
bv:
	if l == 0 {
		goto q
	}
	if l&2 != 0 {
		goto q
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)))
	switch cr&31 - 4 {
	case 0:
		a2 = l
		goto bq
	default:
		goto q
	case 6:
		goto bA
	case 11:
		goto bx
	}
by:
	a1 = int32(uint32(a0) >> 31)
	goto bz
bn:
	m.StepsLeft = b - 1
	fJ = Fn7299(m, l)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cw = l
		cx = 0
		goto v
	}
	aa = fJ
	goto bo
bp:
	if aa != 0 {
		A = aa
		goto h
	}
	B = 1
	goto b
br:
	ni = *(*float64)(unsafe.Add(a, uint32(a2+12)))
	ct = base.F64_lt(ni, float64(0))
	if ct != 0 {
		A = ct
		goto h
	}
	B = 1
	goto b
bs:
	m.StepsLeft = b - 1
	fO = Fn7306(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	cu = 1
	fP = m.G1
	if fP == cu {
		cw = A
		cx = cu
		goto v
	}
	cv = fO
	goto bt
bu:
	B = cv
	goto b
aa:
	cA = 0
	f3 = m.G1
	if f3 == 2 {
		goto bB
	}
	ac = ab
	cC = cA
bC:
	ga = m.G1
	if ga == 2 {
		goto bD
	}
	cD = cA
bE:
	gh = m.G1
	if gh == 0 {
		goto bF
	}
	ae = cC
bG:
	gj = m.G1
	cE = 0
	if base.B2i32(gj == cE)|base.B2i32(cD == cE) != 0 {
		goto bH
	}
	cF = ac
bI:
	gm = m.G1
	if gm == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gx = m.G1
	if gx == 1 {
		e = ab
		f = P
		g = 2
		goto a
	}
	a3 = cH
	goto ab
bB:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 8
	f7 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)))
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	ac = f8
	cC = f9
	goto bC
bK:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ac
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ae
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 8
	cH = 0
	goto w
bD:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	cD = gg
	goto bE
bF:
	gi = m.G0
	ad = gi - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = P
	ae = ad
	goto bG
bH:
	m.StepsLeft = b - 1
	gk = Fn3889(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bK
	}
	cF = gk
	goto bI
bJ:
	m.G0 = ae + 16
	cH = cF
	goto w
ac:
	m.StepsLeft = b
	return a3
ae:
	gA = *(*int32)(unsafe.Add(a, uint32(o)))
	C = gA&31 - 4
	goto af
ag:
	switch C {
	case 0:
	default:
		d = o
		dw = C
		goto ax
	case 11:
		D = o
		bb = C
		goto ap
	}
	goto ah
ai:
	a4 = 0
	gD = m.G1
	if gD == 2 {
		goto bL
	}
	a5 = o
	cJ = a4
	cK = a4
	eu = float64(0)
bM:
	gL = m.G1
	if gL == 2 {
		goto bN
	}
	a6 = a4
bO:
	gS = m.G1
	if gS == 0 {
		goto bP
	}
	ag = a5
	ah = cJ
	a8 = cK
	b4 = eu
bQ:
	gV = m.G1
	cM = 0
	if base.B2i32(gV == cM)|base.B2i32(a6 == cM) != 0 {
		goto bR
	}
	p = ag
bS:
	gY = m.G1
	if gY == 0 {
		goto bT
	}
	a9 = ah
bU:
	gZ = m.G1
	if gZ == 0 {
		goto bV
	}
bW:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(a6 == 1) != 0 {
		goto bX
	}
i:
	g3 = m.G1
	if g3 == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	hd = m.G1
	if hd == 1 {
		e = o
		f = C
		g = 3
		goto a
	}
	Q = cR
	goto aj
bL:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 20
	gH = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(gH)))
	gI = *(*int32)(unsafe.Add(a, uint32(af)))
	nj = *(*float64)(unsafe.Add(a, uint32(af)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+8))
	a5 = gI
	cJ = gJ
	cK = gK
	eu = nj
	goto bM
y:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = cQ
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = cO
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = a8
	*(*float64)(unsafe.Add(a, uint32(ai)+12)) = b4
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 20
	cR = 0
	goto x
bN:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	a6 = gR
	goto bO
bP:
	gT = m.G0
	a7 = gT - 16
	m.G0 = a7
	nk = *(*float64)(unsafe.Add(a, uint32(a5+12)))
	m.StepsLeft = b - 1
	cL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cL
	gU = *(*int32)(unsafe.Add(a, _consts[46]))
	ag = cL
	ah = gU
	a8 = a7
	b4 = nk
	goto bQ
bR:
	m.StepsLeft = b - 1
	gW = Fn5521(m, ag, ah, 4, 20)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		cO = ag
		cP = ah
		cQ = 0
		goto y
	}
	p = gW
	goto bS
bT:
	*(*float64)(unsafe.Add(a, uint32(p+12))) = base.F64_abs(b4)
	a9 = base.B2i32(p == 0)
	goto bU
bV:
	if a9 != 0 {
		goto i
	}
	if p&3 != 0 {
		goto i
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if g0&8 != 0 {
		goto i
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn10463(m, p)
	a = m.M
	b = m.StepsLeft
	cN = 1
	g2 = m.G1
	if g2 == cN {
		cO = p
		cP = a9
		cQ = cN
		goto y
	}
	goto i
bY:
	m.G0 = a8 + 16
	cR = p
	goto x
ak:
	m.StepsLeft = b - 1
	hf = Fn4421(m, o)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		e = o
		f = Q
		g = 4
		goto a
	}
	aj = hf
	goto al
am:
	cS = 0
	hi = m.G1
	if hi == 2 {
		goto bZ
	}
	ak = aj
	cU = cS
b0:
	hp = m.G1
	if hp == 2 {
		goto b1
	}
	cV = cS
b2:
	hw = m.G1
	if hw == 0 {
		goto b3
	}
	am = cU
b4:
	hy = m.G1
	cW = 0
	if base.B2i32(hy == cW)|base.B2i32(cV == cW) != 0 {
		goto b5
	}
	cX = ak
b6:
	hB = m.G1
	if hB == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	hL = m.G1
	if hL == 1 {
		e = aj
		f = Q
		g = 5
		goto a
	}
	ba = cZ
	goto an
bZ:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 8
	hm = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(cT)))
	ho = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	ak = hn
	cU = ho
	goto b0
b8:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = 0
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = ak
	*(*int32)(unsafe.Add(a, uint32(cY)+4)) = am
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 8
	cZ = 0
	goto z
b1:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	cV = hv
	goto b2
b3:
	hx = m.G0
	al = hx - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	am = al
	goto b4
b5:
	m.StepsLeft = b - 1
	hz = Fn3889(m, 2, am)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto b8
	}
	cX = hz
	goto b6
b7:
	m.G0 = am + 16
	cZ = cX
	goto z
ao:
	m.StepsLeft = b
	return ba
aq:
	bc = 0
	hO = m.G1
	if hO == 2 {
		goto b9
	}
	i = D
	c0 = bc
	c1 = bc
ca:
	hW = m.G1
	if hW == 2 {
		goto cb
	}
	be = bc
cc:
	h3 = m.G1
	if h3 == 0 {
		goto cd
	}
	t = c0
	bf = c1
ce:
	h4 = m.G1
	if h4 == 0 {
		goto cf
	}
	bg = bf
cg:
	h7 = m.G1
	c5 = 0
	if base.B2i32(h7 == c5)|base.B2i32(be == c5) != 0 {
		goto ch
	}
	bh = bg
ci:
	ia = m.G1
	if ia == 0 {
		goto cj
	}
	an = i
	bi = t
ck:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(be == 1) != 0 {
		goto cl
	}
	c8 = an
cm:
	bj = c8
A:
	ih = m.G1
	if ih == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ir = m.G1
	if ir == 1 {
		e = D
		f = bb
		g = 6
		goto a
	}
	S = dd
	goto ar
b9:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 12
	hS = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = *(*int32)(unsafe.Add(a, uint32(bd)))
	hU = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	i = hT
	c0 = hV
	c1 = hU
	goto ca
C:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = dc
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = c9
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = da
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = db
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 12
	dd = 0
	goto B
cb:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 4
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	be = h2
	goto cc
cd:
	c2 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	t = c2
	bf = base.B2i32(c2&1 == 0)
	goto ce
cf:
	if bf == 0 {
		goto co
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	c3 = h6 & 32
	if c3 != 0 {
		bj = i
		goto A
	}
	c4 = c3
cp:
	bg = c4
	goto cg
co:
	h5 = base.B2i32(t < 0)
	if t < 0 {
		c4 = h5
		goto cp
	}
	bj = i
	goto A
ch:
	m.StepsLeft = b - 1
	h8 = Fn7388(m, t)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		c9 = i
		da = t
		db = bg
		dc = 0
		goto C
	}
	bh = h8
	goto ci
cj:
	if i == 0 {
		goto D
	}
	if i&3 != 0 {
		goto D
	}
	R = i + 4
j:
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	ic = *(*int32)(unsafe.Add(a, uint32(i+16)))
	an = ic
	bi = ib
	goto ck
D:
	switch i {
	case 0:
		R = 20116356
		goto j
	default:
	case 2:
		goto cq
	case 6:
		goto cr
	}
	if i&1 != 0 {
		goto cs
	}
	c6 = 20117852
ct:
	R = c6
	goto j
cr:
	R = 20116352
	goto j
cq:
	R = 20116348
	goto j
cs:
	c6 = 20116284
	goto ct
cl:
	m.StepsLeft = b - 1
	ie = Fn8535(m, bi, bh, an)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	ig = m.G1
	if ig == c7 {
		c9 = an
		da = bi
		db = bh
		dc = c7
		goto C
	}
	c8 = ie
	goto cm
cn:
	dd = bj
	goto B
as:
	de = 0
	it = m.G1
	if it == 2 {
		goto cu
	}
	n = D
cv:
	iA = m.G1
	if iA == 2 {
		goto cw
	}
	bl = de
cx:
	iH = m.G1
	if iH != 0 {
		goto cy
	}
	df = n & 1
cz:
	iI = m.G1
	if iI == 0 {
		goto cA
	}
cB:
	iK = m.G1
	dh = 0
	if base.B2i32(iK == dh)|base.B2i32(bl == dh) != 0 {
		goto cC
	}
	ao = n
cD:
	iN = m.G1
	if iN == 0 {
		goto cE
	}
	bp = ao
cF:
	iO = m.G1
	if iO == 0 {
		goto cG
	}
	E = bp
k:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(bl == 1) != 0 {
		goto cH
	}
	dk = E
cI:
	iS = m.G1
	if iS == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i3 = m.G1
	if i3 == 1 {
		e = D
		f = S
		g = 7
		goto a
	}
	ap = F
	goto at
cu:
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw - 4
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	n = iz
	goto cv
E:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = dm
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	dn = 4
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + dn
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = dl
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + dn
	F = 0
	goto c
cw:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bl = iG
	goto cx
cy:
	df = de
	goto cz
cA:
	if df == 0 {
		goto cK
	}
	bm = int32(uint32(n) >> 31)
cL:
	if bm != 0 {
		E = bm
		goto k
	}
	F = 1
	goto c
r:
	goto cB
cM:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bn&1 != 0 {
		goto cN
	}
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	bo = base.B2i32(iJ&32 == 0)
cO:
	if bo != 0 {
		E = bo
		goto k
	}
	F = 1
	goto c
cP:
	bm = base.B2i32(dg&8192 == 0)
	goto cL
cK:
	if n == 0 {
		goto r
	}
	if n&2 != 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(n)))
	switch dg&31 - 4 {
	case 0:
		bp = n
		goto cF
	default:
		goto r
	case 6:
		goto cP
	case 11:
		goto cM
	}
cN:
	bo = int32(uint32(bn) >> 31)
	goto cO
cC:
	m.StepsLeft = b - 1
	iL = Fn7299(m, n)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		dl = n
		dm = 0
		goto E
	}
	ao = iL
	goto cD
cE:
	if ao != 0 {
		E = ao
		goto k
	}
	F = 1
	goto c
cG:
	nl = *(*float64)(unsafe.Add(a, uint32(bp+12)))
	di = base.F64_lt(nl, float64(0))
	if di != 0 {
		E = di
		goto k
	}
	F = 1
	goto c
cH:
	m.StepsLeft = b - 1
	iQ = Fn7306(m, float64(3.141592653589793))
	a = m.M
	b = m.StepsLeft
	dj = 1
	iR = m.G1
	if iR == dj {
		dl = E
		dm = dj
		goto E
	}
	dk = iQ
	goto cI
cJ:
	F = dk
	goto c
au:
	do = 0
	i5 = m.G1
	if i5 == 2 {
		goto cQ
	}
	aq = ap
	dq = do
cR:
	jc = m.G1
	if jc == 2 {
		goto cS
	}
	dr = do
cT:
	jj = m.G1
	if jj == 0 {
		goto cU
	}
	as = dq
cV:
	jl = m.G1
	ds = 0
	if base.B2i32(jl == ds)|base.B2i32(dr == ds) != 0 {
		goto cW
	}
	dt = aq
cX:
	jo = m.G1
	if jo == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jy = m.G1
	if jy == 1 {
		e = ap
		f = S
		g = 8
		goto a
	}
	bq = dv
	goto av
cQ:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 8
	i9 = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(dp)))
	jb = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	aq = ja
	dq = jb
	goto cR
cZ:
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = 0
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 4
	ju = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aq
	*(*int32)(unsafe.Add(a, uint32(du)+4)) = as
	jv = m.G2
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = jx + 8
	dv = 0
	goto F
cS:
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf - 4
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	dr = ji
	goto cT
cU:
	jk = m.G0
	ar = jk - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	as = ar
	goto cV
cW:
	m.StepsLeft = b - 1
	jm = Fn3889(m, 2, as)
	a = m.M
	b = m.StepsLeft
	jn = m.G1
	if jn == 1 {
		goto cZ
	}
	dt = jm
	goto cX
cY:
	m.G0 = as + 16
	dv = dt
	goto F
aw:
	m.StepsLeft = b
	return bq
ay:
	jB = *(*int32)(unsafe.Add(a, uint32(d)))
	q = jB&31 - 4
	goto az
aA:
	switch q {
	case 0:
		bC = q
		goto aE
	default:
		J = d
		aB = q
		goto o
	case 6:
	case 10:
		bV = q
		goto aK
	case 11:
		bK = q
		goto aH
	}
	goto aB
aC:
	br = 0
	jE = m.G1
	if jE == 2 {
		goto c0
	}
	G = d
	dx = br
	bt = br
c1:
	jM = m.G1
	if jM == 2 {
		goto c2
	}
	bu = br
c3:
	jT = m.G1
	if jT != 0 {
		goto c4
	}
	at = base.B2i32(G&1 == 0)
c5:
	jU = m.G1
	if jU == 0 {
		goto c6
	}
	bw = G
	bx = at
c7:
	jV = m.G1
	dB = 0
	if base.B2i32(jV == dB)|base.B2i32(bu == dB) != 0 {
		goto c8
	}
	by = bw
c9:
	jY = m.G1
	if jY == 0 {
		goto da
	}
	H = by
	dC = bx
db:
	jZ = m.G1
	if jZ == 0 {
		goto dc
	}
	I = dC
	bz = bt
dd:
	j0 = m.G1
	if j0 == 0 {
		goto de
	}
df:
	j2 = m.G1
	if base.B2i32(j2 == 0)|base.B2i32(bu == 1) != 0 {
		goto dg
	}
	dE = I
dh:
	au = dE
s:
	j5 = m.G1
	if j5 == 0 {
		goto di
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kf = m.G1
	if kf == 1 {
		e = d
		f = q
		g = 9
		goto a
	}
	bB = av
	goto aD
c0:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 12
	jI = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	jK = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jL = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	G = jJ
	dx = jL
	bt = jK
	goto c1
G:
	j6 = m.G2
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = dI
	j8 = m.G2
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = ka + 4
	kb = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dF
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dG
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = dH
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 12
	av = 0
	goto l
c2:
	jN = m.G2
	jO = m.G2
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jP - 4
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	bu = jS
	goto c3
c4:
	at = dx
	goto c5
c6:
	if at != 0 {
		H = G
		dC = at
		goto db
	}
	dy = G >> 31
	bv = G>>1 ^ dy - dy
	dz = base.B2i32(1073741823 < uint32(bv))
	if dz != 0 {
		bw = bv
		bx = dz
		goto c7
	}
	dA = 1
	av = bv<<(uint(dA)%32) | dA
	goto l
c8:
	m.StepsLeft = b - 1
	jW = Fn4118(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		dF = bw
		dG = bx
		dH = bt
		dI = 0
		goto G
	}
	by = jW
	goto c9
da:
	av = by
	goto l
dc:
	I = 2
	bz = base.B2i32(H == 0)
	goto dd
de:
	if bz != 0 {
		au = I
		goto s
	}
	if H&2 != 0 {
		au = I
		goto s
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if j1&31 != 10 {
		au = I
		goto s
	}
	goto df
dg:
	m.StepsLeft = b - 1
	j3 = Fn4203(m, H)
	a = m.M
	b = m.StepsLeft
	dD = 1
	j4 = m.G1
	if j4 == dD {
		dF = H
		dG = I
		dH = bz
		dI = dD
		goto G
	}
	dE = j3
	goto dh
di:
	av = au
	goto l
aF:
	bD = 0
	ki = m.G1
	if ki == 2 {
		goto dj
	}
	bE = d
	dJ = bD
	dK = bD
	ev = float64(0)
dk:
	kq = m.G1
	if kq == 2 {
		goto dl
	}
	bF = bD
dm:
	kx = m.G1
	if kx == 0 {
		goto dn
	}
	ax = bE
	ay = dJ
	bH = dK
	b5 = ev
do:
	kA = m.G1
	dM = 0
	if base.B2i32(kA == dM)|base.B2i32(bF == dM) != 0 {
		goto dp
	}
	r = ax
dq:
	kD = m.G1
	if kD == 0 {
		goto dr
	}
	bI = ay
ds:
	kE = m.G1
	if kE == 0 {
		goto dt
	}
du:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(bF == 1) != 0 {
		goto dv
	}
m:
	kI = m.G1
	if kI == 0 {
		goto dw
	}
	base.Wasm_trap_unreachable()
	for {
	}
H:
	kS = m.G1
	if kS == 1 {
		e = d
		f = bC
		g = 10
		goto a
	}
	bJ = dR
	goto aG
dj:
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl - 20
	km = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(km)))
	kn = *(*int32)(unsafe.Add(a, uint32(aw)))
	nm = *(*float64)(unsafe.Add(a, uint32(aw)+12))
	ko = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	bE = kn
	dJ = ko
	dK = kp
	ev = nm
	goto dk
I:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = dQ
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = dP
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = bH
	*(*float64)(unsafe.Add(a, uint32(az)+12)) = b5
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 20
	dR = 0
	goto H
dl:
	kr = m.G2
	ks = m.G2
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = kt - 4
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	bF = kw
	goto dm
dn:
	ky = m.G0
	bG = ky - 16
	m.G0 = bG
	nn = *(*float64)(unsafe.Add(a, uint32(bE+12)))
	m.StepsLeft = b - 1
	dL = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dL
	kz = *(*int32)(unsafe.Add(a, _consts[46]))
	ax = dL
	ay = kz
	bH = bG
	b5 = nn
	goto do
dp:
	m.StepsLeft = b - 1
	kB = Fn5521(m, ax, ay, 4, 20)
	a = m.M
	b = m.StepsLeft
	kC = m.G1
	if kC == 1 {
		dO = ax
		dP = ay
		dQ = 0
		goto I
	}
	r = kB
	goto dq
dr:
	*(*float64)(unsafe.Add(a, uint32(r+12))) = base.F64_abs(b5)
	bI = base.B2i32(r == 0)
	goto ds
dt:
	if bI != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if kF&8 != 0 {
		goto m
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn10463(m, r)
	a = m.M
	b = m.StepsLeft
	dN = 1
	kH = m.G1
	if kH == dN {
		dO = r
		dP = bI
		dQ = dN
		goto I
	}
	goto m
dw:
	m.G0 = bH + 16
	dR = r
	goto H
aI:
	bL = 0
	kV = m.G1
	if kV == 2 {
		goto dx
	}
	j = d
	dS = bL
	dT = bL
dy:
	k3 = m.G1
	if k3 == 2 {
		goto dz
	}
	bN = bL
dA:
	la = m.G1
	if la == 0 {
		goto dB
	}
	u = dS
	bO = dT
dC:
	lb = m.G1
	if lb == 0 {
		goto dD
	}
	bP = bO
dE:
	le = m.G1
	dX = 0
	if base.B2i32(le == dX)|base.B2i32(bN == dX) != 0 {
		goto dF
	}
	bQ = bP
dG:
	lh = m.G1
	if lh == 0 {
		goto dH
	}
	aA = j
	bR = u
dI:
	lk = m.G1
	if base.B2i32(lk == 0)|base.B2i32(bN == 1) != 0 {
		goto dJ
	}
	d0 = aA
dK:
	bS = d0
J:
	ln = m.G1
	if ln == 0 {
		goto dL
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lx = m.G1
	if lx == 1 {
		e = d
		f = bK
		g = 11
		goto a
	}
	bU = d5
	goto aJ
dx:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 12
	kZ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	k2 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	j = k0
	dS = k2
	dT = k1
	goto dy
L:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = d4
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = d1
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = d2
	*(*int32)(unsafe.Add(a, uint32(bT)+8)) = d3
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 12
	d5 = 0
	goto K
dz:
	k4 = m.G2
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k4))) = k6 - 4
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	bN = k9
	goto dA
dB:
	dU = *(*int32)(unsafe.Add(a, uint32(j+12)))
	u = dU
	bO = base.B2i32(dU&1 == 0)
	goto dC
dD:
	if bO == 0 {
		goto dM
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	dV = ld & 32
	if dV != 0 {
		bS = j
		goto J
	}
	dW = dV
dN:
	bP = dW
	goto dE
dM:
	lc = base.B2i32(u < 0)
	if u < 0 {
		dW = lc
		goto dN
	}
	bS = j
	goto J
dF:
	m.StepsLeft = b - 1
	lf = Fn7388(m, u)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		d1 = j
		d2 = u
		d3 = bP
		d4 = 0
		goto L
	}
	bQ = lf
	goto dG
dH:
	if j == 0 {
		goto M
	}
	if j&3 != 0 {
		goto M
	}
	T = j + 4
n:
	li = *(*int32)(unsafe.Add(a, uint32(T)))
	lj = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aA = lj
	bR = li
	goto dI
M:
	switch j {
	case 0:
		T = 20116356
		goto n
	default:
	case 2:
		goto dO
	case 6:
		goto dP
	}
	if j&1 != 0 {
		goto dQ
	}
	dY = 20117852
dR:
	T = dY
	goto n
dP:
	T = 20116352
	goto n
dO:
	T = 20116348
	goto n
dQ:
	dY = 20116284
	goto dR
dJ:
	m.StepsLeft = b - 1
	ll = Fn8535(m, bR, bQ, aA)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	lm = m.G1
	if lm == dZ {
		d1 = aA
		d2 = bR
		d3 = bQ
		d4 = dZ
		goto L
	}
	d0 = ll
	goto dK
dL:
	d5 = bS
	goto K
aL:
	m.StepsLeft = b - 1
	lA = Fn4410(m, d)
	a = m.M
	b = m.StepsLeft
	lB = m.G1
	if lB == 1 {
		e = d
		f = bV
		g = 12
		goto a
	}
	bW = lA
	goto aM
aN:
	lE = *(*int32)(unsafe.Add(a, _consts[44]))
	aC = lE
	goto aO
aP:
	d6 = 0
	m.StepsLeft = b - 1
	lG = Fn10737(m, J, aC, d6, d6)
	a = m.M
	b = m.StepsLeft
	lH = m.G1
	if lH == 1 {
		e = J
		f = aC
		g = 13
		goto a
	}
	d7 = lG
	goto aQ
aR:
	d8 = 0
	lJ = m.G1
	if lJ == 2 {
		goto dS
	}
	k = v
	ea = d8
dT:
	lQ = m.G1
	if lQ == 2 {
		goto dU
	}
	K = d8
dV:
	lX = m.G1
	if lX != 0 {
		goto dW
	}
	bX = k & 1
dX:
	lY = m.G1
	if bX|lY == 0 {
		goto dY
	}
	bY = bX
dZ:
	l1 = m.G1
	ee = 0
	if base.B2i32(l1 == ee)|base.B2i32(K == ee) != 0 {
		goto d0
	}
	bZ = k
d1:
	l4 = m.G1
	if l4 == 0 {
		goto d2
	}
	s = bZ
	ef = bY
d3:
	l5 = m.G1
	if l5 == 0 {
		goto d4
	}
	L = ef
d5:
	l7 = m.G1
	if l7 == 0 {
		goto d6
	}
d7:
	l8 = m.G1
	if base.B2i32(l8 == 0)|base.B2i32(K == 1) != 0 {
		goto d8
	}
	b0 = s
d9:
	mb = m.G1
	if mb == 0 {
		goto ea
	}
	aD = b0
eb:
	mc = m.G1
	if base.B2i32(mc == 0)|base.B2i32(K == 2) != 0 {
		goto ec
	}
	b1 = aD
ed:
	mf = m.G1
	if mf == 0 {
		goto ee
	}
	aE = b1
ef:
	mg = m.G1
	if mg == 0 {
		goto eg
	}
	aF = aE
	aG = L
eh:
	mj = m.G1
	if base.B2i32(mj == 0)|base.B2i32(K == 3) != 0 {
		goto ei
	}
	b2 = aF
ej:
	mm = m.G1
	if mm == 0 {
		goto ek
	}
	N = b2
	aH = aG
t:
	mn = m.G1
	if mn == 0 {
		goto el
	}
	b3 = aH
em:
	mp = m.G1
	if base.B2i32(mp == 0)|base.B2i32(K == 4) != 0 {
		goto en
	}
	ei = N
eo:
	ms = m.G1
	if ms == 0 {
		goto ep
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	mC = m.G1
	if mC == 1 {
		e = v
		f = w
		g = 14
		goto a
	}
	aI = O
	goto aS
dS:
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM - 8
	lN = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(lN)))
	lO = *(*int32)(unsafe.Add(a, uint32(d9)))
	lP = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	k = lO
	ea = lP
	goto dT
e:
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mu))) = W
	mv = m.G2
	mw = m.G2
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mx + 4
	my = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(my)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = U
	*(*int32)(unsafe.Add(a, uint32(ej)+4)) = V
	mz = m.G2
	mA = m.G2
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mB + 8
	O = 0
	goto d
dU:
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT - 4
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	K = lW
	goto dV
dW:
	bX = ea
	goto dX
dY:
	lZ = base.B2i32(k == 0)
	if k == 0 {
		N = k
		aH = lZ
		goto t
	}
	eb = k & 2
	if eb != 0 {
		N = k
		aH = eb
		goto t
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	ed = base.B2i32(ec&31 != 10)
	if ec&31 != 10 {
		s = k
		ef = ed
		goto d3
	}
	bY = ed
	goto dZ
d0:
	m.StepsLeft = b - 1
	l2 = Fn4420(m, k)
	a = m.M
	b = m.StepsLeft
	l3 = m.G1
	if l3 == 1 {
		U = k
		V = bY
		W = 0
		goto e
	}
	bZ = l2
	goto d1
d2:
	O = bZ
	goto d
d4:
	l6 = *(*int32)(unsafe.Add(a, uint32(s)))
	L = l6&31 - 4
	goto d5
d6:
	switch L {
	case 0:
	default:
		N = s
		aH = L
		goto t
	case 10:
		aE = s
		goto ef
	case 11:
		aD = s
		goto eb
	}
	goto d7
d8:
	m.StepsLeft = b - 1
	l9 = Fn4421(m, s)
	a = m.M
	b = m.StepsLeft
	eg = 1
	ma = m.G1
	if ma == eg {
		U = s
		V = L
		W = eg
		goto e
	}
	b0 = l9
	goto d9
ea:
	O = b0
	goto d
ec:
	m.StepsLeft = b - 1
	md = Fn4420(m, aD)
	a = m.M
	b = m.StepsLeft
	me = m.G1
	if me == 1 {
		U = aD
		V = L
		W = 2
		goto e
	}
	b1 = md
	goto ed
ee:
	O = b1
	goto d
eg:
	mh = *(*int32)(unsafe.Add(a, uint32(aE+16)))
	mi = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aF = mi
	aG = mh
	goto eh
ei:
	m.StepsLeft = b - 1
	mk = Fn7235(m, aG, aF)
	a = m.M
	b = m.StepsLeft
	ml = m.G1
	if ml == 1 {
		U = aF
		V = aG
		W = 3
		goto e
	}
	b2 = mk
	goto ej
ek:
	O = b2
	goto d
el:
	mo = *(*int32)(unsafe.Add(a, _consts[45]))
	b3 = mo
	goto em
en:
	eh = 0
	m.StepsLeft = b - 1
	mq = Fn10737(m, N, b3, eh, eh)
	a = m.M
	b = m.StepsLeft
	mr = m.G1
	if mr == 1 {
		U = N
		V = b3
		W = 4
		goto e
	}
	ei = mq
	goto eo
ep:
	O = ei
	goto d
aT:
	ek = 0
	mE = m.G1
	if mE == 2 {
		goto eq
	}
	aJ = aI
	em = ek
er:
	mL = m.G1
	if mL == 2 {
		goto es
	}
	en = ek
et:
	mS = m.G1
	if mS == 0 {
		goto eu
	}
	aL = em
ev:
	mU = m.G1
	eo = 0
	if base.B2i32(mU == eo)|base.B2i32(en == eo) != 0 {
		goto ew
	}
	ep = aJ
ex:
	mX = m.G1
	if mX == 0 {
		goto ey
	}
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m7 = m.G1
	if m7 == 1 {
		e = aI
		f = w
		g = 15
		goto a
	}
	es = er
	goto aU
eq:
	mF = m.G2
	mG = m.G2
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = mH - 8
	mI = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(mI)))
	mJ = *(*int32)(unsafe.Add(a, uint32(el)))
	mK = *(*int32)(unsafe.Add(a, uint32(el)+4))
	aJ = mJ
	em = mK
	goto er
ez:
	mY = m.G2
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = 0
	m0 = m.G2
	m1 = m.G2
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	*(*int32)(unsafe.Add(a, uint32(m0))) = m2 + 4
	m3 = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(m3)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aJ
	*(*int32)(unsafe.Add(a, uint32(eq)+4)) = aL
	m4 = m.G2
	m5 = m.G2
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = m6 + 8
	er = 0
	goto N
es:
	mM = m.G2
	mN = m.G2
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mO - 4
	mP = m.G2
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	en = mR
	goto et
eu:
	mT = m.G0
	aK = mT - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK))) = w
	aL = aK
	goto ev
ew:
	m.StepsLeft = b - 1
	mV = Fn3889(m, 2, aL)
	a = m.M
	b = m.StepsLeft
	mW = m.G1
	if mW == 1 {
		goto ez
	}
	ep = mV
	goto ex
ey:
	m.G0 = aL + 16
	er = ep
	goto N
aV:
	m.StepsLeft = b
	return es
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bq, br, bs, bt, bu, d, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, f, Z, H, am, aO, an, o, k, g, h, i, bG, bH, bI int32
	var bJ, bK, bL, bM, n, bN, bO, aP, ao, aQ, bP, bQ, aa, bR, bS, ap int32
	var aR, bT, aS, bU, bV, ab, bW, aT, bX, aU, aq, aV, bY, bZ, aW, ac int32
	var ad, ae, b0, aX, b1, b2, ar, b3, c, I, aY, J, b4, p, b5, b6 int32
	var aZ, a0, as, K, q, b7, L, a1, at, au, av, b8, a2, b9, ca, a3 int32
	var af, cb, a4, cc, r, N, a5, ag, aw, s, ax, t, cd, a6, ce, cf int32
	var cg, ch, ci, cj, ck, a7, cl, cm, cn, co, cp, cq, cr, a8, cs, ct int32
	var ah, cu, a9, ba, cv, cw, bb, cx, cy, cz, cA, cB, cC, bc, cD, cE int32
	var cF, cG, cH, bd, cI, ai, cJ, be, O, aj, l, bf, P, cK, bg, cL int32
	var cM, bh, cN, ak, cO, bi, cP, cQ, cR, cS, cT, u, cU, cV, cW, cX int32
	var cY, cZ, ay, az, aA, aB, Q, bj, c0, c1, c2, c3, c4, c5, c6, bk int32
	var c7, c8, aC, bl, aD, c9, bm, bn, da, db, bo, dc, dd, de, df, dg int32
	var dh, di, v, dj, dk, dl, bp, dm, aE, dn, R, S, T, U, V, W int32
	var X, Y, do, dp, dq, aF, aG, aH, aI, aJ, aK, aL, aM, dr, ds, aN int32
	var dt, du, dv, al, dw, w, x, y, z, A, B, C, D, E, F, G int32
	var dx, dy, dz, dA, dB, dC, e, dD, dE, dF int32
	j = 0
	bq = m.G1
	if bq == 2 {
		goto g
	}
	f = l0
	Z = l1
	H = l2
	am = j
	aO = j
	an = j
	o = j
	k = j
	g = j
	h = j
	i = j
h:
	bG = m.G1
	if bG == 2 {
		goto i
	}
	n = j
j:
	bN = m.G1
	if bN == 0 {
		goto k
	}
	aa = aO
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	ac = am
	ad = aa
	ae = an
n:
	b0 = m.G1
	aX = 0
	if base.B2i32(b0 == aX)|base.B2i32(n == aX) != 0 {
		goto o
	}
	ar = H
p:
	b3 = m.G1
	if b3 == 0 {
		al = ar
		goto b
	}
	c = ar
	I = ac
	aY = ad
	J = ae
q:
	b4 = m.G1
	if b4 != 0 {
		goto r
	}
	p = base.B2i32(c == 0)
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	as = I
	K = p
	q = o
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	au = as
	av = J
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	a3 = au
	af = av
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
	ag = a3
	aw = K
	s = af
	ax = q
	t = k
C:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ai = h
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	be = ag
	O = g
	aj = i
G:
	l = be
	bf = aw
	P = ax
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = m.G1
	if cK == 0 {
		goto I
	}
	ak = bf
J:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
	aE = ak
L:
	dn = m.G1
	if dn == 0 {
		goto M
	}
	R = l
	S = aE
	T = s
	U = P
	V = t
	W = O
	X = ai
	Y = aj
c:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	aF = R
	aG = S
	aH = T
	aI = U
	aJ = V
	aK = W
	aL = X
	aM = Y
d:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	aN = f
R:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(n == 5) != 0 {
		goto S
	}
T:
	dv = m.G1
	if dv == 0 {
		goto U
	}
	al = c
b:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 44
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bv
	Z = bF
	H = bw
	am = bx
	aO = by
	an = bz
	o = bA
	k = bB
	g = bC
	h = bE
	i = bD
	goto h
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = G
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 44
	m.StepsLeft = b
	return 0
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	n = bM
	goto j
k:
	bO = m.G0
	aP = 16
	ao = bO - aP
	m.G0 = ao
	m.StepsLeft = b - 1
	aQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn10684(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ao + aP
	aa = base.B2i32(bQ != 0)
	goto l
m:
	if aa != 0 {
		c = H
		I = am
		aY = aa
		J = an
		goto q
	}
	bS = m.G0
	ap = bS - 16
	m.G0 = ap
	m.StepsLeft = b - 1
	aR = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aR
	bT = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	aS = Fn10708(m, bT)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		goto W
	}
	ab = 0
X:
	m.G0 = ap + 16
	if ab&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bW = Fn9868(m, ab)
	a = m.M
	b = m.StepsLeft
	aT = bW
Z:
	bX = m.G0
	aU = 16
	aq = bX - aU
	m.G0 = aq
	m.StepsLeft = b - 1
	aV = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	bZ = Fn10683(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + aU
	if 0 < f {
		goto aa
	}
	aW = 2385
ab:
	ac = aT
	ad = aW
	ae = bZ
	goto n
W:
	bU = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	ab = bV
	goto X
Y:
	aT = ab<<8 | 14
	goto Z
aa:
	aW = 2384
	goto ab
o:
	m.StepsLeft = b - 1
	b1 = Fn4793(m, H, ac, f, Z, ad, ae)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		w = f
		x = H
		y = ac
		z = ad
		A = ae
		B = o
		C = k
		D = g
		E = h
		F = i
		G = 0
		goto a
	}
	ar = b1
	goto p
r:
	p = aY
	goto s
t:
	if p != 0 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	if c&3 != 0 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&31 != 12 {
		R = I
		S = p
		T = J
		U = o
		V = k
		W = g
		X = h
		Y = i
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	as = a0
	K = a0
	q = aZ
	goto u
v:
	L = as
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = base.B2i32(L == 19358068)
	if L == 19358068 {
		a3 = L
		af = a1
		goto A
	}
	at = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if at != 0 {
		L = at
		goto ac
	}
	au = at
	av = a1
	goto w
x:
	m.StepsLeft = b - 1
	Fn4999(m, K, 19358068)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	b9 = m.G1
	if b9 == a2 {
		w = f
		x = c
		y = au
		z = K
		A = av
		B = q
		C = k
		D = g
		E = h
		F = i
		G = a2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a4 = c + 20
	if q&1 == 0 {
		goto ad
	}
	r = a4
ae:
	if r == 0 {
		aF = r
		aG = K
		aH = af
		aI = q
		aJ = k
		aK = g
		aL = h
		aM = i
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	a5 = base.B2i32(N == 10)
	if N == 10 {
		aF = r
		aG = a5
		aH = af
		aI = q
		aJ = N
		aK = g
		aL = h
		aM = i
		goto d
	}
	ag = r
	aw = a5
	s = N + 12
	ax = 0
	t = N
	goto C
ad:
	cc = *(*int32)(unsafe.Add(a, uint32(a4)))
	r = cc
	goto ae
D:
	a6 = 0
	ce = m.G1
	if ce == 2 {
		goto af
	}
	a7 = a6
ag:
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	a8 = a6
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	ah = a7
ak:
	cu = m.G1
	a9 = 0
	if base.B2i32(cu == a9)|base.B2i32(a8 == a9) != 0 {
		goto al
	}
	bb = ah
am:
	cx = m.G1
	if cx == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cI = m.G1
	if cI == 1 {
		w = f
		x = c
		y = ag
		z = aw
		A = s
		B = ax
		C = t
		D = g
		E = h
		F = i
		G = 2
		goto a
	}
	ai = bd
	goto E
af:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	a7 = ck
	goto ag
ao:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ba
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + bc
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = ah
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + bc
	bd = 0
	goto e
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a8 = cr
	goto ai
aj:
	ct = *(*int32)(unsafe.Add(a, _consts[47]))
	ah = ct
	goto ak
al:
	ba = 0
	m.StepsLeft = b - 1
	cv = Fn7968(m, ah, ba)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ao
	}
	bb = cv
	goto am
an:
	bd = bb
	goto e
F:
	be = 0
	O = ag + 4
	aj = t + 20
	goto G
I:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if bg&8192 == 0 {
		goto ap
	}
	if uint32(int32(uint32(bg)>>15)&127) <= uint32(l) {
		al = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	bh = s
aq:
	cN = *(*int32)(unsafe.Add(a, uint32(bh+P)))
	ak = cN
	goto J
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	if cL <= l {
		al = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = l
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	bh = cM
	goto aq
K:
	bi = 0
	cP = m.G1
	if cP == 2 {
		goto ar
	}
	ay = ak
	az = 3169
	aA = f
	aB = Z
	Q = ai
	bj = bi
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	bk = bi
au:
	c7 = m.G1
	if c7 == 0 {
		goto av
	}
	aD = bj
aw:
	c9 = m.G1
	bm = 0
	if base.B2i32(c9 == bm)|base.B2i32(bk == bm) != 0 {
		goto ax
	}
	bo = Q
ay:
	dc = m.G1
	if dc == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dm = m.G1
	if dm == 1 {
		w = f
		x = c
		y = l
		z = ak
		A = s
		B = P
		C = t
		D = O
		E = ai
		F = aj
		G = 3
		goto a
	}
	aE = bp
	goto L
ar:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(u)))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+20))
	ay = cU
	az = cV
	aA = cW
	aB = cX
	Q = cY
	bj = cZ
	goto as
aA:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bn
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aD
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bp = 0
	goto f
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	bk = c6
	goto au
av:
	c8 = m.G0
	aC = c8 - 16
	m.G0 = aC
	if Q != 2 {
		goto aB
	}
aC:
	aD = aC
	goto aw
aB:
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl+80))) = Q
	goto aC
ax:
	bn = 0
	m.StepsLeft = b - 1
	da = Fn10770(m, ay, az, aA, aB, bn)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aA
	}
	bo = da
	goto ay
az:
	m.G0 = aD + 16
	bp = bo
	goto f
M:
	l = l + 1
	bf = aE
	P = P + 4
	goto H
N:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16845638)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		w = f
		x = c
		y = R
		z = S
		A = T
		B = U
		C = V
		D = W
		E = X
		F = Y
		G = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ds = *(*int32)(unsafe.Add(a, _consts[21]))
	aN = ds
	goto R
S:
	m.StepsLeft = b - 1
	Fn4959(m, aN, 16845606, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		w = aN
		x = c
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = aK
		E = aL
		F = aM
		G = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b
	return al
}
func Fn5204(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bO, bP, bQ, bR, bS, x, bT, bU, bV, bW, c, j, aT, aU, bX int32
	var bY, bZ, b0, b1, b2, b3, d, b4, b5, y, z, b6, b7, b8, X, b9 int32
	var aV, A, e, aW, Y, Z, aX, aY, ca, cb, cc, aa, cd, ab, ac, ce int32
	var cf, ad, cg, aZ, B, C, ch, ae, ci, a0, p, D, cj, ck, af, cl int32
	var a1, cm, E, ag, a2, ah, a3, cn, ai, a4, a5, aj, co, q, l, cp int32
	var a6, a7, ak, cq, a8, al, cr, cs, ct, cu, cv, am, cw, cx, cy, F int32
	var a9, ba, cz, cA, cB, cC, cD, cE, cF, bb, cG, cH, an, ao, ap, cI int32
	var bc, cJ, cK, bd, cL, cM, cN, cO, cP, cQ, cR, aq, cS, cT, cU, be int32
	var cV, ar, cW, bf, G, cX, H, cY, cZ, c0, c1, c2, r, c3, c4, c5 int32
	var c6, c7, s, n, bg, bh, as, c8, c9, da, db, dc, dd, de, I, df int32
	var dg, bi, dh, di, at, k, dj, J, dk, bj, dl, dm, K, dn, do, L int32
	var dp, dq, bk, dr, au, ds, dt, du, av, aw, ax, dv, bl, dw, dx, dy int32
	var ay, az, aA, aB, aC, dz, dA, dB, dC, dD, dE, t, dF, dG, dH, bm int32
	var dI, aD, dJ, o, dK, dL, dM, dN, dO, bn, dP, dQ, bo, bp, dR, dS int32
	var dT, dU, dV, dW, dX, bq, dY, dZ, aE, N, d0, d1, br, bs, bt, O int32
	var aF, bu, bv, d2, aG, bw, d3, bx, aH, aI, d4, by, bz, d5, d6, P int32
	var d7, d8, d9, ea, eb, ec, ed, bA, ee, ef, eg, bB, eh, Q, ei, bC int32
	var R, ej, aJ, aK, ek, el, em, S, en, eo, ep, aL, eq, er, T, es int32
	var et, eu, bD, aM, ev, ew, U, ex, ey, ez, u, v, eA, bE, eB, eC int32
	var eD, eE, eF, aN, eG, eH, eI, w, aO, bF, eJ, eK, eL, eM, eN, eO int32
	var eP, aP, eQ, eR, V, bG, eS, bH, bI, eT, eU, eV, eW, aQ, eX, bJ int32
	var eY, eZ, bK, bL, e0, e1, e2, e3, e4, e5, aR, e6, e7, e8, e9, fa int32
	var bM, bN, fb, fc, aS, fd, fe, ff, f, g, h, fg, fh, fi, fj, fk int32
	var fl, W, fm, fn, fo int32
	_ = dw
	i = 0
	bO = m.G1
	if bO == 2 {
		goto n
	}
	c = l0
	j = l1
	aT = i
	aU = i
o:
	bX = m.G1
	if bX == 2 {
		goto p
	}
	d = i
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	A = aT
	e = aU
	aW = i
	Y = i
	Z = i
	aX = i
	aY = i
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	l = A
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	ak = l
w:
	cq = m.G1
	a8 = 0
	if base.B2i32(cq == a8)|base.B2i32(d == a8) != 0 {
		goto x
	}
	ar = ak
y:
	cW = m.G1
	if cW == 0 {
		goto z
	}
	G = ar
A:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 1) != 0 {
		goto B
	}
C:
	aD = G
D:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	Q = aD
F:
	ei = m.G1
	if Q != 0 {
		goto G
	}
	bC = 1
H:
	if bC == 0 {
		goto I
	}
	aK = Q
J:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	S = aK
L:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	aL = S
P:
	eq = m.G1
	if eq == 0 {
		goto Q
	}
	T = c
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
T:
	eu = m.G1
	if eu == 0 {
		goto U
	}
	bD = T
	aM = aL
V:
	ev = m.G1
	if ev == 0 {
		goto W
	}
	U = bD
X:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	u = U
	v = aM
d:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
ac:
	fa = m.G1
	if fa == 0 {
		goto ad
	}
	bM = u
	bN = v
ae:
	fb = m.G1
	if fb == 0 {
		goto af
	}
	aS = bM
ag:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
ai:
	ff = m.G1
	if ff == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = bT
	j = bU
	aT = bV
	aU = bW
	goto o
a:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = h
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(W))) = f
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = e
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 16
	m.StepsLeft = b
	return 0
p:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	d = b3
	goto q
r:
	b5 = m.G0
	y = b5 - 32
	m.G0 = y
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = z
	b6 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = X
	b9 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	aV = b9 + 28
	A = X
	e = y
	aW = base.B2i32(aV == 0)
	Y = b7
	Z = aV
	aX = b6
	aY = b8
	goto s
t:
	if aW != 0 {
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A)))
	cc = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if Z == cb+cc<<2 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cd&2 == 0 {
		goto ak
	}
	aZ = aa
al:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(aZ-8)))
	if C == B {
		p = B
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(C)))
	switch int32(uint32(ch)>>12)&31 - 2 {
	case 0:
		goto am
	default:
		p = B
	case 4:
		goto an
	}
b:
	D = p
ao:
	if D == 0 {
		goto e
	}
	cj = *(*int32)(unsafe.Add(a, uint32(D+8)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+32)))
	if ck != 0 {
		aL = D
		goto P
	}
e:
	af = Y + 28
	if af == 0 {
		goto h
	}
	if aY+aX<<2 == af {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y+40)))
	if cl != c {
		bD = c
		aM = af
		goto V
	}
h:
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = a1
	cm = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	E = 0
	ag = *(*int32)(unsafe.Add(a, uint32(cm+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = a2 & 2147418113
	if ah == 858980353 {
		q = E
		goto c
	}
	if ah == 1145307137 {
		q = E
		goto c
	}
	if a2&2 == 0 {
		goto ap
	}
	a5 = ag
	aj = ah
aq:
	if aj == 858980353 {
		q = E
		goto c
	}
	if aj == 1145307137 {
		q = E
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	q = co
c:
	l = base.B2i32(q == 0)
	goto u
ak:
	ab = aa
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab-8)))
	if ac != 0 {
		goto as
	}
at:
	cf = *(*int32)(unsafe.Add(a, uint32(ab-4)))
	ad = cf & -4
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if cg&2 == 0 {
		ab = ad
		goto ar
	}
	aZ = ad
	goto al
as:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ce&126976 == 24576 {
		p = ac
		goto b
	}
	goto at
am:
	ae = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if ae == 0 {
		p = B
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ci&126976 == 24576 {
		goto au
	}
	a0 = 0
av:
	p = a0
	goto b
an:
	D = C
	goto ao
au:
	a0 = ae
	goto av
ap:
	a3 = ag
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a3-4)))
	ai = cn & -4
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if a4&2 == 0 {
		a3 = ai
		goto aw
	}
	a5 = ai
	aj = a4 & 2147418113
	goto aq
v:
	if l != 0 {
		aD = l
		goto D
	}
	if j == 0 {
		u = c
		v = l
		goto d
	}
	if j&3 != 0 {
		u = c
		v = l
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	a7 = base.B2i32(a6&31 != 3)
	if a6&31 != 3 {
		u = c
		v = a7
		goto d
	}
	ak = a7
	goto w
x:
	al = 0
	cr = m.G1
	if cr == 2 {
		goto ax
	}
	F = j
	a9 = al
	ba = al
ay:
	cz = m.G1
	if cz == 2 {
		goto az
	}
	bb = al
aA:
	cG = m.G1
	if cG == 0 {
		goto aB
	}
	ao = a9
	ap = ba
aC:
	cI = m.G1
	bc = 0
	if base.B2i32(cI == bc)|base.B2i32(bb == bc) != 0 {
		goto aD
	}
	bd = F
aE:
	cL = m.G1
	if cL == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cV = m.G1
	if cV == 1 {
		f = c
		g = ak
		h = 0
		goto a
	}
	ar = be
	goto y
ax:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(am)))
	cx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(am)+8))
	F = cw
	a9 = cy
	ba = cx
	goto ay
aG:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	be = 0
	goto i
az:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	bb = cF
	goto aA
aB:
	cH = m.G0
	an = cH - 16
	m.G0 = an
	ao = an + 15
	ap = an
	goto aC
aD:
	m.StepsLeft = b - 1
	cJ = Fn10462(m, F, ao, 4851)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aG
	}
	bd = cJ
	goto aE
aF:
	m.G0 = ap + 16
	be = bd
	goto i
z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 16981691
	if ar&-3 != 0 {
		goto aH
	}
	bf = 16783751
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bf
	G = e + 16
	goto A
aH:
	bf = 17014558
	goto aI
B:
	H = 0
	cY = m.G1
	if cY == 2 {
		goto aJ
	}
	s = 16955047
	n = G
	bg = H
	bh = H
	as = H
aK:
	c8 = m.G1
	if c8 == 2 {
		goto aL
	}
	I = H
aM:
	df = m.G1
	if df == 0 {
		goto aN
	}
	at = bg
	k = bh
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	J = at
aQ:
	dk = m.G1
	bj = 0
	if base.B2i32(dk == bj)|base.B2i32(I == bj) != 0 {
		goto aR
	}
	K = J
aS:
	dn = m.G1
	if dn == 0 {
		goto aT
	}
	L = as
aU:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(I == 1) != 0 {
		goto aV
	}
	au = n
aW:
	ds = m.G1
	if ds == 0 {
		goto aX
	}
	av = s
	aw = au
	ax = K
aY:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(I == 2) != 0 {
		goto aZ
	}
j:
	dy = m.G1
	if dy == 0 {
		goto a0
	}
k:
	bm = 1
	dI = m.G1
	if dI == bm {
		f = c
		g = G
		h = bm
		goto a
	}
	goto C
aJ:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = c3
	n = c7
	bg = c4
	bh = c5
	as = c6
	goto aK
f:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aC
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ay
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aB
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	goto k
aL:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	I = de
	goto aM
aN:
	dg = m.G0
	bi = dg - 16
	m.G0 = bi
	m.StepsLeft = b - 1
	dh = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	at = base.B2i32(di == 2)
	k = bi
	goto aO
aP:
	if at != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = n
	J = k + 8
	goto aQ
aR:
	m.StepsLeft = b - 1
	dl = Fn11001(m, J)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ay = s
		az = n
		aA = J
		aB = as
		aC = 0
		goto f
	}
	K = dl
	goto aS
aT:
	do = *(*int32)(unsafe.Add(a, uint32(k)+8))
	L = do
	goto aU
aV:
	m.StepsLeft = b - 1
	dq = Fn4967(m, 0, K, L, s, n)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dr = m.G1
	if dr == bk {
		ay = s
		az = n
		aA = K
		aB = L
		aC = bk
		goto f
	}
	au = dq
	goto aW
aX:
	dt = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	du = *(*int32)(unsafe.Add(a, _consts[42]))
	av = dt
	aw = du
	ax = k + 12
	goto aY
aZ:
	bl = 1
	m.StepsLeft = b - 1
	dw = Fn10856(m, av, aw, bl, ax)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == bl {
		ay = av
		az = aw
		aA = ax
		aB = L
		aC = 2
		goto f
	}
	goto j
a0:
	m.G0 = k + 16
	goto k
E:
	o = 0
	dK = m.G1
	if dK == 2 {
		goto a1
	}
	bo = o
	bp = o
a2:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	bq = o
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	bt = o
	O = bo
	aF = bp
	bu = o
	bv = o
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	aI = O
a8:
	d4 = m.G1
	by = 0
	if base.B2i32(d4 == by)|base.B2i32(bq == by) != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	P = aI
g:
	d7 = m.G1
	if d7 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eh = m.G1
	if eh == 1 {
		f = c
		g = aD
		h = 2
		goto a
	}
	Q = bB
	goto F
a1:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(bn)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = dQ
	bp = dP
	goto a2
bd:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bz
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aF
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aI
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bB = 0
	goto l
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bq = dX
	goto a4
a5:
	dZ = m.G0
	aE = dZ - 16
	m.G0 = aE
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = N
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	d1 = *(*int32)(unsafe.Add(a, uint32(N+4)))
	br = d0 + d1<<2
	bs = *(*int32)(unsafe.Add(a, uint32(N+8)))
	bt = bs
	O = 0
	aF = aE
	bu = br
	bv = base.B2i32(uint32(br) <= uint32(bs))
	goto a6
a7:
	if bv != 0 {
		P = O
		goto g
	}
	aG = bt
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if d3&128 == 0 {
		goto bf
	}
	bx = aG + 28
	if uint32(bx) < uint32(bu) {
		aG = bx
		goto be
	}
	P = O
	goto g
bf:
	m.StepsLeft = b - 1
	aH = Fn10711(m, bw)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		P = aH
		goto g
	}
	aI = aH
	goto a8
a9:
	bz = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16883234, bz)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto bd
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	m.G0 = aF + 16
	bB = P
	goto l
G:
	bC = ei
	goto H
I:
	R = Q
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(R)+2)))
	if ej&128 != 0 {
		bM = c
		bN = R
		goto ae
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if aJ != 0 {
		R = aJ
		goto bg
	}
	aK = aJ
	goto J
K:
	m.StepsLeft = b - 1
	el = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		f = c
		g = aK
		h = 3
		goto a
	}
	S = el
	goto L
M:
	m.StepsLeft = b - 1
	Fn5216(m, S, j)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = c
		g = S
		h = 4
		goto a
	}
	goto N
O:
	m.G0 = e + 32
	m.StepsLeft = b
	return c
Q:
	er = *(*int32)(unsafe.Add(a, _consts[37]))
	T = er
	goto R
S:
	m.StepsLeft = b - 1
	Fn4959(m, T, 16810907, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = T
		g = aL
		h = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	ew = *(*int32)(unsafe.Add(a, _consts[37]))
	U = ew
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4959(m, U, 16864048, 0)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		f = U
		g = aM
		h = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bE = 0
	eB = m.G1
	if eB == 2 {
		goto bh
	}
	w = j
	aO = 3
	bF = bE
bi:
	eJ = m.G1
	if eJ == 2 {
		goto bj
	}
	aP = bE
bk:
	eQ = m.G1
	eR = m.G1
	if eR != 0 {
		goto bl
	}
	V = base.B2i32(w != 10)
bm:
	if V != 0 {
		goto bn
	}
	bG = 1
bo:
	if bG != 0 {
		goto bp
	}
bq:
	eV = m.G1
	if eV == 0 {
		goto br
	}
	aQ = V
bs:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aP == 1) != 0 {
		goto bt
	}
bu:
	eZ = m.G1
	if eZ == 0 {
		goto bv
	}
bw:
	e9 = m.G1
	if e9 == 1 {
		f = u
		g = v
		h = 7
		goto a
	}
	goto ac
bh:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 12
	eF = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	eH = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	w = eG
	aO = eH
	bF = eI
	goto bi
m:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = bL
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = w
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = bK
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 12
	goto bw
bj:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aP = eP
	goto bk
bl:
	V = bF
	goto bm
bn:
	bG = eQ
	goto bo
bp:
	eS = m.G1
	bH = 0
	if base.B2i32(eS == bH)|base.B2i32(aP == bH) != 0 {
		goto bx
	}
by:
	eU = m.G1
	if eU == 0 {
		goto bz
	}
	goto bq
bx:
	bI = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bI)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bK = V
		bL = bI
		goto m
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
br:
	m.StepsLeft = b - 1
	eW = Fn5003(m, w)
	a = m.M
	b = m.StepsLeft
	aQ = eW
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5002(m, w, aQ, aO)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eY = m.G1
	if eY == bJ {
		bK = aQ
		bL = bJ
		goto m
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(e))) = 16859943
	fc = *(*int32)(unsafe.Add(a, _consts[37]))
	aS = fc
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4959(m, aS, 16801270, e)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = aS
		g = bN
		h = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ch, ci, cj, ck, cl, r, cm, cn, co, cp, cq, cr, cs, ct, c int32
	var s, ba, bb, ah, ai, aj, ak, cu, cv, cw, cx, cy, cz, cA, g, cB int32
	var bc, bd, al, d, cC, be, w, cD, cE, cF, cG, cH, bf, cI, cJ, bg int32
	var bh, cK, cL, cM, cN, cO, cP, cQ, bi, cR, cS, am, I, cT, cU, bj int32
	var bk, bl, J, an, bm, bn, cV, ao, bo, cW, bp, ap, aq, cX, bq, br int32
	var cY, cZ, K, c0, c1, c2, c3, c4, c5, c6, bs, c7, c8, c9, bt, da int32
	var ar, db, dc, L, dd, de, df, bu, dg, dh, A, e, h, f, i, di int32
	var dj, as, at, dk, au, av, dl, dm, aw, dn, bv, N, O, do, ax, dp int32
	var bw, B, bx, by, dq, P, ay, bz, az, bA, dr, aA, bB, bC, aB, ds int32
	var C, x, dt, bD, bE, aC, du, aD, dv, dw, dx, dy, dz, aE, dA, dB int32
	var dC, Q, bF, bG, dD, dE, dF, dG, dH, dI, dJ, bH, dK, dL, aF, aG int32
	var aH, dM, bI, dN, dO, bJ, dP, dQ, dR, dS, dT, dU, dV, aI, dW, dX int32
	var dY, bK, bL, dZ, aJ, d0, bM, R, d1, S, d2, d3, d4, d5, d6, D int32
	var d7, d8, d9, ea, eb, E, y, bN, bO, aK, ec, ed, ee, ef, eg, eh int32
	var ei, T, ej, ek, bP, el, em, aL, t, en, U, eo, bQ, ep, eq, V int32
	var er, es, W, et, eu, bR, ev, aM, ew, ex, ey, aN, aO, aP, ez, bS int32
	var eA, eB, eC, aQ, aR, aS, aT, aU, eD, eE, eF, eG, eH, eI, F, eJ int32
	var eK, eL, eM, aV, eN, z, eO, eP, eQ, eR, eS, bT, eT, eU, bU, bV int32
	var eV, eW, eX, eY, eZ, e0, e1, bW, e2, e3, aW, X, e4, e5, bX, bY int32
	var bZ, Y, aX, b0, b1, e6, aY, b2, e7, b3, aZ, a0, e8, b4, b5, e9 int32
	var fa, Z, fb, fc, fd, fe, ff, fg, fh, b6, fi, fj, fk, b7, fl, aa int32
	var fm, b8, ab, fn, a1, a2, fo, fp, fq, ac, fr, fs, ft, G, fu, b9 int32
	var fv, fw, fx, fy, fz, a3, fA, fB, fC, H, a4, ca, fD, fE, fF, fG int32
	var fH, fI, fJ, a5, fK, fL, ad, cb, fM, cc, cd, fN, fO, fP, fQ, a6 int32
	var fR, ce, fS, fT, cf, cg, fU, fV, fW, fX, fY, fZ, a7, f0, f1, f2 int32
	var f3, f4, a8, f5, f6, ae, f7, f8, f9, af, ag, ga, gb, a9, gc, gd int32
	var ge, j, k, l, n, o, p, q, gf, gg, gh, gi, gj, gk, u, gl int32
	var gm, gn int32
	_ = eA
	v = 0
	ch = m.G1
	if ch == 2 {
		goto p
	}
	c = l0
	s = l1
	ba = v
	bb = v
	ah = v
	ai = v
	aj = v
	ak = v
q:
	cu = m.G1
	if cu == 2 {
		goto r
	}
	g = v
s:
	cB = m.G1
	if cB == 0 {
		goto t
	}
	al = ba
	d = bb
u:
	cC = m.G1
	be = 0
	if base.B2i32(cC == be)|base.B2i32(g == be) != 0 {
		goto v
	}
	ar = al
w:
	db = m.G1
	if db == 0 {
		goto x
	}
	A = ar
	e = ah
	h = ai
	f = aj
	i = ak
y:
	di = m.G1
	if di == 0 {
		goto z
	}
	x = A
A:
	dt = m.G1
	if dt == 0 {
		goto B
	}
	aC = x
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aJ = aC
E:
	d0 = m.G1
	if d0 == 0 {
		goto F
	}
	R = aJ
G:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
I:
	aV = R
J:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aa = aV
L:
	fm = m.G1
	if aa != 0 {
		goto M
	}
	b8 = 1
N:
	if b8 == 0 {
		goto O
	}
	a2 = aa
P:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	ac = a2
R:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	ft = m.G1
	if ft == 0 {
		goto U
	}
	G = ac
d:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	f4 = m.G1
	if f4 == 0 {
		goto X
	}
	a8 = G
Y:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	ae = c
aa:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	f9 = m.G1
	if f9 == 0 {
		goto ad
	}
	af = ae
	ag = a8
e:
	ga = m.G1
	if ga == 0 {
		goto ae
	}
	a9 = af
af:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
ah:
	ge = m.G1
	if ge == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 32
	cl = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+28))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = cm
	s = ct
	ba = cn
	bb = co
	ah = cp
	ai = cq
	aj = cr
	ak = cs
	goto q
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = q
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = p
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 32
	m.StepsLeft = b
	return 0
r:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	g = cA
	goto s
t:
	bc = m.G0
	bd = bc - 32
	m.G0 = bd
	al = bc
	d = bd
	goto u
v:
	w = 0
	cD = m.G1
	if cD == 2 {
		goto aj
	}
	bg = w
	bh = w
ak:
	cK = m.G1
	if cK == 2 {
		goto al
	}
	bi = w
am:
	cR = m.G1
	if cR == 0 {
		goto an
	}
	bl = w
	J = bg
	an = bh
	bm = w
	bn = w
ao:
	cV = m.G1
	if cV == 0 {
		goto ap
	}
	aq = J
aq:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(bi == bq) != 0 {
		goto ar
	}
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	K = aq
f:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	da = m.G1
	if da == 1 {
		j = c
		k = al
		l = ah
		n = ai
		o = aj
		p = ak
		q = 0
		goto a
	}
	ar = bt
	goto w
aj:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 8
	cH = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(bf)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	bg = cJ
	bh = cI
	goto ak
av:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = br
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = an
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
	bt = 0
	goto i
al:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	bi = cQ
	goto am
an:
	cS = m.G0
	am = cS - 16
	m.G0 = am
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = I
	cT = *(*int32)(unsafe.Add(a, uint32(I)))
	cU = *(*int32)(unsafe.Add(a, uint32(I+4)))
	bj = cT + cU<<2
	bk = *(*int32)(unsafe.Add(a, uint32(I+8)))
	bl = bk
	J = 0
	an = am
	bm = bj
	bn = base.B2i32(uint32(bj) <= uint32(bk))
	goto ao
ap:
	if bn != 0 {
		K = J
		goto f
	}
	ao = bl
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cW&128 == 0 {
		goto ax
	}
	bp = ao + 28
	if uint32(bp) < uint32(bm) {
		ao = bp
		goto aw
	}
	K = J
	goto f
ax:
	m.StepsLeft = b - 1
	ap = Fn10711(m, bo)
	a = m.M
	b = m.StepsLeft
	if ap != 0 {
		K = ap
		goto f
	}
	aq = ap
	goto aq
ar:
	br = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16883234, br)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		goto av
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = an + 16
	bt = K
	goto i
x:
	dc = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = L
	dd = *(*int32)(unsafe.Add(a, uint32(L+4)))
	de = *(*int32)(unsafe.Add(a, uint32(L+8)))
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bu
	dg = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+156)))
	A = base.B2i32(dh == 0)
	e = dc
	h = dd
	f = de
	i = df
	goto y
z:
	if A == 0 {
		goto ay
	}
	if e != 0 {
		af = c
		ag = A
		goto e
	}
az:
	as = f + 28
	if as == 0 {
		goto j
	}
	if i+h<<2 == as {
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+44)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if dk&2 == 0 {
		goto aA
	}
	bv = at
aB:
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if O == N {
		B = N
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(O)))
	switch int32(uint32(do)>>12)&31 - 2 {
	case 0:
		goto aC
	default:
		B = N
	case 4:
		goto aD
	}
b:
	bx = B
aE:
	if bx != 0 {
		af = c
		ag = as
		goto e
	}
j:
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = by
	dq = *(*int32)(unsafe.Add(a, uint32(by+8)))
	P = 0
	ay = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	bz = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bz & 2147418113
	if az == 858980353 {
		C = P
		goto c
	}
	if az == 1145307137 {
		C = P
		goto c
	}
	if bz&2 == 0 {
		goto aF
	}
	bC = ay
	aB = az
aG:
	if aB == 858980353 {
		C = P
		goto c
	}
	if aB == 1145307137 {
		C = P
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bC-4)))
	C = ds
c:
	x = base.B2i32(C == 0)
	goto A
ay:
	dj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if dj == 0 {
		goto az
	}
	af = c
	ag = A
	goto e
aA:
	au = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(au-8)))
	if av != 0 {
		goto aI
	}
aJ:
	dm = *(*int32)(unsafe.Add(a, uint32(au-4)))
	aw = dm & -4
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if dn&2 == 0 {
		au = aw
		goto aH
	}
	bv = aw
	goto aB
aI:
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	if dl&126976 == 24576 {
		B = av
		goto b
	}
	goto aJ
aC:
	ax = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if ax == 0 {
		B = N
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if dp&126976 == 24576 {
		goto aK
	}
	bw = 0
aL:
	B = bw
	goto b
aD:
	bx = O
	goto aE
aK:
	bw = ax
	goto aL
aF:
	bA = ay
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bA-4)))
	aA = dr & -4
	bB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if bB&2 == 0 {
		bA = aA
		goto aM
	}
	bC = aA
	aB = bB & 2147418113
	goto aG
B:
	if x != 0 {
		aV = x
		goto J
	}
	if s == 0 {
		G = x
		goto d
	}
	if s&3 != 0 {
		G = x
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	bE = base.B2i32(bD&31 != 3)
	if bD&31 != 3 {
		G = bE
		goto d
	}
	aC = bE
	goto C
D:
	aD = 0
	dv = m.G1
	if dv == 2 {
		goto aN
	}
	Q = s
	bF = aD
	bG = aD
aO:
	dD = m.G1
	if dD == 2 {
		goto aP
	}
	bH = aD
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	aG = bF
	aH = bG
aS:
	dM = m.G1
	bI = 0
	if base.B2i32(dM == bI)|base.B2i32(bH == bI) != 0 {
		goto aT
	}
	bJ = Q
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = 1
	dZ = m.G1
	if dZ == bL {
		j = c
		k = aC
		l = e
		n = h
		o = f
		p = i
		q = bL
		goto a
	}
	aJ = bK
	goto E
aN:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(aE)))
	dB = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Q = dA
	bF = dC
	bG = dB
	goto aO
aW:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = Q
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aG
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 12
	bK = 0
	goto k
aP:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bH = dJ
	goto aQ
aR:
	dL = m.G0
	aF = dL - 16
	m.G0 = aF
	aG = aF + 15
	aH = aF
	goto aS
aT:
	m.StepsLeft = b - 1
	dN = Fn10462(m, Q, aG, 4851)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aW
	}
	bJ = dN
	goto aU
aV:
	m.G0 = aH + 16
	bK = bJ
	goto k
F:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 16955673
	if aJ&-3 != 0 {
		goto aX
	}
	bM = 16783751
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bM
	R = d + 16
	goto G
aX:
	bM = 17014558
	goto aY
H:
	S = 0
	d2 = m.G1
	if d2 == 2 {
		goto aZ
	}
	E = 16955047
	y = R
	bN = S
	bO = S
	aK = S
a0:
	ec = m.G1
	if ec == 2 {
		goto a1
	}
	T = S
a2:
	ej = m.G1
	if ej == 0 {
		goto a3
	}
	aL = bN
	t = bO
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	U = aL
a6:
	eo = m.G1
	bQ = 0
	if base.B2i32(eo == bQ)|base.B2i32(T == bQ) != 0 {
		goto a7
	}
	V = U
a8:
	er = m.G1
	if er == 0 {
		goto a9
	}
	W = aK
ba:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(T == 1) != 0 {
		goto bb
	}
	aM = y
bc:
	ew = m.G1
	if ew == 0 {
		goto bd
	}
	aN = E
	aO = aM
	aP = V
be:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(T == 2) != 0 {
		goto bf
	}
l:
	eC = m.G1
	if eC == 0 {
		goto bg
	}
m:
	eM = m.G1
	if eM == 1 {
		j = c
		k = R
		l = e
		n = h
		o = f
		p = i
		q = 2
		goto a
	}
	goto I
aZ:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 20
	d6 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(D)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = d7
	y = eb
	bN = d8
	bO = d9
	aK = ea
	goto a0
g:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aU
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aQ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aT
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 20
	goto m
a1:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	T = ei
	goto a2
a3:
	ek = m.G0
	bP = ek - 16
	m.G0 = bP
	m.StepsLeft = b - 1
	el = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aL = base.B2i32(em == 2)
	t = bP
	goto a4
a5:
	if aL != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	U = t + 8
	goto a6
a7:
	m.StepsLeft = b - 1
	ep = Fn11001(m, U)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		aQ = E
		aR = y
		aS = U
		aT = aK
		aU = 0
		goto g
	}
	V = ep
	goto a8
a9:
	es = *(*int32)(unsafe.Add(a, uint32(t)+8))
	W = es
	goto ba
bb:
	m.StepsLeft = b - 1
	eu = Fn4967(m, 0, V, W, E, y)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ev = m.G1
	if ev == bR {
		aQ = E
		aR = y
		aS = V
		aT = W
		aU = bR
		goto g
	}
	aM = eu
	goto bc
bd:
	ex = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aM
	ey = *(*int32)(unsafe.Add(a, _consts[42]))
	aN = ex
	aO = ey
	aP = t + 12
	goto be
bf:
	bS = 1
	m.StepsLeft = b - 1
	eA = Fn10856(m, aN, aO, bS, aP)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bS {
		aQ = aN
		aR = aO
		aS = aP
		aT = W
		aU = 2
		goto g
	}
	goto l
bg:
	m.G0 = t + 16
	goto m
K:
	z = 0
	eO = m.G1
	if eO == 2 {
		goto bh
	}
	bU = z
	bV = z
bi:
	eV = m.G1
	if eV == 2 {
		goto bj
	}
	bW = z
bk:
	e2 = m.G1
	if e2 == 0 {
		goto bl
	}
	bZ = z
	Y = bU
	aX = bV
	b0 = z
	b1 = z
bm:
	e6 = m.G1
	if e6 == 0 {
		goto bn
	}
	a0 = Y
bo:
	e8 = m.G1
	b4 = 0
	if base.B2i32(e8 == b4)|base.B2i32(bW == b4) != 0 {
		goto bp
	}
bq:
	fa = m.G1
	if fa == 0 {
		goto br
	}
	Z = a0
h:
	fb = m.G1
	if fb == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fl = m.G1
	if fl == 1 {
		j = c
		k = aV
		l = e
		n = h
		o = f
		p = i
		q = 3
		goto a
	}
	aa = b7
	goto L
bh:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 8
	eS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	bU = eU
	bV = eT
	goto bi
bt:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = b5
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aX
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 8
	b7 = 0
	goto n
bj:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bW = e1
	goto bk
bl:
	e3 = m.G0
	aW = e3 - 16
	m.G0 = aW
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = X
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	e5 = *(*int32)(unsafe.Add(a, uint32(X+4)))
	bX = e4 + e5<<2
	bY = *(*int32)(unsafe.Add(a, uint32(X+8)))
	bZ = bY
	Y = 0
	aX = aW
	b0 = bX
	b1 = base.B2i32(uint32(bX) <= uint32(bY))
	goto bm
bn:
	if b1 != 0 {
		Z = Y
		goto h
	}
	aY = bZ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aY+16)))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	if e7&128 == 0 {
		goto bv
	}
	b3 = aY + 28
	if uint32(b3) < uint32(b0) {
		aY = b3
		goto bu
	}
	Z = Y
	goto h
bv:
	m.StepsLeft = b - 1
	aZ = Fn10711(m, b2)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		Z = aZ
		goto h
	}
	a0 = aZ
	goto bo
bp:
	b5 = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16883234, b5)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		goto bt
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	m.G0 = aX + 16
	b7 = Z
	goto n
M:
	b8 = fm
	goto N
O:
	ab = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+2)))
	if fn&128 != 0 {
		a8 = ab
		goto Y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if a1 != 0 {
		ab = a1
		goto bw
	}
	a2 = a1
	goto P
Q:
	m.StepsLeft = b - 1
	fp = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		j = c
		k = a2
		l = e
		n = h
		o = f
		p = i
		q = 4
		goto a
	}
	ac = fp
	goto R
S:
	m.StepsLeft = b - 1
	Fn5216(m, ac, s)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		j = c
		k = ac
		l = e
		n = h
		o = f
		p = i
		q = 5
		goto a
	}
	goto T
U:
	m.G0 = d + 32
	m.StepsLeft = b
	return c
V:
	b9 = 0
	fv = m.G1
	if fv == 2 {
		goto bx
	}
	H = s
	a4 = 3
	ca = b9
by:
	fD = m.G1
	if fD == 2 {
		goto bz
	}
	a5 = b9
bA:
	fK = m.G1
	fL = m.G1
	if fL != 0 {
		goto bB
	}
	ad = base.B2i32(H != 10)
bC:
	if ad != 0 {
		goto bD
	}
	cb = 1
bE:
	if cb != 0 {
		goto bF
	}
bG:
	fP = m.G1
	if fP == 0 {
		goto bH
	}
	a6 = ad
bI:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(a5 == 1) != 0 {
		goto bJ
	}
bK:
	fT = m.G1
	if fT == 0 {
		goto bL
	}
bM:
	f3 = m.G1
	if f3 == 1 {
		j = c
		k = G
		l = e
		n = h
		o = f
		p = i
		q = 6
		goto a
	}
	goto W
bx:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 12
	fz = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fz)))
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	fB = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	H = fA
	a4 = fB
	ca = fC
	goto by
o:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = cg
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = H
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cf
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 12
	goto bM
bz:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	a5 = fJ
	goto bA
bB:
	ad = ca
	goto bC
bD:
	cb = fK
	goto bE
bF:
	fM = m.G1
	cc = 0
	if base.B2i32(fM == cc)|base.B2i32(a5 == cc) != 0 {
		goto bN
	}
bO:
	fO = m.G1
	if fO == 0 {
		goto bP
	}
	goto bG
bN:
	cd = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, cd)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cf = ad
		cg = cd
		goto o
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	fQ = Fn5003(m, H)
	a = m.M
	b = m.StepsLeft
	a6 = fQ
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5002(m, H, a6, a4)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fS = m.G1
	if fS == ce {
		cf = a6
		cg = ce
		goto o
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = 16859932
	f6 = *(*int32)(unsafe.Add(a, _consts[37]))
	ae = f6
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16801270, d)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		j = ae
		k = a8
		l = e
		n = h
		o = f
		p = i
		q = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	gb = *(*int32)(unsafe.Add(a, _consts[37]))
	a9 = gb
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, a9, 16851059, 0)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		j = a9
		k = ag
		l = e
		n = h
		o = f
		p = i
		q = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bJ, bK, bL, bM, bN, s, bO, bP, bQ, bR, bS, bT, bU, bV, c int32
	var h, i, ah, x, aQ, aR, O, bW, bX, bY, bZ, b0, b1, b2, j, b3 int32
	var b4, aS, d, P, b5, aT, Q, aU, E, F, b6, aV, ai, b7, aW, b8 int32
	var b9, R, ca, cb, cc, cd, ce, S, cf, cg, ch, ci, t, z, G, aX int32
	var cj, ck, cl, cm, cn, co, cp, aj, cq, A, cr, cs, aY, aZ, a0, T int32
	var U, ct, ak, a1, cu, a2, cv, cw, cx, a3, cy, a4, V, W, cz, cA int32
	var al, cB, a5, cC, cD, a6, a7, a8, a9, cE, cF, cG, cH, cI, cJ, X int32
	var cK, cL, cM, ba, bb, cN, f, cO, bc, cP, cQ, bd, am, be, cR, bf int32
	var bg, an, bh, e, g, cS, cT, cU, cV, cW, bi, ao, bj, Y, ap, cX int32
	var cY, cZ, H, I, J, c0, c1, c2, aq, ar, as, c3, bk, c4, c5, c6 int32
	var c7, c8, c9, da, bl, db, dc, dd, de, df, dg, dh, bm, di, dj, at int32
	var dk, bn, bo, dl, dm, dn, do, dp, dq, dr, bp, ds, dt, du, dv, dw int32
	var dx, dy, Z, aa, K, dz, ab, dA, au, L, dB, av, bq, dC, dD, aw int32
	var br, dE, dF, ax, bs, dG, dH, bt, ac, dI, ay, az, ad, aA, dJ, dK int32
	var dL, u, v, y, N, dM, dN, aB, bu, dO, bv, dP, dQ, aC, bw, ae int32
	var af, aD, dR, aE, dS, dT, dU, dV, dW, B, dX, dY, dZ, d0, d1, d2 int32
	var aF, aG, aH, aI, bx, by, d3, d4, d5, d6, d7, d8, d9, bz, ea, eb int32
	var aJ, bA, aK, aL, ec, bB, ed, ee, ef, eg, eh, ei, ej, ek, el, C int32
	var em, en, eo, ep, eq, bC, aM, er, es, et, eu, ev, ew, bD, ex, ey int32
	var ag, aN, ez, eA, eB, eC, eD, eE, eF, aO, eG, bE, eH, eI, aP, eJ int32
	var bF, eK, eL, bG, bH, eM, eN, eO, eP, eQ, eR, bI, eS, eT, eU, eV int32
	var eW, k, l, n, o, p, q, r, eX, eY, eZ, e0, e1, e2, w, e3 int32
	var e4, e5 int32
	_ = ed
	D = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	c = l0
	h = l1
	i = l2
	ah = l3
	x = D
	aQ = D
	aR = D
	O = D
l:
	bW = m.G1
	if bW == 2 {
		goto m
	}
	j = D
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	d = aQ
	P = aR
p:
	b5 = m.G1
	if b5 == 0 {
		goto q
	}
	E = P
	F = O
r:
	b6 = m.G1
	if E != 0 {
		goto s
	}
	aV = 1
t:
	ai = 0
	b7 = m.G1
	if base.B2i32(b7 == ai)|base.B2i32(j == ai) != 0 {
		goto u
	}
	aW = ai
v:
	if aW != 0 {
		goto w
	}
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	f = x
z:
	cO = m.G1
	if cO == 0 {
		goto A
	}
	e = E
	g = F
B:
	cS = m.G1
	if cS == 0 {
		goto C
	}
D:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
F:
	cV = m.G1
	if cV == 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	Y = f
	ap = g
I:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	H = Y
	I = e
	J = ap
c:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	c2 = m.G1
	if c2 == 0 {
		goto O
	}
	aq = H
	ar = I
	as = J
P:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
R:
	dy = m.G1
	if dy == 0 {
		goto S
	}
	Z = aq
	aa = ar
	K = as
T:
	dz = m.G1
	if dz == 0 {
		goto U
	}
	ad = c
	aA = K
V:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	dL = m.G1
	if dL == 0 {
		goto Y
	}
	u = ad
	v = Z
	y = aa
	N = aA
b:
	dM = m.G1
	if dM == 0 {
		goto Z
	}
	ae = h
	af = i
	aD = N
aa:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 7) != 0 {
		goto ab
	}
ac:
	eq = m.G1
	if eq == 0 {
		goto ad
	}
	aM = aD
ae:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(j == 8) != 0 {
		goto af
	}
ag:
	eW = m.G1
	if eW == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 32
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+28))
	c = bO
	h = bP
	i = bQ
	ah = bR
	x = bV
	aQ = bS
	aR = bT
	O = bU
	goto l
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = r
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 32
	m.StepsLeft = b
	return 0
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	j = b2
	goto n
o:
	b4 = m.G0
	aS = b4 + -64
	m.G0 = aS
	d = aS
	P = base.B2i32(c == 0)
	goto p
q:
	if P != 0 {
		H = x
		I = P
		J = O
		goto c
	}
	aT = c & 3
	if aT != 0 {
		H = x
		I = aT
		J = O
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	aU = Q & 2048
	if aU != 0 {
		H = x
		I = aU
		J = Q
		goto c
	}
	E = base.B2i32(Q&16415 != 16389)
	F = Q
	goto r
s:
	aV = b6
	goto t
u:
	aW = aV
	goto v
w:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = c
		l = h
		n = i
		o = x
		p = E
		q = F
		r = 0
		goto a
	}
	goto x
y:
	R = 0
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	t = c
	z = 19359152
	G = R
	aX = R
aj:
	cj = m.G1
	if cj == 2 {
		goto ak
	}
	aj = R
al:
	cq = m.G1
	if cq != 0 {
		goto am
	}
	A = base.B2i32(t == 0)
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	a0 = R
	T = G
	U = A
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
ar:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(aj == a2) != 0 {
		goto as
	}
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
av:
	cx = m.G1
	if cx == 0 {
		goto aw
	}
	V = T
	W = U
d:
	cz = m.G1
	if cz == 0 {
		goto ax
	}
	al = z
ay:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(aj == 1) != 0 {
		goto az
	}
aA:
	cD = m.G1
	if cD == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bb = 1
	cN = m.G1
	if cN == bb {
		k = c
		l = h
		n = i
		o = x
		p = E
		q = F
		r = bb
		goto a
	}
	f = ba
	goto z
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	cg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = cf
	z = cg
	G = ci
	aX = ch
	goto aj
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a9
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a7
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	ba = 0
	goto e
ak:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aj = cp
	goto al
am:
	A = aX
	goto an
ao:
	if A != 0 {
		V = G
		W = A
		goto d
	}
	if t&3 != 0 {
		V = G
		W = A
		goto d
	}
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	if cs&31 != 12 {
		V = G
		W = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t+16)))
	aZ = aY & -2
	a0 = aZ
	T = aY
	U = aZ
	goto ap
aq:
	ak = a0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == ak {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if a1 != 0 {
		ak = a1
		goto aC
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4999(m, U, z)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		a6 = z
		a7 = T
		a8 = U
		a9 = 0
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	a3 = t + 20
	if T&1 != 0 {
		goto aD
	}
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cy
aE:
	ba = a4
	goto e
aD:
	a4 = a3
	goto aE
ax:
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	al = cA
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5000(m, t, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cC = m.G1
	if cC == a5 {
		a6 = al
		a7 = V
		a8 = W
		a9 = a5
		goto f
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	cP = base.B2i32(bc == 0)
	if bc == 0 {
		aq = f
		ar = cP
		as = F
		goto P
	}
	cQ = m.G0
	bd = 16
	am = cQ - bd
	m.G0 = am
	m.StepsLeft = b - 1
	be = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = be
	cR = *(*int32)(unsafe.Add(a, uint32(be+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(cR+8)))
	m.G0 = am + bd
	bg = f + 8
	an = *(*int32)(unsafe.Add(a, uint32(bg)))
	if an != 0 {
		goto aF
	}
	bh = bf
aG:
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	e = an
	g = bf
	goto B
aF:
	bh = an
	goto aG
C:
	if e != 0 {
		goto G
	}
	if g == 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	if g&3 != 0 {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn5526(m, c, g)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = c
		l = h
		n = i
		o = f
		p = e
		q = g
		r = 2
		goto a
	}
	goto F
H:
	if e == g {
		u = c
		v = f
		y = e
		N = g
		goto b
	}
	bi = f + 16
	ao = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = *(*int32)(unsafe.Add(a, _consts[48]))
	if ao != 0 {
		Z = bj
		aa = e
		K = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	Y = bj
	ap = ao
	goto I
J:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16995760, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		k = c
		l = h
		n = i
		o = Y
		p = e
		q = ap
		r = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = c
		l = h
		n = i
		o = H
		p = I
		q = J
		r = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bk = 0
	c4 = m.G1
	if c4 == 2 {
		goto aH
	}
	bl = bk
aI:
	db = m.G1
	if db == 2 {
		goto aJ
	}
	bm = bk
aK:
	di = m.G1
	if di == 0 {
		goto aL
	}
	at = bl
aM:
	dk = m.G1
	bn = 0
	if base.B2i32(dk == bn)|base.B2i32(bm == bn) != 0 {
		goto aN
	}
aO:
	dm = m.G1
	if dm == 0 {
		goto aP
	}
aQ:
	dx = m.G1
	if dx == 1 {
		k = c
		l = h
		n = i
		o = aq
		p = ar
		q = as
		r = 5
		goto a
	}
	goto R
aH:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bl = da
	goto aI
aR:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = bo
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bp
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = at
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + bp
	goto aQ
aJ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	bm = dh
	goto aK
aL:
	dj = *(*int32)(unsafe.Add(a, _consts[48]))
	at = dj
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	Fn4959(m, at, 16778589, bo)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ab = 0
	dA = m.G0
	au = dA - 16
	if 174 < uint32(K) {
		goto aS
	}
	L = K
aT:
	if L == 0 {
		ay = ab
		goto g
	}
	dB = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(dB) <= uint32(L) {
		ay = ab
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	bq = av + 20
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if dC&1 == 0 {
		goto aU
	}
	aw = bq
aV:
	br = int32(uint32(L) >> 9)
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(dE) <= uint32(br) {
		ac = ab
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aw+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(dF+br<<2)))
	if ax == 0 {
		ac = ab
		goto h
	}
	bs = ax + 20
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(ax+16))))
	if dG&1 == 0 {
		goto aW
	}
	bt = bs
aX:
	ac = bt + L&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = au + 12
	if ac == 0 {
		goto aY
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	ay = dI
g:
	az = ay
aZ:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	ad = d + 16
	aA = az
	goto V
aS:
	L = int32(uint32(K) >> 4)
	goto aT
aU:
	dD = *(*int32)(unsafe.Add(a, uint32(bq)))
	aw = dD
	goto aV
aW:
	dH = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dH
	goto aX
aY:
	az = 0
	goto aZ
W:
	m.StepsLeft = b - 1
	Fn4959(m, Z, 16995908, ad)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = ad
		l = h
		n = i
		o = Z
		p = aa
		q = aA
		r = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dN = m.G0
	aB = dN - 16
	m.G0 = aB
	m.StepsLeft = b - 1
	bu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
	dO = *(*int32)(unsafe.Add(a, uint32(bu+8)))
	m.StepsLeft = b - 1
	bv = Fn10708(m, dO)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto a0
	}
	aC = 0
a1:
	m.G0 = aB + 16
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(v+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	bw = d + 36
	ae = bw
	af = bw
	aD = aC
	goto aa
a0:
	dP = *(*int32)(unsafe.Add(a, uint32(bv+8)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+32)))
	aC = dQ
	goto a1
ab:
	aE = 0
	dS = m.G1
	if dS == 2 {
		goto a2
	}
	aF = 2573
	aG = ae
	aH = 2574
	aI = af
	bx = aE
	by = aE
a3:
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	bz = aE
a5:
	ea = m.G1
	if ea == 0 {
		goto a6
	}
	aK = bx
	aL = by
a7:
	ec = m.G1
	bB = 0
	if base.B2i32(ec == bB)|base.B2i32(bz == bB) != 0 {
		goto a8
	}
a9:
	ef = m.G1
	if ef == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ep = m.G1
	if ep == 1 {
		k = u
		l = ae
		n = af
		o = v
		p = y
		q = aD
		r = 7
		goto a
	}
	goto ac
a2:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	dY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d1 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	aF = dX
	aG = dY
	aH = dZ
	aI = d0
	bx = d2
	by = d1
	goto a3
bb:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aK
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	goto i
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bz = d9
	goto a5
a6:
	eb = m.G0
	aJ = eb - 16
	m.G0 = aJ
	m.StepsLeft = b - 1
	bA = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bA
	aK = bA
	aL = aJ
	goto a7
a8:
	m.StepsLeft = b - 1
	ed = Fn5173(m, aK, aF, aG, aH, aI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto bb
	}
	goto a9
ba:
	m.G0 = aL + 16
	goto i
ad:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bC != 0 {
		aM = bC
		goto ae
	}
	m.G0 = d - -64
	m.StepsLeft = b
	return u
af:
	es = m.G1
	if es == 2 {
		goto bc
	}
	ag = aM
	aN = 16825794
bd:
	ez = m.G1
	if ez == 2 {
		goto be
	}
	aO = 0
bf:
	eG = m.G1
	bE = 0
	if base.B2i32(eG == bE)|base.B2i32(aO == bE) != 0 {
		goto bg
	}
	aP = ag
bh:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aO == 1) != 0 {
		goto bi
	}
bj:
	eL = m.G1
	if eL == 0 {
		goto bk
	}
bl:
	eV = m.G1
	if eV == 1 {
		k = u
		l = ae
		n = af
		o = v
		p = y
		q = aM
		r = 8
		goto a
	}
	goto ag
bc:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bD)))
	ey = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ag = ex
	aN = ey
	goto bd
j:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bH
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bG
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aN
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	goto bl
be:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	aO = eF
	goto bf
bg:
	m.StepsLeft = b - 1
	eH = Fn5085(m, ag, aN)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bG = ag
		bH = 0
		goto j
	}
	aP = eH
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5130(m, aP)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eK = m.G1
	if eK == bF {
		bG = aP
		bH = bF
		goto j
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aZ, a0, a1, a2, a3, g, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var C, q, d, r, al, am, an, ad, ae, bd, be, bf, bg, bh, bi, bj int32
	var x, bk, bl, D, ao, bm, E, bn, F, bo, ap, G, bp, af, s, aq int32
	var ar, as, at, ag, au, av, aw, ah, ax, ay, bq, y, az, H, c, I int32
	var br, aA, aB, aC, j, t, k, J, u, v, bs, bt, bu, bv, l, bw int32
	var bx, by, K, L, N, z, i, e, bz, aD, bA, bB, O, bC, bD, aE int32
	var aF, f, bE, A, ai, bF, bG, aG, bH, P, bI, n, bJ, aH, bK, bL int32
	var aI, aJ, aK, Q, R, bM, S, bN, aL, bO, aM, T, aN, aO, o, bP int32
	var aP, B, bQ, aQ, bR, bS, bT, U, bU, aR, bV, aj, aS, aT, aU, aV int32
	var aW, aX, bW, V, ak, bX, bY, bZ, aY, w, b0, W, X, Y, Z, aa int32
	var ab, ac, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	p = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	C = l0
	q = l1
	d = l2
	r = l3
	al = p
	am = p
	an = p
	ad = p
	ae = p
k:
	bd = m.G1
	if bd == 2 {
		goto l
	}
	x = p
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	H = al
	c = am
	I = an
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	aB = H
	aC = I
	j = ad
	t = ae
q:
	k = C
	J = d
	u = aB
	v = aC
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto r
	}
	N = k
	z = J
	i = u
	e = v
s:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(x == aD) != 0 {
		goto t
	}
	O = N
u:
	bC = m.G1
	if bC == 0 {
		goto v
	}
	aE = z
w:
	aF = O
	f = aE
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto y
	}
	ai = aF
z:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
	P = ai
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	n = P
h:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	Q = n
	R = f
e:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	T = Q
	aN = R
F:
	aO = aN
	o = i
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if bP == 0 {
		goto H
	}
	B = aO
I:
	bQ = m.G1
	if B != 0 {
		goto J
	}
	aQ = 1
K:
	if aQ != 0 {
		goto L
	}
	aR = B
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	aS = T
	aT = aR
	aU = o
	aV = e
	aW = j
	aX = t
O:
	bW = m.G1
	if bW == 0 {
		goto P
	}
	V = aS
	ak = aT
Q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(x == 3) != 0 {
		goto R
	}
	aY = V
S:
	w = aY
a:
	b0 = m.G1
	if b0 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 36
	a3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	C = a4
	q = bc
	d = a5
	r = a6
	al = a7
	am = a8
	an = a9
	ad = ba
	ae = bb
	goto k
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ac
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
	m.StepsLeft = b
	return 0
l:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto m
n:
	bl = m.G0
	D = bl - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = d
	ao = 0
	if d&3 == ao {
		s = d
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bm == 0 {
		goto U
	}
	E = d + 1
	if E&3 == 0 {
		s = E
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bn == 0 {
		y = E
		goto d
	}
	F = d + 2
	if F&3 == 0 {
		s = F
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bo == 0 {
		y = F
		goto d
	}
	ap = 3
	G = d + ap
	if G&ap == 0 {
		s = G
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bp == 0 {
		y = G
		goto d
	}
	af = d + 4
	if af&3 != 0 {
		y = af
		goto d
	}
	s = af
c:
	aq = s - 5
	ar = s - 4
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 4
	at = aq + as
	ag = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = ag
		goto V
	}
	aw = at
	ah = ag
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ay = aw + ax
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if bq != 0 {
		aw = ay
		ah = ah + ax
		goto W
	}
	y = ay
d:
	az = y - d
X:
	H = az
	c = D
	I = base.B2i32(r&2 == ao)
	goto o
U:
	az = 0
	goto X
p:
	if I != 0 {
		aS = C
		aT = d
		aU = H
		aV = I
		aW = ad
		aX = ae
		goto O
	}
	aA = 0
	aB = aA
	aC = aA
	j = d + H
	t = r & 4
	goto q
r:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bt != 42 {
		K = u
		L = v
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bu != 42 {
		K = u
		L = v
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	if bv != 47 {
		K = u
		L = v
		goto f
	}
	l = k + 3
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bw != 42 {
		goto i
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l+1))))
	if bx != 42 {
		goto i
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l+2))))
	if by == 47 {
		l = l + 3
		goto Y
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	K = J
	L = l
f:
	N = c + 12
	z = c + 8
	i = K
	e = L
	goto s
t:
	m.StepsLeft = b - 1
	bA = Fn5301(m, N, z, r, q)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		W = N
		X = z
		Y = i
		Z = e
		aa = j
		ab = t
		ac = 0
		goto b
	}
	O = bA
	goto u
v:
	if O != 0 {
		Q = O
		R = z
		goto e
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = bD
	goto w
y:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		n = A
		goto h
	}
	if A == 47 {
		n = A
		goto h
	}
	ai = A
	goto z
A:
	m.StepsLeft = b - 1
	bG = Fn4527(m, f, j, q)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bH = m.G1
	if bH == aG {
		W = ai
		X = f
		Y = i
		Z = e
		aa = j
		ab = t
		ac = aG
		goto b
	}
	P = bG
	goto B
C:
	aF = P
	f = P + f
	goto x
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if bK != 0 {
		goto Z
	}
	if n != 0 {
		Q = n
		R = f
		goto e
	}
	w = 0
	goto a
Z:
	bL = base.B2i32(n == 0)
	if n == 0 {
		Q = bL
		R = f
		goto e
	}
	aI = 1
	aJ = aH + aI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aJ
	aK = f + aI
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aK
	k = aJ
	J = aK
	u = i
	v = e
	goto g
E:
	S = 1
	if e == 0 {
		w = S
		goto a
	}
	bN = base.B2i32(i == 0)
	if i == 0 {
		w = S
		goto a
	}
	if t == 0 {
		goto aa
	}
	aM = bN
ab:
	T = S
	aN = aM
	goto F
aa:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bO = base.B2i32(aL == 46)
	if aL == 46 {
		w = S
		goto a
	}
	aM = bO
	goto ab
H:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aP == 0 {
		w = T
		goto a
	}
	B = base.B2i32(aP == 47)
	goto I
J:
	aQ = bQ
	goto K
L:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(x == 2) != 0 {
		goto ac
	}
	U = B
ad:
	bU = m.G1
	if bU == 0 {
		goto ae
	}
	aR = U
	goto M
ac:
	m.StepsLeft = b - 1
	bS = Fn4527(m, o, j, q)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		W = T
		X = B
		Y = o
		Z = e
		aa = j
		ab = t
		ac = 2
		goto b
	}
	U = bS
	goto ad
ae:
	aO = U
	o = U + o
	goto G
N:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aj = o + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	k = e
	J = aj
	u = aj
	v = e
	goto g
P:
	V = c + 12
	ak = c + 8
	goto Q
R:
	m.StepsLeft = b - 1
	bY = Fn5301(m, V, ak, r, q)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		W = V
		X = ak
		Y = aU
		Z = aV
		aa = aW
		ab = aX
		ac = 3
		goto b
	}
	aY = bY
	goto S
T:
	m.G0 = c + 16
	m.StepsLeft = b
	return w
}
func Fn5534(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, c2, c3, c4, c5, c6, q, c7, c8, c9, da, db, r, s, bE, bF int32
	var bG, dc, dd, de, df, dg, dh, di, f, dj, dk, aK, aL, bH, aM, bI int32
	var dl, V, dm, W, dn, do, bJ, dp, dq, dr, ds, bK, dt, bL, du, bM int32
	var X, aN, g, dv, bN, aO, dw, aP, dx, bO, aQ, bP, dy, Y, dz, aR int32
	var dA, dB, bQ, dC, Z, aS, aa, dD, bR, bS, dE, dF, dG, dH, dI, ab int32
	var dJ, dK, dL, dM, aT, ac, ad, bT, dN, dO, dP, dQ, dR, dS, dT, ae int32
	var dU, dV, i, dW, C, af, dX, bU, dY, bV, dZ, d0, bW, d1, aU, d2 int32
	var d3, D, d4, aV, d5, d6, bX, d7, d8, aW, d9, ea, eb, ec, aX, aY int32
	var aZ, ed, ee, ef, eg, eh, ei, ag, ej, ek, el, em, en, bY, c, eo int32
	var bZ, a0, a1, b0, b1, b2, ep, ah, eq, E, e, ai, er, b3, es, a2 int32
	var b4, et, aj, b5, a3, eu, F, ev, ew, ex, ey, ez, G, eA, eB, eC int32
	var eD, eE, H, t, b6, b7, a4, eF, eG, eH, eI, eJ, eK, eL, ak, eM int32
	var eN, b8, eO, eP, a5, h, eQ, al, eR, b9, eS, eT, am, eU, eV, an int32
	var eW, eX, ca, eY, a6, eZ, e0, e1, a7, a8, a9, e2, cb, e3, e4, e5 int32
	var ba, bb, bc, bd, be, e6, e7, e8, e9, fa, fb, I, fc, fd, fe, cc int32
	var ff, ao, fg, cd, ce, J, d, fh, cf, fi, ap, fj, fk, fl, fm, fn int32
	var bf, fo, fp, fq, K, cg, ch, fr, fs, ft, fu, fv, fw, fx, aq, fy int32
	var fz, ci, fA, u, bg, fB, fC, fD, fE, fF, fG, fH, fI, cj, ck, ar int32
	var cl, fJ, as, fK, cm, fL, fM, cn, fN, L, fO, co, fP, fQ, fR, fS int32
	var bh, bi, fT, fU, fV, fW, fX, fY, bj, fZ, f0, f1, f2, f3, cp, cq int32
	var cr, at, v, f4, bk, f5, au, f6, f7, f8, f9, ga, av, gb, gc, gd int32
	var ge, N, aw, cs, ct, gf, gg, gh, gi, gj, gk, gl, ax, gm, gn, cu int32
	var gp, gq, bl, w, x, gr, gs, gt, gu, cv, gv, ay, gw, cw, gx, gy int32
	var bm, gz, O, gA, cx, gB, gC, gD, P, gE, bn, bo, gF, gG, gH, gI int32
	var gJ, gK, az, gL, gM, gN, cy, gO, aA, gP, cz, cA, gQ, cB, cC, cD int32
	var aB, y, gR, bp, bq, br, bs, gS, gT, gU, bt, aC, z, aD, gV, cE int32
	var cF, cG, aE, A, gW, cH, bu, bv, bw, bx, gX, cI, gY, gZ, g0, g1 int32
	var g2, g3, g4, cJ, g5, g6, g7, g8, g9, ha, hb, Q, hc, hd, aF, he int32
	var hf, R, hg, cK, hh, cL, cM, hi, hj, by, hk, cN, hl, hm, aG, hn int32
	var bz, ho, hp, bA, hq, cO, hr, hs, cP, ht, hu, hv, aH, aI, hw, hx int32
	var hy, hz, hA, cQ, hB, hC, hD, hE, hF, hG, hH, j, S, aJ, T, hI int32
	var cR, cS, cT, cU, cV, bB, bC, hJ, cW, hK, hL, k, l, n, o, p int32
	var hM, hN, hO, hP, hQ, hR, B, hS, hT, hU int32
	var hV, cX, cY, bD, cZ, c0, c1 int64
	_, _, _ = ea, e3, ho
	U = 0
	c2 = m.G1
	if c2 == 2 {
		goto x
	}
	r = l0
	s = l1
	bE = U
	bF = U
	bG = U
	cX = 0
y:
	dc = m.G1
	if dc == 2 {
		goto z
	}
	f = U
A:
	dj = m.G1
	if dj == 0 {
		goto B
	}
	X = bE
	aN = bF
	g = bG
	bD = cX
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aS = X
	aa = aN
E:
	dD = m.G1
	bR = 0
	if base.B2i32(dD == bR)|base.B2i32(f == bR) != 0 {
		goto F
	}
G:
	en = m.G1
	if en == 0 {
		goto H
	}
	bY = aS
	c = aa
I:
	eo = m.G1
	if eo == 0 {
		goto J
	}
	E = r
	e = s
	ai = bY
K:
	er = m.G1
	if er == 0 {
		goto L
	}
	a3 = ai
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 1) != 0 {
		goto N
	}
O:
	ao = a3
e:
	fg = m.G1
	if fg == 0 {
		goto P
	}
	J = E
	d = ao
Q:
	fh = m.G1
	if J != 0 {
		goto R
	}
	cf = 1
S:
	if cf != 0 {
		goto T
	}
	cA = J
U:
	gQ = m.G1
	if gQ == 0 {
		goto V
	}
	bp = cA
	bq = e
	br = d
	bs = c
W:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
Y:
	gU = m.G1
	if gU == 0 {
		goto Z
	}
	bt = bp
	aC = bq
	z = br
	aD = bs
o:
	gV = m.G1
	if gV == 0 {
		goto aa
	}
	cH = bt
ab:
	bu = cH
	bv = aC
	bw = z
	bx = aD
ac:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 5) != 0 {
		goto ad
	}
ae:
	hH = m.G1
	if hH == 0 {
		goto af
	}
	j = bu
	S = bv
	aJ = bw
	T = bx
f:
	hI = m.G1
	if hI == 0 {
		goto ag
	}
	bB = S
	bC = aJ
ah:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
aj:
	hL = m.G1
	if hL == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 28
	c6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(q)))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	da = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hV = *(*int64)(unsafe.Add(a, uint32(q)+20))
	db = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = c7
	s = db
	bE = c8
	bF = c9
	bG = da
	cX = hV
	goto y
a:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = p
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(B)+20)) = bD
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 28
	m.StepsLeft = b
	return 0
z:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	f = di
	goto A
B:
	dk = m.G0
	aK = dk - 16
	m.G0 = aK
	aL = 0
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	if bH == aL {
		goto al
	}
	V = bH
am:
	if V != 0 {
		goto an
	}
ao:
	W = V
p:
	dn = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if dn == 1 {
		goto ap
	}
aq:
	if W == 0 {
		goto ar
	}
	bK = W + 328
as:
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = dt
at:
	bM = bL
au:
	cY = base.I64_extend_i32_u(r) * base.I64_extend_i32_u(s)
	X = base.B2i32(int64(uint64(cY)>>32) == 0)
	aN = bM
	g = aK
	bD = cY
	goto C
av:
	du = *(*int32)(unsafe.Add(a, uint32(V+328)))
	bM = du
	goto au
al:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aM
	if aM == 0 {
		W = aL
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if bI == 0 {
		W = aL
		goto p
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	V = dl
	goto am
an:
	dm = *(*int32)(unsafe.Add(a, _consts[53]))
	if dm == 0 {
		goto av
	}
	goto ao
ap:
	do = *(*int32)(unsafe.Add(a, _consts[52]))
	bJ = do + 616
	dp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dp != 0 {
		bK = bJ
		goto as
	}
	goto aq
ar:
	dq = *(*int32)(unsafe.Add(a, _consts[52]))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+32)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+328)))
	bL = ds
	goto at
D:
	if X != 0 {
		bY = X
		c = aN
		goto I
	}
	bN = *(*int32)(unsafe.Add(a, _consts[21]))
	aO = 0
	dw = m.G0
	aP = dw - 16
	m.G0 = aP
	dx = *(*int32)(unsafe.Add(a, _consts[52]))
	if dx != 0 {
		goto aw
	}
	Z = aO
ax:
	m.G0 = aP + 16
	if Z != 0 {
		bp = r
		bq = s
		br = Z
		bs = bN
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	aS = Z
	aa = bN
	goto E
aw:
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	if bO == 0 {
		goto ay
	}
	Y = bO
az:
	if Y != 0 {
		goto aA
	}
aB:
	aR = Y
q:
	m.StepsLeft = b - 1
	dA = Fn5502(m, aR)
	a = m.M
	b = m.StepsLeft
	bQ = dA
aC:
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	Z = int32(uint32(dC)>>6) & 1
	goto ax
aD:
	dB = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	bQ = dB
	goto aC
ay:
	m.StepsLeft = b - 1
	aQ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aQ
	if aQ == 0 {
		aR = aO
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	if bP == 0 {
		aR = aO
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	Y = dy
	goto az
aA:
	dz = *(*int32)(unsafe.Add(a, _consts[53]))
	if dz == 0 {
		goto aD
	}
	goto aB
F:
	bS = 0
	dE = m.G1
	if dE == 2 {
		goto aE
	}
	aT = aa
	ac = 16784172
	ad = g
	bT = bS
aF:
	dN = m.G1
	if dN == 2 {
		goto aG
	}
	ae = bS
aH:
	dU = m.G1
	if dU == 0 {
		goto aI
	}
	C = aT
	af = bT
aJ:
	dX = m.G1
	if C != 0 {
		goto aK
	}
	bU = 1
aL:
	if bU != 0 {
		goto aM
	}
	aU = C
aN:
	d2 = m.G1
	if d2 == 0 {
		goto aO
	}
	D = ad
aP:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ae == 1) != 0 {
		goto aQ
	}
	bX = aU
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	aW = bX
aT:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ae == 2) != 0 {
		goto aU
	}
aV:
	ec = m.G1
	if ec == 0 {
		goto aW
	}
aX:
	em = m.G1
	if em == 1 {
		k = r
		l = s
		n = aS
		o = aa
		p = 0
		goto a
	}
	goto G
aE:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aT = dJ
	ac = dM
	ad = dK
	bT = dL
	goto aF
g:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aZ
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = af
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	goto aX
aG:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ae = dT
	goto aH
aI:
	dV = m.G0
	i = dV - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	m.StepsLeft = b - 1
	dW = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(dW == 0)
	af = i
	goto aJ
aK:
	bU = dX
	goto aL
aM:
	dY = m.G1
	bV = 0
	if base.B2i32(dY == bV)|base.B2i32(ae == bV) != 0 {
		goto aY
	}
	bW = C
aZ:
	d1 = m.G1
	if d1 == 0 {
		goto a0
	}
	aU = bW
	goto aN
aY:
	m.StepsLeft = b - 1
	dZ = Fn10079(m, 2727, af)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		aX = C
		aY = ad
		aZ = 0
		goto g
	}
	bW = dZ
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	d3 = *(*int32)(unsafe.Add(a, _consts[54]))
	D = d3
	goto aP
aQ:
	aV = 1
	m.StepsLeft = b - 1
	d5 = Fn12537(m, 16988893, 8, aV, D)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == aV {
		aX = aU
		aY = D
		aZ = aV
		goto g
	}
	bX = d5
	goto aR
aS:
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aW = d8
	goto aT
aU:
	m.StepsLeft = b - 1
	ea = Fn12297(m, D, ac, aW)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aX = aW
		aY = D
		aZ = 2
		goto g
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bZ = *(*int32)(unsafe.Add(a, _consts[4]))
	if bZ == 0 {
		goto a1
	}
	b2 = bZ
a2:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b2+320))))
	ah = ep ^ 1
h:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	E = base.I32_wrap_i64(bD)
	e = ah
	ai = base.B2i32(eq&72 != 64)
	goto K
a1:
	a0 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a0
	a1 = 1
	if a0 == 0 {
		ah = a1
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(a0+28)))
	if b0 == 0 {
		ah = a1
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	if b1 == 0 {
		ah = a1
		goto h
	}
	b2 = b1
	goto a2
L:
	if ai != 0 {
		ao = ai
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[4]))
	es = base.B2i32(b3 == 0)
	if b3 == 0 {
		ao = es
		goto e
	}
	a2 = 0
	b4 = *(*int32)(unsafe.Add(a, _consts[55]))
	if b4 == a2 {
		aj = a2
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(b4+168)))
	if et != 0 {
		aj = a2
		goto r
	}
	aj = 1
r:
	b5 = base.B2i32(aj == 0)
	if aj == 0 {
		ao = b5
		goto e
	}
	a3 = b5
	goto M
N:
	F = 0
	ev = m.G1
	if ev == 2 {
		goto a3
	}
	H = 16938170
	t = F
	b6 = F
	b7 = F
	a4 = F
a4:
	eF = m.G1
	if eF == 2 {
		goto a5
	}
	ak = F
a6:
	eM = m.G1
	if eM == 0 {
		goto a7
	}
	a5 = b6
	h = b7
a8:
	eQ = m.G1
	if eQ == 0 {
		goto a9
	}
	al = a5
ba:
	eR = m.G1
	b9 = 0
	if base.B2i32(eR == b9)|base.B2i32(ak == b9) != 0 {
		goto bb
	}
	am = al
bc:
	eU = m.G1
	if eU == 0 {
		goto bd
	}
	an = a4
be:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(ak == 1) != 0 {
		goto bf
	}
	a6 = t
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	a7 = H
	a8 = a6
	a9 = am
bi:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(ak == 2) != 0 {
		goto bj
	}
s:
	e5 = m.G1
	if e5 == 0 {
		goto bk
	}
t:
	cc = 1
	ff = m.G1
	if ff == cc {
		k = E
		l = e
		n = a3
		o = c
		p = cc
		goto a
	}
	goto O
a3:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	eB = *(*int32)(unsafe.Add(a, uint32(G)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(G)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = eA
	t = eE
	b6 = eB
	b7 = eC
	a4 = eD
	goto a4
i:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = be
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ba
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bd
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	goto t
a5:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	ak = eL
	goto a6
a7:
	eN = m.G0
	b8 = eN - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	eO = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	a5 = base.B2i32(eP == 2)
	h = b8
	goto a8
a9:
	if a5 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	al = h + 8
	goto ba
bb:
	m.StepsLeft = b - 1
	eS = Fn11001(m, al)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ba = H
		bb = t
		bc = al
		bd = a4
		be = 0
		goto i
	}
	am = eS
	goto bc
bd:
	eV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = eV
	goto be
bf:
	m.StepsLeft = b - 1
	eX = Fn4967(m, 0, am, an, H, t)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eY = m.G1
	if eY == ca {
		ba = H
		bb = t
		bc = am
		bd = an
		be = ca
		goto i
	}
	a6 = eX
	goto bg
bh:
	e0 = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a6
	e1 = *(*int32)(unsafe.Add(a, _consts[42]))
	a7 = e0
	a8 = e1
	a9 = h + 12
	goto bi
bj:
	cb = 1
	m.StepsLeft = b - 1
	e3 = Fn10856(m, a7, a8, cb, a9)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cb {
		ba = a7
		bb = a8
		bc = a9
		bd = an
		be = 2
		goto i
	}
	goto s
bk:
	m.G0 = h + 16
	goto t
P:
	cd = 1
	if uint32(E) <= uint32(cd) {
		goto bl
	}
	ce = E
bm:
	J = base.B2i32(e&1 == 0)
	d = ce
	goto Q
bl:
	ce = cd
	goto bm
R:
	cf = fh
	goto S
T:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 2) != 0 {
		goto bn
	}
bo:
	f3 = m.G1
	if f3 == 0 {
		goto bp
	}
	bk = J
bq:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	aA = bk
bs:
	gP = m.G1
	if gP == 0 {
		goto bt
	}
	cA = aA
	goto U
bn:
	ap = 0
	fj = m.G1
	if fj == 2 {
		goto bu
	}
	K = c
	cg = ap
	ch = ap
bv:
	fr = m.G1
	if fr == 2 {
		goto bw
	}
	aq = ap
bx:
	fy = m.G1
	if fy == 0 {
		goto by
	}
	u = cg
	bg = ch
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	ar = bg
	cl = ap
bB:
	fJ = m.G1
	if fJ == 0 {
		goto bC
	}
	as = K
bD:
	fK = m.G1
	cm = 0
	if base.B2i32(fK == cm)|base.B2i32(aq == cm) != 0 {
		goto bE
	}
	cn = as
bF:
	fN = m.G1
	if fN == 0 {
		goto b
	}
	L = cn
bG:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(aq == 1) != 0 {
		goto bH
	}
bI:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aq == 2) != 0 {
		goto bJ
	}
b:
	fS = m.G1
	if fS == 0 {
		goto bK
	}
u:
	f2 = m.G1
	if f2 == 1 {
		k = J
		l = e
		n = d
		o = c
		p = 2
		goto a
	}
	goto bo
bu:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 12
	fn = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(bf)))
	fp = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	K = fo
	cg = fq
	ch = fp
	goto bv
j:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = bi
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = u
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 12
	goto u
bw:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 4
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	aq = fx
	goto bx
by:
	fz = m.G0
	ci = fz - 16
	m.G0 = ci
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	u = ci
	bg = base.B2i32(fA != 1)
	goto bz
bA:
	if bg != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fC = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	if fC == 0 {
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, _consts[57]))
	fE = *(*int32)(unsafe.Add(a, _consts[52]))
	fF = *(*int32)(unsafe.Add(a, uint32(fE+608)))
	if fF != 0 {
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(K+16))))
	if fG&8 != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fH = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	fI = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	cj = 9
	if fD&cj == cj {
		goto bL
	}
	ck = 45568
bM:
	ar = ck
	cl = fI
	goto bB
bL:
	ck = 111104
	goto bM
bC:
	if cl != 0 {
		L = K
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	as = u + 8
	goto bD
bE:
	m.StepsLeft = b - 1
	fL = Fn10079(m, 2765, as)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		bh = as
		bi = 0
		goto j
	}
	cn = fL
	goto bF
bH:
	m.StepsLeft = b - 1
	Fn5568(m, L)
	a = m.M
	b = m.StepsLeft
	co = 1
	fP = m.G1
	if fP == co {
		bh = L
		bi = co
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5647(m, L, ar)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		bh = L
		bi = 2
		goto j
	}
	goto b
bK:
	m.G0 = u + 16
	goto u
bp:
	cp = 1
	cZ = base.I64_extend_i32_u(cp) * base.I64_extend_i32_u(d)
	cq = base.I32_wrap_i64(cZ)
	if uint32(cp|d) < 65536 {
		at = cq
		goto bN
	}
	if base.I32_wrap_i64(int64(uint64(cZ)>>32)) != 0 {
		goto bO
	}
	cr = cq
bP:
	at = cr
bN:
	m.StepsLeft = b - 1
	v = Fn12590(m, at)
	a = m.M
	b = m.StepsLeft
	if v == 0 {
		goto k
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(v-4))))
	if f4&3 == 0 {
		goto k
	}
	if at == 0 {
		goto k
	}
	base.MemoryFill(m, v, int32(0), at)
k:
	if v != 0 {
		j = v
		S = e
		aJ = d
		T = c
		goto f
	}
	bk = v
	goto bq
bO:
	cr = -1
	goto bP
br:
	au = 0
	f6 = m.G1
	if f6 == 2 {
		goto bQ
	}
	N = c
	aw = 107008
	cs = au
	ct = au
bR:
	gf = m.G1
	if gf == 2 {
		goto bS
	}
	ax = au
bT:
	gm = m.G1
	if gm == 0 {
		goto bU
	}
	bl = au
	w = cs
	x = ct
bV:
	gr = m.G1
	if gr == 0 {
		goto bW
	}
	cv = bl
bX:
	gv = m.G1
	if gv == 0 {
		goto bY
	}
	ay = N
bZ:
	gw = m.G1
	cw = 0
	if base.B2i32(gw == cw)|base.B2i32(ax == cw) != 0 {
		goto b0
	}
	bm = ay
b1:
	gz = m.G1
	if gz == 0 {
		goto b2
	}
	O = bm
b3:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(ax == 1) != 0 {
		goto b4
	}
b5:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ax == 2) != 0 {
		goto b6
	}
b7:
	P = w
c:
	gE = m.G1
	if gE == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	gO = m.G1
	if gO == 1 {
		k = bk
		l = e
		n = d
		o = c
		p = 3
		goto a
	}
	aA = cy
	goto bs
bQ:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	gc = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(av)+12))
	N = gb
	aw = gc
	cs = ge
	ct = gd
	goto bR
l:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = bo
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bn
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = w
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 16
	cy = 0
	goto v
bS:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ax = gl
	goto bT
bU:
	gn = m.G0
	cu = gn - 16
	m.G0 = cu
	gp = *(*int32)(unsafe.Add(a, _consts[52]))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+608)))
	bl = gq
	w = 1
	x = cu
	goto bV
bW:
	if bl != 0 {
		P = w
		goto c
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if gs&8 != 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gt = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	if gt == 0 {
		P = w
		goto c
	}
	m.StepsLeft = b - 1
	gu = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	cv = gu
	goto bX
bY:
	if cv != 0 {
		O = N
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	ay = x + 8
	goto bZ
b0:
	m.StepsLeft = b - 1
	gx = Fn10079(m, 2765, ay)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		bn = ay
		bo = 0
		goto l
	}
	bm = gx
	goto b1
b2:
	P = base.B2i32(bm != 0)
	goto c
b4:
	m.StepsLeft = b - 1
	Fn5568(m, O)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gB = m.G1
	if gB == cx {
		bn = O
		bo = cx
		goto l
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn5647(m, O, aw)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		bn = O
		bo = 2
		goto l
	}
	goto b7
b8:
	m.G0 = x + 16
	cy = P
	goto v
bt:
	cz = base.B2i32(aA == 0)
	if aA == 0 {
		bu = cz
		bv = e
		bw = d
		bx = c
		goto ac
	}
	bt = cz
	aC = e
	z = d
	aD = c
	goto o
V:
	cB = 1
	c0 = base.I64_extend_i32_u(cB) * base.I64_extend_i32_u(d)
	cC = base.I32_wrap_i64(c0)
	if uint32(cB|d) < 65536 {
		aB = cC
		goto b9
	}
	if base.I32_wrap_i64(int64(uint64(c0)>>32)) != 0 {
		goto ca
	}
	cD = cC
cb:
	aB = cD
b9:
	m.StepsLeft = b - 1
	y = Fn12590(m, aB)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto m
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(y-4))))
	if gR&3 == 0 {
		goto m
	}
	if aB == 0 {
		goto m
	}
	base.MemoryFill(m, y, int32(0), aB)
m:
	if y == 0 {
		bt = y
		aC = e
		z = d
		aD = c
		goto o
	}
	j = y
	S = e
	aJ = d
	T = c
	goto f
ca:
	cD = -1
	goto cb
X:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		k = bp
		l = bq
		n = br
		o = bs
		p = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cE = 1
	c1 = base.I64_extend_i32_u(cE) * base.I64_extend_i32_u(z)
	cF = base.I32_wrap_i64(c1)
	if uint32(cE|z) < 65536 {
		aE = cF
		goto cc
	}
	if base.I32_wrap_i64(int64(uint64(c1)>>32)) != 0 {
		goto cd
	}
	cG = cF
ce:
	aE = cG
cc:
	m.StepsLeft = b - 1
	A = Fn12590(m, aE)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		goto n
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(A-4))))
	if gW&3 == 0 {
		goto n
	}
	if aE == 0 {
		goto n
	}
	base.MemoryFill(m, A, int32(0), aE)
n:
	if A != 0 {
		j = A
		S = aC
		aJ = z
		T = aD
		goto f
	}
	cH = A
	goto ab
cd:
	cG = -1
	goto ce
ad:
	cI = 0
	gY = m.G1
	if gY == 2 {
		goto cf
	}
	cJ = cI
cg:
	g5 = m.G1
	if g5 == 2 {
		goto ch
	}
	Q = cI
ci:
	hc = m.G1
	if hc == 0 {
		goto cj
	}
	aF = cJ
ck:
	he = m.G1
	if he == 0 {
		goto cl
	}
	R = aF
cm:
	hg = m.G1
	if R != 0 {
		goto cn
	}
	cK = 1
co:
	if cK != 0 {
		goto cp
	}
	cN = R
cq:
	hl = m.G1
	if hl == 0 {
		goto cr
	}
	aG = cN
cs:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(Q == 1) != 0 {
		goto ct
	}
cu:
	bA = aG
cv:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(Q == 2) != 0 {
		goto cw
	}
cx:
	hs = m.G1
	if hs == 0 {
		goto cy
	}
	cP = bA
cz:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(Q == 3) != 0 {
		goto cA
	}
cB:
	hv = m.G1
	if hv == 0 {
		goto cC
	}
cD:
	hG = m.G1
	if hG == 1 {
		k = bu
		l = bv
		n = bw
		o = bx
		p = 5
		goto a
	}
	goto ae
cf:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cJ = g4
	goto cg
d:
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = aI
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	cQ = 4
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA + cQ
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = aH
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + cQ
	goto cD
ch:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	Q = hb
	goto ci
cj:
	m.StepsLeft = b - 1
	hd = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	aF = hd
	goto ck
cl:
	if aF != 0 {
		cP = aF
		goto cz
	}
	m.StepsLeft = b - 1
	hf = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	R = base.B2i32(hf == 0)
	goto cm
cn:
	cK = hg
	goto co
cp:
	hh = m.G1
	cL = 0
	if base.B2i32(hh == cL)|base.B2i32(Q == cL) != 0 {
		goto cE
	}
	by = R
cF:
	hk = m.G1
	if hk == 0 {
		bA = by
		goto cv
	}
	cN = by
	goto cq
cE:
	cM = 0
	m.StepsLeft = b - 1
	hi = Fn10079(m, 2745, cM)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		aH = R
		aI = cM
		goto d
	}
	by = hi
	goto cF
cr:
	hm = *(*int32)(unsafe.Add(a, _consts[54]))
	aG = hm
	goto cs
ct:
	bz = 1
	m.StepsLeft = b - 1
	ho = Fn12537(m, 16999100, 34, bz, aG)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == bz {
		aH = aG
		aI = bz
		goto d
	}
	goto cu
cw:
	cO = 1
	m.StepsLeft = b - 1
	Fn12443(m, cO)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == cO {
		aH = bA
		aI = 2
		goto d
	}
	goto cx
cy:
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		aH = cP
		aI = 3
		goto d
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if j == 0 {
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j-4)))
	cS = cR & 3
	if cS == 1 {
		goto w
	}
	cT = -8
	if cS != 0 {
		goto cG
	}
	cU = cT
cH:
	cV = cR&cT + cU
cI:
	bB = S & 1
	bC = cV
	goto ah
w:
	cV = 0
	goto cI
cG:
	cU = -4
	goto cH
ai:
	cW = 0
	m.StepsLeft = b - 1
	Fn5714(m, T, bC, cW, cW, bB)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		k = j
		l = bB
		n = bC
		o = T
		p = 6
		goto a
	}
	goto aj
ak:
	m.G0 = g + 16
	m.StepsLeft = b
	return j
}
func Fn5593(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, u, br, bs, bt, bu, bv, N, b, aF, l int32
	var aG, bw, bx, by, bz, bA, bB, bC, n, bD, bE, aH, bF, O, v, c int32
	var bG, bH, w, bI, aI, bJ, aJ, P, bK, bL, bM, bN, bO, Q, bP, bQ int32
	var bR, bS, g, aK, aL, aM, bT, bU, bV, bW, bX, bY, bZ, aN, b0, af int32
	var x, b1, b2, b3, b4, b5, R, ag, k, b6, aO, b7, b8, ah, b9, S int32
	var aP, ai, ca, aQ, j, cb, cc, cd, ce, cf, cg, ch, T, ci, cj, ck int32
	var aR, cl, U, cm, aS, cn, co, cp, aj, cq, aT, V, W, cr, cs, aU int32
	var ct, X, cu, y, ak, o, aV, cv, cw, aW, aX, aY, aZ, a0, al, cx int32
	var cy, a1, h, cz, Y, cA, a2, a3, cB, am, an, ao, a4, cC, cD, cE int32
	var p, cF, a5, ap, aq, a6, a7, ar, cG, a8, q, r, s, as, at, au int32
	var cH, cI, cJ, t, z, av, cK, Z, cL, cM, cN, cO, cP, A, cQ, cR int32
	var cS, cT, cU, B, e, a9, ba, bb, cV, cW, cX, cY, cZ, c0, c1, bc int32
	var c2, c3, C, aw, c4, c5, aa, bd, c6, be, ax, i, ay, az, c7, bf int32
	var c8, c9, aA, da, D, bg, aB, db, dc, bh, f, dd, de, df, dg, dh int32
	var di, dj, E, dk, dl, dm, bi, dn, aC, do, ab, dp, dq, dr, ds, dt int32
	var ac, du, dv, bj, dw, ad, dx, dy, aD, aE, dz, dA, dB, F, G, H int32
	var I, J, dC, dD, dE, dF, dG, dH, K, dI, dJ, dK int32
	var bk, ae, dL, bl, dM int64
	L = 0
	bm = m.G1
	if bm == 2 {
		goto j
	}
	N = l0
	b = l1
	aF = L
	l = L
	aG = L
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	n = L
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	O = N
	v = aF
	c = aG
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	w = O
q:
	bI = m.G1
	if w != 0 {
		goto r
	}
	aI = 1
s:
	if aI != 0 {
		goto t
	}
	aS = w
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	V = aS
	W = v
w:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	X = V
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	aW = X
	aX = W
	aY = l
A:
	aZ = aW
	a0 = aX
	al = aY
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	as = aZ
	at = a0
	au = al
D:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
F:
	cJ = m.G1
	if cJ == 0 {
		goto G
	}
	t = as
	z = at
	av = au
H:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
	aC = av
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	aD = aC
	aE = c
L:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(n == 4) != 0 {
		goto M
	}
N:
	dB = m.G1
	if dB == 0 {
		goto O
	}
a:
	m.StepsLeft = d
	return
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	N = br
	b = bv
	aF = bs
	l = bt
	aG = bu
	goto k
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = J
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(K))) = F
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = I
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	m.StepsLeft = d
	return
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = bC
	goto m
n:
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	aH = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	O = bF
	v = aH
	c = bE
	goto o
p:
	if O != 0 {
		t = O
		z = v
		av = l
		goto H
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	w = base.B2i32(bH&128 == 0)
	goto q
r:
	aI = bI
	goto s
t:
	bJ = m.G1
	aJ = 0
	if base.B2i32(bJ == aJ)|base.B2i32(n == aJ) != 0 {
		goto P
	}
	U = w
Q:
	cm = m.G1
	if cm == 0 {
		goto R
	}
	aS = U
	goto u
P:
	P = 0
	bK = m.G1
	if bK == 2 {
		goto S
	}
	g = b
	aK = P
	aL = P
	aM = P
T:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	aN = P
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	af = aK
	x = aM
X:
	b1 = m.G1
	if b1 == 0 {
		goto Y
	}
	R = af
	ag = aL
	k = x
Z:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(aN == aO) != 0 {
		goto aa
	}
	ah = R
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
	aQ = k
ad:
	j = aQ
c:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G1
	if cl == 1 {
		F = w
		G = v
		H = l
		I = c
		J = 0
		goto d
	}
	U = aR
	goto Q
S:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	g = bP
	aK = bQ
	aL = bS
	aM = bR
	goto T
af:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(T))) = g
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ag
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 16
	aR = 0
	goto g
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aN = bZ
	goto V
W:
	af = g & 3
	x = 0
	goto X
Y:
	if af != 0 {
		j = x
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(g) < uint32(b2) {
		j = x
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(b3) < uint32(g) {
		j = x
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	R = b5
	ag = b4
	k = 0
	goto Z
aa:
	m.StepsLeft = d - 1
	b7 = Fn12548(m, g, R, ag, 4, 2734)
	a = m.M
	d = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto af
	}
	ah = b7
	goto ab
ac:
	if ah == 0 {
		j = k
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(ah)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(S+18))))
	if aP == 0 {
		j = k
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if uint32(g) < uint32(ai) {
		j = k
		goto c
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(S+16))))
	if uint32(ca*aP+ai) <= uint32(g) {
		j = k
		goto c
	}
	bk = *(*int64)(unsafe.Add(a, uint32(S+8)))
	aQ = base.B2i32(uint64(bk*base.I64_extend_i32_u(g-ai)&281474976710655) < uint64(bk))
	goto ad
ae:
	aR = j
	goto g
R:
	if U != 0 {
		aZ = U
		a0 = v
		al = l
		goto B
	}
	goto a
v:
	co = *(*int32)(unsafe.Add(a, uint32(c+536)))
	if uint32(b) < uint32(co) {
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c+540)))
	if uint32(cp) < uint32(b) {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+524)))
	if aj != 0 {
		goto ag
	}
	aT = 0
ah:
	V = aT
	W = aj + 8
	goto w
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	aT = cq
	goto ah
x:
	m.StepsLeft = d - 1
	cs = Fn12548(m, b, W, V, 4, 2734)
	a = m.M
	d = m.StepsLeft
	aU = 1
	ct = m.G1
	if ct == aU {
		F = V
		G = W
		H = l
		I = c
		J = aU
		goto d
	}
	X = cs
	goto y
z:
	if X == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if y == 0 {
		goto a
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(y+18))))
	if ak == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if uint32(b) < uint32(o) {
		goto a
	}
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(y+16))))
	cv = base.B2i32(uint32(o+aV*ak) <= uint32(b))
	if uint32(o+aV*ak) <= uint32(b) {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(y+8)))
	cw = base.B2i32(uint64(ae) <= uint64(base.I64_extend_i32_u(b-o)*ae&281474976710655))
	if uint64(ae) <= uint64(base.I64_extend_i32_u(b-o)*ae&281474976710655) {
		goto a
	}
	aW = cw
	aX = cv
	aY = o
	goto A
C:
	cy = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = cy & 31
	if a1 == 0 {
		goto a
	}
	if a1 == 29 {
		goto a
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	cz = base.B2i32(h&256 == 0)
	if h&256 == 0 {
		q = h
		r = cz
		s = al
		goto e
	}
	Y = b & -65536
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	a2 = 0
	a3 = base.B2i32(cA == a2)
	if a3 == a2 {
		goto ai
	}
	cD = base.B2i32(h&64 == 0)
	if h&64 == 0 {
		q = cD
		r = Y
		s = a3
		goto e
	}
	cE = *(*int32)(unsafe.Add(a, uint32(Y)))
	p = cE
aj:
	dL = *(*int64)(unsafe.Add(a, uint32(p+8)))
	cF = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a5 = base.I32_wrap_i64(int64(uint64(dL*base.I64_extend_i32_u(b-cF)) >> 48))
	ap = int32(1) << (uint(a5) % 32)
	aq = int32(uint32(a5)>>3)&8188 + p + 1852
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if ap&a6 != 0 {
		q = p
		r = aq
		s = ap
		goto e
	}
	a7 = int32(int64(a6) | int64(ap))
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7
	ar = p + 24
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	a8 = cG + 1
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(a8)
	q = ar
	r = a8
	s = a7
e:
	as = q
	at = r
	au = s
	goto D
ai:
	cB = base.B2i32(h&64 == 0)
	if h&64 == 0 {
		q = h
		r = Y
		s = cB
		goto e
	}
	am = 0
	an = base.B2i32(h&128 == am)
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ao+36)))
	cC = base.B2i32(an&base.B2i32(c != a4) == am)
	if an&base.B2i32(c != a4) == am {
		p = ao
		goto aj
	}
	q = ao
	r = cC
	s = an
	goto e
E:
	m.StepsLeft = d - 1
	Fn5586(m, c, b)
	a = m.M
	d = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		F = as
		G = at
		H = au
		I = c
		J = 2
		goto d
	}
	goto F
G:
	m.StepsLeft = d
	return
I:
	Z = 0
	cL = m.G1
	if cL == 2 {
		goto ak
	}
	B = c
	e = b
	a9 = Z
	ba = Z
	bb = Z
al:
	cV = m.G1
	if cV == 2 {
		goto am
	}
	bc = Z
an:
	c2 = m.G1
	if c2 == 0 {
		goto ao
	}
	C = a9
	aw = ba
ap:
	c4 = m.G1
	if c4 == 0 {
		goto aq
	}
	ax = B
	i = C
	ay = aw
	az = bb
ar:
	c7 = m.G1
	bf = 0
	if base.B2i32(c7 == bf)|base.B2i32(bc == bf) != 0 {
		goto as
	}
	aA = ax
at:
	da = m.G1
	if da == 0 {
		goto au
	}
	bh = i
av:
	f = bh
b:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dn = m.G1
	if dn == 1 {
		F = t
		G = z
		H = av
		I = c
		J = 3
		goto d
	}
	aC = bi
	goto J
ak:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 20
	cP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(A)+16))
	B = cQ
	e = cR
	a9 = cU
	ba = cS
	bb = cT
	goto al
ax:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ax
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = i
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	bi = 0
	goto h
am:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bc = c1
	goto an
ao:
	c3 = *(*int32)(unsafe.Add(a, uint32(B+536)))
	C = 0
	aw = base.B2i32(uint32(e) < uint32(c3))
	goto ap
aq:
	if aw != 0 {
		f = C
		goto b
	}
	if e&3 != 0 {
		f = C
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(B+540)))
	if uint32(c5) < uint32(e) {
		f = C
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B+524)))
	bd = 0
	if aa != 0 {
		goto ay
	}
	be = bd
az:
	ax = aa
	i = bd
	ay = aa + 8
	az = be
	goto ar
ay:
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	be = c6
	goto az
as:
	m.StepsLeft = d - 1
	c8 = Fn12548(m, e, ay, az, 4, 2734)
	a = m.M
	d = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ax
	}
	aA = c8
	goto at
au:
	if aA == 0 {
		f = i
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(aA)))
	if D == 0 {
		f = i
		goto b
	}
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(D+18))))
	if bg == 0 {
		f = i
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if uint32(e) < uint32(aB) {
		f = i
		goto b
	}
	db = int32(*(*uint16)(unsafe.Add(a, uint32(D+16))))
	if uint32(db*bg+aB) <= uint32(e) {
		f = i
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(D+8)))
	if uint64(bl) <= uint64(bl*base.I64_extend_i32_u(e-aB)&281474976710655) {
		f = i
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = int32(base.Ui32(int32(-1610612738)) >> (uint(dc) % 32))
	goto av
aw:
	bi = f & 1
	goto h
K:
	if aC == 0 {
		goto a
	}
	ab = 0
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if dp == ab {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+36)))
	if dr == c {
		goto i
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if ds&128 == 0 {
		ad = ab
		goto f
	}
i:
	dt = *(*int32)(unsafe.Add(a, uint32(c+1340)))
	if dt == 0 {
		ad = ab
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ac+28))))
	if du&1 == 0 {
		ad = ab
		goto f
	}
	dM = *(*int64)(unsafe.Add(a, uint32(ac+8)))
	dv = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	bj = base.I32_wrap_i64(int64(uint64(dM*base.I64_extend_i32_u(b-dv)) >> 48))
	dw = *(*int32)(unsafe.Add(a, uint32(ac+int32(uint32(bj)>>3)&8188+316)))
	ad = base.B2i32(int32(uint32(dw)>>(uint(bj)%32))&1 == 0)
f:
	if ad != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	dy = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aD = dy
	aE = dx
	goto L
M:
	m.StepsLeft = d - 1
	m.T0[aD].(func(*base.Module, int32, int32))(m, b, aE)
	a = m.M
	d = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		F = t
		G = z
		H = aD
		I = aE
		J = 4
		goto d
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(z))) = t
	goto a
}
func Fn5693(m *base.Module, l0 int32, l1 int32, l2 float64, l3 float64, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, bO, bP, bQ, bR, bS, g, bT, bU, bV, bW, bX, bY, k, L, q int32
	var aR, af, ag, bZ, b0, b1, b2, b3, b4, b5, l, b6, b7, aS, c, b8 int32
	var aT, r, b9, ca, cb, cc, cd, ce, cf, j, cg, ch, ci, cj, ck, cl int32
	var cm, cn, aU, co, cp, aV, ah, cq, ai, aW, aj, ak, cr, aX, cs, aY int32
	var s, ct, cu, cv, cw, cx, aZ, cy, cz, cA, cB, cC, al, cD, e, cE int32
	var am, cF, cG, cH, n, cI, cJ, cK, cL, a0, a1, a2, a3, cM, an, a4 int32
	var cN, cO, N, ao, cP, a5, cQ, cR, cS, cT, cU, O, cV, cW, cX, cY int32
	var ap, aq, t, a6, cZ, c0, c1, c2, c3, c4, c5, a7, c6, c7, ar, as int32
	var c8, a8, c9, da, a9, db, dc, dd, de, df, dg, dh, P, di, dj, dk int32
	var ba, bb, dl, bc, dm, u, v, dn, at, do, bd, Q, dp, dq, be, bf int32
	var bg, bh, dr, au, bi, ds, dt, R, S, av, du, bj, dv, dw, dx, dy int32
	var dz, T, dA, dB, dC, dD, aw, ax, w, bk, dE, dF, dG, dH, dI, dJ int32
	var dK, bl, dL, dM, ay, az, dN, bm, dO, dP, bn, dQ, dR, dS, dT, dU int32
	var dV, dW, U, dX, dY, dZ, bo, d0, bp, d1, x, y, bq, d2, br, d3 int32
	var d4, bs, bt, bu, bv, d5, aA, bw, d6, d7, V, W, aB, d8, bx, d9 int32
	var ea, eb, ec, ed, X, ee, ef, eg, eh, aC, aD, z, by, ei, ej, ek int32
	var el, em, en, eo, bz, ep, eq, aE, aF, er, bA, es, et, bB, eu, ev int32
	var ew, ex, ey, ez, eA, Y, eB, eC, eD, bC, eE, bD, eF, A, o, Z int32
	var eG, eH, bE, bF, bG, bH, eI, aG, eJ, aH, eK, eL, aI, aJ, eM, bI int32
	var eN, eO, eP, eQ, eR, aa, eS, eT, eU, eV, aK, aL, ab, bJ, eW, eX int32
	var eY, eZ, e0, e1, e2, bK, e3, e4, aM, aN, e5, bL, e6, e7, e8, e9 int32
	var fa, fb, fc, fd, fe, ac, ff, fg, fh, fi, fj, fk, B, C, D, E int32
	var F, G, fl, fm, fn, fo, fp, fq, h, fr, fs, ft int32
	var fu, fv, fw, f, p, aO, fx, d, bM, aP, i, bN, aQ, ad, ae, fy float64
	var H, I, J float64
	_ = e6
	K = 0
	bO = m.G1
	if bO == 2 {
		goto o
	}
	k = l0
	L = l1
	f = l2
	p = l3
	q = l4
	aR = K
	aO = float64(0)
	af = K
	ag = K
p:
	bZ = m.G1
	if bZ == 2 {
		goto q
	}
	l = K
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	c = aR
t:
	b8 = m.G1
	aT = 0
	if base.B2i32(b8 == aT)|base.B2i32(l == aT) != 0 {
		goto u
	}
	e = af
v:
	cE = m.G1
	if cE != 0 {
		goto w
	}
	am = base.B2i32(e == 0)
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	d = aO
	n = am
z:
	cI = m.G1
	if cI == 0 {
		goto A
	}
	N = k
	ao = L
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	bc = N
D:
	dm = m.G1
	if dm == 0 {
		goto a
	}
	u = bc
	v = ao
E:
	dn = m.G1
	if dn != 0 {
		goto F
	}
	at = base.B2i32(q == 0)
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	Q = at
I:
	dp = m.G1
	if dp == 0 {
		goto J
	}
	R = u
	S = v
	aP = p
	av = Q
K:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 2) != 0 {
		goto L
	}
	bp = R
M:
	d1 = m.G1
	if d1 == 0 {
		goto a
	}
	x = bp
	y = S
	i = aP
	bq = av
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	V = x
	W = y
	aQ = f
	aB = bq
P:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	bD = V
R:
	eF = m.G1
	if eF == 0 {
		goto a
	}
	A = bD
	o = W
	ad = aQ
	ae = i
	Z = aB
d:
	eG = m.G1
	if eG == 0 {
		goto S
	}
	aH = Z
T:
	eK = m.G1
	if eK == 0 {
		goto U
	}
	aI = A
	aJ = aH
V:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 4) != 0 {
		goto W
	}
f:
	fj = m.G1
	if fj == 0 {
		goto X
	}
a:
	fk = m.G1
	if fk == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 48
	bS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	fu = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fv = *(*float64)(unsafe.Add(a, uint32(g)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fw = *(*float64)(unsafe.Add(a, uint32(g)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = bT
	L = bY
	f = fu
	p = fv
	q = bU
	aR = bV
	aO = fw
	af = bW
	ag = bX
	goto p
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = G
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = H
	*(*float64)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = c
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = F
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 48
	m.StepsLeft = b
	return
q:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	l = b5
	goto r
s:
	b7 = m.G0
	aS = b7 - 128
	m.G0 = aS
	c = aS
	goto t
u:
	r = 0
	b9 = m.G1
	if b9 == 2 {
		goto aa
	}
	j = k
ab:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ac
	}
	aU = r
ad:
	if base.B2i32(cg == 0)|base.B2i32(aU == 0) != 0 {
		goto ae
	}
af:
	cp = m.G1
	if cp == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cD = m.G1
	if cD == 1 {
		B = k
		C = L
		H = f
		I = p
		D = q
		J = aO
		E = af
		F = ag
		G = 0
		goto b
	}
	e = al
	goto v
aa:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	j = cf
	goto ab
ah:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aZ
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = j
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aZ
	al = 0
	goto e
ac:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aU = cn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn12405(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ah
	}
	goto af
ag:
	m.StepsLeft = b - 1
	aV = Fn12568(m, j, 61)
	a = m.M
	b = m.StepsLeft
	if j == aV {
		goto ai
	}
	ah = aV - j
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah+j))))
	if cq != 0 {
		s = r
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, _consts[63]))
	if ai == 0 {
		s = r
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aW == 0 {
		s = r
		goto c
	}
	aj = aW
	ak = ai + 4
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cr = Fn12578(m, j, aj, ah)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto ak
	}
al:
	aY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aY != 0 {
		aj = aY
		ak = ak + 4
		goto aj
	}
	s = r
c:
	al = s
	goto e
ai:
	al = 0
	goto e
am:
	s = aX + 1
	goto c
ak:
	aX = aj + ah
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if cs == 61 {
		goto am
	}
	goto al
w:
	am = ag
	goto x
y:
	if am != 0 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if cG == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	fx = Fn10440(m, e, c+124)
	a = m.M
	b = m.StepsLeft
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	d = fx
	n = base.B2i32(cH == 0)
	goto z
A:
	if n == 0 {
		goto an
	}
ao:
	cL = m.G0
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a0 != 0 {
		an = a0
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cL-16)+12)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		an = a2
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	an = cM
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(an+312)))
	cN = base.B2i32(a4&-3 == 0)
	if a4&-3 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	cO = *(*int32)(unsafe.Add(a, _consts[54]))
	N = cO
	ao = cN
	goto B
an:
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+124))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cK == 0 {
		u = k
		v = L
		goto E
	}
	goto ao
C:
	a5 = 0
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	ap = N
	aq = 17001309
	t = c
	a6 = a5
aq:
	cZ = m.G1
	if cZ == 2 {
		goto ar
	}
	a7 = a5
as:
	c6 = m.G1
	if c6 == 0 {
		goto at
	}
	as = a6
au:
	c8 = m.G1
	a8 = 0
	if base.B2i32(c8 == a8)|base.B2i32(a7 == a8) != 0 {
		goto av
	}
	a9 = t
aw:
	db = m.G1
	if db == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = 1
	dl = m.G1
	if dl == bb {
		B = N
		C = ao
		H = f
		I = p
		D = q
		J = d
		E = e
		F = n
		G = bb
		goto b
	}
	bc = ba
	goto D
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(O)))
	cW = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ap = cV
	aq = cW
	t = cX
	a6 = cY
	goto aq
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	ba = 0
	goto h
ar:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a7 = c5
	goto as
at:
	c7 = m.G0
	ar = c7 - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = t
	as = ar
	goto au
av:
	m.StepsLeft = b - 1
	c9 = Fn12297(m, ap, aq, t)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto ay
	}
	a9 = c9
	goto aw
ax:
	m.G0 = as + 16
	ba = a9
	goto h
F:
	at = q
	goto G
H:
	if at == 0 {
		goto az
	}
aA:
	Q = base.B2i32(base.F64_ge(f, d) == 0)
	goto I
az:
	bd = base.F64_eq(d, float64(0))
	if bd != 0 {
		A = u
		o = v
		ad = f
		ae = p
		Z = bd
		goto d
	}
	goto aA
J:
	if Q != 0 {
		x = u
		y = v
		i = p
		bq = Q
		goto N
	}
	dq = m.G0
	be = *(*int32)(unsafe.Add(a, _consts[4]))
	if be != 0 {
		au = be
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(dq-16)+12)) = bf
	bg = 0
	bh = *(*int32)(unsafe.Add(a, uint32(bf+28)))
	if bh == bg {
		au = bg
		goto i
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	au = dr
i:
	bi = *(*int32)(unsafe.Add(a, uint32(au+312)))
	ds = base.B2i32(bi&-3 == 0)
	if bi&-3 == 0 {
		goto a
	}
	bM = *(*float64)(unsafe.Add(a, uint32(v)))
	*(*float64)(unsafe.Add(a, uint32(c+104))) = f
	*(*float64)(unsafe.Add(a, uint32(c+96))) = bM
	*(*float64)(unsafe.Add(a, uint32(c)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = u
	dt = *(*int32)(unsafe.Add(a, _consts[54]))
	R = dt
	S = c + 80
	aP = bM
	av = ds
	goto K
L:
	bj = 0
	dv = m.G1
	if dv == 2 {
		goto aB
	}
	aw = R
	ax = 17009929
	w = S
	bk = bj
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	bl = bj
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	az = bk
aG:
	dN = m.G1
	bm = 0
	if base.B2i32(dN == bm)|base.B2i32(bl == bm) != 0 {
		goto aH
	}
	bn = w
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d0 = m.G1
	if d0 == 1 {
		B = R
		C = S
		H = f
		I = aP
		D = av
		J = d
		E = e
		F = n
		G = 2
		goto b
	}
	bp = bo
	goto M
aB:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aw = dA
	ax = dB
	w = dC
	bk = dD
	goto aC
aK:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bo = 0
	goto j
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bl = dK
	goto aE
aF:
	dM = m.G0
	ay = dM - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = w
	az = ay
	goto aG
aH:
	m.StepsLeft = b - 1
	dO = Fn12297(m, aw, ax, w)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aK
	}
	bn = dO
	goto aI
aJ:
	m.G0 = az + 16
	bo = bn
	goto j
O:
	br = base.F64_eq(i, float64(0))
	if br != 0 {
		A = x
		o = y
		ad = f
		ae = i
		Z = br
		goto d
	}
	d3 = base.B2i32(base.F64_lt(i, d) == 0)
	if base.F64_lt(i, d) == 0 {
		A = x
		o = y
		ad = f
		ae = i
		Z = d3
		goto d
	}
	d4 = m.G0
	bs = *(*int32)(unsafe.Add(a, _consts[4]))
	if bs != 0 {
		aA = bs
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d4-16)+12)) = bt
	bu = 0
	bv = *(*int32)(unsafe.Add(a, uint32(bt+28)))
	if bv == bu {
		aA = bu
		goto k
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	aA = d5
k:
	bw = *(*int32)(unsafe.Add(a, uint32(aA+312)))
	d6 = base.B2i32(bw&-3 == 0)
	if bw&-3 == 0 {
		goto a
	}
	bN = *(*float64)(unsafe.Add(a, uint32(y)))
	*(*float64)(unsafe.Add(a, uint32(c+72))) = i
	*(*float64)(unsafe.Add(a, uint32(c - -64))) = bN
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	d7 = *(*int32)(unsafe.Add(a, _consts[54]))
	V = d7
	W = c + 48
	aQ = bN
	aB = d6
	goto P
Q:
	bx = 0
	d9 = m.G1
	if d9 == 2 {
		goto aL
	}
	aC = V
	aD = 17009857
	z = W
	by = bx
aM:
	ei = m.G1
	if ei == 2 {
		goto aN
	}
	bz = bx
aO:
	ep = m.G1
	if ep == 0 {
		goto aP
	}
	aF = by
aQ:
	er = m.G1
	bA = 0
	if base.B2i32(er == bA)|base.B2i32(bz == bA) != 0 {
		goto aR
	}
	bB = z
aS:
	eu = m.G1
	if eu == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eE = m.G1
	if eE == 1 {
		B = V
		C = W
		H = aQ
		I = i
		D = aB
		J = d
		E = e
		F = n
		G = 3
		goto b
	}
	bD = bC
	goto R
aL:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(X)))
	ef = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aC = ee
	aD = ef
	z = eg
	by = eh
	goto aM
aU:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aF
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 16
	bC = 0
	goto l
aN:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bz = eo
	goto aO
aP:
	eq = m.G0
	aE = eq - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = z
	aF = aE
	goto aQ
aR:
	m.StepsLeft = b - 1
	es = Fn12297(m, aC, aD, z)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto aU
	}
	bB = es
	goto aS
aT:
	m.G0 = aF + 16
	bC = bB
	goto l
S:
	eH = m.G0
	bE = *(*int32)(unsafe.Add(a, _consts[4]))
	if bE != 0 {
		aG = bE
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(eH-16)+12)) = bF
	bG = 0
	bH = *(*int32)(unsafe.Add(a, uint32(bF+28)))
	if bH == bG {
		aG = bG
		goto m
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	aG = eI
m:
	eJ = *(*int32)(unsafe.Add(a, uint32(aG+312)))
	aH = base.B2i32(eJ&-3 == 0)
	goto T
U:
	if aH != 0 {
		goto f
	}
	fy = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(c+32))) = fy
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	eL = *(*int32)(unsafe.Add(a, _consts[54]))
	aI = eL
	aJ = c + 16
	goto V
W:
	bI = 0
	eN = m.G1
	if eN == 2 {
		goto aV
	}
	aK = aI
	aL = 17012268
	ab = aJ
	bJ = bI
aW:
	eW = m.G1
	if eW == 2 {
		goto aX
	}
	bK = bI
aY:
	e3 = m.G1
	if e3 == 0 {
		goto aZ
	}
	aN = bJ
a0:
	e5 = m.G1
	bL = 0
	if base.B2i32(e5 == bL)|base.B2i32(bK == bL) != 0 {
		goto a1
	}
a2:
	e8 = m.G1
	if e8 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fi = m.G1
	if fi == 1 {
		B = aI
		C = o
		H = ad
		I = ae
		D = aJ
		J = d
		E = e
		F = n
		G = 4
		goto b
	}
	goto f
aV:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	eT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aK = eS
	aL = eT
	ab = eU
	bJ = eV
	goto aW
a4:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aN
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	goto n
aX:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bK = e2
	goto aY
aZ:
	e4 = m.G0
	aM = e4 - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = ab
	aN = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	e6 = Fn12297(m, aK, aL, ab)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto a4
	}
	goto a2
a3:
	m.G0 = aN + 16
	goto n
X:
	*(*float64)(unsafe.Add(a, uint32(o))) = d
	goto a
Y:
	m.G0 = c + 128
	goto Z
}
func Fn5844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bC, bD, bE, bF, bG, h, bH, bI, bJ, bK, bL, bM, bN, bO, e int32
	var c, t, aT, aU, z, r, o, bP, bQ, bR, bS, bT, bU, bV, u, bW int32
	var bX, aV, al, f, bY, bZ, b0, am, A, an, ao, ap, B, aW, C, D int32
	var aq, E, ar, as, at, F, aX, G, H, au, I, av, aw, ax, J, aY int32
	var K, L, ay, N, az, aA, aB, O, aZ, P, Q, b1, R, b2, a0, b3 int32
	var b4, b5, S, s, b6, a1, b7, b8, v, b9, p, w, g, ca, x, aC int32
	var a2, a3, a4, a5, a6, i, j, k, l, cb, cc, T, cd, a7, ce, cf int32
	var cg, ch, ci, U, cj, ck, cl, cm, aD, aE, y, a8, cn, co, cp, cq int32
	var cr, cs, ct, a9, cu, cv, aF, aG, cw, ba, cx, cy, bb, cz, cA, cB int32
	var cC, cD, cE, cF, V, cG, cH, cI, bc, bd, cJ, be, cK, W, bf, bg int32
	var bh, bi, cL, X, bj, bk, cM, aH, bl, bm, cN, cO, bn, aI, aJ, Y int32
	var Z, cP, bo, cQ, cR, cS, cT, cU, cV, cW, aK, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, bp, c5, c6, bq, c7, c8, c9, da, db, dc, dd, br, de int32
	var df, dg, dh, di, bs, dj, aL, dk, dl, aM, bt, dm, bu, bv, dn, bw int32
	var d, do, aN, aO, dp, bx, dq, dr, ds, dt, du, aa, dv, dw, dx, dy int32
	var aP, aQ, ab, by, dz, dA, dB, dC, dD, dE, dF, bz, dG, dH, aR, aS int32
	var dI, bA, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, ac, dS, dT, dU, dV int32
	var dW, bB, dX, dY, ad, ae, af, ag, ah, ai, aj, dZ, d0, d1, d2, d3 int32
	var d4, n, d5, d6, d7 int32
	var ak, d8 int64
	_ = dJ
	q = 0
	bC = m.G1
	if bC == 2 {
		goto o
	}
	e = l0
	c = l1
	t = l2
	aT = q
	aU = q
	z = q
	r = q
	o = q
p:
	bP = m.G1
	if bP == 2 {
		goto q
	}
	u = q
r:
	bW = m.G1
	if bW == 0 {
		goto s
	}
	al = aT
	f = aU
t:
	bY = m.G1
	if bY == 0 {
		goto u
	}
	R = al
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	S = R
	s = z
x:
	b6 = m.G1
	a1 = 0
	if base.B2i32(b6 == a1)|base.B2i32(u == a1) != 0 {
		goto y
	}
	v = S
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	a3 = v
	a4 = s
	a5 = r
	a6 = o
B:
	i = a3
	j = a4
	k = a5
	l = a6
c:
	cb = m.G1
	if cb == 0 {
		goto C
	}
	T = e
D:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(u == 1) != 0 {
		goto E
	}
	be = T
F:
	cK = m.G1
	if cK == 0 {
		goto i
	}
	W = be
	bf = i
	bg = j
	bh = k
	bi = l
G:
	cL = m.G1
	if cL == 0 {
		goto H
	}
	aI = bf
	aJ = bg
	Y = bh
	Z = bi
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(u == 2) != 0 {
		goto J
	}
	aL = aI
K:
	dk = m.G1
	if dk == 0 {
		goto L
	}
	aN = W
	aO = c
M:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto N
	}
i:
	dW = m.G1
	if dW == 0 {
		goto O
	}
b:
	dY = m.G1
	if dY == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
o:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 32
	bG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bH
	c = bO
	t = bI
	aT = bJ
	aU = bK
	z = bL
	r = bM
	o = bN
	goto p
d:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aj
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ai
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 32
	m.StepsLeft = b
	return
q:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	u = bV
	goto r
s:
	bX = m.G0
	aV = bX - 32
	m.G0 = aV
	al = base.B2i32(c == 0)
	f = aV
	goto t
u:
	if al != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	if bZ != 1 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if b0&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if A == 0 {
		C = am
		D = A
		goto e
	}
	if am != A {
		C = am
		D = A
		goto e
	}
	an = e + 1
	ao = 16785012
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if B == 0 {
		C = ap
		D = B
		goto e
	}
	aW = 1
	if ap == B {
		an = an + aW
		ao = ao + aW
		goto R
	}
	C = ap
	D = B
e:
	if D-C == 0 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		G = aq
		H = E
		goto f
	}
	if aq != E {
		G = aq
		H = E
		goto f
	}
	ar = e + 1
	as = 16802228
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if F == 0 {
		G = at
		H = F
		goto f
	}
	aX = 1
	if at == F {
		ar = ar + aX
		as = as + aX
		goto S
	}
	G = at
	H = F
f:
	if H-G == 0 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if I == 0 {
		K = au
		L = I
		goto g
	}
	if au != I {
		K = au
		L = I
		goto g
	}
	av = e + 1
	aw = 16907994
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if J == 0 {
		K = ax
		L = J
		goto g
	}
	aY = 1
	if ax == J {
		av = av + aY
		aw = aw + aY
		goto T
	}
	K = ax
	L = J
g:
	if L-K == 0 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if N == 0 {
		P = ay
		Q = N
		goto h
	}
	if ay != N {
		P = ay
		Q = N
		goto h
	}
	az = e + 1
	aA = 16786476
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if O == 0 {
		P = aB
		Q = O
		goto h
	}
	aZ = 1
	if aB == O {
		az = az + aZ
		aA = aA + aZ
		goto U
	}
	P = aB
	Q = O
h:
	if Q-P == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[58]))
	R = base.B2i32(uint32(c) < uint32(b1))
	goto v
w:
	if R != 0 {
		i = R
		j = z
		k = r
		l = o
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[59]))
	b3 = base.B2i32(uint32(a0) < uint32(c))
	if uint32(a0) < uint32(c) {
		i = b3
		j = z
		k = r
		l = o
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[60]))
	b5 = *(*int32)(unsafe.Add(a, _consts[61]))
	S = b5
	s = b4
	goto x
y:
	m.StepsLeft = b - 1
	b7 = Fn12548(m, c, S, s, 4, 2734)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		ad = e
		ae = c
		af = S
		ag = s
		ah = r
		ai = o
		aj = 0
		goto d
	}
	v = b7
	goto z
A:
	if v == 0 {
		i = v
		j = s
		k = r
		l = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(p+18))))
	if w == 0 {
		i = p
		j = s
		k = w
		l = o
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = base.B2i32(uint32(c) < uint32(g))
	if uint32(c) < uint32(g) {
		i = p
		j = g
		k = w
		l = ca
		goto c
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(p+16))))
	aC = base.B2i32(uint32(x*w+g) <= uint32(c))
	if uint32(x*w+g) <= uint32(c) {
		i = p
		j = g
		k = aC
		l = x
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(p+8)))
	a2 = base.B2i32(uint64(base.I64_extend_i32_u(c-g)*ak&281474976710655) < uint64(ak))
	if uint64(base.I64_extend_i32_u(c-g)*ak&281474976710655) < uint64(ak) {
		W = e
		bf = a2
		bg = g
		bh = aC
		bi = x
		goto G
	}
	a3 = a2
	a4 = g
	a5 = aC
	a6 = x
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	cc = *(*int32)(unsafe.Add(a, _consts[54]))
	T = cc
	goto D
E:
	a7 = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	aD = T
	aE = 17002254
	y = f
	a8 = a7
W:
	cn = m.G1
	if cn == 2 {
		goto X
	}
	a9 = a7
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	aG = a8
aa:
	cw = m.G1
	ba = 0
	if base.B2i32(cw == ba)|base.B2i32(a9 == ba) != 0 {
		goto ab
	}
	bb = y
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bd = 1
	cJ = m.G1
	if cJ == bd {
		ad = T
		ae = c
		af = i
		ag = j
		ah = k
		ai = l
		aj = bd
		goto d
	}
	be = bc
	goto F
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aD = cj
	aE = ck
	y = cl
	a8 = cm
	goto W
ae:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aG
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	bc = 0
	goto j
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	a9 = ct
	goto Y
Z:
	cv = m.G0
	aF = cv - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = y
	aG = aF
	goto aa
ab:
	m.StepsLeft = b - 1
	cx = Fn12297(m, aD, aE, y)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ae
	}
	bb = cx
	goto ac
ad:
	m.G0 = aG + 16
	bc = bb
	goto j
H:
	X = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bj = *(*int32)(unsafe.Add(a, uint32(X+36)))
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if bj == bk {
		goto b
	}
	d8 = *(*int64)(unsafe.Add(a, uint32(X+8)))
	cM = *(*int32)(unsafe.Add(a, uint32(X+4)))
	aH = base.I32_wrap_i64(int64(uint64(d8*base.I64_extend_i32_u(c-cM)) >> 48))
	bl = int32(1) << (uint(aH) % 32)
	bm = int32(uint32(aH)>>5)<<2 + X
	cN = *(*int32)(unsafe.Add(a, uint32(bm+1340)))
	if bl&cN != 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm+1596)))
	bn = bl & cO
	if bn != 0 {
		goto b
	}
	aI = bn
	aJ = aH
	Y = bj
	Z = bk
	goto I
J:
	bo = 0
	cQ = m.G1
	if cQ == 2 {
		goto af
	}
	aK = bo
ag:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ah
	}
	bp = bo
ai:
	if base.B2i32(cX == 0)|base.B2i32(bp == 0) != 0 {
		goto aj
	}
	bq = aK
ak:
	c7 = m.G1
	if c7 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dj = m.G1
	if dj == 1 {
		ad = W
		ae = c
		af = aI
		ag = aJ
		ah = Y
		ai = Z
		aj = 2
		goto d
	}
	aL = bs
	goto K
af:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aK = cW
	goto ag
am:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = 0
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	br = 4
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + br
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aK
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + br
	bs = 0
	goto k
ah:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bp = c4
	goto ai
aj:
	m.StepsLeft = b - 1
	c5 = Fn4224(m)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto am
	}
	bq = c5
	goto ak
al:
	c8 = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	bs = c8
	goto k
L:
	if c == aL {
		goto b
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	bt = dl & 31
an:
	switch bt {
	case 0:
		bw = 16930731
		goto m
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	case 5:
		goto as
	case 6:
		goto at
	case 7:
		goto au
	case 8:
		goto av
	case 9:
		goto aw
	case 10:
		goto ax
	case 11:
		goto ay
	case 12:
		goto az
	case 13:
		goto aA
	case 14:
		goto aB
	case 15:
		goto aC
	default:
	case 17:
		goto aD
	case 18:
		goto aE
	case 19:
		goto aF
	case 20:
		goto aG
	case 21:
		goto aH
	case 22:
		goto aI
	case 26:
		goto aJ
	case 28:
		goto aK
	case 29:
		goto aL
	case 30:
		goto aM
	}
	d = 16837796
a:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	do = *(*int32)(unsafe.Add(a, _consts[54]))
	aN = do
	aO = f + 16
	goto M
m:
	d = bw
	goto a
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[69])))
	bw = dn
	goto m
l:
	aM = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(aM) <= 5)&(int32(base.Ui32(int32(43))>>(uint(aM)%32))&1) != 0 {
		goto aN
	}
	bt = c&1 | 20
	goto an
az:
	if c == 0 {
		goto aO
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bu = *(*int32)(unsafe.Add(a, uint32(dm&-2)))
	if bu != 0 {
		goto aP
	}
	bv = 16938631
aQ:
	d = bv
	goto a
aL:
	d = 16931577
	goto a
aM:
	d = 16937203
	goto a
aK:
	d = 16919156
	goto a
aJ:
	d = 16923628
	goto a
aI:
	d = 16929445
	goto a
aH:
	d = 16926142
	goto a
aG:
	d = 16926368
	goto a
aF:
	d = 16930335
	goto a
aE:
	d = 16929966
	goto a
aD:
	d = 16926732
	goto a
aC:
	d = 16927440
	goto a
aB:
	d = 16915153
	goto a
aA:
	d = 16928200
	goto a
ay:
	d = 16931285
	goto a
ax:
	d = 16926151
	goto a
aw:
	d = 16918129
	goto a
av:
	d = 16928168
	goto a
au:
	d = 16914863
	goto a
at:
	d = 16923311
	goto a
as:
	d = 16928580
	goto a
ar:
	d = 16918269
	goto a
aq:
	d = 16931208
	goto a
ap:
	d = 16919100
	goto a
ao:
	d = 16918253
	goto a
aO:
	d = 16938631
	goto a
aP:
	bv = bu
	goto aQ
N:
	bx = 0
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	aP = aN
	aQ = 17011813
	ab = aO
	by = bx
aS:
	dz = m.G1
	if dz == 2 {
		goto aT
	}
	bz = bx
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	aS = by
aW:
	dI = m.G1
	bA = 0
	if base.B2i32(dI == bA)|base.B2i32(bz == bA) != 0 {
		goto aX
	}
aY:
	dL = m.G1
	if dL == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dV = m.G1
	if dV == 1 {
		ad = aN
		ae = aO
		af = aL
		ag = aJ
		ah = Y
		ai = Z
		aj = 3
		goto d
	}
	goto i
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	dw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aP = dv
	aQ = dw
	ab = dx
	by = dy
	goto aS
a0:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aS
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	goto n
aT:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bz = dF
	goto aU
aV:
	dH = m.G0
	aR = dH - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ab
	aS = aR
	goto aW
aX:
	m.StepsLeft = b - 1
	dJ = Fn12297(m, aP, aQ, ab)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto a0
	}
	goto aY
aZ:
	m.G0 = aS + 16
	goto n
O:
	bB = t + 8
	dX = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dX + 1
	goto b
P:
	m.G0 = f + 32
	goto Q
}
func Fn5853(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aW, aX, aY, aZ, a0, w, a1, a2, a3, a4, a5, c, ak, al, am int32
	var h, a6, a7, a8, a9, ba, bb, bc, f, bd, be, an, ao, x, ap, y int32
	var F, i, bf, bg, j, bh, aq, ar, bi, bj, bk, bl, bm, X, bn, bo int32
	var bp, Y, G, as, bq, H, br, bs, bt, bu, bv, bw, bx, by, at, au int32
	var bz, bA, I, bB, av, bC, aw, Z, bD, bE, bF, bG, bH, bI, aa, bJ int32
	var bK, bL, ax, bM, d, bN, bO, ay, bP, J, k, bQ, az, aA, K, bR int32
	var bS, aB, bT, L, bU, ab, aC, g, N, bV, aD, bW, bX, bY, aE, bZ int32
	var z, A, b0, ac, b1, b2, O, b3, B, l, n, b4, b5, P, b6, aF int32
	var b7, b8, b9, ca, cb, Q, cc, cd, ce, cf, R, ad, ae, af, cg, ch int32
	var ci, cj, ck, cl, cm, cn, aG, aH, aI, co, cp, aJ, cq, cr, cs, ct int32
	var cu, cv, cw, S, cx, cy, cz, aK, cA, aL, ag, C, T, U, cB, aM int32
	var cC, ah, aN, aO, e, cD, o, cE, cF, V, cG, aP, aQ, cH, cI, ai int32
	var cJ, cK, aR, aj, aS, aT, aU, W, p, cL, cM, cN, D, cO, cP, aV int32
	var cQ, q, r, s, t, u, cR, cS, cT, cU, cV, cW, E, cX, cY, cZ int32
	v = 0
	aW = m.G1
	if aW == 2 {
		goto k
	}
	c = l0
	ak = v
	al = v
	am = v
	h = v
l:
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	f = v
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	y = ak
	F = al
	i = am
p:
	bf = m.G1
	if bf == 0 {
		goto q
	}
	j = F
r:
	bh = m.G1
	aq = 0
	if base.B2i32(bh == aq)|base.B2i32(f == aq) != 0 {
		goto s
	}
	d = y
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	J = j
	k = h
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	K = J
x:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	L = d
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	g = L
	N = K
e:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	z = N
	A = k
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	O = g
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)&base.B2i32(O != 10) != 0 {
		ag = c
		C = O
		T = z
		U = A
		goto f
	}
	B = O
	l = z
	n = A
b:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	P = B
G:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	aL = P
I:
	ag = c
	C = aL
	T = l
	U = n
f:
	cB = m.G1
	aM = 1
	cC = m.G1
	if cC != 0 {
		goto J
	}
	ah = C & aM
K:
	if ah != 0 {
		goto L
	}
	aN = aM
M:
	if aN != 0 {
		goto N
	}
	aV = C
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = a1
	ak = a5
	al = a2
	am = a3
	h = a4
	goto l
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = u
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = t
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	m.StepsLeft = b
	return 0
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto n
o:
	be = m.G0
	an = be - 16
	m.G0 = an
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	x = c + 4
c:
	ap = *(*int32)(unsafe.Add(a, uint32(x)))
	y = ap
	F = base.B2i32(ap == 0)
	i = an
	goto p
g:
	switch c {
	case 0:
		x = 20116356
		goto c
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if c&1 != 0 {
		goto S
	}
	ao = 20117852
T:
	x = ao
	goto c
R:
	x = 20116352
	goto c
Q:
	x = 20116348
	goto c
S:
	ao = 20116284
	goto T
q:
	if F != 0 {
		B = y
		l = F
		n = h
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[70]))
	j = bg
	goto r
s:
	ar = 0
	bi = m.G1
	if bi == 2 {
		goto U
	}
	Y = y
	G = j
	as = ar
V:
	bq = m.G1
	if bq != 0 {
		goto W
	}
	H = 0
X:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto Y
	}
	at = ar
Z:
	if base.B2i32(br == 0)|base.B2i32(at == 0) != 0 {
		goto aa
	}
	I = G
ab:
	bB = m.G1
	if bB == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bM = m.G1
	if bM == 1 {
		q = c
		r = y
		s = j
		t = h
		u = 0
		goto a
	}
	d = ax
	goto t
ad:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = au
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = H
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	ax = 0
	goto h
U:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(X)))
	bo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(X)+8))
	Y = bn
	G = bo
	as = bp
	goto V
W:
	H = as
	goto X
Y:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	at = by
	goto Z
aa:
	au = 0
	m.StepsLeft = b - 1
	bz = Fn10728(m, Y, G, au)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ad
	}
	I = bz
	goto ab
ac:
	if I == 0 {
		Z = H
		goto i
	}
	av = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if av == 0 {
		Z = H
		goto i
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bC&15 != 7 {
		goto ae
	}
	aw = 0
af:
	Z = aw
i:
	ax = Z
	goto h
ae:
	aw = I
	goto af
u:
	if d == 0 {
		B = d
		l = j
		n = h
		goto b
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bO&16 == 0 {
		B = d
		l = j
		n = h
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	J = ay
	k = base.B2i32(bP&15 != 1)
	goto v
w:
	if k != 0 {
		g = d
		N = J
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(J+8)))
	aA = base.B2i32(az != 2819)
	if az != 2819 {
		g = d
		N = aA
		goto e
	}
	K = aA
	goto x
y:
	m.StepsLeft = b - 1
	bS = Fn5854(m, c, 2820)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bT = m.G1
	if bT == aB {
		q = c
		r = d
		s = K
		t = k
		u = aB
		goto a
	}
	L = bS
	goto z
A:
	ab = 1
	aC = (int32(uint32(L)>>(uint(ab)%32))&1073741824 | L&1073741823) << (uint(ab) % 32)
	ag = aC
	C = aC | ab
	T = K
	U = k
	goto f
B:
	aD = 4
	bW = *(*int32)(unsafe.Add(a, uint32(g+aD)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+aD)))
	bY = *(*int32)(unsafe.Add(a, _consts[71]))
	if bX != bY {
		B = g
		l = N
		n = k
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aE
	bZ = *(*int32)(unsafe.Add(a, _consts[70]))
	z = aE
	A = bZ
	goto C
D:
	ac = 0
	m.StepsLeft = b - 1
	b1 = Fn10761(m, z, c, A, ac, ac, g, ac)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		q = c
		r = g
		s = z
		t = A
		u = 2
		goto a
	}
	O = b1
	goto E
F:
	b5 = *(*int32)(unsafe.Add(a, _consts[70]))
	P = b5
	goto G
H:
	aF = 0
	b7 = m.G1
	if b7 == 2 {
		goto ag
	}
	R = 2821
	ad = c
	ae = aF
	af = P
ah:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ai
	}
	aG = aF
aj:
	if base.B2i32(cg == 0)|base.B2i32(aG == 0) != 0 {
		goto ak
	}
	aJ = R
al:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cA = m.G1
	if cA == 1 {
		q = c
		r = P
		s = l
		t = n
		u = 3
		goto a
	}
	aL = aK
	goto I
ag:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cc
	ad = cd
	ae = ce
	af = cf
	goto ah
an:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aH
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = af
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aK = 0
	goto j
ai:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = cn
	goto aj
ak:
	aH = 0
	aI = 1
	m.StepsLeft = b - 1
	co = Fn10118(m, R, ad, aH, ae, aI, af)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aI {
		goto an
	}
	aJ = co
	goto al
am:
	aK = aJ
	goto j
J:
	ah = ag
	goto K
L:
	aN = cB
	goto M
N:
	aO = ah
	e = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD != 0 {
		goto ap
	}
	o = base.B2i32(e == 0)
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	V = o
as:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto at
	}
	ai = e
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	aT = V
	aU = ai
aw:
	W = aT
	p = aU
d:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 5) != 0 {
		goto ax
	}
	D = p
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
aA:
	aV = D
	goto O
ap:
	o = aO
	goto aq
ar:
	if o != 0 {
		W = o
		p = e
		goto d
	}
	if e&2 != 0 {
		W = o
		p = e
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	if cF&31 != 10 {
		W = o
		p = e
		goto d
	}
	V = i + 8
	goto as
at:
	aP = 1
	aQ = 4
	m.StepsLeft = b - 1
	cH = Fn4122(m, e, V, aP, aQ, 0, 64)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aP {
		q = V
		r = e
		s = T
		t = U
		u = aQ
		goto a
	}
	ai = cH
	goto au
av:
	cK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = 1
	aj = cK << (uint(aR) % 32)
	if ai < 0 {
		goto aB
	}
	aS = aj&2147483646 | aR
aC:
	aT = aj
	aU = aS
	goto aw
aB:
	aS = aj | -2147483647
	goto aC
ax:
	m.StepsLeft = b - 1
	cM = Fn7542(m, p)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		q = W
		r = p
		s = T
		t = U
		u = 5
		goto a
	}
	D = cM
	goto ay
az:
	cP = base.B2i32(D&1 == 0)
	if D&1 == 0 {
		aO = cP
		e = D
		goto ao
	}
	goto aA
P:
	m.G0 = i + 16
	m.StepsLeft = b
	return aV >> 1
}
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cJ, cK, cL, cM, cN, e, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, A, ai, B, n, bo, aB, bp, bq, aC, br int32
	var R, aD, bs, aE, aF, c3, c4, c5, c6, c7, c8, c9, aj, da, db, bt int32
	var bu, bv, aG, l, s, C, ak, dc, bw, bx, aH, dd, by, aI, de, df int32
	var dg, dh, di, al, dj, dk, dl, dm, c, g, bz, bA, dn, do, dp, dq int32
	var dr, ds, dt, aJ, du, aK, aL, dv, bB, bC, aM, am, dw, bD, dx, D int32
	var dy, dz, bE, bF, aN, dA, bG, dB, dC, aO, dD, i, t, dE, bH, bI int32
	var bJ, dF, X, dG, Y, aP, dH, dI, bK, dJ, bL, dK, bM, S, dL, bN int32
	var bO, bP, dM, dN, dO, dP, dQ, dR, an, dS, dT, dU, aQ, dV, aR, dW int32
	var dX, bQ, bR, E, p, dY, aS, T, dZ, bS, bT, bU, bV, U, aT, Z int32
	var d0, bW, bX, ao, d1, bY, bZ, b0, b1, b2, F, u, v, b3, q, aU int32
	var aV, aW, ap, d2, d3, aq, d4, b4, b5, w, x, r, d5, d6, aX, d7 int32
	var d8, d9, ea, eb, ar, ec, ed, ee, ef, d, h, b6, b7, eg, eh, ei int32
	var ej, ek, el, em, aY, en, aZ, a0, eo, b8, b9, a1, as, ep, ca, eq int32
	var G, er, es, cb, cc, a2, et, cd, eu, ev, a3, ew, j, y, ex, ce int32
	var cf, cg, ey, aa, ez, ab, a4, eA, eB, ch, eC, ci, eD, cj, V, eE int32
	var ck, cl, cm, eF, eG, eH, eI, eJ, eK, at, eL, eM, eN, a5, cn, eO int32
	var a6, eP, eQ, co, cp, o, z, eR, ac, eS, au, a7, W, av, aw, ax int32
	var eT, cq, ay, cr, cs, ct, cu, eU, H, I, J, K, L, N, O, P int32
	var Q, eV, ad, eW, eX, eY, eZ, e0, ae, e1, e2, e3, e4, e5, af, az int32
	var aA, cv, cw, e6, e7, e8, e9, fa, fb, fc, cx, fd, cy, fe, cz, cA int32
	var cB, ff, a8, cC, ag, cD, fg, fh, cE, a9, fi, cF, fj, fk, cG, cH int32
	var fl, fm, fn, fo, fp, fq, fr, ah, fs, ft, fu, ba, fv, cI, bb, fw int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, fx, fy, fz, fA int32
	var fB, fC, f, fD, fE, fF int32
	k = 0
	cJ = m.G1
	if cJ == 2 {
		goto r
	}
	A = l0
	ai = l1
	B = l2
	n = l3
	bo = k
	aB = k
	bp = k
	bq = k
	aC = k
	br = k
	R = k
	aD = k
	bs = k
	aE = k
	aF = k
s:
	c3 = m.G1
	if c3 == 2 {
		goto t
	}
	aj = k
u:
	da = m.G1
	if da == 0 {
		goto v
	}
	aG = bo
	l = bp
	s = bq
	C = br
	ak = bs
w:
	dc = m.G1
	if dc == 0 {
		goto x
	}
	aH = aG
y:
	dd = m.G1
	by = 0
	if base.B2i32(dd == by)|base.B2i32(aj == by) != 0 {
		goto z
	}
	aR = aH
A:
	dW = m.G1
	if dW != 0 {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	bQ = base.B2i32(aR == 0)
	bR = dX
C:
	E = bQ
	p = bR
l:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	aS = aB
	T = aD
E:
	dZ = m.G1
	if dZ == 0 {
		goto F
	}
	U = aS
	aT = aE
	Z = aF
G:
	d0 = m.G1
	if d0 == 0 {
		goto H
	}
	b0 = n
	b1 = U
	b2 = l
	F = aT
I:
	u = b0
	v = p
	b3 = b1
	q = b2
	aU = s
	aV = E
	aW = C
	ap = R
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto K
	}
	aq = b3
L:
	d4 = m.G1
	if d4 == 0 {
		goto M
	}
	w = aq
	x = aV
	r = aW
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
P:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(aj == 1) != 0 {
		goto Q
	}
	a6 = v
R:
	eP = m.G1
	if eP == 0 {
		goto S
	}
	co = a6
	cp = ap
T:
	o = co
	z = cp
m:
	eR = m.G1
	if eR == 0 {
		goto U
	}
	au = o
	a7 = w
	W = aU
	av = x
	aw = r
	ax = z
n:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cs = u
	ct = a7
	cu = q
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	H = cs
	I = au
	J = ct
	K = cu
	L = W
	N = av
	O = aw
	P = ax
	Q = F
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aj == 2) != 0 {
		goto Y
	}
	cI = T
Z:
	bb = cI
o:
	fw = m.G1
	if fw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 60
	cN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	cP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cV = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cW = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cX = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cY = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = cO
	ai = c2
	B = cP
	n = cQ
	bo = cR
	aB = cS
	bp = cT
	bq = cU
	aC = cV
	br = cW
	R = cX
	aD = cZ
	bs = cY
	aE = c0
	aF = c1
	goto s
h:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bn
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bg
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = bj
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = bm
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 60
	m.StepsLeft = b
	return 0
t:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	aj = c9
	goto u
v:
	db = *(*int32)(unsafe.Add(a, uint32(A)))
	bt = A + 16
	bu = bt + n<<3 + 4
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aG = base.B2i32(bv != B)
	l = db
	s = bv
	C = bu
	ak = bt
	goto w
x:
	if aG == 0 {
		goto ab
	}
	bw = 0
	bx = base.B2i32(l&16777216 == bw)
	if bx == bw {
		goto ac
	}
	aH = bx
	goto y
ab:
	E = 1
	p = l
	goto l
ac:
	E = 0
	p = l
	goto l
z:
	aI = 0
	de = m.G1
	if de == 2 {
		goto ad
	}
	c = B
	g = s
	bz = aI
	bA = aI
ae:
	dn = m.G1
	if dn == 2 {
		goto af
	}
	aJ = aI
ag:
	du = m.G1
	if du == 0 {
		goto ah
	}
	aK = bz
	aL = bA
ai:
	dv = m.G1
	if dv == 0 {
		goto aj
	}
	aM = aK
	am = aL
ak:
	dw = m.G1
	if dw == 0 {
		goto al
	}
	aN = aM
am:
	dA = m.G1
	bG = 0
	if base.B2i32(dA == bG)|base.B2i32(aJ == bG) != 0 {
		goto an
	}
	aO = c
ao:
	dD = m.G1
	if dD == 0 {
		goto ap
	}
	i = aO
	t = aN
a:
	dE = m.G1
	if dE == 0 {
		goto aq
	}
	aP = t
ar:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aJ == 1) != 0 {
		goto as
	}
	bL = i
at:
	dK = m.G1
	if dK != 0 {
		goto au
	}
	bM = bL ^ 1
av:
	S = bM
d:
	dL = m.G1
	if dL == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dV = m.G1
	if dV == 1 {
		bc = n
		bd = aH
		be = aB
		bf = l
		bg = s
		bh = aC
		bi = C
		bj = R
		bk = aD
		bl = aE
		bm = aF
		bn = 0
		goto h
	}
	aR = aQ
	goto A
ad:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(al)))
	dk = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	c = dj
	g = dm
	bz = dk
	bA = dl
	goto ae
p:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bP
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bN
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = am
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	aQ = 0
	goto i
af:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aJ = dt
	goto ag
ah:
	aK = 0
	aL = base.B2i32(c == g)
	goto ai
aj:
	if aL != 0 {
		S = aK
		goto d
	}
	bB = 0
	bC = base.B2i32(c == bB)
	aM = bC
	am = bC | base.B2i32(c&3 != bB)
	goto ak
al:
	if am != 0 {
		i = c
		t = aM
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = base.B2i32(bD&31 != 5)
	if bD&31 != 5 {
		i = c
		t = dx
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	dy = *(*int32)(unsafe.Add(a, _consts[40]))
	if D != dy {
		i = c
		t = D
		goto a
	}
	if g == 0 {
		i = c
		t = D
		goto a
	}
	if g&3 != 0 {
		i = c
		t = D
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)))
	if dz&31 != 5 {
		i = c
		t = D
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bF = base.B2i32(bE != D)
	if bE != D {
		i = c
		t = bF
		goto a
	}
	aN = bF
	goto am
an:
	m.StepsLeft = b - 1
	dB = Fn9529(m, c, g)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bN = c
		bO = aN
		bP = 0
		goto p
	}
	aO = dB
	goto ao
ap:
	aQ = aO
	goto i
aq:
	bH = -1
	if i == 10 {
		S = bH
		goto d
	}
	if g == 10 {
		S = bH
		goto d
	}
	bI = base.B2i32(i&255 == 14)
	if bI == 0 {
		goto ax
	}
ay:
	X = 1
	if g&255 == 14 {
		S = X
		goto d
	}
	if g == 0 {
		Y = X
		goto f
	}
	if g&3 != 0 {
		Y = X
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(g)))
	if dG&31 == 20 {
		S = X
		goto d
	}
	Y = X
f:
	aP = Y
	goto ar
ax:
	if am != 0 {
		Y = bI
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	dF = base.B2i32(bJ&31 != 20)
	if bJ&31 != 20 {
		Y = dF
		goto f
	}
	goto ay
as:
	m.StepsLeft = b - 1
	dI = Fn5850(m, i, g)
	a = m.M
	b = m.StepsLeft
	bK = 1
	dJ = m.G1
	if dJ == bK {
		bN = i
		bO = aP
		bP = bK
		goto p
	}
	bL = dI
	goto at
au:
	bM = aP
	goto av
aw:
	aQ = S
	goto i
B:
	bQ = aC
	bR = aR
	goto C
D:
	aS = p & 32768
	T = 5
	goto E
F:
	if aS != 0 {
		bb = T
		goto o
	}
	bS = 20
	bT = 15
	bU = int32(uint32(p)>>(uint(bS)%32)) & bT
	bV = int32(uint32(l)>>(uint(bS)%32)) & bT
	U = base.B2i32(bU != bV)
	aT = bU
	Z = bV
	goto G
H:
	if U != 0 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = aT
		goto c
	}
	bW = 16
	bX = 15
	ao = int32(uint32(l)>>(uint(bW)%32)) & bX
	if ao != int32(uint32(p)>>(uint(bW)%32))&bX {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = ao
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if s != d1 {
		H = n
		I = p
		J = U
		K = l
		L = s
		N = E
		O = C
		P = R
		Q = ao
		goto c
	}
	if E != 0 {
		goto az
	}
	bY = n + 1
	bZ = base.B2i32(uint32(bY) < uint32(Z))
	if bZ == 0 {
		goto aA
	}
	b0 = n<<3 + 12
	b1 = bZ
	b2 = bY
	F = ao
	goto I
az:
	m.StepsLeft = b
	return n
aA:
	m.StepsLeft = b
	return 4
K:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(q+ak))))
	aq = base.B2i32(d3 == ai)
	goto L
M:
	if aq != 0 {
		b4 = u + ak
		b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
		w = base.B2i32(b5 != B)
		x = b4
		r = b5
		goto N
	}
	au = v
	a7 = aq
	W = int32(uint32(v)>>20) & 15
	av = aV
	aw = aW
	ax = ap
	goto n
O:
	if w == 0 {
		goto aB
	}
	if v&16777216 != 0 {
		goto aC
	}
	goto P
aB:
	o = v
	z = 1
	goto m
aC:
	o = v
	z = 0
	goto m
Q:
	aX = 0
	d7 = m.G1
	if d7 == 2 {
		goto aD
	}
	d = B
	h = r
	b6 = aX
	b7 = aX
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	aY = aX
aG:
	en = m.G1
	if en == 0 {
		goto aH
	}
	aZ = b6
	a0 = b7
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	a1 = aZ
	as = a0
aK:
	ep = m.G1
	if ep == 0 {
		goto aL
	}
	a2 = a1
aM:
	et = m.G1
	cd = 0
	if base.B2i32(et == cd)|base.B2i32(aY == cd) != 0 {
		goto aN
	}
	a3 = d
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
	j = a3
	y = a2
b:
	ex = m.G1
	if ex == 0 {
		goto aQ
	}
	a4 = y
aR:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aY == 1) != 0 {
		goto aS
	}
	ci = j
aT:
	eD = m.G1
	if eD != 0 {
		goto aU
	}
	cj = ci ^ 1
aV:
	V = cj
e:
	eE = m.G1
	if eE == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cn = 1
	eO = m.G1
	if eO == cn {
		bc = u
		bd = v
		be = w
		bf = q
		bg = aU
		bh = x
		bi = r
		bj = ap
		bk = T
		bl = F
		bm = Z
		bn = cn
		goto h
	}
	a6 = a5
	goto R
aD:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d = ec
	h = ef
	b6 = ed
	b7 = ee
	goto aE
q:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = cm
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ck
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = as
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	a5 = 0
	goto j
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aY = em
	goto aG
aH:
	aZ = 0
	a0 = base.B2i32(d == h)
	goto aI
aJ:
	if a0 != 0 {
		V = aZ
		goto e
	}
	b8 = 0
	b9 = base.B2i32(d == b8)
	a1 = b9
	as = b9 | base.B2i32(d&3 != b8)
	goto aK
aL:
	if as != 0 {
		j = d
		y = a1
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = base.B2i32(ca&31 != 5)
	if ca&31 != 5 {
		j = d
		y = eq
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	er = *(*int32)(unsafe.Add(a, _consts[40]))
	if G != er {
		j = d
		y = G
		goto b
	}
	if h == 0 {
		j = d
		y = G
		goto b
	}
	if h&3 != 0 {
		j = d
		y = G
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if es&31 != 5 {
		j = d
		y = G
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	cc = base.B2i32(cb != G)
	if cb != G {
		j = d
		y = cc
		goto b
	}
	a2 = cc
	goto aM
aN:
	m.StepsLeft = b - 1
	eu = Fn9529(m, d, h)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ck = d
		cl = a2
		cm = 0
		goto q
	}
	a3 = eu
	goto aO
aP:
	a5 = a3
	goto j
aQ:
	ce = -1
	if j == 10 {
		V = ce
		goto e
	}
	if h == 10 {
		V = ce
		goto e
	}
	cf = base.B2i32(j&255 == 14)
	if cf == 0 {
		goto aX
	}
aY:
	aa = 1
	if h&255 == 14 {
		V = aa
		goto e
	}
	if h == 0 {
		ab = aa
		goto g
	}
	if h&3 != 0 {
		ab = aa
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if ez&31 == 20 {
		V = aa
		goto e
	}
	ab = aa
g:
	a4 = ab
	goto aR
aX:
	if as != 0 {
		ab = cf
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(j)))
	ey = base.B2i32(cg&31 != 20)
	if cg&31 != 20 {
		ab = ey
		goto g
	}
	goto aY
aS:
	m.StepsLeft = b - 1
	eB = Fn5850(m, j, h)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eC = m.G1
	if eC == ch {
		ck = j
		cl = a4
		cm = ch
		goto q
	}
	ci = eB
	goto aT
aU:
	cj = a4
	goto aV
aW:
	a5 = V
	goto j
S:
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	co = eQ
	cp = base.B2i32(a6 == 0)
	goto T
U:
	if o&32768 != 0 {
		bb = T
		goto o
	}
	ac = int32(uint32(o)>>20) & 15
	if Z != ac {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if F != int32(uint32(o)>>16)&15 {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	if r != eS {
		H = u
		I = o
		J = w
		K = q
		L = ac
		N = x
		O = r
		P = z
		Q = F
		goto c
	}
	if z == 0 {
		au = o
		a7 = w
		W = ac
		av = x
		aw = r
		ax = z
		goto n
	}
	m.StepsLeft = b
	return q
V:
	cq = u + 8
	ay = q + 1
	cr = base.B2i32(uint32(ay) < uint32(W))
	if uint32(ay) < uint32(W) {
		u = cq
		v = au
		b3 = cr
		q = ay
		aU = W
		aV = av
		aW = aw
		ap = ax
		goto J
	}
	cs = cq
	ct = cr
	cu = ay
	goto W
X:
	m.StepsLeft = b
	return 4
Y:
	ad = 0
	eW = m.G1
	if eW == 2 {
		goto aZ
	}
	af = A
	az = ai
	aA = B
	cv = ad
	cw = ad
a0:
	e6 = m.G1
	if e6 == 2 {
		goto a1
	}
	cx = ad
a2:
	fd = m.G1
	if fd == 0 {
		goto a3
	}
	a8 = cv
	cC = ad
	ag = cw
	cD = ad
a4:
	fg = m.G1
	if fg == 0 {
		goto a5
	}
	a9 = a8
a6:
	fi = m.G1
	cF = 0
	if base.B2i32(fi == cF)|base.B2i32(cx == cF) != 0 {
		goto a7
	}
	cG = a9
a8:
	cH = cG
a9:
	fl = m.G1
	if fl == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fv = m.G1
	if fv == 1 {
		bc = H
		bd = I
		be = J
		bf = K
		bg = L
		bh = N
		bi = O
		bj = P
		bk = T
		bl = Q
		bm = Z
		bn = 2
		goto h
	}
	cI = ba
	goto Z
aZ:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 20
	e0 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	af = e1
	az = e2
	aA = e3
	cv = e5
	cw = e4
	goto a0
bb:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = a9
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 20
	ba = 0
	goto k
a1:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	cx = fc
	goto a2
a3:
	cy = af + 16
	fe = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fe ^ az*16843009
	cA = 2139062143
	cB = int32(uint32(base.I32_ctz((cz&cA+cA|cz^-1)&-2139062144)) >> 3)
	ff = *(*int32)(unsafe.Add(a, uint32(af)))
	a8 = 4
	cC = base.B2i32(uint32(int32(uint32(ff)>>20)&15) <= uint32(cB))
	ag = cB
	cD = cy
	goto a4
a5:
	if cC != 0 {
		cH = a8
		goto a9
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cD+ag<<3+4)))
	cE = base.B2i32(fh != aA)
	if cE != 0 {
		a9 = cE
		goto a6
	}
	ba = ag
	goto k
a7:
	m.StepsLeft = b - 1
	fj = Fn5867(m, af, az, aA, ag)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bb
	}
	cG = fj
	goto a8
ba:
	ba = cH
	goto k
aa:
	m.StepsLeft = b
	return bb
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bk, bl, bm, bn, bo, i, bp, bq, br, bs, bt, bu, bv, bw, l int32
	var F, f, au, av, S, T, aw, bx, by, bz, bA, bB, bC, bD, n, bE int32
	var bF, ax, U, o, bG, ay, p, G, bH, H, bI, az, aA, aB, V, bJ int32
	var W, X, aC, bK, bL, aD, Y, Z, bM, aa, aE, aF, aG, aH, aI, h int32
	var aJ, aK, ab, j, bN, bO, bP, c, I, bQ, aL, B, J, bR, aM, ac int32
	var bS, aN, ad, q, bT, bU, aO, bV, ae, af, ag, bW, aP, aQ, bX, bY int32
	var bZ, b0, b1, b2, b3, d, b4, b5, b6, b7, b8, b9, ca, ah, cb, aR int32
	var K, cc, cd, aS, aT, ai, C, aU, ce, aV, aj, aW, cf, aX, cg, ch int32
	var ci, aY, cj, ck, ak, cl, r, cm, cn, aZ, co, a0, cp, a1, a2, cq int32
	var cr, cs, ct, cu, a3, cv, cw, cx, cy, cz, al, cA, a4, e, t, u int32
	var cB, cC, cD, g, L, cE, cF, cG, cH, a5, cI, a6, N, cJ, cK, cL int32
	var O, cM, am, an, cN, cO, D, cP, P, cQ, cR, cS, cT, a7, Q, a8 int32
	var a9, ba, bb, cU, R, ao, ap, aq, ar, cV, cW, cX, v, w, x, y int32
	var z, A, cY, cZ, c0, c1, c2, c3, k, c4, c5, c6 int32
	var as, bc, E, bd, be, at, bf, bg, bh, bi, bj, c7, c8 int64
	s = 0
	bk = m.G1
	if bk == 2 {
		goto p
	}
	l = l0
	F = l1
	f = l2
	au = s
	av = s
	S = s
	T = s
	aw = s
q:
	bx = m.G1
	if bx == 2 {
		goto r
	}
	n = s
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	U = au
	o = aw
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
	p = U
	G = av
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	aF = p
	aG = G
	aH = S
	aI = T
y:
	h = F
	aJ = aF
	aK = aG
	ab = aH
	j = aI
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto A
	}
	c = aJ
	I = aK
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	af = I
	ag = ab
D:
	bW = m.G1
	aP = 0
	if base.B2i32(bW == aP)|base.B2i32(n == aP) != 0 {
		goto E
	}
	a4 = c
F:
	e = a4
	t = af
	u = ag
b:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	g = t
	L = u
H:
	cE = m.G1
	if cE|L == 0 {
		goto I
	}
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	a6 = L
K:
	N = a6
L:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
N:
	cL = m.G1
	if cL != 0 {
		goto O
	}
	O = base.B2i32(e == 0)
P:
	cM = m.G1
	if cM == 0 {
		goto Q
	}
	an = O
R:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(n == 3) != 0 {
		goto S
	}
T:
	D = an
l:
	cP = m.G1
	if cP != 0 {
		goto U
	}
	P = base.B2i32(g == 0)
V:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
X:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 4) != 0 {
		goto Y
	}
f:
	cT = m.G1
	if cT == 0 {
		goto Z
	}
	a9 = h
	ba = P
	bb = j
aa:
	cU = m.G1
	if cU == 0 {
		goto g
	}
	R = a9
	ao = ba
	ap = g
	aq = D
	ar = bb
m:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(n == 5) != 0 {
		goto ab
	}
g:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
p:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 32
	bo = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+8))
	br = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l = bp
	F = bw
	f = bq
	au = br
	av = bs
	S = bt
	T = bu
	aw = bv
	goto q
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = A
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = o
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 32
	m.StepsLeft = b
	return
r:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	n = bD
	goto s
t:
	bF = m.G0
	ax = bF - 16
	m.G0 = ax
	U = base.B2i32(l <= 0)
	o = ax
	goto u
v:
	if U != 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	p = ay
	G = ay & 32768
	goto w
x:
	if G != 0 {
		R = F
		ao = p
		ap = G
		aq = S
		ar = T
		goto m
	}
	H = int32(uint32(p)>>16)&15 + int32(uint32(l)>>1)
	bI = base.B2i32(f == 0)
	if f == 0 {
		V = bI
		goto h
	}
	az = f & 3
	if az != 0 {
		V = az
		goto h
	}
	aA = base.B2i32(p&31 != 26)
	if p&31 != 26 {
		V = aA
		goto h
	}
	if p&131072 != 0 {
		goto ae
	}
	aB = 1610612736
af:
	W = aA
	X = aB
ag:
	aC = 66584576
	if X&aC != aC {
		goto ah
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(bK+16))))
	aD = bL
ai:
	Y = aD - 20
	Z = 39
	bM = base.B2i32(uint32(Y) < uint32(Z))
	if uint32(Y) < uint32(Z) {
		goto aj
	}
	aa = Z
ak:
	aE = base.B2i32(uint32(int32(uint32(aa)>>3)) < uint32(H))
	if uint32(int32(uint32(aa)>>3)) < uint32(H) {
		R = F
		ao = aE
		ap = H
		aq = W
		ar = bM
		goto m
	}
	aF = aE
	aG = H
	aH = W
	aI = 0
	goto y
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	W = V
	X = bJ
	goto ag
ae:
	aB = 1879048193
	goto af
ah:
	aD = int32(uint32(X)>>17)&508 + 12
	goto ai
aj:
	aa = Y
	goto ak
A:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	c = bP
	I = bO & 1
	goto B
C:
	if I != 0 {
		e = c
		t = I
		u = ab
		goto b
	}
	if c == 0 {
		goto n
	}
	if c&3 != 0 {
		goto n
	}
	B = c + 4
c:
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	if J == 0 {
		goto al
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bR&8220 != 0 {
		goto am
	}
	aN = J
an:
	ad = aN
ao:
	q = *(*int32)(unsafe.Add(a, _consts[40]))
	bT = base.B2i32(ad != q)
	if ad != q {
		e = c
		t = bT
		u = q
		goto b
	}
	bU = base.B2i32(c == 0)
	if c == 0 {
		e = c
		t = bU
		u = q
		goto b
	}
	aO = c & 3
	if aO != 0 {
		e = c
		t = aO
		u = q
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ae = bV & 8
	if ae != 0 {
		e = c
		t = ae
		u = q
		goto b
	}
	af = ae
	ag = q
	goto D
n:
	switch c {
	case 0:
		B = 20116356
		goto c
	default:
	case 2:
		goto ap
	case 6:
		goto aq
	}
	if c&1 != 0 {
		goto ar
	}
	aL = 20117852
as:
	B = aL
	goto c
aq:
	B = 20116352
	goto c
ap:
	B = 20116348
	goto c
ar:
	aL = 20116284
	goto as
al:
	ad = 0
	goto ao
am:
	aM = J
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aM+20)))
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bS&8220 != 0 {
		aM = ac
		goto at
	}
	aN = ac
	goto an
E:
	aQ = 0
	bX = m.G1
	if bX == 2 {
		goto au
	}
	d = c
av:
	b4 = m.G1
	if b4 == 2 {
		goto aw
	}
	ah = aQ
ax:
	cb = m.G1
	if cb == 0 {
		goto ay
	}
	K = aQ
az:
	cc = m.G1
	if cc == 0 {
		goto aA
	}
aB:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(ah == aY) != 0 {
		goto aC
	}
	ak = d
aD:
	cl = m.G1
	if cl == 0 {
		goto aE
	}
	r = ak
d:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ah == 1) != 0 {
		goto aF
	}
	a0 = r
aG:
	cp = m.G1
	if cp == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cA = m.G1
	if cA == 1 {
		v = h
		w = c
		x = af
		y = ag
		z = j
		A = 0
		goto a
	}
	a4 = al
	goto F
au:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	d = b3
	goto av
o:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a2
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + a3
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a1
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + a3
	al = 0
	goto i
aw:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	ah = ca
	goto ax
ay:
	aR = 0
	K = base.B2i32(d == aR) | base.B2i32(d&3 != aR)
	goto az
aA:
	if K == 0 {
		goto aI
	}
	aS = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(aS)%32)&43 != 0 {
		goto aJ
	}
	aT = 0
aK:
	if aT != 0 {
		goto e
	}
	ai = d&1 | 20
aL:
	if uint32(ai) < 4 {
		goto j
	}
	if ai == 26 {
		goto aM
	}
	if K != 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&31 != 26 {
		goto e
	}
	if aj&127002 == 53274 {
		goto e
	}
	if aj&131072 != 0 {
		goto aN
	}
	aW = 1610612736
aO:
	aX = aW
aP:
	if aX&67633151 != 0 {
		r = d
		goto d
	}
j:
	cg = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ch = *(*int32)(unsafe.Add(a, _consts[40]))
	if cg != ch {
		r = d
		goto d
	}
	goto aB
aQ:
	if C&131072 != 0 {
		r = d
		goto d
	}
	goto j
e:
	cf = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aX = cf
	goto aP
aI:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = cd & 31
	goto aL
aJ:
	aT = base.B2i32(uint32(aS) <= 5)
	goto aK
aM:
	if K != 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&127007 == 53274 {
		goto aQ
	}
	if C&31 != 26 {
		goto k
	}
	if C&127002 == 53274 {
		goto k
	}
	if C&131072 != 0 {
		goto aR
	}
	aU = 1610612736
aS:
	aV = aU
aT:
	if aV&67633151 == 0 {
		goto j
	}
	r = d
	goto d
k:
	ce = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aV = ce
	goto aT
aR:
	aU = 1879048193
	goto aS
aN:
	aW = 1879048193
	goto aO
aC:
	m.StepsLeft = b - 1
	cj = Fn9387(m, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		a1 = d
		a2 = 0
		goto o
	}
	ak = cj
	goto aD
aE:
	al = ak
	goto i
aF:
	m.StepsLeft = b - 1
	cn = Fn9441(m, r)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	co = m.G1
	if co == aZ {
		a1 = r
		a2 = aZ
		goto o
	}
	a0 = cn
	goto aG
aH:
	al = a0
	goto i
G:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	cD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	g = cD
	L = base.B2i32(cC&1 == 0)
	goto H
I:
	cF = *(*int32)(unsafe.Add(a, _consts[72]))
	as = base.I64_extend_i32_u(cF+e) + 2198850233
	bc = 0
	E = 32
	bd = 772520036
	be = int64(uint64(as) >> (uint(E) % 64))
	at = 4294967295
	bf = 3924458997
	bg = as & at
	bh = bf * bg
	bi = int64(uint64(bh)>>(uint(E)%64)) + bf*be
	bj = bg*bd + bi&at
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = as*bc + bc + bd*be + int64(uint64(bi)>>(uint(E)%64)) + int64(uint64(bj)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(o))) = bh&at | bj<<(uint(E)%64)
	c7 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	c8 = *(*int64)(unsafe.Add(a, uint32(o)))
	N = base.I32_wrap_i64(c7 ^ c8)
	goto L
J:
	m.StepsLeft = b - 1
	cH = Fn5854(m, e, 2818)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cI = m.G1
	if cI == a5 {
		v = h
		w = e
		x = g
		y = L
		z = j
		A = a5
		goto a
	}
	a6 = cH
	goto K
M:
	m.StepsLeft = b - 1
	Fn5888(m, f, e, g, N)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		v = h
		w = e
		x = g
		y = N
		z = j
		A = 2
		goto a
	}
	goto N
O:
	O = N
	goto P
Q:
	if O != 0 {
		D = O
		goto l
	}
	am = e & 3
	if am != 0 {
		D = am
		goto l
	}
	an = am
	goto R
S:
	m.StepsLeft = b - 1
	Fn5526(m, f, e)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		v = h
		w = e
		x = g
		y = an
		z = j
		A = 3
		goto a
	}
	goto T
U:
	P = e
	goto V
W:
	if P != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5526(m, f, g)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		v = h
		w = P
		x = g
		y = D
		z = j
		A = 4
		goto a
	}
	goto f
Z:
	a7 = h + 8
	Q = j + 2
	a8 = base.B2i32(Q < l)
	if Q < l {
		h = a7
		aJ = a8
		aK = g
		ab = D
		j = Q
		goto z
	}
	a9 = a7
	ba = a8
	bb = Q
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn9333(m, l, R, f)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		v = R
		w = ao
		x = ap
		y = aq
		z = ar
		A = 5
		goto a
	}
	goto g
ac:
	m.G0 = o + 16
	goto ad
}
func Fn6597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bo, bp, bq, br, bs, r, bt, bu, bv, bw, bx, by, bz, h, d int32
	var c, E, aK, aL, F, bA, bB, bC, bD, bE, bF, bG, i, bH, bI, aM int32
	var f, v, bJ, bK, aN, aO, al, w, U, bL, V, am, an, bM, aP, bN int32
	var bO, aQ, bP, aR, bQ, e, x, bR, aS, bS, aT, aU, bT, bU, bV, aV int32
	var s, t, y, bW, aW, bX, bY, bZ, b0, b1, ao, b2, G, b3, W, b4 int32
	var b5, b6, b7, b8, X, b9, ca, cb, cc, g, H, aX, I, cd, ce, cf int32
	var cg, ch, ci, cj, J, ck, z, cl, cm, aY, aZ, ap, Y, K, cn, Z int32
	var aq, ar, co, a0, cp, cq, a1, cr, a2, a3, cs, a4, aa, as, ct, cu int32
	var a5, cv, ab, cw, at, au, L, N, O, cx, cy, cz, a6, a7, a8, cA int32
	var cB, av, cC, cD, cE, ac, ad, ae, af, ag, cF, cG, cH, cI, cJ, cK int32
	var ah, cL, cM, cN, a9, cO, ai, cP, aw, cQ, cR, cS, cT, cU, A, cV int32
	var cW, cX, cY, cZ, c0, ax, ay, az, aj, ba, bb, c1, c2, c3, c4, c5 int32
	var c6, c7, bc, c8, c9, aA, bd, aB, aC, da, be, db, dc, bf, dd, de int32
	var df, dg, dh, di, dj, B, dk, dl, dm, bg, dn, aD, do, P, Q, C int32
	var R, S, T, dp, dq, dr, bh, aE, aF, aG, aH, aI, ds, dt, ak, du int32
	var dv, dw, bi, bj, bk, bl, bm, bn, dx, dy, aJ, dz, dA, dB, j, k int32
	var l, n, o, p, q, dC, dD, dE, dF, dG, dH, u, dI, dJ, dK int32
	D = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	h = l0
	d = l1
	c = l2
	E = D
	aK = D
	aL = D
	F = D
i:
	bA = m.G1
	if bA == 2 {
		goto j
	}
	i = D
k:
	bH = m.G1
	if bH == 0 {
		goto l
	}
	f = aK
	v = aL
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	al = E
	w = v
	U = F
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	an = al
q:
	bM = m.G1
	aP = 0
	if base.B2i32(bM == aP)|base.B2i32(i == aP) != 0 {
		goto r
	}
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	aQ = an
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	s = aQ
	t = w
	y = U
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	ao = h
C:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	G = d
E:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	ai = ao
G:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	aD = c
I:
	do = m.G1
	if do == 0 {
		goto J
	}
	P = ai
	Q = G
	C = aD
	R = s
	S = t
	T = y
c:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	dr = m.G1
	if dr == 0 {
		goto M
	}
	bh = P
	aE = Q
	aF = C
	aG = R
	aH = S
	aI = T
N:
	ds = m.G1
	if ds == 0 {
		goto O
	}
	ak = bh
P:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 6) != 0 {
		goto Q
	}
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
	bi = ak
	bj = aE
	bk = aF
	bl = aG
	bm = aH
	bn = aI
T:
	dx = m.G1
	if dx == 0 {
		goto U
	}
	aJ = bi
V:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 7) != 0 {
		goto W
	}
X:
	dB = m.G1
	if dB == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+20))
	by = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h = bt
	d = bz
	c = bu
	E = bv
	aK = bw
	aL = bx
	F = by
	goto i
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = q
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 28
	m.StepsLeft = b
	return 0
j:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	i = bG
	goto k
l:
	bI = m.G0
	aM = bI - 32
	m.G0 = aM
	f = aM
	v = base.B2i32(c == 0)
	goto m
n:
	if v != 0 {
		P = h
		Q = d
		C = c
		R = E
		S = v
		T = F
		goto c
	}
	if c&3 != 0 {
		P = h
		Q = d
		C = c
		R = E
		S = v
		T = F
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&31 != 12 {
		P = h
		Q = d
		C = c
		R = E
		S = v
		T = F
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aO = aN & -2
	al = aO
	w = aO
	U = aN
	goto o
p:
	V = al
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 19360848 {
		aQ = V
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if am != 0 {
		V = am
		goto Z
	}
	an = am
	goto q
r:
	m.StepsLeft = b - 1
	Fn4999(m, w, 19360848)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = h
		k = d
		l = c
		n = an
		o = w
		p = U
		q = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aR = c + 20
	if U&1 == 0 {
		goto aa
	}
	e = aR
ab:
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if x&512 != 0 {
		bh = h
		aE = d
		aF = c
		aG = e
		aH = w
		aI = x
		goto N
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bR != 0 {
		bi = h
		bj = d
		bk = c
		bl = e
		bm = w
		bn = x
		goto T
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS == 0 {
		goto d
	}
	if x&2 != 0 {
		goto ac
	}
	aT = x
ad:
	if aT&4 == 0 {
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bU = *(*int32)(unsafe.Add(a, uint32(aU-8)))
	if bT != bU {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn12592(m, aU-24)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	bV = *(*int32)(unsafe.Add(a, _consts[73]))
	if uint32(d) < uint32(bV) {
		goto af
	}
	aV = 4
ag:
	s = e
	t = aV
	y = x
	goto w
aa:
	bQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = bQ
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12593(m, aS)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aT = bS
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[74])) = 28
	goto d
af:
	aV = 2
	goto ag
x:
	m.StepsLeft = b - 1
	Fn6508(m, c, s, 0, d, t, 2)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		j = h
		k = d
		l = c
		n = s
		o = t
		p = y
		q = aW
		goto a
	}
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	goto A
B:
	m.StepsLeft = b - 1
	b0 = Fn6526(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = h
		k = d
		l = c
		n = s
		o = t
		p = y
		q = 2
		goto a
	}
	ao = b0
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3311
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = f
	G = f + 20
	goto E
F:
	W = 0
	b4 = m.G1
	if b4 == 2 {
		goto ah
	}
	g = c
	H = W
	aX = W
	I = W
ai:
	cd = m.G1
	if cd == 2 {
		goto aj
	}
	J = W
ak:
	ck = m.G1
	if ck != 0 {
		goto al
	}
	z = base.B2i32(g == 0)
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	ap = H
	Y = z
	K = I
ao:
	cn = m.G1
	if cn == 0 {
		goto ap
	}
	ar = ap
aq:
	co = m.G1
	a0 = 0
	if base.B2i32(co == a0)|base.B2i32(J == a0) != 0 {
		goto ar
	}
as:
	cq = m.G1
	if cq == 0 {
		goto at
	}
	a1 = ar
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	aa = a1
	as = Y
aw:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(J == 1) != 0 {
		goto ax
	}
	ab = as
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	L = aa
	N = ab
	O = K
e:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(J == 2) != 0 {
		goto aA
	}
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	a6 = L
	a7 = N
	a8 = O
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	av = g
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(J == 3) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		j = ao
		k = G
		l = c
		n = s
		o = t
		p = y
		q = 3
		goto a
	}
	ai = a9
	goto G
ah:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(X)))
	ca = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	g = b9
	H = cc
	aX = cb
	I = ca
	goto ai
b:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ac
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	a9 = 0
	goto f
aj:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	J = cj
	goto ak
al:
	z = aX
	goto am
an:
	if z != 0 {
		L = H
		N = z
		O = I
		goto e
	}
	if g&3 != 0 {
		L = H
		N = z
		O = I
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(g)))
	if cm&31 != 12 {
		L = H
		N = z
		O = I
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aZ = aY & -2
	ap = aZ
	Y = aZ
	K = aY
	goto ao
ap:
	Z = ap
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 19360848 {
		a1 = Z
		goto au
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if aq != 0 {
		Z = aq
		goto aJ
	}
	ar = aq
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4999(m, Y, 19360848)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ac = g
		ad = ar
		ae = Y
		af = K
		ag = 0
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	a2 = g + 20
	a3 = K & 1
	if a3 != 0 {
		goto aK
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = cs
aL:
	aa = a4
	as = a3
	goto aw
aK:
	a4 = a2
	goto aL
ax:
	m.StepsLeft = b - 1
	cu = Fn6512(m, aa)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cv = m.G1
	if cv == a5 {
		ac = g
		ad = aa
		ae = as
		af = K
		ag = a5
		goto b
	}
	ab = cu
	goto ay
az:
	at = ab + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == -1 {
		a6 = at
		a7 = ab
		a8 = au
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = au + 1
	a9 = g
	goto f
aA:
	m.StepsLeft = b - 1
	Fn5000(m, g, 16829921)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		ac = g
		ad = L
		ae = N
		af = O
		ag = 2
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	cB = *(*int32)(unsafe.Add(a, _consts[75]))
	av = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16986020, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		ac = av
		ad = a6
		ae = a7
		af = a8
		ag = 3
		goto b
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aw = 0
	cQ = m.G1
	if cQ == 2 {
		goto aM
	}
	ax = 3312
	ay = G
	az = 3241
	aj = ai
	ba = aw
	bb = aw
aN:
	c1 = m.G1
	if c1 == 2 {
		goto aO
	}
	bc = aw
aP:
	c8 = m.G1
	if c8 == 0 {
		goto aQ
	}
	aB = ba
	aC = bb
aR:
	da = m.G1
	be = 0
	if base.B2i32(da == be)|base.B2i32(bc == be) != 0 {
		goto aS
	}
	bf = aj
aT:
	dd = m.G1
	if dd == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		j = ai
		k = G
		l = c
		n = s
		o = t
		p = y
		q = 4
		goto a
	}
	aD = bg
	goto I
aM:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ax = cV
	ay = cW
	az = cX
	aj = cY
	ba = c0
	bb = cZ
	goto aN
aV:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ax
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aB
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	bg = 0
	goto g
aO:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bc = c7
	goto aP
aQ:
	c9 = m.G0
	aA = c9 - 16
	m.G0 = aA
	m.StepsLeft = b - 1
	bd = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	aB = bd
	aC = aA
	goto aR
aS:
	m.StepsLeft = b - 1
	db = Fn5173(m, aB, ax, ay, az, aj)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aV
	}
	bf = db
	goto aT
aU:
	m.G0 = aC + 16
	bg = bf
	goto g
J:
	m.G0 = f + 32
	m.StepsLeft = b
	return aD
K:
	m.StepsLeft = b - 1
	Fn5000(m, C, 16829921)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = P
		k = Q
		l = C
		n = R
		o = S
		p = T
		q = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	dt = *(*int32)(unsafe.Add(a, _consts[76]))
	ak = dt
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4959(m, ak, 16986049, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		j = ak
		k = aE
		l = aF
		n = aG
		o = aH
		p = aI
		q = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dy = *(*int32)(unsafe.Add(a, _consts[75]))
	aJ = dy
	goto V
W:
	m.StepsLeft = b - 1
	Fn4959(m, aJ, 16985820, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		j = aJ
		k = bj
		l = bk
		n = bl
		o = bm
		p = bn
		q = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6653(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aV, aW, aX, aY, aZ, c, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, n, t, ab, ac, D, ad, ae, E, F, G, ba, bb, bc, bd, be int32
	var bf, bg, H, bh, bi, af, ag, bj, bk, u, v, w, o, bl, ah, bm int32
	var ai, bn, bo, bp, I, J, f, bq, aj, ak, al, br, bs, K, am, L int32
	var an, x, N, bt, ao, O, ap, aq, ar, q, y, bu, P, bv, bw, Q int32
	var as, R, i, r, bx, by, z, bz, at, au, j, A, p, av, bA, bB int32
	var aw, B, bC, bD, bE, s, bF, ax, bG, S, ay, az, C, T, U, bH int32
	var aA, bI, aB, bJ, g, bK, aC, aD, aE, bL, V, W, aF, aG, X, Y int32
	var bM, Z, aH, h, k, l, bN, aa, bO, aI, bP, aJ, bQ, aK, aL, bR int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, bS, bT, bU, bV, bW, bX, d int32
	var bY, bZ, b0 int32
	e = 0
	aV = m.G1
	if aV == 2 {
		goto c
	}
	n = l0
	t = l1
	ab = e
	ac = e
	D = e
	ad = e
	ae = e
	E = e
	F = e
	G = e
d:
	ba = m.G1
	if ba == 2 {
		goto e
	}
	H = e
f:
	bh = m.G1
	if bh == 0 {
		goto g
	}
	u = ab
	v = ac
	w = ad
	o = ae
h:
	bl = m.G1
	if v != 0 {
		goto i
	}
	ah = 1
j:
	if ah != 0 {
		goto k
	}
	aL = u
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 40
	aZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = a0
	t = a9
	ab = a1
	ac = a2
	D = a3
	ad = a5
	ae = a4
	E = a6
	F = a7
	G = a8
	goto d
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aU
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aT
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 40
	m.StepsLeft = b
	return 0
e:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	H = bg
	goto f
g:
	bi = m.G0
	af = bi - 16
	m.G0 = af
	ag = n + 8
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	u = 0
	v = bk & -3
	w = ag
	o = af
	goto h
i:
	ah = bl
	goto j
k:
	bm = m.G1
	ai = 0
	if base.B2i32(bm == ai)|base.B2i32(H == ai) != 0 {
		goto n
	}
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	J = t
	f = u
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	L = J
	an = v
	x = E
	N = G
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
	ao = w
	O = F
u:
	ap = L
	aq = f
	ar = an
	q = D
	y = ao
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = m.G1
	if bu == 0 {
		goto w
	}
	R = ap
	i = aq
	r = ar
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	at = R
	au = i
	j = r
z:
	A = at
	p = au
	av = q
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto B
	}
	B = av
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	C = A
	T = p
	U = B
E:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(H == 1) != 0 {
		goto F
	}
	g = T
G:
	bK = m.G1
	if bK == 0 {
		goto H
	}
	aG = C
	X = g
	Y = U
I:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	aH = X
K:
	h = aH
	k = j
	l = Y
a:
	bN = m.G1
	if bN == 0 {
		goto L
	}
M:
	aI = h
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
P:
	aJ = aI
Q:
	bQ = m.G1
	if bQ != 0 {
		goto R
	}
	aK = 1
S:
	aL = aK
	goto l
n:
	m.StepsLeft = b - 1
	Fn6657(m, n, t)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		aM = t
		aN = u
		aO = v
		aP = D
		aQ = w
		aR = E
		aS = F
		aT = G
		aU = 0
		goto b
	}
	goto o
p:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	I = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	J = base.B2i32(I == 2)
	f = I
	goto q
r:
	if J != 0 {
		aJ = f
		goto Q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	ak = 0
	al = base.B2i32(aj&8192 == ak)
	if al == ak {
		goto T
	}
	br = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bs = *(*int32)(unsafe.Add(a, uint32(f+20)))
	K = br
	am = bs
U:
	L = base.B2i32(K == 0)
	an = al
	x = K
	N = am
	goto s
T:
	K = int32(uint32(aj)>>15) & 127
	am = f + 12
	goto U
t:
	if L != 0 {
		aI = f
		goto N
	}
	ao = 0
	O = n + 4
	goto u
w:
	P = *(*int32)(unsafe.Add(a, uint32(N+y<<2)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if bv&32 != 0 {
		goto V
	}
	bw = *(*int32)(unsafe.Add(a, uint32(P+20)))
	Q = bw
W:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = as
	i = Q
	r = base.B2i32(as&65531 == 9)
	goto x
V:
	Q = P + 12
	goto W
y:
	if r != 0 {
		h = i
		k = r
		l = q
		goto a
	}
	if R&65535 == 11 {
		h = i
		k = r
		l = q
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(i+8)))
	z = by & -2
	if z == 0 {
		h = i
		k = z
		l = q
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(i+16)))
	at = bz & -2
	au = z
	j = z
	goto z
B:
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = bB - 1
	switch aw {
	case 0, 3:
	default:
		h = p
		k = j
		l = aw
		goto a
	}
	B = base.B2i32(A != p)
	goto C
D:
	if B != 0 {
		aG = A
		X = p
		Y = B
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+36)))
	s = j
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	ax = base.B2i32(bF != 2)
	if ax == 0 {
		goto Y
	}
	S = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if S != 0 {
		s = S
		goto X
	}
	ay = bE
	az = S
Z:
	C = ay
	T = az
	U = ax
	goto E
Y:
	bG = *(*int32)(unsafe.Add(a, uint32(s+28)))
	ay = bG
	az = s
	goto Z
F:
	aA = 0
	m.StepsLeft = b - 1
	bI = Fn6652(m, n, C, -1, 27, aA, aA)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bJ = m.G1
	if bJ == aB {
		aM = C
		aN = T
		aO = j
		aP = U
		aQ = y
		aR = x
		aS = O
		aT = N
		aU = aB
		goto b
	}
	g = bI
	goto G
H:
	aC = 4
	aD = g + aC
	aE = j + aC
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bL
	*(*int32)(unsafe.Add(a, uint32(aE))) = g
	V = g + 8
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	W = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = base.B2i32(W == 0)
	if W == 0 {
		h = g
		k = aF
		l = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W+8))) = g
	h = g
	k = aF
	l = V
	goto a
J:
	Z = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if Z != 0 {
		A = aG
		p = Z
		av = Y
		goto A
	}
	aH = Z
	goto K
L:
	aa = y + 1
	bO = base.B2i32(x != aa)
	if x != aa {
		ap = bO
		aq = h
		ar = k
		q = l
		y = aa
		goto v
	}
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	goto P
R:
	aK = aJ
	goto S
m:
	m.G0 = o + 16
	m.StepsLeft = b
	return aL
}
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aP, aQ, aR, aS, aT, c, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, d, R, S, T, U, x, V, W, k, am, an int32
	var X, Y, A, a8, a9, ba, bb, bc, bd, be, i, bf, ao, ap, Z, f int32
	var bg, aq, ar, bh, bi, bj, bk, bl, aa, bm, bn, bo, ab, ac, ad, bp int32
	var bq, br, bs, bt, bu, bv, as, bw, B, bx, at, by, bz, au, bA, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, bJ, av, bK, g, bL, aw, ax, C int32
	var D, bM, af, bN, bO, h, bP, ag, bQ, ay, bR, az, bS, aA, bT, bU int32
	var aB, aC, bV, aD, bW, aE, bX, E, F, ah, aF, aG, y, bY, aH, G int32
	var ai, H, I, bZ, J, aj, aI, b0, K, b1, b2, z, b3, aJ, L, ak int32
	var N, O, b4, P, al, aK, b5, b6, b7, aL, b8, aM, l, n, o, p int32
	var b9, ca, cb, cc, cd, Q, ce, cf, cg, ch, ci, aN, cj, q, r, s int32
	var t, u, v, w, ck, cl, cm, cn, co, cp, e, cq, cr, cs int32
	var ct, aO, cu, cv int64
	_, _ = bZ, b4
	j = 0
	aP = m.G1
	if aP == 2 {
		goto c
	}
	d = l0
	R = l1
	S = l2
	T = l3
	U = l4
	x = l5
	V = l6
	W = l7
	k = l8
	am = j
	an = j
	X = j
	Y = j
	A = j
d:
	a8 = m.G1
	if a8 == 2 {
		goto e
	}
	i = j
f:
	bf = m.G1
	if bf == 0 {
		goto g
	}
	Z = am
	f = an
h:
	bg = m.G1
	aq = 0
	if base.B2i32(bg == aq)|base.B2i32(i == aq) != 0 {
		goto i
	}
	g = Y
j:
	bL = m.G1
	if bL == 0 {
		goto k
	}
	C = Z
	D = X
l:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 1) != 0 {
		goto m
	}
	h = C
n:
	bP = m.G1
	if bP == 0 {
		goto o
	}
	l = k
	n = h
	o = D
	p = A
p:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 2) != 0 {
		goto q
	}
r:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	Q = d
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(i == 4) != 0 {
		goto u
	}
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 5) != 0 {
		goto w
	}
	aN = Q
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 56
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aU
	R = a7
	S = aV
	T = aW
	U = aX
	x = aY
	V = aZ
	W = a0
	k = a1
	am = a2
	an = a3
	X = a4
	Y = a5
	A = a6
	goto d
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = w
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = v
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 56
	m.StepsLeft = b
	return 0
e:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto f
g:
	ao = m.G0
	ap = ao - 48
	m.G0 = ap
	Z = ao
	f = ap
	goto h
i:
	ar = 0
	bh = m.G1
	if bh == 2 {
		goto z
	}
	ab = 7
	ac = ar
	ad = 16
A:
	bp = m.G1
	if bp == 2 {
		goto B
	}
	as = ar
C:
	bw = m.G1
	if bw == 0 {
		goto D
	}
	B = ab
E:
	bx = m.G1
	at = 0
	if base.B2i32(bx == at)|base.B2i32(as == at) != 0 {
		goto F
	}
	au = B
G:
	bA = m.G1
	if bA == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		q = d
		r = k
		s = Z
		t = X
		u = Y
		v = A
		w = 0
		goto a
	}
	g = av
	goto j
z:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aa)))
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = bm
	ac = bn
	ad = bo
	goto A
I:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ad
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 12
	av = 0
	goto b
B:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	as = bv
	goto C
D:
	B = ab<<12 | 256 | 26
	goto E
F:
	m.StepsLeft = b - 1
	by = Fn5522(m, ac, B, ad)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto I
	}
	au = by
	goto G
H:
	av = au
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = 0
	aw = g + 4
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	if x != 0 {
		goto J
	}
	ax = 104
K:
	C = ax
	D = aw
	goto l
J:
	ax = 112
	goto K
m:
	af = 1
	m.StepsLeft = b - 1
	bN = Fn5534(m, af, C)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == af {
		q = d
		r = k
		s = C
		t = D
		u = g
		v = A
		w = af
		goto a
	}
	h = bN
	goto n
o:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(h+17))) = ag
	bQ = 1
	*(*uint8)(unsafe.Add(a, uint32(h+16))) = uint8(bQ)
	*(*int32)(unsafe.Add(a, uint32(h+20))) = ag
	ay = h + 86
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if x != 0 {
		goto L
	}
	az = ag
M:
	bS = bR&65503 | az
	*(*uint16)(unsafe.Add(a, uint32(ay))) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	ct = *(*int64)(unsafe.Add(a, uint32(d+48)))
	*(*int64)(unsafe.Add(a, uint32(h+96))) = ct
	aA = h + 84
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	bU = bT | 32
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bU)
	if k != 0 {
		goto N
	}
	aB = 20082592
O:
	aO = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = aO
	aC = 0
	bV = *(*int32)(unsafe.Add(a, uint32(d+100)))
	if aC < bV {
		goto P
	}
	aD = aC
Q:
	bW = base.I32_wrap_i64(aO)&65023 | aD
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(bW)
	aE = d + 40
	bX = *(*int32)(unsafe.Add(a, uint32(aE)))
	E = *(*int32)(unsafe.Add(a, uint32(bX+452)))
	F = f + 32
	ah = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = ah + 380
	aG = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(aG)))
	bY = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(ah+388)))
	G = 0
	ai = bY - 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(uint32(ai-G)>>1) + G
	I = *(*int32)(unsafe.Add(a, uint32(aH+H<<2)))
	if y == I {
		goto S
	}
	bZ = base.B2i32(uint32(I) < uint32(y))
	if uint32(I) < uint32(y) {
		goto T
	}
	J = G
U:
	if uint32(I) < uint32(y) {
		goto V
	}
	aj = H - 1
W:
	if uint32(J) <= uint32(aj) {
		G = J
		ai = aj
		goto R
	}
	aI = J - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + E
	b0 = *(*int32)(unsafe.Add(a, uint32(aH+aI<<2)))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = y - b0
X:
	K = f + 24
	b1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	z = b1 + b2
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ah+388)))
	L = 0
	ak = b3 - 1
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(uint32(ak-L)>>1) + L
	O = *(*int32)(unsafe.Add(a, uint32(aJ+N<<2)))
	if z == O {
		goto Z
	}
	b4 = base.B2i32(uint32(O) < uint32(z))
	if uint32(O) < uint32(z) {
		goto aa
	}
	P = L
ab:
	if uint32(O) < uint32(z) {
		goto ac
	}
	al = N - 1
ad:
	if uint32(P) <= uint32(al) {
		L = P
		ak = al
		goto Y
	}
	aK = P - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aK + E
	b5 = *(*int32)(unsafe.Add(a, uint32(aJ+aK<<2)))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = z - b5
ae:
	cu = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = cv
	b6 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+4)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if aL != 0 {
		goto af
	}
	aM = 2
ag:
	l = aM
	n = b7
	o = f + 8
	p = f + 40
	goto p
L:
	az = 32
	goto M
N:
	aB = k
	goto O
P:
	aD = 512
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = E + H
	goto X
T:
	J = H + 1
	goto U
V:
	aj = ai
	goto W
Z:
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = E + N
	goto ae
aa:
	P = N + 1
	goto ab
ac:
	al = ak
	goto ad
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = b8
	goto ag
q:
	m.StepsLeft = b - 1
	Fn7009(m, g, R, S, T, U, o, n, x, V, W, l, p)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		q = d
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 2
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	cc = Fn6699(m, g, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = d
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 3
		goto a
	}
	Q = cc
	goto t
u:
	m.StepsLeft = b - 1
	Fn7010(m, g)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		q = Q
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 4
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	ch = Fn7011(m, g)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = Q
		r = l
		s = n
		t = o
		u = g
		v = p
		w = 5
		goto a
	}
	aN = ch
	goto x
y:
	m.G0 = f + 48
	m.StepsLeft = b
	return aN
}
func Fn7316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, b8, b9, ca, cb, cc, v, cd, ce, cf, cg, Q, R, aU, aV, ch int32
	var ci, cj, ck, cl, cm, cn, j, co, cp, aW, d, I, cq, aX, cr, J int32
	var S, cs, aY, ax, ct, cu, cv, cw, cx, w, cy, cz, cA, cB, cC, cD int32
	var ay, T, U, V, aZ, a0, cE, cF, cG, cH, cI, cJ, cK, az, cL, cM int32
	var aA, a1, cN, cO, cP, W, X, aB, cQ, a2, a3, cR, cS, k, cT, cU int32
	var a4, Y, Z, aC, cV, a5, a6, a7, cW, a8, a9, ba, bb, cX, bc, cY int32
	var cZ, bd, be, bf, bg, c0, c1, c2, c3, c4, c5, x, c6, c7, c8, bh int32
	var c9, e, da, db, l, c, dc, aa, dd, bi, bj, f, de, df, bk, bl int32
	var dg, aD, aE, dh, di, bm, dj, aF, dk, K, L, dl, ab, N, dm, bn int32
	var dn, do, dp, dq, ac, dr, bo, ds, dt, aG, du, aH, ad, dv, bp, aI int32
	var dw, dx, dy, dz, dA, dB, bq, dC, ae, dD, dE, dF, dG, dH, dI, dJ int32
	var aJ, dK, br, dL, dM, dN, bs, bt, dO, bu, dP, dQ, dR, bv, dS, dT int32
	var dU, dV, dW, dX, bw, dY, dZ, d0, d1, af, ag, O, d2, bx, d3, ah int32
	var ai, d4, aK, d5, d6, d7, d8, d9, y, ea, eb, ec, ed, ee, ef, aL int32
	var aj, ak, al, by, bz, eg, eh, ei, ej, ek, el, em, aM, en, eo, aN int32
	var bA, ep, eq, er, am, an, aO, es, bB, bC, et, eu, n, ev, ew, bD int32
	var ao, ap, aP, ex, bE, bF, bG, ey, bH, bI, bJ, bK, ez, bL, eA, eB int32
	var bM, bN, bO, bP, eC, eD, eE, eF, eG, eH, z, eI, eJ, eK, bQ, eL int32
	var g, eM, eN, bR, aq, bS, eO, eP, h, eQ, p, q, r, s, eR, eS int32
	var eT, eU, eV, eW, A, eX, eY, eZ int32
	var bT, e0, e1, aQ, o, e2, B, C, e3, P, i, ar, as, bU, at, bV float64
	var bW, bX, e4, au, av, D, E, aR, bY, e5, aS, e6, aT, e7, F, bZ float64
	var b0, b1, b2, b3, b4, G, H, e8, b5, b6, t, u float64
	var b7 int64
	aw = 0
	bT = float64(0)
	b8 = m.G1
	if b8 == 2 {
		goto n
	}
	Q = l0
	R = l1
	aU = aw
	aQ = bT
	o = bT
	aV = aw
o:
	ch = m.G1
	if ch == 2 {
		goto p
	}
	j = aw
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	d = aU
	I = aV
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	J = Q
	S = R
	B = aQ
u:
	cs = m.G1
	aY = 0
	if base.B2i32(cs == aY)|base.B2i32(j == aY) != 0 {
		goto v
	}
	e = S
w:
	da = m.G1
	if da == 0 {
		goto x
	}
	l = J
	c = e
	C = B
y:
	dc = m.G1
	if dc != 0 {
		goto z
	}
	aa = base.B2i32(c&1 == 0)
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	f = aa
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	aE = l
	au = C
	av = o
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 1) != 0 {
		goto F
	}
	aF = c
G:
	dk = m.G1
	if dk == 0 {
		h = aF
		goto a
	}
	K = aE
	L = aF
	D = au
	E = av
c:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	ab = K
	N = L
I:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 2) != 0 {
		goto J
	}
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	ac = ab
M:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	aG = N
O:
	du = m.G1
	if du == 0 {
		h = aG
		goto a
	}
	aH = ac
	ad = aG
	aR = D
	bY = E
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	aI = aH
	aS = bY
R:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 4) != 0 {
		goto S
	}
	b4 = aR
T:
	af = aI
	ag = ad
	G = b4
	H = aS
	O = f
d:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	ah = af
	ai = ag
V:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(j == 5) != 0 {
		goto W
	}
	g = ai
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
Z:
	bR = ah
	aq = g
	b5 = G
	b6 = H
	bS = O
aa:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
ac:
	h = aq
a:
	eQ = m.G1
	if eQ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 32
	cc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+8))
	e0 = *(*float64)(unsafe.Add(a, uint32(v)+12))
	e1 = *(*float64)(unsafe.Add(a, uint32(v)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	Q = cd
	R = cg
	aU = ce
	aQ = e0
	o = e1
	aV = cf
	goto o
b:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = s
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(A)+12)) = t
	*(*float64)(unsafe.Add(a, uint32(A)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = r
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 32
	m.StepsLeft = b
	return 0
p:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	j = cn
	goto q
r:
	cp = m.G0
	aW = cp - 16
	m.G0 = aW
	d = aW
	I = base.B2i32(R != 5)
	goto s
t:
	if I != 0 {
		l = Q
		c = R
		C = aQ
		goto y
	}
	e2 = *(*float64)(unsafe.Add(a, uint32(Q+12)))
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	cr = *(*int32)(unsafe.Add(a, _consts[46]))
	J = aX
	S = cr
	B = e2
	goto u
v:
	ax = 0
	ct = m.G1
	if ct == 2 {
		goto ae
	}
	ay = J
	T = S
	U = 4
	V = 20
	aZ = ax
	a0 = ax
af:
	cE = m.G1
	if cE == 2 {
		goto ag
	}
	az = ax
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	W = ay
	X = aZ
	aB = a0
aj:
	cQ = m.G1
	a2 = 0
	if base.B2i32(cQ == a2)|base.B2i32(az == a2) != 0 {
		goto ak
	}
	k = W
al:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if k&3 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y&31 != 26 {
		goto e
	}
	if Y&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y & -131078
	a6 = Y
	a7 = a4
an:
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	a8 = a6
	a9 = a7
	ba = base.B2i32(cW&64 == 0)
ao:
	if ba != 0 {
		goto ap
	}
	bb = 1
aq:
	if bb != 0 {
		goto ar
	}
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c9 = m.G1
	if c9 == 1 {
		p = J
		q = S
		t = B
		u = o
		r = I
		s = 0
		goto b
	}
	e = bh
	goto w
ae:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 24
	cx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	cz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ay = cy
	T = cD
	U = cz
	V = cA
	aZ = cB
	a0 = cC
	goto af
h:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bg
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aB
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 24
	bh = 0
	goto g
ag:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	az = cK
	goto ah
ai:
	cM = m.G0
	aA = cM - 16
	m.G0 = aA
	a1 = 12
	cN = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+a1)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+328)))
	W = cP
	X = aA
	aB = aA + a1
	goto aj
ak:
	a3 = 1
	m.StepsLeft = b - 1
	cR = Fn5519(m, W, T, U, a3, V, aB)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == a3 {
		bd = W
		be = U
		bf = V
		bg = 0
		goto h
	}
	k = cR
	goto al
am:
	a8 = U
	a9 = V
	ba = T
	goto ao
e:
	Z = int32(uint32(a4-12) >> 2)
	aC = 127
	cV = base.B2i32(uint32(Z) < uint32(aC))
	if uint32(Z) < uint32(aC) {
		goto au
	}
	a5 = aC
av:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = a5<<19 | 1610612736
	a6 = cV
	a7 = Z
	goto an
au:
	a5 = Z
	goto av
ap:
	bb = cT
	goto aq
ar:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(az == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn5520(m, k)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cY = m.G1
	if cY == bc {
		bd = k
		be = a8
		bf = a9
		bg = bc
		goto h
	}
	goto ax
at:
	m.G0 = X + 16
	bh = k
	goto g
x:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = base.F64_mul(B, B)
	if e == 0 {
		h = e
		goto a
	}
	if e&3 != 0 {
		h = e
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if db&8 == 0 {
		bR = J
		aq = e
		b5 = B
		b6 = o
		bS = I
		goto aa
	}
	h = e
	goto a
z:
	aa = I
	goto A
B:
	if aa != 0 {
		f = base.B2i32(c == 0)
		goto C
	}
	bi = c >> 1
	bj = l + 12
	e3 = *(*float64)(unsafe.Add(a, uint32(bj)))
	af = bj
	ag = bi
	G = base.F64_convert_i32_s(bi)
	H = e3
	O = aa
	goto d
D:
	if f != 0 {
		K = l
		L = c
		D = C
		E = o
		goto c
	}
	if c&2 != 0 {
		K = l
		L = c
		D = C
		E = o
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	switch df&31 - 4 {
	case 0:
	default:
		K = l
		L = c
		D = C
		E = o
		goto c
	case 6:
		aH = l
		ad = c
		aR = C
		bY = o
		goto P
	}
	bk = 12
	P = *(*float64)(unsafe.Add(a, uint32(l+bk)))
	i = *(*float64)(unsafe.Add(a, uint32(c+bk)))
	b7 = base.I64_reinterpret_f64(i)
	bl = base.I32_wrap_i64(int64(uint64(b7)>>52)) & 2047
	if uint32(bl) <= 1074 {
		goto ay
	}
	bW = i
az:
	bX = bW
aA:
	dg = base.B2i32(base.F64_lt(P, float64(0)) == 0)
	if base.F64_lt(P, float64(0)) == 0 {
		af = dg
		ag = c
		G = i
		H = P
		O = f
		goto d
	}
	aD = base.F64_eq(i, bX)
	if aD != 0 {
		af = aD
		ag = c
		G = i
		H = P
		O = f
		goto d
	}
	m.StepsLeft = b - 1
	e4 = Fn12502(m, base.F64_neg(P), i)
	a = m.M
	b = m.StepsLeft
	aE = aD
	au = i
	av = e4
	goto E
ay:
	if uint32(bl) <= 1021 {
		goto aB
	}
	ar = base.F64_abs(i)
	as = base.F64_sub(base.F64_add(base.F64_add(ar, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), ar)
	if base.F64_gt(as, float64(0.5)) != 0 {
		goto aC
	}
	bU = base.F64_add(ar, as)
	if base.F64_le(as, float64(-0.5)) == 0 {
		at = bU
		goto i
	}
	at = base.F64_add(bU, float64(1))
i:
	if b7 < 0 {
		goto aD
	}
	bV = at
aE:
	bW = bV
	goto az
aB:
	bX = base.F64_mul(i, float64(0))
	goto aA
aC:
	at = base.F64_add(base.F64_add(ar, as), float64(-1))
	goto i
aD:
	bV = base.F64_neg(at)
	goto aE
F:
	m.StepsLeft = b - 1
	di = Fn4391(m, av, au)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dj = m.G1
	if dj == bm {
		p = aE
		q = c
		t = au
		u = av
		r = f
		s = bm
		goto b
	}
	aF = di
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ab = d + 12
	N = d + 8
	goto I
J:
	bn = 1
	m.StepsLeft = b - 1
	Fn7301(m, ab, N, bn)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == bn {
		p = ab
		q = N
		t = D
		u = E
		r = f
		s = 2
		goto b
	}
	goto K
L:
	dp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ac = dq
	goto M
N:
	bo = 1
	m.StepsLeft = b - 1
	ds = Fn10737(m, ac, 134, bo, d)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == bo {
		p = ac
		q = N
		t = D
		u = E
		r = f
		s = 3
		goto b
	}
	aG = ds
	goto O
Q:
	bp = aH + 12
	e5 = *(*float64)(unsafe.Add(a, uint32(bp)))
	aI = bp
	aS = e5
	goto R
S:
	dx = m.G1
	if dx == 2 {
		goto aF
	}
	ae = ad
	aT = float64(0)
aG:
	dD = m.G1
	if dD == 2 {
		goto aH
	}
	aJ = 0
aI:
	dK = m.G1
	br = 0
	if base.B2i32(dK == br)|base.B2i32(aJ == br) != 0 {
		goto aJ
	}
	F = aT
aK:
	dM = m.G1
	dN = m.G1
	if dN != 0 {
		goto aL
	}
	bs = base.F64_ne(base.F64_abs(F), math.Float64frombits(uint64(0x7ff0000000000000)))
aM:
	if bs != 0 {
		goto aN
	}
	bt = 1
aO:
	if bt != 0 {
		goto aP
	}
	b1 = F
aQ:
	dR = m.G1
	if dR == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d1 = m.G1
	if d1 == 1 {
		p = aI
		q = ad
		t = aR
		u = aS
		r = f
		s = 4
		goto b
	}
	b4 = b3
	goto T
aF:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(bq)))
	e6 = *(*float64)(unsafe.Add(a, uint32(bq)+4))
	ae = dC
	aT = e6
	goto aG
k:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bv
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ae
	*(*float64)(unsafe.Add(a, uint32(bw)+4)) = b2
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 12
	b3 = float64(0)
	goto j
aH:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aJ = dJ
	goto aI
aJ:
	m.StepsLeft = b - 1
	e7 = Fn4157(m, ae)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		b2 = aT
		bv = 0
		goto k
	}
	F = e7
	goto aK
aL:
	bs = ae
	goto aM
aN:
	bt = dM
	goto aO
aP:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aJ == 1) != 0 {
		goto aS
	}
aT:
	dQ = m.G1
	if dQ != 0 {
		goto aU
	}
	if base.F64_lt(F, float64(0)) != 0 {
		goto aV
	}
	bZ = math.Float64frombits(uint64(0x7ff0000000000000))
aW:
	b0 = bZ
aX:
	b1 = b0
	goto aQ
aS:
	m.StepsLeft = b - 1
	Fn4977(m, 16884249, 0)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dP = m.G1
	if dP == bu {
		b2 = F
		bv = bu
		goto k
	}
	goto aT
aU:
	b0 = F
	goto aX
aV:
	bZ = math.Float64frombits(uint64(0xfff0000000000000))
	goto aW
aR:
	b3 = b1
	goto j
U:
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx
	d3 = *(*int32)(unsafe.Add(a, _consts[46]))
	ah = bx
	ai = d3
	goto V
W:
	aK = 0
	d5 = m.G1
	if d5 == 2 {
		goto aY
	}
	aL = ah
	aj = ai
	ak = 4
	al = 20
	by = aK
	bz = aK
aZ:
	eg = m.G1
	if eg == 2 {
		goto a0
	}
	aM = aK
a1:
	en = m.G1
	if en == 0 {
		goto a2
	}
	am = aL
	an = by
	aO = bz
a3:
	es = m.G1
	bB = 0
	if base.B2i32(es == bB)|base.B2i32(aM == bB) != 0 {
		goto a4
	}
	n = am
a5:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto a6
	}
	bD = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if n&3 != 0 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao&31 != 26 {
		goto f
	}
	if ao&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao & -131078
	bF = ao
	bG = bD
a7:
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	bH = bF
	bI = bG
	bJ = base.B2i32(ey&64 == 0)
a8:
	if bJ != 0 {
		goto a9
	}
	bK = 1
ba:
	if bK != 0 {
		goto bb
	}
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eL = m.G1
	if eL == 1 {
		p = ah
		q = ai
		t = G
		u = H
		r = O
		s = 5
		goto b
	}
	g = bQ
	goto X
aY:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 24
	d9 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(y)))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aL = ea
	aj = ef
	ak = eb
	al = ec
	by = ed
	bz = ee
	goto aZ
m:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bP
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = aO
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	bQ = 0
	goto l
a0:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aM = em
	goto a1
a2:
	eo = m.G0
	aN = eo - 16
	m.G0 = aN
	bA = 12
	ep = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+bA)))
	er = *(*int32)(unsafe.Add(a, uint32(eq+328)))
	am = er
	an = aN
	aO = aN + bA
	goto a3
a4:
	bC = 1
	m.StepsLeft = b - 1
	et = Fn5519(m, am, aj, ak, bC, al, aO)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bC {
		bM = am
		bN = ak
		bO = al
		bP = 0
		goto m
	}
	n = et
	goto a5
a6:
	bH = ak
	bI = al
	bJ = aj
	goto a8
f:
	ap = int32(uint32(bD-12) >> 2)
	aP = 127
	ex = base.B2i32(uint32(ap) < uint32(aP))
	if uint32(ap) < uint32(aP) {
		goto be
	}
	bE = aP
bf:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bE<<19 | 1610612736
	bF = ex
	bG = ap
	goto a7
be:
	bE = ap
	goto bf
a9:
	bK = ev
	goto ba
bb:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(aM == 1) != 0 {
		goto bg
	}
bh:
	goto bc
bg:
	m.StepsLeft = b - 1
	Fn5520(m, n)
	a = m.M
	b = m.StepsLeft
	bL = 1
	eA = m.G1
	if eA == bL {
		bM = n
		bN = bH
		bO = bI
		bP = bL
		goto m
	}
	goto bh
bd:
	m.G0 = an + 16
	bQ = n
	goto l
Y:
	m.StepsLeft = b - 1
	e8 = Fn12502(m, H, G)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(g+12))) = e8
	if g == 0 {
		h = g
		goto a
	}
	if g&3 != 0 {
		h = g
		goto a
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if eN&8 != 0 {
		h = g
		goto a
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn10463(m, aq)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		p = bR
		q = aq
		t = b5
		u = b6
		r = bS
		s = 6
		goto b
	}
	goto ac
ad:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
}
func Fn7685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, a1, a2, a3, a4, d, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, g, L, N, O, j, ah, ai, aj, ak, al, bf, bg, bh, bi, bj int32
	var bk, bl, k, bm, P, am, an, bn, Q, ao, bo, R, ap, q, e, r int32
	var s, l, bp, bq, n, br, aq, ar, bs, bt, bu, bv, bw, S, bx, by int32
	var bz, T, t, as, bA, u, bB, bC, bD, bE, bF, bG, bH, bI, at, bJ int32
	var bK, v, bL, bM, au, bN, av, bO, bP, bQ, bR, bS, bT, U, bU, bV int32
	var bW, aw, bX, i, bY, ax, ay, bZ, b0, b1, az, V, b2, b3, w, W int32
	var aA, aB, aC, b4, X, aD, b5, aE, Y, aF, o, b6, b7, x, y, b8 int32
	var Z, b9, ca, cb, cc, cd, z, ce, cf, cg, ch, A, B, aG, aH, ci int32
	var cj, ck, cl, cm, cn, co, aI, cp, cq, aJ, cr, aa, C, cs, aK, ct int32
	var cu, ab, cv, aL, cw, cx, cy, cz, cA, cB, cC, D, cD, cE, cF, aM int32
	var aN, cG, aO, ac, E, p, cH, cI, F, cJ, cK, cL, c, cM, aP, aQ int32
	var cN, cO, aR, ad, aS, cP, aT, cQ, cR, cS, cT, cU, aU, cV, cW, ae int32
	var aV, cX, cY, cZ, c0, c1, c2, c3, aW, c4, c5, G, c6, af, ag, c7 int32
	var aX, c8, c9, da, db, dc, dd, de, df, aY, dg, dh, di, dj, dk, H int32
	var I, J, K, dl, dm, dn, do, dp, dq, f, dr, ds, dt int32
	var aZ, du, dv int64
	h = 0
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	g = l0
	L = l1
	N = l2
	O = l3
	j = l4
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
h:
	bf = m.G1
	if bf == 2 {
		goto i
	}
	k = h
j:
	bm = m.G1
	if bm == 0 {
		goto k
	}
	q = ah
	e = ai
	r = aj
	s = ak
	l = al
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	n = q
n:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(k == aq) != 0 {
		goto o
	}
	i = r
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	x = n
	y = e
r:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aO = i
t:
	ac = x
	E = y
	p = aO
b:
	cH = m.G1
	if cH == 0 {
		goto u
	}
	F = ac
v:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	c = F
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	aR = c
	ad = E
	aS = p
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	dk = m.G1
	if dk == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 40
	a4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = a5
	L = be
	N = a6
	O = a7
	j = a8
	ah = a9
	ai = ba
	aj = bc
	ak = bb
	al = bd
	goto h
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = K
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
	m.StepsLeft = b
	return 0
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	k = bl
	goto j
k:
	P = 0
	am = *(*int32)(unsafe.Add(a, uint32(g+128)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 2 <= uint32(an) {
		goto D
	}
	Q = P
E:
	ao = *(*int32)(unsafe.Add(a, uint32(am+4)))
	if 2 <= uint32(ao) {
		goto F
	}
	R = P
G:
	ap = Q + R
	q = base.B2i32(ap <= 0)
	e = Q
	r = P
	s = R
	l = ap
	goto l
D:
	bn = *(*int32)(unsafe.Add(a, uint32(an+4)))
	Q = bn
	goto E
F:
	bo = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	R = bo
	goto G
m:
	if q != 0 {
		ac = q
		E = e
		p = r
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+204)))
	n = bq
	goto n
o:
	ar = 0
	bs = m.G1
	if bs == 2 {
		goto H
	}
	T = n
	t = l
	as = ar
I:
	bA = m.G1
	if bA != 0 {
		goto J
	}
	u = t<<2 + 8
K:
	bB = m.G1
	bC = m.G1
	if bC == 2 {
		goto L
	}
	at = ar
M:
	if base.B2i32(bB == 0)|base.B2i32(at == 0) != 0 {
		goto N
	}
	v = u
O:
	bL = m.G1
	if bL == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		H = n
		I = e
		J = r
		K = 0
		goto a
	}
	i = aw
	goto p
Q:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = u
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	aw = 0
	goto c
H:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	by = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = bx
	t = by
	as = bz
	goto I
J:
	u = as
	goto K
L:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	at = bI
	goto M
N:
	m.StepsLeft = b - 1
	bJ = Fn5695(m, u)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto Q
	}
	v = bJ
	goto O
P:
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	au = bM + 8
	bN = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bN
	av = v + 4
	*(*int32)(unsafe.Add(a, uint32(av))) = t
	*(*int32)(unsafe.Add(a, uint32(au))) = v
	aw = av
	goto c
q:
	if 1073741824 <= uint32(e) {
		aR = n
		ad = e
		aS = i
		goto z
	}
	ax = i + 4
	if e == 0 {
		goto d
	}
	ay = e << 2
	if ay == 0 {
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g+128)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	base.MemoryCopy(m, ax, b1, ay)
d:
	if 0 < s {
		goto R
	}
	o = e
S:
	b6 = base.B2i32(l <= o)
	if l <= o {
		ac = b6
		E = o
		p = i
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+204)))
	x = b7
	y = o
	goto r
R:
	az = *(*int32)(unsafe.Add(a, uint32(g+128)))
	V = *(*int32)(unsafe.Add(a, uint32(az)))
	b2 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	w = e
	W = h
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 2
	aB = *(*int32)(unsafe.Add(a, uint32(b3+W<<(uint(aA)%32))))
	if uint32(V) < uint32(aA) {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if aC <= 0 {
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	X = b4
	aD = aC
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b5 == aB {
		Y = w
		goto V
	}
	aE = aD - 1
	if aE != 0 {
		X = X + 4
		aD = aE
		goto U
	}
e:
	*(*int32)(unsafe.Add(a, uint32(ax+w<<2))) = aB
	Y = w + 1
V:
	aF = W + 1
	if aF != s {
		w = Y
		W = aF
		goto T
	}
	o = Y
	goto S
s:
	Z = 0
	b9 = m.G1
	if b9 == 2 {
		goto W
	}
	A = x
	B = y
	aG = Z
	aH = Z
X:
	ci = m.G1
	if ci == 2 {
		goto Y
	}
	aI = Z
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	aa = aG
	C = aH
ab:
	cs = m.G1
	aK = 0
	if base.B2i32(cs == aK)|base.B2i32(aI == aK) != 0 {
		goto ac
	}
	ab = C
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cG = m.G1
	if cG == aN {
		H = x
		I = y
		J = i
		K = aN
		goto a
	}
	aO = aM
	goto t
W:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	cf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = ce
	B = cf
	aG = ch
	aH = cg
	goto X
af:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(D))) = A
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	aM = 0
	goto f
Y:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aI = co
	goto Z
aa:
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	aJ = 8
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aJ)))
	aa = B<<2 + aJ
	C = cr
	goto ab
ac:
	m.StepsLeft = b - 1
	ct = Fn5717(m, C, aa)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto af
	}
	ab = ct
	goto ad
ae:
	aL = ab + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = B
	cw = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(cw+8))) = ab
	aM = aL
	goto f
u:
	cI = *(*int32)(unsafe.Add(a, uint32(g+204)))
	F = cI
	goto v
w:
	m.StepsLeft = b - 1
	cK = Fn7281(m, F, 0, 40, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		H = F
		I = E
		J = p
		K = 2
		goto a
	}
	c = cK
	goto x
y:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	du = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = du
	dv = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = dv
	*(*int32)(unsafe.Add(a, uint32(c+36))) = L
	*(*int32)(unsafe.Add(a, uint32(c+32))) = O
	*(*int32)(unsafe.Add(a, uint32(c+28))) = N
	*(*int32)(unsafe.Add(a, uint32(c+24))) = p
	aP = g + 208
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ + 1
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	cO = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cN&32767 | cO<<15
	m.StepsLeft = b
	return c
A:
	aT = 0
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	ae = 4
	aV = aT
ah:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	aW = aT
aj:
	c4 = m.G1
	if c4 == 0 {
		goto ak
	}
	af = ae
	ag = aV
al:
	c7 = m.G1
	aX = 0
	if base.B2i32(c7 == aX)|base.B2i32(aW == aX) != 0 {
		goto am
	}
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
ap:
	dj = m.G1
	if dj == 1 {
		H = aR
		I = ad
		J = aS
		K = 3
		goto a
	}
	goto B
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aU)))
	cW = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ae = cV
	aV = cW
	goto ah
aq:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = af
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto ap
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aW = c3
	goto aj
ak:
	c5 = m.G0
	G = c5 - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G))) = ae
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ad
	c6 = *(*int32)(unsafe.Add(a, _consts[21]))
	af = c6
	ag = G
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, af, 16960390, ag)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7791(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aF, aG, aH, aI, aJ, k, aK, aL, aM, aN, aO, c, l, i, P int32
	var Q, aP, aQ, aR, aS, aT, aU, aV, R, aW, S, T, d, B, aX, U int32
	var V, aY, aZ, j, C, s, D, E, F, t, W, u, v, a0, X, a1 int32
	var a2, a3, Y, n, Z, a4, g, a5, w, o, e, aa, ab, ac, ad, x int32
	var ae, af, ag, ah, ai, aj, ak, al, G, H, a6, a7, a8, a9, ba, bb int32
	var bc, p, bd, be, bf int32
	var I, am, an, bg, bh, f, h, ao, ap, aq, ar, J, K, q, y, as int64
	var at, r, L, au, av, aw, N, ax, ay, az, aA, z, O, aB, aC, aD int64
	var aE, bi, bj, bk int64
	A = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	c = l0
	l = l1
	i = l2
	P = A
	Q = A
f:
	aP = m.G1
	if aP == 2 {
		goto g
	}
	R = A
h:
	aW = m.G1
	if aW == 0 {
		goto i
	}
	d = P
	B = Q
j:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(R == U) != 0 {
		goto k
	}
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
c:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aK
	l = aO
	i = aL
	P = aM
	Q = aN
	goto f
n:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = b
	return
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto h
i:
	S = c + 160
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		goto c
	}
	d = T
	B = S
	goto j
k:
	V = 1
	m.StepsLeft = b - 1
	Fn7789(m, c, l, d, V, i)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == V {
		goto n
	}
	goto l
m:
	j = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	if j == 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if s == 0 {
		u = C
		v = s
		goto b
	}
	if C != s {
		u = C
		v = s
		goto b
	}
	D = l + 1
	E = 16893928
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if t == 0 {
		u = F
		v = t
		goto b
	}
	W = 1
	if F == t {
		D = D + W
		E = E + W
		goto o
	}
	u = F
	v = t
b:
	if v-u != 0 {
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if a0 == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if X == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a1 == a2 {
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if Y-1 <= a3 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if n == 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(i)))
	if I < 0 {
		goto a
	}
	Z = base.I32_wrap_i64(I)
	a4 = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if Z != a4 {
		goto a
	}
	g = base.I32_wrap_i64(int64(uint64(I) >> 32))
	a5 = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if a5-n < g {
		goto a
	}
	am = 0
	an = 1
	w = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if w <= 0 {
		goto p
	}
	if g < w {
		goto q
	}
	bg = int64(*(*int32)(unsafe.Add(a, uint32(c+60))))
	bh = int64(*(*int32)(unsafe.Add(a, uint32(c+56))))
	o = n + w
	e = w
	f = bg
	h = bh
d:
	if e < g {
		goto r
	}
	z = f
	O = h
	aj = e
s:
	*(*int32)(unsafe.Add(a, uint32(c+52))) = aj
	aB = 2147483647
	if uint64(aB) <= uint64(z) {
		goto t
	}
	aC = z
u:
	*(*uint32)(unsafe.Add(a, uint32(c+60))) = uint32(aC)
	aD = 2147483647
	if uint64(aD) <= uint64(O) {
		goto v
	}
	aE = O
w:
	ak = base.I32_wrap_i64(aE)
	*(*int32)(unsafe.Add(a, uint32(c+56))) = ak
	if z != 0 {
		goto a
	}
	if Y <= ak {
		goto a
	}
	al = 40
	G = j + al
	H = d + al
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a6 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X
	bk = *(*int64)(unsafe.Add(a, uint32(d+28)))
	*(*int32)(unsafe.Add(a, uint32(j+52))) = Z
	*(*int64)(unsafe.Add(a, uint32(j+44))) = bk
a:
	m.StepsLeft = b - 1
	Fn5720(m, d, 56)
	a = m.M
	b = m.StepsLeft
	goto c
p:
	o = n
	e = 0
	f = am
	h = an
	goto d
q:
	o = n
	e = 0
	f = am
	h = an
	goto d
r:
	if (g-e)&1 != 0 {
		goto y
	}
	ac = o
	J = f
	K = h
	ad = e
z:
	if e != g-1 {
		goto A
	}
	az = J
	aA = K
B:
	z = az
	O = aA
	aj = g
	goto s
y:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa != 9 {
		goto C
	}
	aq = f
	ar = (h-1)&-8 + 8
D:
	ab = 1
	ac = o + ab
	J = aq
	K = ar + 1
	ad = e + ab
	goto z
C:
	if f != 0 {
		goto E
	}
	ao = h
F:
	if aa == 32 {
		goto G
	}
	ap = ao
H:
	aq = ap
	ar = h
	goto D
E:
	ao = f
	goto F
G:
	ap = f
	goto H
A:
	x = ac
	ae = g - ad
	q = J
	y = K
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if af == 9 {
		goto J
	}
	if q != 0 {
		goto K
	}
	as = y
L:
	if af == 32 {
		goto M
	}
	at = as
N:
	r = at
	L = y
O:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(x+1))))
	if ag != 9 {
		goto P
	}
	N = r
	ax = L&-8 + 8
Q:
	ah = 2
	ay = ax + 1
	ai = ae - ah
	if ai != 0 {
		x = x + ah
		ae = ai
		q = N
		y = ay
		goto I
	}
	az = N
	aA = ay
	goto B
J:
	r = q
	L = (y-1)&-8 + 8
	goto O
K:
	as = q
	goto L
M:
	at = q
	goto N
P:
	au = L + 1
	if r != 0 {
		goto R
	}
	av = au
S:
	if ag == 32 {
		goto T
	}
	aw = av
U:
	N = aw
	ax = au
	goto Q
R:
	av = r
	goto S
T:
	aw = r
	goto U
t:
	aC = aB
	goto u
v:
	aE = aD
	goto w
x:
	bi = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(G))) = bj
	goto a
}
func Fn8035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, da, db, dc, dd, de, q, df, dg, dh, di, dj, dk, dl, w, x int32
	var r, bQ, bR, bS, bT, dm, dn, do, dp, dq, dr, ds, f, dt, du, bU int32
	var aL, aM, dv, dw, bV, Z, c, p, aa, dx, bW, dy, dz, h, dA, g int32
	var dB, ab, dC, N, dD, O, ac, dE, dF, dG, bX, dH, bY, s, dI, dJ int32
	var dK, bZ, b0, dL, y, aN, b1, b2, ad, ae, z, dM, A, dN, dO, dP int32
	var dQ, dR, P, dS, dT, dU, dV, dW, b3, b4, b5, aO, af, dX, dY, dZ int32
	var d0, d1, d2, d3, ag, d4, d5, b6, d6, d7, Q, ah, ai, d8, b7, d9 int32
	var b8, ea, eb, aP, ec, aj, ed, b9, ak, ee, ef, ca, eg, R, eh, cb int32
	var cc, aQ, aR, ei, ej, ek, cd, el, ce, em, aS, aT, aU, aV, en, eo int32
	var ep, eq, er, es, S, et, eu, ev, cf, ew, B, ex, cg, ch, aW, ey int32
	var ci, ez, eA, t, eB, eC, eD, aX, eE, C, T, eF, D, eG, eH, eI int32
	var eJ, eK, E, eL, eM, eN, eO, eP, eQ, d, cj, ck, al, aY, am, eR int32
	var eS, eT, eU, eV, eW, eX, aZ, eY, a0, eZ, cl, cm, an, a1, e0, a2 int32
	var a3, a4, cn, e1, U, ao, ap, aq, ar, e2, co, e3, e4, a5, e5, a6 int32
	var a7, a8, a9, ba, e6, e7, cp, e8, cq, as, e9, cr, cs, ct, cu, cv int32
	var cw, fa, fb, fc, fd, fe, ff, F, fg, fh, fi, cx, fj, bb, fk, G int32
	var fl, fm, fn, fo, fp, H, fq, fr, fs, ft, fu, fv, e, cy, cz, at int32
	var bc, au, fw, fx, fy, fz, fA, fB, fC, bd, fD, be, fE, cA, cB, av int32
	var bf, fF, bg, bh, bi, cC, fG, V, aw, ax, ay, az, fH, cD, fI, fJ int32
	var bj, fK, bk, bl, bm, bn, bo, fL, fM, cE, fN, cF, aA, fO, cG, cH int32
	var cI, cJ, cK, cL, fP, fQ, fR, fS, fT, fU, I, fV, fW, fX, cM, fY int32
	var cN, fZ, f0, aB, f1, aC, f2, f3, f4, f5, f6, J, f7, f8, f9, ga int32
	var gb, gc, bp, aD, bq, W, br, cO, gd, ge, gf, gg, gh, gi, gj, bs int32
	var gk, gl, u, bt, aE, bu, X, gm, cP, bv, gn, cQ, cR, gp, gq, bw int32
	var gr, cS, bx, by, gs, gt, cT, gu, cU, gv, cV, cW, cX, cY, gw, gx int32
	var gy, gz, gA, gB, K, gC, gD, gE, cZ, gF, Y, gG, c0, gH, gI, bz int32
	var gJ, gK, aF, bA, bB, bC, gL, c1, gM, gN, gO, gP, gQ, bD, gR, gS int32
	var gT, aG, bE, bF, gU, gV, gW, gX, gY, gZ, g0, bG, g1, c2, g2, g3 int32
	var bH, g4, c3, g5, g6, c4, c5, g7, g8, g9, ha, hb, hc, bI, hd, he int32
	var hf, hg, hh, aH, aI, aJ, bJ, hi, hj, hk, hl, hm, hn, bK, ho, hp int32
	var hq, aK, bL, bM, hr, hs, ht, hu, hv, hw, hx, bN, hy, c6, hz, hA int32
	var bO, hB, c7, hC, hD, c8, c9, hE, hF, hG, hH, hI, hJ, bP, hK, hL int32
	var hM, hN, hO, i, j, k, l, n, o, hP, hQ, hR, hS, hT, hU, v int32
	var hV, hW, hX int32
	L = 0
	da = m.G1
	if da == 2 {
		goto s
	}
	w = l0
	x = l1
	r = l2
	bQ = L
	bR = L
	bS = L
	bT = L
t:
	dm = m.G1
	if dm == 2 {
		goto u
	}
	f = L
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	Z = bQ
	c = bR
	p = bS
	aa = bT
x:
	dx = m.G1
	bW = 0
	if base.B2i32(dx == bW)|base.B2i32(f == bW) != 0 {
		goto y
	}
	h = Z
z:
	dA = m.G1
	if dA != 0 {
		goto A
	}
	g = base.B2i32(2 <= uint32(w))
B:
	dB = m.G1
	if dB == 0 {
		goto C
	}
	ab = w
D:
	dC = m.G1
	if dC == 0 {
		goto E
	}
	O = ab
	ac = x
F:
	dE = m.G1
	if dE|ac == 0 {
		s = O >> 1
		goto G
	}
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 1) != 0 {
		goto H
	}
	bY = O
I:
	s = bY
G:
	dI = m.G1
	if dI == 0 {
		goto J
	}
	b1 = ac
	b2 = h
K:
	ad = s
	ae = b1
	z = b2
e:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	B = ae
M:
	ex = m.G1
	if ex == 0 {
		goto N
	}
	aW = ad
O:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	t = aW
Q:
	eB = m.G1
	if eB == 0 {
		goto R
	}
	C = z
	T = c
S:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	bb = B
U:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
	cN = bb
W:
	fZ = m.G1
	if fZ == 0 {
		goto X
	}
	aB = cN
Y:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
	Y = T
aa:
	gG = m.G1
	if gG == 0 {
		goto ab
	}
	aF = t
	bA = aB
	bB = C
	bC = Y
ac:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
ae:
	hh = m.G1
	if hh == 0 {
		goto af
	}
	aH = aF
	aI = bA
	aJ = bB
	bJ = bC
f:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 8) != 0 {
		goto ag
	}
ah:
	hO = m.G1
	if hO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 28
	de = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(q)))
	dg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	di = *(*int32)(unsafe.Add(a, uint32(q)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = df
	x = dl
	r = dg
	bQ = dh
	bR = di
	bS = dj
	bT = dk
	goto t
a:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = o
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 28
	m.StepsLeft = b
	return 0
u:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	f = ds
	goto v
w:
	du = m.G0
	bU = 16
	aL = du - bU
	m.G0 = aL
	aM = r + 20
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(r+bU))))
	if dv&1 != 0 {
		goto aj
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	bV = dw
ak:
	Z = bV
	c = aM
	p = aL
	aa = aL + 12
	goto x
aj:
	bV = aM
	goto ak
y:
	m.StepsLeft = b - 1
	dy = Fn7976(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = w
		j = x
		k = Z
		l = c
		n = aa
		o = 0
		goto a
	}
	h = dy
	goto z
A:
	g = aa
	goto B
C:
	if g != 0 {
		aF = w
		bA = x
		bB = h
		bC = c
		goto ac
	}
	ab = base.B2i32(w == 0)
	goto D
E:
	if ab != 0 {
		ad = ab
		ae = x
		z = h
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	dD = base.B2i32(N == 2)
	if N == 2 {
		ad = N
		ae = dD
		z = h
		goto e
	}
	O = N
	ac = base.B2i32(N&1 == 0)
	goto F
H:
	m.StepsLeft = b - 1
	dG = Fn7322(m, O)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dH = m.G1
	if dH == bX {
		i = O
		j = ac
		k = h
		l = c
		n = g
		o = bX
		goto a
	}
	bY = dG
	goto I
J:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if dJ&1 != 0 {
		goto al
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = dK
am:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+1)))
	dL = base.B2i32(b0&2 == 0)
	if b0&2 == 0 {
		aN = dL
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if s < h {
		aH = s
		aI = y
		aJ = h
		bJ = c
		goto f
	}
	if y == -1 {
		aN = y
		goto g
	}
	if y < s {
		aH = s
		aI = y
		aJ = h
		bJ = c
		goto f
	}
	aN = y
g:
	b1 = aN
	b2 = s
	goto K
al:
	bZ = c
	goto am
L:
	A = 0
	dN = m.G1
	if dN == 2 {
		goto an
	}
	b3 = A
	b4 = A
	b5 = A
	aO = A
	af = A
ao:
	dX = m.G1
	if dX == 2 {
		goto ap
	}
	ag = A
aq:
	d4 = m.G1
	if d4 == 0 {
		goto ar
	}
	Q = b3
	ah = b4
	ai = b5
as:
	d8 = m.G1
	if ah != 0 {
		goto at
	}
	b7 = 1
au:
	if b7 != 0 {
		goto av
	}
	aj = Q
aw:
	ed = m.G1
	if ed == 0 {
		goto ax
	}
	ak = ah
ay:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ag == 1) != 0 {
		goto az
	}
	R = aj
aA:
	eh = m.G1
	if eh == 0 {
		goto aB
	}
	aQ = ak
	aR = af
aC:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ag == 2) != 0 {
		goto aD
	}
	cd = aO
aE:
	el = m.G1
	if el == 0 {
		goto aF
	}
aG:
	ce = R
aH:
	em = m.G1
	if em == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		i = ad
		j = ae
		k = z
		l = c
		n = g
		o = 2
		goto a
	}
	B = cf
	goto M
an:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 20
	dR = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	dT = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	b3 = dS
	b4 = dW
	b5 = dT
	aO = dV
	af = dU
	goto ao
b:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aV
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aO
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
	cf = 0
	goto h
ap:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ag = d3
	goto aq
ar:
	d5 = m.G0
	b6 = d5 - 16
	m.G0 = b6
	d6 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	d7 = Fn5675(m, 24)
	a = m.M
	b = m.StepsLeft
	Q = d6
	ah = base.B2i32(d7 == 0)
	ai = b6
	goto as
at:
	b7 = d8
	goto au
av:
	d9 = m.G1
	b8 = 0
	if base.B2i32(d9 == b8)|base.B2i32(ag == b8) != 0 {
		goto aJ
	}
	aP = Q
aK:
	ec = m.G1
	if ec == 0 {
		ce = aP
		goto aH
	}
	aj = aP
	goto aw
aJ:
	m.StepsLeft = b - 1
	ea = Fn5522(m, Q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		aS = Q
		aT = ah
		aU = af
		aV = 0
		goto b
	}
	aP = ea
	goto aK
ax:
	m.StepsLeft = b - 1
	b9 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b9
	ak = b9
	goto ay
az:
	m.StepsLeft = b - 1
	ef = Fn5521(m, ak, aj, 7, 24)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eg = m.G1
	if eg == ca {
		aS = aj
		aT = ak
		aU = af
		aV = ca
		goto b
	}
	R = ef
	goto aA
aB:
	cb = R + 20
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = R + 12
	*(*int64)(unsafe.Add(a, uint32(cc))) = 0
	aQ = cb
	aR = cc
	goto aC
aD:
	m.StepsLeft = b - 1
	ej = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		aS = R
		aT = aQ
		aU = aR
		aV = 2
		goto b
	}
	cd = ej
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cd
	goto aG
aI:
	m.G0 = ai + 16
	cf = ce
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	cg = 1
	ch = z<<(uint(cg)%32) | cg
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	aW = ch
	goto O
P:
	ci = 3
	m.StepsLeft = b - 1
	ez = Fn3889(m, ci, p)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = aW
		j = B
		k = z
		l = c
		n = g
		o = ci
		goto a
	}
	t = ez
	goto Q
R:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if eC&1 == 0 {
		goto aL
	}
	aX = c
aM:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	C = eE
	T = aX
	goto S
aL:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = eD
	goto aM
T:
	D = 0
	eG = m.G1
	if eG == 2 {
		goto aN
	}
	d = B
	cj = D
	ck = D
	al = D
	aY = D
	am = D
aO:
	eR = m.G1
	if eR == 2 {
		goto aP
	}
	aZ = D
aQ:
	eY = m.G1
	if eY != 0 {
		goto aR
	}
	a0 = base.B2i32(d == 0)
aS:
	eZ = m.G1
	if eZ == 0 {
		goto aT
	}
	an = a0
	a1 = ck
aU:
	e0 = m.G1
	if e0 == 0 {
		goto aV
	}
	U = an
	ao = a1
	ap = al
	aq = aY
	ar = am
aW:
	e2 = m.G1
	co = 0
	if base.B2i32(e2 == co)|base.B2i32(aZ == co) != 0 {
		goto aX
	}
	a5 = ao
aY:
	e5 = m.G1
	if e5 == 0 {
		goto aZ
	}
a0:
	a6 = U
	a7 = a5
	a8 = ap
	a9 = aq
	ba = ar
i:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aZ == 1) != 0 {
		goto a1
	}
	cq = d
a2:
	as = cq
c:
	e9 = m.G1
	if e9 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fj = m.G1
	if fj == 1 {
		i = t
		j = B
		k = C
		l = T
		n = g
		o = 4
		goto a
	}
	bb = cx
	goto U
aN:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 24
	eK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(E)))
	eM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = eL
	cj = eQ
	ck = eP
	al = eM
	aY = eN
	am = eO
	goto aO
k:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = cw
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cr
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cs
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ct
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cu
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cv
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 24
	cx = 0
	goto j
aP:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aZ = eX
	goto aQ
aR:
	a0 = cj
	goto aS
aT:
	if a0 != 0 {
		as = d
		goto c
	}
	if d&3 != 0 {
		as = d
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = cl & 2048
	if cm != 0 {
		as = d
		goto c
	}
	an = cl & 16789504
	a1 = cm
	goto aU
aV:
	if an != 0 {
		a6 = an
		a7 = a1
		a8 = al
		a9 = aY
		ba = am
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a3 = d + 16
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if a4 <= a2 {
		a6 = a2
		a7 = a4
		a8 = al
		a9 = a3
		ba = am
		goto i
	}
	cn = d + 20
	e1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	U = a2
	ao = a4
	ap = e1
	aq = a3
	ar = cn
	goto aW
aX:
	m.StepsLeft = b - 1
	e3 = Fn5718(m, ap, U, 4, ao)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		cr = U
		cs = ao
		ct = ap
		cu = aq
		cv = ar
		cw = 0
		goto k
	}
	a5 = e3
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5
	goto a0
a1:
	m.StepsLeft = b - 1
	e7 = Fn7517(m, d)
	a = m.M
	b = m.StepsLeft
	cp = 1
	e8 = m.G1
	if e8 == cp {
		cr = a6
		cs = a7
		ct = a8
		cu = a9
		cv = ba
		cw = cp
		goto k
	}
	cq = e7
	goto a2
a3:
	cx = as
	goto j
V:
	G = 0
	fl = m.G1
	if fl == 2 {
		goto a4
	}
	e = t
	cy = G
	cz = G
	at = G
	bc = G
	au = G
a5:
	fw = m.G1
	if fw == 2 {
		goto a6
	}
	bd = G
a7:
	fD = m.G1
	if fD != 0 {
		goto a8
	}
	be = base.B2i32(e == 0)
a9:
	fE = m.G1
	if fE == 0 {
		goto ba
	}
	av = be
	bf = cz
bb:
	fF = m.G1
	if fF == 0 {
		goto bc
	}
	V = av
	aw = bf
	ax = at
	ay = bc
	az = au
bd:
	fH = m.G1
	cD = 0
	if base.B2i32(fH == cD)|base.B2i32(bd == cD) != 0 {
		goto be
	}
	bj = aw
bf:
	fK = m.G1
	if fK == 0 {
		goto bg
	}
bh:
	bk = V
	bl = bj
	bm = ax
	bn = ay
	bo = az
l:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(bd == 1) != 0 {
		goto bi
	}
	cF = e
bj:
	aA = cF
d:
	fO = m.G1
	if fO == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fY = m.G1
	if fY == 1 {
		i = t
		j = bb
		k = C
		l = T
		n = g
		o = 5
		goto a
	}
	cN = cM
	goto W
a4:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 24
	fp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	fr = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(H)+20))
	fu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e = fq
	cy = fv
	cz = fu
	at = fr
	bc = fs
	au = ft
	goto a5
n:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cL
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cG
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cI
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cK
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	cM = 0
	goto m
a6:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bd = fC
	goto a7
a8:
	be = cy
	goto a9
ba:
	if be != 0 {
		aA = e
		goto d
	}
	if e&3 != 0 {
		aA = e
		goto d
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)))
	cB = cA & 2048
	if cB != 0 {
		aA = e
		goto d
	}
	av = cA & 16789504
	bf = cB
	goto bb
bc:
	if av != 0 {
		bk = av
		bl = bf
		bm = at
		bn = bc
		bo = au
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bh = e + 16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bi <= bg {
		bk = bg
		bl = bi
		bm = at
		bn = bh
		bo = au
		goto l
	}
	cC = e + 20
	fG = *(*int32)(unsafe.Add(a, uint32(cC)))
	V = bg
	aw = bi
	ax = fG
	ay = bh
	az = cC
	goto bd
be:
	m.StepsLeft = b - 1
	fI = Fn5718(m, ax, V, 4, aw)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		cG = V
		cH = aw
		cI = ax
		cJ = ay
		cK = az
		cL = 0
		goto n
	}
	bj = fI
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(ay))) = V
	*(*int32)(unsafe.Add(a, uint32(az))) = bj
	goto bh
bi:
	m.StepsLeft = b - 1
	fM = Fn7517(m, e)
	a = m.M
	b = m.StepsLeft
	cE = 1
	fN = m.G1
	if fN == cE {
		cG = bk
		cH = bl
		cI = bm
		cJ = bn
		cK = bo
		cL = cE
		goto n
	}
	cF = fM
	goto bj
bk:
	cM = aA
	goto m
X:
	f0 = *(*int32)(unsafe.Add(a, _consts[79]))
	aB = f0
	goto Y
Z:
	aC = 0
	f2 = m.G1
	if f2 == 2 {
		goto bl
	}
	bp = aB
	aD = 3185
	bq = aC
	W = 3815
	br = t
	cO = aC
bm:
	gd = m.G1
	if gd == 2 {
		goto bn
	}
	bs = aC
bo:
	gk = m.G1
	if gk == 0 {
		goto bp
	}
	aE = bp
	bu = bq
	X = cO
bq:
	gm = m.G1
	if aE != 0 {
		goto br
	}
	cP = 1
bs:
	bv = 0
	gn = m.G1
	if base.B2i32(gn == bv)|base.B2i32(bs == bv) != 0 {
		goto bt
	}
	cQ = bv
bu:
	if cQ != 0 {
		goto bv
	}
	bw = bu
bw:
	gr = m.G1
	if gr == 0 {
		goto bx
	}
	bx = aE
	by = aD
by:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(bs == 1) != 0 {
		goto bz
	}
	cU = W
bA:
	gv = m.G1
	if gv == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gF = m.G1
	if gF == 1 {
		i = t
		j = aB
		k = C
		l = T
		n = g
		o = 6
		goto a
	}
	Y = cZ
	goto aa
bl:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 24
	f6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(J)))
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bp = f7
	aD = f8
	bq = f9
	W = ga
	br = gb
	cO = gc
	goto bm
p:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = cY
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cV
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cW
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = X
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 24
	cZ = 0
	goto o
bn:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	bs = gj
	goto bo
bp:
	gl = m.G0
	u = gl - 32
	m.G0 = u
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bq
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bp
	aE = base.B2i32(W == bt)
	bu = bt
	X = u
	goto bq
br:
	cP = gm
	goto bs
bt:
	cQ = cP
	goto bu
bv:
	cR = 0
	m.StepsLeft = b - 1
	gp = Fn7965(m, W, br, cR, -1)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		cV = aE
		cW = aD
		cX = bu
		cY = cR
		goto p
	}
	bw = gp
	goto bw
bx:
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = cS
	bx = X + 8
	by = cS
	goto by
bz:
	m.StepsLeft = b - 1
	gt = Fn10944(m, 4949, bx, bw, by)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gu = m.G1
	if gu == cT {
		cV = bx
		cW = by
		cX = bw
		cY = cT
		goto p
	}
	cU = gt
	goto bA
bB:
	m.G0 = X + 32
	cZ = cU
	goto o
ab:
	c0 = Y + 20
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if gH&1 == 0 {
		goto bC
	}
	bz = c0
bD:
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	gK = C&512 | gJ&65023
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(gK)
	m.G0 = p + 16
	m.StepsLeft = b
	return Y
bC:
	gI = *(*int32)(unsafe.Add(a, uint32(c0)))
	bz = gI
	goto bD
ad:
	c1 = 0
	gM = m.G1
	if gM == 2 {
		goto bE
	}
	aG = aF
	bE = c1
	bF = 1
bF:
	gU = m.G1
	if gU == 2 {
		goto bG
	}
	bG = c1
bH:
	g1 = m.G1
	c2 = 0
	if base.B2i32(g1 == c2)|base.B2i32(bG == c2) != 0 {
		goto bI
	}
	bH = aG
bJ:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(bG == 1) != 0 {
		goto bK
	}
bL:
	g6 = m.G1
	if g6 == 0 {
		goto bM
	}
bN:
	hg = m.G1
	if hg == 1 {
		i = aF
		j = bA
		k = bB
		l = bC
		n = g
		o = 7
		goto a
	}
	goto ae
bE:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 12
	gQ = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	gS = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	aG = gR
	bE = gS
	bF = gT
	goto bF
q:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = c5
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = c4
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = bF
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	goto bN
bG:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bG = g0
	goto bH
bI:
	m.StepsLeft = b - 1
	g2 = Fn10703(m, aG, bE, bF)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		c4 = aG
		c5 = 0
		goto q
	}
	bH = g2
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn5130(m, bH)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	g5 = m.G1
	if g5 == c3 {
		c4 = bH
		c5 = c3
		goto q
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	hj = m.G1
	if hj == 2 {
		goto bO
	}
	aK = aH
	bL = aJ
	bM = aI
bP:
	hr = m.G1
	if hr == 2 {
		goto bQ
	}
	bN = 0
bR:
	hy = m.G1
	c6 = 0
	if base.B2i32(hy == c6)|base.B2i32(bN == c6) != 0 {
		goto bS
	}
	bO = aK
bT:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(bN == 1) != 0 {
		goto bU
	}
bV:
	hD = m.G1
	if hD == 0 {
		goto bW
	}
bX:
	hN = m.G1
	if hN == 1 {
		i = aH
		j = aI
		k = aJ
		l = bJ
		n = g
		o = 8
		goto a
	}
	goto ah
bO:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 12
	hn = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(bK)))
	hp = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aK = ho
	bL = hp
	bM = hq
	goto bP
r:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = c9
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = c8
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bP)+8)) = bM
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 12
	goto bX
bQ:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	bN = hx
	goto bR
bS:
	m.StepsLeft = b - 1
	hz = Fn10703(m, aK, bL, bM)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		c8 = aK
		c9 = 0
		goto r
	}
	bO = hz
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn5130(m, bO)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	hC = m.G1
	if hC == c7 {
		c8 = bO
		c9 = c7
		goto r
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8075(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a3, a4, a5, a6, a7, s, a8, a9, ba, bb, bc, c, t, ay, u int32
	var v, bd, be, bf, bg, bh, bi, bj, f, bk, p, bl, bm, az, aA, I int32
	var X, w, bn, x, aB, Y, Z, aa, bo, aC, bp, bq, aD, ab, br, aE int32
	var aF, bs, aG, aH, y, J, bt, aI, ac, bu, aJ, aK, K, ad, e, bv int32
	var ae, bw, bx, by, bz, bA, z, bB, bC, bD, bE, bF, af, ag, L, aL int32
	var aM, bG, bH, bI, bJ, bK, bL, bM, aN, bN, bO, ah, aO, bP, bQ, bR int32
	var ai, aj, bS, aP, bT, bU, aQ, bV, bW, bX, bY, bZ, b0, b1, A, b2 int32
	var b3, b4, aR, aS, b5, d, b6, aT, b7, b8, ak, al, g, B, N, b9 int32
	var am, an, ca, cb, ao, cc, aU, ap, C, O, cd, aq, ar, ce, cf, as int32
	var cg, aV, at, D, P, ch, au, av, ci, cj, aw, ck, aW, ax, E, q int32
	var cl, cm, cn, co, aX, cp, Q, F, cq, cr, cs, ct, cu, cv, cw, cx int32
	var R, cy, cz, cA, cB, cC, cD, cE, cF, aY, aZ, cG, cH, a0, cI, cJ int32
	var cK, cL, cM, cN, a1, cO, cP, cQ, cR, cS, a2, cT, o, cU, S, cV int32
	var cW, cX, cY, G, T, U, V, W, cZ, c0, c1, h, i, j, k, l int32
	var n, c2, c3, c4, c5, c6, c7, H, c8, c9, da int32
	r = 0
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	c = l0
	t = r
	ay = r
	u = r
	v = r
m:
	bd = m.G1
	if bd == 2 {
		goto n
	}
	f = r
o:
	bk = m.G1
	if bk != 0 {
		goto p
	}
	p = base.B2i32(c == 0)
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	I = t
	X = p
	w = v
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	Z = X
	aa = u
u:
	bo = m.G1
	aC = 0
	if base.B2i32(bo == aC)|base.B2i32(f == aC) != 0 {
		goto v
	}
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	aD = Z
	ab = aa
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	K = c
	ad = I
	e = aD
A:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	d = w
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	g = K
	B = ad
	N = ab
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	an = N
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	ao = an
f:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	C = B
	O = ao
K:
	cd = m.G1
	if cd == 0 {
		goto L
	}
	ar = O
M:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
O:
	as = ar
g:
	cg = m.G1
	if cg == 0 {
		goto P
	}
	D = C
	P = as
Q:
	ch = m.G1
	if ch == 0 {
		goto R
	}
	av = P
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
U:
	aw = av
h:
	ck = m.G1
	if ck == 0 {
		goto V
	}
	E = D
	q = aw
W:
	cl = m.G1
	if cl == 0 {
		goto X
	}
Y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
c:
	co = m.G1
	if co == 0 {
		goto aa
	}
	Q = g
	F = E
ab:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	o = Q
ad:
	cU = m.G1
	if cU == 0 {
		goto ae
	}
	S = e
af:
	cV = m.G1
	if cV == 0 {
		goto ag
	}
ah:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
d:
	cY = m.G1
	if cY == 0 {
		goto aj
	}
	G = o
	T = F
	U = S
	V = q
	W = d
e:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	c1 = m.G1
	if c1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = a8
	t = bc
	ay = a9
	u = ba
	v = bb
	goto m
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = n
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	m.StepsLeft = b
	return 0
n:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto o
p:
	p = ay
	goto q
r:
	if p != 0 {
		G = c
		T = t
		U = p
		V = u
		W = v
		goto e
	}
	if c&3 != 0 {
		G = c
		T = t
		U = p
		V = u
		W = v
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 12 {
		G = c
		T = t
		U = p
		V = u
		W = v
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = az & -2
	I = aA
	X = aA
	w = az
	goto s
t:
	x = X
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(x == 19465920)
	if x == 19465920 {
		aD = x
		ab = aB
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto an
	}
	Z = Y
	aa = aB
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, I, 19465920)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		h = c
		i = I
		j = Z
		k = aa
		l = w
		n = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aE = c + 20
	aF = w & 1
	if aF == 0 {
		goto ao
	}
	aG = aE
ap:
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	y = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if J == 0 {
		goto aq
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bt&8220 != 0 {
		goto ar
	}
	aJ = J
as:
	aK = aJ
at:
	K = aK
	ad = aF
	e = aG
	goto A
ao:
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = bs
	goto ap
i:
	switch c {
	case 0:
		y = 20116356
		goto b
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if c&1 != 0 {
		goto aw
	}
	aH = 20117852
ax:
	y = aH
	goto b
av:
	y = 20116352
	goto b
au:
	y = 20116348
	goto b
aw:
	aH = 20116284
	goto ax
aq:
	aK = 0
	goto at
ar:
	aI = J
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bu&8220 != 0 {
		aI = ac
		goto ay
	}
	aJ = ac
	goto as
B:
	ae = 0
	bw = m.G1
	if bw == 2 {
		goto az
	}
	af = K
	ag = 20
	L = 19465920
	aL = ae
	aM = ae
aA:
	bG = m.G1
	if bG == 2 {
		goto aB
	}
	aN = ae
aC:
	bN = m.G1
	if bN == 0 {
		goto aD
	}
	ai = aL
	aj = aM
aE:
	bS = m.G1
	aP = 0
	if base.B2i32(bS == aP)|base.B2i32(aN == aP) != 0 {
		goto aF
	}
	aQ = L
aG:
	bV = m.G1
	if bV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aS = 1
	b5 = m.G1
	if b5 == aS {
		h = K
		i = ad
		j = e
		k = ab
		l = w
		n = aS
		goto a
	}
	d = aR
	goto C
az:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	bC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+16))
	af = bB
	ag = bC
	L = bD
	aL = bF
	aM = bE
	goto aA
aI:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ai
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 20
	aR = 0
	goto j
aB:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aN = bM
	goto aC
aD:
	bO = m.G0
	ah = bO - 16
	m.G0 = ah
	m.StepsLeft = b - 1
	aO = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aO
	bP = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+328)))
	ai = bR
	aj = ah
	goto aE
aF:
	m.StepsLeft = b - 1
	bT = Fn5533(m, ai, af, ag, L)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aI
	}
	aQ = bT
	goto aG
aH:
	m.G0 = aj + 16
	aR = aQ
	goto j
D:
	aT = d + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if b7&1 == 0 {
		goto aJ
	}
	ak = aT
aK:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	g = ak
	B = al
	N = base.B2i32(al == 0)
	goto E
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	ak = b8
	goto aK
F:
	if N != 0 {
		ao = N
		goto f
	}
	am = B & 3
	if am != 0 {
		ao = am
		goto f
	}
	an = am
	goto G
H:
	m.StepsLeft = b - 1
	Fn5526(m, d, B)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		h = g
		i = B
		j = e
		k = an
		l = d
		n = 2
		goto a
	}
	goto I
J:
	aU = 4
	ap = *(*int32)(unsafe.Add(a, uint32(e+aU)))
	*(*int32)(unsafe.Add(a, uint32(g+aU))) = ap
	C = ap
	O = base.B2i32(ap == 0)
	goto K
L:
	if O != 0 {
		as = O
		goto g
	}
	aq = C & 3
	if aq != 0 {
		as = aq
		goto g
	}
	ar = aq
	goto M
N:
	m.StepsLeft = b - 1
	Fn5526(m, d, C)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		h = g
		i = C
		j = e
		k = ar
		l = d
		n = 3
		goto a
	}
	goto O
P:
	aV = 8
	at = *(*int32)(unsafe.Add(a, uint32(e+aV)))
	*(*int32)(unsafe.Add(a, uint32(g+aV))) = at
	D = at
	P = base.B2i32(at == 0)
	goto Q
R:
	if P != 0 {
		aw = P
		goto h
	}
	au = D & 3
	if au != 0 {
		aw = au
		goto h
	}
	av = au
	goto S
T:
	m.StepsLeft = b - 1
	Fn5526(m, d, D)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = g
		i = D
		j = e
		k = av
		l = d
		n = 4
		goto a
	}
	goto U
V:
	aW = 12
	ax = *(*int32)(unsafe.Add(a, uint32(e+aW)))
	*(*int32)(unsafe.Add(a, uint32(g+aW))) = ax
	E = ax
	q = base.B2i32(ax == 0)
	goto W
X:
	if q != 0 {
		goto c
	}
	if E&3 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5526(m, d, E)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = g
		i = E
		j = e
		k = q
		l = d
		n = 5
		goto a
	}
	goto c
aa:
	aX = 16
	cp = *(*int32)(unsafe.Add(a, uint32(e+aX)))
	Q = cp
	F = g + aX
	goto ab
ac:
	cr = m.G1
	if cr == 2 {
		goto aL
	}
	R = Q
aM:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto aN
	}
	aY = 0
aO:
	if base.B2i32(cy == 0)|base.B2i32(aY == 0) != 0 {
		goto aP
	}
	a0 = R
aQ:
	cI = m.G1
	if cI == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cT = m.G1
	if cT == 1 {
		h = Q
		i = F
		j = e
		k = q
		l = d
		n = 6
		goto a
	}
	o = a2
	goto ad
aL:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	R = cx
	goto aM
aS:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aZ
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + a1
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = R
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + a1
	a2 = 0
	goto k
aN:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aY = cF
	goto aO
aP:
	aZ = 0
	m.StepsLeft = b - 1
	cG = Fn10801(m, R, aZ)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aS
	}
	a0 = cG
	goto aQ
aR:
	a2 = a0
	goto k
ae:
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	S = base.B2i32(o == 0)
	goto af
ag:
	if S != 0 {
		goto d
	}
	if o&3 != 0 {
		goto d
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5526(m, d, o)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		h = o
		i = F
		j = S
		k = q
		l = d
		n = 7
		goto a
	}
	goto d
aj:
	m.StepsLeft = b
	return d
ak:
	m.StepsLeft = b - 1
	Fn5000(m, G, 16892919)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		h = G
		i = T
		j = U
		k = V
		l = W
		n = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8325(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bH, bI, bJ, bK, bL, o, bM, bN, bO, bP, bQ, bR, bS, c, e int32
	var aT, aU, B, C, D, bT, bU, bV, bW, bX, bY, bZ, f, b0, b1, ah int32
	var d, s, b2, b3, aV, aW, ai, S, t, b4, E, aX, aj, ak, al, b5 int32
	var aY, b6, b7, aZ, T, b8, a0, b9, am, ca, u, U, cb, cc, F, cd int32
	var a1, ce, cf, cg, ch, ci, v, cj, ck, cl, cm, cn, co, an, ao, ap int32
	var aq, G, a2, cp, cq, cr, cs, ct, cu, cv, a3, cw, cx, ar, as, cy int32
	var a4, cz, cA, a5, cB, cC, cD, cE, cF, cG, cH, w, cI, cJ, cK, a6 int32
	var a7, cL, at, cM, V, a8, cN, cO, a9, ba, bb, bc, cP, au, cQ, cR int32
	var bd, av, be, cS, cT, H, I, J, cU, bf, cV, cW, cX, cY, cZ, x int32
	var c0, c1, c2, c3, c4, c5, aw, ax, ay, az, K, bg, c6, c7, c8, c9 int32
	var da, db, dc, bh, dd, de, aA, aB, df, bi, dg, dh, bj, di, dj, dk int32
	var dl, dm, dn, do, y, dp, dq, dr, bk, ds, aC, dt, du, bl, bm, bn int32
	var bo, dv, aD, dw, aE, dx, dy, dz, dA, dB, aF, dC, dD, dE, p, bp int32
	var bq, dF, dG, dH, dI, dJ, dK, dL, aG, dM, dN, br, aH, W, dO, dP int32
	var X, dQ, bs, dR, dS, aI, dT, dU, Y, dV, bt, dW, dX, aJ, dY, bu int32
	var bv, bw, bx, dZ, d0, d1, d2, d3, d4, aK, d5, d6, d7, d8, aL, L int32
	var N, O, d9, by, bz, Z, aa, ea, eb, ec, aM, ed, P, ee, ef, eg int32
	var ab, eh, ei, ej, bA, ek, el, em, en, eo, z, ep, eq, er, es, et int32
	var eu, aN, aO, aP, aQ, Q, bB, ev, ew, ex, ey, ez, eA, eB, bC, eC int32
	var eD, aR, aS, eE, bD, eF, eG, bE, eH, eI, eJ, eK, eL, eM, eN, A int32
	var eO, eP, eQ, bF, eR, bG, eS, R, ac, ad, ae, af, ag, eT, eU, eV int32
	var g, h, i, j, k, l, n, eW, eX, eY, eZ, e0, e1, q, e2, e3 int32
	var e4 int32
	r = 0
	bH = m.G1
	if bH == 2 {
		goto k
	}
	c = l0
	e = l1
	aT = r
	aU = r
	B = r
	C = r
	D = r
l:
	bT = m.G1
	if bT == 2 {
		goto m
	}
	f = r
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	d = aT
	s = aU
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	ai = s
	S = B
	t = C
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	ak = ai
	al = D
t:
	b5 = m.G1
	aY = 0
	if base.B2i32(b5 == aY)|base.B2i32(f == aY) != 0 {
		goto u
	}
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	aZ = ak
	T = al
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	u = aZ
	U = S
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	F = U
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	at = e
D:
	cM = m.G1
	if cM == 0 {
		aL = at
		L = F
		N = t
		O = T
		goto E
	}
	V = at
	a8 = F
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	H = a8
	I = t
	J = T
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	aC = V
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aL = aC
	L = H
	N = I
	O = J
E:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	Z = aL
	aa = u
P:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aM = Z
R:
	ed = m.G1
	if ed == 0 {
		goto S
	}
	P = aM
T:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	ab = aa
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
X:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
	bG = c
Z:
	eS = m.G1
	if eS == 0 {
		goto aa
	}
	R = bG
	ac = P
	ad = ab
	ae = L
	af = N
	ag = O
b:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	eV = m.G1
	if eV == 0 {
		goto ad
	}
	m.StepsLeft = b
	return
k:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 28
	bL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bM
	e = bS
	aT = bN
	aU = bO
	B = bP
	C = bQ
	D = bR
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = n
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = l
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 28
	m.StepsLeft = b
	return
m:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	f = bZ
	goto n
o:
	b1 = m.G0
	ah = b1 - 80
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = c
	d = ah
	s = base.B2i32(c == 0)
	goto p
q:
	if s != 0 {
		R = c
		ac = e
		ad = s
		ae = B
		af = C
		ag = D
		goto b
	}
	if c&3 != 0 {
		R = c
		ac = e
		ad = s
		ae = B
		af = C
		ag = D
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b3&31 != 12 {
		R = c
		ac = e
		ad = s
		ae = B
		af = C
		ag = D
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	ai = aW
	S = aW
	t = aV
	goto r
s:
	E = ai
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = base.B2i32(E == 19466592)
	if E == 19466592 {
		aZ = E
		T = aX
		goto x
	}
	aj = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if aj != 0 {
		E = aj
		goto ae
	}
	ak = aj
	al = aX
	goto t
u:
	m.StepsLeft = b - 1
	Fn4999(m, S, 19466592)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = c
		h = e
		i = ak
		j = S
		k = t
		l = al
		n = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a0 = c + 20
	if t&1 == 0 {
		goto af
	}
	am = a0
ag:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(am+24))))
	u = am
	U = ca
	goto z
af:
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	am = b9
	goto ag
A:
	if U != 0 {
		V = e
		a8 = U
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 0
	cc = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cc
	F = d - -64
	goto B
C:
	a1 = 0
	ce = m.G1
	if ce == 2 {
		goto ah
	}
	an = e
	ao = c
	ap = 3940
	aq = c
	G = F
	a2 = a1
ai:
	cp = m.G1
	if cp == 2 {
		goto aj
	}
	a3 = a1
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	as = a2
am:
	cy = m.G1
	a4 = 0
	if base.B2i32(cy == a4)|base.B2i32(a3 == a4) != 0 {
		goto an
	}
	a5 = G
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a7 = 1
	cL = m.G1
	if cL == a7 {
		g = c
		h = e
		i = u
		j = F
		k = t
		l = T
		n = a7
		goto a
	}
	at = a6
	goto D
ah:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 24
	ci = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(v)))
	ck = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+16))
	co = *(*int32)(unsafe.Add(a, uint32(v)+20))
	an = cj
	ao = ck
	ap = cl
	aq = cm
	G = cn
	a2 = co
	goto ai
aq:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = as
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	a6 = 0
	goto c
aj:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	a3 = cv
	goto ak
al:
	cx = m.G0
	ar = cx - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = G
	as = ar
	goto am
an:
	m.StepsLeft = b - 1
	cz = Fn5170(m, an, ao, ap, aq, G)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aq
	}
	a5 = cz
	goto ao
ap:
	m.G0 = as + 16
	a6 = a5
	goto c
G:
	cO = m.G0
	a9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a9 != 0 {
		au = a9
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(cO-16)+12)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if bc == bb {
		au = bb
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	au = cP
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(au+316)))
	cR = m.G0
	bd = 16
	av = cR - bd
	m.G0 = av
	m.StepsLeft = b - 1
	be = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = be
	cS = *(*int32)(unsafe.Add(a, uint32(be+76)))
	m.G0 = av + bd
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	cT = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cT
	H = cS
	I = cQ
	J = d + 48
	goto H
I:
	bf = 0
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	aw = V
	ax = c
	ay = 3940
	az = c
	K = J
	bg = bf
as:
	c6 = m.G1
	if c6 == 2 {
		goto at
	}
	bh = bf
au:
	dd = m.G1
	if dd == 0 {
		goto av
	}
	aB = bg
aw:
	df = m.G1
	bi = 0
	if base.B2i32(df == bi)|base.B2i32(bh == bi) != 0 {
		goto ax
	}
	bj = K
ay:
	di = m.G1
	if di == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ds = m.G1
	if ds == 1 {
		g = c
		h = V
		i = u
		j = H
		k = I
		l = J
		n = 2
		goto a
	}
	aC = bk
	goto J
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(x)))
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	aw = c0
	ax = c1
	ay = c2
	az = c3
	K = c4
	bg = c5
	goto as
aA:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aB
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	bk = 0
	goto e
at:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bh = dc
	goto au
av:
	de = m.G0
	aA = de - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = K
	aB = aA
	goto aw
ax:
	m.StepsLeft = b - 1
	dg = Fn5170(m, aw, ax, ay, az, K)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aA
	}
	bj = dg
	goto ay
az:
	m.G0 = aB + 16
	bk = bj
	goto e
K:
	du = m.G0
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	if bl != 0 {
		aD = bl
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(du-16)+12)) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if bo == bn {
		aD = bn
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aD = dv
f:
	*(*int32)(unsafe.Add(a, uint32(aD+316))) = I
	goto L
M:
	aE = 0
	dx = m.G1
	if dx == 2 {
		goto aB
	}
	p = H
	bp = aE
	bq = aE
aC:
	dF = m.G1
	if dF == 2 {
		goto aD
	}
	aG = aE
aE:
	dM = m.G1
	if dM == 0 {
		goto aF
	}
	aH = bp
	W = bq
aG:
	dO = m.G1
	if dO == 0 {
		goto aH
	}
	X = aH
aI:
	dQ = m.G1
	bs = 0
	if base.B2i32(dQ == bs)|base.B2i32(aG == bs) != 0 {
		goto aJ
	}
	aI = X
aK:
	dT = m.G1
	if dT == 0 {
		goto aL
	}
	Y = p
aM:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aG == 1) != 0 {
		goto aN
	}
aO:
	dX = m.G1
	if dX == 0 {
		goto aP
	}
	aJ = Y
g:
	dY = m.G1
	if dY == 0 {
		goto aQ
	}
h:
	d8 = m.G1
	if d8 == 1 {
		g = c
		h = aC
		i = u
		j = H
		k = I
		l = J
		n = 3
		goto a
	}
	goto N
aB:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aF)))
	dD = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p = dC
	bp = dE
	bq = dD
	goto aC
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bx
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = W
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 12
	goto h
aD:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	aG = dL
	goto aE
aF:
	dN = m.G0
	br = dN - 16
	m.G0 = br
	aH = base.B2i32(p == 2)
	W = br
	goto aG
aH:
	if aH != 0 {
		aJ = p
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, _consts[80]))
	X = dP
	goto aI
aJ:
	m.StepsLeft = b - 1
	dR = Fn7513(m, p, X)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bv = p
		bw = X
		bx = 0
		goto i
	}
	aI = dR
	goto aK
aL:
	if aI != 0 {
		aJ = p
		goto g
	}
	dU = *(*int32)(unsafe.Add(a, _consts[81]))
	Y = dU
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16987665, 0)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dW = m.G1
	if dW == bt {
		bv = Y
		bw = aI
		bx = bt
		goto i
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	bu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(bu+76))) = aJ
	m.G0 = W + 16
	goto h
O:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	if by != 0 {
		goto aR
	}
	bz = 0
aS:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bz
	Z = d + 32
	aa = by
	goto P
aR:
	bz = 6
	goto aS
Q:
	m.StepsLeft = b - 1
	eb = Fn3889(m, 2, Z)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		g = c
		h = Z
		i = aa
		j = L
		k = N
		l = O
		n = 4
		goto a
	}
	aM = eb
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	P = d + 16
	goto T
U:
	m.StepsLeft = b - 1
	ef = Fn3889(m, 2, P)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		g = c
		h = P
		i = aa
		j = L
		k = N
		l = O
		n = 5
		goto a
	}
	ab = ef
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	ei = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	goto X
Y:
	bA = 0
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	aN = 3941
	aO = ab
	aP = 3942
	aQ = c
	Q = d
	bB = bA
aU:
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	bC = bA
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	aS = bB
aY:
	eE = m.G1
	bD = 0
	if base.B2i32(eE == bD)|base.B2i32(bC == bD) != 0 {
		goto aZ
	}
	bE = Q
a0:
	eH = m.G1
	if eH == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eR = m.G1
	if eR == 1 {
		g = c
		h = P
		i = ab
		j = L
		k = N
		l = O
		n = 6
		goto a
	}
	bG = bF
	goto Z
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	eq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	er = *(*int32)(unsafe.Add(a, uint32(z)+8))
	es = *(*int32)(unsafe.Add(a, uint32(z)+12))
	et = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aN = ep
	aO = eq
	aP = er
	aQ = es
	Q = et
	bB = eu
	goto aU
a2:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aS
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	bF = 0
	goto j
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bC = eB
	goto aW
aX:
	eD = m.G0
	aR = eD - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Q
	aS = aR
	goto aY
aZ:
	m.StepsLeft = b - 1
	eF = Fn5170(m, aN, aO, aP, aQ, Q)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto a2
	}
	bE = eF
	goto a0
a1:
	m.G0 = aS + 16
	bF = bE
	goto j
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d + 76
	m.G0 = d + 80
	m.StepsLeft = b
	return
ab:
	m.StepsLeft = b - 1
	Fn5000(m, R, 16875030)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		g = R
		h = ac
		i = ad
		j = ae
		k = af
		l = ag
		n = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, an, j int32
	var ao, ap, aq, ar, as, bh, bi, bj, bk, bl, bm, bn, o, bo, at, au int32
	var av, r, e, k, aw, ax, ay, bp, bq, f, l, g, br, az, p, s int32
	var aA, aB, t, bs, aC, bt, u, E, bu, aD, bv, bw, d, bx, by, aE int32
	var bz, F, G, bA, bB, aF, bC, H, bD, bE, aG, U, V, bF, aH, W int32
	var aI, X, bG, aJ, I, aK, aL, aM, bH, aN, v, J, aO, Y, bI, bJ int32
	var K, bK, bL, bM, h, bN, Z, aP, aa, aQ, ab, aR, bO, w, L, aS int32
	var ac, ad, bP, bQ, N, bR, bS, bT, O, bU, bV, ae, aT, P, aU, aV int32
	var bW, af, bX, aW, aX, ag, ah, ai, Q, aj, bY, bZ, x, R, ak, aY int32
	var aZ, b0, S, a0, a1, a2, b1, al, am, a3, T, b2, b3, b4, a4, b5 int32
	var b6, c, b7, y, z, A, B, C, D, b8, b9, ca, cb, cc, cd, n int32
	var ce, cf, cg int32
	q = 0
	a5 = m.G1
	if a5 == 2 {
		goto c
	}
	an = l0
	j = l1
	ao = l2
	ap = q
	aq = q
	ar = q
	as = q
d:
	bh = m.G1
	if bh == 2 {
		goto e
	}
	o = q
f:
	bo = m.G1
	if bo == 0 {
		goto g
	}
	av = ap
	r = as
h:
	e = an
	k = ao
	aw = av
	ax = aq
	ay = ar
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto j
	}
	f = aw
	l = ax
	g = ay
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	az = g
m:
	p = e
	s = k
	aA = f
	aB = l
	t = az
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto o
	}
	u = aA
	E = aB
p:
	bu = m.G1
	aD = 0
	if base.B2i32(bu == aD)|base.B2i32(o == aD) != 0 {
		goto q
	}
	d = E
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
t:
	by = m.G1
	if by == 0 {
		goto u
	}
	F = s
	G = u
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	H = G
x:
	bD = m.G1
	if bD != 0 {
		goto y
	}
	if H != 0 {
		c = H
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = base.B2i32(bE == 0)
z:
	U = H
	V = aG
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	aI = p
	X = t
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
	aJ = aI
	I = V
	aK = U
	aL = d
	aM = X
E:
	bH = m.G1
	if bH != 0 {
		goto F
	}
	aN = 1
G:
	v = aJ
	J = aN
	aO = aL
	Y = aM
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto I
	}
	K = aO
J:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(o == 2) != 0 {
		goto K
	}
	h = K
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	aQ = v
	ab = J
	aR = Y
N:
	bO = m.G1
	if bO == 0 {
		c = ab
		goto a
	}
	w = aQ
	L = I
	aS = ab
	ac = h
	ad = aR
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	N = aS
Q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(o == 3) != 0 {
		goto R
	}
	O = N
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	ae = w
	aT = L
	P = O
	aU = ac
	aV = ad
U:
	bW = m.G1
	if bW == 0 {
		goto V
	}
	aW = aU
	aX = aV
W:
	ag = ae
	ah = aT
	ai = P
	Q = aW
	aj = aX
X:
	bY = m.G1
	if bY == 0 {
		goto Y
	}
	x = ag
	R = ah
	ak = ai
	aY = Q
	aZ = aj
Z:
	b0 = m.G1
	if b0 == 0 {
		goto aa
	}
	al = x
	am = ak
	a3 = aY
	T = aZ
ab:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 4) != 0 {
		goto ac
	}
	a4 = am
ad:
	b5 = m.G1
	if b5 == 0 {
		goto ae
	}
af:
	c = a4
a:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 28
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	an = ba
	j = bg
	ao = bb
	ap = bc
	aq = bd
	ar = be
	as = bf
	goto d
b:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = D
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = r
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 28
	m.StepsLeft = b
	return 0
e:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	o = bn
	goto f
g:
	at = m.G0
	au = at - 16
	m.G0 = au
	av = at
	r = au
	goto h
j:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	f = 0
	l = 20
	g = bq - 5
	goto k
l:
	switch g {
	case 0:
		w = e
		L = k
		aS = f
		ac = l
		ad = g
		goto O
	case 1:
		x = e
		R = k
		ak = f
		aY = l
		aZ = g
		goto Z
	case 2:
		ae = e
		aT = k
		P = f
		aU = l
		aV = g
		goto U
	case 3:
	case 4:
		aJ = e
		I = k
		aK = f
		aL = l
		aM = g
		goto E
	case 5:
		ag = e
		ah = k
		ai = f
		Q = l
		aj = g
		goto X
	default:
		c = f
		goto a
	}
	az = 0
	goto m
o:
	aC = p + 4
	bt = *(*int32)(unsafe.Add(a, uint32(aC)))
	u = aC
	E = bt
	goto p
q:
	m.StepsLeft = b - 1
	bv = Fn8792(m, E, j, s)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		y = p
		z = s
		A = u
		B = E
		C = t
		D = 0
		goto b
	}
	d = bv
	goto r
s:
	if d < 0 {
		goto ah
	}
	if d == 2 {
		goto ai
	}
	goto t
ah:
	c = d
	goto a
ai:
	c = d
	goto a
u:
	aE = 0
	if s == aE {
		U = u
		V = aE
		goto A
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	F = bz
	G = r + 12
	goto v
w:
	m.StepsLeft = b - 1
	bB = Fn8799(m, F, G, j)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bC = m.G1
	if bC == aF {
		y = p
		z = F
		A = G
		B = d
		C = t
		D = aF
		goto b
	}
	H = bB
	goto x
y:
	aG = F
	goto z
B:
	aH = d | t
	W = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if W != 0 {
		p = W
		s = V
		aA = U
		aB = d
		t = aH
		goto n
	}
	aI = W
	X = aH
	goto C
D:
	c = X
	goto a
F:
	aN = aK
	goto G
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(v+4)))
	K = bJ
	goto J
K:
	m.StepsLeft = b - 1
	bL = Fn8792(m, K, j, I)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		y = v
		z = I
		A = J
		B = K
		C = Y
		D = 2
		goto b
	}
	h = bL
	goto L
M:
	if h < 0 {
		goto aj
	}
	Z = base.B2i32(h != 2)
	if Z == 0 {
		goto ak
	}
	aP = J & h
	aa = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if aa != 0 {
		v = aa
		J = aP
		aO = h
		Y = Z
		goto H
	}
	aQ = aa
	ab = aP
	aR = Z
	goto N
aj:
	c = h
	goto a
ak:
	c = h
	goto a
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(w+8)))
	N = bQ
	goto Q
R:
	m.StepsLeft = b - 1
	bS = Fn8792(m, N, j, L)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		y = w
		z = L
		A = N
		B = ac
		C = ad
		D = 3
		goto b
	}
	O = bS
	goto S
T:
	if O != 1 {
		c = O
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	c = base.B2i32(bV != 0)
	goto a
V:
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	bX = base.B2i32(base.I32_popcnt(af) != 1)
	if base.I32_popcnt(af) != 1 {
		c = P
		goto a
	}
	if 3 < uint32(base.I32_ctz(af)-10) {
		c = P
		goto a
	}
	aW = 8
	aX = bX
	goto W
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(ag+Q)))
	e = bZ
	k = ah
	aw = ai
	ax = Q
	ay = aj
	goto i
aa:
	S = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if S&16 != 0 {
		c = ak
		goto a
	}
	if S&8 == 0 {
		a1 = x + 4
		a2 = S | 16
		*(*int32)(unsafe.Add(a, uint32(a1))) = a2
		b1 = *(*int32)(unsafe.Add(a, uint32(x+24)))
		al = b1
		am = a2
		a3 = S
		T = a1
		goto ab
	}
	if R != 0 {
		goto al
	}
	a0 = 1
am:
	c = a0
	goto a
al:
	a0 = 2
	goto am
ac:
	m.StepsLeft = b - 1
	b3 = Fn8792(m, al, j, R)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		y = al
		z = R
		A = am
		B = a3
		C = T
		D = 4
		goto b
	}
	a4 = b3
	goto ad
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = b6 & -17
	goto af
ag:
	m.G0 = r + 16
	m.StepsLeft = b
	return c
}
func Fn8853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a7, a8, a9, ba, bb, d, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, h, q, c, ay, R, S, T, U, az, V, W, X, bo int32
	var bp, bq, br, bs, bt, bu, w, bv, x, Y, bw, aA, aB, i, aC, r int32
	var Z, y, bx, by, z, bz, aD, bA, bB, j, bC, aE, bD, aF, aG, A int32
	var B, aa, C, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, o, bE, aR int32
	var D, E, F, aS, aT, G, H, n, bF, aU, ab, s, bG, ac, bH, aV int32
	var aW, f, aX, aY, k, bI, aZ, bJ, bK, I, J, bL, bM, a0, bN, t int32
	var bO, bP, ad, bQ, ae, bR, a1, bS, af, u, bT, bU, K, bV, bW, bX int32
	var l, bY, a2, a3, a4, a5, v, p, bZ, L, a6, ag, ah, b0, ai, N int32
	var aj, b1, b2, ak, al, am, b3, b4, O, P, Q, b5, an, b6, b7, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, b8, b9, ca, cb, cc, cd, e int32
	var ce, cf, cg int32
	g = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	h = l0
	q = l1
	c = l2
	ay = g
	R = g
	S = g
	T = g
	U = g
	az = g
	V = g
	W = g
	X = g
g:
	bo = m.G1
	if bo == 2 {
		goto h
	}
	w = g
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	x = ay
	Y = az
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	aA = x
	aB = Y
m:
	i = aA
	aC = R
	r = S
	Z = T
	y = aB
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto o
	}
	z = aC
p:
	bz = m.G1
	aD = 0
	if base.B2i32(bz == aD)|base.B2i32(w == aD) != 0 {
		goto q
	}
	j = Z
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	aI = i
	aJ = z
	aK = r
	aL = j
	aM = y
t:
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	o = aM
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	aR = U
	D = V
	E = W
	F = X
w:
	aS = aN
	aT = aO
	G = aP
	H = aQ
	n = aR
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = m.G1
	if bF == 0 {
		goto y
	}
	ab = aS
	s = aT
z:
	bG = m.G1
	if bG == 0 {
		goto A
	}
	ac = ab
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	aV = ac
	aW = H
D:
	f = aV
	aX = s
	aY = G
	k = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto F
	}
	I = aX
	J = aY
G:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(w == 1) != 0 {
		goto H
	}
	t = I
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	af = t
	u = J
K:
	bT = m.G1
	if bT == 0 {
		goto L
	}
	K = af
M:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(w == 2) != 0 {
		goto N
	}
	l = u
O:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	a4 = K
	a5 = l
Q:
	v = a4
	p = a5
a:
	bZ = m.G1
	if bZ == 0 {
		goto R
	}
	ag = v
	ah = k
S:
	b0 = m.G1
	if b0 == 0 {
		ak = ag
		al = p
		am = ah
		goto d
	}
	ai = ag
	N = p
	aj = ah
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
V:
	ak = ai
	al = N
	am = aj
d:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
	O = ak
	P = al
	Q = am
b:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 48
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bc
	q = bn
	c = bd
	ay = be
	R = bf
	S = bg
	T = bh
	U = bi
	az = bj
	V = bk
	W = bl
	X = bm
	goto g
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ax
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aw
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 48
	m.StepsLeft = b
	return 0
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	w = bu
	goto i
j:
	x = base.B2i32(uint32(c) <= uint32(q))
	Y = 0
	goto k
l:
	if x != 0 {
		aN = x
		aO = R
		aP = S
		aQ = T
		o = Y
		goto u
	}
	aA = q
	aB = 0
	goto m
o:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	z = by
	goto p
q:
	m.StepsLeft = b - 1
	bA = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, i, c, h)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		ao = i
		ap = z
		aq = r
		ar = Z
		as = U
		at = y
		au = V
		av = W
		aw = X
		ax = 0
		goto c
	}
	j = bA
	goto r
s:
	aE = y + 1
	if 0 < j {
		goto aa
	}
	aG = base.B2i32(-2 < j)
	if -2 < j {
		A = r
		B = aG
		aa = 1
		goto e
	}
	A = r
	B = aG
	aa = c - i
e:
	C = aa + i
	aH = base.B2i32(uint32(C) < uint32(c))
	if uint32(C) < uint32(c) {
		i = C
		aC = aH
		r = A
		Z = B
		y = aE
		goto n
	}
	aI = C
	aJ = aH
	aK = A
	aL = B
	aM = aE
	goto t
aa:
	bD = base.B2i32(uint32(c) < uint32(i+j))
	if uint32(c) < uint32(i+j) {
		goto ab
	}
	aF = j
ac:
	A = bD
	B = j
	aa = aF
	goto e
ab:
	aF = c - i
	goto ac
v:
	aR = 19469728
	D = h + 20
	E = h + 12
	F = h + 8
	goto w
y:
	aU = int32(*(*int16)(unsafe.Add(a, uint32(n))))
	ab = aU
	s = base.B2i32(o != aU)
	goto z
A:
	if s != 0 {
		O = s
		P = G
		Q = H
		goto b
	}
	ac = base.B2i32(ab <= 0)
	goto B
C:
	if ac != 0 {
		ak = s
		al = G
		am = H
		goto d
	}
	aV = q
	aW = 0
	goto D
F:
	aZ = k + n
	bJ = base.B2i32(uint32(c) <= uint32(f))
	if uint32(c) <= uint32(f) {
		ai = bJ
		N = aZ
		aj = k
		goto T
	}
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	I = bK
	J = aZ
	goto G
H:
	m.StepsLeft = b - 1
	bM = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, c, h)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bN = m.G1
	if bN == a0 {
		ao = f
		ap = I
		aq = J
		ar = k
		as = n
		at = o
		au = D
		av = E
		aw = F
		ax = a0
		goto c
	}
	t = bM
	goto I
J:
	if uint32(t) <= 127 {
		goto ad
	}
	ad = t
ae:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[82]))))
	bR = base.B2i32(ad != ae)
	if ad != ae {
		O = bR
		P = ae
		Q = k
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	af = a1
	u = base.B2i32(a1 == bS)
	goto K
ad:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[82]))))
	ad = bP
	goto ae
L:
	if u != 0 {
		v = af
		p = u
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	K = bU
	goto M
N:
	m.StepsLeft = b - 1
	bW = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, f, c, h)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ao = f
		ap = K
		aq = u
		ar = k
		as = n
		at = o
		au = D
		av = E
		aw = F
		ax = 2
		goto c
	}
	l = bW
	goto O
P:
	if 0 < l {
		goto af
	}
	a3 = base.B2i32(-2 < l)
	if -2 < l {
		v = 1
		p = a3
		goto a
	}
	a4 = c - f
	a5 = a3
	goto Q
af:
	if uint32(c) < uint32(f+l) {
		goto ag
	}
	a2 = l
ah:
	v = a2
	p = l
	goto a
ag:
	a2 = c - f
	goto ah
R:
	L = k + 1
	a6 = base.B2i32(o != L)
	if o != L {
		f = f + v
		aX = a6
		aY = p
		k = L
		goto E
	}
	ag = a6
	ah = L
	goto S
U:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(N+2))))
	if b2 != 0 {
		O = ai
		P = N
		Q = aj
		goto b
	}
	goto V
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	m.StepsLeft = b
	return b4
X:
	an = n + 12
	b6 = base.B2i32(uint32(an) < 19469896)
	if uint32(an) < 19469896 {
		aS = b6
		aT = O
		G = P
		H = Q
		n = an
		goto x
	}
	goto Y
Z:
	m.StepsLeft = b
	return -223
}
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bf, bg, bh, bi, bj, k, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, F, x, q, B, C, v, av, aw, ax, ay, G, D, bw int32
	var bx, by, bz, bA, bB, bC, H, bD, bE, az, aA, bF, aB, aC, P, I int32
	var Q, o, bG, J, bH, aD, bI, bJ, r, bK, aE, c, aF, bL, R, bM int32
	var aG, S, bN, bO, bP, bQ, bR, T, bS, bT, bU, y, U, bV, s, bW int32
	var n, aH, V, W, z, K, bX, bY, aI, bZ, E, b0, d, aJ, b1, X int32
	var b2, aK, Y, b3, b4, b5, b6, b7, L, b8, b9, ca, p, cb, A, e int32
	var aL, cc, Z, cd, aM, aa, ce, cf, cg, ch, ci, f, aN, cj, ab, ck int32
	var aO, ac, cl, cm, cn, co, cp, w, aP, aQ, aR, aS, aT, cq, cr, aU int32
	var aV, N, aW, aX, cs, g, aY, ct, ad, cu, aZ, ae, cv, cw, cx, cy int32
	var cz, a0, af, a1, a2, a3, a4, cA, h, a5, cB, ag, cC, a6, ah, cD int32
	var cE, cF, cG, cH, a7, O, a8, ai, cI, a9, i, ba, cJ, aj, cK, bb int32
	var ak, cL, cM, cN, cO, cP, j, bc, cQ, al, cR, bd, am, cS, cT, cU int32
	var cV, cW, an, ao, cX, be, cY, t, cZ, ap, aq, ar, as, at, au, c0 int32
	var c1, c2, c3, c4, c5, l, c6, c7, c8 int32
	u = 0
	bf = m.G1
	if bf == 2 {
		goto t
	}
	F = l0
	x = l1
	q = l2
	B = l3
	C = l4
	v = l5
	av = u
	aw = u
	ax = u
	ay = u
	G = u
	D = u
u:
	bw = m.G1
	if bw == 2 {
		goto v
	}
	H = u
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	P = av
	I = aw
	Q = ax
	o = ay
y:
	bG = m.G1
	if bG == 0 {
		goto z
	}
	J = P
A:
	bH = m.G1
	aD = 0
	if base.B2i32(bH == aD)|base.B2i32(H == aD) != 0 {
		goto B
	}
	r = I
C:
	bK = m.G1
	if bK == 0 {
		goto D
	}
	T = J
E:
	bS = m.G1
	if bS == 0 {
		goto F
	}
	y = T
	U = Q
G:
	bV = m.G1
	if bV == 0 {
		goto H
	}
	n = U
	aH = G
I:
	V = y
	W = r
	z = aH
	K = D
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(H == 1) != 0 {
		goto K
	}
	E = W
L:
	b0 = m.G1
	if b0 == 0 {
		goto M
	}
	L = V
N:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(H == 2) != 0 {
		goto O
	}
	p = E
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	aR = L
	aS = z
	aT = K
R:
	cq = m.G1
	if cq == 0 {
		goto S
	}
T:
	aU = aR
	aV = p
	N = n
	aW = aS
	aX = aT
U:
	cs = m.G1
	if cs == 0 {
		goto V
	}
	af = aU
	a1 = aV
	a2 = N
	a3 = aW
	a4 = aX
W:
	cA = m.G1
	if cA == 0 {
		goto X
	}
	a7 = a1
	O = a2
	a8 = a3
	ai = a4
Y:
	cI = m.G1
	if cI == 0 {
		goto Z
	}
	an = a7
	ao = O
k:
	cX = m.G1
	if cX == 0 {
		goto aa
	}
ab:
	t = an
i:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 48
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+28))
	br = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+44))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	F = bk
	x = bv
	q = bl
	B = bm
	C = bn
	v = bo
	av = bp
	aw = bq
	ax = br
	ay = bs
	G = bt
	D = bu
	goto u
j:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = au
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = F
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = at
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 48
	m.StepsLeft = b
	return 0
v:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	H = bC
	goto w
x:
	bE = m.G0
	az = bE - 16
	m.G0 = az
	aA = v + 108
	bF = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bF + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aC = *(*int32)(unsafe.Add(a, _consts[83]))
	P = base.B2i32(uint32(aC) < uint32(aB))
	I = -16
	Q = aC
	o = az
	goto y
z:
	if P != 0 {
		t = I
		goto i
	}
	J = o + 12
	goto A
B:
	m.StepsLeft = b - 1
	bI = Fn8925(m, J, x, q, B, C, v)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		ap = J
		aq = I
		ar = Q
		as = G
		at = D
		au = 0
		goto j
	}
	r = bI
	goto C
D:
	if !(r < 0) {
		T = base.B2i32(q != r)
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if aE == 0 {
		goto l
	}
	c = aE
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(aF-8) {
		goto ae
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn8900(m, bM)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn12592(m, c)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		c = aG
		goto ad
	}
l:
	t = r
	goto i
a:
	m.StepsLeft = b - 1
	Fn12592(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
af:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8900(m, bR)
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn12592(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn8900(m, bP)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8900(m, bO)
	a = m.M
	b = m.StepsLeft
	goto a
aj:
	S = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if S == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	m.StepsLeft = b - 1
	Fn12592(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, S)
	a = m.M
	b = m.StepsLeft
	goto a
ae:
	switch aF {
	case 0:
	case 1:
		goto aj
	default:
		goto a
	case 4:
		goto ag
	case 5:
		goto ai
	case 6:
		goto ah
	case 7:
		goto af
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bL == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if R == 0 {
		goto a
	}
	if R == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12592(m, R)
	a = m.M
	b = m.StepsLeft
	goto a
F:
	if T != 0 {
		bU = *(*int32)(unsafe.Add(a, uint32(o)+12))
		y = bU
		U = base.B2i32(r == 13)
		goto G
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	an = q
	ao = bT
	goto k
H:
	if U == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	s = Fn12590(m, 44)
	a = m.M
	b = m.StepsLeft
	bW = base.B2i32(s == 0)
	if s == 0 {
		af = y
		a1 = r
		a2 = s
		a3 = bW
		a4 = D
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 9
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(s+4))) = y
	n = s
	aH = s
	goto I
ak:
	aU = y
	aV = r
	N = y
	aW = G
	aX = D
	goto U
K:
	m.StepsLeft = b - 1
	bY = Fn8914(m, x, B, C, v)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bZ = m.G1
	if bZ == aI {
		ap = V
		aq = W
		ar = n
		as = z
		at = K
		au = aI
		goto j
	}
	E = bY
	goto L
M:
	if !(E < 0) {
		L = o + 12
		goto N
	}
	if n == 0 {
		goto m
	}
	d = n
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(aJ-8) {
		goto am
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn8900(m, b2)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		d = aK
		goto al
	}
m:
	t = E
	goto i
b:
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8900(m, b7)
	a = m.M
	b = m.StepsLeft
	goto b
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12592(m, b6)
	a = m.M
	b = m.StepsLeft
	goto b
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8900(m, b5)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8900(m, b4)
	a = m.M
	b = m.StepsLeft
	goto b
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if Y == 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = b - 1
	Fn12592(m, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, Y)
	a = m.M
	b = m.StepsLeft
	goto b
am:
	switch aJ {
	case 0:
	case 1:
		goto ar
	default:
		goto b
	case 4:
		goto ao
	case 5:
		goto aq
	case 6:
		goto ap
	case 7:
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if b1 == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if X == 0 {
		goto b
	}
	if X == d+20 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn12592(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	m.StepsLeft = b - 1
	b9 = Fn8925(m, L, x, q, B, C, v)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		ap = L
		aq = E
		ar = n
		as = z
		at = K
		au = 2
		goto j
	}
	p = b9
	goto P
Q:
	A = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if p < 0 {
		goto as
	}
	m.StepsLeft = b - 1
	w = Fn12590(m, 44)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		a7 = p
		O = n
		a8 = z
		ai = A
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 9
	aP = 8
	*(*int32)(unsafe.Add(a, uint32(w+aP))) = 0
	*(*int32)(unsafe.Add(a, uint32(w+4))) = A
	*(*int32)(unsafe.Add(a, uint32(z+aP))) = w
	aQ = base.B2i32(p == 13)
	if p == 13 {
		V = aQ
		W = p
		z = w
		K = A
		goto J
	}
	aR = aQ
	aS = w
	aT = A
	goto R
as:
	if A == 0 {
		goto n
	}
	e = A
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(aL-8) {
		goto au
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	m.StepsLeft = b - 1
	Fn8900(m, cd)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn12592(m, e)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		e = aM
		goto at
	}
n:
	if n == 0 {
		goto o
	}
	f = n
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(aN-8) {
		goto aw
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn8900(m, ck)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn12592(m, f)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		f = aO
		goto av
	}
o:
	t = p
	goto i
c:
	m.StepsLeft = b - 1
	Fn12592(m, e)
	a = m.M
	b = m.StepsLeft
	goto n
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8900(m, ci)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn12592(m, ch)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	cg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn8900(m, cg)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cf)
	a = m.M
	b = m.StepsLeft
	goto c
aB:
	aa = *(*int32)(unsafe.Add(a, uint32(e+40)))
	if aa == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	m.StepsLeft = b - 1
	Fn12592(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, aa)
	a = m.M
	b = m.StepsLeft
	goto c
au:
	switch aL {
	case 0:
	case 1:
		goto aB
	default:
		goto c
	case 4:
		goto ay
	case 5:
		goto aA
	case 6:
		goto az
	case 7:
		goto ax
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if cc == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if Z == 0 {
		goto c
	}
	if Z == e+20 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12592(m, Z)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	m.StepsLeft = b - 1
	Fn12592(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
aC:
	cp = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cp)
	a = m.M
	b = m.StepsLeft
	goto d
aD:
	co = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn12592(m, co)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn8900(m, cn)
	a = m.M
	b = m.StepsLeft
	goto d
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cm)
	a = m.M
	b = m.StepsLeft
	goto d
aG:
	ac = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if ac == 0 {
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	m.StepsLeft = b - 1
	Fn12592(m, cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, ac)
	a = m.M
	b = m.StepsLeft
	goto d
aw:
	switch aN {
	case 0:
	case 1:
		goto aG
	default:
		goto d
	case 4:
		goto aD
	case 5:
		goto aF
	case 6:
		goto aE
	case 7:
		goto aC
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cj == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ab == 0 {
		goto d
	}
	if ab == f+20 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn12592(m, ab)
	a = m.M
	b = m.StepsLeft
	goto d
S:
	cr = *(*int32)(unsafe.Add(a, uint32(x)))
	if q == cr {
		an = p
		ao = n
		goto k
	}
	goto T
V:
	if N == 0 {
		goto p
	}
	g = N
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 2 <= uint32(aY-8) {
		goto aI
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	m.StepsLeft = b - 1
	Fn8900(m, cu)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn12592(m, g)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		g = aZ
		goto aH
	}
p:
	if q == 15 {
		goto aJ
	}
	a0 = -11
aK:
	t = a0
	goto i
e:
	m.StepsLeft = b - 1
	Fn12592(m, g)
	a = m.M
	b = m.StepsLeft
	goto p
aL:
	cz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cz)
	a = m.M
	b = m.StepsLeft
	goto e
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn12592(m, cy)
	a = m.M
	b = m.StepsLeft
	goto e
aN:
	cx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn8900(m, cx)
	a = m.M
	b = m.StepsLeft
	goto e
aO:
	cw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cw)
	a = m.M
	b = m.StepsLeft
	goto e
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(g+40)))
	if ae == 0 {
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.StepsLeft = b - 1
	Fn12592(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, ae)
	a = m.M
	b = m.StepsLeft
	goto e
aI:
	switch aY {
	case 0:
	case 1:
		goto aP
	default:
		goto e
	case 4:
		goto aM
	case 5:
		goto aO
	case 6:
		goto aN
	case 7:
		goto aL
	}
	ct = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if ct == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if ad == 0 {
		goto e
	}
	if ad == g+20 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12592(m, ad)
	a = m.M
	b = m.StepsLeft
	goto e
aJ:
	a0 = -117
	goto aK
X:
	if af == 0 {
		goto q
	}
	h = af
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 2 <= uint32(a5-8) {
		goto aR
	}
	cC = *(*int32)(unsafe.Add(a, uint32(h+4)))
	m.StepsLeft = b - 1
	Fn8900(m, cC)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn12592(m, h)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		h = a6
		goto aQ
	}
q:
	t = -5
	goto i
f:
	m.StepsLeft = b - 1
	Fn12592(m, h)
	a = m.M
	b = m.StepsLeft
	goto q
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cH)
	a = m.M
	b = m.StepsLeft
	goto f
aT:
	cG = *(*int32)(unsafe.Add(a, uint32(h+36)))
	m.StepsLeft = b - 1
	Fn12592(m, cG)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn8900(m, cF)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cE)
	a = m.M
	b = m.StepsLeft
	goto f
aW:
	ah = *(*int32)(unsafe.Add(a, uint32(h+40)))
	if ah == 0 {
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	m.StepsLeft = b - 1
	Fn12592(m, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, ah)
	a = m.M
	b = m.StepsLeft
	goto f
aR:
	switch a5 {
	case 0:
	case 1:
		goto aW
	default:
		goto f
	case 4:
		goto aT
	case 5:
		goto aV
	case 6:
		goto aU
	case 7:
		goto aS
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if cB == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ag == 0 {
		goto f
	}
	if ag == h+20 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12592(m, ag)
	a = m.M
	b = m.StepsLeft
	goto f
Z:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(a8+8))) = a9
	if ai == a9 {
		goto r
	}
	i = ai
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 2 <= uint32(ba-8) {
		goto aY
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	m.StepsLeft = b - 1
	Fn8900(m, cK)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn12592(m, i)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		i = bb
		goto aX
	}
r:
	if O == 0 {
		goto s
	}
	j = O
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 2 <= uint32(bc-8) {
		goto a0
	}
	cR = *(*int32)(unsafe.Add(a, uint32(j+4)))
	m.StepsLeft = b - 1
	Fn8900(m, cR)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn12592(m, j)
	a = m.M
	b = m.StepsLeft
	if bd != 0 {
		j = bd
		goto aZ
	}
s:
	t = -5
	goto i
g:
	m.StepsLeft = b - 1
	Fn12592(m, i)
	a = m.M
	b = m.StepsLeft
	goto r
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cP)
	a = m.M
	b = m.StepsLeft
	goto g
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn12592(m, cO)
	a = m.M
	b = m.StepsLeft
	goto g
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn8900(m, cN)
	a = m.M
	b = m.StepsLeft
	goto g
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cM)
	a = m.M
	b = m.StepsLeft
	goto g
a5:
	ak = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if ak == 0 {
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	m.StepsLeft = b - 1
	Fn12592(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, ak)
	a = m.M
	b = m.StepsLeft
	goto g
aY:
	switch ba {
	case 0:
	case 1:
		goto a5
	default:
		goto g
	case 4:
		goto a2
	case 5:
		goto a4
	case 6:
		goto a3
	case 7:
		goto a1
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if cJ == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aj == 0 {
		goto g
	}
	if aj == i+20 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12592(m, aj)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn12592(m, j)
	a = m.M
	b = m.StepsLeft
	goto s
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cW)
	a = m.M
	b = m.StepsLeft
	goto h
a7:
	cV = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn12592(m, cV)
	a = m.M
	b = m.StepsLeft
	goto h
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(j+24)))
	m.StepsLeft = b - 1
	Fn8900(m, cU)
	a = m.M
	b = m.StepsLeft
	goto h
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn8900(m, cT)
	a = m.M
	b = m.StepsLeft
	goto h
ba:
	am = *(*int32)(unsafe.Add(a, uint32(j+40)))
	if am == 0 {
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(am)))
	m.StepsLeft = b - 1
	Fn12592(m, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, am)
	a = m.M
	b = m.StepsLeft
	goto h
a0:
	switch bc {
	case 0:
	case 1:
		goto ba
	default:
		goto h
	case 4:
		goto a7
	case 5:
		goto a9
	case 6:
		goto a8
	case 7:
		goto a6
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if cQ == 0 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if al == 0 {
		goto h
	}
	if al == j+20 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12592(m, al)
	a = m.M
	b = m.StepsLeft
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(F))) = ao
	be = v + 108
	cY = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cY - 1
	goto ab
ac:
	m.G0 = o + 16
	m.StepsLeft = b
	return t
}
func Fn9058(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, n, bW, bX, bY, bZ, b0, c, aP, aQ, aR int32
	var d, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, X, aS, ca, p, Y int32
	var q, cb, cc, r, cd, aT, Z, ce, cf, cg, ch, ci, s, cj, ck, cl int32
	var cm, aa, t, aU, aV, cn, co, cp, cq, cr, cs, ct, aW, cu, cv, ab int32
	var aX, ac, ad, cw, aY, aZ, cx, cy, a0, cz, cA, cB, cC, cD, cE, cF int32
	var u, cG, cH, cI, a1, cJ, v, cK, cL, w, cM, ae, cN, cO, cP, cQ int32
	var cR, x, cS, cT, cU, cV, af, y, a2, a3, cW, cX, cY, cZ, c0, c1 int32
	var c2, a4, c3, c4, ag, a5, ah, ai, c5, a6, a7, c6, c7, a8, c8, c9 int32
	var da, db, dc, dd, de, z, df, dg, dh, a9, ba, di, A, dj, dk, B int32
	var dl, aj, dm, dn, do, dp, dq, C, dr, ds, dt, du, ak, D, bb, bc int32
	var dv, dw, dx, dy, dz, dA, dB, bd, dC, dD, al, be, am, an, dE, bf int32
	var bg, dF, dG, bh, dH, dI, dJ, dK, dL, dM, dN, E, dO, dP, dQ, bi int32
	var dR, F, dS, dT, G, dU, ao, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var d3, ap, I, bj, bk, d4, d5, d6, d7, d8, d9, ea, bl, eb, ec, aq int32
	var bm, ar, as, ed, bn, bo, ee, ef, bp, eg, eh, ei, ej, ek, el, em int32
	var J, en, eo, ep, bq, eq, K, er, es, L, et, at, eu, ev, ew, ex int32
	var ey, N, ez, eA, eB, eC, au, O, br, bs, eD, eE, eF, eG, eH, eI int32
	var eJ, bt, eK, eL, av, bu, aw, ax, eM, bv, bw, eN, eO, bx, eP, eQ int32
	var eR, eS, eT, eU, eV, P, eW, eX, eY, by, eZ, Q, e0, bz, bA, bB int32
	var e1, e2, bC, bD, R, S, bE, bF, e3, ay, e4, e5, e6, e7, e8, j int32
	var e9, fa, fb, fc, fd, fe, az, aA, aB, aC, bG, bH, ff, fg, fh, fi int32
	var fj, fk, fl, bI, fm, fn, aD, bJ, aE, aF, fo, bK, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, k, fy, fz, fA, fB, fC, aG, aH, fD, fE, T int32
	var fF, fG, fH, bL, aI, aJ, fI, fJ, U, fK, fL, fM, bM, aK, aL, fN int32
	var fO, V, fP, fQ, fR, bN, aM, aN, fS, fT, W, fU, fV, fW, bO, bP int32
	var bQ, fX, fY, aO, fZ, f0, f1, f, g, h, i, f2, f3, f4, f5, f6 int32
	var f7, o, f8, f9, ga int32
	_ = fp
	l = 0
	bR = m.G1
	if bR == 2 {
		goto h
	}
	c = l0
	aP = l
	aQ = l
	aR = l
	d = l
i:
	b1 = m.G1
	if b1 == 2 {
		goto j
	}
	e = l
k:
	b8 = m.G1
	if b8 == 0 {
		goto l
	}
	p = aP
	Y = aQ
	q = aR
m:
	cb = m.G1
	if cb == 0 {
		goto n
	}
	r = p
o:
	cd = m.G1
	aT = 0
	if base.B2i32(cd == aT)|base.B2i32(e == aT) != 0 {
		goto p
	}
	v = r
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	w = v
s:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	A = w
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	B = A
w:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	F = B
y:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	G = F
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	K = G
C:
	er = m.G1
	if er == 0 {
		goto D
	}
	L = K
E:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	Q = L
G:
	e0 = m.G1
	if e0 == 0 {
		goto H
	}
	bA = Q
I:
	bB = bA
J:
	e1 = m.G1
	e2 = m.G1
	if e2 != 0 {
		goto K
	}
	bC = q + 244
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	R = bC
	S = bD
	bE = base.B2i32(bD == 2)
L:
	if bE != 0 {
		goto M
	}
	bF = 1
N:
	if bF != 0 {
		goto O
	}
P:
	fC = m.G1
	if fC == 0 {
		goto Q
	}
	aG = R
	aH = S
R:
	fD = m.G1
	if fD == 0 {
		goto S
	}
	T = c
T:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	fH = m.G1
	if fH == 0 {
		goto W
	}
	bL = T
	aI = aG
	aJ = aH
X:
	fI = m.G1
	if fI == 0 {
		goto Y
	}
	U = bL
Z:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fM = m.G1
	if fM == 0 {
		goto ac
	}
	bM = U
	aK = aI
	aL = aJ
ad:
	fN = m.G1
	if fN == 0 {
		goto ae
	}
	V = bM
af:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 8) != 0 {
		goto ag
	}
ah:
	fR = m.G1
	if fR == 0 {
		goto ai
	}
	bN = V
	aM = aK
	aN = aL
aj:
	fS = m.G1
	if fS == 0 {
		goto ak
	}
	W = bN
al:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
an:
	fW = m.G1
	if fW == 0 {
		goto ao
	}
	bO = W
	bP = aM
	bQ = aN
ap:
	fX = m.G1
	if fX == 0 {
		goto aq
	}
	aO = bO
ar:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	f1 = m.G1
	if f1 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bW
	aP = b0
	aQ = bX
	aR = bY
	d = bZ
	goto i
a:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = i
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = h
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 20
	m.StepsLeft = b
	return 0
j:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto k
l:
	b9 = m.G0
	X = b9 - 16
	m.G0 = X
	aS = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aS
	ca = *(*int32)(unsafe.Add(a, uint32(aS+28)))
	p = base.B2i32(c == 2)
	Y = X
	q = ca
	goto m
n:
	if p != 0 {
		bB = p
		goto J
	}
	cc = *(*int32)(unsafe.Add(a, _consts[84]))
	r = cc
	goto o
p:
	Z = 0
	ce = m.G1
	if ce == 2 {
		goto av
	}
	aa = c
	t = r
	aU = Z
	aV = Z
aw:
	cn = m.G1
	if cn == 2 {
		goto ax
	}
	aW = Z
ay:
	cu = m.G1
	if cu == 0 {
		goto az
	}
	ac = aU
	ad = aV
aA:
	cw = m.G1
	aY = 0
	if base.B2i32(cw == aY)|base.B2i32(aW == aY) != 0 {
		goto aB
	}
	a0 = t
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cJ = m.G1
	if cJ == 1 {
		f = c
		g = r
		h = d
		i = 0
		goto a
	}
	v = a1
	goto q
av:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(s)))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aa = cj
	t = ck
	aU = cm
	aV = cl
	goto aw
aE:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ac
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	a1 = 0
	goto b
ax:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aW = ct
	goto ay
az:
	cv = m.G0
	ab = cv - 16
	m.G0 = ab
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aX
	ac = aX
	ad = ab
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	cx = Fn10750(m, ac, aa, t, aZ)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aE
	}
	a0 = cx
	goto aC
aD:
	m.G0 = ad + 16
	a1 = a0
	goto b
r:
	if v == 0 {
		aG = v
		aH = d
		goto R
	}
	cL = *(*int32)(unsafe.Add(a, _consts[85]))
	w = cL
	goto s
t:
	ae = 0
	cN = m.G1
	if cN == 2 {
		goto aF
	}
	af = c
	y = w
	a2 = ae
	a3 = ae
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	a4 = ae
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	ah = a2
	ai = a3
aK:
	c5 = m.G1
	a6 = 0
	if base.B2i32(c5 == a6)|base.B2i32(a4 == a6) != 0 {
		goto aL
	}
	a8 = y
aM:
	c8 = m.G1
	if c8 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = 1
	di = m.G1
	if di == ba {
		f = c
		g = w
		h = d
		i = ba
		goto a
	}
	A = a9
	goto u
aF:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 16
	cR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(x)))
	cT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	af = cS
	y = cT
	a2 = cV
	a3 = cU
	goto aG
aO:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a7
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ah
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	a9 = 0
	goto c
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a4 = c2
	goto aI
aJ:
	c4 = m.G0
	ag = c4 - 16
	m.G0 = ag
	a5 = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = a5
	ah = a5
	ai = ag
	goto aK
aL:
	a7 = 0
	m.StepsLeft = b - 1
	c6 = Fn10750(m, ah, af, y, a7)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto aO
	}
	a8 = c6
	goto aM
aN:
	m.G0 = ai + 16
	a9 = a8
	goto c
v:
	if A == 0 {
		bL = c
		aI = A
		aJ = d
		goto X
	}
	dk = *(*int32)(unsafe.Add(a, _consts[86]))
	B = dk
	goto w
x:
	aj = 0
	dm = m.G1
	if dm == 2 {
		goto aP
	}
	ak = c
	D = B
	bb = aj
	bc = aj
aQ:
	dv = m.G1
	if dv == 2 {
		goto aR
	}
	bd = aj
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	am = bb
	an = bc
aU:
	dE = m.G1
	bf = 0
	if base.B2i32(dE == bf)|base.B2i32(bd == bf) != 0 {
		goto aV
	}
	bh = D
aW:
	dH = m.G1
	if dH == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dR = m.G1
	if dR == 1 {
		f = c
		g = B
		h = d
		i = 2
		goto a
	}
	F = bi
	goto y
aP:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	du = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ak = dr
	D = ds
	bb = du
	bc = dt
	goto aQ
aY:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bg
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = am
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	bi = 0
	goto d
aR:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bd = dB
	goto aS
aT:
	dD = m.G0
	al = dD - 16
	m.G0 = al
	be = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = be
	am = be
	an = al
	goto aU
aV:
	bg = 0
	m.StepsLeft = b - 1
	dF = Fn10750(m, am, ak, D, bg)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aY
	}
	bh = dF
	goto aW
aX:
	m.G0 = an + 16
	bi = bh
	goto d
z:
	if F == 0 {
		bM = c
		aK = F
		aL = d
		goto ad
	}
	dT = *(*int32)(unsafe.Add(a, _consts[87]))
	G = dT
	goto A
B:
	ao = 0
	dV = m.G1
	if dV == 2 {
		goto aZ
	}
	ap = c
	I = G
	bj = ao
	bk = ao
a0:
	d4 = m.G1
	if d4 == 2 {
		goto a1
	}
	bl = ao
a2:
	eb = m.G1
	if eb == 0 {
		goto a3
	}
	ar = bj
	as = bk
a4:
	ed = m.G1
	bn = 0
	if base.B2i32(ed == bn)|base.B2i32(bl == bn) != 0 {
		goto a5
	}
	bp = I
a6:
	eg = m.G1
	if eg == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eq = m.G1
	if eq == 1 {
		f = c
		g = G
		h = d
		i = 3
		goto a
	}
	K = bq
	goto C
aZ:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ap = d0
	I = d1
	bj = d3
	bk = d2
	goto a0
a8:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ar
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	bq = 0
	goto e
a1:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bl = ea
	goto a2
a3:
	ec = m.G0
	aq = ec - 16
	m.G0 = aq
	bm = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	ar = bm
	as = aq
	goto a4
a5:
	bo = 0
	m.StepsLeft = b - 1
	ee = Fn10750(m, ar, ap, I, bo)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a8
	}
	bp = ee
	goto a6
a7:
	m.G0 = as + 16
	bq = bp
	goto e
D:
	if K == 0 {
		bN = c
		aM = K
		aN = d
		goto aj
	}
	es = *(*int32)(unsafe.Add(a, _consts[88]))
	L = es
	goto E
F:
	at = 0
	eu = m.G1
	if eu == 2 {
		goto a9
	}
	au = c
	O = L
	br = at
	bs = at
ba:
	eD = m.G1
	if eD == 2 {
		goto bb
	}
	bt = at
bc:
	eK = m.G1
	if eK == 0 {
		goto bd
	}
	aw = br
	ax = bs
be:
	eM = m.G1
	bv = 0
	if base.B2i32(eM == bv)|base.B2i32(bt == bv) != 0 {
		goto bf
	}
	bx = O
bg:
	eP = m.G1
	if eP == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = L
		h = d
		i = 4
		goto a
	}
	Q = by
	goto G
a9:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 16
	ey = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(N)))
	eA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(N)+12))
	au = ez
	O = eA
	br = eC
	bs = eB
	goto ba
bi:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bw
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(P))) = au
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	by = 0
	goto f
bb:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bt = eJ
	goto bc
bd:
	eL = m.G0
	av = eL - 16
	m.G0 = av
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bu
	aw = bu
	ax = av
	goto be
bf:
	bw = 0
	m.StepsLeft = b - 1
	eN = Fn10750(m, aw, au, O, bw)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bi
	}
	bx = eN
	goto bg
bh:
	m.G0 = ax + 16
	by = bx
	goto f
H:
	bz = base.B2i32(Q == 0)
	if Q == 0 {
		bO = c
		bP = bz
		bQ = d
		goto ap
	}
	bA = bz
	goto I
K:
	R = bB
	S = d
	bE = d
	goto L
M:
	bF = e1
	goto N
O:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 5) != 0 {
		goto bj
	}
bk:
	goto P
bj:
	ay = 0
	e4 = m.G1
	if e4 == 2 {
		goto bl
	}
	az = 4242
	aA = S
	aB = 4243
	aC = q
	bG = ay
	bH = ay
bm:
	ff = m.G1
	if ff == 2 {
		goto bn
	}
	bI = ay
bo:
	fm = m.G1
	if fm == 0 {
		goto bp
	}
	aE = bG
	aF = bH
bq:
	fo = m.G1
	bK = 0
	if base.B2i32(fo == bK)|base.B2i32(bI == bK) != 0 {
		goto br
	}
bs:
	fr = m.G1
	if fr == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fB = m.G1
	if fB == 1 {
		f = c
		g = R
		h = S
		i = 5
		goto a
	}
	goto bk
bl:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 24
	e8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	fa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+16))
	fe = *(*int32)(unsafe.Add(a, uint32(j)+20))
	az = e9
	aA = fa
	aB = fb
	aC = fc
	bG = fe
	bH = fd
	goto bm
bu:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = 0
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aE
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 24
	goto g
bn:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bI = fl
	goto bo
bp:
	fn = m.G0
	aD = fn - 16
	m.G0 = aD
	m.StepsLeft = b - 1
	bJ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bJ
	aE = bJ
	aF = aD
	goto bq
br:
	m.StepsLeft = b - 1
	fp = Fn5173(m, aE, az, aA, aB, aC)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		goto bu
	}
	goto bs
bt:
	m.G0 = aF + 16
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	m.G0 = Y + 16
	m.StepsLeft = b
	return c
S:
	fE = *(*int32)(unsafe.Add(a, _consts[21]))
	T = fE
	goto T
U:
	m.StepsLeft = b - 1
	Fn4959(m, T, 16854144, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		f = T
		g = aG
		h = aH
		i = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fJ = *(*int32)(unsafe.Add(a, _consts[21]))
	U = fJ
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn4959(m, U, 16853663, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		f = U
		g = aI
		h = aJ
		i = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	fO = *(*int32)(unsafe.Add(a, _consts[21]))
	V = fO
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, V, 16834005, 0)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		f = V
		g = aK
		h = aL
		i = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fT = *(*int32)(unsafe.Add(a, _consts[21]))
	W = fT
	goto al
am:
	m.StepsLeft = b - 1
	Fn4959(m, W, 16794757, 0)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		f = W
		g = aM
		h = aN
		i = 9
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fY = *(*int32)(unsafe.Add(a, _consts[21]))
	aO = fY
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4959(m, aO, 16788218, 0)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = aO
		g = bP
		h = bQ
		i = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, b, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, f, k, u, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, bz, bA, bB int32
	var bC, bD, bE, bF, ax, bG, ay, az, aA, aB, aC, aD, aE, aF, aG, v int32
	var w, F, G, H, I, J, aH, aI, g, K, L, h, l, n, N, bH int32
	var bI, x, bJ, bK, bL, bM, bN, o, y, O, bO, aJ, aK, bP, aL, bQ int32
	var P, Q, z, i, bR, aM, aN, aO, bS, bT, bU, bV, A, j, B, p int32
	var bW, aP, bX, bY, q, bZ, aQ, aR, b0, C, aS, aT, aU, aV, r, s int32
	var t, D, b1, aW, aX, aY, aZ, b2, R, S, T, U, V, b3, a0, a1 int32
	var a2, W, a3, a4, a5, b4, a6, X, Y, Z, aa, ab, ac, b5, ad, E int32
	var ae, af, ag, b6, a7, a8, a9, ba, b7, b8, b9, ca, cb, cc, c, cd int32
	var ce, cf int32
	d = 0
	bb = m.G1
	if bb == 2 {
		goto e
	}
	f = l0
	k = l1
	u = l2
	ah = d
	ai = d
	aj = d
	ak = d
	al = d
	am = d
	an = d
	ao = d
	ap = d
	aq = d
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
f:
	bz = m.G1
	if bz == 2 {
		goto g
	}
	ax = d
h:
	bG = m.G1
	if bG == 0 {
		goto i
	}
	aD = aj
	aE = al
	aF = am
	aG = ap
	v = aq
	w = ar
	F = as
	G = at
	H = au
	I = av
	J = aw
j:
	aH = ah
	aI = ai
	g = aD
	K = ak
	L = aE
	h = aF
	l = an
	n = ao
	N = aG
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bH = m.G1
	if bH == 0 {
		goto l
	}
	y = aH
	O = aI
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	P = y
	Q = O
	z = K
	i = L
o:
	bR = m.G1
	if bR == 0 {
		goto p
	}
	A = P
	j = z
	B = l
	p = n
q:
	bW = m.G1
	aP = 0
	if base.B2i32(bW == aP)|base.B2i32(ax == aP) != 0 {
		goto r
	}
	q = B
s:
	bZ = m.G1
	if bZ != 0 {
		goto t
	}
	aQ = -2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	b0 = base.B2i32(aR != p&255)
	if aR != p&255 {
		X = aQ
		Y = j
		Z = i
		aa = h
		ab = q
		ac = b0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = base.B2i32(C != j)
	if C != j {
		X = aQ
		Y = aS
		Z = i
		aa = h
		ab = q
		ac = C
		goto b
	}
	aT = aS
	aU = C
	aV = base.B2i32(q == 0)
u:
	r = aT
	s = q
	t = aU
	D = aV
c:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	R = D
	S = r
	T = i
	U = s
	V = t
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	a0 = R
	a1 = S
	a2 = T
	W = h
	a3 = U
	a4 = V
y:
	if W != 0 {
		goto z
	}
	a5 = g
A:
	b4 = m.G1
	if b4 != 0 {
		goto B
	}
	a6 = a5
C:
	X = a6
	Y = a1
	Z = a2
	aa = W
	ab = a3
	ac = a4
b:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	ad = Y
	E = Z
	ae = aa
	af = ab
	ag = ac
d:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 76
	bf = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	br = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	by = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bg
	k = by
	u = bh
	ah = bi
	ai = bj
	aj = bk
	ak = bn
	al = bl
	am = bm
	an = bo
	ao = bq
	ap = bp
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	goto f
F:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 76
	m.StepsLeft = e
	return 0
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ax = bF
	goto h
i:
	ay = f + 20
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = -1
	aB = f + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aD = int32(int64(aA<<(uint(aC)%32))^int64(aA)) & k
	aE = aC
	aF = az
	aG = k
	v = f + 16
	w = f + 3
	F = aB
	G = f + 2
	H = f + 8
	I = ay
	J = az
	goto j
l:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	x = int32(int64(h) + int64(int32(12)<<(uint(bI)%32)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bJ {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bN = *(*int32)(unsafe.Add(a, uint32(g<<2+x)))
	o = bN
a:
	y = o
	O = base.B2i32(uint32(o) < 2)
	goto m
I:
	bM = *(*int32)(unsafe.Add(a, uint32(g<<2+x)))
	o = bM
	goto a
H:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1+x))))
	o = bL
	goto a
G:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(x+g))))
	o = bK
	goto a
n:
	if O != 0 {
		R = y
		S = K
		T = L
		U = l
		V = n
		goto w
	}
	aJ = 12
	aK = J + y*aJ
	bP = *(*int32)(unsafe.Add(a, uint32(aK-24)))
	aL = f + aJ
	bQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	P = aK
	Q = bQ
	z = base.B2i32(bP == k)
	i = aL
	goto o
p:
	aM = 0
	if z == aM {
		r = z
		s = l
		t = n
		D = aM
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(P-20)))
	aO = base.B2i32(aN != u)
	if aO == 0 {
		r = aO
		s = l
		t = n
		D = 1
		goto c
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(v)))
	A = aN
	j = bV
	B = bU
	p = bS
	goto q
r:
	m.StepsLeft = e - 1
	bX = m.T0[B].(func(*base.Module, int32, int32) int32)(m, u, A)
	a = m.M
	e = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto F
	}
	q = bX
	goto s
t:
	aT = j
	aU = p
	aV = A
	goto u
v:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if Q != aW {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	aY = base.B2i32(h != aX)
	aZ = (aY | D) & 1
	if aZ != 0 {
		a0 = aZ
		a1 = r
		a2 = aW
		W = aY
		a3 = s
		a4 = t
		goto y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = r
	E = b2
	ae = aX
	af = s
	ag = t
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if R != 0 {
		ad = S
		E = T
		ae = h
		af = U
		ag = V
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	a5 = -2
	goto A
B:
	a6 = a0
	goto C
D:
	m.StepsLeft = e
	return X
E:
	a7 = -1
	a8 = int32(int64(a7<<(uint(E)%32)) ^ int64(a7))
	a9 = int32(uint32(N) >> 11)
	ba = a9 + g*5 + 1
	aH = a8
	aI = ba
	g = a8 & ba
	K = ad
	L = E
	h = ae
	l = af
	n = ag
	N = a9
	goto k
}
func Fn9324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var G, c, H, j, I, J, s, t, K, k, L, N, O, P, Q, R int32
	var S, T, U, V, W, X, Y, Z, aa, u, aP, ab, aQ, ac, aR, ad int32
	var g, v, ae, w, l, n, o, af, ag, ah, ai, aj, x, y, z, A int32
	var p, ak, al, am, B, an, ao, ap, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, C, e, q, d, D, aB, aS, h, aT, aC, aU, aD, aV int32
	var aE, E, aF, f, i, r, aG, aW, aH, aX, aI, aY, aJ, F, aK, aL int32
	var aM, aN, aO int32
	_ = aS
	G = 0
	if uint32(l1) < 4 {
		goto j
	}
	c = l0 & 3
	switch c - 1 {
	case 0:
		goto k
	case 1:
		ab = G
		goto b
	case 2:
		ac = G
		goto c
	default:
	}
	H = 4
	j = l1 - H
	if j&H != 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(uint32(I*-862048943)>>15) | I*1520566272 ^ l2
	s = l0 + 4
	t = int32(uint32(J*461845907)>>21) | J*967612416
	K = j
m:
	if uint32(j) < 4 {
		f = s
		i = t
		r = j
		goto a
	}
	k = s
	L = t
	N = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+4)))
	P = -862048943
	Q = 15
	R = 1520566272
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	T = int32(uint32(S*P)>>(uint(Q)%32)) | S*R ^ L
	U = 461845907
	V = 21
	W = 967612416
	X = int32(uint32(O*P)>>(uint(Q)%32)) | O*R ^ (int32(uint32(T*U)>>(uint(V)%32)) | T*W)
	Y = int32(uint32(X*U)>>(uint(V)%32)) | X*W
	Z = 8
	aa = k + Z
	u = N - Z
	if 3 < uint32(u) {
		k = aa
		L = Y
		N = u
		goto n
	}
	f = aa
	i = Y
	r = u
a:
	aG = 0
	switch r - 1 {
	case 0:
		aI = aG
		goto d
	case 1:
		aH = aG
		goto e
	case 2:
		goto o
	default:
		aK = i
	}
p:
	aL = l1 ^ aK
	aM = 16
	aN = (int32(uint32(aL)>>(uint(aM)%32)) ^ aL) * -2048144789
	aO = (int32(uint32(aN)>>13) ^ aN) * -1028477387
	m.StepsLeft = b
	return int32(uint32(aO)>>(uint(aM)%32)) ^ aO
f:
	aK = (aJ ^ F - base.I32_rotl(F, int32(7))) * 461845907
	goto p
j:
	f = l0
	i = l2
	r = l1
	goto a
c:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ad = 3
	g = c << (uint(ad) % 32)
	v = (ac | aR) << (uint(g) % 32)
	ae = 4
	w = ae - c
	l = w << (uint(ad) % 32)
	n = l0 + w
	o = l1 - w
	if uint32(o) < uint32(ae) {
		e = n
		q = l2
		d = o
		D = v
		goto g
	}
	af = l1 + c
	if af&4 == 0 {
		goto q
	}
	x = n
	y = l2
	z = o
	A = v
r:
	if af&-4 == 8 {
		e = x
		q = y
		d = z
		D = A
		goto g
	}
	p = x
	ak = y
	al = z
	am = A
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = int32(int64(B<<(uint(l)%32)) | int64(int32(uint32(an)>>(uint(g)%32))))
	ap = -862048943
	aq = 15
	ar = 1520566272
	as = int32(int64(int32(uint32(am)>>(uint(g)%32))) | int64(an<<(uint(l)%32)))
	at = int32(uint32(as*ap)>>(uint(aq)%32)) | as*ar ^ ak
	au = 461845907
	av = 21
	aw = 967612416
	ax = int32(uint32(ao*ap)>>(uint(aq)%32)) | ao*ar ^ (int32(uint32(at*au)>>(uint(av)%32)) | at*aw)
	ay = int32(uint32(ax*au)>>(uint(av)%32)) | ax*aw
	az = 8
	aA = p + az
	C = al - az
	if 3 < uint32(C) {
		p = aA
		ak = ay
		al = C
		am = B
		goto s
	}
	e = aA
	q = ay
	d = C
	D = B
g:
	aB = 0
	aS = base.B2i32(uint32(d) < uint32(c))
	if uint32(d) < uint32(c) {
		goto t
	}
	h = c
u:
	switch h - 1 {
	case 0:
		aD = aB
		goto h
	case 1:
		aC = aB
		goto i
	case 2:
		goto v
	default:
		aE = h
	}
w:
	E = int32(int64(aE<<(uint(l)%32)) | int64(int32(uint32(D)>>(uint(g)%32))))
	if uint32(d) < uint32(c) {
		aJ = q
		F = E
		goto f
	}
	aF = E*1520566272 | int32(uint32(E*-862048943)>>15) ^ q
	f = e + h
	i = int32(uint32(aF*461845907)>>21) | aF*967612416
	r = d - h
	goto a
b:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	ac = aQ<<8 | ab
	goto c
k:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	ab = aP << 16
	goto b
l:
	s = l0
	t = l2
	K = l1
	goto m
q:
	ag = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = int32(int64(int32(uint32(v)>>(uint(g)%32))) | int64(ag<<(uint(l)%32)))
	ai = int32(uint32(ah*-862048943)>>15) | ah*1520566272 ^ l2
	aj = 4
	x = n + aj
	y = int32(uint32(ai*461845907)>>21) | ai*967612416
	z = o - aj
	A = ag
	goto r
t:
	h = d
	goto u
h:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = aD | aV
	goto w
i:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	aD = aU<<8 | aC
	goto h
v:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aC = aT << 16
	goto i
d:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	aJ = i
	F = aI | aY
	goto f
e:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	aI = aX<<8 | aH
	goto d
o:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	aH = aW << 16
	goto e
}
func Fn9378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, a1, a2, a3, a4, a5, f, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, b, k, G, e, aj, ak, H, I, J, K, bg, bh, bi, bj, bk int32
	var bl, bm, L, bn, N, al, am, d, l, q, r, bo, an, O, P, ao int32
	var bp, Q, ap, bq, br, aq, R, bs, bt, ar, bu, S, as, at, n, T int32
	var U, bv, au, s, o, bw, bx, by, bz, bA, t, bB, bC, bD, bE, j int32
	var av, aw, u, bF, bG, bH, bI, bJ, bK, bL, v, bM, bN, ax, bO, V int32
	var h, ay, bP, az, W, w, bQ, X, bR, aA, bS, bT, x, bU, bV, aB int32
	var bW, Y, bX, aC, aD, bY, bZ, b0, Z, aa, ab, b1, b2, b3, b4, b5 int32
	var b6, y, b7, b8, b9, aE, ca, p, cb, ac, cc, z, A, B, ad, cd int32
	var ce, ae, af, ag, cf, aF, aG, C, D, cg, aH, ch, ci, aI, cj, aJ int32
	var ah, ck, aK, aL, cl, cm, ai, cn, aM, aN, co, cp, cq, aO, cr, aP int32
	var aQ, E, F, cs, aR, aS, aT, aU, aV, aW, aX, ct, cu, cv, cw, cx int32
	var cy, g, cz, cA, cB int32
	var aY, aZ, a0 int64
	i = 0
	a1 = m.G1
	if a1 == 2 {
		goto n
	}
	b = l0
	k = l1
	G = l2
	e = l3
	aj = i
	ak = i
	H = i
	I = i
	J = i
	K = i
o:
	bg = m.G1
	if bg == 2 {
		goto p
	}
	L = i
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	d = k
	l = G
	q = aj
	r = ak
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	n = q
	T = r
	U = I
u:
	bv = m.G1
	au = 0
	if base.B2i32(bv == au)|base.B2i32(L == au) != 0 {
		goto v
	}
	p = U
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	A = n
	B = T
	ad = H
y:
	cd = m.G1
	if cd == 0 {
		goto z
	}
	ae = ad
	af = J
	ag = K
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	C = B
	D = ae
C:
	cg = m.G1
	if D != 0 {
		goto D
	}
	aH = 1
E:
	if aH != 0 {
		goto F
	}
	ah = C
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	aM = D
I:
	aN = aM
J:
	co = m.G1
	if co == 0 {
		goto K
	}
d:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	aP = d
	aQ = A
M:
	E = aP
	F = aQ
a:
	cs = m.G1
	if cs == 0 {
		goto N
	}
O:
	m.StepsLeft = c
	return
n:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 40
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	be = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = a6
	k = bf
	G = a7
	e = a8
	aj = a9
	ak = ba
	H = bb
	I = bc
	J = bd
	K = be
	goto o
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aX
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aW
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 40
	m.StepsLeft = c
	return
p:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = bm
	goto q
r:
	N = k + G
	if k < N {
		goto P
	}
	al = N
Q:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	d = al
	l = N
	q = am
	r = base.B2i32(am&8192 == 0)
	goto s
P:
	al = k
	goto Q
t:
	if r != 0 {
		as = r
		at = I
		goto f
	}
	an = l + e
	O = 0
	P = base.B2i32(b&3 == O) & base.B2i32(b != O)
	if P == O {
		goto g
	}
	if q&31 != 26 {
		goto g
	}
	if q&131072 != 0 {
		goto R
	}
	ao = 1610612736
S:
	Q = ao
T:
	ap = 66584576
	if Q&ap != ap {
		goto U
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+16))))
	aq = br
V:
	if aq-16 < an {
		as = an
		at = P
		goto f
	}
	R = b + 16
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if P != 0 {
		goto W
	}
X:
	if d == 0 {
		goto h
	}
	if d == 0 {
		goto h
	}
	base.MemoryCopy(m, R, bs, d)
h:
	ar = d + R
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bu)
	S = 12
	if e < 2 {
		E = d
		F = S
		goto a
	}
	if e == 0 {
		E = d
		F = S
		goto a
	}
	base.MemoryFill(m, ar, int32(0), e)
	E = d
	F = S
	goto a
f:
	n = b + 16
	T = as
	U = at
	goto u
g:
	bp = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Q = bp
	goto T
R:
	ao = 1879048193
	goto S
U:
	aq = int32(uint32(Q)>>17)&508 + 12
	goto V
W:
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt & -1073754113
	goto X
v:
	s = 1
	o = 0
	bw = m.G1
	if bw == 2 {
		goto Y
	}
	j = l
	av = o
	aw = o
	u = o
Z:
	bF = m.G1
	if bF == 2 {
		goto aa
	}
	v = o
ab:
	bM = m.G1
	if bM == 0 {
		goto ac
	}
	V = av
	h = aw
	ay = o
	aZ = 0
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	X = u
af:
	bR = m.G1
	aA = 0
	if base.B2i32(bR == aA)|base.B2i32(v == aA) != 0 {
		goto ag
	}
ah:
	bT = m.G1
	if bT == 0 {
		goto ai
	}
	x = X
aj:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(v == 1) != 0 {
		goto ak
	}
	Y = j
al:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	aC = Y
	aD = x
an:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(v == 2) != 0 {
		goto ao
	}
ap:
	b0 = m.G1
	if b0 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ca = m.G1
	if ca == 1 {
		aR = n
		aS = T
		aT = H
		aU = U
		aV = J
		aW = K
		aX = 0
		goto e
	}
	p = aE
	goto w
Y:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = bB
	av = bE
	aw = bC
	u = bD
	goto Z
b:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ab
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(y))) = Z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = V
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	aE = 0
	goto i
aa:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	v = bL
	goto ab
ac:
	bN = m.G0
	ax = bN - 32
	m.G0 = ax
	aY = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(s)
	bO = *(*int32)(unsafe.Add(a, _consts[21]))
	V = bO
	h = ax
	ay = base.I32_wrap_i64(int64(uint64(aY) >> 32))
	aZ = aY
	goto ad
ae:
	if ay != 0 {
		w = u
		goto j
	}
	a0 = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(e)
	if base.I32_wrap_i64(int64(uint64(a0)>>32)) != 0 {
		w = u
		goto j
	}
	az = base.I32_wrap_i64(aZ)
	W = az + base.I32_wrap_i64(a0)
	if uint32(az) <= uint32(W) {
		x = W
		goto aj
	}
	w = W
j:
	m.StepsLeft = c - 1
	bQ = Fn5505(m)
	a = m.M
	c = m.StepsLeft
	if bQ != 0 {
		aC = j
		aD = w
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	X = w
	goto af
ag:
	m.StepsLeft = c - 1
	Fn5506(m, V, 16891817, h)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		Z = j
		aa = X
		ab = 0
		goto b
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = c - 1
	bV = Fn5695(m, x)
	a = m.M
	c = m.StepsLeft
	aB = 1
	bW = m.G1
	if bW == aB {
		Z = j
		aa = x
		ab = aB
		goto b
	}
	Y = bV
	goto al
am:
	m.G0 = h + 32
	aE = Y
	goto i
ao:
	m.StepsLeft = c - 1
	Fn5507(m)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Z = aC
		aa = aD
		ab = 2
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if ac&8192 != 0 {
		goto ar
	}
	z = n
as:
	if d == 0 {
		goto c
	}
	if z == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, p, z, d)
c:
	A = z
	B = ac
	ad = base.B2i32(ac&1073754112 != 8192)
	goto y
ar:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	z = cc
	goto as
z:
	if ad != 0 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ae = 1
	af = ce
	ag = base.B2i32(uint32(B&532676608) < 12582912)
	goto A
B:
	if ag != 0 {
		aN = ae
		goto J
	}
	aF = 127
	aG = int32(uint32(B)>>22) & aF
	C = aG
	D = base.B2i32(aG != aF)
	goto C
D:
	aH = cg
	goto E
F:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(L == 1) != 0 {
		goto at
	}
	aJ = C
au:
	ah = aJ
	goto G
at:
	m.StepsLeft = c - 1
	ci = Fn4484(m, b)
	a = m.M
	c = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		aR = A
		aS = C
		aT = D
		aU = p
		aV = af
		aW = ag
		aX = aI
		goto e
	}
	aJ = ci
	goto au
H:
	aK = 0
	if ah < aK {
		ai = aK
		goto k
	}
	aL = ah & 16777215
	cl = *(*int32)(unsafe.Add(a, _consts[89]))
	if cl <= aL {
		ai = 0
		goto k
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[90])))
	ai = cm
k:
	cn = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	aM = cn
	goto I
K:
	m.StepsLeft = c - 1
	Fn5720(m, A, aN+af)
	a = m.M
	c = m.StepsLeft
	goto d
L:
	if b == 0 {
		goto l
	}
	if b&3 != 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cq&-1074147329 | 8192
l:
	aO = d + p
	cr = 0
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(cr)
	if e < 2 {
		goto m
	}
	if e == 0 {
		goto m
	}
	base.MemoryFill(m, aO, int32(0), e)
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+16))) = p
	aP = l
	aQ = 20
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(b+F))) = E
	goto O
}
func Fn9485(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aP, aQ, aR, aS, aT, t, aU, aV, aW, aX, g, h, Z, aa, aY int32
	var aZ, a0, a1, a2, a3, a4, n, a5, a6, ab, ac, Q, o, a7, ad, R int32
	var a8, ae, a9, ba, u, bb, af, bc, bd, be, bf, bg, ag, bh, bi, i int32
	var v, bj, bk, bl, bm, bn, bo, bp, p, bq, S, br, bs, ah, ai, aj int32
	var T, bt, ak, bu, bv, bw, al, bx, by, bz, bA, bB, bC, bD, w, bE int32
	var bF, bG, bH, bI, bJ, am, bK, bL, bM, an, bN, bO, bP, bQ, x, y int32
	var bR, ao, ap, z, A, bS, aq, bT, bU, bV, ar, k, bW, as, at, bX int32
	var bY, q, bZ, au, av, B, U, b0, b1, V, aw, b2, ax, ay, C, az int32
	var aA, aB, b3, b4, b5, aC, r, b6, aD, aE, b7, b8, D, aF, b9, c int32
	var d, ca, aG, cb, j, aH, l, cc, W, E, cd, ce, cf, F, aI, G int32
	var cg, aJ, X, Y, ch, ci, cj, aK, aL, ck, cl, aM, H, s, cm, I int32
	var J, cn, co, aN, aO, e, f, cp, K, L, N, cq, cr, cs, ct, cu int32
	var cv, O, cw, cx, cy int32
	_ = bw
	P = 0
	aP = m.G1
	if aP == 2 {
		goto n
	}
	g = l0
	h = l1
	Z = P
	aa = P
o:
	aY = m.G1
	if aY == 2 {
		goto p
	}
	n = P
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	Q = Z
	o = aa
s:
	a7 = m.G1
	if o != 0 {
		goto t
	}
	ad = 1
u:
	R = 0
	a8 = m.G1
	if base.B2i32(a8 == R)|base.B2i32(n == R) != 0 {
		goto v
	}
	ae = R
w:
	if ae != 0 {
		goto x
	}
	u = Q
y:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
A:
	bO = m.G1
	if bO == 0 {
		goto B
	}
	x = u
	y = o
C:
	bR = m.G1
	if bR == 0 {
		goto D
	}
	z = x
	A = y
E:
	bS = m.G1
	if A != 0 {
		goto F
	}
	aq = 1
G:
	if aq != 0 {
		goto H
	}
	k = z
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	B = k
	U = A
K:
	b0 = m.G1
	b1 = m.G1
	if b1 != 0 {
		goto L
	}
	V = B & 3145728
	if V != 2097152 {
		goto M
	}
	ax = 127
	ay = int32(uint32(B)>>22) & ax
	C = ay
	az = V
	aA = base.B2i32(ay != ax)
N:
	if aA != 0 {
		goto O
	}
	aB = 1
P:
	if aB != 0 {
		goto Q
	}
	r = C
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	aK = h
	aL = r
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	aM = aL
V:
	H = aK
	s = aM
d:
	cm = m.G1
	if cm == 0 {
		goto W
	}
	I = H
	J = s
e:
	cn = m.G1
	if cn == 0 {
		goto X
	}
	aN = I
	aO = J
Y:
	e = aN
	f = aO
a:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
g:
	m.StepsLeft = b
	return
n:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	aV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g = aU
	h = aV
	Z = aX
	aa = aW
	goto o
b:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = N
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = K
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	m.StepsLeft = b
	return
p:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto q
r:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = 127
	ac = int32(uint32(a6)>>22) & ab
	Q = ac
	o = base.B2i32(ac != ab)
	goto s
t:
	ad = a7
	goto u
v:
	ae = ad
	goto w
x:
	m.StepsLeft = b - 1
	a9 = Fn4484(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		K = Q
		L = o
		N = 0
		goto b
	}
	u = a9
	goto y
z:
	af = 0
	bc = m.G1
	if bc == 2 {
		goto aa
	}
	i = g
	v = u
ab:
	bj = m.G1
	if bj == 2 {
		goto ac
	}
	p = af
ad:
	bq = m.G1
	if bq != 0 {
		goto ae
	}
	S = base.B2i32(i == 0)
af:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto ag
	}
	if S != 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if ah&2048 != 0 {
		goto f
	}
	ai = base.B2i32(ah&16415 != 16389)
ah:
	if ai != 0 {
		goto ai
	}
	aj = 1
aj:
	T = 0
	bt = m.G1
	if base.B2i32(bt == T)|base.B2i32(p == T) != 0 {
		goto ak
	}
	ak = T
al:
	if ak != 0 {
		goto am
	}
an:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(p == 1) != 0 {
		goto ao
	}
ap:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 2) != 0 {
		goto aq
	}
ar:
	bA = m.G1
	if bA == 0 {
		goto h
	}
f:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(p == 3) != 0 {
		goto as
	}
at:
	bD = m.G1
	if bD == 0 {
		goto au
	}
h:
	an = 1
	bN = m.G1
	if bN == an {
		K = u
		L = o
		N = an
		goto b
	}
	goto A
aa:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	i = bh
	v = bi
	goto ab
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = w
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(am))) = i
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = v
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	goto h
ac:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	p = bp
	goto ad
ae:
	S = af
	goto af
ag:
	ai = S
	goto ah
ai:
	aj = br
	goto aj
ak:
	ak = aj
	goto al
am:
	m.StepsLeft = b - 1
	Fn9432(m, i)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		w = 0
		goto c
	}
	goto an
ao:
	m.StepsLeft = b - 1
	bw = Fn4508(m, v)
	a = m.M
	b = m.StepsLeft
	al = 1
	bx = m.G1
	if bx == al {
		w = al
		goto c
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4515(m, i, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		w = 2
		goto c
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5100(m, i)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		w = 3
		goto c
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g+12)))
	x = bP
	y = bQ
	goto C
D:
	if y != 0 {
		B = x
		U = y
		goto K
	}
	ao = 127
	ap = int32(uint32(x)>>22) & ao
	z = ap
	A = base.B2i32(ap != ao)
	goto E
F:
	aq = bS
	goto G
H:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 2) != 0 {
		goto av
	}
	ar = z
aw:
	k = ar
	goto I
av:
	m.StepsLeft = b - 1
	bU = Fn4484(m, h)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		K = z
		L = A
		N = 2
		goto b
	}
	ar = bU
	goto aw
J:
	as = 0
	if k < as {
		q = as
		goto i
	}
	at = k & 16777215
	bX = *(*int32)(unsafe.Add(a, _consts[89]))
	if bX <= at {
		q = 0
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at<<4)+uint32(_consts[90])))
	q = bY
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ != 1 {
		I = q
		J = k
		goto e
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q+71))))
	av = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		aK = av
		aL = k
		goto T
	}
	I = av
	J = k
	goto e
L:
	C = B
	az = U
	aA = U
	goto N
M:
	aw = 1048576
	if V != aw {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	e = aw
	f = b2
	goto a
O:
	aB = b0
	goto P
Q:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(n == 3) != 0 {
		goto ax
	}
	aC = C
ay:
	r = aC
	goto R
ax:
	m.StepsLeft = b - 1
	b4 = Fn4484(m, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		K = C
		L = az
		N = 3
		goto b
	}
	aC = b4
	goto ay
S:
	aD = 0
	if r < aD {
		D = aD
		goto j
	}
	aE = r & 16777215
	b7 = *(*int32)(unsafe.Add(a, _consts[89]))
	if b7 <= aE {
		D = 0
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[90])))
	D = b8
j:
	aF = *(*int32)(unsafe.Add(a, uint32(D+12)))
	b9 = base.B2i32(aF != 1)
	if aF != 1 {
		I = b9
		J = r
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	d = 2097152
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(D+71))))
	if ca&1 != 0 {
		e = d
		f = c
		goto a
	}
	aG = g + 16
	if c&8192 != 0 {
		goto az
	}
	j = aG
aA:
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	l = aH + j
	if uint32(j) < uint32(l) {
		goto aB
	}
aC:
	if aH < 4 {
		Y = j
		goto k
	}
	W = j & 3
	if W != 0 {
		goto aD
	}
	F = j
aE:
	aI = l - 3
	if uint32(aI) <= uint32(F) {
		Y = F
		goto k
	}
	G = F
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	aJ = cg & -2139062144
	if aJ != 0 {
		goto aG
	}
	X = G + 4
	if uint32(X) < uint32(aI) {
		G = X
		goto aF
	}
	Y = X
k:
	switch l - Y - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto aH
	default:
		H = d
		s = c
		goto d
	}
az:
	cb = *(*int32)(unsafe.Add(a, uint32(aG)))
	j = cb
	goto aA
aB:
	cc = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if cc < 0 {
		e = d
		f = c
		goto a
	}
	goto aC
aD:
	E = j - W + 4
	switch W - 2 {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	cd = int32(*(*int8)(unsafe.Add(a, uint32(E-3))))
	if cd < 0 {
		e = d
		f = c
		goto a
	}
aI:
	ce = int32(*(*int8)(unsafe.Add(a, uint32(E-2))))
	if ce < 0 {
		e = d
		f = c
		goto a
	}
aJ:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(E-1))))
	if cf < 0 {
		e = d
		f = c
		goto a
	}
	F = E
	goto aE
aG:
	if int32(uint32(base.I32_ctz(aJ))>>3)+G == 0 {
		H = d
		s = c
		goto d
	}
	e = d
	f = c
	goto a
l:
	cj = int32(*(*int8)(unsafe.Add(a, uint32(l-1))))
	if 0 <= cj {
		H = d
		s = c
		goto d
	}
	e = d
	f = c
	goto a
m:
	ci = int32(*(*int8)(unsafe.Add(a, uint32(l-2))))
	if ci < 0 {
		e = d
		f = c
		goto a
	}
	goto l
aH:
	ch = int32(*(*int8)(unsafe.Add(a, uint32(l-3))))
	if ch < 0 {
		e = d
		f = c
		goto a
	}
	goto m
U:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = cl
	goto V
W:
	e = 1048576
	f = s
	goto a
X:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = 2097152
	aO = co
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(g))) = f&-3145729 | e
	goto g
}
func Fn9524(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bN, bO, bP, bQ, bR, o, bS, bT, bU, bV, bW, bX, c, p, P int32
	var Q, R, S, bY, bZ, b0, b1, b2, b3, b4, d, b5, am, aM, aN, b6 int32
	var aO, y, b7, b8, b9, ca, cb, T, cc, cd, ce, cf, U, an, aP, aQ int32
	var cg, ch, ci, cj, ck, cl, cm, aR, cn, co, cp, ao, ap, cq, aS, cr int32
	var cs, aT, ct, cu, cv, cw, cx, cy, cz, V, cA, cB, cC, aU, cD, aq int32
	var cE, aV, cF, cG, cH, W, X, cI, cJ, aW, cK, ar, cL, Y, Z, aX int32
	var z, cM, q, aY, aZ, A, cN, cO, cP, cQ, a0, cR, cS, cT, cU, as int32
	var aa, a1, a2, a3, a4, a5, at, a6, au, av, aw, cV, ax, a7, a8, cW int32
	var a9, ba, bb, ay, bc, bd, be, bf, B, r, az, ab, aA, aB, cX, C int32
	var cY, cZ, c0, c1, c2, D, c3, c4, c5, c6, c7, ac, bg, bh, bi, bj int32
	var c8, c9, da, db, dc, dd, de, ad, df, dg, bk, bl, bm, aC, dh, di int32
	var E, F, G, ae, dj, bn, af, dk, bo, dl, dm, H, dn, bp, s, bq int32
	var do, br, ag, dp, dq, bs, dr, t, ds, aD, dt, ah, du, dv, aE, dw int32
	var dx, bt, dy, aF, aG, aH, aI, dz, dA, dB, dC, dD, dE, I, dF, dG int32
	var dH, bu, dI, e, dJ, bv, dK, bw, bx, ai, J, K, dL, by, dM, dN int32
	var dO, bz, aj, dP, dQ, dR, bA, L, u, bB, bC, bD, dS, bE, dT, bF int32
	var bG, ak, v, N, dU, bH, dV, dW, dX, bI, f, dY, dZ, d0, O, d1 int32
	var al, d2, bJ, bK, aJ, d3, d4, d5, bL, aK, aL, d6, bM, d7, g, h int32
	var i, j, k, l, n, d8, d9, ea, eb, ec, ed, w, ee, ef, eg int32
	x = 0
	bN = m.G1
	if bN == 2 {
		goto f
	}
	c = l0
	p = l1
	P = x
	Q = x
	R = x
	S = x
g:
	bY = m.G1
	if bY == 2 {
		goto h
	}
	d = x
i:
	b5 = m.G1
	if b5 == 0 {
		goto j
	}
k:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(d == aO) != 0 {
		goto l
	}
	aq = c
m:
	cE = m.G1
	if cE == 0 {
		goto n
	}
	aV = aq
o:
	cF = m.G1
	if cF == 0 {
		goto p
	}
	W = aV
	X = p
q:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 1) != 0 {
		goto r
	}
	ar = W
s:
	cL = m.G1
	if cL == 0 {
		goto t
	}
	Y = ar
	Z = X
	aX = P
	z = S
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	a2 = aX
	a3 = Q
	a4 = R
w:
	a5 = Y
	at = Z
	a6 = a2
	au = a3
	av = a4
	aw = z
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	bc = a6
	bd = au
	be = av
	bf = aw
z:
	B = a5
	r = at
	az = bc
	ab = bd
	aA = be
	aB = bf
A:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	e = aB
C:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	ai = az
	J = ab
	K = aA
E:
	dL = m.G1
	if K != 0 {
		goto F
	}
	by = 1
G:
	if by != 0 {
		goto H
	}
	aj = ai
I:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	bA = aj
K:
	L = B
	u = r
	bB = bA
	bC = J
	bD = K
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if dS == 0 {
		goto M
	}
	ak = bB
	v = bC
	N = bD
N:
	dU = m.G1
	if N != 0 {
		goto O
	}
	bH = 1
P:
	if bH != 0 {
		goto Q
	}
	f = ak
R:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	O = v
T:
	d1 = m.G1
	if d1 != 0 {
		goto U
	}
	al = base.B2i32(f == 2)
V:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	aJ = al
X:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
	bL = f
Z:
	aK = bL
	aL = aJ
c:
	d6 = m.G1
	if d6 == 0 {
		goto aa
	}
ab:
	d7 = m.G1
	if d7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = bS
	p = bX
	P = bT
	Q = bU
	R = bV
	S = bW
	goto g
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = n
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 24
	m.StepsLeft = b
	return 0
h:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	d = b4
	goto i
j:
	switch c {
	case 0:
		goto k
	case 1:
		aV = c
		goto o
	default:
	}
	am = 3
	aM = c & am
	aN = base.B2i32(uint32(am) <= uint32(c-1))
	if uint32(am) <= uint32(c-1) {
		Y = c
		Z = p
		aX = aN
		z = aM
		goto u
	}
	a5 = c
	at = p
	a6 = aN
	au = 1
	av = 0
	aw = aM
	goto x
l:
	y = 0
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	U = y
	an = y
	aP = y
	aQ = y
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aR = y
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	ao = aP
	ap = aQ
ai:
	cq = m.G1
	aS = 0
	if base.B2i32(cq == aS)|base.B2i32(aR == aS) != 0 {
		goto aj
	}
	aT = U
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		g = c
		h = p
		i = P
		j = Q
		k = R
		l = S
		n = 0
		goto a
	}
	aq = aU
	goto m
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = cc
	an = cd
	aP = cf
	aQ = ce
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
	V = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ao
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aU = 0
	goto d
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aR = cm
	goto ag
ah:
	co = *(*int32)(unsafe.Add(a, _consts[40]))
	m.StepsLeft = b - 1
	cp = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	ao = co
	ap = cp
	goto ai
aj:
	m.StepsLeft = b - 1
	cr = Fn9388(m, ao, U, an, ap)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto am
	}
	aT = cr
	goto ak
al:
	aU = aT
	goto d
n:
	m.StepsLeft = b
	return aq
p:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	cH = *(*int32)(unsafe.Add(a, _consts[40]))
	W = cH
	X = cG
	goto q
r:
	m.StepsLeft = b - 1
	cJ = Fn9425(m, W, X)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cK = m.G1
	if cK == aW {
		g = W
		h = X
		i = P
		j = Q
		k = R
		l = S
		n = aW
		goto a
	}
	ar = cJ
	goto s
t:
	m.StepsLeft = b
	return ar
v:
	q = Z
	aY = 1
	aZ = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 12
	cN = *(*int32)(unsafe.Add(a, uint32(q+A)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+A)))
	cP = *(*int32)(unsafe.Add(a, uint32(q+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+A)))
	a0 = 4
	cR = *(*int32)(unsafe.Add(a, uint32(q+a0)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+A)))
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+A)))
	as = cO + (cQ + (cS + (cU + aY)))
	aa = aZ + a0
	if Y&-4 != aa {
		q = q + 16
		aY = as
		aZ = aa
		goto an
	}
	a1 = base.B2i32(z == 0)
	if z == 0 {
		B = Y
		r = Z
		az = a1
		ab = as
		aA = aa
		aB = z
		goto A
	}
	a2 = a1
	a3 = as
	a4 = aa
	goto w
y:
	ax = av<<2 + at
	a7 = au
	a8 = aw
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	a9 = *(*int32)(unsafe.Add(a, uint32(cW+12)))
	ba = a7 + a9
	bb = ax + 4
	ay = a8 - 1
	if ay != 0 {
		ax = bb
		a7 = ba
		a8 = ay
		goto ao
	}
	bc = bb
	bd = ba
	be = a9
	bf = ay
	goto z
B:
	C = 0
	cY = m.G1
	if cY == 2 {
		goto ap
	}
	ac = ab
	bg = C
	bh = C
	bi = C
	bj = C
aq:
	c8 = m.G1
	if c8 == 2 {
		goto ar
	}
	ad = C
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	E = bg
	F = bh
	G = bi
	ae = bj
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	af = ac
aw:
	dk = m.G1
	bo = 0
	if base.B2i32(dk == bo)|base.B2i32(ad == bo) != 0 {
		goto ax
	}
	H = E
ay:
	dn = m.G1
	if dn == 0 {
		goto az
	}
	s = af
	bq = H
aA:
	do = m.G1
	if do == 0 {
		goto aB
	}
	ag = bq
aC:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ad == 1) != 0 {
		goto aD
	}
	t = ag
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	aD = F
aG:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(ad == 2) != 0 {
		goto aH
	}
	aE = s
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
aK:
	bt = t
aL:
	dy = m.G1
	if dy == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dI = m.G1
	if dI == 1 {
		g = B
		h = r
		i = az
		j = ab
		k = aA
		l = aB
		n = 2
		goto a
	}
	e = bu
	goto C
ap:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 20
	c2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(D)))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ac = c3
	bg = c7
	bh = c4
	bi = c5
	bj = c6
	goto aq
b:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aI
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aF
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ae
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 20
	bu = 0
	goto e
ar:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ad = de
	goto as
at:
	dg = m.G0
	bk = dg - 16
	m.G0 = bk
	bl = ac + 17
	bm = 24
	if uint32(bm) < uint32(bl) {
		goto aN
	}
	aC = bm
aO:
	m.StepsLeft = b - 1
	dh = Fn5675(m, aC)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, _consts[40]))
	E = base.B2i32(dh == 0)
	F = aC
	G = bk
	ae = di
	goto au
aN:
	aC = bl
	goto aO
av:
	if E != 0 {
		s = ac
		bq = E
		goto aA
	}
	m.StepsLeft = b - 1
	bn = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bn
	af = bn
	goto aw
ax:
	m.StepsLeft = b - 1
	dl = Fn5521(m, af, ae, 5, F)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aF = af
		aG = E
		aH = F
		aI = 0
		goto b
	}
	H = dl
	goto ay
az:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(H+16))) = uint8(bp)
	*(*int32)(unsafe.Add(a, uint32(H+12))) = bp
	bt = H
	goto aL
aB:
	m.StepsLeft = b - 1
	br = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = br
	ag = br
	goto aC
aD:
	m.StepsLeft = b - 1
	dq = Fn5521(m, ag, ae, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dr = m.G1
	if dr == bs {
		aF = s
		aG = ag
		aH = F
		aI = bs
		goto b
	}
	t = dq
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(t+20))) = s
	*(*int64)(unsafe.Add(a, uint32(t+12))) = 0
	aD = t + 16
	goto aG
aH:
	ah = 1
	m.StepsLeft = b - 1
	du = Fn5723(m, ah, s, ah, ah)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == ah {
		aF = s
		aG = t
		aH = aD
		aI = 2
		goto b
	}
	aE = du
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	dx = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(dx)
	goto aK
aM:
	m.G0 = G + 16
	bu = bt
	goto e
D:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = 127
	bx = int32(uint32(dK)>>22) & bw
	ai = bx
	J = bv
	K = base.B2i32(bx != bw)
	goto E
F:
	by = dL
	goto G
H:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 3) != 0 {
		goto aP
	}
	bz = ai
aQ:
	aj = bz
	goto I
aP:
	m.StepsLeft = b - 1
	dN = Fn4484(m, J)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		g = B
		h = r
		i = ai
		j = J
		k = K
		l = e
		n = 3
		goto a
	}
	bz = dN
	goto aQ
J:
	m.StepsLeft = b - 1
	dQ = Fn4516(m, e, aj)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = B
		h = r
		i = aj
		j = J
		k = K
		l = e
		n = 4
		goto a
	}
	bA = dQ
	goto K
M:
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	dT = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = 127
	bG = int32(uint32(dT)>>22) & bF
	ak = bG
	v = bE
	N = base.B2i32(bG != bF)
	goto N
O:
	bH = dU
	goto P
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 5) != 0 {
		goto aR
	}
	bI = ak
aS:
	f = bI
	goto R
aR:
	m.StepsLeft = b - 1
	dW = Fn4484(m, v)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		g = L
		h = u
		i = ak
		j = v
		k = N
		l = e
		n = 5
		goto a
	}
	bI = dW
	goto aS
S:
	m.StepsLeft = b - 1
	dZ = Fn9521(m, e, v)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = L
		h = u
		i = f
		j = v
		k = N
		l = e
		n = 6
		goto a
	}
	O = dZ
	goto T
U:
	al = N
	goto V
W:
	if al != 0 {
		aK = f
		aL = al
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = base.B2i32(bJ&532676608 != 8388608)
	if bJ&532676608 != 8388608 {
		aK = f
		aL = bK
		goto c
	}
	aJ = bK
	goto X
Y:
	m.StepsLeft = b - 1
	d4 = Fn4516(m, O, f)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = L
		h = u
		i = f
		j = O
		k = aJ
		l = e
		n = 7
		goto a
	}
	bL = d4
	goto Z
aa:
	bM = L - 1
	if bM != 0 {
		L = bM
		u = u + 4
		bB = aK
		bC = O
		bD = aL
		goto L
	}
	goto ab
ac:
	m.StepsLeft = b
	return O
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ba, bb, bc, bd, be, t, bf, bg, bh, bi, bj, bk, x, R, q int32
	var ai, aI, g, bl, bm, bn, bo, bp, bq, br, f, bs, bt, aJ, r, bu int32
	var aK, bv, bw, D, bx, S, by, aj, E, y, bz, bA, bB, T, U, bC int32
	var aL, bD, bE, V, ak, bF, c, d, al, bG, aM, h, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, u, bP, bQ, bR, bS, bT, bU, bV, aN, bW, aO, bX int32
	var am, bY, aP, aQ, bZ, b0, b1, b2, b3, b4, b5, aR, b6, b7, b8, b9 int32
	var ca, an, cb, F, cc, aS, cd, ce, cf, W, cg, ch, ci, G, cj, ck int32
	var cl, v, cm, cn, co, z, cp, aT, cq, cr, cs, aU, aV, X, ao, ap int32
	var aq, Y, ct, ar, as, Z, at, au, cu, H, cv, cw, cx, cy, cz, I int32
	var cA, cB, cC, cD, cE, s, aW, aX, aY, aZ, cF, cG, cH, cI, cJ, cK int32
	var cL, A, cM, cN, J, aa, B, av, aw, cO, a0, cP, cQ, a1, cR, cS int32
	var ab, cT, cU, a2, cV, ax, cW, ac, cX, cY, ad, cZ, c0, c1, K, c2 int32
	var c3, ae, c4, c5, c6, ay, az, c7, c8, aA, c9, da, db, L, N, O int32
	var dc, dd, de, df, dg, dh, P, di, dj, dk, dl, dm, a3, a4, af, aB int32
	var aC, dn, do, ag, ah, dp, dq, dr, a5, a6, aD, a7, a8, ds, dt, aE int32
	var du, dv, dw, i, j, k, l, n, o, dx, dy, dz, dA, dB, dC, w int32
	var dD, dE, dF int32
	var dG, e, dH, C, aF, aG, aH, a9, p int64
	Q = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	x = l0
	R = l1
	q = l2
	ai = Q
	aI = Q
	e = 0
	g = Q
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	f = Q
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	r = aI
l:
	bu = m.G1
	aK = 0
	if base.B2i32(bu == aK)|base.B2i32(f == aK) != 0 {
		goto m
	}
	D = R
n:
	bx = m.G1
	if bx != 0 {
		goto o
	}
	S = base.B2i32(D&1 == 0)
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	E = D
	y = S
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	T = x
	U = E
t:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	V = T
	ak = U
x:
	bF = m.G1
	if bF == 0 {
		goto y
	}
	c = V
	d = ak
	al = y
z:
	bG = m.G1
	if bG == 0 {
		goto A
	}
	h = q
B:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	F = al
D:
	cc = m.G1
	if F != 0 {
		goto E
	}
	aS = 1
F:
	if aS == 0 {
		a3 = c
		a4 = d
		af = h
		aB = F
		aH = e
		aC = g
		goto G
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	W = F
I:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	G = W
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
	v = g
M:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	z = G
O:
	cp = m.G1
	aT = 0
	if base.B2i32(cp == aT)&base.B2i32(aT < z) != 0 {
		a5 = c
		a6 = d
		aD = h
		a7 = z
		a9 = e
		a8 = v
		goto P
	}
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 7) != 0 {
		goto Q
	}
	C = e
R:
	cs = m.G1
	if cs != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	if uint64(C) <= 2147483647 {
		goto T
	}
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	aV = aU
U:
	X = c
	ao = h
	ap = z
	aF = C
	aq = v
	Y = aV
e:
	ct = m.G1
	if ct == 0 {
		goto V
	}
	ar = X
	as = Y
	Z = ao
	at = ap
	aG = aF
	au = aq
W:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
	a3 = ar
	a4 = as
	af = Z
	aB = at
	aH = aG
	aC = au
G:
	dn = m.G1
	if dn == 0 {
		goto aa
	}
	ag = a3
	ah = a4
ab:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	dr = m.G1
	if dr == 0 {
		goto ae
	}
	a5 = ag
	a6 = ah
	aD = af
	a7 = aB
	a9 = aH
	a8 = aC
P:
	ds = m.G1
	if ds == 0 {
		goto af
	}
	aE = a5
ag:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 10) != 0 {
		goto ah
	}
ai:
	dw = m.G1
	if dw == 0 {
		goto aj
	}
	m.StepsLeft = b
	return
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 32
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dG = *(*int64)(unsafe.Add(a, uint32(t)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = bf
	R = bk
	q = bg
	ai = bh
	aI = bi
	e = dG
	g = bj
	goto h
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = o
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 32
	m.StepsLeft = b
	return
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	f = br
	goto j
k:
	bt = m.G0
	aJ = bt - 48
	m.G0 = aJ
	r = aJ
	goto l
m:
	m.StepsLeft = b - 1
	bv = Fn7542(m, R)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		i = x
		j = R
		k = q
		l = ai
		p = e
		n = g
		o = 0
		goto a
	}
	D = bv
	goto n
o:
	S = ai
	goto p
q:
	if S != 0 {
		c = x
		d = D
		al = S
		goto z
	}
	aj = D >> 1
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aj
	E = aj
	y = base.B2i32(0 <= aj)
	goto r
s:
	if y != 0 {
		V = x
		ak = E
		goto x
	}
	bA = base.B2i32(q != 10)
	if q != 10 {
		ar = bA
		as = E
		Z = q
		at = y
		aG = e
		au = g
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = E
	bB = *(*int32)(unsafe.Add(a, _consts[91]))
	T = bB
	U = r + 32
	goto t
u:
	m.StepsLeft = b - 1
	Fn4959(m, T, 16860772, U)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		i = T
		j = U
		k = q
		l = y
		p = e
		n = g
		o = aL
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int64)(unsafe.Add(a, uint32(V))) = base.I64_extend_i32_u(ak)
	X = V
	ao = q
	ap = y
	aF = e
	aq = g
	Y = 1
	goto e
A:
	if q == 10 {
		goto ak
	}
	aM = 16885225
al:
	h = aM
	goto B
ak:
	aM = 16795626
	goto al
C:
	bI = m.G1
	if bI == 2 {
		goto am
	}
	u = d
an:
	bP = m.G1
	if bP == 2 {
		goto ao
	}
	aN = 0
ap:
	bW = m.G1
	if bW == 0 {
		goto aq
	}
	am = u
ar:
	bY = m.G1
	aP = 0
	if base.B2i32(bY == aP)|base.B2i32(aN == aP) != 0 {
		goto as
	}
at:
	b0 = m.G1
	if b0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cb = m.G1
	if cb == 1 {
		i = c
		j = d
		k = h
		l = al
		p = e
		n = g
		o = 2
		goto a
	}
	F = an
	goto D
am:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	u = bO
	goto an
av:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aQ
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aR
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = am
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aR
	an = 0
	goto c
ao:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aN = bV
	goto ap
aq:
	if u&1 != 0 {
		goto aw
	}
	if u == 0 {
		goto d
	}
	if u&2 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if aO&31 != 10 {
		goto d
	}
	an = base.B2i32(aO&8192 == 0)
	goto c
aw:
	an = int32(uint32(u) >> 31)
	goto c
d:
	bX = *(*int32)(unsafe.Add(a, _consts[81]))
	am = bX
	goto ar
as:
	aQ = 0
	m.StepsLeft = b - 1
	Fn4959(m, am, 16829728, aQ)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto av
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aS = cc
	goto F
H:
	m.StepsLeft = b - 1
	ce = Fn4140(m, -1)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		i = c
		j = d
		k = h
		l = F
		p = e
		n = g
		o = 3
		goto a
	}
	W = ce
	goto I
J:
	m.StepsLeft = b - 1
	ch = Fn7377(m, d, W)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = c
		j = d
		k = h
		l = W
		p = e
		n = g
		o = 4
		goto a
	}
	G = ch
	goto K
L:
	m.StepsLeft = b - 1
	ck = Fn4140(m, -1)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = c
		j = d
		k = h
		l = G
		p = e
		n = g
		o = 5
		goto a
	}
	v = ck
	goto M
N:
	m.StepsLeft = b - 1
	cn = Fn4112(m, G, d, v)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		i = c
		j = d
		k = h
		l = G
		p = e
		n = v
		o = 6
		goto a
	}
	z = cn
	goto O
Q:
	m.StepsLeft = b - 1
	dH = Fn7351(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = c
		j = d
		k = h
		l = z
		p = e
		n = v
		o = 7
		goto a
	}
	C = dH
	goto R
S:
	aV = d
	goto U
T:
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(C)
	X = c
	ao = h
	ap = z
	aF = C
	aq = v
	Y = 1
	goto e
V:
	*(*uint8)(unsafe.Add(a, uint32(X)+12)) = uint8(Y)
	m.G0 = r + 48
	m.StepsLeft = b
	return
X:
	H = 0
	cv = m.G1
	if cv == 2 {
		goto ax
	}
	s = Z
	aW = H
	aX = H
	aY = H
	aZ = H
ay:
	cF = m.G1
	if cF == 2 {
		goto az
	}
	A = H
aA:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
	aa = aW
	B = aX
	av = aY
	aw = aZ
aC:
	cO = m.G1
	a0 = 0
	if base.B2i32(cO == a0)|base.B2i32(A == a0) != 0 {
		goto aD
	}
	a1 = aa
aE:
	cR = m.G1
	if cR == 0 {
		goto aF
	}
	ab = a1
aG:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(A == 1) != 0 {
		goto aH
	}
	ax = ab
aI:
	cW = m.G1
	if cW != 0 {
		goto aJ
	}
	ac = base.B2i32(ax == 0)
aK:
	cX = m.G1
	if cX == 0 {
		goto aL
	}
	ad = ac
aM:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(A == 2) != 0 {
		goto aN
	}
	K = ad
aO:
	c2 = m.G1
	if c2 == 0 {
		goto aP
	}
	ae = s
aQ:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(A == 3) != 0 {
		goto aR
	}
aS:
	c6 = m.G1
	if c6 == 0 {
		goto aT
	}
	ay = ae
	az = K
f:
	c7 = m.G1
	if c7 == 0 {
		goto aU
	}
	aA = ay
aV:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(A == 4) != 0 {
		goto aW
	}
aX:
	db = m.G1
	if db == 0 {
		goto aY
	}
aZ:
	dl = m.G1
	if dl == 1 {
		i = ar
		j = as
		k = Z
		l = at
		p = aG
		n = au
		o = 8
		goto a
	}
	goto Y
ax:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	s = cA
	aW = cE
	aX = cB
	aY = cC
	aZ = cD
	goto ay
b:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = O
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aw
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	goto aZ
az:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	A = cL
	goto aA
aB:
	cN = m.G0
	J = cN - 16
	m.G0 = J
	aa = J + 12
	B = J
	av = J + 8
	aw = J + 4
	goto aC
aD:
	m.StepsLeft = b - 1
	cP = Fn8469(m, s, aa, av, aw)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		L = s
		N = aa
		O = 0
		goto b
	}
	a1 = cP
	goto aE
aF:
	cS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ab = cS
	goto aG
aH:
	m.StepsLeft = b - 1
	cU = Fn9764(m, ab)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cV = m.G1
	if cV == a2 {
		L = s
		N = ab
		O = a2
		goto b
	}
	ax = cU
	goto aI
aJ:
	ac = ax
	goto aK
aL:
	if ac != 0 {
		ay = s
		az = ac
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ad = cY
	goto aM
aN:
	m.StepsLeft = b - 1
	c0 = Fn9764(m, ad)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		L = s
		N = ad
		O = 2
		goto b
	}
	K = c0
	goto aO
aP:
	if K == 0 {
		ay = s
		az = K
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = s
	c3 = *(*int32)(unsafe.Add(a, _consts[91]))
	ae = c3
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16860801, B)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		L = ae
		N = K
		O = 3
		goto b
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	c8 = *(*int32)(unsafe.Add(a, _consts[91]))
	aA = c8
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4959(m, aA, 16860724, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		L = aA
		N = az
		O = 4
		goto b
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = af
	do = *(*int32)(unsafe.Add(a, _consts[91]))
	ag = do
	ah = r + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4959(m, ag, 16860703, ah)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = ag
		j = ah
		k = af
		l = aB
		p = aH
		n = aC
		o = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	dt = *(*int32)(unsafe.Add(a, _consts[21]))
	aE = dt
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4959(m, aE, 16885100, r)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = aE
		j = a6
		k = aD
		l = a7
		p = a9
		n = a8
		o = 10
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, a7, a8, a9, ba, bb, r, bc, bd, be, bf, bg, d, ax, Y, Z int32
	var ay, bh, bi, bj, bk, bl, bm, bn, e, bo, az, aA, aa, f, bp, aB int32
	var s, bq, br, bs, bt, bu, t, bv, bw, bx, by, bz, g, u, v, aC int32
	var aD, bA, bB, bC, bD, bE, bF, bG, N, bH, bI, aE, o, w, bJ, bK int32
	var aF, aG, ab, x, y, bL, O, ac, ad, bM, aH, bN, bO, aI, bP, aJ int32
	var bQ, P, bR, z, A, B, bS, aK, bT, bU, aL, aM, aN, bV, bW, bX int32
	var ae, bY, bZ, b0, af, ag, ah, ai, b1, b2, b3, b4, b5, b6, C, b7 int32
	var b8, b9, aO, ca, c, cb, aP, p, n, cc, aQ, Q, R, aR, aj, ak int32
	var cd, aS, ce, al, D, cf, cg, S, ch, ci, cj, T, ck, aT, E, U int32
	var cl, am, an, cm, cn, ao, co, aU, F, V, cp, ap, aq, cq, cr, ar int32
	var cs, aV, G, W, ct, as, at, cu, cv, au, cw, aW, H, X, cx, cy int32
	var cz, cA, av, cB, aX, aY, aZ, a0, a1, a2, cC, I, J, K, cD, cE int32
	var cF, a3, a4, a5, cG, cH, aw, cI, cJ, cK, h, i, j, k, l, cL int32
	var cM, cN, cO, cP, cQ, L, cR, cS, cT int32
	var cU, cV, cW, a6 int64
	q = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	d = l0
	ax = q
	Y = q
	Z = q
	ay = q
l:
	bh = m.G1
	if bh == 2 {
		goto m
	}
	e = q
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
	aa = ax
	f = ay
p:
	bp = m.G1
	aB = 0
	if base.B2i32(bp == aB)|base.B2i32(e == aB) != 0 {
		goto q
	}
	c = Z
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	p = aa
	n = Y
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	aj = p
	ak = n
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	al = aj
	D = ak
f:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	S = al
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	T = S
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	E = T
	U = D
D:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	an = U
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
H:
	ao = an
g:
	co = m.G1
	if co == 0 {
		goto I
	}
	F = E
	V = ao
J:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	aq = V
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	ar = aq
h:
	cs = m.G1
	if cs == 0 {
		goto O
	}
	G = F
	W = ar
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	at = W
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	au = at
i:
	cw = m.G1
	if cw == 0 {
		goto U
	}
	H = G
	X = au
V:
	cx = m.G1
	if cx == 0 {
		goto W
	}
X:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
b:
	cA = m.G1
	if cA == 0 {
		goto Z
	}
	aY = H
	aZ = c
aa:
	a0 = aY
	a1 = X
	a2 = aZ
ab:
	cC = m.G1
	if cC == 0 {
		goto ac
	}
	I = a0
	J = a1
	K = a2
c:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
	a3 = I
	a4 = J
	a5 = K
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	aw = d
ai:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
ak:
	cK = m.G1
	if cK == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bc
	ax = bg
	Y = bd
	Z = be
	ay = bf
	goto l
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = l
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = h
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = f
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	m.StepsLeft = b
	return 0
m:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = bn
	goto n
o:
	az = m.G0
	aA = az - 32
	m.G0 = aA
	aa = az
	f = aA
	goto p
q:
	s = 0
	bq = m.G1
	if bq == 2 {
		goto am
	}
	g = d
	u = s
	v = s
	aC = s
	aD = s
an:
	bA = m.G1
	if bA == 2 {
		goto ao
	}
	N = s
ap:
	bH = m.G1
	if bH == 0 {
		goto aq
	}
	o = aC
	w = aD
ar:
	bJ = m.G1
	if bJ == 0 {
		goto as
	}
	ab = u
	x = v
	y = o
at:
	bL = m.G1
	if bL == 0 {
		goto au
	}
	ad = ab
av:
	bM = m.G1
	aH = 0
	if base.B2i32(bM == aH)|base.B2i32(N == aH) != 0 {
		goto aw
	}
ax:
	bO = m.G1
	if bO == 0 {
		goto ay
	}
	aI = ad
az:
	bP = m.G1
	if bP == 0 {
		goto aA
	}
	z = aI
	A = x
	B = y
d:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(N == 1) != 0 {
		goto aB
	}
aC:
	bU = m.G1
	if bU == 0 {
		goto aD
	}
	aL = z
	aM = A
	aN = B
aE:
	bV = m.G1
	if bV == 0 {
		goto aF
	}
	ae = aL
aG:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
aI:
	b0 = m.G1
	if b0 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = m.G1
	if ca == 1 {
		h = d
		i = aa
		j = Y
		k = Z
		l = 0
		goto a
	}
	c = aO
	goto r
am:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	g = bv
	u = bw
	v = bz
	aC = bx
	aD = by
	goto an
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ai
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ag
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	aO = 0
	goto j
ao:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto ap
aq:
	bI = m.G0
	aE = bI - 16
	m.G0 = aE
	o = base.B2i32(g == 0)
	w = aE
	goto ar
as:
	if o != 0 {
		z = u
		A = v
		B = o
		goto d
	}
	if g&3 != 0 {
		z = u
		A = v
		B = o
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if bK&31 != 12 {
		z = u
		A = v
		B = o
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aG = aF & -2
	ab = aG
	x = aF
	y = aG
	goto at
au:
	O = ab
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 19477072 {
		aI = O
		goto az
	}
	ac = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ac != 0 {
		O = ac
		goto aK
	}
	ad = ac
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4999(m, y, 19477072)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		af = ad
		ag = x
		ah = y
		ai = 0
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aJ = g + 20
	if x&1 == 0 {
		goto aL
	}
	P = aJ
aM:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(P+28))))
	if bR&14336 == 6144 {
		aL = P
		aM = x
		aN = y
		goto aE
	}
	m.G0 = w + 16
	aO = P
	goto j
aL:
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	P = bQ
	goto aM
aB:
	m.StepsLeft = b - 1
	Fn5000(m, g, 16877973)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bT = m.G1
	if bT == aK {
		af = z
		ag = A
		ah = B
		ai = aK
		goto e
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bW = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	bX = Fn7494(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	ae = bW
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16996858, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		af = ae
		ag = aM
		ah = aN
		ai = 2
		goto e
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(c+28))))
	p = aP
	n = base.B2i32(aP&14336 != 2048)
	goto t
u:
	if n == 0 {
		goto aN
	}
	if d == 0 {
		I = p
		J = n
		K = c
		goto c
	}
	if d&3 != 0 {
		I = p
		J = n
		K = c
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = Q & 2048
	if R != 0 {
		I = Q
		J = R
		K = c
		goto c
	}
	aR = base.B2i32(Q&16415 != 16389)
	if Q&16415 != 16389 {
		al = aR
		D = R
		goto f
	}
	aj = aR
	ak = R
	goto v
aN:
	aQ = base.B2i32(p&16384 == 0)
	if p&16384 == 0 {
		al = aQ
		D = n
		goto f
	}
	a0 = aQ
	a1 = n
	a2 = c
	goto ab
w:
	m.StepsLeft = b - 1
	Fn9432(m, d)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ce = m.G1
	if ce == aS {
		h = d
		i = aj
		j = ak
		k = c
		l = aS
		goto a
	}
	goto x
y:
	cg = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cg
	cU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cU
	S = f + 8
	goto z
A:
	m.StepsLeft = b - 1
	ci = Fn10232(m, f, S)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = d
		i = S
		j = D
		k = c
		l = 2
		goto a
	}
	T = ci
	goto B
C:
	if T == 0 {
		a3 = T
		a4 = D
		a5 = c
		goto ag
	}
	cV = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c+24))) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = cW
	a6 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = a6
	aT = base.I32_wrap_i64(a6)
	E = aT
	U = base.B2i32(aT == 0)
	goto D
E:
	if U != 0 {
		ao = U
		goto g
	}
	am = E & 3
	if am != 0 {
		ao = am
		goto g
	}
	an = am
	goto F
G:
	m.StepsLeft = b - 1
	Fn5526(m, d, E)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = d
		i = E
		j = an
		k = c
		l = 3
		goto a
	}
	goto H
I:
	aU = *(*int32)(unsafe.Add(a, uint32(c+12)))
	F = aU
	V = base.B2i32(aU == 0)
	goto J
K:
	if V != 0 {
		ar = V
		goto h
	}
	ap = F & 3
	if ap != 0 {
		ar = ap
		goto h
	}
	aq = ap
	goto L
M:
	m.StepsLeft = b - 1
	Fn5526(m, d, F)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		h = d
		i = F
		j = aq
		k = c
		l = 4
		goto a
	}
	goto N
O:
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = aV
	W = base.B2i32(aV == 0)
	goto P
Q:
	if W != 0 {
		au = W
		goto i
	}
	as = G & 3
	if as != 0 {
		au = as
		goto i
	}
	at = as
	goto R
S:
	m.StepsLeft = b - 1
	Fn5526(m, d, G)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = d
		i = G
		j = at
		k = c
		l = 5
		goto a
	}
	goto T
U:
	aW = *(*int32)(unsafe.Add(a, uint32(c+20)))
	H = aW
	X = base.B2i32(aW == 0)
	goto V
W:
	if X != 0 {
		goto b
	}
	if H&3 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5526(m, d, H)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		h = d
		i = H
		j = X
		k = c
		l = 6
		goto a
	}
	goto b
Z:
	av = c + 28
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	aX = cB&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(aX)
	aY = aX
	aZ = av
	goto aa
ac:
	m.G0 = f + 32
	m.StepsLeft = b
	return d
ad:
	m.StepsLeft = b - 1
	Fn5100(m, d)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		h = d
		i = I
		j = J
		k = K
		l = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	cH = *(*int32)(unsafe.Add(a, _consts[21]))
	aw = cH
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4959(m, aw, 16824393, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		h = aw
		i = a3
		j = a4
		k = a5
		l = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10251(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, b3, b4, b5, b6, b7, V, b8, b9, ca, W, F, aT, cb, cc, cd int32
	var ce, cf, cg, ch, s, ci, cj, aU, p, ck, aV, G, cl, cm, cn, co int32
	var cp, H, cq, cr, cs, ct, cu, j, I, J, aW, aX, cv, cw, cx, cy int32
	var cz, cA, cB, X, cC, cD, aY, w, K, cE, cF, aZ, a0, am, L, N int32
	var cG, Y, an, ao, cH, a1, cI, cJ, a2, cK, a3, cL, Z, cM, O, P int32
	var Q, cN, a4, cO, cP, a5, a6, a7, cQ, cR, cS, ap, cT, cU, cV, aq int32
	var ar, as, at, cW, cX, cY, cZ, c0, c1, R, c2, c3, c4, a8, c5, au int32
	var c6, av, c7, aw, a9, k, aa, c8, ba, bb, bc, ab, c9, da, db, dc int32
	var dd, de, bd, df, dg, ac, ax, dh, di, dj, dk, dl, dm, dn, do, be int32
	var dp, dq, bf, dr, ds, dt, du, dv, dw, dx, bg, dy, dz, dA, bh, bi int32
	var dB, ay, dC, x, S, dD, dE, bj, dF, dG, bk, f, bl, dH, t, dI int32
	var dJ, dK, dL, c, bm, bn, d, az, dM, aA, dN, dO, dP, dQ, dR, aB int32
	var dS, dT, dU, ad, y, bo, dV, dW, dX, dY, dZ, d0, d1, bp, d2, d3 int32
	var bq, z, d4, br, d5, d6, q, d7, bs, bt, d8, d9, aC, bu, ae, aD int32
	var T, aE, bv, bw, ea, aF, eb, bx, aG, ec, ed, ee, ef, eg, eh, aH int32
	var ei, ej, ek, by, el, af, em, ag, en, bz, eo, ep, g, eq, h, l int32
	var er, A, u, es, et, bA, bB, bC, bD, eu, bE, aI, bF, ev, bG, ew int32
	var ex, ey, ez, eA, aJ, eB, bH, eC, eD, eE, eF, eG, eH, eI, bI, eJ int32
	var bJ, eK, ah, eL, bK, bL, eM, eN, n, eO, bM, bN, bO, eP, bP, eQ int32
	var eR, eS, eT, eU, eV, eW, aK, eX, eY, eZ, aL, e0, aM, e1, bQ, e2 int32
	var bR, aN, e3, B, C, D, e4, e5, e6, e7, e8, e9, ai, fa, fb, fc int32
	var fd, aO, bS, e, aP, bT, bU, bV, U, aQ, bW, aR, bX, o, bY, i int64
	var aj, bZ, aS, ak, fe, ff, v, b0, b1, r, b2, E int64
	al = 0
	b3 = m.G1
	if b3 == 2 {
		goto n
	}
	W = l0
	aO = 0
	F = al
	aT = al
o:
	cb = m.G1
	if cb == 2 {
		goto p
	}
	s = al
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	p = aT
s:
	ck = m.G1
	aV = 0
	if base.B2i32(ck == aV)|base.B2i32(s == aV) != 0 {
		goto t
	}
	au = W
u:
	c6 = m.G1
	if c6 == 0 {
		goto v
	}
	av = au
	e = aO
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	k = av
	aa = F
y:
	c8 = m.G1
	if c8 == 0 {
		goto z
	}
	ab = aa
A:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(s == 1) != 0 {
		goto B
	}
	ay = k
C:
	dC = m.G1
	if dC == 0 {
		f = ay
		bl = ab
		goto D
	}
	x = ay
	S = ab
d:
	dD = m.G1
	if dD == 0 {
		goto E
	}
F:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
	bk = x
H:
	f = bk
	bl = S
D:
	dH = m.G1
	if dH != 0 {
		goto I
	}
	t = base.B2i32(f == 0)
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	d = f
	az = t
L:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(s == 3) != 0 {
		goto M
	}
	af = az
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	U = e
	ag = af
P:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(s == 4) != 0 {
		goto Q
	}
	g = ag
R:
	eq = m.G1
	if eq == 0 {
		goto S
	}
	h = d
	o = U
	l = g
a:
	er = m.G1
	if er != 0 {
		goto T
	}
	bY = base.I64_extend_i32_u(h)
U:
	A = h
	i = bY
	u = l
c:
	es = m.G1
	if es == 0 {
		goto V
	}
	bB = A
	bZ = i
W:
	bC = bB
	aS = bZ
	bD = u
X:
	eu = m.G1
	if eu == 0 {
		goto Y
	}
	aI = bC
	ak = aS
	bF = bD
Z:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(s == 5) != 0 {
		goto aa
	}
	aM = aI
ab:
	e1 = m.G1
	if e1 == 0 {
		aN = aM
		goto i
	}
	bQ = aM
	b2 = ak
ac:
	e2 = m.G1
	if e2 != 0 {
		goto ad
	}
	bR = base.I32_wrap_i64(b2)
ae:
	aN = bR
i:
	e3 = m.G1
	if e3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	b9 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(V)+12))
	fd = *(*int64)(unsafe.Add(a, uint32(V)+4))
	W = b8
	aO = fd
	F = ca
	aT = b9
	goto o
b:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = D
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	*(*int64)(unsafe.Add(a, uint32(ai)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = p
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 20
	m.StepsLeft = b
	return 0
p:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	s = ch
	goto q
r:
	cj = m.G0
	aU = cj - 16
	m.G0 = aU
	p = aU
	goto s
t:
	G = 0
	cl = m.G1
	if cl == 2 {
		goto ag
	}
	j = W
	I = G
	J = G
	aW = G
	aX = G
ah:
	cv = m.G1
	if cv == 2 {
		goto ai
	}
	X = G
aj:
	cC = m.G1
	if cC == 0 {
		goto ak
	}
	w = aW
	K = aX
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	am = I
	L = J
	N = w
an:
	cG = m.G1
	if cG == 0 {
		goto ao
	}
	ao = am
ap:
	cH = m.G1
	a1 = 0
	if base.B2i32(cH == a1)|base.B2i32(X == a1) != 0 {
		goto aq
	}
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
	a2 = ao
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	O = a2
	P = L
	Q = N
e:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(X == 1) != 0 {
		goto av
	}
aw:
	cP = m.G1
	if cP == 0 {
		goto ax
	}
	a5 = O
	a6 = P
	a7 = Q
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
	ap = a5
aA:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(X == 2) != 0 {
		goto aB
	}
aC:
	cV = m.G1
	if cV == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c5 = m.G1
	if c5 == 1 {
		B = W
		E = aO
		C = F
		D = 0
		goto b
	}
	au = a8
	goto u
ag:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	cr = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = cq
	I = cr
	J = cu
	aW = cs
	aX = ct
	goto ah
f:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = at
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ar
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 20
	a8 = 0
	goto j
ai:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	X = cB
	goto aj
ak:
	cD = m.G0
	aY = cD - 16
	m.G0 = aY
	w = base.B2i32(j == 0)
	K = aY
	goto al
am:
	if w != 0 {
		O = I
		P = J
		Q = w
		goto e
	}
	if j&3 != 0 {
		O = I
		P = J
		Q = w
		goto e
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if cF&31 != 12 {
		O = I
		P = J
		Q = w
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(j+16)))
	a0 = aZ & -2
	am = a0
	L = aZ
	N = a0
	goto an
ao:
	Y = am
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 19477072 {
		a2 = Y
		goto at
	}
	an = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if an != 0 {
		Y = an
		goto aE
	}
	ao = an
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4999(m, N, 19477072)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aq = ao
		ar = L
		as = N
		at = 0
		goto f
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	a3 = j + 20
	if L&1 == 0 {
		goto aF
	}
	Z = a3
aG:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(Z+28))))
	if cM&14336 == 6144 {
		a5 = Z
		a6 = L
		a7 = N
		goto ay
	}
	m.G0 = K + 16
	a8 = Z
	goto j
aF:
	cL = *(*int32)(unsafe.Add(a, uint32(a3)))
	Z = cL
	goto aG
av:
	m.StepsLeft = b - 1
	Fn5000(m, j, 16877973)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cO = m.G1
	if cO == a4 {
		aq = O
		ar = P
		as = Q
		at = a4
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cR = *(*int32)(unsafe.Add(a, _consts[81]))
	m.StepsLeft = b - 1
	cS = Fn7494(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	ap = cR
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16996858, K)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aq = ap
		ar = a6
		as = a7
		at = 2
		goto f
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bS = *(*int64)(unsafe.Add(a, uint32(au)))
	av = base.B2i32(bS&1 == 0)
	e = bS
	goto w
x:
	if av != 0 {
		a9 = base.I32_wrap_i64(e)
		k = a9
		aa = base.B2i32(a9 == 0)
		goto y
	}
	aP = e >> 1
	aw = base.B2i32(aP != 0)
	if aw != 0 {
		bT = 1000000000
		bU = base.I64_div_s(aP, bT)
		bV = 1
		A = aw
		i = ((aP-bU*bT)>>63+bU)<<(uint(bV)%64) | bV
		u = F
		goto c
	}
	bC = aw
	aS = 0
	bD = F
	goto X
z:
	if aa != 0 {
		x = k
		S = aa
		goto d
	}
	ba = k & 2
	if ba != 0 {
		x = k
		S = ba
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	bc = base.B2i32(bb&31 != 10)
	if bb&31 != 10 {
		x = k
		S = bc
		goto d
	}
	ab = bc
	goto A
B:
	da = m.G1
	if da == 2 {
		goto aH
	}
	ac = k
	ax = 2000000001
aI:
	dh = m.G1
	di = m.G1
	if di == 2 {
		goto aJ
	}
	be = 0
aK:
	if base.B2i32(dh == 0)|base.B2i32(be == 0) != 0 {
		goto aL
	}
	bf = ac
aM:
	dr = m.G1
	if dr == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bi = 1
	dB = m.G1
	if dB == bi {
		B = k
		E = e
		C = ab
		D = bi
		goto b
	}
	ay = bh
	goto C
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	dg = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	ac = df
	ax = dg
	goto aI
aO:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ac
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ax
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	bh = 0
	goto k
aJ:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	be = do
	goto aK
aL:
	m.StepsLeft = b - 1
	dp = Fn4181(m, ac, ax, 47)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto aO
	}
	bf = dp
	goto aM
aN:
	bh = bf
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(p))) = 2000000001
	goto F
G:
	bj = 1
	m.StepsLeft = b - 1
	dF = Fn10737(m, x, 3697, bj, p)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == bj {
		B = x
		E = e
		C = S
		D = 2
		goto b
	}
	bk = dF
	goto H
I:
	t = bl
	goto J
K:
	if t != 0 {
		c = f
		goto g
	}
	if f&3 != 0 {
		c = f
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if dJ&31 != 15 {
		c = f
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if dK != 3 {
		h = f
		o = e
		l = t
		goto a
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f+12)))
	c = dL
g:
	if c&1 != 0 {
		goto aP
	}
	if c == 0 {
		h = c
		o = e
		l = t
		goto a
	}
	if c&2 != 0 {
		h = c
		o = e
		l = t
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = base.B2i32(bm&31 != 10)
	if bm&31 != 10 {
		h = c
		o = e
		l = bn
		goto a
	}
	d = c
	az = bn
	goto L
aP:
	A = c
	i = base.I64_extend_i32_s(c)
	u = t
	goto c
M:
	aA = 0
	dN = m.G1
	if dN == 2 {
		goto aQ
	}
	ad = d
	y = aA
	bo = aA
aR:
	dV = m.G1
	if dV == 2 {
		goto aS
	}
	bp = aA
aT:
	d2 = m.G1
	if d2 == 0 {
		goto aU
	}
	z = bo
aV:
	d4 = m.G1
	br = 0
	if base.B2i32(d4 == br)|base.B2i32(bp == br) != 0 {
		goto aW
	}
	q = ad
aX:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	el = m.G1
	if el == 1 {
		B = d
		E = e
		C = az
		D = 3
		goto b
	}
	af = by
	goto N
aQ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	dT = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ad = dS
	y = dU
	bo = dT
	goto aR
aZ:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = ad
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = z
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	by = 0
	goto l
aS:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bp = d1
	goto aT
aU:
	d3 = m.G0
	bq = d3 - 16
	m.G0 = bq
	z = bq
	goto aV
aW:
	m.StepsLeft = b - 1
	d5 = Fn7542(m, ad)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aZ
	}
	q = d5
	goto aX
aY:
	if q&1 != 0 {
		goto a0
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if bt&16384 == 0 {
		goto a1
	}
	aC = q + 12
	bu = int32(uint32(bt)>>15) & 511
a2:
	ae = aC
	aD = bu<<2 + aC
a3:
	T = aD
	aE = ae - aD
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(T) <= uint32(ae) {
		goto a5
	}
	bv = 4
	bw = T - bv
	ea = *(*int32)(unsafe.Add(a, uint32(bw)))
	if ea == 0 {
		T = bw
		aE = aE + bv
		goto a4
	}
a5:
	if T == ae {
		goto a6
	}
	eb = *(*int32)(unsafe.Add(a, uint32(T-4)))
	bx = base.I32_clz(eb)
	if y != 0 {
		goto a7
	}
a8:
	aG = 0 - (aE + int32(uint32(bx)>>3))
m:
	m.G0 = z + 16
	by = aG
	goto l
a0:
	bs = q >> 31
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = q>>1 ^ bs - bs
	ae = z + 12
	aD = z + 16
	goto a3
a1:
	d8 = *(*int32)(unsafe.Add(a, uint32(q+16)))
	d9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	aC = d8
	bu = d9
	goto a2
a6:
	aF = 0
	if y == aF {
		aG = aF
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	aG = aF
	goto m
a7:
	*(*int32)(unsafe.Add(a, uint32(y))) = bx & 7
	goto a8
O:
	if 8 < uint32(af) {
		h = d
		o = e
		l = af
		goto a
	}
	U = 1
	ag = p + 8
	goto P
Q:
	bz = 1
	m.StepsLeft = b - 1
	eo = Fn4122(m, d, ag, bz, 8, 0, 64)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bz {
		B = d
		E = U
		C = ag
		D = 4
		goto b
	}
	g = eo
	goto R
S:
	switch g + 1 {
	case 0:
		goto a9
	case 1:
		A = d
		i = U
		u = g
		goto c
	default:
	}
	if g != 1 {
		h = d
		o = U
		l = g
		goto a
	}
	aR = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if 4611686018427387903 < uint64(aR) {
		h = d
		o = aR
		l = g
		goto a
	}
	bX = 1
	A = d
	i = aR<<(uint(bX)%64) | bX
	u = g
	goto c
a9:
	aQ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if 4611686018427387904 < uint64(aQ) {
		h = d
		o = aQ
		l = g
		goto a
	}
	bW = 1
	A = d
	i = bW - aQ<<(uint(bW)%64)
	u = g
	goto c
T:
	bY = o
	goto U
V:
	et = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		bQ = et
		b2 = i
		goto ac
	}
	aj = i >> 1
	bA = base.B2i32(2147483647 < uint64(aj+1073741824))
	if 2147483647 < uint64(aj+1073741824) {
		aI = bA
		ak = aj
		bF = u
		goto Z
	}
	bB = bA
	bZ = aj
	goto W
Y:
	bE = 1
	aN = base.I32_wrap_i64(aS)<<(uint(bE)%32) | bE
	goto i
aa:
	bG = 0
	ew = m.G1
	if ew == 2 {
		goto ba
	}
	v = ak
	bH = bG
	b0 = 0
bb:
	eC = m.G1
	if eC == 2 {
		goto bc
	}
	bI = bG
bd:
	eJ = m.G1
	if eJ == 0 {
		goto be
	}
	ah = bH
	r = b0
bf:
	eL = m.G1
	bK = 0
	if base.B2i32(eL == bK)|base.B2i32(bI == bK) != 0 {
		goto bg
	}
	n = ah
bh:
	eO = m.G1
	if eO == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e0 = m.G1
	if e0 == 1 {
		B = aI
		E = ak
		C = bF
		D = 5
		goto b
	}
	aM = aL
	goto ab
ba:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eA)))
	fe = *(*int64)(unsafe.Add(a, uint32(aJ)))
	ff = *(*int64)(unsafe.Add(a, uint32(aJ)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	v = fe
	bH = eB
	b0 = ff
	goto bb
bj:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = v
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = ah
	*(*int64)(unsafe.Add(a, uint32(aK)+12)) = r
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	aL = 0
	goto h
bc:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bI = eI
	goto bd
be:
	if !(uint64(v+1073741824) <= 2147483647) {
		b1 = v >> 63
		eK = *(*int32)(unsafe.Add(a, _consts[43]))
		ah = eK
		r = b1 ^ v - b1
		goto bf
	}
	bJ = 1
	aL = base.I32_wrap_i64(v)<<(uint(bJ)%32) | bJ
	goto h
bg:
	bL = 1
	m.StepsLeft = b - 1
	eM = Fn4097(m, ah, 2, bL)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == bL {
		goto bj
	}
	n = eM
	goto bh
bi:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if bM&16384 != 0 {
		goto bk
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int64)(unsafe.Add(a, uint32(eP))) = r
	if 4294967296 <= uint64(r) {
		goto bl
	}
	bP = base.B2i32(base.I32_wrap_i64(r) != 0)
bm:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = bP
bn:
	if v < 0 {
		goto bo
	}
bp:
	aL = n
	goto h
bk:
	*(*int64)(unsafe.Add(a, uint32(n+12))) = r
	if base.I32_wrap_i64(r) != 0 {
		goto bq
	}
	bN = 0
br:
	if 4294967296 <= uint64(r) {
		goto bs
	}
	bO = bN
bt:
	*(*int32)(unsafe.Add(a, uint32(n))) = bM&-16744449 | bO
	goto bn
bq:
	bN = 32768
	goto br
bs:
	bO = 65536
	goto bt
bl:
	bP = 2
	goto bm
bo:
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ & -8193
	goto bp
ad:
	bR = bQ
	goto ae
af:
	m.G0 = p + 16
	m.StepsLeft = b
	return aN
}
func Fn10377(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bk, bl, bm, bn, bo, d, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, h, aq, ar, ac, as, l, n, o, p, q, r, s, bB int32
	var bC, bD, bE, bF, bG, bH, t, bI, bJ, at, bK, au, ad, ae, f, bL int32
	var av, aw, bM, bN, A, i, bO, B, bP, ax, u, bQ, bR, bS, bT, bU int32
	var C, bV, bW, bX, bY, D, ay, az, aA, bZ, b0, b1, b2, b3, b4, b5 int32
	var aB, b6, b7, af, aC, aD, aE, aF, aG, b8, E, b9, aH, F, aI, G int32
	var ca, aJ, cb, aK, aL, aM, aN, aO, cc, ag, ah, cd, aP, ai, ce, cf int32
	var cg, ch, ci, cj, ck, cl, H, cm, cn, co, cp, aQ, cq, cr, I, v int32
	var cs, ct, aR, cu, aj, cv, J, cw, cx, w, x, cy, cz, cA, K, cB int32
	var ak, al, am, cC, cD, g, cE, aS, cF, cG, an, cH, aT, cI, aU, aV int32
	var cJ, cK, aW, aX, L, aY, N, ao, aZ, y, a0, j, ap, a1, a2, cL int32
	var a3, a4, a5, cM, O, k, z, P, cN, a6, cO, cP, cQ, cR, a7, a8 int32
	var cS, a9, cT, ba, cU, bb, Q, bc, bd, be, bf, bg, bh, bi, cV, bj int32
	var cW, cX, R, S, T, U, V, W, X, Y, Z, aa, ab, cY, cZ, c0 int32
	var c1, c2, c3, e, c4, c5, c6 int32
	var c7, c8, c9 int64
	c = 0
	bk = m.G1
	if bk == 2 {
		goto i
	}
	h = l0
	aq = c
	ar = c
	ac = c
	as = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
	s = c
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	t = c
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	ad = aq
	ae = ar
	f = as
n:
	bL = m.G1
	if bL == 0 {
		goto o
	}
	A = ad
	i = ae
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	B = A
r:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(t == ax) != 0 {
		goto s
	}
t:
	aQ = B
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	I = aQ
	v = ac
w:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(t == 1) != 0 {
		goto x
	}
	aj = I
y:
	cv = m.G1
	if cv != 0 {
		goto z
	}
	J = base.B2i32(aj == 0)
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	w = J
	x = v
C:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
	K = i
E:
	cB = m.G1
	if cB == 0 {
		goto F
	}
G:
	ak = w
	al = K
	am = x
c:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	aW = al
	aX = l
	L = n
	aY = o
	N = p
	ao = r
I:
	aZ = ak
	y = aW
	a0 = am
	j = aX
	ap = aY
	a1 = q
	a2 = s
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto K
	}
	O = aZ
	k = a0
	z = a1
	P = a2
L:
	cN = m.G1
	a6 = 0
	if P&base.B2i32(cN == a6) == a6 {
		goto M
	}
N:
	cU = m.G1
	if cU == 0 {
		goto O
	}
	bc = O
	bd = j
	be = z
P:
	bf = bc
	bg = k
	bh = bd
	bi = be
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
a:
	cW = m.G1
	if cW == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 48
	bo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+36))
	by = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bp
	aq = bA
	ar = bq
	ac = br
	as = bs
	l = bt
	n = bu
	o = bv
	p = bw
	q = bx
	r = by
	s = bz
	goto j
b:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ab
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aa
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 48
	m.StepsLeft = b
	return
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	t = bH
	goto l
m:
	bJ = m.G0
	at = bJ - 16
	m.G0 = at
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	au = bK & 32512
	ad = base.B2i32(base.I32_popcnt(au) != 1)
	ae = au
	f = at
	goto n
o:
	if ad != 0 {
		goto a
	}
	av = base.I32_ctz(ae)
	if 14 < uint32(av) {
		goto a
	}
	aw = av - 8
	if int32(base.Ui32(int32(113))>>(uint(aw)%32))&1 == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	A = bN
	i = bM
	goto p
q:
	if A != 0 {
		aQ = A
		goto u
	}
	B = f + 8
	goto r
s:
	u = 0
	bQ = m.G1
	if bQ == 2 {
		goto U
	}
	D = B
	ay = u
	az = u
	aA = u
V:
	bZ = m.G1
	if bZ == 2 {
		goto W
	}
	aB = u
X:
	b6 = m.G1
	if b6 == 0 {
		goto Y
	}
	aH = u
	F = ay
	aI = az
	G = aA
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	ah = aI
ab:
	cd = m.G1
	aP = 0
	if base.B2i32(cd == aP)|base.B2i32(aB == aP) != 0 {
		goto ac
	}
d:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
e:
	cp = m.G1
	if cp == 1 {
		R = B
		S = i
		T = ac
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		aa = s
		ab = 0
		goto b
	}
	goto t
U:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(C)))
	bW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bV
	ay = bY
	az = bW
	aA = bX
	goto V
ae:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ai
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	goto e
W:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aB = b5
	goto X
Y:
	b7 = m.G0
	af = b7 - 16
	m.G0 = af
	aC = *(*int32)(unsafe.Add(a, _consts[52]))
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	if aD != 0 {
		E = aD
		goto f
	}
	m.StepsLeft = b - 1
	aE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aE
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if aG == aF {
		E = aF
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	E = b8
f:
	b9 = *(*int32)(unsafe.Add(a, uint32(aC+44)))
	aH = base.B2i32(E != b9)
	F = af
	aI = E
	G = aC
	goto Z
aa:
	if aH == 0 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, _consts[4]))
	if aL != 0 {
		ag = aL
		goto g
	}
	m.StepsLeft = b - 1
	aM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if aO == aN {
		ag = aN
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	ag = cc
g:
	ah = ag
	goto ab
af:
	aJ = G + 48
	cb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	goto d
ac:
	ai = 0
	m.StepsLeft = b - 1
	Fn11339(m, ah, G, ai, ai, D)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ae
	}
	goto d
ad:
	m.G0 = F + 16
	goto e
v:
	cr = *(*int32)(unsafe.Add(a, _consts[94]))
	I = cr
	v = f + 12
	goto w
x:
	m.StepsLeft = b - 1
	ct = Fn9298(m, I, 17014558, v)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cu = m.G1
	if cu == aR {
		R = I
		S = i
		T = v
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		aa = s
		ab = aR
		goto b
	}
	aj = ct
	goto y
z:
	J = aj
	goto A
B:
	if J != 0 {
		ak = J
		al = i
		am = v
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	w = cx
	x = f + 12
	goto C
D:
	m.StepsLeft = b - 1
	cz = Fn9298(m, w, i, x)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		R = w
		S = i
		T = x
		U = l
		V = n
		W = o
		X = p
		Y = q
		Z = r
		aa = s
		ab = 2
		goto b
	}
	K = cz
	goto E
F:
	if K != 0 {
		ak = w
		al = K
		am = x
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto G
H:
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	if cD == 0 {
		goto ag
	}
ah:
	aU = h + 60
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if aV <= 0 {
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	aW = 16
	aX = 0
	L = aU
	aY = aV
	N = h + 48
	ao = cK
	goto I
ag:
	g = *(*int32)(unsafe.Add(a, _consts[52]))
	cE = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aS = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if cE != aS {
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(g+188)))
	cG = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if cF != cG {
		goto h
	}
	m.StepsLeft = b - 1
	Fn9966(m, g, aS)
	a = m.M
	b = m.StepsLeft
h:
	an = g + 48
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	aT = cH - 1
	*(*int32)(unsafe.Add(a, uint32(an))) = aT
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aT
	cI = *(*int32)(unsafe.Add(a, uint32(an)))
	if cI == 0 {
		goto ai
	}
aj:
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto aj
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(N)))
	a4 = y + a3 - 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	O = a3
	k = a4
	z = a5
	P = base.B2i32(ao != cM)
	goto L
M:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(t == 3) != 0 {
		goto ak
	}
al:
	cQ = m.G1
	if cQ == 0 {
		goto am
	}
	goto N
ak:
	m.StepsLeft = b - 1
	Fn10361(m, z)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		R = O
		S = y
		T = k
		U = j
		V = L
		W = ap
		X = N
		Y = z
		Z = ao
		aa = P
		ab = 3
		goto b
	}
	goto al
am:
	cR = *(*int32)(unsafe.Add(a, uint32(N)))
	a7 = y + cR
	a8 = *(*int32)(unsafe.Add(a, uint32(a7-12)))
	cS = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = cS - a8
	m.StepsLeft = b - 1
	Fn5720(m, a8, a9)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = cT - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ba
	bf = ba
	bg = a9
	bh = j
	bi = z
	goto Q
O:
	bb = j * 24
	Q = bb + O
	c7 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = c8
	c9 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = c9
	bc = Q
	bd = j + 1
	be = bb
	goto P
R:
	bj = ap - 1
	if bj != 0 {
		aZ = bf
		y = y + 24
		a0 = bg
		j = bh
		ap = bj
		a1 = bi
		a2 = P
		goto J
	}
	goto a
S:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cX & -32513
	m.G0 = f + 16
	goto T
}
func Fn10534(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, b, D, E int32
	var F, G, H, aC, aD, aE, aF, aG, aH, aI, r, aJ, aK, I, J, K int32
	var L, h, e, aL, aM, N, O, P, Q, l, R, d, aN, aO, S, T int32
	var s, aP, U, V, j, aQ, W, X, n, aR, Y, Z, t, aS, u, aa int32
	var aT, ab, ac, aU, aV, aW, aX, o, v, w, aY, ad, aZ, a0, a1, a2 int32
	var a3, x, a4, a5, a6, p, y, z, a7, a8, a9, ba, bb, bc, bd, be int32
	var ae, bf, bg, af, bh, bi, bj, bk, bl, bm, bn, A, bo, bp, bq, ag int32
	var br, B, bs, bt, bu, ah, bv, bw, bx, by, bz, ai, bA, bB, C, q int32
	var bC, bD, bE, bF, bG, bH, bI, aj, bJ, bK, ak, bL, al, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, am, bU, bV, bW, an, bX, bY, bZ, b0, k, ao int32
	var b1, b2, ap, aq, b3, b4, b5, b6, b7, b8, i, b9, ca, cb int32
	f = 0
	ar = m.G1
	if ar == 2 {
		goto i
	}
	b = l0
	D = f
	E = f
	F = f
	G = f
	H = f
j:
	aC = m.G1
	if aC == 2 {
		goto k
	}
	r = f
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	L = D
	h = E
	e = G
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	u = L
	aa = F
p:
	aT = m.G1
	if aT == 0 {
		goto q
	}
	o = u
	v = aa
	w = H
r:
	aY = m.G1
	ad = 0
	if base.B2i32(aY == ad)|base.B2i32(r == ad) != 0 {
		goto s
	}
	B = o
t:
	bs = m.G1
	if bs == 0 {
		goto u
	}
v:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
x:
	bY = m.G1
	if bY == 0 {
		goto y
	}
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
b:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
a:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
D:
	m.StepsLeft = c
	return
i:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 24
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aw
	D = aB
	E = ax
	F = ay
	G = az
	H = aA
	goto j
f:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aq
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 24
	m.StepsLeft = c
	return
k:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	r = aI
	goto l
m:
	aK = m.G0
	I = aK - 16
	m.G0 = I
	J = 0
	K = base.B2i32(b == J)
	L = K
	h = K | base.B2i32(b&3 != J)
	e = I
	goto n
o:
	if h == 0 {
		goto E
	}
	N = base.I32_rotl(b, int32(31))
	O = base.B2i32(5 < uint32(N))
	P = 1
	if P<<(uint(N)%32)&43 != 0 {
		goto F
	}
	Q = P
G:
	if Q == 0 {
		n = O
		goto c
	}
	l = b&1 | 20
H:
	R = base.B2i32(uint32(l) < 4)
	if uint32(l) < 4 {
		goto a
	}
	if l == 26 {
		goto I
	}
	if h != 0 {
		n = R
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	aQ = base.B2i32(j&31 != 26)
	if j&31 != 26 {
		n = aQ
		goto c
	}
	W = base.B2i32(j&127002 == 53274)
	if j&127002 == 53274 {
		n = W
		goto c
	}
	if j&131072 != 0 {
		goto J
	}
	X = 1610612736
K:
	Y = W
	Z = X
L:
	if Z&67633151 != 0 {
		t = Y
		goto d
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	u = aS&31 - 9
	aa = t
	goto p
M:
	if d&131072 == 0 {
		goto a
	}
	t = aN
	goto d
c:
	aR = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Y = n
	Z = aR
	goto L
E:
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	l = aM & 31
	goto H
F:
	Q = O
	goto G
I:
	if h != 0 {
		s = R
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	aN = base.B2i32(d&127007 == 53274)
	if d&127007 == 53274 {
		goto M
	}
	aO = base.B2i32(d&31 != 26)
	if d&31 != 26 {
		s = aO
		goto e
	}
	S = base.B2i32(d&127002 == 53274)
	if d&127002 == 53274 {
		s = S
		goto e
	}
	if d&131072 != 0 {
		goto N
	}
	T = 1610612736
O:
	U = S
	V = T
P:
	if V&67633151 != 0 {
		t = U
		goto d
	}
	goto a
e:
	aP = *(*int32)(unsafe.Add(a, uint32(b+8)))
	U = s
	V = aP
	goto P
N:
	T = 1879048193
	goto O
J:
	X = 1879048193
	goto K
q:
	switch u {
	case 0:
		goto Q
	default:
	case 3:
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ab
	ac = ab + 92
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b == aU {
		goto R
	}
S:
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if aV != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	if aW != 0 {
	}
	aX = *(*int32)(unsafe.Add(a, _consts[95]))
	o = aX
	v = e + 8
	w = e + 4
	goto r
Q:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto b
R:
	*(*int64)(unsafe.Add(a, uint32(ac))) = 42949672970
	goto S
s:
	aZ = m.G1
	if aZ == 2 {
		goto T
	}
	p = o
	y = v
	z = w
U:
	a7 = m.G1
	a8 = m.G1
	if a8 == 2 {
		goto V
	}
	ae = 0
W:
	if base.B2i32(a7 == 0)|base.B2i32(ae == 0) != 0 {
		goto X
	}
	af = p
Y:
	bh = m.G1
	if bh == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G1
	if br == 1 {
		ap = o
		aq = 0
		goto f
	}
	B = ag
	goto t
T:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 12
	a3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	p = a4
	y = a5
	z = a6
	goto U
aa:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ag = 0
	goto g
V:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto W
X:
	m.StepsLeft = c - 1
	bf = Fn9312(m, p, y, z)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto aa
	}
	af = bf
	goto Y
Z:
	ag = af
	goto g
u:
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	if bt != 0 {
	}
	if B != 0 {
		goto b
	}
	goto v
w:
	ah = 0
	bv = m.G1
	if bv == 2 {
		goto ab
	}
	C = 16851360
	q = ah
ac:
	bC = m.G1
	if bC == 2 {
		goto ad
	}
	aj = ah
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
ag:
	bL = m.G1
	al = 0
	if base.B2i32(bL == al)|base.B2i32(aj == al) != 0 {
		goto ah
	}
ai:
	bN = m.G1
	if bN == 0 {
		goto aj
	}
ak:
	an = 1
	bX = m.G1
	if bX == an {
		ap = B
		aq = an
		goto f
	}
	goto x
ab:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	bB = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	C = bA
	q = bB
	goto ac
al:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(am))) = C
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = q
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	goto ak
ad:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aj = bI
	goto ae
af:
	bK = m.G0
	ak = bK - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = q
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn4987(m, C, q)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = c - 1
	Fn4990(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto b
B:
	if h != 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&127007 == 53274 {
		goto am
	}
	if k&31 != 26 {
		goto h
	}
	if k&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(b))) = k & -131078
		goto a
	}
h:
	ao = b + 8
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1 & 1677197312
	goto a
am:
	*(*int32)(unsafe.Add(a, uint32(b))) = k & -204806
	goto a
C:
	m.G0 = e + 16
	goto D
}
func Fn10610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cu, cv, cw, cx, cy, d, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var bh, J, aT, bi, bj, bk, bl, bm, bn, cI, cJ, cK, cL, cM, cN, cO int32
	var h, cP, bo, bp, bq, K, c, aU, aV, y, n, i, cQ, br, cR, cS int32
	var L, cT, N, cU, bs, bt, aW, cV, bu, cW, cX, cY, cZ, c0, aX, c1 int32
	var c2, c3, X, Y, bv, c4, e, c5, c6, c7, c8, c9, da, db, O, dc int32
	var bw, dd, de, P, df, aY, dg, dh, aZ, di, a0, Z, dj, dk, bx, dl int32
	var o, dm, dn, aa, do, dp, dq, p, dr, ds, ab, dt, ac, du, a1, Q int32
	var dv, dw, dx, by, dy, dz, bz, ad, dA, bA, z, dB, ae, af, ag, ah int32
	var dC, dD, dE, dF, dG, dH, a2, dI, dJ, dK, bB, bC, dL, ai, dM, bD int32
	var bE, a3, dN, bF, dO, A, aj, dP, a4, a5, bG, bH, B, a6, dQ, a7 int32
	var dR, dS, dT, dU, dV, bI, dW, dX, bJ, bK, dY, dZ, d0, d1, d2, d3 int32
	var d4, bL, d5, d6, bM, d7, ak, al, d8, d9, bN, am, ea, bO, eb, ec int32
	var bP, a8, ed, ee, ef, eg, eh, ei, ej, bQ, ek, el, em, bR, en, f int32
	var eo, ep, bS, eq, bT, C, an, er, ao, es, et, ap, R, S, eu, ev int32
	var ew, aq, ex, bU, ey, bV, bW, ar, as, D, at, bX, ez, bY, au, av int32
	var aw, ax, ay, eA, a9, bZ, eB, az, b0, aA, aB, aC, aD, eC, q, eD int32
	var eE, eF, T, eG, eH, aE, eI, eJ, eK, eL, eM, aF, eN, eO, eP, eQ int32
	var j, E, U, b1, eR, eS, eT, eU, eV, eW, eX, ba, eY, F, eZ, e0 int32
	var b2, b3, b4, aG, aH, e1, bb, b5, e2, b6, e3, e4, e5, b7, e6, b8 int32
	var aI, aJ, e7, e8, bc, e9, b9, fa, fb, ca, cb, cc, cd, fc, fd, fe int32
	var ff, fg, fh, aK, fi, fj, fk, ce, fl, bd, fm, fn, aL, fo, aM, fp int32
	var fq, fr, fs, ft, aN, fu, fv, fw, fx, k, G, V, cf, fy, fz, fA int32
	var fB, fC, fD, fE, be, fF, H, fG, fH, cg, ch, ci, aO, aP, fI, bf int32
	var cj, fJ, ck, fK, fL, fM, cl, fN, cm, aQ, aR, fO, fP, bg, fQ, cn int32
	var fR, fS, co, cp, cq, cr, fT, fU, fV, fW, fX, fY, aS, fZ, f0, f1 int32
	var cs, f2, I, f3, f4, f5, ct, W, f6, r, s, t, u, v, w, x int32
	var f7, f8, f9, ga, gb, gc, g, gd, ge, gf int32
	var gg, gh, gi, gj int64
	l = 0
	cu = m.G1
	if cu == 2 {
		goto s
	}
	bh = l0
	J = l1
	aT = l2
	bi = l
	bj = l
	bk = l
	bl = l
	bm = l
	bn = l
t:
	cI = m.G1
	if cI == 2 {
		goto u
	}
	h = l
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	bq = bi
	K = bn
x:
	c = bh
	aU = bq
	aV = bj
	y = bk
	n = bl
	i = bm
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = m.G1
	br = 0
	if base.B2i32(cQ == br)|base.B2i32(h == br) != 0 {
		goto z
	}
	L = aU
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	N = base.B2i32(L == 0)
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	aW = L
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	ai = aW
G:
	dM = m.G1
	if dM == 0 {
		goto H
	}
	bE = ai
I:
	a3 = bE
i:
	dN = m.G1
	if dN == 0 {
		goto J
	}
	A = a3
	aj = N
K:
	dP = m.G1
	if dP == 0 {
		goto L
	}
	B = aj
	a6 = y
M:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	f = a6
O:
	eo = m.G1
	if eo == 0 {
		goto P
	}
	C = n
	an = i
Q:
	er = m.G1
	if er == 0 {
		goto R
	}
	ap = B
	R = f
	S = an
S:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	aq = ap
U:
	ex = m.G1
	if ex == 0 {
		goto V
	}
	bV = aq
	bW = C
W:
	ar = bV
	as = R
	D = bW
	at = S
e:
	if D != 0 {
		goto X
	}
	bX = c + 16
Y:
	ez = m.G1
	if ez != 0 {
		goto Z
	}
	bY = bX
aa:
	au = ar
	av = as
	aw = D
	ax = at
	ay = bY
j:
	eA = m.G1
	if eA == 0 {
		goto ab
	}
	bZ = ay
ac:
	eB = m.G1
	if eB == 0 {
		W = A
		goto c
	}
	az = bZ
	b0 = A
	aA = au
	aB = av
	aC = aw
	aD = ax
ad:
	eC = m.G1
	if eC != 0 {
		goto ae
	}
	q = 2
af:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(h == 4) != 0 {
		goto ag
	}
	T = az
ah:
	eG = m.G1
	if eG|T == 0 {
		W = q
		goto c
	}
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	bd = T
aj:
	fm = m.G1
	if fm == 0 {
		goto ak
	}
	aL = bd
al:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(h == 6) != 0 {
		goto am
	}
	I = aL
an:
	f3 = m.G1
	if f3 == 0 {
		goto ao
	}
	ct = q
ap:
	W = ct
c:
	f6 = m.G1
	if f6 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 36
	cy = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(d)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bh = cz
	J = cH
	aT = cA
	bi = cB
	bj = cC
	bk = cD
	bl = cE
	bm = cF
	bn = cG
	goto t
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = x
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 36
	m.StepsLeft = b
	return 0
u:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	h = cO
	goto v
w:
	bo = m.G0
	bp = bo - 16
	m.G0 = bp
	bq = bo
	K = bp
	goto x
z:
	m.StepsLeft = b - 1
	cR = Fn10596(m, c, J)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		r = c
		s = aU
		t = aV
		u = y
		v = n
		w = i
		x = 0
		goto a
	}
	L = cR
	goto A
B:
	N = aV
	goto C
D:
	if N != 0 {
		a3 = L
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(L+8)))
	bt = base.B2i32(bs != 10)
	if bs != 10 {
		a3 = bt
		goto i
	}
	aW = bt
	goto E
F:
	bu = 0
	cW = m.G1
	if cW == 2 {
		goto ar
	}
	X = c
	Y = J
	bv = bu
as:
	c4 = m.G1
	if c4 != 0 {
		goto at
	}
	e = 0
au:
	c5 = m.G1
	if c5 == 2 {
		goto av
	}
	O = bu
aw:
	dc = m.G1
	bw = 0
	if base.B2i32(dc == bw)|base.B2i32(O == bw) != 0 {
		goto ax
	}
	P = Y
ay:
	df = m.G1
	if df != 0 {
		goto az
	}
	aY = base.B2i32(P == 0)
aA:
	dg = m.G1
	if dg == 0 {
		goto aB
	}
	a0 = aY
	Z = P
aC:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(O == 1) != 0 {
		goto aD
	}
	o = a0
aE:
	dm = m.G1
	if dm == 0 {
		goto aF
	}
	aa = Z
aG:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(O == 2) != 0 {
		goto aH
	}
	p = aa
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	ab = e
aK:
	dt = m.G1
	if dt == 0 {
		goto aL
	}
	a1 = p
	Q = ab
aM:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(O == 3) != 0 {
		goto aN
	}
	by = a1
aO:
	dy = m.G1
	if dy == 0 {
		goto aP
	}
	bz = Q
aQ:
	ad = bz
f:
	dA = m.G1
	if dA != 0 {
		goto aR
	}
	bA = 0
aS:
	z = bA
b:
	dB = m.G1
	if dB == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = 1
	dL = m.G1
	if dL == bC {
		r = c
		s = aW
		t = N
		u = y
		v = n
		w = i
		x = bC
		goto a
	}
	ai = bB
	goto G
ar:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 12
	c0 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	X = c1
	Y = c3
	bv = c2
	goto as
d:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ah
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ae
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ag
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bB = 0
	goto k
at:
	e = bv
	goto au
av:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	O = db
	goto aw
ax:
	m.StepsLeft = b - 1
	dd = Fn10596(m, X, Y)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ae = X
		af = Y
		ag = e
		ah = 0
		goto d
	}
	P = dd
	goto ay
az:
	aY = X
	goto aA
aB:
	if aY != 0 {
		z = e
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if dh != 10 {
		z = e
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(P+12)))
	di = base.B2i32(aZ == 0)
	if aZ == 0 {
		z = e
		goto b
	}
	a0 = di
	Z = aZ
	goto aC
aD:
	m.StepsLeft = b - 1
	dk = Fn5004(m, Z, 19479944)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dl = m.G1
	if dl == bx {
		ae = a0
		af = Z
		ag = e
		ah = bx
		goto d
	}
	o = dk
	goto aE
aF:
	dn = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aa = dn
	goto aG
aH:
	m.StepsLeft = b - 1
	dp = Fn5004(m, aa, 19480008)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		ae = o
		af = aa
		ag = e
		ah = 2
		goto d
	}
	p = dp
	goto aI
aJ:
	if p == 0 {
		z = e
		goto b
	}
	gg = *(*int64)(unsafe.Add(a, uint32(p+8)))
	ds = *(*int32)(unsafe.Add(a, _consts[52]))
	gh = *(*int64)(unsafe.Add(a, uint32(ds+192)))
	ab = base.B2i32(gg == gh)
	goto aK
aL:
	if ab == 0 {
		goto aU
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p+4)))
	du = base.B2i32(ac == 2)
	if ac == 2 {
		ad = ac
		goto f
	}
	a1 = du
	Q = ac
	goto aM
aU:
	*(*int64)(unsafe.Add(a, uint32(p+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(p+4))) = 2
	ad = ab
	goto f
aN:
	m.StepsLeft = b - 1
	dw = Fn9985(m, Q)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		ae = o
		af = a1
		ag = Q
		ah = 3
		goto d
	}
	by = dw
	goto aO
aP:
	if by == 0 {
		ad = Q
		goto f
	}
	dz = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if dz != 10 {
		z = o
		goto b
	}
	bz = o
	goto aQ
aR:
	bA = ad
	goto aS
aT:
	bB = z
	goto k
H:
	bD = base.B2i32(ai == 0)
	if ai == 0 {
		az = c
		b0 = bD
		aA = N
		aB = y
		aC = n
		aD = i
		goto ad
	}
	bE = bD
	goto I
J:
	bF = 2
	if aT == 0 {
		W = bF
		goto c
	}
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	A = bF
	aj = base.B2i32(dO&1 == 0)
	goto K
L:
	if aj == 0 {
		goto aV
	}
	bG = aj
	bH = y
aW:
	au = bG
	av = bH
	aw = n
	ax = i
	ay = c + 16
	goto j
aX:
	B = a4
	a6 = a5
	goto M
aV:
	a4 = c + 96
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 != 0 {
		goto aX
	}
	bG = a4
	bH = a5
	goto aW
N:
	a7 = 0
	dR = m.G1
	if dR == 2 {
		goto aY
	}
	bJ = a7
	bK = a7
aZ:
	dY = m.G1
	if dY == 2 {
		goto a0
	}
	bL = a7
a1:
	d5 = m.G1
	if d5 == 0 {
		goto a2
	}
	ak = bJ
	al = bK
a3:
	d8 = m.G1
	if d8 == 0 {
		goto a4
	}
	am = ak
a5:
	ea = m.G1
	bO = 0
	if base.B2i32(ea == bO)|base.B2i32(bL == bO) != 0 {
		goto a6
	}
	bP = am
a7:
	a8 = bP
l:
	ed = m.G1
	if ed == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	en = m.G1
	if en == 1 {
		r = c
		s = A
		t = B
		u = a6
		v = n
		w = i
		x = 2
		goto a
	}
	f = bR
	goto O
aY:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bI)))
	dX = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	bJ = dW
	bK = dX
	goto aZ
a9:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = al
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	bR = 0
	goto m
a0:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bL = d4
	goto a1
a2:
	d6 = m.G0
	bM = d6 - 16
	m.G0 = bM
	d7 = *(*int32)(unsafe.Add(a, _consts[96]))
	ak = d7
	al = bM
	goto a3
a4:
	if ak == 0 {
		goto ba
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[97]))
	if d9 == 0 {
		a8 = ak
		goto l
	}
	m.StepsLeft = b - 1
	bN = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bN
	am = bN
	goto a5
ba:
	a8 = 20100480
	goto l
a6:
	m.StepsLeft = b - 1
	eb = Fn11049(m, am)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a9
	}
	bP = eb
	goto a7
a8:
	m.G0 = al + 16
	bR = a8
	goto m
P:
	if f == 0 {
		goto n
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if ep != 0 {
		goto n
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bS == 0 {
		au = B
		av = f
		aw = bS
		ax = i
		ay = c + 16
		goto j
	}
n:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bT = 0
	C = bT
	an = base.B2i32(eq&1 == bT)
	goto Q
R:
	if an != 0 {
		ar = B
		as = f
		D = C
		at = an
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	es = base.B2i32(ao == 0)
	if ao == 0 {
		ar = ao
		as = f
		D = C
		at = es
		goto e
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	ap = ao
	R = et
	S = K + 12
	goto S
T:
	m.StepsLeft = b - 1
	ev = Fn9298(m, ap, R, S)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		r = c
		s = A
		t = ap
		u = R
		v = C
		w = S
		x = 3
		goto a
	}
	aq = ev
	goto U
V:
	bU = base.B2i32(aq == 0)
	if aq == 0 {
		ar = bU
		as = R
		D = C
		at = S
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bV = bU
	bW = ey
	goto W
X:
	bX = D
	goto Y
Z:
	bY = c
	goto aa
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(ay+4)))
	if a9 != 0 {
		c = a9
		aU = A
		aV = au
		y = av
		n = aw
		i = ax
		goto y
	}
	bZ = a9
	goto ac
ae:
	q = b0
	goto af
ag:
	m.StepsLeft = b - 1
	eE = Fn10605(m, az, J, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		r = az
		s = q
		t = aA
		u = aB
		v = aC
		w = aD
		x = 4
		goto a
	}
	T = eE
	goto ah
ai:
	aE = 0
	eI = m.G1
	if eI == 2 {
		goto bb
	}
	j = T
	E = 19479944
	U = aE
	b1 = aE
bc:
	eR = m.G1
	if eR == 2 {
		goto bd
	}
	ba = aE
be:
	eY = m.G1
	if eY != 0 {
		goto bf
	}
	F = base.B2i32(j == 0)
bg:
	eZ = m.G1
	if eZ == 0 {
		goto bh
	}
	b4 = aE
	aG = U
	aH = F
bi:
	e1 = m.G1
	if e1 == 0 {
		goto bj
	}
bk:
	e2 = m.G1
	b6 = 0
	if base.B2i32(e2 == b6)|base.B2i32(ba == b6) != 0 {
		goto bl
	}
bm:
	e4 = m.G1
	if e4 == 0 {
		goto bn
	}
bo:
	e5 = m.G1
	if e5 == 0 {
		goto bp
	}
	aI = aG
	aJ = aH
g:
	e7 = m.G1
	if e7 == 0 {
		goto bq
	}
	bc = E
br:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(ba == 1) != 0 {
		goto bs
	}
bt:
	fb = m.G1
	if fb == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fl = m.G1
	if fl == 1 {
		r = T
		s = q
		t = aA
		u = aB
		v = aC
		w = aD
		x = 5
		goto a
	}
	bd = ce
	goto aj
bb:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(aF)))
	eO = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j = eN
	E = eO
	U = eQ
	b1 = eP
	goto bc
p:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = cd
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = j
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = cb
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	ce = 0
	goto o
bd:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	ba = eX
	goto be
bf:
	F = b1
	goto bg
bh:
	if F != 0 {
		aI = U
		aJ = F
		goto g
	}
	if j&3 != 0 {
		aI = U
		aJ = F
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if e0&31 != 12 {
		aI = U
		aJ = F
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	b3 = b2 & -2
	b4 = b3
	aG = b2
	aH = b3
	goto bi
bj:
	bb = b4
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == bb {
		goto bo
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(bb+52)))
	if b5 != 0 {
		bb = b5
		goto bv
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4999(m, aH, E)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		ca = E
		cb = aG
		cc = aH
		cd = 0
		goto p
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	b7 = j + 20
	if aG&1 != 0 {
		goto bw
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = e6
bx:
	ce = b8
	goto o
bw:
	b8 = b7
	goto bx
bq:
	e8 = *(*int32)(unsafe.Add(a, uint32(E)))
	bc = e8
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5000(m, j, bc)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	fa = m.G1
	if fa == b9 {
		ca = bc
		cb = aI
		cc = aJ
		cd = b9
		goto p
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	fn = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	aL = fn
	goto al
am:
	aM = 0
	fp = m.G1
	if fp == 2 {
		goto by
	}
	k = aL
	G = 19480008
	V = aM
	cf = aM
bz:
	fy = m.G1
	if fy == 2 {
		goto bA
	}
	be = aM
bB:
	fF = m.G1
	if fF != 0 {
		goto bC
	}
	H = base.B2i32(k == 0)
bD:
	fG = m.G1
	if fG == 0 {
		goto bE
	}
	ci = aM
	aO = V
	aP = H
bF:
	fI = m.G1
	if fI == 0 {
		goto bG
	}
bH:
	fJ = m.G1
	ck = 0
	if base.B2i32(fJ == ck)|base.B2i32(be == ck) != 0 {
		goto bI
	}
bJ:
	fL = m.G1
	if fL == 0 {
		goto bK
	}
bL:
	fM = m.G1
	if fM == 0 {
		goto bM
	}
	aQ = aO
	aR = aP
h:
	fO = m.G1
	if fO == 0 {
		goto bN
	}
	bg = G
bO:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(be == 1) != 0 {
		goto bP
	}
bQ:
	fS = m.G1
	if fS == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f2 = m.G1
	if f2 == 1 {
		r = aL
		s = q
		t = aA
		u = aB
		v = aC
		w = aD
		x = 6
		goto a
	}
	I = cs
	goto an
by:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 16
	ft = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	fv = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	k = fu
	G = fv
	V = fx
	cf = fw
	goto bz
r:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cr
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = k
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = cp
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 16
	cs = 0
	goto q
bA:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	be = fE
	goto bB
bC:
	H = cf
	goto bD
bE:
	if H != 0 {
		aQ = V
		aR = H
		goto h
	}
	if k&3 != 0 {
		aQ = V
		aR = H
		goto h
	}
	fH = *(*int32)(unsafe.Add(a, uint32(k)))
	if fH&31 != 12 {
		aQ = V
		aR = H
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k+16)))
	ch = cg & -2
	ci = ch
	aO = cg
	aP = ch
	goto bF
bG:
	bf = ci
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == bf {
		goto bL
	}
	cj = *(*int32)(unsafe.Add(a, uint32(bf+52)))
	if cj != 0 {
		bf = cj
		goto bS
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4999(m, aP, G)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		co = G
		cp = aO
		cq = aP
		cr = 0
		goto r
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	cl = k + 20
	if aO&1 != 0 {
		goto bT
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = fN
bU:
	cs = cm
	goto q
bT:
	cm = cl
	goto bU
bN:
	fP = *(*int32)(unsafe.Add(a, uint32(G)))
	bg = fP
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5000(m, k, bg)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fR = m.G1
	if fR == cn {
		co = bg
		cp = aQ
		cq = aR
		cr = cn
		goto r
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if I == 0 {
		W = q
		goto c
	}
	gi = *(*int64)(unsafe.Add(a, uint32(I+8)))
	f4 = *(*int32)(unsafe.Add(a, _consts[52]))
	gj = *(*int64)(unsafe.Add(a, uint32(f4+192)))
	if gi != gj {
		goto bV
	}
bW:
	f5 = *(*int32)(unsafe.Add(a, uint32(I)))
	ct = f5
	goto ap
bV:
	*(*int64)(unsafe.Add(a, uint32(I+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 2
	goto bW
aq:
	m.G0 = K + 16
	m.StepsLeft = b
	return W
}
func Fn10658(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, b2, b3, b4, b5, b6, r, b7, b8, b9, ca, cb, c, ad, ba, bb int32
	var ae, cc, cd, ce, cf, cg, ch, ci, e, cj, bc, z, A, af, n, ck int32
	var bd, cl, cm, l, cn, co, B, f, cp, cq, be, ag, ah, ai, cr, bf int32
	var cs, ct, s, cu, C, cv, cw, cx, cy, cz, D, cA, cB, cC, cD, aj int32
	var bg, ak, al, cE, cF, cG, cH, cI, cJ, cK, E, cL, cM, F, G, p int32
	var cN, bh, cO, cP, H, cQ, bi, cR, I, J, cS, cT, bj, cU, K, cV int32
	var cW, cX, bk, cY, bl, am, an, ao, ap, cZ, c0, c1, c2, c3, c4, L int32
	var c5, c6, c7, bm, c8, N, c9, bn, aq, t, da, bo, db, dc, dd, de int32
	var df, ar, dg, dh, di, O, o, bp, dj, dk, dl, dm, dn, do, dp, P int32
	var dq, dr, as, d, ds, bq, at, dt, br, du, dv, Q, dw, dx, dy, R int32
	var dz, dA, bs, dB, au, dC, S, av, dD, dE, dF, bt, dG, aw, ax, ay int32
	var dH, dI, dJ, dK, dL, dM, az, dN, dO, dP, bu, dQ, T, dR, dS, dT int32
	var dU, dV, dW, aA, dX, dY, dZ, U, aB, aC, d0, d1, d2, d3, d4, d5 int32
	var d6, aD, d7, bv, d8, d9, aE, ea, bw, eb, ec, bx, by, ed, ee, ef int32
	var eg, eh, ei, aF, ej, ek, el, em, en, g, aG, eo, ep, V, bz, eq int32
	var er, es, bA, et, aH, aI, bB, bC, bD, eu, bE, bF, ev, aJ, bG, bH int32
	var ew, ex, bI, bJ, aK, aL, ey, ez, eA, u, eB, eC, eD, eE, W, eF int32
	var bK, bL, aM, eG, eH, X, eI, eJ, eK, eL, eM, eN, aN, eO, eP, eQ int32
	var Y, aO, aP, eR, eS, eT, eU, eV, eW, eX, aQ, eY, bM, eZ, e0, aR int32
	var e1, bN, e2, e3, bO, bP, e4, e5, e6, e7, e8, e9, aS, fa, fb, fc int32
	var fd, fe, bQ, aT, ff, fg, v, aU, fh, fi, bR, Z, fj, fk, fl, fm int32
	var fn, fo, aV, fp, fq, fr, aa, aW, aX, fs, ft, fu, fv, fw, fx, fy int32
	var aY, fz, bS, fA, fB, aZ, fC, bT, fD, fE, bU, bV, fF, fG, fH, fI int32
	var fJ, fK, a0, fL, fM, fN, fO, fP, q, a1, fQ, fR, ab, fS, a2, w int32
	var fT, a3, bW, fU, fV, a4, bX, fW, fX, a5, bY, fY, fZ, bZ, ac, f0 int32
	var a6, a7, b0, a8, f1, f2, f3, h, i, j, k, f4, f5, f6, f7, f8 int32
	var f9, x, ga, gb, gc int32
	var a9, b1, gd int64
	_ = fg
	y = 0
	b2 = m.G1
	if b2 == 2 {
		goto o
	}
	c = l0
	ad = l1
	ba = y
	bb = y
	ae = y
p:
	cc = m.G1
	if cc == 2 {
		goto q
	}
	e = y
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	A = ad
	af = ba
	n = bb
t:
	ck = m.G1
	bd = 0
	if base.B2i32(ck == bd)|base.B2i32(e == bd) != 0 {
		goto u
	}
	l = A
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	B = af
	f = ae
x:
	cp = m.G1
	if cp == 0 {
		goto y
	}
	ai = B
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	s = ai
D:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	N = l
F:
	c9 = m.G1
	if N != 0 {
		goto G
	}
	bn = 1
H:
	if bn == 0 {
		bL = N
		aM = s
		goto I
	}
	aq = N
	t = s
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	T = aq
L:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	en = m.G1
	if en == 0 {
		goto O
	}
	g = T
	aG = t
P:
	eo = m.G1
	ep = m.G1
	if ep != 0 {
		goto Q
	}
	V = base.B2i32(aG&16415 != 16389)
R:
	if V != 0 {
		goto S
	}
	bz = 1
T:
	if bz != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	aL = V
X:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 6) != 0 {
		goto Y
	}
	u = aL
Z:
	eB = m.G1
	if base.B2i32(eB == 0)&base.B2i32(u != 10) != 0 {
		bQ = g
		aT = u
		goto aa
	}
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	W = u
ac:
	eF = m.G1
	if W != 0 {
		goto ad
	}
	bK = 1
ae:
	if bK == 0 {
		v = g
		aU = W
		goto af
	}
	bL = g
	aM = W
I:
	eG = m.G1
	if eG == 0 {
		goto ag
	}
	X = bL
ah:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	fe = m.G1
	if fe == 0 {
		goto ak
	}
	bQ = X
	aT = aM
aa:
	ff = m.G1
	if ff == 0 {
		goto al
	}
	v = bQ
	aU = aT
af:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	Z = v
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	q = Z
	a1 = aU
d:
	fQ = m.G1
	if fQ == 0 {
		goto ar
	}
	b0 = q
	a8 = a1
as:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	f3 = m.G1
	if f3 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	b8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b7
	ad = cb
	ba = b8
	bb = b9
	ae = ca
	goto p
a:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = k
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	m.StepsLeft = b
	return 0
q:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto r
s:
	bc = m.G0
	z = bc - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ad
	A = z + 12
	af = bc
	n = z
	goto t
u:
	m.StepsLeft = b - 1
	cl = Fn9883(m, A)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		h = A
		i = af
		j = ae
		k = 0
		goto a
	}
	l = cl
	goto v
w:
	co = *(*int32)(unsafe.Add(a, uint32(n)+12))
	B = co
	f = base.B2i32(l == 0)
	goto x
y:
	if f != 0 {
		s = B
		goto D
	}
	if base.B2i32(l&14 == 12)&base.B2i32(174 < uint32(l)) == 0 {
		aq = l
		t = B
		goto J
	}
	cq = base.B2i32(c == 0)
	if c == 0 {
		ah = cq
		goto e
	}
	be = c & 3
	if be != 0 {
		ah = be
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag&2048 == 0 {
		g = l
		aG = ag
		goto P
	}
	ah = ag
e:
	ai = ah
	goto z
A:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cs = m.G1
	if cs == bf {
		h = l
		i = ai
		j = f
		k = bf
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	C = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	aj = s
	bg = C
	ak = C
	al = C
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	E = C
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	G = aj
	p = bg
aB:
	cN = m.G1
	bh = 0
	if base.B2i32(cN == bh)|base.B2i32(E == bh) != 0 {
		goto aC
	}
	H = al
aD:
	cQ = m.G1
	if cQ == 0 {
		goto aE
	}
	I = G
	J = ak
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(E == 1) != 0 {
		goto aG
	}
	K = I
aH:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(E == 2) != 0 {
		goto aI
	}
	bk = K
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		h = l
		i = s
		j = f
		k = 2
		goto a
	}
	N = bm
	goto F
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = cA
	bg = cD
	ak = cB
	al = cC
	goto ax
b:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ap
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ao
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	bm = 0
	goto f
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto az
aA:
	cM = m.G0
	F = cM - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	G = F + 12
	p = F
	goto aB
aC:
	m.StepsLeft = b - 1
	cO = Fn9488(m, G)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		am = G
		an = ak
		ao = al
		ap = 0
		goto b
	}
	H = cO
	goto aD
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	I = bi
	J = cR
	goto aF
aG:
	m.StepsLeft = b - 1
	cT = Fn4486(m, I)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cU = m.G1
	if cU == bj {
		am = I
		an = J
		ao = H
		ap = bj
		goto b
	}
	K = cT
	goto aH
aI:
	m.StepsLeft = b - 1
	cW = Fn9853(m, H, J, K, 0)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		am = K
		an = J
		ao = H
		ap = 2
		goto b
	}
	bk = cW
	goto aJ
aK:
	bl = 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + bl
	m.G0 = p + 16
	bm = base.B2i32(bk == bl)
	goto f
G:
	bn = c9
	goto H
K:
	bo = 0
	db = m.G1
	if db == 2 {
		goto aL
	}
	O = 16820319
	o = 30
	bp = bo
aM:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	P = bo
aO:
	dq = m.G1
	if dq == 0 {
		goto aP
	}
	d = bp
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
	at = O
aS:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(P == br) != 0 {
		goto aT
	}
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	Q = at
g:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	R = Q
aX:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(P == 1) != 0 {
		goto aY
	}
	au = R
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	S = au
	av = o
a1:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(P == 2) != 0 {
		goto a2
	}
	bt = S
a3:
	dG = m.G1
	if dG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dQ = m.G1
	if dQ == 1 {
		h = aq
		i = t
		j = f
		k = 3
		goto a
	}
	T = bu
	goto L
aL:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	dh = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	di = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	O = dg
	o = di
	bp = dh
	goto aM
c:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ay
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aw
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = d
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bu = 0
	goto h
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	P = dp
	goto aO
aP:
	dr = m.G0
	as = dr - 32
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 1610612736
	d = as
	goto aQ
aR:
	if O != 0 {
		Q = O
		goto g
	}
	bq = 17014558
	if o == 0 {
		Q = bq
		goto g
	}
	at = bq
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn4995(m, 16909577, 755, 16820398, 16952808)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aw = at
		ax = o
		ay = 0
		goto c
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	dx = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dx
	dy = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(dy)
	R = d + 4
	goto aX
aY:
	m.StepsLeft = b - 1
	dA = Fn9392(m, R)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dB = m.G1
	if dB == bs {
		aw = R
		ax = o
		ay = bs
		goto c
	}
	au = dA
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = au
	S = d + 4
	av = d + 30
	goto a1
a2:
	m.StepsLeft = b - 1
	dE = Fn9366(m, 20117808, S, av)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aw = S
		ax = av
		ay = 2
		goto c
	}
	bt = dE
	goto a3
a4:
	m.G0 = d + 32
	bu = bt
	goto h
M:
	dS = m.G1
	if dS == 2 {
		goto a5
	}
	U = T
	aB = c
	aC = t
a6:
	d0 = m.G1
	if d0 == 2 {
		goto a7
	}
	aD = 0
a8:
	d7 = m.G1
	bv = 0
	if base.B2i32(d7 == bv)|base.B2i32(aD == bv) != 0 {
		goto a9
	}
	aE = U
ba:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aD == 1) != 0 {
		goto bb
	}
bc:
	ec = m.G1
	if ec == 0 {
		goto bd
	}
be:
	em = m.G1
	if em == 1 {
		h = T
		i = t
		j = f
		k = 4
		goto a
	}
	goto N
a5:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(aA)))
	dY = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	U = dX
	aB = dY
	aC = dZ
	goto a6
i:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = by
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bx
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto be
a7:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	aD = d6
	goto a8
a9:
	m.StepsLeft = b - 1
	d8 = Fn5017(m, U, aB, aC)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		bx = U
		by = 0
		goto i
	}
	aE = d8
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5130(m, aE)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eb = m.G1
	if eb == bw {
		bx = aE
		by = bw
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	V = aG
	goto R
S:
	bz = eo
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 5) != 0 {
		goto bf
	}
bg:
	goto V
bf:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		h = g
		i = V
		j = f
		k = 5
		goto a
	}
	goto bg
W:
	a9 = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if a9 == 0 {
		goto bh
	}
	ev = m.G0
	aJ = ev - 16
	m.G0 = aJ
	bG = *(*int32)(unsafe.Add(a, _consts[4]))
	if bG == 0 {
		goto bi
	}
	bI = bG
bj:
	b1 = *(*int64)(unsafe.Add(a, uint32(bI+8)))
	m.G0 = aJ + 16
	bJ = base.B2i32(base.B2i32(a9 == b1) == 0)
	if base.B2i32(a9 == b1) == 0 {
		q = g
		a1 = bJ
		goto d
	}
	aK = bJ
j:
	aL = aK
	goto X
bh:
	bA = *(*int32)(unsafe.Add(a, _consts[4]))
	if bA != 0 {
		aK = bA
		goto j
	}
	et = m.G0
	aH = 16
	aI = et - aH
	m.G0 = aI
	m.StepsLeft = b - 1
	bB = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	eu = *(*int32)(unsafe.Add(a, uint32(bC+aH)))
	bE = *(*int32)(unsafe.Add(a, uint32(eu+32)))
	m.G0 = aI + aH
	bF = base.B2i32(bE == bD)
	if bE == bD {
		aK = bF
		goto j
	}
	q = g
	a1 = bF
	goto d
bi:
	m.StepsLeft = b - 1
	bH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bH
	ew = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew+12)))
	bI = ex
	goto bj
Y:
	m.StepsLeft = b - 1
	ez = Fn10551(m, c, g, 10)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = g
		i = aL
		j = f
		k = 6
		goto a
	}
	u = ez
	goto Z
ab:
	m.StepsLeft = b - 1
	eD = Fn10654(m, c, g)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = g
		i = u
		j = f
		k = 7
		goto a
	}
	W = eD
	goto ac
ad:
	bK = eF
	goto ae
ag:
	eH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	X = eH
	goto ah
ai:
	eJ = m.G1
	if eJ == 2 {
		goto bk
	}
	Y = 16820073
	aO = c
	aP = X
bl:
	eR = m.G1
	if eR == 2 {
		goto bm
	}
	aQ = 0
bn:
	eY = m.G1
	bM = 0
	if base.B2i32(eY == bM)|base.B2i32(aQ == bM) != 0 {
		goto bo
	}
	aR = Y
bp:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bq
	}
br:
	e3 = m.G1
	if e3 == 0 {
		goto bs
	}
bt:
	fd = m.G1
	if fd == 1 {
		h = X
		i = aM
		j = f
		k = 8
		goto a
	}
	goto aj
bk:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 12
	eN = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(aN)))
	eP = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	Y = eO
	aO = eP
	aP = eQ
	goto bl
k:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bP
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	goto bt
bm:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	aQ = eX
	goto bn
bo:
	m.StepsLeft = b - 1
	eZ = Fn9404(m, Y)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bO = Y
		bP = 0
		goto k
	}
	aR = eZ
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn10591(m, aR, aO, aP)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e2 = m.G1
	if e2 == bN {
		bO = aR
		bP = bN
		goto k
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	fg = 20083008
	gd = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, _consts[98])) = gd + 1
	m.G0 = n + 16
	m.StepsLeft = b
	return aT
am:
	if v&1 != 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	fi = Fn9868(m, v)
	a = m.M
	b = m.StepsLeft
	bR = fi
bv:
	Z = bR
	goto an
bu:
	bR = v<<8 | 14
	goto bv
ao:
	fk = m.G1
	if fk == 2 {
		goto bw
	}
	aa = 16819949
	aW = c
	aX = Z
bx:
	fs = m.G1
	if fs == 2 {
		goto by
	}
	aY = 0
bz:
	fz = m.G1
	bS = 0
	if base.B2i32(fz == bS)|base.B2i32(aY == bS) != 0 {
		goto bA
	}
	aZ = aa
bB:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aY == 1) != 0 {
		goto bC
	}
bD:
	fE = m.G1
	if fE == 0 {
		goto bE
	}
bF:
	fO = m.G1
	if fO == 1 {
		h = Z
		i = aU
		j = f
		k = 9
		goto a
	}
	goto ap
bw:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 12
	fo = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	fq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aa = fp
	aW = fq
	aX = fr
	goto bx
l:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = bV
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bU
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 12
	goto bF
by:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	aY = fy
	goto bz
bA:
	m.StepsLeft = b - 1
	fA = Fn9404(m, aa)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bU = aa
		bV = 0
		goto l
	}
	aZ = fA
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn10591(m, aZ, aW, aX)
	a = m.M
	b = m.StepsLeft
	bT = 1
	fD = m.G1
	if fD == bT {
		bU = aZ
		bV = bT
		goto l
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fR = *(*int32)(unsafe.Add(a, _consts[99]))
	ab = 0
	fS = m.G0
	a2 = fS - 16
	if 174 < uint32(q) {
		goto bG
	}
	w = q
bH:
	if w == 0 {
		a6 = ab
		goto m
	}
	fT = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(fT) <= uint32(w) {
		a6 = ab
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = a3
	bW = a3 + 20
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(a3+16))))
	if fU&1 == 0 {
		goto bI
	}
	a4 = bW
bJ:
	bX = int32(uint32(w) >> 9)
	fW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(fW) <= uint32(bX) {
		ac = ab
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(fX+bX<<2)))
	if a5 == 0 {
		ac = ab
		goto n
	}
	bY = a5 + 20
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a5+16))))
	if fY&1 == 0 {
		goto bK
	}
	bZ = bY
bL:
	ac = bZ + w&511<<3 + 8
n:
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a2 + 12
	if ac == 0 {
		goto bM
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	a6 = f0
m:
	a7 = a6
bN:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	b0 = a7
	a8 = fR
	goto as
bG:
	w = int32(uint32(q) >> 4)
	goto bH
bI:
	fV = *(*int32)(unsafe.Add(a, uint32(bW)))
	a4 = fV
	goto bJ
bK:
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = fZ
	goto bL
bM:
	a7 = 0
	goto bN
at:
	m.StepsLeft = b - 1
	Fn4959(m, a8, 16821045, n)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = b0
		i = a8
		j = f
		k = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, bW, bX, bY, bZ, b0, t, b1, b2, b3, b4, b5, b6, au, u, F int32
	var a7, av, a8, b7, b8, b9, ca, cb, cc, cd, p, ce, cf, a9, cg, P int32
	var f, ch, aw, ci, ba, bb, bc, bd, q, k, be, ax, cj, bf, c, ay int32
	var ck, Q, cl, cm, R, bg, az, S, v, cn, bh, co, G, cp, l, bi int32
	var cq, g, cr, bj, cs, ct, aA, T, U, cu, bk, cv, cw, aB, cx, bl int32
	var bm, cy, h, cz, bn, bo, cA, cB, aC, V, W, cC, aD, cD, cE, cF int32
	var cG, cH, X, cI, cJ, cK, cL, H, Y, aE, aF, cM, cN, cO, cP, cQ int32
	var cR, cS, Z, cT, bp, cU, cV, r, cW, aa, cX, bq, br, aG, cY, cZ int32
	var bs, c0, aH, c1, aI, c2, c3, c4, aJ, aK, aL, aM, c5, c6, c7, c8 int32
	var c9, da, ab, db, dc, dd, aN, bt, de, aO, df, e, d, dg, ac, dh int32
	var aP, di, dj, ad, dk, dl, ae, dm, dn, do, bu, I, af, dp, bv, bw int32
	var bx, by, dq, ag, ah, dr, bz, aQ, ai, bA, bB, bC, bD, ds, dt, J int32
	var aj, ak, aR, aS, du, aT, dv, dw, dx, dy, dz, al, dA, dB, dC, dD int32
	var s, am, bE, aU, dE, dF, dG, dH, dI, dJ, dK, aV, dL, dM, an, dN int32
	var bF, dO, dP, i, dQ, aW, dR, dS, bG, dT, dU, bH, dV, bI, bJ, bK int32
	var dW, dX, dY, dZ, d0, d1, ao, d2, d3, d4, aX, d5, aY, d6, w, d7 int32
	var d8, d9, ea, eb, n, ec, ed, ee, ef, eg, eh, ei, ej, x, j, K int32
	var ap, aq, aZ, bL, a0, ek, el, em, en, eo, ep, eq, ar, er, bM, L int32
	var es, as, et, bN, bO, bP, eu, ev, N, ew, ex, bQ, bR, ey, ez, bS int32
	var eA, a1, eB, a2, eC, bT, eD, eE, bU, eF, a3, a4, a5, eG, eH, eI int32
	var eJ, eK, eL, o, eM, eN, eO, a6, eP, bV, at, eQ, y, z, A, B int32
	var C, D, eR, eS, eT, eU, eV, eW, E, eX, eY, eZ int32
	O = 0
	bW = m.G1
	if bW == 2 {
		goto p
	}
	au = l0
	u = l1
	F = l2
	a7 = O
	av = O
	a8 = O
q:
	b7 = m.G1
	if b7 == 2 {
		goto r
	}
	p = O
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	P = a7
	f = a8
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	ba = au
	bb = F
	bc = P
w:
	bd = ba
	q = u
	k = bb
	be = bc
	ax = av
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto y
	}
	c = bd
	ay = be
z:
	ck = m.G1
	if ck == 0 {
		goto A
	}
	S = ay
	v = ax
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	G = S
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	T = G
	U = v
F:
	cu = m.G1
	bk = 0
	if base.B2i32(cu == bk)|base.B2i32(p == bk) != 0 {
		goto G
	}
	aB = T
H:
	cx = m.G1
	if cx == 0 {
		I = aB
		af = U
		goto l
	}
	bl = aB
	bm = U
I:
	cy = m.G1
	if cy == 0 {
		goto J
	}
	V = bl
	W = bm
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	aO = V
M:
	df = m.G1
	if df == 0 {
		I = aO
		af = W
		goto l
	}
	e = aO
	d = W
a:
	dg = m.G1
	if dg != 0 {
		goto N
	}
	ac = f + 12
O:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	ad = ac
Q:
	dk = m.G1
	if dk == 0 {
		goto R
	}
	ae = d
S:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	bu = ad
U:
	I = bu
	af = ae
l:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	bw = I
W:
	bx = bw
	by = af
X:
	dq = m.G1
	if dq == 0 {
		goto Y
	}
Z:
	ag = bx
	ah = by
m:
	dr = m.G1
	if dr == 0 {
		goto aa
	}
	bB = c
	bC = q
	bD = k
ab:
	ds = m.G1
	if ds == 0 {
		goto ac
	}
	J = bB
	aj = bC
	ak = bD
	aR = ag
	aS = ah
ad:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(p == 4) != 0 {
		goto ae
	}
	aY = aj
af:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(p == 5) != 0 {
		goto ag
	}
	bV = J
ah:
	at = bV
d:
	eQ = m.G1
	if eQ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = b1
	u = b6
	F = b2
	a7 = b3
	av = b4
	a8 = b5
	goto q
b:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = D
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = f
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 24
	m.StepsLeft = b
	return 0
r:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	p = cd
	goto s
t:
	cf = m.G0
	a9 = cf - 16
	m.G0 = a9
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	P = cg & 8
	f = a9
	goto u
v:
	if P != 0 {
		J = au
		aj = u
		ak = F
		aR = P
		aS = av
		goto ad
	}
	if u == 0 {
		goto aj
	}
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aw
	ci = base.B2i32(u-1 <= 0)
	if u-1 <= 0 {
		at = aw
		goto d
	}
	ba = aw
	bb = F + 4
	bc = ci
	goto w
aj:
	at = 2
	goto d
y:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	c = bf
	ay = base.B2i32(bf&1 == 0)
	goto z
A:
	if ay != 0 {
		az = ax
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cl = base.B2i32(Q&1 == 0)
	if Q&1 == 0 {
		az = cl
		goto e
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	R = cm & 1
	if R != 0 {
		az = R
		goto e
	}
	bg = base.B2i32(Q < c)
	if Q < c {
		bx = bg
		by = R
		goto X
	}
	ag = bg
	ah = R
	goto m
e:
	S = base.B2i32(c == 0)
	v = az
	goto B
C:
	if S != 0 {
		e = S
		d = v
		goto a
	}
	bh = c & 3
	if bh != 0 {
		e = bh
		d = v
		goto a
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	G = co&31 - 4
	goto D
E:
	switch G {
	case 0:
		bl = G
		bm = v
		goto I
	case 1:
	default:
		e = G
		d = v
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bi = *(*int32)(unsafe.Add(a, _consts[40]))
	cq = base.B2i32(l != bi)
	if l != bi {
		e = cq
		d = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		e = g
		d = l
		goto a
	}
	if g&3 != 0 {
		e = g
		d = l
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if cr&31 != 5 {
		e = g
		d = l
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cs = base.B2i32(bj != l)
	if bj != l {
		e = g
		d = cs
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	aA = ct & 4
	if aA != 0 {
		e = g
		d = aA
		goto a
	}
	T = g
	U = aA
	goto F
G:
	m.StepsLeft = b - 1
	cv = Fn9531(m, c, T)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		y = c
		z = q
		A = k
		B = T
		C = U
		D = 0
		goto b
	}
	aB = cv
	goto H
J:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cz = base.B2i32(h == 0)
	if h == 0 {
		e = h
		d = cz
		goto a
	}
	bn = h & 3
	if bn != 0 {
		e = h
		d = bn
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	cA = base.B2i32(bo&31 != 4)
	if bo&31 != 4 {
		e = h
		d = cA
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	aC = cB & 2
	if aC != 0 {
		e = h
		d = aC
		goto a
	}
	V = h
	W = aC
	goto K
L:
	aD = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	H = c
	Y = V
	aE = aD
	aF = aD
al:
	cM = m.G1
	if cM == 2 {
		goto am
	}
	Z = aD
an:
	cT = m.G1
	bp = 0
	if base.B2i32(cT == bp)|base.B2i32(Z == bp) != 0 {
		goto ao
	}
	r = aE
ap:
	cW = m.G1
	if cW != 0 {
		goto aq
	}
	aa = base.B2i32(r == 2)
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
	aG = H
at:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Z == 1) != 0 {
		goto au
	}
	aH = aG
av:
	c1 = m.G1
	if c1 == 0 {
		goto aw
	}
	aI = aH
ax:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(Z == 2) != 0 {
		goto ay
	}
az:
	c4 = m.G1
	if c4 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bt = 1
	de = m.G1
	if de == bt {
		y = c
		z = q
		A = k
		B = V
		C = W
		D = bt
		goto b
	}
	aO = aN
	goto M
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	H = cI
	Y = cL
	aE = cJ
	aF = cK
	goto al
g:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aM
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	aN = 0
	goto f
am:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	Z = cS
	goto an
ao:
	m.StepsLeft = b - 1
	cU = Fn7321(m, H, Y)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aJ = H
		aK = aE
		aL = aF
		aM = 0
		goto g
	}
	r = cU
	goto ap
aq:
	aa = aF
	goto ar
as:
	if aa != 0 {
		aI = H
		goto ax
	}
	bq = 0
	br = base.B2i32(r&1 == bq)
	if br != bq {
		aG = br
		goto at
	}
	aN = r >> 1
	goto f
au:
	m.StepsLeft = b - 1
	cZ = Fn7322(m, r)
	a = m.M
	b = m.StepsLeft
	bs = 1
	c0 = m.G1
	if c0 == bs {
		aJ = aG
		aK = r
		aL = aa
		aM = bs
		goto g
	}
	aH = cZ
	goto av
aw:
	aN = aH
	goto f
ay:
	m.StepsLeft = b - 1
	Fn4379(m, aI, Y, 16850887)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aJ = aI
		aK = r
		aL = aa
		aM = 2
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = e
	goto O
P:
	aP = 1
	m.StepsLeft = b - 1
	di = Fn10770(m, c, 135, aP, ac, aP)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == aP {
		y = c
		z = q
		A = k
		B = ac
		C = d
		D = 2
		goto b
	}
	ad = di
	goto Q
R:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = dl
	goto S
T:
	m.StepsLeft = b - 1
	dn = Fn4112(m, ad, c, ae)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		y = c
		z = q
		A = k
		B = ad
		C = ae
		D = 3
		goto b
	}
	bu = dn
	goto U
V:
	bv = base.B2i32(I <= 0)
	if I <= 0 {
		ag = bv
		ah = af
		goto m
	}
	bw = bv
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	goto Z
aa:
	bz = k + 4
	aQ = 1
	ai = q - aQ
	bA = base.B2i32(aQ < ai)
	if aQ < ai {
		bd = bA
		q = ai
		k = bz
		be = ag
		ax = ah
		goto x
	}
	bB = bA
	bC = ai
	bD = bz
	goto ab
ac:
	dt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = dt
	goto d
ae:
	aT = 0
	dv = m.G1
	if dv == 2 {
		goto aB
	}
	s = aj
	am = ak
	bE = aT
	aU = aT
aC:
	dE = m.G1
	if dE == 2 {
		goto aD
	}
	aV = aT
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	an = bE
aG:
	dN = m.G1
	bF = 0
	if base.B2i32(dN == bF)|base.B2i32(aV == bF) != 0 {
		goto aH
	}
	i = an
aI:
	dQ = m.G1
	if dQ != 0 {
		goto aJ
	}
	aW = base.B2i32(s <= 0)
aK:
	dR = m.G1
	if dR == 0 {
		goto aL
	}
aM:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(aV == 1) != 0 {
		goto aN
	}
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
h:
	dV = m.G1
	if dV == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d5 = m.G1
	if d5 == 1 {
		y = J
		z = aj
		A = ak
		B = aR
		C = aS
		D = 4
		goto b
	}
	aY = aX
	goto af
aB:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+4))
	s = dA
	am = dD
	bE = dB
	aU = dC
	goto aC
n:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bK
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bJ
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	aX = 0
	goto i
aD:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aV = dK
	goto aE
aF:
	dM = *(*int32)(unsafe.Add(a, _consts[22]))
	an = dM
	goto aG
aH:
	m.StepsLeft = b - 1
	dO = Fn3887(m, an, s)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		bI = an
		bJ = aU
		bK = 0
		goto n
	}
	i = dO
	goto aI
aJ:
	aW = aU
	goto aK
aL:
	if aW != 0 {
		goto h
	}
	if am == 0 {
		goto h
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3891(m, i, 0, s, am, i)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dT = m.G1
	if dT == bG {
		bI = i
		bJ = aW
		bK = bG
		goto n
	}
	goto aO
aP:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if bH&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+12))) = s
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH&-4161537 | s<<15
	aX = i
	goto i
aQ:
	aX = i
	goto i
ag:
	w = 0
	d7 = m.G1
	if d7 == 2 {
		goto aR
	}
	x = J
	j = aY
	K = 2801
	ap = w
	aq = w
	aZ = w
	bL = w
	a0 = w
aS:
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	ar = w
aU:
	er = m.G1
	if er == 0 {
		goto aV
	}
	as = bL
aW:
	et = m.G1
	bN = 0
	if base.B2i32(et == bN)|base.B2i32(ar == bN) != 0 {
		goto aX
	}
	N = as
aY:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto aZ
	}
	bQ = base.B2i32(N == 0)
a0:
	if bQ != 0 {
		goto a1
	}
	bR = 1
a2:
	if bR != 0 {
		goto a3
	}
	a2 = x
a4:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ar == 2) != 0 {
		goto a5
	}
	bU = a2
a6:
	eF = m.G1
	if eF == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		y = J
		z = aY
		A = ak
		B = aR
		C = aS
		D = 5
		goto b
	}
	bV = a6
	goto ah
aR:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 32
	eb = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(n)))
	ed = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+24))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = ec
	j = ej
	K = ed
	ap = ee
	aq = ef
	aZ = eg
	bL = eh
	a0 = ei
	goto aS
k:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = a5
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a4
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = a0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 32
	a6 = 0
	goto j
aT:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	ar = eq
	goto aU
aV:
	if j == 0 {
		goto o
	}
	if j&3 != 0 {
		goto o
	}
	L = j + 4
c:
	es = *(*int32)(unsafe.Add(a, uint32(L)))
	as = es
	goto aW
o:
	switch j {
	case 0:
		L = 20116356
		goto c
	default:
	case 2:
		goto a8
	case 6:
		goto a9
	}
	if j&1 != 0 {
		goto ba
	}
	bM = 20117852
bb:
	L = bM
	goto c
a9:
	L = 20116352
	goto c
a8:
	L = 20116348
	goto c
ba:
	bM = 20116284
	goto bb
aX:
	bO = 0
	bP = 1
	m.StepsLeft = b - 1
	eu = Fn10751(m, as, K, bO, bP)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bP {
		a3 = x
		a4 = as
		a5 = bO
		goto k
	}
	N = eu
	goto aY
aZ:
	bQ = a0
	goto a0
a1:
	bR = ew
	goto a2
a3:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(ar == 1) != 0 {
		goto bc
	}
	a1 = x
bd:
	eB = m.G1
	if eB == 0 {
		goto be
	}
	a2 = a1
	goto a4
bc:
	m.StepsLeft = b - 1
	ez = Fn10761(m, x, j, K, ap, aq, N, aZ)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eA = m.G1
	if eA == bS {
		a3 = x
		a4 = N
		a5 = bS
		goto k
	}
	a1 = ez
	goto bd
be:
	a6 = a1
	goto j
a5:
	bT = 1
	m.StepsLeft = b - 1
	eD = Fn10770(m, j, K, ap, aq, bT)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bT {
		a3 = a2
		a4 = N
		a5 = 2
		goto k
	}
	bU = eD
	goto a6
a7:
	a6 = bU
	goto j
ai:
	m.G0 = f + 16
	m.StepsLeft = b
	return at
}
func Fn10771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bV, bW, bX, bY, bZ, t, b0, b1, b2, b3, b4, b5, at, u, H int32
	var a6, au, a7, b6, b7, b8, b9, ca, cb, cc, p, cd, ce, a8, cf, R int32
	var f, cg, av, ch, a9, ba, bb, bc, q, k, bd, aw, ci, be, c, ax int32
	var cj, v, ck, cl, bf, bg, bh, ay, S, w, cm, bi, cn, I, co, l int32
	var bj, cp, g, cq, bk, cr, cs, az, T, U, ct, bl, cu, cv, aA, cw int32
	var bm, bn, cx, h, cy, bo, bp, cz, cA, aB, V, W, cB, aC, cC, cD int32
	var cE, cF, cG, X, cH, cI, cJ, cK, J, Y, aD, aE, cL, cM, cN, cO int32
	var cP, cQ, cR, Z, cS, bq, cT, cU, r, cV, aa, cW, br, bs, aF, cX int32
	var cY, bt, cZ, aG, c0, aH, c1, c2, c3, aI, aJ, aK, aL, c4, c5, c6 int32
	var c7, c8, c9, ab, da, db, dc, aM, bu, dd, aN, de, e, d, df, ac int32
	var dg, aO, dh, di, ad, dj, dk, ae, dl, dm, dn, bv, x, K, do, bw int32
	var bx, af, ag, dp, by, aP, ah, bz, bA, bB, bC, dq, dr, L, ai, aj int32
	var aQ, aR, ds, aS, dt, du, dv, dw, dx, ak, dy, dz, dA, dB, s, al int32
	var bD, aT, dC, dD, dE, dF, dG, dH, dI, aU, dJ, dK, am, dL, bE, dM int32
	var dN, i, dO, aV, dP, dQ, bF, dR, dS, bG, dT, bH, bI, bJ, dU, dV int32
	var dW, dX, dY, dZ, an, d0, d1, d2, aW, d3, aX, d4, y, d5, d6, d7 int32
	var d8, d9, n, ea, eb, ec, ed, ee, ef, eg, eh, z, j, N, ao, ap int32
	var aY, bK, aZ, ei, ej, ek, el, em, en, eo, aq, ep, bL, O, eq, ar int32
	var er, bM, bN, bO, es, et, P, eu, ev, bP, bQ, ew, ex, bR, ey, a0 int32
	var ez, a1, eA, bS, eB, eC, bT, eD, a2, a3, a4, eE, eF, eG, eH, eI int32
	var eJ, o, eK, eL, eM, a5, eN, bU, as, eO, A, B, C, D, E, F int32
	var eP, eQ, eR, eS, eT, eU, G, eV, eW, eX int32
	Q = 0
	bV = m.G1
	if bV == 2 {
		goto p
	}
	at = l0
	u = l1
	H = l2
	a6 = Q
	au = Q
	a7 = Q
q:
	b6 = m.G1
	if b6 == 2 {
		goto r
	}
	p = Q
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	R = a6
	f = a7
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	a9 = at
	ba = H
	bb = R
w:
	bc = a9
	q = u
	k = ba
	bd = bb
	aw = au
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = m.G1
	if ci == 0 {
		goto y
	}
	c = bc
	ax = bd
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	S = ax
	w = aw
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	I = S
D:
	co = m.G1
	if co == 0 {
		goto E
	}
	T = I
	U = w
F:
	ct = m.G1
	bl = 0
	if base.B2i32(ct == bl)|base.B2i32(p == bl) != 0 {
		goto G
	}
	aA = T
H:
	cw = m.G1
	if cw == 0 {
		x = aA
		K = U
		goto d
	}
	bm = aA
	bn = U
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	V = bm
	W = bn
K:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(p == 1) != 0 {
		goto L
	}
	aN = V
M:
	de = m.G1
	if de == 0 {
		x = aN
		K = W
		goto d
	}
	e = aN
	d = W
a:
	df = m.G1
	if df != 0 {
		goto N
	}
	ac = f + 12
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	ad = ac
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
	ae = d
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	bv = ad
U:
	x = bv
	K = ae
d:
	do = m.G1
	if do == 0 {
		goto V
	}
	bx = x
W:
	af = bx
	ag = K
m:
	dp = m.G1
	if dp == 0 {
		goto X
	}
	bA = c
	bB = q
	bC = k
Y:
	dq = m.G1
	if dq == 0 {
		goto Z
	}
	L = bA
	ai = bB
	aj = bC
	aQ = af
	aR = ag
aa:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 4) != 0 {
		goto ab
	}
	aX = ai
ac:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(p == 5) != 0 {
		goto ad
	}
	bU = L
ae:
	as = bU
e:
	eO = m.G1
	if eO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	at = b0
	u = b5
	H = b1
	a6 = b2
	au = b3
	a7 = b4
	goto q
b:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = F
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = A
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = f
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	m.StepsLeft = b
	return 0
r:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	p = cc
	goto s
t:
	ce = m.G0
	a8 = ce - 16
	m.G0 = a8
	cf = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	R = cf & 8
	f = a8
	goto u
v:
	if R != 0 {
		L = at
		ai = u
		aj = H
		aQ = R
		aR = au
		goto aa
	}
	if u == 0 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	ch = base.B2i32(u-1 <= 0)
	if u-1 <= 0 {
		as = av
		goto e
	}
	a9 = av
	ba = H + 4
	bb = ch
	goto w
ag:
	as = 2
	goto e
y:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	c = be
	ax = base.B2i32(be&1 == 0)
	goto z
A:
	if ax != 0 {
		ay = aw
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = base.B2i32(v&1 == 0)
	if v&1 == 0 {
		ay = ck
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	bf = cl & 1
	if bf != 0 {
		ay = bf
		goto f
	}
	bg = base.B2i32(v < c)
	if v < c {
		af = v
		ag = bg
		goto m
	}
	if c < v {
		goto ah
	}
	bh = 0
ai:
	x = bh
	K = bg
	goto d
f:
	S = base.B2i32(c == 0)
	w = ay
	goto B
ah:
	bh = -1
	goto ai
C:
	if S != 0 {
		e = S
		d = w
		goto a
	}
	bi = c & 3
	if bi != 0 {
		e = bi
		d = w
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	I = cn&31 - 4
	goto D
E:
	switch I {
	case 0:
		bm = I
		bn = w
		goto I
	case 1:
	default:
		e = I
		d = w
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bj = *(*int32)(unsafe.Add(a, _consts[40]))
	cp = base.B2i32(l != bj)
	if l != bj {
		e = cp
		d = l
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if g == 0 {
		e = g
		d = l
		goto a
	}
	if g&3 != 0 {
		e = g
		d = l
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	if cq&31 != 5 {
		e = g
		d = l
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cr = base.B2i32(bk != l)
	if bk != l {
		e = g
		d = cr
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	az = cs & 4
	if az != 0 {
		e = g
		d = az
		goto a
	}
	T = g
	U = az
	goto F
G:
	m.StepsLeft = b - 1
	cu = Fn9531(m, c, T)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		A = c
		B = q
		C = k
		D = T
		E = U
		F = 0
		goto b
	}
	aA = cu
	goto H
J:
	h = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cy = base.B2i32(h == 0)
	if h == 0 {
		e = h
		d = cy
		goto a
	}
	bo = h & 3
	if bo != 0 {
		e = h
		d = bo
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	cz = base.B2i32(bp&31 != 4)
	if bp&31 != 4 {
		e = h
		d = cz
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	aB = cA & 2
	if aB != 0 {
		e = h
		d = aB
		goto a
	}
	V = h
	W = aB
	goto K
L:
	aC = 0
	cC = m.G1
	if cC == 2 {
		goto aj
	}
	J = c
	Y = V
	aD = aC
	aE = aC
ak:
	cL = m.G1
	if cL == 2 {
		goto al
	}
	Z = aC
am:
	cS = m.G1
	bq = 0
	if base.B2i32(cS == bq)|base.B2i32(Z == bq) != 0 {
		goto an
	}
	r = aD
ao:
	cV = m.G1
	if cV != 0 {
		goto ap
	}
	aa = base.B2i32(r == 2)
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	aF = J
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(Z == 1) != 0 {
		goto at
	}
	aG = aF
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
	aH = aG
aw:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(Z == 2) != 0 {
		goto ax
	}
ay:
	c3 = m.G1
	if c3 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = 1
	dd = m.G1
	if dd == bu {
		A = c
		B = q
		C = k
		D = V
		E = W
		F = bu
		goto b
	}
	aN = aM
	goto M
aj:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(X)))
	cI = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	J = cH
	Y = cK
	aD = cI
	aE = cJ
	goto ak
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aL
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aK
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	aM = 0
	goto g
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	Z = cR
	goto am
an:
	m.StepsLeft = b - 1
	cT = Fn7321(m, J, Y)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		aI = J
		aJ = aD
		aK = aE
		aL = 0
		goto h
	}
	r = cT
	goto ao
ap:
	aa = aE
	goto aq
ar:
	if aa != 0 {
		aH = J
		goto aw
	}
	br = 0
	bs = base.B2i32(r&1 == br)
	if bs != br {
		aF = bs
		goto as
	}
	aM = r >> 1
	goto g
at:
	m.StepsLeft = b - 1
	cY = Fn7322(m, r)
	a = m.M
	b = m.StepsLeft
	bt = 1
	cZ = m.G1
	if cZ == bt {
		aI = aF
		aJ = r
		aK = aa
		aL = bt
		goto h
	}
	aG = cY
	goto au
av:
	aM = aG
	goto g
ax:
	m.StepsLeft = b - 1
	Fn4379(m, aH, Y, 16850887)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		aI = aH
		aJ = r
		aK = aa
		aL = 2
		goto h
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ac = e
	goto O
P:
	aO = 1
	m.StepsLeft = b - 1
	dh = Fn10770(m, c, 135, aO, ac, aO)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == aO {
		A = c
		B = q
		C = k
		D = ac
		E = d
		F = 2
		goto b
	}
	ad = dh
	goto Q
R:
	dk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = dk
	goto S
T:
	m.StepsLeft = b - 1
	dm = Fn4112(m, ad, c, ae)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		A = c
		B = q
		C = k
		D = ad
		E = ae
		F = 3
		goto b
	}
	bv = dm
	goto U
V:
	bw = base.B2i32(0 <= x)
	if 0 <= x {
		af = bw
		ag = K
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bx = bw
	goto W
X:
	by = k + 4
	aP = 1
	ah = q - aP
	bz = base.B2i32(aP < ah)
	if aP < ah {
		bc = bz
		q = ah
		k = by
		bd = af
		aw = ag
		goto x
	}
	bA = bz
	bB = ah
	bC = by
	goto Y
Z:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = dr
	goto e
ab:
	aS = 0
	dt = m.G1
	if dt == 2 {
		goto aA
	}
	s = ai
	al = aj
	bD = aS
	aT = aS
aB:
	dC = m.G1
	if dC == 2 {
		goto aC
	}
	aU = aS
aD:
	dJ = m.G1
	if dJ == 0 {
		goto aE
	}
	am = bD
aF:
	dL = m.G1
	bE = 0
	if base.B2i32(dL == bE)|base.B2i32(aU == bE) != 0 {
		goto aG
	}
	i = am
aH:
	dO = m.G1
	if dO != 0 {
		goto aI
	}
	aV = base.B2i32(s <= 0)
aJ:
	dP = m.G1
	if dP == 0 {
		goto aK
	}
aL:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aU == 1) != 0 {
		goto aM
	}
aN:
	dS = m.G1
	if dS == 0 {
		goto aO
	}
i:
	dT = m.G1
	if dT == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d3 = m.G1
	if d3 == 1 {
		A = L
		B = ai
		C = aj
		D = aQ
		E = aR
		F = 4
		goto b
	}
	aX = aW
	goto ac
aA:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(ak)))
	dz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	s = dy
	al = dB
	bD = dz
	aT = dA
	goto aB
n:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bJ
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(an))) = s
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bI
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	aW = 0
	goto j
aC:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aU = dI
	goto aD
aE:
	dK = *(*int32)(unsafe.Add(a, _consts[22]))
	am = dK
	goto aF
aG:
	m.StepsLeft = b - 1
	dM = Fn3887(m, am, s)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bH = am
		bI = aT
		bJ = 0
		goto n
	}
	i = dM
	goto aH
aI:
	aV = aT
	goto aJ
aK:
	if aV != 0 {
		goto i
	}
	if al == 0 {
		goto i
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3891(m, i, 0, s, al, i)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dR = m.G1
	if dR == bF {
		bH = i
		bI = aV
		bJ = bF
		goto n
	}
	goto aN
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if bG&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(i+12))) = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bG&-4161537 | s<<15
	aW = i
	goto j
aP:
	aW = i
	goto j
ad:
	y = 0
	d5 = m.G1
	if d5 == 2 {
		goto aQ
	}
	z = L
	j = aX
	N = 2817
	ao = y
	ap = y
	aY = y
	bK = y
	aZ = y
aR:
	ei = m.G1
	if ei == 2 {
		goto aS
	}
	aq = y
aT:
	ep = m.G1
	if ep == 0 {
		goto aU
	}
	ar = bK
aV:
	er = m.G1
	bM = 0
	if base.B2i32(er == bM)|base.B2i32(aq == bM) != 0 {
		goto aW
	}
	P = ar
aX:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto aY
	}
	bP = base.B2i32(P == 0)
aZ:
	if bP != 0 {
		goto a0
	}
	bQ = 1
a1:
	if bQ != 0 {
		goto a2
	}
	a1 = z
a3:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aq == 2) != 0 {
		goto a4
	}
	bT = a1
a5:
	eD = m.G1
	if eD == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eN = m.G1
	if eN == 1 {
		A = L
		B = aX
		C = aj
		D = aQ
		E = aR
		F = 5
		goto b
	}
	bU = a5
	goto ae
aQ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 32
	d9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(n)))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+28))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	z = ea
	j = eh
	N = eb
	ao = ec
	ap = ed
	aY = ee
	bK = ef
	aZ = eg
	goto aR
l:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = a4
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aZ
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 32
	a5 = 0
	goto k
aS:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aq = eo
	goto aT
aU:
	if j == 0 {
		goto o
	}
	if j&3 != 0 {
		goto o
	}
	O = j + 4
c:
	eq = *(*int32)(unsafe.Add(a, uint32(O)))
	ar = eq
	goto aV
o:
	switch j {
	case 0:
		O = 20116356
		goto c
	default:
	case 2:
		goto a7
	case 6:
		goto a8
	}
	if j&1 != 0 {
		goto a9
	}
	bL = 20117852
ba:
	O = bL
	goto c
a8:
	O = 20116352
	goto c
a7:
	O = 20116348
	goto c
a9:
	bL = 20116284
	goto ba
aW:
	bN = 0
	bO = 1
	m.StepsLeft = b - 1
	es = Fn10751(m, ar, N, bN, bO)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bO {
		a2 = z
		a3 = ar
		a4 = bN
		goto l
	}
	P = es
	goto aX
aY:
	bP = aZ
	goto aZ
a0:
	bQ = eu
	goto a1
a2:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aq == 1) != 0 {
		goto bb
	}
	a0 = z
bc:
	ez = m.G1
	if ez == 0 {
		goto bd
	}
	a1 = a0
	goto a3
bb:
	m.StepsLeft = b - 1
	ex = Fn10761(m, z, j, N, ao, ap, P, aY)
	a = m.M
	b = m.StepsLeft
	bR = 1
	ey = m.G1
	if ey == bR {
		a2 = z
		a3 = P
		a4 = bR
		goto l
	}
	a0 = ex
	goto bc
bd:
	a5 = a0
	goto k
a4:
	bS = 1
	m.StepsLeft = b - 1
	eB = Fn10770(m, j, N, ao, ap, bS)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bS {
		a2 = a1
		a3 = P
		a4 = 2
		goto l
	}
	bT = eB
	goto a5
a6:
	a5 = bT
	goto k
af:
	m.G0 = f + 16
	m.StepsLeft = b
	return as
}
func Fn10778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bl, bm, bn, bo, bp, u, bq, br, bs, bt, bu, bv, f, c, H int32
	var g, aB, aC, bw, bx, by, bz, bA, bB, bC, j, bD, bE, bF, aD, bG int32
	var bH, aE, aF, v, ac, bI, aG, aH, ad, bJ, aI, aJ, bK, bL, bM, bN int32
	var bO, ae, bP, bQ, bR, af, ag, ah, bS, bT, bU, bV, bW, bX, bY, aK int32
	var bZ, I, b0, aL, b1, b2, aM, b3, b4, b5, b6, b7, b8, b9, ai, ca int32
	var cb, cc, aN, cd, e, ce, J, cf, cg, aO, ch, K, aP, ci, cj, A int32
	var aQ, aR, L, N, ck, aj, cl, cm, cn, co, cp, O, cq, cr, cs, ct int32
	var q, P, r, aS, cu, cv, cw, cx, cy, cz, cA, ak, cB, aT, cC, al int32
	var Q, cD, aU, cE, cF, aV, cG, cH, cI, aW, cJ, cK, cL, aX, cM, cN int32
	var cO, cP, cQ, cR, R, cS, cT, cU, aY, cV, cW, w, x, cX, cY, aZ int32
	var am, an, S, cZ, c0, s, t, d, h, c1, a0, ao, c2, c3, c4, a1 int32
	var c5, a2, ap, c6, c7, c8, a3, c9, da, a4, a5, B, T, a6, a7, db int32
	var y, dc, dd, de, df, dg, C, dh, di, dj, dk, dl, a8, a9, ba, aq int32
	var U, dm, dn, do, dp, dq, dr, ds, V, dt, du, bb, dv, dw, D, W int32
	var X, dx, bc, dy, bd, dz, dA, ar, dB, Y, dC, be, Z, dD, dE, bf int32
	var dF, E, dG, bg, bh, as, at, dH, dI, dJ, bi, dK, bj, dL, au, av int32
	var aw, ax, dM, dN, dO, dP, dQ, dR, F, dS, dT, dU, bk, dV, i, dW int32
	var dX, ay, az, dY, dZ, aa, G, d0, aA, d1, d2, k, l, n, o, p int32
	var d3, d4, d5, d6, d7, d8, z, d9, ea, eb int32
	ab = 0
	bl = m.G1
	if bl == 2 {
		goto o
	}
	f = l0
	c = l1
	H = l2
	g = l3
	aB = ab
	aC = ab
p:
	bw = m.G1
	if bw == 2 {
		goto q
	}
	j = ab
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	v = aB
	ac = aC
t:
	bI = m.G1
	if bI|ac == 0 {
		goto u
	}
	ad = ac
v:
	bJ = m.G1
	aI = 0
	if base.B2i32(bJ == aI)|base.B2i32(j == aI) != 0 {
		goto w
	}
	e = v
x:
	ce = m.G1
	if ce == 0 {
		goto y
	}
	J = ad
z:
	cf = m.G1
	if cf == 0 {
		goto A
	}
	L = f
	N = J
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
D:
	cW = m.G1
	if cW == 0 {
		s = L
		t = c
		d = e
		h = N
		goto c
	}
	w = L
	x = N
d:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	an = w
	S = c
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
H:
	s = an
	t = S
	d = e
	h = x
c:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	ao = s
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	a1 = ao
N:
	c5 = m.G1
	if c5 == 0 {
		goto O
	}
	ap = a1
P:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	c8 = m.G1
	if c8 == 0 {
		goto S
	}
	a3 = ap
T:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto U
	}
	a4 = d + 16
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a4
	T = a5
	a6 = base.B2i32(a5 != 2)
V:
	if a6 != 0 {
		goto W
	}
	a7 = 1
X:
	if a7 == 0 {
		aa = B
		G = T
		goto e
	}
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(j == 5) != 0 {
		goto Y
	}
	i = T
Z:
	dW = m.G1
	if dW == 0 {
		goto aa
	}
	az = B
ab:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(j == 6) != 0 {
		goto ac
	}
ad:
	aa = az
	G = i
e:
	d0 = m.G1
	if d0 != 0 {
		goto ae
	}
	aA = H - 2
af:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
b:
	m.StepsLeft = b
	return
o:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	br = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bq
	c = bv
	H = br
	g = bs
	aB = bt
	aC = bu
	goto p
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = p
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 24
	m.StepsLeft = b
	return
q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	j = bC
	goto r
s:
	if c == 0 {
		goto j
	}
	if f == 0 {
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	if bE == c {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = 5
	if bF&aD != aD {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+1)))
	if bH&1 == 0 {
		goto f
	}
j:
	aE = f + 68
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = aF
	ac = base.B2i32(aF == 0)
	goto t
f:
	aE = c - 8
	goto ah
u:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	aH = base.B2i32(aG&126976 == 8192)
	if aG&126976 == 8192 {
		s = f
		t = c
		d = v
		h = aH
		goto c
	}
	ad = aH
	goto v
w:
	aJ = 2
	bK = m.G1
	if bK == aJ {
		goto ai
	}
	af = aJ
	ag = v
	ah = 20
aj:
	bS = m.G1
	if bS == 2 {
		goto ak
	}
	aK = 0
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	I = af
an:
	b0 = m.G1
	aL = 0
	if base.B2i32(b0 == aL)|base.B2i32(aK == aL) != 0 {
		goto ao
	}
	aM = I
ap:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cd = m.G1
	if cd == 1 {
		k = f
		l = c
		n = v
		o = ad
		p = 0
		goto a
	}
	e = aN
	goto x
ai:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ae)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = bP
	ag = bQ
	ah = bR
	goto aj
ar:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	aN = 0
	goto k
ak:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aK = bY
	goto al
am:
	I = af<<12 | 0 | 26
	goto an
ao:
	m.StepsLeft = b - 1
	b1 = Fn5522(m, ag, I, ah)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ar
	}
	aM = b1
	goto ap
aq:
	aN = aM
	goto k
y:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 2
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934594
	J = base.B2i32(c == 0)
	goto z
A:
	if J != 0 {
		w = f
		x = J
		goto d
	}
	if f == 0 {
		goto as
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	ch = base.B2i32(aO == c)
	if aO == c {
		w = f
		x = ch
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = 5
	if K&aP != aP {
		A = K
		goto l
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+1)))
	if cj&1 != 0 {
		w = f
		x = K
		goto d
	}
	A = K
l:
	aQ = A & 8
	if aQ == 0 {
		goto at
	}
	L = aQ
	N = A
	goto B
as:
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	A = cg
	goto l
at:
	aR = c - 8
	*(*int32)(unsafe.Add(a, uint32(aR))) = e
	s = aR
	t = c
	d = e
	h = A
	goto c
C:
	aj = 0
	cl = m.G1
	if cl == 2 {
		goto au
	}
	q = c
	P = -2
	r = e
	aS = aj
av:
	cu = m.G1
	if cu == 2 {
		goto aw
	}
	ak = aj
ax:
	cB = m.G1
	if cB == 0 {
		goto ay
	}
	al = aj
	Q = aS
az:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	aU = al
aB:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
aD:
	cF = m.G1
	aV = 0
	if base.B2i32(cF == aV)|base.B2i32(ak == aV) != 0 {
		goto aE
	}
g:
	cH = m.G1
	if cH == 0 {
		goto aF
	}
aG:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	cK = m.G1
	if cK == 0 {
		goto aJ
	}
h:
	aY = 1
	cV = m.G1
	if cV == aY {
		k = L
		l = c
		n = e
		o = N
		p = aY
		goto a
	}
	goto D
au:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(O)))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q = cq
	P = cr
	r = cs
	aS = ct
	goto av
m:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aX
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = Q
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	goto h
aw:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ak = cA
	goto ax
ay:
	aT = *(*int32)(unsafe.Add(a, uint32(q+4)))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+1)))
	al = base.B2i32(cC&1 == 0)
	Q = aT
	goto az
aA:
	if al != 0 {
		goto aG
	}
	aU = base.B2i32(r == 0)
	goto aB
aC:
	if aU != 0 {
		goto g
	}
	if r&3 != 0 {
		goto g
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5526(m, Q, r)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		aX = 0
		goto m
	}
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(P<<2+q))) = r
	goto h
aH:
	m.StepsLeft = b - 1
	Fn5628(m, Q)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cJ = m.G1
	if cJ == aW {
		aX = aW
		goto m
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(P<<2+q))) = r
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = cL & -9
	goto h
E:
	cY = *(*int32)(unsafe.Add(a, uint32(w+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(cY+8)))
	*(*int32)(unsafe.Add(a, uint32(w+68))) = e
	am = e & 3
	if am != 0 {
		s = am
		t = aZ
		d = e
		h = x
		goto c
	}
	an = am
	S = aZ
	goto F
G:
	m.StepsLeft = b - 1
	Fn5526(m, S, e)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = an
		l = S
		n = e
		o = x
		p = 2
		goto a
	}
	goto H
I:
	switch H {
	case 0:
	case 1:
		a1 = s
		goto N
	default:
		a3 = s
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	if g == 0 {
		goto b
	}
	a0 = g & 3
	if a0 != 0 {
		goto b
	}
	ao = a0
	goto J
K:
	m.StepsLeft = b - 1
	Fn5526(m, d, g)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		k = ao
		l = t
		n = d
		o = h
		p = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	if g == 0 {
		goto b
	}
	a2 = g & 3
	if a2 != 0 {
		goto b
	}
	ap = a2
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5526(m, d, g)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = ap
		l = t
		n = d
		o = h
		p = 4
		goto a
	}
	goto R
S:
	m.StepsLeft = b
	return
U:
	B = a3
	T = t
	a6 = h
	goto V
W:
	a7 = c9
	goto X
Y:
	y = 0
	dc = m.G1
	if dc == 2 {
		goto aK
	}
	a8 = y
	a9 = y
	ba = y
	aq = y
	U = y
aL:
	dm = m.G1
	if dm == 2 {
		goto aM
	}
	V = y
aN:
	dt = m.G1
	if dt == 0 {
		goto aO
	}
	D = a8
	W = a9
	X = ba
aP:
	dx = m.G1
	if W != 0 {
		goto aQ
	}
	bc = 1
aR:
	if bc != 0 {
		goto aS
	}
	Y = D
aT:
	dC = m.G1
	if dC == 0 {
		goto aU
	}
	Z = W
aV:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(V == 1) != 0 {
		goto aW
	}
	E = Y
aX:
	dG = m.G1
	if dG == 0 {
		goto aY
	}
	as = Z
	at = U
aZ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(V == 2) != 0 {
		goto a0
	}
	bi = aq
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
a3:
	bj = E
a4:
	dL = m.G1
	if dL == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dV = m.G1
	if dV == 1 {
		k = B
		l = T
		n = d
		o = h
		p = 5
		goto a
	}
	i = bk
	goto Z
aK:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 20
	dg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(C)))
	di = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = dh
	a9 = dl
	ba = di
	aq = dk
	U = dj
	goto aL
i:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ax
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = au
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aq
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 20
	bk = 0
	goto n
aM:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	V = ds
	goto aN
aO:
	du = m.G0
	bb = du - 16
	m.G0 = bb
	dv = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	dw = Fn5675(m, 24)
	a = m.M
	b = m.StepsLeft
	D = dv
	W = base.B2i32(dw == 0)
	X = bb
	goto aP
aQ:
	bc = dx
	goto aR
aS:
	dy = m.G1
	bd = 0
	if base.B2i32(dy == bd)|base.B2i32(V == bd) != 0 {
		goto a6
	}
	ar = D
a7:
	dB = m.G1
	if dB == 0 {
		bj = ar
		goto a4
	}
	Y = ar
	goto aT
a6:
	m.StepsLeft = b - 1
	dz = Fn5522(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		au = D
		av = W
		aw = U
		ax = 0
		goto i
	}
	ar = dz
	goto a7
aU:
	m.StepsLeft = b - 1
	be = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	Z = be
	goto aV
aW:
	m.StepsLeft = b - 1
	dE = Fn5521(m, Z, Y, 7, 24)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dF = m.G1
	if dF == bf {
		au = Y
		av = Z
		aw = U
		ax = bf
		goto i
	}
	E = dE
	goto aX
aY:
	bg = E + 20
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = E + 12
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	as = bg
	at = bh
	goto aZ
a0:
	m.StepsLeft = b - 1
	dI = Fn5619(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		au = E
		av = as
		aw = at
		ax = 2
		goto i
	}
	bi = dI
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	*(*int32)(unsafe.Add(a, uint32(as))) = bi
	goto a3
a5:
	m.G0 = X + 16
	bk = bj
	goto n
aa:
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	dX = base.B2i32(i == 0)
	if i == 0 {
		aa = dX
		G = i
		goto e
	}
	ay = i & 3
	if ay != 0 {
		aa = ay
		G = i
		goto e
	}
	az = ay
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5526(m, d, i)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = az
		l = i
		n = d
		o = h
		p = 6
		goto a
	}
	goto ad
ae:
	aA = aa
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3904(m, G, aA, g)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = aA
		l = G
		n = d
		o = h
		p = 7
		goto a
	}
	goto b
	goto b
}
func Fn11375(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bD, bE, bF, bG, bH, r, bI, bJ, bK, bL, bM, bN, c, aH, A int32
	var aI, B, C, bO, bP, bQ, bR, bS, bT, bU, e, bV, bW, aJ, s, h int32
	var bX, bY, aK, aL, I, an, t, bZ, D, aM, ao, ap, aq, b0, aN, b1 int32
	var b2, aO, i, b3, aP, b4, ar, b5, J, d, b6, b7, K, b8, L, b9 int32
	var E, ca, cb, cc, cd, ce, N, cf, cg, ch, ci, O, aQ, aR, aS, cj int32
	var ck, cl, cm, cn, co, cp, aT, cq, cr, as, aU, aV, aW, aX, aY, cs int32
	var P, ct, aZ, Q, a0, R, cu, a1, cv, a2, a3, a4, a5, a6, cw, at int32
	var au, cx, a7, av, cy, cz, cA, cB, cC, cD, cE, cF, S, cG, cH, cI int32
	var a8, cJ, a9, cK, cL, aw, cM, ba, bb, cN, T, u, cO, cP, cQ, cR int32
	var bc, cS, ax, bd, cT, cU, cV, be, cW, cX, bf, bg, f, cY, bh, cZ int32
	var c0, ay, c1, bi, c2, bj, bk, c3, bl, U, V, c4, c5, az, aA, v int32
	var w, c6, W, c7, c8, c9, da, db, X, dc, dd, de, df, g, x, F int32
	var bm, dg, dh, di, dj, dk, dl, dm, aB, dn, y, do, dp, bn, bo, bp int32
	var Y, Z, dq, aC, bq, dr, br, ds, dt, du, bs, dv, bt, aa, ab, dw int32
	var dx, aD, dy, bu, dz, dA, bv, bw, bx, by, dB, dC, dD, dE, dF, dG int32
	var ac, dH, dI, dJ, bz, dK, G, dL, dM, dN, aE, dO, ad, bA, aF, aG int32
	var dP, bB, ae, dQ, dR, dS, bC, af, ag, ah, ai, dT, H, aj, ak, al int32
	var am, dU, dV, dW, j, k, l, n, o, p, dX, dY, dZ, d0, d1, d2 int32
	var z, d3, d4, d5 int32
	_, _ = cT, cW
	q = 0
	bD = m.G1
	if bD == 2 {
		goto m
	}
	c = l0
	aH = q
	A = q
	aI = q
	B = q
	C = q
n:
	bO = m.G1
	if bO == 2 {
		goto o
	}
	e = q
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	s = aH
	h = aI
r:
	bX = m.G1
	if bX == 0 {
		goto s
	}
	I = s
	an = A
	t = B
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	ap = an
	aq = C
v:
	b0 = m.G1
	aN = 0
	if base.B2i32(b0 == aN)|base.B2i32(e == aN) != 0 {
		goto w
	}
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	aO = ap
	i = aq
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	J = I
	d = aO
B:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	K = J
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	L = K
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
H:
	a9 = L
I:
	cK = m.G1
	if cK == 0 {
		goto J
	}
	T = a9
	u = t
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 2) != 0 {
		goto L
	}
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	bj = T
	bk = u
O:
	c3 = m.G1
	if c3 == 0 {
		goto P
	}
	U = bj
	V = bk
Q:
	c4 = m.G1
	if c4 == 0 {
		goto R
	}
	aA = U
	v = V
	w = i
S:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto T
	}
	G = aA
U:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	aE = c
W:
	dO = m.G1
	if dO == 0 {
		af = aE
		ag = G
		ah = v
		ai = w
		goto b
	}
	ad = aE
	bA = G
	aF = v
	aG = w
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	ae = bA
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bC = ad
ab:
	af = bC
	ag = ae
	ah = aF
	ai = aG
b:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	H = af
	aj = ag
	ak = d
	al = ah
	am = ai
c:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 24
	bH = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bI
	aH = bN
	A = bJ
	aI = bK
	B = bL
	C = bM
	goto n
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = p
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = o
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 24
	m.StepsLeft = b
	return 0
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto p
q:
	bW = m.G0
	aJ = bW - 16
	m.G0 = aJ
	s = base.B2i32(c == 0)
	h = aJ
	goto r
s:
	if s != 0 {
		H = c
		aj = s
		ak = A
		al = B
		am = C
		goto c
	}
	if c&3 != 0 {
		H = c
		aj = s
		ak = A
		al = B
		am = C
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	if bY&31 != 12 {
		H = c
		aj = s
		ak = A
		al = B
		am = C
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	I = aL
	an = aL
	t = aK
	goto t
u:
	D = an
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = base.B2i32(D == 19482768)
	if D == 19482768 {
		aO = D
		i = aM
		goto z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ao != 0 {
		D = ao
		goto ag
	}
	ap = ao
	aq = aM
	goto v
w:
	m.StepsLeft = b - 1
	Fn4999(m, I, 19482768)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = c
		k = I
		l = ap
		n = t
		o = aq
		p = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aP = c + 20
	if t&1 == 0 {
		goto ah
	}
	ar = aP
ai:
	b5 = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	J = base.B2i32(b5&-3 == 0)
	d = ar
	goto B
ah:
	b4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	ar = b4
	goto ai
C:
	if J != 0 {
		bj = J
		bk = t
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	K = b7
	goto D
E:
	if K != 0 {
		a9 = K
		goto I
	}
	L = h + 4
	goto F
G:
	E = 0
	ca = m.G1
	if ca == 2 {
		goto aj
	}
	O = L
	aQ = E
	aR = E
	aS = E
ak:
	cj = m.G1
	if cj == 2 {
		goto al
	}
	aT = E
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	aZ = E
	Q = aQ
	a0 = aR
	R = aS
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	au = a0
aq:
	cx = m.G1
	a7 = 0
	if base.B2i32(cx == a7)|base.B2i32(aT == a7) != 0 {
		goto ar
	}
e:
	cz = m.G1
	if cz == 0 {
		goto as
	}
f:
	a8 = 1
	cJ = m.G1
	if cJ == a8 {
		j = c
		k = L
		l = d
		n = t
		o = i
		p = a8
		goto a
	}
	goto H
aj:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(N)))
	cg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cf
	aQ = ci
	aR = cg
	aS = ch
	goto ak
at:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = av
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = O
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	goto f
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aT = cp
	goto am
an:
	cr = m.G0
	as = cr - 16
	m.G0 = as
	aU = *(*int32)(unsafe.Add(a, _consts[52]))
	aV = *(*int32)(unsafe.Add(a, _consts[4]))
	if aV != 0 {
		P = aV
		goto g
	}
	m.StepsLeft = b - 1
	aW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aW
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if aY == aX {
		P = aX
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	P = cs
g:
	ct = *(*int32)(unsafe.Add(a, uint32(aU+44)))
	aZ = base.B2i32(P != ct)
	Q = as
	a0 = P
	R = aU
	goto ao
ap:
	if aZ == 0 {
		goto au
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a3 != 0 {
		at = a3
		goto h
	}
	m.StepsLeft = b - 1
	a4 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a4
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	if a6 == a5 {
		at = a5
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	at = cw
h:
	au = at
	goto aq
au:
	a1 = R + 48
	cv = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = cv + 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	goto e
ar:
	av = 0
	m.StepsLeft = b - 1
	Fn11339(m, au, R, av, av, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto at
	}
	goto e
as:
	m.G0 = Q + 16
	goto f
J:
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	if cL != 0 {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, _consts[52]))
	cM = *(*int32)(unsafe.Add(a, uint32(aw+184)))
	ba = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	if cM == ba {
		goto i
	}
	m.StepsLeft = b - 1
	Fn9964(m, aw, ba)
	a = m.M
	b = m.StepsLeft
i:
	bb = d + 12
	cN = *(*int32)(unsafe.Add(a, uint32(bb)))
	T = cN
	u = bb
	goto K
L:
	m.StepsLeft = b - 1
	Fn5864(m, T, 5139, c)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		j = c
		k = T
		l = d
		n = u
		o = i
		p = 2
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bc = cR + 60
	cS = *(*int32)(unsafe.Add(a, uint32(bc)))
	ax = cS - 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ax
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if bd&20351 != 0 {
		goto av
	}
	be = bd
aw:
	if be&96 != 0 {
		goto ax
	}
ay:
	bf = *(*int32)(unsafe.Add(a, _consts[4]))
	if bf != 0 {
		af = bf
		ag = ax
		ah = u
		ai = i
		goto b
	}
	bg = h + 4
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	cY = *(*int32)(unsafe.Add(a, uint32(f+184)))
	bh = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if cY != bh {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(f+188)))
	c0 = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cZ != c0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn9966(m, f, bh)
	a = m.M
	b = m.StepsLeft
j:
	ay = f + 48
	c1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	bi = c1 - 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi
	c2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if c2 == 0 {
		goto az
	}
aA:
	af = bg
	ag = ax
	ah = u
	ai = i
	goto b
av:
	cT = 20119424
	cU = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, _consts[102])) = cU - 1
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	be = cV
	goto aw
ax:
	cW = 20119420
	cX = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, _consts[103])) = cX - 1
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto aA
P:
	bl = *(*int32)(unsafe.Add(a, uint32(d+8)))
	U = base.B2i32(bl == 0)
	V = bl
	goto Q
R:
	if U != 0 {
		ad = c
		bA = U
		aF = V
		aG = i
		goto X
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(V+8)))
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = az
	aA = az
	v = c5
	w = az
	goto S
T:
	W = 0
	c7 = m.G1
	if c7 == 2 {
		goto aB
	}
	g = v
	x = 19480624
	F = W
	bm = W
aC:
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	aB = W
aE:
	dn = m.G1
	if dn != 0 {
		goto aF
	}
	y = base.B2i32(g == 0)
aG:
	do = m.G1
	if do == 0 {
		goto aH
	}
	bp = W
	Y = F
	Z = y
aI:
	dq = m.G1
	if dq == 0 {
		goto aJ
	}
aK:
	dr = m.G1
	br = 0
	if base.B2i32(dr == br)|base.B2i32(aB == br) != 0 {
		goto aL
	}
aM:
	dt = m.G1
	if dt == 0 {
		goto aN
	}
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
	aa = Y
	ab = Z
d:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	aD = x
aR:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(aB == 1) != 0 {
		goto aS
	}
aT:
	dA = m.G1
	if dA == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dK = m.G1
	if dK == 1 {
		j = c
		k = aA
		l = d
		n = v
		o = w
		p = 3
		goto a
	}
	G = bz
	goto U
aB:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(X)))
	dd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	de = *(*int32)(unsafe.Add(a, uint32(X)+8))
	df = *(*int32)(unsafe.Add(a, uint32(X)+12))
	g = dc
	x = dd
	F = df
	bm = de
	goto aC
l:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = by
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bw
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	bz = 0
	goto k
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aB = dm
	goto aE
aF:
	y = bm
	goto aG
aH:
	if y != 0 {
		aa = F
		ab = y
		goto d
	}
	if g&3 != 0 {
		aa = F
		ab = y
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	if dp&31 != 12 {
		aa = F
		ab = y
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bo = bn & -2
	bp = bo
	Y = bn
	Z = bo
	goto aI
aJ:
	aC = bp
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == aC {
		goto aO
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if bq != 0 {
		aC = bq
		goto aV
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4999(m, Z, x)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		bv = x
		bw = Y
		bx = Z
		by = 0
		goto l
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bs = g + 20
	if Y&1 != 0 {
		goto aW
	}
	dv = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = dv
aX:
	bz = bt
	goto k
aW:
	bt = bs
	goto aX
aQ:
	dx = *(*int32)(unsafe.Add(a, uint32(x)))
	aD = dx
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5000(m, g, aD)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dz = m.G1
	if dz == bu {
		bv = aD
		bw = aa
		bx = ab
		by = bu
		goto l
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	dM = Fn11355(m, w, G, 5138, c)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		j = c
		k = G
		l = d
		n = v
		o = w
		p = 4
		goto a
	}
	aE = dM
	goto W
Y:
	bB = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bB
	ae = bB
	goto Z
aa:
	m.StepsLeft = b - 1
	dR = Fn11355(m, ae, 0, 5138, ad)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		j = ad
		k = ae
		l = d
		n = aF
		o = aG
		p = 5
		goto a
	}
	bC = dR
	goto ab
ac:
	*(*int64)(unsafe.Add(a, uint32(d+4))) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return 10
ad:
	m.StepsLeft = b - 1
	Fn5000(m, H, 16789107)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = H
		k = aj
		l = ak
		n = al
		o = am
		p = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11486(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, be, bf, bg, bh, bi, g, bj, bk, bl, bm, bn, bo, bp, bq, c int32
	var I, ai, aj, aH, ak, al, am, br, bs, bt, bu, bv, bw, bx, A, by int32
	var J, bz, d, e, f, an, ao, aI, B, bA, K, aJ, L, n, h, bB int32
	var bC, aK, ap, N, aq, aL, bD, C, O, bE, aM, bF, bG, ar, bH, aN int32
	var as, x, bI, at, aO, P, aP, au, av, y, bJ, Q, aQ, i, R, o int32
	var bK, bL, aR, aw, S, ax, aS, aT, bM, D, T, U, bN, bO, aU, bP int32
	var ay, bQ, aV, aW, aX, az, aY, aZ, bR, z, aA, aB, a0, E, F, G int32
	var bS, V, a1, W, p, j, bT, bU, a2, aC, X, aD, a3, a4, bV, H int32
	var Y, Z, bW, bX, bY, aE, bZ, a5, aF, a6, a7, b0, q, r, s, t int32
	var u, v, w, b1, a8, b2, b3, b4, b5, b6, b7, b8, a9, b9, ca, cb int32
	var cc, cd, ce, cf, ba, cg, ch, aG, ci, bb, bc, cj, ck, cl, cm, cn int32
	var co, cp, cq, bd, cr, cs, ct, cu, cv, cw, cx, aa, ab, ac, ad, ae int32
	var af, ag, ah, cy, cz, cA, cB, cC, cD, k, cE, cF, cG int32
	_ = cj
	l = 0
	be = m.G1
	if be == 2 {
		goto c
	}
	c = l0
	I = l1
	ai = l
	aj = l
	aH = l
	ak = l
	al = l
	am = l
d:
	br = m.G1
	if br == 2 {
		goto e
	}
	A = l
f:
	by = m.G1
	if by != 0 {
		goto g
	}
	J = base.B2i32(uint32(I) < 128)
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	d = ak
	e = al
j:
	f = I
	an = ai
	ao = aj
	aI = J
	B = am
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto l
	}
	L = an
	n = ao
	h = aI
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	C = L
	O = B
o:
	bE = m.G1
	aM = 0
	if base.B2i32(bE == aM)|base.B2i32(A == aM) != 0 {
		goto p
	}
	ar = n
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
s:
	aN = C
	as = ar
	x = O
t:
	bI = m.G1
	if bI == 0 {
		goto u
	}
	aP = f
	au = aN
	av = as
	y = h
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	i = aP
	R = au
	o = av
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	D = R
	T = d
	U = e
z:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
	ay = o
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	aW = T
D:
	aX = D
	az = ay
	aY = aW
	aZ = U
E:
	bR = m.G1
	if bR == 0 {
		goto F
	}
	z = i
	aA = aX
	aB = az
	a0 = y
	E = aY
	F = aZ
	G = x
G:
	bS = m.G1
	if bS == 0 {
		goto H
	}
	W = aA
	p = aB
	j = a0
I:
	bT = m.G1
	if bT == 0 {
		goto J
	}
	H = W
	Y = E
	Z = F
K:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(A == 2) != 0 {
		goto L
	}
	aE = p
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
O:
	a5 = H
	aF = aE
	a6 = Y
	a7 = Z
P:
	b0 = m.G1
	if b0 == 0 {
		goto Q
	}
	q = z
	r = a5
	s = aF
	t = j
	u = a6
	v = a7
	w = G
a:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(A == 3) != 0 {
		goto R
	}
S:
	cx = m.G1
	if cx == 0 {
		goto T
	}
	m.StepsLeft = b
	return
c:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 32
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bj
	I = bq
	ai = bk
	aj = bl
	aH = bm
	ak = bn
	al = bo
	am = bp
	goto d
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ag
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 32
	m.StepsLeft = b
	return
e:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	A = bx
	goto f
g:
	J = aH
	goto h
i:
	if J != 0 {
		z = I
		aA = ai
		aB = aj
		a0 = J
		E = ak
		F = al
		G = am
		goto G
	}
	d = c + 8
	e = c + 4
	goto j
l:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == -1 {
		q = f
		r = an
		s = ao
		t = K
		u = d
		v = e
		w = B
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	L = base.B2i32(uint32(aJ) <= uint32(K))
	n = aJ
	h = K
	goto m
n:
	if L == 0 {
		goto U
	}
	aK = 1
	if uint32(n) <= uint32(aK) {
		goto V
	}
	ap = n
W:
	if h != 0 {
		goto X
	}
	aL = ap
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	C = aL
	O = bD
	goto o
U:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = L
	as = bC
	x = B
	goto t
V:
	ap = aK
	goto W
X:
	N = ap
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N < 0 {
		q = f
		r = N
		s = n
		t = h
		u = d
		v = e
		w = B
		goto a
	}
	aq = N << 1
	if uint32(aq) <= uint32(h) {
		N = aq
		goto Z
	}
	aL = aq
	goto Y
p:
	m.StepsLeft = b - 1
	bF = Fn5715(m, O, C, n)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aa = f
		ab = C
		ac = n
		ad = h
		ae = d
		af = e
		ag = O
		ah = 0
		goto b
	}
	ar = bF
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	at = f | -128
	*(*uint8)(unsafe.Add(a, uint32(as+h))) = uint8(at)
	aO = base.B2i32(16383 < uint32(f))
	P = int32(uint32(f) >> 7)
	if 16383 < uint32(f) {
		f = P
		an = aO
		ao = at
		aI = P
		B = x
		goto k
	}
	aP = P
	au = aO
	av = at
	y = P
	goto v
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == -1 {
		q = Q
		r = au
		s = av
		t = y
		u = d
		v = e
		w = x
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = Q
	R = base.B2i32(uint32(aQ) <= uint32(Q))
	o = aQ
	goto x
y:
	if R == 0 {
		goto aa
	}
	aR = 1
	if uint32(o) <= uint32(aR) {
		goto ab
	}
	aw = o
ac:
	if i != 0 {
		goto ad
	}
	aS = aw
ae:
	aT = c + 8
	bM = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = aS
	T = bM
	U = aT
	goto z
aa:
	bL = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aX = R
	az = bL
	aY = d
	aZ = e
	goto E
ab:
	aw = aR
	goto ac
ad:
	S = aw
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S < 0 {
		q = i
		r = S
		s = o
		t = y
		u = d
		v = e
		w = x
		goto a
	}
	ax = S << 1
	if uint32(ax) <= uint32(i) {
		S = ax
		goto af
	}
	aS = ax
	goto ae
A:
	m.StepsLeft = b - 1
	bO = Fn5715(m, T, D, o)
	a = m.M
	b = m.StepsLeft
	aU = 1
	bP = m.G1
	if bP == aU {
		aa = i
		ab = D
		ac = o
		ad = y
		ae = T
		af = U
		ag = x
		ah = aU
		goto b
	}
	ay = bO
	goto B
C:
	aV = c + 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = D
	*(*int32)(unsafe.Add(a, uint32(U))) = ay
	aW = aV
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i+az))) = uint8(y)
	m.StepsLeft = b
	return
H:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V == -1 {
		q = z
		r = aA
		s = aB
		t = V
		u = E
		v = F
		w = G
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = base.B2i32(uint32(a1) <= uint32(V))
	p = a1
	j = V
	goto I
J:
	if W == 0 {
		goto ag
	}
	a2 = 1
	if uint32(p) <= uint32(a2) {
		goto ah
	}
	aC = p
ai:
	if j != 0 {
		goto aj
	}
	a3 = aC
ak:
	a4 = c + 8
	bV = *(*int32)(unsafe.Add(a, uint32(a4)))
	H = a3
	Y = bV
	Z = a4
	goto K
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a5 = W
	aF = bU
	a6 = E
	a7 = F
	goto P
ah:
	aC = a2
	goto ai
aj:
	X = aC
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X < 0 {
		q = z
		r = X
		s = p
		t = j
		u = E
		v = F
		w = G
		goto a
	}
	aD = X << 1
	if uint32(aD) <= uint32(j) {
		X = aD
		goto al
	}
	a3 = aD
	goto ak
L:
	m.StepsLeft = b - 1
	bX = Fn5715(m, Y, H, p)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aa = z
		ab = H
		ac = p
		ad = j
		ae = Y
		af = Z
		ag = G
		ah = 2
		goto b
	}
	aE = bX
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = H
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	*(*uint8)(unsafe.Add(a, uint32(aF+j))) = uint8(z)
	m.StepsLeft = b
	return
R:
	a8 = 0
	b2 = m.G1
	if b2 == 2 {
		goto am
	}
	a9 = a8
an:
	b9 = m.G1
	if b9 == 2 {
		goto ao
	}
	ba = a8
ap:
	cg = m.G1
	if cg == 0 {
		goto aq
	}
	aG = a9
ar:
	ci = m.G1
	bb = 0
	if base.B2i32(ci == bb)|base.B2i32(ba == bb) != 0 {
		goto as
	}
at:
	cl = m.G1
	if cl == 0 {
		goto au
	}
av:
	cw = m.G1
	if cw == 1 {
		aa = q
		ab = r
		ac = s
		ad = t
		ae = u
		af = v
		ag = w
		ah = 3
		goto b
	}
	goto S
am:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	a9 = b8
	goto an
aw:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + bd
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aG
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + bd
	goto av
ao:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ba = cf
	goto ap
aq:
	ch = *(*int32)(unsafe.Add(a, _consts[54]))
	aG = ch
	goto ar
as:
	bc = 1
	m.StepsLeft = b - 1
	cj = Fn12537(m, 17003747, 33, bc, aG)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == bc {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var d, o, l, p, X, Y, D, q, r, aK, aL, aM, aN, aO, aP, aQ int32
	var s, aR, Z, aa, b, E, aS, ab, ac, aT, aU, n, aV, t, aW, aX int32
	var aY, u, v, w, x, aZ, ad, a0, ae, af, ag, ah, a1, F, a2, ai int32
	var y, a3, aj, a4, ak, a5, a6, a7, z, G, H, al, a8, A, a9, ba int32
	var bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, bl, B, I, J, K int32
	var L, N, O, am, bm, bn, bo, bp, bq, br, bs, an, bt, ao, j, ap int32
	var bu, bv, P, aq, ar, C, bw, as, bx, by, at, f, bz, bA, bB, bC int32
	var bD, bE, bF, bG, i, bH, bI, bJ, au, bK, av, bL, Q, R, S, T int32
	var U, V, W, bM, bN, bO, bP, bQ, bR, g, bS, bT, bU int32
	var bV, bW, bX, bY int64
	k = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	d = l0
	o = l1
	l = l2
	p = l3
	X = k
	Y = k
	D = k
	q = k
	r = k
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	s = k
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	b = X
	E = Y
i:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(s == ab) != 0 {
		goto j
	}
	n = E
k:
	aV = m.G1
	if aV != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ae = u
	af = v
	ag = w
	ah = x
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	z = d
	G = l
	H = ae
	al = af
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	av = z
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aB
	o = aJ
	l = aC
	p = aD
	X = aE
	Y = aF
	D = aG
	q = aH
	r = aI
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = W
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 36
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
	s = aQ
	goto g
h:
	Z = m.G0
	aa = Z - 32
	m.G0 = aa
	b = aa
	E = Z
	goto i
j:
	ac = 1
	m.StepsLeft = c - 1
	aT = Fn11978(m, d, o, ac)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == ac {
		Q = d
		R = l
		S = E
		T = D
		U = q
		V = r
		W = 0
		goto a
	}
	n = aT
	goto k
l:
	t = D
	goto m
n:
	if t != 0 {
		ae = n
		af = t
		ag = q
		ah = r
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aY = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aY
	v = d + 4
	w = d + 276
	x = aX
	goto o
p:
	m.StepsLeft = c - 1
	Fn11531(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ad = 1
	a0 = m.G1
	if a0 == ad {
		Q = d
		R = l
		S = u
		T = v
		U = w
		V = x
		W = ad
		goto a
	}
	goto q
s:
	F = d + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	ai = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ai
	y = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	aj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a3 - aj
	a4 = *(*int32)(unsafe.Add(a, uint32(d+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj - a4
	ak = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a6 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a5 + (a6 - ak)
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	bV = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	z = a7
	G = b + y
	H = ai
	al = F
	goto t
u:
	A = 0
	a9 = m.G1
	if a9 == 2 {
		goto x
	}
	B = z
	I = H
	J = A
	K = G
	L = o
	N = p
	O = b
	am = A
y:
	bm = m.G1
	if bm == 2 {
		goto z
	}
	an = A
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	j = am
	ap = A
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
E:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(an == as) != 0 {
		goto F
	}
	at = j
G:
	f = at
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bK = m.G1
	if bK == 1 {
		Q = z
		R = G
		S = H
		T = al
		U = ag
		V = ah
		W = 2
		goto a
	}
	av = au
	goto v
x:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	B = be
	I = bl
	J = bf
	K = bg
	L = bh
	N = bi
	O = bj
	am = bk
	goto y
J:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	au = 0
	goto b
z:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	an = bs
	goto A
B:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	j = ao
	ap = base.B2i32(ao == 0)
	goto C
D:
	if ap != 0 {
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j+4)))
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aq = bv - P
	ar = j + P
	C = (-12 - ar) & 3
	if uint32(aq) < uint32(C) {
		goto c
	}
	if !(uint32(aq-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = C + P + 32
		f = C + (ar + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bx = Fn11465(m, B, 32, 4)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto J
	}
	at = bx
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(J)
	bA = 115
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bA)
	bX = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bY
	au = f
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return av
}
func Fn12030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, e, k, i, aa, ab, al, ac, am, o, p, q int32
	var r, s, t, a3, a4, a5, a6, a7, a8, a9, n, ba, an, ao, b, ad int32
	var bb, ap, aq, bc, bd, l, be, u, bf, bg, bh, v, w, x, y, bi int32
	var ar, bj, as, at, au, av, bk, bl, aw, bm, ax, bn, ay, az, z, A int32
	var B, C, D, E, F, G, bo, H, bp, bq, j, br, ae, aA, af, bs int32
	var I, aB, aC, bt, bu, J, ag, ah, aD, aE, aF, bv, bw, bx, by, bz int32
	var bA, K, bB, bC, bD, bE, L, ai, aj, ak, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, aG, bN, bO, aH, bP, bQ, bR, bS, bT, bU, bV, N, bW, bX int32
	var bY, aI, bZ, aJ, b0, O, P, Q, R, S, T, U, V, W, X, Y int32
	var Z, b1, b2, b3, b4, b5, b6, d, b7, b8, b9 int32
	var g int64
	h = 0
	aK = m.G1
	if aK == 2 {
		goto c
	}
	e = l0
	k = l1
	i = l2
	aa = l3
	ab = l4
	al = h
	ac = h
	am = h
	o = h
	p = h
	q = h
	r = h
	s = h
	t = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	n = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	b = al
	ad = am
h:
	bb = m.G1
	ap = 0
	if base.B2i32(bb == ap)|base.B2i32(n == ap) != 0 {
		goto i
	}
	l = ac
j:
	be = m.G1
	if be != 0 {
		goto k
	}
	u = base.B2i32(l == 0)
l:
	bf = m.G1
	if bf == 0 {
		goto m
	}
	v = l
	w = u
	x = o
	y = p
n:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	as = v
	at = w
	au = x
	av = y
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	z = as
	A = at
	B = au
	C = av
	D = q
	E = r
	F = s
	G = t
s:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	j = z
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	J = e
	ag = k
	ah = i
	aD = A
	aE = B
	aF = C
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(n == 3) != 0 {
		goto x
	}
	aJ = J
y:
	b0 = m.G1
	if b0 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 56
	aO = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aP
	k = a2
	i = aQ
	aa = aR
	ab = aS
	al = aT
	ac = aU
	am = aV
	o = aW
	p = aX
	q = aY
	r = aZ
	s = a0
	t = a1
	goto d
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = Y
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 56
	m.StepsLeft = f
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	n = a9
	goto f
g:
	an = m.G0
	ao = an - 96
	m.G0 = ao
	b = ao
	ad = an
	goto h
i:
	aq = 1
	m.StepsLeft = f - 1
	bc = Fn11978(m, e, i, aq)
	a = m.M
	f = m.StepsLeft
	bd = m.G1
	if bd == aq {
		O = e
		P = k
		Q = i
		R = ac
		S = ad
		T = o
		U = p
		V = q
		W = r
		X = s
		Y = t
		Z = 0
		goto a
	}
	l = bc
	goto j
k:
	u = ad
	goto l
m:
	if u != 0 {
		as = l
		at = u
		au = o
		av = p
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bh = *(*int32)(unsafe.Add(a, uint32(l+12)))
	v = bh
	w = e + 4
	x = e + 276
	y = bg
	goto n
o:
	m.StepsLeft = f - 1
	Fn11531(m, w, x, y, v, 295)
	a = m.M
	f = m.StepsLeft
	ar = 1
	bj = m.G1
	if bj == ar {
		O = e
		P = k
		Q = i
		R = v
		S = w
		T = x
		U = y
		V = q
		W = r
		X = s
		Y = t
		Z = ar
		goto a
	}
	goto p
r:
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	aw = e + 28
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bm + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ay = 32
	if bl == 134 {
		goto A
	}
	az = 0
B:
	z = az
	A = ax
	B = bn
	C = b + 40
	D = b + ay
	E = b + 24
	F = b + 16
	G = b + 8
	goto s
A:
	az = ay
	goto B
t:
	H = 0
	m.StepsLeft = f - 1
	bp = Fn11597(m, B, A, z, C, H, D, H, E, F, H, G, b, H)
	a = m.M
	f = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		O = e
		P = k
		Q = i
		R = z
		S = A
		T = B
		U = C
		V = D
		W = E
		X = F
		Y = G
		Z = 2
		goto a
	}
	j = bp
	goto u
v:
	ae = 8
	aA = 4
	af = *(*int32)(unsafe.Add(a, uint32(k+aA)))
	bs = *(*int32)(unsafe.Add(a, uint32(e+172)))
	I = af - bs
	*(*int32)(unsafe.Add(a, uint32(j+ae))) = I
	*(*int32)(unsafe.Add(a, uint32(j+16))) = i
	aB = 12
	aC = *(*int32)(unsafe.Add(a, uint32(i+aB)))
	bt = *(*int32)(unsafe.Add(a, uint32(i+ae)))
	bu = *(*int32)(unsafe.Add(a, uint32(k+ae)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(I) | base.I64_extend_i32_u(bu-af)<<32
	*(*int32)(unsafe.Add(a, uint32(j+aB))) = aC + (bt - I)
	J = e + 364
	ag = j + 28
	ah = e + aA
	aD = I
	aE = af
	aF = aC
	goto w
x:
	bw = m.G1
	if bw == 2 {
		goto C
	}
	L = ah
	ai = J
	aj = aa
	ak = ab
D:
	bF = m.G1
	bG = m.G1
	if bG == 2 {
		goto E
	}
	aG = 0
F:
	if base.B2i32(bF == 0)|base.B2i32(aG == 0) != 0 {
		goto G
	}
	aH = L
H:
	bP = m.G1
	if bP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bZ = m.G1
	if bZ == 1 {
		O = J
		P = ag
		Q = ah
		R = j
		S = aD
		T = aE
		U = aF
		V = D
		W = E
		X = F
		Y = G
		Z = 3
		goto a
	}
	aJ = aI
	goto y
C:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = bB
	ai = bC
	aj = bD
	ak = bE
	goto D
J:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ak
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	aI = 0
	goto b
E:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	aG = bM
	goto F
G:
	m.StepsLeft = f - 1
	bN = Fn11519(m, L, ai, aj, ak, 2)
	a = m.M
	f = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto J
	}
	aH = bN
	goto H
I:
	aI = aH
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ
	m.G0 = b + 96
	m.StepsLeft = f
	return j
}
func Fn12075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ca, cb, cc, cd, ce, d, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var co, c, J, bn, az, aA, aB, bo, aC, y, z, cp, cq, cr, cs, ct int32
	var cu, cv, A, cw, cx, bp, K, h, cy, bq, cz, aD, cA, cB, l, aE int32
	var aF, aG, aH, L, aI, br, aJ, aK, cC, s, aL, bs, cD, cE, N, B int32
	var bt, bu, i, cF, C, aM, O, aN, bv, aO, aP, cG, j, aQ, bw, P int32
	var cH, aR, bx, cI, aS, Q, by, bz, aT, cJ, aU, cK, cL, cM, n, aV int32
	var aW, aX, aY, R, aZ, bA, a0, a1, cN, t, a2, bB, cO, cP, S, D int32
	var bC, bD, o, cQ, T, a3, U, a4, bE, a5, a6, cR, p, a7, cS, cT int32
	var a8, V, bF, bG, bH, bI, bJ, bK, W, k, X, u, a9, E, cU, ba int32
	var Y, Z, aa, bb, cV, bL, cW, cX, bc, bM, ab, ac, cY, cZ, c0, ad int32
	var ae, c1, bN, c2, c3, g, v, bO, bd, af, bP, be, c4, bQ, c5, c6 int32
	var F, G, c7, bR, c8, c9, da, ag, db, dc, bS, bT, dd, ah, bf, bg int32
	var bU, bV, bW, de, ai, aj, df, q, H, dg, bh, bX, ak, I, bY, bi int32
	var bZ, dh, b0, bj, b1, b2, al, am, w, x, an, b3, b4, bk, bl, ao int32
	var di, dj, dk, bm, dl, b5, b6, dm, b7, r, dn, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, do, dp, dq, dr, ds, dt, e, du, dv, dw int32
	var dx, dy, b8, b9 int64
	_, _, _, _ = cC, cG, cN, cR
	f = 0
	ca = m.G1
	if ca == 2 {
		goto l
	}
	c = l0
	J = l1
	bn = f
	az = f
	aA = f
	aB = f
	bo = f
	aC = f
	y = f
	z = f
m:
	cp = m.G1
	if cp == 2 {
		goto n
	}
	A = f
o:
	cw = m.G1
	if cw == 0 {
		goto p
	}
	K = bn
	h = bo
q:
	cy = m.G1
	if cy == 0 {
		goto r
	}
	W = J
	k = K
	X = az
	u = aA
	a9 = aB
	E = aC
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	Y = c
	Z = W
	aa = X
	bb = a9
u:
	cV = m.G1
	bL = 0
	if base.B2i32(cV == bL)|base.B2i32(A == bL) != 0 {
		goto v
	}
w:
	cX = m.G1
	if cX == 0 {
		r = u
		goto a
	}
	bc = Y
	bM = Z
	ab = aa
	ac = bb
x:
	cY = m.G1
	if cY == 0 {
		goto y
	}
	ad = bc
	ae = bM
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		r = u
		goto a
	}
	g = ad
	v = ae
	bO = k
	bd = ab
	af = u
	bP = ac
	be = E
C:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	F = bO
	G = bP
E:
	c7 = m.G1
	if F != 0 {
		goto F
	}
	bR = 1
G:
	if bR != 0 {
		goto H
	}
	bT = F
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	ah = be
	bf = y
	bg = z
K:
	bU = bT
	bV = bd
	bW = af
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto M
	}
	bk = bU
	bl = bV
	ao = bW
N:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(A == 3) != 0 {
		goto O
	}
	bm = bk
P:
	dl = m.G1
	if bm != 0 {
		goto Q
	}
	b5 = 1
R:
	if b5 == 0 {
		bU = bm
		bV = bl
		bW = ao
		goto L
	}
	b6 = ao
S:
	dm = m.G1
	if dm != 0 {
		goto T
	}
	b7 = 0
U:
	r = b7
a:
	dn = m.G1
	if dn == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 40
	ce = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(d)))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+36))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = cf
	J = co
	bn = cg
	az = ch
	aA = ci
	aB = cj
	bo = ck
	aC = cl
	y = cm
	z = cn
	goto m
c:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = ay
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 40
	m.StepsLeft = b
	return 0
n:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	A = cv
	goto o
p:
	cx = m.G0
	bp = cx - 16
	m.G0 = bp
	K = base.B2i32(uint32(J) < 4096)
	h = bp
	goto q
r:
	if K != 0 {
		g = c
		v = J
		bO = K
		bd = az
		af = aA
		bP = aB
		be = aC
		goto C
	}
	bq = 0
	cz = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aD == bq {
		goto W
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = cz - cB
	aE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aE == 0 {
		i = l
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = 0
	aH = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if aH == aG {
		N = aG
		B = l
		goto e
	}
	L = aG
	aI = aH
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 1
	aJ = int32(uint32(aI-L)>>(uint(br)%32)) + L
	aK = *(*int32)(unsafe.Add(a, uint32(aF+aJ<<3)))
	cC = base.B2i32(uint32(l) < uint32(aK))
	if uint32(l) < uint32(aK) {
		goto Y
	}
	s = aJ + br
Z:
	if uint32(l) < uint32(aK) {
		goto aa
	}
	aL = aI
ab:
	if uint32(s) < uint32(aL) {
		L = s
		aI = aL
		goto X
	}
	if s == 0 {
		goto ac
	}
	bs = aF + s<<3
	cD = *(*int32)(unsafe.Add(a, uint32(bs-8)))
	cE = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	N = s
	B = l - cD + cE
e:
	if uint32(aH) <= uint32(N) {
		i = B
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aF+N<<3+4)))
	if uint32(B) < uint32(bt) {
		goto ad
	}
	bu = bt
ae:
	i = bu
d:
	cF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	C = *(*int32)(unsafe.Add(a, uint32(aD)))
	aM = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	if aM == 0 {
		goto f
	}
	O = 0
	aN = aM
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = 1
	aO = int32(uint32(aN-O)>>(uint(bv)%32)) + O
	aP = *(*int32)(unsafe.Add(a, uint32(C+aO<<3)))
	cG = base.B2i32(uint32(i) < uint32(aP))
	if uint32(i) < uint32(aP) {
		goto ag
	}
	j = aO + bv
ah:
	if uint32(i) < uint32(aP) {
		goto ai
	}
	aQ = aN
aj:
	if uint32(j) < uint32(aQ) {
		O = j
		aN = aQ
		goto af
	}
	if j == 0 {
		P = j
		goto ak
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C+j<<3-8)))
	if bw != i {
		aR = j
		bx = bw
		goto al
	}
	P = j - 1
ak:
	if P == 0 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+P<<3-8)))
	aR = P
	bx = cH
al:
	cI = *(*int32)(unsafe.Add(a, uint32(C+aR<<3-4)))
	aS = aR
	Q = cI + (i - bx)
am:
	if uint32(aM) <= uint32(aS) {
		aT = Q
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(C+aS<<3+4)))
	if uint32(Q) < uint32(by) {
		goto an
	}
	bz = by
ao:
	aT = bz
g:
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aU = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if aU == 0 {
		goto ap
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = cJ - cM
	aV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aV == 0 {
		o = n
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if aY == aX {
		S = aX
		D = n
		goto i
	}
	R = aX
	aZ = aY
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 1
	a0 = int32(uint32(aZ-R)>>(uint(bA)%32)) + R
	a1 = *(*int32)(unsafe.Add(a, uint32(aW+a0<<3)))
	cN = base.B2i32(uint32(n) < uint32(a1))
	if uint32(n) < uint32(a1) {
		goto ar
	}
	t = a0 + bA
as:
	if uint32(n) < uint32(a1) {
		goto at
	}
	a2 = aZ
au:
	if uint32(t) < uint32(a2) {
		R = t
		aZ = a2
		goto aq
	}
	if t == 0 {
		goto av
	}
	bB = aW + t<<3
	cO = *(*int32)(unsafe.Add(a, uint32(bB-8)))
	cP = *(*int32)(unsafe.Add(a, uint32(bB-4)))
	S = t
	D = n - cO + cP
i:
	if uint32(aY) <= uint32(S) {
		o = D
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aW+S<<3+4)))
	if uint32(D) < uint32(bC) {
		goto aw
	}
	bD = bC
ax:
	o = bD
h:
	cQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = *(*int32)(unsafe.Add(a, uint32(aU)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if a3 == 0 {
		goto j
	}
	U = 0
	a4 = a3
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	a5 = int32(uint32(a4-U)>>(uint(bE)%32)) + U
	a6 = *(*int32)(unsafe.Add(a, uint32(T+a5<<3)))
	cR = base.B2i32(uint32(o) < uint32(a6))
	if uint32(o) < uint32(a6) {
		goto az
	}
	p = a5 + bE
aA:
	if uint32(o) < uint32(a6) {
		goto aB
	}
	a7 = a4
aC:
	if uint32(p) < uint32(a7) {
		U = p
		a4 = a7
		goto ay
	}
	if p == 0 {
		goto j
	}
	cS = *(*int32)(unsafe.Add(a, uint32(T+p<<3-8)))
	cT = *(*int32)(unsafe.Add(a, uint32(T+p<<3-4)))
	a8 = p
	V = cT + (o - cS)
aD:
	if uint32(a3) <= uint32(a8) {
		bH = V
		goto aE
	}
	bF = *(*int32)(unsafe.Add(a, uint32(T+a8<<3+4)))
	if uint32(V) < uint32(bF) {
		goto aF
	}
	bG = bF
aG:
	bH = bG
aE:
	bI = bH
aH:
	bJ = c + 62
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	W = base.B2i32(bK != 8)
	k = aT
	X = bI
	u = bq
	a9 = bJ
	E = bK
	goto s
W:
	cA = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aT = cA
	goto g
Y:
	s = L
	goto Z
aa:
	aL = aJ
	goto ab
ac:
	N = 0
	B = l
	goto e
ad:
	bu = B
	goto ae
f:
	aS = 0
	Q = i + cF
	goto am
ag:
	j = O
	goto ah
ai:
	aQ = aO
	goto aj
an:
	bz = Q
	goto ao
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cL = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bI = cL + cK
	goto aH
ar:
	t = R
	goto as
at:
	a2 = a0
	goto au
av:
	S = 0
	D = n
	goto i
aw:
	bD = D
	goto ax
j:
	a8 = 0
	V = o + cQ
	goto aD
az:
	p = U
	goto aA
aB:
	a7 = a5
	goto aC
aF:
	bG = V
	goto aG
t:
	if W != 0 {
		bc = c
		bM = W
		ab = X
		ac = a9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 22
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16825938
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	dx = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = dx
	Y = ba + 4
	Z = ba + 276
	aa = X - k
	bb = ba
	goto u
v:
	m.StepsLeft = b - 1
	Fn11537(m, Y, Z, k, aa, 253, h)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ap = Y
		aq = Z
		ar = k
		as = aa
		at = u
		au = bb
		av = E
		aw = y
		ax = z
		ay = 0
		goto c
	}
	goto w
y:
	cZ = E + 1
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	ad = c0
	ae = ab - k
	goto z
A:
	m.StepsLeft = b - 1
	Fn12077(m, ad, k, ae, 16825938, 22)
	a = m.M
	b = m.StepsLeft
	bN = 1
	c2 = m.G1
	if c2 == bN {
		ap = ad
		aq = ae
		ar = k
		as = ab
		at = u
		au = ac
		av = E
		aw = y
		ax = z
		ay = bN
		goto c
	}
	goto B
D:
	bQ = g + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	F = base.B2i32(c6 == 124)
	G = bQ
	goto E
F:
	bR = c7
	goto G
H:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(A == 2) != 0 {
		goto aI
	}
	ag = F
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	bS = ag
aL:
	bT = bS
	goto I
aI:
	m.StepsLeft = b - 1
	c9 = Fn12088(m, g, v)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ap = g
		aq = v
		ar = F
		as = bd
		at = af
		au = G
		av = be
		aw = y
		ax = z
		ay = 2
		goto c
	}
	ag = c9
	goto aJ
aK:
	dc = base.B2i32(ag == 0)
	if ag == 0 {
		b6 = af
		goto S
	}
	bS = dc
	goto aL
J:
	ah = g + 16
	bf = g + 60
	bg = base.B2i32(v != 0)
	goto K
M:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if df != 1 {
		w = aj
		x = ai
		goto b
	}
	if uint32(ai) <= uint32(aj) {
		w = aj
		x = ai
		goto b
	}
	q = aj
	H = ai
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bh = dg - 9
	if 26 < uint32(bh) {
		w = q
		x = H
		goto b
	}
	if int32(1)<<(uint(bh)%32)&8388635 != 0 {
		b2 = q
		al = H
		goto k
	}
	if bh != 26 {
		w = q
		x = H
		goto b
	}
	bX = 10
	ak = q
	I = H - q
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < 8 {
		goto aO
	}
	bY = 8
	dy = *(*int64)(unsafe.Add(a, uint32(ak)))
	b8 = dy ^ base.I64_extend_i32_u(bX)*72340172838076673
	b9 = -9187201950435737472
	if (72340172838076672-b8|b8)&b9 == b9 {
		ak = ak + bY
		I = I - bY
		goto aN
	}
aP:
	bi = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = bi + ak
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if dh == bX {
		bj = bZ
		goto aR
	}
	b0 = bi + 1
	if I != b0 {
		bi = b0
		goto aQ
	}
aS:
	bj = 0
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bj != 0 {
		b2 = bj
		al = b1
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+12))) = b1
	r = 1
	goto a
b:
	an = 1
	if uint32(x) <= uint32(w) {
		r = an
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b3 == 124 {
		r = an
		goto a
	}
	b4 = bg & base.B2i32(b3 == 41)
	if b4 != 0 {
		r = an
		goto a
	}
	bk = b4
	bl = x
	ao = an
	goto N
aT:
	w = am
	x = al
	goto b
k:
	am = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = am
	if uint32(am) < uint32(al) {
		q = am
		H = al
		goto aM
	}
	goto aT
aO:
	if I == 0 {
		goto aS
	}
	goto aP
O:
	m.StepsLeft = b - 1
	dj = Fn12088(m, g, v)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		ap = g
		aq = v
		ar = bk
		as = bl
		at = ao
		au = G
		av = ah
		aw = bf
		ax = bg
		ay = 3
		goto c
	}
	bm = dj
	goto P
Q:
	b5 = dl
	goto R
T:
	b7 = b6
	goto U
V:
	m.G0 = h + 16
	m.StepsLeft = b
	return r
}
func Fn12563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var aG, c, l, aa, K, L, A, ab, ac, ad, ae, aH, N, B, af, aI int32
	var O, ag, aJ, P, C, n, D, g, o, ah, ai, Q, p, d, q, r int32
	var aj, R, E, s, F, h, t, ak, al, S, u, e, v, w, am, i int32
	var aK, G, j, x, T, U, an, aL, aM, ao, V, ap, aq, ar, as, at int32
	var au, f, k, av, aw, ax, W, aN, ay, az, aA, y, H, X, aB, aO int32
	var aP, Y, aC, z, aQ, aR, aD, I, Z, aE, aF int32
	var J int64
	_ = aK
	aG = m.G0
	c = aG - 1056
	m.G0 = c
	J = 0
	*(*int64)(unsafe.Add(b, uint32(c)+1048)) = J
	*(*int64)(unsafe.Add(b, uint32(c)+1040)) = J
	*(*int64)(unsafe.Add(b, uint32(c)+1032)) = J
	*(*int64)(unsafe.Add(b, uint32(c)+1024)) = J
	l = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = l2 + l
	K = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	L = 2
	A = 1
	*(*int32)(unsafe.Add(b, uint32(c+K<<(uint(L)%32)))) = l + A
	ab = c + 1024
	ac = 3
	ad = 28
	ae = ab + int32(uint32(K)>>(uint(ac)%32))&ad
	aH = *(*int32)(unsafe.Add(b, uint32(ae)))
	*(*int32)(unsafe.Add(b, uint32(ae))) = int32(int64(aH) | int64(A<<(uint(K)%32)))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(aa+A))))
	B = l + L
	*(*int32)(unsafe.Add(b, uint32(c+N<<(uint(L)%32)))) = B
	af = ab + int32(uint32(N)>>(uint(ac)%32))&ad
	aI = *(*int32)(unsafe.Add(b, uint32(af)))
	*(*int32)(unsafe.Add(b, uint32(af))) = int32(int64(aI) | int64(A<<(uint(N)%32)))
	if B != l3&-2 {
		l = B
		goto f
	}
	if l3&1 != 0 {
		goto g
	}
h:
	P = 1
	C = P
	n = 0
	D = P
	g = -1
	o = P
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(l2+g+C))))
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l2+D))))
	if ah == ai {
		goto j
	}
	if uint32(ai) < uint32(ah) {
		goto k
	}
	Q = 1
	p = n + Q
	d = n
	q = Q
	r = Q
a:
	aj = r + p
	if uint32(aj) < uint32(l3) {
		C = r
		n = p
		D = aj
		g = d
		o = q
		goto i
	}
	R = 1
	E = R
	s = 0
	F = R
	h = -1
	t = R
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(l2+h+E))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(l2+F))))
	if ak == al {
		goto m
	}
	if uint32(ak) < uint32(al) {
		goto n
	}
	S = 1
	u = s + S
	e = s
	v = S
	w = S
b:
	am = w + u
	if uint32(am) < uint32(l3) {
		E = w
		s = u
		F = am
		h = e
		t = v
		goto l
	}
	i = 1
	aK = base.B2i32(uint32(d+i) < uint32(e+i))
	if uint32(d+i) < uint32(e+i) {
		goto o
	}
	G = q
p:
	if uint32(d+i) < uint32(e+i) {
		goto q
	}
	j = d
r:
	x = j + 1
	if x != 0 {
		goto s
	}
t:
	aq = 0
u:
	if aq != 0 {
		goto v
	}
	at = G
	au = l3 - G
w:
	if uint32(l3) <= uint32(l1-l0) {
		goto x
	}
y:
	aE = 0
z:
	m.G0 = c + 1056
	m.StepsLeft = a
	return aE
g:
	O = int32(*(*uint8)(unsafe.Add(b, uint32(l2+B))))
	aF = 3
	*(*int32)(unsafe.Add(b, uint32(c+O<<2))) = l + aF
	ag = c + 1024 + int32(uint32(O)>>(uint(aF)%32))&28
	aJ = *(*int32)(unsafe.Add(b, uint32(ag)))
	*(*int32)(unsafe.Add(b, uint32(ag))) = int32(int64(aJ) | int64(int32(1)<<(uint(O)%32)))
	goto h
j:
	if C != o {
		p = n
		d = g
		q = o
		r = C + 1
		goto a
	}
	p = n + o
	d = g
	q = o
	r = 1
	goto a
k:
	p = D
	d = g
	q = D - g
	r = 1
	goto a
m:
	if E != t {
		u = s
		e = h
		v = t
		w = E + 1
		goto b
	}
	u = s + t
	e = h
	v = t
	w = 1
	goto b
n:
	u = F
	e = h
	v = F - h
	w = 1
	goto b
o:
	G = v
	goto p
q:
	j = e
	goto r
s:
	T = l2
	U = l2 + G
	an = x
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(T))))
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	ao = aL - aM
	if ao != 0 {
		aq = ao
		goto u
	}
	V = 1
	ap = an - V
	if ap != 0 {
		T = T + V
		U = U + V
		an = ap
		goto A
	}
	goto t
v:
	ar = l3 + (j ^ -1)
	if uint32(ar) < uint32(j) {
		goto B
	}
	as = ar
C:
	at = as + 1
	au = 0
	goto w
B:
	as = j
	goto C
x:
	f = l0
	k = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = 0
	aw = f + l3
	ax = 1
	W = int32(*(*uint8)(unsafe.Add(b, uint32(aw-ax))))
	aN = *(*int32)(unsafe.Add(b, uint32(c+1024+int32(uint32(W)>>3)&28)))
	if int32(uint32(aN)>>(uint(W)%32))&ax == av {
		I = aw
		Z = av
		goto c
	}
	ay = *(*int32)(unsafe.Add(b, uint32(c+W<<2)))
	if ay != l3 {
		goto E
	}
	if uint32(k) < uint32(x) {
		goto F
	}
	y = k
G:
	if uint32(y) < uint32(l3) {
		goto H
	}
d:
	z = j
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(z+1) <= uint32(k) {
		aE = f
		goto z
	}
	aQ = int32(*(*uint8)(unsafe.Add(b, uint32(l2+z))))
	aR = int32(*(*uint8)(unsafe.Add(b, uint32(z+f))))
	if aQ == aR {
		z = z - 1
		goto I
	}
	I = f + at
	Z = au
c:
	if uint32(l3) <= uint32(l1-I) {
		f = I
		k = Z
		goto D
	}
	goto y
e:
	I = aD
	Z = 0
	goto c
E:
	az = l3 - ay
	if uint32(k) < uint32(az) {
		goto J
	}
	aA = k
K:
	aD = f + aA
	goto e
J:
	aA = az
	goto K
L:
	aD = H + (1 - x)
	goto e
F:
	y = x
	goto G
H:
	H = f + y
	X = l2 + y
	aB = l3 - y
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aO = int32(*(*uint8)(unsafe.Add(b, uint32(X))))
	aP = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if aO != aP {
		goto L
	}
	Y = 1
	aC = aB - Y
	if aC != 0 {
		H = H + Y
		X = X + Y
		aB = aC
		goto M
	}
	goto d
	goto d
}
func Fn12587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var S, bl, g, aw, ax, T, U, bm, ay, l, az, bn, aA, aB, aC, ag int32
	var V, u, W, n, v, aD, aE, ah, w, x, y, z, aF, ai, X, A int32
	var Y, o, B, aG, aH, aj, C, D, E, F, aI, G, aJ, h, H, aK int32
	var p, bo, Z, q, I, ak, al, aL, bp, bq, aM, am, aN, aO, aP, aQ int32
	var aR, aS, aT, i, d, j, c, an, br, aU, J, aV, aW, K, bs, aX int32
	var L, aY, aZ, N, bt, ao, O, a0, a1, P, bu, a2, a3, e, f, k int32
	var bv, aa, ap, bw, a4, a5, a6, a7, aq, ar, ab, r, s, ac, a8, bx int32
	var a9, ba, Q, as, t, bb, bc, bd, at, by, be, bf, bg, ad, bh, au int32
	var ae, bi, bz, bj, bk, R, bA, bB, av int32
	var af int64
	_ = bo
	S = 0
	bl = m.G0
	g = bl - 1056
	m.G0 = g
	af = 0
	*(*int64)(unsafe.Add(b, uint32(g)+1048)) = af
	*(*int64)(unsafe.Add(b, uint32(g)+1040)) = af
	*(*int64)(unsafe.Add(b, uint32(g)+1032)) = af
	*(*int64)(unsafe.Add(b, uint32(g)+1024)) = af
	aw = -1
	ax = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if ax == S {
		goto k
	}
	T = ax
	U = S
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(l0+U))))
	if bm == 0 {
		av = S
		goto d
	}
	ay = 1
	l = U + ay
	*(*int32)(unsafe.Add(b, uint32(g+T&255<<2))) = l
	az = g + 1024 + int32(uint32(T)>>3)&28
	bn = *(*int32)(unsafe.Add(b, uint32(az)))
	*(*int32)(unsafe.Add(b, uint32(az))) = int32(int64(bn) | int64(ay<<(uint(T)%32)))
	aA = int32(*(*uint8)(unsafe.Add(b, uint32(U+(l1+1)))))
	if aA != 0 {
		T = aA
		U = l
		goto l
	}
	if 2 <= uint32(l) {
		goto m
	}
	aB = l
n:
	aC = 1
	G = -1
	aJ = aC
	h = aB
	H = aw
	aK = aC
o:
	p = 1
	bo = base.B2i32(uint32(H+p) < uint32(G+p))
	if uint32(H+p) < uint32(G+p) {
		goto p
	}
	Z = aK
q:
	if uint32(H+p) < uint32(G+p) {
		goto r
	}
	q = H
s:
	I = q + 1
	if I != 0 {
		goto t
	}
u:
	aO = 0
v:
	if aO != 0 {
		goto w
	}
	aR = Z
	aS = h - Z
x:
	aT = 1
	i = h | 63
	d = l0
	j = 0
	c = l0
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(h) <= uint32(c-d) {
		t = c
		goto g
	}
	an = 0
	if c&3 == an {
		goto h
	}
	if i == 0 {
		goto h
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if br == 0 {
		goto y
	}
	aU = 1
	J = i - aU
	aV = 0
	aW = base.B2i32(J != aV)
	K = c + aU
	if K&3 == aV {
		e = K
		f = J
		k = aW
		goto a
	}
	if J == 0 {
		e = K
		f = J
		k = aW
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(K))))
	if bs == 0 {
		r = K
		s = J
		goto b
	}
	aX = 2
	L = i - aX
	aY = 0
	aZ = base.B2i32(L != aY)
	N = c + aX
	if N&3 == aY {
		e = N
		f = L
		k = aZ
		goto a
	}
	if L == 0 {
		e = N
		f = L
		k = aZ
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if bt == 0 {
		r = N
		s = L
		goto b
	}
	ao = 3
	O = i - ao
	a0 = 0
	a1 = base.B2i32(O != a0)
	P = c + ao
	if P&ao == a0 {
		e = P
		f = O
		k = a1
		goto a
	}
	if O == 0 {
		e = P
		f = O
		k = a1
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if bu == 0 {
		r = P
		s = O
		goto b
	}
	a2 = 4
	a3 = i - a2
	e = c + a2
	f = a3
	k = base.B2i32(a3 != 0)
a:
	if k == 0 {
		goto i
	}
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if bv == 0 {
		ar = e
		ab = f
		goto j
	}
	if uint32(f) < 4 {
		ar = e
		ab = f
		goto j
	}
	aa = e
	ap = f
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bw = *(*int32)(unsafe.Add(b, uint32(aa)))
	a4 = bw ^ 0
	a5 = -2139062144
	if (16843008-a4|a4)&a5 != a5 {
		r = aa
		s = ap
		goto b
	}
	a6 = 4
	a7 = aa + a6
	aq = ap - a6
	if 3 < uint32(aq) {
		aa = a7
		ap = aq
		goto z
	}
	ar = a7
	ab = aq
j:
	if ab == 0 {
		goto i
	}
	r = ar
	s = ab
b:
	ac = r
	a8 = s
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(ac))))
	if 0 == bx {
		goto B
	}
	a9 = 1
	ba = a8 - a9
	if ba != 0 {
		ac = ac + a9
		a8 = ba
		goto A
	}
i:
	Q = 0
C:
	if Q != 0 {
		goto D
	}
	as = c + i
E:
	if Q == 0 {
		t = as
		goto g
	}
	if uint32(Q-d) < uint32(h) {
		av = an
		goto d
	}
	t = as
g:
	bb = 0
	bc = d + h
	bd = 1
	at = int32(*(*uint8)(unsafe.Add(b, uint32(bc-bd))))
	by = *(*int32)(unsafe.Add(b, uint32(g+1024+int32(uint32(at)>>3)&28)))
	if int32(uint32(by)>>(uint(at)%32))&bd == bb {
		d = bc
		j = bb
		c = t
		goto c
	}
	be = *(*int32)(unsafe.Add(b, uint32(g+at<<2)))
	if be != h {
		goto F
	}
	if uint32(j) < uint32(I) {
		goto G
	}
	ad = j
H:
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ad))))
	if bh != 0 {
		goto I
	}
J:
	R = q
K:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(R+1) <= uint32(j) {
		goto L
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(l1+R))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(R+d))))
	if bA == bB {
		R = R - 1
		goto K
	}
	d = d + aR
	j = aS
	c = t
	goto c
d:
	m.G0 = g + 1056
	m.StepsLeft = a
	return av
m:
	ag = 1
	V = ag
	u = 0
	W = ag
	n = aw
	v = ag
M:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aD = int32(*(*uint8)(unsafe.Add(b, uint32(l1+n+V))))
	aE = int32(*(*uint8)(unsafe.Add(b, uint32(l1+W))))
	if aD == aE {
		goto N
	}
	if uint32(aE) < uint32(aD) {
		goto O
	}
	ah = 1
	w = u + ah
	x = u
	y = ah
	z = ah
e:
	aF = z + w
	if uint32(aF) < uint32(l) {
		V = z
		u = w
		W = aF
		n = x
		v = y
		goto M
	}
	ai = 1
	X = ai
	A = 0
	Y = ai
	o = -1
	B = ai
P:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aG = int32(*(*uint8)(unsafe.Add(b, uint32(l1+o+X))))
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l1+Y))))
	if aG == aH {
		goto Q
	}
	if uint32(aG) < uint32(aH) {
		goto R
	}
	aj = 1
	C = A + aj
	D = A
	E = aj
	F = aj
f:
	aI = F + C
	if uint32(aI) < uint32(l) {
		X = F
		A = C
		Y = aI
		o = D
		B = E
		goto P
	}
	G = D
	aJ = E
	h = l
	H = x
	aK = y
	goto o
k:
	aB = S
	goto n
N:
	if V != v {
		w = u
		x = n
		y = v
		z = V + 1
		goto e
	}
	w = u + v
	x = n
	y = v
	z = 1
	goto e
O:
	w = W
	x = n
	y = W - n
	z = 1
	goto e
Q:
	if X != B {
		C = A
		D = o
		E = B
		F = X + 1
		goto f
	}
	C = A + B
	D = o
	E = B
	F = 1
	goto f
R:
	C = Y
	D = o
	E = Y - o
	F = 1
	goto f
p:
	Z = aJ
	goto q
r:
	q = G
	goto s
t:
	ak = l1
	al = l1 + Z
	aL = I
S:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ak))))
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	aM = bp - bq
	if aM != 0 {
		aO = aM
		goto v
	}
	am = 1
	aN = aL - am
	if aN != 0 {
		ak = ak + am
		al = al + am
		aL = aN
		goto S
	}
	goto u
w:
	aP = h + (q ^ -1)
	if uint32(aP) < uint32(q) {
		goto T
	}
	aQ = aP
U:
	aR = aQ + 1
	aS = 0
	goto x
T:
	aQ = q
	goto U
h:
	e = c
	f = i
	k = base.B2i32(i != an)
	goto a
y:
	r = c
	s = i
	goto b
B:
	Q = ac
	goto C
D:
	as = Q
	goto E
F:
	bf = h - be
	if uint32(j) < uint32(bf) {
		goto V
	}
	bg = j
W:
	d = d + bg
	j = 0
	c = t
	goto c
V:
	bg = bf
	goto W
X:
	d = ae + (aT - I)
	j = 0
	c = t
	goto c
G:
	ad = I
	goto H
I:
	au = ad + (l1 + aT)
	ae = d + ad
	bi = bh
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(ae))))
	if bz != bi&255 {
		goto X
	}
	bj = 1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(au))))
	if bk != 0 {
		au = au + bj
		ae = ae + bj
		bi = bk
		goto Y
	}
	goto J
L:
	av = d
	goto d
}
