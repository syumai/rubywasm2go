package p85

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p75"
	"math"
	"unsafe"
)

func Fn298(m *base.Module, l0 int32) int32 {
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
	aG = base.B2i32(J == 17163796)
	if J == 17163796 {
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
	Fn2371(m, U, 17163796)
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
		K = 18652948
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
	aO = 18654428
aa:
	K = aO
	goto b
Y:
	K = 18652944
	goto b
X:
	K = 18652940
	goto b
Z:
	aO = 18652876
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
	bJ = Fn354(m, c)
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
	Fn365(m, c)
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
	Fn365(m, c)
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
	ax = 16914350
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
	ch = Fn5793(m, aw, ax, T)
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
	Fn2372(m, d, 16855314)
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
func Fn525(m *base.Module, l0 int32, l1 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bZ
	dd = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+8)))
	m.G0 = a7 + bY
	df = *(*int32)(unsafe.Add(a, _consts[2]))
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
	dz = Fn2373(m, ae, 18012304)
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
	dF = Fn6327(m, b6, af, G+12)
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
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ca
	dU = *(*int32)(unsafe.Add(a, uint32(ca+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+8)))
	m.G0 = bc + b9
	dW = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ej = Fn2373(m, d, 18012304)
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
	eo = Fn6330(m, i, I)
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
	er = Fn6322(m, 0)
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
	ew = Fn6328(m, al, I, h)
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
	Fn2454(m, N)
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
	e6 = Fn4279(m, aw, ay)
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
	fb = *(*int32)(unsafe.Add(a, _consts[3]))
	aA = fb
	aB = j + 16
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn2345(m, aA, 16943302, aB)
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
	fg = *(*int32)(unsafe.Add(a, _consts[3]))
	aC = fg
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16943355, y)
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
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 16782723
	fw = *(*int32)(unsafe.Add(a, _consts[4]))
	aD = fw
	aE = t + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, aD, 16810140, aE)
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
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cs
	fD = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+8)))
	m.G0 = bu + cr
	fF = *(*int32)(unsafe.Add(a, _consts[2]))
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
	fZ = Fn2373(m, aI, 18012304)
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
	f5 = Fn6327(m, cy, aJ, Q+12)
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
	cC = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+8)))
	m.G0 = bz + cB
	gm = *(*int32)(unsafe.Add(a, _consts[2]))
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
	gK = Fn2373(m, e, 18012304)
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
	gP = Fn6330(m, l, S)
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
	gS = Fn6322(m, 0)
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
	gX = Fn6328(m, aP, S, k)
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
	Fn2454(m, W)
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
	hx = Fn4279(m, aY, a0)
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
	hC = *(*int32)(unsafe.Add(a, _consts[3]))
	a2 = hC
	a3 = n + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn2345(m, a2, 16943302, a3)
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
	hH = *(*int32)(unsafe.Add(a, _consts[3]))
	a4 = hH
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn2345(m, a4, 16943355, C)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 16782612
	hX = *(*int32)(unsafe.Add(a, _consts[4]))
	bQ = hX
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, bQ, 16810140, t)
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
func Fn763(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ak, al, am, an, ao, q, ap, aq, ar, as, at, au, d, N, z int32
	var C, w, O, av, aw, ax, ay, az, aA, aB, e, aC, aD, P, Q, R int32
	var S, aE, D, T, aF, E, F, aG, U, aH, aI, c, aJ, V, G, aK int32
	var aL, W, aM, k, aN, l, aO, aP, aQ, x, aR, aS, aT, aU, n, aV int32
	var aW, X, aX, aY, o, aZ, Y, r, a0, Z, a1, a2, a3, s, a4, a5 int32
	var a6, a7, H, a8, aa, I, a9, ab, t, A, ba, bb, J, y, bc, bd int32
	var be, bf, ac, bg, K, ad, u, L, bh, bi, bj, ae, B, af, ag, bk int32
	var bl, bm, ah, ai, bn, bo, bp, f, g, h, i, j, bq, br, bs, bt int32
	var bu, bv, v, bw, bx, by int32
	var aj int64
	p = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	d = l0
	N = p
	z = p
	C = p
	w = p
	O = p
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	e = p
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	E = N
	F = O
i:
	aG = m.G1
	U = 0
	if base.B2i32(aG == U)|base.B2i32(e == U) != 0 {
		goto j
	}
	c = C
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	G = E
m:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	k = G
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	l = z
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	x = w
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	n = k
w:
	aV = m.G1
	if aV == 0 {
		goto x
	}
y:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 4) != 0 {
		goto z
	}
	o = x
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	r = n
C:
	a0 = m.G1
	if r != 0 {
		goto D
	}
	Z = 1
E:
	if Z != 0 {
		goto F
	}
	aa = r
	I = l
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
	t = aa
	A = I
I:
	ba = m.G1
	if ba == 0 {
		goto J
	}
	y = A
K:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 7) != 0 {
		goto L
	}
M:
	be = m.G1
	if be == 0 {
		goto N
	}
	ac = y
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
	ad = ac
Q:
	u = t
	L = ad
b:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ae = bj << 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ae
	B = ae
	af = base.B2i32(u&256 == 0)
S:
	if af != 0 {
		goto T
	}
	ag = 1
U:
	if ag != 0 {
		goto V
	}
W:
	bm = m.G1
	if bm == 0 {
		goto X
	}
	ah = u
	ai = B
Y:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	bp = m.G1
	if bp == 0 {
		goto ab
	}
	m.StepsLeft = b
	return
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	as = *(*int32)(unsafe.Add(a, uint32(q)+16))
	at = *(*int32)(unsafe.Add(a, uint32(q)+20))
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = ap
	N = au
	z = aq
	C = ar
	w = as
	O = at
	goto e
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = j
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = F
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 24
	m.StepsLeft = b
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aB
	goto g
h:
	aD = m.G0
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if P != 0 {
		D = P
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aD-16)+12)) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if S == R {
		D = R
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S+12)))
	D = aE
c:
	T = D + 312
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	E = T
	F = aF
	goto i
j:
	m.StepsLeft = b - 1
	aH = Fn2944(m, 32)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		f = E
		g = z
		h = C
		i = w
		j = 0
		goto a
	}
	c = aH
	goto k
l:
	V = *(*int32)(unsafe.Add(a, uint32(d)+128))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	G = V
	goto m
n:
	m.StepsLeft = b - 1
	aL = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	W = 1
	aM = m.G1
	if aM == W {
		f = G
		g = z
		h = c
		i = w
		j = W
		goto a
	}
	k = aL
	goto o
p:
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 34359738368
	l = 0
	goto q
r:
	m.StepsLeft = b - 1
	aP = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		f = k
		g = l
		h = c
		i = w
		j = 2
		goto a
	}
	x = aP
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto u
v:
	m.StepsLeft = b - 1
	aT = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		f = k
		g = l
		h = c
		i = x
		j = 3
		goto a
	}
	n = aT
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = 34359738368
	goto y
z:
	X = 4
	m.StepsLeft = b - 1
	aX = Fn2889(m, 8, X)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		f = n
		g = l
		h = c
		i = x
		j = X
		goto a
	}
	o = aX
	goto A
B:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aj
	r = base.B2i32(F&-3 == Y)
	goto C
D:
	Z = a0
	goto E
F:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
	s = l
ad:
	a4 = m.G1
	if a4 == 0 {
		goto ae
	}
af:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	H = r
ah:
	a8 = m.G1
	if a8 == 0 {
		goto ai
	}
aj:
	aa = H
	I = s
	goto G
ac:
	m.StepsLeft = b - 1
	a2 = Fn2944(m, 16)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		f = r
		g = l
		h = c
		i = o
		j = 5
		goto a
	}
	s = a2
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = 34359738368
	goto af
ag:
	m.StepsLeft = b - 1
	a6 = Fn2889(m, 8, 4)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = r
		g = s
		h = c
		i = o
		j = 6
		goto a
	}
	H = a6
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	goto aj
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	t = ab
	A = ab & 16384
	goto I
J:
	if A != 0 {
		ac = A
		goto O
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+92))
	J = bb << 1
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = J
	if t&256 == 0 {
		u = t
		L = J
		goto b
	}
	y = J
	goto K
L:
	m.StepsLeft = b - 1
	Fn4558(m, d, y, 16935626, 694)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		f = t
		g = y
		h = c
		i = o
		j = 7
		goto a
	}
	goto M
N:
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	u = bf
	L = y
	goto b
P:
	K = *(*int32)(unsafe.Add(a, uint32(d)+96))
	if K != 0 {
		ah = t
		ai = K
		goto Y
	}
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = 1
	ad = K
	goto Q
R:
	B = L
	af = u
	goto S
T:
	ag = bh
	goto U
V:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 8) != 0 {
		goto ak
	}
al:
	goto W
ak:
	m.StepsLeft = b - 1
	Fn4558(m, d, B, 16935645, 15437)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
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
	m.StepsLeft = b - 1
	Fn2365(m, 16833128, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		f = ah
		g = ai
		h = c
		i = o
		j = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, bF, D, E int32
	var aq, ar, F, t, u, bG, bH, bI, bJ, bK, bL, bM, v, bN, aK, G int32
	var bO, bP, bQ, bR, bS, H, bT, bU, bV, bW, g, n, w, aL, bX, bY int32
	var bZ, b0, b1, b2, b3, as, b4, o, b5, b6, aM, aN, aO, I, J, b7 int32
	var at, aP, b8, aQ, b9, ca, cb, aR, cc, aS, K, L, cd, ce, au, cf int32
	var aT, cg, ch, aU, aV, aW, aX, ci, cj, ck, cl, cm, cn, N, co, cp int32
	var cq, aY, cr, c, cs, aZ, e, O, ct, cu, a0, a1, cv, k, p, h int32
	var cw, cx, a2, a3, av, cy, aw, cz, cA, cB, cC, cD, ax, cE, cF, cG int32
	var P, a4, ay, cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, a5, x, cQ int32
	var a6, cR, cS, y, cT, R, cU, S, cV, cW, cX, T, cY, a7, cZ, c0 int32
	var U, c1, c2, c3, az, c4, c5, c6, aA, aB, aC, c7, c8, c9, da, db int32
	var dc, aD, dd, de, df, a8, dg, dh, a9, di, ba, bb, q, V, z, dj int32
	var bc, dk, bd, dl, be, bf, W, X, f, r, A, dm, B, dn, bg, s int32
	var bh, bi, do, dp, Y, dq, Z, bj, bk, bl, d, aa, aE, ab, ac, ad int32
	var bm, aF, aG, ae, aH, aI, dr, ds, dt, bn, af, ag, ah, C, du, bo int32
	var bp, bq, br, bs, bt, dv, dw, aJ, dx, dy, dz, ai, aj, ak, al, am int32
	var an, ao, ap, dA, dB, dC, dD, dE, dF, l, dG, dH, dI int32
	i = 0
	bu = m.G1
	if bu == 2 {
		goto n
	}
	D = l0
	E = i
	aq = i
	ar = i
	F = i
	t = i
	u = i
o:
	bG = m.G1
	if bG == 2 {
		goto p
	}
	v = i
q:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(v == aK) != 0 {
		goto r
	}
	c = ar
s:
	cs = m.G1
	if cs == 0 {
		goto t
	}
	e = D
	O = aq
u:
	ct = m.G1
	if ct == 0 {
		goto v
	}
	k = E
	p = O
	h = F
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	av = k
y:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(v == 1) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	ba = e
	bb = p
C:
	q = ba
	V = av
	z = bb
b:
	dj = m.G1
	if dj == 0 {
		goto D
	}
	W = q
	X = V
	f = z
	r = t
	A = u
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	ae = W
	aH = X
	aI = h
G:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(v == 2) != 0 {
		goto H
	}
	bn = r
I:
	af = ae
	ag = aH
	ah = aI
	C = bn
c:
	du = m.G1
	if du == 0 {
		goto J
	}
	bo = af
	bp = ag
	bq = f
	br = ah
	bs = C
	bt = A
K:
	dv = m.G1
	if dv == 0 {
		goto L
	}
	aJ = bo
M:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(v == 3) != 0 {
		goto N
	}
O:
	dz = m.G1
	if dz == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	D = bz
	E = bA
	aq = bF
	ar = bB
	F = bC
	t = bD
	u = bE
	goto o
a:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = ap
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ao
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 28
	m.StepsLeft = b
	return 0
p:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	v = bM
	goto q
r:
	G = 0
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	g = D
	n = 17280060
	w = G
	aL = G
R:
	bX = m.G1
	if bX == 2 {
		goto S
	}
	as = G
T:
	b4 = m.G1
	if b4 != 0 {
		goto U
	}
	o = base.B2i32(g == 0)
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	aO = G
	I = w
	J = o
X:
	b7 = m.G1
	if b7 == 0 {
		goto Y
	}
Z:
	b8 = m.G1
	aQ = 0
	if base.B2i32(b8 == aQ)|base.B2i32(as == aQ) != 0 {
		goto aa
	}
ab:
	ca = m.G1
	if ca == 0 {
		goto ac
	}
ad:
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	K = I
	L = J
d:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	au = n
ag:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(as == 1) != 0 {
		goto ah
	}
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		ai = D
		aj = E
		ak = aq
		al = ar
		am = F
		an = t
		ao = u
		ap = 0
		goto a
	}
	c = aY
	goto s
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g = bT
	n = bU
	w = bW
	aL = bV
	goto R
h:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aX
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aV
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 16
	aY = 0
	goto g
S:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto T
U:
	o = aL
	goto V
W:
	if o != 0 {
		K = w
		L = o
		goto d
	}
	if g&3 != 0 {
		K = w
		L = o
		goto d
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b6&31 != 12 {
		K = w
		L = o
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	aN = aM & -2
	aO = aN
	I = aM
	J = aN
	goto X
Y:
	at = aO
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == at {
		goto ad
	}
	aP = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if aP != 0 {
		at = aP
		goto ak
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2371(m, J, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aU = n
		aV = I
		aW = J
		aX = 0
		goto h
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aR = g + 20
	if I&1 != 0 {
		goto al
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cc
am:
	aY = aS
	goto g
al:
	aS = aR
	goto am
af:
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	au = ce
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2372(m, g, au)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cg = m.G1
	if cg == aT {
		aU = au
		aV = K
		aW = L
		aX = aT
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aZ
	O = base.B2i32(aZ == 2)
	goto u
v:
	if O != 0 {
		bo = e
		bp = E
		bq = O
		br = F
		bs = t
		bt = u
		goto K
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cu & -2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	a1 = int32(uint32(a0)>>22) & 127
	cv = *(*int32)(unsafe.Add(a, _consts[6]))
	k = a1
	p = a0
	h = base.B2i32(a1 == cv)
	goto w
x:
	if h != 0 {
		q = e
		V = k
		z = p
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, _consts[7]))
	if cx == k {
		q = e
		V = k
		z = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	a3 = base.B2i32(a2 == k)
	if a2 == k {
		q = e
		V = a3
		z = p
		goto b
	}
	av = a3
	goto y
z:
	aw = 0
	cz = m.G1
	if cz == 2 {
		goto an
	}
	P = e
	a4 = aw
	ay = aw
ao:
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	Q = aw
aq:
	cO = m.G1
	if cO == 0 {
		goto ar
	}
	x = a4
as:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(Q == a6) != 0 {
		goto at
	}
	y = P
au:
	cT = m.G1
	if cT != 0 {
		goto av
	}
	R = base.B2i32(y == -1)
aw:
	cU = m.G1
	if cU == 0 {
		goto ax
	}
	T = y
ay:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 0 {
		goto aB
	}
	U = T
i:
	c1 = m.G1
	if c1 == 0 {
		goto aC
	}
	az = U
aD:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(Q == 2) != 0 {
		goto aE
	}
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
j:
	a8 = 1
	dg = m.G1
	if dg == a8 {
		ai = e
		aj = av
		ak = p
		al = c
		am = h
		an = t
		ao = u
		ap = a8
		goto a
	}
	goto A
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ax)))
	cF = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	P = cE
	a4 = cG
	ay = cF
	goto ao
e:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aC
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto j
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	Q = cN
	goto aq
ar:
	cP = m.G0
	a5 = cP - 16
	m.G0 = a5
	x = a5
	goto as
at:
	m.StepsLeft = b - 1
	cR = Fn1919(m, P)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aA = P
		aB = ay
		aC = 0
		goto e
	}
	y = cR
	goto au
av:
	R = ay
	goto aw
ax:
	if R != 0 {
		cX = *(*int32)(unsafe.Add(a, _consts[9]))
		T = cX
		goto ay
	}
	if 3 <= uint32(y) {
		goto aH
	}
aI:
	m.G0 = x + 16
	goto j
aH:
	m.StepsLeft = b - 1
	S = Fn1926(m, y)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if cV != 1 {
		U = S
		goto i
	}
	m.StepsLeft = b - 1
	cW = Fn1916(m, S)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		U = S
		goto i
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16795006, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cZ = m.G1
	if cZ == a7 {
		aA = T
		aB = R
		aC = a7
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c2 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c2
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	az = c3
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16808549, x)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		aA = az
		aB = R
		aC = 2
		goto e
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	bb = di
	goto C
D:
	bc = q + 16
	if z&8192 != 0 {
		goto aJ
	}
	bd = bc
aK:
	dl = *(*int32)(unsafe.Add(a, uint32(q)+12))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = dl - be
	W = base.B2i32(bf <= 0)
	X = bd
	f = bf
	r = 2
	A = be
	goto E
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = dk
	goto aK
F:
	if W != 0 {
		af = W
		ag = X
		ah = h
		C = r
		goto c
	}
	B = X + A
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bg = (dn - 43) & 253
	s = base.B2i32(bg == 0)
	if bg != 0 {
		goto aL
	}
	bh = 4
aM:
	if uint32(f) < uint32(bh) {
		d = s
		aa = h
		goto f
	}
	bi = s + B
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if do != 48 {
		d = s
		aa = h
		goto f
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+1)))
	if dp != 120 {
		d = s
		aa = h
		goto f
	}
	Y = s | 2
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(B+Y))))
	Z = base.I32_extend8_s(dq)
	if uint32(Z-103) < 4294967290 {
		goto aN
	}
	bj = Y
aO:
	if uint32(Z-71) < 4294967290 {
		goto aP
	}
	bk = Y
aQ:
	if uint32(Z-58) < 4294967286 {
		goto aR
	}
	bl = Y
aS:
	d = bl
	aa = Z
f:
	aE = base.B2i32(uint32(f) <= uint32(d))
	if uint32(f) <= uint32(d) {
		af = d
		ag = aE
		ah = aa
		C = r
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(d+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ab)-58) {
		goto k
	}
	switch ab&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto k
	default:
		af = d
		ag = aE
		ah = ab
		C = r
		goto c
	}
aL:
	bh = 3
	goto aM
aN:
	bj = s
	goto aO
aP:
	bk = bj
	goto aQ
aR:
	bl = bk
	goto aS
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	if uint32(f) <= uint32(d) {
		aF = d
		aG = aE
		goto l
	}
	ac = d
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+B))))
	if 4294967285 < uint32(base.I32_extend8_s(ad)-58) {
		goto m
	}
	switch ad&255 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto m
	default:
		aF = ac
		aG = ad
	}
l:
	ae = aF
	aH = aG
	aI = ab
	goto G
aU:
	aF = f
	aG = ad
	goto l
m:
	bm = ac + 1
	if bm < f {
		ac = bm
		goto aT
	}
	goto aU
H:
	m.StepsLeft = b - 1
	ds = Fn1127(m, c, 16, ae)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		ai = ae
		aj = aH
		ak = f
		al = c
		am = aI
		an = r
		ao = A
		ap = 2
		goto a
	}
	bn = ds
	goto I
J:
	m.StepsLeft = b
	return C
L:
	dw = *(*int32)(unsafe.Add(a, _consts[11]))
	aJ = dw
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16794769, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		ai = aJ
		aj = bp
		ak = bq
		al = c
		am = br
		an = bs
		ao = bt
		ap = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var I, aX, aY, aZ, a0, a1, r, a2, a3, a4, a5, e, o, aj, ak, a6 int32
	var a7, a8, a9, ba, bb, bc, f, bd, be, al, b, am, s, bf, bg, bh int32
	var J, K, an, t, u, d, bi, ao, L, bj, bk, bl, bm, bn, ap, bo int32
	var bp, v, aq, bq, br, bs, bt, bu, bv, bw, ar, bx, as, g, at, by int32
	var bz, bA, au, bB, bC, N, bD, av, bE, bF, bG, bH, bI, bJ, bK, aw int32
	var bL, bM, bN, ax, bO, O, bP, bQ, P, bR, bS, bT, bU, bV, ay, bW int32
	var bX, az, Q, bY, bZ, b0, b1, b2, b3, b4, aA, b5, b6, R, b7, aB int32
	var b8, b9, w, ca, aC, cb, cc, S, T, cd, ce, cf, cg, ch, ci, aD int32
	var cj, ck, cl, aE, aF, cm, U, cn, aG, x, p, co, cp, cq, cr, cs int32
	var ct, y, cu, cv, cw, cx, z, V, W, X, cy, cz, cA, cB, cC, cD int32
	var cE, cF, aH, aI, cG, cH, aJ, cI, cJ, cK, cL, cM, cN, cO, A, cP int32
	var cQ, cR, aK, cS, B, cT, cU, cV, aL, C, D, cW, Y, cX, cY, cZ int32
	var c0, c1, h, c2, c3, c4, c5, c6, c7, Z, aa, ab, E, aM, aN, c8 int32
	var c9, da, db, dc, dd, de, aO, df, dg, ac, aP, ad, ae, dh, aQ, di int32
	var dj, aR, dk, dl, dm, dn, do, dp, dq, i, dr, ds, dt, aS, du, af int32
	var dv, q, F, G, dw, aT, dx, dy, ag, aU, aV, dz, dA, ah, dB, dC int32
	var dD, j, k, l, n, dE, dF, dG, dH, dI, dJ, H, dK, dL, dM int32
	var aW, ai int64
	I = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	e = l0
	o = l1
	aj = l2
	ak = I
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	f = I
k:
	bd = m.G1
	if bd == 0 {
		goto l
	}
	b = aj
	am = I
	s = ak
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	t = e
	u = o
	d = s
o:
	bi = m.G1
	ao = 0
	if base.B2i32(bi == ao)|base.B2i32(f == ao) != 0 {
		goto p
	}
	O = t
q:
	bP = m.G1
	if bP == 0 {
		goto r
	}
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	U = O
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	x = U
	p = u
w:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	B = x
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	C = B
	D = p
A:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	af = C
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	q = af
	F = D
	G = d
b:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	dy = m.G1
	if dy == 0 {
		goto G
	}
	ag = q
	aU = F
	aV = G
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	ah = aU
J:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = a2
	o = a3
	aj = a4
	ak = a5
	goto i
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = n
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	m.StepsLeft = c
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	f = bc
	goto k
l:
	be = m.G0
	al = be - 96
	m.G0 = al
	b = al
	am = 1
	s = base.B2i32(e <= 0)
	goto m
n:
	if s != 0 {
		q = e
		F = o
		G = s
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	if e != 1 {
		goto N
	}
	J = 2
	K = am
O:
	an = base.B2i32(K == 0)
	if K == 0 {
		q = e
		F = an
		G = J
		goto b
	}
	t = b + 12
	u = an
	d = J
	goto o
N:
	bh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = bh
	K = base.B2i32(e == 2)
	goto O
p:
	L = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	v = t
	aq = L
Q:
	bq = m.G1
	if bq == 2 {
		goto R
	}
	ar = L
S:
	bx = m.G1
	if bx == 0 {
		goto T
	}
	g = aq
	at = L
U:
	by = m.G1
	if by == 0 {
		goto V
	}
W:
	bA = m.G1
	au = 0
	if base.B2i32(bA == au)|base.B2i32(ar == au) != 0 {
		goto X
	}
	N = g
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
aa:
	av = N
ab:
	bE = m.G1
	if bE == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bO = m.G1
	if bO == 1 {
		j = t
		k = u
		l = d
		n = 0
		goto a
	}
	O = ax
	goto q
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 8
	bn = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	bp = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	v = bo
	aq = bp
	goto Q
ad:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = v
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = g
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 8
	ax = 0
	goto c
R:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ar = bw
	goto S
T:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	g = as
	at = base.B2i32(as == 0)
	goto U
V:
	if at != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if bz&31 == 5 {
		av = g
		goto ab
	}
d:
	goto W
X:
	m.StepsLeft = c - 1
	bB = Fn4447(m, g, 5, 16845851, 3377)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto ad
	}
	N = bB
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	goto aa
ac:
	ax = av
	goto c
r:
	aW = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	goto s
t:
	P = 0
	bR = m.G1
	if bR == 2 {
		goto ae
	}
	az = P
	Q = P
af:
	bY = m.G1
	if bY == 2 {
		goto ag
	}
	aA = P
ah:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	R = az
aj:
	b7 = m.G1
	aB = 0
	if base.B2i32(b7 == aB)|base.B2i32(aA == aB) != 0 {
		goto ak
	}
	w = Q
al:
	ca = m.G1
	if ca == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = 1
	cm = m.G1
	if cm == aF {
		j = O
		k = u
		l = d
		n = aF
		goto a
	}
	U = aE
	goto u
ae:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ay)))
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	az = bW
	Q = bX
	goto af
an:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = R
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Q
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aE = 0
	goto e
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aA = b4
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, _consts[12]))
	R = b6
	goto aj
ak:
	m.StepsLeft = c - 1
	b8 = Fn2825(m, R, 24, 18007488)
	a = m.M
	c = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto an
	}
	w = b8
	goto al
am:
	aC = w + 20
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if cb&1 == 0 {
		goto ao
	}
	S = aC
ap:
	T = S + 16
	*(*int32)(unsafe.Add(a, uint32(S+20))) = T
	*(*int32)(unsafe.Add(a, uint32(T))) = T
	aE = w
	goto e
ao:
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	S = cc
	goto ap
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 908
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 909
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 17887288
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ai
	if d == 2 {
		goto aq
	}
	aG = d >> 1
ar:
	x = b + 36
	p = aG
	goto w
aq:
	aG = -1
	goto ar
x:
	cp = m.G1
	if cp == 2 {
		goto as
	}
	z = x
	V = 56
	W = p
	X = 16921337
at:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto au
	}
	aH = 0
av:
	if base.B2i32(cy == 0)|base.B2i32(aH == 0) != 0 {
		goto aw
	}
	aJ = z
ax:
	cI = m.G1
	if cI == 0 {
		aK = aJ
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cS = m.G1
	if cS == 1 {
		j = x
		k = p
		l = d
		n = 2
		goto a
	}
	B = aK
	goto y
as:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 16
	ct = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cu
	V = cx
	W = cv
	X = cw
	goto at
ay:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aI
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = V
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aK = 0
	goto f
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aH = cF
	goto av
aw:
	aI = 0
	m.StepsLeft = c - 1
	cG = Fn1224(m, z, W, 15, 8, aI, X, V)
	a = m.M
	c = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ay
	}
	aJ = cG
	goto ax
z:
	if B != 0 {
		ag = B
		aU = p
		aV = d
		goto H
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cV | 1
	aL = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	C = b + 4
	D = aL
	goto A
B:
	Y = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	Z = 910
	aa = C
	ab = 911
	E = D
	aM = Y
	aN = Y
aA:
	c8 = m.G1
	if c8 == 2 {
		goto aB
	}
	aO = Y
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
	ad = aM
	ae = aN
aE:
	dh = m.G1
	aQ = 0
	if base.B2i32(dh == aQ)|base.B2i32(aO == aQ) != 0 {
		goto aF
	}
	aR = E
aG:
	dk = m.G1
	if dk == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		j = C
		k = D
		l = d
		n = 3
		goto a
	}
	af = aS
	goto C
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	c3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	Z = c2
	aa = c3
	ab = c4
	E = c5
	aM = c7
	aN = c6
	goto aA
aI:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ad
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	aS = 0
	goto g
aB:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aO = de
	goto aC
aD:
	dg = m.G0
	ac = dg - 16
	m.G0 = ac
	aP = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aP
	ad = aP
	ae = ac
	goto aE
aF:
	m.StepsLeft = c - 1
	di = Fn2501(m, ad, Z, aa, ab, E)
	a = m.M
	c = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aI
	}
	aR = di
	goto aG
aH:
	m.G0 = ae + 16
	aS = aR
	goto g
D:
	m.G0 = b + 96
	m.StepsLeft = c
	return af
E:
	aT = 1
	m.StepsLeft = c - 1
	Fn6954(m, q, aT, 2)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == aT {
		j = q
		k = F
		l = G
		n = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ah = dA
	goto J
K:
	m.StepsLeft = c - 1
	Fn1343(m, ag, ah)
	a = m.M
	c = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		j = ag
		k = ah
		l = aV
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bj, bk, bl, bm, bn, g, bo, bp, bq, br, bs, bt, bu, bv, c int32
	var p, e, aE, aF, V, aG, G, bw, bx, by, bz, bA, bB, bC, q, bD int32
	var bE, aH, t, H, k, bF, bG, aI, bH, W, X, aJ, bI, bJ, aK, Y int32
	var aL, bK, bL, d, I, J, h, f, bM, aM, Z, bN, aN, u, bO, bP int32
	var bQ, bR, bS, v, bT, bU, bV, bW, bX, w, r, aO, aP, aa, bY, bZ int32
	var b0, b1, b2, b3, b4, K, b5, b6, aQ, b7, b8, ab, i, b9, L, ca int32
	var aR, cb, cc, N, cd, ce, O, cf, cg, aS, ch, ac, ci, cj, ck, ad int32
	var ae, af, cl, aT, cm, cn, co, ag, ah, ai, aj, ak, cp, cq, cr, cs int32
	var ct, cu, x, cv, cw, cx, cy, al, cz, P, cA, cB, cC, aU, cD, aV int32
	var y, cE, am, cF, cG, aW, cH, aX, an, s, Q, cI, cJ, aY, aZ, l int32
	var n, a0, a1, cK, cL, cM, ao, cN, ap, cO, cP, cQ, a2, a3, cR, aq int32
	var a4, cS, R, a5, ar, S, as, cT, cU, cV, a6, a7, a8, a9, ba, cW int32
	var bb, bc, at, bd, be, au, cX, bf, cY, bg, bh, av, aw, ax, ay, T int32
	var cZ, U, az, aA, aB, aC, aD, c0, bi, c1, c2, z, A, B, C, D int32
	var E, F, c3, c4, c5, c6, c7, c8, j, c9, da, db int32
	_ = cm
	o = 0
	bj = m.G1
	if bj == 2 {
		goto j
	}
	c = l0
	p = l1
	e = l2
	aE = o
	aF = o
	V = o
	aG = o
	G = o
k:
	bw = m.G1
	if bw == 2 {
		goto l
	}
	q = o
m:
	bD = m.G1
	if bD == 0 {
		goto n
	}
	t = aE
	H = aF
	k = aG
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	d = p
	I = t
	J = H
	h = V
	f = G
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	Z = I
s:
	bN = m.G1
	aN = 0
	if base.B2i32(bN == aN)|base.B2i32(q == aN) != 0 {
		goto t
	}
u:
	al = Z
c:
	cz = m.G1
	if cz != 0 {
		goto v
	}
	P = base.B2i32(d&1 == 0)
w:
	cA = m.G1
	if P|cA != 0 {
		goto x
	}
	y = d >> 1
y:
	cE = m.G1
	if cE != 0 {
		goto z
	}
	am = base.B2i32(0 <= y)
A:
	cF = m.G1
	cG = m.G1
	if cG != 0 {
		goto B
	}
	if am != 0 {
		s = y
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&8192 != 0 {
		goto C
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aX = cH
D:
	an = aX + y
	if 0 <= an {
		s = an
		goto d
	}
	aY = an
	aZ = 1
E:
	l = aY
	n = aZ
	a0 = base.B2i32(f == 0)
F:
	if a0 != 0 {
		goto G
	}
	a1 = 1
H:
	if a1 != 0 {
		goto I
	}
	ap = h
J:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	ar = c
	S = d
	as = ap
L:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	a6 = ar
	a7 = S
	a8 = l
	a9 = n
	ba = as
P:
	cW = m.G1
	if cW != 0 {
		goto Q
	}
	bb = e + 12
R:
	bc = a7
	at = a8
	bd = a9
	be = ba
	au = bb
S:
	cX = m.G1
	if cX == 0 {
		goto T
	}
	bg = au
	bh = be
U:
	av = bg
	aw = bc
	ax = at
	ay = bd
	T = bh
e:
	cZ = m.G1
	if cZ == 0 {
		goto V
	}
	U = av
	az = aw
	aA = ax
	aB = ay
	aC = T
	aD = f
f:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(q == 4) != 0 {
		goto W
	}
X:
	c2 = m.G1
	if c2 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bo
	p = bv
	e = bp
	aE = bq
	aF = br
	V = bs
	aG = bt
	G = bu
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = F
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = E
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 32
	m.StepsLeft = b
	return 0
l:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	q = bC
	goto m
n:
	bE = m.G0
	aH = bE - 16
	m.G0 = aH
	t = 1
	H = base.B2i32(c <= 0)
	k = aH
	goto o
p:
	if H != 0 {
		U = c
		az = p
		aA = t
		aB = H
		aC = V
		aD = G
		goto f
	}
	bG = base.B2i32(c == 1)
	if c == 1 {
		goto Z
	}
	aI = p + 4
	bH = *(*int32)(unsafe.Add(a, uint32(aI)))
	W = aI
	X = bH
	aJ = base.B2i32(c == 2)
aa:
	if aJ == 0 {
		U = c
		az = p
		aA = t
		aB = W
		aC = X
		aD = G
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = m.G0
	aK = 16
	Y = bJ - aK
	m.G0 = Y
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aL
	bK = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bL = Fn6941(m, bK)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + aK
	d = bI
	I = base.B2i32(c != 2)
	J = W
	h = X
	f = base.B2i32(bL != 0)
	goto q
Z:
	W = bG
	X = 2
	aJ = t
	goto aa
r:
	if I != 0 {
		al = I
		goto c
	}
	aM = base.B2i32(f == 0)
	if f == 0 {
		al = aM
		goto c
	}
	Z = aM
	goto s
t:
	u = 0
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	w = 16788658
	r = u
	aO = u
	aP = u
	aa = u
ac:
	bY = m.G1
	if bY == 2 {
		goto ad
	}
	K = u
ae:
	b5 = m.G1
	if b5 == 0 {
		goto af
	}
	ab = aO
	i = aP
ag:
	b9 = m.G1
	if b9 == 0 {
		goto ah
	}
	L = ab
ai:
	ca = m.G1
	aR = 0
	if base.B2i32(ca == aR)|base.B2i32(K == aR) != 0 {
		goto aj
	}
	N = L
ak:
	cd = m.G1
	if cd == 0 {
		goto al
	}
	O = aa
am:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(K == 1) != 0 {
		goto an
	}
	ac = r
ao:
	ci = m.G1
	if ci == 0 {
		goto ap
	}
	ad = w
	ae = ac
	af = N
aq:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(K == 2) != 0 {
		goto ar
	}
g:
	co = m.G1
	if co == 0 {
		goto as
	}
h:
	cy = m.G1
	if cy == 1 {
		z = c
		A = d
		B = Z
		C = J
		D = h
		E = f
		F = 0
		goto a
	}
	goto u
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = bT
	r = bX
	aO = bU
	aP = bV
	aa = bW
	goto ac
b:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ak
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aj
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	goto h
ad:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	K = b4
	goto ae
af:
	b6 = m.G0
	aQ = b6 - 16
	m.G0 = aQ
	m.StepsLeft = b - 1
	b7 = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ab = base.B2i32(b8 == 2)
	i = aQ
	goto ag
ah:
	if ab != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	L = i + 8
	goto ai
aj:
	m.StepsLeft = b - 1
	cb = Fn7181(m, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		ag = w
		ah = r
		ai = L
		aj = aa
		ak = 0
		goto b
	}
	N = cb
	goto ak
al:
	ce = *(*int32)(unsafe.Add(a, uint32(i)+8))
	O = ce
	goto am
an:
	m.StepsLeft = b - 1
	cg = Fn2352(m, 0, N, O, w, r)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ch = m.G1
	if ch == aS {
		ag = w
		ah = r
		ai = N
		aj = O
		ak = aS
		goto b
	}
	ac = cg
	goto ao
ap:
	cj = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ac
	ck = *(*int32)(unsafe.Add(a, _consts[14]))
	ad = cj
	ae = ck
	af = i + 12
	goto aq
ar:
	aT = 1
	m.StepsLeft = b - 1
	cm = Fn7065(m, ad, ae, aT, af)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == aT {
		ag = ad
		ah = ae
		ai = af
		aj = O
		ak = 2
		goto b
	}
	goto g
as:
	m.G0 = i + 16
	goto h
v:
	P = al
	goto w
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(q == 1) != 0 {
		goto at
	}
	aV = P
au:
	y = aV
	goto y
at:
	m.StepsLeft = b - 1
	cC = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cD = m.G1
	if cD == aU {
		z = c
		A = d
		B = P
		C = J
		D = h
		E = f
		F = aU
		goto a
	}
	aV = cC
	goto au
z:
	am = J
	goto A
B:
	l = y
	n = am
	a0 = f
	goto F
d:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&8192 == 0 {
		goto av
	}
	if uint32(s) < uint32(int32(uint32(Q)>>15)&127) {
		a6 = c
		a7 = d
		a8 = s
		a9 = Q
		ba = h
		goto P
	}
aw:
	aY = s
	aZ = 0
	goto E
C:
	aX = int32(uint32(aW)>>15) & 127
	goto D
av:
	cI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cI <= s {
		goto aw
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bc = d
	at = s
	bd = Q
	be = h
	au = cJ
	goto S
G:
	a1 = cF
	goto H
I:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 2) != 0 {
		goto ax
	}
	ao = h
ay:
	cN = m.G1
	if cN == 0 {
		av = c
		aw = d
		ax = l
		ay = n
		T = ao
		goto e
	}
	ap = ao
	goto J
ax:
	m.StepsLeft = b - 1
	cL = Fn7129(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		z = c
		A = d
		B = l
		C = n
		D = h
		E = f
		F = 2
		goto a
	}
	ao = cL
	goto ay
K:
	cP = base.B2i32(c != 1)
	if c != 1 {
		av = cP
		aw = d
		ax = l
		ay = n
		T = ap
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[15]))
	a2 = 0
	if n == a2 {
		aq = a2
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&8192 != 0 {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = cR
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&8192 != 0 {
		goto aA
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+12)))
	R = cS
aB:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = l - aq
	a5 = 0 - R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = a5
	ar = a5
	S = cQ
	as = R
	goto L
az:
	aq = int32(uint32(a3)>>15) & 127
	goto i
aA:
	R = int32(uint32(a4)>>15) & 127
	goto aB
M:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16874542, k)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		z = ar
		A = S
		B = l
		C = n
		D = as
		E = f
		F = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = a6
	goto R
T:
	bf = at<<2 + au
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = bf
	bh = cY
	goto U
V:
	m.G0 = k + 16
	m.StepsLeft = b
	return T
W:
	bi = 1
	m.StepsLeft = b - 1
	Fn6954(m, U, bi, 2)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == bi {
		z = U
		A = az
		B = aA
		C = aB
		D = aC
		E = aD
		F = 4
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, b5, b6, b7, b8, b9, e, ca, cb, cc, cd, ce, cf, cg, ch, u int32
	var P, c, Q, R, a5, S, f, ci, cj, ck, cl, cm, cn, co, k, cp int32
	var cq, v, a6, cr, cs, a7, ar, a8, ct, a9, cu, as, ba, bb, bc, g int32
	var w, l, n, at, x, cv, bd, cw, cx, be, cy, aa, ab, cz, bf, cA int32
	var cB, au, cC, bg, bh, ac, av, aw, ax, bi, cD, cE, cF, bj, ay, bk int32
	var cG, cH, ad, o, cI, bl, cJ, T, cK, cL, cM, cN, cO, U, cP, cQ int32
	var cR, cS, cT, V, y, bm, bn, az, cU, cV, cW, cX, cY, cZ, c0, ae int32
	var c1, c2, bo, c3, c4, aA, h, c5, af, c6, bp, c7, c8, ag, c9, da int32
	var ah, db, dc, bq, dd, aB, de, df, dg, aC, aD, aE, dh, br, di, dj int32
	var dk, aF, aG, aH, aI, aJ, dl, dm, dn, do, dp, dq, W, dr, ds, dt int32
	var bs, du, dv, aK, bt, bu, bv, i, z, p, q, aL, A, dw, bw, dx int32
	var dy, bx, dz, ai, aj, dA, dB, dC, aM, dD, by, X, B, C, d, D int32
	var E, F, dE, bz, bA, bB, aN, dF, aO, dG, dH, dI, dJ, dK, aP, dL int32
	var dM, dN, Y, bC, bD, dO, dP, dQ, dR, dS, dT, dU, bE, dV, bF, dW int32
	var ak, al, dX, bG, aQ, dY, dZ, r, d0, aR, bH, d1, bI, bJ, d2, d3 int32
	var d4, d5, d6, d7, aS, d8, d9, ea, bK, eb, aT, ec, am, aU, aV, aW int32
	var aX, aY, aZ, ed, bL, ee, ef, bM, bN, bO, bP, bQ, bR, bS, eg, bT int32
	var eh, an, bU, ao, ei, a0, ej, ek, el, em, en, a1, eo, ep, eq, Z int32
	var bV, bW, er, es, et, eu, ev, ew, ex, bX, ey, bY, ez, ap, aq, eA int32
	var bZ, a2, eB, eC, s, eD, a3, b0, eE, b1, b2, eF, eG, eH, eI, eJ int32
	var eK, a4, eL, eM, eN, b3, eO, b4, eP, G, H, I, J, K, L, N int32
	var O, eQ, eR, eS, eT, eU, eV, j, eW, eX, eY int32
	_ = di
	t = 0
	b5 = m.G1
	if b5 == 2 {
		goto h
	}
	u = l0
	P = l1
	c = l2
	Q = t
	R = t
	a5 = t
	S = t
	f = t
i:
	ci = m.G1
	if ci == 2 {
		goto j
	}
	k = t
k:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto l
	}
	v = base.B2i32(2 <= uint32(u))
m:
	if v != 0 {
		goto n
	}
	a6 = 1
o:
	if a6 != 0 {
		goto p
	}
	am = u
	aU = P
	aV = Q
	aW = R
	aX = v
	aY = S
	aZ = f
q:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(k == 4) != 0 {
		goto r
	}
s:
	ef = m.G1
	if ef == 0 {
		goto t
	}
	bM = am
	bN = aU
	bO = aV
	bP = aW
	bQ = aX
	bR = aY
	bS = aZ
u:
	eg = m.G1
	if eg == 0 {
		goto v
	}
	ao = bM
w:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(k == 5) != 0 {
		goto x
	}
	b4 = ao
y:
	eP = m.G1
	if eP == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 32
	b9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = ca
	P = ch
	c = cb
	Q = cc
	R = cd
	a5 = ce
	S = cf
	f = cg
	goto i
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = O
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = N
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 32
	m.StepsLeft = b
	return 0
j:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	k = co
	goto k
l:
	v = a5
	goto m
n:
	a6 = cp
	goto o
p:
	cr = m.G1
	if cr == 0 {
		goto A
	}
	ba = u
	bb = P
	bc = R
	g = v
	w = S
B:
	l = ba
	n = bb
	at = Q
	x = bc
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = m.G1
	if cv == 0 {
		goto D
	}
	aa = l
	ab = at
E:
	cz = m.G1
	bf = 0
	if base.B2i32(cz == bf)|base.B2i32(k == bf) != 0 {
		goto F
	}
	au = ab
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	bh = aa
	ac = n
	av = au
	aw = x
	ax = g
	bi = w
I:
	cD = m.G1
	if cD == 0 {
		goto J
	}
	ad = bh
	o = bi
K:
	cI = m.G1
	if ad != 0 {
		goto L
	}
	bl = 1
M:
	if bl != 0 {
		goto N
	}
O:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	bt = ad
	bu = ac
	bv = aw
	i = ax
	z = f
Q:
	p = bt
	q = bu
	aL = av
	A = bv
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = m.G1
	if dw == 0 {
		goto S
	}
	ai = p
	aj = aL
T:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(k == 2) != 0 {
		goto U
	}
	aM = aj
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	X = ai
	B = q
	C = aM
	d = A
	D = i
	E = o
	F = z
b:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	aN = X
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 3) != 0 {
		goto Z
	}
	aT = aN
aa:
	ec = m.G1
	if ec == 0 {
		goto ab
	}
	am = aT
	aU = B
	aV = C
	aW = d
	aX = D
	aY = E
	aZ = F
	goto q
A:
	if u != 0 {
		bh = u
		ac = P
		av = Q
		aw = R
		ax = v
		bi = S
		goto I
	}
	cs = m.G0
	a7 = 16
	ar = cs - a7
	m.G0 = ar
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a8
	ct = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	a9 = Fn6941(m, ct)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + a7
	cu = base.B2i32(base.B2i32(a9 != 0) == 0)
	if base.B2i32(a9 != 0) == 0 {
		bM = cu
		bN = P
		bO = Q
		bP = R
		bQ = v
		bR = S
		bS = f
		goto u
	}
	as = 0
	ba = as
	bb = as
	bc = as
	g = c + 12
	w = c + 20
	goto B
D:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&8192 == 0 {
		goto ac
	}
	if uint32(int32(uint32(bd)>>15)&127) <= uint32(l) {
		X = l
		B = n
		C = g
		d = x
		D = g
		E = w
		F = f
		goto b
	}
	be = g
ad:
	cy = *(*int32)(unsafe.Add(a, uint32(n+be)))
	aa = l + 1
	ab = cy
	goto E
ac:
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if cw <= l {
		X = l
		B = n
		C = at
		d = x
		D = g
		E = w
		F = f
		goto b
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	be = cx
	goto ad
F:
	m.StepsLeft = b - 1
	cA = Fn7129(m, ab)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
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
	au = cA
	goto G
H:
	bg = base.B2i32(au&-3 != 0)
	l = aa
	n = n + 4
	at = bg
	x = x + bg
	goto C
J:
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	cF = m.G0
	bj = 16
	ay = cF - bj
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bk
	cG = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	cH = Fn6941(m, cG)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + bj
	ad = base.B2i32(base.B2i32(cH != 0) == 0)
	o = cE
	goto K
L:
	bl = cI
	goto M
N:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 1) != 0 {
		goto ae
	}
af:
	goto O
ae:
	T = 0
	cK = m.G1
	if cK == 2 {
		goto ag
	}
	V = 16878565
	y = T
	bm = T
	bn = T
	az = T
ah:
	cU = m.G1
	if cU == 2 {
		goto ai
	}
	ae = T
aj:
	c1 = m.G1
	if c1 == 0 {
		goto ak
	}
	aA = bm
	h = bn
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
	af = aA
an:
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(ae == bp) != 0 {
		goto ao
	}
	ag = af
ap:
	c9 = m.G1
	if c9 == 0 {
		goto aq
	}
	ah = az
ar:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(ae == 1) != 0 {
		goto as
	}
	aB = y
at:
	de = m.G1
	if de == 0 {
		goto au
	}
	aC = V
	aD = aB
	aE = ag
av:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ae == 2) != 0 {
		goto aw
	}
d:
	dk = m.G1
	if dk == 0 {
		goto ax
	}
e:
	bs = 1
	du = m.G1
	if du == bs {
		G = ad
		H = ac
		I = av
		J = aw
		K = ax
		L = o
		N = f
		O = bs
		goto a
	}
	goto af
ag:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 20
	cO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	cQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(U)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = cP
	y = cT
	bm = cQ
	bn = cR
	az = cS
	goto ah
c:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aJ
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = aI
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	goto e
ai:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ae = c0
	goto aj
ak:
	c2 = m.G0
	bo = c2 - 16
	m.G0 = bo
	m.StepsLeft = b - 1
	c3 = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aA = base.B2i32(c4 == 2)
	h = bo
	goto al
am:
	if aA != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	af = h + 8
	goto an
ao:
	m.StepsLeft = b - 1
	c7 = Fn7181(m, af)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aF = V
		aG = y
		aH = af
		aI = az
		aJ = 0
		goto c
	}
	ag = c7
	goto ap
aq:
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = da
	goto ar
as:
	m.StepsLeft = b - 1
	dc = Fn2352(m, 0, ag, ah, V, y)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dd = m.G1
	if dd == bq {
		aF = V
		aG = y
		aH = ag
		aI = ah
		aJ = bq
		goto c
	}
	aB = dc
	goto at
au:
	df = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	dg = *(*int32)(unsafe.Add(a, _consts[14]))
	aC = df
	aD = dg
	aE = h + 12
	goto av
aw:
	br = 1
	m.StepsLeft = b - 1
	di = Fn7065(m, aC, aD, br, aE)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == br {
		aF = aC
		aG = aD
		aH = aE
		aI = ah
		aJ = 2
		goto c
	}
	goto d
ax:
	m.G0 = h + 16
	goto e
P:
	aK = 0
	bt = aK
	bu = aK
	bv = aK
	i = c + 12
	z = c + 20
	goto Q
S:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw&8192 == 0 {
		goto ay
	}
	if uint32(int32(uint32(bw)>>15)&127) <= uint32(p) {
		X = p
		B = q
		C = i
		d = A
		D = i
		E = o
		F = z
		goto b
	}
	bx = i
az:
	dz = *(*int32)(unsafe.Add(a, uint32(q+bx)))
	ai = p + 1
	aj = dz
	goto T
ay:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if dx <= p {
		X = p
		B = q
		C = aL
		d = A
		D = i
		E = o
		F = z
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = dy
	goto az
U:
	m.StepsLeft = b - 1
	dB = Fn1474(m, aj, o)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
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
	aM = dB
	goto V
W:
	by = base.B2i32(aM != 0)
	p = ai
	q = q + 4
	aL = by
	A = A + by
	goto R
X:
	bz = 0
	bA = base.B2i32(d+1073741824 < bz)
	if bA != bz {
		aN = bA
		goto Y
	}
	bB = 1
	m.StepsLeft = b
	return d<<(uint(bB)%32) | bB
Z:
	aO = 0
	dG = m.G1
	if dG == 2 {
		goto aA
	}
	Y = d
	bC = aO
	bD = aO
aB:
	dO = m.G1
	if dO == 2 {
		goto aC
	}
	bE = aO
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	ak = bC
	al = bD
aF:
	dX = m.G1
	bG = 0
	if base.B2i32(dX == bG)|base.B2i32(bE == bG) != 0 {
		goto aG
	}
	r = ak
aH:
	d0 = m.G1
	if d0 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eb = m.G1
	if eb == 1 {
		G = aN
		H = B
		I = C
		J = d
		K = D
		L = E
		N = F
		O = 3
		goto a
	}
	aT = bK
	goto aa
aA:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	dM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	Y = dL
	bC = dM
	bD = dN
	goto aB
aJ:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Y
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = al
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	bK = 0
	goto f
aC:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bE = dU
	goto aD
aE:
	bF = Y >> 31
	dW = *(*int32)(unsafe.Add(a, _consts[16]))
	ak = dW
	al = bF ^ Y - bF
	goto aF
aG:
	aQ = 1
	m.StepsLeft = b - 1
	dY = Fn1604(m, ak, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == aQ {
		goto aJ
	}
	r = dY
	goto aH
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if aR&16384 != 0 {
		goto aK
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = al
	bI = aR
	bJ = 1
aL:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bJ
	if Y < 0 {
		goto aM
	}
aN:
	bK = r
	goto f
aK:
	bH = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	bI = bH
	bJ = al
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(r))) = bI & -8193
	goto aN
ab:
	m.StepsLeft = b
	return aT
r:
	bL = 1
	m.StepsLeft = b - 1
	Fn6954(m, am, 0, bL)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == bL {
		G = am
		H = aU
		I = aV
		J = aW
		K = aX
		L = aY
		N = aZ
		O = 4
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&8192 != 0 {
		goto aO
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	an = eh
aP:
	if 0 <= an+1073741824 {
		goto aQ
	}
	ao = an
	goto w
aO:
	an = int32(uint32(bT)>>15) & 127
	goto aP
aQ:
	bU = 1
	m.StepsLeft = b
	return an<<(uint(bU)%32) | bU
x:
	a0 = 0
	ej = m.G1
	if ej == 2 {
		goto aR
	}
	Z = ao
	bV = a0
	bW = a0
aS:
	er = m.G1
	if er == 2 {
		goto aT
	}
	bX = a0
aU:
	ey = m.G1
	if ey == 0 {
		goto aV
	}
	ap = bV
	aq = bW
aW:
	eA = m.G1
	bZ = 0
	if base.B2i32(eA == bZ)|base.B2i32(bX == bZ) != 0 {
		goto aX
	}
	s = ap
aY:
	eD = m.G1
	if eD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eO = m.G1
	if eO == 1 {
		G = ao
		H = bN
		I = bO
		J = bP
		K = bQ
		L = bR
		N = bS
		O = 5
		goto a
	}
	b4 = b3
	goto y
aR:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(a1)))
	ep = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	Z = eo
	bV = ep
	bW = eq
	goto aS
a0:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Z
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = aq
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 12
	b3 = 0
	goto g
aT:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bX = ex
	goto aU
aV:
	bY = Z >> 31
	ez = *(*int32)(unsafe.Add(a, _consts[16]))
	ap = ez
	aq = bY ^ Z - bY
	goto aW
aX:
	a2 = 1
	m.StepsLeft = b - 1
	eB = Fn1604(m, ap, a2, a2)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == a2 {
		goto a0
	}
	s = eB
	goto aY
aZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if a3&16384 != 0 {
		goto a1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(s+16)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = aq
	b1 = a3
	b2 = 1
a2:
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b2
	if Z < 0 {
		goto a3
	}
a4:
	b3 = s
	goto g
a1:
	b0 = a3&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	b1 = b0
	b2 = aq
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(s))) = b1 & -8193
	goto a4
z:
	m.StepsLeft = b
	return b4
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	g = o
	l = q
w:
	aD = aA
	h = aB
	j = aC
	al = p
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
	aR = g
	aS = aN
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
	o = a6
	p = a7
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
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = K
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
	Fn5918(m, c)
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
	Fn1409(m, c)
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
	bv = Fn5133(m, ag, U)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		E = U
		F = h
		G = d
		H = e
		I = j
		J = g
		K = al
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
		ad = g
		ae = r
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
		ad = g
		ae = r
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
		B = g
		C = r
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
		ad = g
		ae = r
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
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		E = W
		F = h
		G = d
		H = e
		I = j
		J = g
		K = r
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
	Fn2455(m, c)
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
	bL = *(*int32)(unsafe.Add(a, _consts[17]))
	ap = bL
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16862198, 0)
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
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var s, c, h, i, j, S, t, u, v, T, w, U, V, W, x, y int32
	var X, Y, Z, aa, ab, z, ac, A, ad, B, k, l, C, ae, af, ag int32
	var ah, ai, D, E, F, aj, ak, e, al, am, d, n, G, an, H, I int32
	var ao, aR, ap, aq, J, ar, K, as, L, o, p, aS, N, aT, at, aU int32
	var au, aV, av, aw, q, ax, f int32
	var O, ay, aW, aX, az, aY, aZ, aA, aB, P, aC, a0, a1, aD, g, aE int64
	var a2, aF, aG, Q, aH, a3, aI, r, a4, aJ, a5, aK, a6, aL, aM, aN int64
	var aO, a7, aP, aQ, R int64
	s = 0
	O = base.I64_extend_i32_s(s - l6)
	if uint32(l3) < uint32(l5) {
		goto f
	}
	c = l5
g:
	if c == 0 {
		g = O
		goto b
	}
	if c != 1 {
		goto h
	}
	aC = O
	T = s
i:
	w = T << 2
	a0 = int64(*(*uint32)(unsafe.Add(a, uint32(l2+w))))
	a1 = int64(*(*uint32)(unsafe.Add(a, uint32(l4+w))))
	aD = a0 - a1 + aC
	*(*uint32)(unsafe.Add(a, uint32(l0+w))) = uint32(aD)
	g = aD >> 32
b:
	if uint32(l3) < uint32(l5) {
		goto j
	}
	if uint32(l3) <= uint32(l5) {
		R = g
		e = c
		goto c
	}
	ai = c << 2
	D = l2 + ai
	aO = g
	E = c
	F = l0 + ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aO == 0 {
		d = E
		goto d
	}
	a7 = int64(*(*uint32)(unsafe.Add(a, uint32(D))))
	aP = a7 - 1
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aP)
	aj = 4
	aQ = aP >> 32
	ak = E + 1
	if l3 != ak {
		D = D + aj
		aO = aQ
		E = ak
		F = F + aj
		goto k
	}
	R = aQ
	e = l3
c:
	if R == 0 {
		d = e
		goto d
	}
	al = 1
	if uint32(l1) <= uint32(e) {
		f = al
		goto a
	}
	am = (l1 - e) << 2
	if am == 0 {
		f = al
		goto a
	}
	base.MemoryFill(m, l0+e<<2, int32(255), am)
	m.StepsLeft = b
	return 1
f:
	c = l3
	goto g
h:
	h = l0
	ay = O
	i = l4
	j = l2
	S = s
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	az = aW - aX + ay
	*(*uint32)(unsafe.Add(a, uint32(h))) = uint32(az)
	t = 4
	aY = int64(*(*uint32)(unsafe.Add(a, uint32(j+t))))
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(i+t))))
	aA = 32
	aB = aY - aZ + az>>(uint(aA)%64)
	*(*uint32)(unsafe.Add(a, uint32(h+t))) = uint32(aB)
	P = aB >> (uint(aA) % 64)
	u = 8
	v = S + 2
	if c&-2 != v {
		h = h + u
		ay = P
		i = i + u
		j = j + u
		S = v
		goto l
	}
	if c&1 == 0 {
		g = P
		goto b
	}
	aC = P
	T = v
	goto i
a:
	m.StepsLeft = b
	return f
d:
	n = 0
	if base.B2i32(l0 == l2)&base.B2i32(l1 == l3) != 0 {
		f = n
		goto a
	}
	if uint32(d) < uint32(l3) {
		goto m
	}
	q = d
n:
	if uint32(l1) <= uint32(q) {
		f = n
		goto a
	}
	ax = (l1 - q) << 2
	if ax == 0 {
		f = n
		goto a
	}
	base.MemoryFill(m, l0+q<<2, int32(0), ax)
	f = n
	goto a
j:
	U = (l5 - c) & 3
	if U == 0 {
		goto o
	}
	V = c << 2
	W = c
	aE = g
	x = l4 + V
	y = l0 + V
	X = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
	aF = aE - a2
	*(*uint32)(unsafe.Add(a, uint32(y))) = uint32(aF)
	Y = 4
	Z = 1
	aa = W + Z
	aG = aF >> 32
	ab = X - Z
	if ab != 0 {
		W = aa
		aE = aG
		x = x + Y
		y = y + Y
		X = ab
		goto p
	}
	z = aa
	Q = aG
q:
	if uint32(c-l5) <= 4294967292 {
		goto r
	}
	aN = Q
s:
	R = aN
	e = l5
	goto c
o:
	z = c
	Q = g
	goto q
r:
	ac = z << 2
	A = l4
	ad = z
	aH = Q
	B = l0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = ac + B
	l = A + ac
	a3 = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
	aI = aH - a3
	*(*uint32)(unsafe.Add(a, uint32(k))) = uint32(aI)
	C = 4
	r = 32
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l+C))))
	aJ = aI>>(uint(r)%64) - a4
	*(*uint32)(unsafe.Add(a, uint32(k+C))) = uint32(aJ)
	ae = 8
	a5 = int64(*(*uint32)(unsafe.Add(a, uint32(l+ae))))
	aK = aJ>>(uint(r)%64) - a5
	*(*uint32)(unsafe.Add(a, uint32(k+ae))) = uint32(aK)
	af = 12
	a6 = int64(*(*uint32)(unsafe.Add(a, uint32(l+af))))
	aL = aK>>(uint(r)%64) - a6
	*(*uint32)(unsafe.Add(a, uint32(k+af))) = uint32(aL)
	aM = aL >> (uint(r) % 64)
	ag = 16
	ah = ad + C
	if l5 != ah {
		A = A + ag
		ad = ah
		aH = aM
		B = B + ag
		goto t
	}
	aN = aM
	goto s
m:
	G = (l3 - d) & 3
	if G != 0 {
		goto u
	}
	J = d
v:
	if uint32(d-l3) <= 4294967292 {
		goto w
	}
e:
	q = l3
	goto n
u:
	an = d << 2
	H = l2 + an
	I = l0 + an
	ao = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	ap = 4
	aq = ao - 1
	if aq != 0 {
		H = H + ap
		I = I + ap
		ao = aq
		goto x
	}
	J = d + G
	goto v
w:
	ar = J << 2
	K = l2
	as = J
	L = l0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = L + ar
	p = K + ar
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	N = 4
	aT = *(*int32)(unsafe.Add(a, uint32(p+N)))
	*(*int32)(unsafe.Add(a, uint32(o+N))) = aT
	at = 8
	aU = *(*int32)(unsafe.Add(a, uint32(p+at)))
	*(*int32)(unsafe.Add(a, uint32(o+at))) = aU
	au = 12
	aV = *(*int32)(unsafe.Add(a, uint32(p+au)))
	*(*int32)(unsafe.Add(a, uint32(o+au))) = aV
	av = 16
	aw = as + N
	if l3 != aw {
		K = K + av
		as = aw
		L = L + av
		goto y
	}
	goto e
	goto e
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ap, bL, bM, bN, bO, bP, v, bQ, bR, bS, bT, bU, t, w, aT, aU int32
	var x, bV, bW, bX, bY, bZ, b0, b1, g, b2, b3, aq, b4, b5, aV, aW int32
	var y, h, I, b6, b7, aX, b8, b9, aY, i, ca, J, cb, K, cc, ar int32
	var aZ, cd, ce, cf, cg, ch, z, ci, cj, ck, cl, cm, L, as, at, au int32
	var av, cn, co, cp, cq, cr, cs, ct, cu, a0, a1, cv, cw, a2, cx, cy int32
	var cz, cA, cB, cC, cD, A, cE, cF, cG, a3, a4, cH, c, cI, j, cJ int32
	var B, N, a5, cK, cL, aw, cM, cN, cO, cP, cQ, ax, cR, cS, cT, C int32
	var a6, a7, cU, cV, cW, cX, cY, cZ, c0, a8, c1, a9, c2, O, P, c3 int32
	var ba, ay, c4, c5, r, c6, az, bb, c7, bc, bd, c8, c9, da, db, dc int32
	var dd, aA, de, df, dg, be, dh, bf, k, di, aB, dj, dk, bg, bh, bi int32
	var Q, dl, aC, dm, dn, do, dp, dq, R, dr, ds, dt, du, u, s, bj int32
	var bk, dv, dw, dx, dy, dz, dA, dB, D, dC, dD, bl, e, S, dE, bm int32
	var dF, bn, dG, dH, aD, dI, f, dJ, E, dK, dL, dM, dN, bo, dO, aE int32
	var dP, F, dQ, T, U, dR, dS, dT, dU, dV, V, dW, bp, dX, dY, bq int32
	var aF, dZ, W, X, Y, Z, d0, d1, d2, d3, d4, d5, aa, d6, d7, d8 int32
	var br, d9, aG, ea, ab, G, eb, ac, ec, ed, ee, ef, eg, eh, ad, ei int32
	var ej, ek, el, ae, aH, aI, aJ, em, en, eo, ep, eq, er, es, et, bs int32
	var bt, eu, ev, bu, ew, ex, ey, ez, eA, eB, eC, af, eD, eE, eF, bv int32
	var eG, bw, d, aK, eH, aL, eI, eJ, ag, eK, bx, ah, eL, eM, eN, eO int32
	var eP, eQ, ai, eR, eS, eT, eU, aj, aM, aN, aO, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, by, bz, e3, e4, bA, e5, e6, e7, e8, e9, fa, fb, ak int32
	var fc, fd, fe, bB, ff, al, fg, fh, am, fi, fj, fk, bC, fl, fm, bD int32
	var an, aP, fn, fo, bE, bF, bG, aQ, ao, aR, fp, bH, bI, bJ, bK, fq int32
	var fr, aS, fs, ft, fu, l, n, o, p, q, fv, fw, fx, fy, fz, fA int32
	var H, fB, fC, fD int32
	ap = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	t = l0
	w = l1
	aT = l2
	aU = ap
	x = ap
n:
	bV = m.G1
	if bV == 2 {
		goto o
	}
	g = ap
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	y = w
	h = aT
	I = aU
r:
	b6 = m.G1
	if b6|I == 0 {
		i = y >> 1
		goto s
	}
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(g == aX) != 0 {
		goto t
	}
	aY = I
u:
	i = aY
s:
	ca = m.G1
	if ca != 0 {
		goto v
	}
	J = base.B2i32(i <= 0)
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	K = J
y:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	c = t
A:
	cI = m.G1
	if cI != 0 {
		goto B
	}
	j = base.B2i32(c == 2)
C:
	cJ = m.G1
	if cJ == 0 {
		goto D
	}
	B = K
	N = i
E:
	a5 = 1
	cK = m.G1
	if cK|N == 0 {
		k = B<<(uint(a5)%32) | a5
		goto F
	}
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	bf = B
H:
	k = bf
F:
	di = m.G1
	if di == 0 {
		goto I
	}
	aB = N
J:
	dj = m.G1
	if dj|aB == 0 {
		goto K
	}
	Q = aB
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	aG = k
N:
	ea = m.G1
	if ea == 0 {
		d = aG
		aK = Q
		goto O
	}
	ab = aG
	G = Q
c:
	eb = m.G1
	if eb != 0 {
		goto P
	}
	ac = h + 12
Q:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	bw = ac
S:
	d = bw
	aK = G
O:
	eH = m.G1
	if eH != 0 {
		goto T
	}
	aL = base.B2i32(d&1 == 0)
U:
	eI = m.G1
	if eI == 0 {
		goto V
	}
	ah = aL
W:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	al = ah
Y:
	fg = m.G1
	if fg == 0 {
		goto Z
	}
	am = aK
aa:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	bC = al
ac:
	fl = m.G1
	if fl == 0 {
		goto ad
	}
	bD = am
ae:
	an = bC
	aP = bD
af:
	fn = m.G1
	if fn == 0 {
		goto ag
	}
	bF = an
	bG = d
ah:
	aQ = bF
	ao = bG
	aR = aP
e:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	bH = aQ
	bI = ao
	bJ = aR
	bK = j
aj:
	fq = m.G1
	if fq == 0 {
		goto ak
	}
	aS = bH
al:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	fu = m.G1
	if fu == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	t = bQ
	w = bU
	aT = bR
	aU = bS
	x = bT
	goto n
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = q
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = p
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	m.StepsLeft = b
	return 0
o:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	g = b1
	goto p
q:
	b3 = m.G0
	aq = b3 - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if b4&32 != 0 {
		goto ap
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w+20)))
	aV = b5
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	y = aW
	h = aq
	I = base.B2i32(aW&1 == 0)
	goto r
ap:
	aV = w + 12
	goto aq
t:
	m.StepsLeft = b - 1
	b8 = Fn4254(m, y)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = t
		n = y
		o = I
		p = x
		q = 0
		goto a
	}
	aY = b8
	goto u
v:
	J = y
	goto w
x:
	if J != 0 {
		bH = t
		bI = J
		bJ = i
		bK = x
		goto aj
	}
	K = 2
	goto y
z:
	ar = 0
	aZ = 2
	cd = m.G1
	if cd == aZ {
		goto ar
	}
	L = t
	as = 3121
	at = ar
	au = ar
	av = aZ
as:
	cn = m.G1
	co = m.G1
	if co == 2 {
		goto at
	}
	a0 = ar
au:
	if base.B2i32(cn == 0)|base.B2i32(a0 == 0) != 0 {
		goto av
	}
	a2 = L
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		l = t
		n = K
		o = i
		p = x
		q = a4
		goto a
	}
	c = a3
	goto A
ar:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(z)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	L = ci
	as = cj
	at = ck
	au = cl
	av = cm
	goto as
ay:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = a1
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(A))) = L
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = av
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto f
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	a0 = cu
	goto au
av:
	a1 = 0
	m.StepsLeft = b - 1
	cv = Fn6990(m, L, as, at, au, av, a1)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ay
	}
	a2 = cv
	goto aw
ax:
	a3 = a2
	goto f
B:
	j = x
	goto C
D:
	if j != 0 {
		aQ = c
		ao = K
		aR = i
		goto e
	}
	B = 1 - i
	N = base.B2i32(1073741825 < uint32(i))
	goto E
G:
	aw = 0
	cM = m.G1
	if cM == 2 {
		goto az
	}
	C = B
	a6 = aw
	a7 = aw
aA:
	cU = m.G1
	if cU == 2 {
		goto aB
	}
	a8 = aw
aC:
	c1 = m.G1
	if c1 == 0 {
		goto aD
	}
	O = a6
	P = a7
aE:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(a8 == ba) != 0 {
		goto aF
	}
	r = O
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		l = c
		n = B
		o = N
		p = j
		q = 2
		goto a
	}
	bf = be
	goto H
az:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	C = cR
	a6 = cS
	a7 = cT
	goto aA
aI:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = P
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 12
	be = 0
	goto g
aB:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	a8 = c0
	goto aC
aD:
	a9 = C >> 31
	c2 = *(*int32)(unsafe.Add(a, _consts[16]))
	O = c2
	P = a9 ^ C - a9
	goto aE
aF:
	ay = 1
	m.StepsLeft = b - 1
	c4 = Fn1604(m, O, ay, ay)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == ay {
		goto aI
	}
	r = c4
	goto aG
aH:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&16384 != 0 {
		goto aJ
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = P
	bc = az
	bd = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bd
	if C < 0 {
		goto aL
	}
aM:
	be = r
	goto g
aJ:
	bb = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = bb
	bc = bb
	bd = P
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(r))) = bc & -8193
	goto aM
I:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	aB = c & 1
	goto J
K:
	dk = base.B2i32(c == 0)
	if c == 0 {
		ab = k
		G = dk
		goto c
	}
	bg = c & 2
	if bg != 0 {
		ab = k
		G = bg
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = base.B2i32(bh&31 != 10)
	if bh&31 != 10 {
		ab = k
		G = bi
		goto c
	}
	Q = bi
	goto L
M:
	aC = 0
	dm = m.G1
	if dm == 2 {
		goto aN
	}
	u = c
	s = k
	bj = aC
	bk = aC
aO:
	dv = m.G1
	if dv == 2 {
		goto aP
	}
	D = aC
aQ:
	dC = m.G1
	if dC == 0 {
		goto aR
	}
	e = bj
	S = bk
aS:
	dE = m.G1
	if S != 0 {
		goto aT
	}
	bm = 1
aU:
	if bm != 0 {
		goto aV
	}
	f = u
aW:
	dJ = m.G1
	if dJ != 0 {
		goto aX
	}
	E = base.B2i32(f == 0)
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
a0:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(D == 1) != 0 {
		goto a1
	}
	aE = f
a2:
	dP = m.G1
	if dP == 0 {
		aF = aE
		goto h
	}
	F = aE
d:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	T = F
	U = s
a4:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(D == 2) != 0 {
		goto a5
	}
a6:
	dT = m.G1
	if dT == 0 {
		goto a7
	}
	V = T
a8:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(D == 3) != 0 {
		goto a9
	}
	bq = V
ba:
	aF = bq
h:
	dZ = m.G1
	if dZ == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d9 = m.G1
	if d9 == 1 {
		l = c
		n = k
		o = Q
		p = j
		q = 3
		goto a
	}
	aG = br
	goto N
aN:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 16
	dq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(R)+12))
	du = *(*int32)(unsafe.Add(a, uint32(R)+4))
	u = dr
	s = du
	bj = ds
	bk = dt
	goto aO
b:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = Z
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 16
	br = 0
	goto i
aP:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = dB
	goto aQ
aR:
	dD = m.G0
	bl = dD - 16
	m.G0 = bl
	e = bl
	S = base.B2i32(u&1 == 0)
	goto aS
aT:
	bm = dE
	goto aU
aV:
	dF = m.G1
	bn = 0
	if base.B2i32(dF == bn)|base.B2i32(D == bn) != 0 {
		goto bc
	}
	aD = u
bd:
	dI = m.G1
	if dI == 0 {
		aF = aD
		goto h
	}
	f = aD
	goto aW
bc:
	m.StepsLeft = b - 1
	dG = Fn4271(m, u, s)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		W = u
		X = s
		Y = S
		Z = 0
		goto b
	}
	aD = dG
	goto bd
aX:
	E = S
	goto aY
aZ:
	if E != 0 {
		F = f
		goto d
	}
	if f&2 != 0 {
		F = f
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if dL&31 != 10 {
		F = f
		goto d
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	dN = Fn1659(m, f, s)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dO = m.G1
	if dO == bo {
		W = f
		X = s
		Y = E
		Z = bo
		goto b
	}
	aE = dN
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	T = e + 12
	U = e + 8
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4236(m, T, U)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		W = T
		X = U
		Y = E
		Z = 2
		goto b
	}
	goto a6
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = dV
	goto a8
a9:
	bp = 1
	m.StepsLeft = b - 1
	dX = Fn6978(m, V, 43, bp, e)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bp {
		W = V
		X = U
		Y = E
		Z = 3
		goto b
	}
	bq = dX
	goto ba
bb:
	m.G0 = e + 16
	br = aF
	goto i
P:
	ac = ab
	goto Q
R:
	ed = m.G1
	if ed == 2 {
		goto be
	}
	ae = c
	aH = 43
	aI = 1
	aJ = ac
bf:
	em = m.G1
	en = m.G1
	if en == 2 {
		goto bg
	}
	bs = 0
bh:
	if base.B2i32(em == 0)|base.B2i32(bs == 0) != 0 {
		goto bi
	}
	bu = ae
bj:
	ew = m.G1
	if ew == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eG = m.G1
	if eG == 1 {
		l = c
		n = ac
		o = G
		p = j
		q = 4
		goto a
	}
	bw = bv
	goto S
be:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	el = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ei
	aH = ej
	aI = ek
	aJ = el
	goto bf
bl:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aJ
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	bv = 0
	goto j
bg:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bs = et
	goto bh
bi:
	bt = 1
	m.StepsLeft = b - 1
	eu = Fn7002(m, ae, aH, aI, aJ, bt)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == bt {
		goto bl
	}
	bu = eu
	goto bj
bk:
	bv = bu
	goto j
T:
	aL = c
	goto U
V:
	if aL != 0 {
		goto k
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if eJ&1 != 0 {
		goto k
	}
	ag = 1
	eK = base.B2i32(ag < d)
	if ag < d {
		aQ = eK
		ao = d
		aR = ag
		goto e
	}
	if d != 1 {
		goto bm
	}
	bx = 0
bn:
	an = bx
	aP = ag
	goto af
k:
	ah = h + 8
	goto W
bm:
	bx = -1
	goto bn
X:
	eM = m.G1
	if eM == 2 {
		goto bo
	}
	aj = d
	aM = 135
	aN = 1
	aO = ah
bp:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bq
	}
	by = 0
br:
	if base.B2i32(eV == 0)|base.B2i32(by == 0) != 0 {
		goto bs
	}
	bA = aj
bt:
	e5 = m.G1
	if e5 == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ff = m.G1
	if ff == 1 {
		l = ah
		n = d
		o = aK
		p = j
		q = 5
		goto a
	}
	al = bB
	goto Y
bo:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(ai)))
	eS = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aj = eR
	aM = eS
	aN = eT
	aO = eU
	goto bp
bv:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aO
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	bB = 0
	goto l
bq:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	by = e2
	goto br
bs:
	bz = 1
	m.StepsLeft = b - 1
	e3 = Fn7002(m, aj, aM, aN, aO, bz)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == bz {
		goto bv
	}
	bA = e3
	goto bt
bu:
	bB = bA
	goto l
Z:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = fh
	goto aa
ab:
	m.StepsLeft = b - 1
	fj = Fn1615(m, al, d, am)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = al
		n = d
		o = am
		p = j
		q = 6
		goto a
	}
	bC = fj
	goto ac
ad:
	fm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bD = fm
	goto ae
ag:
	fo = base.B2i32(an == -1)
	if an == -1 {
		goto bw
	}
	bE = d
bx:
	bF = fo
	bG = bE
	goto ah
bw:
	bE = aP
	goto bx
ai:
	m.G0 = h + 16
	m.StepsLeft = b
	return ao
ak:
	fr = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = fr
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, aS, 16849211, 0)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		l = aS
		n = bI
		o = bJ
		p = bK
		q = 7
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bp, bq, br, bs, bt, h, bu, bv, bw, bx, by, bz, bA, aG, e int32
	var w, x, aH, aI, aa, bB, bC, bD, bE, bF, bG, bH, i, bI, bJ, aJ int32
	var aK, ab, bK, ac, aL, ad, aM, bL, z, bM, ae, bN, bO, aN, bP, aO int32
	var bQ, aP, o, A, f, bR, bS, bT, aQ, af, bU, bV, bW, bX, bY, B int32
	var bZ, b0, b1, b2, j, C, aR, ag, b3, b4, b5, b6, b7, b8, b9, ah int32
	var ca, cb, D, cc, aS, cd, ce, g, cf, ai, cg, ch, aT, ci, cj, aU int32
	var ck, aV, aW, aX, cl, cm, cn, co, cp, cq, E, cr, cs, ct, aj, cu int32
	var aY, d, cv, aZ, a0, F, k, l, cw, G, cx, ak, cy, cz, al, cA int32
	var am, c, cB, cC, H, I, cD, a1, cE, cF, cG, cH, cI, J, cJ, cK int32
	var cL, cM, K, an, ao, ap, cN, cO, cP, cQ, cR, cS, cT, cU, a2, a3 int32
	var cV, cW, a4, cX, cY, cZ, c0, c1, c2, c3, L, c4, c5, c6, a5, c7 int32
	var aq, c8, a6, ar, c9, as, a7, at, a8, da, N, db, au, dc, dd, a9 int32
	var de, ba, df, av, dg, y, O, dh, di, P, Q, dj, dk, dl, dm, dn int32
	var do, R, dp, dq, dr, ds, S, aw, ax, ay, dt, du, dv, dw, dx, dy int32
	var dz, dA, bb, bc, dB, dC, bd, dD, dE, dF, dG, dH, dI, dJ, T, dK int32
	var dL, dM, be, dN, bf, dO, bg, az, dP, aA, bh, aB, bi, dQ, U, dR int32
	var aC, dS, dT, bj, dU, bk, dV, aD, V, W, X, dW, bl, dX, dY, aE int32
	var dZ, Y, bm, bn, d0, d1, aF, d2, d3, d4, bo, d5, d6, p, q, r int32
	var s, t, u, v, d7, d8, d9, ea, eb, ec, n, ed, ee, ef int32
	_ = d3
	Z = 0
	bp = m.G1
	if bp == 2 {
		goto l
	}
	aG = l0
	e = l1
	w = l2
	x = l3
	aH = l4
	aI = Z
	aa = Z
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	i = Z
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	o = aG
	A = aH
	f = aI
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
s:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(i == aQ) != 0 {
		goto t
	}
	aY = A
u:
	d = aY
d:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	F = w
	k = x
	l = aa
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	G = o
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
	al = e
A:
	cA = m.G1
	if cA == 0 {
		goto B
	}
	am = G
	c = al
C:
	cB = m.G1
	if cB == 0 {
		goto D
	}
	H = am
	I = F
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	aq = I
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	y = H
	O = aq
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	P = y
	Q = O
K:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	bf = P
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	V = bf
	W = c
	X = Q
O:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
	aE = X
Q:
	dZ = m.G1
	if dZ == 0 {
		goto R
	}
	Y = V
	bm = W
	bn = aE
S:
	d0 = m.G1
	if d0 == 0 {
		goto T
	}
	aF = bm
U:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
W:
	bo = Y
X:
	d5 = m.G1
	if d5 == 0 {
		goto Y
	}
e:
	d6 = m.G1
	if d6 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+16))
	by = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = bu
	e = bA
	w = bv
	x = bw
	aH = bx
	aI = by
	aa = bz
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = v
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto o
p:
	bJ = m.G0
	aJ = bJ - 32
	m.G0 = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK&2048 != 0 {
		goto aa
	}
	ab = 0
	bK = m.G0
	ac = bK - 16
	m.G0 = ac
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	if aL == ab {
		goto ab
	}
	z = aL
ac:
	if z != 0 {
		goto ad
	}
ae:
	ae = z
f:
	m.StepsLeft = b - 1
	bN = Fn2800(m, ae)
	a = m.M
	b = m.StepsLeft
	aN = bN
af:
	m.StepsLeft = b - 1
	Fn2895(m, aN, e)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + 16
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = bP
ag:
	if aO&8192 != 0 {
		goto ah
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aP = bQ
ai:
	o = aP
	A = 2
	f = aJ
	goto q
aa:
	aO = aK
	goto ag
aj:
	bO = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aN = bO
	goto af
ab:
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = ad
	if ad == 0 {
		ae = ab
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	if aM == 0 {
		ae = ab
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	z = bL
	goto ac
ad:
	bM = *(*int32)(unsafe.Add(a, _consts[19]))
	if bM == 0 {
		goto aj
	}
	goto ae
ah:
	aP = e + 12
	goto ai
r:
	switch w {
	case 0:
		d = A
		goto d
	case 1:
		goto ak
	default:
	}
	goto s
ak:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	d = bS
	goto d
t:
	af = 0
	bU = m.G1
	if bU == 2 {
		goto al
	}
	j = w
	C = x
	aR = af
	ag = af
am:
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	ah = af
ao:
	ca = m.G1
	if ca == 0 {
		goto ap
	}
	D = aR
aq:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(ah == aS) != 0 {
		goto ar
	}
	g = D
as:
	cf = m.G1
	if cf != 0 {
		goto at
	}
	ai = base.B2i32(j <= 0)
au:
	cg = m.G1
	if cg == 0 {
		goto av
	}
aw:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cj = m.G1
	if cj == 0 {
		goto az
	}
b:
	ck = m.G1
	if ck == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cu = m.G1
	if cu == 1 {
		p = o
		q = e
		r = w
		s = x
		t = A
		u = aa
		v = 0
		goto a
	}
	aY = aj
	goto u
al:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	b0 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	j = bZ
	C = b2
	aR = b0
	ag = b1
	goto am
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aX
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = j
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aj = 0
	goto c
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ah = b9
	goto ao
ap:
	cb = *(*int32)(unsafe.Add(a, _consts[20]))
	D = cb
	goto aq
ar:
	m.StepsLeft = b - 1
	cd = Fn1414(m, D, j)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aV = D
		aW = ag
		aX = 0
		goto g
	}
	g = cd
	goto as
at:
	ai = ag
	goto au
av:
	if ai != 0 {
		goto b
	}
	if C == 0 {
		goto b
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn1418(m, g, 0, j, C, g)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ci = m.G1
	if ci == aT {
		aV = g
		aW = ai
		aX = aT
		goto g
	}
	goto ay
az:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if aU&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aU&-4161537 | j<<15
	aj = g
	goto c
aA:
	aj = g
	goto c
v:
	aZ = o + 4
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	F = aZ
	k = a0
	l = base.B2i32(a0 != 10)
	goto w
x:
	if l != 0 {
		am = o
		c = e
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	G = o + 8
	goto y
z:
	ak = 1
	m.StepsLeft = b - 1
	cy = Fn1416(m, ak, f)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == ak {
		p = G
		q = e
		r = F
		s = k
		t = d
		u = l
		v = ak
		goto a
	}
	al = cy
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(G))) = al
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	cC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = cC
	I = f + 24
	goto E
F:
	a1 = 2
	cE = m.G1
	if cE == a1 {
		goto aB
	}
	K = H
	an = 3569
	ao = a1
	ap = I
aC:
	cN = m.G1
	cO = m.G1
	if cO == 2 {
		goto aD
	}
	a2 = 0
aE:
	if base.B2i32(cN == 0)|base.B2i32(a2 == 0) != 0 {
		goto aF
	}
	a4 = K
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		p = H
		q = c
		r = I
		s = k
		t = d
		u = l
		v = 2
		goto a
	}
	aq = a5
	goto G
aB:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 16
	cI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(J)))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cJ
	an = cK
	ao = cL
	ap = cM
	goto aC
aI:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ap
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a5 = 0
	goto h
aD:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a2 = cU
	goto aE
aF:
	a3 = 1
	m.StepsLeft = b - 1
	cV = Fn7002(m, K, an, ao, ap, a3)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a3 {
		goto aI
	}
	a4 = cV
	goto aG
aH:
	a5 = a4
	goto h
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto aJ
	}
	ar = 0
	c9 = m.G0
	as = c9 - 16
	m.G0 = as
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	if a7 == ar {
		goto aK
	}
	N = a7
aL:
	if N != 0 {
		goto aM
	}
aN:
	au = N
i:
	m.StepsLeft = b - 1
	dc = Fn2800(m, au)
	a = m.M
	b = m.StepsLeft
	a9 = dc
aO:
	m.StepsLeft = b - 1
	Fn2895(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + 16
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = de
aP:
	if ba&8192 != 0 {
		goto aQ
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+20)))
	av = df
aR:
	dg = *(*int32)(unsafe.Add(a, uint32(av+16)))
	y = av
	O = base.B2i32(base.B2i32(aq&-3 != 0) == base.B2i32(dg != 0))
	goto I
aJ:
	ba = a6
	goto aP
aS:
	dd = *(*int32)(unsafe.Add(a, uint32(N+328)))
	a9 = dd
	goto aO
aK:
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	if at == 0 {
		au = ar
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if a8 == 0 {
		au = ar
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	N = da
	goto aL
aM:
	db = *(*int32)(unsafe.Add(a, _consts[19]))
	if db == 0 {
		goto aS
	}
	goto aN
aQ:
	av = c + 12
	goto aR
J:
	if O != 0 {
		Y = y
		bm = c
		bn = O
		goto S
	}
	di = *(*int32)(unsafe.Add(a, uint32(y+12)))
	P = y + 8
	Q = di
	goto K
L:
	dk = m.G1
	if dk == 2 {
		goto aT
	}
	S = Q
	aw = 136
	ax = 1
	ay = P
aU:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aV
	}
	bb = 0
aW:
	if base.B2i32(dt == 0)|base.B2i32(bb == 0) != 0 {
		goto aX
	}
	bd = S
aY:
	dD = m.G1
	if dD == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		p = P
		q = c
		r = Q
		s = k
		t = d
		u = l
		v = 3
		goto a
	}
	bf = be
	goto M
aT:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	dq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dp
	aw = dq
	ax = dr
	ay = ds
	goto aU
a0:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ay
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	be = 0
	goto j
aV:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bb = dA
	goto aW
aX:
	bc = 1
	m.StepsLeft = b - 1
	dB = Fn7002(m, S, aw, ax, ay, bc)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bc {
		goto a0
	}
	bd = dB
	goto aY
aZ:
	be = bd
	goto j
N:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&2048 != 0 {
		goto a1
	}
	az = 0
	dP = m.G0
	aA = dP - 16
	m.G0 = aA
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	if bh == az {
		goto a2
	}
	U = bh
a3:
	if U != 0 {
		goto a4
	}
a5:
	aC = U
k:
	m.StepsLeft = b - 1
	dS = Fn2800(m, aC)
	a = m.M
	b = m.StepsLeft
	bj = dS
a6:
	m.StepsLeft = b - 1
	Fn2895(m, bj, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aA + 16
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dU
a7:
	if bk&8192 != 0 {
		goto a8
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aD = dV
a9:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	V = aD
	W = aD + 8
	X = f + 16
	goto O
a1:
	bk = bg
	goto a7
ba:
	dT = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bj = dT
	goto a6
a2:
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = aB
	if aB == 0 {
		aC = az
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if bi == 0 {
		aC = az
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	U = dQ
	goto a3
a4:
	dR = *(*int32)(unsafe.Add(a, _consts[19]))
	if dR == 0 {
		goto ba
	}
	goto a5
a8:
	aD = c + 12
	goto a9
P:
	bl = 1
	m.StepsLeft = b - 1
	dX = Fn1416(m, bl, X)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bl {
		p = V
		q = W
		r = X
		s = k
		t = d
		u = l
		v = 4
		goto a
	}
	aE = dX
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(W))) = aE
	bo = V
	goto X
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	aF = d1
	goto U
V:
	m.StepsLeft = b - 1
	d3 = Fn1428(m, aF, d)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		p = Y
		q = aF
		r = bn
		s = k
		t = d
		u = l
		v = 5
		goto a
	}
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(bo+4))) = d
	goto e
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return 2
}
func Fn2181(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cs, ct, cu, cv, cw, y, cx, cy, cz, cA, cB, cC, c, be, G int32
	var bf, H, I, cD, cE, cF, cG, cH, cI, cJ, e, cK, cL, bg, z, f int32
	var cM, cN, bh, bi, J, aB, K, cO, L, bj, aC, aD, aE, cP, bk, cQ int32
	var cR, bl, aF, cS, bm, cT, A, bn, cU, cV, bo, ae, N, s, h, cW int32
	var aG, cX, cY, cZ, c0, c1, B, c2, c3, c4, c5, c6, c7, t, af, aH int32
	var ag, bp, bq, c8, c9, da, db, dc, dd, de, br, df, dg, bs, ah, d int32
	var dh, bt, bu, di, bv, aI, aJ, aK, dj, bw, dk, dl, aL, dm, dn, do int32
	var aM, dp, dq, dr, ds, dt, du, dv, C, dw, dx, dy, bx, by, dz, bz int32
	var dA, ai, dB, dC, aN, bA, bB, O, u, dD, bC, dE, aO, dF, dG, dH int32
	var dI, dJ, aP, dK, dL, dM, g, bD, bE, dN, dO, dP, dQ, dR, dS, dT int32
	var aQ, dU, dV, bF, bG, P, dW, aj, D, dX, bH, dY, dZ, aR, d0, d1 int32
	var d2, bI, d3, bJ, d4, bK, bL, d5, d6, d7, d8, d9, ea, aS, eb, ec int32
	var ed, bM, ee, i, ef, aT, bN, bO, ak, eg, eh, ei, bP, aU, bQ, bR int32
	var aV, ej, j, Q, R, S, bS, aW, al, bT, bU, aX, am, bV, bW, bX int32
	var v, k, w, an, ek, ao, ap, aY, aZ, bY, a0, bZ, b0, a1, T, U int32
	var V, W, X, Y, aq, ar, b1, b2, a2, b3, b4, b5, as, at, el, b6 int32
	var em, en, au, eo, ep, eq, av, er, b7, es, et, eu, ev, ew, a3, ex int32
	var ey, ez, a4, Z, a5, eA, eB, eC, eD, eE, eF, eG, a6, eH, eI, aw int32
	var eJ, b8, b9, eK, eL, ax, eM, eN, a7, eO, eP, ca, eQ, cb, eR, cc int32
	var cd, ce, eS, eT, eU, eV, eW, eX, a8, eY, eZ, e0, cf, e1, a9, e2 int32
	var ay, cg, e3, ba, ch, e4, e5, ci, az, aA, bb, e6, e7, e8, cj, bc int32
	var ck, cl, cm, e9, E, aa, ab, ac, ad, fa, fb, fc, cn, co, cp, cq int32
	var cr, fd, fe, bd, ff, fg, fh, l, n, o, p, q, r, fi, fj, fk int32
	var fl, fm, fn, F, fo, fp, fq int32
	_ = em
	x = 0
	cs = m.G1
	if cs == 2 {
		goto q
	}
	c = l0
	be = x
	G = x
	bf = x
	H = x
	I = x
r:
	cD = m.G1
	if cD == 2 {
		goto s
	}
	e = x
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	z = be
	f = bf
v:
	cM = m.G1
	if cM == 0 {
		goto w
	}
	J = z
	aB = G
	K = H
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	aD = aB
	aE = I
z:
	cP = m.G1
	bk = 0
	if base.B2i32(cP == bk)|base.B2i32(e == bk) != 0 {
		goto A
	}
B:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	bl = aD
	aF = aE
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	ae = J
	N = bl
	s = K
	h = aF
F:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	bz = ae
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
	O = bz
	u = N
J:
	dD = m.G1
	if O != 0 {
		goto K
	}
	bC = 1
L:
	if bC != 0 {
		goto M
	}
	ay = c
	cg = O
N:
	e3 = m.G1
	if e3 == 0 {
		goto O
	}
	az = cg
	aA = u
	bb = s
P:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
	cj = ay
R:
	bc = cj
	ck = az
	cl = aA
	cm = bb
S:
	e9 = m.G1
	if e9 == 0 {
		goto T
	}
	E = bc
	aa = ck
	ab = cl
	ac = cm
	ad = h
d:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	cn = E
	co = aa
	cp = ab
	cq = ac
	cr = ad
X:
	fd = m.G1
	if fd == 0 {
		goto Y
	}
	bd = cn
Z:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
ab:
	fh = m.G1
	if fh == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	cy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cx
	be = cC
	G = cy
	bf = cz
	H = cA
	I = cB
	goto r
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = r
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	m.StepsLeft = b
	return 0
s:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	e = cJ
	goto t
u:
	cL = m.G0
	bg = cL - 48
	m.G0 = bg
	z = base.B2i32(c == 0)
	f = bg
	goto v
w:
	if z != 0 {
		E = c
		aa = z
		ab = G
		ac = H
		ad = I
		goto d
	}
	if c&3 != 0 {
		E = c
		aa = z
		ab = G
		ac = H
		ad = I
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if cN&31 != 12 {
		E = c
		aa = z
		ab = G
		ac = H
		ad = I
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bi = bh & -2
	J = bi
	aB = bi
	K = bh
	goto x
y:
	L = aB
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = base.B2i32(L == 17888916)
	if L == 17888916 {
		bl = L
		aF = bj
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aC != 0 {
		L = aC
		goto ad
	}
	aD = aC
	aE = bj
	goto z
A:
	m.StepsLeft = b - 1
	Fn2371(m, J, 17888916)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		l = c
		n = J
		o = aD
		p = K
		q = aE
		r = 0
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bm = c + 20
	if K&1 == 0 {
		goto ae
	}
	A = bm
af:
	if A == 0 {
		cn = c
		co = J
		cp = A
		cq = K
		cr = aF
		goto X
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[22]))))
	cV = *(*int32)(unsafe.Add(a, uint32(cU&3<<2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if bn != 0 {
		goto ag
	}
	bo = 16932788
ah:
	ae = bo
	N = A
	s = bn
	h = f + 16
	goto F
ae:
	cT = *(*int32)(unsafe.Add(a, uint32(bm)))
	A = cT
	goto af
ag:
	bo = 16935976
	goto ah
G:
	aG = 0
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	t = h
	af = 32
	aH = ae
	ag = f
	bp = aG
	bq = aG
aj:
	c8 = m.G1
	if c8 == 2 {
		goto ak
	}
	br = aG
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	ah = bp
	d = bq
an:
	dh = m.G1
	if dh == 0 {
		goto ao
	}
	aJ = af
	aK = ah
ap:
	dj = m.G1
	bw = 0
	if base.B2i32(dj == bw)|base.B2i32(br == bw) != 0 {
		goto aq
	}
	aL = aK
ar:
	dm = m.G1
	if dm == 0 {
		goto as
	}
at:
	aM = aL
j:
	dp = m.G1
	if dp == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	by = 1
	dz = m.G1
	if dz == by {
		l = c
		n = ae
		o = N
		p = s
		q = h
		r = by
		goto a
	}
	bz = bx
	goto H
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	t = c2
	af = c3
	aH = c4
	ag = c5
	bp = c7
	bq = c6
	goto aj
av:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(C))) = t
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aK
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bx = 0
	goto k
ak:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	br = de
	goto al
am:
	dg = m.G0
	bs = dg - 32
	m.G0 = bs
	ah = base.B2i32(t == 0)
	d = bs
	goto an
ao:
	if ah == 0 {
		goto aw
	}
	bu = ah
ax:
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	di = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(di)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 3467
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bv
	if t != 0 {
		goto ay
	}
	aI = bv
az:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI
	aJ = d + 4
	aK = bu
	goto ap
aw:
	bt = -1
	if af <= 0 {
		aM = bt
		goto j
	}
	bu = bt
	goto ax
ay:
	aI = af - 1
	goto az
aq:
	m.StepsLeft = b - 1
	dk = Fn5797(m, aJ, aH, ag)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto av
	}
	aL = dk
	goto ar
as:
	if t == 0 {
		aM = aL
		goto j
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	do = 0
	*(*uint8)(unsafe.Add(a, uint32(dn))) = uint8(do)
	goto at
au:
	m.G0 = d + 32
	bx = aM
	goto k
I:
	ai = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[24])))
	if ai == 0 {
		goto e
	}
	if ai&3 != 0 {
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dB&31 != 12 {
		goto e
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	aN = dC & -2
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == 17997472 {
		bB = 6
		goto aB
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aN+52)))
	if bA != 0 {
		aN = bA
		goto aA
	}
e:
	bB = 0
aB:
	O = bB
	u = N + 49368
	goto J
K:
	bC = dD
	goto L
M:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 2) != 0 {
		goto aC
	}
	i = c
aD:
	ef = m.G1
	if ef == 0 {
		goto aE
	}
	au = O
aF:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 3) != 0 {
		goto aG
	}
aH:
	eq = m.G1
	if eq != 0 {
		goto aI
	}
	av = f + 16
aJ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto aK
	}
	a9 = av
aL:
	e2 = m.G1
	if e2 == 0 {
		bc = i
		ck = a9
		cl = u
		cm = s
		goto S
	}
	ay = i
	cg = a9
	goto N
aC:
	aO = 0
	dF = m.G1
	if dF == 2 {
		goto aM
	}
	g = c
	bD = aO
	bE = aO
aN:
	dN = m.G1
	if dN == 2 {
		goto aO
	}
	aQ = aO
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	aj = bD
	D = bE
aR:
	dX = m.G1
	bH = 0
	if base.B2i32(dX == bH)|base.B2i32(aQ == bH) != 0 {
		goto aS
	}
	aR = aj
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
aV:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aQ == 1) != 0 {
		goto aW
	}
	bJ = g
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ee = m.G1
	if ee == 1 {
		l = c
		n = O
		o = u
		p = s
		q = h
		r = 2
		goto a
	}
	i = bM
	goto aD
aM:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(aP)))
	dL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g = dK
	bD = dM
	bE = dL
	goto aN
m:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bL
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = g
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = D
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	bM = 0
	goto l
aO:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aQ = dT
	goto aP
aQ:
	dV = m.G0
	bF = dV - 16
	m.G0 = bF
	if g == 0 {
		goto n
	}
	if g&3 != 0 {
		goto n
	}
	P = g + 4
b:
	dW = *(*int32)(unsafe.Add(a, uint32(P)))
	aj = dW
	D = bF
	goto aR
n:
	switch g {
	case 0:
		P = 18652948
		goto b
	default:
	case 2:
		goto aZ
	case 6:
		goto a0
	}
	if g&1 != 0 {
		goto a1
	}
	bG = 18654428
a2:
	P = bG
	goto b
a0:
	P = 18652944
	goto b
aZ:
	P = 18652940
	goto b
a1:
	bG = 18652876
	goto a2
aS:
	m.StepsLeft = b - 1
	dY = Fn6791(m, aj)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bK = aj
		bL = 0
		goto m
	}
	aR = dY
	goto aT
aU:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	goto aV
aW:
	m.StepsLeft = b - 1
	d2 = Fn5803(m, 16913825, D)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d3 = m.G1
	if d3 == bI {
		bK = aR
		bL = bI
		goto m
	}
	bJ = d2
	goto aX
aY:
	m.G0 = D + 16
	bM = bJ
	goto l
aE:
	aT = f + 16
	bN = 32
	m.StepsLeft = b - 1
	bO = Fn8192(m, aT, 0, bN)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto a3
	}
	ak = bN
a4:
	if ak == 32 {
		goto a5
	}
	j = aT + ak
	Q = 16914741
	R = 32 - ak
	if R == 0 {
		goto a6
	}
	S = R - 1
	if (j^Q)&3 != 0 {
		goto a7
	}
	if S == 0 {
		goto a8
	}
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(bS)
	if bS == 0 {
		goto a9
	}
	aW = j + 1
	al = R - 2
	bT = 16914742
	if al == 0 {
		v = aW
		k = bT
		w = al
		an = base.B2i32(al != 0)
		goto f
	}
	bU = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(bU)
	if bU == 0 {
		W = aW
		X = bT
		Y = al
		goto c
	}
	aX = j + 2
	am = R - 3
	bV = 16914743
	if am == 0 {
		v = aX
		k = bV
		w = am
		an = base.B2i32(am != 0)
		goto f
	}
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(bW)
	if bW == 0 {
		W = aX
		X = bV
		Y = am
		goto c
	}
	bX = R - 4
	v = j + 3
	k = 16914744
	w = bX
	an = base.B2i32(bX != 0)
f:
	if an == 0 {
		as = v
		at = k
		goto g
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ek == 0 {
		T = v
		U = k
		V = w
		goto h
	}
	if uint32(w) < 4 {
		T = v
		U = k
		V = w
		goto h
	}
	ao = v
	ap = k
	aY = w
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	bY = -2139062144
	if (16843008-aZ|aZ)&bY != bY {
		W = ao
		X = ap
		Y = aY
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ
	a0 = 4
	bZ = ao + a0
	b0 = ap + a0
	a1 = aY - a0
	if 3 < uint32(a1) {
		ao = bZ
		ap = b0
		aY = a1
		goto ba
	}
	T = bZ
	U = b0
	V = a1
h:
	if V == 0 {
		as = T
		at = U
		goto g
	}
	W = T
	X = U
	Y = V
c:
	aq = W
	ar = X
	b1 = Y
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(b2)
	if b2 == 0 {
		as = aq
		at = ar
		goto g
	}
	a2 = 1
	b3 = aq + a2
	b4 = ar + a2
	b5 = b1 - a2
	if b5 != 0 {
		aq = b3
		ar = b4
		b1 = b5
		goto bb
	}
	as = b3
	at = b4
g:
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(el)
	b6 = at
bc:
	m.StepsLeft = b - 1
	em = Fn8202(m, b6)
	a = m.M
	b = m.StepsLeft
bd:
	en = *(*int32)(unsafe.Add(a, uint32(i+12)))
	au = en - 1
	goto aF
a3:
	ak = bO - aT
	goto a4
a5:
	eg = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if eg == 0 {
		goto i
	}
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if eh == 0 {
		goto i
	}
	ei = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	if ei == 0 {
		goto i
	}
	bP = 16914740
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = bP + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	bR = -2139062144
	if (16843008-bQ|bQ)&bR == bR {
		bP = aU
		goto be
	}
	aV = aU
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ej != 0 {
		aV = aV + 1
		goto bf
	}
i:
	goto bd
a6:
	b6 = Q
	goto bc
a7:
	T = j
	U = Q
	V = S
	goto h
a8:
	v = j
	k = Q
	w = S
	an = base.B2i32(S != 0)
	goto f
a9:
	W = j
	X = Q
	Y = S
	goto c
aG:
	m.StepsLeft = b - 1
	Fn5915(m, i, au)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		l = i
		n = au
		o = u
		p = s
		q = h
		r = 3
		goto a
	}
	goto aH
aI:
	av = au
	goto aJ
aK:
	b7 = 0
	es = m.G1
	if es == 2 {
		goto bg
	}
	a4 = i
	Z = av
	a5 = b7
bh:
	eA = m.G1
	if eA == 2 {
		goto bi
	}
	a6 = b7
bj:
	eH = m.G1
	if eH == 0 {
		goto bk
	}
	aw = a4
bl:
	eJ = m.G1
	b8 = 0
	if base.B2i32(eJ == b8)|base.B2i32(a6 == b8) != 0 {
		goto bm
	}
bn:
	eL = m.G1
	if eL == 0 {
		goto bo
	}
	ax = aw
bp:
	eM = m.G1
	if eM == 0 {
		goto bq
	}
	a7 = a5
br:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(a6 == 1) != 0 {
		goto bs
	}
	cb = ax
bt:
	eR = m.G1
	if eR == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e1 = m.G1
	if e1 == 1 {
		l = i
		n = av
		o = u
		p = s
		q = h
		r = 4
		goto a
	}
	a9 = cf
	goto aL
bg:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 12
	ew = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(a3)))
	ey = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a4 = ex
	Z = ey
	a5 = ez
	goto bh
p:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = ce
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cc
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cd
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 12
	cf = 0
	goto o
bi:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	a6 = eG
	goto bj
bk:
	if Z != 0 {
		ax = a4
		goto bp
	}
	eI = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = eI
	goto bl
bm:
	b9 = 0
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16831967, b9)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		cc = aw
		cd = a5
		ce = b9
		goto p
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	eN = Fn8202(m, Z)
	a = m.M
	b = m.StepsLeft
	a7 = eN
	goto br
bs:
	m.StepsLeft = b - 1
	eP = Fn5919(m, ax, Z, a7)
	a = m.M
	b = m.StepsLeft
	ca = 1
	eQ = m.G1
	if eQ == ca {
		cc = ax
		cd = a7
		ce = ca
		goto p
	}
	cb = eP
	goto bt
bu:
	cf = cb
	goto o
O:
	ba = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = ba + 20
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if e4&1 == 0 {
		goto bv
	}
	ci = ch
bw:
	az = f + 16
	aA = ci
	bb = ba
	goto P
bv:
	e5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = e5
	goto bw
Q:
	m.StepsLeft = b - 1
	e7 = Fn4789(m, ay, aA, az)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		l = ay
		n = az
		o = aA
		p = bb
		q = h
		r = 5
		goto a
	}
	cj = e7
	goto R
T:
	m.G0 = f + 48
	m.StepsLeft = b
	return bc
U:
	m.StepsLeft = b - 1
	Fn2372(m, E, 16820554)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		l = E
		n = aa
		o = ab
		p = ac
		q = ad
		r = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fe = *(*int32)(unsafe.Add(a, _consts[28]))
	bd = fe
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, bd, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		l = bd
		n = co
		o = cp
		p = cq
		q = cr
		r = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, ap, aq, ar, as, v, at, au, av, aw, r, w, x, P, ax int32
	var ay, az, aA, aB, aC, aD, Q, aE, aF, R, D, S, aG, aH, y, aI int32
	var T, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, c, s, U int32
	var E, F, G, aU, aV, aW, aX, aY, aZ, a0, g, a1, j, a2, a3, V int32
	var W, X, d, e, a4, H, Y, a5, Z, a6, a7, a8, aa, a9, f, ba int32
	var bb, z, bc, ab, bd, ac, be, I, bf, k, t, u, bg, bh, bi, ad int32
	var J, K, bj, bk, A, bl, bm, bn, ae, L, N, bo, bp, B, bq, br int32
	var bs, af, ag, ah, bt, bu, O, bv, bw, bx, l, n, o, p, by, bz int32
	var bA, bB, bC, bD, q, bE, bF, bG, ai, aj, ak, al, am, bH, an, bI int32
	var bJ, bK, bL, bM, bN, bO, C, bP, bQ, bR int32
	h = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	r = l0
	w = l1
	x = l2
	P = h
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	Q = h
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	y = P
i:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(Q == T) != 0 {
		goto j
	}
	an = r
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	au = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	r = at
	w = au
	x = av
	P = aw
	goto e
m:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ai
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = al
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Q = aD
	goto g
h:
	aF = m.G0
	R = 16
	D = aF - R
	m.G0 = D
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = S
	aG = *(*int32)(unsafe.Add(a, uint32(S+8)))
	m.StepsLeft = b - 1
	aH = Fn6940(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = D + R
	y = aH
	goto i
j:
	aJ = m.G1
	if aJ == 2 {
		goto n
	}
	c = x
	s = h
	U = h
	E = r
	F = w
	G = y
o:
	aU = m.G1
	if aU == 2 {
		goto p
	}
	g = h
q:
	a1 = m.G1
	if a1 != 0 {
		goto r
	}
	j = base.B2i32(c == 0)
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	X = h
	d = s
	e = j
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
w:
	a5 = m.G1
	Z = 0
	if base.B2i32(a5 == Z)|base.B2i32(g == Z) != 0 {
		goto x
	}
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	z = c
C:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	I = z
E:
	bf = m.G1
	if bf == 0 {
		ai = r
		aj = w
		ak = x
		al = y
		am = I
		goto c
	}
	k = I
	t = d
	u = e
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	ad = k
	J = t
	K = u
I:
	bj = m.G1
	if bj == 0 {
		goto J
	}
	A = ad
K:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bn = m.G1
	if bn == 0 {
		goto N
	}
	ae = A
	L = J
	N = K
O:
	bo = m.G1
	if bo == 0 {
		goto P
	}
	B = ae
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	af = B
	ag = L
	ah = N
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
	O = af
W:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	bx = m.G1
	if bx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		goto m
	}
	an = am
	goto k
n:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = aO
	s = aT
	U = aS
	E = aP
	F = aQ
	G = aR
	goto o
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	ai = r
	aj = w
	ak = x
	al = y
	am = 0
	goto c
p:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto q
r:
	j = U
	goto s
t:
	if j != 0 {
		k = c
		t = s
		u = j
		goto b
	}
	if c&3 != 0 {
		k = c
		t = s
		u = j
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		k = c
		t = s
		u = j
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16)))
	W = V & -2
	X = W
	d = V
	e = W
	goto u
v:
	H = X
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 17888916 {
		goto A
	}
	Y = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if Y != 0 {
		H = Y
		goto aa
	}
	goto w
x:
	m.StepsLeft = b - 1
	Fn2371(m, e, 17888916)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = c
		n = d
		o = e
		p = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aa = c + 20
	if d&1 == 0 {
		goto ab
	}
	f = aa
ac:
	if f == 0 {
		ad = f
		J = d
		K = e
		goto I
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	if ba != 0 {
		ae = f
		L = d
		N = e
		goto O
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))))
	if bb&4 != 0 {
		af = f
		ag = d
		ah = e
		goto U
	}
	z = f
	goto C
ab:
	a9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	f = a9
	goto ac
D:
	ab = 0
	m.StepsLeft = b - 1
	bd = Fn2153(m, z, E, F, G, ab, ab)
	a = m.M
	b = m.StepsLeft
	ac = 1
	be = m.G1
	if be == ac {
		l = z
		n = d
		o = e
		p = ac
		goto a
	}
	I = bd
	goto E
F:
	m.StepsLeft = b - 1
	Fn2372(m, k, 16820554)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		l = k
		n = t
		o = u
		p = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bk = *(*int32)(unsafe.Add(a, _consts[28]))
	A = bk
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, A, 16820463, 0)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		l = A
		n = J
		o = K
		p = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	B = bp
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16820348, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		l = B
		n = L
		o = N
		p = 4
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	bu = *(*int32)(unsafe.Add(a, _consts[28]))
	O = bu
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16820423, 0)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		l = O
		n = ag
		o = ah
		p = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b
	return an
}
func Fn2189(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a5, a6, a7, a8, a9, v, ba, bb, bc, bd, l, ao, ap, aq, be int32
	var bf, bg, bh, bi, bj, bk, w, bl, bm, ar, x, n, X, bn, Y, as int32
	var Z, at, au, bo, o, av, bp, aa, ab, bq, br, ac, aw, ax, bs, ay int32
	var az, bt, bu, p, y, z, bv, aA, bw, bx, aB, A, B, by, bz, C int32
	var D, bA, aC, bB, aD, aE, bC, ad, bD, bE, bF, bG, bH, bI, E, bJ int32
	var bK, bL, bM, c, aF, aG, d, bN, bO, bP, bQ, bR, bS, bT, f, bU int32
	var aH, F, g, bV, aI, ae, bW, aJ, bX, bY, bZ, G, b0, aK, b1, b2 int32
	var H, b3, b4, b5, b6, b7, I, b8, b9, ca, aL, q, J, cb, cc, aM int32
	var cd, K, ce, aN, cf, cg, ch, ci, cj, L, ck, cl, cm, cn, af, r int32
	var s, aO, co, cp, cq, cr, cs, ct, cu, aP, cv, cw, aQ, aR, N, ag int32
	var aS, cx, cy, O, cz, aT, cA, cB, aU, cC, cD, cE, cF, cG, cH, P int32
	var cI, cJ, cK, cL, aV, cM, aW, Q, ah, cN, cO, cP, ai, cQ, aX, cR int32
	var cS, cT, cU, cV, R, cW, cX, cY, cZ, aj, t, u, aY, c0, c1, c2 int32
	var c3, c4, c5, c6, aZ, c7, c8, a0, a1, S, ak, a2, c9, da, T, db int32
	var a3, dc, dd, a4, de, df, dg, dh, di, dj, U, dk, dl, dm, dn, h int32
	var i, j, k, do, dp, dq, dr, ds, dt, V, du, dv, dw, dx, dy, al int32
	var am, an, dz, dA, dB, dC, dD, dE, W, dF, dG, dH int32
	e = 0
	a5 = m.G1
	if a5 == 2 {
		goto g
	}
	l = l0
	ao = e
	ap = e
	aq = e
h:
	be = m.G1
	if be == 2 {
		goto i
	}
	w = e
j:
	bl = m.G1
	if bl == 0 {
		goto k
	}
	p = ao
	y = ap
	z = aq
l:
	bv = m.G1
	aA = 0
	if base.B2i32(bv == aA)|base.B2i32(w == aA) != 0 {
		goto m
	}
n:
	bx = m.G1
	if bx == 0 {
		goto o
	}
	A = y
	B = z
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	C = A
	D = B
r:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(w == 1) != 0 {
		goto s
	}
t:
	aD = C
	aE = D
u:
	bC = m.G1
	if bC != 0 {
		goto v
	}
	ad = p + 4
w:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(w == 2) != 0 {
		goto x
	}
y:
	dy = m.G1
	if dy == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
g:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	l = ba
	ao = bd
	ap = bb
	aq = bc
	goto h
c:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = an
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	w = bk
	goto j
k:
	bm = m.G0
	ar = 16
	x = bm - ar
	m.G0 = x
	n = x + 4
	X = 0
	bn = m.G0
	Y = bn - ar
	m.G0 = Y
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	if as == X {
		goto B
	}
	o = as
C:
	av = o + 156
	if o != 0 {
		goto D
	}
E:
	aa = av
	ab = o
f:
	m.StepsLeft = b - 1
	bq = Fn2800(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = aa
	aw = bq
F:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ax != 0 {
		goto G
	}
	ay = 0
H:
	az = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+9)) = uint16(az)
	*(*uint8)(unsafe.Add(a, uint32(n)+11)) = uint8(az)
	bt = ay & 1
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(bt)
	m.G0 = Y + 16
	bu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	p = x
	y = x + 4
	z = bu
	goto l
I:
	br = *(*int32)(unsafe.Add(a, uint32(o+328)))
	ac = av
	aw = br
	goto F
B:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	at = 156
	if Z == 0 {
		aa = at
		ab = X
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if au == 0 {
		aa = at
		ab = X
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(au+12)))
	o = bo
	goto C
D:
	bp = *(*int32)(unsafe.Add(a, _consts[19]))
	if bp == 0 {
		goto I
	}
	goto E
G:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(ax+8))))
	ay = bs
	goto H
m:
	m.StepsLeft = b - 1
	Fn2865(m, y, z)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		al = y
		am = z
		an = 0
		goto c
	}
	goto n
o:
	aB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	A = aB
	B = base.B2i32(aB == 0)
	goto p
q:
	if B != 0 {
		aD = A
		aE = B
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A+12)))
	C = bz
	D = p + 4
	goto r
s:
	m.StepsLeft = b - 1
	Fn2865(m, D, C)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bB = m.G1
	if bB == aC {
		al = C
		am = D
		an = aC
		goto c
	}
	goto t
v:
	ad = aD
	goto w
x:
	bE = m.G1
	if bE == 2 {
		goto J
	}
	c = l
	aF = e
	aG = e
	d = ad
K:
	bN = m.G1
	if bN == 2 {
		goto L
	}
	f = e
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	F = aF
	g = aG
O:
	bV = m.G1
	if g != 0 {
		goto P
	}
	aI = 1
Q:
	ae = 0
	bW = m.G1
	if base.B2i32(bW == ae)|base.B2i32(f == ae) != 0 {
		goto R
	}
	aJ = ae
S:
	if aJ != 0 {
		goto T
	}
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	G = F
W:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 1) != 0 {
		goto X
	}
Y:
	b2 = m.G1
	if b2 != 0 {
		goto Z
	}
	H = c + 48
aa:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
ac:
	b5 = m.G1
	if b5 == 0 {
		goto ad
	}
	I = H
ae:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
	q = I
	J = g
ai:
	cb = m.G1
	if cb == 0 {
		goto aj
	}
	K = J
ak:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 4) != 0 {
		goto al
	}
am:
	aV = K
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	Q = q
	ah = aV
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	ai = c
ar:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 5) != 0 {
		goto as
	}
b:
	dx = m.G1
	if dx == 1 {
		al = ad
		am = aE
		an = 2
		goto c
	}
	goto y
J:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 16
	bI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	c = bK
	aF = bL
	aG = bM
	d = bJ
	goto K
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = k
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(V))) = d
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	goto b
L:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto M
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c+12)))
	F = aH
	g = base.B2i32(aH == 0)
	goto O
P:
	aI = bV
	goto Q
R:
	aJ = aI
	goto S
T:
	m.StepsLeft = b - 1
	Fn2865(m, d, F)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		h = c
		i = F
		j = g
		k = 0
		goto a
	}
	goto U
V:
	bZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = bZ
	goto W
X:
	m.StepsLeft = b - 1
	Fn2865(m, d, G)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b1 = m.G1
	if b1 == aK {
		h = c
		i = G
		j = g
		k = aK
		goto a
	}
	goto Y
Z:
	H = G
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn7225(m, d, H)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		h = c
		i = H
		j = g
		k = 2
		goto a
	}
	goto ac
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(c+76)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+8)))
	I = b7
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2867(m, d, I)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = c
		i = I
		j = g
		k = 3
		goto a
	}
	goto ag
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	q = aL
	J = base.B2i32(aL == 0)
	goto ai
aj:
	if J != 0 {
		aV = J
		goto an
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aM = 2
	cd = *(*int32)(unsafe.Add(a, uint32(c+32)))
	K = cc<<(uint(aM)%32) + q + cd<<(uint(aM)%32)
	goto ak
al:
	aN = 0
	cf = m.G1
	if cf == 2 {
		goto at
	}
	af = d
	r = q
	s = K
	aO = aN
au:
	co = m.G1
	if co == 2 {
		goto av
	}
	aP = aN
aw:
	cv = m.G1
	if cv == 0 {
		goto ax
	}
	aQ = s
	aR = aO
ay:
	N = r
	ag = aQ
	aS = aR
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto aA
	}
	O = aS
aB:
	cz = m.G1
	aT = 0
	if base.B2i32(cz == aT)|base.B2i32(aP == aT) != 0 {
		goto aC
	}
aD:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
d:
	cL = m.G1
	if cL == 1 {
		h = c
		i = q
		j = K
		k = 4
		goto a
	}
	goto am
at:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(L)))
	cl = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	af = ck
	r = cl
	s = cm
	aO = cn
	goto au
aF:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(P))) = af
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = O
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto d
av:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aP = cu
	goto aw
ax:
	cw = base.B2i32(uint32(s) <= uint32(r))
	if uint32(s) <= uint32(r) {
		goto d
	}
	aQ = (s - r) >> 2
	aR = cw
	goto ay
aA:
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	O = cy
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2869(m, af, O)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aF
	}
	goto aD
aE:
	aU = ag - 1
	if aU != 0 {
		N = N + 4
		ag = aU
		aS = O
		goto az
	}
	goto d
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Q = aW
	ah = base.B2i32(aW == 0)
	goto ap
aq:
	if ah != 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO != 0 {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ai = Q + cP<<2
	goto ar
as:
	aX = 0
	cR = m.G1
	if cR == 2 {
		goto aG
	}
	aj = d
	t = Q
	u = ai
	aY = aX
aH:
	c0 = m.G1
	if c0 == 2 {
		goto aI
	}
	aZ = aX
aJ:
	c7 = m.G1
	if c7 == 0 {
		goto aK
	}
	a0 = u
	a1 = aY
aL:
	S = t
	ak = a0
	a2 = a1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	T = a2
aO:
	db = m.G1
	a3 = 0
	if base.B2i32(db == a3)|base.B2i32(aZ == a3) != 0 {
		goto aP
	}
aQ:
	dd = m.G1
	if dd == 0 {
		goto aR
	}
e:
	dn = m.G1
	if dn == 1 {
		h = ai
		i = Q
		j = ah
		k = 5
		goto a
	}
	goto b
aG:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(R)))
	cX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aj = cW
	t = cX
	u = cY
	aY = cZ
	goto aH
aS:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aj
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = T
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	goto e
aI:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aZ = c6
	goto aJ
aK:
	c8 = base.B2i32(uint32(u) <= uint32(t))
	if uint32(u) <= uint32(t) {
		goto e
	}
	a0 = (u - t) >> 2
	a1 = c8
	goto aL
aN:
	da = *(*int32)(unsafe.Add(a, uint32(S)))
	T = da
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2869(m, aj, T)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aS
	}
	goto aQ
aR:
	a4 = ak - 1
	if a4 != 0 {
		S = S + 4
		ak = a4
		a2 = T
		goto aM
	}
	goto e
z:
	m.G0 = p + 16
	goto A
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bo, bp, bq, br, bs, v, bt, bu, bv, bw, bx, by, bz, H, g int32
	var ai, aE, P, aF, aG, bA, bB, bC, bD, bE, bF, bG, j, bH, bI, aj int32
	var bJ, Q, ak, h, aH, n, bK, aI, bL, bM, R, aJ, bN, d, al, e int32
	var bO, aK, aL, bP, bQ, aM, bR, bS, o, bT, aN, aO, S, bU, am, B int32
	var bV, aP, bW, bX, bY, I, aQ, aR, aS, aT, aU, C, k, D, f, bZ int32
	var aV, i, aW, b0, aX, b1, b2, aY, T, an, aZ, a0, b3, U, V, b4 int32
	var ao, b5, b6, b7, b8, b9, ap, ca, cb, cc, W, X, J, cd, ce, cf int32
	var cg, ch, ci, cj, p, ck, a1, aq, cl, cm, Y, cn, co, a2, cp, c int32
	var cq, cr, K, cs, a3, ct, cu, cv, a4, E, cw, cx, ar, cy, a5, a6 int32
	var Z, cz, cA, cB, aa, cC, L, as, cD, cE, cF, N, cG, cH, at, cI int32
	var cJ, cK, au, cL, a7, a8, a9, cM, cN, cO, ba, ab, cP, w, x, y int32
	var z, cQ, cR, cS, cT, cU, cV, av, cW, cX, cY, bb, cZ, O, c0, aw int32
	var c1, c2, c3, c4, c5, ax, c6, c7, c8, ay, l, bc, c9, da, db, dc int32
	var dd, de, df, az, dg, dh, aA, bd, ac, di, dj, dk, be, dl, dm, aB int32
	var dn, aC, do, dp, bf, dq, dr, bg, bh, ds, dt, du, dv, dw, dx, aD int32
	var dy, dz, dA, dB, dC, dD, dE, dF, ad, bi, bj, bk, bl, F, ae, af int32
	var dG, dH, ag, bm, dI, dJ, dK, dL, ah, dM, dN, dO, bn, dP, dQ, dR int32
	var q, r, s, t, u, dS, dT, dU, dV, dW, dX, A, dY, dZ, d0 int32
	_, _, _ = dp, dD, dP
	G = 0
	bo = m.G1
	if bo == 2 {
		goto k
	}
	H = l0
	g = l1
	ai = l2
	aE = G
	P = G
	aF = G
	aG = G
l:
	bA = m.G1
	if bA == 2 {
		goto m
	}
	j = G
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	ak = H
	h = ai
	aH = aE
	n = aG
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	d = ak
	al = aH
	e = aF
r:
	bO = m.G1
	aK = 0
	if base.B2i32(bO == aK)|base.B2i32(j == aK) != 0 {
		goto s
	}
	aM = al
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	o = aM
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	B = P
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	aS = d
	aT = o
	aU = e
B:
	C = aS
	k = aT
	D = B
	f = aU
c:
	bZ = m.G1
	if bZ != 0 {
		goto C
	}
	aV = 0
D:
	i = aV
	aW = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	V = aW
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
	O = V
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	bj = i
	bk = O
O:
	bl = bj
	F = k
	ae = bk
	af = f
P:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto Q
	}
	ag = base.B2i32(F == 2)
R:
	if ag != 0 {
		goto S
	}
	bm = 1
T:
	if bm != 0 {
		goto U
	}
V:
	dK = m.G1
	if dK == 0 {
		goto W
	}
	ah = ag
X:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 7) != 0 {
		goto aa
	}
d:
	dR = m.G1
	if dR == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+20))
	by = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H = bt
	g = bz
	ai = bu
	aE = bv
	P = bw
	aF = bx
	aG = by
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = u
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 28
	m.StepsLeft = b
	return 0
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	j = bG
	goto n
o:
	bI = m.G0
	aj = bI - 16
	m.G0 = aj
	bJ = base.B2i32(H == 2)
	if H == 2 {
		goto ac
	}
	Q = H
ad:
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = Q
	ak = base.B2i32(Q == 0)
	h = Q
	aH = bJ
	n = aj
	goto p
ac:
	Q = ai
	goto ad
q:
	if ak != 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&8192 != 0 {
		goto ae
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(h+20)))
	R = bL
	aJ = bM
af:
	bN = base.B2i32(R <= 0)
	if R <= 0 {
		goto d
	}
	d = aJ
	al = bN
	e = R
	goto r
ae:
	R = int32(uint32(aI)>>15) & 127
	aJ = h + 12
	goto af
s:
	aL = 1
	m.StepsLeft = b - 1
	bP = Fn5919(m, g, 16943073, aL)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == aL {
		q = d
		r = al
		s = P
		t = e
		u = 0
		goto a
	}
	aM = bP
	goto t
u:
	bS = *(*int32)(unsafe.Add(a, uint32(e<<2+d-4)))
	o = bS
	goto v
w:
	if o == 0 {
		goto ag
	}
	aN = 0
	aO = base.B2i32(o&3 == aN)
	if aO == aN {
		goto ah
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S&31 != 8 {
		goto ai
	}
	if S&32768 != 0 {
		goto aj
	}
	am = int32(uint32(S)>>16) & 15
ak:
	if am == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 1
	B = n + 8
	goto x
ag:
	C = d
	k = 2
	D = P
	f = e
	goto c
ah:
	C = d
	k = 2
	D = aO
	f = e
	goto c
ai:
	C = d
	k = 2
	D = S
	f = e
	goto c
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(o+28)))
	am = bU
	goto ak
al:
	C = d
	k = 2
	D = am
	f = e
	goto c
y:
	m.StepsLeft = b - 1
	Fn3086(m, o, 1498, B)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bW = m.G1
	if bW == aP {
		q = d
		r = o
		s = B
		t = e
		u = aP
		goto a
	}
	goto z
A:
	bY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if bY == 0 {
		goto am
	}
	I = e - 1
	aQ = *(*int32)(unsafe.Add(a, uint32(I<<2+d)))
	aR = base.B2i32(I == 0)
	if I == 0 {
		bl = aR
		F = aQ
		ae = B
		af = I
		goto P
	}
	aS = aR
	aT = aQ
	aU = I
	goto B
am:
	C = d
	k = 2
	D = B
	f = e
	goto c
C:
	aV = C
	goto D
F:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if aX&8192 != 0 {
		goto an
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	b2 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aY = b1
	T = b2
ao:
	an = 2
	if T == 0 {
		U = an
		goto e
	}
	if i < 0 {
		goto ap
	}
	if T <= i {
		U = an
		goto e
	}
	a0 = i
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(aY+a0<<2)))
	U = b3
e:
	V = U
	goto G
an:
	aY = h + 12
	T = int32(uint32(aX)>>15) & 127
	goto ao
ap:
	aZ = T + i
	if 0 <= aZ {
		a0 = aZ
		goto aq
	}
	U = an
	goto e
H:
	ao = 0
	b5 = m.G1
	if b5 == 2 {
		goto ar
	}
	W = V
	X = ao
	J = ao
as:
	cd = m.G1
	if cd == 2 {
		goto at
	}
	p = ao
au:
	ck = m.G1
	a1 = 0
	if base.B2i32(ck == a1)|base.B2i32(p == a1) != 0 {
		goto av
	}
	Y = W
aw:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 1) != 0 {
		goto ax
	}
	c = Y
ay:
	cq = m.G1
	if cq == 0 {
		goto az
	}
	K = X
aA:
	cs = m.G1
	if K != 0 {
		goto aB
	}
	a3 = 1
aC:
	if a3 != 0 {
		goto aD
	}
	E = K
aE:
	cw = m.G1
	if cw == 0 {
		goto aF
	}
	ar = J
aG:
	cy = m.G1
	if cy|ar == 0 {
		goto aH
	}
	Z = ar
aI:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(p == 3) != 0 {
		goto aJ
	}
	aa = E
aK:
	cC = m.G1
	if cC == 0 {
		goto aL
	}
	L = aa
	as = Z
aM:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(p == 4) != 0 {
		goto aN
	}
	N = as
aO:
	cG = m.G1
	if cG == 0 {
		goto aP
	}
	at = L
aQ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(p == 5) != 0 {
		goto aR
	}
	au = at
aS:
	cL = m.G1
	if au != 0 {
		goto aT
	}
	a7 = 1
aU:
	if a7 == 0 {
		ab = c
		goto f
	}
	a8 = au
	a9 = N
aV:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(p == 6) != 0 {
		goto aW
	}
	ba = c
aX:
	ab = ba
f:
	cP = m.G1
	if cP == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cZ = m.G1
	if cZ == 1 {
		q = i
		r = k
		s = V
		t = f
		u = 2
		goto a
	}
	O = bb
	goto I
ar:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ap)))
	cb = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	W = ca
	X = cc
	J = cb
	goto as
b:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = z
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(av))) = w
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = y
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	bb = 0
	goto g
at:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	p = cj
	goto au
av:
	aq = 0
	m.StepsLeft = b - 1
	cl = Fn7065(m, W, 2865, aq, aq)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		w = W
		x = X
		y = J
		z = aq
		goto b
	}
	Y = cl
	goto aw
ax:
	m.StepsLeft = b - 1
	co = Fn5940(m, Y)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cp = m.G1
	if cp == a2 {
		w = Y
		x = X
		y = J
		z = a2
		goto b
	}
	c = co
	goto ay
az:
	m.StepsLeft = b - 1
	cr = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	K = cr
	goto aA
aB:
	a3 = cs
	goto aC
aD:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 2) != 0 {
		goto aZ
	}
	a4 = K
a0:
	E = a4
	goto aE
aZ:
	m.StepsLeft = b - 1
	cu = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		w = c
		x = K
		y = J
		z = 2
		goto b
	}
	a4 = cu
	goto a0
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ar = base.B2i32(cx != 1)
	goto aG
aH:
	m.StepsLeft = b - 1
	a5 = Fn1916(m, E)
	a = m.M
	b = m.StepsLeft
	a6 = base.B2i32(a5 == 0)
	if a5 == 0 {
		L = E
		as = a6
		goto aM
	}
	Z = a6
	goto aI
aJ:
	m.StepsLeft = b - 1
	cA = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		w = c
		x = E
		y = Z
		z = 3
		goto b
	}
	aa = cA
	goto aK
aL:
	if aa == 0 {
		a8 = aa
		a9 = Z
		goto aV
	}
	ab = c
	goto f
aN:
	m.StepsLeft = b - 1
	cE = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		w = c
		x = L
		y = as
		z = 4
		goto b
	}
	N = cE
	goto aO
aP:
	cH = base.B2i32(L == N)
	if L == N {
		ab = c
		goto f
	}
	at = cH
	goto aQ
aR:
	m.StepsLeft = b - 1
	cJ = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		w = c
		x = at
		y = N
		z = 5
		goto b
	}
	au = cJ
	goto aS
aT:
	a7 = cL
	goto aU
aW:
	m.StepsLeft = b - 1
	cN = Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		w = c
		x = a8
		y = a9
		z = 6
		goto b
	}
	ba = cN
	goto aX
aY:
	bb = ab
	goto g
J:
	aw = 0
	c1 = m.G1
	if c1 == 2 {
		goto a1
	}
	ay = g
	l = O
	bc = aw
a2:
	c9 = m.G1
	if c9 == 2 {
		goto a3
	}
	az = aw
a4:
	dg = m.G1
	if dg == 0 {
		goto a5
	}
	bd = aw
	ac = bc
a6:
	di = m.G1
	if di == 0 {
		goto a7
	}
a8:
	dk = m.G1
	be = 0
	if base.B2i32(dk == be)|base.B2i32(az == be) != 0 {
		goto a9
	}
	aB = l
ba:
	dn = m.G1
	if dn == 0 {
		goto bb
	}
bc:
	aC = aB
bd:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(az == 1) != 0 {
		goto be
	}
bf:
	dr = m.G1
	if dr == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dB = m.G1
	if dB == 1 {
		q = i
		r = k
		s = O
		t = f
		u = 3
		goto a
	}
	goto K
a1:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = c6
	l = c7
	bc = c8
	goto a2
i:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bh
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ay
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ac
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 12
	goto h
a3:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	az = df
	goto a4
a5:
	dh = m.G0
	aA = dh - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = l
	bd = base.B2i32(l == 0)
	ac = aA
	goto a6
a7:
	if bd != 0 {
		goto j
	}
	if l&3 != 0 {
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if dj&31 == 5 {
		aC = l
		goto bd
	}
j:
	goto a8
a9:
	m.StepsLeft = b - 1
	dl = Fn4447(m, l, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		bg = l
		bh = 0
		goto i
	}
	aB = dl
	goto ba
bb:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aB
	goto bc
be:
	m.StepsLeft = b - 1
	dp = Fn5987(m, ay, aC)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dq = m.G1
	if dq == bf {
		bg = aC
		bh = bf
		goto i
	}
	goto bf
bg:
	m.G0 = ac + 16
	goto h
L:
	m.StepsLeft = b - 1
	dD = Fn5919(m, g, 16957001, 2)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		q = i
		r = k
		s = O
		t = f
		u = 4
		goto a
	}
	goto M
N:
	ad = i + 1
	bi = base.B2i32(f != ad)
	if f != ad {
		i = ad
		aW = bi
		goto E
	}
	bj = ad
	bk = bi
	goto O
Q:
	ag = bl
	goto R
S:
	bm = dG
	goto T
U:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(j == 5) != 0 {
		goto bh
	}
bi:
	goto V
bh:
	m.StepsLeft = b - 1
	Fn3086(m, F, 1499, g)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		q = ag
		r = F
		s = ae
		t = af
		u = 5
		goto a
	}
	goto bi
W:
	dL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ah = dL - 2
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5915(m, g, ah)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		q = ah
		r = F
		s = ae
		t = af
		u = 6
		goto a
	}
	goto Z
aa:
	bn = 1
	m.StepsLeft = b - 1
	dP = Fn5919(m, g, 16943024, bn)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == bn {
		q = ah
		r = F
		s = ae
		t = af
		u = 7
		goto a
	}
	goto d
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return g
}
func Fn2399(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dr, ds, dt, du, dv, y, dw, dx, dy, dz, dA, dB, c, o, bV int32
	var bW, bX, z, dC, dD, dE, dF, dG, dH, dI, g, dJ, dK, bY, be, G int32
	var dL, bZ, H, ah, dM, b0, bf, dN, b1, b2, b3, I, ai, dO, b4, bg int32
	var dP, b5, bh, aj, J, dQ, ak, dR, b6, dS, dT, f, dU, dV, bi, dW int32
	var b7, al, dX, b8, bj, dY, dZ, d0, d1, d2, bk, d3, d4, d5, v, b9 int32
	var ca, d6, d7, d8, d9, ea, eb, ec, bl, ed, ee, cb, bm, am, ef, eg int32
	var an, eh, cc, ei, ej, bn, ek, el, ao, em, cd, en, eo, bo, ep, ce int32
	var cf, cg, ch, eq, er, es, et, eu, ev, bp, ew, ex, ey, ci, ez, eA int32
	var cj, eB, ck, K, ap, eC, cl, bq, eD, cm, br, cn, L, aq, eE, co int32
	var bs, eF, cp, bt, eG, eH, w, ar, eI, bu, eJ, eK, eL, eM, eN, as int32
	var eO, eP, eQ, eR, at, bv, bw, bx, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var cq, cr, e0, e1, cs, e2, e3, e4, e5, e6, e7, e8, au, e9, fa, fb int32
	var ct, fc, N, fd, fe, O, ff, by, fg, fh, fi, fj, fk, av, fl, fm int32
	var fn, fo, aw, bz, bA, bB, fp, fq, fr, fs, ft, fu, fv, fw, cu, cv int32
	var fx, fy, cw, fz, fA, fB, fC, fD, fE, fF, ax, fG, fH, fI, cx, fJ int32
	var ay, fK, A, az, bC, B, fL, fM, fN, fO, fP, fQ, cy, fR, fS, aA int32
	var bD, fT, fU, fV, fW, fX, fY, fZ, f0, cz, f1, f2, cA, f3, f4, f5 int32
	var f6, f7, f8, f9, cB, ga, gb, gc, cC, gd, P, ge, gf, gg, gh, gi int32
	var gj, cD, gk, gl, aB, bE, gm, gn, gp, gq, gr, gs, gt, gu, cE, gv int32
	var gw, cF, gx, gy, gz, gA, gB, gC, gD, cG, gE, gF, gG, cH, gH, p int32
	var gI, gJ, gK, bF, cI, bG, cJ, bH, gL, aC, gM, gN, gO, gP, gQ, aD int32
	var gR, gS, gT, gU, d, Q, cK, R, gV, gW, gX, gY, gZ, g0, g1, S int32
	var g2, C, g3, g4, cL, cM, bI, aE, aF, g5, aG, bJ, bK, g6, cN, g7 int32
	var g8, cO, g9, cP, ha, bL, cQ, hb, T, U, V, hc, cR, hd, he, cS int32
	var hf, q, hg, hh, hi, hj, cT, hk, cU, cV, aH, W, hl, X, aI, aJ int32
	var aK, hm, hn, ho, aL, aM, aN, aO, aP, hp, hq, hr, hs, ht, hu, aQ int32
	var hv, hw, hx, cW, hy, cX, aR, t, u, x, hz, hA, hB, hC, hD, hE int32
	var cY, hF, hG, aS, bM, hH, hI, hJ, hK, hL, hM, hN, hO, cZ, hP, hQ int32
	var c0, hR, hS, hT, hU, hV, hW, hX, c1, hY, hZ, h0, c2, h1, aT, h2 int32
	var h3, h4, aU, h5, c3, bN, h6, h7, h8, h9, ia, ib, c4, ic, id, aV int32
	var bO, ie, ig, ih, ii, ij, ik, il, im, c5, in, io, c6, ip, iq, ir int32
	var is, it, iu, iv, c7, iw, ix, iy, c8, iz, r, iA, iB, iC, bP, c9 int32
	var da, aW, iD, db, iE, aX, iF, iG, iH, iI, iJ, aY, iK, iL, iM, iN int32
	var e, Y, dc, Z, iO, iP, iQ, iR, iS, iT, iU, aa, iV, D, iW, iX int32
	var dd, de, bQ, aZ, a0, iY, a1, bR, bS, iZ, df, i0, i1, dg, i2, dh int32
	var i3, bT, di, i4, ab, ac, ad, i5, dj, i6, i7, dk, i8, s, i9, ja int32
	var jb, jc, dl, jd, dm, dn, a2, ae, je, af, a3, a4, a5, jf, jg, jh int32
	var a6, a7, a8, a9, ba, ji, jj, jk, jl, jm, jn, bb, jo, jp, jq, do int32
	var jr, dp, bc, js, jt, ju, bU, jv, ag, jw, dq, bd, jx, h, i, j int32
	var k, l, n, jy, jz, jA, jB, jC, jD, E, jE, jF, jG int32
	F = 0
	dr = m.G1
	if dr == 2 {
		goto F
	}
	c = l0
	o = l1
	bV = F
	bW = F
	bX = F
	z = F
G:
	dC = m.G1
	if dC == 2 {
		goto H
	}
	g = F
I:
	dJ = m.G1
	if dJ == 0 {
		goto J
	}
	be = bV
	G = bX
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	aj = be
	J = bW
M:
	dQ = m.G1
	if dQ == 0 {
		goto N
	}
	ak = aj
O:
	dR = m.G1
	b6 = 0
	if base.B2i32(dR == b6)|base.B2i32(g == b6) != 0 {
		goto P
	}
	f = ak
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	bi = o
S:
	dW = m.G1
	if dW|bi == 0 {
		goto T
	}
	al = bi
U:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 1) != 0 {
		goto V
	}
W:
	eA = m.G1
	if eA == 0 {
		ag = al
		goto b
	}
	cj = al
X:
	eB = m.G1
	if eB == 0 {
		goto Y
	}
	w = cj
	ar = J
Z:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 2) != 0 {
		goto aa
	}
	N = ar
ab:
	fd = m.G1
	if fd == 0 {
		goto ac
	}
	O = z
ad:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 3) != 0 {
		goto ae
	}
	ay = f
af:
	fK = m.G1
	if fK == 0 {
		goto ag
	}
	A = w
	az = ay
	bC = N
	B = O
ah:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(g == 4) != 0 {
		goto ai
	}
	P = bC
aj:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(g == 5) != 0 {
		goto ak
	}
	p = az
al:
	gI = m.G1
	if gI == 0 {
		goto am
	}
	bH = A
an:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(g == 6) != 0 {
		goto ao
	}
	cX = p
ap:
	aR = bH
	t = cX
	u = P
	x = B
p:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(g == 7) != 0 {
		goto aq
	}
	aT = aR
ar:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(g == 8) != 0 {
		goto as
	}
	aU = aT
at:
	h5 = m.G1
	if h5 == 0 {
		goto au
	}
	bN = aU
av:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(g == 9) != 0 {
		goto aw
	}
	r = bN
ax:
	iA = m.G1
	if iA == 0 {
		goto ay
	}
	aW = c
az:
	iD = m.G1
	if aW != 0 {
		goto aA
	}
	db = 1
aB:
	if db != 0 {
		goto aC
	}
	bc = r
aD:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(g == 11) != 0 {
		goto aE
	}
	bU = bc
aF:
	jv = m.G1
	if jv == 0 {
		bd = bU
		goto i
	}
	ag = bU
b:
	jw = m.G1
	if jw != 0 {
		goto aG
	}
	dq = 0
aH:
	bd = dq
i:
	jx = m.G1
	if jx == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(y)))
	dx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dw
	o = dB
	bV = dx
	bW = dy
	bX = dz
	z = dA
	goto G
a:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = n
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = l
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 24
	m.StepsLeft = b
	return 0
H:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	g = dI
	goto I
J:
	dK = m.G0
	bY = dK - 16
	m.G0 = bY
	be = base.B2i32(c != o)
	G = bY
	goto K
L:
	if be == 0 {
		goto aJ
	}
	if c == 0 {
		goto q
	}
	if c&3 != 0 {
		goto q
	}
	H = c + 4
c:
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if ah == 0 {
		goto aK
	}
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	if dM&8220 != 0 {
		goto aL
	}
	b1 = ah
aM:
	b2 = b1
aN:
	if o == 0 {
		goto r
	}
	if o&3 != 0 {
		goto r
	}
	I = o + 4
d:
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if ai == 0 {
		goto aO
	}
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if dO&8220 != 0 {
		goto aP
	}
	b5 = ai
aQ:
	bh = b5
aR:
	aj = base.B2i32(b2 == bh)
	J = bh
	goto M
aJ:
	bd = 6
	goto i
q:
	switch c {
	case 0:
		H = 18652948
		goto c
	default:
	case 2:
		goto aS
	case 6:
		goto aT
	}
	if c&1 != 0 {
		goto aU
	}
	bZ = 18654428
aV:
	H = bZ
	goto c
aT:
	H = 18652944
	goto c
aS:
	H = 18652940
	goto c
aU:
	bZ = 18652876
	goto aV
aK:
	b2 = 0
	goto aN
aL:
	b0 = ah
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b0+20)))
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if dN&8220 != 0 {
		b0 = bf
		goto aW
	}
	b1 = bf
	goto aM
r:
	switch o {
	case 0:
		I = 18652948
		goto d
	default:
	case 2:
		goto aX
	case 6:
		goto aY
	}
	if o&1 != 0 {
		goto aZ
	}
	b3 = 18654428
a0:
	I = b3
	goto d
aY:
	I = 18652944
	goto d
aX:
	I = 18652940
	goto d
aZ:
	b3 = 18652876
	goto a0
aO:
	bh = 0
	goto aR
aP:
	b4 = ai
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b4+20)))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	if dP&8220 != 0 {
		b4 = bg
		goto a1
	}
	b5 = bg
	goto aQ
N:
	if aj != 0 {
		A = o
		az = aj
		bC = J
		B = z
		goto ah
	}
	ak = G + 12
	goto O
P:
	m.StepsLeft = b - 1
	dS = Fn2500(m, 1591, o, ak)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = c
		i = o
		j = ak
		k = J
		l = z
		n = 0
		goto a
	}
	f = dS
	goto Q
R:
	dV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bi = dV
	goto S
T:
	b7 = base.B2i32(f != 10)
	if f != 10 {
		cj = b7
		goto X
	}
	al = b7
	goto U
V:
	b8 = 2
	bj = 0
	dY = m.G1
	if dY == b8 {
		goto a2
	}
	v = b8
	b9 = bj
	ca = bj
a3:
	d6 = m.G1
	if d6 == 2 {
		goto a4
	}
	bl = bj
a5:
	ed = m.G1
	if ed == 0 {
		goto a6
	}
	bm = b9
	am = ca
a7:
	ef = m.G1
	if ef == 0 {
		goto a8
	}
	an = bm
a9:
	eh = m.G1
	cc = 0
	if base.B2i32(eh == cc)|base.B2i32(bl == cc) != 0 {
		goto ba
	}
	bn = an
bb:
	ek = m.G1
	if ek == 0 {
		goto bc
	}
	ao = v
bd:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(bl == 1) != 0 {
		goto be
	}
bf:
	eo = m.G1
	if eo == 0 {
		goto bg
	}
	bo = ao
s:
	ep = m.G1
	if ep == 0 {
		goto bh
	}
t:
	ci = 1
	ez = m.G1
	if ez == ci {
		h = c
		i = al
		j = f
		k = J
		l = z
		n = ci
		goto a
	}
	goto W
a2:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 12
	d2 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(bk)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	v = d3
	b9 = d5
	ca = d4
	goto a3
u:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ch
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = cf
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = am
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	goto t
a4:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 4
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	bl = ec
	goto a5
a6:
	ee = m.G0
	cb = ee - 16
	m.G0 = cb
	bm = base.B2i32(v == 2)
	am = cb
	goto a7
a8:
	if bm != 0 {
		bo = v
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, _consts[30]))
	an = eg
	goto a9
ba:
	m.StepsLeft = b - 1
	ei = Fn4428(m, v, an)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		cf = v
		cg = an
		ch = 0
		goto u
	}
	bn = ei
	goto bb
bc:
	if bn != 0 {
		bo = v
		goto s
	}
	el = *(*int32)(unsafe.Add(a, _consts[9]))
	ao = el
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	cd = 1
	en = m.G1
	if en == cd {
		cf = ao
		cg = bn
		ch = cd
		goto u
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ce = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = ce
	*(*int32)(unsafe.Add(a, uint32(ce+76))) = bo
	m.G0 = am + 16
	goto t
Y:
	if c == 0 {
		goto v
	}
	if c&3 != 0 {
		goto v
	}
	K = c + 4
e:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if ap == 0 {
		goto bi
	}
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if eC&8220 != 0 {
		goto bj
	}
	cm = ap
bk:
	br = cm
bl:
	if f == 0 {
		goto w
	}
	if f&3 != 0 {
		goto w
	}
	L = f + 4
f:
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq == 0 {
		goto bm
	}
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if eE&8220 != 0 {
		goto bn
	}
	cp = aq
bo:
	bt = cp
bp:
	eG = base.B2i32(br != bt)
	if br != bt {
		ag = eG
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, _consts[31]))
	w = 0
	ar = eH
	goto Z
v:
	switch c {
	case 0:
		K = 18652948
		goto e
	default:
	case 2:
		goto bq
	case 6:
		goto br
	}
	if c&1 != 0 {
		goto bs
	}
	ck = 18654428
bt:
	K = ck
	goto e
br:
	K = 18652944
	goto e
bq:
	K = 18652940
	goto e
bs:
	ck = 18652876
	goto bt
bi:
	br = 0
	goto bl
bj:
	cl = ap
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(cl+20)))
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if eD&8220 != 0 {
		cl = bq
		goto bu
	}
	cm = bq
	goto bk
w:
	switch f {
	case 0:
		L = 18652948
		goto f
	default:
	case 2:
		goto bv
	case 6:
		goto bw
	}
	if f&1 != 0 {
		goto bx
	}
	cn = 18654428
by:
	L = cn
	goto f
bw:
	L = 18652944
	goto f
bv:
	L = 18652940
	goto f
bx:
	cn = 18652876
	goto by
bm:
	bt = 0
	goto bp
bn:
	co = aq
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(co+20)))
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if eF&8220 != 0 {
		co = bs
		goto bz
	}
	cp = bs
	goto bo
aa:
	bu = 0
	eJ = m.G1
	if eJ == 2 {
		goto bA
	}
	at = f
	bv = ar
	bw = bu
	bx = bu
bB:
	eS = m.G1
	eT = m.G1
	if eT == 2 {
		goto bC
	}
	cq = bu
bD:
	if base.B2i32(eS == 0)|base.B2i32(cq == 0) != 0 {
		goto bE
	}
	cs = at
bF:
	e2 = m.G1
	if e2 == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fc = m.G1
	if fc == 1 {
		h = c
		i = w
		j = f
		k = ar
		l = z
		n = 2
		goto a
	}
	N = ct
	goto ab
bA:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 16
	eN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(as)))
	eP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eO
	bv = eP
	bw = eQ
	bx = eR
	goto bB
bH:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cr
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bx
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ct = 0
	goto x
bC:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	cq = eZ
	goto bD
bE:
	cr = 0
	m.StepsLeft = b - 1
	e0 = Fn6990(m, at, bv, bw, bx, 10, cr)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bH
	}
	cs = e0
	goto bF
bG:
	ct = cs
	goto x
ac:
	if N == 10 {
		ag = w
		goto b
	}
	fe = *(*int32)(unsafe.Add(a, _consts[32]))
	O = fe
	goto ad
ae:
	by = 0
	fg = m.G1
	if fg == 2 {
		goto bI
	}
	aw = f
	bz = O
	bA = by
	bB = by
bJ:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bK
	}
	cu = by
bL:
	if base.B2i32(fp == 0)|base.B2i32(cu == 0) != 0 {
		goto bM
	}
	cw = aw
bN:
	fz = m.G1
	if fz == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	fJ = m.G1
	if fJ == 1 {
		h = c
		i = w
		j = f
		k = N
		l = O
		n = 3
		goto a
	}
	ay = cx
	goto af
bI:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 16
	fk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	fm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(av)+12))
	aw = fl
	bz = fm
	bA = fn
	bB = fo
	goto bJ
bP:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = cv
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bB
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cx = 0
	goto y
bK:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cu = fw
	goto bL
bM:
	cv = 0
	m.StepsLeft = b - 1
	fx = Fn6990(m, aw, bz, bA, bB, 10, cv)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bP
	}
	cw = fx
	goto bN
bO:
	cx = cw
	goto y
ag:
	if ay != 10 {
		aR = w
		t = ay
		u = N
		x = O
		goto p
	}
	bd = w
	goto i
ai:
	fM = m.G1
	if fM == 2 {
		goto bQ
	}
	aA = A
	bD = 3601
bR:
	fT = m.G1
	fU = m.G1
	if fU == 2 {
		goto bS
	}
	cz = 0
bT:
	if base.B2i32(fT == 0)|base.B2i32(cz == 0) != 0 {
		goto bU
	}
	cA = aA
bV:
	f3 = m.G1
	if f3 == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gd = m.G1
	if gd == 1 {
		h = c
		i = A
		j = az
		k = bC
		l = B
		n = 4
		goto a
	}
	P = cC
	goto aj
bQ:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)))
	fS = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aA = fR
	bD = fS
	goto bR
bX:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aA
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = bD
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	cC = 0
	goto z
bS:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 4
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	cz = f0
	goto bT
bU:
	m.StepsLeft = b - 1
	f1 = Fn6838(m, aA, bD, 2)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bX
	}
	cA = f1
	goto bV
bW:
	cC = cA
	goto z
ak:
	gf = m.G1
	if gf == 2 {
		goto bY
	}
	aB = A
	bE = 3537
bZ:
	gm = m.G1
	gn = m.G1
	if gn == 2 {
		goto b0
	}
	cE = 0
b1:
	if base.B2i32(gm == 0)|base.B2i32(cE == 0) != 0 {
		goto b2
	}
	cF = aB
b3:
	gx = m.G1
	if gx == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	gH = m.G1
	if gH == 1 {
		h = c
		i = A
		j = az
		k = P
		l = B
		n = 5
		goto a
	}
	p = cH
	goto al
bY:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 8
	gj = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = *(*int32)(unsafe.Add(a, uint32(cD)))
	gl = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aB = gk
	bE = gl
	goto bZ
b5:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aB
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = bE
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cH = 0
	goto A
b0:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cE = gu
	goto b1
b2:
	m.StepsLeft = b - 1
	gv = Fn6838(m, aB, bE, 2)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto b5
	}
	cF = gv
	goto b3
b4:
	cH = cF
	goto A
am:
	if p == 0 {
		goto j
	}
	if p&3 != 0 {
		goto j
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if gJ&31 != 12 {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p+16)))
	bF = gK & -2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bF == 18014008 {
		bG = 1
		goto b7
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bF+52)))
	if cI != 0 {
		bF = cI
		goto b6
	}
j:
	bG = 0
b7:
	cJ = base.B2i32(bG == 0)
	if bG == 0 {
		aR = cJ
		t = p
		u = P
		x = B
		goto p
	}
	bH = cJ
	goto an
ao:
	aC = 0
	gM = m.G1
	if gM == 2 {
		goto b8
	}
	d = p
	Q = aC
	cK = aC
	R = aC
b9:
	gV = m.G1
	if gV == 2 {
		goto ca
	}
	S = aC
cb:
	g2 = m.G1
	if g2 != 0 {
		goto cc
	}
	C = base.B2i32(d == 0)
cd:
	g3 = m.G1
	if g3 == 0 {
		goto ce
	}
	bI = Q
	aE = C
	aF = R
cf:
	g5 = m.G1
	if g5 == 0 {
		goto cg
	}
	bK = bI
ch:
	g6 = m.G1
	cN = 0
	if base.B2i32(g6 == cN)|base.B2i32(S == cN) != 0 {
		goto ci
	}
cj:
	g8 = m.G1
	if g8 == 0 {
		goto ck
	}
	cO = bK
cl:
	g9 = m.G1
	if g9 == 0 {
		goto cm
	}
	T = cO
	U = aE
	V = aF
cn:
	hc = m.G1
	if T != 0 {
		goto co
	}
	cR = 1
cp:
	if cR == 0 {
		aH = d
		W = T
		goto k
	}
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(S == 1) != 0 {
		goto cq
	}
	q = T
cr:
	hg = m.G1
	if hg == 0 {
		goto cs
	}
ct:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(S == 2) != 0 {
		goto cu
	}
cv:
	hj = m.G1
	if hj == 0 {
		goto cw
	}
	cU = d
	cV = q
cx:
	aH = cU
	W = cV
k:
	hl = m.G1
	if hl == 0 {
		goto cy
	}
	X = aH
	aI = W
	aJ = U
	aK = V
l:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(S == 3) != 0 {
		goto cz
	}
cA:
	ho = m.G1
	if ho == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	hy = m.G1
	if hy == 1 {
		h = c
		i = bH
		j = p
		k = P
		l = B
		n = 6
		goto a
	}
	cX = cW
	goto ap
b8:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aD)))
	gS = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d = gR
	Q = gU
	cK = gS
	R = gT
	goto b9
g:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = aP
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aL
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aO
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 16
	cW = 0
	goto B
ca:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	S = g1
	goto cb
cc:
	C = cK
	goto cd
ce:
	if C != 0 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	if d&3 != 0 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if g4&31 != 12 {
		X = d
		aI = Q
		aJ = C
		aK = R
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cM = cL & -2
	bI = cM
	aE = cM
	aF = cL
	goto cf
cg:
	aG = bI
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == 18014008 {
		cO = aG
		goto cl
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aG+52)))
	if bJ != 0 {
		aG = bJ
		goto cC
	}
	bK = bJ
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn2371(m, aE, 18014008)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		aL = d
		aM = bK
		aN = aE
		aO = aF
		aP = 0
		goto g
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	cP = d + 20
	if aF&1 == 0 {
		goto cD
	}
	bL = cP
cE:
	cQ = bL + 4
	hb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	T = hb
	U = bL
	V = cQ
	goto cn
cD:
	ha = *(*int32)(unsafe.Add(a, uint32(cP)))
	bL = ha
	goto cE
co:
	cR = hc
	goto cp
cq:
	m.StepsLeft = b - 1
	he = Fn7405(m, d)
	a = m.M
	b = m.StepsLeft
	cS = 1
	hf = m.G1
	if hf == cS {
		aL = d
		aM = T
		aN = U
		aO = V
		aP = cS
		goto g
	}
	q = he
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	if q == 0 {
		aH = d
		W = q
		goto k
	}
	if q&3 != 0 {
		aH = d
		W = q
		goto k
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn2819(m, d, q)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		aL = d
		aM = q
		aN = U
		aO = V
		aP = 2
		goto g
	}
	goto cv
cw:
	cT = U + 4
	hk = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = cT
	cV = hk
	goto cx
cy:
	cW = W
	goto B
cz:
	m.StepsLeft = b - 1
	Fn2372(m, X, 16871413)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		aL = X
		aM = aI
		aN = aJ
		aO = aK
		aP = 3
		goto g
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hA = m.G1
	if hA == 2 {
		goto cF
	}
	aS = c
	bM = 3601
cG:
	hH = m.G1
	hI = m.G1
	if hI == 2 {
		goto cH
	}
	cZ = 0
cI:
	if base.B2i32(hH == 0)|base.B2i32(cZ == 0) != 0 {
		goto cJ
	}
	c0 = aS
cK:
	hR = m.G1
	if hR == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h1 = m.G1
	if h1 == 1 {
		h = c
		i = aR
		j = t
		k = u
		l = x
		n = 7
		goto a
	}
	aT = c2
	goto ar
cF:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)))
	hG = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aS = hF
	bM = hG
	goto cG
cM:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aS
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = bM
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	c2 = 0
	goto C
cH:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	cZ = hO
	goto cI
cJ:
	m.StepsLeft = b - 1
	hP = Fn6838(m, aS, bM, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cM
	}
	c0 = hP
	goto cK
cL:
	c2 = c0
	goto C
as:
	m.StepsLeft = b - 1
	h3 = Fn1474(m, aT, u)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		h = c
		i = aT
		j = t
		k = u
		l = x
		n = 8
		goto a
	}
	aU = h3
	goto at
au:
	c3 = base.B2i32(aU == 0)
	if aU == 0 {
		ag = c3
		goto b
	}
	bN = c3
	goto av
aw:
	h7 = m.G1
	if h7 == 2 {
		goto cN
	}
	aV = c
	bO = 3537
cO:
	ie = m.G1
	ig = m.G1
	if ig == 2 {
		goto cP
	}
	c5 = 0
cQ:
	if base.B2i32(ie == 0)|base.B2i32(c5 == 0) != 0 {
		goto cR
	}
	c6 = aV
cS:
	ip = m.G1
	if ip == 0 {
		goto cT
	}
	base.Wasm_trap_unreachable()
	for {
	}
D:
	iz = m.G1
	if iz == 1 {
		h = c
		i = bN
		j = t
		k = u
		l = x
		n = 9
		goto a
	}
	r = c8
	goto ax
cN:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 8
	ib = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(ib)))
	ic = *(*int32)(unsafe.Add(a, uint32(c4)))
	id = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	aV = ic
	bO = id
	goto cO
cU:
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = 0
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 4
	iv = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aV
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bO
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 8
	c8 = 0
	goto D
cP:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	c5 = im
	goto cQ
cR:
	m.StepsLeft = b - 1
	in = Fn6838(m, aV, bO, 2)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cU
	}
	c6 = in
	goto cS
cT:
	c8 = c6
	goto D
ay:
	if r == 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	iB = *(*int32)(unsafe.Add(a, uint32(r)))
	if iB&31 != 12 {
		goto m
	}
	iC = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bP = iC & -2
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 18014008 {
		da = 1
		goto cW
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bP+52)))
	if c9 != 0 {
		bP = c9
		goto cV
	}
m:
	da = 0
cW:
	aW = base.B2i32(da == 0)
	goto az
aA:
	db = iD
	goto aB
aC:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(g == 10) != 0 {
		goto cX
	}
	dp = r
cY:
	bc = dp
	goto aD
cX:
	aX = 0
	iF = m.G1
	if iF == 2 {
		goto cZ
	}
	e = r
	Y = aX
	dc = aX
	Z = aX
c0:
	iO = m.G1
	if iO == 2 {
		goto c1
	}
	aa = aX
c2:
	iV = m.G1
	if iV != 0 {
		goto c3
	}
	D = base.B2i32(e == 0)
c4:
	iW = m.G1
	if iW == 0 {
		goto c5
	}
	bQ = Y
	aZ = D
	a0 = Z
c6:
	iY = m.G1
	if iY == 0 {
		goto c7
	}
	bS = bQ
c8:
	iZ = m.G1
	df = 0
	if base.B2i32(iZ == df)|base.B2i32(aa == df) != 0 {
		goto c9
	}
da:
	i1 = m.G1
	if i1 == 0 {
		goto db
	}
	dg = bS
dc:
	i2 = m.G1
	if i2 == 0 {
		goto dd
	}
	ab = dg
	ac = aZ
	ad = a0
de:
	i5 = m.G1
	if ab != 0 {
		goto df
	}
	dj = 1
dg:
	if dj == 0 {
		a2 = e
		ae = ab
		goto n
	}
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(aa == 1) != 0 {
		goto dh
	}
	s = ab
di:
	i9 = m.G1
	if i9 == 0 {
		goto dj
	}
dk:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(aa == 2) != 0 {
		goto dl
	}
dm:
	jc = m.G1
	if jc == 0 {
		goto dn
	}
	dm = e
	dn = s
do:
	a2 = dm
	ae = dn
n:
	je = m.G1
	if je == 0 {
		goto dp
	}
	af = a2
	a3 = ae
	a4 = ac
	a5 = ad
o:
	jf = m.G1
	if base.B2i32(jf == 0)|base.B2i32(aa == 3) != 0 {
		goto dq
	}
dr:
	jh = m.G1
	if jh == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	jr = m.G1
	if jr == 1 {
		h = aW
		i = r
		j = t
		k = u
		l = x
		n = 10
		goto a
	}
	dp = do
	goto cY
cZ:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 16
	iJ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(aY)))
	iL = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	iM = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	e = iK
	Y = iN
	dc = iL
	Z = iM
	goto c0
h:
	ji = m.G2
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ba
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 4
	jn = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a6
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = a9
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 16
	do = 0
	goto E
c1:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 4
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	aa = iU
	goto c2
c3:
	D = dc
	goto c4
c5:
	if D != 0 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	if e&3 != 0 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	iX = *(*int32)(unsafe.Add(a, uint32(e)))
	if iX&31 != 12 {
		af = e
		a3 = Y
		a4 = D
		a5 = Z
		goto o
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	de = dd & -2
	bQ = de
	aZ = de
	a0 = dd
	goto c6
c7:
	a1 = bQ
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a1 == 18014008 {
		dg = a1
		goto dc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(a1+52)))
	if bR != 0 {
		a1 = bR
		goto dt
	}
	bS = bR
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn2371(m, aZ, 18014008)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == 1 {
		a6 = e
		a7 = bS
		a8 = aZ
		a9 = a0
		ba = 0
		goto h
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	dh = e + 20
	if a0&1 == 0 {
		goto du
	}
	bT = dh
dv:
	di = bT + 4
	i4 = *(*int32)(unsafe.Add(a, uint32(di)))
	ab = i4
	ac = bT
	ad = di
	goto de
du:
	i3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	bT = i3
	goto dv
df:
	dj = i5
	goto dg
dh:
	m.StepsLeft = b - 1
	i7 = Fn7405(m, e)
	a = m.M
	b = m.StepsLeft
	dk = 1
	i8 = m.G1
	if i8 == dk {
		a6 = e
		a7 = ab
		a8 = ac
		a9 = ad
		ba = dk
		goto h
	}
	s = i7
	goto di
dj:
	*(*int32)(unsafe.Add(a, uint32(ad))) = s
	if s == 0 {
		a2 = e
		ae = s
		goto n
	}
	if s&3 != 0 {
		a2 = e
		ae = s
		goto n
	}
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn2819(m, e, s)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		a6 = e
		a7 = s
		a8 = ac
		a9 = ad
		ba = 2
		goto h
	}
	goto dm
dn:
	dl = ac + 4
	jd = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = dl
	dn = jd
	goto do
dp:
	do = ae
	goto E
dq:
	m.StepsLeft = b - 1
	Fn2372(m, af, 16871413)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == 1 {
		a6 = af
		a7 = a3
		a8 = a4
		a9 = a5
		ba = 3
		goto h
	}
	goto dr
ds:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	jt = Fn1474(m, bc, t)
	a = m.M
	b = m.StepsLeft
	ju = m.G1
	if ju == 1 {
		h = aW
		i = bc
		j = t
		k = u
		l = x
		n = 11
		goto a
	}
	bU = jt
	goto aF
aG:
	dq = ag
	goto aH
aI:
	m.G0 = G + 16
	m.StepsLeft = b
	return bd
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, c1, c2, c3, c4, c5, o, c6, c7, c8, c9, da, db, I, ap, c int32
	var bs, cd, ce, dc, dd, de, df, dg, dh, di, d, dj, dk, bt, aq, cf int32
	var cg, dl, ch, bu, ci, g, dm, ar, dn, do, cj, dp, dq, J, dr, ds int32
	var dt, du, dv, p, dw, dx, dy, dz, dA, dB, q, h, bv, ck, bw, bx int32
	var dC, dD, dE, dF, dG, dH, dI, K, dJ, dK, cl, L, dL, cm, dM, dN int32
	var as, dO, cn, N, O, dP, dQ, dR, dS, at, dT, by, dU, dV, co, dW int32
	var au, av, dX, dY, dZ, bz, d0, d1, bA, bB, d2, cp, d3, d4, d5, aw int32
	var ax, ay, az, aA, aB, d6, d7, d8, d9, ea, eb, r, ec, ed, ee, cq int32
	var ef, eg, eh, cr, ei, ej, P, ek, el, em, en, eo, s, ep, eq, er int32
	var es, et, eu, t, i, bC, cs, bD, bE, ev, ew, ex, ey, ez, eA, eB int32
	var Q, eC, eD, ct, R, eE, cu, eF, eG, aC, eH, cv, S, T, eI, eJ int32
	var eK, eL, aD, eM, bF, eN, eO, cw, eP, aE, aF, eQ, eR, eS, bG, eT int32
	var eU, bH, bI, eV, cx, eW, eX, eY, aG, aH, aI, aJ, aK, aL, eZ, e0 int32
	var e1, e2, e3, e4, u, e5, e6, e7, e8, e9, fa, fb, fc, U, fd, fe int32
	var ff, fg, fh, v, fi, fj, fk, fl, fm, fn, w, j, bJ, cy, bK, bL int32
	var fo, fp, fq, fr, fs, ft, fu, V, fv, fw, cz, W, fx, cA, fy, fz int32
	var aM, fA, cB, X, Y, fB, fC, fD, fE, aN, fF, bM, fG, fH, cC, fI int32
	var aO, aP, fJ, fK, fL, bN, fM, fN, bO, bP, fO, cD, fP, fQ, fR, aQ int32
	var aR, aS, aT, aU, aV, fS, fT, fU, fV, fW, fX, x, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, Z, f6, f7, f8, f9, ga, y, gb, gc, gd, ge, gf int32
	var gg, z, k, bQ, cE, bR, bS, gh, gi, gj, gk, gl, gm, gn, aa, gp int32
	var gq, cF, ab, gr, cG, gs, gt, aW, gu, cH, ac, ad, gv, gw, gx, gy int32
	var aX, gz, bT, gA, gB, cI, gC, aY, aZ, gD, gE, gF, bU, gG, gH, bV int32
	var bW, gI, cJ, gJ, gK, gL, a0, a1, a2, a3, a4, a5, gM, gN, gO, gP int32
	var gQ, gR, A, gS, gT, gU, gV, gW, gX, gY, gZ, ae, g0, g1, g2, g3 int32
	var g4, B, g5, g6, g7, g8, g9, ha, C, l, bX, cK, bY, bZ, hb, hc int32
	var hd, he, hf, hg, hh, af, hi, hj, cL, ag, hk, cM, hl, hm, a6, hn int32
	var cN, ah, ai, ho, hp, hq, hr, a7, hs, b0, ht, hu, cO, hv, a8, a9 int32
	var hw, hx, hy, b1, hz, hA, b2, b3, hB, cP, hC, hD, hE, ba, bb, bc int32
	var bd, be, bf, hF, hG, hH, hI, hJ, hK, D, hL, hM, hN, hO, hP, hQ int32
	var hR, hS, aj, hT, hU, hV, hW, hX, E, hY, hZ, h0, h1, h2, h3, F int32
	var n, b4, cQ, b5, b6, h4, h5, h6, h7, h8, h9, ia, ak, ib, ic, cR int32
	var al, id, cS, ie, ig, bg, ih, cT, am, an, ii, ij, ik, il, bh, im int32
	var b7, in, io, cU, ip, bi, bj, iq, ir, is, b8, it, iu, b9, ca, iv int32
	var cV, iw, ix, iy, bk, bl, bm, bn, bo, bp, iz, iA, iB, iC, iD, iE int32
	var G, iF, iG, iH, iI, iJ, iK, bq, iL, iM, iN, br, iO, iP, cW, cb int32
	var iQ, iR, iS, cc, iT, iU, iV, iW, iX, iY, cX, cY, iZ, i0, cZ, c0 int32
	var i1, e, f, i2, i3, i4, i5, i6, i7, H, i8, i9, ja int32
	_, _, _, _, _, _ = d3, eW, fP, gJ, hC, iw
	ao = 0
	c1 = m.G1
	if c1 == 2 {
		goto u
	}
	I = l0
	ap = l1
	c = l2
	bs = l3
	cd = ao
	ce = ao
v:
	dc = m.G1
	if dc == 2 {
		goto w
	}
	d = ao
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	bu = cd
	ci = ao
	g = ce
z:
	dm = m.G1
	if dm == 0 {
		goto A
	}
	ar = bu
B:
	dn = m.G1
	if dn == 0 {
		goto C
	}
D:
	do = m.G1
	cj = 0
	if base.B2i32(do == cj)|base.B2i32(d == cj) != 0 {
		goto E
	}
F:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	eg = m.G1
	if eg == 0 {
		goto b
	}
I:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
K:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	e9 = m.G1
	if e9 == 0 {
		goto b
	}
N:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	f2 = m.G1
	if f2 == 0 {
		goto b
	}
S:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
W:
	gW = m.G1
	if gW == 0 {
		goto b
	}
X:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 8) != 0 {
		goto Y
	}
Z:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(d == 9) != 0 {
		goto aa
	}
ab:
	hP = m.G1
	if hP == 0 {
		goto b
	}
ac:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(d == 10) != 0 {
		goto ad
	}
ae:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(d == 11) != 0 {
		goto af
	}
ag:
	iJ = m.G1
	if iJ == 0 {
		goto b
	}
ah:
	iK = m.G1
	if iK != 0 {
		goto ai
	}
	bq = g + 12
aj:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(d == 12) != 0 {
		goto ak
	}
	br = bq
al:
	iO = m.G1
	if iO == 0 {
		goto am
	}
	cW = br
an:
	cb = cW
ao:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(d == 13) != 0 {
		goto ap
	}
aq:
	iS = m.G1
	if iS == 0 {
		goto b
	}
	cc = cb
ar:
	iT = m.G1
	if iT == 0 {
		goto as
	}
at:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 14) != 0 {
		goto au
	}
av:
	iW = m.G1
	if iW == 0 {
		goto aw
	}
ax:
	iX = m.G1
	if iX == 0 {
		goto ay
	}
b:
	iY = m.G1
	if iY == 0 {
		goto az
	}
	cZ = ar
aA:
	c0 = cZ
aB:
	i1 = m.G1
	if i1 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 24
	c5 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(o)))
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	da = *(*int32)(unsafe.Add(a, uint32(o)+16))
	db = *(*int32)(unsafe.Add(a, uint32(o)+20))
	I = c6
	ap = c7
	c = c8
	bs = c9
	cd = db
	ce = da
	goto v
a:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = f
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ar
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 24
	m.StepsLeft = b
	return 0
w:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	d = di
	goto x
y:
	dk = m.G0
	bt = dk - 16
	m.G0 = bt
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = aq
	cf = I + 84
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if cg&aq != 0 {
		goto aD
	}
	dl = cg | 1
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(dl)
	ch = 0
aE:
	bu = aq
	ci = ch
	g = bt
	goto z
aD:
	ch = aq
	goto aE
A:
	if ci != 0 {
		c0 = bu
		goto aB
	}
	ar = c & 15
	goto B
C:
	switch ar {
	case 0:
		goto ax
	case 1:
	case 2:
		goto N
	case 3:
		goto I
	case 4:
		goto X
	case 5:
		goto S
	case 6:
		goto ah
	case 7:
		goto ac
	case 8:
		cb = c
		goto ao
	default:
		cc = c
		goto ar
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn2545(m, 2)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		e = c
		f = 0
		goto a
	}
	goto F
G:
	J = 0
	dr = m.G1
	if dr == 2 {
		goto aF
	}
	q = 16964909
	h = 18
	bv = J
	ck = J
	bw = J
	bx = J
aG:
	dC = m.G1
	if dC == 2 {
		goto aH
	}
	K = J
aI:
	dJ = m.G1
	if dJ == 0 {
		goto aJ
	}
	L = ck
aK:
	dL = m.G1
	cm = 0
	if base.B2i32(dL == cm)|base.B2i32(K == cm) != 0 {
		goto aL
	}
	as = bv
aM:
	dO = m.G1
	if dO == 0 {
		goto aN
	}
	N = bw
	O = bx
aO:
	dP = m.G1
	if dP == 0 {
		goto aP
	}
	at = as
aQ:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(K == 1) != 0 {
		goto aR
	}
	co = q
aS:
	dW = m.G1
	if dW == 0 {
		goto i
	}
	au = co
	av = at
aT:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(K == 2) != 0 {
		goto aU
	}
	bz = au
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	bA = bz
	bB = h
aX:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(K == 3) != 0 {
		goto aY
	}
i:
	d5 = m.G1
	if d5 == 0 {
		goto aZ
	}
j:
	cq = 1
	ef = m.G1
	if ef == cq {
		e = c
		f = cq
		goto a
	}
	goto H
aF:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(p)))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = dw
	h = dB
	bv = dx
	ck = dy
	bw = dz
	bx = dA
	goto aG
c:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aA
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 24
	goto j
aH:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	K = dI
	goto aI
aJ:
	dK = m.G0
	cl = dK - 16
	m.G0 = cl
	L = cl
	goto aK
aL:
	m.StepsLeft = b - 1
	dM = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aw = q
		ax = h
		ay = bv
		az = bw
		aA = bx
		aB = 0
		goto c
	}
	as = dM
	goto aM
aN:
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	N = base.B2i32(as == cn)
	O = cn
	goto aO
aP:
	if N == 0 {
		goto a0
	}
a1:
	dS = *(*int32)(unsafe.Add(a, _consts[34]))
	at = dS
	goto aQ
a0:
	dQ = *(*int32)(unsafe.Add(a, uint32(O+12)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+8)))
	if 0 <= dR {
		au = q
		av = as
		goto aT
	}
	goto a1
aR:
	by = 1
	m.StepsLeft = b - 1
	dU = Fn8174(m, q, by, h, at)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == by {
		aw = q
		ax = h
		ay = at
		az = N
		aA = O
		aB = by
		goto c
	}
	co = dU
	goto aS
aU:
	m.StepsLeft = b - 1
	dY = Fn5897(m, au, h)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		aw = au
		ax = h
		ay = av
		az = N
		aA = O
		aB = 2
		goto c
	}
	bz = dY
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bz
	d1 = *(*int32)(unsafe.Add(a, _consts[35]))
	bA = d1
	bB = L + 12
	goto aX
aY:
	cp = 1
	m.StepsLeft = b - 1
	d3 = Fn7065(m, av, bA, cp, bB)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == cp {
		aw = bA
		ax = bB
		ay = av
		az = N
		aA = O
		aB = 3
		goto c
	}
	goto i
aZ:
	m.G0 = L + 16
	goto j
J:
	cr = 2
	m.StepsLeft = b - 1
	Fn2545(m, cr)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		e = c
		f = cr
		goto a
	}
	goto K
L:
	P = 0
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	t = 16961574
	i = 16
	bC = P
	cs = P
	bD = P
	bE = P
a3:
	ev = m.G1
	if ev == 2 {
		goto a4
	}
	Q = P
a5:
	eC = m.G1
	if eC == 0 {
		goto a6
	}
	R = cs
a7:
	eE = m.G1
	cu = 0
	if base.B2i32(eE == cu)|base.B2i32(Q == cu) != 0 {
		goto a8
	}
	aC = bC
a9:
	eH = m.G1
	if eH == 0 {
		goto ba
	}
	S = bD
	T = bE
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	aD = aC
bd:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(Q == 1) != 0 {
		goto be
	}
	cw = t
bf:
	eP = m.G1
	if eP == 0 {
		goto k
	}
	aE = cw
	aF = aD
bg:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(Q == 2) != 0 {
		goto bh
	}
	bG = aE
bi:
	eT = m.G1
	if eT == 0 {
		goto bj
	}
	bH = bG
	bI = i
bk:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(Q == 3) != 0 {
		goto bl
	}
k:
	eY = m.G1
	if eY == 0 {
		goto bm
	}
l:
	e8 = m.G1
	if e8 == 1 {
		e = c
		f = 3
		goto a
	}
	goto M
a2:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	eq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	er = *(*int32)(unsafe.Add(a, uint32(s)+12))
	es = *(*int32)(unsafe.Add(a, uint32(s)+16))
	et = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = ep
	i = eu
	bC = eq
	cs = er
	bD = es
	bE = et
	goto a3
d:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aL
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aG
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aK
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 24
	goto l
a4:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	Q = eB
	goto a5
a6:
	eD = m.G0
	ct = eD - 16
	m.G0 = ct
	R = ct
	goto a7
a8:
	m.StepsLeft = b - 1
	eF = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aG = t
		aH = i
		aI = bC
		aJ = bD
		aK = bE
		aL = 0
		goto d
	}
	aC = eF
	goto a9
ba:
	cv = *(*int32)(unsafe.Add(a, _consts[33]))
	S = base.B2i32(aC == cv)
	T = cv
	goto bb
bc:
	if S == 0 {
		goto bn
	}
bo:
	eL = *(*int32)(unsafe.Add(a, _consts[34]))
	aD = eL
	goto bd
bn:
	eJ = *(*int32)(unsafe.Add(a, uint32(T+12)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+8)))
	if 0 <= eK {
		aE = t
		aF = aC
		goto bg
	}
	goto bo
be:
	bF = 1
	m.StepsLeft = b - 1
	eN = Fn8174(m, t, bF, i, aD)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bF {
		aG = t
		aH = i
		aI = aD
		aJ = S
		aK = T
		aL = bF
		goto d
	}
	cw = eN
	goto bf
bh:
	m.StepsLeft = b - 1
	eR = Fn5897(m, aE, i)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		aG = aE
		aH = i
		aI = aF
		aJ = S
		aK = T
		aL = 2
		goto d
	}
	bG = eR
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = bG
	eU = *(*int32)(unsafe.Add(a, _consts[35]))
	bH = eU
	bI = R + 12
	goto bk
bl:
	cx = 1
	m.StepsLeft = b - 1
	eW = Fn7065(m, aF, bH, cx, bI)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == cx {
		aG = bH
		aH = bI
		aI = aF
		aJ = S
		aK = T
		aL = 3
		goto d
	}
	goto k
bm:
	m.G0 = R + 16
	goto l
O:
	m.StepsLeft = b - 1
	Fn2545(m, 2)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = 4
		goto a
	}
	goto P
Q:
	U = 0
	fd = m.G1
	if fd == 2 {
		goto bp
	}
	w = 16965837
	j = 17
	bJ = U
	cy = U
	bK = U
	bL = U
bq:
	fo = m.G1
	if fo == 2 {
		goto br
	}
	V = U
bs:
	fv = m.G1
	if fv == 0 {
		goto bt
	}
	W = cy
bu:
	fx = m.G1
	cA = 0
	if base.B2i32(fx == cA)|base.B2i32(V == cA) != 0 {
		goto bv
	}
	aM = bJ
bw:
	fA = m.G1
	if fA == 0 {
		goto bx
	}
	X = bK
	Y = bL
by:
	fB = m.G1
	if fB == 0 {
		goto bz
	}
	aN = aM
bA:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(V == 1) != 0 {
		goto bB
	}
	cC = w
bC:
	fI = m.G1
	if fI == 0 {
		goto m
	}
	aO = cC
	aP = aN
bD:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(V == 2) != 0 {
		goto bE
	}
	bN = aO
bF:
	fM = m.G1
	if fM == 0 {
		goto bG
	}
	bO = bN
	bP = j
bH:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(V == 3) != 0 {
		goto bI
	}
m:
	fR = m.G1
	if fR == 0 {
		goto bJ
	}
n:
	f1 = m.G1
	if f1 == 1 {
		e = c
		f = 5
		goto a
	}
	goto R
bp:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = fi
	j = fn
	bJ = fj
	cy = fk
	bK = fl
	bL = fm
	goto bq
e:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = aV
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = aU
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 24
	goto n
br:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	V = fu
	goto bs
bt:
	fw = m.G0
	cz = fw - 16
	m.G0 = cz
	W = cz
	goto bu
bv:
	m.StepsLeft = b - 1
	fy = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		aQ = w
		aR = j
		aS = bJ
		aT = bK
		aU = bL
		aV = 0
		goto e
	}
	aM = fy
	goto bw
bx:
	cB = *(*int32)(unsafe.Add(a, _consts[33]))
	X = base.B2i32(aM == cB)
	Y = cB
	goto by
bz:
	if X == 0 {
		goto bK
	}
bL:
	fE = *(*int32)(unsafe.Add(a, _consts[34]))
	aN = fE
	goto bA
bK:
	fC = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+8)))
	if 0 <= fD {
		aO = w
		aP = aM
		goto bD
	}
	goto bL
bB:
	bM = 1
	m.StepsLeft = b - 1
	fG = Fn8174(m, w, bM, j, aN)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == bM {
		aQ = w
		aR = j
		aS = aN
		aT = X
		aU = Y
		aV = bM
		goto e
	}
	cC = fG
	goto bC
bE:
	m.StepsLeft = b - 1
	fK = Fn5897(m, aO, j)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		aQ = aO
		aR = j
		aS = aP
		aT = X
		aU = Y
		aV = 2
		goto e
	}
	bN = fK
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bN
	fN = *(*int32)(unsafe.Add(a, _consts[35]))
	bO = fN
	bP = W + 12
	goto bH
bI:
	cD = 1
	m.StepsLeft = b - 1
	fP = Fn7065(m, aP, bO, cD, bP)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == cD {
		aQ = bO
		aR = bP
		aS = aP
		aT = X
		aU = Y
		aV = 3
		goto e
	}
	goto m
bJ:
	m.G0 = W + 16
	goto n
T:
	m.StepsLeft = b - 1
	Fn2545(m, 2)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		e = c
		f = 6
		goto a
	}
	goto U
V:
	Z = 0
	f6 = m.G1
	if f6 == 2 {
		goto bM
	}
	z = 16964823
	k = 16
	bQ = Z
	cE = Z
	bR = Z
	bS = Z
bN:
	gh = m.G1
	if gh == 2 {
		goto bO
	}
	aa = Z
bP:
	gp = m.G1
	if gp == 0 {
		goto bQ
	}
	ab = cE
bR:
	gr = m.G1
	cG = 0
	if base.B2i32(gr == cG)|base.B2i32(aa == cG) != 0 {
		goto bS
	}
	aW = bQ
bT:
	gu = m.G1
	if gu == 0 {
		goto bU
	}
	ac = bR
	ad = bS
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	aX = aW
bX:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aa == 1) != 0 {
		goto bY
	}
	cI = z
bZ:
	gC = m.G1
	if gC == 0 {
		goto o
	}
	aY = cI
	aZ = aX
b0:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aa == 2) != 0 {
		goto b1
	}
	bU = aY
b2:
	gG = m.G1
	if gG == 0 {
		goto b3
	}
	bV = bU
	bW = k
b4:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(aa == 3) != 0 {
		goto b5
	}
o:
	gL = m.G1
	if gL == 0 {
		goto b6
	}
p:
	gV = m.G1
	if gV == 1 {
		e = c
		f = 7
		goto a
	}
	goto W
bM:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 24
	ga = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	gc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ge = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = gb
	k = gg
	bQ = gc
	cE = gd
	bR = ge
	bS = gf
	goto bN
f:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = a5
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a4
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 24
	goto p
bO:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aa = gn
	goto bP
bQ:
	gq = m.G0
	cF = gq - 16
	m.G0 = cF
	ab = cF
	goto bR
bS:
	m.StepsLeft = b - 1
	gs = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		a0 = z
		a1 = k
		a2 = bQ
		a3 = bR
		a4 = bS
		a5 = 0
		goto f
	}
	aW = gs
	goto bT
bU:
	cH = *(*int32)(unsafe.Add(a, _consts[33]))
	ac = base.B2i32(aW == cH)
	ad = cH
	goto bV
bW:
	if ac == 0 {
		goto b7
	}
b8:
	gy = *(*int32)(unsafe.Add(a, _consts[34]))
	aX = gy
	goto bX
b7:
	gw = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+8)))
	if 0 <= gx {
		aY = z
		aZ = aW
		goto b0
	}
	goto b8
bY:
	bT = 1
	m.StepsLeft = b - 1
	gA = Fn8174(m, z, bT, k, aX)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == bT {
		a0 = z
		a1 = k
		a2 = aX
		a3 = ac
		a4 = ad
		a5 = bT
		goto f
	}
	cI = gA
	goto bZ
b1:
	m.StepsLeft = b - 1
	gE = Fn5897(m, aY, k)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		a0 = aY
		a1 = k
		a2 = aZ
		a3 = ac
		a4 = ad
		a5 = 2
		goto f
	}
	bU = gE
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bU
	gH = *(*int32)(unsafe.Add(a, _consts[35]))
	bV = gH
	bW = ab + 12
	goto b4
b5:
	cJ = 1
	m.StepsLeft = b - 1
	gJ = Fn7065(m, aZ, bV, cJ, bW)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == cJ {
		a0 = bV
		a1 = bW
		a2 = aZ
		a3 = ac
		a4 = ad
		a5 = 3
		goto f
	}
	goto o
b6:
	m.G0 = ab + 16
	goto p
Y:
	m.StepsLeft = b - 1
	Fn2545(m, 2)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = c
		f = 8
		goto a
	}
	goto Z
aa:
	ae = 0
	g0 = m.G1
	if g0 == 2 {
		goto b9
	}
	C = 16966085
	l = 31
	bX = ae
	cK = ae
	bY = ae
	bZ = ae
ca:
	hb = m.G1
	if hb == 2 {
		goto cb
	}
	af = ae
cc:
	hi = m.G1
	if hi == 0 {
		goto cd
	}
	ag = cK
ce:
	hk = m.G1
	cM = 0
	if base.B2i32(hk == cM)|base.B2i32(af == cM) != 0 {
		goto cf
	}
	a6 = bX
cg:
	hn = m.G1
	if hn == 0 {
		goto ch
	}
	ah = bY
	ai = bZ
ci:
	ho = m.G1
	if ho == 0 {
		goto cj
	}
	a7 = a6
ck:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(af == 1) != 0 {
		goto cl
	}
	cO = C
cm:
	hv = m.G1
	if hv == 0 {
		goto q
	}
	a8 = cO
	a9 = a7
cn:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(af == 2) != 0 {
		goto co
	}
	b1 = a8
cp:
	hz = m.G1
	if hz == 0 {
		goto cq
	}
	b2 = b1
	b3 = l
cr:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(af == 3) != 0 {
		goto cs
	}
q:
	hE = m.G1
	if hE == 0 {
		goto ct
	}
r:
	hO = m.G1
	if hO == 1 {
		e = c
		f = 9
		goto a
	}
	goto ab
b9:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 24
	g4 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(B)))
	g6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ha = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = g5
	l = ha
	bX = g6
	cK = g7
	bY = g8
	bZ = g9
	goto ca
g:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bf
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = be
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 24
	goto r
cb:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	af = hh
	goto cc
cd:
	hj = m.G0
	cL = hj - 16
	m.G0 = cL
	ag = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hl = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	hm = m.G1
	if hm == 1 {
		ba = C
		bb = l
		bc = bX
		bd = bY
		be = bZ
		bf = 0
		goto g
	}
	a6 = hl
	goto cg
ch:
	cN = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = base.B2i32(a6 == cN)
	ai = cN
	goto ci
cj:
	if ah == 0 {
		goto cu
	}
cv:
	hr = *(*int32)(unsafe.Add(a, _consts[34]))
	a7 = hr
	goto ck
cu:
	hp = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+8)))
	if 0 <= hq {
		a8 = C
		a9 = a6
		goto cn
	}
	goto cv
cl:
	b0 = 1
	m.StepsLeft = b - 1
	ht = Fn8174(m, C, b0, l, a7)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == b0 {
		ba = C
		bb = l
		bc = a7
		bd = ah
		be = ai
		bf = b0
		goto g
	}
	cO = ht
	goto cm
co:
	m.StepsLeft = b - 1
	hx = Fn5897(m, a8, l)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		ba = a8
		bb = l
		bc = a9
		bd = ah
		be = ai
		bf = 2
		goto g
	}
	b1 = hx
	goto cp
cq:
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b1
	hA = *(*int32)(unsafe.Add(a, _consts[35]))
	b2 = hA
	b3 = ag + 12
	goto cr
cs:
	cP = 1
	m.StepsLeft = b - 1
	hC = Fn7065(m, a9, b2, cP, b3)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == cP {
		ba = b2
		bb = b3
		bc = a9
		bd = ah
		be = ai
		bf = 3
		goto g
	}
	goto q
ct:
	m.G0 = ag + 16
	goto r
ad:
	m.StepsLeft = b - 1
	Fn2545(m, 2)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		e = c
		f = 10
		goto a
	}
	goto ae
af:
	aj = 0
	hT = m.G1
	if hT == 2 {
		goto cw
	}
	F = 16961493
	n = 17
	b4 = aj
	cQ = aj
	b5 = aj
	b6 = aj
cx:
	h4 = m.G1
	if h4 == 2 {
		goto cy
	}
	ak = aj
cz:
	ib = m.G1
	if ib == 0 {
		goto cA
	}
	al = cQ
cB:
	id = m.G1
	cS = 0
	if base.B2i32(id == cS)|base.B2i32(ak == cS) != 0 {
		goto cC
	}
	bg = b4
cD:
	ih = m.G1
	if ih == 0 {
		goto cE
	}
	am = b5
	an = b6
cF:
	ii = m.G1
	if ii == 0 {
		goto cG
	}
	bh = bg
cH:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(ak == 1) != 0 {
		goto cI
	}
	cU = F
cJ:
	ip = m.G1
	if ip == 0 {
		goto s
	}
	bi = cU
	bj = bh
cK:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(ak == 2) != 0 {
		goto cL
	}
	b8 = bi
cM:
	it = m.G1
	if it == 0 {
		goto cN
	}
	b9 = b8
	ca = n
cO:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(ak == 3) != 0 {
		goto cP
	}
s:
	iy = m.G1
	if iy == 0 {
		goto cQ
	}
t:
	iI = m.G1
	if iI == 1 {
		e = c
		f = 11
		goto a
	}
	goto ag
cw:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 24
	hX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = hY
	n = h3
	b4 = hZ
	cQ = h0
	b5 = h1
	b6 = h2
	goto cx
h:
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = bp
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD + 4
	iE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bo
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 24
	goto t
cy:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ak = ia
	goto cz
cA:
	ic = m.G0
	cR = ic - 16
	m.G0 = cR
	al = cR
	goto cB
cC:
	m.StepsLeft = b - 1
	ie = Fn5002(m)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bk = F
		bl = n
		bm = b4
		bn = b5
		bo = b6
		bp = 0
		goto h
	}
	bg = ie
	goto cD
cE:
	cT = *(*int32)(unsafe.Add(a, _consts[33]))
	am = base.B2i32(bg == cT)
	an = cT
	goto cF
cG:
	if am == 0 {
		goto cR
	}
cS:
	il = *(*int32)(unsafe.Add(a, _consts[34]))
	bh = il
	goto cH
cR:
	ij = *(*int32)(unsafe.Add(a, uint32(an+12)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+8)))
	if 0 <= ik {
		bi = F
		bj = bg
		goto cK
	}
	goto cS
cI:
	b7 = 1
	m.StepsLeft = b - 1
	in = Fn8174(m, F, b7, n, bh)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == b7 {
		bk = F
		bl = n
		bm = bh
		bn = am
		bo = an
		bp = b7
		goto h
	}
	cU = in
	goto cJ
cL:
	m.StepsLeft = b - 1
	ir = Fn5897(m, bi, n)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		bk = bi
		bl = n
		bm = bj
		bn = am
		bo = an
		bp = 2
		goto h
	}
	b8 = ir
	goto cM
cN:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = b8
	iu = *(*int32)(unsafe.Add(a, _consts[35]))
	b9 = iu
	ca = al + 12
	goto cO
cP:
	cV = 1
	m.StepsLeft = b - 1
	iw = Fn7065(m, bj, b9, cV, ca)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == cV {
		bk = b9
		bl = ca
		bm = bj
		bn = am
		bo = an
		bp = 3
		goto h
	}
	goto s
cQ:
	m.G0 = al + 16
	goto t
ai:
	bq = c
	goto aj
ak:
	m.StepsLeft = b - 1
	iM = Fn2482(m, ap, bq, 0)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		e = bq
		f = 12
		goto a
	}
	br = iM
	goto al
am:
	iP = base.B2i32(br&1 == 0)
	if br&1 == 0 {
		goto b
	}
	cW = iP
	goto an
ap:
	m.StepsLeft = b - 1
	Fn2471(m, I, ap, 2, bs)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		e = cb
		f = 13
		goto a
	}
	goto aq
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = cc
	goto at
au:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, g)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		e = cc
		f = 14
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto b
az:
	cX = I + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if cY&1 != 0 {
		goto cT
	}
cU:
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cZ = i0
	goto aA
cT:
	iZ = cY & 254
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(iZ)
	goto cU
aC:
	m.G0 = g + 16
	m.StepsLeft = b
	return c0
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, b3, b4, b5, b6, b7, w, b8, b9, ca, cb, cc, cd, i, e, a9 int32
	var ba, au, av, ce, cf, cg, ch, ci, cj, ck, g, cl, cm, bb, c, O int32
	var cn, co, cp, P, j, h, cq, aw, bc, ax, ay, Q, cr, bd, cs, ct int32
	var be, az, d, cu, R, cv, S, cw, cx, cy, cz, cA, aA, cB, cC, cD int32
	var C, bf, bg, cE, cF, cG, cH, cI, cJ, cK, D, cL, cM, bh, bi, s int32
	var bj, E, cN, cO, cP, bk, cQ, cR, aB, cS, T, cT, F, cU, cV, bl int32
	var cW, U, cX, bm, cY, V, cZ, c0, c1, aC, c2, aD, c3, c4, c5, W int32
	var X, Y, c6, c7, c8, c9, da, db, aE, dc, dd, de, bn, bo, df, aF int32
	var dg, aG, dh, di, dj, dk, dl, aH, dm, dn, do, f, bp, bq, dp, dq int32
	var dr, ds, dt, du, dv, G, dw, dx, br, Z, x, dy, dz, dA, H, dB int32
	var bs, dC, bt, dD, dE, aI, dF, I, dG, bu, dH, bv, dI, aJ, dJ, aa int32
	var dK, dL, dM, bw, dN, dO, bx, ab, by, dP, dQ, dR, bz, dS, ac, ad int32
	var ae, dT, dU, dV, dW, dX, dY, aK, dZ, d0, d1, bA, d2, af, d3, ag int32
	var d4, aL, bB, d5, d6, bC, ah, t, u, d7, bD, d8, d9, ea, eb, ec int32
	var bE, ed, ee, ai, bF, ef, aM, eg, eh, ei, ej, ek, el, em, en, bG int32
	var eo, ep, aN, eq, bH, er, es, aO, et, eu, ev, ew, ex, ey, bI, ez int32
	var eA, eB, bJ, eC, aj, eD, eE, y, eF, eG, eH, ak, eI, bK, v, bL int32
	var al, aP, eJ, eK, J, eL, aQ, eM, eN, eO, eP, eQ, am, eR, eS, eT int32
	var eU, K, an, aR, ao, eV, eW, eX, eY, eZ, e0, e1, ap, e2, bM, e3 int32
	var e4, aq, e5, e6, bN, e7, aS, e8, e9, fa, bO, fb, aT, aU, aV, fc int32
	var fd, fe, ff, fg, fh, ar, fi, fj, fk, bP, fl, k, fm, bQ, bR, fn int32
	var fo, bS, bT, bU, fp, fq, bV, aW, z, A, fr, fs, ft, L, fu, aX int32
	var aY, aZ, a0, fv, bW, fw, bX, bY, bZ, b0, b1, fx, b2, a1, a2, a3 int32
	var a4, as, fy, at, a5, a6, a7, a8, fz, fA, fB, l, n, o, p, q int32
	var r, fC, fD, fE, fF, fG, fH, B, fI, fJ, fK int32
	N = 0
	b3 = m.G1
	if b3 == 2 {
		goto p
	}
	i = l0
	e = l1
	a9 = l2
	ba = N
	au = N
	av = N
q:
	ce = m.G1
	if ce == 2 {
		goto r
	}
	g = N
s:
	cl = m.G1
	if cl == 0 {
		goto t
	}
	c = a9
	O = ba
u:
	cn = m.G1
	if cn == 0 {
		goto v
	}
	P = O
	j = au
	h = av
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	ay = i
	Q = P
y:
	cr = m.G1
	bd = 0
	if base.B2i32(cr == bd)|base.B2i32(g == bd) != 0 {
		goto z
	}
	be = Q
A:
	az = ay
	d = be
e:
	cu = m.G1
	if cu != 0 {
		goto B
	}
	R = c + 28
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	aF = R
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	af = aF
G:
	d3 = m.G1
	if d3 != 0 {
		goto H
	}
	ag = base.B2i32(d&16 == 0)
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	ah = af
	t = ag
	u = j
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aj = ah
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	y = h
O:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
	ak = aj
Q:
	eI = m.G1
	if eI == 0 {
		goto R
	}
	v = ak
	bL = t
	al = u
	aP = y
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	J = bL
U:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
	k = aP
W:
	fm = m.G1
	if fm == 0 {
		goto X
	}
	aW = v
	z = J
	A = al
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	L = aW
aa:
	fu = m.G1
	if fu == 0 {
		goto ab
	}
	aX = L
	aY = z
	aZ = A
	a0 = k
f:
	fv = m.G1
	if fv == 0 {
		goto ac
	}
	bX = aX
ad:
	bY = bX
	bZ = aY
	b0 = aZ
	b1 = a0
ae:
	fx = m.G1
	if fx != 0 {
		goto af
	}
	b2 = 0
ag:
	a1 = bY
	a2 = bZ
	a3 = b0
	a4 = b1
	as = b2
g:
	fy = m.G1
	if fy == 0 {
		goto ah
	}
	at = a1
	a5 = a2
	a6 = as
	a7 = a3
	a8 = a4
h:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(g == 7) != 0 {
		goto ai
	}
aj:
	fB = m.G1
	if fB == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = b8
	e = cd
	a9 = b9
	ba = ca
	au = cb
	av = cc
	goto q
a:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = r
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 24
	m.StepsLeft = b
	return 0
r:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	g = ck
	goto s
t:
	cm = m.G0
	bb = cm - 32
	m.G0 = bb
	c = bb
	O = base.B2i32(i < 2)
	goto u
v:
	if O != 0 {
		at = i
		a5 = e
		a6 = O
		a7 = au
		a8 = av
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(e+4)))
	P = 0
	j = cp
	h = base.B2i32(i == 2)
	goto w
x:
	if h != 0 {
		az = i
		d = P
		goto e
	}
	if i != 3 {
		at = i
		a5 = e
		a6 = P
		a7 = j
		a8 = h
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bc = 0
	ax = base.B2i32(aw&1 == bc)
	if ax != bc {
		ay = ax
		Q = aw
		goto y
	}
	az = ax
	d = aw >> 1
	goto e
z:
	m.StepsLeft = b - 1
	cs = Fn4254(m, Q)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		l = ay
		n = e
		o = Q
		p = j
		q = h
		r = 0
		goto a
	}
	be = cs
	goto A
B:
	R = az
	goto C
D:
	S = 0
	cw = m.G1
	if cw == 2 {
		goto al
	}
	C = R
	bf = S
	bg = S
am:
	cE = m.G1
	if cE == 2 {
		goto an
	}
	D = S
ao:
	cL = m.G1
	if cL == 0 {
		goto ap
	}
	s = bf
	bj = S
	E = bg
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
as:
	cP = m.G1
	bk = 0
	if base.B2i32(cP == bk)|base.B2i32(D == bk) != 0 {
		goto at
	}
	aB = s
au:
	cS = m.G1
	if cS == 0 {
		goto av
	}
aw:
	T = aB
ax:
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	F = E + 12
az:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(D == 1) != 0 {
		goto aA
	}
	U = T
aB:
	cX = m.G1
	if cX == 0 {
		goto aC
	}
	V = U
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(D == 2) != 0 {
		goto aE
	}
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	aC = V
aH:
	c2 = m.G1
	if c2 == 0 {
		goto aI
	}
	aD = aC
aJ:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(D == 3) != 0 {
		goto aK
	}
aL:
	c5 = m.G1
	if c5 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = 1
	df = m.G1
	if df == bo {
		l = R
		n = e
		o = d
		p = j
		q = h
		r = bo
		goto a
	}
	aF = bn
	goto E
al:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aA)))
	cC = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	C = cB
	bf = cC
	bg = cD
	goto am
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = Y
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = W
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = E
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 12
	bn = 0
	goto i
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	D = cK
	goto ao
ap:
	cM = m.G0
	bh = cM - 16
	m.G0 = bh
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	s = bi
	bj = base.B2i32(bi == 0)
	E = bh
	goto aq
ar:
	if bj != 0 {
		goto j
	}
	if s&3 != 0 {
		goto j
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if cO&31 == 5 {
		T = s
		goto ax
	}
j:
	goto as
at:
	m.StepsLeft = b - 1
	cQ = Fn4447(m, s, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		W = C
		X = s
		Y = 0
		goto b
	}
	aB = cQ
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(C))) = aB
	goto aw
ay:
	F = C
	goto az
aA:
	m.StepsLeft = b - 1
	cV = Fn5968(m, T, F)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cW = m.G1
	if cW == bl {
		W = F
		X = T
		Y = bl
		goto b
	}
	U = cV
	goto aB
aC:
	if U != 0 {
		aC = U
		goto aH
	}
	bm = *(*int32)(unsafe.Add(a, _consts[11]))
	cY = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if cY != 0 {
		aD = bm
		goto aJ
	}
	V = bm
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, V, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		W = F
		X = V
		Y = 2
		goto b
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.G0 = E + 16
	bn = aC
	goto i
aK:
	m.StepsLeft = b - 1
	Fn2345(m, aD, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		W = F
		X = aD
		Y = 3
		goto b
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aG = 0
	dh = m.G1
	if dh == 2 {
		goto aN
	}
	f = j
	bp = aG
	bq = aG
aO:
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	G = aG
aQ:
	dw = m.G1
	if dw == 0 {
		goto aR
	}
	Z = bp
	x = bq
aS:
	dy = m.G1
	if dy == 0 {
		goto aT
	}
	H = Z
aU:
	dB = m.G1
	if H != 0 {
		goto aV
	}
	bs = 1
aW:
	if bs != 0 {
		goto aX
	}
	I = H
aY:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(G == 1) != 0 {
		goto aZ
	}
	aJ = f
a0:
	dJ = m.G1
	if dJ == 0 {
		goto a1
	}
	aa = aJ
a2:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(G == 2) != 0 {
		goto a3
	}
	bw = aa
a4:
	dN = m.G1
	if dN == 0 {
		goto a5
	}
	bx = bw
a6:
	ab = bx
	by = I
a7:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(G == 3) != 0 {
		goto a8
	}
	bz = ab
a9:
	dS = m.G1
	if dS == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		l = aF
		n = e
		o = d
		p = j
		q = h
		r = 2
		goto a
	}
	af = bA
	goto G
aN:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(aH)))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = dm
	bp = do
	bq = dn
	goto aO
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = ae
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ac
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = x
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bA = 0
	goto k
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	G = dv
	goto aQ
aR:
	dx = m.G0
	br = dx - 16
	m.G0 = br
	Z = base.B2i32(f == 0)
	x = br
	goto aS
aT:
	if Z != 0 {
		goto l
	}
	if f&3 != 0 {
		goto l
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if dz&31 == 5 {
		ab = f
		by = Z
		goto a7
	}
l:
	dA = *(*int32)(unsafe.Add(a, _consts[36]))
	H = dA
	goto aU
aV:
	bs = dB
	goto aW
aX:
	dC = m.G1
	bt = 0
	if base.B2i32(dC == bt)|base.B2i32(G == bt) != 0 {
		goto bb
	}
	aI = H
bc:
	dF = m.G1
	if dF == 0 {
		goto bd
	}
be:
	I = aI
	goto aY
bb:
	m.StepsLeft = b - 1
	dD = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ac = f
		ad = H
		ae = 0
		goto c
	}
	aI = dD
	goto bc
bd:
	*(*int32)(unsafe.Add(a, _consts[36])) = aI
	goto be
aZ:
	bu = 0
	m.StepsLeft = b - 1
	dH = Fn7116(m, f, I, bu, bu, f)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dI = m.G1
	if dI == bv {
		ac = f
		ad = I
		ae = bv
		goto c
	}
	aJ = dH
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aJ
	aa = x + 12
	goto a2
a3:
	m.StepsLeft = b - 1
	dL = Fn5960(m, aa)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		ac = aa
		ad = I
		ae = 2
		goto c
	}
	bw = dL
	goto a4
a5:
	dO = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bx = dO
	goto a6
a8:
	m.StepsLeft = b - 1
	dQ = Fn2635(m, ab)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ac = ab
		ad = by
		ae = 3
		goto c
	}
	bz = dQ
	goto a9
ba:
	m.G0 = x + 16
	bA = bz
	goto k
H:
	ag = e
	goto I
J:
	if ag != 0 {
		v = af
		bL = ag
		al = j
		aP = h
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = aL + 16
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if d5&32 != 0 {
		goto bf
	}
	bC = bB
bg:
	ah = aL
	t = bC
	u = c + 12
	goto K
bf:
	d6 = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = d6
	goto bg
L:
	bD = 0
	d8 = m.G1
	if d8 == 2 {
		goto bh
	}
	ai = ah
	bF = bD
bi:
	ef = m.G1
	if ef != 0 {
		goto bj
	}
	aM = 0
bk:
	eg = m.G1
	eh = m.G1
	if eh == 2 {
		goto bl
	}
	bG = bD
bm:
	if base.B2i32(eg == 0)|base.B2i32(bG == 0) != 0 {
		goto bn
	}
	aN = ai
bo:
	eq = m.G1
	if eq == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eC = m.G1
	if eC == 1 {
		l = ah
		n = t
		o = d
		p = u
		q = h
		r = 3
		goto a
	}
	aj = bJ
	goto M
bq:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ai
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aM
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	bJ = 0
	goto m
bh:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(bE)))
	ee = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ai = ed
	bF = ee
	goto bi
bj:
	aM = bF
	goto bk
bl:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	bG = en
	goto bm
bn:
	m.StepsLeft = b - 1
	eo = Fn1919(m, ai)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto bq
	}
	aN = eo
	goto bo
bp:
	if aN < 0 {
		aO = aM
		goto n
	}
	bH = aN & 16777215
	er = *(*int32)(unsafe.Add(a, _consts[37]))
	if er <= bH {
		aO = 0
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(bH<<4)+uint32(_consts[38])))
	aO = es
n:
	bJ = aO
	goto m
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	y = eE
	goto O
P:
	m.StepsLeft = b - 1
	eG = Fn2551(m, t, d, 1678, u, aj, y)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		l = aj
		n = t
		o = d
		p = u
		q = y
		r = 4
		goto a
	}
	ak = eG
	goto Q
R:
	bK = base.B2i32(ak <= 0)
	if ak <= 0 {
		aX = bK
		aY = t
		aZ = u
		a0 = y
		goto f
	}
	a1 = bK
	a2 = t
	a3 = u
	a4 = y
	as = 6
	goto g
T:
	eK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	J = eK
	goto U
V:
	aQ = 0
	eM = m.G1
	if eM == 2 {
		goto br
	}
	K = J
	an = v
	aR = aQ
	ao = aQ
bs:
	eV = m.G1
	if eV == 2 {
		goto bt
	}
	ap = aQ
bu:
	e2 = m.G1
	bM = 0
	if base.B2i32(e2 == bM)|base.B2i32(ap == bM) != 0 {
		goto bv
	}
	aq = aR
bw:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(ap == 1) != 0 {
		goto bx
	}
	aS = ao
by:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(ap == 2) != 0 {
		goto bz
	}
	bO = K
bA:
	fb = m.G1
	if fb == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fl = m.G1
	if fl == 1 {
		l = v
		n = J
		o = d
		p = al
		q = aP
		r = 5
		goto a
	}
	k = bP
	goto W
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 16
	eQ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	eS = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(am)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	K = eR
	an = eU
	aR = eS
	ao = eT
	goto bs
d:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = aV
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = K
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aU
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 16
	bP = 0
	goto o
bt:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ap = e1
	goto bu
bv:
	m.StepsLeft = b - 1
	e3 = Fn1919(m, K)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		aT = aR
		aU = ao
		aV = 0
		goto d
	}
	aq = e3
	goto bw
bx:
	m.StepsLeft = b - 1
	e6 = Fn1919(m, an)
	a = m.M
	b = m.StepsLeft
	bN = 1
	e7 = m.G1
	if e7 == bN {
		aT = aq
		aU = ao
		aV = bN
		goto d
	}
	aS = e6
	goto by
bz:
	m.StepsLeft = b - 1
	e9 = Fn1952(m, K, an, aq, aS)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		aT = aq
		aU = aS
		aV = 2
		goto d
	}
	bO = e9
	goto bA
bB:
	bP = bO
	goto o
X:
	if k == 0 {
		bY = v
		bZ = J
		b0 = al
		b1 = k
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = bQ + 16
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+1)))
	if fn&32 != 0 {
		goto bC
	}
	bS = bR
bD:
	bT = v + 16
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	fp = base.B2i32(bU&32 == 0)
	if bU&32 == 0 {
		goto bE
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = fq
bF:
	aW = fp
	z = bS
	A = bV
	goto Y
bC:
	fo = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = fo
	goto bD
bE:
	bV = bT
	goto bF
Z:
	m.StepsLeft = b - 1
	fs = Fn2593(m, z, k, A, d)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		l = aW
		n = z
		o = d
		p = A
		q = k
		r = 6
		goto a
	}
	L = fs
	goto aa
ab:
	if L != 0 {
		aX = L
		aY = z
		aZ = A
		a0 = k
		goto f
	}
	a1 = L
	a2 = z
	a3 = A
	a4 = k
	as = 6
	goto g
ac:
	bW = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bW
	fw = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = fw
	goto ad
af:
	b2 = d
	goto ag
ah:
	m.G0 = c + 32
	m.StepsLeft = b
	return as
ai:
	m.StepsLeft = b - 1
	Fn6954(m, at, 2, 3)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		l = at
		n = a5
		o = a6
		p = a7
		q = a8
		r = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2590(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, c6, c7, c8, c9, da, F, db, dc, dd, de, df, c, s, bM, bN int32
	var bO, dg, dh, di, dj, dk, dl, dm, d, dn, do, bP, dp, bQ, aN, bR int32
	var dq, dr, ds, p, X, e, dt, du, bS, aO, bT, dv, dw, Y, dx, bU int32
	var Z, dy, dz, dA, dB, dC, aa, dD, dE, dF, dG, l, t, G, bV, dH int32
	var dI, dJ, dK, dL, dM, dN, aP, dO, u, dP, dQ, bW, bX, bY, ab, ac int32
	var dR, aQ, bZ, dS, b0, dT, dU, dV, b1, dW, b2, ad, ae, dX, dY, aR int32
	var dZ, b3, d0, d1, b4, b5, b6, b7, d2, d3, d4, d5, d6, d7, af, d8 int32
	var d9, ea, b8, eb, ag, ec, b9, ah, H, ed, ca, ai, aj, ak, ee, al int32
	var ef, eg, eh, ei, ej, I, ek, el, em, en, eo, J, v, cb, cc, aS int32
	var ep, eq, er, es, et, eu, ev, am, ew, ex, cd, ey, ez, aT, n, eA int32
	var an, eB, ce, eC, eD, ao, eE, eF, ap, eG, eH, cf, eI, aU, eJ, eK int32
	var eL, aV, aW, aX, eM, cg, eN, eO, eP, aY, aZ, a0, a1, a2, eQ, eR int32
	var eS, eT, eU, eV, K, eW, eX, eY, ch, eZ, e0, a3, aq, a4, e1, ci int32
	var cj, w, ck, a5, e2, cl, cm, cn, e3, e4, ar, e5, co, x, e6, e7 int32
	var e8, as, e9, y, fa, fb, fc, fd, fe, z, ff, fg, fh, fi, fj, fk int32
	var q, cp, cq, cr, at, a6, fl, fm, fn, fo, fp, fq, fr, L, fs, ft int32
	var a7, fu, cs, au, av, a8, fv, ct, fw, fx, k, fy, cu, a9, fz, fA int32
	var cv, fB, N, fC, fD, fE, cw, cx, aw, cy, cz, fF, fG, fH, cA, ba int32
	var fI, fJ, fK, fL, fM, ax, ay, az, aA, fN, fO, fP, fQ, fR, fS, A int32
	var fT, fU, fV, cB, fW, B, cC, fX, aB, fY, fZ, f0, aC, f1, cD, O int32
	var P, f2, bb, f3, f4, f5, f6, f7, C, f8, f9, ga, gb, gc, gd, bc int32
	var bd, be, aD, cE, cF, ge, gf, gg, gh, gi, gj, gk, cG, gl, gm, bf int32
	var cH, bg, bh, gn, cI, gp, gq, cJ, gr, gs, gt, gu, gv, gw, gx, D int32
	var gy, gz, gA, cK, gB, bi, gC, bj, bk, bl, bm, gD, Q, gE, gF, gG int32
	var gH, gI, R, gJ, gK, gL, gM, gN, S, E, cL, cM, bn, gO, gP, gQ int32
	var gR, gS, gT, gU, aE, gV, gW, cN, gX, gY, bo, o, gZ, aF, g0, cO int32
	var g1, g2, aG, g3, g4, aH, g5, g6, cP, g7, bp, g8, g9, ha, bq, br int32
	var bs, hb, cQ, hc, hd, he, bt, bu, bv, bw, bx, hf, hg, hh, hi, hj int32
	var hk, T, hl, hm, hn, ho, r, by, bz, U, hp, cR, hq, hr, cS, aI int32
	var aJ, hs, ht, hu, aK, hv, cT, cU, cV, cW, bA, cX, hw, cY, bB, bC int32
	var bD, hx, hy, aL, hz, hA, hB, bE, cZ, c0, c1, hC, hD, bF, hE, hF int32
	var hG, hH, hI, hJ, bG, hK, hL, hM, aM, bH, bI, hN, hO, hP, hQ, hR int32
	var hS, hT, bJ, hU, c2, hV, hW, bK, hX, c3, hY, hZ, c4, c5, h0, h1 int32
	var h2, h3, h4, h5, bL, h6, h7, h8, h9, ia, f, g, h, i, j, ib int32
	var ic, id, ie, ig, ih, V, ii, ij, ik int32
	_, _ = eN, hc
	W = 0
	c6 = m.G1
	if c6 == 2 {
		goto q
	}
	c = l0
	s = l1
	bM = W
	bN = W
	bO = W
r:
	dg = m.G1
	if dg == 2 {
		goto s
	}
	d = W
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	p = bM
	X = bN
	e = bO
v:
	dt = m.G1
	if dt == 0 {
		goto w
	}
	Y = X
x:
	dx = m.G1
	bU = 0
	if base.B2i32(dx == bU)|base.B2i32(d == bU) != 0 {
		goto y
	}
	ag = Y
z:
	ec = m.G1
	if ec == 0 {
		goto A
	}
	ai = s
	aj = p
	ak = ag
B:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 1) != 0 {
		goto C
	}
D:
	e0 = m.G1
	if e0 == 0 {
		r = c
		by = ai
		bz = aj
		U = ak
		goto f
	}
	a3 = ai
	aq = aj
	a4 = ak
E:
	e1 = m.G1
	if e1 == 0 {
		goto F
	}
	cj = aq
G:
	w = a3
	ck = cj
	a5 = a4
H:
	e2 = m.G1
	if e2 == 0 {
		goto I
	}
	x = ck
J:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	as = a5
L:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	B = as
N:
	if x != 2 {
		goto O
	}
	cC = 0
P:
	fX = m.G1
	if fX != 0 {
		goto Q
	}
	aB = cC
R:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	aC = aB
T:
	f1 = m.G1
	if f1 == 0 {
		goto U
	}
	O = c
	P = w
V:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	bi = aC
X:
	gC = m.G1
	if gC == 0 {
		cV = O
		cW = P
		bA = bi
		cX = B
		goto Y
	}
	bj = O
	bk = P
	bl = bi
	bm = B
Z:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
ab:
	r = bj
	by = bk
	bz = bl
	U = bm
f:
	hp = m.G1
	if hp == 0 {
		goto ac
	}
	aI = by
	aJ = bz
ad:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	aK = aI
af:
	hv = m.G1
	if hv == 0 {
		goto ag
	}
	cU = aK
ah:
	cV = r
	cW = cU
	bA = aJ
	cX = U
Y:
	hw = m.G1
	if hw == 0 {
		goto ai
	}
	cY = cV
	bB = cW
	bC = bA
	bD = cX
aj:
	hx = m.G1
	if hx == 0 {
		goto ak
	}
	aL = cY
al:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(d == 8) != 0 {
		goto am
	}
an:
	hB = m.G1
	if hB == 0 {
		goto ao
	}
	bE = aL
	cZ = bB
	c0 = bC
	c1 = bD
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	bF = cZ
ar:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(d == 9) != 0 {
		goto as
	}
at:
	ia = m.G1
	if ia == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	dc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(F)+12))
	de = *(*int32)(unsafe.Add(a, uint32(F)+16))
	df = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = db
	s = df
	bM = dc
	bN = dd
	bO = de
	goto r
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = j
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = e
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 20
	m.StepsLeft = b
	return 0
s:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	d = dm
	goto t
u:
	do = m.G0
	bP = do - 32
	m.G0 = bP
	dp = m.G0
	bQ = 16
	aN = dp - bQ
	m.G0 = aN
	bR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bR
	dq = *(*int32)(unsafe.Add(a, uint32(bR+8)))
	m.StepsLeft = b - 1
	dr = Fn6941(m, dq)
	a = m.M
	b = m.StepsLeft
	m.G0 = aN + bQ
	ds = *(*int32)(unsafe.Add(a, _consts[39]))
	p = base.B2i32(dr != 0)
	X = base.B2i32(ds <= 0)
	e = bP
	goto v
w:
	if X != 0 {
		a3 = s
		aq = p
		a4 = X
		goto E
	}
	du = m.G0
	bS = 16
	aO = du - bS
	m.G0 = aO
	bT = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bT
	dv = *(*int32)(unsafe.Add(a, uint32(bT+28)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+8)))
	m.G0 = aO + bS
	Y = dw
	goto x
y:
	Z = 0
	dy = m.G1
	if dy == 2 {
		goto av
	}
	l = Y
	t = 18012304
	G = Z
	bV = Z
aw:
	dH = m.G1
	if dH == 2 {
		goto ax
	}
	aP = Z
ay:
	dO = m.G1
	if dO != 0 {
		goto az
	}
	u = base.B2i32(l == 0)
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	bY = Z
	ab = G
	ac = u
aC:
	dR = m.G1
	if dR == 0 {
		goto aD
	}
aE:
	dS = m.G1
	b0 = 0
	if base.B2i32(dS == b0)|base.B2i32(aP == b0) != 0 {
		goto aF
	}
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
aI:
	dV = m.G1
	if dV == 0 {
		goto aJ
	}
	ad = ab
	ae = ac
c:
	dX = m.G1
	if dX == 0 {
		goto aK
	}
	aR = t
aL:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aP == 1) != 0 {
		goto aM
	}
aN:
	d1 = m.G1
	if d1 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		f = c
		g = s
		h = p
		i = Y
		j = 0
		goto a
	}
	ag = b8
	goto z
av:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 16
	dC = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	dE = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	l = dD
	t = dE
	G = dG
	bV = dF
	goto aw
h:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = b7
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = l
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b6
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	b8 = 0
	goto g
ax:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aP = dN
	goto ay
az:
	u = bV
	goto aA
aB:
	if u != 0 {
		ad = G
		ae = u
		goto c
	}
	if l&3 != 0 {
		ad = G
		ae = u
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if dQ&31 != 12 {
		ad = G
		ae = u
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+16)))
	bX = bW & -2
	bY = bX
	ab = bW
	ac = bX
	goto aC
aD:
	aQ = bY
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aQ {
		goto aI
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ+52)))
	if bZ != 0 {
		aQ = bZ
		goto aP
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn2371(m, ac, t)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		b4 = t
		b5 = ab
		b6 = ac
		b7 = 0
		goto h
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	b1 = l + 20
	if ab&1 != 0 {
		goto aQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = dW
aR:
	b8 = b2
	goto g
aQ:
	b2 = b1
	goto aR
aK:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = dY
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn2372(m, l, aR)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	d0 = m.G1
	if d0 == b3 {
		b4 = aR
		b5 = ad
		b6 = ae
		b7 = b3
		goto h
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b9 = *(*int32)(unsafe.Add(a, _consts[40]))
	ah = base.B2i32(b9 != ag)
	if b9 != ag {
		cY = c
		bB = s
		bC = p
		bD = ah
		goto aj
	}
	if p != 0 {
		w = s
		ck = p
		a5 = ah
		goto H
	}
	H = *(*int32)(unsafe.Add(a, _consts[41]))
	ed = base.B2i32(H == 2)
	if H == 2 {
		bj = c
		bk = ed
		bl = H
		bm = ah
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	ca = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ca
	ai = ca
	aj = H
	ak = ah
	goto B
C:
	al = 0
	ef = m.G1
	if ef == 2 {
		goto aS
	}
	J = 16857061
	v = e
	cb = al
	cc = al
	aS = al
aT:
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	am = al
aV:
	ew = m.G1
	if ew == 0 {
		goto aW
	}
	aT = cb
	n = cc
aX:
	eA = m.G1
	if eA == 0 {
		goto aY
	}
	an = aT
aZ:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(am == ce) != 0 {
		goto a0
	}
	ao = an
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	ap = aS
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(am == 1) != 0 {
		goto a4
	}
	aU = v
a5:
	eJ = m.G1
	if eJ == 0 {
		goto a6
	}
	aV = J
	aW = aU
	aX = ao
a7:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(am == 2) != 0 {
		goto a8
	}
i:
	eP = m.G1
	if eP == 0 {
		goto a9
	}
j:
	ch = 1
	eZ = m.G1
	if eZ == ch {
		f = c
		g = ai
		h = aj
		i = ak
		j = ch
		goto a
	}
	goto D
aS:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(I)))
	el = *(*int32)(unsafe.Add(a, uint32(I)+8))
	em = *(*int32)(unsafe.Add(a, uint32(I)+12))
	en = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = ek
	v = eo
	cb = el
	cc = em
	aS = en
	goto aT
d:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a2
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aY
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a1
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	goto j
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	am = ev
	goto aV
aW:
	ex = m.G0
	cd = ex - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	ey = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	aT = base.B2i32(ez == 2)
	n = cd
	goto aX
aY:
	if aT != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = v
	an = n + 8
	goto aZ
a0:
	m.StepsLeft = b - 1
	eC = Fn7181(m, an)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		aY = J
		aZ = v
		a0 = an
		a1 = aS
		a2 = 0
		goto d
	}
	ao = eC
	goto a1
a2:
	eF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ap = eF
	goto a3
a4:
	m.StepsLeft = b - 1
	eH = Fn2352(m, 0, ao, ap, J, v)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eI = m.G1
	if eI == cf {
		aY = J
		aZ = v
		a0 = ao
		a1 = ap
		a2 = cf
		goto d
	}
	aU = eH
	goto a5
a6:
	eK = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aU
	eL = *(*int32)(unsafe.Add(a, _consts[14]))
	aV = eK
	aW = eL
	aX = n + 12
	goto a7
a8:
	cg = 1
	m.StepsLeft = b - 1
	eN = Fn7065(m, aV, aW, cg, aX)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == cg {
		aY = aV
		aZ = aW
		a0 = aX
		a1 = ap
		a2 = 2
		goto d
	}
	goto i
a9:
	m.G0 = n + 16
	goto j
F:
	ci = base.B2i32(aq == 0)
	if aq == 0 {
		r = c
		by = a3
		bz = ci
		U = a4
		goto f
	}
	cj = ci
	goto G
I:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, _consts[43]))
	if cm < cl {
		ar = cl
		goto k
	}
	cn = cm & 16777215
	e3 = *(*int32)(unsafe.Add(a, _consts[37]))
	if e3 <= cn {
		ar = 0
		goto k
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cn<<4)+uint32(_consts[38])))
	ar = e4
k:
	if ar == 0 {
		goto ba
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	co = e5 & 16777215
bb:
	x = co
	goto J
ba:
	co = 0
	goto bb
K:
	m.StepsLeft = b - 1
	e7 = Fn2546(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		f = c
		g = w
		h = x
		i = a5
		j = 2
		goto a
	}
	as = e7
	goto L
M:
	y = 0
	fa = m.G1
	if fa == 2 {
		goto bc
	}
	q = as
	cp = y
	cq = y
	cr = y
	at = y
	a6 = y
bd:
	fl = m.G1
	if fl == 2 {
		goto be
	}
	L = y
bf:
	fs = m.G1
	if fs == 0 {
		goto bg
	}
	au = cp
	av = cq
	a8 = cr
bh:
	fv = m.G1
	ct = 0
	if base.B2i32(fv == ct)|base.B2i32(L == ct) != 0 {
		goto bi
	}
	k = au
bj:
	fy = m.G1
	if fy == 0 {
		goto bk
	}
	a9 = av
bl:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(L == 1) != 0 {
		goto bm
	}
	N = at
bn:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto bo
	}
	fE = *(*int32)(unsafe.Add(a, uint32(q)))
	cw = 127
	cx = int32(uint32(fE)>>22) & cw
	aw = cx
	cy = base.B2i32(cx != cw)
bp:
	if cy != 0 {
		goto bq
	}
	cz = 1
br:
	if cz != 0 {
		goto bs
	}
	ba = aw
bt:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(L == 3) != 0 {
		goto bu
	}
bv:
	fK = m.G1
	if fK == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		f = c
		g = w
		h = x
		i = as
		j = 3
		goto a
	}
	B = cB
	goto N
bc:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 24
	fe = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(z)))
	fg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fj = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	q = ff
	cp = fk
	cq = fg
	cr = fh
	at = fi
	a6 = fj
	goto bd
b:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aA
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = a6
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 24
	cB = 0
	goto l
be:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	L = fr
	goto bf
bg:
	ft = m.G0
	a7 = ft - 16
	m.G0 = a7
	m.StepsLeft = b - 1
	fu = Fn4410(m, q)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cs
	au = fu
	av = cs
	a8 = a7
	goto bh
bi:
	m.StepsLeft = b - 1
	fw = Fn2814(m, av, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		ax = au
		ay = av
		az = at
		aA = 0
		goto b
	}
	k = fw
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(k+20))) = 0
	cu = k + 12
	*(*int64)(unsafe.Add(a, uint32(cu))) = 0
	a9 = cu
	goto bl
bm:
	m.StepsLeft = b - 1
	fA = Fn5884(m, k, q)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fB = m.G1
	if fB == cv {
		ax = k
		ay = a9
		az = at
		aA = cv
		goto b
	}
	N = fA
	goto bn
bo:
	aw = a9
	cy = a6
	goto bp
bq:
	cz = fC
	goto br
bs:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(L == 2) != 0 {
		goto bx
	}
	cA = aw
by:
	ba = cA
	goto bt
bx:
	m.StepsLeft = b - 1
	fG = Fn1919(m, q)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		ax = k
		ay = aw
		az = N
		aA = 2
		goto b
	}
	cA = fG
	goto by
bu:
	m.StepsLeft = b - 1
	Fn1946(m, N, ba)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ax = k
		ay = ba
		az = N
		aA = 3
		goto b
	}
	goto bv
bw:
	fL = *(*int32)(unsafe.Add(a, uint32(q)))
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fL&3145728 | fM&-3145729
	m.G0 = a8 + 16
	cB = N
	goto l
O:
	cC = x
	goto P
Q:
	aB = x
	goto R
S:
	m.StepsLeft = b - 1
	fZ = Fn1948(m, B, aB)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		f = c
		g = w
		h = aB
		i = B
		j = 4
		goto a
	}
	aC = fZ
	goto T
U:
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aC
	cD = e + 16
	O = cD
	P = cD
	goto V
W:
	bb = 0
	f3 = m.G1
	if f3 == 2 {
		goto bz
	}
	bc = 1681
	bd = O
	be = 1682
	aD = P
	cE = bb
	cF = bb
bA:
	ge = m.G1
	if ge == 2 {
		goto bB
	}
	cG = bb
bC:
	gl = m.G1
	if gl == 0 {
		goto bD
	}
	bg = cE
	bh = cF
bE:
	gn = m.G1
	cI = 0
	if base.B2i32(gn == cI)|base.B2i32(cG == cI) != 0 {
		goto bF
	}
	cJ = aD
bG:
	gr = m.G1
	if gr == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gB = m.G1
	if gB == 1 {
		f = O
		g = P
		h = aC
		i = B
		j = 5
		goto a
	}
	bi = cK
	goto X
bz:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	f9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(C)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(C)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bc = f8
	bd = f9
	be = ga
	aD = gb
	cE = gd
	cF = gc
	goto bA
bI:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bg
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 24
	cK = 0
	goto m
bB:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	cG = gk
	goto bC
bD:
	gm = m.G0
	bf = gm - 16
	m.G0 = bf
	cH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cH
	bg = cH
	bh = bf
	goto bE
bF:
	m.StepsLeft = b - 1
	gp = Fn2501(m, bg, bc, bd, be, aD)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bI
	}
	cJ = gp
	goto bG
bH:
	m.G0 = bh + 16
	cK = cJ
	goto m
aa:
	Q = 0
	gE = m.G1
	if gE == 2 {
		goto bJ
	}
	S = 16839308
	E = Q
	cL = Q
	cM = Q
	bn = Q
bK:
	gO = m.G1
	if gO == 2 {
		goto bL
	}
	aE = Q
bM:
	gV = m.G1
	if gV == 0 {
		goto bN
	}
	bo = cL
	o = cM
bO:
	gZ = m.G1
	if gZ == 0 {
		goto bP
	}
	aF = bo
bQ:
	g0 = m.G1
	cO = 0
	if base.B2i32(g0 == cO)|base.B2i32(aE == cO) != 0 {
		goto bR
	}
	aG = aF
bS:
	g3 = m.G1
	if g3 == 0 {
		goto bT
	}
	aH = bn
bU:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aE == 1) != 0 {
		goto bV
	}
	bp = E
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
	bq = S
	br = bp
	bs = aG
bY:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(aE == 2) != 0 {
		goto bZ
	}
n:
	he = m.G1
	if he == 0 {
		goto b0
	}
o:
	ho = m.G1
	if ho == 1 {
		f = bj
		g = bk
		h = bl
		i = bm
		j = 6
		goto a
	}
	goto ab
bJ:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 20
	gI = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(R)))
	gK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(R)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = gJ
	E = gN
	cL = gK
	cM = gL
	bn = gM
	goto bK
e:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = bx
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 4
	hk = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bw
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn + 20
	goto o
bL:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	aE = gU
	goto bM
bN:
	gW = m.G0
	cN = gW - 16
	m.G0 = cN
	m.StepsLeft = b - 1
	gX = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bo = base.B2i32(gY == 2)
	o = cN
	goto bO
bP:
	if bo != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	aF = o + 8
	goto bQ
bR:
	m.StepsLeft = b - 1
	g1 = Fn7181(m, aF)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		bt = S
		bu = E
		bv = aF
		bw = bn
		bx = 0
		goto e
	}
	aG = g1
	goto bS
bT:
	g4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aH = g4
	goto bU
bV:
	m.StepsLeft = b - 1
	g6 = Fn2352(m, 0, aG, aH, S, E)
	a = m.M
	b = m.StepsLeft
	cP = 1
	g7 = m.G1
	if g7 == cP {
		bt = S
		bu = E
		bv = aG
		bw = aH
		bx = cP
		goto e
	}
	bp = g6
	goto bW
bX:
	g9 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bp
	ha = *(*int32)(unsafe.Add(a, _consts[14]))
	bq = g9
	br = ha
	bs = o + 12
	goto bY
bZ:
	cQ = 1
	m.StepsLeft = b - 1
	hc = Fn7065(m, bq, br, cQ, bs)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == cQ {
		bt = bq
		bu = br
		bv = bs
		bw = aH
		bx = 2
		goto e
	}
	goto n
b0:
	m.G0 = o + 16
	goto o
ac:
	cR = r + 16
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if hq&32 != 0 {
		goto b1
	}
	cS = cR
b2:
	aI = cS
	aJ = 1
	goto ad
b1:
	hr = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = hr
	goto b2
ae:
	m.StepsLeft = b - 1
	ht = Fn6445(m, 1683, aI, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hu = m.G1
	if hu == 1 {
		f = r
		g = aI
		h = aJ
		i = U
		j = 7
		goto a
	}
	aK = ht
	goto af
ag:
	cT = base.B2i32(aK < 0)
	if aK < 0 {
		bE = r
		cZ = cT
		c0 = aJ
		c1 = U
		goto ap
	}
	cU = cT
	goto ah
ai:
	m.G0 = e + 32
	m.StepsLeft = b
	return bA
ak:
	hy = *(*int32)(unsafe.Add(a, _consts[17]))
	aL = hy
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, aL, 16839308, 0)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		f = aL
		g = bB
		h = bC
		i = bD
		j = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	hD = *(*int32)(unsafe.Add(a, _consts[44]))
	bF = hD
	goto ar
as:
	hF = m.G1
	if hF == 2 {
		goto b3
	}
	aM = 16842030
	bH = bF
	bI = bE
b4:
	hN = m.G1
	if hN == 2 {
		goto b5
	}
	bJ = 0
b6:
	hU = m.G1
	c2 = 0
	if base.B2i32(hU == c2)|base.B2i32(bJ == c2) != 0 {
		goto b7
	}
	bK = aM
b8:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(bJ == 1) != 0 {
		goto b9
	}
ca:
	hZ = m.G1
	if hZ == 0 {
		goto cb
	}
cc:
	h9 = m.G1
	if h9 == 1 {
		f = bE
		g = bF
		h = c0
		i = c1
		j = 9
		goto a
	}
	goto at
b3:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 12
	hJ = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(bG)))
	hL = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	aM = hK
	bH = hL
	bI = hM
	goto b4
p:
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = c5
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 4
	h5 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = c4
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bI
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 12
	goto cc
b5:
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ - 4
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	bJ = hT
	goto b6
b7:
	m.StepsLeft = b - 1
	hV = Fn2451(m, aM, bH, bI)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		c4 = aM
		c5 = 0
		goto p
	}
	bK = hV
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn2474(m, bK)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	hY = m.G1
	if hY == c3 {
		c4 = bK
		c5 = c3
		goto p
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = Fn2619(m, N, z, r, q)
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
	bG = Fn1959(m, f, j, q)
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
	bS = Fn1959(m, o, j, q)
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
	bY = Fn2619(m, V, ak, r, q)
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
func Fn2829(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, au, av, aw, ax, ay, u, az, aA, aB, d, O, P, aC, aD, aE int32
	var aF, aG, aH, aI, Q, aJ, aK, v, R, w, S, aL, i, aM, j, aN int32
	var aO, T, aP, aQ, aR, aS, U, aT, V, aU, x, aV, W, k, y, aW int32
	var l, aX, aY, aZ, X, a0, a1, g, a2, Y, a3, a4, a5, a6, a7, Z int32
	var a8, a9, aa, ab, ba, bb, bc, bd, be, bf, bg, n, bh, bi, e, bj int32
	var z, bk, o, bl, f, A, ac, h, B, p, bm, ad, ae, bn, bo, bp int32
	var bq, br, af, bs, bt, C, ag, bu, bv, bw, bx, by, bz, bA, ah, bB int32
	var bC, q, bD, D, E, bE, ai, bF, bG, bH, bI, bJ, bK, bL, bM, aj int32
	var bN, bO, bP, bQ, bR, r, F, bS, ak, bT, bU, bV, bW, bX, al, bY int32
	var bZ, G, am, b0, b1, b2, b3, b4, b5, b6, an, b7, b8, s, b9, H int32
	var I, ca, ao, cb, cc, cd, ce, cf, cg, ch, ci, ap, cj, ck, cl, aq int32
	var cm, cn, ar, as, co, cp, cq, J, K, L, cr, cs, ct, cu, cv, cw int32
	var at, cx, cy, cz, cA, cB, t, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, N, cM, cN, cO int32
	var cP int64
	c = 0
	au = m.G1
	if au == 2 {
		goto f
	}
	d = l0
	O = c
	P = c
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	Q = c
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	W = c
	k = O
	y = P
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	g = k
m:
	a2 = m.G1
	Y = 0
	if base.B2i32(a2 == Y)|base.B2i32(Q == Y) != 0 {
		goto n
	}
o:
	cB = m.G1
	if cB == 0 {
		goto p
	}
a:
	cE = m.G1
	if cE == 0 {
		goto q
	}
r:
	m.StepsLeft = b
	return
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 12
	ay = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = az
	O = aA
	P = aB
	goto g
s:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	m.StepsLeft = b
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	Q = aI
	goto i
j:
	aK = m.G0
	v = aK - 16
	m.G0 = v
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == 0 {
		goto t
	}
	i = R
u:
	if i != 0 {
		goto v
	}
w:
	j = i
d:
	aN = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aN == 1 {
		goto x
	}
y:
	if j == 0 {
		goto z
	}
	U = j + 328
A:
	aT = *(*int32)(unsafe.Add(a, uint32(U)))
	V = aT
B:
	x = V
C:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x+1400))))
	W = base.B2i32(aV != 1)
	k = x
	y = v
	goto k
D:
	aU = *(*int32)(unsafe.Add(a, uint32(i+328)))
	x = aU
	goto C
t:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		j = c
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if S == 0 {
		j = c
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(S+12)))
	i = aL
	goto u
v:
	aM = *(*int32)(unsafe.Add(a, _consts[19]))
	if aM == 0 {
		goto D
	}
	goto w
x:
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	T = aO + 616
	aP = *(*int32)(unsafe.Add(a, uint32(T)))
	if aP != 0 {
		U = T
		goto A
	}
	goto y
z:
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+32)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+328)))
	V = aS
	goto B
l:
	if W != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	if aX != 0 {
		goto E
	}
F:
	cP = *(*int64)(unsafe.Add(a, uint32(l+8)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	X = base.I32_wrap_i64(int64(uint64(cP*base.I64_extend_i32_u(d-aZ)) >> 48))
	a0 = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(X)>>3)&8188+316)))
	if int32(uint32(a0)>>(uint(X)%32))&1 == 0 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if a1&2 != 0 {
		goto a
	}
	g = k + 1328
	goto m
E:
	aY = *(*int32)(unsafe.Add(a, uint32(l+36)))
	if aY != k {
		goto a
	}
	goto F
n:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	aa = 0
	ab = c
H:
	ba = m.G1
	if ba == 2 {
		goto I
	}
	n = c
J:
	bh = m.G1
	if bh == 0 {
		goto K
	}
	e = c
L:
	bj = m.G1
	if bj == 0 {
		goto M
	}
	B = aa
	p = ab
N:
	bm = m.G1
	ad = 0
	if base.B2i32(bm == ad)|base.B2i32(n == ad) != 0 {
		goto O
	}
P:
	bR = m.G1
	if bR == 0 {
		goto Q
	}
	r = B
	F = p
R:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 1) != 0 {
		goto S
	}
T:
	cn = m.G1
	if cn == 0 {
		goto U
	}
	ar = r
	as = F
V:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(n == 2) != 0 {
		goto W
	}
X:
	cq = m.G1
	if cq == 0 {
		goto Y
	}
b:
	cA = m.G1
	if cA == 1 {
		goto s
	}
	goto o
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = a8
	ab = a9
	goto H
c:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = L
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = K
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	goto b
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	n = bg
	goto J
K:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	e = bi
	goto L
M:
	if e == 0 {
		goto Z
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bk) < uint32(z) {
		goto b
	}
	if z == 0 {
		f = 1
		goto e
	}
	o = z << 1
	bl = base.B2i32(1073741824 <= uint32(o))
	if 1073741824 <= uint32(o) {
		goto aa
	}
	f = o
e:
	A = f << 2
	ac = A + 8
	if uint32(ac) < uint32(A) {
		r = A
		F = f
		goto R
	}
	m.StepsLeft = b - 1
	h = Fn8212(m, e, ac)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		ar = h
		as = f
		goto V
	}
	if e == 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(h+4))) = f
	goto b
aa:
	B = bl
	p = o
	goto N
Z:
	f = 1
	goto e
ab:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto ac
O:
	ae = 0
	bn = m.G1
	if bn == 2 {
		goto ad
	}
	C = p
	ag = ae
ae:
	bu = m.G1
	if bu == 2 {
		goto af
	}
	ah = ae
ag:
	bB = m.G1
	if bB == 0 {
		goto ah
	}
	D = C
	E = ag
ai:
	bE = m.G1
	ai = 0
	if base.B2i32(bE == ai)|base.B2i32(ah == ai) != 0 {
		goto aj
	}
ak:
	bG = m.G1
	if bG == 0 {
		goto al
	}
am:
	bQ = m.G1
	if bQ == 1 {
		J = B
		K = p
		L = 0
		goto c
	}
	goto P
ad:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 8
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(af)))
	bt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	C = bs
	ag = bt
	goto ae
an:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 8
	goto am
af:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ah = bA
	goto ag
ah:
	bC = m.G0
	q = bC - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 4
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	D = bD
	E = q
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16929902, E)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ak = 0
	bT = m.G1
	if bT == 2 {
		goto ao
	}
	G = r
	am = ak
ap:
	b0 = m.G1
	if b0 == 2 {
		goto aq
	}
	an = ak
ar:
	b7 = m.G1
	if b7 == 0 {
		goto as
	}
	H = G
	I = am
at:
	ca = m.G1
	ao = 0
	if base.B2i32(ca == ao)|base.B2i32(an == ao) != 0 {
		goto au
	}
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
ax:
	aq = 1
	cm = m.G1
	if cm == aq {
		J = r
		K = F
		L = aq
		goto c
	}
	goto T
ao:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(al)))
	bZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	G = bY
	am = bZ
	goto ap
ay:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = I
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto ax
aq:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	an = b6
	goto ar
as:
	b8 = m.G0
	s = b8 - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 8
	b9 = *(*int32)(unsafe.Add(a, _consts[11]))
	H = b9
	I = s
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16929858, I)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ay
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn2365(m, 16880602, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		J = ar
		K = as
		L = 2
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	cC = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(cC<<2+t+8))) = d
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
	goto a
q:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF | 512
	m.G0 = y + 16
	goto r
}
func Fn2841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var l, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU, aV, b, y, n int32
	var z, T, U, aW, aX, aY, aZ, a0, a1, a2, A, a3, a4, V, W, a5 int32
	var o, e, a6, X, B, a7, Y, p, a8, a9, ba, bb, bc, q, bd, be int32
	var bf, bg, h, Z, aa, ab, bh, bi, bj, bk, bl, bm, bn, ac, bo, bp int32
	var i, C, bq, br, ad, bs, c, D, E, bt, r, F, bu, ae, bv, bw int32
	var G, H, bx, af, ag, by, bz, bA, bB, bC, bD, bE, bF, bG, s, bH int32
	var bI, bJ, bK, bL, ah, I, j, bM, bN, J, bO, ai, bP, K, bQ, aj int32
	var bR, bS, L, ak, al, am, bT, bU, an, bV, bW, t, bX, u, bY, bZ int32
	var N, b0, ao, b1, b2, v, b3, b4, O, b5, ap, b6, aq, ar, b7, b8 int32
	var b9, w, ca, cb, P, cc, as, cd, ce, x, cf, cg, Q, ch, at, ci int32
	var au, av, aw, cj, ck, cl, cm, cn, co, g, cp, cq, cr int32
	var cs, R, ax, ct, cu, k, ay, cv, az, aA, cw, aB, aC, aD, aE, aF int64
	var cx, aG, aH, aI, aJ, aK, S, cy, cz, cA, cB, cC int64
	l = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	b = l0
	y = l1
	n = l2
	z = l
	T = l
	U = l
	R = 0
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	A = l
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	o = T
	e = U
l:
	a6 = m.G1
	if o != 0 {
		goto m
	}
	X = 1
n:
	B = 0
	a7 = m.G1
	if base.B2i32(a7 == B)|base.B2i32(A == B) != 0 {
		goto o
	}
	Y = B
p:
	if Y != 0 {
		goto q
	}
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	I = z
	j = o
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	J = I
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	K = J
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(A == 1) != 0 {
		goto y
	}
	k = R
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
c:
	bT = m.G1
	if bT == 0 {
		goto B
	}
d:
	bU = m.G1
	if bU == 0 {
		goto C
	}
D:
	m.StepsLeft = d
	return
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int64)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aQ
	y = aV
	n = aR
	z = aT
	T = aS
	U = aU
	R = cs
	goto h
e:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aw
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 32
	m.StepsLeft = d
	return
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	A = a2
	goto j
k:
	a4 = m.G0
	V = 16
	W = a4 - V
	m.G0 = W
	a5 = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	o = base.B2i32(a5&V == 0)
	e = W
	goto l
m:
	X = a6
	goto n
o:
	Y = X
	goto p
q:
	p = 0
	a8 = m.G1
	if a8 == 2 {
		goto E
	}
	h = 268435456
	Z = p
	aa = p
	ab = p
F:
	bh = m.G1
	if bh == 2 {
		goto G
	}
	ac = p
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	c = Z
	D = aa
	E = ab
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	G = h
	H = E
L:
	bx = m.G1
	af = 0
	if base.B2i32(bx == af)|base.B2i32(ac == af) != 0 {
		goto M
	}
b:
	bz = m.G1
	if bz == 0 {
		goto N
	}
f:
	bK = m.G1
	if bK == 1 {
		au = z
		av = o
		aw = 0
		goto e
	}
	goto r
E:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = bd
	Z = be
	aa = bg
	ab = bf
	goto F
O:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	goto f
G:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ac = bn
	goto H
I:
	bp = m.G0
	i = bp - 48
	m.G0 = i
	C = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	if bq == C {
		goto P
	}
	ad = C
Q:
	bs = *(*int32)(unsafe.Add(a, _consts[49]))
	c = i
	D = ad
	E = base.B2i32(bs&h == 0)
	goto J
P:
	m.StepsLeft = d - 1
	Fn7438(m, i+4)
	a = m.M
	d = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = br
	goto Q
K:
	if E != 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	F = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if F == 0 {
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(bu+16)))
	bv = *(*int32)(unsafe.Add(a, uint32(ae+524)))
	if bv&h == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F+12)))
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	G = c + 4
	H = ae + 520
	goto L
M:
	ag = 0
	m.StepsLeft = d - 1
	Fn7452(m, G, H, ag)
	a = m.M
	d = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto O
	}
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	bA = *(*int32)(unsafe.Add(a, _consts[5]))
	if bA == 0 {
		goto R
	}
S:
	m.G0 = c + 48
	goto f
R:
	m.StepsLeft = d - 1
	Fn7439(m, c+4)
	a = m.M
	d = m.StepsLeft
	goto S
s:
	ah = b + 672
	ct = *(*int64)(unsafe.Add(a, uint32(ah)))
	I = base.B2i32(ct == 0)
	j = ah
	goto t
u:
	if I != 0 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+560)))
	J = base.B2i32(bN == 0)
	goto v
w:
	if J != 0 {
		goto c
	}
	ai = b + 572
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bP == 0 {
		goto c
	}
	K = ai
	goto x
y:
	m.StepsLeft = d - 1
	cu = Fn6406(m)
	a = m.M
	d = m.StepsLeft
	aj = 1
	bR = m.G1
	if bR == aj {
		au = K
		av = j
		aw = aj
		goto e
	}
	k = cu
	goto z
A:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	ak = L + 48
	ay = *(*int64)(unsafe.Add(a, uint32(ak)))
	cv = *(*int64)(unsafe.Add(a, uint32(b+688)))
	az = ay + cv
	if uint64(az) < uint64(ay) {
		goto T
	}
	aA = az
U:
	*(*int64)(unsafe.Add(a, uint32(ak))) = aA
	cw = *(*int64)(unsafe.Add(a, uint32(b+672)))
	aB = k - cw
	al = L + 40
	aC = *(*int64)(unsafe.Add(a, uint32(al)))
	if uint64(k) < uint64(aB) {
		goto V
	}
	aD = aB
W:
	aE = aC + aD
	if uint64(aE) < uint64(aC) {
		goto X
	}
	aF = aE
Y:
	*(*int64)(unsafe.Add(a, uint32(al))) = aF
	cx = *(*int64)(unsafe.Add(a, uint32(b+680)))
	aG = k - cx
	am = L + 56
	aH = *(*int64)(unsafe.Add(a, uint32(am)))
	if uint64(k) < uint64(aG) {
		goto Z
	}
	aI = aG
aa:
	aJ = aH + aI
	if uint64(aJ) < uint64(aH) {
		goto ab
	}
	aK = aJ
ac:
	*(*int64)(unsafe.Add(a, uint32(am))) = aK
	goto c
T:
	aA = -1
	goto U
V:
	aD = 0
	goto W
X:
	aF = -1
	goto Y
Z:
	aI = 0
	goto aa
ab:
	aK = -1
	goto ac
B:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(j))) = S
	goto d
C:
	an = b + 16
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	bW = bV & 65471
	*(*uint16)(unsafe.Add(a, uint32(an))) = uint16(bW)
	cy = int64(*(*uint32)(unsafe.Add(a, uint32(b+616))))
	cz = int64(*(*uint32)(unsafe.Add(a, uint32(b+620))))
	cA = int64(*(*uint32)(unsafe.Add(a, uint32(b+628))))
	cB = *(*int64)(unsafe.Add(a, uint32(b+720)))
	cC = *(*int64)(unsafe.Add(a, uint32(b+744)))
	*(*int64)(unsafe.Add(a, uint32(b+1392))) = cC
	*(*int64)(unsafe.Add(a, uint32(b+1384))) = cB
	*(*int64)(unsafe.Add(a, uint32(b+1376))) = cA
	*(*int64)(unsafe.Add(a, uint32(b+1368))) = cz
	*(*int64)(unsafe.Add(a, uint32(b+1360))) = cy
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	switch y - 3 {
	case 0:
		goto ad
	case 1, 2:
		goto ae
	default:
	}
	if t == 0 {
		goto a
	}
	aq = b + 16
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if ar&512 != 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	if ce != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[46]))
	cf = *(*int32)(unsafe.Add(a, uint32(x+184)))
	cg = *(*int32)(unsafe.Add(a, uint32(x+44)))
	if cf == cg {
	}
	Q = x + 48
	ch = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = ch - 1
	*(*int32)(unsafe.Add(a, uint32(Q))) = at
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if ci == 0 {
		goto ag
	}
a:
	m.G0 = e + 16
	goto D
ad:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	if b2 != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[46]))
	b3 = *(*int32)(unsafe.Add(a, uint32(v+184)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v+44)))
	if b3 == b4 {
	}
	O = v + 48
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	ap = b5 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ap
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ap
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if b6 == 0 {
		goto ah
	}
ai:
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	bX = *(*int32)(unsafe.Add(a, _consts[5]))
	if bX != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	bY = *(*int32)(unsafe.Add(a, uint32(u+184)))
	bZ = *(*int32)(unsafe.Add(a, uint32(u+44)))
	if bY == bZ {
	}
	N = u + 48
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	ao = b0 - 1
	*(*int32)(unsafe.Add(a, uint32(N))) = ao
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ao
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if b1 == 0 {
		goto aj
	}
ak:
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(u+44))) = 0
	goto ak
ah:
	*(*int32)(unsafe.Add(a, uint32(v+44))) = 0
	goto ai
af:
	b7 = ar & 65023
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b8
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	if b9 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[46]))
	ca = *(*int32)(unsafe.Add(a, uint32(w+184)))
	cb = *(*int32)(unsafe.Add(a, uint32(w+44)))
	if ca == cb {
	}
	P = w + 48
	cc = *(*int32)(unsafe.Add(a, uint32(P)))
	as = cc - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = as
	*(*int32)(unsafe.Add(a, uint32(e+12))) = as
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if cd == 0 {
		goto al
	}
am:
	goto a
al:
	*(*int32)(unsafe.Add(a, uint32(w+44))) = 0
	goto am
ag:
	*(*int32)(unsafe.Add(a, uint32(x+44))) = 0
	goto a
}
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bt, bu, bv, bw, bx, w, by, bz, bA, bB, bC, c, e, aI, aJ int32
	var J, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, aK, x, o, bM, ad int32
	var ae, K, af, bN, aL, ag, bO, aM, bP, bQ, aN, L, f, bR, bS, aO int32
	var bT, ah, bU, bV, bW, bX, bY, q, bZ, b0, b1, b2, b3, b4, N, O int32
	var ai, P, aj, aP, b5, y, b6, b7, b8, b9, ca, cb, cc, ak, cd, aQ int32
	var al, ce, cf, h, cg, ch, aR, z, ci, am, an, aS, cj, ao, aT, ck int32
	var aU, cl, cm, aV, aW, aX, aY, cn, co, cp, cq, cr, cs, r, ct, cu int32
	var cv, aZ, a0, cw, d, cx, cy, cz, ap, a1, a2, aq, Q, cA, a3, cB int32
	var cC, cD, a4, cE, cF, a5, cG, A, cH, a6, cI, ar, cJ, cK, cL, cM int32
	var cN, as, cO, cP, cQ, R, a7, a8, cR, cS, cT, cU, cV, cW, cX, a9 int32
	var cY, cZ, ba, at, bb, c0, c1, bc, S, T, U, c2, bd, c3, c4, B int32
	var c5, be, c6, au, c7, c8, c9, da, db, dc, av, dd, de, df, bf, dg int32
	var s, dh, bg, aw, di, dj, V, dk, ax, ay, dl, dm, az, bh, aA, dn int32
	var t, u, v, do, dp, dq, C, D, E, dr, ds, F, dt, W, du, dv int32
	var dw, dx, dy, X, dz, dA, dB, dC, p, bi, bj, bk, dD, dE, dF, dG int32
	var dH, dI, dJ, bl, dK, dL, aB, bm, G, dM, dN, aC, Y, aD, aE, dO int32
	var bn, dP, dQ, Z, dR, bo, dS, dT, aF, dU, dV, dW, dX, dY, dZ, aa int32
	var d0, d1, d2, bp, d3, ab, d4, d5, d6, d7, bq, ac, br, bs, d8, d9 int32
	var aG, aH, ea, eb, ec, i, j, k, l, n, ed, ee, ef, eg, eh, ei int32
	var H, ej, ek, el int32
	I = 0
	bt = m.G1
	if bt == 2 {
		goto q
	}
	c = l0
	e = l1
	aI = I
	aJ = I
	J = I
r:
	bD = m.G1
	if bD == 2 {
		goto s
	}
	g = I
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	x = aI
	o = aJ
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	K = x
	af = J
x:
	bN = m.G1
	if K != 0 {
		goto y
	}
	aL = 1
z:
	ag = 0
	bO = m.G1
	if base.B2i32(bO == ag)|base.B2i32(g == ag) != 0 {
		goto A
	}
	aM = ag
B:
	if aM != 0 {
		goto C
	}
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	L = K
	f = af
F:
	bR = m.G1
	if bR|f == 0 {
		goto G
	}
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 1) != 0 {
		goto H
	}
	d = L
I:
	cx = m.G1
	if cx == 0 {
		goto J
	}
	Q = e
K:
	cA = m.G1
	if Q != 0 {
		goto L
	}
	a3 = 1
M:
	if a3 != 0 {
		goto N
	}
O:
	cD = m.G1
	if cD == 0 {
		goto P
	}
	A = Q
Q:
	cH = m.G1
	if A != 0 {
		goto R
	}
	a6 = 1
S:
	if a6 == 0 {
		aw = A
		goto e
	}
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 3) != 0 {
		goto T
	}
	s = A
U:
	dh = m.G1
	if dh == 0 {
		goto V
	}
W:
	aw = s
e:
	di = m.G1
	if di == 0 {
		goto X
	}
	V = aw
Y:
	dk = m.G1
	if dk == 0 {
		goto Z
	}
	ay = V
aa:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
ac:
	az = ay
f:
	bh = az
	aA = d
ad:
	dn = m.G1
	if dn == 0 {
		goto ae
	}
	t = bh
	u = aA
	v = f
b:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
ag:
	dq = m.G1
	if dq == 0 {
		goto ah
	}
	C = t
	D = u
	E = v
g:
	dr = m.G1
	if dr == 0 {
		goto ai
	}
	F = c
aj:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	ab = C
al:
	d4 = m.G1
	if d4 == 0 {
		goto am
	}
an:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	d7 = m.G1
	if d7 == 0 {
		goto aq
	}
	bq = F
	ac = ab
	br = D
	bs = E
ar:
	d8 = m.G1
	if d8 == 0 {
		goto as
	}
	aG = bq
	aH = ac
at:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 8) != 0 {
		goto au
	}
av:
	ec = m.G1
	if ec == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = by
	e = bC
	aI = bz
	aJ = bA
	J = bB
	goto r
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = n
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = l
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	m.StepsLeft = b
	return 0
s:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto t
u:
	bL = m.G0
	aK = bL - 32
	m.G0 = aK
	x = base.B2i32(c == 0)
	o = aK
	goto v
w:
	if x != 0 {
		t = e
		u = x
		v = J
		goto b
	}
	if c&3 != 0 {
		t = e
		u = x
		v = J
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = ad & 2048
	if ae != 0 {
		t = e
		u = ad
		v = ae
		goto b
	}
	K = base.B2i32(ad&16415 != 16389)
	af = ae
	goto x
y:
	aL = bN
	goto z
A:
	aM = aL
	goto B
C:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		i = c
		j = e
		k = K
		l = af
		n = 0
		goto a
	}
	goto D
E:
	aN = 2
	L = aN
	f = base.B2i32(e != aN)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 2
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = bS & -16385
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	bh = aO
	aA = L
	goto ad
H:
	ah = 0
	bU = m.G1
	if bU == 2 {
		goto ax
	}
	N = e
	O = 12
	ai = 16885480
	P = 3425
	aj = ah
	aP = ah
ay:
	b5 = m.G1
	if b5 != 0 {
		goto az
	}
	y = 2
aA:
	b6 = m.G1
	if b6 == 2 {
		goto aB
	}
	ak = ah
aC:
	cd = m.G1
	aQ = 0
	if base.B2i32(cd == aQ)|base.B2i32(ak == aQ) != 0 {
		goto aD
	}
	h = aj
aE:
	cg = m.G1
	if cg == 0 {
		goto aF
	}
	ao = O
	aT = y
aG:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(ak == 1) != 0 {
		goto aH
	}
aI:
	cm = m.G1
	if cm == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = 1
	cw = m.G1
	if cw == a0 {
		i = c
		j = e
		k = L
		l = f
		n = a0
		goto a
	}
	d = aZ
	goto I
i:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aY
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aW
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	aZ = 0
	goto h
ax:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 24
	bY = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	N = bZ
	O = b0
	ai = b1
	P = b2
	aj = b3
	aP = b4
	goto ay
az:
	y = aP
	goto aA
aB:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ak = cc
	goto aC
aD:
	al = 0
	m.StepsLeft = b - 1
	ce = Fn7115(m, N, P, al, al)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aV = O
		aW = y
		aX = aj
		aY = al
		goto i
	}
	h = ce
	goto aE
aF:
	switch h - 2 {
	case 0, 8:
		aS = y
		goto aK
	default:
	}
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	am = y
	an = ch & 31
k:
	if an != O {
		goto aL
	}
	aS = h
aK:
	aZ = aS
	goto h
aL:
	m.StepsLeft = b - 1
	cj = Fn6300(m, P)
	a = m.M
	b = m.StepsLeft
	ao = cj
	aT = am
	goto aG
j:
	aR = 1
	z = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(z) <= 5)&(int32(base.Ui32(int32(43))>>(uint(z)%32))&aR) == 0 {
		am = z
		an = h&aR | 20
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[50])))
	am = z
	an = ci
	goto k
aH:
	m.StepsLeft = b - 1
	Fn2392(m, N, ai, ao, h)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cl = m.G1
	if cl == aU {
		aV = ao
		aW = aT
		aX = h
		aY = aU
		goto i
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if d == 2 {
		C = e
		D = d
		E = f
		goto g
	}
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	if cy&31 != 12 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = cz & -2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17997472 {
		a2 = 6
		goto aN
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if a1 != 0 {
		ap = a1
		goto aM
	}
d:
	a2 = 0
aN:
	if a2 == 0 {
		C = e
		D = d
		E = f
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq&2048 != 0 {
		t = aq
		u = d
		v = f
		goto b
	}
	Q = base.B2i32(aq&16415 != 16389)
	goto K
L:
	a3 = cA
	goto M
N:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 2) != 0 {
		goto aO
	}
aP:
	goto O
aO:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = c
		j = Q
		k = d
		l = f
		n = 2
		goto a
	}
	goto aP
P:
	a4 = d + 20
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if cE&1 != 0 {
		goto aQ
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = cF
aR:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	A = base.B2i32(cG<<30>>31&6 == 0)
	goto Q
aQ:
	a5 = a4
	goto aR
R:
	a6 = cH
	goto S
T:
	ar = 0
	cJ = m.G1
	if cJ == 2 {
		goto aS
	}
	R = d
	a7 = ar
	a8 = ar
aT:
	cR = m.G1
	if cR == 2 {
		goto aU
	}
	a9 = ar
aV:
	cY = m.G1
	if cY == 0 {
		goto aW
	}
	S = R
	T = a7
	U = a8
aX:
	c2 = m.G1
	bd = 0
	if base.B2i32(c2 == bd)|base.B2i32(a9 == bd) != 0 {
		goto aY
	}
	B = S
aZ:
	c5 = m.G1
	if c5 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dg = m.G1
	if dg == 1 {
		i = c
		j = A
		k = d
		l = f
		n = 3
		goto a
	}
	s = bf
	goto U
aS:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	cP = *(*int32)(unsafe.Add(a, uint32(as)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	R = cO
	a7 = cQ
	a8 = cP
	goto aT
a1:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(av))) = S
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = T
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	bf = 0
	goto l
aU:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	a9 = cX
	goto aV
aW:
	cZ = m.G0
	ba = 16
	at = cZ - ba
	m.G0 = at
	bb = R + 20
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+ba))))
	if c0&1 == 0 {
		goto a2
	}
	bc = bb
a3:
	S = at + 12
	T = at
	U = bc
	goto aX
a2:
	c1 = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = c1
	goto a3
aY:
	m.StepsLeft = b - 1
	c3 = Fn4777(m, U, S)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto a1
	}
	B = c3
	goto aZ
a0:
	be = *(*int32)(unsafe.Add(a, uint32(T)+12))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if c6&2 != 0 {
		goto a4
	}
	if be != -1 {
		au = B
		goto m
	}
a5:
	au = B ^ -1
m:
	m.G0 = T + 16
	bf = au
	goto l
a4:
	if B != be {
		goto a5
	}
	au = B
	goto m
V:
	bg = 3
	if uint32(s+bg) < uint32(bg) {
		aw = s
		goto e
	}
	if s != 2 {
		bq = c
		ac = s
		br = d
		bs = f
		goto ar
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dj | 16384
	V = base.B2i32(d == 0)
	goto Y
Z:
	if V != 0 {
		az = V
		goto f
	}
	ax = d & 3
	if ax != 0 {
		az = ax
		goto f
	}
	ay = ax
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2819(m, c, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		i = c
		j = ay
		k = d
		l = f
		n = 4
		goto a
	}
	goto ac
ae:
	m.G0 = o + 32
	m.StepsLeft = b
	return aA
af:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = c
		j = t
		k = u
		l = v
		n = 5
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ds = *(*int32)(unsafe.Add(a, _consts[9]))
	F = ds
	goto aj
ak:
	W = 0
	du = m.G1
	if du == 2 {
		goto a6
	}
	p = C
	bi = W
	bj = W
	bk = W
a7:
	dD = m.G1
	if dD == 2 {
		goto a8
	}
	bl = W
a9:
	dK = m.G1
	if dK == 0 {
		goto ba
	}
	aC = p
	Y = bi
	aD = bj
	aE = bk
bb:
	dO = m.G1
	bn = 0
	if base.B2i32(dO == bn)|base.B2i32(bl == bn) != 0 {
		goto bc
	}
	Z = Y
bd:
	dR = m.G1
	if dR == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	d3 = m.G1
	if d3 == 1 {
		i = F
		j = C
		k = D
		l = E
		n = 6
		goto a
	}
	ab = bp
	goto al
a6:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(X)))
	dA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	p = dz
	bi = dA
	bj = dC
	bk = dB
	goto a7
bf:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aC
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aD
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bp = 0
	goto n
a8:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bl = dJ
	goto a9
ba:
	dL = m.G0
	aB = dL - 16
	m.G0 = aB
	if p == 0 {
		goto o
	}
	if p&3 != 0 {
		goto o
	}
	G = p + 4
c:
	dM = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	dN = Fn4409(m, dM)
	a = m.M
	b = m.StepsLeft
	aC = 0
	Y = dN
	aD = aB + 15
	aE = aB
	goto bb
o:
	switch p {
	case 0:
		G = 18652948
		goto c
	default:
	case 2:
		goto bg
	case 6:
		goto bh
	}
	if p&1 != 0 {
		goto bi
	}
	bm = 18654428
bj:
	G = bm
	goto c
bh:
	G = 18652944
	goto c
bg:
	G = 18652940
	goto c
bi:
	bm = 18652876
	goto bj
bc:
	m.StepsLeft = b - 1
	dP = Fn6783(m, Y, aD, 3956)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto bf
	}
	Z = dP
	goto bd
be:
	if Z == 2 {
		aF = aC
		goto p
	}
	bo = Z + 16
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if dS&32 == 0 {
		aF = bo
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bo)))
	aF = dT
p:
	m.G0 = aE + 16
	bp = aF
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(o))) = ab
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16939549, o)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = F
		j = ab
		k = D
		l = E
		n = 7
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac ^ ac>>31
	d9 = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = d9
	aH = o + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16939330, aH)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		i = aG
		j = aH
		k = br
		l = bs
		n = 8
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3163(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var C, ar, as, at, au, av, v, aw, ax, ay, az, aA, b, f, Z, D int32
	var e, aB, aC, aD, aE, aF, aG, aH, g, aI, w, aJ, J, K, x, E int32
	var aK, aa, L, aL, ab, aM, aN, aO, ac, aP, d, aQ, N, O, F, y int32
	var aR, ad, aS, aT, aU, G, aV, P, ae, aW, af, Q, ag, z, o, p int32
	var aX, aY, aZ, a0, a1, ah, q, a2, ai, aj, a3, a4, R, ak, a5, S int32
	var a6, a7, al, am, A, H, a8, a9, ba, I, bb, bc, T, U, V, W int32
	var bd, r, s, t, u, be, bf, bg, an, ao, ap, aq, bh, bi, X, bj int32
	var bk, bl, h, i, j, k, l, n, bm, bn, bo, bp, bq, br, B, bs int32
	var bt, bu int32
	var Y int64
	C = 0
	ar = m.G1
	if ar == 2 {
		goto f
	}
	b = l0
	f = l1
	Z = C
	D = C
	e = C
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	g = C
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	w = base.B2i32(b == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	x = w
	E = D
m:
	aK = m.G1
	if x != 0 {
		goto n
	}
	aa = 1
o:
	L = 0
	aL = m.G1
	if base.B2i32(aL == L)|base.B2i32(g == L) != 0 {
		goto p
	}
	ab = L
q:
	if ab != 0 {
		goto r
	}
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	d = f
u:
	aQ = m.G1
	if aQ == 0 {
		goto v
	}
	F = x
	y = E
w:
	aR = m.G1
	if F != 0 {
		goto x
	}
	ad = 1
y:
	if ad != 0 {
		goto z
	}
A:
	aU = m.G1
	if aU != 0 {
		goto B
	}
	G = base.B2i32(b == d)
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	z = G
	o = y
	p = e
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
G:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 == 0 {
		goto J
	}
	ah = z
K:
	q = ah
c:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	A = q
	H = o
M:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	I = d
O:
	bb = m.G1
	if bb == 0 {
		goto P
	}
Q:
	T = I
	U = A
	V = H
	W = p
d:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	r = T
	s = U
	t = V
	u = W
b:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	an = r
	ao = s
	ap = t
	aq = u
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	X = b
X:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(g == 6) != 0 {
		goto Y
	}
Z:
	bl = m.G1
	if bl == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 20
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+12))
	az = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = aw
	f = aA
	Z = ax
	D = ay
	e = az
	goto g
a:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = n
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 20
	m.StepsLeft = c
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	g = aH
	goto i
j:
	w = Z
	goto k
l:
	if w != 0 {
		r = f
		s = w
		t = D
		u = e
		goto b
	}
	if b&3 != 0 {
		r = f
		s = w
		t = D
		u = e
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	K = J & 2048
	if K != 0 {
		r = f
		s = J
		t = K
		u = e
		goto b
	}
	x = base.B2i32(J&16415 != 16389)
	E = K
	goto m
n:
	aa = aK
	goto o
p:
	ab = aa
	goto q
r:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		h = b
		i = f
		j = x
		k = E
		l = e
		n = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	aO = Fn4447(m, f, 8, 16843072, 3409)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aP = m.G1
	if aP == ac {
		h = b
		i = f
		j = x
		k = E
		l = e
		n = ac
		goto a
	}
	d = aO
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	O = N & 2048
	if O != 0 {
		r = d
		s = N
		t = O
		u = e
		goto b
	}
	F = base.B2i32(N&16415 != 16389)
	y = O
	goto w
x:
	ad = aR
	goto y
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto ab
	}
ac:
	goto A
ab:
	m.StepsLeft = c - 1
	Fn5918(m, b)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		h = b
		i = d
		j = F
		k = y
		l = e
		n = 2
		goto a
	}
	goto ac
B:
	G = F
	goto C
D:
	if G != 0 {
		T = d
		U = G
		V = y
		W = e
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 33554432 <= uint32(P) {
		an = d
		ao = P
		ap = y
		aq = e
		goto V
	}
	ae = P & 33538047
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	af = 12
	Q = *(*int32)(unsafe.Add(a, uint32(d+af)))
	*(*int32)(unsafe.Add(a, uint32(b+af))) = Q
	ag = aW&16384 | ae
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	z = ag
	o = Q
	p = base.B2i32(Q == 0)
	goto E
F:
	if p != 0 {
		q = z
		goto c
	}
	if o&3 != 0 {
		q = z
		goto c
	}
	goto G
H:
	m.StepsLeft = c - 1
	Fn2819(m, b, o)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		h = b
		i = d
		j = z
		k = o
		l = p
		n = 3
		goto a
	}
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	ah = a1
	goto K
L:
	if q&32768 == 0 {
		goto ad
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b+19))))
	S = b + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if !(5 <= uint32(a7)) {
	}
	m.StepsLeft = c - 1
	Fn2967(m, a6)
	a = m.M
	c = m.StepsLeft
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = Y
	*(*int64)(unsafe.Add(a, uint32(b+24))) = Y
	*(*int64)(unsafe.Add(a, uint32(S))) = Y
	al = S
	am = a5 + 1
ae:
	A = am
	H = al
	goto M
ad:
	*(*int32)(unsafe.Add(a, uint32(b))) = q & -16744449
	if q&31 == 26 {
		R = 12
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aj = 66584576
	if ai&aj != aj {
		goto af
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3+16))))
	R = a4
e:
	ak = R - 16
	if ak != 0 {
		goto ag
	}
ah:
	al = o
	am = 1
	goto ae
af:
	R = int32(uint32(ai)>>17)&508 + 12
	goto e
ag:
	base.MemoryFill(m, b+16, int32(0), ak)
	goto ah
N:
	m.StepsLeft = c - 1
	a9 = Fn3098(m, b, d)
	a = m.M
	c = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = b
		i = d
		j = A
		k = H
		l = p
		n = 4
		goto a
	}
	I = a9
	goto O
P:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bc&128 == 0 {
		T = I
		U = A
		V = H
		W = p
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(I+19))) = uint8(A)
	goto Q
R:
	m.StepsLeft = c
	return b
S:
	m.StepsLeft = c - 1
	Fn2455(m, b)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = b
		i = r
		j = s
		k = t
		l = u
		n = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bi = *(*int32)(unsafe.Add(a, _consts[17]))
	X = bi
	goto X
Y:
	m.StepsLeft = c - 1
	Fn2345(m, X, 16828870, 0)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		h = X
		i = an
		j = ao
		k = ap
		l = aq
		n = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3368(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, be, bf, bg, bh, bi, ay, bj, bk, d, az, bl, bm, bn, bo, bp int32
	var bq, br, c, bs, k, bt, bu, bv, bw, l, bx, aA, by, aB, bz, bA int32
	var w, bB, aC, aD, aE, bC, aF, h, n, bD, Q, o, bE, aG, bF, aH int32
	var bG, bH, p, aI, aJ, q, R, bI, bJ, bK, x, bL, aK, aL, aM, bM int32
	var aN, S, bN, bO, y, bP, bQ, bR, T, z, bS, U, bT, bU, bV, bW int32
	var bX, aO, bY, bZ, aP, aQ, b0, b1, b2, b3, b4, b5, b6, aR, b7, b8 int32
	var V, aS, W, X, b9, aT, ca, cb, cc, cd, ce, cf, cg, ch, aU, ci int32
	var cj, ck, cl, cm, cn, A, co, cp, cq, aV, Y, cr, cs, B, ct, cu int32
	var cv, C, Z, cw, aa, cx, cy, cz, cA, cB, ab, cC, cD, cE, i, aW int32
	var aX, cF, cG, cH, cI, cJ, cK, cL, D, cM, cN, cO, E, r, cP, aY int32
	var cQ, cR, s, cS, F, cT, cU, cV, G, cW, cX, aZ, cY, ac, cZ, c0 int32
	var c1, ad, ae, af, ag, c2, c3, c4, c5, c6, c7, ah, c8, c9, da, db int32
	var dc, t, H, dd, de, df, a0, ai, dg, dh, I, di, dj, dk, aj, J int32
	var dl, ak, dm, dn, do, dp, dq, a1, dr, ds, a2, a3, dt, du, dv, dw int32
	var dx, dy, dz, a4, dA, dB, al, a5, am, an, dC, a6, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, a7, dL, dM, dN, dO, dP, dQ, K, dR, dS, dT, ao int32
	var a8, dU, ap, dV, dW, dX, dY, dZ, aq, d0, d1, d2, j, a9, ba, d3 int32
	var d4, d5, d6, d7, d8, d9, L, ea, eb, ec, N, u, ed, bb, ee, ef int32
	var v, eg, O, eh, ei, ej, P, ek, el, bc, em, ar, en, eo, ep, as int32
	var at, au, av, eq, er, es, et, eu, ev, aw, ew, ex, ey, ez, eA, e int32
	var f, g, eB, eC, eD, eE, eF, eG, bd, eH, eI, eJ int32
	_, _ = cX, el
	ax = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	d = l0
	az = ax
j:
	bl = m.G1
	if bl == 2 {
		goto k
	}
	c = ax
l:
	bs = m.G1
	if bs != 0 {
		goto m
	}
	k = base.B2i32(d == 0)
n:
	bt = m.G1
	if bt == 0 {
		goto o
	}
	l = k
p:
	bx = m.G1
	if l != 0 {
		goto q
	}
	aA = 1
r:
	if aA != 0 {
		goto s
	}
	aE = l
t:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	h = d
	n = aE
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	o = n
x:
	bE = m.G1
	if o != 0 {
		goto y
	}
	aG = 1
z:
	if aG != 0 {
		goto A
	}
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	q = h
	R = o
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(c == 2) != 0 {
		goto E
	}
	x = R
F:
	bL = m.G1
	aK = 0
	if base.B2i32(bL == aK)&base.B2i32(x < aK) != 0 {
		ao = q
		a8 = x
		goto G
	}
	aL = q
	aM = x
H:
	bM = m.G1
	if bM == 0 {
		goto I
	}
	aN = aL
	S = aM
J:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	y = aN
L:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(c == 3) != 0 {
		goto M
	}
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	T = y
	z = S
P:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(c == 4) != 0 {
		goto Q
	}
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	A = T
T:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 5) != 0 {
		goto U
	}
V:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	aV = A
	Y = z
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	B = aV
Z:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(c == 6) != 0 {
		goto aa
	}
ab:
	cv = m.G1
	if cv == 0 {
		goto ac
	}
	C = B
	Z = Y
ad:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(c == 7) != 0 {
		goto ae
	}
af:
	dc = m.G1
	if dc == 0 {
		goto ag
	}
	t = C
	H = Z
d:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
ai:
	df = m.G1
	if df == 0 {
		goto aj
	}
	a0 = t
	ai = H
ak:
	dg = m.G1
	if dg == 0 {
		goto al
	}
	I = a0
am:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
ao:
	dk = m.G1
	if dk == 0 {
		goto ap
	}
	aj = I
	J = ai
aq:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	dP = m.G1
	if dP == 0 {
		goto at
	}
	K = aj
au:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
aw:
	dT = m.G1
	if dT == 0 {
		goto ax
	}
	ao = K
	a8 = J
G:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(c == 12) != 0 {
		goto ay
	}
az:
	eA = m.G1
	if eA == 0 {
		goto aA
	}
	m.StepsLeft = b
	return
i:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	bk = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = bj
	az = bk
	goto j
a:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = g
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = e
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = f
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	m.StepsLeft = b
	return
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	c = br
	goto l
m:
	k = az
	goto n
o:
	if k != 0 {
		aN = d
		S = k
		goto J
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bu < 0 {
		T = d
		z = k
		goto P
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	if bv&1 == 0 {
		aV = d
		Y = k
		goto X
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d+40)))
	l = base.B2i32(bw == 0)
	goto p
q:
	aA = bx
	goto r
s:
	by = m.G1
	aB = 0
	if base.B2i32(by == aB)|base.B2i32(c == aB) != 0 {
		goto aB
	}
	w = l
aC:
	bB = m.G1
	if bB == 0 {
		goto aD
	}
	aD = w
aE:
	aE = aD
	goto t
aB:
	m.StepsLeft = b - 1
	bz = Fn3369(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		e = d
		f = l
		g = 0
		goto a
	}
	w = bz
	goto aC
aD:
	aC = base.B2i32(w < 0)
	if w < 0 {
		C = d
		Z = aC
		goto ad
	}
	aD = aC
	goto aE
u:
	aF = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	h = aF
	n = base.B2i32(aF == 0)
	goto v
w:
	if n != 0 {
		aL = h
		aM = n
		goto H
	}
	if h&3 != 0 {
		t = h
		H = n
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&2048 != 0 {
		t = h
		H = Q
		goto d
	}
	o = base.B2i32(Q&16415 != 16389)
	goto x
y:
	aG = bE
	goto z
A:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(c == 1) != 0 {
		goto aF
	}
aG:
	goto B
aF:
	m.StepsLeft = b - 1
	Fn5918(m, h)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bG = m.G1
	if bG == aH {
		e = h
		f = o
		g = aH
		goto a
	}
	goto aG
C:
	p = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if p == 0 {
		a0 = p
		ai = o
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p+8)))
	aJ = base.B2i32(aI < 0)
	if aI < 0 {
		aj = p
		J = aJ
		goto aq
	}
	q = p
	R = aJ
	goto D
E:
	m.StepsLeft = b - 1
	bJ = Fn3369(m, q)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		e = q
		f = R
		g = 2
		goto a
	}
	x = bJ
	goto F
I:
	m.StepsLeft = b
	return
K:
	bO = *(*int32)(unsafe.Add(a, _consts[51]))
	y = bO
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, y, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		e = y
		f = S
		g = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	U = 0
	bT = m.G1
	if bT == 2 {
		goto aH
	}
	aP = U
	aQ = U
aI:
	b0 = m.G1
	if b0 == 2 {
		goto aJ
	}
	aR = U
aK:
	b7 = m.G1
	if b7 == 0 {
		goto aL
	}
	W = aP
	X = aQ
aM:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(aR == aT) != 0 {
		goto aN
	}
aO:
	cb = m.G1
	if cb == 0 {
		goto aP
	}
e:
	cl = m.G1
	if cl == 1 {
		e = T
		f = z
		g = 4
		goto a
	}
	goto R
aH:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aO)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = bZ
	aQ = bY
	goto aI
aQ:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = X
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = W
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 8
	goto e
aJ:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aR = b6
	goto aK
aL:
	b8 = m.G0
	V = b8 - 16
	m.G0 = V
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	W = aS
	X = V
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn6440(m, W)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto aQ
	}
	goto aO
aP:
	m.G0 = X + 16
	goto e
S:
	cn = *(*int32)(unsafe.Add(a, _consts[51]))
	A = cn
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, A, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		e = A
		f = z
		g = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cs = *(*int32)(unsafe.Add(a, _consts[51]))
	B = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16847198, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		e = B
		f = Y
		g = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	aa = 0
	cx = m.G1
	if cx == 2 {
		goto aR
	}
	i = C
	aW = aa
	aX = aa
aS:
	cF = m.G1
	if cF == 2 {
		goto aT
	}
	D = aa
aU:
	cM = m.G1
	if cM == 0 {
		goto aV
	}
	E = aW
	r = aX
aW:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(D == aY) != 0 {
		goto aX
	}
	s = E
aY:
	cS = m.G1
	if cS != 0 {
		goto aZ
	}
	F = base.B2i32(r != 64)
a0:
	cT = m.G1
	if cT == 0 {
		goto a1
	}
	G = i
a2:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(D == 1) != 0 {
		goto a3
	}
a4:
	ac = G
f:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(D == 2) != 0 {
		goto a5
	}
a6:
	c1 = m.G1
	if c1 == 0 {
		goto a7
	}
a8:
	db = m.G1
	if db == 1 {
		e = C
		f = Z
		g = 7
		goto a
	}
	goto af
aR:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	i = cC
	aW = cE
	aX = cD
	goto aS
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ag
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 12
	goto a8
aT:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	D = cL
	goto aU
aV:
	cN = *(*int32)(unsafe.Add(a, _consts[44]))
	cO = *(*int32)(unsafe.Add(a, uint32(i+24)))
	E = cO
	r = cN
	goto aW
aX:
	m.StepsLeft = b - 1
	cQ = Fn2451(m, 16852249, r, E)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ad = i
		ae = E
		af = r
		ag = 0
		goto b
	}
	s = cQ
	goto aY
aZ:
	F = r
	goto a0
a1:
	if F != 0 {
		ac = i
		goto f
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cU&131072 == 0 {
		ac = i
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, _consts[52]))
	G = cV
	goto a2
a3:
	m.StepsLeft = b - 1
	cX = Fn6853(m, s, G, 27)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cY = m.G1
	if cY == aZ {
		ad = G
		ae = s
		af = F
		ag = aZ
		goto b
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2474(m, s)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		ad = ac
		ae = s
		af = F
		ag = 2
		goto b
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = b - 1
	Fn2455(m, t)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		e = t
		f = H
		g = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	dh = *(*int32)(unsafe.Add(a, _consts[51]))
	I = dh
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		e = I
		f = ai
		g = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	ak = 0
	dm = m.G1
	if dm == 2 {
		goto a9
	}
	a2 = ak
	a3 = ak
ba:
	dt = m.G1
	if dt == 2 {
		goto bb
	}
	a4 = ak
bc:
	dA = m.G1
	if dA == 0 {
		goto bd
	}
	am = a2
	an = a3
be:
	dC = m.G1
	a6 = 0
	if base.B2i32(dC == a6)|base.B2i32(a4 == a6) != 0 {
		goto bf
	}
bg:
	dE = m.G1
	if dE == 0 {
		goto bh
	}
g:
	dO = m.G1
	if dO == 1 {
		e = aj
		f = J
		g = 10
		goto a
	}
	goto as
a9:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 8
	dq = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(a1)))
	ds = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = ds
	a3 = dr
	goto ba
bi:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = an
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = am
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 8
	goto g
bb:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a4 = dz
	goto bc
bd:
	dB = m.G0
	al = dB - 16
	m.G0 = al
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a5
	am = a5
	an = al
	goto be
bf:
	m.StepsLeft = b - 1
	Fn6440(m, am)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto bi
	}
	goto bg
bh:
	m.G0 = an + 16
	goto g
at:
	dQ = *(*int32)(unsafe.Add(a, _consts[51]))
	K = dQ
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, K, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		e = K
		f = J
		g = 11
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	ap = 0
	dV = m.G1
	if dV == 2 {
		goto bj
	}
	j = ao
	a9 = ap
	ba = ap
bk:
	d3 = m.G1
	if d3 == 2 {
		goto bl
	}
	L = ap
bm:
	ea = m.G1
	if ea == 0 {
		goto bn
	}
	N = a9
	u = ba
bo:
	ed = m.G1
	bb = 0
	if base.B2i32(ed == bb)|base.B2i32(L == bb) != 0 {
		goto bp
	}
	v = N
bq:
	eg = m.G1
	if eg != 0 {
		goto br
	}
	O = base.B2i32(u != 64)
bs:
	eh = m.G1
	if eh == 0 {
		goto bt
	}
	P = j
bu:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(L == 1) != 0 {
		goto bv
	}
bw:
	ar = P
h:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(L == 2) != 0 {
		goto bx
	}
by:
	ep = m.G1
	if ep == 0 {
		goto bz
	}
bA:
	ez = m.G1
	if ez == 1 {
		e = ao
		f = a8
		g = 12
		goto a
	}
	goto az
bj:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	j = d0
	a9 = d2
	ba = d1
	goto bk
c:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = av
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 12
	goto bA
bl:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	L = d9
	goto bm
bn:
	eb = *(*int32)(unsafe.Add(a, _consts[44]))
	ec = *(*int32)(unsafe.Add(a, uint32(j+24)))
	N = ec
	u = eb
	goto bo
bp:
	m.StepsLeft = b - 1
	ee = Fn2451(m, 16852249, u, N)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		as = j
		at = N
		au = u
		av = 0
		goto c
	}
	v = ee
	goto bq
br:
	O = u
	goto bs
bt:
	if O != 0 {
		ar = j
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ei&131072 == 0 {
		ar = j
		goto h
	}
	ej = *(*int32)(unsafe.Add(a, _consts[52]))
	P = ej
	goto bu
bv:
	m.StepsLeft = b - 1
	el = Fn6853(m, v, P, 27)
	a = m.M
	b = m.StepsLeft
	bc = 1
	em = m.G1
	if em == bc {
		as = P
		at = v
		au = O
		av = bc
		goto c
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn2474(m, v)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		as = ar
		at = v
		au = O
		av = 2
		goto c
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b0, b1, b2, b3, b4, d, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, N, O, u, aY, P, ae, aZ, a0, Q, a1, R, cg, ch, ci int32
	var cj, ck, cl, cm, f, cn, co, a2, a3, cp, a4, cq, S, v, B, af int32
	var cr, a5, w, cs, ct, cu, cv, cw, C, cx, cy, cz, cA, cB, a6, a7 int32
	var a8, ag, T, cC, cD, cE, cF, cG, cH, cI, U, cJ, cK, a9, cL, cM int32
	var D, V, W, cN, ba, cO, bb, cP, cQ, ah, cR, X, cS, bc, Y, cT int32
	var cU, bd, cV, E, cW, be, bf, ai, aj, cX, cY, cZ, bg, c0, bh, c1 int32
	var ak, al, am, an, c2, c3, c4, c5, c6, c7, F, c8, c9, da, bi, db int32
	var c, dc, dd, bj, de, ao, df, ap, dg, h, bk, bl, Z, dh, di, bm int32
	var q, aq, dj, bn, dk, dl, G, dm, bo, dn, do, dp, ar, dq, H, dr int32
	var ds, bp, as, bq, dt, du, I, dv, aa, dw, dx, dy, dz, dA, r, dB int32
	var dC, dD, dE, dF, dG, dH, dI, at, au, av, aw, ax, br, bs, bt, dJ int32
	var dK, dL, dM, dN, dO, dP, bu, dQ, dR, ay, az, dS, dT, bv, ab, aA int32
	var aB, aC, dU, bw, dV, dW, bx, dX, dY, dZ, d0, d1, d2, d3, s, d4 int32
	var d5, d6, by, d7, aD, d8, x, J, K, d9, ea, eb, ec, ed, aE, ee int32
	var ef, ac, bz, aF, eg, eh, bA, ei, aG, ej, L, ek, el, em, en, eo int32
	var y, ep, eq, er, es, et, eu, t, ad, bB, bC, aH, aI, ev, ew, ex int32
	var ey, ez, eA, eB, aJ, eC, bD, bE, aK, z, eD, bF, eE, eF, i, eG int32
	var aL, bG, eH, bH, aM, aN, aO, eI, bI, eJ, bJ, eK, eL, bK, bL, aP int32
	var aQ, aR, aS, eM, bM, eN, eO, eP, bN, bO, bP, bQ, bR, eQ, eR, eS int32
	var eT, eU, eV, A, eW, eX, eY, bS, eZ, bT, e0, bU, bV, bW, e1, bX int32
	var aT, bY, aU, aV, aW, e2, e3, e4, aX, e5, bZ, e6, e7, e8, j, k int32
	var l, n, o, p, e9, fa, fb, fc, fd, fe, e, ff, fg, fh int32
	g = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	N = l0
	O = l1
	u = l2
	aY = g
	P = g
	ae = g
	aZ = g
	a0 = g
	Q = g
	a1 = g
	R = g
j:
	cg = m.G1
	if cg == 2 {
		goto k
	}
	f = g
l:
	cn = m.G1
	if cn == 0 {
		goto m
	}
	S = aY
	v = aZ
	B = a0
	af = a1
n:
	cr = m.G1
	a5 = 0
	if base.B2i32(cr == a5)|base.B2i32(f == a5) != 0 {
		goto o
	}
	c = ae
p:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	ao = S
r:
	df = m.G1
	if df != 0 {
		goto s
	}
	ap = base.B2i32(ao == 0)
t:
	dg = m.G1
	if dg == 0 {
		goto u
	}
	h = R
v:
	bk = ap
	bl = P
	Z = Q
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = m.G1
	if dh == 0 {
		goto x
	}
	q = bk
	aq = bl
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	G = aq
A:
	dm = m.G1
	if G != 0 {
		goto B
	}
	bo = 1
C:
	if bo != 0 {
		goto D
	}
	H = G
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	I = Z
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	aD = q
I:
	d8 = m.G1
	if d8 == 0 {
		ac = aD
		bz = H
		aF = I
		goto J
	}
	x = aD
	J = H
	K = I
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aE = x
O:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto P
	}
Q:
	ac = aE
	bz = J
	aF = K
J:
	eg = m.G1
	if eg == 0 {
		goto R
	}
	aG = bz
S:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
	bT = ac
U:
	e0 = m.G1
	if e0 == 0 {
		goto V
	}
	aU = bT
	aV = aG
	aW = aF
W:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
	aX = aU
Y:
	e5 = m.G1
	if aX != 0 {
		goto Z
	}
	bZ = 1
aa:
	if bZ == 0 {
		bk = aX
		bl = aV
		Z = aW
		goto w
	}
ab:
	e6 = m.G1
	if e6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 44
	b4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = b5
	O = cf
	u = b6
	aY = b7
	P = b8
	ae = ca
	aZ = b9
	a0 = cb
	Q = cc
	a1 = cd
	R = ce
	goto j
a:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = p
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = o
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 44
	m.StepsLeft = b
	return 0
k:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	f = cm
	goto l
m:
	co = m.G0
	a2 = co - 16
	m.G0 = a2
	a3 = u + 20
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = cp + 12
	cq = *(*int32)(unsafe.Add(a, uint32(a4)))
	S = a4
	v = a3
	B = a2
	af = cq
	goto n
o:
	w = 0
	cs = m.G1
	if cs == 2 {
		goto ad
	}
	a6 = w
	a7 = w
	a8 = w
	ag = w
	T = w
ae:
	cC = m.G1
	if cC == 2 {
		goto af
	}
	U = w
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	D = a6
	V = a7
	W = a8
ai:
	cN = m.G1
	if V != 0 {
		goto aj
	}
	ba = 1
ak:
	if ba != 0 {
		goto al
	}
	X = D
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	Y = V
ao:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(U == 1) != 0 {
		goto ap
	}
	E = X
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	ai = Y
	aj = T
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(U == 2) != 0 {
		goto at
	}
	bg = ag
au:
	c0 = m.G1
	if c0 == 0 {
		goto av
	}
aw:
	bh = E
ax:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	db = m.G1
	if db == 1 {
		j = S
		k = P
		l = ae
		n = Q
		o = R
		p = 0
		goto a
	}
	c = bi
	goto p
ad:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 20
	cw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+16))
	a6 = cx
	a7 = cy
	a8 = cz
	ag = cB
	T = cA
	goto ae
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = an
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ak
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ag
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	bi = 0
	goto c
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ag
ah:
	cK = m.G0
	a9 = cK - 16
	m.G0 = a9
	cL = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	cM = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cL
	V = base.B2i32(cM == 0)
	W = a9
	goto ai
aj:
	ba = cN
	goto ak
al:
	cO = m.G1
	bb = 0
	if base.B2i32(cO == bb)|base.B2i32(U == bb) != 0 {
		goto az
	}
	ah = D
aA:
	cR = m.G1
	if cR == 0 {
		bh = ah
		goto ax
	}
	X = ah
	goto am
az:
	m.StepsLeft = b - 1
	cP = Fn2815(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		ak = D
		al = V
		am = T
		an = 0
		goto b
	}
	ah = cP
	goto aA
an:
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bc
	Y = bc
	goto ao
ap:
	m.StepsLeft = b - 1
	cU = Fn2814(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cV = m.G1
	if cV == bd {
		ak = X
		al = Y
		am = T
		an = bd
		goto b
	}
	E = cU
	goto aq
ar:
	be = E + 20
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = E + 12
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	ai = be
	aj = bf
	goto as
at:
	m.StepsLeft = b - 1
	cY = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ak = E
		al = ai
		am = aj
		an = 2
		goto b
	}
	bg = cY
	goto au
av:
	*(*int32)(unsafe.Add(a, uint32(aj))) = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg
	goto aw
ay:
	m.G0 = W + 16
	bi = bh
	goto c
q:
	m.StepsLeft = b - 1
	dd = Fn3446(m, u)
	a = m.M
	b = m.StepsLeft
	bj = 1
	de = m.G1
	if de == bj {
		j = S
		k = P
		l = c
		n = Q
		o = R
		p = bj
		goto a
	}
	ao = dd
	goto r
s:
	ap = ao
	goto t
u:
	if ap != 0 {
		goto ab
	}
	h = c + 12
	goto v
x:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	bm = *(*int32)(unsafe.Add(a, uint32(di+4)))
	q = bm
	aq = base.B2i32(bm == 0)
	goto y
z:
	if aq != 0 {
		goto d
	}
	if q&3 != 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q)))
	dk = base.B2i32(bn&31 == 11)
	if bn&31 == 11 {
		x = q
		J = dk
		K = Z
		goto K
	}
d:
	dl = *(*int32)(unsafe.Add(a, _consts[53]))
	G = dl
	goto A
B:
	bo = dm
	goto C
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 2) != 0 {
		goto aB
	}
	ar = G
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
aE:
	H = ar
	goto E
aB:
	m.StepsLeft = b - 1
	do = Fn6292(m, 16803409, 9)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = q
		k = G
		l = c
		n = Z
		o = h
		p = 2
		goto a
	}
	ar = do
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[53])) = ar
	goto aE
F:
	ds = m.G0
	bp = 16
	as = ds - bp
	m.G0 = as
	bq = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	dt = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	du = Fn6940(m, dt)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bp
	I = base.B2i32(du != 0)
	goto G
H:
	aa = 0
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	at = q
	au = H
	av = N
	aw = O
	ax = I
	br = aa
	bs = aa
	bt = aa
aG:
	dJ = m.G1
	if dJ == 2 {
		goto aH
	}
	bu = aa
aI:
	dQ = m.G1
	if dQ == 0 {
		goto aJ
	}
	ab = ax
	aA = br
	aB = bs
	aC = bt
aK:
	dU = m.G1
	bw = 0
	if base.B2i32(dU == bw)|base.B2i32(bu == bw) != 0 {
		goto aL
	}
	bx = ab
aM:
	dX = m.G1
	if dX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d7 = m.G1
	if d7 == 1 {
		j = q
		k = H
		l = c
		n = I
		o = h
		p = 3
		goto a
	}
	aD = by
	goto I
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 32
	dA = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(r)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(r)+28))
	at = dB
	au = dC
	av = dD
	aw = dE
	ax = dF
	br = dI
	bs = dG
	bt = dH
	goto aG
aO:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = at
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aB
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = aA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 32
	by = 0
	goto e
aH:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bu = dP
	goto aI
aJ:
	dR = m.G0
	ay = dR - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	dS = *(*int32)(unsafe.Add(a, uint32(az+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+12)))
	if ax != 0 {
		goto aP
	}
	bv = 0
aQ:
	ab = bv
	aA = dT
	aB = ay
	aC = az
	goto aK
aP:
	bv = 3
	goto aQ
aL:
	m.StepsLeft = b - 1
	dV = Fn7121(m, aC, at, au, av, aw, ab, aA)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aO
	}
	bx = dV
	goto aM
aN:
	m.G0 = aB + 16
	by = bx
	goto e
L:
	m.StepsLeft = b - 1
	Fn3608(m, N, O, B, x)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 4
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	ec = Fn3616(m, B, x)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = x
		k = J
		l = c
		n = K
		o = h
		p = 5
		goto a
	}
	aE = ec
	goto O
P:
	m.StepsLeft = b - 1
	Fn3449(m, u)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		j = aE
		k = J
		l = c
		n = K
		o = h
		p = 6
		goto a
	}
	goto Q
R:
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = eh + 41
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(bA))) = uint8(ei)
	aG = bA
	goto S
T:
	L = 0
	ek = m.G1
	if ek == 2 {
		goto aR
	}
	t = c
	ad = ac
	bB = L
	bC = L
	aH = L
	aI = L
aS:
	ev = m.G1
	if ev == 2 {
		goto aT
	}
	aJ = L
aU:
	eC = m.G1
	if eC == 0 {
		goto aV
	}
	aK = bB
	z = bC
aW:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(aJ == bF) != 0 {
		goto aX
	}
	i = ad
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	aM = aK
	aN = aH
	aO = aI
a0:
	eI = m.G1
	if eI == 0 {
		goto a1
	}
	aP = i
	aQ = aM
	aR = aN
	aS = aO
a2:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(aJ == 1) != 0 {
		goto a3
	}
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
f:
	eP = m.G1
	if eP == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eZ = m.G1
	if eZ == 1 {
		j = ac
		k = aG
		l = c
		n = aF
		o = h
		p = 7
		goto a
	}
	bT = bS
	goto U
aR:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	er = *(*int32)(unsafe.Add(a, uint32(y)+12))
	es = *(*int32)(unsafe.Add(a, uint32(y)+16))
	et = *(*int32)(unsafe.Add(a, uint32(y)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+4))
	t = ep
	ad = eu
	bB = eq
	bC = er
	aH = es
	aI = et
	goto aS
h:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bR
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = t
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bN
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bQ
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 24
	bS = 0
	goto g
aT:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aJ = eB
	goto aU
aV:
	bD = m.G0
	bE = bD - 16
	m.G0 = bE
	aK = bD
	z = bE
	goto aW
aX:
	m.StepsLeft = b - 1
	eE = Fn4447(m, ad, 7, 16780924, 3361)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bN = ad
		bO = aK
		bP = aH
		bQ = aI
		bR = 0
		goto h
	}
	i = eE
	goto aY
aZ:
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = aL & 8192
	if bG != 0 {
		goto a7
	}
	eH = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bH = eH
a8:
	aM = base.B2i32(bH <= 0)
	aN = aL
	aO = bG
	goto a0
a7:
	bH = int32(uint32(aL)>>15) & 127
	goto a8
a1:
	if aM != 0 {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t)))
	if bI&8192 != 0 {
		goto a9
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(t+12)))
	bJ = eJ
ba:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	if aO != 0 {
		goto bb
	}
	eK = *(*int32)(unsafe.Add(a, uint32(i+20)))
	eL = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bK = eK
	bL = eL
bc:
	aP = base.B2i32(t == i)
	aQ = bJ
	aR = bL
	aS = bK
	goto a2
a9:
	bJ = int32(uint32(bI)>>15) & 127
	goto ba
bb:
	bK = i + 12
	bL = int32(uint32(aN)>>15) & 127
	goto bc
a3:
	m.StepsLeft = b - 1
	Fn1480(m, t, aQ, 0, aS, aR, aP)
	a = m.M
	b = m.StepsLeft
	bM = 1
	eN = m.G1
	if eN == bM {
		bN = aP
		bO = aQ
		bP = aR
		bQ = aS
		bR = bM
		goto h
	}
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	goto f
a6:
	m.G0 = z + 16
	bS = t
	goto g
V:
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	bV = bU + 12
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if bW&8192 != 0 {
		goto bd
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	bX = e1
be:
	aT = bX + af
	*(*int32)(unsafe.Add(a, uint32(bV))) = aT
	bY = bU + 8
	*(*int32)(unsafe.Add(a, uint32(bY))) = aT
	aU = aT
	aV = bY
	aW = bV
	goto W
bd:
	bX = int32(uint32(bW)>>15) & 127
	goto be
X:
	m.StepsLeft = b - 1
	e3 = Fn3446(m, u)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		j = aU
		k = aV
		l = c
		n = aW
		o = h
		p = 8
		goto a
	}
	aX = e3
	goto Y
Z:
	bZ = e5
	goto aa
ac:
	e7 = *(*int32)(unsafe.Add(a, uint32(v)))
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7+40))) = uint8(e8)
	m.G0 = B + 16
	m.StepsLeft = b
	return c
}
func Fn3646(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, k, aw, ax, ay, az, aA, aB, aC, aD, aE, bw, bx, by, bz, bA int32
	var bB, bC, i, bD, aF, bE, V, W, bF, bG, aG, bH, B, aH, aI, aJ int32
	var aK, aL, u, C, X, g, D, E, F, G, H, bI, aM, bJ, bK, j int32
	var bL, v, bM, I, bN, aN, aO, aP, l, bO, w, n, Y, Z, aa, aQ int32
	var aR, aS, bP, bQ, J, K, bR, ab, aT, bS, bT, bU, bV, bW, L, bX int32
	var bY, bZ, b0, h, o, N, ac, b1, b2, b3, b4, b5, b6, b7, p, b8 int32
	var aU, ad, aV, b9, ca, aW, cb, aX, aY, ae, af, cc, aZ, cd, ce, ag int32
	var O, cf, cg, a0, ch, a1, ci, cj, a2, a3, ah, ck, a4, ai, cl, cm int32
	var P, cn, co, cp, aj, ak, cq, cr, cs, ct, al, cu, cv, cw, x, y int32
	var z, cx, cy, cz, cA, cB, cC, Q, cD, cE, cF, am, a5, cG, e, cH int32
	var R, cI, a6, cJ, S, cK, cL, cM, an, ao, cN, cO, cP, a7, A, T int32
	var ap, cQ, a8, a9, aq, cR, ar, cS, cT, cU, cV, cW, ba, cX, cY, bb int32
	var bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, c7, as, be, at, au, c8 int32
	var bf, c9, da, db, dc, dd, de, df, dg, bg, dh, di, dj, dk, dl, dm int32
	var av, dn, do, dp, U, dq, q, r, s, t, dr, ds, dt, du, dv, dw int32
	var f, dx, dy, dz int32
	c = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	k = l0
	aw = c
	ax = c
	ay = c
	az = c
	aA = c
	aB = c
	aC = c
	aD = c
	aE = c
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	i = c
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	V = aw
	W = aD
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	aH = k
	aI = V
	aJ = ay
	aK = az
	aL = aA
	u = aB
	C = aC
	X = aE
o:
	g = aH
	D = aI
	E = ax
	F = aJ
	G = aK
	H = aL
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	aM = 0
	if base.B2i32(bI == aM)|base.B2i32(i == aM) != 0 {
		goto p
	}
	j = D
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	J = j
	K = E
s:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	e = J
u:
	cH = m.G1
	if cH != 0 {
		goto v
	}
	R = base.B2i32(e&-3 == 0)
w:
	cI = m.G1
	if cI == 0 {
		goto x
	}
	S = g
y:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
A:
	cM = m.G1
	if cM == 0 {
		goto B
	}
	an = S
	ao = R
C:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	a7 = e
E:
	A = an
	T = ao
	ap = a7
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aq = ap
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dl = m.G1
	if dl == 0 {
		goto K
	}
	av = A
L:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	U = F
c:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 40
	bl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bm
	aw = bv
	ax = bn
	ay = bo
	az = bp
	aA = bq
	aB = br
	aC = bs
	aD = bt
	aE = bu
	goto i
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = t
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = X
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 40
	m.StepsLeft = b
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	i = bC
	goto k
l:
	aF = k + 12
	bE = *(*int32)(unsafe.Add(a, uint32(aF)))
	V = bE
	W = aF
	goto m
n:
	if V != 0 {
		bG = *(*int32)(unsafe.Add(a, uint32(k+4)))
		aG = k + 8
		bH = *(*int32)(unsafe.Add(a, uint32(aG)))
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		aH = B
		aI = aG
		aJ = 0
		aK = bG
		aL = bH
		u = B + 36
		C = B + 40
		X = B + 32
		goto o
	}
	U = 0
	goto c
p:
	m.StepsLeft = b - 1
	bJ = Fn3632(m, g, G, H)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		q = g
		r = D
		s = E
		t = 0
		goto a
	}
	j = bJ
	goto q
r:
	if !(0 <= j) {
		bP = *(*int32)(unsafe.Add(a, uint32(g)))
		bQ = *(*int32)(unsafe.Add(a, _consts[44]))
		J = bQ
		K = bP
		goto s
	}
	v = j + F
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if bM == 0 {
		l = v
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	if I == 0 {
		l = v
		goto f
	}
	if uint32(v) < uint32(I) {
		goto Q
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	aO = v - I
	aP = aN
R:
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	l = aO
f:
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == bO {
		U = l
		goto c
	}
	w = j
	n = G
	Y = H
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = n + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa <= w {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa - w
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	aS = aR + w
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	D = aS
	E = aR
	F = l
	G = n
	H = Y
	goto e
Q:
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bN + j
	aO = v
	aP = I - j
	goto R
T:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 0
	aQ = Y - 1
	if aQ != 0 {
		w = w - aa
		n = n + 8
		Y = aQ
		goto S
	}
	U = l
	goto c
t:
	ab = 0
	aT = 2
	bS = m.G1
	if bS == aT {
		goto U
	}
	h = J
	o = K
	N = 5
	ac = aT
V:
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	p = ab
X:
	b8 = m.G1
	if b8 == 0 {
		goto Y
	}
	ad = ab
	aV = ab
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	aW = ad
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	ae = h
	af = o
ad:
	cc = m.G1
	aZ = 0
	if base.B2i32(cc == aZ)|base.B2i32(p == aZ) != 0 {
		goto ae
	}
af:
	ce = m.G1
	if ce == 0 {
		goto ag
	}
	ag = ae
	O = af
ah:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(p == 1) != 0 {
		goto ai
	}
	a1 = O
aj:
	ci = m.G1
	if ci == 0 {
		goto ak
	}
	a2 = ag
al:
	a3 = a2
	ah = a1
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	a4 = a3
	ai = ah
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	P = a4
aq:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 2) != 0 {
		goto ar
	}
as:
	cp = m.G1
	if cp == 0 {
		goto at
	}
	aj = P
	ak = ai
au:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(p == 3) != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	al = aj
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(p == 4) != 0 {
		goto az
	}
aA:
	cw = m.G1
	if cw == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a5 = 1
	cG = m.G1
	if cG == a5 {
		q = g
		r = J
		s = K
		t = a5
		goto a
	}
	e = am
	goto u
U:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h = bX
	o = bY
	N = bZ
	ac = b0
	goto V
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ac
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	am = 0
	goto d
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	p = b7
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ad = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		a4 = h
		ai = o
		goto ao
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if ca < 0 {
		aj = h
		ak = o
		goto au
	}
	aW = base.B2i32(h == 6)
	goto ab
ac:
	if aW != 0 {
		ag = h
		O = o
		goto ah
	}
	aX = 2
	aY = base.B2i32(h != 27)
	if h != 27 {
		a3 = aY
		ah = aX
		goto am
	}
	ae = aY
	af = aX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		x = ae
		y = af
		z = 0
		goto b
	}
	goto af
ag:
	am = N
	goto d
ai:
	m.StepsLeft = b - 1
	cg = Fn3375(m, O, N, ac)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ch = m.G1
	if ch == a0 {
		x = ag
		y = O
		z = a0
		goto b
	}
	a1 = cg
	goto aj
ak:
	cj = 18818292
	*(*int32)(unsafe.Add(a, _consts[44])) = 6
	a2 = cj
	goto al
an:
	am = ah
	goto d
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[51]))
	P = cm
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		x = P
		y = ai
		z = 2
		goto b
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		x = aj
		y = ak
		z = 3
		goto b
	}
	goto aw
ax:
	ct = *(*int32)(unsafe.Add(a, _consts[51]))
	al = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2345(m, al, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		x = al
		y = ak
		z = 4
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	R = K
	goto w
x:
	if R == 0 {
		goto aC
	}
	if e != 0 {
		goto aD
	}
	cJ = *(*int32)(unsafe.Add(a, _consts[54]))
	S = cJ
	goto y
aC:
	a6 = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		an = g
		ao = a6
		goto C
	}
	A = g
	T = a6
	ap = e >> 1
	goto F
aD:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16949889, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = S
		r = e
		s = R
		t = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	cO = Fn4254(m, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		q = an
		r = e
		s = ao
		t = 3
		goto a
	}
	a7 = cO
	goto E
G:
	if ap == 0 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	a9 = base.B2i32(0 <= a8)
	if 0 <= a8 {
		g = A
		D = a9
		E = T
		goto e
	}
	aq = a9
	goto H
aE:
	m.StepsLeft = b
	return -1
I:
	ar = 0
	cS = m.G1
	if cS == 2 {
		goto aF
	}
	bb = ar
	bc = ar
aG:
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	bd = ar
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	at = bb
	au = bc
aK:
	c8 = m.G1
	bf = 0
	if base.B2i32(c8 == bf)|base.B2i32(bd == bf) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto aN
	}
g:
	dk = m.G1
	if dk == 1 {
		q = A
		r = aq
		s = T
		t = 4
		goto a
	}
	goto J
aF:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ba)))
	cY = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bb = cY
	bc = cX
	goto aG
aO:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = au
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	goto g
aH:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto aI
aJ:
	c7 = m.G0
	as = c7 - 16
	m.G0 = as
	be = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = be
	at = be
	au = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6440(m, at)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = au + 16
	goto g
K:
	dm = *(*int32)(unsafe.Add(a, _consts[51]))
	av = dm
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, av, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = av
		r = aq
		s = T
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return U
}
func Fn3749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if V == 17892528 {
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
	Fn2371(m, w, 17892528)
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
	Fn8210(m, aU-24)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	bV = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn8210(m, aS)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aT = bS
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[44])) = 28
	goto d
af:
	aV = 2
	goto ag
x:
	m.StepsLeft = b - 1
	Fn3670(m, c, s, 0, d, t, 2)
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
	b0 = Fn3686(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 2417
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
	ca = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(X)+8))
	g = b9
	H = ca
	aX = cc
	I = cb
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
	if Z == 17892528 {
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
	Fn2371(m, Y, 17892528)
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
	cu = Fn3674(m, aa)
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
	Fn2372(m, g, 16819401)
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
	cB = *(*int32)(unsafe.Add(a, _consts[56]))
	av = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16948975, 0)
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
	ax = 2418
	ay = G
	az = 2347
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
	bd = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	aB = bd
	aC = aA
	goto aR
aS:
	m.StepsLeft = b - 1
	db = Fn2501(m, aB, ax, ay, az, aj)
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
	Fn2372(m, C, 16819401)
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
	dt = *(*int32)(unsafe.Add(a, _consts[57]))
	ak = dt
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16949004, 0)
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
	dy = *(*int32)(unsafe.Add(a, _consts[56]))
	aJ = dy
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, aJ, 16948775, 0)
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
func Fn3796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var u, v, w, x, y, g, z, A, c, b, B, C, D, E, F, G int32
	var H, h, I, e, J, i, K, j, L, N, k, l, n, O, P, Q int32
	var R, S, o, T, U, V, p, q, W, X, Y, r, Z, s, aa, ab int32
	var ac, ad, ae, af, ag, t, ah, ai, aj int32
	var f, ak, al, am, an, ao, ap, aq, ar, as, at, au int64
	u = m.G1
	if u == 2 {
		goto b
	}
	c = l0
	b = l1
c:
	B = m.G1
	if B == 2 {
		goto d
	}
	h = 0
e:
	I = m.G1
	if I == 0 {
		goto f
	}
	j = l2
g:
	L = m.G1
	if L == 0 {
		goto h
	}
i:
	V = m.G1
	p = 0
	if base.B2i32(V == p)|base.B2i32(h == p) != 0 {
		goto j
	}
k:
	X = m.G1
	if X == 0 {
		goto l
	}
m:
	Y = m.G1
	if Y == 0 {
		goto n
	}
a:
	m.StepsLeft = d
	return
b:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 8
	y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(y)))
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = z
	b = A
	goto c
o:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 8
	m.StepsLeft = d
	return
d:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	h = H
	goto e
f:
	if l2 != 0 {
		goto p
	}
	base.MemoryFill(m, b, int32(0), int32(120))
q:
	J = 153
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = 8
	ak = *(*int64)(unsafe.Add(a, uint32(c+i)))
	*(*int64)(unsafe.Add(a, uint32(b+i))) = ak
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = K - 14
	goto g
p:
	base.MemoryCopy(m, b, l2, int32(120))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+24))) = f
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b+80))) = e
	*(*int64)(unsafe.Add(a, uint32(b+32))) = f
	*(*int32)(unsafe.Add(a, uint32(b+108))) = e
	*(*int64)(unsafe.Add(a, uint32(b+88))) = f
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e
	goto q
h:
	switch j {
	case 0:
		goto m
	default:
	case 12:
		goto r
	case 31:
		goto s
	case 36:
		goto t
	case 42:
		goto u
	case 70, 71:
		goto v
	case 79:
		goto w
	case 90:
		goto x
	case 106:
		goto y
	case 108:
		goto z
	case 115:
		goto A
	case 116:
		goto B
	case 122:
		goto C
	case 127:
		goto D
	}
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	m.StepsLeft = d
	return
C:
	U = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = U
	at = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = at
	m.StepsLeft = d
	return
A:
	o = 28
	T = *(*int32)(unsafe.Add(a, uint32(c+o)))
	*(*int32)(unsafe.Add(a, uint32(b+o))) = T
	m.StepsLeft = d
	return
B:
	S = *(*int32)(unsafe.Add(a, uint32(c+52)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = S
	m.StepsLeft = d
	return
z:
	R = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = R
	as = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = as
	m.StepsLeft = d
	return
y:
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = Q
	m.StepsLeft = d
	return
x:
	P = *(*int32)(unsafe.Add(a, uint32(c+36)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = P
	ar = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = ar
	m.StepsLeft = d
	return
w:
	ap = *(*int64)(unsafe.Add(a, uint32(c+48)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = aq
	m.StepsLeft = d
	return
v:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	m.StepsLeft = d
	return
u:
	O = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = O
	m.StepsLeft = d
	return
t:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = c
	l = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if l == 0 {
		goto a
	}
	n = 8
	ao = *(*int64)(unsafe.Add(a, uint32(l+n)))
	*(*int64)(unsafe.Add(a, uint32(b+n))) = ao
	m.StepsLeft = d
	return
s:
	k = 32
	am = *(*int64)(unsafe.Add(a, uint32(c+k)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = am
	an = *(*int64)(unsafe.Add(a, uint32(c+40)))
	*(*int64)(unsafe.Add(a, uint32(b+k))) = an
	m.StepsLeft = d
	return
r:
	N = *(*int32)(unsafe.Add(a, uint32(c+48)))
	*(*int32)(unsafe.Add(a, uint32(b+28))) = N
	al = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = al
	m.StepsLeft = d
	return
j:
	q = 0
	m.StepsLeft = d - 1
	Fn2365(m, 16864213, q)
	a = m.M
	d = m.StepsLeft
	W = m.G1
	if W == 1 {
		goto o
	}
	goto k
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = 28
	Z = *(*int32)(unsafe.Add(a, uint32(c+r)))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = Z
	au = *(*int64)(unsafe.Add(a, uint32(c+16)))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = au
	s = 24
	aa = *(*int32)(unsafe.Add(a, uint32(c+s)))
	*(*int32)(unsafe.Add(a, uint32(b+s))) = aa
	goto a
}
func Fn4197(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, ag, ah, ai, aj, t, ak, al, u, v, am, an, ao, ap, aq, ar int32
	var as, j, at, K, au, av, k, aw, ax, l, ay, L, az, aA, w, aB int32
	var h, aC, n, aD, aE, aF, aG, aH, o, aI, aJ, aK, N, O, P, aL int32
	var aM, aN, aO, aP, aQ, aR, x, aS, aT, y, Q, aU, p, q, z, aV int32
	var R, aW, aX, f, aY, A, aZ, a0, a1, S, a2, a3, T, U, V, a4 int32
	var a5, a6, a7, a8, a9, r, ba, bb, bc, W, bd, X, be, B, C, bf int32
	var bg, bh, bi, bj, bk, D, bl, bm, bn int32
	var bo, E, bp, b, e, Y, d, Z, g, aa, ab, i, ac, F, ad, ae float64
	var s, G, bq, H, I float64
	var J int64
	af = m.G1
	if af == 2 {
		goto f
	}
	u = l0
	v = l1
	E = float64(0)
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	j = 0
i:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(j == K) != 0 {
		goto j
	}
	b = E
k:
	av = m.G1
	if av != 0 {
		goto l
	}
	k = base.B2i32(base.F64_gt(base.F64_abs(b), float64(1)) == 0)
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	l = k
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(j == 1) != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	w = l
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	G = b
u:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	X = w
w:
	be = m.G1
	if be == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	bo = *(*float64)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ak
	v = al
	E = bo
	goto g
b:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(D))) = B
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = v
	*(*float64)(unsafe.Add(a, uint32(D)+8)) = I
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = c
	return 0
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	j = as
	goto i
j:
	m.StepsLeft = c - 1
	bp = Fn4470(m, v)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		B = u
		I = E
		C = 0
		goto b
	}
	b = bp
	goto k
l:
	k = u
	goto m
n:
	if k != 0 {
		w = k
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, _consts[58]))
	l = ax
	goto o
p:
	m.StepsLeft = c - 1
	Fn2345(m, l, 16831127, 0)
	a = m.M
	c = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		B = l
		I = b
		C = L
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	J = base.I64_reinterpret_f64(b)
	h = base.I32_wrap_i64(int64(uint64(J)>>32)) & 2147483647
	if 1072693248 <= uint32(h) {
		goto y
	}
	if uint32(h) <= 1071644671 {
		goto z
	}
	Y = float64(1)
	d = base.F64_mul(base.F64_sub(Y, base.F64_abs(b)), float64(0.5))
	Z = base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), Y))
	g = base.F64_sqrt(d)
	if 1072640819 <= uint32(h) {
		goto A
	}
	ab = float64(0.7853981633974483)
	i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & -4294967296)
	ac = base.F64_div(base.F64_sub(d, base.F64_mul(i, i)), base.F64_add(g, i))
	F = base.F64_add(base.F64_sub(base.F64_sub(ab, base.F64_add(i, i)), base.F64_sub(base.F64_mul(base.F64_add(g, g), Z), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(ac, ac)))), ab)
B:
	if J < 0 {
		goto C
	}
	ad = F
D:
	ae = ad
E:
	s = ae
c:
	G = s
	goto u
y:
	if base.I32_wrap_i64(J)|(h-1072693248) == 0 {
		s = base.F64_add(base.F64_mul(b, float64(1.5707963267948966)), float64(7.52316384526264e-37))
		goto c
	}
	s = base.F64_div(float64(0), base.F64_sub(b, b))
	goto c
z:
	if uint32(h+-1048576) < 1044381696 {
		ae = b
		goto E
	}
	e = base.F64_mul(b, b)
	s = base.F64_add(base.F64_mul(b, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), b)
	goto c
A:
	aa = base.F64_add(base.F64_mul(g, Z), g)
	F = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(aa, aa), float64(-6.123233995736766e-17)))
	goto B
C:
	ad = base.F64_neg(F)
	goto D
v:
	n = 0
	aD = m.G1
	if aD == 2 {
		goto F
	}
	H = G
	N = n
	O = n
	P = n
G:
	aL = m.G1
	if aL == 2 {
		goto H
	}
	x = n
I:
	aS = m.G1
	if aS == 0 {
		goto J
	}
	p = N
	q = O
	z = P
K:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(x == R) != 0 {
		goto L
	}
	f = p
M:
	aY = m.G1
	if aY == 0 {
		goto N
	}
	A = q
O:
	aZ = m.G1
	if aZ == 0 {
		goto P
	}
Q:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(x == 1) != 0 {
		goto R
	}
a:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		B = w
		I = G
		C = 2
		goto b
	}
	X = W
	goto w
F:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	bq = *(*float64)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = bq
	N = aK
	O = aI
	P = aJ
	goto G
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(r))) = H
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = z
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	W = 0
	goto d
H:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	x = aR
	goto I
J:
	aT = m.G0
	y = aT - 16
	m.G0 = y
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = Q
	aU = *(*int32)(unsafe.Add(a, _consts[59]))
	p = Q
	q = aU
	z = y
	goto K
L:
	m.StepsLeft = c - 1
	aW = Fn2814(m, p, q, 4, 20)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		T = p
		U = q
		V = 0
		goto e
	}
	f = aW
	goto M
N:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = H
	A = base.B2i32(f == 0)
	goto O
P:
	if A != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if a0&8 != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = c - 1
	Fn6784(m, f)
	a = m.M
	c = m.StepsLeft
	S = 1
	a2 = m.G1
	if a2 == S {
		T = f
		U = A
		V = S
		goto e
	}
	goto a
S:
	m.G0 = z + 16
	W = f
	goto d
x:
	m.StepsLeft = c
	return X
}
func Fn4270(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, b7, b8, b9, ca, cb, G, cc, cd, ce, cf, h, c, aW, aX, cg int32
	var ch, ci, cj, ck, cl, cm, l, cn, co, aY, R, d, cp, ao, S, z int32
	var H, ap, aZ, T, cq, a0, cr, s, cs, U, ct, a1, aq, cu, cv, cw int32
	var cx, cy, ar, cz, cA, cB, I, a2, a3, cC, cD, cE, cF, cG, cH, cI int32
	var a4, cJ, a5, cK, V, W, cL, a6, as, cM, cN, t, cO, at, a7, cP int32
	var a8, a9, cQ, cR, cS, cT, cU, cV, au, cW, cX, cY, ba, cZ, J, c0 int32
	var c1, bb, c2, av, c3, X, Y, c4, bc, bd, aw, be, bf, bg, bh, ax int32
	var Z, bi, bj, bk, ay, aa, bl, bm, az, bn, bo, ab, bp, c5, A, i int32
	var c6, aA, c7, c8, c9, da, db, B, dc, dd, de, df, dg, dh, aB, ac int32
	var ad, ae, bq, br, di, dj, dk, dl, dm, dn, do, aC, dp, dq, aD, bs int32
	var dr, ds, dt, af, ag, aE, du, bt, bu, dv, dw, n, dx, dy, bv, ah int32
	var ai, aF, dz, bw, bx, by, dA, bz, bA, bB, bC, dB, bD, dC, dD, bE int32
	var bF, bG, bH, dE, dF, dG, dH, dI, dJ, C, dK, dL, dM, bI, dN, e int32
	var dO, dP, aG, aj, dQ, dR, dS, K, L, D, dT, ak, N, dU, dV, dW int32
	var dX, dY, al, dZ, bJ, d0, d1, bK, o, p, j, d2, aH, aI, aJ, d3 int32
	var bL, d4, d5, d6, d7, d8, d9, ea, bM, eb, ec, ed, ee, ef, eg, eh int32
	var bN, ei, ej, aK, ek, bO, bP, el, em, en, eo, ep, eq, er, bQ, es int32
	var et, eu, ev, ew, ex, ey, u, v, w, x, ez, eA, eB, eC, eD, eE int32
	var O, eF, eG, eH int32
	var eI, g, f, q, bR, bS, P, bT, aL, bU, bV, k, E, r, aM, y float64
	var Q, aN, F, bW, bX, bY, bZ, aO, b0, b1, b2, aP, aQ, aR, b3, b4 int64
	var aS, aT, am, aU, b5, aV, b6 int64
	an = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	h = l0
	c = l1
	aW = an
	aX = an
	g = float64(0)
o:
	cg = m.G1
	if cg == 2 {
		goto p
	}
	l = an
q:
	cn = m.G1
	if cn == 0 {
		goto r
	}
	R = aW
	d = aX
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	T = R
u:
	cq = m.G1
	if cq == 0 {
		goto v
	}
	s = T
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	U = h
y:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(l == a1) != 0 {
		goto z
	}
	J = U
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	av = s
C:
	c3 = m.G1
	if c3 == 0 {
		o = J
		p = c
		j = av
		r = g
		goto a
	}
	X = J
	Y = av
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	A = X
	i = c
	k = g
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 2) != 0 {
		goto G
	}
	e = Y
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	aj = A
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(l == 3) != 0 {
		goto K
	}
L:
	dS = m.G1
	if dS == 0 {
		o = aj
		p = i
		j = e
		r = k
		goto a
	}
	K = aj
	L = i
	D = e
	E = k
d:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	ak = K
	N = L
N:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(l == 4) != 0 {
		goto O
	}
P:
	dW = m.G1
	if dW == 0 {
		goto Q
	}
	al = ak
R:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
	bK = D
T:
	o = al
	p = N
	j = bK
	r = E
a:
	d2 = m.G1
	if d2 == 0 {
		goto U
	}
	aH = o
	aI = p
	aJ = j
	aM = r
f:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(l == 6) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eI = *(*float64)(unsafe.Add(a, uint32(G)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(G)+4))
	h = cc
	c = cf
	aW = cd
	aX = ce
	g = eI
	goto o
b:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = x
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = d
	*(*float64)(unsafe.Add(a, uint32(O)+16)) = y
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	m.StepsLeft = b
	return 0
p:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	l = cm
	goto q
r:
	co = m.G0
	aY = co - 16
	m.G0 = aY
	R = base.B2i32(c&1 == 0)
	d = aY
	goto s
t:
	if R != 0 {
		T = base.B2i32(c == 0)
		goto u
	}
	if c == 1 {
		aH = h
		aI = c
		aJ = R
		aM = g
		goto f
	}
	ao = 1
	S = h >> (uint(ao) % 32)
	z = c >> (uint(ao) % 32)
	if base.B2i32(S == -1073741824)&base.B2i32(z == -1) != 0 {
		o = S
		p = z
		j = ao
		r = g
		goto a
	}
	H = base.I32_rem_s(S, z)
	if 0 < z {
		goto Y
	}
	if H <= 0 {
		ap = H
		goto g
	}
Z:
	ap = z + H
g:
	aZ = 1
	o = S
	p = z
	j = ap<<(uint(aZ)%32) | aZ
	r = g
	goto a
Y:
	if H < 0 {
		goto Z
	}
	ap = H
	goto g
v:
	if T != 0 {
		K = h
		L = c
		D = T
		E = g
		goto d
	}
	a0 = c & 2
	if a0 != 0 {
		K = h
		L = c
		D = a0
		E = g
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cr&31 - 4
	goto w
x:
	switch s {
	case 0:
		X = h
		Y = s
		goto D
	default:
		K = h
		L = c
		D = s
		E = g
		goto d
	case 6:
	}
	U = h >> 1
	goto y
z:
	aq = 0
	cu = m.G1
	if cu == 2 {
		goto aa
	}
	I = U
	a2 = aq
	a3 = aq
ab:
	cC = m.G1
	if cC == 2 {
		goto ac
	}
	a4 = aq
ad:
	cJ = m.G1
	if cJ == 0 {
		goto ae
	}
	V = a2
	W = a3
af:
	cL = m.G1
	a6 = 0
	if base.B2i32(cL == a6)|base.B2i32(a4 == a6) != 0 {
		goto ag
	}
	t = V
ah:
	cO = m.G1
	if cO == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		u = U
		v = c
		w = s
		y = g
		x = 0
		goto b
	}
	J = ba
	goto A
aa:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	I = cz
	a2 = cA
	a3 = cB
	goto ab
aj:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = I
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	ba = 0
	goto h
ac:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	a4 = cI
	goto ad
ae:
	a5 = I >> 31
	cK = *(*int32)(unsafe.Add(a, _consts[16]))
	V = cK
	W = a5 ^ I - a5
	goto af
ag:
	as = 1
	m.StepsLeft = b - 1
	cM = Fn1604(m, V, as, as)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == as {
		goto aj
	}
	t = cM
	goto ah
ai:
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if at&16384 != 0 {
		goto ak
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = W
	a8 = at
	a9 = 1
al:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = a9
	if I < 0 {
		goto am
	}
an:
	ba = t
	goto h
ak:
	a7 = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	a8 = a7
	a9 = W
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(t))) = a8 & -8193
	goto an
B:
	m.StepsLeft = b - 1
	c1 = Fn1672(m, J, c)
	a = m.M
	b = m.StepsLeft
	bb = 1
	c2 = m.G1
	if c2 == bb {
		u = J
		v = c
		w = s
		y = g
		x = bb
		goto b
	}
	av = c1
	goto C
E:
	f = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_eq(f, f) != 0 {
		goto ao
	}
	bV = f
ap:
	bp = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	c5 = *(*int32)(unsafe.Add(a, _consts[59]))
	A = bp
	i = c5
	k = bV
	goto F
ao:
	if base.F64_eq(f, float64(0)) != 0 {
		aH = X
		aI = c
		aJ = Y
		aM = f
		goto f
	}
	bc = X >> 1
	q = base.F64_convert_i32_s(bc)
	Q = base.I64_reinterpret_f64(f)
	aN = Q << 1
	if aN == 0 {
		goto i
	}
	if base.F64_ne(f, f) != 0 {
		goto i
	}
	F = base.I64_reinterpret_f64(q)
	bd = 2047
	aw = base.I32_wrap_i64(int64(uint64(F)>>52)) & bd
	if aw != bd {
		goto aq
	}
i:
	bR = base.F64_mul(q, f)
	P = base.F64_div(bR, bR)
c:
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ar
	}
	bT = q
as:
	if bc != 0 {
		goto at
	}
	aL = q
au:
	if base.F64_lt(base.F64_mul(f, aL), float64(0)) != 0 {
		goto av
	}
	bU = math.Float64frombits(uint64(0x8000000000000000))
aw:
	bV = base.F64_add(aL, bU)
	goto ap
aq:
	bW = F << 1
	if uint64(bW) <= uint64(aN) {
		goto ax
	}
	be = base.I32_wrap_i64(int64(uint64(Q)>>52)) & 2047
	if aw == 0 {
		goto ay
	}
	Z = aw
	aO = F&4503599627370495 | 4503599627370496
az:
	if be == 0 {
		goto aA
	}
	aa = be
	aP = Q&4503599627370495 | 4503599627370496
aB:
	if aa < Z {
		goto aC
	}
	aS = aO
	az = Z
aD:
	aT = aS - aP
	if aT < 0 {
		am = aS
		goto j
	}
	if aT != 0 {
		am = aT
		goto j
	}
	P = base.F64_mul(q, float64(0))
	goto c
ax:
	if aN == bW {
		goto aE
	}
	bS = q
aF:
	P = bS
	goto c
aE:
	bS = base.F64_mul(q, float64(0))
	goto aF
ay:
	bf = 0
	bX = F << 12
	if 0 <= bX {
		goto aG
	}
	ax = bf
aH:
	Z = ax
	aO = F << (uint(base.I64_extend_i32_u(1-ax)) % 64)
	goto az
aG:
	bY = bX
	bg = bf
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = bg - 1
	bZ = bY << 1
	if 0 <= bZ {
		bY = bZ
		bg = bh
		goto aI
	}
	ax = bh
	goto aH
aA:
	bi = 0
	b0 = Q << 12
	if 0 <= b0 {
		goto aJ
	}
	ay = bi
aK:
	aa = ay
	aP = Q << (uint(base.I64_extend_i32_u(1-ay)) % 64)
	goto aB
aJ:
	b1 = b0
	bj = bi
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bj - 1
	b2 = b1 << 1
	if 0 <= b2 {
		b1 = b2
		bj = bk
		goto aL
	}
	ay = bk
	goto aK
aC:
	aQ = aO
	bl = Z
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = aQ - aP
	if aR < 0 {
		b3 = aQ
		goto k
	}
	if aR != 0 {
		b3 = aR
		goto k
	}
	P = base.F64_mul(q, float64(0))
	goto c
aN:
	aS = b4
	az = aa
	goto aD
k:
	b4 = b3 << 1
	bm = bl - 1
	if aa < bm {
		aQ = b4
		bl = bm
		goto aM
	}
	goto aN
j:
	if uint64(am) <= 4503599627370495 {
		goto aO
	}
	aV = am
	ab = az
aP:
	if 0 < ab {
		goto aQ
	}
	b6 = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(1-ab)) % 64))
aR:
	P = base.F64_reinterpret_i64(b6 | F&int64(-9223372036854775807-1))
	goto c
aO:
	aU = am
	bn = az
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = bn - 1
	b5 = aU << 1
	if uint64(aU) < 2251799813685248 {
		aU = b5
		bn = bo
		goto aS
	}
	aV = b5
	ab = bo
	goto aP
aQ:
	b6 = aV - 4503599627370496 | base.I64_extend_i32_u(ab)<<52
	goto aR
ar:
	bT = P
	goto as
at:
	aL = bT
	goto au
av:
	bU = f
	goto aw
G:
	aA = 0
	c7 = m.G1
	if c7 == 2 {
		goto aT
	}
	aB = A
	ac = i
	ad = 4
	ae = 20
	bq = aA
	br = aA
aU:
	di = m.G1
	if di == 2 {
		goto aV
	}
	aC = aA
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	af = aB
	ag = bq
	aE = br
aY:
	du = m.G1
	bt = 0
	if base.B2i32(du == bt)|base.B2i32(aC == bt) != 0 {
		goto aZ
	}
	n = af
a0:
	dx = m.G1
	dy = m.G1
	if dy != 0 {
		goto a1
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	if n&3 != 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah&31 != 26 {
		goto e
	}
	if ah&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ah & -131078
	bx = ah
	by = bv
a2:
	dA = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	bz = bx
	bA = by
	bB = base.B2i32(dA&64 == 0)
a3:
	if bB != 0 {
		goto a4
	}
	bC = 1
a5:
	if bC != 0 {
		goto a6
	}
a7:
	dD = m.G1
	if dD == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dN = m.G1
	if dN == 1 {
		u = A
		v = i
		w = Y
		y = k
		x = 2
		goto b
	}
	e = bI
	goto H
aT:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 24
	db = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(B)))
	dd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	de = *(*int32)(unsafe.Add(a, uint32(B)+12))
	df = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(B)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = dc
	ac = dh
	ad = dd
	ae = de
	bq = df
	br = dg
	goto aU
m:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bH
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aE
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	bI = 0
	goto l
aV:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aC = do
	goto aW
aX:
	dq = m.G0
	aD = dq - 16
	m.G0 = aD
	bs = 12
	dr = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+bs)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds+328)))
	af = dt
	ag = aD
	aE = aD + bs
	goto aY
aZ:
	bu = 1
	m.StepsLeft = b - 1
	dv = Fn2812(m, af, ac, ad, bu, ae, aE)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bu {
		bE = af
		bF = ad
		bG = ae
		bH = 0
		goto m
	}
	n = dv
	goto a0
a1:
	bz = ad
	bA = ae
	bB = ac
	goto a3
e:
	ai = int32(uint32(bv-12) >> 2)
	aF = 127
	dz = base.B2i32(uint32(ai) < uint32(aF))
	if uint32(ai) < uint32(aF) {
		goto a9
	}
	bw = aF
ba:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = bw<<19 | 1610612736
	bx = dz
	by = ai
	goto a2
a9:
	bw = ai
	goto ba
a4:
	bC = dx
	goto a5
a6:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(aC == 1) != 0 {
		goto bb
	}
bc:
	goto a7
bb:
	m.StepsLeft = b - 1
	Fn2813(m, n)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dC = m.G1
	if dC == bD {
		bE = n
		bF = bz
		bG = bA
		bH = bD
		goto m
	}
	goto bc
a8:
	m.G0 = ag + 16
	bI = n
	goto l
I:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = k
	if e == 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	if e&3 != 0 {
		o = A
		p = i
		j = e
		r = k
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	aG = dP & 8
	if aG != 0 {
		o = aG
		p = i
		j = e
		r = k
		goto a
	}
	aj = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		u = aj
		v = i
		w = e
		y = k
		x = 3
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	ak = d + 12
	N = d + 8
	goto N
O:
	m.StepsLeft = b - 1
	Fn4236(m, ak, N)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		u = ak
		v = N
		w = D
		y = E
		x = 4
		goto b
	}
	goto P
Q:
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = dY
	goto R
S:
	bJ = 1
	m.StepsLeft = b - 1
	d0 = Fn6978(m, al, 37, bJ, d)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bJ {
		u = al
		v = N
		w = D
		y = E
		x = 5
		goto b
	}
	bK = d0
	goto T
U:
	m.G0 = d + 16
	m.StepsLeft = b
	return j
V:
	bL = 0
	d4 = m.G1
	if d4 == 2 {
		goto bd
	}
	bM = bL
be:
	eb = m.G1
	if eb == 2 {
		goto bf
	}
	bN = bL
bg:
	ei = m.G1
	if ei == 0 {
		goto bh
	}
	aK = bM
bi:
	ek = m.G1
	bO = 0
	if base.B2i32(ek == bO)|base.B2i32(bN == bO) != 0 {
		goto bj
	}
bk:
	em = m.G1
	if em == 0 {
		goto bl
	}
bm:
	ex = m.G1
	if ex == 1 {
		u = aH
		v = aI
		w = aJ
		y = aM
		x = 6
		goto b
	}
	goto W
bd:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bM = ea
	goto be
bn:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bQ = 4
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + bQ
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = aK
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + bQ
	goto bm
bf:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bN = eh
	goto bg
bh:
	ej = *(*int32)(unsafe.Add(a, _consts[61]))
	aK = ej
	goto bi
bj:
	bP = 0
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16921984, bP)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4282(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, V, W, X, Y, aP int32
	var aQ, aR, aS, aT, aU, aV, f, aW, aX, Z, g, c, F, d, aY, o int32
	var aZ, a0, h, a1, a2, p, q, a3, aa, ab, a4, a5, a6, a7, a8, ac int32
	var a9, ba, r, ad, bb, bc, bd, be, bf, bg, bh, ae, bi, bj, O, G int32
	var bk, af, bl, bm, bn, ag, bo, bp, bq, br, bs, bt, bu, ah, bv, bw int32
	var bx, ai, by, H, bz, bA, aj, bB, bC, s, I, J, bD, bE, bF, bG int32
	var bH, bI, ak, bJ, t, bK, bL, bM, bN, bO, bP, bQ, P, bR, al, bS int32
	var bT, bU, bV, Q, bW, am, bX, bY, an, ao, bZ, b0, b1, b2, b3, b4 int32
	var ap, b5, b6, b7, b8, b9, i, u, j, ca, cb, cc, k, cd, aq, ar int32
	var ce, K, L, N, cf, as, at, au, cg, av, ch, ci, cj, ck, cl, aw int32
	var cm, cn, R, S, co, cp, cq, cr, cs, ct, cu, cv, ax, cw, cx, cy int32
	var cz, cA, cB, cC, cD, ay, cE, cF, cG, cH, cI, v, w, x, y, cJ int32
	var cK, cL, cM, cN, cO, z, cP, cQ, cR int32
	var cS, az, e, aA, cT, T, cU, A, aB, aC, aD, U, l, aE, B, aF int64
	var C int64
	var D, cV float64
	_ = bl
	E = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	V = l0
	W = E
	X = E
	Y = E
	az = 0
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	f = E
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	g = X
m:
	c = V
	F = W
	d = Y
	e = az
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto o
	}
	o = F
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	h = o
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	p = h
	q = d
t:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(f == aa) != 0 {
		goto u
	}
	H = c
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	s = H
	I = p
	J = q
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	U = e
D:
	b9 = m.G1
	if b9 == 0 {
		K = s
		L = I
		N = J
		B = U
		goto b
	}
	i = s
	u = I
	j = J
	l = U
c:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	k = i
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	ar = u
H:
	ce = m.G1
	if ce != 0 {
		goto I
	}
	aE = base.I64_extend_i32_s(k >> 1)
J:
	K = k
	L = ar
	N = j
	B = aE
b:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	as = K
	at = L
	au = N
	aF = B
L:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	V = aL
	W = aM
	X = aN
	Y = aO
	az = cS
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = y
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	m.StepsLeft = b
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto k
l:
	aX = m.G0
	Z = aX - 48
	m.G0 = Z
	g = Z
	goto m
o:
	if c == 2 {
		as = c
		at = F
		au = d
		aF = e
		goto L
	}
	if c&1 == 0 {
		o = base.B2i32(c == 0)
		goto p
	}
	K = c
	L = F
	N = d
	B = base.I64_extend_i32_s(c >> 1)
	goto b
q:
	if o != 0 {
		i = c
		u = o
		j = d
		l = e
		goto c
	}
	if c&2 != 0 {
		i = c
		u = o
		j = d
		l = e
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	h = a0&31 - 4
	goto r
s:
	switch h {
	case 0:
	default:
		i = c
		u = h
		j = d
		l = e
		goto c
	case 6:
		s = c
		I = h
		J = d
		goto B
	}
	D = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(D, float64(1.8446744073709552e+19)) == 0 {
		goto d
	}
	if base.F64_ge(D, float64(-9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto P
	}
	aA = base.I64_trunc_sat_f64_s(D)
Q:
	K = c
	L = h
	N = d
	B = aA
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	p = a2
	q = g + 16
	goto t
P:
	aA = base.I64_trunc_sat_f64_u(D)
	goto Q
u:
	ab = 0
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	r = q
	ad = ab
S:
	bb = m.G1
	if bb == 2 {
		goto T
	}
	ae = ab
U:
	bi = m.G1
	if bi == 0 {
		goto V
	}
	G = ad
W:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		v = c
		w = p
		x = q
		C = e
		y = 0
		goto a
	}
	H = ai
	goto v
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = a9
	ad = ba
	goto S
aa:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = r
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = G
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	ai = 0
	goto e
T:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = bh
	goto U
V:
	bj = m.G0
	O = bj - 16
	m.G0 = O
	cV = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(O))) = cV
	G = O
	goto W
X:
	m.StepsLeft = b - 1
	bl = Fn5798(m, r, 24, 16847858, G)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto aa
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	ag = Fn8195(m, r, 32)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto ab
	}
ac:
	m.G0 = G + 16
	ai = r
	goto e
ab:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bo)
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16844098, g)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bB = m.G1
	if bB == aj {
		v = H
		w = p
		x = q
		C = e
		y = aj
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	t = s
	T = 0
ae:
	bK = m.G1
	if bK == 2 {
		goto af
	}
	P = 0
ag:
	bR = m.G1
	al = 0
	if base.B2i32(bR == al)|base.B2i32(P == al) != 0 {
		goto ah
	}
	A = T
ai:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
	Q = t
ak:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 1) != 0 {
		goto al
	}
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		v = s
		w = I
		x = J
		C = e
		y = 2
		goto a
	}
	U = aD
	goto D
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	cT = *(*int64)(unsafe.Add(a, uint32(ak)+4))
	t = bJ
	T = cT
	goto ae
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ao
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aD = 0
	goto f
af:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	P = bQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cU = Fn1647(m, t, 16844165)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		an = t
		aC = T
		ao = 0
		goto g
	}
	A = cU
	goto ai
aj:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bU&32 != 0 {
		goto ao
	}
	if 9223372036854775808 < uint64(A) {
		goto ap
	}
	aB = 0 - A
aq:
	aD = aB
	goto f
ap:
	bV = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = bV
	goto ak
ao:
	aB = A
	goto aq
al:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16844142, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bX = m.G1
	if bX == am {
		an = Q
		aC = A
		ao = am
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	cb = Fn4451(m, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = i
		w = u
		x = j
		C = l
		y = 3
		goto a
	}
	k = cb
	goto F
G:
	aq = base.B2i32(k&1 == 0)
	if k&1 == 0 {
		c = k
		F = aq
		d = j
		e = l
		goto n
	}
	ar = aq
	goto H
I:
	aE = l
	goto J
K:
	m.G0 = g + 48
	m.StepsLeft = b
	return B
M:
	av = 2
	ch = m.G1
	if ch == av {
		goto ar
	}
	R = av
	S = 16819297
as:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto at
	}
	ax = 0
au:
	if base.B2i32(co == 0)|base.B2i32(ax == 0) != 0 {
		goto av
	}
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 1 {
		v = as
		w = at
		x = au
		C = aF
		y = 4
		goto a
	}
	goto N
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aw)))
	cn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	R = cm
	S = cn
	goto as
az:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	goto ay
at:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ax = cv
	goto au
av:
	m.StepsLeft = b - 1
	Fn2389(m, R, S, 16848005)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	var cj, ck, cl, cm, cn, co, aI, cp, aJ, cq, cr, aa, C, cs, aK, ct int32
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
	bJ = Fn2944(m, u)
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
	aJ = 8
	cq = *(*int32)(unsafe.Add(a, uint32(A)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+aJ)))
	aa = B<<2 + aJ
	C = cr
	goto ab
ac:
	m.StepsLeft = b - 1
	ct = Fn2964(m, C, aa)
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
	cK = Fn4221(m, F, 0, 40)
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
	c6 = *(*int32)(unsafe.Add(a, _consts[11]))
	af = c6
	ag = G
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, af, 16929902, ag)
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
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4650(m, c, l, d, V, i)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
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
	E = 16873885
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
	Fn2967(m, d)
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
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, c, z, ar, W, X, Y, Z, aa, ab, ac, ad, a4, A, a5 int32
	var a6, a7, a8, a9, ba, bb, o, bc, as, bd, be, ae, bf, af, bg, h int32
	var k, l, p, q, at, au, B, C, ag, bh, av, bi, D, ah, bj, bk int32
	var aw, bl, E, bm, ai, bn, bo, F, bp, bq, ax, i, ay, br, n, aj int32
	var bs, az, aA, ak, aB, aC, aD, aE, aF, r, g, s, t, bt, bu, G int32
	var bv, aG, bw, bx, aH, by, H, u, v, w, bz, bA, bB, al, bC, I int32
	var aI, bD, am, x, an, bE, bF, bG, J, bH, bI, ao, ap, bJ, y, aJ int32
	var bK, bL, aK, aL, aq, bM, bN, aM, bO, aN, j, bP, K, L, N, O int32
	var P, Q, R, S, T, U, V, bQ, bR, bS, bT, bU, bV, e, bW, bX int32
	var bY int32
	f = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	z = l1
	ar = f
	W = f
	X = f
	Y = f
	Z = f
	aa = f
	ab = f
	ac = f
	ad = f
h:
	a4 = m.G1
	if a4 != 0 {
		goto i
	}
	A = -1
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	o = f
l:
	bc = m.G1
	as = 0
	if base.B2i32(bc == as)|base.B2i32(o == as) != 0 {
		goto m
	}
	ae = z
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	af = base.B2i32(ae == -1)
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	h = af
	k = Y
	l = aa
	p = ab
	q = ac
r:
	at = A
	au = W
	B = X
	C = Z
	ag = ad
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto t
	}
	D = at
	ah = au
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	E = ah
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	F = D
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	ax = F
A:
	i = ax
	ay = E
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	aD = ay
	aE = B
	aF = C
D:
	r = i
	g = aD
	s = aE
	t = aF
b:
	bt = m.G1
	if bt == 0 {
		goto E
	}
	G = r
F:
	bv = m.G1
	if bv == 0 {
		goto G
	}
	H = G
	u = s
	v = t
	w = ag
H:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(o == 2) != 0 {
		goto I
	}
	al = H
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	x = al
	an = u
L:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	J = g
N:
	bH = m.G1
	if bH == 0 {
		goto O
	}
	ao = x
	ap = J
d:
	bJ = m.G1
	if bJ == 0 {
		goto P
	}
	aN = ao
Q:
	j = aN
a:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 44
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	z = a3
	ar = aU
	W = aV
	X = aW
	Y = aX
	Z = aY
	aa = aZ
	ab = a0
	ac = a1
	ad = a2
	goto h
c:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = V
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 44
	m.StepsLeft = b
	return 0
i:
	A = ar
	goto j
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	o = bb
	goto l
m:
	m.StepsLeft = b - 1
	bd = Fn4733(m, c, z)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		K = z
		L = A
		N = W
		O = X
		P = Y
		Q = Z
		R = aa
		S = ab
		T = ac
		U = ad
		V = 0
		goto c
	}
	ae = bd
	goto n
o:
	af = ae
	goto p
q:
	if af != 0 {
		j = A
		goto a
	}
	h = c + 40
	k = c + 240
	l = c + 44
	p = c + 32
	q = c + 156
	goto r
t:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	D = av
	ah = base.B2i32(uint32(bi) <= uint32(av))
	goto u
v:
	if ah != 0 {
		goto e
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bk&64 != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = base.B2i32(uint32(aw) < 2)
	if uint32(aw) < 2 {
		i = D
		ay = bl
		goto B
	}
e:
	E = -1
	goto w
x:
	ai = 1
	m.StepsLeft = b - 1
	bn = Fn4718(m, c, ai)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ai {
		K = h
		L = D
		N = E
		O = B
		P = k
		Q = C
		R = l
		S = p
		T = q
		U = ag
		V = ai
		goto c
	}
	F = bn
	goto y
z:
	if F != 0 {
		r = F
		g = E
		s = B
		t = C
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	ax = bq
	goto A
C:
	n = i + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = base.B2i32(aj != 13)
	if aj != 13 {
		r = i
		g = aj
		s = n
		t = bs
		goto b
	}
	az = 13
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = base.B2i32(uint32(aA) <= uint32(n))
	if uint32(aA) <= uint32(n) {
		r = i
		g = az
		s = n
		t = ak
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aC = base.B2i32(aB != 10)
	if aB != 10 {
		r = i
		g = az
		s = aC
		t = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 2
	aD = 10
	aE = aC
	aF = ak
	goto D
E:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	G = bu & 64
	goto F
G:
	if G != 0 {
		ao = G
		ap = g
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	bw = *(*int32)(unsafe.Add(a, uint32(aG+48)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = bx - 1
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	H = aG
	u = aH
	v = by
	w = bw
	goto H
I:
	m.StepsLeft = b - 1
	bA = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, v, 13, H)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		K = h
		L = H
		N = g
		O = u
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 2
		goto c
	}
	al = bA
	goto J
K:
	if al != 0 {
		am = u
		goto f
	}
	I = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	aI = base.B2i32(I == 95)
	if I == 95 {
		am = aI
		goto f
	}
	bD = base.B2i32(0 <= I)
	if 0 <= I {
		ao = bD
		ap = g
		goto d
	}
	am = aI
f:
	x = -1
	an = am
	goto L
M:
	m.StepsLeft = b - 1
	bF = Fn4733(m, c, g)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		K = h
		L = x
		N = g
		O = an
		P = k
		Q = v
		R = l
		S = p
		T = q
		U = w
		V = 3
		goto c
	}
	J = bF
	goto N
O:
	bI = base.B2i32(J != -1)
	if J != -1 {
		at = x
		au = bI
		B = an
		C = v
		ag = w
		goto s
	}
	j = x
	goto a
P:
	y = 0
	if ap == -1 {
		j = y
		goto a
	}
	aJ = c + 240
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bL = bK & 65471
	*(*uint16)(unsafe.Add(a, uint32(aJ))) = uint16(bL)
	aK = c + 40
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aq = aL - 1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aq
	bM = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(aq) <= uint32(bM) {
		j = y
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if bN != 10 {
		j = y
		goto a
	}
	aM = aL - 2
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bO != 13 {
		j = y
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aM
	aN = y
	goto Q
R:
	m.StepsLeft = b
	return j
}
func Fn4822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cO, cP, cQ, cR, cS, q, cT, cU, cV, cW, cX, cY, cZ, w, x int32
	var r, bC, bD, bE, bF, c0, c1, c2, c3, c4, c5, c6, f, c7, c8, bG int32
	var aJ, aK, c9, da, bH, Z, c, p, aa, db, bI, dc, dd, h, de, g int32
	var df, ab, dg, N, dh, O, ac, di, dj, dk, bJ, dl, bK, s, dm, dn int32
	var do, bL, bM, dp, y, aL, bN, bO, ad, ae, z, dq, A, dr, ds, dt int32
	var du, dv, P, dw, dx, dy, dz, dA, bP, bQ, bR, aM, af, dB, dC, dD int32
	var dE, dF, dG, dH, ag, dI, dJ, bS, dK, dL, Q, ah, ai, dM, bT, dN int32
	var bU, dO, dP, aN, dQ, aj, dR, bV, ak, dS, dT, bW, dU, R, dV, bX int32
	var bY, aO, aP, dW, dX, dY, bZ, dZ, b0, d0, aQ, aR, aS, aT, d1, d2 int32
	var d3, d4, d5, d6, S, d7, d8, d9, b1, ea, B, eb, b2, b3, aU, ec int32
	var b4, ed, ee, t, ef, eg, eh, aV, ei, C, T, ej, D, ek, el, em int32
	var en, eo, E, ep, eq, er, es, et, eu, d, b5, b6, al, aW, am, ev int32
	var ew, ex, ey, ez, eA, eB, aX, eC, aY, eD, b7, b8, an, aZ, eE, a0 int32
	var a1, a2, b9, eF, U, ao, ap, aq, ar, eG, ca, eH, eI, a3, eJ, a4 int32
	var a5, a6, a7, a8, eK, eL, cb, eM, cc, as, eN, cd, ce, cf, cg, ch int32
	var ci, eO, eP, eQ, eR, eS, eT, F, eU, eV, eW, cj, eX, a9, eY, G int32
	var eZ, e0, e1, e2, e3, H, e4, e5, e6, e7, e8, e9, e, ck, cl, at int32
	var ba, au, fa, fb, fc, fd, fe, ff, fg, bb, fh, bc, fi, cm, cn, av int32
	var bd, fj, be, bf, bg, co, fk, V, aw, ax, ay, az, fl, cp, fm, fn int32
	var bh, fo, bi, bj, bk, bl, bm, fp, fq, cq, fr, cr, aA, fs, cs, ct int32
	var cu, cv, cw, cx, ft, fu, fv, fw, fx, fy, I, fz, fA, fB, cy, fC int32
	var cz, fD, fE, aB, fF, aC, fG, fH, fI, fJ, fK, J, fL, fM, fN, fO int32
	var fP, fQ, bn, aD, bo, W, bp, cA, fR, fS, fT, fU, fV, fW, fX, bq int32
	var fY, fZ, u, br, aE, bs, X, f0, cB, bt, f1, cC, cD, f2, f3, bu int32
	var f4, cE, bv, bw, f5, f6, cF, f7, cG, f8, cH, cI, cJ, cK, f9, ga int32
	var gb, gc, gd, ge, K, gf, gg, gh, cL, gi, Y, gj, cM, gk, gl, bx int32
	var gm, gn, aF, by, bz, bA, gp, cN, gq, gr, aG, aH, aI, bB, gs, gt int32
	var gu, i, j, k, l, n, o, gv, gw, gx, gy, gz, gA, v, gB, gC int32
	var gD int32
	L = 0
	cO = m.G1
	if cO == 2 {
		goto q
	}
	w = l0
	x = l1
	r = l2
	bC = L
	bD = L
	bE = L
	bF = L
r:
	c0 = m.G1
	if c0 == 2 {
		goto s
	}
	f = L
t:
	c7 = m.G1
	if c7 == 0 {
		goto u
	}
	Z = bC
	c = bD
	p = bE
	aa = bF
v:
	db = m.G1
	bI = 0
	if base.B2i32(db == bI)|base.B2i32(f == bI) != 0 {
		goto w
	}
	h = Z
x:
	de = m.G1
	if de != 0 {
		goto y
	}
	g = base.B2i32(2 <= uint32(w))
z:
	df = m.G1
	if df == 0 {
		goto A
	}
	ab = w
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	O = ab
	ac = x
D:
	di = m.G1
	if di|ac == 0 {
		s = O >> 1
		goto E
	}
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	bK = O
G:
	s = bK
E:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	bN = ac
	bO = h
I:
	ad = s
	ae = bN
	z = bO
e:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	B = ae
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
	aU = ad
M:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	t = aU
O:
	ef = m.G1
	if ef == 0 {
		goto P
	}
	C = z
	T = c
Q:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	a9 = B
S:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	cz = a9
U:
	fD = m.G1
	if fD == 0 {
		goto V
	}
	aB = cz
W:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
	Y = T
Y:
	gj = m.G1
	if gj == 0 {
		goto Z
	}
	aF = t
	by = aB
	bz = C
	bA = Y
aa:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 7) != 0 {
		goto ab
	}
ac:
	gr = m.G1
	if gr == 0 {
		goto ad
	}
	aG = aF
	aH = by
	aI = bz
	bB = bA
f:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(f == 8) != 0 {
		goto ae
	}
af:
	gu = m.G1
	if gu == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 28
	cS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	cU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = cT
	x = cZ
	r = cU
	bC = cV
	bD = cW
	bE = cX
	bF = cY
	goto r
a:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = o
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 28
	m.StepsLeft = b
	return 0
s:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	f = c6
	goto t
u:
	c8 = m.G0
	bG = 16
	aJ = c8 - bG
	m.G0 = aJ
	aK = r + 20
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(r+bG))))
	if c9&1 != 0 {
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(aK)))
	bH = da
ai:
	Z = bH
	c = aK
	p = aJ
	aa = aJ + 12
	goto v
ah:
	bH = aK
	goto ai
w:
	m.StepsLeft = b - 1
	dc = Fn4777(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = w
		j = x
		k = Z
		l = c
		n = aa
		o = 0
		goto a
	}
	h = dc
	goto x
y:
	g = aa
	goto z
A:
	if g != 0 {
		aF = w
		by = x
		bz = h
		bA = c
		goto aa
	}
	ab = base.B2i32(w == 0)
	goto B
C:
	if ab != 0 {
		ad = ab
		ae = x
		z = h
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	dh = base.B2i32(N == 2)
	if N == 2 {
		ad = N
		ae = dh
		z = h
		goto e
	}
	O = N
	ac = base.B2i32(N&1 == 0)
	goto D
F:
	m.StepsLeft = b - 1
	dk = Fn4254(m, O)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dl = m.G1
	if dl == bJ {
		i = O
		j = ac
		k = h
		l = c
		n = g
		o = bJ
		goto a
	}
	bK = dk
	goto G
H:
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if dn&1 != 0 {
		goto aj
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)))
	bL = do
ak:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+1)))
	dp = base.B2i32(bM&2 == 0)
	if bM&2 == 0 {
		aL = dp
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if s < h {
		aG = s
		aH = y
		aI = h
		bB = c
		goto f
	}
	if y == -1 {
		aL = y
		goto g
	}
	if y < s {
		aG = s
		aH = y
		aI = h
		bB = c
		goto f
	}
	aL = y
g:
	bN = aL
	bO = s
	goto I
aj:
	bL = c
	goto ak
J:
	A = 0
	dr = m.G1
	if dr == 2 {
		goto al
	}
	bP = A
	bQ = A
	bR = A
	aM = A
	af = A
am:
	dB = m.G1
	if dB == 2 {
		goto an
	}
	ag = A
ao:
	dI = m.G1
	if dI == 0 {
		goto ap
	}
	Q = bP
	ah = bQ
	ai = bR
aq:
	dM = m.G1
	if ah != 0 {
		goto ar
	}
	bT = 1
as:
	if bT != 0 {
		goto at
	}
	aj = Q
au:
	dR = m.G1
	if dR == 0 {
		goto av
	}
	ak = ah
aw:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ag == 1) != 0 {
		goto ax
	}
	R = aj
ay:
	dV = m.G1
	if dV == 0 {
		goto az
	}
	aO = ak
	aP = af
aA:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(ag == 2) != 0 {
		goto aB
	}
	bZ = aM
aC:
	dZ = m.G1
	if dZ == 0 {
		goto aD
	}
aE:
	b0 = R
aF:
	d0 = m.G1
	if d0 == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ea = m.G1
	if ea == 1 {
		i = ad
		j = ae
		k = z
		l = c
		n = g
		o = 2
		goto a
	}
	B = b1
	goto K
al:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 20
	dv = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	dx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bP = dw
	bQ = dx
	bR = dy
	aM = dA
	af = dz
	goto am
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aT
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aM
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	b1 = 0
	goto h
an:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ag = dH
	goto ao
ap:
	dJ = m.G0
	bS = dJ - 16
	m.G0 = bS
	dK = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	dL = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	Q = dK
	ah = base.B2i32(dL == 0)
	ai = bS
	goto aq
ar:
	bT = dM
	goto as
at:
	dN = m.G1
	bU = 0
	if base.B2i32(dN == bU)|base.B2i32(ag == bU) != 0 {
		goto aH
	}
	aN = Q
aI:
	dQ = m.G1
	if dQ == 0 {
		b0 = aN
		goto aF
	}
	aj = aN
	goto au
aH:
	m.StepsLeft = b - 1
	dO = Fn2815(m, Q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aQ = Q
		aR = ah
		aS = af
		aT = 0
		goto b
	}
	aN = dO
	goto aI
av:
	bV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bV
	ak = bV
	goto aw
ax:
	m.StepsLeft = b - 1
	dT = Fn2814(m, ak, aj, 7, 24)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dU = m.G1
	if dU == bW {
		aQ = aj
		aR = ak
		aS = af
		aT = bW
		goto b
	}
	R = dT
	goto ay
az:
	bX = R + 20
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = R + 12
	*(*int64)(unsafe.Add(a, uint32(bY))) = 0
	aO = bX
	aP = bY
	goto aA
aB:
	m.StepsLeft = b - 1
	dX = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aQ = R
		aR = aO
		aS = aP
		aT = 2
		goto b
	}
	bZ = dX
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = bZ
	goto aE
aG:
	m.G0 = ai + 16
	b1 = b0
	goto h
L:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	b2 = 1
	b3 = z<<(uint(b2)%32) | b2
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	aU = b3
	goto M
N:
	b4 = 3
	m.StepsLeft = b - 1
	ed = Fn1416(m, b4, p)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		i = aU
		j = B
		k = z
		l = c
		n = g
		o = b4
		goto a
	}
	t = ed
	goto O
P:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if eg&1 == 0 {
		goto aJ
	}
	aV = c
aK:
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	C = ei
	T = aV
	goto Q
aJ:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	aV = eh
	goto aK
R:
	D = 0
	ek = m.G1
	if ek == 2 {
		goto aL
	}
	d = B
	b5 = D
	b6 = D
	al = D
	aW = D
	am = D
aM:
	ev = m.G1
	if ev == 2 {
		goto aN
	}
	aX = D
aO:
	eC = m.G1
	if eC != 0 {
		goto aP
	}
	aY = base.B2i32(d == 0)
aQ:
	eD = m.G1
	if eD == 0 {
		goto aR
	}
	an = aY
	aZ = b6
aS:
	eE = m.G1
	if eE == 0 {
		goto aT
	}
	U = an
	ao = aZ
	ap = al
	aq = aW
	ar = am
aU:
	eG = m.G1
	ca = 0
	if base.B2i32(eG == ca)|base.B2i32(aX == ca) != 0 {
		goto aV
	}
	a3 = ao
aW:
	eJ = m.G1
	if eJ == 0 {
		goto aX
	}
aY:
	a4 = U
	a5 = a3
	a6 = ap
	a7 = aq
	a8 = ar
i:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aX == 1) != 0 {
		goto aZ
	}
	cc = d
a0:
	as = cc
c:
	eN = m.G1
	if eN == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eX = m.G1
	if eX == 1 {
		i = t
		j = B
		k = C
		l = T
		n = g
		o = 4
		goto a
	}
	a9 = cj
	goto S
aL:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(E)))
	eq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	er = *(*int32)(unsafe.Add(a, uint32(E)+12))
	es = *(*int32)(unsafe.Add(a, uint32(E)+16))
	et = *(*int32)(unsafe.Add(a, uint32(E)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d = ep
	b5 = eq
	b6 = eu
	al = er
	aW = es
	am = et
	goto aM
k:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ci
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ce
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = cg
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = ch
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 24
	cj = 0
	goto j
aN:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aX = eB
	goto aO
aP:
	aY = b5
	goto aQ
aR:
	if aY != 0 {
		as = d
		goto c
	}
	if d&3 != 0 {
		as = d
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(d)))
	b8 = b7 & 2048
	if b8 != 0 {
		as = d
		goto c
	}
	an = b7 & 16789504
	aZ = b8
	goto aS
aT:
	if an != 0 {
		a4 = an
		a5 = aZ
		a6 = al
		a7 = aW
		a8 = am
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	a1 = d + 16
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 <= a0 {
		a4 = a0
		a5 = a2
		a6 = al
		a7 = a1
		a8 = am
		goto i
	}
	b9 = d + 20
	eF = *(*int32)(unsafe.Add(a, uint32(b9)))
	U = a0
	ao = a2
	ap = eF
	aq = a1
	ar = b9
	goto aU
aV:
	m.StepsLeft = b - 1
	eH = Fn2965(m, ap, U, 4, ao)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		cd = U
		ce = ao
		cf = ap
		cg = aq
		ch = ar
		ci = 0
		goto k
	}
	a3 = eH
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(ar))) = a3
	goto aY
aZ:
	m.StepsLeft = b - 1
	eL = Fn4430(m, d)
	a = m.M
	b = m.StepsLeft
	cb = 1
	eM = m.G1
	if eM == cb {
		cd = a4
		ce = a5
		cf = a6
		cg = a7
		ch = a8
		ci = cb
		goto k
	}
	cc = eL
	goto a0
a1:
	cj = as
	goto j
T:
	G = 0
	eZ = m.G1
	if eZ == 2 {
		goto a2
	}
	e = t
	ck = G
	cl = G
	at = G
	ba = G
	au = G
a3:
	fa = m.G1
	if fa == 2 {
		goto a4
	}
	bb = G
a5:
	fh = m.G1
	if fh != 0 {
		goto a6
	}
	bc = base.B2i32(e == 0)
a7:
	fi = m.G1
	if fi == 0 {
		goto a8
	}
	av = bc
	bd = cl
a9:
	fj = m.G1
	if fj == 0 {
		goto ba
	}
	V = av
	aw = bd
	ax = at
	ay = ba
	az = au
bb:
	fl = m.G1
	cp = 0
	if base.B2i32(fl == cp)|base.B2i32(bb == cp) != 0 {
		goto bc
	}
	bh = aw
bd:
	fo = m.G1
	if fo == 0 {
		goto be
	}
bf:
	bi = V
	bj = bh
	bk = ax
	bl = ay
	bm = az
l:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(bb == 1) != 0 {
		goto bg
	}
	cr = e
bh:
	aA = cr
d:
	fs = m.G1
	if fs == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fC = m.G1
	if fC == 1 {
		i = t
		j = a9
		k = C
		l = T
		n = g
		o = 5
		goto a
	}
	cz = cy
	goto U
a2:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 24
	e3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	e5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = e4
	ck = e5
	cl = e9
	at = e6
	ba = e7
	au = e8
	goto a3
n:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = cx
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = cs
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cv
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cw
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 24
	cy = 0
	goto m
a4:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bb = fg
	goto a5
a6:
	bc = ck
	goto a7
a8:
	if bc != 0 {
		aA = e
		goto d
	}
	if e&3 != 0 {
		aA = e
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	cn = cm & 2048
	if cn != 0 {
		aA = e
		goto d
	}
	av = cm & 16789504
	bd = cn
	goto a9
ba:
	if av != 0 {
		bi = av
		bj = bd
		bk = at
		bl = ba
		bm = au
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bf = e + 16
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg <= be {
		bi = be
		bj = bg
		bk = at
		bl = bf
		bm = au
		goto l
	}
	co = e + 20
	fk = *(*int32)(unsafe.Add(a, uint32(co)))
	V = be
	aw = bg
	ax = fk
	ay = bf
	az = co
	goto bb
bc:
	m.StepsLeft = b - 1
	fm = Fn2965(m, ax, V, 4, aw)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		cs = V
		ct = aw
		cu = ax
		cv = ay
		cw = az
		cx = 0
		goto n
	}
	bh = fm
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(ay))) = V
	*(*int32)(unsafe.Add(a, uint32(az))) = bh
	goto bf
bg:
	m.StepsLeft = b - 1
	fq = Fn4430(m, e)
	a = m.M
	b = m.StepsLeft
	cq = 1
	fr = m.G1
	if fr == cq {
		cs = bi
		ct = bj
		cu = bk
		cv = bl
		cw = bm
		cx = cq
		goto n
	}
	cr = fq
	goto bh
bi:
	cy = aA
	goto m
V:
	fE = *(*int32)(unsafe.Add(a, _consts[63]))
	aB = fE
	goto W
X:
	aC = 0
	fG = m.G1
	if fG == 2 {
		goto bj
	}
	bn = aB
	aD = 3185
	bo = aC
	W = 2921
	bp = t
	cA = aC
bk:
	fR = m.G1
	if fR == 2 {
		goto bl
	}
	bq = aC
bm:
	fY = m.G1
	if fY == 0 {
		goto bn
	}
	aE = bn
	bs = bo
	X = cA
bo:
	f0 = m.G1
	if aE != 0 {
		goto bp
	}
	cB = 1
bq:
	bt = 0
	f1 = m.G1
	if base.B2i32(f1 == bt)|base.B2i32(bq == bt) != 0 {
		goto br
	}
	cC = bt
bs:
	if cC != 0 {
		goto bt
	}
	bu = bs
bu:
	f4 = m.G1
	if f4 == 0 {
		goto bv
	}
	bv = aE
	bw = aD
bw:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(bq == 1) != 0 {
		goto bx
	}
	cG = W
by:
	f8 = m.G1
	if f8 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gi = m.G1
	if gi == 1 {
		i = t
		j = aB
		k = C
		l = T
		n = g
		o = 6
		goto a
	}
	Y = cL
	goto Y
bj:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 24
	fK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(J)))
	fM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bn = fL
	aD = fM
	bo = fN
	W = fO
	bp = fP
	cA = fQ
	goto bk
p:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cK
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = cJ
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = X
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 24
	cL = 0
	goto o
bl:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	bq = fX
	goto bm
bn:
	fZ = m.G0
	u = fZ - 32
	m.G0 = u
	br = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = br
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = bo
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bn
	aE = base.B2i32(W == br)
	bs = br
	X = u
	goto bo
bp:
	cB = f0
	goto bq
br:
	cC = cB
	goto bs
bt:
	cD = 0
	m.StepsLeft = b - 1
	f2 = Fn4766(m, W, bp, cD, -1)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		cH = aE
		cI = aD
		cJ = bs
		cK = cD
		goto p
	}
	bu = f2
	goto bu
bv:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = cE
	bv = X + 8
	bw = cE
	goto bw
bx:
	m.StepsLeft = b - 1
	f6 = Fn7136(m, 4055, bv, bu, bw)
	a = m.M
	b = m.StepsLeft
	cF = 1
	f7 = m.G1
	if f7 == cF {
		cH = bv
		cI = bw
		cJ = bu
		cK = cF
		goto p
	}
	cG = f6
	goto by
bz:
	m.G0 = X + 32
	cL = cG
	goto o
Z:
	cM = Y + 20
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(Y+16))))
	if gk&1 == 0 {
		goto bA
	}
	bx = cM
bB:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	gn = C&512 | gm&65023
	*(*uint16)(unsafe.Add(a, uint32(bx))) = uint16(gn)
	m.G0 = p + 16
	m.StepsLeft = b
	return Y
bA:
	gl = *(*int32)(unsafe.Add(a, uint32(cM)))
	bx = gl
	goto bB
ab:
	cN = 1
	m.StepsLeft = b - 1
	Fn6954(m, aF, 0, cN)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == cN {
		i = aF
		j = by
		k = bz
		l = bA
		n = g
		o = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn6954(m, aG, aI, aH)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		i = aG
		j = aH
		k = aI
		l = bB
		n = g
		o = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4862(m *base.Module, l0 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = a8
	t = a9
	ay = ba
	u = bb
	v = bc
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
	aB = base.B2i32(x == 17997600)
	if x == 17997600 {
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
	Fn2371(m, I, 17997600)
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
		y = 18652948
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
	aH = 18654428
ax:
	y = aH
	goto b
av:
	y = 18652944
	goto b
au:
	y = 18652940
	goto b
aw:
	aH = 18652876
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
	L = 17997600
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
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aO
	bP = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+328)))
	ai = bR
	aj = ah
	goto aE
aF:
	m.StepsLeft = b - 1
	bT = Fn2826(m, ai, af, ag, L)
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
	Fn2819(m, d, B)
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
	Fn2819(m, d, C)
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
	Fn2819(m, d, D)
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
	Fn2819(m, d, E)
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
	cG = Fn7023(m, R, aZ)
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
	Fn2819(m, d, o)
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
	Fn2372(m, G, 16872902)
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
func Fn4907(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aU, aV, aW, aX, aY, e, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, c, p, al, am, q, r, i, j, k, l, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, S, g, n, bi, bj, an, ao, ap, B, aq, T int32
	var C, bk, s, bl, ar, U, V, W, bm, as, bn, bo, at, au, bp, av int32
	var aw, bq, ax, t, br, ay, az, u, aA, aB, D, v, E, aC, aD, o int32
	var w, aE, bs, aF, bt, bu, aG, X, bv, bw, aH, F, bx, by, aI, aJ int32
	var h, G, H, bz, x, I, bA, aK, bB, bC, aL, bD, aM, aN, bE, aO int32
	var bF, bG, aP, aQ, aR, bH, aS, aT, Y, Z, aa, bI, y, J, K, L int32
	var N, O, P, z, Q, bJ, bK, bL, R, bM, bN, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, bO, bP, bQ, bR, bS, bT, f, bU, bV, bW int32
	d = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	c = l0
	p = d
	al = d
	am = d
	q = d
	r = d
	i = d
	j = d
	k = d
	l = d
e:
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	A = d
g:
	bg = m.G1
	if bg == 0 {
		goto h
	}
	g = al
	n = am
i:
	bi = m.G1
	if bi == 0 {
		goto j
	}
	B = p
	aq = n
	T = q
	C = r
k:
	bk = m.G1
	if bk == 0 {
		goto l
	}
	V = aq
	W = T
m:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(A == as) != 0 {
		goto n
	}
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	at = V
	au = W
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	az = c
	u = at
	aA = au
	aB = C
	D = j
	v = k
	E = l
s:
	aC = az
	aD = B
	o = aA
	w = aB
	aE = i
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto u
	}
	h = aC
	G = aD
	H = aE
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	x = G
	I = H
x:
	bA = m.G1
	if I != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
	aN = x
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	aS = h
	aT = aN
D:
	Y = aS
	Z = aT
	aa = I
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	y = Y
	J = Z
	K = u
	L = o
	N = w
	O = aa
	P = D
	z = v
	Q = E
a:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto G
	}
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	R = z
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = aZ
	p = a7
	al = a0
	am = a8
	q = a1
	r = a2
	i = a3
	j = a4
	k = a5
	l = a6
	goto e
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = aj
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 40
	m.StepsLeft = b
	return 0
f:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	A = bf
	goto g
h:
	bh = m.G0
	S = bh - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	g = S
	n = base.B2i32(c == 0)
	goto i
j:
	if n != 0 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	if c&3 != 0 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 12 {
		y = c
		J = p
		K = n
		L = q
		N = r
		O = i
		P = j
		z = k
		Q = l
		goto a
	}
	an = c + 16
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = ao & -2
	B = ap
	aq = an
	T = ap
	C = ao
	goto k
l:
	s = T
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = base.B2i32(s == 17997868)
	if s == 17997868 {
		at = bl
		au = s
		goto q
	}
	ar = s + 52
	U = *(*int32)(unsafe.Add(a, uint32(ar)))
	if U != 0 {
		s = U
		goto K
	}
	V = ar
	W = U
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, B, 17997868)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ab = c
		ac = B
		ad = V
		ae = W
		af = C
		ag = i
		ah = j
		ai = k
		aj = l
		ak = 0
		goto c
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	av = c + 20
	aw = *(*int32)(unsafe.Add(a, _consts[44]))
	if C&1 != 0 {
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bq
M:
	t = *(*int32)(unsafe.Add(a, uint32(ax+76)))
	br = base.B2i32(t == 0)
	if t == 0 {
		R = aw
		goto b
	}
	ay = 0
	az = br
	u = t + 12
	aA = ay
	aB = ay
	D = t
	v = aw
	E = t + 20
	goto s
L:
	ax = av
	goto M
u:
	aF = *(*int32)(unsafe.Add(a, uint32(D)))
	if aF&8192 == 0 {
		goto N
	}
	if uint32(int32(uint32(aF)>>15)&127) <= uint32(o) {
		R = v
		goto b
	}
	aG = u
O:
	X = *(*int32)(unsafe.Add(a, uint32(aG+w)))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(X)+1)))
	if bv&32 != 0 {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(X+20)))
	aH = bw
Q:
	F = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bx&32 != 0 {
		goto R
	}
	by = *(*int32)(unsafe.Add(a, uint32(F+20)))
	aI = by
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	h = F
	G = aJ
	H = base.B2i32(aJ == 2)
	goto v
N:
	bt = *(*int32)(unsafe.Add(a, uint32(u)))
	if bt <= o {
		R = v
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	aG = bu
	goto O
P:
	aH = X + 12
	goto Q
R:
	aI = F + 12
	goto S
w:
	if H != 0 {
		Y = h
		Z = G
		aa = H
		goto E
	}
	x = G >> 1
	I = 0
	goto x
y:
	aK = bA
	goto z
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 1) != 0 {
		goto T
	}
	aM = x
U:
	aN = aM
	goto B
T:
	m.StepsLeft = b - 1
	bC = Fn8058(m, x)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		ab = h
		ac = x
		ad = u
		ae = o
		af = w
		ag = I
		ah = D
		ai = v
		aj = E
		ak = aL
		goto c
	}
	aM = bC
	goto U
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	bF = base.B2i32(aO&32 == 0)
	if aO&32 == 0 {
		goto V
	}
	aP = h + 12
W:
	aQ = 12
	*(*int32)(unsafe.Add(a, uint32(aP+aQ))) = 2
	aR = g + aQ
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aR
	bH = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bH
	aT = bF
	goto D
V:
	bG = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aP = bG
	goto W
F:
	aC = Y
	aD = Z
	o = o + 1
	w = w + 4
	aE = aa
	goto t
G:
	m.StepsLeft = b - 1
	Fn2372(m, y, 16843930)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		ab = y
		ac = J
		ad = K
		ae = L
		af = N
		ag = O
		ah = P
		ai = z
		aj = Q
		ak = 2
		goto c
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[44])) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	m.StepsLeft = b
	return bN
}
func Fn4942(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, ch, c, bc int32
	var C, bd, D, E, v, ci, cj, ck, cl, cm, cn, co, d, cp, cq, be int32
	var w, l, cr, cs, bf, bg, p, ar, S, ct, F, bh, as, at, au, cu int32
	var bi, cv, cw, bj, av, cx, T, aw, cy, bk, ax, G, ay, n, o, cz int32
	var U, az, aA, cA, bl, cB, cC, t, cD, cE, bm, bn, bo, cF, cG, V int32
	var W, q, cH, X, cI, cJ, cK, cL, cM, Y, cN, cO, cP, cQ, aB, bp int32
	var bq, br, cR, cS, cT, cU, cV, cW, cX, bs, cY, cZ, aC, c0, Z, aD int32
	var aE, aF, c1, bt, c2, c3, aa, c4, bu, c5, c6, aG, c7, c8, c9, da int32
	var db, dc, ab, dd, de, df, bv, dg, aH, dh, ac, di, ad, dj, dk, dl int32
	var dm, dn, H, do, dp, dq, dr, ds, aI, ae, bw, aJ, bx, dt, du, dv int32
	var dw, dx, dy, dz, aK, dA, by, aL, aM, aN, dB, bz, dC, dD, x, dE int32
	var bA, dF, dG, bB, aO, dH, bC, dI, dJ, bD, bE, bF, dK, dL, dM, dN int32
	var dO, dP, I, dQ, dR, dS, bG, dT, y, dU, z, dV, bH, dW, dX, dY int32
	var dZ, d0, af, d1, d2, d3, d4, aP, aQ, ag, bI, d5, d6, d7, d8, d9 int32
	var ea, eb, bJ, ec, ed, aR, aS, ee, bK, ef, eg, eh, ei, ej, ek, el int32
	var em, en, ah, eo, ep, eq, er, es, et, eu, J, ev, bL, ew, ex, ey int32
	var A, K, L, N, O, P, ez, eA, eB, aT, aU, aV, aW, aX, aY, eC int32
	var eD, ai, eE, aj, eF, eG, eH, eI, eJ, ak, eK, eL, eM, eN, aZ, bM int32
	var bN, bO, eO, eP, eQ, eR, eS, eT, eU, bP, eV, eW, a0, eX, al, a1 int32
	var a2, a3, eY, bQ, eZ, e0, am, e1, bR, e2, e3, a4, e4, e5, e6, e7 int32
	var e8, e9, an, fa, fb, fc, bS, fd, ao, fe, ff, ap, fg, fh, fi, fj int32
	var fk, Q, fl, fm, fn, fo, fp, a5, aq, bT, a6, bU, fq, fr, fs, ft int32
	var fu, fv, fw, a7, fx, bV, a8, a9, ba, fy, bW, fz, fA, B, fB, bX int32
	var fC, fD, bY, bb, fE, bZ, fF, fG, b0, b1, b2, fH, fI, fJ, fK, fL int32
	var fM, R, fN, fO, fP, b3, fQ, b4, b5, fR, e, f, g, h, i, j int32
	var k, fS, fT, fU, fV, fW, fX, u, fY, fZ, f0 int32
	_, _ = ef, ew
	r = 0
	b6 = m.G1
	if b6 == 2 {
		goto l
	}
	c = l0
	bc = r
	C = r
	bd = r
	D = r
	E = r
	v = r
m:
	ci = m.G1
	if ci == 2 {
		goto n
	}
	d = r
o:
	cp = m.G1
	if cp == 0 {
		goto p
	}
	w = bc
	l = bd
q:
	cr = m.G1
	if cr == 0 {
		goto r
	}
	p = w
	ar = C
	S = E
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	at = ar
	au = D
u:
	cu = m.G1
	bi = 0
	if base.B2i32(cu == bi)|base.B2i32(d == bi) != 0 {
		goto v
	}
w:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	bj = at
	av = au
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	G = bj
	ay = av
	n = S
	o = v
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	aA = ay
C:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	cC = m.G1
	if cC == 0 {
		goto F
	}
	t = aA
G:
	cD = m.G1
	if cD == 0 {
		goto H
	}
	V = c
	W = p
	q = G
I:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 2) != 0 {
		goto J
	}
	aH = V
K:
	dh = m.G1
	if dh == 0 {
		goto L
	}
	ac = aH
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 3) != 0 {
		goto N
	}
	y = ac
O:
	dU = m.G1
	if dU == 0 {
		goto P
	}
	z = W
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(d == 4) != 0 {
		goto R
	}
S:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(d == 5) != 0 {
		goto T
	}
	J = y
U:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
W:
	ey = m.G1
	if ey == 0 {
		b5 = J
		goto X
	}
	A = J
	K = z
	L = q
	N = t
	O = n
	P = o
b:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
Z:
	eB = m.G1
	if eB == 0 {
		goto aa
	}
	aT = A
	aU = K
	aV = L
	aW = N
	aX = O
	aY = P
ab:
	eC = m.G1
	if eC == 0 {
		goto ac
	}
	ai = aT
ad:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 8) != 0 {
		goto ae
	}
	ao = ai
af:
	fe = m.G1
	if fe == 0 {
		goto ag
	}
ah:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 9) != 0 {
		goto ai
	}
	b4 = ao
aj:
	b5 = b4
X:
	fR = m.G1
	if fR == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 28
	ca = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(s)))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cb
	bc = ch
	C = cc
	bd = cd
	D = ce
	E = cf
	v = cg
	goto m
a:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = k
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 28
	m.StepsLeft = b
	return 0
n:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	d = co
	goto o
p:
	cq = m.G0
	be = cq - 48
	m.G0 = be
	w = base.B2i32(c == 0)
	l = be
	goto q
r:
	if w != 0 {
		A = c
		K = w
		L = C
		N = D
		O = E
		P = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = w
		L = C
		N = D
		O = E
		P = v
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs&31 != 12 {
		A = c
		K = w
		L = C
		N = D
		O = E
		P = v
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	p = bg
	ar = bg
	S = bf
	goto s
t:
	F = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = base.B2i32(F == 17997804)
	if F == 17997804 {
		bj = F
		av = bh
		goto y
	}
	as = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if as != 0 {
		F = as
		goto al
	}
	at = as
	au = bh
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, p, 17997804)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		e = c
		f = p
		g = at
		h = au
		i = S
		j = v
		k = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	T = c + 20
	aw = S & 1
	if aw != 0 {
		goto am
	}
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	bk = cy
an:
	ax = *(*int32)(unsafe.Add(a, uint32(bk)))
	if ax == 0 {
		aT = c
		aU = p
		aV = T
		aW = av
		aX = aw
		aY = ax
		goto ab
	}
	G = T
	ay = p
	n = aw
	o = ax
	goto A
am:
	bk = T
	goto an
B:
	U = ay
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17997804 {
		t = U
		goto G
	}
	az = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if az != 0 {
		U = az
		goto ao
	}
	aA = az
	goto C
D:
	m.StepsLeft = b - 1
	Fn2371(m, p, 17997804)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cB = m.G1
	if cB == bl {
		e = c
		f = p
		g = G
		h = aA
		i = n
		j = o
		k = bl
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if n != 0 {
		goto ap
	}
	cE = *(*int32)(unsafe.Add(a, uint32(G)))
	bm = cE
aq:
	bn = 4
	bo = bm + bn
	cF = *(*int32)(unsafe.Add(a, uint32(bo)))
	cG = *(*int32)(unsafe.Add(a, uint32(c+bn)))
	V = cG
	W = bo
	q = cF
	goto I
ap:
	bm = G
	goto aq
J:
	X = 0
	cI = m.G1
	if cI == 2 {
		goto ar
	}
	aB = V
	bp = X
	bq = X
	br = X
as:
	cR = m.G1
	if cR == 2 {
		goto at
	}
	bs = X
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
	Z = aB
	aD = bp
	aE = bq
	aF = br
aw:
	c1 = m.G1
	bt = 0
	if base.B2i32(c1 == bt)|base.B2i32(bs == bt) != 0 {
		goto ax
	}
	aa = Z
ay:
	c4 = m.G1
	if c4 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dg = m.G1
	if dg == 1 {
		e = V
		f = W
		g = q
		h = t
		i = n
		j = o
		k = 2
		goto a
	}
	aH = bv
	goto K
ar:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(Y)))
	cO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aB = cN
	bp = cQ
	bq = cO
	br = cP
	goto as
aA:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bv = 0
	goto c
at:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	bs = cX
	goto au
av:
	cZ = m.G0
	aC = cZ - 16
	m.G0 = aC
	m.StepsLeft = b - 1
	c0 = Fn4409(m, aB)
	a = m.M
	b = m.StepsLeft
	Z = c0
	aD = aC + 15
	aE = 0
	aF = aC
	goto aw
ax:
	m.StepsLeft = b - 1
	c2 = Fn6783(m, Z, aD, 3956)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aA
	}
	aa = c2
	goto ay
az:
	if aa == 2 {
		aG = aE
		goto d
	}
	bu = aa + 16
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if c5&32 == 0 {
		aG = bu
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	aG = c6
d:
	m.G0 = aF + 16
	bv = aG
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = aH
	ac = l + 32
	goto M
N:
	ad = 0
	dj = m.G1
	if dj == 2 {
		goto aB
	}
	aI = 16951718
	ae = ac
	bw = ad
	aJ = ad
	bx = ad
aC:
	dt = m.G1
	if dt == 2 {
		goto aD
	}
	aK = ad
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	aM = bw
	aN = bx
aG:
	dB = m.G1
	bz = 0
	if base.B2i32(dB == bz)|base.B2i32(aK == bz) != 0 {
		goto aH
	}
	x = aM
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aO = aJ
aK:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aK == 1) != 0 {
		goto aL
	}
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dT = m.G1
	if dT == 1 {
		e = ac
		f = W
		g = q
		h = t
		i = n
		j = o
		k = 3
		goto a
	}
	y = bG
	goto O
aB:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 20
	dn = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(H)))
	dp = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aI = do
	ae = ds
	bw = dp
	aJ = dq
	bx = dr
	goto aC
f:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bF
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bE
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aN
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 20
	bG = 0
	goto e
aD:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aK = dz
	goto aE
aF:
	by = m.G0
	aL = by - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ae
	aM = by
	aN = aL
	goto aG
aH:
	m.StepsLeft = b - 1
	dC = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		bD = aM
		bE = aJ
		bF = 0
		goto f
	}
	x = dC
	goto aI
aJ:
	bA = x + 16
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if dF&32 != 0 {
		goto aO
	}
	bB = bA
aP:
	aO = bB
	goto aK
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dG
	goto aP
aL:
	m.StepsLeft = b - 1
	Fn5799(m, x, aO, aI, ae)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dI = m.G1
	if dI == bC {
		bD = x
		bE = aO
		bF = bC
		goto f
	}
	goto aM
aN:
	m.G0 = aN + 16
	bG = x
	goto e
P:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = o
	z = l + 16
	goto Q
R:
	bH = 0
	dW = m.G1
	if dW == 2 {
		goto aQ
	}
	aP = y
	aQ = 16875002
	ag = z
	bI = bH
aR:
	d5 = m.G1
	if d5 == 2 {
		goto aS
	}
	bJ = bH
aT:
	ec = m.G1
	if ec == 0 {
		goto aU
	}
	aS = bI
aV:
	ee = m.G1
	bK = 0
	if base.B2i32(ee == bK)|base.B2i32(bJ == bK) != 0 {
		goto aW
	}
aX:
	eh = m.G1
	if eh == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	er = m.G1
	if er == 1 {
		e = y
		f = z
		g = q
		h = t
		i = n
		j = o
		k = 4
		goto a
	}
	goto S
aQ:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aP = d1
	aQ = d2
	ag = d3
	bI = d4
	goto aR
aZ:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aS
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 16
	goto g
aS:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bJ = eb
	goto aT
aU:
	ed = m.G0
	aR = ed - 16
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = ag
	aS = aR
	goto aV
aW:
	m.StepsLeft = b - 1
	ef = Fn5794(m, aP, aQ, ag)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aZ
	}
	goto aX
aY:
	m.G0 = aS + 16
	goto g
T:
	m.StepsLeft = b - 1
	et = Fn4962(m, y, q)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = y
		f = z
		g = q
		h = t
		i = n
		j = o
		k = 5
		goto a
	}
	J = et
	goto U
V:
	bL = 1
	m.StepsLeft = b - 1
	ew = Fn5919(m, J, 16914741, bL)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bL {
		e = J
		f = z
		g = q
		h = t
		i = n
		j = o
		k = 6
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn2372(m, A, 16796516)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		e = A
		f = K
		g = L
		h = N
		i = O
		j = P
		k = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	eD = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	ai = eD
	goto ad
ae:
	aj = 0
	eF = m.G1
	if eF == 2 {
		goto a0
	}
	aZ = ai
	bM = aj
	bN = aj
	bO = aj
a1:
	eO = m.G1
	if eO == 2 {
		goto a2
	}
	bP = aj
a3:
	eV = m.G1
	if eV == 0 {
		goto a4
	}
	al = aZ
	a1 = bM
	a2 = bN
	a3 = bO
a5:
	eY = m.G1
	bQ = 0
	if base.B2i32(eY == bQ)|base.B2i32(bP == bQ) != 0 {
		goto a6
	}
	am = al
a7:
	e1 = m.G1
	if e1 == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fd = m.G1
	if fd == 1 {
		e = ai
		f = aU
		g = aV
		h = aW
		i = aX
		j = aY
		k = 8
		goto a
	}
	ao = bS
	goto af
a0:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(ak)))
	eL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	aZ = eK
	bM = eN
	bN = eL
	bO = eM
	goto a1
a9:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	bS = 0
	goto h
a2:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bP = eU
	goto a3
a4:
	eW = m.G0
	a0 = eW - 16
	m.G0 = a0
	m.StepsLeft = b - 1
	eX = Fn4409(m, aZ)
	a = m.M
	b = m.StepsLeft
	al = eX
	a1 = a0 + 15
	a2 = 0
	a3 = a0
	goto a5
a6:
	m.StepsLeft = b - 1
	eZ = Fn6783(m, al, a1, 3956)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto a9
	}
	am = eZ
	goto a7
a8:
	if am == 2 {
		a4 = a2
		goto i
	}
	bR = am + 16
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if e2&32 == 0 {
		a4 = bR
		goto i
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bR)))
	a4 = e3
i:
	m.G0 = a3 + 16
	bS = a4
	goto h
ag:
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	goto ah
ai:
	ap = 0
	fg = m.G1
	if fg == 2 {
		goto ba
	}
	a5 = 16913994
	aq = l
	bT = ap
	a6 = ap
	bU = ap
bb:
	fq = m.G1
	if fq == 2 {
		goto bc
	}
	a7 = ap
bd:
	fx = m.G1
	if fx == 0 {
		goto be
	}
	a9 = bT
	ba = bU
bf:
	fy = m.G1
	bW = 0
	if base.B2i32(fy == bW)|base.B2i32(a7 == bW) != 0 {
		goto bg
	}
	B = a9
bh:
	fB = m.G1
	if fB == 0 {
		goto bi
	}
	bb = a6
bj:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a7 == 1) != 0 {
		goto bk
	}
bl:
	fG = m.G1
	if fG == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fQ = m.G1
	if fQ == 1 {
		e = ao
		f = aU
		g = aV
		h = aW
		i = aX
		j = aY
		k = 9
		goto a
	}
	b4 = b3
	goto aj
ba:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(Q)))
	fm = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	a5 = fl
	aq = fp
	bT = fm
	a6 = fn
	bU = fo
	goto bb
k:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = b2
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = ba
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	b3 = 0
	goto j
bc:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a7 = fw
	goto bd
be:
	bV = m.G0
	a8 = bV - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = aq
	a9 = bV
	ba = a8
	goto bf
bg:
	m.StepsLeft = b - 1
	fz = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		b0 = a9
		b1 = a6
		b2 = 0
		goto k
	}
	B = fz
	goto bh
bi:
	bX = B + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fC&32 != 0 {
		goto bn
	}
	bY = bX
bo:
	bb = bY
	goto bj
bn:
	fD = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = fD
	goto bo
bk:
	m.StepsLeft = b - 1
	Fn5799(m, B, bb, a5, aq)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fF = m.G1
	if fF == bZ {
		b0 = B
		b1 = bb
		b2 = bZ
		goto k
	}
	goto bl
bm:
	m.G0 = ba + 16
	b3 = B
	goto j
ak:
	m.G0 = l + 48
	m.StepsLeft = b
	return b5
}
func Fn5050(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, c, e int32
	var as, at, v, w, x, ba, bb, bc, bd, be, bf, bg, f, bh, bi, Y int32
	var d, s, bj, bk, au, av, Z, I, t, bl, y, aw, aa, ab, ac, bm int32
	var ax, bn, bo, ay, J, bp, az, bq, ad, br, u, K, bs, bt, z, bu int32
	var bv, aA, bw, ae, bx, L, aB, by, bz, aC, aD, aE, aF, bA, af, bB int32
	var bC, aG, ag, aH, bD, bE, A, B, C, bF, bG, bH, ah, bI, bJ, aI int32
	var aJ, aK, aL, bK, ai, bL, aj, bM, bN, bO, bP, bQ, ak, bR, bS, bT int32
	var p, aM, aN, bU, bV, bW, bX, bY, bZ, b0, al, b1, b2, aO, am, N int32
	var b3, b4, O, b5, aP, b6, b7, an, b8, b9, P, ca, aQ, cb, cc, ao int32
	var cd, aR, aS, aT, aU, ce, cf, cg, ch, ci, cj, ap, ck, cl, cm, cn int32
	var aq, D, E, F, co, aV, aW, Q, R, cp, cq, cr, ar, cs, G, ct int32
	var cu, cv, S, cw, cx, cy, cz, cA, aX, cB, H, T, U, V, W, X int32
	var cC, cD, cE, g, h, i, j, k, l, n, cF, cG, cH, cI, cJ, cK int32
	var q, cL, cM, cN int32
	r = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	c = l0
	e = l1
	as = r
	at = r
	v = r
	w = r
	x = r
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	f = r
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	d = as
	s = at
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	Z = s
	I = v
	t = w
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	ab = Z
	ac = x
q:
	bm = m.G1
	ax = 0
	if base.B2i32(bm == ax)|base.B2i32(f == ax) != 0 {
		goto r
	}
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	ay = ab
	J = ac
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	u = ay
	K = I
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	z = K
y:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	ae = e
A:
	bx = m.G1
	if bx == 0 {
		aq = ae
		D = z
		E = t
		F = J
		goto B
	}
	L = ae
	aB = z
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	A = aB
	B = t
	C = J
E:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	ah = L
G:
	bI = m.G1
	if bI == 0 {
		goto H
	}
I:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aq = ah
	D = A
	E = B
	F = C
B:
	co = m.G1
	if co == 0 {
		goto L
	}
	Q = aq
	R = u
M:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	ar = Q
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	G = ar
Q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	S = R
S:
	cw = m.G1
	if cw == 0 {
		goto T
	}
U:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
	aX = c
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	H = aX
	T = G
	U = S
	V = D
	W = E
	X = F
b:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	cE = m.G1
	if cE == 0 {
		goto aa
	}
	m.StepsLeft = b
	return
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	e = a9
	as = a4
	at = a5
	v = a6
	w = a7
	x = a8
	goto i
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = n
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = l
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 28
	m.StepsLeft = b
	return
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto k
l:
	bi = m.G0
	Y = bi - 80
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = c
	d = Y
	s = base.B2i32(c == 0)
	goto m
n:
	if s != 0 {
		H = c
		T = e
		U = s
		V = v
		W = w
		X = x
		goto b
	}
	if c&3 != 0 {
		H = c
		T = e
		U = s
		V = v
		W = w
		X = x
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&31 != 12 {
		H = c
		T = e
		U = s
		V = v
		W = w
		X = x
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	Z = av
	I = av
	t = au
	goto o
p:
	y = Z
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(y == 17998272)
	if y == 17998272 {
		ay = y
		J = aw
		goto u
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if aa != 0 {
		y = aa
		goto ab
	}
	ab = aa
	ac = aw
	goto q
r:
	m.StepsLeft = b - 1
	Fn2371(m, I, 17998272)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = e
		i = ab
		j = I
		k = t
		l = ac
		n = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	az = c + 20
	if t&1 == 0 {
		goto ac
	}
	ad = az
ad:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ad+24))))
	u = ad
	K = br
	goto w
ac:
	bq = *(*int32)(unsafe.Add(a, uint32(az)))
	ad = bq
	goto ad
x:
	if K != 0 {
		L = e
		aB = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bt
	z = d - -64
	goto y
z:
	m.StepsLeft = b - 1
	bv = Fn2498(m, e, c, 3046, c, z)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bw = m.G1
	if bw == aA {
		g = c
		h = e
		i = u
		j = z
		k = t
		l = J
		n = aA
		goto a
	}
	ae = bv
	goto A
D:
	bz = m.G0
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC != 0 {
		af = aC
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bz-16)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		af = aE
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	af = bA
c:
	bB = *(*int32)(unsafe.Add(a, uint32(af+316)))
	bC = m.G0
	aG = 16
	ag = bC - aG
	m.G0 = ag
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aH
	bD = *(*int32)(unsafe.Add(a, uint32(aH+76)))
	m.G0 = ag + aG
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	bE = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bE
	A = bD
	B = bB
	C = d + 48
	goto E
F:
	m.StepsLeft = b - 1
	bG = Fn2498(m, L, c, 3046, c, C)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		g = c
		h = L
		i = u
		j = A
		k = B
		l = C
		n = 2
		goto a
	}
	ah = bG
	goto G
H:
	bJ = m.G0
	aI = *(*int32)(unsafe.Add(a, _consts[5]))
	if aI != 0 {
		ai = aI
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bJ-16)+12)) = aJ
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if aL == aK {
		ai = aK
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	ai = bK
d:
	*(*int32)(unsafe.Add(a, uint32(ai+316))) = B
	goto I
J:
	aj = 0
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	p = A
	aM = aj
	aN = aj
af:
	bU = m.G1
	if bU == 2 {
		goto ag
	}
	al = aj
ah:
	b1 = m.G1
	if b1 == 0 {
		goto ai
	}
	am = aM
	N = aN
aj:
	b3 = m.G1
	if b3 == 0 {
		goto ak
	}
	O = am
al:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(al == aP) != 0 {
		goto am
	}
	an = O
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	P = p
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(al == 1) != 0 {
		goto aq
	}
ar:
	cc = m.G1
	if cc == 0 {
		goto as
	}
	ao = P
e:
	cd = m.G1
	if cd == 0 {
		goto at
	}
f:
	cn = m.G1
	if cn == 1 {
		g = c
		h = ah
		i = u
		j = A
		k = B
		l = C
		n = 3
		goto a
	}
	goto K
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 12
	bQ = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(ak)))
	bS = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p = bR
	aM = bT
	aN = bS
	goto af
g:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aU
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = N
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto f
ag:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	al = b0
	goto ah
ai:
	b2 = m.G0
	aO = b2 - 16
	m.G0 = aO
	am = base.B2i32(p == 2)
	N = aO
	goto aj
ak:
	if am != 0 {
		ao = p
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[30]))
	O = b4
	goto al
am:
	m.StepsLeft = b - 1
	b6 = Fn4428(m, p, O)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		aS = p
		aT = O
		aU = 0
		goto g
	}
	an = b6
	goto an
ao:
	if an != 0 {
		ao = p
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[9]))
	P = b9
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16950620, 0)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cb = m.G1
	if cb == aQ {
		aS = P
		aT = an
		aU = aQ
		goto g
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(aR+76))) = ao
	m.G0 = N + 16
	goto f
L:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(u+8))))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aq
	if aV != 0 {
		goto au
	}
	aW = 0
av:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aW
	Q = d + 32
	R = aV
	goto M
au:
	aW = 6
	goto av
N:
	m.StepsLeft = b - 1
	cq = Fn1416(m, 2, Q)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		g = c
		h = Q
		i = R
		j = D
		k = E
		l = F
		n = 4
		goto a
	}
	ar = cq
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	G = d + 16
	goto Q
R:
	m.StepsLeft = b - 1
	cu = Fn1416(m, 2, G)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		g = c
		h = G
		i = R
		j = D
		k = E
		l = F
		n = 5
		goto a
	}
	S = cu
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 0
	cx = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d))) = cx
	goto U
V:
	m.StepsLeft = b - 1
	cz = Fn2498(m, 3047, S, 3048, c, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		g = c
		h = G
		i = S
		j = D
		k = E
		l = F
		n = 6
		goto a
	}
	aX = cz
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = d + 76
	m.G0 = d + 80
	m.StepsLeft = b
	return
Y:
	m.StepsLeft = b - 1
	Fn2372(m, H, 16857033)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = H
		h = T
		i = U
		j = V
		k = W
		l = X
		n = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = 18001408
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[64]))))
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
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[64]))))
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
	b6 = base.B2i32(uint32(an) < 18001576)
	if uint32(an) < 18001576 {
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
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[65]))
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
	bI = Fn5532(m, J, x, q, B, C, v)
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
	Fn5512(m, bM)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn8210(m, c)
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
	Fn8210(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
af:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn5512(m, bR)
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn8210(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn5512(m, bP)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn5512(m, bO)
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
	Fn8210(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, S)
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
	Fn8210(m, R)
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
	s = Fn8209(m, 44)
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
	bY = Fn5522(m, x, B, C, v)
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
	Fn5512(m, b2)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8210(m, d)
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
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, b7)
	a = m.M
	b = m.StepsLeft
	goto b
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn8210(m, b6)
	a = m.M
	b = m.StepsLeft
	goto b
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5512(m, b5)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, b4)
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
	Fn8210(m, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, Y)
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
	Fn8210(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	m.StepsLeft = b - 1
	b9 = Fn5532(m, L, x, q, B, C, v)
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
	w = Fn8209(m, 44)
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
	Fn5512(m, cd)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn8210(m, e)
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
	Fn5512(m, ck)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn8210(m, f)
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
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
	goto n
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn5512(m, ci)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn8210(m, ch)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	cg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5512(m, cg)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cf)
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
	Fn8210(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, aa)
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
	Fn8210(m, Z)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	m.StepsLeft = b - 1
	Fn8210(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
aC:
	cp = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cp)
	a = m.M
	b = m.StepsLeft
	goto d
aD:
	co = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn8210(m, co)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn5512(m, cn)
	a = m.M
	b = m.StepsLeft
	goto d
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cm)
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
	Fn8210(m, cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, ac)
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
	Fn8210(m, ab)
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
	Fn5512(m, cu)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn8210(m, g)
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
	Fn8210(m, g)
	a = m.M
	b = m.StepsLeft
	goto p
aL:
	cz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cz)
	a = m.M
	b = m.StepsLeft
	goto e
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn8210(m, cy)
	a = m.M
	b = m.StepsLeft
	goto e
aN:
	cx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn5512(m, cx)
	a = m.M
	b = m.StepsLeft
	goto e
aO:
	cw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cw)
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
	Fn8210(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, ae)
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
	Fn8210(m, ad)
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
	Fn5512(m, cC)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn8210(m, h)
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
	Fn8210(m, h)
	a = m.M
	b = m.StepsLeft
	goto q
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cH)
	a = m.M
	b = m.StepsLeft
	goto f
aT:
	cG = *(*int32)(unsafe.Add(a, uint32(h+36)))
	m.StepsLeft = b - 1
	Fn8210(m, cG)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn5512(m, cF)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cE)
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
	Fn8210(m, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, ah)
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
	Fn8210(m, ag)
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
	Fn5512(m, cK)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn8210(m, i)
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
	Fn5512(m, cR)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn8210(m, j)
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
	Fn8210(m, i)
	a = m.M
	b = m.StepsLeft
	goto r
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cP)
	a = m.M
	b = m.StepsLeft
	goto g
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn8210(m, cO)
	a = m.M
	b = m.StepsLeft
	goto g
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn5512(m, cN)
	a = m.M
	b = m.StepsLeft
	goto g
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cM)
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
	Fn8210(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, ak)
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
	Fn8210(m, aj)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn8210(m, j)
	a = m.M
	b = m.StepsLeft
	goto s
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cW)
	a = m.M
	b = m.StepsLeft
	goto h
a7:
	cV = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn8210(m, cV)
	a = m.M
	b = m.StepsLeft
	goto h
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(j+24)))
	m.StepsLeft = b - 1
	Fn5512(m, cU)
	a = m.M
	b = m.StepsLeft
	goto h
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn5512(m, cT)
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
	Fn8210(m, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, am)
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
	Fn8210(m, al)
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
func Fn5713(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cj, ck, cl, cm, cn, y, co, cp, cq, cr, cs, ct, cu, cv, c int32
	var E, ba, F, ax, G, H, z, cw, cx, cy, cz, cA, cB, cC, g, cD int32
	var cE, Z, cF, bb, bc, cG, cH, cI, cJ, cK, bd, cL, cM, L, C, cN int32
	var cO, cP, cQ, cR, cS, cT, ay, cU, cV, cW, be, bf, cX, bg, cY, cZ int32
	var az, c0, aa, c1, bh, bi, bj, bk, aA, c2, c3, bl, c4, bm, c5, bn int32
	var bo, bp, c6, c7, c8, c9, da, db, bq, dc, dd, de, aB, df, d, dg int32
	var I, dh, di, dj, br, bs, aC, ab, N, h, dk, O, bt, aD, aE, aF int32
	var dl, bu, dm, dn, bv, aG, do, ac, dp, bw, bx, dq, by, bz, P, e int32
	var aH, t, u, dr, ad, aI, aJ, ds, dt, du, D, dv, dw, bA, dx, Q int32
	var dy, bB, dz, aK, dA, dB, dC, dD, dE, aL, dF, dG, dH, aM, bC, aN int32
	var dI, dJ, dK, dL, dM, dN, dO, aO, dP, dQ, ae, dR, bD, dS, dT, v int32
	var dU, dV, aP, dW, dX, bE, dY, dZ, d0, bF, bG, bH, d1, d2, d3, d4 int32
	var d5, d6, aQ, d7, d8, d9, bI, ea, aR, eb, aS, ec, af, ed, ee, ef int32
	var eg, eh, ag, ei, ej, ek, el, f, bJ, aT, R, em, en, eo, ep, eq int32
	var er, es, ah, et, ai, eu, ev, bK, aj, ak, ew, bL, ex, ey, w, ez int32
	var al, eA, eB, bM, am, an, eC, eD, bN, eE, bO, eF, eG, bP, bQ, bR int32
	var bS, bT, eH, bU, bV, bW, bX, eI, eJ, aU, eK, eL, eM, aV, aW, aX int32
	var aY, aZ, eN, eO, eP, eQ, eR, eS, ao, eT, eU, eV, bY, eW, bZ, A int32
	var eX, ap, eY, eZ, e0, e1, e2, a0, e3, e4, e5, i, J, b0, e6, e7 int32
	var e8, e9, fa, fb, fc, aq, fd, S, fe, ff, ar, as, b1, b2, fg, b3 int32
	var fh, fi, fj, b4, a1, fk, at, fl, fm, b5, fn, fo, au, fp, fq, fr int32
	var a2, a3, fs, ft, fu, fv, fw, fx, a4, fy, fz, fA, fB, fC, fD, b6 int32
	var b7, fE, fF, fG, fH, fI, fJ, fK, fL, a5, fM, fN, fO, av, a6, aw int32
	var fP, fQ, fR, fS, fT, fU, fV, a7, fW, b8, fX, fY, fZ, b9, f0, f1 int32
	var ca, f2, f3, f4, f5, f6, f7, a8, f8, f9, ga, cb, gb, cc, gc, K int32
	var T, U, V, W, X, Y, gd, ge, gf, a9, cd, ce, cf, cg, ch, ci int32
	var gg, gh, gi, j, k, l, n, o, p, q, r, s, gj, gk, gl, gm int32
	var gn, gp, B, gq, gr, gs int32
	_, _ = dX, fZ
	x = 0
	cj = m.G1
	if cj == 2 {
		goto p
	}
	c = l0
	E = x
	ba = x
	F = x
	ax = x
	G = x
	H = x
	z = x
q:
	cw = m.G1
	if cw == 2 {
		goto r
	}
	g = x
s:
	cD = m.G1
	if cD == 0 {
		goto t
	}
	Z = ba
u:
	cF = m.G1
	bb = 0
	if base.B2i32(cF == bb)|base.B2i32(g == bb) != 0 {
		goto v
	}
	d = ax
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	I = base.B2i32(c == 0)
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	aC = E
	ab = I
	N = F
	h = H
A:
	dk = m.G1
	if dk == 0 {
		goto B
	}
	aE = aC
	aF = G
C:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	dn = m.G1
	if dn == 0 {
		goto F
	}
	bv = aE
	aG = aF
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	P = bv
	e = ab
	aH = N
	t = aG
	u = z
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	aJ = aH
K:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	D = aJ
O:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	Q = P
Q:
	dy = m.G1
	if Q != 0 {
		goto R
	}
	bB = 1
S:
	if bB != 0 {
		goto T
	}
	aS = Q
U:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	bZ = aS
W:
	A = bZ
X:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	fC = m.G1
	fD = m.G1
	if fD != 0 {
		goto aa
	}
	b6 = base.B2i32(e == 0)
ab:
	if b6 != 0 {
		goto ac
	}
	b7 = 1
ad:
	if b7 != 0 {
		goto ae
	}
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	cc = c
ah:
	gc = m.G1
	if gc == 0 {
		goto ai
	}
	K = cc
	T = A
	U = e
	V = D
	W = t
	X = h
	Y = u
b:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(g == 8) != 0 {
		goto aj
	}
ak:
	gf = m.G1
	if gf == 0 {
		goto al
	}
	a9 = K
	cd = T
	ce = U
	cf = V
	cg = W
	ch = X
	ci = Y
am:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
ao:
	gi = m.G1
	if gi == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 32
	cn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(y)))
	cp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(y)+28))
	cv = *(*int32)(unsafe.Add(a, uint32(y)+8))
	c = co
	E = cv
	ba = cp
	F = cq
	ax = cr
	G = cs
	H = ct
	z = cu
	goto q
a:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = s
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 32
	m.StepsLeft = b
	return 0
r:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	g = cC
	goto s
t:
	cE = *(*int32)(unsafe.Add(a, _consts[66]))
	Z = cE
	goto u
v:
	bc = 0
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	L = Z
	C = 1
ar:
	cN = m.G1
	if cN == 2 {
		goto as
	}
	ay = bc
at:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto au
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	be = base.B2i32(uint32(C) <= uint32(cW))
av:
	if be != 0 {
		goto aw
	}
	bf = 1
ax:
	if bf != 0 {
		goto ay
	}
	aa = L
az:
	c1 = m.G1
	if c1 == 0 {
		goto aA
	}
	aA = C
aB:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ay == 1) != 0 {
		goto aC
	}
	bm = aa
aD:
	c5 = m.G1
	if c5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	df = m.G1
	if df == 1 {
		j = c
		k = E
		l = Z
		n = F
		o = ax
		p = G
		q = H
		r = z
		s = 0
		goto a
	}
	d = aB
	goto w
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 8
	cK = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(bd)))
	cM = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	L = cL
	C = cM
	goto ar
h:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bp
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	aB = 0
	goto c
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ay = cT
	goto at
au:
	be = bc
	goto av
aw:
	bf = cU
	goto ax
ay:
	cX = m.G1
	bg = 0
	if base.B2i32(cX == bg)|base.B2i32(ay == bg) != 0 {
		goto aF
	}
	az = L
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	aa = az
	goto az
aF:
	m.StepsLeft = b - 1
	cY = Fn2817(m, L, C)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		bn = L
		bo = C
		bp = 0
		goto h
	}
	az = cY
	goto aG
aH:
	aB = az
	goto c
aA:
	bh = 4
	bi = C << 2
	if uint32(bi) <= uint32(bh) {
		goto aI
	}
	bj = bi
aJ:
	if 126 <= uint32(C) {
		goto aK
	}
	bk = bj + 12
aL:
	aA = bk
	goto aB
aI:
	bj = bh
	goto aJ
aK:
	bk = 16
	goto aL
aC:
	m.StepsLeft = b - 1
	c3 = Fn2818(m, aa, 0, aA)
	a = m.M
	b = m.StepsLeft
	bl = 1
	c4 = m.G1
	if c4 == bl {
		bn = aa
		bo = aA
		bp = bl
		goto h
	}
	bm = c3
	goto aD
aE:
	aB = bm
	goto c
x:
	I = Z
	goto y
z:
	if I != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	if c&3 != 0 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)))
	if di&31 != 12 {
		K = c
		T = E
		U = I
		V = F
		W = G
		X = H
		Y = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, _consts[68]))
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	aC = bs
	ab = bs
	N = br
	h = dj
	goto A
B:
	O = aC
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = base.B2i32(O == 18004156)
	if O == 18004156 {
		bv = O
		aG = bt
		goto G
	}
	aD = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aD != 0 {
		O = aD
		goto aM
	}
	aE = aD
	aF = bt
	goto C
D:
	m.StepsLeft = b - 1
	Fn2371(m, ab, 18004156)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dm = m.G1
	if dm == bu {
		j = c
		k = aE
		l = ab
		n = N
		o = d
		p = aF
		q = h
		r = z
		s = bu
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ac = c + 20
	if N&1 != 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ac)))
	bw = dp
aO:
	bx = *(*int32)(unsafe.Add(a, uint32(bw+12)))
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if dq&31 != 12 {
		a9 = c
		cd = ac
		ce = bx
		cf = N
		cg = aG
		ch = h
		ci = z
		goto am
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	P = ac
	e = bx
	aH = bz
	t = bz
	u = by
	goto I
aN:
	bw = ac
	goto aO
J:
	ad = aH
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18004156 {
		D = ad
		goto O
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aI != 0 {
		ad = aI
		goto aP
	}
	aJ = aI
	goto K
L:
	m.StepsLeft = b - 1
	Fn2371(m, t, 18004156)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = c
		k = P
		l = e
		n = aJ
		o = d
		p = t
		q = h
		r = u
		s = 2
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	if u&1 != 0 {
		goto aQ
	}
	dw = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = dw
aR:
	dx = *(*int32)(unsafe.Add(a, uint32(bA+8)))
	Q = base.B2i32(dx != 18004220)
	goto Q
aQ:
	bA = P
	goto aR
R:
	bB = dy
	goto S
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 3) != 0 {
		goto aS
	}
	aR = Q
aT:
	eb = m.G1
	if eb == 0 {
		A = aR
		goto X
	}
	aS = aR
	goto U
aS:
	aK = 0
	dA = m.G1
	if dA == 2 {
		goto aU
	}
	aM = e
	bC = aK
	aN = aK
aV:
	dI = m.G1
	if dI == 2 {
		goto aW
	}
	aO = aK
aX:
	dP = m.G1
	if dP == 0 {
		goto aY
	}
	ae = bC
aZ:
	dR = m.G1
	bD = 0
	if base.B2i32(dR == bD)|base.B2i32(aO == bD) != 0 {
		goto a0
	}
	v = ae
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = aN
a3:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
a5:
	dZ = m.G1
	if dZ == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ea = m.G1
	if ea == 1 {
		j = c
		k = Q
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 3
		goto a
	}
	aR = bI
	goto aT
aU:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = dF
	bC = dH
	aN = dG
	goto aV
j:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bH
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bG
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bI = 0
	goto i
aW:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aO = dO
	goto aX
aY:
	dQ = *(*int32)(unsafe.Add(a, _consts[69]))
	ae = dQ
	goto aZ
a0:
	m.StepsLeft = b - 1
	dS = Fn2815(m, ae, 8, 40)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bF = ae
		bG = aN
		bH = 0
		goto j
	}
	v = dS
	goto a1
a2:
	*(*int64)(unsafe.Add(a, uint32(v+12))) = 2
	dV = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = dV | 16777216
	aP = v + 16
	goto a3
a4:
	m.StepsLeft = b - 1
	dX = Fn5804(m, aP, 17891568, aM)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dY = m.G1
	if dY == bE {
		bF = v
		bG = aP
		bH = bE
		goto j
	}
	goto a5
a6:
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d0 | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	bI = v
	goto i
V:
	af = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	f = e
	bJ = af
	aT = af
	R = af
a8:
	em = m.G1
	if em == 2 {
		goto a9
	}
	ah = af
ba:
	et = m.G1
	if et != 0 {
		goto bb
	}
	ai = base.B2i32(f < 0)
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	aj = ai
	ak = aT
be:
	ew = m.G1
	bL = 0
	if base.B2i32(ew == bL)|base.B2i32(ah == bL) != 0 {
		goto bf
	}
	w = aj
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	al = ak
bi:
	eA = m.G1
	if eA == 0 {
		goto bj
	}
	am = al
	an = R
bk:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(ah == 1) != 0 {
		goto bl
	}
	bO = f
bm:
	eF = m.G1
	if eF == 0 {
		goto bn
	}
	bQ = bO
bo:
	bR = bQ
	bS = am
	bT = an
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	bU = bR
	bV = w
	bW = bS
	bX = bT
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	aU = bU
bt:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(ah == 2) != 0 {
		goto bu
	}
bv:
	eM = m.G1
	if eM == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eW = m.G1
	if eW == 1 {
		j = c
		k = aS
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 4
		goto a
	}
	bZ = bY
	goto W
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 16
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(ag)))
	ej = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	el = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	f = ei
	bJ = el
	aT = ej
	R = ek
	goto a8
d:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = aZ
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aV
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aY
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 16
	bY = 0
	goto k
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	ah = es
	goto ba
bb:
	ai = bJ
	goto bc
bd:
	if ai != 0 {
		bU = f
		bV = ai
		bW = aT
		bX = R
		goto br
	}
	ev = *(*int32)(unsafe.Add(a, _consts[69]))
	if 4 < uint32(f) {
		goto l
	}
	if uint32(f) <= 2 {
		goto l
	}
	bK = f<<3 + 20
bx:
	aj = ev
	ak = bK
	goto be
l:
	bK = 40
	goto bx
bf:
	m.StepsLeft = b - 1
	ex = Fn2815(m, aj, 8, ak)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aV = f
		aW = aj
		aX = ak
		aY = R
		aZ = 0
		goto d
	}
	w = ex
	goto bg
bh:
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 2
	al = base.B2i32(uint32(f) < 5)
	goto bi
bj:
	if al != 0 {
		bR = f
		bS = al
		bT = R
		goto bp
	}
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if eB&16777216 != 0 {
		goto by
	}
	bM = 17891680
bz:
	am = w + 16
	an = bM
	goto bk
by:
	bM = 17891568
	goto bz
bl:
	m.StepsLeft = b - 1
	eD = Fn5804(m, am, an, f)
	a = m.M
	b = m.StepsLeft
	bN = 1
	eE = m.G1
	if eE == bN {
		aV = f
		aW = w
		aX = am
		aY = an
		aZ = bN
		goto d
	}
	bO = eD
	goto bm
bn:
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	bP = eG | 32768
	*(*int32)(unsafe.Add(a, uint32(w))) = bP
	bQ = bP
	goto bo
bq:
	bY = w
	goto k
bs:
	eJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aU = eJ
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn2345(m, aU, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		aV = aU
		aW = bV
		aX = bW
		aY = bX
		aZ = 2
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	ap = 0
	eY = m.G1
	if eY == 2 {
		goto bA
	}
	i = A
	J = ap
	b0 = ap
bB:
	e6 = m.G1
	if e6 == 2 {
		goto bC
	}
	aq = ap
bD:
	fd = m.G1
	if fd != 0 {
		goto bE
	}
	S = base.B2i32(i == 0)
bF:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bG
	}
	if S != 0 {
		au = S
		goto e
	}
	if i&3 != 0 {
		au = S
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(i)))
	if ar&2048 != 0 {
		au = ar
		goto e
	}
	as = ar
	b1 = base.B2i32(ar&16415 != 16389)
bH:
	if b1 != 0 {
		goto bI
	}
	b2 = 1
bJ:
	if b2 != 0 {
		goto bK
	}
	a1 = as
bL:
	fk = m.G1
	if fk == 0 {
		goto bM
	}
	at = a1
bN:
	fl = m.G1
	if fl == 0 {
		goto bO
	}
bP:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(aq == 1) != 0 {
		goto bQ
	}
f:
	fo = m.G1
	if fo == 0 {
		goto m
	}
	au = at
e:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aq == 2) != 0 {
		goto bR
	}
bS:
	fr = m.G1
	if fr == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fB = m.G1
	if fB == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 5
		goto a
	}
	goto Z
bA:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 12
	e2 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(a0)))
	e4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	i = e3
	J = e4
	b0 = e5
	goto bB
g:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = a3
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = i
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 12
	goto m
bC:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aq = fc
	goto bD
bE:
	S = b0
	goto bF
bG:
	as = S
	b1 = ap
	goto bH
bI:
	b2 = fe
	goto bJ
bK:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(aq == b3) != 0 {
		goto bU
	}
bV:
	fi = m.G1
	if fi != 0 {
		goto bW
	}
	fj = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = fj
bX:
	a1 = b4
	goto bL
bU:
	m.StepsLeft = b - 1
	Fn5918(m, i)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		a2 = as
		a3 = 0
		goto g
	}
	goto bV
bW:
	b4 = as
	goto bX
bM:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = a1 & -16385
	at = base.B2i32(J == 0)
	goto bN
bO:
	if at != 0 {
		goto f
	}
	if J&3 != 0 {
		goto f
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn2819(m, i, J)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	fn = m.G1
	if fn == b5 {
		a2 = at
		a3 = b5
		goto g
	}
	goto f
bR:
	m.StepsLeft = b - 1
	Fn2455(m, i)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		a2 = au
		a3 = 2
		goto g
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b6 = e
	goto ab
ac:
	b7 = fC
	goto ad
ae:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 6) != 0 {
		goto bY
	}
bZ:
	goto af
bY:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3436, A)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 6
		goto a
	}
	goto bZ
ag:
	fH = m.G1
	if fH == 2 {
		goto b0
	}
	av = d
	a6 = h
	aw = A
b1:
	fP = m.G1
	if fP == 2 {
		goto b2
	}
	a7 = 0
b3:
	fW = m.G1
	b8 = 0
	if base.B2i32(fW == b8)|base.B2i32(a7 == b8) != 0 {
		goto b4
	}
b5:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(a7 == 1) != 0 {
		goto b6
	}
b7:
	f1 = m.G1
	if f1 == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gb = m.G1
	if gb == 1 {
		j = c
		k = A
		l = e
		n = D
		o = d
		p = t
		q = h
		r = u
		s = 7
		goto a
	}
	cc = cb
	goto ah
b0:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)))
	fN = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	av = fM
	a6 = fN
	aw = fO
	goto b1
o:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ca
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = aw
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	cb = 0
	goto n
b2:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	a7 = fV
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn6851(m, av)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		ca = 0
		goto o
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	fZ = Fn6854(m, av, a6, aw)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	f0 = m.G1
	if f0 == b9 {
		ca = b9
		goto o
	}
	goto b7
b8:
	cb = aw
	goto n
ai:
	m.StepsLeft = b
	return d
aj:
	m.StepsLeft = b - 1
	Fn2372(m, K, 16793575)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		j = K
		k = T
		l = U
		n = V
		o = d
		p = W
		q = X
		r = Y
		s = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2372(m, a9, 16793575)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		j = a9
		k = cd
		l = ce
		n = cf
		o = d
		p = cg
		q = ch
		r = ci
		s = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5759(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj, bk, bl, d, j int32
	var ao, ap, U, aq, V, bm, bn, bo, bp, bq, br, bs, p, bt, bu, ar int32
	var W, e, bv, as, bw, q, at, bx, X, by, au, bz, r, o, s, bA int32
	var av, bB, aw, bC, bD, bE, bF, bG, bH, bI, w, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ax, ay, bR, bS, az, bT, bU, bV, bW, bX, bY, aA, bZ int32
	var b0, b1, b2, b3, aB, b4, Y, b5, k, b6, aC, t, x, b7, aD, Z int32
	var b8, aE, aF, f, aa, ab, b9, aG, u, y, ca, aH, ac, cb, aI, aJ int32
	var aK, c, ad, g, cc, aL, cd, aM, ce, z, ae, aN, cf, cg, aO, A int32
	var B, v, ch, af, ci, cj, h, ck, aP, cl, cm, cn, ag, co, C, cp int32
	var aQ, aR, cq, cr, ah, ai, cs, D, ct, cu, cv, cw, cx, E, cy, cz int32
	var cA, cB, F, aS, aT, aU, cC, cD, cE, cF, cG, cH, cI, aj, cJ, cK int32
	var ak, G, H, al, cL, aV, cM, cN, I, cO, cP, aW, aX, cQ, cR, aY int32
	var cS, aZ, a0, cT, a1, a2, cU, cV, cW, cX, cY, cZ, J, c0, c1, c2 int32
	var a3, c3, K, c4, c5, a4, c6, L, c7, c8, c9, am, an, da, a5, a6 int32
	var a7, a8, a9, db, N, O, P, Q, R, S, T, dc, dd, de, df, dg int32
	var dh, l, di, dj, dk int32
	n = 0
	ba = m.G1
	if ba == 2 {
		goto o
	}
	d = l0
	j = l1
	ao = n
	ap = n
	U = n
	aq = n
	V = n
p:
	bm = m.G1
	if bm == 2 {
		goto q
	}
	p = n
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	W = ao
	e = ap
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	r = d
	o = W
	s = aq
v:
	bA = m.G1
	if o != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	k = r
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	f = k
	aa = o
	ab = s
e:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	aK = f
C:
	c = aK
	ad = aa
	g = ab
f:
	cc = m.G1
	if cc == 0 {
		goto D
	}
	z = ad
	ae = U
	aN = V
E:
	cf = m.G1
	if cf == 0 {
		goto F
	}
	A = j
	B = ae
	v = aN
G:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	h = A
I:
	ck = m.G1
	if ck == 0 {
		goto J
	}
	ag = z
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	ah = ag
	ai = B
M:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	K = c
O:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 3) != 0 {
		goto R
	}
S:
	L = K
d:
	c7 = m.G1
	if c7 == 0 {
		goto T
	}
	am = L
	an = h
g:
	da = m.G1
	if da == 0 {
		goto U
	}
	a6 = am
	a7 = an
V:
	a8 = a6
	a9 = a7
W:
	db = m.G1
	if db == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bf
	j = bl
	ao = bg
	ap = bh
	U = bi
	aq = bj
	V = bk
	goto p
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = T
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = S
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 28
	m.StepsLeft = b
	return 0
q:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	p = bs
	goto r
s:
	bu = m.G0
	ar = bu - 16
	m.G0 = ar
	W = base.B2i32(d == 0)
	e = ar
	goto t
u:
	if W|d&3 != 0 {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q&31 != 26 {
		goto h
	}
	if q&127002 == 53274 {
		goto h
	}
	if q&131072 != 0 {
		goto Z
	}
	at = 1610612736
aa:
	X = at
ab:
	by = base.B2i32(q&127007 != 53274)
	if q&127007 != 53274 {
		f = d
		aa = by
		ab = X
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(au)))
	r = au
	o = base.B2i32(bz&30 != 2)
	s = X
	goto v
Y:
	as = d + 8
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	f = d
	aa = as
	ab = bw
	goto e
h:
	bx = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = bx
	goto ab
Z:
	at = 1879048193
	goto aa
w:
	av = bA
	goto x
y:
	bB = m.G1
	aw = 0
	if base.B2i32(bB == aw)|base.B2i32(p == aw) != 0 {
		goto ac
	}
	Y = r
ad:
	b5 = m.G1
	if b5 == 0 {
		c = Y
		ad = o
		g = s
		goto f
	}
	k = Y
	goto z
ac:
	bC = m.G1
	if bC == 2 {
		goto ae
	}
	w = r
af:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto ag
	}
	ax = 0
ah:
	if base.B2i32(bJ == 0)|base.B2i32(ax == 0) != 0 {
		goto ai
	}
	az = w
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b4 = m.G1
	if b4 == 1 {
		N = r
		O = j
		P = o
		Q = U
		R = s
		S = V
		T = 0
		goto a
	}
	Y = aB
	goto ad
ae:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	w = bI
	goto af
al:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aA
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = w
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aA
	aB = 0
	goto i
ag:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ax = bQ
	goto ah
ai:
	ay = 1
	m.StepsLeft = b - 1
	bR = Fn1784(m, w, ay, 10)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ay {
		goto al
	}
	az = bR
	goto aj
ak:
	aB = az
	goto i
A:
	if k == 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	t = k + 4
b:
	x = *(*int32)(unsafe.Add(a, uint32(t)))
	if x == 0 {
		goto am
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if b7&8220 != 0 {
		goto an
	}
	aE = x
ao:
	aF = aE
ap:
	c = aF
	ad = o
	g = s
	goto f
j:
	switch k {
	case 0:
		t = 18652948
		goto b
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if k&1 != 0 {
		goto as
	}
	aC = 18654428
at:
	t = aC
	goto b
ar:
	t = 18652944
	goto b
aq:
	t = 18652940
	goto b
as:
	aC = 18652876
	goto at
am:
	aF = 0
	goto ap
an:
	aD = x
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if b8&8220 != 0 {
		aD = Z
		goto au
	}
	aE = Z
	goto ao
B:
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	u = f + 4
c:
	y = *(*int32)(unsafe.Add(a, uint32(u)))
	if y == 0 {
		goto av
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if ca&8220 != 0 {
		goto aw
	}
	aI = y
ax:
	aJ = aI
ay:
	aK = aJ
	goto C
k:
	switch f {
	case 0:
		u = 18652948
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if f&1 != 0 {
		goto aB
	}
	aG = 18654428
aC:
	u = aG
	goto c
aA:
	u = 18652944
	goto c
az:
	u = 18652940
	goto c
aB:
	aG = 18652876
	goto aC
av:
	aJ = 0
	goto ay
aw:
	aH = y
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aH+20)))
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if cb&8220 != 0 {
		aH = ac
		goto aD
	}
	aI = ac
	goto ax
D:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	cd = *(*int32)(unsafe.Add(a, _consts[70]))
	aM = cd + g&524287*20
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(aM+16))))
	z = aM
	ae = base.B2i32(uint32(aL) <= uint32(ce))
	aN = aL
	goto E
F:
	if ae != 0 {
		am = c
		an = j
		goto g
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(c+91))))
	if 174 < uint32(j) {
		goto aE
	}
	aO = j
aF:
	A = aO
	B = e + 15
	v = base.B2i32(uint32(cg) < 8)
	goto G
aE:
	aO = int32(uint32(j) >> 4)
	goto aF
H:
	af = 1
	m.StepsLeft = b - 1
	ci = Fn5755(m, z, A, af, B, v)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == af {
		N = c
		O = A
		P = z
		Q = B
		R = g
		S = v
		T = af
		goto a
	}
	h = ci
	goto I
J:
	if h == 0 {
		am = c
		an = h
		goto g
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+90))))
	if uint32(aP) <= uint32(cl) {
		goto l
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(c+94))))
	if cm&16 != 0 {
		goto l
	}
	*(*uint8)(unsafe.Add(a, uint32(c+90))) = uint8(aP)
l:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+15)))
	ag = base.B2i32(cn != 1)
	goto K
L:
	if ag != 0 {
		L = c
		goto d
	}
	C = c + 91
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	aQ = 1
	aR = cp + aQ
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(aR)
	cq = *(*int32)(unsafe.Add(a, _consts[71]))
	if base.B2i32(int32(uint32(cq)>>3)&aQ == 0) == 0 {
		L = c
		goto d
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if uint32(cr) < 8 {
		L = c
		goto d
	}
	ah = C
	ai = aR
	goto M
N:
	D = 0
	ct = m.G1
	if ct == 2 {
		goto aG
	}
	F = c
	aS = D
	aT = D
	aU = D
aH:
	cC = m.G1
	if cC == 2 {
		goto aI
	}
	aj = D
aJ:
	cJ = m.G1
	if cJ == 0 {
		goto aK
	}
	G = aS
	H = aT
	al = aU
aL:
	cL = m.G1
	aV = 0
	if base.B2i32(cL == aV)|base.B2i32(aj == aV) != 0 {
		goto aM
	}
	I = F
aN:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aO
	}
	aW = base.B2i32(I == 2)
aP:
	if aW != 0 {
		goto aQ
	}
	aX = 1
aR:
	if aX != 0 {
		goto aS
	}
	a0 = G
aT:
	cT = m.G1
	if cT == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c3 = m.G1
	if c3 == 1 {
		N = c
		O = h
		P = ah
		Q = ai
		R = g
		S = v
		T = 2
		goto a
	}
	K = a3
	goto O
aG:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = cy
	aS = cB
	aT = cz
	aU = cA
	goto aH
n:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = a2
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a1
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = G
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	a3 = 0
	goto m
aI:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aj = cI
	goto aJ
aK:
	cK = m.G0
	ak = cK - 16
	m.G0 = ak
	G = 2
	H = ak + 15
	al = ak
	goto aL
aM:
	m.StepsLeft = b - 1
	cM = Fn6783(m, F, H, 3956)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		a1 = F
		a2 = 0
		goto n
	}
	I = cM
	goto aN
aO:
	aW = H
	goto aP
aQ:
	aX = cO
	goto aR
aS:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(aj == 1) != 0 {
		goto aV
	}
	aZ = G
aW:
	a0 = aZ
	goto aT
aV:
	m.StepsLeft = b - 1
	cR = Fn5914(m, I)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cS = m.G1
	if cS == aY {
		a1 = I
		a2 = aY
		goto n
	}
	aZ = cR
	goto aW
aU:
	m.G0 = al + 16
	a3 = a0
	goto m
P:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	goto Q
R:
	a4 = 3
	m.StepsLeft = b - 1
	Fn2356(m, a4, 16926423, e)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		N = K
		O = h
		P = ah
		Q = ai
		R = g
		S = v
		T = a4
		goto a
	}
	goto S
T:
	c8 = *(*int32)(unsafe.Add(a, _consts[70]))
	c9 = base.I32_div_s(h-c8, int32(20))
	a8 = c9
	a9 = 2146959360
	goto W
U:
	if g&268435456 != 0 {
		goto aX
	}
	a5 = 67108864
aY:
	a6 = a5
	a7 = 1677197312
	goto V
aX:
	a5 = 335544321
	goto aY
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return a9&g | a8
}
func Fn5765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ce, cf, cg, ch, ci, d, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, h, e, av, f, aw, bl, bm, bn, bo, ax, ct, cu, cv, cw, cx int32
	var cy, cz, s, cA, cB, ay, bp, az, bq, br, bs, bt, bu, cC, R, aA int32
	var S, t, T, u, cD, aB, U, bv, bw, bx, by, n, bz, v, i, j int32
	var w, cE, cF, V, cG, bA, aC, cH, bB, aD, aE, cI, x, bC, cJ, bD int32
	var bE, cK, k, cL, aF, aG, aH, W, cM, bF, cN, cO, cP, bG, o, X int32
	var Y, y, cQ, aI, aJ, aK, aL, Z, bH, aM, aN, aO, aP, aQ, cR, aa int32
	var z, aR, aS, A, B, cS, aT, aU, ab, bI, bJ, bK, bL, ac, C, bM int32
	var bN, D, ad, cT, bO, E, ae, cU, aV, aW, cV, bP, cW, cX, cY, bQ int32
	var af, p, cZ, bR, ag, bS, bT, bU, bV, F, G, H, I, J, K, L int32
	var N, c0, aX, aY, aZ, ah, a0, a1, a2, a3, c1, a4, c2, c3, c4, c5 int32
	var c6, a5, c7, c8, c9, c, bW, bX, da, db, dc, dd, de, df, dg, bY int32
	var dh, di, bZ, a6, q, dj, dk, a7, dl, a8, b0, dm, dn, a9, b1, b2 int32
	var do, dp, ba, b3, dq, dr, b4, ai, b5, bb, ds, b6, dt, du, bc, dv int32
	var O, dw, b7, bd, dx, dy, dz, dA, dB, dC, dD, be, dE, dF, dG, b8 int32
	var dH, P, dI, aj, dJ, bf, Q, dK, bg, b9, dL, dM, bh, ca, dN, dO int32
	var bi, cb, dP, dQ, cc, ak, bj, bk, cd, dR, dS, r, dT, dU, dV, al int32
	var am, an, ao, ap, aq, ar, as, at, au, dW, dX, dY, dZ, d0, d1, g int32
	var d2, d3, d4 int32
	l = 0
	ce = m.G1
	if ce == 2 {
		goto k
	}
	h = l0
	e = l1
	av = l2
	f = l3
	aw = l4
	bl = l
	bm = l
	bn = l
	bo = l
	ax = l
l:
	ct = m.G1
	if ct == 2 {
		goto m
	}
	s = l
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	R = av
	aA = aw
	S = bl
	t = bm
	T = bn
	u = bo
p:
	cD = m.G1
	if cD == 0 {
		goto q
	}
	bw = aA
	bx = T
	by = ax
r:
	n = R
	bz = bw
	v = S
	i = t
	j = bx
	w = by
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = m.G1
	if cE == 0 {
		goto t
	}
	V = bz
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	aG = n
	aH = V
	W = v
w:
	cM = m.G1
	bF = 0
	if base.B2i32(cM == bF)|base.B2i32(s == bF) != 0 {
		goto x
	}
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	bG = j
A:
	o = aG
	X = aH
	Y = W
	y = bG
d:
	cQ = m.G1
	if cQ == 0 {
		goto B
	}
	aM = X
	aN = Y
	aO = i
	aP = y
	aQ = w
C:
	cR = m.G1
	if cR == 0 {
		F = e
		G = o
		H = f
		I = aM
		J = aN
		K = aO
		L = aP
		N = aQ
		goto b
	}
	aa = o
	z = aM
	aR = aN
	aS = aO
	A = aP
	B = aQ
D:
	cS = m.G1
	if cS == 0 {
		goto E
	}
	bJ = aa
	bK = z
	bL = aR
	ac = aS
F:
	C = e
	bM = bJ
	bN = f
	D = bK
	ad = bL
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto H
	}
	E = bM
	ae = bN
I:
	cU = m.G1
	if cU == 0 {
		goto J
	}
	aW = ae
K:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	cX = m.G1
	if cX == 0 {
		goto N
	}
	bQ = D
O:
	af = aW
	p = bQ
f:
	cZ = m.G1
	if cZ == 0 {
		goto P
	}
	bT = C
	bU = E
	bV = ad
Q:
	F = bT
	G = bU
	H = af
	I = p
	J = bV
	K = ac
	L = A
	N = B
b:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	aX = F
	aY = G
	aZ = H
	ah = I
	a0 = J
	a1 = K
	a2 = L
	a3 = N
S:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(s == 2) != 0 {
		goto T
	}
	P = h
U:
	dI = m.G1
	if dI == 0 {
		goto V
	}
W:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(s == 3) != 0 {
		goto X
	}
Y:
	dV = m.G1
	if dV == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
k:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 40
	ci = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	co = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = cj
	e = cs
	av = ck
	f = cl
	aw = cm
	bl = cn
	bm = co
	bn = cp
	bo = cq
	ax = cr
	goto l
c:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = au
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = at
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 40
	m.StepsLeft = b
	return
m:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	s = cz
	goto n
o:
	cB = m.G0
	ay = 16
	bp = cB - ay
	m.G0 = bp
	az = *(*int32)(unsafe.Add(a, _consts[70]))
	bq = 524287
	br = 20
	bs = az + aw&bq*br
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+ay))))
	bu = az + av&bq*br
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bu+ay))))
	R = bu
	aA = bt
	S = az
	t = bs
	T = base.B2i32(bt == cC)
	u = bp
	goto p
q:
	if T != 0 {
		aa = R
		z = aA
		aR = S
		aS = t
		A = T
		B = ax
		goto D
	}
	aB = t + 12
	U = *(*int32)(unsafe.Add(a, uint32(aB)))
	bv = base.B2i32(U == 524287)
	if U == 524287 {
		F = e
		G = R
		H = f
		I = bv
		J = S
		K = t
		L = U
		N = aB
		goto b
	}
	bw = bv
	bx = U
	by = aB
	goto r
t:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(i+18))))
	V = base.B2i32(cF != 1)
	goto u
v:
	if V != 0 {
		o = n
		X = V
		Y = v
		y = j
		goto d
	}
	bA = 4
	aC = *(*int32)(unsafe.Add(a, uint32(i+bA)))
	cH = *(*int32)(unsafe.Add(a, uint32(n+bA)))
	if aC != cH {
		goto aa
	}
	x = n
ab:
	bC = 16
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(x+bC))))
	bD = 2
	bE = 4
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(i+bC))))
	k = *(*int32)(unsafe.Add(a, uint32(cK<<(uint(bD)%32)+f-bE)))
	*(*int32)(unsafe.Add(a, uint32(cJ<<(uint(bD)%32)+e-bE))) = k
	cL = base.B2i32(k == 0)
	if k == 0 {
		o = x
		X = cL
		Y = k
		y = j
		goto d
	}
	aF = k & 3
	if aF != 0 {
		o = x
		X = aF
		Y = k
		y = j
		goto d
	}
	aG = x
	aH = aF
	W = k
	goto w
aa:
	bB = n
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	if aD == 524287 {
		aX = e
		aY = aD
		aZ = f
		ah = aC
		a0 = v
		a1 = i
		a2 = j
		a3 = w
		goto S
	}
	aE = v + aD&524287*20
	cI = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	if cI != aC {
		bB = aE
		goto ac
	}
	x = aE
	goto ab
x:
	m.StepsLeft = b - 1
	Fn2819(m, h, W)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		al = h
		am = e
		an = aG
		ao = f
		ap = aH
		aq = W
		ar = i
		as = j
		at = w
		au = 0
		goto c
	}
	goto y
z:
	cP = *(*int32)(unsafe.Add(a, uint32(w)))
	bG = cP
	goto A
B:
	aI = *(*int32)(unsafe.Add(a, _consts[70]))
	aJ = 524287
	aK = aI + y&aJ*20
	aL = aK + 12
	Z = *(*int32)(unsafe.Add(a, uint32(aL)))
	bH = base.B2i32(Z != aJ)
	if Z != aJ {
		n = o
		bz = bH
		v = aI
		i = aK
		j = Z
		w = aL
		goto s
	}
	aM = bH
	aN = aI
	aO = aK
	aP = Z
	aQ = aL
	goto C
E:
	if z == 0 {
		F = e
		G = aa
		H = f
		I = z
		J = aR
		K = aS
		L = A
		N = B
		goto b
	}
	aT = z << 2
	if aT != 0 {
		goto ad
	}
ae:
	aU = aa + 16
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	bI = base.B2i32(ab == 0)
	if ab == 0 {
		F = e
		G = bI
		H = f
		I = ab
		J = aT
		K = aU
		L = A
		N = B
		goto b
	}
	bJ = bI
	bK = ab
	bL = 0
	ac = aU
	goto F
ad:
	base.MemoryCopy(m, e, f, aT)
	goto ae
H:
	bO = *(*int32)(unsafe.Add(a, uint32(C)))
	E = bO
	ae = base.B2i32(bO == 0)
	goto I
J:
	if ae != 0 {
		af = ae
		p = D
		goto f
	}
	aV = E & 3
	if aV != 0 {
		af = aV
		p = D
		goto f
	}
	aW = aV
	goto K
L:
	m.StepsLeft = b - 1
	Fn2819(m, h, E)
	a = m.M
	b = m.StepsLeft
	bP = 1
	cW = m.G1
	if cW == bP {
		al = h
		am = C
		an = E
		ao = aW
		ap = D
		aq = ad
		ar = ac
		as = A
		at = B
		au = bP
		goto c
	}
	goto M
N:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	bQ = cY
	goto O
P:
	bR = C + 4
	ag = ad + 1
	bS = base.B2i32(uint32(ag) < uint32(p&255))
	if uint32(ag) < uint32(p&255) {
		C = bR
		bM = bS
		bN = af
		D = p
		ad = ag
		goto G
	}
	bT = bR
	bU = bS
	bV = ag
	goto Q
R:
	m.G0 = u + 16
	m.StepsLeft = b
	return
T:
	a4 = 0
	c2 = m.G1
	if c2 == 2 {
		goto af
	}
	c = ah
	bW = a4
	bX = a4
ag:
	da = m.G1
	if da == 2 {
		goto ah
	}
	bY = a4
ai:
	dh = m.G1
	if dh == 0 {
		goto aj
	}
	a6 = bW
	q = bX
ak:
	dj = m.G1
	if dj == 0 {
		goto al
	}
	a7 = a6
am:
	dl = m.G1
	if dl == 0 {
		goto an
	}
	bb = a7
ao:
	ds = m.G1
	b6 = 0
	if base.B2i32(ds == b6)|base.B2i32(bY == b6) != 0 {
		goto ap
	}
	bc = c
aq:
	dv = m.G1
	if dv == 0 {
		bd = bc
		goto g
	}
	O = bc
e:
	dw = m.G1
	if dw != 0 {
		goto ar
	}
	b7 = O<<4 | 15
as:
	bd = b7
g:
	dx = m.G1
	if dx == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		al = h
		am = aX
		an = aY
		ao = aZ
		ap = ah
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = 2
		goto c
	}
	P = b8
	goto U
af:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(a5)))
	c8 = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	c = c7
	bW = c9
	bX = c8
	goto ag
au:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(be))) = c
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = q
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	b8 = 0
	goto h
ah:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	bY = dg
	goto ai
aj:
	di = m.G0
	bZ = di - 16
	m.G0 = bZ
	a6 = base.B2i32(uint32(c) < 175)
	q = bZ
	goto ak
al:
	if a6 != 0 {
		bd = c
		goto g
	}
	dk = *(*int32)(unsafe.Add(a, _consts[72]))
	a7 = base.B2i32(uint32(dk) <= uint32(c))
	goto am
an:
	if a7 != 0 {
		O = c
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = a8
	b0 = a8 + 20
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(a8+16))))
	if dm&1 == 0 {
		goto av
	}
	a9 = b0
aw:
	b1 = 0
	b2 = int32(uint32(c) >> 9)
	do = *(*int32)(unsafe.Add(a, uint32(a9)))
	if uint32(do) <= uint32(b2) {
		ai = b1
		goto i
	}
	dp = *(*int32)(unsafe.Add(a, uint32(a9+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(dp+b2<<2)))
	if ba == 0 {
		ai = b1
		goto i
	}
	b3 = ba + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(ba+16))))
	if dq&1 != 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = dr
ay:
	ai = b4 + c&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	if ai == 0 {
		O = c
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if b5 == 0 {
		O = c
		goto e
	}
	bb = b5
	goto ao
av:
	dn = *(*int32)(unsafe.Add(a, uint32(b0)))
	a9 = dn
	goto aw
ax:
	b4 = b3
	goto ay
ap:
	m.StepsLeft = b - 1
	dt = Fn6285(m, bb)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		goto au
	}
	bc = dt
	goto aq
ar:
	b7 = O
	goto as
at:
	m.G0 = q + 16
	b8 = bd
	goto h
V:
	aj = 0
	dJ = m.G0
	bf = dJ - 16
	if 174 < uint32(P) {
		goto az
	}
	Q = P
aA:
	if Q == 0 {
		r = aj
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, _consts[72]))
	if uint32(dK) <= uint32(Q) {
		r = aj
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = bg
	b9 = bg + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(bg+16))))
	if dL&1 == 0 {
		goto aB
	}
	bh = b9
aC:
	ca = int32(uint32(Q) >> 9)
	dN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if uint32(dN) <= uint32(ca) {
		ak = aj
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(dO+ca<<2)))
	if bi == 0 {
		ak = aj
		goto j
	}
	cb = bi + 20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bi+16))))
	if dP&1 != 0 {
		goto aD
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = dQ
aE:
	ak = cc + Q&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bf + 12
	bj = 0
	if ak == bj {
		r = bj
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if bk == 0 {
		r = bj
		goto a
	}
	cd = bk + 16
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+1)))
	if dR&32 == 0 {
		r = cd
		goto a
	}
	dS = *(*int32)(unsafe.Add(a, uint32(cd)))
	r = dS
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	goto W
az:
	Q = int32(uint32(P) >> 4)
	goto aA
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(b9)))
	bh = dM
	goto aC
aD:
	cc = cb
	goto aE
X:
	m.StepsLeft = b - 1
	Fn2365(m, 16807338, u)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		al = P
		am = aX
		an = aY
		ao = aZ
		ap = ah
		aq = a0
		ar = a1
		as = a2
		at = a3
		au = 3
		goto c
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, be, bf, bg, bh, bi, b, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, f, k, v, ak, al int32
	var am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, bD int32
	var bE, bF, bG, bH, bI, bJ, aB, bK, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var w, x, aK, G, H, I, J, K, L, aL, aM, h, g, N, O, l int32
	var n, P, bL, bM, y, bN, bO, bP, bQ, bR, o, p, Q, bS, aN, aO int32
	var bT, aP, bU, R, S, z, i, bV, aQ, aR, aS, bW, bX, bY, bZ, A int32
	var j, B, q, b0, aT, b1, b2, r, b3, aU, aV, b4, C, aW, aX, aY int32
	var aZ, s, t, u, D, b5, a0, a1, a2, T, b6, U, V, W, X, Y int32
	var b7, a3, Z, a4, a5, a6, a7, a8, b8, a9, E, aa, ab, ac, ad, ae int32
	var b9, af, ag, ah, F, ai, aj, ca, ba, bb, bc, bd, cb, cc, cd, ce int32
	var cf, cg, c, ch, ci, cj int32
	d = 0
	be = m.G1
	if be == 2 {
		goto e
	}
	f = l0
	k = l1
	v = l2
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
	ax = d
	ay = d
	az = d
	aA = d
f:
	bD = m.G1
	if bD == 2 {
		goto g
	}
	aB = d
h:
	bK = m.G1
	if bK == 0 {
		goto i
	}
	aH = an
	aI = ao
	aJ = aq
	w = at
	x = au
	aK = av
	G = aw
	H = ax
	I = ay
	J = az
	K = aA
j:
	L = ak
	aL = al
	aM = am
	h = aH
	g = aI
	N = ap
	O = aJ
	l = ar
	n = as
	P = aK
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bL = m.G1
	if bL == 0 {
		goto l
	}
	p = aL
	Q = aM
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	R = L
	S = Q
	z = N
	i = O
o:
	bV = m.G1
	if bV == 0 {
		goto p
	}
	A = R
	j = z
	B = l
	q = n
q:
	b0 = m.G1
	aT = 0
	if base.B2i32(b0 == aT)|base.B2i32(aB == aT) != 0 {
		goto r
	}
	r = B
s:
	b3 = m.G1
	if b3 != 0 {
		goto t
	}
	aU = -2
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	b4 = base.B2i32(aV != q&255)
	if aV != q&255 {
		E = aU
		aa = g
		ab = j
		ac = i
		ad = r
		ae = b4
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	aW = base.B2i32(C != j)
	if C != j {
		E = aU
		aa = g
		ab = aW
		ac = i
		ad = r
		ae = C
		goto b
	}
	aX = aW
	aY = C
	aZ = base.B2i32(r == 0)
u:
	s = aX
	t = r
	u = aY
	D = aZ
c:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	U = D
	V = s
	W = i
	X = t
	Y = u
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	a3 = U
	Z = g
	a4 = V
	a5 = W
	a6 = X
	a7 = Y
y:
	if Z != 0 {
		goto z
	}
	a8 = p
A:
	b8 = m.G1
	if b8 != 0 {
		goto B
	}
	a9 = a8
C:
	E = a9
	aa = Z
	ab = a4
	ac = a5
	ad = a6
	ae = a7
b:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
	af = E
	ag = aa
	ah = ab
	F = ac
	ai = ad
	aj = ae
d:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 80
	bi = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	br = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	by = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bj
	k = bC
	v = bk
	ak = bl
	al = bm
	am = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	ar = bt
	as = bs
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = by
	ay = bz
	az = bA
	aA = bB
	goto f
F:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 80
	m.StepsLeft = e
	return 0
g:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = bJ
	goto h
i:
	aC = -1
	aD = f + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = f + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = int32(int64(aC<<(uint(aE)%32))^int64(aC)) & k
	aI = aG
	aJ = aE
	w = f + 16
	x = f + 3
	aK = k
	G = aD
	H = f + 2
	I = f + 8
	J = aF
	K = aG
	goto j
l:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	y = int32(int64(g) + int64(int32(12)<<(uint(bM)%32)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	switch bN {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y+h<<2)))
	o = bR
a:
	p = o
	Q = base.B2i32(uint32(o) < 2)
	goto m
I:
	bQ = *(*int32)(unsafe.Add(a, uint32(y+h<<2)))
	o = bQ
	goto a
H:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(y+h<<1))))
	o = bP
	goto a
G:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(y+h))))
	o = bO
	goto a
n:
	if Q != 0 {
		U = L
		V = N
		W = O
		X = l
		Y = n
		goto w
	}
	aN = 12
	aO = K + p*aN
	bT = *(*int32)(unsafe.Add(a, uint32(aO-24)))
	aP = f + aN
	bU = *(*int32)(unsafe.Add(a, uint32(aP)))
	R = aO
	S = bU
	z = base.B2i32(bT == k)
	i = aP
	goto o
p:
	aQ = 0
	if z == aQ {
		s = z
		t = l
		u = n
		D = aQ
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(R-20)))
	aS = base.B2i32(aR != v)
	if aS == 0 {
		s = aS
		t = l
		u = n
		D = 1
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	A = aR
	j = bX
	B = bZ
	q = bW
	goto q
r:
	m.StepsLeft = e - 1
	b1 = m.T0[B].(func(*base.Module, int32, int32) int32)(m, v, A)
	a = m.M
	e = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto F
	}
	r = b1
	goto s
t:
	aX = j
	aY = q
	aZ = A
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if S != a0 {
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a2 = base.B2i32(g != a1)
	T = (a2 | D) & 1
	if T != 0 {
		a3 = T
		Z = a2
		a4 = s
		a5 = a0
		a6 = t
		a7 = u
		goto y
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	af = T
	ag = a1
	ah = s
	F = b6
	ai = t
	aj = u
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if p != 0 {
		af = U
		ag = g
		ah = V
		F = W
		ai = X
		aj = Y
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	a8 = -2
	goto A
B:
	a9 = a3
	goto C
D:
	m.StepsLeft = e
	return E
E:
	ba = int32(uint32(P) >> 11)
	bb = ba + h*5 + 1
	bc = -1
	bd = int32(int64(bc<<(uint(F)%32)) ^ int64(bc))
	L = af
	aL = bd
	aM = bb
	h = bb & bd
	g = ag
	N = ah
	O = F
	l = ai
	n = aj
	P = ba
	goto k
}
func Fn5822(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bn, bo, bp, bq, br, n, bs, bt, bu, bv, bw, b, ag, ah, ai int32
	var aj, bx, by, bz, bA, bB, bC, bD, y, bE, bF, ak, al, am, bG, k int32
	var g, z, d, bH, bI, an, ao, l, ap, aq, bJ, ar, bK, A, bL, O int32
	var as, at, au, P, av, bM, aw, o, p, Q, q, bN, R, bO, ax, ay int32
	var bP, bQ, az, aA, aB, bR, r, e, bS, bT, bU, bV, B, aC, C, aD int32
	var bW, aE, aF, aG, D, bX, aH, aI, E, aJ, bY, F, G, j, bZ, b0 int32
	var aK, H, h, b1, aL, b2, b3, I, b4, aM, s, S, T, b5, b6, aN int32
	var b7, U, b8, J, K, b9, V, aO, aP, aQ, ca, aR, cb, aS, aT, aU int32
	var t, u, W, v, cc, X, cd, aV, aW, ce, cf, aX, aY, aZ, cg, w int32
	var f, ch, ci, cj, ck, L, a0, N, a1, cl, a2, a3, a4, Y, cm, a5 int32
	var cn, co, cp, a6, a7, a8, a9, ba, bb, cq, cr, Z, cs, bc, bd, be int32
	var bf, bg, bh, bi, ct, bj, bk, bl, bm, cu, cv, aa, cw, cx, cy, ab int32
	var ac, ad, ae, af, cz, cA, cB, cC, cD, cE, x, cF, cG, cH int32
	var cI, cJ int64
	i = 0
	bn = m.G1
	if bn == 2 {
		goto h
	}
	b = l0
	ag = i
	ah = i
	ai = i
	aj = i
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	y = i
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	k = ag
	g = ah
	z = ai
	d = aj
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	l = z
	ap = i
	aq = i
o:
	bJ = m.G1
	if bJ == 0 {
		goto p
	}
	F = k
	G = g
	j = l
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	H = F
	h = G
s:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(y == aL) != 0 {
		goto t
	}
	I = H
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
	S = I
	T = h
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(y == 1) != 0 {
		goto x
	}
	U = S
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
A:
	J = U
	K = T
c:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	a6 = J
	a7 = K
	a8 = j
C:
	a9 = a6
	ba = a7
	bb = a8
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	bd = b
	be = a9
F:
	bf = bd
	bg = be
	bh = ba
	bi = bb
G:
	ct = m.G1
	if ct == 0 {
		goto H
	}
	bj = bf
	bk = bg
	bl = bh
	bm = bi
I:
	cu = m.G1
	if cu == 0 {
		goto J
	}
	aa = bj
K:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(y == 2) != 0 {
		goto L
	}
M:
	cy = m.G1
	if cy == 0 {
		goto N
	}
	m.StepsLeft = c
	return
h:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b = bs
	ag = bt
	ah = bw
	ai = bu
	aj = bv
	goto i
d:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = af
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ad
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	m.StepsLeft = c
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	y = bD
	goto k
l:
	bF = m.G0
	ak = bF - 32
	m.G0 = ak
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	am = int32(1) << (uint(al) % 32)
	bG = *(*int32)(unsafe.Add(a, uint32(b+16)))
	k = am
	g = al
	z = base.B2i32(am == bG)
	d = ak
	goto m
n:
	if z == 0 {
		goto O
	}
P:
	an = b + 12
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	l = ao
	ap = an
	aq = base.B2i32(uint32(ao) < 4)
	goto o
O:
	bI = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if bI != -1 {
		bf = b
		bg = k
		bh = g
		bi = z
		goto G
	}
	goto P
p:
	if aq == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	if uint32(g) < 5 {
		O = k
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(g<<3)+uint32(_consts[74])))
	A = bK << 2
	if A == 0 {
		O = A
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b+20)))
	base.MemoryFill(m, int32(int64(bL)+int64(int32(12)<<(uint(g)%32))), int32(0), A)
	O = A
g:
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(as) < uint32(at) {
		goto S
	}
T:
	a9 = O
	ba = g
	bb = l
	goto D
U:
	D = ar - 1
	if 134217728 <= uint32(D) {
		bj = b
		bk = D
		bl = g
		bm = l
		goto I
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bX
	aH = 32 - base.I32_clz(D)
	aI = 2
	if uint32(aI) < uint32(aH) {
		goto V
	}
	E = aI
W:
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(E)
	aJ = E << 3
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+uint32(_consts[75]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+9)) = uint16(bY)
	F = base.B2i32(uint32(D) < 16)
	G = aJ
	j = int32(12) << (uint(E) % 32)
	goto q
Q:
	ar = l << 1
	if base.B2i32(uint32(ar) <= uint32(k))&base.B2i32(uint32(k) < uint32(l<<2)) == 0 {
		goto U
	}
	goto R
S:
	au = b + 20
	P = *(*int32)(unsafe.Add(a, uint32(au)))
	av = b + 2
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	o = int32(int64(P) + int64(int32(12)<<(uint(aw)%32)))
	p = 0
	Q = as
X:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	q = P + Q*12
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if bN != -1 {
		goto Y
	}
	aF = p
Z:
	aG = Q + 1
	if aG != at {
		p = aF
		Q = aG
		goto X
	}
	goto T
Y:
	R = P + p*12
	if q != R {
		goto aa
	}
ab:
	if base.B2i32(uint32(aw) < 5)|base.B2i32(o == 0) != 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	ay = -1
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = az
	aB = az
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 5 <= uint32(ax) {
		goto ad
	}
	r = 0
ae:
	e = aA & int32(int64(ay<<(uint(bP)%32))^int64(ay))
	switch bQ {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	default:
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r+e<<2)))
	B = bV
e:
	if 2 <= uint32(B) {
		goto ai
	}
	C = p + 2
	switch bM {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = C
a:
	aD = b + 12
	bW = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bW + aE
	aF = p + aE
	goto Z
aa:
	bO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bO
	cI = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(R))) = cI
	goto ab
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(au)))
	r = int32(int64(bR) + int64(int32(12)<<(uint(ax)%32)))
	goto ae
ah:
	bU = *(*int32)(unsafe.Add(a, uint32(r+e<<2)))
	B = bU
	goto e
ag:
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(r+e<<1))))
	B = bT
	goto e
af:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	B = bS
	goto e
ai:
	aC = int32(uint32(aB) >> 11)
	aA = aC + e*5 + 1
	aB = aC
	goto ac
al:
	*(*int32)(unsafe.Add(a, uint32(o+e<<2))) = C
	goto a
ak:
	*(*uint16)(unsafe.Add(a, uint32(o+e<<1))) = uint16(C)
	goto a
aj:
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(C)
	goto a
V:
	E = aH
	goto W
r:
	if F != 0 {
		S = F
		T = G
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[74])))
	aK = b0 << 2
	H = aK + j
	h = aK
	goto s
t:
	m.StepsLeft = c - 1
	b2 = Fn2944(m, H)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ab = b
		ac = H
		ad = h
		ae = j
		af = 0
		goto d
	}
	I = b2
	goto u
v:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aM
	s = I + j
	if s == aM {
		J = s
		K = h
		goto c
	}
	if h == 0 {
		J = s
		K = h
		goto c
	}
	base.MemoryFill(m, s, int32(0), h)
	J = s
	K = h
	goto c
x:
	m.StepsLeft = c - 1
	b6 = Fn2944(m, j)
	a = m.M
	c = m.StepsLeft
	aN = 1
	b7 = m.G1
	if b7 == aN {
		ab = b
		ac = S
		ad = T
		ae = j
		af = aN
		goto d
	}
	U = b6
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto A
B:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+11)) = uint8(V)
	aO = d + 8
	aP = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aQ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(aP) < uint32(aQ) {
		goto am
	}
an:
	Y = b + 20
	cm = *(*int32)(unsafe.Add(a, uint32(Y)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if !(5 <= uint32(a5)) {
	}
	m.StepsLeft = c - 1
	Fn2967(m, cm)
	a = m.M
	c = m.StepsLeft
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cn)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+9)))
	*(*uint16)(unsafe.Add(a, uint32(b+1))) = uint16(co)
	cp = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(Y))) = cp
	a6 = V
	a7 = Y
	a8 = a5
	goto C
am:
	ca = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aR = d + 10
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aT = d + 28
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	t = int32(int64(aU) + int64(int32(12)<<(uint(aS)%32)))
	u = V
	W = aP
ao:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	v = ca + W*12
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if cc != -1 {
		goto ap
	}
	a3 = u
aq:
	a4 = W + 1
	if a4 != aQ {
		u = a3
		W = a4
		goto ao
	}
	goto an
ap:
	X = aU + u*12
	if v != X {
		goto ar
	}
as:
	if base.B2i32(uint32(aS) < 5)|base.B2i32(t == 0) != 0 {
		goto b
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	aW = -1
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	aY = aX
	aZ = aX
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if 5 <= uint32(aV) {
		goto au
	}
	w = 0
av:
	f = aY & int32(int64(aW<<(uint(ce)%32))^int64(aW))
	switch cf {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	default:
	}
	ck = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	L = ck
f:
	if 2 <= uint32(L) {
		goto az
	}
	N = u + 2
	switch cb {
	case 0:
		goto aA
	case 1:
		goto aB
	case 2:
		goto aC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = N
b:
	a1 = d + 20
	cl = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cl + a2
	a3 = u + a2
	goto aq
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = cd
	cJ = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(X))) = cJ
	goto as
au:
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	w = int32(int64(cg) + int64(int32(12)<<(uint(aV)%32)))
	goto av
ay:
	cj = *(*int32)(unsafe.Add(a, uint32(w+f<<2)))
	L = cj
	goto f
ax:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(w+f<<1))))
	L = ci
	goto f
aw:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f+w))))
	L = ch
	goto f
az:
	a0 = int32(uint32(aZ) >> 11)
	aY = a0 + f*5 + 1
	aZ = a0
	goto at
aC:
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = N
	goto b
aB:
	*(*uint16)(unsafe.Add(a, uint32(t+f<<1))) = uint16(N)
	goto b
aA:
	*(*uint8)(unsafe.Add(a, uint32(f+t))) = uint8(N)
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = cr
	Z = b + 3
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bc = cs + 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(bc)
	bd = Z
	be = bc
	goto F
H:
	m.G0 = d + 32
	m.StepsLeft = c
	return
J:
	cv = *(*int32)(unsafe.Add(a, _consts[17]))
	aa = cv
	goto K
L:
	m.StepsLeft = c - 1
	Fn2345(m, aa, 16847558, 0)
	a = m.M
	c = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ab = aa
		ac = bk
		ad = bl
		ae = bm
		af = 2
		goto d
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, bb, bc, bd, be, bf, b, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, by, f, k, u, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, bz, bA, bB int32
	var bC, bD, bE, bF, ax, bG, ay, az, aA, aB, aC, aD, aE, aF, aG, v int32
	var w, F, G, H, I, J, aH, aI, g, h, K, L, l, n, N, bH int32
	var bI, x, bJ, bK, bL, bM, bN, o, y, O, bO, aJ, aK, bP, aL, bQ int32
	var P, Q, i, z, bR, aM, aN, aO, bS, bT, bU, bV, A, j, B, p int32
	var bW, aP, bX, bY, q, bZ, aQ, aR, b0, C, aS, aT, aU, aV, r, s int32
	var t, D, b1, aW, aX, aY, aZ, b2, R, S, T, U, V, b3, a0, W int32
	var a1, a2, a3, a4, a5, b4, a6, X, Y, Z, aa, ab, ac, b5, ad, E int32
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
	aE = ak
	aF = al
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
	h = aE
	K = aF
	L = am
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
	i = K
	z = L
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
		Y = h
		Z = i
		aa = j
		ab = q
		ac = b0
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = base.B2i32(C != j)
	if C != j {
		X = aQ
		Y = h
		Z = i
		aa = aS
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
	S = i
	T = r
	U = s
	V = t
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	a0 = R
	W = h
	a1 = S
	a2 = T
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
	Y = W
	Z = a1
	aa = a2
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
	ak = bm
	al = bl
	am = bn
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
	ay = -1
	az = f + 1
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	aB = f + 20
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = int32(int64(ay<<(uint(aA)%32))^int64(ay)) & k
	aE = aC
	aF = aA
	aG = k
	v = f + 16
	w = f + 3
	F = az
	G = f + 2
	H = f + 8
	I = aB
	J = aC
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
	i = aL
	z = base.B2i32(bP == k)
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
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	A = aN
	j = bS
	B = bV
	p = bT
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
		W = aY
		a1 = aW
		a2 = r
		a3 = s
		a4 = t
		goto y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = aX
	E = b2
	ae = r
	af = s
	ag = t
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if R != 0 {
		ad = h
		E = S
		ae = T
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
	h = ad
	K = E
	L = ae
	l = af
	n = ag
	N = a9
	goto k
}
func Fn5875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aS, aT, aU, aV, aW, f, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, b, k, D, e, ad, ae, E, F, G, H, a7, a8, a9, ba, bb int32
	var bc, bd, I, be, J, af, ag, d, l, p, q, bf, ah, K, L, ai int32
	var bg, N, aj, bh, bi, ak, O, bj, bk, al, bl, P, am, an, n, Q int32
	var R, bm, ao, r, bn, bo, bp, bq, br, s, bs, bt, bu, bv, j, ap int32
	var aq, ar, bw, bx, by, bz, bA, bB, bC, t, bD, bE, as, bF, S, h int32
	var bG, at, u, bH, au, T, bI, av, bJ, bK, v, bL, bM, aw, bN, U int32
	var bO, ax, ay, bP, bQ, bR, V, W, X, bS, bT, bU, bV, bW, bX, w int32
	var bY, bZ, b0, az, b1, o, b2, Y, b3, x, y, z, Z, b4, b5, aA int32
	var aB, aa, b6, aC, aD, A, ab, b7, aE, b8, b9, aF, ca, aG, ac, cb int32
	var cc, cd, ce, cf, aH, cg, aI, aJ, B, C, ch, aK, aL, aM, aN, aO int32
	var aP, aQ, ci, cj, ck, cl, cm, cn, g, co, cp, cq int32
	var aR int64
	i = 0
	aS = m.G1
	if aS == 2 {
		goto m
	}
	b = l0
	k = l1
	D = l2
	e = l3
	ad = i
	ae = i
	E = i
	F = i
	G = i
	H = i
n:
	a7 = m.G1
	if a7 == 2 {
		goto o
	}
	I = i
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	d = k
	l = D
	p = ad
	q = ae
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	n = p
	Q = q
	R = F
t:
	bm = m.G1
	ao = 0
	if base.B2i32(bm == ao)|base.B2i32(I == ao) != 0 {
		goto u
	}
	o = R
v:
	b2 = m.G1
	if b2 == 0 {
		goto w
	}
	y = n
	z = Q
	Z = E
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	aA = Z
	aB = G
	aa = H
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	A = z
	ab = aA
B:
	b7 = m.G1
	if ab != 0 {
		goto C
	}
	aE = 1
D:
	if aE != 0 {
		goto E
	}
	ac = A
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
d:
	cd = m.G1
	if cd == 0 {
		goto H
	}
e:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	aI = d
	aJ = y
J:
	B = aI
	C = aJ
a:
	ch = m.G1
	if ch == 0 {
		goto K
	}
L:
	m.StepsLeft = c
	return
m:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 40
	aW = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = aX
	k = a6
	D = aY
	e = aZ
	ad = a0
	ae = a1
	E = a2
	F = a3
	G = a4
	H = a5
	goto n
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aQ
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 40
	m.StepsLeft = c
	return
o:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	I = bd
	goto p
q:
	J = k + D
	if k < J {
		goto M
	}
	af = J
N:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	d = af
	l = J
	p = ag
	q = base.B2i32(ag&8192 == 0)
	goto r
M:
	af = k
	goto N
s:
	if q != 0 {
		am = q
		an = F
		goto g
	}
	ah = l + e
	K = 0
	L = base.B2i32(b&3 == K) & base.B2i32(b != K)
	if L == K {
		goto h
	}
	if p&31 != 26 {
		goto h
	}
	if p&131072 != 0 {
		goto O
	}
	ai = 1610612736
P:
	N = ai
Q:
	aj = 66584576
	if N&aj != aj {
		goto R
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(bh+16))))
	ak = bi
S:
	if ak-16 < ah {
		am = ah
		an = L
		goto g
	}
	O = b + 16
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if L != 0 {
		goto T
	}
U:
	if d == 0 {
		goto i
	}
	if d == 0 {
		goto i
	}
	base.MemoryCopy(m, O, bj, d)
i:
	al = d + O
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bl)
	P = 12
	if e < 2 {
		B = d
		C = P
		goto a
	}
	if e == 0 {
		B = d
		C = P
		goto a
	}
	base.MemoryFill(m, al, int32(0), e)
	B = d
	C = P
	goto a
g:
	n = b + 16
	Q = am
	R = an
	goto t
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = bg
	goto Q
O:
	ai = 1879048193
	goto P
R:
	ak = int32(uint32(N)>>17)&508 + 12
	goto S
T:
	bk = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk & -1073754113
	goto U
u:
	r = 0
	bn = m.G1
	if bn == 2 {
		goto V
	}
	j = l
	ap = r
	aq = r
	ar = r
W:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	t = r
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	S = ap
	h = aq
	aR = 0
aa:
	bG = m.G1
	if bG == 0 {
		goto ab
	}
	T = ar
ac:
	bI = m.G1
	av = 0
	if base.B2i32(bI == av)|base.B2i32(t == av) != 0 {
		goto ad
	}
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	v = T
ag:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(t == 1) != 0 {
		goto ah
	}
	U = j
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
	ax = U
	ay = v
ak:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(t == 2) != 0 {
		goto al
	}
am:
	bR = m.G1
	if bR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b1 = m.G1
	if b1 == 1 {
		aK = n
		aL = Q
		aM = E
		aN = R
		aO = G
		aP = H
		aQ = 0
		goto f
	}
	o = az
	goto v
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 16
	br = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	bt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = bs
	ap = bv
	aq = bt
	ar = bu
	goto W
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(w))) = V
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = S
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	az = 0
	goto j
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	t = bC
	goto Y
Z:
	bE = m.G0
	as = bE - 32
	m.G0 = as
	bF = *(*int32)(unsafe.Add(a, _consts[11]))
	S = bF
	h = as
	aR = base.I64_extend_i32_u(j)
	goto aa
ab:
	at = base.I32_wrap_i64(aR)
	u = e + at
	if uint32(at) <= uint32(u) {
		v = u
		goto ag
	}
	m.StepsLeft = c - 1
	bH = Fn2802(m)
	a = m.M
	c = m.StepsLeft
	if bH != 0 {
		ax = j
		ay = u
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	au = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	T = u
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2803(m, S, 16871853, h)
	a = m.M
	c = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		V = j
		W = T
		X = 0
		goto b
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	m.StepsLeft = c - 1
	bM = Fn2944(m, v)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bN = m.G1
	if bN == aw {
		V = j
		W = v
		X = aw
		goto b
	}
	U = bM
	goto ai
aj:
	m.G0 = h + 32
	az = U
	goto j
al:
	m.StepsLeft = c - 1
	Fn2804(m)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		V = ax
		W = ay
		X = 2
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if Y&8192 != 0 {
		goto ao
	}
	x = n
ap:
	if d == 0 {
		goto c
	}
	if x == 0 {
		goto c
	}
	if d == 0 {
		goto c
	}
	base.MemoryCopy(m, o, x, d)
c:
	y = x
	z = Y
	Z = base.B2i32(Y&1073754112 != 8192)
	goto x
ao:
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	x = b3
	goto ap
y:
	if Z != 0 {
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	aA = 1
	aB = b5
	aa = base.B2i32(uint32(z&532676608) < 12582912)
	goto z
A:
	if aa != 0 {
		goto d
	}
	aC = 127
	aD = int32(uint32(z)>>22) & aC
	A = aD
	ab = base.B2i32(aD != aC)
	goto B
C:
	aE = b7
	goto D
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(I == 1) != 0 {
		goto aq
	}
	aG = A
ar:
	ac = aG
	goto F
aq:
	m.StepsLeft = c - 1
	b9 = Fn1919(m, b)
	a = m.M
	c = m.StepsLeft
	aF = 1
	ca = m.G1
	if ca == aF {
		aK = y
		aL = A
		aM = ab
		aN = o
		aO = aB
		aP = aa
		aQ = aF
		goto f
	}
	aG = b9
	goto ar
G:
	if ac < 0 {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, _consts[37]))
	if !(cc <= ac&16777215) {
	}
as:
	goto d
H:
	m.StepsLeft = c - 1
	Fn2967(m, y)
	a = m.M
	c = m.StepsLeft
	goto e
I:
	if b == 0 {
		goto k
	}
	if b&3 != 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cf&-1074147329 | 8192
k:
	aH = d + o
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cg)
	if e < 2 {
		goto l
	}
	if e == 0 {
		goto l
	}
	base.MemoryFill(m, aH, int32(0), e)
l:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+16))) = o
	aI = l
	aJ = 20
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b+C))) = B
	goto L
}
func Fn5881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cg, ch, ci, cj, ck, h, cl, cm, cn, co, cp, cq, cr, cs, p int32
	var I, c, y, aU, ap, aV, aq, ct, cu, cv, cw, cx, cy, cz, q, cA int32
	var cB, aW, J, z, cC, cD, ar, aX, aY, aZ, as, f, A, K, d, cE int32
	var a0, r, cF, a1, at, cG, cH, cI, cJ, cK, s, cL, cM, cN, cO, cP int32
	var cQ, au, L, N, O, a2, a3, cR, cS, cT, cU, cV, cW, cX, av, cY int32
	var cZ, aw, a4, c0, c1, c2, P, Q, ax, c3, a5, a6, c4, c5, i, c6 int32
	var c7, a7, R, S, ay, c8, a8, a9, ba, c9, bb, bc, bd, be, da, bf int32
	var db, dc, bg, bh, bi, bj, dd, de, df, dg, dh, di, t, dj, dk, dl int32
	var bk, dm, j, dn, bl, do, dp, bm, bn, dq, T, U, dr, bo, V, ds int32
	var az, dt, du, dv, dw, dx, u, dy, dz, dA, dB, dC, dD, aA, W, X int32
	var Y, bp, bq, dE, dF, dG, dH, dI, dJ, dK, aB, dL, dM, aC, br, dN int32
	var dO, dP, Z, aa, aD, dQ, bs, bt, dR, dS, k, dT, dU, bu, ab, ac int32
	var aE, dV, bv, bw, bx, dW, by, bz, bA, bB, dX, bC, dY, dZ, bD, bE int32
	var bF, bG, d0, d1, d2, d3, d4, d5, v, d6, d7, d8, bH, bI, d9, w int32
	var ea, ad, eb, ae, ec, ed, ee, ef, eg, af, eh, ei, ej, ek, n, bJ int32
	var bK, bL, el, em, en, eo, ep, eq, er, ag, es, et, bM, eu, aF, g int32
	var ev, bN, ah, ew, bO, aG, ex, bP, ey, ez, ai, eA, eB, bQ, eC, aH int32
	var eD, bR, bS, eE, eF, eG, aI, aJ, aK, eH, eI, eJ, eK, eL, eM, aj int32
	var eN, eO, eP, bT, eQ, aL, eR, e, ak, al, eS, bU, eT, eU, eV, eW int32
	var eX, aM, eY, eZ, e0, o, am, bV, e1, e2, e3, e4, e5, e6, e7, aN int32
	var e8, e9, aO, bW, fa, fb, fc, an, B, fd, bX, fe, bY, ff, fg, aP int32
	var fh, aQ, bZ, fi, aR, fj, fk, b0, fl, b1, b2, b3, fm, fn, fo, fp int32
	var fq, fr, aS, fs, ft, fu, fv, fw, ao, fx, b4, fy, b5, fz, b6, b7 int32
	var fA, fB, b8, b9, fC, ca, cb, cc, cd, ce, fD, fE, aT, fF, fG, fH int32
	var C, D, E, F, G, H, fI, fJ, fK, fL, fM, fN, l, fO, fP, fQ int32
	var cf int64
	_ = fk
	x = 0
	cg = m.G1
	if cg == 2 {
		goto o
	}
	p = l0
	I = l1
	c = l2
	y = l3
	aU = x
	ap = x
	aV = x
	aq = x
p:
	ct = m.G1
	if ct == 2 {
		goto q
	}
	q = x
r:
	cA = m.G1
	if cA == 0 {
		goto s
	}
	J = aU
	z = aV
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	f = y
	A = J
	K = ap
	d = aq
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	r = K
x:
	cF = m.G1
	a1 = 0
	if base.B2i32(cF == a1)|base.B2i32(q == a1) != 0 {
		goto y
	}
	j = p
z:
	dn = m.G1
	if dn == 0 {
		goto A
	}
	T = j
	U = r
B:
	dr = m.G1
	if dr == 0 {
		goto C
	}
	V = A
D:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	w = T
F:
	ea = m.G1
	if ea == 0 {
		goto G
	}
	ad = V
H:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	aL = U
J:
	eR = m.G1
	if eR == 0 {
		goto K
	}
L:
	e = w
	ak = ad
	al = aL
g:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
N:
	fw = m.G1
	if fw == 0 {
		goto O
	}
	ca = e
	cb = f
	cc = ak
	cd = al
	ce = d
P:
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	aT = ca
R:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(q == 4) != 0 {
		goto S
	}
T:
	fH = m.G1
	if fH == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 32
	ck = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	p = cl
	I = cs
	c = cm
	y = cn
	aU = co
	ap = cp
	aV = cq
	aq = cr
	goto p
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = H
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = G
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 32
	m.StepsLeft = b
	return 0
q:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	q = cz
	goto r
s:
	cB = m.G0
	aW = cB - 16
	m.G0 = aW
	J = base.B2i32(c < 0)
	z = aW
	goto t
u:
	if J != 0 {
		ca = p
		cb = y
		cc = J
		cd = ap
		ce = aq
		goto P
	}
	if y == 0 {
		goto V
	}
	ar = y
W:
	aX = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	aY = aX + c + 16
	aZ = 24
	if uint32(aZ) < uint32(aY) {
		goto X
	}
	as = aZ
Y:
	f = ar
	A = as
	K = base.B2i32(base.B2i32(uint32(as) < 513) == 0)
	d = aX
	goto v
V:
	cD = *(*int32)(unsafe.Add(a, _consts[76]))
	ar = cD
	goto W
X:
	as = aY
	goto Y
w:
	if K != 0 {
		T = p
		U = K
		goto B
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = a0
	r = a0
	goto x
y:
	at = 0
	cG = m.G1
	if cG == 2 {
		goto Z
	}
	au = r
	L = p
	N = 5
	O = A
	a2 = at
	a3 = at
aa:
	cR = m.G1
	if cR == 2 {
		goto ab
	}
	av = at
ac:
	cY = m.G1
	if cY == 0 {
		goto ad
	}
	P = au
	Q = a2
	ax = a3
ae:
	c3 = m.G1
	a5 = 0
	if base.B2i32(c3 == a5)|base.B2i32(av == a5) != 0 {
		goto af
	}
	i = P
ag:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto ah
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if i&3 != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if R&31 != 26 {
		goto c
	}
	if R&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R & -131078
	a9 = R
	ba = a7
ai:
	c9 = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	bb = a9
	bc = ba
	bd = base.B2i32(c9&64 == 0)
aj:
	if bd != 0 {
		goto ak
	}
	be = 1
al:
	if be != 0 {
		goto am
	}
an:
	dc = m.G1
	if dc == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dm = m.G1
	if dm == 1 {
		C = p
		D = f
		E = A
		F = r
		G = d
		H = 0
		goto a
	}
	j = bk
	goto z
Z:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	au = cL
	L = cQ
	N = cM
	O = cN
	a2 = cO
	a3 = cP
	goto aa
i:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ax
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 24
	bk = 0
	goto h
ab:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	av = cX
	goto ac
ad:
	cZ = m.G0
	aw = cZ - 16
	m.G0 = aw
	a4 = 12
	c0 = *(*int32)(unsafe.Add(a, uint32(au+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+a4)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	P = c2
	Q = aw
	ax = aw + a4
	goto ae
af:
	a6 = 1
	m.StepsLeft = b - 1
	c4 = Fn2812(m, P, L, N, a6, O, ax)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a6 {
		bg = P
		bh = N
		bi = O
		bj = 0
		goto i
	}
	i = c4
	goto ag
ah:
	bb = N
	bc = O
	bd = L
	goto aj
c:
	S = int32(uint32(a7-12) >> 2)
	ay = 127
	c8 = base.B2i32(uint32(S) < uint32(ay))
	if uint32(S) < uint32(ay) {
		goto ap
	}
	a8 = ay
aq:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a8<<19 | 1610612736
	a9 = c8
	ba = S
	goto ai
ap:
	a8 = S
	goto aq
ak:
	be = c6
	goto al
am:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(av == 1) != 0 {
		goto ar
	}
as:
	goto an
ar:
	m.StepsLeft = b - 1
	Fn2813(m, i)
	a = m.M
	b = m.StepsLeft
	bf = 1
	db = m.G1
	if db == bf {
		bg = i
		bh = bb
		bi = bc
		bj = bf
		goto i
	}
	goto as
ao:
	m.G0 = Q + 16
	bk = i
	goto h
A:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(j+16))) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(j+12))) = bl
	if c != 0 {
		e = j
		ak = A
		al = r
		goto g
	}
	do = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if do == 1 {
		goto at
	}
	bn = 2097152
au:
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bn | dq&-3145729
	e = j
	ak = 2097152
	al = r
	goto g
at:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(f+71))))
	if dp&1 != 0 {
		goto av
	}
	bm = 1048576
aw:
	bn = bm
	goto au
av:
	bm = 2097152
	goto aw
C:
	bo = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bo
	V = bo
	goto D
E:
	az = 0
	dt = m.G1
	if dt == 2 {
		goto ax
	}
	aA = V
	W = T
	X = 8197
	Y = 24
	bp = az
	bq = az
ay:
	dE = m.G1
	if dE == 2 {
		goto az
	}
	aB = az
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	Z = aA
	aa = bp
	aD = bq
aC:
	dQ = m.G1
	bs = 0
	if base.B2i32(dQ == bs)|base.B2i32(aB == bs) != 0 {
		goto aD
	}
	k = Z
aE:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aF
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if k&3 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if ab&31 != 26 {
		goto d
	}
	if ab&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab & -131078
	bw = ab
	bx = bu
aG:
	dW = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	by = bw
	bz = bx
	bA = base.B2i32(dW&64 == 0)
aH:
	if bA != 0 {
		goto aI
	}
	bB = 1
aJ:
	if bB != 0 {
		goto aK
	}
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = 1
	d9 = m.G1
	if d9 == bI {
		C = T
		D = f
		E = V
		F = U
		G = d
		H = bI
		goto a
	}
	w = bH
	goto F
ax:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 24
	dx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aA = dy
	W = dD
	X = dz
	Y = dA
	bp = dB
	bq = dC
	goto ay
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bG
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aD
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 24
	bH = 0
	goto j
az:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aB = dK
	goto aA
aB:
	dM = m.G0
	aC = dM - 16
	m.G0 = aC
	br = 12
	dN = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+br)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	Z = dP
	aa = aC
	aD = aC + br
	goto aC
aD:
	bt = 1
	m.StepsLeft = b - 1
	dR = Fn2812(m, Z, W, X, bt, Y, aD)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bt {
		bD = Z
		bE = X
		bF = Y
		bG = 0
		goto k
	}
	k = dR
	goto aE
aF:
	by = X
	bz = Y
	bA = W
	goto aH
d:
	ac = int32(uint32(bu-12) >> 2)
	aE = 127
	dV = base.B2i32(uint32(ac) < uint32(aE))
	if uint32(ac) < uint32(aE) {
		goto aN
	}
	bv = aE
aO:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = bv<<19 | 1610612736
	bw = dV
	bx = ac
	goto aG
aN:
	bv = ac
	goto aO
aI:
	bB = dT
	goto aJ
aK:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aB == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn2813(m, k)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dY = m.G1
	if dY == bC {
		bD = k
		bE = by
		bF = bz
		bG = bC
		goto k
	}
	goto aQ
aM:
	m.G0 = aa + 16
	bH = k
	goto j
G:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = c
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 0
	ad = w + 16
	goto H
I:
	ae = 0
	ec = m.G1
	if ec == 2 {
		goto aR
	}
	n = c
	bJ = ae
	bK = ae
	bL = ae
aS:
	el = m.G1
	if el == 2 {
		goto aT
	}
	ag = ae
aU:
	es = m.G1
	if es == 0 {
		goto aV
	}
	aF = bJ
	g = bK
	cf = 0
aW:
	ev = m.G1
	if ev == 0 {
		goto aX
	}
	aG = bL
aY:
	ex = m.G1
	bP = 0
	if base.B2i32(ex == bP)|base.B2i32(ag == bP) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	ai = aG
a2:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(ag == 1) != 0 {
		goto a3
	}
	aH = n
a4:
	eD = m.G1
	if eD == 0 {
		goto a5
	}
	bR = aH
	bS = ai
a6:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(ag == 2) != 0 {
		goto a7
	}
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eQ = m.G1
	if eQ == 1 {
		C = w
		D = f
		E = ad
		F = U
		G = d
		H = 2
		goto a
	}
	aL = bT
	goto J
aR:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 16
	eg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(af)))
	ei = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(af)+12))
	n = eh
	bJ = ek
	bK = ei
	bL = ej
	goto aS
e:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = aK
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aI
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aF
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	bT = 0
	goto l
aT:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	ag = er
	goto aU
aV:
	et = m.G0
	bM = et - 32
	m.G0 = bM
	eu = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = eu
	g = bM
	cf = base.I64_extend_i32_u(n)
	goto aW
aX:
	bN = base.I32_wrap_i64(cf)
	ah = d + bN
	if uint32(bN) <= uint32(ah) {
		ai = ah
		goto a2
	}
	m.StepsLeft = b - 1
	ew = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		bR = n
		bS = ah
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(g+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	aG = ah
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2803(m, aF, 16871853, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		aI = n
		aJ = aG
		aK = 0
		goto e
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	eB = Fn2944(m, ai)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eC = m.G1
	if eC == bQ {
		aI = n
		aJ = ai
		aK = bQ
		goto e
	}
	aH = eB
	goto a4
a5:
	m.G0 = g + 32
	bT = aH
	goto l
a7:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		aI = bR
		aJ = bS
		aK = 2
		goto e
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL
	goto L
M:
	bU = 0
	eT = m.G1
	if eT == 2 {
		goto ba
	}
	o = e
	am = f
	bV = bU
bb:
	e1 = m.G1
	if e1 == 2 {
		goto bc
	}
	aN = bU
bd:
	e8 = m.G1
	if e8 == 0 {
		goto be
	}
	an = am
	B = bV
bf:
	fd = m.G1
	if B != 0 {
		goto bg
	}
	bX = 1
bh:
	if bX != 0 {
		goto bi
	}
	aQ = B
bj:
	bZ = 1
	fi = m.G1
	if fi != 0 {
		goto bk
	}
	aR = an<<(uint(bZ)%32) | bZ
bl:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aN == 1) != 0 {
		goto bm
	}
f:
	fv = m.G1
	if fv == 1 {
		C = e
		D = f
		E = ak
		F = al
		G = d
		H = 3
		goto a
	}
	goto N
ba:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aM)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	o = eY
	am = e0
	bV = eZ
	goto bb
m:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b3
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = b2
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	goto f
bc:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aN = e7
	goto bd
be:
	if am == 0 {
		goto bn
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(am+68)))
	aO = e9 & 16777215
	if 126 < uint32(aO) {
		goto bo
	}
	bW = aO
bp:
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fa&-532676609 | bW<<22
	goto f
bo:
	fb = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = fb | 532676608
	fc = *(*int32)(unsafe.Add(a, _consts[77]))
	an = aO
	B = fc
	goto bf
bn:
	bW = 0
	goto bp
bg:
	bX = fd
	goto bh
bi:
	fe = m.G1
	bY = 0
	if base.B2i32(fe == bY)|base.B2i32(aN == bY) != 0 {
		goto bq
	}
	aP = B
br:
	fh = m.G1
	if fh == 0 {
		goto bs
	}
bt:
	aQ = aP
	goto bj
bq:
	m.StepsLeft = b - 1
	ff = Fn6292(m, 16847122, 8)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		b1 = an
		b2 = B
		b3 = 0
		goto m
	}
	aP = ff
	goto br
bs:
	*(*int32)(unsafe.Add(a, _consts[77])) = aP
	goto bt
bk:
	aR = an
	goto bl
bm:
	m.StepsLeft = b - 1
	fk = Fn6853(m, o, aQ, aR)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	fl = m.G1
	if fl == b0 {
		b1 = aR
		b2 = aQ
		b3 = b0
		goto m
	}
	goto f
O:
	ao = e + 16
	fx = *(*int32)(unsafe.Add(a, uint32(e)))
	b4 = fx & 8192
	if I != 0 {
		goto bu
	}
	if b4 != 0 {
		goto bv
	}
	b6 = ao
bw:
	if c == 0 {
		goto b
	}
	base.MemoryFill(m, b6, int32(0), c)
b:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	b7 = e + 16
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if fA&32 != 0 {
		goto bx
	}
	b8 = b7
by:
	b9 = b8 + c
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(fC)
	if d < 2 {
		goto n
	}
	if d == 0 {
		goto n
	}
	base.MemoryFill(m, b9, int32(0), d)
n:
	m.G0 = z + 16
	m.StepsLeft = b
	return e
bu:
	if b4 != 0 {
		goto bz
	}
	b5 = ao
bA:
	if c == 0 {
		goto b
	}
	if c == 0 {
		goto b
	}
	base.MemoryCopy(m, b5, I, c)
	goto b
bz:
	fy = *(*int32)(unsafe.Add(a, uint32(ao)))
	b5 = fy
	goto bA
bv:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	b6 = fz
	goto bw
bx:
	fB = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = fB
	goto by
Q:
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	aT = fE
	goto R
S:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16936238, 0)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		C = aT
		D = cb
		E = cc
		F = cd
		G = ce
		H = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bQ, bR, bS, bT, bU, n, bV, bW, bX, bY, bZ, b0, b1, c, aK int32
	var aL, J, aM, K, o, b2, b3, b4, b5, b6, b7, b8, p, b9, ca, aN int32
	var aO, E, al, q, cb, cc, aP, aQ, L, cd, ce, N, am, cf, aR, an int32
	var cg, ch, ci, cj, ck, O, cl, cm, cn, co, e, F, P, aS, cp, cq int32
	var cr, cs, ct, cu, cv, ao, cw, cx, aT, r, aU, cy, cz, cA, cB, cC int32
	var cD, aV, aW, cE, cF, cG, ap, cH, aq, cI, cJ, aX, aY, cK, cL, cM int32
	var cN, cO, cP, Q, cQ, cR, cS, cT, cU, cV, aZ, u, R, cW, cX, f int32
	var G, ar, cY, a0, a1, S, T, cZ, a2, c0, c1, a3, c2, a4, U, c3 int32
	var a5, a6, c4, c5, as, a7, c6, a8, a9, ba, i, c7, bb, V, c8, W int32
	var c9, da, db, dc, dd, v, de, df, dg, dh, di, dj, at, X, Y, Z int32
	var bc, bd, dk, dl, dm, dn, do, dp, dq, au, dr, ds, av, be, dt, du int32
	var dv, aa, ab, aw, dw, bf, bg, dx, dy, j, dz, dA, bh, ac, ad, ax int32
	var dB, bi, bj, bk, dC, bl, bm, bn, bo, dD, bp, dE, dF, bq, br, bs int32
	var bt, dG, dH, dI, dJ, dK, dL, w, dM, dN, dO, bu, dP, g, dQ, ae int32
	var dR, af, dS, dT, dU, dV, dW, ag, dX, dY, dZ, d0, s, bv, bw, bx int32
	var d1, d2, d3, d4, d5, d6, d7, ah, d8, d9, by, ea, ay, h, eb, bz int32
	var ai, ec, bA, az, ed, bB, ee, ef, aj, eg, eh, bC, ei, aA, ej, bD int32
	var bE, ek, el, em, aB, aC, aD, en, eo, ep, eq, er, es, ak, et, eu int32
	var ev, bF, ew, H, ex, bG, ey, ez, aE, I, aF, aG, aH, aI, aJ, eA int32
	var bH, eB, eC, bI, bJ, d, bK, bL, bM, bN, eD, eE, eF, eG, k, eH int32
	var x, y, z, A, B, C, D, eI, eJ, eK, eL, eM, eN, t, eO, eP int32
	var eQ int32
	var bO, bP int64
	l = 0
	bQ = m.G1
	if bQ == 2 {
		goto p
	}
	c = l0
	aK = l
	aL = l
	J = l
	aM = l
	K = l
	o = l
q:
	b2 = m.G1
	if b2 == 2 {
		goto r
	}
	p = l
s:
	b9 = m.G1
	if b9 == 0 {
		goto t
	}
	E = aK
	al = aL
	q = aM
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	N = E
	am = al
w:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(p == aR) != 0 {
		goto x
	}
y:
	cU = m.G1
	if cU == 0 {
		goto z
	}
	u = N
	R = am
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	f = R
	G = J
	ar = K
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	S = u
	T = ar
E:
	cZ = m.G1
	if T != 0 {
		goto F
	}
	a2 = 1
G:
	if a2 != 0 {
		goto H
	}
	U = S
I:
	c3 = m.G1
	if c3 == 0 {
		goto J
	}
	a8 = U
	a9 = T
K:
	ba = a8
	i = a9
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	V = ba
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 2) != 0 {
		goto O
	}
	g = V
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	ae = G
R:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(p == 3) != 0 {
		goto S
	}
	H = o
T:
	ex = m.G1
	if ex == 0 {
		goto U
	}
	aF = g
	aG = f
	aH = ae
	aI = i
	aJ = H
V:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(p == 4) != 0 {
		goto W
	}
	bI = aF
X:
	bJ = c
	d = bI
	bK = aG
	bL = aH
	bM = aI
	bN = aJ
Y:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
aa:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(p == 5) != 0 {
		goto ab
	}
ac:
	k = d
a:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 28
	bU = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bV
	aK = b1
	aL = bW
	J = bX
	aM = bY
	K = bZ
	o = b0
	goto q
b:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = D
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = C
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return 0
r:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	p = b8
	goto s
t:
	ca = m.G0
	aN = ca - 16
	m.G0 = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aO
	al = base.B2i32(aO&256 == 0)
	q = aN
	goto u
v:
	if al == 0 {
		goto ae
	}
	cc = base.B2i32(c == 0)
	if c == 0 {
		L = cc
		goto d
	}
	aP = c & 3
	if aP != 0 {
		L = aP
		goto d
	}
	aQ = base.B2i32(E&31 != 26)
	if E&31 != 26 {
		L = aQ
		goto d
	}
	if E&127002 == 53274 {
		L = aQ
		goto d
	}
	k = c
	goto a
ae:
	k = c
	goto a
d:
	cd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if cd&67633150 != 0 {
		ce = 0
		*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(ce)
		N = q + 11
		am = L
		goto w
	}
	k = c
	goto a
x:
	an = 0
	cg = m.G1
	if cg == 2 {
		goto af
	}
	e = c
	F = 3480
	P = N
	aS = an
ag:
	cp = m.G1
	if cp == 2 {
		goto ah
	}
	ao = an
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	r = aS
	aU = an
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
am:
	cD = m.G1
	aV = 0
	if base.B2i32(cD == aV)|base.B2i32(ao == aV) != 0 {
		goto an
	}
ao:
	cF = m.G1
	if cF == 0 {
		goto g
	}
h:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	ap = F
aq:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(ao == 1) != 0 {
		goto ar
	}
g:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
i:
	cT = m.G1
	if cT == 1 {
		x = c
		y = N
		z = am
		A = J
		B = K
		C = o
		D = 0
		goto b
	}
	goto y
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(O)))
	cm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(O)+8))
	co = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e = cl
	F = cm
	P = cn
	aS = co
	goto ag
j:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aY
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = r
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	goto i
ah:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ao = cv
	goto ai
aj:
	cx = m.G0
	aT = cx - 16
	m.G0 = aT
	r = aT
	aU = base.B2i32(e == 0)
	goto ak
al:
	if aU != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz&30 != 2 {
		goto c
	}
	bO = *(*int64)(unsafe.Add(a, uint32(e+80)))
	if bO == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	cC = Fn1751(m, bO)
	a = m.M
	b = m.StepsLeft
	if cC == 0 {
		goto h
	}
c:
	goto am
at:
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	if cA != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cB = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	if cB != 0 {
		goto c
	}
	goto h
an:
	aW = 1
	m.StepsLeft = b - 1
	Fn6846(m, e, F, P, aW)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == aW {
		aX = F
		aY = 0
		goto j
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	ap = r + 4
	goto aq
ar:
	aq = 1
	m.StepsLeft = b - 1
	Fn6846(m, e, 3984, ap, aq)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aq {
		aX = ap
		aY = aq
		goto j
	}
	goto g
as:
	m.G0 = r + 16
	goto i
z:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if cV == 1 {
		aZ = *(*int32)(unsafe.Add(a, uint32(c)))
		u = aZ
		R = aZ & 8192
		goto A
	}
	k = c
	goto a
B:
	if R != 0 {
		aF = u
		aG = R
		aH = J
		aI = K
		aJ = o
		goto V
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = cX
	G = base.B2i32(uint32(u&532676608) < 12582912)
	ar = 1
	goto C
D:
	if G != 0 {
		ba = u
		i = ar
		goto L
	}
	a0 = 127
	a1 = int32(uint32(u)>>22) & a0
	S = a1
	T = base.B2i32(a1 != a0)
	goto E
F:
	a2 = cZ
	goto G
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(p == 1) != 0 {
		goto au
	}
	a4 = S
av:
	U = a4
	goto I
au:
	m.StepsLeft = b - 1
	c1 = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	c2 = m.G1
	if c2 == a3 {
		x = c
		y = S
		z = f
		A = G
		B = T
		C = o
		D = a3
		goto b
	}
	a4 = c1
	goto av
J:
	a5 = 0
	if U < a5 {
		as = a5
		goto k
	}
	a6 = U & 16777215
	c4 = *(*int32)(unsafe.Add(a, _consts[37]))
	if c4 <= a6 {
		as = 0
		goto k
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[38])))
	as = c5
k:
	a7 = as + 12
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = a7
	a9 = c6
	goto K
M:
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bb
	V = bb
	goto N
O:
	W = 0
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	at = V
	X = W
	Y = 8197
	Z = 24
	bc = W
	bd = W
ax:
	dk = m.G1
	if dk == 2 {
		goto ay
	}
	au = W
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	aa = at
	ab = bc
	aw = bd
aB:
	dw = m.G1
	bf = 0
	if base.B2i32(dw == bf)|base.B2i32(au == bf) != 0 {
		goto aC
	}
	j = aa
aD:
	dz = m.G1
	dA = m.G1
	if dA != 0 {
		goto aE
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	if j&3 != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac&31 != 26 {
		goto e
	}
	if ac&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ac & -131078
	bj = ac
	bk = bh
aF:
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	bl = bj
	bm = bk
	bn = base.B2i32(dC&64 == 0)
aG:
	if bn != 0 {
		goto aH
	}
	bo = 1
aI:
	if bo != 0 {
		goto aJ
	}
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dP = m.G1
	if dP == 1 {
		x = c
		y = V
		z = f
		A = G
		B = i
		C = o
		D = 2
		goto b
	}
	g = bu
	goto P
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 24
	dd = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	df = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	di = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	at = de
	X = dj
	Y = df
	Z = dg
	bc = dh
	bd = di
	goto ax
m:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bt
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = br
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aw
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
	bu = 0
	goto l
ay:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	au = dq
	goto az
aA:
	ds = m.G0
	av = ds - 16
	m.G0 = av
	be = 12
	dt = *(*int32)(unsafe.Add(a, uint32(at+28)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+be)))
	dv = *(*int32)(unsafe.Add(a, uint32(du+328)))
	aa = dv
	ab = av
	aw = av + be
	goto aB
aC:
	bg = 1
	m.StepsLeft = b - 1
	dx = Fn2812(m, aa, X, Y, bg, Z, aw)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == bg {
		bq = aa
		br = Y
		bs = Z
		bt = 0
		goto m
	}
	j = dx
	goto aD
aE:
	bl = Y
	bm = Z
	bn = X
	goto aG
e:
	ad = int32(uint32(bh-12) >> 2)
	ax = 127
	dB = base.B2i32(uint32(ad) < uint32(ax))
	if uint32(ad) < uint32(ax) {
		goto aM
	}
	bi = ax
aN:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bi<<19 | 1610612736
	bj = dB
	bk = ad
	goto aF
aM:
	bi = ad
	goto aN
aH:
	bo = dz
	goto aI
aJ:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	goto aK
aO:
	m.StepsLeft = b - 1
	Fn2813(m, j)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dE = m.G1
	if dE == bp {
		bq = j
		br = bl
		bs = bm
		bt = bp
		goto m
	}
	goto aP
aL:
	m.G0 = ab + 16
	bu = j
	goto l
Q:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	ae = g + 16
	goto R
S:
	af = 0
	dS = m.G1
	if dS == 2 {
		goto aQ
	}
	s = f
	bv = af
	bw = af
	bx = af
aR:
	d1 = m.G1
	if d1 == 2 {
		goto aS
	}
	ah = af
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
	ay = bv
	h = bw
	bP = 0
aV:
	eb = m.G1
	if eb == 0 {
		goto aW
	}
	az = bx
aX:
	ed = m.G1
	bB = 0
	if base.B2i32(ed == bB)|base.B2i32(ah == bB) != 0 {
		goto aY
	}
aZ:
	ef = m.G1
	if ef == 0 {
		goto a0
	}
	aj = az
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(ah == 1) != 0 {
		goto a2
	}
	aA = s
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	bD = aA
	bE = aj
a5:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(ah == 2) != 0 {
		goto a6
	}
a7:
	em = m.G1
	if em == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ew = m.G1
	if ew == 1 {
		x = c
		y = g
		z = f
		A = ae
		B = i
		C = o
		D = 3
		goto b
	}
	H = bF
	goto T
aQ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ag)))
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	s = dX
	bv = d0
	bw = dY
	bx = dZ
	goto aR
f:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aB
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ay
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	bF = 0
	goto n
aS:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	ah = d7
	goto aT
aU:
	d9 = m.G0
	by = d9 - 32
	m.G0 = by
	ea = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = ea
	h = by
	bP = base.I64_extend_i32_u(s)
	goto aV
aW:
	bz = base.I32_wrap_i64(bP)
	ai = i + bz
	if uint32(bz) <= uint32(ai) {
		aj = ai
		goto a1
	}
	m.StepsLeft = b - 1
	ec = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		bD = s
		bE = ai
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	bA = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	az = ai
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn2803(m, ay, 16871853, h)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		aB = s
		aC = az
		aD = 0
		goto f
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	eh = Fn2944(m, aj)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ei = m.G1
	if ei == bC {
		aB = s
		aC = aj
		aD = bC
		goto f
	}
	aA = eh
	goto a3
a4:
	m.G0 = h + 32
	bF = aA
	goto n
a6:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aB = bD
		aC = bE
		aD = 2
		goto f
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	*(*int32)(unsafe.Add(a, uint32(ae))) = H
	bG = c + 16
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ey&32 != 0 {
		goto a9
	}
	aE = bG
ba:
	I = f + i
	if I == 0 {
		goto o
	}
	if I == 0 {
		goto o
	}
	base.MemoryCopy(m, H, aE, I)
o:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = I - 1
	bJ = I
	d = g
	bK = f
	bL = aE
	bM = i
	bN = H
	goto Y
a9:
	ez = *(*int32)(unsafe.Add(a, uint32(bG)))
	aE = ez
	goto ba
W:
	bH = 1
	m.StepsLeft = b - 1
	eB = Fn5929(m, 0, c, bH)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bH {
		x = c
		y = aF
		z = aG
		A = aH
		B = aI
		C = aJ
		D = 4
		goto b
	}
	bI = eB
	goto X
Z:
	if d == 0 {
		k = d
		goto a
	}
	if d&3 != 0 {
		k = d
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eE&8 != 0 {
		k = d
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn6784(m, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		x = bJ
		y = d
		z = bK
		A = bL
		B = bM
		C = bN
		D = 5
		goto b
	}
	goto ac
ad:
	m.G0 = q + 16
	m.StepsLeft = b
	return k
}
func Fn5962(m *base.Module, l0 int32, l1 int32) {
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
	a9 = Fn1919(m, h)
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
	Fn5918(m, i)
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
	bw = Fn1941(m, v)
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
	Fn1947(m, i, v)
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
	Fn2455(m, i)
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
	bP = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)))
	x = bQ
	y = bP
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
	bU = Fn1919(m, h)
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
	bX = *(*int32)(unsafe.Add(a, _consts[37]))
	if bX <= at {
		q = 0
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at<<4)+uint32(_consts[38])))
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
	b4 = Fn1919(m, h)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[37]))
	if b7 <= aE {
		D = 0
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[38])))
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
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aI, aJ, aK, aL, aM, i, aN, aO, aP, aQ, aR, aS, aT, f, c int32
	var j, k, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, L, a1, a2, ac int32
	var v, N, d, a3, O, a4, ad, A, p, a5, a6, ae, B, a7, af, ag int32
	var e, ah, ai, q, a8, g, a9, P, C, aj, ba, ak, bb, al, bc, D int32
	var am, E, bd, an, Q, R, ao, be, ap, bf, aq, bg, h, S, ar, as int32
	var T, U, l, n, bh, at, bi, bj, V, bk, w, bl, au, av, aw, x int32
	var F, G, r, bm, ax, s, W, X, H, bn, bo, ay, t, Y, I, bp int32
	var J, bq, br, az, bs, aA, bt, K, bu, aB, u, y, bv, aC, aD, aE int32
	var aF, aG, aH, bw, bx, by, bz, bA, bB, o, bC, bD, bE int32
	z = 0
	aI = m.G1
	if aI == 2 {
		goto k
	}
	f = l0
	c = l1
	j = l2
	k = l3
	Z = z
	aa = z
	ab = z
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	L = z
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	v = Z
	N = aa
	d = ab
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	A = v
	p = N
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	B = A
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	ag = B
v:
	e = f
	ah = ag
	ai = p
	q = d
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	T = e
	U = ah
	l = ai
	n = q
y:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(L == at) != 0 {
		goto z
	}
	V = T
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	av = V
	aw = U
C:
	x = av
	F = aw
	G = l
	r = n
c:
	bm = m.G1
	if bm == 0 {
		goto D
	}
	s = x
	W = F
	X = G
	H = r
d:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ay = W
F:
	t = s
	Y = ay
	I = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto H
	}
	J = I
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(L == 1) != 0 {
		goto J
	}
	aA = Y
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	aB = t
M:
	u = aB
	y = J
b:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f = aN
	c = aT
	j = aO
	k = aP
	Z = aQ
	aa = aR
	ab = aS
	goto l
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aH
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = aG
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 28
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	L = a0
	goto n
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	ac = *(*int32)(unsafe.Add(a, uint32(k+8)))
	v = ac
	N = base.B2i32(ac != 1)
	d = a2
	goto p
q:
	if N == 0 {
		goto O
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if v == O {
		goto P
	}
	A = base.B2i32(O != 1)
	p = O
	goto r
O:
	u = f + d
	y = d
	goto b
P:
	a4 = base.I32_div_s(c-f, v)
	if a4 < d {
		goto Q
	}
	ad = v*d + f
R:
	u = ad
	y = d
	goto b
Q:
	ad = c
	goto R
s:
	if A != 0 {
		s = f
		W = A
		X = p
		H = d
		goto d
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	ae = a6 & 1
	if ae != 0 {
		s = f
		W = ae
		X = p
		H = d
		goto d
	}
	B = base.B2i32(uint32(c) <= uint32(f))
	goto t
u:
	if B != 0 {
		x = f
		F = B
		G = p
		r = d
		goto c
	}
	af = base.B2i32(d <= 0)
	if d <= 0 {
		x = f
		F = af
		G = p
		r = d
		goto c
	}
	ag = af
	goto v
x:
	g = e + q
	if uint32(c) < uint32(g) {
		goto S
	}
	if uint32(e) < uint32(g) {
		goto T
	}
U:
	if uint32(q) < 4 {
		R = e
		goto f
	}
	P = e & 3
	if P != 0 {
		goto V
	}
	D = e
W:
	am = g - 3
	if uint32(am) <= uint32(D) {
		R = D
		goto f
	}
	E = D
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	an = bd & -2139062144
	if an != 0 {
		goto Y
	}
	Q = E + 4
	if uint32(Q) < uint32(am) {
		E = Q
		goto X
	}
	R = Q
f:
	switch g - R - 1 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto Z
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = b
	return g
S:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	m.StepsLeft = b
	return c
j:
	ar = e + q
	as = S ^ -1
	T = ar
	U = as
	l = S
	n = ar + as
	goto y
T:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if a9 < 0 {
		S = e
		goto j
	}
	goto U
a:
	if h != 0 {
		S = h
		goto j
	}
	goto i
V:
	C = e - P + 4
	switch P - 2 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	}
	aj = C - 3
	ba = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if ba < 0 {
		h = aj
		goto a
	}
aa:
	ak = C - 2
	bb = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	if bb < 0 {
		h = ak
		goto a
	}
ab:
	al = C - 1
	bc = int32(*(*int8)(unsafe.Add(a, uint32(al))))
	if bc < 0 {
		h = al
		goto a
	}
	D = C
	goto W
Y:
	h = int32(uint32(base.I32_ctz(an))>>3) + E
	goto a
g:
	aq = g - 1
	bg = int32(*(*int8)(unsafe.Add(a, uint32(aq))))
	if 0 <= bg {
		goto i
	}
	h = aq
	goto a
h:
	ap = g - 2
	bf = int32(*(*int8)(unsafe.Add(a, uint32(ap))))
	if bf < 0 {
		h = ap
		goto a
	}
	goto g
Z:
	ao = g - 3
	be = int32(*(*int8)(unsafe.Add(a, uint32(ao))))
	if be < 0 {
		h = ao
		goto a
	}
	goto h
z:
	m.StepsLeft = b - 1
	bi = Fn1959(m, l, c, k)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		aD = T
		aE = U
		aF = l
		aG = n
		aH = 0
		goto e
	}
	V = bi
	goto A
B:
	w = V + l
	bl = base.B2i32(uint32(c) <= uint32(w))
	if uint32(c) <= uint32(w) {
		x = w
		F = bl
		G = l
		r = n
		goto c
	}
	au = base.B2i32(0 < n)
	if 0 < n {
		e = w
		ah = au
		ai = l
		q = n
		goto w
	}
	av = w
	aw = au
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto ac
	}
	ax = x
ad:
	m.StepsLeft = b
	return ax
ac:
	ax = c
	goto ad
E:
	bo = base.B2i32(uint32(c) <= uint32(s))
	if uint32(c) <= uint32(s) {
		u = s
		y = H
		goto b
	}
	ay = bo
	goto F
H:
	if I != 0 {
		J = I - 1
		goto I
	}
	u = t
	y = -1
	goto b
J:
	m.StepsLeft = b - 1
	br = Fn1959(m, t, c, k)
	a = m.M
	b = m.StepsLeft
	az = 1
	bs = m.G1
	if bs == az {
		aD = t
		aE = Y
		aF = X
		aG = J
		aH = az
		goto e
	}
	aA = br
	goto K
L:
	K = t + aA
	bu = base.B2i32(uint32(K) < uint32(c))
	if uint32(K) < uint32(c) {
		t = K
		Y = bu
		I = J
		goto G
	}
	aB = K
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if uint32(c) < uint32(u) {
		goto ae
	}
	aC = u
af:
	m.StepsLeft = b
	return aC
ae:
	aC = c
	goto af
}
func Fn6072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, w, au, av, aw, c, d, J, ax, ay, az int32
	var aA, aB, aC, aD, n, aE, aF, x, K, f, aG, aH, aI, L, aJ, aK int32
	var y, aL, g, aM, N, aN, aO, O, P, e, Q, aP, aQ, i, R, aR int32
	var aS, j, S, T, o, p, U, V, W, k, X, Y, Z, z, q, r int32
	var aa, A, h, ab, s, ac, aT, ad, aU, aV, ae, af, ag, t, ah, B int32
	var C, l, aW, u, aX, aY, ai, aZ, aj, a0, a1, ak, a2, al, a3, a4 int32
	var am, a5, an, a6, a7, D, ao, a8, E, a9, ba, bb, F, G, H, bc int32
	var bd, be, bf, bg, bh, I, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	v = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	d = l1
	J = v
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	K = v
	f = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
k:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(n == L) != 0 {
		goto l
	}
	y = d
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	g = y
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	E = c
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = au
	d = aw
	J = av
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	n = aD
	goto g
h:
	aF = m.G0
	x = aF - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	K = base.B2i32(d == 0)
	f = x
	goto i
j:
	if K != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 == 5 {
		g = d
		goto p
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	y = aJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	goto o
q:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		F = c
		G = g
		H = N
		goto a
	}
	goto r
s:
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	e = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P != e {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
		a8 = *(*int32)(unsafe.Add(a, _consts[11]))
		E = a8
		goto t
	}
	Q = c + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&32 != 0 {
		goto x
	}
	i = Q
y:
	R = g + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aR&32 != 0 {
		goto z
	}
	j = R
A:
	S = e & -8
	T = 0
	if 32 <= e {
		goto B
	}
	q = T
C:
	if q < S {
		goto D
	}
	h = q
E:
	if e <= h {
		goto c
	}
	ab = (e - h) & 3
	if ab != 0 {
		goto F
	}
	t = h
G:
	if 4294967292 < uint32(h-e) {
		goto c
	}
	ah = e
	B = i
	C = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = t + C
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aY = aW & aX
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	aj = l + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = aZ & a0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a1)
	ak = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	al = l + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a4 = a2 & a3
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a4)
	am = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	an = l + am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a7 = a5 & a6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a7)
	D = 4
	ao = ah - D
	if ao != t {
		ah = ao
		B = B + D
		C = C + D
		goto H
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aQ
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aS
	goto A
B:
	o = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + j
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(p+U)))
	V = 16
	bm = *(*int64)(unsafe.Add(a, uint32(p+V)))
	W = 24
	bn = *(*int64)(unsafe.Add(a, uint32(p+W)))
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	k = o + i
	bp = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo & bp
	X = k + W
	bq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bq & bn
	Y = k + V
	br = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = br & bm
	Z = k + U
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs & bl
	z = o + 32
	if z < e&-32 {
		o = z
		goto I
	}
	q = z
	goto C
D:
	r = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(r+j)))
	aa = r + i
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bt & bu
	A = r + 8
	if A < S {
		r = A
		goto J
	}
	h = A
	goto E
F:
	s = h
	ac = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	ad = s + i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = aT & aU
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aV)
	ae = 1
	af = s + ae
	ag = ac - ae
	if ag != 0 {
		s = af
		ac = ag
		goto K
	}
	t = af
	goto G
u:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16938068, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = E
		G = g
		H = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, w, au, av, aw, c, d, J, ax, ay, az int32
	var aA, aB, aC, aD, n, aE, aF, x, K, f, aG, aH, aI, L, aJ, aK int32
	var y, aL, g, aM, N, aN, aO, O, P, e, Q, aP, aQ, i, R, aR int32
	var aS, j, S, T, o, p, U, V, W, k, X, Y, Z, z, q, r int32
	var aa, A, h, ab, s, ac, aT, ad, aU, aV, ae, af, ag, t, ah, B int32
	var C, l, aW, u, aX, aY, ai, aZ, aj, a0, a1, ak, a2, al, a3, a4 int32
	var am, a5, an, a6, a7, D, ao, a8, E, a9, ba, bb, F, G, H, bc int32
	var bd, be, bf, bg, bh, I, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	v = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	d = l1
	J = v
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	K = v
	f = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
k:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(n == L) != 0 {
		goto l
	}
	y = d
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	g = y
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	E = c
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = au
	d = aw
	J = av
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	n = aD
	goto g
h:
	aF = m.G0
	x = aF - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	K = base.B2i32(d == 0)
	f = x
	goto i
j:
	if K != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 == 5 {
		g = d
		goto p
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	y = aJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	goto o
q:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		F = c
		G = g
		H = N
		goto a
	}
	goto r
s:
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	e = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P != e {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
		a8 = *(*int32)(unsafe.Add(a, _consts[11]))
		E = a8
		goto t
	}
	Q = c + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&32 != 0 {
		goto x
	}
	i = Q
y:
	R = g + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aR&32 != 0 {
		goto z
	}
	j = R
A:
	S = e & -8
	T = 0
	if 32 <= e {
		goto B
	}
	q = T
C:
	if q < S {
		goto D
	}
	h = q
E:
	if e <= h {
		goto c
	}
	ab = (e - h) & 3
	if ab != 0 {
		goto F
	}
	t = h
G:
	if 4294967292 < uint32(h-e) {
		goto c
	}
	ah = e
	B = i
	C = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = t + C
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aY = aW | aX
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	aj = l + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = aZ | a0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a1)
	ak = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	al = l + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a4 = a2 | a3
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a4)
	am = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	an = l + am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a7 = a5 | a6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a7)
	D = 4
	ao = ah - D
	if ao != t {
		ah = ao
		B = B + D
		C = C + D
		goto H
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aQ
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aS
	goto A
B:
	o = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + j
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(p+U)))
	V = 16
	bm = *(*int64)(unsafe.Add(a, uint32(p+V)))
	W = 24
	bn = *(*int64)(unsafe.Add(a, uint32(p+W)))
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	k = o + i
	bp = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo | bp
	X = k + W
	bq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bq | bn
	Y = k + V
	br = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = br | bm
	Z = k + U
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs | bl
	z = o + 32
	if z < e&-32 {
		o = z
		goto I
	}
	q = z
	goto C
D:
	r = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(r+j)))
	aa = r + i
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bt | bu
	A = r + 8
	if A < S {
		r = A
		goto J
	}
	h = A
	goto E
F:
	s = h
	ac = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	ad = s + i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = aT | aU
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aV)
	ae = 1
	af = s + ae
	ag = ac - ae
	if ag != 0 {
		s = af
		ac = ag
		goto K
	}
	t = af
	goto G
u:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16938068, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = E
		G = g
		H = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6076(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ap, aq, ar, as, at, w, au, av, aw, c, d, J, ax, ay, az int32
	var aA, aB, aC, aD, n, aE, aF, x, K, f, aG, aH, aI, L, aJ, aK int32
	var y, aL, g, aM, N, aN, aO, O, P, e, Q, aP, aQ, i, R, aR int32
	var aS, j, S, T, o, p, U, V, W, k, X, Y, Z, z, q, r int32
	var aa, A, h, ab, s, ac, aT, ad, aU, aV, ae, af, ag, t, ah, B int32
	var C, l, aW, u, aX, aY, ai, aZ, aj, a0, a1, ak, a2, al, a3, a4 int32
	var am, a5, an, a6, a7, D, ao, a8, E, a9, ba, bb, F, G, H, bc int32
	var bd, be, bf, bg, bh, I, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu int64
	v = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	c = l0
	d = l1
	J = v
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	n = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	K = v
	f = J
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
k:
	aI = m.G1
	L = 0
	if base.B2i32(aI == L)|base.B2i32(n == L) != 0 {
		goto l
	}
	y = d
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
o:
	g = y
p:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(n == 1) != 0 {
		goto q
	}
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	E = c
t:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 2) != 0 {
		goto u
	}
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	av = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = au
	d = aw
	J = av
	goto e
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = H
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(I))) = F
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = f
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 12
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	n = aD
	goto g
h:
	aF = m.G0
	x = aF - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	K = base.B2i32(d == 0)
	f = x
	goto i
j:
	if K != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&31 == 5 {
		g = d
		goto p
	}
b:
	goto k
l:
	m.StepsLeft = b - 1
	aJ = Fn4447(m, d, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		F = c
		G = d
		H = 0
		goto a
	}
	y = aJ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	goto o
q:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	N = 1
	aN = m.G1
	if aN == N {
		F = c
		G = g
		H = N
		goto a
	}
	goto r
s:
	O = 12
	P = *(*int32)(unsafe.Add(a, uint32(g+O)))
	e = *(*int32)(unsafe.Add(a, uint32(c+O)))
	if P != e {
		*(*int32)(unsafe.Add(a, uint32(f))) = e
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = P
		a8 = *(*int32)(unsafe.Add(a, _consts[11]))
		E = a8
		goto t
	}
	Q = c + 16
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if aP&32 != 0 {
		goto x
	}
	i = Q
y:
	R = g + 16
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aR&32 != 0 {
		goto z
	}
	j = R
A:
	S = e & -8
	T = 0
	if 32 <= e {
		goto B
	}
	q = T
C:
	if q < S {
		goto D
	}
	h = q
E:
	if e <= h {
		goto c
	}
	ab = (e - h) & 3
	if ab != 0 {
		goto F
	}
	t = h
G:
	if 4294967292 < uint32(h-e) {
		goto c
	}
	ah = e
	B = i
	C = j
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = t + B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	u = t + C
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	aY = aW ^ aX
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aY)
	ai = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u+ai))))
	aj = l + ai
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	a1 = aZ ^ a0
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(a1)
	ak = 2
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+ak))))
	al = l + ak
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	a4 = a2 ^ a3
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(a4)
	am = 3
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(u+am))))
	an = l + am
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	a7 = a5 ^ a6
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a7)
	D = 4
	ao = ah - D
	if ao != t {
		ah = ao
		B = B + D
		C = C + D
		goto H
	}
c:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	i = aQ
	goto y
z:
	aS = *(*int32)(unsafe.Add(a, uint32(R)))
	j = aS
	goto A
B:
	o = T
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = o + j
	U = 8
	bl = *(*int64)(unsafe.Add(a, uint32(p+U)))
	V = 16
	bm = *(*int64)(unsafe.Add(a, uint32(p+V)))
	W = 24
	bn = *(*int64)(unsafe.Add(a, uint32(p+W)))
	bo = *(*int64)(unsafe.Add(a, uint32(p)))
	k = o + i
	bp = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = bo ^ bp
	X = k + W
	bq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(X))) = bq ^ bn
	Y = k + V
	br = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(Y))) = br ^ bm
	Z = k + U
	bs = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bs ^ bl
	z = o + 32
	if z < e&-32 {
		o = z
		goto I
	}
	q = z
	goto C
D:
	r = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int64)(unsafe.Add(a, uint32(r+j)))
	aa = r + i
	bu = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = bt ^ bu
	A = r + 8
	if A < S {
		r = A
		goto J
	}
	h = A
	goto E
F:
	s = h
	ac = ab
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	ad = s + i
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	aV = aT ^ aU
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(aV)
	ae = 1
	af = s + ae
	ag = ac - ae
	if ag != 0 {
		s = af
		ac = ag
		goto K
	}
	t = af
	goto G
u:
	m.StepsLeft = b - 1
	Fn2345(m, E, 16938068, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = E
		G = g
		H = 2
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = Q
	e = 0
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
		aC = g
		aH = e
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
		a8 = v
		a9 = e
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
	aq = v
	aF = C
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
	au = aq
	aG = aF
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
	aC = au
	aH = aG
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
	a8 = aC
	a9 = aH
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
	g = bj
	e = dG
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
	bv = Fn4451(m, R)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		i = x
		j = R
		k = q
		l = ai
		n = g
		p = e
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
		au = g
		aG = e
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = E
	bB = *(*int32)(unsafe.Add(a, _consts[15]))
	T = bB
	U = r + 32
	goto t
u:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16845226, U)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		i = T
		j = U
		k = q
		l = y
		n = g
		p = e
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
	aq = g
	aF = e
	Y = 1
	goto e
A:
	if q == 10 {
		goto ak
	}
	aM = 16865832
al:
	h = aM
	goto B
ak:
	aM = 16792921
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
		n = g
		p = e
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
	bX = *(*int32)(unsafe.Add(a, _consts[9]))
	am = bX
	goto ar
as:
	aQ = 0
	m.StepsLeft = b - 1
	Fn2345(m, am, 16819254, aQ)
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
	ce = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		i = c
		j = d
		k = h
		l = F
		n = g
		p = e
		o = 3
		goto a
	}
	W = ce
	goto I
J:
	m.StepsLeft = b - 1
	ch = Fn4307(m, d, W)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		i = c
		j = d
		k = h
		l = W
		n = g
		p = e
		o = 4
		goto a
	}
	G = ch
	goto K
L:
	m.StepsLeft = b - 1
	ck = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = c
		j = d
		k = h
		l = G
		n = g
		p = e
		o = 5
		goto a
	}
	v = ck
	goto M
N:
	m.StepsLeft = b - 1
	cn = Fn1615(m, G, d, v)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		i = c
		j = d
		k = h
		l = G
		n = v
		p = e
		o = 6
		goto a
	}
	z = cn
	goto O
Q:
	m.StepsLeft = b - 1
	dH = Fn4282(m, d)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		i = c
		j = d
		k = h
		l = z
		n = v
		p = e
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
	aq = v
	aF = C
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
		n = au
		p = aG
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
	cP = Fn5171(m, s, aa, av, aw)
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
	cU = Fn6216(m, ab)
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
	c0 = Fn6216(m, ad)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = c3
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16845255, B)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = c8
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, aA, 16845178, 0)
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
	do = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = do
	ah = r + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16845157, ah)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = ag
		j = ah
		k = af
		l = aB
		n = aC
		p = aH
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
	dt = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = dt
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16865707, r)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = aE
		j = a6
		k = aD
		l = a7
		n = a8
		p = a9
		o = 10
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6257(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b7, b8, b9, ca, cb, g, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, cm, cn, c, aW, aX, aY, S, H, T, au, I, J, K, L, co int32
	var cp, cq, cr, cs, ct, cu, p, cv, cw, aZ, a0, a1, a2, cx, a3, a4 int32
	var av, N, k, cy, a5, U, cz, cA, cB, cC, cD, V, cE, cF, cG, cH int32
	var h, a6, aw, O, cI, cJ, cK, cL, cM, cN, cO, W, cP, X, cQ, cR int32
	var a7, Y, Z, cS, a8, cT, cU, l, cV, aa, cW, cX, a9, ab, ac, cY int32
	var cZ, ba, c0, bb, c1, c2, bc, bd, be, bf, bg, c3, bh, bi, bj, bk int32
	var c4, c5, ax, c6, c7, c8, ay, az, aA, aB, aC, c9, da, db, dc, dd int32
	var de, ad, df, dg, dh, bl, di, n, dj, bm, P, ae, dk, bn, aD, dl int32
	var bo, bp, af, dm, bq, dn, do, dp, dq, dr, ds, dt, j, du, dv, dw int32
	var dx, dy, dz, dA, aE, dB, br, dC, bs, dD, ag, dE, ah, dF, dG, bt int32
	var bu, bv, ai, dH, bw, dI, dJ, aj, aF, dK, bx, dL, dM, Q, dN, dO int32
	var aG, dP, by, dQ, dR, bz, bA, dS, dT, dU, dV, dW, bB, dX, dY, dZ int32
	var d0, d1, bC, bD, d2, e, d3, bE, d4, aH, bF, d5, aI, ak, aJ, aK int32
	var d6, bG, d7, bH, aL, bI, d8, d9, bJ, bK, q, t, u, al, d, r int32
	var bL, am, ea, an, eb, bM, ec, ed, bN, ao, aM, bO, bP, ee, ap, ef int32
	var bQ, eg, eh, bR, aq, aN, bS, bT, ei, ar, bU, bV, ej, R, o, s int32
	var ek, el, bW, em, en, as, eo, ep, eq, aO, er, at, es, et, eu, bX int32
	var aP, ev, aQ, aR, aS, ew, bY, aT, bZ, b0, b1, b2, b3, b4, ex, ey int32
	var b5, ez, b6, aU, aV, eA, eB, eC, v, w, x, y, z, A, B, C int32
	var D, E, F, G, eD, eE, eF, eG, eH, eI, i, eJ, eK, eL int32
	f = 0
	b7 = m.G1
	if b7 == 2 {
		goto n
	}
	c = l0
	aW = f
	aX = f
	aY = f
	S = f
	H = f
	T = f
	au = f
	I = f
	J = f
	K = f
	L = f
o:
	co = m.G1
	if co == 2 {
		goto p
	}
	p = f
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	av = aW
	N = aX
	k = aY
s:
	cy = m.G1
	a5 = 0
	if base.B2i32(cy == a5)|base.B2i32(p == a5) != 0 {
		goto t
	}
	n = au
u:
	dj = m.G1
	if dj == 0 {
		goto v
	}
	af = av
w:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(p == 1) != 0 {
		goto x
	}
	e = T
y:
	d3 = m.G1
	if d3 == 0 {
		goto z
	}
	ak = af
	aJ = N
	aK = S
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	bJ = aJ
	bK = aK
	q = I
	t = J
	u = K
C:
	al = ak
	d = bJ
	r = bK
	bL = H
	am = L
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = m.G1
	if ea == 0 {
		goto E
	}
	R = al
	o = bL
	s = am
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
H:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(p == 2) != 0 {
		goto I
	}
	as = R
J:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	aO = as
L:
	er = m.G1
	if er == 0 {
		aP = aO
		goto M
	}
	at = aO
N:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(p == 4) != 0 {
		goto O
	}
	bX = at
P:
	aP = bX
M:
	ev = m.G1
	if ev == 0 {
		goto Q
	}
	aQ = aP
	aR = o
	aS = s
h:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	bY = aQ
	aT = d
	bZ = r
	b0 = aR
	b1 = q
	b2 = t
	b3 = u
	b4 = aS
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	aU = c
	aV = bZ
U:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(p == 5) != 0 {
		goto V
	}
W:
	eC = m.G1
	if eC == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 48
	cb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cl = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = cc
	aW = cn
	aX = cd
	aY = ce
	S = cf
	H = cg
	T = ch
	au = ci
	I = cj
	J = ck
	K = cl
	L = cm
	goto o
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = F
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 48
	m.StepsLeft = b
	return 0
p:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	p = cu
	goto q
r:
	cw = m.G0
	aZ = cw - 32
	m.G0 = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&1040384 != 0 {
		goto Y
	}
	a2 = c + 16
	cx = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = a2
	a4 = cx
Z:
	av = a3
	N = a4
	k = aZ
	goto s
Y:
	a1 = int32(uint32(a0) >> 13)
	a3 = a1
	a4 = a1 & 127
	goto Z
t:
	U = 0
	cz = m.G1
	if cz == 2 {
		goto aa
	}
	h = N
	a6 = U
	aw = U
	O = U
ab:
	cI = m.G1
	if cI == 2 {
		goto ac
	}
	W = U
ad:
	cP = m.G1
	if cP != 0 {
		goto ae
	}
	X = base.B2i32(h < 0)
af:
	cQ = m.G1
	if cQ == 0 {
		goto ag
	}
	Y = X
	Z = aw
ah:
	cS = m.G1
	a8 = 0
	if base.B2i32(cS == a8)|base.B2i32(W == a8) != 0 {
		goto ai
	}
	l = Y
aj:
	cV = m.G1
	if cV == 0 {
		goto ak
	}
	aa = Z
al:
	cW = m.G1
	if cW == 0 {
		goto am
	}
	ab = aa
	ac = O
an:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
	bb = h
ap:
	c1 = m.G1
	if c1 == 0 {
		goto aq
	}
	bd = bb
ar:
	be = bd
	bf = ab
	bg = ac
as:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	bh = be
	bi = l
	bj = bf
	bk = bg
au:
	c4 = m.G1
	if c4 == 0 {
		goto av
	}
	ax = bh
aw:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(W == 2) != 0 {
		goto ax
	}
ay:
	c8 = m.G1
	if c8 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	di = m.G1
	if di == 1 {
		v = c
		w = av
		x = N
		y = S
		z = H
		A = T
		B = au
		C = I
		D = J
		E = K
		F = L
		G = 0
		goto a
	}
	n = bl
	goto u
aa:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 16
	cD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(V)))
	cF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = cE
	a6 = cH
	aw = cF
	O = cG
	goto ab
d:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = aC
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aB
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	bl = 0
	goto i
ac:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	W = cO
	goto ad
ae:
	X = a6
	goto af
ag:
	if X != 0 {
		bh = h
		bi = X
		bj = aw
		bk = O
		goto au
	}
	cR = *(*int32)(unsafe.Add(a, _consts[69]))
	if 4 < uint32(h) {
		goto j
	}
	if uint32(h) <= 2 {
		goto j
	}
	a7 = h<<3 + 20
aA:
	Y = cR
	Z = a7
	goto ah
j:
	a7 = 40
	goto aA
ai:
	m.StepsLeft = b - 1
	cT = Fn2815(m, Y, 8, Z)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ay = h
		az = Y
		aA = Z
		aB = O
		aC = 0
		goto d
	}
	l = cT
	goto aj
ak:
	*(*int64)(unsafe.Add(a, uint32(l+12))) = 2
	aa = base.B2i32(uint32(h) < 5)
	goto al
am:
	if aa != 0 {
		be = h
		bf = aa
		bg = O
		goto as
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if cX&16777216 != 0 {
		goto aB
	}
	a9 = 17891680
aC:
	ab = l + 16
	ac = a9
	goto an
aB:
	a9 = 17891568
	goto aC
ao:
	m.StepsLeft = b - 1
	cZ = Fn5804(m, ab, ac, h)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c0 = m.G1
	if c0 == ba {
		ay = h
		az = l
		aA = ab
		aB = ac
		aC = ba
		goto d
	}
	bb = cZ
	goto ap
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	bc = c2 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	bd = bc
	goto ar
at:
	bl = l
	goto i
av:
	c5 = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = c5
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16936201, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		ay = ax
		az = bi
		aA = bj
		aB = bk
		aC = 2
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	P = c + 4
b:
	ae = *(*int32)(unsafe.Add(a, uint32(P)))
	if ae == 0 {
		goto aD
	}
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dk&8220 != 0 {
		goto aE
	}
	bo = ae
aF:
	bp = bo
aG:
	af = bp
	goto w
k:
	switch c {
	case 0:
		P = 18652948
		goto b
	default:
	case 2:
		goto aH
	case 6:
		goto aI
	}
	if c&1 != 0 {
		goto aJ
	}
	bm = 18654428
aK:
	P = bm
	goto b
aI:
	P = 18652944
	goto b
aH:
	P = 18652940
	goto b
aJ:
	bm = 18652876
	goto aK
aD:
	bp = 0
	goto aG
aE:
	bn = ae
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if dl&8220 != 0 {
		bn = aD
		goto aL
	}
	bo = aD
	goto aF
x:
	bq = 0
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	j = af
aN:
	du = m.G1
	if du == 2 {
		goto aO
	}
	aE = bq
aP:
	dB = m.G1
	if dB != 0 {
		goto aQ
	}
	br = base.B2i32(j == 0)
aR:
	dC = m.G1
	if dC == 0 {
		goto aS
	}
aT:
	dK = m.G1
	bx = 0
	if base.B2i32(dK == bx)|base.B2i32(aE == bx) != 0 {
		goto aU
	}
aV:
	dM = m.G1
	if dM == 0 {
		goto aW
	}
	Q = j
c:
	dN = m.G1
	if dN == 0 {
		goto aX
	}
	aG = Q
aY:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aE == 1) != 0 {
		goto aZ
	}
a0:
	dR = m.G1
	if dR == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bD = 1
	d2 = m.G1
	if d2 == bD {
		v = c
		w = af
		x = N
		y = S
		z = H
		A = T
		B = n
		C = I
		D = J
		E = K
		F = L
		G = bD
		goto a
	}
	e = bC
	goto y
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	j = dt
	goto aN
m:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bA
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bB
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bz
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bB
	bC = 0
	goto l
aO:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aE = dA
	goto aP
aQ:
	br = bq
	goto aR
aS:
	if br != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if bs&31 != 2 {
		goto e
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(j+94))))
	if dD&32 == 0 {
		goto a2
	}
	bt = j
	bu = bs
a3:
	if bu&65536 != 0 {
		goto a4
	}
	bv = 96
a5:
	ai = *(*int32)(unsafe.Add(a, uint32(bv+bt)))
	dH = base.B2i32(ai == 2)
	if ai == 2 {
		Q = dH
		goto c
	}
	bw = ai + 20
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if dI&1 == 0 {
		goto a6
	}
	aj = bw
a7:
	if aj == 0 {
		Q = aj
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aF == 2 {
		Q = aF
		goto c
	}
	bC = aF
	goto l
e:
	goto aT
a2:
	ag = j
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if dE&8223 != 8194 {
		Q = ag
		goto c
	}
	m.StepsLeft = b - 1
	ah = Fn4409(m, ag)
	a = m.M
	b = m.StepsLeft
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(ah+94))))
	if dF&32 == 0 {
		ag = ah
		goto a8
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	bt = ah
	bu = dG
	goto a3
a4:
	bv = 104
	goto a5
a6:
	dJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	aj = dJ
	goto a7
aU:
	m.StepsLeft = b - 1
	Fn2348(m, j, 2)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		bz = j
		bA = 0
		goto m
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	dO = *(*int32)(unsafe.Add(a, _consts[9]))
	aG = dO
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16794200, 0)
	a = m.M
	b = m.StepsLeft
	by = 1
	dQ = m.G1
	if dQ == by {
		bz = aG
		bA = by
		goto m
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&1040384 != 0 {
		goto a9
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = d4
ba:
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF&8192 != 0 {
		goto bb
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aI = d5
bc:
	ak = base.B2i32(aH != aI)
	aJ = aI
	aK = aH
	goto A
a9:
	aH = int32(uint32(bE)>>13) & 127
	goto ba
bb:
	aI = int32(uint32(bF)>>15) & 127
	goto bc
B:
	if ak != 0 {
		bY = ak
		aT = aJ
		bZ = aK
		b0 = H
		b1 = I
		b2 = J
		b3 = K
		b4 = L
		goto S
	}
	bG = 0
	d7 = m.G0
	bH = 16
	aL = d7 - bH
	m.G0 = aL
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bI
	d8 = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	m.StepsLeft = b - 1
	d9 = Fn6941(m, d8)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + bH
	bJ = 0
	bK = bG
	q = c + 16
	t = base.B2i32(d9 != bG)
	u = c + 20
	goto C
E:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&1040384 == 0 {
		goto bd
	}
	if uint32(int32(uint32(an)>>13)&127) <= uint32(d) {
		aQ = al
		aR = an
		aS = am
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ&8192 != 0 {
		goto be
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e+20)))
	eh = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bR = eg
	aq = eh
bf:
	aN = 2
	if aq == 0 {
		ar = aN
		goto f
	}
	if d < 0 {
		goto bg
	}
	if aq <= d {
		ar = aN
		goto f
	}
	bT = d
bh:
	ei = *(*int32)(unsafe.Add(a, uint32(bR+bT<<2)))
	ar = ei
f:
	bU = ar
	bV = q
bi:
	ej = *(*int32)(unsafe.Add(a, uint32(bV+r)))
	R = ej
	o = bU
	s = base.B2i32(t == 0)
	goto F
bd:
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if eb <= d {
		aQ = al
		aR = an
		aS = am
		goto h
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if bM&8192 != 0 {
		goto bj
	}
	ec = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bN = ec
	ao = ed
bk:
	aM = 2
	if ao == 0 {
		ap = aM
		goto g
	}
	if d < 0 {
		goto bl
	}
	if ao <= d {
		ap = aM
		goto g
	}
	bP = d
bm:
	ee = *(*int32)(unsafe.Add(a, uint32(bN+bP<<2)))
	ap = ee
g:
	ef = *(*int32)(unsafe.Add(a, uint32(u)))
	bU = ap
	bV = ef
	goto bi
bj:
	bN = e + 12
	ao = int32(uint32(bM)>>15) & 127
	goto bk
bl:
	bO = ao + d
	if 0 <= bO {
		bP = bO
		goto bm
	}
	ap = aM
	goto g
be:
	bR = e + 12
	aq = int32(uint32(bQ)>>15) & 127
	goto bf
bg:
	bS = aq + d
	if 0 <= bS {
		bT = bS
		goto bh
	}
	ar = aN
	goto f
G:
	if s != 0 {
		at = R
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	goto H
I:
	bW = 2
	m.StepsLeft = b - 1
	em = Fn7131(m, bW, k)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		v = c
		w = R
		x = d
		y = r
		z = o
		A = e
		B = n
		C = q
		D = t
		E = u
		F = s
		G = bW
		goto a
	}
	as = em
	goto J
K:
	m.StepsLeft = b - 1
	ep = Fn3136(m, n, as)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		v = c
		w = as
		x = d
		y = r
		z = o
		A = e
		B = n
		C = q
		D = t
		E = u
		F = s
		G = 3
		goto a
	}
	aO = ep
	goto L
O:
	m.StepsLeft = b - 1
	et = Fn3127(m, n, o, at)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		v = c
		w = at
		x = d
		y = r
		z = o
		A = e
		B = n
		C = q
		D = t
		E = u
		F = s
		G = 4
		goto a
	}
	bX = et
	goto P
Q:
	al = aP
	d = d + 1
	r = r + 4
	bL = o
	am = s
	goto D
R:
	m.G0 = k + 32
	m.StepsLeft = b
	return n
T:
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b5&1040384 != 0 {
		goto bn
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b6 = ez
bo:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = b6
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aT
	aU = k + 16
	aV = ey
	goto U
bn:
	b6 = int32(uint32(b5)>>13) & 127
	goto bo
V:
	m.StepsLeft = b - 1
	Fn2345(m, aV, 16934784, aU)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		v = aU
		w = bY
		x = aT
		y = aV
		z = b0
		A = e
		B = n
		C = b1
		D = b2
		E = b3
		F = b4
		G = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6428(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, c, aj, ak int32
	var f, al, N, aZ, a0, a1, a2, a3, a4, a5, h, a6, a7, am, an, ao int32
	var C, d, i, a8, D, ap, aq, E, n, a9, e, ba, ar, as, bb, at int32
	var au, O, F, j, o, bc, G, P, Q, bd, av, be, bf, aw, bg, ax int32
	var bh, g, ay, az, H, x, aA, aB, R, aC, aD, aE, S, I, T, U int32
	var bi, aF, bj, aG, aH, aI, aJ, aK, bk, aL, V, W, X, Y, bl, bm int32
	var J, bn, bo, bp, Z, K, aa, ab, ac, bq, br, bs, bt, y, z, p int32
	var A, B, bu, bv, bw, ad, ae, L, af, ag, bx, by, ah, ai, bz, bA int32
	var bB, q, r, s, t, u, v, bC, bD, bE, bF, bG, bH, w, bI, bJ int32
	var bK int32
	var bL, bM, aM, aN int64
	k = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	c = l0
	aj = k
	ak = k
	f = k
	al = k
	N = k
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	h = k
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	C = aj
	d = ak
	i = al
j:
	a8 = m.G1
	if a8 == 0 {
		goto k
	}
	E = C
	n = N
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	O = E
	F = d
	j = f
	o = n
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	Q = O
p:
	bd = m.G1
	av = 0
	if base.B2i32(bd == av)|base.B2i32(h == av) != 0 {
		goto q
	}
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	aw = Q
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	S = c
	I = aw
	T = F
	U = o
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aG = S
	aH = I
	aI = T
	aJ = j
	aK = U
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	aL = aG
	V = aH
	W = aI
	X = aJ
	Y = aK
A:
	bl = m.G1
	if bl == 0 {
		goto B
	}
	J = aL
C:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	Z = J
	K = V
	aa = W
	ab = X
	ac = Y
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
I:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	y = Z
	z = K
	p = aa
	A = ab
	B = ac
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	ad = y
	ae = z
	L = p
	af = A
	ag = B
c:
	bx = m.G1
	if bx == 0 {
		goto P
	}
	ah = ad
	ai = ae
Q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 5) != 0 {
		goto R
	}
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	c = aT
	aj = aU
	ak = aV
	f = aY
	al = aW
	N = aX
	goto f
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 24
	m.StepsLeft = b
	return
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	h = a5
	goto h
i:
	a7 = m.G0
	am = a7 - 32
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ao = 8
	bL = *(*int64)(unsafe.Add(a, uint32(an+ao)))
	bM = *(*int64)(unsafe.Add(a, uint32(c+ao)))
	C = base.B2i32(bL != bM)
	d = an
	i = am
	goto j
k:
	if C != 0 {
		aL = c
		V = C
		W = d
		X = f
		Y = N
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = base.B2i32(D <= 0)
	if D <= 0 {
		Z = c
		K = D
		aa = d
		ab = f
		ac = ap
		goto G
	}
	aq = D - 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	E = aq
	n = ap
	goto l
m:
	if E != 0 {
		aG = c
		aH = E
		aI = d
		aJ = f
		aK = n
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(d+8))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ba = base.B2i32(e == 0)
	if e == 0 {
		y = c
		z = ba
		p = e
		A = f
		B = n
		goto b
	}
	ar = e & 3
	if ar != 0 {
		y = c
		z = ar
		p = e
		A = f
		B = n
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = base.B2i32(as&31 != 12)
	if as&31 != 12 {
		y = c
		z = bb
		p = e
		A = f
		B = n
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(e+16)))
	au = at & -2
	O = au
	F = e
	j = au
	o = at
	goto n
o:
	G = O
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 18007488 {
		aw = G
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if P != 0 {
		G = P
		goto U
	}
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, j, 18007488)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = c
		r = Q
		s = F
		t = j
		u = o
		v = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = F + 20
	if o&1 == 0 {
		goto V
	}
	g = ax
W:
	aM = *(*int64)(unsafe.Add(a, uint32(g)))
	if aM == 0 {
		goto X
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	aN = *(*int64)(unsafe.Add(a, uint32(ay+32)))
	if aN == 0 {
		goto d
	}
	if aM == aN {
		goto d
	}
	ad = az
	ae = g
	L = 16820168
	af = j
	ag = o
	goto c
V:
	bh = *(*int32)(unsafe.Add(a, uint32(ax)))
	g = bh
	goto W
X:
	ad = c
	ae = g
	L = 16880720
	af = j
	ag = o
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	H = az + 208
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	if x == 0 {
		goto Z
	}
	if g != x {
		H = x + 12
		goto Y
	}
Z:
	aA = 0
	aB = base.B2i32(x == aA)
	if aB == aA {
		goto aa
	}
	aD = aB
	aE = x
ab:
	S = aD
	I = g
	T = aE
	U = H
	goto v
aa:
	R = g + 12
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	aD = aC
	aE = R
	goto ab
w:
	m.StepsLeft = b - 1
	Fn6381(m, I)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bj = m.G1
	if bj == aF {
		q = S
		r = I
		s = T
		t = j
		u = U
		v = aF
		goto a
	}
	goto x
z:
	m.G0 = i + 32
	m.StepsLeft = b
	return
B:
	bm = *(*int32)(unsafe.Add(a, _consts[78]))
	J = bm
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16818379, 0)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = J
		r = V
		s = W
		t = X
		u = Y
		v = 2
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	goto I
J:
	m.StepsLeft = b - 1
	Fn2365(m, 16883145, i)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		q = Z
		r = K
		s = aa
		t = ab
		u = ac
		v = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2372(m, p, 16782005)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		q = y
		r = z
		s = p
		t = A
		u = B
		v = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	by = *(*int32)(unsafe.Add(a, _consts[78]))
	ah = by
	ai = i + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16810140, ai)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = ah
		r = ai
		s = L
		t = af
		u = ag
		v = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6565(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	J = ah
	aM = ah
	bJ = bI
	bK = bI
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	K = aM
	aH = bJ
	ac = bK
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	J = b6
	aM = b7
	bJ = eX
	bK = eY
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	K = aN
	aH = bM
	ac = bL
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae + ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		s = J
		z = af
		A = aJ
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[16]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn1604(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		s = J
		z = O
		A = i
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[16]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn1604(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		s = J
		z = P
		A = x
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[16]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn1604(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) + C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		s = D
		z = H
		A = x
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn1604(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn1659(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		s = E
		z = H
		A = x
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn6978(m, F, 43, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		s = E
		z = H
		A = x
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6574(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		s = ab
		z = H
		A = x
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn6568(m *base.Module, l0 int32) int32 {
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
	if O == 18008752 {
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
	Fn2371(m, y, 18008752)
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
	Fn2372(m, g, 16859712)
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
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	bX = Fn4410(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	ae = bW
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16958983, w)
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
	Fn5918(m, d)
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
	cg = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cg
	cU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cU
	S = f + 8
	goto z
A:
	m.StepsLeft = b - 1
	ci = Fn6575(m, f, S)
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
	Fn2819(m, d, E)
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
	Fn2819(m, d, F)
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
	Fn2819(m, d, G)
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
	Fn2819(m, d, H)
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
	Fn2455(m, d)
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
	cH = *(*int32)(unsafe.Add(a, _consts[11]))
	aw = cH
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16814628, 0)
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
func Fn6587(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bZ, b0, b1, b2, b3, l, b4, b5, b6, b7, b8, I, ai, B, J int32
	var aM, b9, ca, cb, cc, cd, ce, cf, g, cg, ch, aN, Q, K, ci, R int32
	var cj, aO, aj, ck, aP, aQ, cl, cm, cn, co, cp, ak, cq, aR, cr, cs int32
	var ct, cu, cv, cw, cx, aS, cy, aT, cz, S, cA, aU, aV, cB, cC, d int32
	var cD, aW, aX, aY, cE, aZ, cF, cG, cH, cI, cJ, cK, cL, al, cM, cN int32
	var cO, am, cP, an, cQ, a0, cR, a1, a2, ao, cS, a3, cT, cU, cV, cW int32
	var cX, ap, cY, a4, cZ, c0, c1, c2, c3, c4, c5, a5, c6, a6, c7, T int32
	var c8, a7, a8, c9, da, e, db, a9, ba, bb, dc, bc, dd, de, df, dg int32
	var dh, di, dj, aq, dk, dl, dm, ar, bd, dn, as, do, be, dp, bf, n int32
	var dq, U, dr, bg, bh, at, ds, bi, dt, du, dv, dw, dx, au, dy, bj int32
	var dz, dA, dB, dC, dD, dE, dF, bk, dG, bl, dH, V, dI, bm, bn, dJ int32
	var dK, f, dL, bo, bp, bq, dM, br, dN, dO, dP, dQ, dR, dS, dT, av int32
	var dU, dV, dW, aw, dX, ax, dY, bs, dZ, bt, C, d0, D, d1, bu, ay int32
	var bv, az, bw, W, X, d2, aA, d3, d4, d5, d6, d7, aB, d8, d9, ea int32
	var L, bx, by, eb, ec, ed, ee, ef, eg, eh, bz, ei, bA, ej, Y, Z int32
	var ek, bB, aC, el, em, o, en, aD, bC, eo, bD, bE, ep, eq, er, es int32
	var et, eu, aE, ev, ew, ex, bF, ey, aF, ez, c, p, eA, E, eB, eC int32
	var eD, eE, eF, aG, eG, F, eH, eI, bG, eJ, eK, bH, N, aa, ab, eL int32
	var eM, eN, q, r, s, t, eO, eP, eQ, eR, eS, eT, u, eU, eV, eW int32
	var bI, eX, eY, bJ, bK, bL, bM, aH, ac, bN, bO, ad, ae, aI, bP, bQ int64
	var af, aJ, eZ, e0, v, bR, bS, h, O, i, e1, e2, w, bT, bU, j int64
	var bV, aK, e3, bW, G, x, ag, P, e4, e5, y, bX, bY, k, aL, H int64
	var z, A int64
	ah = 0
	bI = 0
	bZ = m.G1
	if bZ == 2 {
		goto k
	}
	I = l0
	ai = l1
	B = l2
	J = ah
	aM = ah
	bJ = bI
	bK = bI
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	g = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = ai
	K = aM
	aH = bJ
	ac = bK
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	R = Q
	ad = aH
	ae = ac
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	aj = R
	af = ad
	aJ = ae
t:
	ck = m.G1
	aP = 0
	if base.B2i32(ck == aP)|base.B2i32(g == aP) != 0 {
		goto u
	}
	an = aj
v:
	cQ = m.G1
	if cQ == 0 {
		goto w
	}
	a0 = an
	O = af
	i = aJ
x:
	cR = m.G1
	if cR == 0 {
		goto y
	}
	ao = a0
z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	as = ao
B:
	do = m.G1
	if do == 0 {
		n = as
		G = O
		x = i
		goto h
	}
	be = as
	bV = O
	aK = i
C:
	dp = m.G1
	if dp == 0 {
		goto D
	}
	bf = be
	bW = bV
E:
	n = bf
	G = bW
	x = aK
h:
	dq = m.G1
	if dq != 0 {
		goto F
	}
	U = base.B2i32(G&1 == 0)
G:
	dr = m.G1
	if dr == 0 {
		goto H
	}
	at = U
	P = G
I:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto J
	}
	ax = at
K:
	dY = m.G1
	if dY == 0 {
		C = ax
		H = P
		goto i
	}
	bs = ax
	aL = P
L:
	dZ = m.G1
	if dZ != 0 {
		goto M
	}
	bt = base.I32_wrap_i64(aL)
N:
	C = bt
	H = aL
i:
	d0 = m.G1
	if d0 != 0 {
		goto O
	}
	D = base.B2i32(n&C&1 == 0)
P:
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	W = n
	X = C
R:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	aF = W
T:
	ez = m.G1
	if ez == 0 {
		N = aF
		aa = X
		ab = D
		goto b
	}
	c = aF
	p = X
U:
	eA = m.G1
	if eA != 0 {
		goto V
	}
	E = base.B2i32(c == 0)
W:
	eB = m.G1
	if eB == 0 {
		goto X
	}
Y:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
	aG = c
aa:
	eG = m.G1
	if eG == 0 {
		N = aG
		aa = p
		ab = E
		goto b
	}
	F = aG
c:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
ac:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
	bH = F
ae:
	N = bH
	aa = p
	ab = E
b:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
d:
	eN = m.G1
	if eN == 0 {
		goto ag
	}
ah:
	m.StepsLeft = b
	return
k:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 36
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(l)+12))
	eY = *(*int64)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = b4
	ai = b8
	B = b5
	J = b6
	aM = b7
	bJ = eX
	bK = eY
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = t
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = K
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 36
	m.StepsLeft = b
	return
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	g = cf
	goto n
o:
	ch = m.G0
	aN = ch - 16
	m.G0 = aN
	bL = *(*int64)(unsafe.Add(a, uint32(ai)))
	bM = bL & 1
	Q = base.B2i32(bM == 0)
	K = aN
	aH = bM
	ac = bL
	goto p
q:
	if Q != 0 {
		be = Q
		bV = aH
		aK = ac
		goto C
	}
	bN = 1
	bO = *(*int64)(unsafe.Add(a, uint32(B)))
	R = base.B2i32(bO&bN == 0)
	ad = bO
	ae = ac >> (uint(bN) % 64)
	goto r
s:
	if R != 0 {
		a0 = R
		O = ad
		i = ae
		goto x
	}
	aI = ae - ad>>1
	bP = aI - -4611686018427387904
	aO = base.B2i32(bP < 0)
	if aO != 0 {
		aj = aO
		af = aI
		aJ = bP
		goto t
	}
	bQ = 1
	*(*int64)(unsafe.Add(a, uint32(I))) = aI<<(uint(bQ)%64) | bQ
	goto d
u:
	aQ = 0
	cl = m.G1
	if cl == 2 {
		goto ai
	}
	v = af
	aR = aQ
	bR = 0
aj:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	aS = aQ
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	S = aR
	h = bR
an:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(aS == aU) != 0 {
		goto ao
	}
	d = S
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		q = aj
		r = B
		s = J
		z = af
		A = aJ
		t = 0
		goto a
	}
	an = am
	goto v
ai:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 20
	cp = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cp)))
	eZ = *(*int64)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int64)(unsafe.Add(a, uint32(ak)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = eZ
	aR = cq
	bR = e0
	goto aj
ar:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int64)(unsafe.Add(a, uint32(al))) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(al)+12)) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	am = 0
	goto e
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aS = cx
	goto al
am:
	if !(uint64(v+1073741824) <= 2147483647) {
		bS = v >> 63
		cz = *(*int32)(unsafe.Add(a, _consts[16]))
		S = cz
		h = bS ^ v - bS
		goto an
	}
	aT = 1
	am = base.I32_wrap_i64(v)<<(uint(aT)%32) | aT
	goto e
ao:
	aV = 1
	m.StepsLeft = b - 1
	cB = Fn1604(m, S, 2, aV)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == aV {
		goto ar
	}
	d = cB
	goto ap
aq:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if aW&16384 != 0 {
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(cE))) = h
	if 4294967296 <= uint64(h) {
		goto at
	}
	aZ = base.B2i32(base.I32_wrap_i64(h) != 0)
au:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aZ
av:
	if v < 0 {
		goto aw
	}
ax:
	am = d
	goto e
as:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = h
	if base.I32_wrap_i64(h) != 0 {
		goto ay
	}
	aX = 0
az:
	if 4294967296 <= uint64(h) {
		goto aA
	}
	aY = aX
aB:
	*(*int32)(unsafe.Add(a, uint32(d))) = aW&-16744449 | aY
	goto av
ay:
	aX = 32768
	goto az
aA:
	aY = 65536
	goto aB
at:
	aZ = 2
	goto au
aw:
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cF & -8193
	goto ax
w:
	*(*int64)(unsafe.Add(a, uint32(I))) = base.I64_extend_i32_u(an)
	goto d
y:
	a1 = base.B2i32(2147483647 < uint64(i+1073741824))
	if a1 != 0 {
		ao = a1
		goto z
	}
	a2 = 1
	n = base.I32_wrap_i64(i)<<(uint(a2)%32) | a2
	G = O
	x = i
	goto h
A:
	a3 = 0
	cT = m.G1
	if cT == 2 {
		goto aC
	}
	w = i
	a4 = a3
	bT = 0
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	a5 = a3
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	T = a4
	j = bT
aH:
	c8 = m.G1
	a7 = 0
	if base.B2i32(c8 == a7)|base.B2i32(a5 == a7) != 0 {
		goto aI
	}
	e = T
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bd = 1
	dn = m.G1
	if dn == bd {
		q = ao
		r = B
		s = J
		z = O
		A = i
		t = bd
		goto a
	}
	as = ar
	goto B
aC:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 20
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	e1 = *(*int64)(unsafe.Add(a, uint32(ap)))
	e2 = *(*int64)(unsafe.Add(a, uint32(ap)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	w = e1
	a4 = cY
	bT = e2
	goto aD
aL:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = w
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(aq)+12)) = j
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	ar = 0
	goto f
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a5 = c5
	goto aF
aG:
	if !(uint64(w+1073741824) <= 2147483647) {
		bU = w >> 63
		c7 = *(*int32)(unsafe.Add(a, _consts[16]))
		T = c7
		j = bU ^ w - bU
		goto aH
	}
	a6 = 1
	ar = base.I32_wrap_i64(w)<<(uint(a6)%32) | a6
	goto f
aI:
	a8 = 1
	m.StepsLeft = b - 1
	c9 = Fn1604(m, T, 2, a8)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == a8 {
		goto aL
	}
	e = c9
	goto aJ
aK:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a9&16384 != 0 {
		goto aM
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(dc))) = j
	if 4294967296 <= uint64(j) {
		goto aN
	}
	bc = base.B2i32(base.I32_wrap_i64(j) != 0)
aO:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bc
aP:
	if w < 0 {
		goto aQ
	}
aR:
	ar = e
	goto f
aM:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto aS
	}
	ba = 0
aT:
	if 4294967296 <= uint64(j) {
		goto aU
	}
	bb = ba
aV:
	*(*int32)(unsafe.Add(a, uint32(e))) = a9&-16744449 | bb
	goto aP
aS:
	ba = 32768
	goto aT
aU:
	bb = 65536
	goto aV
aN:
	bc = 2
	goto aO
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = dd & -8193
	goto aR
D:
	e3 = *(*int64)(unsafe.Add(a, uint32(B)))
	bf = base.I32_wrap_i64(aK)
	bW = e3
	goto E
F:
	U = B
	goto G
H:
	if U != 0 {
		bs = U
		aL = G
		goto L
	}
	ag = G >> 1
	bg = base.B2i32(2147483647 < uint64(ag+1073741824))
	if bg != 0 {
		at = bg
		P = ag
		goto I
	}
	bh = 1
	C = base.I32_wrap_i64(ag)<<(uint(bh)%32) | bh
	H = ag
	goto i
J:
	bi = 0
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	y = P
	bj = bi
	bX = 0
aX:
	dz = m.G1
	if dz == 2 {
		goto aY
	}
	bk = bi
aZ:
	dG = m.G1
	if dG == 0 {
		goto a0
	}
	V = bj
	k = bX
a1:
	dI = m.G1
	bm = 0
	if base.B2i32(dI == bm)|base.B2i32(bk == bm) != 0 {
		goto a2
	}
	f = V
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		q = n
		r = at
		s = J
		z = P
		A = x
		t = 2
		goto a
	}
	ax = aw
	goto K
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dx)))
	e4 = *(*int64)(unsafe.Add(a, uint32(au)))
	e5 = *(*int64)(unsafe.Add(a, uint32(au)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(au)+8))
	y = e4
	bj = dy
	bX = e5
	goto aX
a5:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int64)(unsafe.Add(a, uint32(av))) = y
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = k
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 20
	aw = 0
	goto g
aY:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bk = dF
	goto aZ
a0:
	if !(uint64(y+1073741824) <= 2147483647) {
		bY = y >> 63
		dH = *(*int32)(unsafe.Add(a, _consts[16]))
		V = dH
		k = bY ^ y - bY
		goto a1
	}
	bl = 1
	aw = base.I32_wrap_i64(y)<<(uint(bl)%32) | bl
	goto g
a2:
	bn = 1
	m.StepsLeft = b - 1
	dJ = Fn1604(m, V, 2, bn)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bn {
		goto a5
	}
	f = dJ
	goto a3
a4:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo&16384 != 0 {
		goto a6
	}
	dM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(dM))) = k
	if 4294967296 <= uint64(k) {
		goto a7
	}
	br = base.B2i32(base.I32_wrap_i64(k) != 0)
a8:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = br
a9:
	if y < 0 {
		goto ba
	}
bb:
	aw = f
	goto g
a6:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = k
	if base.I32_wrap_i64(k) != 0 {
		goto bc
	}
	bp = 0
bd:
	if 4294967296 <= uint64(k) {
		goto be
	}
	bq = bp
bf:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo&-16744449 | bq
	goto a9
bc:
	bp = 32768
	goto bd
be:
	bq = 65536
	goto bf
a7:
	br = 2
	goto a8
ba:
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dN & -8193
	goto bb
M:
	bt = bs
	goto N
O:
	D = J
	goto P
Q:
	if D != 0 {
		c = n
		p = C
		goto U
	}
	bu = 1
	ay = n>>(uint(bu)%32) - C>>(uint(bu)%32)
	bv = 0
	az = base.B2i32(ay+1073741824 < bv)
	if az != bv {
		W = ay
		X = az
		goto R
	}
	bw = 1
	N = ay<<(uint(bw)%32) | bw
	aa = az
	ab = D
	goto b
S:
	aA = 0
	d3 = m.G1
	if d3 == 2 {
		goto bg
	}
	L = W
	bx = aA
	by = aA
bh:
	eb = m.G1
	if eb == 2 {
		goto bi
	}
	bz = aA
bj:
	ei = m.G1
	if ei == 0 {
		goto bk
	}
	Y = bx
	Z = by
bl:
	ek = m.G1
	bB = 0
	if base.B2i32(ek == bB)|base.B2i32(bz == bB) != 0 {
		goto bm
	}
	o = Y
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ey = m.G1
	if ey == 1 {
		q = W
		r = X
		s = D
		z = H
		A = x
		t = 3
		goto a
	}
	aF = bF
	goto T
bg:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	L = d8
	bx = d9
	by = ea
	goto bh
bp:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = L
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = Z
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bF = 0
	goto j
bi:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bz = eh
	goto bj
bk:
	bA = L >> 31
	ej = *(*int32)(unsafe.Add(a, _consts[16]))
	Y = ej
	Z = bA ^ L - bA
	goto bl
bm:
	aC = 1
	m.StepsLeft = b - 1
	el = Fn1604(m, Y, aC, aC)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == aC {
		goto bp
	}
	o = el
	goto bn
bo:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if aD&16384 != 0 {
		goto bq
	}
	eo = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = Z
	bD = aD
	bE = 1
br:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bE
	if L < 0 {
		goto bs
	}
bt:
	bF = o
	goto j
bq:
	bC = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	bD = bC
	bE = Z
	goto br
bs:
	*(*int32)(unsafe.Add(a, uint32(o))) = bD & -8193
	goto bt
V:
	E = D
	goto W
X:
	if E != 0 {
		F = c
		goto c
	}
	if c&3 != 0 {
		F = c
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if eC&31 != 10 {
		F = c
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	eE = Fn1664(m, c, p)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		q = c
		r = p
		s = E
		z = H
		A = x
		t = 4
		goto a
	}
	aG = eE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	goto ac
ad:
	bG = 1
	m.StepsLeft = b - 1
	eJ = Fn6978(m, F, 45, bG, K)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bG {
		q = F
		r = p
		s = E
		z = H
		A = x
		t = 5
		goto a
	}
	bH = eJ
	goto ae
af:
	m.StepsLeft = b - 1
	Fn6574(m, I, N)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		q = N
		r = aa
		s = ab
		z = H
		A = x
		t = 6
		goto a
	}
	goto d
ag:
	m.G0 = K + 16
	goto ah
}
func Fn6707(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bh, bi, bj, bk, bl, d, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, g, ap, aq, ac, ar, k, l, n, o, p, q, r, by int32
	var bz, bA, bB, bC, bD, bE, s, bF, bG, as, bH, at, ad, ae, f, bI int32
	var au, av, bJ, bK, z, h, bL, A, bM, aw, t, bN, bO, bP, bQ, bR int32
	var B, bS, bT, bU, bV, C, ax, ay, az, bW, bX, bY, bZ, b0, b1, b2 int32
	var aA, b3, b4, af, aB, aC, aD, aE, aF, b5, D, b6, aG, E, aH, F int32
	var b7, aI, b8, aJ, aK, aL, aM, aN, b9, ag, ah, ca, aO, cb, cc, cd int32
	var ce, cf, cg, ch, ci, G, cj, ck, cl, cm, aP, cn, co, H, u, cp int32
	var cq, aQ, cr, ai, cs, I, ct, cu, v, w, cv, cw, cx, J, cy, aj int32
	var ak, al, cz, cA, K, cB, cC, am, cD, aR, cE, aS, aT, cF, cG, aU int32
	var aV, L, aW, N, an, aX, x, aY, i, ao, aZ, a0, cH, a1, a2, a3 int32
	var cI, O, j, y, P, cJ, a4, cK, cL, cM, cN, a5, a6, cO, cP, a7 int32
	var cQ, a8, Q, a9, ba, bb, bc, bd, be, bf, cR, bg, cS, cT, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, cU, cV, cW, cX, cY, cZ, e int32
	var c0, c1, c2 int32
	var c3, c4, c5 int64
	c = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	g = l0
	ap = c
	aq = c
	ac = c
	ar = c
	k = c
	l = c
	n = c
	o = c
	p = c
	q = c
	r = c
i:
	by = m.G1
	if by == 2 {
		goto j
	}
	s = c
k:
	bF = m.G1
	if bF == 0 {
		goto l
	}
	ad = ap
	ae = aq
	f = ar
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	z = ad
	h = ae
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	A = z
q:
	bM = m.G1
	aw = 0
	if base.B2i32(bM == aw)|base.B2i32(s == aw) != 0 {
		goto r
	}
s:
	aP = A
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	H = aP
	u = ac
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
	ai = H
x:
	cs = m.G1
	if cs != 0 {
		goto y
	}
	I = base.B2i32(ai == 0)
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	v = I
	w = u
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	J = h
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
F:
	aj = v
	ak = J
	al = w
c:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	aU = ak
	aV = k
	L = l
	aW = n
	N = o
	an = q
H:
	aX = aj
	x = aU
	aY = al
	i = aV
	ao = aW
	aZ = p
	a0 = r
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto J
	}
	O = aX
	j = aY
	y = aZ
	P = a0
K:
	cJ = m.G1
	a4 = 0
	if P&base.B2i32(cJ == a4) == a4 {
		goto L
	}
M:
	cQ = m.G1
	if cQ == 0 {
		goto N
	}
	a9 = O
	ba = i
	bb = y
O:
	bc = a9
	bd = j
	be = ba
	bf = bb
P:
	cR = m.G1
	if cR == 0 {
		goto Q
	}
a:
	cS = m.G1
	if cS == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 48
	bl = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bm
	ap = bx
	aq = bn
	ac = bo
	ar = bp
	k = bq
	l = br
	n = bs
	o = bt
	p = bu
	q = bv
	r = bw
	goto i
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = ab
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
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
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 48
	m.StepsLeft = b
	return
j:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	s = bE
	goto k
l:
	bG = m.G0
	as = bG - 16
	m.G0 = as
	bH = *(*int32)(unsafe.Add(a, uint32(g)))
	at = bH & 32512
	ad = base.B2i32(base.I32_popcnt(at) != 1)
	ae = at
	f = as
	goto m
n:
	if ad != 0 {
		goto a
	}
	au = base.I32_ctz(ae)
	if 14 < uint32(au) {
		goto a
	}
	av = au - 8
	if int32(base.Ui32(int32(113))>>(uint(av)%32))&1 == 0 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(av<<2)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bK = *(*int32)(unsafe.Add(a, _consts[5]))
	z = bK
	h = bJ
	goto o
p:
	if z != 0 {
		aP = z
		goto t
	}
	A = f + 8
	goto q
r:
	t = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	C = A
	ax = t
	ay = t
	az = t
U:
	bW = m.G1
	if bW == 2 {
		goto V
	}
	aA = t
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	aG = t
	E = ax
	aH = ay
	F = az
Y:
	b7 = m.G1
	if b7 == 0 {
		goto Z
	}
	ah = aH
aa:
	ca = m.G1
	aO = 0
	if base.B2i32(ca == aO)|base.B2i32(aA == aO) != 0 {
		goto ab
	}
d:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
e:
	cm = m.G1
	if cm == 1 {
		R = A
		S = h
		T = ac
		U = k
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = 0
		goto b
	}
	goto s
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bS
	ax = bV
	ay = bT
	az = bU
	goto U
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto e
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aA = b2
	goto W
X:
	b4 = m.G0
	af = b4 - 16
	m.G0 = af
	aB = *(*int32)(unsafe.Add(a, _consts[46]))
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	if aC != 0 {
		D = aC
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		D = aE
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	D = b5
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	aG = base.B2i32(D != b6)
	E = af
	aH = D
	F = aB
	goto Y
Z:
	if aG == 0 {
		goto ae
	}
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	if aK != 0 {
		ag = aK
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if aN == aM {
		ag = aM
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	ag = b9
g:
	ah = ag
	goto aa
ae:
	aI = F + 48
	b8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	goto d
ab:
	m.StepsLeft = b - 1
	Fn7437(m, ah, F, C)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ad
	}
	goto d
ac:
	m.G0 = E + 16
	goto e
u:
	co = *(*int32)(unsafe.Add(a, _consts[81]))
	H = co
	u = f + 12
	goto v
w:
	m.StepsLeft = b - 1
	cq = Fn5818(m, H, 16976656, u)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cr = m.G1
	if cr == aQ {
		R = H
		S = h
		T = u
		U = k
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = aQ
		goto b
	}
	ai = cq
	goto x
y:
	I = ai
	goto z
A:
	if I != 0 {
		aj = I
		ak = h
		al = u
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	v = cu
	w = f + 12
	goto B
C:
	m.StepsLeft = b - 1
	cw = Fn5818(m, v, h, w)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		R = v
		S = h
		T = w
		U = k
		V = l
		W = n
		X = o
		Y = p
		Z = q
		aa = r
		ab = 2
		goto b
	}
	J = cw
	goto D
E:
	if J != 0 {
		aj = v
		ak = J
		al = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	goto F
G:
	cA = *(*int32)(unsafe.Add(a, _consts[5]))
	if cA == 0 {
		goto af
	}
ag:
	aS = g + 60
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT <= 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(cF+12)))
	aU = 16
	aV = 0
	L = aS
	aW = aT
	N = g + 48
	an = cG
	goto H
af:
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	cB = *(*int32)(unsafe.Add(a, uint32(K+184)))
	cC = *(*int32)(unsafe.Add(a, uint32(K+44)))
	if cB == cC {
	}
	am = K + 48
	cD = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = cD - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = aR
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aR
	cE = *(*int32)(unsafe.Add(a, uint32(am)))
	if cE == 0 {
		goto ah
	}
ai:
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(K+44))) = 0
	goto ai
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = x + a1 - 16
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	cI = *(*int32)(unsafe.Add(a, uint32(a3)))
	O = a1
	j = a2
	y = a3
	P = base.B2i32(an != cI)
	goto K
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(s == 3) != 0 {
		goto aj
	}
ak:
	cM = m.G1
	if cM == 0 {
		goto al
	}
	goto M
aj:
	m.StepsLeft = b - 1
	Fn6694(m, y)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		R = O
		S = x
		T = j
		U = i
		V = L
		W = ao
		X = N
		Y = y
		Z = an
		aa = P
		ab = 3
		goto b
	}
	goto ak
al:
	cN = *(*int32)(unsafe.Add(a, uint32(N)))
	a5 = x + cN
	a6 = *(*int32)(unsafe.Add(a, uint32(a5-12)))
	cO = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	Fn2967(m, a6)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = cP - 1
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	bc = a7
	bd = cO - a6
	be = i
	bf = y
	goto P
N:
	a8 = i * 24
	Q = a8 + O
	c3 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(Q))) = c5
	a9 = Q
	ba = i + 1
	bb = a8
	goto O
Q:
	bg = ao - 1
	if bg != 0 {
		aX = bc
		x = x + 24
		aY = bd
		i = be
		ao = bg
		aZ = bf
		a0 = P
		goto I
	}
	goto a
R:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cT & -32513
	m.G0 = f + 16
	goto S
}
func Fn6833(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, b, w, x int32
	var y, z, A, am, an, ao, ap, aq, ar, as, p, at, au, B, C, D int32
	var E, h, e, av, aw, F, G, H, I, l, J, d, ax, ay, K, L int32
	var q, az, N, O, j, aA, P, Q, n, aB, R, S, r, aC, s, T int32
	var aD, U, V, aE, aF, aG, aH, o, t, u, aI, W, aJ, aK, v, aL int32
	var aM, aN, X, aO, aP, aQ, aR, k, Y, aS, aT, Z, aa, aU, aV, aW int32
	var aX, aY, aZ, i, a0, a1, a2 int32
	f = 0
	ab = m.G1
	if ab == 2 {
		goto h
	}
	b = l0
	w = f
	x = f
	y = f
	z = f
	A = f
i:
	am = m.G1
	if am == 2 {
		goto j
	}
	p = f
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	E = w
	h = x
	e = z
m:
	av = m.G1
	if av == 0 {
		goto n
	}
	s = E
	T = y
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	o = s
	t = T
	u = A
q:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(p == W) != 0 {
		goto r
	}
	v = o
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 1) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
b:
	aR = m.G1
	if aR == 0 {
		goto A
	}
a:
	aT = m.G1
	if aT == 0 {
		goto B
	}
C:
	m.StepsLeft = c
	return
h:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+20))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ag
	w = al
	x = ah
	y = ai
	z = aj
	A = ak
	goto i
f:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aa
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 24
	m.StepsLeft = c
	return
j:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	p = as
	goto k
l:
	au = m.G0
	B = au - 16
	m.G0 = B
	C = 0
	D = base.B2i32(b == C)
	E = D
	h = D | base.B2i32(b&3 != C)
	e = B
	goto m
n:
	if h == 0 {
		goto D
	}
	F = base.I32_rotl(b, int32(31))
	G = base.B2i32(5 < uint32(F))
	H = 1
	if H<<(uint(F)%32)&43 != 0 {
		goto E
	}
	I = H
F:
	if I == 0 {
		n = G
		goto c
	}
	l = b&1 | 20
G:
	J = base.B2i32(uint32(l) < 4)
	if uint32(l) < 4 {
		goto a
	}
	if l == 26 {
		goto H
	}
	if h != 0 {
		n = J
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = base.B2i32(j&31 != 26)
	if j&31 != 26 {
		n = aA
		goto c
	}
	P = base.B2i32(j&127002 == 53274)
	if j&127002 == 53274 {
		n = P
		goto c
	}
	if j&131072 != 0 {
		goto I
	}
	Q = 1610612736
J:
	R = P
	S = Q
K:
	if S&67633151 != 0 {
		r = R
		goto d
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	s = aC&31 - 9
	T = r
	goto o
L:
	if d&131072 == 0 {
		goto a
	}
	r = ax
	goto d
c:
	aB = *(*int32)(unsafe.Add(a, uint32(b+8)))
	R = n
	S = aB
	goto K
D:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	l = aw & 31
	goto G
E:
	I = G
	goto F
H:
	if h != 0 {
		q = J
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = base.B2i32(d&127007 == 53274)
	if d&127007 == 53274 {
		goto L
	}
	ay = base.B2i32(d&31 != 26)
	if d&31 != 26 {
		q = ay
		goto e
	}
	K = base.B2i32(d&127002 == 53274)
	if d&127002 == 53274 {
		q = K
		goto e
	}
	if d&131072 != 0 {
		goto M
	}
	L = 1610612736
N:
	N = K
	O = L
O:
	if O&67633151 != 0 {
		r = N
		goto d
	}
	goto a
e:
	az = *(*int32)(unsafe.Add(a, uint32(b+8)))
	N = q
	O = az
	goto O
M:
	L = 1879048193
	goto N
I:
	Q = 1879048193
	goto J
p:
	switch s {
	case 0:
		goto P
	default:
	case 3:
		goto y
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	V = U + 92
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if b == aE {
		goto Q
	}
R:
	aF = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	if aF != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, _consts[5]))
	if aG != 0 {
	}
	aH = *(*int32)(unsafe.Add(a, _consts[82]))
	o = aH
	t = e + 8
	u = e + 4
	goto q
P:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto b
Q:
	*(*int64)(unsafe.Add(a, uint32(V))) = 42949672970
	goto R
r:
	m.StepsLeft = c - 1
	aJ = Fn5829(m, o, t, u)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		Z = o
		aa = 0
		goto f
	}
	v = aJ
	goto s
t:
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	if aM != 0 {
	}
	if v != 0 {
		goto b
	}
	goto u
v:
	m.StepsLeft = c - 1
	Fn2365(m, 16836591, 0)
	a = m.M
	c = m.StepsLeft
	X = 1
	aO = m.G1
	if aO == X {
		Z = v
		aa = X
		goto f
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto b
A:
	if h != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&127007 == 53274 {
		goto S
	}
	if k&31 != 26 {
		goto g
	}
	if k&127002 != 53274 {
		*(*int32)(unsafe.Add(a, uint32(b))) = k & -131078
		goto a
	}
g:
	Y = b + 8
	aS = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aS & 1677197312
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(b))) = k & -204806
	goto a
B:
	m.G0 = e + 16
	goto C
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cR = Fn6875(m, c, J)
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
	dd = Fn6875(m, X, Y)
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
	dk = Fn2373(m, Z, 18011624)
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
	dp = Fn2373(m, aa, 18011688)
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
	ds = *(*int32)(unsafe.Add(a, _consts[46]))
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
	dw = Fn6378(m, Q)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[83]))
	ak = d7
	al = bM
	goto a3
a4:
	if ak == 0 {
		goto ba
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[84]))
	if d9 == 0 {
		a8 = ak
		goto l
	}
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bN
	am = bN
	goto a5
ba:
	a8 = 18637072
	goto l
a6:
	m.StepsLeft = b - 1
	eb = Fn7216(m, am)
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
	ev = Fn5818(m, ap, R, S)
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
	eE = Fn6882(m, az, J, 0)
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
	E = 18011624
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
	Fn2371(m, aH, E)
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
	Fn2372(m, j, bc)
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
	G = 18011688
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
	Fn2371(m, aP, G)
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
	Fn2372(m, k, bg)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[46]))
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
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, c int32
	var t, g, i, H, u, v, w, ay, h, az, aA, aB, aC, aD, aE, aF int32
	var x, aG, I, aH, aI, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, J, aW, aX, K, aY, aZ, a0, a1, a2, a3, L, a4, a5 int32
	var a6, a7, a8, N, a9, b, ba, y, bb, O, P, z, Q, bc, o, R int32
	var A, S, bd, B, be, T, bf, U, V, W, bg, X, Y, p, q, k int32
	var C, D, bh, E, F, bi, Z, bj, G, bk, aa, r, ab, bl, s, ac int32
	var bm, ad, l, bn, ae, af, ag, ah, ai, aj, ak, bo, bp, bq, br, bs int32
	var bt, f, bu, bv, bw int32
	j = 0
	al = m.G1
	if al == 2 {
		goto k
	}
	c = l0
	t = l1
	g = l2
	i = l3
	H = j
	u = j
	v = j
	w = j
l:
	ay = m.G1
	if ay != 0 {
		goto m
	}
	h = 10
n:
	az = m.G1
	if az == 2 {
		goto o
	}
	x = j
p:
	aG = m.G1
	I = 0
	if base.B2i32(aG == I)|base.B2i32(x == I) != 0 {
		goto q
	}
	b = t
r:
	ba = m.G1
	if ba != 0 {
		goto s
	}
	y = base.B2i32(b == 0)
t:
	bb = m.G1
	if bb == 0 {
		goto u
	}
	p = i
	q = h
	k = y
	C = v
	D = w
v:
	bh = m.G1
	if bh == 0 {
		goto w
	}
	F = q
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(x == 1) != 0 {
		goto y
	}
z:
	G = F
g:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	ad = G
B:
	l = ad
a:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aq
	t = ax
	g = ar
	i = as
	H = at
	u = au
	v = av
	w = aw
	goto l
h:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ak
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 32
	m.StepsLeft = d
	return 0
m:
	h = H
	goto n
o:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	x = aF
	goto p
q:
	aH = m.G1
	if aH == 2 {
		goto D
	}
	n = c
E:
	aO = m.G1
	aP = m.G1
	if aP == 2 {
		goto F
	}
	J = 0
G:
	if base.B2i32(aO == 0)|base.B2i32(J == 0) != 0 {
		goto H
	}
	K = n
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = m.G1
	if a9 == 1 {
		ae = t
		af = i
		ag = h
		ah = u
		ai = v
		aj = w
		ak = 0
		goto h
	}
	b = N
	goto r
D:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	n = aN
	goto E
K:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + L
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = n
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + L
	N = 0
	goto i
F:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	J = aV
	goto G
H:
	m.StepsLeft = d - 1
	aW = Fn6831(m, n)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto K
	}
	K = aW
	goto I
J:
	N = K
	goto i
s:
	y = u
	goto t
u:
	if y != 0 {
		l = h
		goto a
	}
	O = 0
	P = base.B2i32(c == O) | base.B2i32(c&3 != O)
	if P != 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 != 26 {
		goto b
	}
	if z&127002 == 53274 {
		goto b
	}
	if z&131072 != 0 {
		goto L
	}
	Q = 1610612736
M:
	o = Q
N:
	R = b & 3
	if R != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A&31 != 26 {
		goto c
	}
	if A&127002 == 53274 {
		goto c
	}
	if A&131072 != 0 {
		goto O
	}
	S = 1610612736
P:
	B = S
Q:
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if be != o&-1945632769 {
		l = h
		goto a
	}
	T = int32(uint32(B)>>19) & 127
	bf = *(*int32)(unsafe.Add(a, _consts[70]))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bf+B&524287*20+17))))
	if uint32(U) < uint32(T) {
		goto R
	}
	V = U
S:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(V) <= uint32(W) {
		l = h
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = 524287
	Y = bg&X | o&2146959360
	if Y == X {
		l = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(W<<2+b+12))) = g
	p = Y
	q = base.B2i32(g == 0)
	k = o
	C = P
	D = R
	goto v
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = bc
	goto N
L:
	Q = 1879048193
	goto M
c:
	bd = *(*int32)(unsafe.Add(a, uint32(b+8)))
	B = bd
	goto Q
O:
	S = 1879048193
	goto P
R:
	V = T
	goto S
w:
	if q != 0 {
		G = q
		goto g
	}
	E = g & 3
	if E != 0 {
		G = E
		goto g
	}
	F = E
	goto x
y:
	m.StepsLeft = d - 1
	Fn2819(m, b, g)
	a = m.M
	d = m.StepsLeft
	Z = 1
	bj = m.G1
	if bj == Z {
		ae = b
		af = p
		ag = F
		ah = k
		ai = C
		aj = D
		ak = Z
		goto h
	}
	goto z
A:
	if p == k {
		goto d
	}
	aa = p & 470286335
	if C != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 26 {
		goto e
	}
	if r&127002 == 53274 {
		goto e
	}
	if k&268435456 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r & -131078
j:
	if D != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s&31 != 26 {
		goto f
	}
	if s&127002 == 53274 {
		goto f
	}
	if k&268435456 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -131078
d:
	ad = g
	goto B
e:
	ab = c + 8
	bl = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bl&1677197312 | aa
	goto j
T:
	*(*int32)(unsafe.Add(a, uint32(c))) = r | 131072
	goto j
f:
	ac = b + 8
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aa | bm&1677197312
	goto d
U:
	*(*int32)(unsafe.Add(a, uint32(b))) = s | 131072
	goto d
C:
	m.StepsLeft = d
	return l
}
func Fn7146(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var e, Z, aF, aG, h, aH, aI, aJ, n, bT, bU, bV, bW, bX, bY, bZ int32
	var k, b0, b1, f, z, aa, aK, aL, aM, aN, b2, b3, aO, b4, ab, d int32
	var ac, i, A, J, b5, aP, b6, b7, o, b8, b9, ca, cb, cc, cd, ce int32
	var aQ, cf, cg, c, aR, ch, ci, ad, cj, ck, cl, cm, cn, co, cp, cq int32
	var aS, cr, aT, cs, ae, ct, aU, cu, cv, cw, cx, cy, cz, cA, aV, cB int32
	var cC, cD, aW, aX, cE, p, cF, aY, af, ag, cG, aZ, cH, cI, a0, a1 int32
	var cJ, cK, B, C, D, cL, cM, cN, ah, cO, E, K, L, N, cP, ai int32
	var cQ, cR, cS, cT, cU, a2, cV, cW, a3, a4, cX, cY, cZ, c0, c1, c2 int32
	var c3, a5, c4, c5, a6, c6, O, P, c7, c8, a7, Q, c9, a8, da, db int32
	var a9, aj, dc, dd, de, df, dg, dh, di, ba, dj, dk, dl, bb, dm, ak int32
	var dn, do, R, dp, al, dq, dr, bc, am, bd, be, bf, bg, ds, dt, S int32
	var du, an, dv, bh, ao, ap, bi, dw, F, dx, dy, T, dz, aq, q, ar int32
	var U, as, dA, dB, G, dC, H, dD, dE, dF, dG, dH, V, dI, dJ, dK int32
	var dL, W, bj, bk, bl, dM, dN, dO, dP, dQ, dR, dS, bm, dT, dU, bn int32
	var bo, bp, bq, dV, br, bs, bt, dW, dX, dY, at, bu, au, av, aw, bv int32
	var bw, ax, dZ, bx, d0, d1, d2, d3, d4, d5, d6, d7, X, d8, d9, ea int32
	var by, eb, ay, ec, ed, az, ee, bz, aA, aB, bA, ef, I, eg, eh, Y int32
	var ei, ej, aC, ek, el, em, en, eo, ep, eq, er, aD, es, et, eu, ev int32
	var ew, ex, ey, bB, ez, bC, eA, aE, eB, bD, eC, eD, eE, eF, eG, eH int32
	var eI, bE, eJ, eK, eL, eM, eN, eO, eP, r, s, t, u, v, w, x int32
	var y, eQ, eR, eS, eT, eU, eV, j, eW, eX, eY int32
	l = 0
	bF = m.G1
	if bF == 2 {
		goto l
	}
	e = l0
	Z = l1
	aF = l
	aG = l
	h = 1
	aH = l
	aI = l
	aJ = l
	n = l
m:
	bT = m.G1
	if bT == 2 {
		goto n
	}
	k = l
o:
	b0 = m.G1
	if b0 == 0 {
		goto p
	}
	d = aF
	ac = aG
	i = aH
	A = aI
	J = aJ
q:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(k == aP) != 0 {
		goto r
	}
	o = ac
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	p = J
w:
	cF = m.G1
	if cF == 0 {
		goto x
	}
	af = o
	ag = A
y:
	cG = m.G1
	if cG == 0 {
		goto z
	}
	B = af
	C = ag
	D = n
A:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
	ah = e
C:
	cO = m.G1
	if cO == 0 {
		am = ah
		bd = B
		be = h
		bf = C
		bg = D
		goto D
	}
	E = ah
	K = B
	L = C
	N = D
E:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = h
G:
	dn = m.G1
	if dn == 0 {
		goto H
	}
	R = ak
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
	bc = E
K:
	am = bc
	bd = K
	be = R
	bf = L
	bg = N
D:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	aq = am
	q = bd
	ar = be
	U = bf
	as = bg
M:
	dA = m.G1
	if dA == 0 {
		goto N
	}
	G = i
O:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
	ay = aq
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	aC = ar
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto T
	}
U:
	eP = m.G1
	if eP == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = bK
	Z = bS
	aF = bM
	aG = bN
	h = bR
	aH = bO
	aI = bP
	aJ = bQ
	n = bL
	goto m
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 36
	m.StepsLeft = b
	return
n:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	k = bZ
	goto o
p:
	b1 = m.G0
	f = b1 - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 2
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 10
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(z+aK)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+aK)))
	aO = base.B2i32(b2 != b3)
	if aO == aa {
		goto W
	}
	ab = aa
X:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ab
	d = f
	ac = ab
	i = z
	A = aL
	J = aO
	goto q
W:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	ab = b4
	goto X
r:
	m.StepsLeft = b - 1
	b6 = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = e
		s = ac
		t = h
		u = i
		v = A
		w = J
		x = n
		y = 0
		goto a
	}
	o = b6
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85]))) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto Y
	}
	c = o
	aR = 0
Z:
	ch = m.G0
	ci = m.G1
	if ci != 0 {
		goto aa
	}
	ad = ch
ab:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ac
	}
	aS = 0
ad:
	if base.B2i32(cj == 0)|base.B2i32(aS == 0) != 0 {
		goto ae
	}
	aU = c
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	cE = m.G1
	if cE == aX {
		r = e
		s = o
		t = h
		u = i
		v = A
		w = J
		x = n
		y = aX
		goto a
	}
	p = aW
	goto w
ah:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = c
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	aW = 0
	goto g
Y:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	c = cf
	aR = cg
	goto Z
aa:
	ad = aR
	goto ab
ac:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aS = cq
	goto ad
ae:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	switch cr {
	case 0:
		goto ai
	case 1:
		goto aj
	default:
	case 3:
		goto ak
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ct = m.G1
	if ct == 1 {
		goto ah
	}
	aU = ae
	goto af
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 24584
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 8
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[89])) = c
	m.StepsLeft = b - 1
	Fn8223(m, c)
	a = m.M
	b = m.StepsLeft
	ae = -1
	goto d
ak:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = 2
	*(*int32)(unsafe.Add(a, _consts[87])) = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	ae = cs
	goto d
aj:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = 2
	aT = 0
	*(*int32)(unsafe.Add(a, _consts[87])) = aT
	ae = aT
	goto d
ag:
	m.G0 = ad
	aW = aU
	goto g
x:
	if p != 0 {
		aq = e
		q = o
		ar = h
		U = A
		as = n
		goto M
	}
	aY = d + 8
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aY
	af = base.B2i32(e == 0)
	ag = aY
	goto y
z:
	if af != 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	cH = base.B2i32(aZ&31 == 5)
	if aZ&31 == 5 {
		E = e
		K = cH
		L = ag
		N = n
		goto E
	}
h:
	cI = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cI
	if n != 0 {
		goto al
	}
	a0 = 1
am:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ+12)))
	B = a1
	C = cK
	D = a0
	goto A
al:
	a0 = 4
	goto am
B:
	m.StepsLeft = b - 1
	cM = Fn7121(m, B, e, 3569, h, Z, D, C)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		r = e
		s = B
		t = h
		u = i
		v = C
		w = p
		x = D
		y = 2
		goto a
	}
	ah = cM
	goto C
F:
	ai = 0
	cQ = m.G1
	if cQ == 2 {
		goto an
	}
	a3 = ai
	a4 = ai
ao:
	cX = m.G1
	if cX == 2 {
		goto ap
	}
	a5 = ai
aq:
	c4 = m.G1
	if c4 == 0 {
		goto ar
	}
	O = a3
	P = a4
as:
	c7 = m.G1
	if c7 == 0 {
		goto at
	}
	Q = O
au:
	c9 = m.G1
	a8 = 0
	if base.B2i32(c9 == a8)|base.B2i32(a5 == a8) != 0 {
		goto av
	}
	a9 = Q
aw:
	aj = a9
i:
	dc = m.G1
	if dc == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dm = m.G1
	if dm == 1 {
		r = E
		s = K
		t = h
		u = i
		v = L
		w = p
		x = N
		y = 3
		goto a
	}
	ak = bb
	goto G
an:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = cV
	a4 = cW
	goto ao
ay:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Q
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = P
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bb = 0
	goto j
ap:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a5 = c3
	goto aq
ar:
	c5 = m.G0
	a6 = c5 - 16
	m.G0 = a6
	c6 = *(*int32)(unsafe.Add(a, _consts[83]))
	O = c6
	P = a6
	goto as
at:
	if O == 0 {
		goto az
	}
	c8 = *(*int32)(unsafe.Add(a, _consts[84]))
	if c8 == 0 {
		aj = O
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a7
	Q = a7
	goto au
az:
	aj = 18637072
	goto i
av:
	m.StepsLeft = b - 1
	da = Fn7216(m, Q)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto ay
	}
	a9 = da
	goto aw
ax:
	m.G0 = P + 16
	bb = aj
	goto j
H:
	do = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	R = do
	goto I
J:
	al = 0
	m.StepsLeft = b - 1
	dq = Fn7142(m, R, E, al, al, al)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		r = E
		s = K
		t = R
		u = i
		v = L
		w = p
		x = N
		y = 4
		goto a
	}
	bc = dq
	goto K
L:
	dt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = dt
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = am
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = m.G0
	an = du - 16
	m.G0 = an
	if S == 0 {
		goto e
	}
	dv = *(*int32)(unsafe.Add(a, _consts[46]))
	if dv != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn8210(m, S)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = an + 16
	m.G0 = d + 48
	m.StepsLeft = b
	return
aA:
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	if bh == 0 {
		goto aB
	}
	F = bh
aC:
	if F == 0 {
		T = F
		goto b
	}
	dx = *(*int32)(unsafe.Add(a, _consts[19]))
	if dx != 0 {
		T = F
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dy, S)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	dz = Fn2800(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dz, S)
	a = m.M
	b = m.StepsLeft
	goto e
aB:
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		T = ap
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if bi == 0 {
		T = ap
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	F = dw
	goto aC
N:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	G = dB
	goto O
P:
	H = 0
	dD = m.G1
	if dD == 2 {
		goto aD
	}
	W = G
	bj = H
	bk = H
	bl = H
aE:
	dM = m.G1
	if dM == 2 {
		goto aF
	}
	bm = H
aG:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto aH
	}
	bn = 12
	bo = *(*int32)(unsafe.Add(a, uint32(W+bn)))
	bp = 16
	bq = bo + bp
	dV = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(W+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+bp)))
	dW = *(*int32)(unsafe.Add(a, uint32(bt+44)))
	dX = *(*int32)(unsafe.Add(a, uint32(bs+bn)))
	if dW == dX {
		goto aI
	}
	at = br
aJ:
	bu = *(*int32)(unsafe.Add(a, uint32(bo+20)))
	au = dV
	av = bu
	aw = at
	bv = base.B2i32(at == bu)
aK:
	if bv != 0 {
		goto aL
	}
	bw = 1
aM:
	ax = 0
	dZ = m.G1
	if base.B2i32(dZ == ax)|base.B2i32(bm == ax) != 0 {
		goto aN
	}
	bx = ax
aO:
	if bx != 0 {
		goto aP
	}
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		r = aq
		s = q
		t = ar
		u = G
		v = U
		w = p
		x = as
		y = 5
		goto a
	}
	ay = by
	goto Q
aD:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(V)))
	dJ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = dI
	bj = dL
	bk = dJ
	bl = dK
	goto aE
aS:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(X))) = W
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 16
	by = 0
	goto k
aF:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bm = dS
	goto aG
aH:
	au = bj
	av = bk
	aw = bl
	bv = H
	goto aK
aI:
	dY = *(*int32)(unsafe.Add(a, uint32(bt+48)))
	at = dY
	goto aJ
aL:
	bw = dT
	goto aM
aN:
	bx = bw
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn7443(m, av, aw)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		goto aS
	}
	goto aQ
aR:
	by = au
	goto k
R:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = U
	ed = m.G0
	az = ed - 16
	m.G0 = az
	if q == 0 {
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, _consts[46]))
	if ee != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn8210(m, q)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = az + 16
	ej = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aC = ej
	goto S
aT:
	bz = *(*int32)(unsafe.Add(a, _consts[5]))
	if bz == 0 {
		goto aU
	}
	I = bz
aV:
	if I == 0 {
		Y = I
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, _consts[19]))
	if eg != 0 {
		Y = I
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn2890(m, eh, q)
	a = m.M
	b = m.StepsLeft
	goto f
c:
	m.StepsLeft = b - 1
	ei = Fn2800(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, ei, q)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	aB = 0
	if aA == aB {
		Y = aB
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bA == 0 {
		Y = aB
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	I = ef
	goto aV
T:
	el = m.G1
	if el == 2 {
		goto aW
	}
	aD = aC
aX:
	es = m.G1
	if es == 2 {
		goto aY
	}
	bB = 0
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	aE = aD
a1:
	eB = m.G1
	bD = 0
	if base.B2i32(eB == bD)|base.B2i32(bB == bD) != 0 {
		goto a2
	}
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
a5:
	eO = m.G1
	if eO == 1 {
		r = ay
		s = q
		t = aC
		u = G
		v = U
		w = p
		x = as
		y = 6
		goto a
	}
	goto U
aW:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aD = er
	goto aX
a6:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bE
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aE
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bE
	goto a5
aY:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bB = ey
	goto aZ
a0:
	bC = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bC+16))) = ay
	eA = *(*int32)(unsafe.Add(a, uint32(bC+8)))
	aE = eA
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn8012(m, aE)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto a6
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, f, d, i int32
	var D, Y, k, aZ, a0, a1, a2, a3, a4, a5, l, a6, Z, aa, ab, ac int32
	var ad, g, E, F, n, G, a7, ae, af, a8, ag, ah, ai, aj, p, q int32
	var H, a9, ak, o, al, am, ba, I, bb, e, J, bc, K, an, ao, ap int32
	var r, aq, s, t, u, bd, be, ar, bf, bg, as, L, at, au, av, N int32
	var aw, ax, ay, O, bh, az, P, aA, v, w, bi, aB, bj, bk, Q, bl int32
	var x, R, S, bm, bn, aC, bo, T, bp, U, V, W, bq, aD, br, bs int32
	var bt, bu, bv, bw, bx, aE, by, bz, bA, bB, bC, bD, bE, aF, bF, bG int32
	var aG, aH, X, bH, aI, aJ, bI, bJ, bK, bL, bM, bN, bO, aK, bP, bQ int32
	var bR, bS, bT, bU, bV, y, aL, aM, bW, bX, bY, aN, bZ, z, A, B int32
	var C, b0, b1, b2, b3, b4, b5, j, b6, b7, b8 int32
	c = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	f = l0
	d = l1
	i = l2
	D = c
	Y = c
	k = c
f:
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	l = c
h:
	a6 = m.G1
	if a6 == 0 {
		goto i
	}
	g = c
	E = c
	F = c
	n = c
	G = Y
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	v = D
	w = k
l:
	bi = m.G1
	aB = 0
	if base.B2i32(bi == aB)|base.B2i32(l == aB) != 0 {
		goto m
	}
	Q = f
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	x = Q
	R = v
	S = w
p:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	T = x
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	U = T
	V = R
	W = S
t:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto u
	}
v:
	bV = m.G1
	if bV == 0 {
		goto w
	}
	y = U
	aL = V
	aM = W
x:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 3) != 0 {
		goto y
	}
	aN = y
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = aT
	d = aY
	i = aU
	D = aV
	Y = aW
	k = aX
	goto f
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = C
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	m.StepsLeft = b
	return 0
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto h
i:
	Z = 4
	aa = *(*int32)(unsafe.Add(a, uint32(d+Z)))
	ab = aa - Z
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ac
	E = ad & 8192
	F = ad
	n = aa
	G = ab
	goto j
k:
	if E == 0 {
		goto B
	}
	ag = 0
	ah = int32(uint32(F)>>15) & 127
	if ah == ag {
		al = ag
		goto C
	}
	ai = ah
	aj = g + 12
D:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(aj+ai<<2-4)))
	if q == p {
		o = p
		goto b
	}
	if q&3 != 0 {
		o = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if H&8223 != 8200 {
		o = p
		goto b
	}
	if H&32768 != 0 {
		goto E
	}
	ak = int32(uint32(H)>>16) & 15
F:
	if ak != 0 {
		x = f
		R = D
		S = k
		goto p
	}
	o = 1
b:
	if E == 0 {
		am = o
		goto c
	}
	al = int32(uint32(F)>>15)&127 - o
C:
	e = al
	J = g + 12
G:
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(i+20))) = uint8(bc)
	if uint32(d) <= uint32(n+e<<2+28) {
		U = f
		V = e
		W = k
		goto t
	}
	K = n - 8
	if e <= 0 {
		P = K
		goto d
	}
	an = e & 3
	ao = 0
	if 4 <= uint32(e) {
		goto H
	}
	au = K
	av = ao
I:
	N = J + av<<2
	aw = au
	ax = an
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 4
	O = aw + ay
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	az = ax - 1
	if az != 0 {
		N = N + ay
		aw = O
		ax = az
		goto J
	}
	P = O
d:
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(d+aA))) = P + aA
	v = e
	w = K
	goto l
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g+12)))
	I = ba - am
	if 128 < I {
		y = f
		aL = I
		aM = k
		goto x
	}
	bb = *(*int32)(unsafe.Add(a, uint32(g+20)))
	e = I
	J = bb
	goto G
B:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if af <= ae {
		am = ae
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ai = af
	aj = a8
	goto D
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(q+28)))
	ak = a9
	goto F
H:
	ap = 0
	r = ao
	aq = ap
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = r + n
	t = 4
	u = r + J
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(s-t))) = bd
	be = *(*int32)(unsafe.Add(a, uint32(u+t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	ar = 8
	bf = *(*int32)(unsafe.Add(a, uint32(u+ar)))
	*(*int32)(unsafe.Add(a, uint32(s+t))) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(s+ar))) = bg
	as = r + 16
	L = aq - t
	if ap-e&2147483644 != L {
		r = as
		aq = L
		goto K
	}
	at = as + n - 8
	if an == 0 {
		P = at
		goto d
	}
	au = at
	av = 0 - L
	goto I
m:
	m.StepsLeft = b - 1
	bj = Fn7318(m, f, d, i, v, G, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		z = f
		A = v
		B = w
		C = 0
		goto a
	}
	Q = bj
	goto n
o:
	m.StepsLeft = b
	return Q
q:
	m.StepsLeft = b - 1
	bn = Fn7273(m, x, d, i)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bo = m.G1
	if bo == aC {
		z = x
		A = R
		B = S
		C = aC
		goto a
	}
	T = bn
	goto r
s:
	m.StepsLeft = b
	return T
u:
	aD = 0
	br = m.G1
	if br == 2 {
		goto L
	}
	aE = aD
M:
	by = m.G1
	if by == 2 {
		goto N
	}
	aF = aD
O:
	bF = m.G1
	if bF == 0 {
		goto P
	}
	X = aE
Q:
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aF == aI) != 0 {
		goto R
	}
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
U:
	bU = m.G1
	if bU == 1 {
		z = U
		A = V
		B = W
		C = 2
		goto a
	}
	goto v
L:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aE = bx
	goto M
V:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + aK
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	goto U
N:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	aF = bE
	goto O
P:
	bG = m.G0
	aG = bG - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	X = aH
	goto Q
R:
	aJ = 1
	m.StepsLeft = b - 1
	Fn6950(m, X, aJ)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == aJ {
		goto V
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	bX = Fn7273(m, y, d, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		z = y
		A = aL
		B = aM
		C = 3
		goto a
	}
	aN = bX
	goto z
A:
	m.StepsLeft = b
	return aN
}
func Fn7327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aV, aW, aX, aY, aZ, l, a0, a1, a2, a3, a4, a5, a6, e, k int32
	var d, f, ak, x, al, a7, a8, a9, ba, bb, bc, bd, n, be, bf, H int32
	var am, bg, g, h, an, bh, ao, bi, bj, bk, ap, bl, bm, aq, v, y int32
	var bn, w, bo, I, bp, bq, br, bs, bt, J, bu, bv, bw, c, ar, as int32
	var bx, by, bz, bA, bB, bC, bD, z, bE, at, K, i, bF, au, av, bG int32
	var L, N, aw, ax, O, P, bH, ay, bI, bJ, az, aA, bK, aB, aC, A int32
	var bL, bM, Q, bN, R, bO, bP, aD, aE, S, aF, bQ, B, T, U, bR int32
	var bS, bT, V, W, X, Y, bU, bV, bW, bX, bY, bZ, Z, b0, b1, b2 int32
	var aa, aG, b3, ab, b4, ac, aH, ad, aI, b5, aJ, aK, aL, b6, ae, aM int32
	var C, b7, aN, aO, aP, aQ, D, b8, b9, E, ca, cb, cc, af, cd, o int32
	var j, p, ce, cf, cg, ch, ci, cj, ag, ck, aR, ah, ai, cl, cm, F int32
	var cn, co, cp, aS, aT, aU, cq, cr, aj, cs, ct, cu, r, s, t, u int32
	var cv, cw, cx, cy, cz, cA, q, cB, cC, cD int32
	G = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	e = l0
	k = l1
	d = l2
	f = l3
	ak = l4
	x = l5
	al = G
i:
	a7 = m.G1
	if a7 == 2 {
		goto j
	}
	n = G
k:
	be = m.G1
	if be == 0 {
		goto l
	}
	g = ak
	h = al
	an = G
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
o:
	bk = m.G1
	ap = 0
	if base.B2i32(bk == ap)|base.B2i32(n == ap) != 0 {
		goto p
	}
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	v = g
	y = h
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	w = y
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	ab = v
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	aK = ab
	aL = w
y:
	b6 = m.G1
	if b6 == 0 {
		goto z
	}
	aO = aK
	aP = aL
A:
	aQ = aO
	D = aP
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	E = aQ
D:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(n == 2) != 0 {
		goto E
	}
	af = e
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	o = af
	j = E
	p = D
b:
	ce = m.G1
	if ce == 0 {
		goto H
	}
I:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	ag = o
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	aR = ag
	ah = j
	ai = p
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	F = aR
O:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	aS = F
	aT = ah
	aU = ai
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	aj = aS
U:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	cu = m.G1
	if cu == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 28
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = a0
	k = a6
	d = a1
	f = a2
	ak = a3
	x = a4
	al = a5
	goto i
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = u
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = t
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	m.StepsLeft = b
	return 0
j:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	n = bd
	goto k
l:
	if f&1 != 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	H = bf
Z:
	am = 16
	bg = *(*int32)(unsafe.Add(a, uint32(d+am)))
	g = bg
	h = H
	an = H & am
	goto m
Y:
	H = int32(uint32(f)>>4) & 8191
	goto Z
n:
	if an != 0 {
		o = e
		j = g
		p = h
		goto b
	}
	switch g {
	case 0:
		goto c
	case 1:
		goto aa
	default:
	}
	ao = 65
	if h&ao != ao {
		goto f
	}
	if g == 2 {
		goto c
	}
f:
	if h&32 == 0 {
		o = e
		j = g
		p = h
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bj != g {
		o = e
		j = g
		p = h
		goto b
	}
c:
	goto o
aa:
	if h&65 == 0 {
		goto f
	}
	goto c
p:
	m.StepsLeft = b - 1
	Fn7259(m, k, d, f, -2)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		r = e
		s = g
		t = h
		u = 0
		goto a
	}
	goto q
r:
	aq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	v = aq
	y = base.B2i32(aq == 0)
	goto s
t:
	if y != 0 {
		aK = v
		aL = y
		goto y
	}
	w = d + 12
	goto u
v:
	I = 0
	bp = m.G1
	if bp == 2 {
		goto ab
	}
	c = v
	ar = I
	as = I
ac:
	bx = m.G1
	if bx == 2 {
		goto ad
	}
	z = I
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
	K = ar
	i = as
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	O = K
	P = i
ai:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(z == ay) != 0 {
		goto aj
	}
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	az = O
	aA = P
am:
	bK = m.G1
	if bK != 0 {
		goto an
	}
	aB = c + 12
ao:
	aC = az
	A = aB
ap:
	bL = m.G1
	if bL == 0 {
		goto aq
	}
	Q = aC
ar:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(z == 1) != 0 {
		goto as
	}
	aD = c
at:
	aE = aD
	S = Q
	aF = A
au:
	bQ = m.G1
	if bQ == 0 {
		goto av
	}
	B = aE
	T = S
	U = aF
g:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(z == 2) != 0 {
		goto aw
	}
ax:
	bT = m.G1
	if bT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = 1
	b3 = m.G1
	if b3 == aG {
		r = e
		s = v
		t = w
		u = aG
		goto a
	}
	ab = aa
	goto w
ab:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 12
	bt = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	c = bu
	ar = bv
	as = bw
	goto ac
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = Y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 12
	aa = 0
	goto d
ad:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	z = bD
	goto ae
af:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	K = at & 8192
	i = at
	goto ag
ah:
	if K == 0 {
		goto az
	}
	L = i & 4161536
	if L != 0 {
		az = L
		aA = i
		goto am
	}
	N = L
aA:
	if c == 0 {
		B = c
		T = N
		U = i
		goto g
	}
	if i&2048|c&3 != 0 {
		B = c
		T = N
		U = i
		goto g
	}
	aw = 2
	ax = base.B2i32(i&16415 != 16389)
	if i&16415 != 16389 {
		aE = c
		S = aw
		aF = ax
		goto au
	}
	O = aw
	P = ax
	goto ai
az:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = base.B2i32(au == 0)
	if au == 0 {
		N = av
		goto aA
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = av
	A = bG
	goto ap
aj:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		V = c
		W = O
		X = P
		Y = 0
		goto e
	}
	goto ak
al:
	aa = 2
	goto d
an:
	aB = aA
	goto ao
aq:
	bM = *(*int32)(unsafe.Add(a, uint32(A)))
	Q = bM
	goto ar
as:
	R = 1
	m.StepsLeft = b - 1
	bO = Fn1433(m, c, R)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == R {
		V = c
		W = Q
		X = A
		Y = R
		goto e
	}
	aD = bO
	goto at
av:
	aa = S
	goto d
aw:
	m.StepsLeft = b - 1
	Fn2455(m, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		V = B
		W = T
		X = U
		Y = 2
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	ac = 4
	aH = k + ac
	ad = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = ad - ac
	b5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = b5
	*(*int32)(unsafe.Add(a, uint32(aH))) = ad + ac
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	aQ = aJ
	D = 1
	goto B
z:
	ae = 0
	aM = d + 16
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	if C <= ae {
		aR = e
		ah = C
		ai = ae
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = C - 1
	b7 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(b7+(0-C)<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aN
	aO = aN
	aP = ae
	goto A
C:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d+20))))
	E = D | b9<<6&64
	goto D
E:
	m.StepsLeft = b - 1
	cb = Fn7323(m, e, k, d, f, x, E)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		r = e
		s = E
		t = D
		u = 2
		goto a
	}
	af = cb
	goto F
G:
	m.StepsLeft = b
	return af
H:
	if j <= 0 {
		aS = o
		aT = j
		aU = p
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d+16))) = j - 1
	cf = *(*int32)(unsafe.Add(a, uint32(k+4)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+(0-j)<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = cg
	goto I
J:
	m.StepsLeft = b - 1
	ci = Fn7323(m, o, k, d, f, x, p)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = o
		s = j
		t = p
		u = 3
		goto a
	}
	ag = ci
	goto K
L:
	m.StepsLeft = b
	return ag
N:
	cm = *(*int32)(unsafe.Add(a, _consts[11]))
	F = cm
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16831949, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = F
		s = ah
		t = ai
		u = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cr = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = cr
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16831949, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = aj
		s = aT
		t = aU
		u = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7550(m *base.Module, l0 int32, l1 int32) {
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
	bF = Fn2962(m, O, C, n)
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
	bO = Fn2962(m, T, D, o)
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
	bX = Fn2962(m, Y, H, p)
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
	ch = *(*int32)(unsafe.Add(a, _consts[34]))
	aG = ch
	goto ar
as:
	bc = 1
	m.StepsLeft = b - 1
	cj = Fn8174(m, 16965872, 33, bc, aG)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == bc {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, L, N, O, P, Q, h, R, S, T, U, d, i, e, j, V int32
	var W, X, Y, Z, aa, ab, p, ac, t, u, c, f, ad, ae, q, v int32
	var w, k, af, x, ag, ah, y, l, ai, n, r, aj, z, A, ak, B int32
	var al, am, an, ao, ap, aq, ar, C, as, at, au, av, aw, ax, ay, D int32
	var az, aA, s, aB, E, F, aC, aD, aE, aF, aG, aH, aI, aJ, G, aK int32
	var aL, aM, aN, aO, H, aP, aQ, I, J, K, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ int32
	_ = aC
	g = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	d = l0
	i = l1
	e = l2
	j = g
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	p = g
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	u = g
	c = j
	f = g
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
k:
	af = m.G1
	x = 0
	if base.B2i32(af == x)|base.B2i32(p == x) != 0 {
		goto l
	}
	y = d
m:
	l = y
n:
	ai = m.G1
	if ai == 0 {
		goto o
	}
p:
	n = l
	r = c
a:
	aj = m.G1
	if aj == 0 {
		goto q
	}
	z = n
	A = r
r:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	m.StepsLeft = b
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 16
	Q = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	d = R
	i = S
	e = T
	j = U
	goto e
b:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = K
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = J
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	m.StepsLeft = b
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	p = ab
	goto g
h:
	if e == 0 {
		goto v
	}
	if 1073741824 <= uint32(e) {
		z = d
		A = j
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	u = base.B2i32(t == 0)
	c = e << 2
	f = t
	goto i
v:
	n = 0
	r = j
	goto a
j:
	if u != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+4)))
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	v = ae - q
	w = f + q
	k = (-12 - w) & 3
	if uint32(v) < uint32(k) {
		goto c
	}
	if !(uint32(v-k) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = c + q + k
		l = k + (w + 12)
		goto n
	}
c:
	goto k
l:
	m.StepsLeft = b - 1
	ag = Fn7533(m, d, c, 4)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		I = d
		J = c
		K = 0
		goto b
	}
	y = ag
	goto m
o:
	if c == 0 {
		n = l
		r = c
		goto a
	}
	base.MemoryFill(m, l, int32(0), c)
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	*(*int32)(unsafe.Add(a, uint32(i+4))) = n
	m.StepsLeft = b
	return
s:
	B = 0
	al = m.G1
	if al == 2 {
		goto w
	}
	C = B
x:
	as = m.G1
	if as == 2 {
		goto y
	}
	D = B
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	s = C
B:
	aB = m.G1
	E = 0
	if base.B2i32(aB == E)|base.B2i32(D == E) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto E
	}
F:
	H = 1
	aP = m.G1
	if aP == H {
		I = z
		J = A
		K = H
		goto b
	}
	goto t
w:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	C = ar
	goto x
G:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	G = 4
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + G
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = s
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + G
	goto F
y:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, _consts[34]))
	s = aA
	goto B
C:
	F = 1
	m.StepsLeft = b - 1
	aC = Fn8174(m, 16965872, 33, F, s)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == F {
		goto G
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7786(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, c, i, H int32
	var I, w, x, aD, aE, aF, aG, aH, aI, aJ, y, aK, aL, J, aM, b int32
	var o, aN, K, aO, L, z, N, aP, O, P, aQ, Q, aR, aS, p, q int32
	var r, s, t, aT, R, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3 int32
	var a4, u, S, A, B, C, D, a5, a6, a7, a8, a9, ba, bb, T, bc int32
	var U, f, V, bd, be, E, W, X, v, bf, Y, bg, bh, Z, g, bi int32
	var bj, bk, bl, bm, bn, bo, bp, k, bq, br, bs, aa, bt, F, bu, ab int32
	var ac, ad, ae, af, bv, ag, bw, bx, by, bz, bA, bB, bC, ah, bD, bE int32
	var bF, bG, bH, bI, bJ, ai, bK, bL, l, G, bM, aj, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, ak, bV, bW, bX, bY, bZ, al, b0, b1, am, an, ao int32
	var ap, aq, ar, b2, b3, b4, b5, b6, b7, n, b8, b9, ca int32
	var cb, cc, cd, ce int64
	_ = bN
	e = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	i = l1
	H = e
	I = e
	w = e
	x = e
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	y = e
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	b = H
	o = I
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	p = c
	q = i
	r = o
	s = w
	t = x
l:
	aT = m.G1
	R = 0
	if base.B2i32(aT == R)|base.B2i32(y == R) != 0 {
		goto m
	}
	F = p
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
	ab = F
	ac = q
	ad = r
	ae = s
	af = t
p:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ax
	i = aC
	H = ay
	I = az
	w = aA
	x = aB
	goto f
a:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ar
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aq
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	m.StepsLeft = d
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	y = aJ
	goto h
i:
	aL = m.G0
	J = aL - 32
	m.G0 = J
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	b = J
	o = base.B2i32(aM != 114)
	goto j
k:
	if o != 0 {
		ab = c
		ac = i
		ad = o
		ae = w
		af = x
		goto p
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+477))))
	if K != 1 {
		goto t
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+472)))
	if uint32(aO) < 4 {
		goto u
	}
	L = 16
v:
	z = L
b:
	N = c + 28
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	O = aP + 1
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	P = 8
	aQ = *(*int32)(unsafe.Add(a, uint32(i+P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ - Q
	aR = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q - aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(c+356)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cc
	p = b + 16
	q = aS
	r = O
	s = z
	t = b + P
	goto l
t:
	if K != 255 {
		z = 0
		goto b
	}
	z = 32
	goto b
u:
	L = 18
	goto v
m:
	aU = m.G1
	if aU == 2 {
		goto w
	}
	u = q
	S = e
	A = r
	B = s
	C = p
	D = t
x:
	a5 = m.G1
	if a5 == 2 {
		goto y
	}
	T = e
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	f = S
	V = e
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
D:
	bf = m.G1
	Y = 0
	if base.B2i32(bf == Y)|base.B2i32(T == Y) != 0 {
		goto E
	}
	Z = f
F:
	g = Z
G:
	bi = m.G1
	if bi == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		am = p
		an = q
		ao = r
		ap = s
		aq = t
		ar = 0
		goto a
	}
	F = aa
	goto n
w:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	u = aZ
	S = a3
	A = a4
	B = a0
	C = a1
	D = a2
	goto x
I:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 24
	aa = 0
	goto c
y:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	T = bb
	goto z
A:
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	f = U
	V = base.B2i32(U == 0)
	goto B
C:
	if V != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(f+4)))
	E = *(*int32)(unsafe.Add(a, uint32(f+8)))
	W = be - E
	X = f + E
	v = (-12 - X) & 3
	if uint32(W) < uint32(v) {
		goto d
	}
	if !(uint32(W-v) < 24) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = v + E + 24
		g = v + (X + 12)
		goto G
	}
d:
	goto D
E:
	m.StepsLeft = d - 1
	bg = Fn7533(m, u, 24, 4)
	a = m.M
	d = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto I
	}
	Z = bg
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(B)
	bj = 138
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bj)
	cd = *(*int64)(unsafe.Add(a, uint32(D)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ce
	aa = g
	goto c
o:
	m.G0 = b + 32
	m.StepsLeft = d
	return F
q:
	ag = 0
	bw = m.G1
	if bw == 2 {
		goto J
	}
	ah = ag
K:
	bD = m.G1
	if bD == 2 {
		goto L
	}
	ai = ag
M:
	bK = m.G1
	if bK == 0 {
		goto N
	}
	G = ah
O:
	bM = m.G1
	aj = 0
	if base.B2i32(bM == aj)|base.B2i32(ai == aj) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
S:
	al = 1
	b0 = m.G1
	if b0 == al {
		am = ab
		an = ac
		ao = ad
		ap = ae
		aq = af
		ar = al
		goto a
	}
	goto r
J:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ah = bC
	goto K
T:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ak
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = G
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ak
	goto S
L:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ai = bJ
	goto M
N:
	bL = m.G0
	l = bL - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 6427
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16854566
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(l))) = 16890199
	G = l
	goto O
P:
	m.StepsLeft = d - 1
	bN = Fn8169(m, 18622928, 16974679, G)
	a = m.M
	d = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto T
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var h, aJ, aK, aL, aM, aN, c, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, e, k, i, Z, aa, ak, ab, al, o, p, q int32
	var r, s, t, a2, a3, a4, a5, a6, a7, a8, n, a9, am, an, b, ac int32
	var ba, ao, ap, bb, bc, l, bd, u, be, bf, bg, v, w, x, y, bh int32
	var aq, bi, ar, as, at, au, bj, bk, av, bl, aw, bm, ax, ay, z, A int32
	var B, C, D, E, F, G, bn, bo, bp, j, bq, ad, az, ae, br, H int32
	var aA, aB, bs, bt, I, af, ag, aC, aD, aE, bu, bv, bw, bx, by, bz int32
	var J, bA, bB, bC, bD, K, ah, ai, aj, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, aF, bM, bN, aG, bO, bP, bQ, bR, bS, bT, bU, L, bV, bW, bX int32
	var aH, bY, aI, bZ, N, O, P, Q, R, S, T, U, V, W, X, Y int32
	var b0, b1, b2, b3, b4, b5, d, b6, b7, b8 int32
	var g int64
	h = 0
	aJ = m.G1
	if aJ == 2 {
		goto c
	}
	e = l0
	k = l1
	i = l2
	Z = l3
	aa = l4
	ak = h
	ab = h
	al = h
	o = h
	p = h
	q = h
	r = h
	s = h
	t = h
d:
	a2 = m.G1
	if a2 == 2 {
		goto e
	}
	n = h
f:
	a9 = m.G1
	if a9 == 0 {
		goto g
	}
	b = ak
	ac = al
h:
	ba = m.G1
	ao = 0
	if base.B2i32(ba == ao)|base.B2i32(n == ao) != 0 {
		goto i
	}
	l = ab
j:
	bd = m.G1
	if bd != 0 {
		goto k
	}
	u = base.B2i32(l == 0)
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	v = l
	w = u
	x = o
	y = p
n:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
p:
	ar = v
	as = w
	at = x
	au = y
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
	z = ar
	A = as
	B = at
	C = au
	D = q
	E = r
	F = s
	G = t
s:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(n == 2) != 0 {
		goto t
	}
	j = z
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	I = e
	af = k
	ag = i
	aC = A
	aD = B
	aE = C
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 3) != 0 {
		goto x
	}
	aI = I
y:
	bZ = m.G1
	if bZ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 56
	aN = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = aO
	k = a1
	i = aP
	Z = aQ
	aa = aR
	ak = aS
	ab = aT
	al = aU
	o = aV
	p = aW
	q = aX
	r = aY
	s = aZ
	t = a0
	goto d
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = X
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 56
	m.StepsLeft = f
	return 0
e:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	n = a8
	goto f
g:
	am = m.G0
	an = am - 96
	m.G0 = an
	b = an
	ac = am
	goto h
i:
	ap = 1
	m.StepsLeft = f - 1
	bb = Fn7813(m, e, i, ap)
	a = m.M
	f = m.StepsLeft
	bc = m.G1
	if bc == ap {
		N = e
		O = k
		P = i
		Q = ab
		R = ac
		S = o
		T = p
		U = q
		V = r
		W = s
		X = t
		Y = 0
		goto a
	}
	l = bb
	goto j
k:
	u = ac
	goto l
m:
	if u != 0 {
		ar = l
		as = u
		at = o
		au = p
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(l+12)))
	v = bg
	w = e + 4
	x = e + 276
	y = bf
	goto n
o:
	m.StepsLeft = f - 1
	Fn7578(m, w, x, y, v, 295)
	a = m.M
	f = m.StepsLeft
	aq = 1
	bi = m.G1
	if bi == aq {
		N = e
		O = k
		P = i
		Q = v
		R = w
		S = x
		T = y
		U = q
		V = r
		W = s
		X = t
		Y = aq
		goto a
	}
	goto p
r:
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	av = e + 28
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bl + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	ax = 32
	if bk == 134 {
		goto A
	}
	ay = 0
B:
	z = ay
	A = aw
	B = bm
	C = b + 40
	D = b + ax
	E = b + 24
	F = b + 16
	G = b + 8
	goto s
A:
	ay = ax
	goto B
t:
	m.StepsLeft = f - 1
	bo = Fn7618(m, B, A, z, C, D, E, F, G, b)
	a = m.M
	f = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		N = e
		O = k
		P = i
		Q = z
		R = A
		S = B
		T = C
		U = D
		V = E
		W = F
		X = G
		Y = 2
		goto a
	}
	j = bo
	goto u
v:
	ad = 8
	az = 4
	ae = *(*int32)(unsafe.Add(a, uint32(k+az)))
	br = *(*int32)(unsafe.Add(a, uint32(e+172)))
	H = ae - br
	*(*int32)(unsafe.Add(a, uint32(j+ad))) = H
	*(*int32)(unsafe.Add(a, uint32(j+16))) = i
	aA = 12
	aB = *(*int32)(unsafe.Add(a, uint32(i+aA)))
	bs = *(*int32)(unsafe.Add(a, uint32(i+ad)))
	bt = *(*int32)(unsafe.Add(a, uint32(k+ad)))
	*(*int64)(unsafe.Add(a, uint32(j+32))) = base.I64_extend_i32_u(H) | base.I64_extend_i32_u(bt-ae)<<32
	*(*int32)(unsafe.Add(a, uint32(j+aA))) = aB + (bs - H)
	I = e + 364
	af = j + 28
	ag = e + az
	aC = H
	aD = ae
	aE = aB
	goto w
x:
	bv = m.G1
	if bv == 2 {
		goto C
	}
	K = ag
	ah = I
	ai = Z
	aj = aa
D:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto E
	}
	aF = 0
F:
	if base.B2i32(bE == 0)|base.B2i32(aF == 0) != 0 {
		goto G
	}
	aG = K
H:
	bO = m.G1
	if bO == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bY = m.G1
	if bY == 1 {
		N = I
		O = af
		P = ag
		Q = j
		R = aC
		S = aD
		T = aE
		U = D
		V = E
		W = F
		X = G
		Y = 3
		goto a
	}
	aI = aH
	goto y
C:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(J)))
	bB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bA
	ah = bB
	ai = bC
	aj = bD
	goto D
J:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aj
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	aH = 0
	goto b
E:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aF = bL
	goto F
G:
	m.StepsLeft = f - 1
	bM = Fn7572(m, K, ah, ai, aj, 2)
	a = m.M
	f = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto J
	}
	aG = bM
	goto H
I:
	aH = aG
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(af))) = aI
	m.G0 = b + 96
	m.StepsLeft = f
	return j
}
func Fn7897(m *base.Module, l0 int32, l1 int32) int32 {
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
	y = cn
	z = cm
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
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aw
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 16816057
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
	Fn7582(m, Y, Z, k, aa, 253, h)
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
	Fn7899(m, ad, k, ae, 16816057, 22)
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
	c9 = Fn7906(m, g, v)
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
	bf = base.B2i32(v != 0)
	bg = g + 60
	goto K
M:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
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
	b4 = bf & base.B2i32(b3 == 41)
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
	dj = Fn7906(m, g, v)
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
