package p132

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p122"
	"unsafe"
)

func Fn268(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, an, ao, ap, aq, ar, u, as, at, c, v, au, av, aw, ax, ay int32
	var az, aA, o, aB, i, aC, w, x, y, aD, p, z, aE, A, f, aF int32
	var aG, B, C, aH, aI, aJ, aK, aL, D, aM, aN, d, E, aO, aP, aQ int32
	var aR, aS, aT, aU, F, aV, j, aW, aX, k, l, G, aY, H, aZ, a0 int32
	var g, a1, I, J, K, a2, a3, a4, a5, a6, a7, a8, a9, L, ba, bb int32
	var bc, bd, be, q, bf, N, O, bg, P, Q, R, S, T, U, V, W int32
	var r, X, Y, Z, aa, ab, s, ac, bh, ad, bi, bj, bk, bl, bm, bn int32
	var bo, ae, bp, bq, br, bs, bt, bu, bv, af, bw, bx, e, t, by, ag int32
	var bz, bA, bB, bC, bD, bE, bF, bG, ah, bH, bI, bJ, bK, bL, ai, bM int32
	var bN, aj, ak, bO, bP, bQ, bR, bS, bT, al, bU, bV, bW int32
	var h, am int64
	_ = bz
	n = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	v = n
f:
	au = m.G1
	if au == 2 {
		goto g
	}
	o = n
h:
	aB = m.G1
	if aB != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	p = i
	z = n
l:
	aE = m.G1
	if z != 0 {
		goto m
	}
	A = 1
n:
	if A != 0 {
		goto o
	}
	O = p
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	ac = O
r:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 8
	ar = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	at = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = as
	v = at
	goto f
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ak
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(al))) = c
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	m.StepsLeft = b
	return
g:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	o = aA
	goto h
i:
	i = v
	goto j
k:
	if i != 0 {
		ac = i
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if w != 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if x != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+148))
	p = y
	z = base.B2i32(y == aD)
	goto l
v:
	m.StepsLeft = b - 1
	Fn12708(m, w)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn12708(m, x)
	a = m.M
	b = m.StepsLeft
	goto y
m:
	A = aE
	goto n
o:
	f = p
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto A
	}
B:
	aG = m.G1
	B = 0
	if base.B2i32(aG == B)|base.B2i32(o == B) != 0 {
		goto C
	}
D:
	be = m.G1
	if be == 0 {
		goto E
	}
	N = f
F:
	O = N
	goto p
A:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f + 40
	goto B
C:
	C = 0
	aH = m.G1
	if aH == 2 {
		goto G
	}
	d = f
	E = C
H:
	aO = m.G1
	if aO == 2 {
		goto I
	}
	F = C
J:
	aV = m.G1
	if aV != 0 {
		goto K
	}
	j = base.B2i32(d == 0)
L:
	aW = m.G1
	if j|aW == 0 {
		goto M
	}
	aY = m.G1
	H = 0
	if base.B2i32(aY == H)|base.B2i32(F == H) != 0 {
		goto N
	}
O:
	a0 = m.G1
	if a0 == 0 {
		goto P
	}
	g = j
a:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	J = g
R:
	K = J
S:
	a2 = m.G1
	if a2 == 0 {
		goto T
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto U
	}
d:
	bd = m.G1
	if bd == 1 {
		aj = f
		ak = 0
		goto c
	}
	goto D
G:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	aN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d = aM
	E = aN
	goto H
V:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = j
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 8
	goto d
I:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	F = aU
	goto J
K:
	j = E
	goto L
M:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aX - 4 {
	case 0:
		goto W
	default:
		goto b
	case 14, 15, 17:
	case 16:
		goto X
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if G == 0 {
		goto b
	}
	K = G
	goto S
X:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l == 0 {
		g = l
		goto a
	}
	m.StepsLeft = b - 1
	Fn12707(m, l)
	a = m.M
	b = m.StepsLeft
	g = l
	goto a
W:
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k == 0 {
		g = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn12707(m, k)
	a = m.M
	b = m.StepsLeft
	g = k
	goto a
N:
	m.StepsLeft = b - 1
	Fn12553(m, 25236427, 25298945, 586, 25258356)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto V
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I == 0 {
		goto b
	}
	J = I
	goto R
T:
	m.StepsLeft = b - 1
	Fn12707(m, K)
	a = m.M
	b = m.StepsLeft
	goto b
U:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	goto d
E:
	q = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if q != bf {
		f = q
		goto z
	}
	N = q
	goto F
q:
	P = c + 136
	Q = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if Q != 0 {
		goto Y
	}
Z:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(P))) = am
	R = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if R != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if S != 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 0
	T = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if T != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+192)) = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if U != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(c)+228))
	W = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if V != W {
		goto ai
	}
	s = W
aj:
	if s != 0 {
		goto ak
	}
al:
	base.MemoryFill(m, c, int32(0), int32(248))
	m.StepsLeft = b
	return
Y:
	m.StepsLeft = b - 1
	Fn12708(m, Q)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn12708(m, R)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn12708(m, S)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn12708(m, T)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	m.StepsLeft = b - 1
	Fn12708(m, U)
	a = m.M
	b = m.StepsLeft
	goto ah
ai:
	r = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = r - 8
	*(*int32)(unsafe.Add(a, uint32(c)+228)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(r-4)))
	Z = *(*int32)(unsafe.Add(a, uint32(X)))
	if Z != 0 {
		goto an
	}
ao:
	if Y != 0 {
		goto ap
	}
aq:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+228))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if aa != ab {
		r = aa
		goto am
	}
	s = ab
	goto aj
an:
	m.StepsLeft = b - 1
	Fn12708(m, Z)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn12708(m, Y)
	a = m.M
	b = m.StepsLeft
	goto aq
ak:
	m.StepsLeft = b - 1
	Fn12708(m, s)
	a = m.M
	b = m.StepsLeft
	goto al
s:
	ad = 0
	bi = m.G1
	if bi == 2 {
		goto ar
	}
	ae = ad
as:
	bp = m.G1
	if bp == 2 {
		goto at
	}
	af = ad
au:
	bw = m.G1
	if bw == 0 {
		goto av
	}
	t = ae
aw:
	by = m.G1
	ag = 0
	if base.B2i32(by == ag)|base.B2i32(af == ag) != 0 {
		goto ax
	}
ay:
	bB = m.G1
	if bB == 0 {
		goto az
	}
aA:
	ai = 1
	bM = m.G1
	if bM == ai {
		aj = ac
		ak = ai
		goto c
	}
	goto t
ar:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ae = bo
	goto as
aB:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ah
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = t
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ah
	goto aA
at:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	af = bv
	goto au
av:
	bx = m.G0
	e = bx - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 222
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25258327
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25298945
	*(*int32)(unsafe.Add(a, uint32(e))) = 25217193
	t = e
	goto aw
ax:
	m.StepsLeft = b - 1
	bz = Fn12643(m, 28475344, 25402246, t)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto aB
	}
	goto ay
az:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn319(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bh, ct, cu, cv, cw, cx, bN, cy, cz, bO, bi, cA, cB, cC, cD, cE int32
	var cF, cG, d, cH, cI, Q, cJ, bP, cK, cL, e, cM, cN, bQ, cO, c int32
	var cP, cQ, cR, cS, cT, cU, aO, cV, cW, cX, cY, aP, R, bj, bk, cZ int32
	var c0, c1, c2, c3, c4, c5, aQ, c6, bR, bS, c7, c8, aR, c9, da, bT int32
	var db, bl, dc, bU, dd, bm, bn, bo, de, df, dg, dh, di, dj, aS, dk int32
	var dl, dm, dn, do, bV, dp, dq, dr, ds, dt, S, du, dv, dw, dx, dy int32
	var r, i, aT, aU, bp, dz, dA, dB, dC, dD, dE, dF, z, dG, bW, dH int32
	var dI, A, dJ, bX, dK, dL, dM, dN, aV, dO, dP, dQ, bq, dR, bY, dS int32
	var T, U, V, W, dT, dU, dV, dW, dX, dY, X, dZ, d0, d1, d2, d3 int32
	var bZ, d4, d5, d6, d7, d8, Y, d9, ea, eb, ec, ed, s, j, aW, aX int32
	var br, ee, ef, eg, eh, ei, ej, ek, B, el, b0, em, en, C, eo, b1 int32
	var ep, eq, er, es, aY, et, eu, ev, bs, ew, b2, ex, Z, aa, ab, ac int32
	var ey, ez, eA, eB, eC, eD, ad, eE, eF, eG, eH, eI, bt, eJ, eK, eL int32
	var eM, eN, ae, eO, eP, eQ, eR, eS, t, k, aZ, a0, bu, eT, eU, eV int32
	var eW, eX, eY, eZ, D, e0, b3, e1, e2, E, e3, b4, e4, e5, e6, e7 int32
	var a1, e8, e9, fa, bv, fb, b5, fc, af, ag, ah, ai, fd, fe, ff, fg int32
	var fh, fi, aj, fj, fk, fl, fm, fn, bw, fo, fp, fq, fr, fs, ak, ft int32
	var fu, fv, fw, fx, u, l, a2, a3, bx, fy, fz, fA, fB, fC, fD, fE int32
	var F, fF, b6, fG, fH, G, fI, b7, fJ, fK, fL, fM, a4, fN, fO, fP int32
	var by, fQ, b8, fR, al, am, an, ao, fS, fT, fU, fV, fW, fX, ap, fY int32
	var fZ, f0, f1, f2, b9, f3, f4, f5, f6, f7, aq, f8, f9, ga, gb, gc int32
	var v, n, a5, a6, bz, gd, ge, gf, gg, gh, gi, gj, H, gk, ca, gl int32
	var gm, I, gn, cb, gp, gq, gr, gs, a7, gt, gu, gv, bA, gw, cc, gx int32
	var ar, as, at, au, gy, gz, gA, gB, gC, gD, av, gE, gF, gG, gH, gI int32
	var bB, gJ, gK, gL, gM, gN, aw, gO, gP, gQ, gR, gS, w, o, a8, a9 int32
	var bC, gT, gU, gV, gW, gX, gY, gZ, J, g0, cd, g1, g2, K, g3, ce int32
	var g4, g5, g6, g7, ba, g8, g9, ha, bD, hb, cf, hc, ax, ay, az, aA int32
	var hd, he, hf, hg, hh, hi, aB, hj, hk, hl, hm, hn, bE, ho, hp, hq int32
	var hr, hs, aC, ht, hu, hv, hw, hx, x, p, bb, bc, bF, hy, hz, hA int32
	var hB, hC, hD, hE, L, hF, cg, hG, hH, N, hI, ch, hJ, hK, hL, hM int32
	var bd, hN, hO, hP, bG, hQ, ci, hR, aD, aE, aF, aG, hS, hT, hU, hV int32
	var hW, hX, aH, hY, hZ, h0, h1, h2, bH, h3, h4, h5, h6, h7, aI, h8 int32
	var h9, ia, ib, ic, y, q, be, bf, bI, id, ie, ig, ih, ii, ij, ik int32
	var O, il, cj, im, in, P, io, ck, ip, iq, ir, is, bg, it, iu, iv int32
	var bJ, iw, cl, ix, aJ, aK, aL, aM, iy, iz, iA, iB, iC, iD, aN, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, bK, iQ, iR, iS, iT int32
	var iU, iV, iW, iX, cm, iY, iZ, i0, i1, i2, i3, cn, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, bL, ji, jj, jk, jl, jm int32
	var jn, jo, jp, co, jq, jr, js, jt, ju, jv, cp, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, bM, jK, jL, jM, jN, jO, jP int32
	var jQ, jR, cq, jS, jT, jU, jV, jW, jX, cr, jY, jZ, j0, j1, j2, j3 int32
	var f, g, h, j4, j5, j6, j7, j8, j9, cs, ka, kb, kc int32
	bh = 0
	ct = m.G1
	if ct == 2 {
		goto w
	}
	bO = bh
	bi = bh
x:
	cA = m.G1
	if cA == 2 {
		goto y
	}
	d = bh
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	Q = bO
B:
	cJ = m.G1
	bP = 0
	if base.B2i32(cJ == bP)|base.B2i32(d == bP) != 0 {
		goto C
	}
	e = bi
D:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	c = Q
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(d == 3) != 0 {
		goto I
	}
J:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
P:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
R:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(d == 8) != 0 {
		goto S
	}
T:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(d == 9) != 0 {
		goto U
	}
V:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(d == 10) != 0 {
		goto W
	}
X:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 11) != 0 {
		goto Y
	}
Z:
	ja = m.G1
	if base.B2i32(ja == 0)|base.B2i32(d == 12) != 0 {
		goto aa
	}
ab:
	jC = m.G1
	if base.B2i32(jC == 0)|base.B2i32(d == 13) != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
w:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(bN)))
	cz = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = cy
	bi = cz
	goto x
a:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = h
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = f
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = g
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 8
	m.StepsLeft = b
	return
y:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	d = cG
	goto z
A:
	cI = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = cI
	goto B
C:
	m.StepsLeft = b - 1
	cK = Fn9960(m, 25274679, 8)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		f = Q
		g = bi
		h = 0
		goto a
	}
	e = cK
	goto D
E:
	m.StepsLeft = b - 1
	cN = Fn4410(m, Q, e)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	cO = m.G1
	if cO == bQ {
		f = Q
		g = e
		h = bQ
		goto a
	}
	c = cN
	goto F
G:
	cQ = m.G1
	if cQ == 2 {
		goto ae
	}
	aP = c
	R = 25330387
	bj = 233
	bk = 1
af:
	cZ = m.G1
	if cZ == 2 {
		goto ag
	}
	aQ = 0
ah:
	c6 = m.G1
	bR = 0
	if base.B2i32(c6 == bR)|base.B2i32(aQ == bR) != 0 {
		goto ai
	}
	aR = aP
aj:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(aQ == 1) != 0 {
		goto ak
	}
	bl = R
al:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aQ == 2) != 0 {
		goto am
	}
l:
	dn = m.G1
	if dn == 1 {
		f = c
		g = e
		h = 2
		goto a
	}
	goto H
ae:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aO)))
	cW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = cV
	R = cW
	bj = cX
	bk = cY
	goto af
j:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bo
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = bk
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	goto l
ag:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aQ = c5
	goto ah
ai:
	bS = 0
	m.StepsLeft = b - 1
	c7 = Fn4416(m, aP, bS, 10)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bm = aP
		bn = R
		bo = bS
		goto j
	}
	aR = c7
	goto aj
ak:
	m.StepsLeft = b - 1
	da = Fn9961(m, R)
	a = m.M
	b = m.StepsLeft
	bT = 1
	db = m.G1
	if db == bT {
		bm = aR
		bn = R
		bo = bT
		goto j
	}
	bl = da
	goto al
am:
	bU = 1
	m.StepsLeft = b - 1
	Fn10928(m, aR, bl, bj, bk, bU)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == bU {
		bm = aR
		bn = bl
		bo = 2
		goto j
	}
	goto l
I:
	bV = 0
	dp = m.G1
	if dp == 2 {
		goto an
	}
	r = c
	i = 25221549
	aT = 234
	aU = -1
	bp = bV
ao:
	dz = m.G1
	if dz == 2 {
		goto ap
	}
	z = bV
aq:
	dG = m.G1
	bW = 0
	if base.B2i32(dG == bW)|base.B2i32(z == bW) != 0 {
		goto ar
	}
	A = bp
as:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(z == 1) != 0 {
		goto at
	}
au:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(z == 2) != 0 {
		goto av
	}
	aV = r
aw:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(z == 3) != 0 {
		goto ax
	}
	bq = i
ay:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(z == 4) != 0 {
		goto az
	}
m:
	d2 = m.G1
	if d2 == 1 {
		f = c
		g = e
		h = 3
		goto a
	}
	goto J
an:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(S)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+4))
	r = du
	i = dy
	aT = dv
	aU = dw
	bp = dx
	goto ao
b:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = W
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = V
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 20
	goto m
ap:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	z = dF
	goto aq
ar:
	m.StepsLeft = b - 1
	dH = Fn9961(m, i)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		T = r
		U = i
		V = bp
		W = 0
		goto b
	}
	A = dH
	goto as
at:
	m.StepsLeft = b - 1
	Fn10928(m, r, A, aT, aU, 2)
	a = m.M
	b = m.StepsLeft
	bX = 1
	dK = m.G1
	if dK == bX {
		T = r
		U = i
		V = A
		W = bX
		goto b
	}
	goto au
av:
	m.StepsLeft = b - 1
	dM = Fn4416(m, r, 0, 10)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		T = r
		U = i
		V = A
		W = 2
		goto b
	}
	aV = dM
	goto aw
ax:
	m.StepsLeft = b - 1
	dP = Fn9961(m, i)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		T = aV
		U = i
		V = A
		W = 3
		goto b
	}
	bq = dP
	goto ay
az:
	bY = 1
	m.StepsLeft = b - 1
	Fn10928(m, aV, bq, aT, aU, bY)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == bY {
		T = aV
		U = bq
		V = A
		W = 4
		goto b
	}
	goto m
K:
	bZ = 0
	d4 = m.G1
	if d4 == 2 {
		goto aA
	}
	s = c
	j = 25176818
	aW = 235
	aX = -1
	br = bZ
aB:
	ee = m.G1
	if ee == 2 {
		goto aC
	}
	B = bZ
aD:
	el = m.G1
	b0 = 0
	if base.B2i32(el == b0)|base.B2i32(B == b0) != 0 {
		goto aE
	}
	C = br
aF:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(B == 1) != 0 {
		goto aG
	}
aH:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(B == 2) != 0 {
		goto aI
	}
	aY = s
aJ:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(B == 3) != 0 {
		goto aK
	}
	bs = j
aL:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(B == 4) != 0 {
		goto aM
	}
n:
	eH = m.G1
	if eH == 1 {
		f = c
		g = e
		h = 4
		goto a
	}
	goto L
aA:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	ea = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	s = d9
	j = ed
	aW = ea
	aX = eb
	br = ec
	goto aB
c:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ac
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ab
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	goto n
aC:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	B = ek
	goto aD
aE:
	m.StepsLeft = b - 1
	em = Fn9961(m, j)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		Z = s
		aa = j
		ab = br
		ac = 0
		goto c
	}
	C = em
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn10928(m, s, C, aW, aX, 2)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	ep = m.G1
	if ep == b1 {
		Z = s
		aa = j
		ab = C
		ac = b1
		goto c
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	er = Fn4416(m, s, 0, 10)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		Z = s
		aa = j
		ab = C
		ac = 2
		goto c
	}
	aY = er
	goto aJ
aK:
	m.StepsLeft = b - 1
	eu = Fn9961(m, j)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		Z = aY
		aa = j
		ab = C
		ac = 3
		goto c
	}
	bs = eu
	goto aL
aM:
	b2 = 1
	m.StepsLeft = b - 1
	Fn10928(m, aY, bs, aW, aX, b2)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == b2 {
		Z = aY
		aa = bs
		ab = C
		ac = 4
		goto c
	}
	goto n
M:
	bt = 0
	eJ = m.G1
	if eJ == 2 {
		goto aN
	}
	t = c
	k = 25266838
	aZ = 236
	a0 = bt
	bu = bt
aO:
	eT = m.G1
	if eT == 2 {
		goto aP
	}
	D = bt
aQ:
	e0 = m.G1
	b3 = 0
	if base.B2i32(e0 == b3)|base.B2i32(D == b3) != 0 {
		goto aR
	}
	E = bu
aS:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(D == 1) != 0 {
		goto aT
	}
aU:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(D == 2) != 0 {
		goto aV
	}
	a1 = t
aW:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(D == 3) != 0 {
		goto aX
	}
	bv = k
aY:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(D == 4) != 0 {
		goto aZ
	}
o:
	fm = m.G1
	if fm == 1 {
		f = c
		g = e
		h = 5
		goto a
	}
	goto N
aN:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 20
	eN = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(ae)))
	eP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	t = eO
	k = eS
	aZ = eP
	a0 = eQ
	bu = eR
	goto aO
d:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ai
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ah
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 20
	goto o
aP:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	D = eZ
	goto aQ
aR:
	m.StepsLeft = b - 1
	e1 = Fn9961(m, k)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		af = t
		ag = k
		ah = bu
		ai = 0
		goto d
	}
	E = e1
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn10928(m, t, E, aZ, a0, 2)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	e4 = m.G1
	if e4 == b4 {
		af = t
		ag = k
		ah = E
		ai = b4
		goto d
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	e6 = Fn4416(m, t, 0, 10)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		af = t
		ag = k
		ah = E
		ai = 2
		goto d
	}
	a1 = e6
	goto aW
aX:
	m.StepsLeft = b - 1
	e9 = Fn9961(m, k)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		af = a1
		ag = k
		ah = E
		ai = 3
		goto d
	}
	bv = e9
	goto aY
aZ:
	b5 = 1
	m.StepsLeft = b - 1
	Fn10928(m, a1, bv, aZ, a0, b5)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == b5 {
		af = a1
		ag = bv
		ah = E
		ai = 4
		goto d
	}
	goto o
O:
	bw = 0
	fo = m.G1
	if fo == 2 {
		goto a0
	}
	u = c
	l = 25282716
	a2 = 237
	a3 = bw
	bx = bw
a1:
	fy = m.G1
	if fy == 2 {
		goto a2
	}
	F = bw
a3:
	fF = m.G1
	b6 = 0
	if base.B2i32(fF == b6)|base.B2i32(F == b6) != 0 {
		goto a4
	}
	G = bx
a5:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(F == 1) != 0 {
		goto a6
	}
a7:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(F == 2) != 0 {
		goto a8
	}
	a4 = u
a9:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(F == 3) != 0 {
		goto ba
	}
	by = l
bb:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(F == 4) != 0 {
		goto bc
	}
p:
	f1 = m.G1
	if f1 == 1 {
		f = c
		g = e
		h = 6
		goto a
	}
	goto P
a0:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 20
	fs = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(ak)))
	fu = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	u = ft
	l = fx
	a2 = fu
	a3 = fv
	bx = fw
	goto a1
e:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = ao
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = an
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 20
	goto p
a2:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	F = fE
	goto a3
a4:
	m.StepsLeft = b - 1
	fG = Fn9961(m, l)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		al = u
		am = l
		an = bx
		ao = 0
		goto e
	}
	G = fG
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn10928(m, u, G, a2, a3, 2)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fJ = m.G1
	if fJ == b7 {
		al = u
		am = l
		an = G
		ao = b7
		goto e
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	fL = Fn4416(m, u, 0, 10)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		al = u
		am = l
		an = G
		ao = 2
		goto e
	}
	a4 = fL
	goto a9
ba:
	m.StepsLeft = b - 1
	fO = Fn9961(m, l)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		al = a4
		am = l
		an = G
		ao = 3
		goto e
	}
	by = fO
	goto bb
bc:
	b8 = 1
	m.StepsLeft = b - 1
	Fn10928(m, a4, by, a2, a3, b8)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == b8 {
		al = a4
		am = by
		an = G
		ao = 4
		goto e
	}
	goto p
Q:
	b9 = 0
	f3 = m.G1
	if f3 == 2 {
		goto bd
	}
	v = c
	n = 25182674
	a5 = 238
	a6 = -1
	bz = b9
be:
	gd = m.G1
	if gd == 2 {
		goto bf
	}
	H = b9
bg:
	gk = m.G1
	ca = 0
	if base.B2i32(gk == ca)|base.B2i32(H == ca) != 0 {
		goto bh
	}
	I = bz
bi:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(H == 1) != 0 {
		goto bj
	}
bk:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(H == 2) != 0 {
		goto bl
	}
	a7 = v
bm:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(H == 3) != 0 {
		goto bn
	}
	bA = n
bo:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(H == 4) != 0 {
		goto bp
	}
q:
	gH = m.G1
	if gH == 1 {
		f = c
		g = e
		h = 7
		goto a
	}
	goto R
bd:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 20
	f7 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	f9 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	v = f8
	n = gc
	a5 = f9
	a6 = ga
	bz = gb
	goto be
f:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = au
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = at
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 20
	goto q
bf:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	H = gj
	goto bg
bh:
	m.StepsLeft = b - 1
	gl = Fn9961(m, n)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ar = v
		as = n
		at = bz
		au = 0
		goto f
	}
	I = gl
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn10928(m, v, I, a5, a6, 2)
	a = m.M
	b = m.StepsLeft
	cb = 1
	gp = m.G1
	if gp == cb {
		ar = v
		as = n
		at = I
		au = cb
		goto f
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	gr = Fn4416(m, v, 0, 10)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		ar = v
		as = n
		at = I
		au = 2
		goto f
	}
	a7 = gr
	goto bm
bn:
	m.StepsLeft = b - 1
	gu = Fn9961(m, n)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		ar = a7
		as = n
		at = I
		au = 3
		goto f
	}
	bA = gu
	goto bo
bp:
	cc = 1
	m.StepsLeft = b - 1
	Fn10928(m, a7, bA, a5, a6, cc)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == cc {
		ar = a7
		as = bA
		at = I
		au = 4
		goto f
	}
	goto q
S:
	bB = 0
	gJ = m.G1
	if gJ == 2 {
		goto bq
	}
	w = c
	o = 25182609
	a8 = 239
	a9 = bB
	bC = bB
br:
	gT = m.G1
	if gT == 2 {
		goto bs
	}
	J = bB
bt:
	g0 = m.G1
	cd = 0
	if base.B2i32(g0 == cd)|base.B2i32(J == cd) != 0 {
		goto bu
	}
	K = bC
bv:
	g3 = m.G1
	if base.B2i32(g3 == 0)|base.B2i32(J == 1) != 0 {
		goto bw
	}
bx:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(J == 2) != 0 {
		goto by
	}
	ba = w
bz:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(J == 3) != 0 {
		goto bA
	}
	bD = o
bB:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(J == 4) != 0 {
		goto bC
	}
r:
	hm = m.G1
	if hm == 1 {
		f = c
		g = e
		h = 8
		goto a
	}
	goto T
bq:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 20
	gN = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(aw)))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = gO
	o = gS
	a8 = gP
	a9 = gQ
	bC = gR
	goto br
g:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aA
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = az
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 20
	goto r
bs:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	J = gZ
	goto bt
bu:
	m.StepsLeft = b - 1
	g1 = Fn9961(m, o)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		ax = w
		ay = o
		az = bC
		aA = 0
		goto g
	}
	K = g1
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn10928(m, w, K, a8, a9, 2)
	a = m.M
	b = m.StepsLeft
	ce = 1
	g4 = m.G1
	if g4 == ce {
		ax = w
		ay = o
		az = K
		aA = ce
		goto g
	}
	goto bx
by:
	m.StepsLeft = b - 1
	g6 = Fn4416(m, w, 0, 10)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		ax = w
		ay = o
		az = K
		aA = 2
		goto g
	}
	ba = g6
	goto bz
bA:
	m.StepsLeft = b - 1
	g9 = Fn9961(m, o)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		ax = ba
		ay = o
		az = K
		aA = 3
		goto g
	}
	bD = g9
	goto bB
bC:
	cf = 1
	m.StepsLeft = b - 1
	Fn10928(m, ba, bD, a8, a9, cf)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == cf {
		ax = ba
		ay = bD
		az = K
		aA = 4
		goto g
	}
	goto r
U:
	bE = 0
	ho = m.G1
	if ho == 2 {
		goto bD
	}
	x = c
	p = 25258583
	bb = 240
	bc = bE
	bF = bE
bE:
	hy = m.G1
	if hy == 2 {
		goto bF
	}
	L = bE
bG:
	hF = m.G1
	cg = 0
	if base.B2i32(hF == cg)|base.B2i32(L == cg) != 0 {
		goto bH
	}
	N = bF
bI:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(L == 1) != 0 {
		goto bJ
	}
bK:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(L == 2) != 0 {
		goto bL
	}
	bd = x
bM:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(L == 3) != 0 {
		goto bN
	}
	bG = p
bO:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(L == 4) != 0 {
		goto bP
	}
s:
	h1 = m.G1
	if h1 == 1 {
		f = c
		g = e
		h = 9
		goto a
	}
	goto V
bD:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 20
	hs = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(aC)))
	hu = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	hw = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	hx = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	x = ht
	p = hx
	bb = hu
	bc = hv
	bF = hw
	goto bE
h:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = aG
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = aF
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 20
	goto s
bF:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	L = hE
	goto bG
bH:
	m.StepsLeft = b - 1
	hG = Fn9961(m, p)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aD = x
		aE = p
		aF = bF
		aG = 0
		goto h
	}
	N = hG
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn10928(m, x, N, bb, bc, 2)
	a = m.M
	b = m.StepsLeft
	ch = 1
	hJ = m.G1
	if hJ == ch {
		aD = x
		aE = p
		aF = N
		aG = ch
		goto h
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	hL = Fn4416(m, x, 0, 10)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		aD = x
		aE = p
		aF = N
		aG = 2
		goto h
	}
	bd = hL
	goto bM
bN:
	m.StepsLeft = b - 1
	hO = Fn9961(m, p)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		aD = bd
		aE = p
		aF = N
		aG = 3
		goto h
	}
	bG = hO
	goto bO
bP:
	ci = 1
	m.StepsLeft = b - 1
	Fn10928(m, bd, bG, bb, bc, ci)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == ci {
		aD = bd
		aE = bG
		aF = N
		aG = 4
		goto h
	}
	goto s
W:
	bH = 0
	h3 = m.G1
	if h3 == 2 {
		goto bQ
	}
	y = c
	q = 25329728
	be = 241
	bf = bH
	bI = bH
bR:
	id = m.G1
	if id == 2 {
		goto bS
	}
	O = bH
bT:
	il = m.G1
	cj = 0
	if base.B2i32(il == cj)|base.B2i32(O == cj) != 0 {
		goto bU
	}
	P = bI
bV:
	io = m.G1
	if base.B2i32(io == 0)|base.B2i32(O == 1) != 0 {
		goto bW
	}
bX:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(O == 2) != 0 {
		goto bY
	}
	bg = y
bZ:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(O == 3) != 0 {
		goto b0
	}
	bJ = q
b1:
	iw = m.G1
	if base.B2i32(iw == 0)|base.B2i32(O == 4) != 0 {
		goto b2
	}
t:
	iH = m.G1
	if iH == 1 {
		f = c
		g = e
		h = 10
		goto a
	}
	goto X
bQ:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 20
	h7 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	ib = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	ic = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	y = h8
	q = ic
	be = h9
	bf = ia
	bI = ib
	goto bR
i:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = aM
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = aL
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 20
	goto t
bS:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	O = ik
	goto bT
bU:
	m.StepsLeft = b - 1
	im = Fn9961(m, q)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		aJ = y
		aK = q
		aL = bI
		aM = 0
		goto i
	}
	P = im
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn10928(m, y, P, be, bf, 2)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ip = m.G1
	if ip == ck {
		aJ = y
		aK = q
		aL = P
		aM = ck
		goto i
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	ir = Fn4416(m, y, 0, 10)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		aJ = y
		aK = q
		aL = P
		aM = 2
		goto i
	}
	bg = ir
	goto bZ
b0:
	m.StepsLeft = b - 1
	iu = Fn9961(m, q)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		aJ = bg
		aK = q
		aL = P
		aM = 3
		goto i
	}
	bJ = iu
	goto b1
b2:
	cl = 1
	m.StepsLeft = b - 1
	Fn10928(m, bg, bJ, be, bf, cl)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == cl {
		aJ = bg
		aK = bJ
		aL = P
		aM = 4
		goto i
	}
	goto t
Y:
	iJ = m.G1
	if iJ == 2 {
		goto b3
	}
	bK = 28465272
b4:
	iQ = m.G1
	iR = m.G1
	if iR == 2 {
		goto b5
	}
	cm = 0
b6:
	if base.B2i32(iQ == 0)|base.B2i32(cm == 0) != 0 {
		goto b7
	}
u:
	i9 = m.G1
	if i9 == 1 {
		f = c
		g = e
		h = 11
		goto a
	}
	goto Z
b3:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	bK = iP
	goto b4
b8:
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = 0
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	cn = 4
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + cn
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i5))) = bK
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 + cn
	goto u
b5:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	cm = iX
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn5738(m, bK)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		goto b8
	}
	goto u
aa:
	jb = m.G1
	if jb == 2 {
		goto b9
	}
	bL = 28465276
ca:
	ji = m.G1
	jj = m.G1
	if jj == 2 {
		goto cb
	}
	co = 0
cc:
	if base.B2i32(ji == 0)|base.B2i32(co == 0) != 0 {
		goto cd
	}
v:
	jB = m.G1
	if jB == 1 {
		f = c
		g = e
		h = 12
		goto a
	}
	goto ab
b9:
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je - 4
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	bL = jh
	goto ca
ce:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = 0
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	cp = 4
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + cp
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = bL
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + cp
	goto v
cb:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	co = jp
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn5738(m, bL)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		goto ce
	}
	goto v
ac:
	jD = m.G1
	if jD == 2 {
		goto cf
	}
	bM = 28465280
cg:
	jK = m.G1
	jL = m.G1
	if jL == 2 {
		goto ch
	}
	cq = 0
ci:
	if base.B2i32(jK == 0)|base.B2i32(cq == 0) != 0 {
		goto cj
	}
k:
	j3 = m.G1
	if j3 == 1 {
		f = c
		g = e
		h = 13
		goto a
	}
	goto ad
cf:
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG - 4
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	bM = jJ
	goto cg
ck:
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jU))) = 0
	jV = m.G2
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	cr = 4
	*(*int32)(unsafe.Add(a, uint32(jV))) = jX + cr
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = bM
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + cr
	goto k
ch:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	cq = jR
	goto ci
cj:
	m.StepsLeft = b - 1
	Fn5738(m, bM)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		goto ck
	}
	goto k
	goto k
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, h, k, i, l, ai, aj, s, t, u, v, aQ, aR, aS, aT, aU int32
	var aV, aW, n, aX, aY, ak, d, O, aZ, a0, al, a1, a2, am, o, a3 int32
	var w, a4, a5, a6, an, a7, ao, x, a8, ap, a9, ba, bb, bc, bd, X int32
	var be, bf, c, aq, bg, bh, bi, bj, bk, bl, bm, p, bn, Y, bo, bp int32
	var ar, as, Z, bq, at, br, bs, au, bt, bu, q, bv, bw, av, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, aw, bG, bH, ax, bI, y, z, bJ, bK int32
	var bL, bM, bN, bO, aa, bP, bQ, bR, bS, bT, P, Q, R, S, T, U int32
	var bU, bV, bW, ab, bX, bY, bZ, ac, V, ad, b0, b1, b2, b3, ay, az int32
	var b4, A, B, C, D, E, F, G, H, I, J, b5, b6, b7, b8, b9 int32
	var ca, f, cb, cc, cd int32
	var ce, K, cf, j, cg, ch, ae, af, ci, ag, ah, aA, cj, L, r, W float64
	var N float64
	g = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	h = l0
	k = l1
	i = l2
	l = l3
	ai = g
	aj = g
	K = float64(0)
	s = g
	t = g
	u = g
	v = g
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = g
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	d = ai
	O = aj
i:
	aZ = m.G1
	if aZ|O != 0 {
		goto j
	}
	o = k >> 1
k:
	a3 = m.G1
	if a3 != 0 {
		goto l
	}
	w = base.B2i32(i&1 == 0)
m:
	a4 = m.G1
	if w|a4 != 0 {
		goto n
	}
	x = i >> 1
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 2) != 0 {
		goto p
	}
	W = K
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	P = l
	Q = w
	R = s
	S = t
	T = u
	U = v
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 3) != 0 {
		goto t
	}
	ab = h
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	ac = ab
	V = o
	ad = x
w:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 4) != 0 {
		goto x
	}
y:
	b2 = m.G1
	if b2 != 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = b3
A:
	az = ay
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 48
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aG
	k = aP
	i = aH
	l = aI
	ai = aJ
	aj = aK
	K = ce
	s = aL
	t = aM
	u = aN
	v = aO
	goto e
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = J
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = I
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = b
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto g
h:
	aY = m.G0
	ak = aY - 32
	m.G0 = ak
	d = ak
	O = base.B2i32(k&1 == 0)
	goto i
j:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(n == al) != 0 {
		goto D
	}
	am = k
E:
	o = am
	goto k
D:
	m.StepsLeft = b - 1
	a1 = Fn7421(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = h
		B = k
		C = i
		D = l
		E = O
		N = K
		F = s
		G = t
		H = u
		I = v
		J = 0
		goto b
	}
	am = a1
	goto E
l:
	w = O
	goto m
n:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	ao = i
G:
	x = ao
	goto o
F:
	m.StepsLeft = b - 1
	a6 = Fn7421(m, i)
	a = m.M
	b = m.StepsLeft
	an = 1
	a7 = m.G1
	if a7 == an {
		A = h
		B = o
		C = i
		D = l
		E = w
		N = K
		F = s
		G = t
		H = u
		I = v
		J = an
		goto b
	}
	ao = a6
	goto G
p:
	ap = 0
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	c = l
	aq = ap
	j = float64(0)
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	p = ap
K:
	bn = m.G1
	if bn != 0 {
		goto L
	}
	Y = base.B2i32(c == 0)
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	Z = Y
O:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(p == at) != 0 {
		goto P
	}
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	au = Z
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	q = au
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
W:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 1) != 0 {
		goto X
	}
	ae = j
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	af = ae
aa:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
	ag = af
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
	ah = ag
ae:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 3) != 0 {
		goto af
	}
ag:
	bE = m.G1
	if bE == 0 {
		goto ah
	}
	aA = ah
ai:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 4) != 0 {
		goto aj
	}
	ax = c
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bS = m.G1
	if bS == 1 {
		A = h
		B = o
		C = x
		D = l
		E = w
		N = K
		F = s
		G = t
		H = u
		I = v
		J = 2
		goto b
	}
	W = r
	goto q
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	cf = *(*float64)(unsafe.Add(a, uint32(X)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = be
	aq = bf
	j = cf
	goto I
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = L
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	r = float64(0)
	goto a
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = bm
	goto K
L:
	Y = aq
	goto M
N:
	if Y == 0 {
		goto am
	}
an:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto ao
	}
	Z = as
	goto O
am:
	bp = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bp
		goto S
	}
	goto an
ao:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
P:
	m.StepsLeft = b - 1
	Fn5112(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = Z
		L = j
		z = 0
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	q = bu&31 - 4
	goto U
V:
	switch q {
	case 0:
		goto ap
	case 1:
		ah = j
		goto ae
	default:
		aA = j
		goto ai
	case 6:
	case 11:
		af = j
		goto aa
	}
	goto W
ap:
	cg = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = cg
	goto a
X:
	m.StepsLeft = b - 1
	ch = Fn4247(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bx = m.G1
	if bx == av {
		y = q
		L = j
		z = av
		goto c
	}
	ae = ch
	goto Y
Z:
	r = ae
	goto a
ab:
	m.StepsLeft = b - 1
	ci = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		y = q
		L = af
		z = 2
		goto c
	}
	ag = ci
	goto ac
ad:
	r = ag
	goto a
af:
	m.StepsLeft = b - 1
	Fn5112(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		y = q
		L = ah
		z = 3
		goto c
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aw = 4
	m.StepsLeft = b - 1
	bG = Fn7636(m, c, aw, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		y = q
		L = aA
		z = aw
		goto c
	}
	ax = bG
	goto ak
al:
	cj = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	r = cj
	goto a
r:
	P = d + 28
	Q = d + 20
	R = d + 16
	S = d + 12
	T = d + 8
	U = d + 4
	goto s
t:
	m.StepsLeft = b - 1
	bV = Fn477(m, h, o, x, W, P, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		A = h
		B = o
		C = x
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
		J = 3
		goto b
	}
	ab = bV
	goto u
v:
	if ab == 0 {
		az = 2
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = bZ
	V = bY
	ad = d + 24
	goto w
x:
	m.StepsLeft = b - 1
	Fn489(m, ac, V, ad)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = ac
		B = V
		C = ad
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
		J = 4
		goto b
	}
	goto y
z:
	ay = V
	goto A
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return az
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aB, aC, aD, aE, aF, e, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, h, k, i, l, ai, aj, s, t, u, v, aQ, aR, aS, aT, aU int32
	var aV, aW, n, aX, aY, ak, d, O, aZ, a0, al, a1, a2, am, o, a3 int32
	var w, a4, a5, a6, an, a7, ao, x, a8, ap, a9, ba, bb, bc, bd, X int32
	var be, bf, c, aq, bg, bh, bi, bj, bk, bl, bm, p, bn, Y, bo, bp int32
	var ar, as, Z, bq, at, br, bs, au, bt, bu, q, bv, bw, av, bx, by int32
	var bz, bA, bB, bC, bD, bE, bF, aw, bG, bH, ax, bI, y, z, bJ, bK int32
	var bL, bM, bN, bO, aa, bP, bQ, bR, bS, bT, P, Q, R, S, T, U int32
	var bU, bV, bW, ab, bX, bY, bZ, ac, V, ad, b0, b1, b2, b3, ay, az int32
	var b4, A, B, C, D, E, F, G, H, I, J, b5, b6, b7, b8, b9 int32
	var ca, f, cb, cc, cd int32
	var ce, K, cf, j, cg, ch, ae, af, ci, ag, ah, aA, cj, L, r, W float64
	var N float64
	g = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	h = l0
	k = l1
	i = l2
	l = l3
	ai = g
	aj = g
	K = float64(0)
	s = g
	t = g
	u = g
	v = g
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = g
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	d = ai
	O = aj
i:
	aZ = m.G1
	if aZ|O != 0 {
		goto j
	}
	o = k >> 1
k:
	a3 = m.G1
	if a3 != 0 {
		goto l
	}
	w = base.B2i32(i&1 == 0)
m:
	a4 = m.G1
	if w|a4 != 0 {
		goto n
	}
	x = i >> 1
o:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(n == 2) != 0 {
		goto p
	}
	W = K
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
	P = l
	Q = w
	R = s
	S = t
	T = u
	U = v
s:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(n == 3) != 0 {
		goto t
	}
	ab = h
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	ac = ab
	V = o
	ad = x
w:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(n == 4) != 0 {
		goto x
	}
y:
	b2 = m.G1
	if b2 != 0 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ay = b3
A:
	az = ay
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 48
	aF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ce = *(*float64)(unsafe.Add(a, uint32(e)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aG
	k = aP
	i = aH
	l = aI
	ai = aJ
	aj = aK
	K = ce
	s = aL
	t = aM
	u = aN
	v = aO
	goto e
b:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = J
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = E
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = I
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = b
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto g
h:
	aY = m.G0
	ak = aY - 32
	m.G0 = ak
	d = ak
	O = base.B2i32(k&1 == 0)
	goto i
j:
	a0 = m.G1
	al = 0
	if base.B2i32(a0 == al)|base.B2i32(n == al) != 0 {
		goto D
	}
	am = k
E:
	o = am
	goto k
D:
	m.StepsLeft = b - 1
	a1 = Fn7421(m, k)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		A = h
		B = k
		C = i
		D = l
		E = O
		N = K
		F = s
		G = t
		H = u
		I = v
		J = 0
		goto b
	}
	am = a1
	goto E
l:
	w = O
	goto m
n:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(n == 1) != 0 {
		goto F
	}
	ao = i
G:
	x = ao
	goto o
F:
	m.StepsLeft = b - 1
	a6 = Fn7421(m, i)
	a = m.M
	b = m.StepsLeft
	an = 1
	a7 = m.G1
	if a7 == an {
		A = h
		B = o
		C = i
		D = l
		E = w
		N = K
		F = s
		G = t
		H = u
		I = v
		J = an
		goto b
	}
	ao = a6
	goto G
p:
	ap = 0
	a9 = m.G1
	if a9 == 2 {
		goto H
	}
	c = l
	aq = ap
	j = float64(0)
I:
	bg = m.G1
	if bg == 2 {
		goto J
	}
	p = ap
K:
	bn = m.G1
	if bn != 0 {
		goto L
	}
	Y = base.B2i32(c == 0)
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	Z = Y
O:
	bq = m.G1
	at = 0
	if base.B2i32(bq == at)|base.B2i32(p == at) != 0 {
		goto P
	}
Q:
	bs = m.G1
	if bs == 0 {
		goto R
	}
	au = Z
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	q = au
U:
	bv = m.G1
	if bv == 0 {
		goto V
	}
W:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 1) != 0 {
		goto X
	}
	ae = j
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	af = ae
aa:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto ab
	}
	ag = af
ac:
	bB = m.G1
	if bB == 0 {
		goto ad
	}
	ah = ag
ae:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 3) != 0 {
		goto af
	}
ag:
	bE = m.G1
	if bE == 0 {
		goto ah
	}
	aA = ah
ai:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(p == 4) != 0 {
		goto aj
	}
	ax = c
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bS = m.G1
	if bS == 1 {
		A = h
		B = o
		C = x
		D = l
		E = w
		N = K
		F = s
		G = t
		H = u
		I = v
		J = 2
		goto b
	}
	W = r
	goto q
H:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(X)))
	cf = *(*float64)(unsafe.Add(a, uint32(X)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c = be
	aq = bf
	j = cf
	goto I
c:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = z
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(aa)+8)) = L
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	r = float64(0)
	goto a
J:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	p = bm
	goto K
L:
	Y = aq
	goto M
N:
	if Y == 0 {
		goto am
	}
an:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto ao
	}
	Z = as
	goto O
am:
	bp = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bp
		goto S
	}
	goto an
ao:
	r = base.F64_convert_i32_s(c >> 1)
	goto a
P:
	m.StepsLeft = b - 1
	Fn5112(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = Z
		L = j
		z = 0
		goto c
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	q = bu&31 - 4
	goto U
V:
	switch q {
	case 0:
		goto ap
	case 1:
		ah = j
		goto ae
	default:
		aA = j
		goto ai
	case 6:
	case 11:
		af = j
		goto aa
	}
	goto W
ap:
	cg = *(*float64)(unsafe.Add(a, uint32(c+12)))
	r = cg
	goto a
X:
	m.StepsLeft = b - 1
	ch = Fn4247(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bx = m.G1
	if bx == av {
		y = q
		L = j
		z = av
		goto c
	}
	ae = ch
	goto Y
Z:
	r = ae
	goto a
ab:
	m.StepsLeft = b - 1
	ci = Fn7659(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		y = q
		L = af
		z = 2
		goto c
	}
	ag = ci
	goto ac
ad:
	r = ag
	goto a
af:
	m.StepsLeft = b - 1
	Fn5112(m, c, 25187715)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		y = q
		L = ah
		z = 3
		goto c
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	aw = 4
	m.StepsLeft = b - 1
	bG = Fn7636(m, c, aw, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		y = q
		L = aA
		z = aw
		goto c
	}
	ax = bG
	goto ak
al:
	cj = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	r = cj
	goto a
r:
	P = d + 28
	Q = d + 20
	R = d + 16
	S = d + 12
	T = d + 8
	U = d + 4
	goto s
t:
	m.StepsLeft = b - 1
	bV = Fn478(m, h, o, x, W, P, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		A = h
		B = o
		C = x
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
		J = 3
		goto b
	}
	ab = bV
	goto u
v:
	if ab == 0 {
		az = 2
		goto B
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ac = bZ
	V = bY
	ad = d + 24
	goto w
x:
	m.StepsLeft = b - 1
	Fn489(m, ac, V, ad)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		A = ac
		B = V
		C = ad
		D = P
		E = Q
		N = W
		F = R
		G = S
		H = T
		I = U
		J = 4
		goto b
	}
	goto y
z:
	ay = V
	goto A
C:
	m.G0 = d + 32
	m.StepsLeft = b
	return az
}
func Fn610(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bb, bc, bd, be, bf, g, bg, bh, bi, bj, bk, bl, c, o, aq int32
	var p, q, ar, bm, bn, bo, bp, bq, br, bs, h, bt, bu, as, i, e int32
	var bv, bw, at, au, r, L, Z, bx, s, av, aa, ab, ac, by, aw, bz int32
	var bA, ad, ax, bB, ay, bC, t, ae, az, aA, u, af, v, w, j, bD int32
	var N, bE, ag, bF, bG, bH, bI, bJ, x, bK, bL, bM, bN, y, d, aB int32
	var aC, bO, bP, bQ, bR, bS, bT, bU, O, bV, bW, aD, bX, P, k, bY int32
	var aE, aF, bZ, b0, Q, b1, b2, z, b3, b4, aG, b5, R, b6, aH, aI int32
	var aJ, b7, b8, aK, aL, b9, ah, ca, cb, ai, aj, ak, cc, cd, ce, cf int32
	var cg, ch, A, ci, cj, ck, aM, cl, cm, cn, S, co, aN, T, aO, cp int32
	var U, cq, cr, cs, ct, cu, cv, aP, cw, cx, V, W, cy, cz, cA, cB int32
	var cC, cD, cE, aQ, cF, cG, cH, aR, cI, cJ, cK, cL, cM, cN, cO, aS int32
	var cP, cQ, cR, cS, cT, aT, al, aU, aV, X, aW, cU, aX, aY, am, cV int32
	var aZ, l, B, C, D, E, cW, cX, cY, a0, a1, a2, a3, a4, cZ, a5 int32
	var c0, c1, c2, c3, c4, c5, c6, a6, c7, c8, c9, da, db, dc, dd, a7 int32
	var de, df, an, dg, a8, a9, dh, di, dj, dk, dl, dm, dn, ba, do, dp int32
	var dq, dr, ds, dt, du, F, G, H, I, J, K, dv, dw, dx, dy, dz int32
	var dA, n, dB, dC, dD int32
	var dE, ao, dF, dG, Y, dH, ap, dI int64
	f = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	c = l0
	o = f
	aq = f
	p = f
	q = f
	ar = f
g:
	bm = m.G1
	if bm == 2 {
		goto h
	}
	h = f
i:
	bt = m.G1
	if bt == 0 {
		goto j
	}
	i = aq
	e = ar
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	r = o
	L = i
	Z = q
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	ab = p
	ac = Z
o:
	by = m.G1
	aw = 0
	if base.B2i32(by == aw)|base.B2i32(h == aw) != 0 {
		goto p
	}
q:
	bA = m.G1
	if bA == 0 {
		goto r
	}
	ad = ab
	ax = ac
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	u = c
	af = r
	v = L
	w = ad
	j = ax
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	N = af
w:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	cm = m.G1
	if cm == 0 {
		goto z
	}
	S = N
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	aN = u
C:
	T = aN
	aO = S
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = m.G1
	if cp != 0 {
		goto E
	}
	U = e + 8
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
H:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	aU = T
	aV = U
J:
	X = aU
	aW = aV
K:
	cU = m.G1
	if cU == 0 {
		goto L
	}
	aX = aW
M:
	aY = X
	am = aX
N:
	cV = m.G1
	if cV == 0 {
		goto O
	}
	l = aY
	B = am
	C = v
	D = w
	E = j
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	cY = m.G1
	if cY == 0 {
		goto R
	}
	a0 = l
	a1 = B
	a2 = C
	a3 = D
	a4 = E
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	du = m.G1
	if du == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = bg
	o = bh
	aq = bi
	p = bl
	q = bj
	ar = bk
	goto g
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = K
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = I
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 24
	m.StepsLeft = b
	return 0
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto i
j:
	bu = m.G0
	as = bu - 16
	m.G0 = as
	i = base.B2i32(c == 0)
	e = as
	goto k
l:
	if i != 0 {
		l = c
		B = o
		C = i
		D = p
		E = q
		goto c
	}
	if c&3 != 0 {
		l = c
		B = o
		C = i
		D = p
		E = q
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if bw&31 != 12 {
		l = c
		B = o
		C = i
		D = p
		E = q
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = at & -2
	r = at
	L = au
	Z = au
	goto m
n:
	s = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = base.B2i32(s == 25612532)
	if s == 25612532 {
		ad = av
		ax = s
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if aa != 0 {
		s = aa
		goto W
	}
	ab = av
	ac = aa
	goto o
p:
	m.StepsLeft = b - 1
	Fn5090(m, L, 25612532)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		F = c
		G = r
		H = L
		I = ab
		J = ac
		K = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ay = c + 20
	if r&1 == 0 {
		goto X
	}
	t = ay
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if ae == 0 {
		a0 = c
		a1 = r
		a2 = t
		a3 = ad
		a4 = ae
		goto S
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = 0
	u = aA
	af = az
	v = t
	w = base.B2i32(aA < az)
	j = ae
	goto u
X:
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = bC
	goto Y
v:
	if w != 0 {
		aY = u
		am = af
		goto N
	}
	N = e + 8
	goto w
x:
	ag = 0
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	y = N
	d = j
	aB = ag
	aC = ag
	ao = 0
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	O = ag
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	P = aB
	k = aC
ae:
	bY = m.G1
	aE = 0
	if base.B2i32(bY == aE)|base.B2i32(O == aE) != 0 {
		goto af
	}
	Y = ao
ag:
	b0 = m.G1
	if b0 != 0 {
		goto ah
	}
	Q = base.B2i32(Y < 0)
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	z = Q
ak:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(O == 1) != 0 {
		goto al
	}
	R = k
am:
	b6 = m.G1
	aH = 0
	if base.B2i32(b6 == aH)&base.B2i32(aH <= R) != 0 {
		aK = z
		aL = R
		goto an
	}
	aI = z
	aJ = R
ao:
	b7 = m.G1
	if b7 == 0 {
		goto ap
	}
	aK = aI
	aL = aJ
an:
	b9 = m.G1
	if b9 == 0 {
		goto aq
	}
ar:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(O == 2) != 0 {
		goto as
	}
b:
	aM = 1
	cl = m.G1
	if cl == aM {
		F = u
		G = N
		H = v
		I = w
		J = j
		K = aM
		goto a
	}
	goto y
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	bL = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dE = *(*int64)(unsafe.Add(a, uint32(x)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bK
	d = bN
	aB = bL
	aC = bM
	ao = dE
	goto aa
d:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ak
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(A))) = y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aj
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	goto b
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto ac
ad:
	if d != 0 {
		aD = d + 44
		base.MemoryFill(m, aD, int32(0), int32(1024))
		bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
		P = bX
		k = aD
		goto ae
	}
	m.StepsLeft = b - 1
	bW = Fn5316(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bW))) = 28
	dF = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(y))) = dF
	goto b
af:
	aF = 0
	m.StepsLeft = b - 1
	dG = Fn12450(m, P, 0, aF)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ai = P
		aj = k
		ap = ao
		ak = aF
		goto d
	}
	Y = dG
	goto ag
ah:
	Q = P
	goto ai
aj:
	if Q != 0 {
		aI = Q
		aJ = k
		goto ao
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = b2
	goto ak
al:
	m.StepsLeft = b - 1
	b4 = Fn12453(m, z, k, 1024)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b5 = m.G1
	if b5 == aG {
		ai = z
		aj = k
		ap = Y
		ak = aG
		goto d
	}
	R = b4
	goto am
ap:
	dH = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(y))) = dH
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b8 | 2
	goto b
aq:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	goto ar
as:
	m.StepsLeft = b - 1
	Fn257(m, y, d)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		ai = aK
		aj = aL
		ap = Y
		ak = 2
		goto d
	}
	goto b
z:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = base.B2i32(cn == 0)
	goto A
B:
	if S != 0 {
		X = u
		aW = S
		goto K
	}
	aN = 0
	goto C
E:
	U = aO
	goto F
G:
	cr = m.G1
	if cr == 2 {
		goto at
	}
	V = U
	W = j
au:
	cy = m.G1
	if cy == 2 {
		goto av
	}
	aQ = 0
aw:
	cF = m.G1
	if cF|W == 0 {
		goto ax
	}
	cH = m.G1
	aR = 0
	if base.B2i32(cH == aR)|base.B2i32(aQ == aR) != 0 {
		goto ay
	}
e:
	cS = m.G1
	if cS == 1 {
		F = T
		G = U
		H = v
		I = w
		J = j
		K = 2
		goto a
	}
	goto H
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aP)))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	V = cw
	W = cx
	goto au
az:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = V
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = W
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 8
	goto e
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aQ = cE
	goto aw
ax:
	m.StepsLeft = b - 1
	cG = Fn5316(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cG))) = 28
	dI = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(V))) = dI
	goto e
ay:
	m.StepsLeft = b - 1
	Fn257(m, V, W)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto az
	}
	goto e
I:
	aT = T + 1
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if al != 0 {
		T = aT
		aO = al
		goto D
	}
	aU = aT
	aV = al
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	aX = X
	goto M
O:
	m.G0 = e + 16
	aZ = 1
	m.StepsLeft = b
	return am<<(uint(aZ)%32) | aZ
P:
	m.StepsLeft = b - 1
	Fn5091(m, l, 25237851)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		F = l
		G = B
		H = C
		I = D
		J = E
		K = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	a5 = 0
	c0 = m.G1
	if c0 == 2 {
		goto aA
	}
	a6 = a5
aB:
	c7 = m.G1
	if c7 == 2 {
		goto aC
	}
	a7 = a5
aD:
	de = m.G1
	if de == 0 {
		goto aE
	}
	an = a6
aF:
	dg = m.G1
	a8 = 0
	if base.B2i32(dg == a8)|base.B2i32(a7 == a8) != 0 {
		goto aG
	}
aH:
	di = m.G1
	if di == 0 {
		goto aI
	}
aJ:
	dt = m.G1
	if dt == 1 {
		F = a0
		G = a1
		H = a2
		I = a3
		J = a4
		K = 4
		goto a
	}
	goto U
aA:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a6 = c6
	goto aB
aK:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = a9
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	ba = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + ba
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = an
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + ba
	goto aJ
aC:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a7 = dd
	goto aD
aE:
	df = *(*int32)(unsafe.Add(a, _consts[2]))
	an = df
	goto aF
aG:
	a9 = 0
	m.StepsLeft = b - 1
	Fn5050(m, an, 25269779, a9)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1053(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, al, am, an, ao, ap, l, aq, ar, as, at, au, A, Q, R, S int32
	var e, av, aw, ax, ay, az, aA, aB, g, aC, aD, B, aE, aF, n, o int32
	var c, h, aG, T, U, aH, aI, C, aJ, D, aK, V, aL, W, aM, X int32
	var E, i, aN, Y, F, G, aO, d, aP, Z, aQ, aR, f, aS, p, H int32
	var aa, q, ab, aT, K, L, N, I, J, aU, aV, aW, ac, j, r, s int32
	var t, aX, ad, O, ae, af, aY, aZ, ag, P, ah, ai, a0, a1, a2, a3 int32
	var a4, aj, ak, u, v, w, x, y, a5, a6, a7, a8, a9, ba, z, bb int32
	var bc, bd int32
	_ = a1
	k = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	A = l0
	Q = k
	R = k
	S = k
	e = k
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	g = k
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	n = A
	o = Q
	c = R
	h = S
h:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(g == T) != 0 {
		goto i
	}
j:
	aI = m.G1
	if aI != 0 {
		goto k
	}
	C = base.B2i32(n&-3 == 0)
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	D = C
n:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 1) != 0 {
		goto o
	}
p:
	W = D
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	E = W
	i = o
s:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	F = E
	G = h
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	d = G
w:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	f = i
y:
	aS = m.G1
	if aS == 0 {
		goto z
	}
	q = f
	ab = d
A:
	aT = m.G1
	if aT == 0 {
		goto B
	}
	N = F
	I = ab
	J = e
C:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ac = q
E:
	j = N
	r = ac
	s = I
	t = J
b:
	aX = m.G1
	if aX == 0 {
		goto F
	}
G:
	ad = j
	O = r
	ae = s
	af = t
H:
	aY = m.G1
	aZ = m.G1
	if aZ != 0 {
		goto I
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	P = ag
	ah = base.B2i32(ag == 0)
J:
	if ah != 0 {
		goto K
	}
	ai = 1
L:
	if ai != 0 {
		goto M
	}
N:
	a3 = m.G1
	if a3 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)+12))
	as = *(*int32)(unsafe.Add(a, uint32(l)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	A = aq
	Q = at
	R = au
	S = ar
	e = as
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = y
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 20
	m.StepsLeft = b
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto f
g:
	aD = m.G0
	B = aD - 4160
	m.G0 = B
	base.MemoryFill(m, B+12, int32(0), int32(4148))
	aE = *(*int32)(unsafe.Add(a, uint32(A)))
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = aF
	o = B + 8
	c = B
	h = aE
	goto h
i:
	U = 0
	m.StepsLeft = b - 1
	Fn1055(m, o, h, U, 2, n)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		u = n
		v = o
		w = h
		x = e
		y = U
		goto a
	}
	goto j
k:
	C = n
	goto l
m:
	if C != 0 {
		W = C
		goto q
	}
	D = c + 8
	goto n
o:
	m.StepsLeft = b - 1
	Fn9306(m, 766, D)
	a = m.M
	b = m.StepsLeft
	V = 1
	aL = m.G1
	if aL == V {
		u = D
		v = o
		w = h
		x = e
		y = V
		goto a
	}
	goto p
r:
	X = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = base.B2i32(X == 0)
	i = X
	goto s
t:
	if E != 0 {
		ad = E
		O = i
		ae = h
		af = e
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = Y
	G = base.B2i32(Y == 0)
	goto u
v:
	if G != 0 {
		q = i
		ab = G
		goto A
	}
	d = c - -64
	goto w
x:
	Z = 1
	m.StepsLeft = b - 1
	aQ = Fn12649(m, d, Z, i, F)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == Z {
		u = F
		v = i
		w = d
		x = e
		y = 2
		goto a
	}
	f = aQ
	goto y
z:
	p = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if uint32(p) <= uint32(f) {
		j = 0
		r = f
		s = d
		t = p
		goto b
	}
	H = p - f
	if H == 0 {
		j = H
		r = f
		s = d
		t = p
		goto b
	}
	aa = f + d
	base.MemoryCopy(m, d, aa, H)
	j = H
	r = aa
	s = d
	t = p
	goto b
B:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if L == K {
		j = K
		r = q
		s = L
		t = e
		goto b
	}
	N = K
	I = L
	J = c - -64
	goto C
D:
	m.StepsLeft = b - 1
	aV = Fn9532(m, I, J, q)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		u = N
		v = q
		w = I
		x = J
		y = 3
		goto a
	}
	ac = aV
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j
	goto G
I:
	P = ad
	ah = O
	goto J
K:
	ai = aY
	goto L
M:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	goto N
P:
	m.StepsLeft = b - 1
	a1 = Fn12639(m, P)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = P
		v = O
		w = ae
		x = af
		y = 4
		goto a
	}
	goto Q
O:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 4160
	if aj != 0 {
		goto R
	}
	ak = a4
S:
	m.StepsLeft = b
	return ak
R:
	ak = aj
	goto S
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, g, j int32
	var h, i, n, k, z, ai, aj, ak, al, am, an, ao, v, ap, o, A int32
	var aq, B, ar, p, as, C, at, au, b, av, w, aw, ax, D, E, F int32
	var G, H, q, ay, az, r, aA, aB, I, aC, c, aD, J, aE, aF, l int32
	var aG, aH, aI, K, L, N, O, aJ, aK, aL, aM, aN, aO, e, aP, aQ int32
	var aR int32
	var P, aS, aT, x, y, aU, aV, s, t, Q, R, S, T, aW, aX, U int64
	var V int64
	u = 0
	P = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	g = l0
	j = l1
	h = l2
	i = l3
	n = l4
	k = l5
	z = u
	x = P
	y = P
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	v = u
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	o = z
	A = u
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	p = o
	s = x
	t = y
j:
	as = m.G1
	C = 0
	if base.B2i32(as == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	b = p
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	E = h
	F = i
n:
	G = E
	H = F
	q = b
	R = s
	S = t
o:
	ay = m.G1
	if ay == 0 {
		goto p
	}
	r = G
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	c = r
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
u:
	l = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 44
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aS = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aT = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ab
	j = ah
	h = ac
	i = ad
	n = ae
	k = af
	z = ag
	x = aS
	y = aT
	goto d
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = V
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 44
	m.StepsLeft = f
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	v = ao
	goto f
g:
	o = j
	A = base.B2i32(h == 0)
	goto h
i:
	if A != 0 {
		G = h
		H = i
		q = o
		R = x
		S = y
		goto o
	}
	if i != 0 {
		goto x
	}
	B = h
y:
	aU = *(*int64)(unsafe.Add(a, uint32(B)+12))
	aV = *(*int64)(unsafe.Add(a, uint32(o)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+204))
	p = ar
	s = aU
	t = aV
	goto j
x:
	B = i
	goto y
k:
	m.StepsLeft = f - 1
	at = Fn7380(m, p, 19, 36, 4)
	a = m.M
	f = m.StepsLeft
	au = m.G1
	if au == 1 {
		K = h
		L = i
		N = p
		U = s
		V = t
		O = 0
		goto a
	}
	b = at
	goto l
m:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Q
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	w = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = w + 1
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = aw&32767 | ax<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = D
	F = w
	goto n
p:
	if n != 0 {
		az = *(*int32)(unsafe.Add(a, uint32(g)+204))
		r = az
		goto q
	}
	l = q
	goto v
r:
	m.StepsLeft = f - 1
	aB = Fn7380(m, r, 21, 32, 4)
	a = m.M
	f = m.StepsLeft
	I = 1
	aC = m.G1
	if aC == I {
		K = r
		L = H
		N = q
		U = R
		V = S
		O = I
		goto a
	}
	c = aB
	goto s
t:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = T
	*(*int64)(unsafe.Add(a, uint32(c+12))) = T
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 5376
	aW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q
	J = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = J + 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aE&32767 | aF<<15
	goto u
w:
	if j == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aH&32767 | aI&-32768
b:
	m.StepsLeft = f
	return l
}
func Fn1208(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, c, C int32
	var K, L, D, v, N, aH, aI, aJ, aK, aL, aM, aN, E, aO, aP, O int32
	var P, w, g, o, aQ, Q, aR, h, p, aS, R, l, aT, x, q, d int32
	var aU, S, aV, aW, aX, aY, aZ, T, a0, a1, y, z, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, U, ba, bb, V, bc, bd, be, bf, bg, bh, bi, W int32
	var bj, bk, bl, X, bm, F, bn, e, G, Y, H, bo, Z, r, bp, aa int32
	var n, bq, A, br, ab, bs, bt, ac, ad, ae, af, ag, i, s, t, u int32
	var bu, bv, ah, I, ai, aj, bw, bx, by, bz, bA, bB, bC, ak, bD, bE int32
	var J, B, bF, bG, bH, bI, bJ, bK, bL, al, bM, bN, am, bO, an, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, ao, bX, bY, bZ, ap, b0, b1, aq, ar int32
	var as, at, au, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	k = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	C = l1
	K = k
	L = k
	D = k
	v = k
	N = k
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	E = k
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	w = K
	g = L
	o = N
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	h = w
	p = D
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	x = h
	q = p
	d = v
m:
	aU = m.G1
	S = 0
	if base.B2i32(aU == S)|base.B2i32(E == S) != 0 {
		goto n
	}
	F = x
o:
	bn = m.G1
	if bn == 0 {
		goto p
	}
	ae = F
	af = g
	ag = q
q:
	i = ae
	s = af
	t = ag
	u = d
a:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	ah = i
	I = s
	ai = t
	aj = u
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
u:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(E == 1) != 0 {
		goto v
	}
w:
	b1 = m.G1
	if b1 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	C = aG
	K = aB
	L = aC
	D = aD
	v = aE
	N = aF
	goto e
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = au
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = o
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 28
	m.StepsLeft = b
	return 0
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	E = aN
	goto g
h:
	aP = m.G0
	O = aP - 16
	m.G0 = O
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	w = base.B2i32(P != 3)
	g = P
	o = O
	goto i
j:
	if w != 0 {
		ah = w
		I = g
		ai = D
		aj = v
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = Q
	p = base.B2i32(Q != aR)
	goto k
l:
	if p != 0 {
		i = h
		s = g
		t = p
		u = v
		goto a
	}
	R = 1
	if h != 0 {
		goto y
	}
	l = R
z:
	if l <= h {
		i = h
		s = g
		t = p
		u = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aT
	q = l << 2
	d = l
	goto m
y:
	l = h << (uint(R) % 32)
	goto z
n:
	aV = m.G1
	if aV == 2 {
		goto A
	}
	y = x
	z = q
B:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto C
	}
	U = 0
D:
	if base.B2i32(a2 == 0)|base.B2i32(U == 0) != 0 {
		goto E
	}
	V = y
F:
	bc = m.G1
	if bc == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bm = m.G1
	if bm == 1 {
		aq = x
		ar = g
		as = q
		at = d
		au = 0
		goto b
	}
	F = X
	goto o
A:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 8
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(T)))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	y = a0
	z = a1
	goto B
H:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	X = 0
	goto c
C:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	U = a9
	goto D
E:
	m.StepsLeft = b - 1
	ba = Fn5809(m, y, z, z)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto H
	}
	V = ba
	goto F
G:
	X = V
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = F
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d <= e {
		i = e
		s = g
		t = q
		u = d
		goto a
	}
	G = (d - e) & 3
	if G != 0 {
		goto I
	}
	r = e
J:
	bp = base.B2i32(4294967292 < uint32(e-d))
	if 4294967292 < uint32(e-d) {
		i = e
		s = bp
		t = r
		u = d
		goto a
	}
	aa = d - r
	n = r << 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(n+bq))) = A
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(n+br+ab))) = A
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n+bs+8))) = A
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(n+bt+12))) = A
	ac = n + 16
	ad = aa - ab
	if ad != 0 {
		aa = ad
		n = ac
		goto K
	}
	ae = e
	af = ac
	ag = r
	goto q
I:
	Y = G
	H = e << 2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bo+H))) = 0
	Z = Y - 1
	if Z != 0 {
		Y = Z
		H = H + 4
		goto L
	}
	r = G + e
	goto J
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 1
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bv+i<<2))) = C
	m.G0 = o + 16
	m.StepsLeft = b
	return c
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	goto u
v:
	by = m.G1
	if by == 2 {
		goto M
	}
	J = 25296761
	B = o
N:
	bF = m.G1
	if bF == 2 {
		goto O
	}
	al = 0
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
R:
	bO = m.G1
	an = 0
	if base.B2i32(bO == an)|base.B2i32(al == an) != 0 {
		goto S
	}
T:
	bQ = m.G1
	if bQ == 0 {
		goto U
	}
V:
	ap = 1
	b0 = m.G1
	if b0 == ap {
		aq = ah
		ar = I
		as = ai
		at = aj
		au = ap
		goto b
	}
	goto w
M:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	bE = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	J = bD
	B = bE
	goto N
W:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	goto V
O:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	al = bL
	goto P
Q:
	bN = m.G0
	am = bN - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = B
	goto R
S:
	m.StepsLeft = b - 1
	Fn5078(m, J, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aA, aB, aC, aD, aE, h, aF, aG, aH, aI, aJ, aK, d, f, v int32
	var aa, w, ab, aL, aM, aN, aO, aP, aQ, aR, i, aS, aT, ac, aU, g int32
	var l, aV, ad, aW, ae, I, aX, aY, aZ, a0, a1, af, a2, a3, J, K int32
	var a4, a5, a6, a7, a8, a9, ba, L, bb, ag, bc, bd, N, be, bf, ah int32
	var bg, j, bh, ai, aj, bi, bj, bk, bl, bm, bn, ak, bo, bp, bq, al int32
	var br, x, bs, y, bt, z, bu, bv, am, bw, A, bx, by, an, B, O int32
	var P, bz, bA, bB, ao, bC, c, e, ap, C, bD, aq, bE, bF, bG, ar int32
	var bH, bI, as, Q, R, S, bJ, D, T, E, n, bK, at, bL, bM, bN int32
	var bO, bP, F, bQ, bR, bS, bT, G, U, V, au, bU, bV, bW, bX, bY int32
	var bZ, b0, av, b1, b2, W, b3, aw, b4, b5, ax, b6, b7, b8, b9, ca int32
	var cb, cc, H, cd, ce, cf, ay, cg, X, ch, ci, cj, Y, Z, ck, az int32
	var cl, cm, cn, co, cp, cq, o, p, q, r, s, t, cr, cs, ct, cu int32
	var cv, cw, k, cx, cy, cz int32
	_ = cl
	u = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	d = l0
	f = l1
	v = l2
	aa = u
	w = u
	ab = u
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	i = u
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	g = aa
	l = ab
l:
	aV = m.G1
	if g != 0 {
		goto m
	}
	ad = 1
n:
	if ad != 0 {
		goto o
	}
	y = v
p:
	bt = m.G1
	if bt != 0 {
		goto q
	}
	z = 0
r:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	A = g
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	an = y
v:
	B = an
	O = A
	P = z
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	ao = d
y:
	bC = m.G1
	if bC == 0 {
		goto b
	}
	c = ao
	e = B
	ap = O
	C = P
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	D = f
	T = e
	E = ap
	n = C
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
	X = D
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	Y = X
	Z = T
F:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
b:
	cq = m.G1
	if cq == 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aF
	f = aK
	v = aG
	aa = aH
	w = aI
	ab = aJ
	goto h
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = t
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 24
	m.StepsLeft = b
	return
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	i = aR
	goto j
k:
	aT = m.G0
	ac = aT - 16
	m.G0 = ac
	aU = *(*int32)(unsafe.Add(a, uint32(d)+136))
	g = aU
	l = ac
	goto l
m:
	ad = aV
	goto n
o:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(i == ae) != 0 {
		goto L
	}
	x = v
M:
	bs = m.G1
	if bs == 0 {
		goto N
	}
	y = x
	goto p
L:
	I = 0
	aX = m.G1
	if aX == 2 {
		goto O
	}
	J = I
	K = I
P:
	a4 = m.G1
	if a4 == 2 {
		goto Q
	}
	L = I
R:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(L == ag) != 0 {
		goto S
	}
	N = K
T:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(L == 1) != 0 {
		goto U
	}
	j = J
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	br = m.G1
	if br == 1 {
		o = d
		p = f
		q = v
		r = g
		s = w
		t = 0
		goto a
	}
	x = al
	goto M
O:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	J = a2
	K = a3
	goto P
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aj
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	al = 0
	goto c
Q:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	L = ba
	goto R
S:
	m.StepsLeft = b - 1
	bc = Fn5789(m, 48)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ai = K
		aj = 0
		goto d
	}
	N = bc
	goto T
U:
	m.StepsLeft = b - 1
	bf = Fn5789(m, 24)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bg = m.G1
	if bg == ah {
		ai = N
		aj = ah
		goto d
	}
	j = bf
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 27864016
	*(*int64)(unsafe.Add(a, uint32(j))) = 770
	al = j
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = x
	B = x
	O = g
	P = w
	goto w
q:
	z = w
	goto r
s:
	m.StepsLeft = b - 1
	bv = Fn9397(m, g, f, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bw = m.G1
	if bw == am {
		o = d
		p = f
		q = y
		r = g
		s = z
		t = am
		goto a
	}
	A = bv
	goto t
u:
	if A != 0 {
		c = d
		e = y
		ap = A
		C = z
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)+136))
	an = by
	goto v
x:
	m.StepsLeft = b - 1
	bA = Fn9400(m, B, f, 0)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = d
		p = f
		q = B
		r = O
		s = P
		t = 2
		goto a
	}
	ao = bA
	goto y
A:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+144))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq != bE {
		goto X
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bF != aq {
		Q = e
		R = 0
		S = C
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ar + bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = as + ar
	Q = as
	R = bG
	S = bI
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+156))
	D = bJ
	T = Q
	E = R
	n = S
	goto B
X:
	Q = e
	R = 0
	S = C
	goto e
C:
	at = 0
	bL = m.G1
	if bL == 2 {
		goto Y
	}
	G = 25267553
	U = 19
	V = D
	au = at
Z:
	bU = m.G1
	if bU == 2 {
		goto aa
	}
	av = at
ab:
	b1 = m.G1
	if b1 == 0 {
		goto ac
	}
	W = au
ad:
	b3 = m.G1
	aw = 0
	if base.B2i32(b3 == aw)|base.B2i32(av == aw) != 0 {
		goto ae
	}
	ax = G
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cg = m.G1
	if cg == 1 {
		o = c
		p = D
		q = T
		r = E
		s = n
		t = 3
		goto a
	}
	X = ay
	goto D
Y:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = bQ
	U = bR
	V = bS
	au = bT
	goto Z
ah:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = W
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	ay = 0
	goto f
aa:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	av = b0
	goto ab
ac:
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	W = b2
	goto ad
ae:
	m.StepsLeft = b - 1
	b4 = Fn9487(m, W, G, U, V)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ah
	}
	ax = b4
	goto af
ag:
	ay = ax
	goto f
E:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+256))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	cj = *(*int32)(unsafe.Add(a, _consts[4]))
	Y = cj
	Z = ci
	goto F
G:
	az = 1
	m.StepsLeft = b - 1
	cl = Fn10848(m, Z, Y, az, l)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == az {
		o = c
		p = Y
		q = Z
		r = E
		s = n
		t = 4
		goto a
	}
	goto H
I:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	cp = co | 4096
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(cp)
	if n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	goto b
J:
	m.G0 = l + 16
	goto K
}
func Fn1293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, N, O, P, Q, R, f, S, T, U, V, W, X, i, d, j int32
	var k, l, w, Y, Z, aa, ab, ac, ad, ae, q, af, n, ag, ah, r int32
	var ai, o, s, aj, x, ak, al, b, am, y, z, A, an, B, C, ao int32
	var ap, t, g, u, aq, ar, p, as, at, D, au, c, av, E, aw, ax int32
	var F, G, ay, H, I, J, az, aA, aB, aC, aD, aE, h, aF, aG, aH int32
	var K, aI, aJ, L, aK, aL, aM, aN, aO, aP int64
	v = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	i = l0
	d = l1
	j = l2
	k = l3
	l = l4
	w = v
d:
	Y = m.G1
	if Y == 2 {
		goto e
	}
	q = v
f:
	af = m.G1
	if af != 0 {
		goto g
	}
	n = base.B2i32(d == 0)
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	o = i
	s = n
j:
	aj = m.G1
	x = 0
	if base.B2i32(aj == x)|base.B2i32(q == x) != 0 {
		goto k
	}
	b = s
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	g = o
	u = b
a:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	p = u
o:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	c = p
q:
	av = m.G1
	if av == 0 {
		goto r
	}
	F = d
s:
	G = F
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	X = *(*int32)(unsafe.Add(a, uint32(f)+20))
	i = S
	d = T
	j = U
	k = V
	l = W
	w = X
	goto d
b:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = J
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = e
	return 0
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	q = ae
	goto f
g:
	n = w
	goto h
i:
	if n != 0 {
		g = i
		u = n
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	r = int32(uint32(ah)>>8)&127 - 63
	switch r {
	case 0:
	default:
		g = i
		u = r
		goto a
	case 4:
		G = d
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)+204))
	o = ai
	s = r
	goto j
k:
	m.StepsLeft = e - 1
	ak = Fn7380(m, o, 64, 36, 4)
	a = m.M
	e = m.StepsLeft
	al = m.G1
	if al == 1 {
		H = o
		I = s
		J = 0
		goto b
	}
	b = ak
	goto l
m:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = K
	*(*int64)(unsafe.Add(a, uint32(b+12))) = K
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 16384
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&128 != 0 {
		goto v
	}
	B = y
	C = z
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = B&32767 | C&-32768
	aI = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aJ
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = t
	m.StepsLeft = e
	return b
v:
	A = y | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	B = A
	C = an
	goto w
n:
	ar = *(*int32)(unsafe.Add(a, uint32(g)+204))
	p = ar
	goto o
p:
	m.StepsLeft = e - 1
	at = Fn7380(m, p, 67, 60, 4)
	a = m.M
	e = m.StepsLeft
	D = 1
	au = m.G1
	if au == D {
		H = g
		I = p
		J = D
		goto b
	}
	c = at
	goto q
r:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = L
	*(*int64)(unsafe.Add(a, uint32(c+12))) = L
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 17152
	aK = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	E = *(*int32)(unsafe.Add(a, uint32(g)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = E + 1
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw&32767 | ax<<15
	aM = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aP
	F = c
	goto s
u:
	m.StepsLeft = e
	return G
}
func Fn1463(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, R, S, T, U, V, W, X, Y, r, u, h, v, Z, w, aa int32
	var x, i, y, c, z, j, A, k, B, d, C, ab, ac, ad, at, ae int32
	var af, ag, ah, s, D, g, E, l, F, ai, G, H, I, e, J, n int32
	var K, f, L, o, N, aj, O, ak, p, t, al, au, av, am, P, Q int32
	var an, ao, aw, ap, aq, ar, as int32
	q = l0 + 40
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = T
	v = 0
	w = R
	x = V
	y = W
	z = S
	A = U
	B = X
	C = Y
	r = u
	h = v
	Z = w
	aa = x
	i = y
	c = z
	j = A
	k = B
	d = C
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ab = *(*int32)(unsafe.Add(a, uint32(l1+h)))
		ac = 16711935
		ad = base.I32_rotr(ab&ac, int32(8)) | base.I32_rotr(ab, int32(24))&ac
		*(*int32)(unsafe.Add(a, uint32(l0+h+40))) = ad
		at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
		ae = at + (aa + (base.I32_rotl(c, int32(26)) ^ base.I32_rotl(c, int32(21)) ^ base.I32_rotl(c, int32(7))) + (j ^ (j^r)&c) + ad)
		af = ae + (base.I32_rotl(d, int32(30)) ^ base.I32_rotl(d, int32(19)) ^ base.I32_rotl(d, int32(10)) + (d&(k^i) ^ i&k))
		ag = Z + ae
		ah = h + 4
		if ah != 64 {
			u = c
			v = ah
			w = i
			x = j
			y = k
			z = ag
			A = r
			B = d
			C = af
			r = u
			h = v
			Z = w
			aa = x
			i = y
			c = z
			j = A
			k = B
			d = C
			continue
		}
		break
		break
	}
	D = c
	E = 30
	F = d
	G = j
	I = 25739696
	J = ag
	K = r
	L = af
	N = k
	O = i
	s = D
	g = E
	l = F
	ai = G
	H = I
	e = J
	n = K
	f = L
	o = N
	aj = O
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		ak = 14
		p = 15
		t = 2
		al = q + (g-ak)&p<<(uint(t)%32)
		au = *(*int32)(unsafe.Add(a, uint32(al)))
		av = *(*int32)(unsafe.Add(a, uint32(q+(g-5)&p<<(uint(t)%32))))
		am = 13
		P = *(*int32)(unsafe.Add(a, uint32(q+(g-am)&p<<(uint(t)%32))))
		Q = *(*int32)(unsafe.Add(a, uint32(q+g&p<<(uint(t)%32))))
		an = 10
		ao = au + (av + (base.I32_rotl(P, int32(25)) ^ base.I32_rotl(P, ak) ^ int32(uint32(P)>>3)) + (base.I32_rotl(Q, p) ^ base.I32_rotl(Q, am) ^ int32(uint32(Q)>>(uint(an)%32))))
		*(*int32)(unsafe.Add(a, uint32(al))) = ao
		aw = *(*int32)(unsafe.Add(a, uint32(H)))
		ap = aw + (ai + (base.I32_rotl(e, int32(26)) ^ base.I32_rotl(e, int32(21)) ^ base.I32_rotl(e, int32(7))) + (n ^ (n^s)&e)) + ao
		aq = base.I32_rotl(f, int32(30)) ^ base.I32_rotl(f, int32(19)) ^ base.I32_rotl(f, an) + (f&(l^o) ^ l&o) + ap
		ar = ap + aj
		as = g + 1
		if as != 78 {
			D = e
			E = as
			F = f
			G = n
			I = H + 4
			J = ar
			K = s
			L = aq
			N = l
			O = o
			s = D
			g = E
			l = F
			ai = G
			H = I
			e = J
			n = K
			f = L
			o = N
			aj = O
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = n + V
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s + U
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + T
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ar + S
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o + R
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + X
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + Y
	m.StepsLeft = b
	return
}
func Fn1859(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, x, ay, az, aA, aB, c, q, X, r, aC int32
	var aD, aE, aF, aG, aH, aI, f, aJ, i, aK, aL, Y, Z, K, y, z int32
	var aM, A, L, N, aN, aa, aO, aP, ab, aQ, ac, aR, O, ad, d, B int32
	var s, g, aS, aT, aU, e, h, aV, ae, aW, aX, aY, C, aZ, P, a0 int32
	var a1, a2, a3, a4, D, a5, a6, a7, a8, Q, E, af, ag, a9, ba, bb int32
	var bc, bd, be, bf, ah, bg, bh, R, ai, S, T, bi, aj, ak, bj, bk int32
	var al, bl, bm, bn, bo, bp, bq, br, F, bs, bt, bu, am, bv, G, bw int32
	var bx, by, H, bz, an, bA, bB, ao, U, I, V, bC, j, t, u, v int32
	var bD, bE, bF, ap, aq, ar, as, bG, bH, W, bI, bJ, bK, k, l, n int32
	var o, p, bL, bM, bN, bO, bP, bQ, J, bR, bS, bT int32
	w = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	q = w
	X = w
	r = w
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	f = w
h:
	aJ = m.G1
	if aJ != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	K = q
	y = i
	z = r
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	N = K
n:
	aN = m.G1
	aa = 0
	if base.B2i32(aN == aa)|base.B2i32(f == aa) != 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	ab = N
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	d = c
	B = ab
	s = y
	g = z
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	e = B
	h = s
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	C = d
z:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	G = C
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	H = G
D:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	ao = H
F:
	U = ao
	I = e
	V = h
c:
	bC = m.G1
	if bC == 0 {
		goto G
	}
	j = U
	t = I
	u = V
	v = g
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	ap = j
	aq = t
	ar = u
	as = v
K:
	bG = m.G1
	if bG == 0 {
		goto L
	}
	W = ap
M:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	bK = m.G1
	if bK == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c = ay
	q = aB
	X = aA
	r = az
	goto f
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = p
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = k
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 16
	m.StepsLeft = b
	return 0
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	f = aI
	goto h
i:
	i = X
	goto j
k:
	if i != 0 {
		j = c
		t = q
		u = i
		v = r
		goto b
	}
	if c&3 != 0 {
		j = c
		t = q
		u = i
		v = r
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		j = c
		t = q
		u = i
		v = r
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	K = Z
	y = Z
	z = Y
	goto l
m:
	A = K
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27705872 {
		ab = A
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if L != 0 {
		A = L
		goto Q
	}
	N = L
	goto n
o:
	m.StepsLeft = b - 1
	Fn5090(m, y, 27705872)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		k = c
		l = N
		n = y
		o = z
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ac = c + 20
	if z&1 == 0 {
		goto R
	}
	O = ac
S:
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	d = O
	B = 2
	s = base.B2i32(ad&1 == 0)
	g = ad
	goto t
R:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	O = aR
	goto S
u:
	if s != 0 {
		U = d
		I = B
		V = s
		goto c
	}
	if g&64 != 0 {
		ap = d
		aq = B
		ar = s
		as = g
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+128))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+80))
	e = aU
	h = aT
	goto v
w:
	m.StepsLeft = b - 1
	m.T0[h].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aW = m.G1
	if aW == ae {
		k = d
		l = e
		n = h
		o = g
		p = ae
		goto a
	}
	goto x
y:
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 2
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	C = aY
	goto z
A:
	P = 0
	a0 = m.G1
	if a0 == 2 {
		goto T
	}
	Q = e
	E = C
	af = P
	ag = P
U:
	a9 = m.G1
	if a9 == 2 {
		goto V
	}
	ah = P
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	S = af
	T = ag
Y:
	bi = m.G1
	aj = 0
	if base.B2i32(bi == aj)|base.B2i32(ah == aj) != 0 {
		goto Z
	}
	al = E
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		k = C
		l = e
		n = h
		o = g
		p = 2
		goto a
	}
	G = am
	goto B
T:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 16
	a4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	Q = a5
	E = a6
	af = a8
	ag = a7
	goto U
ac:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = S
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	am = 0
	goto d
V:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ah = bf
	goto W
X:
	bh = m.G0
	R = bh - 16
	m.G0 = R
	ai = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ai
	S = ai
	T = R
	goto Y
Z:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn10861(m, S, Q, E, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto ac
	}
	al = bj
	goto aa
ab:
	m.G0 = T + 16
	am = al
	goto d
C:
	bx = base.B2i32(G == 0)
	if G == 0 {
		U = bx
		I = e
		V = h
		goto c
	}
	by = *(*int32)(unsafe.Add(a, _consts[6]))
	H = by
	goto D
E:
	an = 0
	m.StepsLeft = b - 1
	bA = Fn10848(m, e, H, an, an)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		k = H
		l = e
		n = h
		o = g
		p = 3
		goto a
	}
	ao = bA
	goto F
G:
	m.StepsLeft = b
	return I
H:
	m.StepsLeft = b - 1
	Fn5091(m, j, 25269142)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = j
		l = t
		n = u
		o = v
		p = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	W = bH
	goto M
N:
	m.StepsLeft = b - 1
	Fn5050(m, W, 25191544, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		k = W
		l = aq
		n = ar
		o = as
		p = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1999(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, aM, c, d, Y int32
	var i, N, j, aN, aO, aP, aQ, aR, aS, aT, f, aU, aV, E, aW, Z int32
	var aX, aY, aZ, a0, a1, aa, a2, a3, F, O, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, ab, bc, bd, ac, be, bf, bg, bh, bi, bj, bk, ad, bl, bm int32
	var bn, ae, bo, P, bp, af, k, e, bq, br, ag, ah, y, Q, g, bs int32
	var G, R, S, bt, ai, bu, bv, z, bw, aj, T, ak, bx, H, A, by int32
	var al, bz, bA, l, bB, am, an, U, bC, ao, bD, bE, bF, bG, bH, ap int32
	var bI, bJ, I, aq, bK, bL, bM, bN, bO, bP, bQ, ar, bR, bS, J, bT int32
	var as, V, bU, bV, n, bW, at, bX, au, bY, bZ, b0, b1, b2, b3, av int32
	var b4, b5, b6, aw, b7, W, b8, o, K, B, C, D, b9, ca, L, cb int32
	var cc, cd, ax, ay, az, aA, aB, ce, cf, X, cg, ch, ci, p, q, r int32
	var s, t, u, v, cj, ck, cl, cm, cn, co, w, cp, cq, cr int32
	x = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	d = l1
	Y = x
	i = x
	N = x
	j = x
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	f = x
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	E = Y
j:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(f == Z) != 0 {
		goto k
	}
	P = E
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	k = P
	e = N
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	y = k
	Q = i
	g = j
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	S = Q
r:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	z = S
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	H = c
	A = y
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	l = H
z:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	U = d
B:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	W = l
D:
	b8 = m.G1
	if b8 == 0 {
		goto E
	}
	o = W
	K = U
	B = A
	C = z
	D = g
b:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	L = K
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	ax = o
	ay = L
	az = B
	aA = C
	aB = D
K:
	ce = m.G1
	if ce == 0 {
		goto L
	}
	X = ax
M:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
O:
	ci = m.G1
	if ci == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 24
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aH
	d = aM
	Y = aI
	i = aJ
	N = aK
	j = aL
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = v
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	f = aT
	goto h
i:
	aV = *(*int32)(unsafe.Add(a, _consts[9]))
	E = aV
	goto j
k:
	aX = m.G1
	if aX == 2 {
		goto Q
	}
	F = c
	O = E
R:
	a4 = m.G1
	a5 = m.G1
	if a5 == 2 {
		goto S
	}
	ab = 0
T:
	if base.B2i32(a4 == 0)|base.B2i32(ab == 0) != 0 {
		goto U
	}
	ac = F
V:
	be = m.G1
	if be == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bo = m.G1
	if bo == 1 {
		p = c
		q = d
		r = E
		s = i
		t = N
		u = j
		v = 0
		goto a
	}
	P = ae
	goto l
Q:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	F = a2
	O = a3
	goto R
X:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = O
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 8
	ae = 0
	goto c
S:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = bb
	goto T
U:
	m.StepsLeft = b - 1
	bc = Fn10656(m, F, O, 2)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto X
	}
	ac = bc
	goto V
W:
	ae = ac
	goto c
m:
	if P&-3 != 0 {
		goto Y
	}
	af = 27706068
Z:
	k = base.B2i32(c == 0)
	e = af
	goto n
Y:
	af = 27706004
	goto Z
o:
	if k != 0 {
		o = c
		K = d
		B = k
		C = i
		D = j
		goto b
	}
	if c&3 != 0 {
		o = c
		K = d
		B = k
		C = i
		D = j
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		o = c
		K = d
		B = k
		C = i
		D = j
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = ag & -2
	y = ah
	Q = ah
	g = ag
	goto p
q:
	G = Q
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == e {
		z = G
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if R != 0 {
		G = R
		goto aa
	}
	S = R
	goto r
s:
	m.StepsLeft = b - 1
	Fn5090(m, y, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bu = m.G1
	if bu == ai {
		p = c
		q = d
		r = y
		s = S
		t = e
		u = g
		v = ai
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = c + 20
	if g&1 == 0 {
		goto ab
	}
	ak = aj
ac:
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	H = ak
	A = bx
	goto x
ab:
	T = *(*int32)(unsafe.Add(a, uint32(aj)))
	if T == 0 {
		ax = T
		ay = d
		az = y
		aA = z
		aB = g
		goto K
	}
	ak = T
	goto ac
y:
	al = 1
	m.StepsLeft = b - 1
	bz = Fn1975(m, H, d, A, al)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == al {
		p = H
		q = d
		r = A
		s = z
		t = e
		u = g
		v = 2
		goto a
	}
	l = bz
	goto z
A:
	am = base.B2i32(1073741823 < uint32(l))
	if am != 0 {
		U = am
		goto B
	}
	an = 1
	m.StepsLeft = b
	return l<<(uint(an)%32) | an
C:
	ao = 0
	bD = m.G1
	if bD == 2 {
		goto ad
	}
	I = l
	aq = ao
ae:
	bK = m.G1
	if bK == 2 {
		goto af
	}
	ar = ao
ag:
	bR = m.G1
	if bR == 0 {
		goto ah
	}
	J = aq
ai:
	bT = m.G1
	as = 0
	if base.B2i32(bT == as)|base.B2i32(ar == as) != 0 {
		goto aj
	}
	n = J
ak:
	bW = m.G1
	if bW == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		p = l
		q = U
		r = A
		s = z
		t = e
		u = g
		v = 3
		goto a
	}
	W = aw
	goto D
ad:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	I = bI
	aq = bJ
	goto ae
am:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = J
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aw = 0
	goto d
af:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ar = bQ
	goto ag
ah:
	bS = *(*int32)(unsafe.Add(a, _consts[11]))
	J = bS
	goto ai
aj:
	V = 1
	m.StepsLeft = b - 1
	bU = Fn4188(m, J, V, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == V {
		goto am
	}
	n = bU
	goto ak
al:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if at&16384 != 0 {
		goto an
	}
	bX = *(*int32)(unsafe.Add(a, uint32(n+16)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	au = 1
ao:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = au
	aw = n
	goto d
an:
	*(*int32)(unsafe.Add(a, uint32(n))) = at&-16744449 | 32768
	au = I
	goto ao
E:
	m.StepsLeft = b
	return W
F:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	L = ca
	goto G
H:
	m.StepsLeft = b - 1
	Fn5091(m, o, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		p = o
		q = L
		r = B
		s = C
		t = e
		u = D
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cf = *(*int32)(unsafe.Add(a, _consts[12]))
	X = cf
	goto M
N:
	m.StepsLeft = b - 1
	Fn5050(m, X, 25186695, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		p = X
		q = ay
		r = az
		s = aA
		t = e
		u = aB
		v = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var d, l, V, W, X, h, ai, aj, A, a1, a2, a3, a4, a5, a6, a7 int32
	var k, a8, a9, ak, ba, u, n, bb, al, bc, am, an, bd, be, bf, bg int32
	var bh, bi, bj, ao, bk, bl, bm, bn, bo, bp, bq, ap, br, bs, B, bt int32
	var aq, bu, bv, Y, bw, bx, by, bz, bA, bB, ar, bC, bD, bE, bF, bG int32
	var as, bH, e, bI, bJ, Z, aa, bK, at, bL, C, i, bM, bN, au, D int32
	var av, aw, bO, ax, bP, bQ, bR, bS, bT, bU, bV, ay, bW, bX, bY, bZ int32
	var b0, b1, b2, az, b3, b4, E, b5, aA, b6, b7, ab, b8, b9, ca, cb int32
	var cc, cd, aB, ce, cf, cg, ch, ci, aC, cj, f, ck, cl, cm, cn, F int32
	var co, ac, cp, cq, cr, cs, ct, ad, cu, cv, cw, c, aD, v, cx, cy int32
	var cz, cA, cB, cC, cD, w, cE, x, cF, G, H, I, cG, aE, cH, aF int32
	var cI, cJ, cK, aG, t, cL, cM, J, aH, cN, aI, cO, cP, cQ, aJ, cR int32
	var K, L, cS, aK, cT, cU, cV, N, O, cW, cX, cY, P, Q, R, cZ int32
	var c0, c1, c2, c3, c4, ae, c5, c6, c7, S, c8, aL, T, y, c9, U int32
	var aM, af, da, db, dc, ag, dd, de, ah, df, dg, dh, di, o, p, q int32
	var r, s, dj, dk, dl, dm, dn, do, j, dp, dq, dr int32
	_ = dg
	z = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	d = l0
	l = l1
	V = l2
	W = l3
	X = l4
	h = l5
	ai = z
	aj = z
	A = z
j:
	a1 = m.G1
	if a1 == 2 {
		goto k
	}
	k = z
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	u = ai
	n = aj
n:
	bb = m.G1
	if u != 0 {
		goto o
	}
	al = 1
p:
	if al == 0 {
		C = u
		i = A
		goto d
	}
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(k == am) != 0 {
		goto q
	}
	e = u
r:
	bI = m.G1
	if bI == 0 {
		goto s
	}
	aa = A
t:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	C = e
	i = aa
d:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)+4))
	D = au
	av = base.B2i32(au != 2)
x:
	if av != 0 {
		goto y
	}
	aw = 1
z:
	if aw != 0 {
		goto A
	}
	F = D
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
	aL = d
D:
	T = aL
	y = F
e:
	c9 = m.G1
	if c9 == 0 {
		goto E
	}
	af = T
F:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(k == 5) != 0 {
		goto G
	}
	ag = h
H:
	dd = m.G1
	if dd == 0 {
		goto I
	}
	ah = af
J:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(k == 6) != 0 {
		goto K
	}
L:
	di = m.G1
	if di == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aS
	l = a0
	V = aT
	W = aU
	X = aV
	h = aW
	ai = aX
	aj = aY
	A = aZ
	goto j
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = s
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 36
	m.StepsLeft = b
	return
k:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	k = a7
	goto l
m:
	a9 = m.G0
	ak = a9 - 16
	m.G0 = ak
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	u = base.B2i32(ba != 2)
	n = ak
	goto n
o:
	al = bb
	goto p
q:
	an = 0
	bd = m.G1
	if bd == 2 {
		goto O
	}
	ao = an
P:
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	ap = an
R:
	br = m.G1
	if br == 0 {
		goto S
	}
	B = ao
T:
	bt = m.G1
	aq = 0
	if base.B2i32(bt == aq)|base.B2i32(ap == aq) != 0 {
		goto U
	}
	Y = B
V:
	bw = m.G1
	if bw == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bH = m.G1
	if bH == 1 {
		o = d
		p = h
		q = u
		r = A
		s = 0
		goto a
	}
	e = as
	goto r
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ao = bj
	goto P
X:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + ar
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = B
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ar
	as = 0
	goto g
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ap = bq
	goto R
S:
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	B = bs
	goto T
U:
	m.StepsLeft = b - 1
	bu = Fn5616(m, B, 8, 40)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto X
	}
	Y = bu
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(Y+12))) = 2
	as = Y
	goto g
s:
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	bJ = base.B2i32(e == 0)
	if e == 0 {
		C = e
		i = bJ
		goto d
	}
	Z = e & 3
	if Z != 0 {
		C = e
		i = Z
		goto d
	}
	aa = Z
	goto t
u:
	m.StepsLeft = b - 1
	Fn5620(m, d, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bL = m.G1
	if bL == at {
		o = d
		p = h
		q = e
		r = aa
		s = at
		goto a
	}
	goto v
w:
	D = C
	av = i
	goto x
y:
	aw = bM
	goto z
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 2) != 0 {
		goto Y
	}
	f = D
Z:
	ck = m.G1
	if ck == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
ad:
	cn = m.G1
	if cn == 0 {
		T = d
		y = f
		goto e
	}
	F = f
	goto B
Y:
	ax = 0
	bP = m.G1
	if bP == 2 {
		goto ae
	}
	ay = ax
af:
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	az = ax
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	E = ay
aj:
	b5 = m.G1
	aA = 0
	if base.B2i32(b5 == aA)|base.B2i32(az == aA) != 0 {
		goto ak
	}
	ab = E
al:
	b8 = m.G1
	if b8 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cj = m.G1
	if cj == 1 {
		o = d
		p = h
		q = D
		r = i
		s = 2
		goto a
	}
	f = aC
	goto Z
ae:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ay = bV
	goto af
an:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aB
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = E
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aB
	aC = 0
	goto h
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	az = b2
	goto ah
ai:
	b4 = *(*int32)(unsafe.Add(a, _consts[13]))
	E = b4
	goto aj
ak:
	m.StepsLeft = b - 1
	b6 = Fn5616(m, E, 8, 40)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto an
	}
	ab = b6
	goto al
am:
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 2
	aC = ab
	goto h
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	if f == 0 {
		T = d
		y = f
		goto e
	}
	if f&3 != 0 {
		T = d
		y = f
		goto e
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5620(m, d, f)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		o = d
		p = h
		q = f
		r = i
		s = 3
		goto a
	}
	goto ad
C:
	ac = 0
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	c = F
	aD = ac
	v = ac
ap:
	cx = m.G1
	if cx == 2 {
		goto aq
	}
	w = ac
ar:
	cE = m.G1
	if cE != 0 {
		goto as
	}
	x = base.B2i32(c == 0)
at:
	cF = m.G1
	if cF == 0 {
		goto au
	}
	H = x
	I = v
av:
	cG = m.G1
	if I != 0 {
		goto aw
	}
	aE = 1
ax:
	if aE != 0 {
		goto ay
	}
	t = H
az:
	cL = m.G1
	cM = m.G1
	if cM != 0 {
		goto aA
	}
	J = base.B2i32(uint32(t) < 33554432)
aB:
	if J != 0 {
		goto aC
	}
	aH = 1
aD:
	if aH != 0 {
		goto aE
	}
aF:
	cQ = m.G1
	if cQ == 0 {
		goto aG
	}
	K = t
	L = J
aH:
	cS = m.G1
	if L != 0 {
		goto aI
	}
	aK = 1
aJ:
	if aK != 0 {
		goto aK
	}
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
	N = K
	O = L
f:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(w == 3) != 0 {
		goto aN
	}
aO:
	cY = m.G1
	if cY == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c8 = m.G1
	if c8 == 1 {
		o = d
		p = h
		q = F
		r = i
		s = 4
		goto a
	}
	aL = S
	goto D
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	cv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	c = cu
	aD = cv
	v = cw
	goto ap
c:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = R
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = Q
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	S = 0
	goto b
aq:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	w = cD
	goto ar
as:
	x = aD
	goto at
au:
	if x != 0 {
		N = x
		O = v
		goto f
	}
	if c&3 != 0 {
		N = x
		O = v
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		N = G
		O = v
		goto f
	}
	H = G
	I = base.B2i32(G&16415 != 16389)
	goto av
aw:
	aE = cG
	goto ax
ay:
	cH = m.G1
	aF = 0
	if base.B2i32(cH == aF)|base.B2i32(w == aF) != 0 {
		goto aQ
	}
aR:
	cJ = m.G1
	if cJ != 0 {
		goto aS
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = cK
aT:
	t = aG
	goto az
aQ:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		P = H
		Q = I
		R = 0
		goto c
	}
	goto aR
aS:
	aG = H
	goto aT
aA:
	J = I
	goto aB
aC:
	aH = cL
	goto aD
aE:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(w == 1) != 0 {
		goto aU
	}
aV:
	cP = m.G1
	if cP == 0 {
		goto aW
	}
	goto aF
aU:
	m.StepsLeft = b - 1
	Fn5958(m, c, 2906, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cO = m.G1
	if cO == aI {
		P = t
		Q = J
		R = aI
		goto c
	}
	goto aV
aW:
	S = c
	goto b
aG:
	if t&32768 != 0 {
		aJ = c + 16
		m.StepsLeft = b - 1
		Fn9392(m, aJ)
		a = m.M
		b = m.StepsLeft
		cR = *(*int32)(unsafe.Add(a, uint32(c)))
		K = aJ
		L = base.B2i32(cR&-33521664 != 32768)
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t & 16809983
	S = c
	goto b
aI:
	aK = cS
	goto aJ
aK:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(w == 2) != 0 {
		goto aX
	}
aY:
	goto aL
aX:
	m.StepsLeft = b - 1
	Fn9435(m, K)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		P = K
		Q = L
		R = 2
		goto c
	}
	goto aY
aM:
	S = c
	goto b
aN:
	m.StepsLeft = b - 1
	Fn5194(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		P = N
		Q = O
		R = 3
		goto c
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	U = 1
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X<<(uint(U)%32) | U
	aM = W<<(uint(U)%32) | U
	*(*int32)(unsafe.Add(a, uint32(n))) = aM
	af = aM
	goto F
G:
	m.StepsLeft = b - 1
	db = Fn3980(m, 3, n)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		o = af
		p = h
		q = y
		r = i
		s = 5
		goto a
	}
	ag = db
	goto H
I:
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = de
	goto J
K:
	m.StepsLeft = b - 1
	dg = Fn6004(m, ah, V, ag)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		o = ah
		p = ag
		q = y
		r = i
		s = 6
		goto a
	}
	goto L
M:
	m.G0 = n + 16
	goto N
}
func Fn2123(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, c, d, X int32
	var n, o, p, aU, aV, aW, aX, aY, aZ, a0, h, a1, i, a2, a3, Y int32
	var Z, J, Q, e, a4, q, aa, R, S, T, a5, ab, a6, a7, r, s int32
	var a8, ac, ad, K, ae, af, ag, U, j, a9, ah, ba, bb, bc, bd, be int32
	var bf, bg, ai, bh, bi, bj, bk, bl, bm, bn, aj, bo, bp, L, bq, ak int32
	var br, bs, V, bt, bu, bv, bw, bx, by, al, bz, bA, bB, bC, bD, am int32
	var an, bE, t, bF, bG, N, bH, ao, ap, u, v, aq, O, bI, bJ, bK int32
	var ar, w, as, at, bL, bM, bN, bO, au, P, av, aw, ax, ay, az, aA int32
	var aB, aC, bP, k, x, y, z, A, B, bQ, bR, bS, aD, aE, aF, aG int32
	var aH, aI, bT, bU, W, bV, bW, bX, C, D, E, F, G, H, I, bY int32
	var bZ, b0, b1, b2, b3, l, b4, b5, b6 int32
	_ = bM
	f = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	c = l0
	d = f
	X = f
	n = f
	o = f
	p = f
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	h = f
g:
	a1 = m.G1
	if a1 != 0 {
		goto h
	}
	i = base.B2i32(c == 0)
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	J = i
	Q = n
	e = o
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	S = Q
	T = p
m:
	a5 = m.G1
	ab = 0
	if base.B2i32(a5 == ab)|base.B2i32(h == ab) != 0 {
		goto n
	}
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	r = S
	s = T
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	U = c
	j = J
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	t = d
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	N = U
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	ao = N
	ap = r
y:
	u = ao
	v = ap
	aq = e
	O = s
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto A
	}
	bK = *(*int32)(unsafe.Add(a, uint32(j)+372))
	ar = *(*int32)(unsafe.Add(a, uint32(bK+u)))
	w = ar
	as = base.B2i32(ar == 2)
B:
	if as != 0 {
		goto C
	}
	at = 1
D:
	if at != 0 {
		goto E
	}
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
	aw = u
	ax = v
	ay = O
H:
	az = aw
	aA = ax
	aB = w
	aC = ay
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	k = az
	x = t
	y = j
	z = aA
	A = aB
	B = aC
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
L:
	bS = m.G1
	if bS == 0 {
		goto M
	}
	aD = k
	aE = x
	aF = y
	aG = z
	aH = A
	aI = B
N:
	bT = m.G1
	if bT == 0 {
		goto O
	}
	W = aD
P:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
R:
	bX = m.G1
	if bX == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = aO
	d = aT
	X = aP
	n = aQ
	o = aR
	p = aS
	goto e
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = I
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 24
	m.StepsLeft = b
	return 0
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	h = a0
	goto g
h:
	i = X
	goto i
j:
	if i != 0 {
		k = c
		x = d
		y = i
		z = n
		A = o
		B = p
		goto b
	}
	if c&3 != 0 {
		k = c
		x = d
		y = i
		z = n
		A = o
		B = p
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&31 != 12 {
		k = c
		x = d
		y = i
		z = n
		A = o
		B = p
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	J = Z
	Q = Z
	e = Y
	goto k
l:
	q = Q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = base.B2i32(q == 27706260)
	if q == 27706260 {
		r = q
		s = aa
		goto q
	}
	R = *(*int32)(unsafe.Add(a, uint32(q)+52))
	if R != 0 {
		q = R
		goto T
	}
	S = R
	T = aa
	goto m
n:
	m.StepsLeft = b - 1
	Fn5090(m, J, 27706260)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		C = c
		D = d
		E = J
		F = S
		G = e
		H = T
		I = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	ad = e & 1
	if ad == 0 {
		goto U
	}
	af = ad
	ag = ac
V:
	U = af
	j = ag
	goto s
U:
	K = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(K == 0)
	if K == 0 {
		aD = ae
		aE = d
		aF = K
		aG = r
		aH = e
		aI = s
		goto N
	}
	af = ae
	ag = K
	goto V
t:
	ah = 0
	ba = m.G1
	if ba == 2 {
		goto W
	}
	ai = ah
X:
	bh = m.G1
	if bh == 2 {
		goto Y
	}
	aj = ah
Z:
	bo = m.G1
	if bo == 0 {
		goto aa
	}
	L = ai
ab:
	bq = m.G1
	ak = 0
	if base.B2i32(bq == ak)|base.B2i32(aj == ak) != 0 {
		goto ac
	}
	V = L
ad:
	bt = m.G1
	if bt == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = 1
	bE = m.G1
	if bE == an {
		C = U
		D = d
		E = j
		F = r
		G = e
		H = s
		I = an
		goto a
	}
	t = am
	goto u
W:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ai = bg
	goto X
af:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	al = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + al
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + al
	am = 0
	goto c
Y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aj = bn
	goto Z
aa:
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	L = bp
	goto ab
ac:
	m.StepsLeft = b - 1
	br = Fn5616(m, L, 8, 40)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto af
	}
	V = br
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(V+12))) = 2
	am = V
	goto c
v:
	bG = *(*int32)(unsafe.Add(a, uint32(j)+372))
	N = base.B2i32(bG == 0)
	goto w
x:
	if N != 0 {
		az = N
		aA = r
		aB = e
		aC = s
		goto I
	}
	ao = 4
	ap = -255
	goto y
A:
	w = aq
	as = O
	goto B
C:
	at = bI
	goto D
E:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(h == 2) != 0 {
		goto ag
	}
ah:
	goto F
ag:
	m.StepsLeft = b - 1
	bM = Fn6004(m, t, v, w)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		C = u
		D = t
		E = j
		F = v
		G = w
		H = O
		I = 2
		goto a
	}
	goto ah
G:
	au = u + 4
	P = v + 2
	av = base.B2i32(P != 257)
	if P != 257 {
		u = au
		v = P
		aq = w
		O = av
		goto z
	}
	aw = au
	ax = P
	ay = av
	goto H
J:
	m.StepsLeft = b
	return t
K:
	m.StepsLeft = b - 1
	Fn5091(m, k, 25217687)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		C = k
		D = x
		E = y
		F = z
		G = A
		H = B
		I = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	W = bU
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5050(m, W, 25186637, 0)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		C = W
		D = aE
		E = aF
		F = aG
		G = aH
		H = aI
		I = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, af, ag, ah, ai, aj, q, ak, al, am, an, ao, c, r, R, S int32
	var s, ap, aq, ar, as, at, au, av, f, aw, ax, T, h, t, ay, az int32
	var U, V, E, e, g, aA, y, F, G, aB, W, aC, aD, z, aE, X int32
	var H, Y, d, aF, aG, Z, aH, A, aI, aJ, aa, ab, aK, i, u, v int32
	var w, aL, aM, aN, ac, I, J, K, aO, aP, B, aQ, aR, aS, C, D int32
	var L, N, aT, aU, aV, ad, O, ae, P, aW, aX, Q, aY, aZ, a0, j int32
	var k, l, n, o, a1, a2, a3, a4, a5, a6, x, a7, a8, a9 int32
	p = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	c = l0
	r = p
	R = p
	S = p
	s = p
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	f = p
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	h = R
	t = S
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	E = r
	e = h
	g = s
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	G = E
l:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(f == W) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	z = G
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	d = c
r:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	A = z
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	i = d
	u = A
	v = e
	w = g
b:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	aN = m.G1
	if aN == 0 {
		goto x
	}
	ac = i
	I = u
	J = v
	K = w
y:
	aO = m.G1
	if aO == 0 {
		goto z
	}
	B = ac
A:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
C:
	aS = m.G1
	if aS == 0 {
		goto D
	}
	C = B
	D = I
	L = J
	N = K
E:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	ad = C
	O = D
	ae = L
	P = N
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	Q = ad
K:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(q)+8))
	am = *(*int32)(unsafe.Add(a, uint32(q)+12))
	an = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ak
	r = ao
	R = al
	S = am
	s = an
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = o
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	f = av
	goto f
g:
	ax = m.G0
	T = ax - 16
	m.G0 = T
	h = base.B2i32(c == 0)
	t = T
	goto h
i:
	if h != 0 {
		i = c
		u = r
		v = h
		w = s
		goto b
	}
	if c&3 != 0 {
		i = c
		u = r
		v = h
		w = s
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		i = c
		u = r
		v = h
		w = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = U & -2
	E = V
	e = V
	g = U
	goto j
k:
	y = E
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27706260 {
		z = y
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if F != 0 {
		y = F
		goto O
	}
	G = F
	goto l
m:
	m.StepsLeft = b - 1
	Fn5090(m, e, 27706260)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = c
		k = G
		l = e
		n = g
		o = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = c + 20
	if g&1 == 0 {
		goto P
	}
	Y = X
Q:
	d = Y
	goto r
P:
	H = *(*int32)(unsafe.Add(a, uint32(X)))
	if H == 0 {
		ac = H
		I = z
		J = e
		K = g
		goto y
	}
	Y = H
	goto Q
s:
	m.StepsLeft = b - 1
	aG = Fn2095(m, d, 0)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aH = m.G1
	if aH == Z {
		j = d
		k = z
		l = e
		n = g
		o = Z
		goto a
	}
	A = aG
	goto t
u:
	if A < 0 {
		C = d
		D = A
		L = e
		N = g
		goto E
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != ab {
		ad = d
		O = aa
		ae = e
		P = ab
		goto I
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+356))
	m.G0 = t + 16
	m.StepsLeft = b
	return aK
v:
	m.StepsLeft = b - 1
	Fn5091(m, i, 25217687)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		j = i
		k = u
		l = v
		n = w
		o = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aP = *(*int32)(unsafe.Add(a, _consts[12]))
	B = aP
	goto A
B:
	m.StepsLeft = b - 1
	Fn5050(m, B, 25186637, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = B
		k = I
		l = J
		n = K
		o = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.StepsLeft = b - 1
	Fn2126(m, C, D)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = C
		k = D
		l = L
		n = N
		o = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(t))) = O - P
	aX = *(*int32)(unsafe.Add(a, _consts[14]))
	Q = aX
	goto K
L:
	m.StepsLeft = b - 1
	Fn5050(m, Q, 25187018, t)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = Q
		k = O
		l = ae
		n = P
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2196(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aM, aN, aO, aP, aQ, h, aR, aS, aT, aU, aV, aW, c, af, q int32
	var y, ag, r, aX, aY, aZ, a0, a1, a2, a3, e, a4, ah, ai, N, f int32
	var a5, aj, z, a6, a7, a8, a9, ba, s, bb, bc, bd, be, bf, A, O int32
	var ak, al, am, bg, bh, bi, bj, bk, bl, bm, an, bn, ao, ap, P, bo int32
	var aq, Q, i, ar, bp, bq, t, br, bs, B, bt, as, bu, bv, at, au int32
	var bw, bx, by, bz, bA, bB, bC, bD, u, bE, bF, bG, bH, bI, bJ, C int32
	var bK, bL, av, bM, aw, bN, ax, ay, bO, bP, bQ, R, D, S, bR, az int32
	var T, aA, v, aB, bS, bT, E, d, w, bU, bV, bW, F, bX, U, G int32
	var aC, bY, H, I, V, bZ, b0, b1, aD, W, X, J, b2, aE, aF, Y int32
	var b3, b4, b5, x, aG, aH, aI, aJ, Z, aa, b6, b7, K, L, b8, b9 int32
	var ca, ab, cb, aK, ac, cc, ad, ae, aL, cd, ce, cf, cg, ch, j, k int32
	var l, n, o, ci, cj, ck, cl, cm, cn, p, co, cp, cq int32
	_ = ce
	g = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	c = l0
	af = g
	q = g
	y = g
	ag = g
	r = g
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	e = g
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	N = af
	f = ag
k:
	a5 = m.G1
	aj = 0
	if base.B2i32(a5 == aj)|base.B2i32(e == aj) != 0 {
		goto l
	}
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	C = N
o:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	aw = C
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	D = aw
	S = y
s:
	bR = m.G1
	if bR == 0 {
		goto t
	}
	az = D
u:
	T = az
	aA = q
	v = S
	aB = r
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS == 0 {
		goto w
	}
	E = T
	d = aA
	w = aB
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	F = E
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	H = F
	I = v
	V = w
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	aD = H
D:
	W = aD
	X = I
	J = V
c:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	aG = W
	aH = X
F:
	aI = aG
	aJ = d
	Z = aH
	aa = J
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	K = aI
	L = aJ
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	ab = K
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	ad = ab
	ae = L
	aL = Z
M:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
b:
	cg = m.G1
	if cg == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aR
	af = aW
	q = aS
	y = aT
	ag = aU
	r = aV
	goto g
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = o
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = n
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	m.StepsLeft = b
	return
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	e = a3
	goto i
j:
	ah = m.G0
	ai = ah - 16
	m.G0 = ai
	N = ah
	f = ai
	goto k
l:
	z = 0
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	A = c
	O = 1
	ak = z
	al = z
	am = z
R:
	bg = m.G1
	if bg == 2 {
		goto S
	}
	an = z
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	ap = al
	P = am
V:
	bo = m.G1
	if P != 0 {
		goto W
	}
	aq = 1
X:
	if aq != 0 {
		goto Y
	}
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
d:
	bH = m.G1
	if bH == 1 {
		j = N
		k = q
		l = y
		n = r
		o = 0
		goto a
	}
	goto m
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 20
	ba = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	bc = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(s)+16))
	A = bb
	O = bc
	ak = bf
	al = bd
	am = be
	goto R
ab:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = B
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	goto d
S:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	an = bm
	goto T
U:
	ao = *(*int32)(unsafe.Add(a, uint32(A)+60))
	ap = ao
	P = base.B2i32(ao == 0)
	goto V
W:
	aq = bo
	goto X
Y:
	Q = ak
	i = ap
	ar = P
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = m.G1
	if bp == 0 {
		goto ad
	}
	t = ar
ae:
	br = m.G1
	if br == 0 {
		goto af
	}
	B = Q
ag:
	bt = m.G1
	as = 0
	if base.B2i32(bt == as)|base.B2i32(an == as) != 0 {
		goto ah
	}
	at = B
ai:
	au = at
aj:
	bw = m.G1
	if bw == 0 {
		goto ak
	}
al:
	goto Z
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = bq
	goto ae
af:
	if O != 0 {
		au = Q
		goto aj
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	B = bs
	goto ag
ah:
	m.StepsLeft = b - 1
	bu = Fn2384(m, B)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto ab
	}
	at = bu
	goto ai
ak:
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if t != 0 {
		Q = au
		i = t
		ar = t
		goto ac
	}
	goto al
aa:
	*(*int32)(unsafe.Add(a, uint32(A)+60)) = 0
	goto d
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	C = bJ
	goto o
p:
	m.StepsLeft = b - 1
	bL = Fn2538(m, C)
	a = m.M
	b = m.StepsLeft
	av = 1
	bM = m.G1
	if bM == av {
		j = C
		k = q
		l = y
		n = r
		o = av
		goto a
	}
	aw = bL
	goto q
r:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = 0
	bO = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bO <= ay {
		R = ay
		goto am
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+0)))
	R = bQ
am:
	D = base.B2i32(R == 0)
	S = R
	goto s
t:
	if D != 0 {
		aI = D
		aJ = q
		Z = S
		aa = r
		goto G
	}
	az = 1
	goto u
w:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	E = bT
	d = T
	w = f + 12
	goto x
y:
	m.StepsLeft = b - 1
	bV = Fn2584(m, E, v, 7, w)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		j = E
		k = d
		l = v
		n = w
		o = 2
		goto a
	}
	F = bV
	goto z
A:
	if F != 0 {
		W = F
		X = v
		J = w
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(U)))
	aC = base.B2i32(G == 0)
	if G == 0 {
		W = G
		X = U
		J = aC
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = bY
	I = U
	V = aC
	goto B
C:
	m.StepsLeft = b - 1
	b0 = m.T0[H].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = H
		k = d
		l = I
		n = V
		o = 3
		goto a
	}
	aD = b0
	goto D
E:
	aE = d + 1
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = 0
	if d < Y {
		x = Y
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aF)+20))
	if b3 <= d {
		x = Y
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+d<<4)))
	x = b5
e:
	if x != 0 {
		T = aE
		aA = d
		v = x
		aB = J
		goto v
	}
	aG = aE
	aH = x
	goto F
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = b7
	L = f + 12
	goto I
J:
	m.StepsLeft = b - 1
	b9 = Fn2584(m, K, 0, 28, L)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = K
		k = L
		l = Z
		n = aa
		o = 4
		goto a
	}
	ab = b9
	goto K
L:
	if ab != 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(aK)))
	if ac == 0 {
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = cc
	ae = aK
	aL = ac
	goto M
N:
	m.StepsLeft = b - 1
	ce = m.T0[ad].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = ad
		k = ae
		l = aL
		n = aa
		o = 5
		goto a
	}
	goto b
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ch | 2
	m.G0 = f + 16
	goto P
}
func Fn2239(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a1, a2, a3, a4, a5, O, a6, a7, a8, c, r, aj, a9, ba, bb int32
	var bc, bd, be, bf, d, bg, l, bh, bi, ak, al, am, e, f, bj, P int32
	var an, bk, ao, bl, bm, bn, ap, bo, x, bp, bq, Q, y, br, z, bs int32
	var bt, bu, bv, bw, A, bx, by, bz, bA, s, B, R, aq, bB, bC, bD int32
	var bE, bF, bG, bH, ar, bI, bJ, as, n, at, bK, C, bL, au, o, S int32
	var bM, av, bN, bO, bP, bQ, T, aw, bR, ax, ay, az, U, bS, bT, bU int32
	var bV, bW, bX, bY, D, bZ, b0, b1, aA, aB, b2, p, b3, aC, aD, b4 int32
	var V, b5, b6, b7, b8, b9, W, ca, cb, cc, t, aE, aF, cd, ce, cf int32
	var cg, ch, ci, cj, aG, ck, aH, cl, E, F, cm, aI, X, cn, co, k int32
	var cp, Y, aJ, cq, aK, aL, cr, cs, ct, cu, cv, cw, Z, cx, cy, cz int32
	var aM, cA, aa, cB, q, u, v, cC, cD, cE, ab, G, H, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, I, cN, cO, cP, cQ, cR, cS, cT, ac, cU, aN int32
	var cV, cW, J, cX, cY, aO, cZ, aP, c0, aQ, aR, c1, c2, c3, c4, c5 int32
	var aS, c6, c7, c8, c9, da, aT, db, K, dc, dd, de, ad, ae, af, df int32
	var dg, dh, di, dj, dk, dl, dm, L, dn, do, dp, dq, dr, ds, dt, ag int32
	var du, aU, dv, dw, N, dx, dy, aV, dz, aW, dA, aX, aY, dB, dC, dD int32
	var dE, dF, aZ, dG, dH, dI, dJ, dK, a0, dL, ah, dM, dN, dO, g, h int32
	var i, j, dP, dQ, dR, dS, dT, dU, ai, dV, dW, dX int32
	w = 0
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	c = l0
	r = w
	aj = w
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	d = w
m:
	bg = m.G1
	if bg != 0 {
		goto n
	}
	l = base.B2i32(c == 0)
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	am = w
	e = r
	f = l
q:
	bj = m.G1
	if bj == 0 {
		goto r
	}
s:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(d == ao) != 0 {
		goto t
	}
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	y = c
y:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	p = y
A:
	b3 = m.G1
	aC = 0
	if base.B2i32(b3 == aC)&base.B2i32(aC <= p+1073741824) != 0 {
		goto B
	}
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	aa = p
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	q = aa
	u = e
	v = f
b:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	ab = q
	G = u
	H = v
I:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	K = ab
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	ad = K
	ae = G
	af = H
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
	ah = ad
Q:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(O)))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c = a6
	r = a8
	aj = a7
	goto k
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = j
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = g
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = h
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 12
	m.StepsLeft = b
	return 0
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	d = bf
	goto m
n:
	l = aj
	goto o
p:
	if l != 0 {
		q = c
		u = r
		v = l
		goto b
	}
	if c&3 != 0 {
		q = c
		u = r
		v = l
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi&31 != 12 {
		q = c
		u = r
		v = l
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	al = ak & -2
	am = al
	e = ak
	f = al
	goto q
r:
	P = am
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27706520 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if an != 0 {
		P = an
		goto U
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn5090(m, f, 27706520)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		g = c
		h = e
		i = f
		j = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ap = c + 20
	if e&1 == 0 {
		goto V
	}
	x = ap
W:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+52)))
	if bq&2 != 0 {
		ab = x
		G = e
		H = f
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q == 0 {
		ad = Q
		ae = e
		af = f
		goto O
	}
	y = Q
	goto y
V:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	x = bo
	goto W
z:
	z = 0
	bs = m.G1
	if bs == 2 {
		goto X
	}
	s = y
	B = 99
	R = z
	aq = z
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	ar = z
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	n = aq
	at = z
ac:
	bK = m.G1
	if bK == 0 {
		goto ad
	}
	o = B
	S = R
ae:
	bM = m.G1
	av = 0
	if base.B2i32(bM == av)|base.B2i32(ar == av) != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO == 0 {
		goto ah
	}
	T = o
	aw = S
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	az = T
ak:
	U = az
c:
	bS = m.G1
	if bS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	b2 = m.G1
	if b2 == aB {
		g = y
		h = e
		i = f
		j = aB
		goto a
	}
	p = aA
	goto A
X:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	by = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+12))
	s = bx
	B = by
	R = bz
	aq = bA
	goto Y
am:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = s
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	aA = 0
	goto d
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ar = bH
	goto aa
ab:
	bJ = m.G0
	as = bJ - 16
	m.G0 = as
	n = as
	at = base.B2i32(B != 99)
	goto ac
ad:
	if at != 0 {
		T = B
		aw = R
		goto ai
	}
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	bL = *(*int32)(unsafe.Add(a, uint32(C)+376))
	*(*int32)(unsafe.Add(a, uint32(C)+380)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	au = n + 12
	*(*int32)(unsafe.Add(a, uint32(C)+552)) = au
	o = C
	S = au
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2254(m, s)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto am
	}
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+552)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(o)+384))
	*(*int32)(unsafe.Add(a, uint32(o)+380)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	U = bQ
	goto c
aj:
	ax = T<<2 + s + 164
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if aw == 0 {
		U = ay
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	az = ay
	goto ak
al:
	m.G0 = n + 16
	aA = U
	goto d
B:
	aD = 1
	m.StepsLeft = b
	return p<<(uint(aD)%32) | aD
C:
	V = 0
	b5 = m.G1
	if b5 == 2 {
		goto an
	}
	t = p
	aE = V
	aF = V
ao:
	cd = m.G1
	if cd == 2 {
		goto ap
	}
	aG = V
aq:
	ck = m.G1
	if ck == 0 {
		goto ar
	}
	E = aE
	F = aF
as:
	cm = m.G1
	aI = 0
	if base.B2i32(cm == aI)|base.B2i32(aG == aI) != 0 {
		goto at
	}
	k = E
au:
	cp = m.G1
	if cp == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		g = p
		h = e
		i = f
		j = 2
		goto a
	}
	aa = aM
	goto D
an:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	cb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	t = ca
	aE = cb
	aF = cc
	goto ao
aw:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = F
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 12
	aM = 0
	goto e
ap:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aG = cj
	goto aq
ar:
	aH = t >> 31
	cl = *(*int32)(unsafe.Add(a, _consts[11]))
	E = cl
	F = aH ^ t - aH
	goto as
at:
	X = 1
	m.StepsLeft = b - 1
	cn = Fn4188(m, E, X, X)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == X {
		goto aw
	}
	k = cn
	goto au
av:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if Y&16384 != 0 {
		goto ax
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = F
	aK = Y
	aL = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aL
	if t < 0 {
		goto az
	}
aA:
	aM = k
	goto e
ax:
	aJ = Y&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	aK = aJ
	aL = F
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(k))) = aK & -8193
	goto aA
E:
	m.StepsLeft = b
	return aa
F:
	m.StepsLeft = b - 1
	Fn5091(m, q, 25181723)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = q
		h = u
		i = v
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	I = 25228972
aC:
	cN = m.G1
	if cN == 2 {
		goto aD
	}
	ac = 0
aE:
	cU = m.G1
	aN = 0
	if base.B2i32(cU == aN)|base.B2i32(ac == aN) != 0 {
		goto aF
	}
	J = I
aG:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ac == 1) != 0 {
		goto aH
	}
	aP = J
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		g = ab
		h = G
		i = H
		j = 4
		goto a
	}
	K = aT
	goto K
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	I = cM
	goto aC
g:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aR
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aS
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aQ
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aS
	aT = 0
	goto f
aD:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	ac = cT
	goto aE
aF:
	m.StepsLeft = b - 1
	cV = Fn9513(m, I)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aQ = I
		aR = 0
		goto g
	}
	J = cV
	goto aG
aH:
	m.StepsLeft = b - 1
	cY = Fn10580(m, J)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cZ = m.G1
	if cZ == aO {
		aQ = J
		aR = aO
		goto g
	}
	aP = cY
	goto aI
aJ:
	aT = aP
	goto f
L:
	m.StepsLeft = b - 1
	Fn5050(m, K, 25263551, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = K
		h = G
		i = H
		j = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	L = 25228972
aL:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	ag = 0
aN:
	du = m.G1
	aU = 0
	if base.B2i32(du == aU)|base.B2i32(ag == aU) != 0 {
		goto aO
	}
	N = L
aP:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(ag == 1) != 0 {
		goto aQ
	}
	aW = N
aR:
	dA = m.G1
	if dA == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dL = m.G1
	if dL == 1 {
		g = ad
		h = ae
		i = af
		j = 6
		goto a
	}
	ah = a0
	goto Q
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	L = dm
	goto aL
i:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = aY
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aZ
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aX
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + aZ
	a0 = 0
	goto h
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	ag = dt
	goto aN
aO:
	m.StepsLeft = b - 1
	dv = Fn9513(m, L)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		aX = L
		aY = 0
		goto i
	}
	N = dv
	goto aP
aQ:
	m.StepsLeft = b - 1
	dy = Fn10580(m, N)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dz = m.G1
	if dz == aV {
		aX = N
		aY = aV
		goto i
	}
	aW = dy
	goto aR
aS:
	a0 = aW
	goto h
R:
	m.StepsLeft = b - 1
	Fn5050(m, ah, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		g = ah
		h = ae
		i = af
		j = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, k, l, n, o, p, q, r, s, t, u, e, v, f, w, x int32
	var y, z, g, h, i, A, b, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, c, j int64
	switch l1 {
	case 0, 11:
		l = 1
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(l)
		return
	case 1:
		C = int64(*(*int8)(unsafe.Add(a, uint32(l0))))
		n = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(n)
		*(*int64)(unsafe.Add(a, uint32(l2))) = C
		return
	case 2:
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		p = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		q = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(q)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(o | p<<8)
		return
	case 3:
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		t = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		u = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(u)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(r | (s<<8 | t<<16))
		return
	case 4:
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		v = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(v)
		f = 16711935
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_s(base.I32_rotr(e, int32(24))&f | base.I32_rotr(e&f, int32(8)))
		return
	case 5:
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		x = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
		D = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		E = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		F = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		G = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		y = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(y)
		*(*int64)(unsafe.Add(a, uint32(l2))) = D | (F<<16 | G<<24 | E<<8) | base.I64_extend_i32_u(w|x<<8)<<32
		return
	case 6:
		H = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
		I = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
		J = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		K = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		L = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		N = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		O = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		P = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
		z = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(z)
		*(*int64)(unsafe.Add(a, uint32(l2))) = H + (O<<48 | P<<56 | N<<40 | L<<32 | K<<24 | J<<16 | I<<8)
		return
	case 7:
		Q = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
		R = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		S = int64(*(*uint8)(unsafe.Add(a, uint32(l0))))
		T = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		U = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		V = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
		W = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		X = int64(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
		c = Q + (R<<48 | S<<56 | T<<40 | U<<32 | V<<24 | W<<16 | X<<8)
		*(*int64)(unsafe.Add(a, uint32(l2))) = c
		g = 8
		if c&4503599627370495 != 0 {
			h = 1
		} else {
			h = g
		}
		j = 9218868437227405312
		if c&j != j {
			i = g
		} else {
			i = h
		}
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(i)
		return
	case 8, 9:
		A = 4
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(A)
		*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(l1 - 8)
		return
	case 10:
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = d
		k = 1025
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(k)
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
		return
	default:
		*(*int32)(unsafe.Add(a, uint32(l2)+8)) = l0
		b = 1
		*(*int32)(unsafe.Add(a, uint32(l2)+12)) = int32(uint32(l1-12) >> (uint(b) % 32))
		B = int32(*(*uint16)(unsafe.Add(a, uint32(l1&b<<(uint(b)%32))+uint32(_consts[15]))))
		*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(B)
		return
	}
}
func Fn2601(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, k, ac, ad, ae, af, c, C, D, E, ag int32
	var ah, ai, aj, ak, al, am, f, an, ao, F, G, l, g, d, ap, aq int32
	var h, ar, H, as, at, v, au, n, av, I, o, J, K, L, N, aw int32
	var ax, ay, w, x, y, az, O, aA, P, Q, aB, R, S, aC, T, z int32
	var i, aD, aE, p, aF, aG, q, aH, aI, aJ, A, aK, aL, aM, aN, aO int32
	var U, V, W, aP, aQ, B, aR, aS, aT, r, s, t, aU, aV, aW, aX int32
	var aY, aZ, u, a0, a1, a2 int32
	var e int64
	_, _ = aL, aN
	j = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	C = j
	D = j
	E = j
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	f = j
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	l = C
	g = D
	d = E
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	h = l
j:
	ar = m.G1
	H = 0
	if base.B2i32(ar == H)|base.B2i32(f == H) != 0 {
		goto k
	}
	v = g
l:
	au = m.G1
	if au != 0 {
		goto m
	}
	n = base.B2i32(v == 0)
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	x = h
	y = n
p:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	P = x
	Q = y
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
u:
	R = P
	S = Q
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	z = R
	i = S
x:
	aD = m.G1
	if aD == 0 {
		goto y
	}
	p = z
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	q = p
B:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	A = q
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	V = A
F:
	W = V
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	B = W
I:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
b:
	aT = m.G1
	if aT == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+12))
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = ac
	C = af
	D = ad
	E = ae
	goto d
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = b
	return
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	f = am
	goto f
g:
	ao = m.G0
	F = ao - 32
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = base.B2i32(G < 0)
	g = G
	d = F
	goto h
i:
	if l != 0 {
		R = l
		S = g
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[18]))
	h = aq
	goto j
k:
	m.StepsLeft = b - 1
	as = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		r = h
		s = g
		t = 0
		goto a
	}
	v = as
	goto l
m:
	n = v
	goto n
o:
	if n != 0 {
		P = h
		Q = n
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	o = *(*int32)(unsafe.Add(a, _consts[19]))
	J = *(*int32)(unsafe.Add(a, _consts[20]))
	if J == 0 {
		goto M
	}
	L = J
N:
	if uint32(o) <= 76 {
		goto O
	}
	N = 0
P:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[21]))))
	ax = *(*int32)(unsafe.Add(a, uint32(L)+20))
	m.StepsLeft = b - 1
	ay = Fn12572(m, aw+28446160, ax)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ay
	if I != 0 {
		goto Q
	}
	w = 25404223
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25262325
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = 44229
	x = o
	y = w
	goto p
M:
	K = 28745668
	*(*int32)(unsafe.Add(a, _consts[20])) = K
	L = K
	goto N
O:
	N = o
	goto P
Q:
	w = I
	goto R
q:
	m.StepsLeft = b - 1
	Fn2250(m, 4106, 25208412, d)
	a = m.M
	b = m.StepsLeft
	O = 1
	aA = m.G1
	if aA == O {
		r = x
		s = y
		t = O
		goto a
	}
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	goto u
w:
	T = *(*int32)(unsafe.Add(a, uint32(c)+28))
	z = base.B2i32(T == 0)
	i = T
	goto x
y:
	if z != 0 {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[16]))
	p = base.B2i32(aE == 0)
	goto z
A:
	if p != 0 {
		W = p
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
	q = aG
	goto B
C:
	m.StepsLeft = b - 1
	aI = m.T0[q].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		r = q
		s = i
		t = 2
		goto a
	}
	A = aI
	goto D
E:
	aL = 28480744
	aM = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aM - A
	aN = 28480780
	aO = *(*int32)(unsafe.Add(a, _consts[24]))
	U = aO - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = U
	V = U
	goto F
H:
	aQ = *(*int32)(unsafe.Add(a, _consts[17]))
	B = aQ
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		r = B
		s = i
		t = 3
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = e
	m.G0 = d + 32
	goto L
}
func Fn2713(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, av, aw, ax, ay, az, d, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, e, E, F, G, H, I, J, K, L, N, O, aL, aM, aN int32
	var aO, aP, aQ, aR, t, aS, P, Q, aT, R, n, h, aU, aV, S, aW int32
	var T, U, V, W, X, Y, Z, u, v, w, x, g, aa, ab, i, o int32
	var aX, ac, aY, aZ, j, a0, k, p, l, a1, ad, a2, a3, q, a4, ae int32
	var r, af, ag, ah, ai, aj, a5, ak, al, am, a6, an, y, z, s, A int32
	var B, a7, a8, C, a9, ao, ba, D, bb, ap, aq, ar, as, at, au, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	c = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	e = l0
	E = c
	F = c
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	t = c
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	R = E
	n = F
	h = H
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	X = R
	Y = n
	Z = I
	u = J
	v = K
	w = L
	x = N
k:
	g = X
	aa = Y
	ab = G
	i = Z
	o = O
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = m.G1
	if aX == 0 {
		goto m
	}
	k = aa
	p = ab
	l = o
n:
	a1 = m.G1
	ad = 0
	if base.B2i32(a1 == ad)|base.B2i32(t == ad) != 0 {
		goto o
	}
	q = p
p:
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	ah = g
	ai = k
	aj = i
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	ak = ah
	al = ai
	am = aj
t:
	a6 = m.G1
	if a6 != 0 {
		goto u
	}
	an = 76366
v:
	y = ak
	z = al
	s = an
	A = am
	B = l
a:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	C = y
x:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(t == 1) != 0 {
		goto y
	}
z:
	D = C
b:
	bb = m.G1
	if bb == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 44
	az = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = aA
	E = aK
	F = aB
	G = aJ
	H = aC
	I = aD
	J = aE
	K = aF
	L = aG
	N = aH
	O = aI
	goto e
c:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = au
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = at
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 44
	m.StepsLeft = b
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	t = aR
	goto g
h:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	R = P
	n = aT
	h = Q
	goto i
j:
	if n == 0 {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+52))
	S = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if aW != 0 {
		goto C
	}
	T = -5
D:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e)+18)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+56))
	W = n << 1
	X = U + V
	Y = W
	Z = 0
	u = S
	v = S + T
	w = V
	x = U + W
	goto k
B:
	D = 0
	goto b
C:
	T = -4
	goto D
m:
	ac = 76360
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = aY | aZ<<8
	if uint32(j) < uint32(x) {
		y = g
		z = j
		s = ac
		A = i
		B = o
		goto a
	}
	if v < j {
		y = g
		z = j
		s = ac
		A = i
		B = o
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+76))
	k = j
	p = j + w
	l = a0
	goto n
o:
	m.StepsLeft = b - 1
	a2 = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, p)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		ap = g
		aq = k
		ar = p
		as = i
		at = l
		au = 0
		goto c
	}
	q = a2
	goto p
q:
	if u < k+q {
		ak = g
		al = k
		am = i
		goto t
	}
	ae = g + 2
	r = i + 1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	ag = base.B2i32(uint32(r) < uint32(af))
	if uint32(r) < uint32(af) {
		g = ae
		aa = ag
		ab = q
		i = r
		o = l
		goto l
	}
	ah = ae
	ai = ag
	aj = r
	goto r
s:
	D = 0
	goto b
u:
	an = q
	goto v
w:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25337541
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = 25227875
	C = 11
	goto x
y:
	m.StepsLeft = b - 1
	Fn2250(m, 11, 25303120, h)
	a = m.M
	b = m.StepsLeft
	ao = 1
	ba = m.G1
	if ba == ao {
		ap = C
		aq = z
		ar = s
		as = A
		at = B
		au = ao
		goto c
	}
	goto z
A:
	m.G0 = h + 16
	m.StepsLeft = b
	return D
}
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ar, as, at, au, av, c, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, aG, f, w, h, H, I, J, K, L, N, O, P, aH, aI, aJ int32
	var aK, aL, aM, aN, x, aO, Q, R, S, T, y, U, V, W, l, z int32
	var A, X, aP, Y, aQ, Z, aR, aa, ab, B, g, n, C, o, aS, aT int32
	var p, ac, aU, aV, aW, aX, aY, q, ad, D, k, r, aZ, ae, af, E int32
	var a0, ag, a1, a2, ah, a3, s, t, a4, ai, a5, i, F, a6, a7, a8 int32
	var aj, ak, al, a9, ba, bb, bc, bd, be, d, bf, bg, bh int32
	var bi, am, j, an, u, bj, ao, ap, v, G, aq int64
	e = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	f = l0
	w = l1
	h = l2
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
	am = 0
	O = e
	P = e
f:
	aH = m.G1
	if aH == 2 {
		goto g
	}
	x = e
h:
	aO = m.G1
	if aO == 0 {
		goto i
	}
	R = H
	S = K
	T = N
	y = O
j:
	U = R
	V = I
	W = J
	l = S
	z = L
	A = T
	j = am
	X = P
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = m.G1
	if aP == 0 {
		goto l
	}
	B = U
	g = V
	n = W
	C = A
	o = X
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	D = B
	k = n
	r = z
o:
	aZ = m.G1
	if aZ == 0 {
		goto p
	}
	E = r
	u = j
q:
	a0 = m.G1
	ag = 0
	if base.B2i32(a0 == ag)|base.B2i32(x == ag) != 0 {
		goto r
	}
	ah = k
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	ap = u
u:
	s = ah
	t = E
	v = ap
a:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
w:
	i = s
	F = t
	G = v
b:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 52
	av = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bi = *(*int64)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aw
	w = aG
	h = ax
	H = ay
	I = az
	J = aA
	K = aB
	L = aC
	N = aD
	am = bi
	O = aE
	P = aF
	goto f
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = al
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = o
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 52
	m.StepsLeft = b
	return 0
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	x = aN
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+432))
	if Q != 0 {
		R = Q
		S = 0
		T = -1
		y = h + 1
		goto j
	}
	m.StepsLeft = b
	return 0
l:
	Y = A + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+408))
	if !(aQ <= Y) {
		Z = 0
		aR = *(*int32)(unsafe.Add(a, uint32(f)+432))
		aa = *(*int32)(unsafe.Add(a, uint32(l+aR)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
		B = base.B2i32(ab == Z)
		g = aa
		n = Z
		C = Y
		o = ab
		goto m
	}
	m.StepsLeft = b
	return 0
n:
	if B != 0 {
		i = n
		F = z
		G = j
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = *(*int32)(unsafe.Add(a, uint32(aT)))
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	aU = base.B2i32(ac < 2)
	if ac < 2 {
		i = n
		F = aU
		G = j
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aV + 1
	switch w {
	case 0:
		goto A
	default:
	case 2:
		goto B
	}
	aY = *(*int32)(unsafe.Add(a, uint32(p)+84))
	q = aY
d:
	ad = 0
	D = q
	k = ad
	r = base.B2i32(q == ad)
	goto o
B:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+88))
	q = aX
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	aW = *(*int32)(unsafe.Add(a, uint32(p)+80))
	q = aW
	goto d
p:
	if r != 0 {
		s = k
		t = r
		v = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g)+20))
	af = base.B2i32(ae <= h)
	if ae <= h {
		s = k
		t = af
		v = j
		goto a
	}
	an = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = an & -268435457
	E = af
	u = an
	goto q
r:
	m.StepsLeft = b - 1
	a1 = m.T0[D].(func(*base.Module, int32, int32) int32)(m, o, h)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		aj = k
		ak = E
		aq = u
		al = 0
		goto c
	}
	ah = a1
	goto s
t:
	bj = *(*int64)(unsafe.Add(a, uint32(f)+32))
	ao = bj | u&268435456
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ao
	ap = ao
	goto u
v:
	m.StepsLeft = b - 1
	Fn2365(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a5 = m.G1
	if a5 == ai {
		aj = s
		ak = t
		aq = v
		al = ai
		goto c
	}
	goto w
x:
	a7 = base.B2i32(i == 0)
	if i == 0 {
		U = a7
		V = g
		W = i
		l = l + 4
		z = F
		A = C
		j = G
		X = o
		goto k
	}
	goto y
z:
	m.StepsLeft = b
	return i
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var W, b, d, e, g, f, G, H, s, t, u, v, I, J, l, w int32
	var K, x, L, k, h, N, O, n, o, P, p, y, z, A, Q, R int32
	var q, B, S, C, T, i, j, U, V, X, D, E, r, Y, Z, F int32
	W = m.G0
	b = W - 16
	m.G0 = b
	d = l0
	e = l1
	g = l3
	f = l4
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if e == 0 {
		goto g
	}
	H = 0
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(l2 == H)&base.B2i32(s == 92) == H {
		goto h
	}
	m.StepsLeft = c - 1
	O = Fn2938(m, d, e, b+12)
	a = m.M
	c = m.StepsLeft
	n = d + O
	o = e - O
c:
	if f != 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = base.B2i32(Z == 0)
d:
	m.G0 = b + 16
	m.StepsLeft = c
	return F
j:
	F = 1
	goto d
g:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	n = d
	o = G
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	if !(192 <= uint32(s)) {
		N = 1
		n = d + N
		o = e - N
		goto c
	}
	t = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(u) < 192 {
		k = u
		h = t
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[25]))))
	if e < 2 {
		k = v
		h = t
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if I&192 != 128 {
		k = v
		h = t
		goto a
	}
	J = 4
	if J <= e {
		goto k
	}
	l = e
l:
	w = I&63 | v<<6
	if e == 2 {
		k = w
		h = l
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if K&192 != 128 {
		goto m
	}
	x = K&63 | w<<6
	if e == 3 {
		k = x
		h = l
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if L&192 != 128 {
		goto n
	}
	k = L&63 | x<<6
	h = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	n = d + h
	o = e - h
	goto c
k:
	l = J
	goto l
m:
	k = w
	h = 2
	goto a
n:
	k = x
	h = 3
	goto a
o:
	if r != 0 {
		d = n
		e = o
		g = D
		f = E
		goto f
	}
	goto j
i:
	P = 0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if base.B2i32(l5 == P)&base.B2i32(p == 92) == P {
		goto p
	}
	m.StepsLeft = c - 1
	V = Fn2938(m, g, f, b+8)
	a = m.M
	c = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = g + V
	E = f - V
	r = X
e:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y == r {
		goto o
	}
	F = 0
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if !(192 <= uint32(p)) {
		U = 1
		D = g + U
		E = f - U
		r = p
		goto e
	}
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(z) < 192 {
		i = z
		j = y
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[25]))))
	if f < 2 {
		i = A
		j = y
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if Q&192 != 128 {
		i = A
		j = y
		goto b
	}
	R = 4
	if R <= f {
		goto q
	}
	q = f
r:
	B = Q&63 | A<<6
	if f == 2 {
		i = B
		j = q
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if S&192 != 128 {
		goto s
	}
	C = S&63 | B<<6
	if f == 3 {
		i = C
		j = q
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if T&192 != 128 {
		goto t
	}
	i = T&63 | C<<6
	j = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	D = g + j
	E = f - j
	r = i
	goto e
q:
	q = R
	goto r
s:
	i = B
	j = 2
	goto b
t:
	i = C
	j = 3
	goto b
}
func Fn3020(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aK, aL, aM, aN, aO, N, aP, aQ, j, O, aR, aS, aT, aU, aV int32
	var aW, aX, P, aY, aZ, Q, a0, R, d, a1, S, a2, k, T, x, l int32
	var f, y, c, e, U, V, a3, W, X, a4, Y, Z, a5, o, aa, z int32
	var A, ab, ac, ad, a6, a7, p, ae, q, af, B, C, ag, ah, ai, a8 int32
	var a9, r, aj, s, ak, D, E, al, am, an, ba, bb, t, ao, ap, bc int32
	var g, F, G, h, aq, ar, u, bd, as, at, H, I, au, av, v, i int32
	var aw, ax, be, bf, bg, bh, bi, bj, bk, bl, J, K, ay, az, L, aA int32
	var aB, bm, bn, aC, aD, aE, aF, aG, w, bo, aH, bp, aI, bq, br, bs int32
	var bt, bu, bv, bw, bx, aJ, by, bz, bA int32
	_ = bd
	n = 0
	aK = m.G1
	if aK == 2 {
		goto m
	}
	j = l0
	O = n
n:
	aR = m.G1
	if aR == 2 {
		goto o
	}
	P = n
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	R = n
	d = O
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
t:
	bp = m.G1
	aI = 0
	if base.B2i32(bp == aI)|base.B2i32(P == aI) != 0 {
		goto u
	}
a:
	br = m.G1
	if br == 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return
m:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(N)))
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	j = aP
	O = aQ
	goto n
x:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = j
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = d
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 8
	m.StepsLeft = b
	return
o:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	P = aX
	goto p
q:
	aZ = m.G0
	Q = aZ - 16
	m.G0 = Q
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+40))
	R = a0
	d = Q
	goto r
s:
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if S != 0 {
		goto y
	}
	k = 0
z:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if T == 0 {
		l = k
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if x <= k {
		l = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	l = x
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if y&4096 != 0 {
		goto A
	}
	if f == 0 {
		w = l
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 0 < g {
		goto B
	}
	aF = l
	aG = y
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aG
	w = aF
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = w + 1
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	aH = *(*int32)(unsafe.Add(a, uint32(bo)+140))
	if w < aH {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	goto t
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	k = a2
	goto z
A:
	c = d + 12
	if f != 0 {
		goto D
	}
E:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = bc
	goto c
D:
	e = f
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if U == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if V <= a3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if W == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if X <= a4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = X
e:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z <= a5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if o == 0 {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if aa <= 0 {
		goto g
	}
	z = o + 8
	A = aa
	ab = 0
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(z)))
	if ac == 0 {
		p = A
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ad <= a6 {
		p = A
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	p = a7
h:
	ae = ab + 1
	if ae < p {
		z = z + 16
		A = p
		ab = ae
		goto G
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if q == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	if af <= 0 {
		goto i
	}
	B = q + 8
	C = af
	ag = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah == 0 {
		r = C
		goto j
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai <= a8 {
		r = C
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	r = a9
j:
	aj = ag + 1
	if aj < r {
		B = B + 16
		C = r
		ag = aj
		goto H
	}
i:
	s = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if s == 0 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if ak <= 0 {
		goto k
	}
	D = s + 8
	E = ak
	al = 0
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(D)))
	if am == 0 {
		t = E
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= ba {
		t = E
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	t = bb
l:
	ao = al + 1
	if ao < t {
		D = D + 16
		E = t
		al = ao
		goto I
	}
k:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ap != 0 {
		e = ap
		goto F
	}
	goto E
B:
	F = f + 8
	G = g
	h = l
	aq = n
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if ar != 0 {
		goto K
	}
	H = G
	I = h
L:
	au = aq + 1
	if au < H {
		F = F + 16
		G = H
		h = I
		aq = au
		goto J
	}
	av = g & 3
	v = 0
	if 4 <= uint32(g) {
		goto M
	}
	ay = v
	az = v
N:
	L = f + az<<4 + 8
	aA = ay
	aB = av
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	aC = bn | aA
	aD = aB - 1
	if aD != 0 {
		L = L + 16
		aA = aC
		aB = aD
		goto O
	}
	aE = aC
P:
	aF = I
	aG = y | aE&4194824
	goto C
K:
	u = *(*int32)(unsafe.Add(a, uint32(ar)+24))
	bd = base.B2i32(h < u)
	if h < u {
		goto Q
	}
	as = G
R:
	if h < u {
		goto S
	}
	at = h
T:
	H = as
	I = at
	goto L
Q:
	as = g
	goto R
S:
	at = u
	goto T
M:
	i = f + 56
	aw = v
	ax = v
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(i-16)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(i-32)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i-48)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	J = bf | (bh | (bj | (bl | aw)))
	K = ax + 4
	if g&2147483644 != K {
		i = i - -64
		aw = J
		ax = K
		goto U
	}
	if av == 0 {
		aE = J
		goto P
	}
	ay = J
	az = K
	goto N
u:
	m.StepsLeft = b - 1
	Fn2325(m, j, 25360356, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto x
	}
	goto a
v:
	m.G0 = d + 16
	goto w
}
func Fn3200(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, O, P, Q, R, S, j, T, U, V, W, f, k, D, w, X int32
	var Y, Z, aa, ab, ac, ad, g, ae, af, h, ag, E, ah, ai, b, aj int32
	var x, ak, F, al, y, i, am, an, ao, G, d, ap, aq, ar, as, at int32
	var au, l, e, av, H, aw, I, ax, ay, az, aA, n, aB, aC, o, aD int32
	var aE, aF, z, aG, aH, aI, aJ, aK, J, K, L, A, aL, aM, B, aN int32
	var aO, aP, C, aQ, aR, aS, N, aT, p, q, r, s, t, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	_, _ = aH, aJ
	v = 0
	O = m.G1
	if O == 2 {
		goto c
	}
	f = l0
	k = l1
	D = v
	w = v
d:
	X = m.G1
	if X == 2 {
		goto e
	}
	g = v
f:
	ae = m.G1
	if ae == 0 {
		goto g
	}
	h = D
h:
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(g == E) != 0 {
		goto i
	}
	b = f
j:
	aj = m.G1
	if aj != 0 {
		goto k
	}
	x = base.B2i32(b == 0)
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
	y = x
	i = w
n:
	am = m.G1
	if am == 0 {
		goto o
	}
	l = y
	e = h
p:
	av = m.G1
	if l != 0 {
		goto q
	}
	H = 1
r:
	if H != 0 {
		goto s
	}
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	n = l
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	o = n
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	z = e
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	K = o
B:
	L = K
	A = z
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	B = L
E:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	aP = m.G1
	if aP == 0 {
		goto H
	}
	C = A
I:
	aQ = m.G1
	if aQ == 0 {
		goto J
	}
a:
	m.StepsLeft = c
	return
c:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = T
	k = W
	D = U
	w = V
	goto d
b:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = t
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	g = ad
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = af
	goto h
i:
	m.StepsLeft = c - 1
	ah = Fn3173(m, f, k)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		p = f
		q = k
		r = h
		s = w
		t = 0
		goto b
	}
	b = ah
	goto j
k:
	x = k
	goto l
m:
	if x != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F)+83)))
	y = F
	i = base.B2i32(al == 0)
	goto n
o:
	if i != 0 {
		C = h
		goto I
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)+552))
	if an != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	G = ao - 1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ap) <= uint32(b) {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aq) <= uint32(b) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = at
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
K:
	au = *(*int32)(unsafe.Add(a, uint32(d)+552))
	l = base.B2i32(au == 0)
	e = d
	goto p
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
q:
	H = av
	goto r
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
N:
	ay = m.G1
	if ay == 0 {
		goto O
	}
	goto t
M:
	m.StepsLeft = c - 1
	Fn2256(m, e, b)
	a = m.M
	c = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		p = b
		q = l
		r = e
		s = i
		t = I
		goto b
	}
	goto N
O:
	m.StepsLeft = c
	return
u:
	aA = *(*int32)(unsafe.Add(a, _consts[16]))
	n = base.B2i32(aA == 0)
	goto v
w:
	if n != 0 {
		L = n
		A = e
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, _consts[22]))
	o = aC
	goto x
y:
	m.StepsLeft = c - 1
	aE = m.T0[o].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		p = b
		q = o
		r = e
		s = i
		t = 2
		goto b
	}
	z = aE
	goto z
A:
	aH = 28480744
	aI = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = aI - z
	aJ = 28480780
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	J = aK - 1
	*(*int32)(unsafe.Add(a, _consts[24])) = J
	K = J
	goto B
D:
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	B = aM
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[B].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = b
		q = B
		r = A
		s = i
		t = 3
		goto b
	}
	goto G
H:
	m.StepsLeft = c
	return
J:
	aR = *(*int32)(unsafe.Add(a, uint32(C)+104))
	aS = *(*int32)(unsafe.Add(a, uint32(C)+108))
	N = aR + aS*20
	*(*int32)(unsafe.Add(a, uint32(N-4))) = b
	aT = 247
	*(*uint8)(unsafe.Add(a, uint32(N-19))) = uint8(aT)
	goto a
}
func Fn3365(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, W, X, Y, Z, aa, g, ab, ac, ad, ae, af, e, c, x, y int32
	var z, ag, ah, ai, aj, ak, al, am, p, an, ao, A, q, ap, aq, ar int32
	var k, r, B, C, d, D, as, at, au, E, s, av, aw, F, G, l int32
	var H, I, ax, ay, az, J, K, h, n, o, L, aA, aB, aC, i, aD int32
	var N, aE, aF, O, aG, aH, P, Q, t, u, aI, aJ, aK, aL, v, w int32
	var aM, R, aN, S, T, U, V, aO, aP, aQ, aR, aS, aT, j, aU, aV int32
	var aW int32
	var aX, aY int64
	f = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	e = l0
	c = l1
	x = f
	y = f
	z = f
g:
	ag = m.G1
	if ag == 2 {
		goto h
	}
	p = f
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	h = x
	n = y
	o = z
	L = f
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	i = o
m:
	aD = m.G1
	N = 0
	if base.B2i32(aD == N)|base.B2i32(p == N) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	Q = h
q:
	t = Q
	u = i
c:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	v = c
	w = t
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
a:
	m.StepsLeft = b
	return
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 20
	aa = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(g)+16))
	e = ab
	c = ac
	x = ad
	y = af
	z = ae
	goto g
d:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = V
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = b
	return
h:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	p = am
	goto i
j:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ao != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A&9 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if ap != 1 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+43)))
	if ar != 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+24))
	r = *(*int32)(unsafe.Add(a, uint32(c)+40))
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 0 < B {
		goto u
	}
v:
	if r == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G <= 0 {
		goto e
	}
	l = r + 16
	H = G
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l-8)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if ax != 168 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if k != ay {
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if az&2 != 0 {
		goto a
	}
	J = H - 1
	if J != 0 {
		l = l + 16
		H = J
		goto w
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h = K
	n = k
	o = base.B2i32(K == 0)
	L = A
	goto k
u:
	C = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = C + 16
	D = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d-6))))
	if as&4 != 0 {
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(d-2))))
	if at != 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if au == k {
		goto y
	}
z:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E < 0 {
		goto a
	}
	s = C + E*48
	av = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if k != av {
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(s)+32))
	if aY != 0 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s)+14)))
	if aw != 1 {
		goto a
	}
b:
	F = D - 1
	if F != 0 {
		d = d + 48
		D = F
		goto x
	}
	goto v
y:
	aX = *(*int64)(unsafe.Add(a, uint32(d+16)))
	if aX == 0 {
		goto b
	}
	goto z
l:
	if o != 0 {
		t = h
		u = o
		goto c
	}
	if L&256 != 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	i = aC
	goto m
n:
	m.StepsLeft = b - 1
	Fn3406(m, e, h, i, n, 74)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		S = c
		T = h
		U = i
		V = 0
		goto d
	}
	goto o
p:
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aG = base.B2i32(O == 0)
	if O == 0 {
		t = aG
		u = i
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	P = aH & 1
	if P != 0 {
		goto a
	}
	Q = P
	goto q
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	v = aL
	w = aJ
	goto s
t:
	m.StepsLeft = b - 1
	Fn3406(m, e, w, v, n, 73)
	a = m.M
	b = m.StepsLeft
	R = 1
	aN = m.G1
	if aN == R {
		S = v
		T = w
		U = u
		V = R
		goto d
	}
	goto a
	goto a
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, aC, o, k int32
	var G, H, I, J, K, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, aM int32
	var d, c, L, x, N, aN, O, P, aO, aP, y, l, aQ, aR, aS, aT int32
	var r, aU, Q, R, aV, aW, s, aX, S, aY, aZ, T, z, p, a0, U int32
	var a1, A, t, a2, a3, V, a4, q, a5, W, X, a6, a7, Y, i, j int32
	var a8, a9, ba, Z, bb, bc, B, aa, bd, ab, be, C, bf, D, ac, bg int32
	var ad, bh, ae, af, ag, ah, bi, bj, bk, bl, bm, bn, h, bo, bp, bq int32
	var ai, br, bs, aj, ak, al, am, bt, bu, e, f, E, F, an, ao, u int64
	var v, bv, ap, aq int64
	n = 0
	ai = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	o = l0
	k = l1
	G = n
	H = n
	I = n
	J = n
	K = n
	aj = ai
	ak = ai
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	w = n
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	d = H
	c = K
j:
	L = G
	x = I
	N = J
	al = aj
	am = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto l
	}
	y = L
	l = N
	e = al
	f = am
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	r = y
o:
	aU = m.G1
	Q = 0
	if base.B2i32(aU == Q)|base.B2i32(w == Q) != 0 {
		goto p
	}
	s = x
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	T = r
	an = e
	ao = f
s:
	z = T
	p = s
	u = an
	v = ao
c:
	a0 = m.G1
	if a0 == 0 {
		goto t
	}
	A = z
	t = l
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(w == 1) != 0 {
		goto v
	}
	q = p
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	X = t
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	Y = X
A:
	i = q
	j = Y
a:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 44
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	br = *(*int64)(unsafe.Add(a, uint32(g)+28))
	bs = *(*int64)(unsafe.Add(a, uint32(g)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = aw
	k = aC
	G = ax
	H = ay
	I = aB
	J = aA
	K = az
	aj = br
	ak = bs
	goto f
d:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ah
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ap
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = aq
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 44
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto h
i:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+40))
	d = aM
	c = aL
	goto j
l:
	O = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if O != 0 {
		goto C
	}
	P = 0
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aO != 0 {
		goto D
	}
	bt = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bu = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	y = aP
	l = P
	e = bu
	f = bt
	goto m
C:
	i = 0
	j = O
	goto a
D:
	i = 0
	j = P
	goto a
n:
	if y == 0 {
		goto E
	}
	if f < e {
		goto F
	}
	aR = base.B2i32(e < f)
	if !(e < f) {
		z = aR
		p = 0
		u = e
		v = f
		goto c
	}
G:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = aT
	goto o
H:
	aS = base.B2i32(f < e)
	if f < e {
		goto G
	}
	z = aS
	p = 0
	u = e
	v = f
	goto c
E:
	if f <= e {
		goto H
	}
	i = 0
	j = l
	goto a
F:
	i = 0
	j = l
	goto a
p:
	R = 1
	m.StepsLeft = b - 1
	aV = m.T0[r].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, c, R, e)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == R {
		ae = r
		af = x
		ag = l
		ap = e
		aq = f
		ah = 0
		goto d
	}
	s = aV
	goto q
r:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S|aY != 0 {
		goto I
	}
	E = *(*int64)(unsafe.Add(a, uint32(d)+24))
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aZ = base.B2i32(E != F)
	if E != F {
		i = s
		j = l
		goto a
	}
	T = aZ
	an = E
	ao = F
	goto s
I:
	i = s
	j = S
	goto a
t:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if U != 0 {
		i = p
		j = l
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	A = U
	t = a1
	goto u
v:
	m.StepsLeft = b - 1
	a3 = m.T0[t].(func(*base.Module, int32, int32, int32, int64) int32)(m, o, d, 0, 0)
	a = m.M
	b = m.StepsLeft
	V = 1
	a4 = m.G1
	if a4 == V {
		ae = A
		af = p
		ag = t
		ap = u
		aq = v
		ah = V
		goto d
	}
	q = a3
	goto w
x:
	W = base.B2i32(q == 0)
	if q == 0 {
		L = A
		x = q
		N = W
		al = u
		am = v
		goto k
	}
	X = W
	goto y
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = a7
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = j
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = a9
	bv = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bv
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ba != 0 {
		goto J
	}
K:
	m.StepsLeft = b
	return i
J:
	Z = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bb - 4 {
	case 0, 5:
		goto L
	default:
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bc <= 0 {
		goto b
	}
	B = c + 40
	aa = Z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	Fn3807(m, bd)
	a = m.M
	b = m.StepsLeft
	ab = aa + 1
	be = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if ab < be {
		B = B + 4
		aa = ab
		goto M
	}
b:
	goto K
L:
	C = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if bf <= 0 {
		goto b
	}
	D = C + 12
	ac = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = 0
	ad = ac + 1
	bh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ad < bh {
		D = D + 4
		ac = ad
		goto N
	}
	goto b
	goto b
}
func Fn3962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ar, as, at, au, av, e, aw, ax, ay, az, aA, aB, aC, c, d int32
	var f, v, R, S, T, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, U int32
	var F, V, aM, W, k, j, G, aN, X, aO, aP, aQ, w, aR, H, Y int32
	var aS, Z, l, x, aT, aa, aU, aV, aW, aX, y, z, aY, aZ, a0, ab int32
	var A, I, ac, a1, J, ad, a2, ae, B, C, af, a3, a4, K, a5, a6 int32
	var a7, a8, a9, L, ba, bb, bc, n, ag, ah, bd, be, bf, bg, bh, bi int32
	var bj, ai, bk, aj, bl, D, E, bm, ak, N, bn, bo, g, bp, O, al int32
	var bq, am, an, br, bs, bt, bu, bv, bw, P, bx, by, bz, ao, bA, ap int32
	var aq, Q, bB, bC, bD, o, p, q, r, s, t, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	var bN int64
	u = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	c = l0
	d = l1
	f = l2
	v = l3
	R = u
	S = u
	T = u
d:
	aD = m.G1
	if aD == 2 {
		goto e
	}
	i = u
f:
	aK = m.G1
	if aK == 0 {
		goto g
	}
	k = R
	j = S
	G = T
h:
	aN = m.G1
	X = 0
	if base.B2i32(aN == X)|base.B2i32(i == X) != 0 {
		goto i
	}
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	w = v
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	l = w
	x = k
n:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = f
	z = x
r:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	ab = y
t:
	A = ab
	I = l
	ac = z
u:
	a1 = m.G1
	if a1 != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	J = *(*int32)(unsafe.Add(a, uint32(c)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if ad&8192 != 0 {
		goto w
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ae = a2
x:
	B = J
	C = ae
	af = base.B2i32(1073741823 < uint32(d))
y:
	a3 = m.G1
	if af|a3 != 0 {
		goto z
	}
	aq = 1
	Q = d<<(uint(aq)%32) | aq
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
c:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aw
	d = aC
	f = ax
	v = ay
	R = az
	S = aA
	T = aB
	goto d
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = t
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = G
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto f
g:
	aL = m.G0
	U = aL - 16
	m.G0 = U
	F = *(*int32)(unsafe.Add(a, uint32(c)+72))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if V&8192 != 0 {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)+12))
	W = aM
G:
	k = F
	j = U
	G = W
	goto h
F:
	W = int32(uint32(V)>>15) & 127
	goto G
i:
	m.StepsLeft = b - 1
	Fn3995(m, k, G, v)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		o = c
		p = d
		q = f
		r = v
		s = k
		t = 0
		goto a
	}
	goto j
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	w = base.B2i32(aQ == 0)
	goto l
m:
	if w != 0 {
		A = f
		I = w
		ac = k
		goto u
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if Y&8192 != 0 {
		goto H
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Z = aS
I:
	l = Z
	x = H
	goto n
H:
	Z = int32(uint32(Y)>>15) & 127
	goto I
o:
	m.StepsLeft = b - 1
	Fn3995(m, x, l, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aU = m.G1
	if aU == aa {
		o = c
		p = d
		q = f
		r = l
		s = x
		t = aa
		goto a
	}
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = base.I64_rotl(bN, int64(32))
	aX = *(*int32)(unsafe.Add(a, _consts[26]))
	y = aX
	z = aW
	goto r
s:
	m.StepsLeft = b - 1
	aZ = Fn10848(m, z, y, 3, j)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = c
		p = d
		q = y
		r = l
		s = z
		t = 2
		goto a
	}
	ab = aZ
	goto t
v:
	B = c
	C = ac
	af = A
	goto y
w:
	ae = int32(uint32(ad)>>15) & 127
	goto x
z:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
	ap = d
K:
	Q = ap
	goto A
J:
	K = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	n = d
	ag = K
	ah = K
M:
	bd = m.G1
	if bd == 2 {
		goto N
	}
	ai = K
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	D = ag
	E = ah
Q:
	bm = m.G1
	ak = 0
	if base.B2i32(bm == ak)|base.B2i32(ai == ak) != 0 {
		goto R
	}
	g = D
S:
	bp = m.G1
	if bp == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		o = B
		p = d
		q = A
		r = I
		s = C
		t = 3
		goto a
	}
	ap = ao
	goto K
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	bb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(L)+8))
	n = ba
	ag = bb
	ah = bc
	goto M
U:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = E
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	ao = 0
	goto b
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ai = bj
	goto O
P:
	aj = n >> 31
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	D = bl
	E = aj ^ n - aj
	goto Q
R:
	N = 1
	m.StepsLeft = b - 1
	bn = Fn4188(m, D, N, N)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == N {
		goto U
	}
	g = bn
	goto S
T:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O&16384 != 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = E
	am = O
	an = 1
W:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = an
	if n < 0 {
		goto X
	}
Y:
	ao = g
	goto b
V:
	al = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	am = al
	an = E
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = am & -8193
	goto Y
B:
	m.StepsLeft = b - 1
	Fn3995(m, B, C, Q)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = B
		p = Q
		q = A
		r = I
		s = C
		t = 4
		goto a
	}
	goto C
D:
	m.G0 = j + 16
	goto E
}
func Fn4016(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, T, U, V, W, X, j, Y, Z, aa, ab, b, e, z, A, ac int32
	var ad, ae, af, ag, ah, ai, g, aj, ak, B, k, f, al, am, C, l int32
	var n, D, E, an, F, ao, ap, aq, G, d, ar, H, as, v, I, at int32
	var au, J, av, aw, o, K, h, ax, L, ay, az, w, aA, aB, p, aC int32
	var aD, aE, N, x, aF, aG, aH, aI, aJ, aK, aL, O, aM, aN, y, q int32
	var aO, aP, aQ, aR, aS, aT, aU, P, aV, aW, Q, aX, R, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, S, a6, a7, a8, a9, ba, r, s, t, bb, bc int32
	var bd, be, bf, bg, u, bh, bi, bj int32
	i = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	b = l0
	e = l1
	z = i
	A = i
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	g = i
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	k = z
	f = A
i:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto j
	}
	if k != 0 {
		h = k
		goto b
	}
	C = b & 3
	if C != 0 {
		h = C
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l&2048 != 0 {
		h = l
		goto b
	}
	n = l
	D = base.B2i32(l&16415 != 16389)
k:
	if D != 0 {
		goto l
	}
	E = 1
m:
	if E != 0 {
		goto n
	}
	d = n
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	h = d
b:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	w = h
t:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	p = b
v:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	N = p
	x = w
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	m.StepsLeft = c
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 16
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b = Y
	e = Z
	z = aa
	A = ab
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = t
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	m.StepsLeft = c
	return
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto g
h:
	ak = m.G0
	B = ak - 16
	m.G0 = B
	k = base.B2i32(b == 0)
	f = B
	goto i
j:
	n = k
	D = i
	goto k
l:
	E = al
	goto m
n:
	an = m.G1
	F = 0
	if base.B2i32(an == F)|base.B2i32(g == F) != 0 {
		goto F
	}
G:
	ap = m.G1
	if ap != 0 {
		goto H
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	G = aq
I:
	d = G
	goto o
F:
	m.StepsLeft = c - 1
	Fn9531(m, b)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		r = b
		s = n
		t = 0
		goto a
	}
	goto G
H:
	G = n
	goto I
p:
	if d&4096 != 0 {
		w = d
		goto t
	}
	if d&8192 != 0 {
		goto J
	}
	if d&16777216 != 0 {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	o = aw
c:
	if o < e {
		N = b
		x = o
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K&8192 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
M:
	m.G0 = f + 16
	m.StepsLeft = c
	return
J:
	if d&31 == 26 {
		goto N
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = as
O:
	I = 66584576
	if v&I != I {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at+16))))
	J = au - 12
Q:
	o = int32(uint32(J) >> 2)
	goto c
N:
	if d&131072 != 0 {
		goto R
	}
	H = 1610612736
S:
	v = H
	goto O
R:
	H = 1879048193
	goto S
P:
	J = int32(uint32(v)>>17) & 508
	goto Q
K:
	av = *(*int32)(unsafe.Add(a, uint32(b+12)))
	o = av
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = K&-4161537 | e<<15
	goto M
q:
	m.StepsLeft = c - 1
	Fn5194(m, b)
	a = m.M
	c = m.StepsLeft
	L = 1
	ay = m.G1
	if ay == L {
		r = b
		s = h
		t = L
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	p = aB
	goto v
w:
	m.StepsLeft = c - 1
	Fn5050(m, p, 25378453, 0)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		r = p
		s = w
		t = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	goto B
C:
	aH = m.G1
	if aH == 2 {
		goto T
	}
	y = 25284259
	q = f
U:
	aO = m.G1
	if aO == 2 {
		goto V
	}
	P = 0
W:
	aV = m.G1
	if aV == 0 {
		goto X
	}
Y:
	aX = m.G1
	R = 0
	if base.B2i32(aX == R)|base.B2i32(P == R) != 0 {
		goto Z
	}
aa:
	aZ = m.G1
	if aZ == 0 {
		goto ab
	}
ac:
	a9 = m.G1
	if a9 == 1 {
		r = N
		s = x
		t = 3
		goto a
	}
	goto D
T:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 8
	aL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(O)))
	aN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	y = aM
	q = aN
	goto U
ad:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = y
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = q
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	goto ac
V:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	P = aU
	goto W
X:
	aW = m.G0
	Q = aW - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = q
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn5078(m, y, q)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn5081(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bn, bo, bp, bq, br, i, bs, bt, bu, bv, bw, bx, j, c, k int32
	var aw, ax, Y, by, bz, bA, bB, bC, bD, bE, s, bF, bG, ay, x, t int32
	var bH, Z, aa, bI, az, ab, aA, y, l, bJ, aB, ac, bK, bL, bM, bN int32
	var bO, n, bP, bQ, bR, bS, bT, bU, ad, z, A, B, aC, aD, bV, bW int32
	var bX, bY, bZ, b0, b1, ae, b2, b3, af, aE, b4, b5, b6, C, D, ag int32
	var b7, aF, aG, b8, b9, d, ca, cb, aH, E, F, ah, cc, aI, aJ, aK int32
	var cd, aL, aM, aN, aO, ce, aP, cf, cg, aQ, aR, aS, aT, ch, ci, cj int32
	var ck, cl, cm, o, cn, co, cp, aU, cq, e, cr, G, aV, H, aW, u int32
	var ai, v, cs, aX, I, ct, aj, cu, cv, cw, cx, cy, p, cz, cA, cB int32
	var cC, cD, cE, ak, J, K, L, aY, aZ, cF, cG, cH, cI, cJ, cK, cL int32
	var al, cM, cN, am, a0, cO, cP, cQ, N, O, an, cR, a1, a2, cS, cT int32
	var f, cU, cV, a3, P, Q, ao, cW, a4, a5, a6, cX, a7, a8, a9, ba int32
	var cY, bb, cZ, c0, bc, bd, be, bf, c1, c2, c3, c4, c5, c6, q, c7 int32
	var c8, c9, bg, bh, da, h, db, bi, dc, bj, bk, ap, R, dd, de, df int32
	var aq, dg, bl, bm, g, ar, as, at, au, dh, av, di, dj, dk, dl, dm int32
	var S, T, U, V, W, X, dn, do, dp, dq, dr, ds, r, dt, du, dv int32
	w = 0
	bn = m.G1
	if bn == 2 {
		goto k
	}
	j = l0
	c = l1
	k = l2
	aw = w
	ax = w
	Y = w
l:
	by = m.G1
	if by == 2 {
		goto m
	}
	s = w
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	x = aw
	t = ax
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	y = x
	l = Y
r:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(s == aB) != 0 {
		goto s
	}
	e = j
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	u = e
	ai = y
	v = l
e:
	cs = m.G1
	if cs == 0 {
		goto v
	}
	I = ai
w:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(s == 1) != 0 {
		goto x
	}
	h = u
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	ap = k
	R = I
A:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
	aq = ap
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	bm = c
E:
	g = h
	ar = bm
	as = aq
	at = R
	au = v
f:
	dh = m.G1
	if dh != 0 {
		goto F
	}
	av = base.B2i32(g == 0)
G:
	di = m.G1
	if di == 0 {
		goto H
	}
I:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(s == 3) != 0 {
		goto J
	}
a:
	dm = m.G1
	if dm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 24
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bs
	c = bx
	k = bt
	aw = bu
	ax = bv
	Y = bw
	goto l
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = X
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = W
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 24
	m.StepsLeft = b
	return 0
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	s = bE
	goto n
o:
	bG = m.G0
	ay = bG - 16
	m.G0 = ay
	x = base.B2i32(511 < uint32(c))
	t = ay
	goto p
q:
	if x != 0 {
		u = j
		ai = x
		v = Y
		goto e
	}
	Z = c << 2
	aa = 8
	bI = base.B2i32(uint32(aa) < uint32(Z))
	if uint32(aa) < uint32(Z) {
		goto L
	}
	az = aa
M:
	ab = az + 12
	if base.B2i32(uint32(ab) < 513) == 0 {
		u = j
		ai = ab
		v = bI
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = aA
	y = ab
	l = aA
	goto r
L:
	az = Z
	goto M
s:
	ac = 0
	bK = m.G1
	if bK == 2 {
		goto N
	}
	ad = l
	z = j
	A = 16394
	B = y
	aC = ac
	aD = ac
O:
	bV = m.G1
	if bV == 2 {
		goto P
	}
	ae = ac
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	C = ad
	D = aC
	ag = aD
S:
	b7 = m.G1
	aF = 0
	if base.B2i32(b7 == aF)|base.B2i32(ae == aF) != 0 {
		goto T
	}
	d = C
U:
	ca = m.G1
	cb = m.G1
	if cb != 0 {
		goto V
	}
	aH = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if d&3 != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E&31 != 26 {
		goto c
	}
	if E&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E & -131078
	aJ = E
	aK = aH
W:
	cd = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	aL = aJ
	aM = aK
	aN = base.B2i32(cd&64 == 0)
X:
	if aN != 0 {
		goto Y
	}
	aO = 1
Z:
	if aO != 0 {
		goto aa
	}
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cq = m.G1
	if cq == 1 {
		S = j
		T = c
		U = k
		V = y
		W = l
		X = 0
		goto b
	}
	e = aU
	goto t
N:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ad = bP
	z = bU
	A = bQ
	B = bR
	aC = bS
	aD = bT
	goto O
h:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aT
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ag
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	aU = 0
	goto g
P:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	ae = b1
	goto Q
R:
	b3 = m.G0
	af = b3 - 16
	m.G0 = af
	aE = 12
	b4 = *(*int32)(unsafe.Add(a, uint32(ad+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+aE)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+328)))
	C = b6
	D = af
	ag = af + aE
	goto S
T:
	aG = 1
	m.StepsLeft = b - 1
	b8 = Fn5613(m, C, z, A, aG, B, ag)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == aG {
		aQ = C
		aR = A
		aS = B
		aT = 0
		goto h
	}
	d = b8
	goto U
V:
	aL = A
	aM = B
	aN = z
	goto X
c:
	F = int32(uint32(aH-12) >> 2)
	ah = 127
	cc = base.B2i32(uint32(F) < uint32(ah))
	if uint32(F) < uint32(ah) {
		goto ad
	}
	aI = ah
ae:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aI<<19 | 1610612736
	aJ = cc
	aK = F
	goto W
ad:
	aI = F
	goto ae
Y:
	aO = ca
	goto Z
aa:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(ae == 1) != 0 {
		goto af
	}
ag:
	goto ab
af:
	m.StepsLeft = b - 1
	Fn5614(m, d)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cf = m.G1
	if cf == aP {
		aQ = d
		aR = aL
		aS = aM
		aT = aP
		goto h
	}
	goto ag
ac:
	m.G0 = D + 16
	aU = d
	goto g
u:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if k != 0 {
		goto ah
	}
	aV = 0
ai:
	H = G&-8193 | aV
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if G&16384 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	g = e
	ar = c
	as = H
	at = G
	au = l
	goto f
ah:
	aV = 8192
	goto ai
aj:
	aW = H&-16744449 | c<<15
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	g = e
	ar = aW
	as = H
	at = G
	au = l
	goto f
v:
	aX = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aX
	I = aX
	goto w
x:
	aj = 0
	cu = m.G1
	if cu == 2 {
		goto ak
	}
	ak = I
	J = u
	K = 10
	L = 20
	aY = aj
	aZ = aj
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	al = aj
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	N = ak
	O = aY
	an = aZ
ap:
	cR = m.G1
	a1 = 0
	if base.B2i32(cR == a1)|base.B2i32(al == a1) != 0 {
		goto aq
	}
	f = N
ar:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto as
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f&3 != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&31 != 26 {
		goto d
	}
	if P&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = P & -131078
	a5 = P
	a6 = a3
at:
	cX = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	a7 = a5
	a8 = a6
	a9 = base.B2i32(cX&64 == 0)
au:
	if a9 != 0 {
		goto av
	}
	ba = 1
aw:
	if ba != 0 {
		goto ax
	}
ay:
	c0 = m.G1
	if c0 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = 1
	da = m.G1
	if da == bh {
		S = u
		T = c
		U = k
		V = I
		W = v
		X = bh
		goto b
	}
	h = bg
	goto y
ak:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 24
	cy = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(p)))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ak = cz
	J = cE
	K = cA
	L = cB
	aY = cC
	aZ = cD
	goto al
j:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bf
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = an
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	bg = 0
	goto i
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	al = cL
	goto an
ao:
	cN = m.G0
	am = cN - 16
	m.G0 = am
	a0 = 12
	cO = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+a0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP+328)))
	N = cQ
	O = am
	an = am + a0
	goto ap
aq:
	a2 = 1
	m.StepsLeft = b - 1
	cS = Fn5613(m, N, J, K, a2, L, an)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a2 {
		bc = N
		bd = K
		be = L
		bf = 0
		goto j
	}
	f = cS
	goto ar
as:
	a7 = K
	a8 = L
	a9 = J
	goto au
d:
	Q = int32(uint32(a3-12) >> 2)
	ao = 127
	cW = base.B2i32(uint32(Q) < uint32(ao))
	if uint32(Q) < uint32(ao) {
		goto aA
	}
	a4 = ao
aB:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = a4<<19 | 1610612736
	a5 = cW
	a6 = Q
	goto at
aA:
	a4 = Q
	goto aB
av:
	ba = cU
	goto aw
ax:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(al == 1) != 0 {
		goto aC
	}
aD:
	goto ay
aC:
	m.StepsLeft = b - 1
	Fn5614(m, f)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cZ = m.G1
	if cZ == bb {
		bc = f
		bd = a7
		be = a8
		bf = bb
		goto j
	}
	goto aD
az:
	m.G0 = O + 16
	bg = f
	goto i
z:
	bi = h + 12
	*(*int64)(unsafe.Add(a, uint32(bi))) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(h)))
	if k != 0 {
		goto aE
	}
	bj = 0
aF:
	bk = dc&-8193 | bj
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	ap = bk
	R = bi
	goto A
aE:
	bj = 8192
	goto aF
B:
	m.StepsLeft = b - 1
	de = Fn5713(m, c, 4)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		S = h
		T = c
		U = ap
		V = R
		W = v
		X = 2
		goto b
	}
	aq = de
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	bl = h + 16
	*(*int32)(unsafe.Add(a, uint32(bl))) = aq
	bm = bl
	goto E
F:
	av = ar
	goto G
H:
	if av != 0 {
		goto a
	}
	if g&3 != 0 {
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dj&8 != 0 {
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn10574(m, g)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		S = g
		T = av
		U = as
		V = at
		W = au
		X = 3
		goto b
	}
	goto a
K:
	m.G0 = t + 16
	m.StepsLeft = b
	return g
}
func Fn4190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	var ak, G, H, I, J, K, L, o, p, P, N, al, am, an, ao, ap int32
	var aq, ar, q, as, at, b, r, s, t, u, v, w, f, au, Q, av int32
	var aw, O, ax, ay, az, aA, aB, R, aC, g, h, i, j, k, l, n int32
	var aD, S, aE, T, aF, aG, aH, aI, aJ, U, V, aK, aL, aM, aN, aO int32
	var aP, x, y, z, A, B, C, D, E, aQ, aR, aS, aT, aU, aV, e int32
	var aW, aX, aY int32
	F = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	G = l0
	H = l1
	I = l2
	J = l3
	K = l4
	L = l5
	o = l6
	p = l7
	P = F
	N = F
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	q = F
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	r = G
	s = H
	t = I
	u = J
	v = K
	w = L
	f = P
h:
	au = m.G1
	Q = 0
	if base.B2i32(au == Q)|base.B2i32(q == Q) != 0 {
		goto i
	}
	O = r
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	g = O
	h = s
	i = t
	j = u
	k = v
	l = w
	n = N
l:
	aD = m.G1
	S = 0
	if n&base.B2i32(aD == S) == S {
		goto m
	}
n:
	aH = m.G1
	aI = m.G1
	if aI != 0 {
		goto o
	}
	aJ = base.I32_div_u_s(h+2, int32(3))
	U = base.B2i32(uint32(aJ<<1) < uint32(g))
p:
	if U != 0 {
		goto q
	}
	V = 1
r:
	if V != 0 {
		goto s
	}
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 3) != 0 {
		goto u
	}
a:
	aP = m.G1
	if aP == 0 {
		goto v
	}
w:
	m.StepsLeft = c
	return
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 40
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	G = ab
	H = ak
	I = ac
	J = ad
	K = ae
	L = af
	o = ag
	p = ah
	P = ai
	N = aj
	goto d
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = E
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = D
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 40
	m.StepsLeft = c
	return
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto f
g:
	at = m.G0
	b = at - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	r = b + 28
	s = b + 24
	t = b + 20
	u = b + 16
	v = b + 12
	w = b + 8
	f = b
	goto h
i:
	m.StepsLeft = c - 1
	av = Fn4193(m, r, s, t, u, v, w)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		x = r
		y = s
		z = t
		A = u
		B = v
		C = w
		D = N
		E = 0
		goto b
	}
	O = av
	goto j
k:
	if O != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	R = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	g = R
	h = aC
	i = ay
	j = az
	k = aA
	l = aB
	n = base.B2i32(149 < uint32(R))
	goto l
m:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
y:
	aG = m.G1
	if aG == 0 {
		goto a
	}
	goto n
x:
	m.StepsLeft = c - 1
	Fn4194(m, l, k, j, g, i, h, o, p)
	a = m.M
	c = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		D = n
		E = T
		goto b
	}
	goto y
o:
	U = n
	goto p
q:
	V = aH
	goto r
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	aM = m.G1
	if aM == 0 {
		goto a
	}
	goto t
z:
	m.StepsLeft = c - 1
	Fn4191(m, l, k, j, g, i, h, o, p, 2063)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		D = n
		E = 2
		goto b
	}
	goto A
u:
	m.StepsLeft = c - 1
	Fn4195(m, l, k, j, g, i, h, o, p)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		x = g
		y = h
		z = i
		A = j
		B = k
		C = l
		D = n
		E = 3
		goto b
	}
	goto a
v:
	m.G0 = f + 32
	goto w
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, at, au, av, aw, ax, l, ay, az, aA, aB, aC, e, i, V, W int32
	var I, aD, aE, aF, aG, aH, aI, aJ, j, aK, aL, X, z, n, aM, Y int32
	var Z, aN, A, o, f, aO, aa, J, aP, aQ, c, aR, K, ab, aS, ac int32
	var ad, aT, ae, d, af, p, aU, ag, aV, aW, q, aX, ah, aY, aZ, ai int32
	var a0, L, a1, B, a2, aj, a3, a4, a5, a6, a7, C, a8, a9, ba, bb int32
	var N, O, P, ak, bc, bd, be, bf, bg, bh, bi, Q, bj, bk, k, D int32
	var E, g, bl, al, am, bm, bn, bo, bp, R, bq, S, br, bs, an, bt int32
	var ao, ap, bu, bv, bw, bx, by, bz, F, bA, bB, bC, aq, bD, T, bE int32
	var h, G, r, bF, H, bG, bH, bI, bJ, U, bK, bL, bM, ar, as, bN int32
	var s, t, u, v, w, bO, bP, bQ, bR, bS, bT, x, bU, bV, bW int32
	y = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	e = l0
	i = l1
	V = y
	W = y
	I = y
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	j = y
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	z = V
	n = W
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	A = i
	o = z
	f = I
m:
	aO = m.G1
	aa = 0
	if base.B2i32(aO == aa)|base.B2i32(j == aa) != 0 {
		goto n
	}
	c = A
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	d = c
	af = o
	p = f
q:
	aU = m.G1
	if aU == 0 {
		goto r
	}
	q = af
s:
	aX = m.G1
	if q != 0 {
		goto t
	}
	ah = 1
u:
	if ah != 0 {
		goto v
	}
	B = q
w:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	T = d
y:
	bE = m.G1
	if bE == 0 {
		as = T
		goto z
	}
	h = T
	G = B
	r = p
b:
	bF = m.G1
	if bF != 0 {
		goto A
	}
	H = n + 12
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	U = e
F:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	ar = h
H:
	as = ar
z:
	bN = m.G1
	if bN == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = ay
	i = aC
	V = az
	W = aA
	I = aB
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = w
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	j = aJ
	goto i
j:
	aL = m.G0
	X = aL - 16
	m.G0 = X
	z = base.B2i32(i&1 == 0)
	n = X
	goto k
l:
	if z != 0 {
		d = i
		af = z
		p = I
		goto q
	}
	Y = i >> 1
	Z = i >> 31
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	A = aN
	o = Y ^ Z - Z
	f = Y
	goto m
n:
	J = 1
	m.StepsLeft = b - 1
	aP = Fn4188(m, A, J, J)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == J {
		s = e
		t = A
		u = o
		v = f
		w = 0
		goto a
	}
	c = aP
	goto o
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&16384 != 0 {
		goto J
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = o
	ac = K
	ad = 1
K:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ad
	aT = base.B2i32(0 <= f)
	if 0 <= f {
		h = c
		G = aT
		r = f
		goto b
	}
	ae = ac & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	h = c
	G = ae
	r = f
	goto b
J:
	ab = K&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	ac = ab
	ad = o
	goto K
r:
	if d == 0 {
		goto c
	}
	if d&2 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = base.B2i32(ag&31 == 10)
	if ag&31 == 10 {
		h = d
		G = aV
		r = p
		goto b
	}
c:
	aW = *(*int32)(unsafe.Add(a, _consts[29]))
	q = aW
	goto s
t:
	ah = aX
	goto u
v:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 1) != 0 {
		goto L
	}
	L = q
M:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
O:
	B = L
	goto w
L:
	m.StepsLeft = b - 1
	aZ = Fn9960(m, 25218974, 9)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a0 = m.G1
	if a0 == ai {
		s = e
		t = d
		u = q
		v = p
		w = ai
		goto a
	}
	L = aZ
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[29])) = L
	goto O
x:
	aj = 0
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	N = e
	O = d
	P = B
	ak = aj
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	Q = aj
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	D = N
	E = O
	g = ak
U:
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(Q == al) != 0 {
		goto V
	}
W:
	bn = m.G1
	if bn == 0 {
		goto X
	}
	R = D
Y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(Q == 1) != 0 {
		goto Z
	}
	an = E
aa:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		s = e
		t = d
		u = B
		v = p
		w = 2
		goto a
	}
	T = aq
	goto y
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	N = a8
	O = a9
	P = ba
	ak = bb
	goto Q
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ap
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ao
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = g
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	aq = 0
	goto d
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	Q = bi
	goto S
T:
	bk = m.G0
	k = bk - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	D = k + 12
	E = k + 8
	g = k
	goto U
V:
	am = 1
	m.StepsLeft = b - 1
	Fn7400(m, D, E, am)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == am {
		ao = D
		ap = 0
		goto e
	}
	goto W
X:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = bp
	goto Y
Z:
	S = 1
	m.StepsLeft = b - 1
	br = Fn10848(m, R, P, S, g)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == S {
		ao = R
		ap = S
		goto e
	}
	an = br
	goto aa
ab:
	m.G0 = g + 16
	aq = an
	goto d
A:
	H = G
	goto B
C:
	m.StepsLeft = b - 1
	Fn4276(m, e, h, 0, H)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		s = e
		t = h
		u = H
		v = r
		w = 3
		goto a
	}
	goto D
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	U = bJ
	goto F
G:
	m.StepsLeft = b - 1
	bL = Fn4207(m, U)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		s = U
		t = h
		u = H
		v = r
		w = 4
		goto a
	}
	ar = bL
	goto H
I:
	m.G0 = n + 16
	m.StepsLeft = b
	return as
}
func Fn4505(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var V, aD, aE, aF, aG, aH, W, aI, aJ, b, X, aK, aL, aM, aN, aO int32
	var aP, aQ, g, aR, E, aS, s, aT, Y, aU, aV, p, aW, aX, Z, F int32
	var aY, aZ, a0, a1, a2, aa, a3, a4, G, ab, a5, a6, a7, a8, a9, ba int32
	var bb, ac, bc, d, ad, bd, be, bf, h, t, ae, bg, i, af, bh, bi int32
	var H, I, bj, ag, ah, bk, bl, ai, bm, aj, J, bn, bo, bp, bq, br int32
	var bs, bt, ak, bu, bv, bw, q, bx, u, by, bz, bA, K, bB, bC, v int32
	var bD, bE, al, bF, w, bG, bH, L, N, bI, bJ, x, bK, bL, bM, y int32
	var bN, am, an, ao, bO, bP, z, bQ, ap, bR, bS, A, bT, O, bU, P int32
	var bV, bW, bX, bY, bZ, aq, b0, b1, Q, ar, b2, b3, b4, b5, b6, b7 int32
	var b8, as, b9, e, at, ca, cb, cc, j, B, au, cd, k, av, ce, cf int32
	var R, S, cg, aw, ax, ch, ci, ay, cj, az, T, ck, cl, cm, cn, co int32
	var cp, cq, aA, cr, cs, ct, r, cu, U, cv, aB, C, cw, cx, D, cy int32
	var cz, cA, f, cB, l, n, o, cC, cD, cE, cF, cG, cH, aC, cI, cJ int32
	var cK int32
	var cL, cM float64
	V = 0
	aD = m.G1
	if aD == 2 {
		goto p
	}
	b = l0
	X = V
q:
	aK = m.G1
	if aK == 2 {
		goto r
	}
	g = V
s:
	aR = m.G1
	if aR != 0 {
		goto t
	}
	E = b & 1
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	s = E
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	p = s
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
A:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(g == Z) != 0 {
		goto B
	}
	u = p
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	K = u
f:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	v = K
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 1) != 0 {
		goto G
	}
	w = v
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	N = w
g:
	bI = m.G1
	if bI == 0 {
		goto J
	}
	x = N
K:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	y = x
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	an = y
O:
	ao = an
P:
	bO = m.G1
	if bO == 0 {
		goto Q
	}
	z = ao
R:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	A = z
T:
	bT = m.G1
	if bT == 0 {
		goto U
	}
	O = A
V:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 4) != 0 {
		goto W
	}
	U = O
X:
	cv = m.G1
	if U != 0 {
		goto Y
	}
	aB = 1
Z:
	if aB == 0 {
		f = b
		goto a
	}
	C = U
e:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
	D = b
ab:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 5) != 0 {
		goto ac
	}
ad:
	cA = m.G1
	if cA == 0 {
		goto ae
	}
	f = D
a:
	cB = m.G1
	if cB == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b = aI
	X = aJ
	goto q
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = o
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = l
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	m.StepsLeft = c
	return 0
r:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto s
t:
	E = X
	goto u
v:
	if E != 0 {
		f = b
		goto a
	}
	s = base.B2i32(b == 0)
	goto w
x:
	if s != 0 {
		N = s
		goto g
	}
	Y = b & 2
	if Y != 0 {
		N = Y
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)))
	if aU&31 == 10 {
		f = b
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)))
	p = aV&31 - 4
	goto y
z:
	switch p {
	case 0, 11:
		f = b
		goto a
	default:
		K = p
		goto f
	case 10:
	}
	goto A
B:
	F = 0
	aY = m.G1
	if aY == 2 {
		goto ag
	}
	G = b
	ab = F
ah:
	a5 = m.G1
	if a5 == 2 {
		goto ai
	}
	ac = F
aj:
	bc = m.G1
	if bc == 0 {
		goto ak
	}
	h = G
	t = ab
	ae = F
al:
	bg = m.G1
	if bg == 0 {
		goto am
	}
	I = t
an:
	bj = m.G1
	ag = 0
	if base.B2i32(bj == ag)|base.B2i32(ac == ag) != 0 {
		goto ao
	}
	ai = h
ap:
	bm = m.G1
	if bm != 0 {
		goto aq
	}
	aj = base.B2i32(ai != 0)
ar:
	J = aj
h:
	bn = m.G1
	if bn == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		l = b
		n = p
		o = 0
		goto b
	}
	u = q
	goto C
ag:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	G = a3
	ab = a4
	goto ah
at:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	q = 0
	goto c
ai:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ac = bb
	goto aj
ak:
	d = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if d&1 != 0 {
		goto i
	}
	ad = d & 2
	if d == 0 {
		goto j
	}
	if ad != 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	switch bd&31 - 4 {
	case 0:
		goto au
	default:
	case 6:
		goto i
	case 11:
		goto av
	}
j:
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	h = d
	t = bf & 32
	ae = ad
	goto al
av:
	be = *(*int32)(unsafe.Add(a, uint32(d+12)))
	q = base.B2i32(be == 1)
	goto c
au:
	cL = *(*float64)(unsafe.Add(a, uint32(d+12)))
	q = base.F64_eq(cL, float64(0))
	goto c
i:
	q = base.B2i32(d == 1)
	goto c
am:
	if t != 0 {
		H = t
		goto k
	}
	i = 0
	if base.B2i32(ae == i) == base.B2i32(h == i) {
		J = i
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bh = *(*int32)(unsafe.Add(a, _consts[3]))
	if af == bh {
		H = i
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, _consts[33]))
	if bi == af {
		J = i
		goto h
	}
	H = i
k:
	I = H
	goto an
ao:
	ah = 1
	m.StepsLeft = c - 1
	bk = Fn10846(m, h, ah)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == ah {
		goto at
	}
	ai = bk
	goto ap
aq:
	aj = I
	goto ar
as:
	q = J
	goto c
D:
	bz = base.B2i32(u == 0)
	if u == 0 {
		K = bz
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = bA
	goto a
E:
	bC = *(*int32)(unsafe.Add(a, _consts[30]))
	v = bC
	goto F
G:
	m.StepsLeft = c - 1
	bE = Fn7612(m, b, v)
	a = m.M
	c = m.StepsLeft
	al = 1
	bF = m.G1
	if bF == al {
		l = b
		n = v
		o = al
		goto b
	}
	w = bE
	goto H
I:
	if w == 0 {
		C = w
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)))
	L = bH&31 - 4
	switch L {
	case 0, 6, 11:
		f = b
		goto a
	default:
		ao = L
		goto P
	case 10:
		O = L
		goto V
	}
J:
	bJ = *(*int32)(unsafe.Add(a, _consts[30]))
	x = bJ
	goto K
L:
	m.StepsLeft = c - 1
	bL = Fn7612(m, b, x)
	a = m.M
	c = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		l = b
		n = x
		o = 2
		goto b
	}
	y = bL
	goto M
N:
	am = base.B2i32(y == 0)
	if y == 0 {
		C = am
		goto e
	}
	an = am
	goto O
Q:
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	z = bP
	goto R
S:
	ap = 0
	m.StepsLeft = c - 1
	bR = Fn10848(m, b, z, ap, ap)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		l = b
		n = z
		o = 3
		goto b
	}
	A = bR
	goto T
U:
	if A != 0 {
		f = b
		goto a
	}
	C = A
	goto e
W:
	P = 0
	bV = m.G1
	if bV == 2 {
		goto aw
	}
	Q = b
	ar = P
ax:
	b2 = m.G1
	if b2 == 2 {
		goto ay
	}
	as = P
az:
	b9 = m.G1
	if b9 == 0 {
		goto aA
	}
	j = Q
	B = ar
	au = P
aB:
	cd = m.G1
	if cd == 0 {
		goto aC
	}
	S = B
aD:
	cg = m.G1
	aw = 0
	if base.B2i32(cg == aw)|base.B2i32(as == aw) != 0 {
		goto aE
	}
	ay = j
aF:
	cj = m.G1
	if cj != 0 {
		goto aG
	}
	az = base.B2i32(ay != 0)
aH:
	T = az
l:
	ck = m.G1
	if ck == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		l = b
		n = O
		o = 4
		goto b
	}
	U = r
	goto X
aw:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = b0
	ar = b1
	goto ax
aJ:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = j
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = S
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	r = 0
	goto d
ay:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	as = b8
	goto az
aA:
	e = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	if e&1 != 0 {
		goto m
	}
	at = e & 2
	if e == 0 {
		goto n
	}
	if at != 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	switch ca&31 - 4 {
	case 0:
		goto aK
	default:
	case 6:
		goto m
	case 11:
		goto aL
	}
n:
	cc = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	j = e
	B = cc & 32
	au = at
	goto aB
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	r = base.B2i32(cb == 1)
	goto d
aK:
	cM = *(*float64)(unsafe.Add(a, uint32(e+12)))
	r = base.F64_eq(cM, float64(0))
	goto d
m:
	r = base.B2i32(e == 1)
	goto d
aC:
	if B != 0 {
		R = B
		goto o
	}
	k = 0
	if base.B2i32(au == k) == base.B2i32(j == k) {
		T = k
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ce = *(*int32)(unsafe.Add(a, _consts[3]))
	if av == ce {
		R = k
		goto o
	}
	cf = *(*int32)(unsafe.Add(a, _consts[33]))
	if cf == av {
		T = k
		goto l
	}
	R = k
o:
	S = R
	goto aD
aE:
	ax = 1
	m.StepsLeft = c - 1
	ch = Fn10846(m, j, ax)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == ax {
		goto aJ
	}
	ay = ch
	goto aF
aG:
	az = S
	goto aH
aI:
	r = T
	goto d
Y:
	aB = cv
	goto Z
aa:
	cx = *(*int32)(unsafe.Add(a, _consts[31]))
	D = cx
	goto ab
ac:
	m.StepsLeft = c - 1
	Fn5050(m, D, 25241974, 0)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		l = D
		n = C
		o = 5
		goto b
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = c
	return f
}
func Fn4702(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bP, bQ, bR, bS, bT, B, bU, bV, bW, bX, i, W, X, Y, bY int32
	var bZ, b0, b1, b2, b3, b4, j, b5, aK, Z, b6, b7, b8, b9, ca, aa int32
	var cb, cc, cd, c, ab, aL, ce, cf, cg, ch, ci, cj, ck, aM, cl, cm int32
	var aN, k, cn, aO, aP, co, cp, e, cq, cr, cs, ac, aQ, ad, aR, aS int32
	var aT, aU, aV, l, aW, aX, aY, aZ, ct, cu, cv, cw, cx, cy, ae, cz int32
	var cA, cB, a0, cC, g, cD, a1, af, cE, ag, a2, ah, a3, cF, C, cG int32
	var ai, cH, cI, a4, cJ, a5, cK, a6, cL, a7, aj, a8, cM, cN, D, ak int32
	var cO, cP, al, a9, cQ, ba, cR, cS, E, bb, bc, cT, bd, F, am, cU int32
	var G, cV, cW, cX, cY, cZ, n, c0, c1, c2, c3, c4, c5, H, an, ao int32
	var ap, aq, be, c6, c7, c8, c9, da, db, dc, bf, dd, de, ar, df, bg int32
	var dg, dh, bh, di, dj, dk, dl, dm, dn, do, o, dp, dq, dr, bi, bj int32
	var ds, as, dt, I, d, f, du, bk, J, dv, K, dw, dx, dy, dz, dA int32
	var p, dB, dC, dD, dE, dF, dG, at, L, au, r, av, bl, dH, dI, dJ int32
	var dK, dL, dM, dN, aw, dO, dP, h, ax, N, ay, s, dQ, bm, az, dR int32
	var bn, bo, dS, dT, aA, dU, bp, aB, aC, dV, dW, bq, dX, br, dY, bs int32
	var bt, bu, bv, dZ, d0, d1, d2, d3, d4, q, d5, d6, d7, bw, d8, bx int32
	var d9, by, t, O, ea, eb, u, ec, ed, bz, ee, aD, aE, ef, aF, bA int32
	var aG, bB, eg, P, eh, aH, ei, ej, bC, ek, bD, el, aI, em, en, Q int32
	var aJ, bE, eo, bF, ep, eq, er, es, et, bG, eu, ev, R, bH, ew, ex int32
	var ey, ez, eA, eB, eC, bI, eD, eE, S, T, eF, bJ, eG, eH, bK, eI int32
	var eJ, eK, eL, eM, eN, eO, bL, eP, eQ, eR, bM, eS, bN, eT, v, w int32
	var x, y, z, eU, eV, eW, eX, eY, eZ, U, e0, e1, e2 int32
	var V, bO int64
	A = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	i = l0
	W = A
	X = A
	Y = A
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	j = A
m:
	b5 = m.G1
	aK = 0
	if base.B2i32(b5 == aK)|base.B2i32(j == aK) != 0 {
		goto n
	}
	g = W
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	D = X
	ak = Y
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	F = g
	am = ak
s:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	as = i
u:
	dt = m.G1
	if dt == 0 {
		goto v
	}
	I = as
	d = F
	f = am
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	J = D
y:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	bx = I
A:
	d9 = m.G1
	if d9 == 0 {
		goto B
	}
	t = bx
	O = J
C:
	ea = m.G1
	if ea == 0 {
		goto D
	}
	u = O
E:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	bz = u
H:
	ee = m.G1
	if ee == 0 {
		goto I
	}
	Q = t
	aJ = d
	bE = f
J:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
	bN = Q
L:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = bU
	W = bX
	X = bV
	Y = bW
	goto k
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = z
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = y
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto m
n:
	Z = 0
	b6 = m.G1
	if b6 == 2 {
		goto N
	}
	c = 6
	ab = Z
	aL = Z
O:
	ce = m.G1
	if ce == 2 {
		goto P
	}
	aM = Z
Q:
	cl = m.G1
	if cl == 0 {
		goto R
	}
	k = aL
S:
	cn = m.G1
	aO = 0
	if base.B2i32(cn == aO)|base.B2i32(aM == aO) != 0 {
		goto T
	}
	e = ab
U:
	cq = m.G1
	if cq == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cC = m.G1
	if cC == 1 {
		v = i
		w = W
		x = X
		y = Y
		z = 0
		goto a
	}
	g = a0
	goto o
N:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = cb
	ab = cd
	aL = cc
	goto O
W:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aP
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = c
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = k
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a0 = 0
	goto b
P:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = ck
	goto Q
R:
	cm = m.G0
	aN = cm - 16
	m.G0 = aN
	k = aN
	goto S
T:
	aP = 0
	m.StepsLeft = b - 1
	co = Fn3978(m, aP, c)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto W
	}
	e = co
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cr&32 != 0 {
		goto X
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ac = cs
Y:
	if c == 0 {
		goto c
	}
	aQ = c & 7
	if aQ == 0 {
		goto Z
	}
	ad = ac
	aR = aQ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aS = ad + 4
	aT = aR - 1
	if aT != 0 {
		ad = aS
		aR = aT
		goto aa
	}
	aU = aS
	aV = c & -8
ab:
	if uint32(c) < 8 {
		goto c
	}
	l = aU
	aW = aV
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = V
	*(*int64)(unsafe.Add(a, uint32(l+24))) = V
	*(*int64)(unsafe.Add(a, uint32(l+16))) = V
	aX = 8
	*(*int64)(unsafe.Add(a, uint32(l+aX))) = V
	aY = aW - aX
	if aY != 0 {
		l = l + 32
		aW = aY
		goto ac
	}
c:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if aZ&8192 != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
ae:
	m.G0 = k + 16
	a0 = e
	goto b
X:
	ac = e + 12
	goto Y
Z:
	aU = ac
	aV = c
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ&-4161537 | c<<15
	goto ae
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1&2048 != 0 {
		goto af
	}
	af = 0
	cE = m.G0
	ag = cE - 16
	m.G0 = ag
	a2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a2 == af {
		goto ag
	}
	C = a2
ah:
	if C != 0 {
		goto ai
	}
aj:
	ai = C
d:
	m.StepsLeft = b - 1
	cH = Fn5596(m, ai)
	a = m.M
	b = m.StepsLeft
	a4 = cH
ak:
	m.StepsLeft = b - 1
	Fn5721(m, a4, g)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + 16
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	a5 = cJ
al:
	if a5&8192 != 0 {
		goto am
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g+20)))
	a6 = cK
an:
	cL = m.G0
	a7 = 16
	aj = cL - a7
	m.G0 = aj
	m.StepsLeft = b - 1
	a8 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a8
	cM = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	cN = Fn10795(m, cM)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + a7
	D = base.B2i32(cN != 0)
	ak = a6
	goto q
af:
	a5 = a1
	goto al
ao:
	cI = *(*int32)(unsafe.Add(a, uint32(C+328)))
	a4 = cI
	goto ak
ag:
	m.StepsLeft = b - 1
	ah = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	if ah == 0 {
		ai = af
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if a3 == 0 {
		ai = af
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	C = cF
	goto ah
ai:
	cG = *(*int32)(unsafe.Add(a, _consts[36]))
	if cG == 0 {
		goto ao
	}
	goto aj
am:
	a6 = g + 12
	goto an
r:
	if D != 0 {
		I = i
		d = g
		f = ak
		goto w
	}
	cP = m.G0
	al = cP - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a9 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a9
	cQ = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	ba = Fn10819(m, cQ)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto ap
	}
	E = 0
aq:
	m.G0 = al + 16
	bb = 0
	bc = base.B2i32(E&1 == bb)
	if bc == bb {
		goto ar
	}
	m.StepsLeft = b - 1
	cT = Fn9968(m, E)
	a = m.M
	b = m.StepsLeft
	bd = cT
as:
	F = bd
	am = bc
	goto s
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+32)))
	E = cS
	goto aq
ar:
	bd = E<<8 | 14
	goto as
t:
	G = 0
	cV = m.G1
	if cV == 2 {
		goto at
	}
	H = i
	an = F
	ao = G
	ap = G
	aq = 2258
	be = G
au:
	c6 = m.G1
	if c6 == 2 {
		goto av
	}
	bf = G
aw:
	dd = m.G1
	if dd == 0 {
		goto ax
	}
	ar = be
ay:
	df = m.G1
	bg = 0
	if base.B2i32(df == bg)|base.B2i32(bf == bg) != 0 {
		goto az
	}
	bh = H
aA:
	di = m.G1
	if di == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = 1
	ds = m.G1
	if ds == bj {
		v = i
		w = F
		x = D
		y = am
		z = bj
		goto a
	}
	as = bi
	goto u
at:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 24
	cZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)))
	c1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	H = c0
	an = c1
	ao = c2
	ap = c3
	aq = c4
	be = c5
	goto au
aC:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ar
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 24
	bi = 0
	goto e
av:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bf = dc
	goto aw
ax:
	m.StepsLeft = b - 1
	de = Fn5261(m)
	a = m.M
	b = m.StepsLeft
	ar = de
	goto ay
az:
	m.StepsLeft = b - 1
	dg = Fn4884(m, H, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aC
	}
	bh = dg
	goto aA
aB:
	bi = bh
	goto e
v:
	m.StepsLeft = b
	return as
x:
	bO = 42949672970
	*(*int64)(unsafe.Add(a, uint32(f))) = bO
	bk = f + 16
	*(*int64)(unsafe.Add(a, uint32(bk))) = bO
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 8589934594
	J = bk
	goto y
z:
	K = 0
	dw = m.G1
	if dw == 2 {
		goto aD
	}
	at = I
	L = 3169
	au = K
	r = 2300
	av = d
	bl = K
aE:
	dH = m.G1
	if dH == 2 {
		goto aF
	}
	aw = K
aG:
	dO = m.G1
	if dO == 0 {
		goto aH
	}
	N = at
	ay = au
	s = bl
aI:
	dQ = m.G1
	if N != 0 {
		goto aJ
	}
	bm = 1
aK:
	az = 0
	dR = m.G1
	if base.B2i32(dR == az)|base.B2i32(aw == az) != 0 {
		goto aL
	}
	bn = az
aM:
	if bn != 0 {
		goto aN
	}
	aA = ay
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
	aB = N
	aC = L
aQ:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
	br = r
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		v = I
		w = d
		x = J
		y = f
		z = 2
		goto a
	}
	bx = bw
	goto A
aD:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 24
	dA = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(p)))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(p)+20))
	at = dB
	L = dC
	au = dD
	r = dE
	av = dF
	bl = dG
	goto aE
g:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bv
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = s
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 24
	bw = 0
	goto f
aF:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aw = dN
	goto aG
aH:
	dP = m.G0
	h = dP - 32
	m.G0 = h
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	N = base.B2i32(r == ax)
	ay = ax
	s = h
	goto aI
aJ:
	bm = dQ
	goto aK
aL:
	bn = bm
	goto aM
aN:
	bo = 0
	m.StepsLeft = b - 1
	dS = Fn8064(m, r, av, bo, -1)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		bs = N
		bt = L
		bu = ay
		bv = bo
		goto g
	}
	aA = dS
	goto aO
aP:
	bp = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = bp
	aB = s + 8
	aC = bp
	goto aQ
aR:
	m.StepsLeft = b - 1
	dW = Fn11055(m, 5030, aB, aA, aC)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dX = m.G1
	if dX == bq {
		bs = aB
		bt = aC
		bu = aA
		bv = bq
		goto g
	}
	br = dW
	goto aS
aT:
	m.G0 = s + 32
	bw = br
	goto f
B:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	t = by
	O = base.B2i32(by == 10)
	goto C
D:
	if O != 0 {
		bz = O
		goto H
	}
	eb = *(*int32)(unsafe.Add(a, uint32(f+20)))
	u = eb
	goto E
F:
	m.StepsLeft = b - 1
	Fn4773(m, t, t, u, u, f)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		v = t
		w = d
		x = u
		y = f
		z = 3
		goto a
	}
	goto G
I:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if aD&2048 != 0 {
		goto aU
	}
	aE = 0
	ef = m.G0
	aF = ef - 16
	m.G0 = aF
	bA = *(*int32)(unsafe.Add(a, _consts[35]))
	if bA == aE {
		goto aV
	}
	P = bA
aW:
	if P != 0 {
		goto aX
	}
aY:
	aH = P
h:
	m.StepsLeft = b - 1
	ei = Fn5596(m, aH)
	a = m.M
	b = m.StepsLeft
	bC = ei
aZ:
	m.StepsLeft = b - 1
	Fn5721(m, bC, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aF + 16
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = ek
a0:
	if bD&8192 != 0 {
		goto a1
	}
	el = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aI = el
a2:
	em = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	en = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	Q = em
	aJ = en
	bE = aD
	goto J
aU:
	bD = aD
	goto a0
a3:
	ej = *(*int32)(unsafe.Add(a, uint32(P+328)))
	bC = ej
	goto aZ
aV:
	m.StepsLeft = b - 1
	aG = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	if aG == 0 {
		aH = aE
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bB == 0 {
		aH = aE
		goto h
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bB+12)))
	P = eg
	goto aW
aX:
	eh = *(*int32)(unsafe.Add(a, _consts[36]))
	if eh == 0 {
		goto a3
	}
	goto aY
a1:
	aI = d + 12
	goto a2
K:
	bF = 0
	ep = m.G1
	if ep == 2 {
		goto a4
	}
	R = aJ
	bH = bF
a5:
	ew = m.G1
	if ew == 2 {
		goto a6
	}
	bI = bF
a7:
	eD = m.G1
	if eD == 0 {
		goto a8
	}
	T = bH
a9:
	eF = m.G1
	bJ = 0
	if base.B2i32(eF == bJ)|base.B2i32(bI == bJ) != 0 {
		goto ba
	}
	bK = R
bb:
	eI = m.G1
	if eI == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		v = Q
		w = aJ
		x = bz
		y = bE
		z = 4
		goto a
	}
	bN = bM
	goto L
a4:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bG)))
	ev = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	R = eu
	bH = ev
	goto a5
bd:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = R
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = T
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bM = 0
	goto i
a6:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bI = eC
	goto a7
a8:
	eE = m.G0
	S = eE - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	T = S
	goto a9
ba:
	m.StepsLeft = b - 1
	eG = Fn3980(m, 2, T)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bd
	}
	bK = eG
	goto bb
bc:
	m.G0 = T + 16
	bM = bK
	goto i
M:
	m.StepsLeft = b
	return bN
}
func Fn4718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bt, bu, bv, bw, bx, w, by, bz, bA, bB, bC, x, C, d, aJ int32
	var n, bD, bE, bF, bG, bH, bI, bJ, e, bK, bL, aK, W, aL, bM, bN int32
	var q, bO, aM, D, E, bP, aN, aO, bQ, bR, bS, bT, bU, bV, bW, aP int32
	var bX, bY, bZ, b0, b1, b2, b3, aQ, b4, b5, F, b6, aR, aS, b7, b8 int32
	var aT, b9, ca, cb, cc, cd, ce, aU, cf, cg, ch, ci, cj, aV, ck, X int32
	var cl, r, y, G, cm, cn, aW, aX, aY, s, f, co, cp, H, cq, cr int32
	var aZ, cs, c, ct, cu, o, cv, cw, cx, cy, cz, cA, Y, cB, cC, cD int32
	var I, Z, J, cE, cF, cG, cH, cI, cJ, cK, aa, cL, a0, cM, cN, cO int32
	var a1, cP, cQ, a2, cR, cS, cT, cU, cV, cW, ab, cX, cY, cZ, a3, c0 int32
	var a4, c1, c2, t, c3, c4, c5, c6, c7, c8, ac, c9, da, db, K, ad int32
	var L, dc, dd, de, df, dg, dh, di, ae, dj, a5, dk, dl, dm, a6, dn int32
	var do, a7, dp, dq, dr, ds, dt, du, af, dv, dw, dx, a8, dy, a9, dz int32
	var dA, z, dB, dC, dD, dE, dF, dG, ag, dH, dI, dJ, N, ah, ai, dK int32
	var dL, dM, dN, dO, dP, dQ, aj, dR, ba, dS, dT, dU, bb, dV, dW, bc int32
	var dX, dY, dZ, d0, d1, d2, ak, d3, d4, d5, d6, d7, O, d8, d9, ea int32
	var eb, ec, u, ed, ee, ef, eg, eh, ei, al, P, am, Q, an, bd, ej int32
	var ek, el, em, en, eo, ep, ao, eq, er, p, ap, R, aq, A, es, be int32
	var ar, et, bf, bg, eu, ev, as, ew, bh, at, au, ex, ey, bi, ez, eA int32
	var bj, bk, bl, bm, eB, eC, eD, eE, eF, eG, v, eH, eI, eJ, eK, eL int32
	var bn, av, aw, ax, ay, eM, eN, S, eO, eP, eQ, T, az, aA, aB, aC int32
	var eR, bo, eS, eT, eU, eV, eW, aD, eX, eY, eZ, U, aE, aF, e0, e1 int32
	var e2, e3, e4, e5, e6, aG, e7, bp, e8, e9, aH, fa, bq, fb, fc, br int32
	var bs, fd, fe, ff, fg, fh, fi, aI, fj, fk, fl, fm, fn, g, h, i int32
	var j, k, l, fo, fp, fq, fr, fs, ft, B, fu, fv, fw int32
	_, _, _, _ = cO, dm, dU, ey
	V = 0
	bt = m.G1
	if bt == 2 {
		goto m
	}
	x = l0
	C = l1
	d = l2
	aJ = V
	n = V
n:
	bD = m.G1
	if bD == 2 {
		goto o
	}
	e = V
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	q = aJ
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	D = x
	E = C
t:
	bP = m.G1
	aN = 0
	if base.B2i32(bP == aN)|base.B2i32(e == aN) != 0 {
		goto u
	}
	X = q
v:
	cl = m.G1
	if cl == 0 {
		aY = D
		s = E
		f = X
		goto w
	}
	r = D
	y = E
	G = X
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	aW = y
	aX = G
z:
	aY = r
	s = aW
	f = aX
w:
	co = m.G1
	if co == 0 {
		goto A
	}
	H = aY
B:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	c = H
D:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	o = n
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	a4 = d
H:
	c1 = m.G1
	if c1 == 0 {
		goto I
	}
	t = a4
J:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	a9 = s
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	z = a9
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	bn = c
	av = z
	aw = t
	ax = f
	ay = o
T:
	eM = m.G1
	if eM == 0 {
		goto U
	}
	S = bn
V:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
X:
	eQ = m.G1
	if eQ == 0 {
		goto Y
	}
	T = S
	az = av
	aA = aw
	aB = ax
	aC = ay
b:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	fn = m.G1
	if fn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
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
	x = by
	C = bC
	d = bz
	aJ = bA
	n = bB
	goto n
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = l
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	m.StepsLeft = b
	return 0
o:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	e = bJ
	goto p
q:
	bL = m.G0
	aK = 16
	W = bL - aK
	m.G0 = W
	m.StepsLeft = b - 1
	aL = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aL
	bM = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bN = Fn10795(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aK
	q = base.B2i32(base.B2i32(bN != 0) == 0)
	goto r
s:
	if q != 0 {
		r = x
		y = C
		G = q
		goto x
	}
	aM = base.B2i32(0 < x)
	if 0 < x {
		bn = aM
		av = C
		aw = d
		ax = q
		ay = n
		goto T
	}
	D = aM
	E = 2
	goto t
u:
	aO = 0
	bQ = m.G1
	if bQ == 2 {
		goto ac
	}
	aP = aO
ad:
	bX = m.G1
	if bX == 2 {
		goto ae
	}
	aQ = aO
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	F = aP
ah:
	b6 = m.G1
	aR = 0
	if base.B2i32(b6 == aR)|base.B2i32(aQ == aR) != 0 {
		goto ai
	}
	aT = F
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		g = D
		h = E
		i = d
		j = q
		k = n
		l = 0
		goto a
	}
	X = aV
	goto v
ac:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aP = bW
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aS
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aU
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = F
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aU
	aV = 0
	goto c
ae:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aQ = b3
	goto af
ag:
	b5 = *(*int32)(unsafe.Add(a, _consts[37]))
	F = b5
	goto ah
ai:
	aS = 0
	m.StepsLeft = b - 1
	b7 = Fn8067(m, F, aS)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto al
	}
	aT = b7
	goto aj
ak:
	aV = aT
	goto c
y:
	if r <= 0 {
		T = r
		az = y
		aA = d
		aB = G
		aC = n
		goto b
	}
	if r != 1 {
		T = r
		az = y
		aA = d
		aB = G
		aC = n
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	aW = cn
	aX = 2
	goto z
A:
	cp = *(*int32)(unsafe.Add(a, _consts[38]))
	H = cp
	goto B
C:
	m.StepsLeft = b - 1
	cr = Fn7605(m, H)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cs = m.G1
	if cs == aZ {
		g = H
		h = s
		i = d
		j = f
		k = n
		l = aZ
		goto a
	}
	c = cr
	goto D
E:
	cu = *(*int32)(unsafe.Add(a, _consts[39]))
	o = cu
	goto F
G:
	cw = m.G1
	if cw == 2 {
		goto am
	}
	I = c
	Z = o
	J = d
an:
	cE = m.G1
	if cE == 2 {
		goto ao
	}
	aa = 0
ap:
	cL = m.G1
	a0 = 0
	if base.B2i32(cL == a0)|base.B2i32(aa == a0) != 0 {
		goto aq
	}
ar:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(aa == 1) != 0 {
		goto as
	}
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		g = c
		h = s
		i = d
		j = f
		k = o
		l = 2
		goto a
	}
	a4 = a3
	goto H
am:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(Y)))
	cC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	I = cB
	Z = cC
	J = cD
	goto an
e:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = I
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	a3 = 0
	goto d
ao:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aa = cK
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn10672(m, I)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		a2 = 0
		goto e
	}
	goto ar
as:
	m.StepsLeft = b - 1
	cO = Fn10676(m, I, Z, J)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cP = m.G1
	if cP == a1 {
		a2 = a1
		goto e
	}
	goto at
au:
	a3 = J
	goto d
I:
	c2 = *(*int32)(unsafe.Add(a, _consts[40]))
	t = c2
	goto J
K:
	c4 = m.G1
	if c4 == 2 {
		goto av
	}
	K = c
	ad = t
	L = s
aw:
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	ae = 0
ay:
	dj = m.G1
	a5 = 0
	if base.B2i32(dj == a5)|base.B2i32(ae == a5) != 0 {
		goto az
	}
aA:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ae == 1) != 0 {
		goto aB
	}
aC:
	do = m.G1
	if do == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dy = m.G1
	if dy == 1 {
		g = c
		h = s
		i = t
		j = f
		k = o
		l = 3
		goto a
	}
	a9 = a8
	goto L
av:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	da = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = c9
	ad = da
	L = db
	goto aw
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a7
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	a8 = 0
	goto f
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ae = di
	goto ay
az:
	m.StepsLeft = b - 1
	Fn10672(m, K)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a7 = 0
		goto g
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	dm = Fn10676(m, K, ad, L)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dn = m.G1
	if dn == a6 {
		a7 = a6
		goto g
	}
	goto aC
aD:
	a8 = L
	goto f
M:
	dA = *(*int32)(unsafe.Add(a, _consts[41]))
	z = dA
	goto N
O:
	dC = m.G1
	if dC == 2 {
		goto aE
	}
	N = c
	ah = z
	ai = f
aF:
	dK = m.G1
	if dK == 2 {
		goto aG
	}
	aj = 0
aH:
	dR = m.G1
	ba = 0
	if base.B2i32(dR == ba)|base.B2i32(aj == ba) != 0 {
		goto aI
	}
aJ:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(aj == 1) != 0 {
		goto aK
	}
aL:
	dW = m.G1
	if dW == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d6 = m.G1
	if d6 == 1 {
		g = c
		h = z
		i = t
		j = f
		k = o
		l = 4
		goto a
	}
	goto P
aE:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(ag)))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	N = dH
	ah = dI
	ai = dJ
	goto aF
i:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = bc
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto h
aG:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aj = dQ
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10672(m, N)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bc = 0
		goto i
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	dU = Fn10676(m, N, ah, ai)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dV = m.G1
	if dV == bb {
		bc = bb
		goto i
	}
	goto aL
Q:
	O = 0
	d8 = m.G1
	if d8 == 2 {
		goto aM
	}
	al = c
	P = 3281
	am = O
	Q = 2319
	an = c
	bd = O
aN:
	ej = m.G1
	if ej == 2 {
		goto aO
	}
	ao = O
aP:
	eq = m.G1
	if eq == 0 {
		goto aQ
	}
	R = al
	aq = am
	A = bd
aR:
	es = m.G1
	if R != 0 {
		goto aS
	}
	be = 1
aT:
	ar = 0
	et = m.G1
	if base.B2i32(et == ar)|base.B2i32(ao == ar) != 0 {
		goto aU
	}
	bf = ar
aV:
	if bf != 0 {
		goto aW
	}
	as = aq
aX:
	ew = m.G1
	if ew == 0 {
		goto aY
	}
	at = R
	au = P
aZ:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(ao == 1) != 0 {
		goto a0
	}
a1:
	eA = m.G1
	if eA == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		g = c
		h = z
		i = t
		j = f
		k = o
		l = 5
		goto a
	}
	goto R
aM:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(u)))
	ee = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(u)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(u)+20))
	al = ed
	P = ee
	am = ef
	Q = eg
	an = eh
	bd = ei
	goto aN
k:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bm
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = A
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 24
	goto j
aO:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	ao = ep
	goto aP
aQ:
	er = m.G0
	p = er - 32
	m.G0 = p
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	R = base.B2i32(Q == ap)
	aq = ap
	A = p
	goto aR
aS:
	be = es
	goto aT
aU:
	bf = be
	goto aV
aW:
	bg = 0
	m.StepsLeft = b - 1
	eu = Fn8064(m, Q, an, bg, -1)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bj = R
		bk = P
		bl = aq
		bm = bg
		goto k
	}
	as = eu
	goto aX
aY:
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = bh
	at = A + 8
	au = bh
	goto aZ
a0:
	m.StepsLeft = b - 1
	ey = Fn11055(m, 5030, at, as, au)
	a = m.M
	b = m.StepsLeft
	bi = 1
	ez = m.G1
	if ez == bi {
		bj = at
		bk = au
		bl = as
		bm = bi
		goto k
	}
	goto a1
a2:
	m.G0 = A + 32
	goto j
S:
	m.StepsLeft = b
	return c
U:
	eN = *(*int32)(unsafe.Add(a, _consts[12]))
	S = eN
	goto V
W:
	m.StepsLeft = b - 1
	Fn5050(m, S, 25235328, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		g = S
		h = av
		i = aw
		j = ax
		k = ay
		l = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bo = 1
	eS = m.G1
	if eS == 2 {
		goto a3
	}
	U = T
	aE = bo
	aF = bo
a4:
	e0 = m.G1
	if e0 == 2 {
		goto a5
	}
	aG = 0
a6:
	e7 = m.G1
	bp = 0
	if base.B2i32(e7 == bp)|base.B2i32(aG == bp) != 0 {
		goto a7
	}
	aH = U
a8:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aG == 1) != 0 {
		goto a9
	}
ba:
	fc = m.G1
	if fc == 0 {
		goto bb
	}
bc:
	fm = m.G1
	if fm == 1 {
		g = T
		h = az
		i = aA
		j = aB
		k = aC
		l = 7
		goto a
	}
	goto aa
a3:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(aD)))
	eY = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	U = eX
	aE = eY
	aF = eZ
	goto a4
l:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bs
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = br
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto bc
a5:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	aG = e6
	goto a6
a7:
	m.StepsLeft = b - 1
	e8 = Fn10814(m, U, aE, aF)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		br = U
		bs = 0
		goto l
	}
	aH = e8
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn5224(m, aH)
	a = m.M
	b = m.StepsLeft
	bq = 1
	fb = m.G1
	if fb == bq {
		br = aH
		bs = bq
		goto l
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4906(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Y, Z, aa, ab, ac, q, ad, ae, af, ag, ah, c, h, r, K int32
	var w, ai, aj, ak, al, am, an, ao, g, ap, i, aq, E, L, N, O int32
	var d, f, e, ar, F, P, as, Q, at, au, av, R, aw, x, ax, S int32
	var ay, y, az, aA, T, aB, aC, s, t, u, aD, aE, aF, z, A, B int32
	var aG, aH, C, aI, aJ, aK, D, G, H, I, aL, aM, aN, U, V, W int32
	var X, aO, aP, J, aQ, aR, aS, j, k, l, n, o, aT, aU, aV, aW int32
	var aX, aY, v, aZ, a0, a1 int32
	p = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	c = l0
	h = l1
	r = p
	K = p
	w = p
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	g = p
h:
	ap = m.G1
	if ap != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	O = p
	d = r
	f = i
	e = w
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
n:
	as = m.G1
	Q = 0
	if base.B2i32(as == Q)|base.B2i32(g == Q) != 0 {
		goto o
	}
p:
	au = m.G1
	if au == 0 {
		goto q
	}
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	y = f
t:
	az = m.G1
	if az == 0 {
		goto u
	}
v:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
b:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	s = d
	t = y
	u = e
c:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	z = s
	A = t
	B = u
d:
	aG = m.G1
	if aG == 0 {
		goto B
	}
	C = c
C:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	D = C
	G = z
	H = A
	I = B
G:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	aN = m.G1
	if aN == 0 {
		goto J
	}
	U = D
	V = G
	W = H
	X = I
K:
	aO = m.G1
	if aO == 0 {
		goto L
	}
	J = U
M:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	aS = m.G1
	if aS == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c = ad
	h = ae
	r = ah
	K = af
	w = ag
	goto f
a:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 20
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto h
i:
	i = K
	goto j
k:
	if i != 0 {
		s = r
		t = i
		u = w
		goto c
	}
	if c&3 != 0 {
		s = r
		t = i
		u = w
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 12 {
		s = r
		t = i
		u = E
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+16)))
	N = L & -2
	O = N
	d = L
	f = N
	e = E
	goto l
m:
	F = O
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 27747312 {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if P != 0 {
		F = P
		goto Q
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5090(m, f, 27747312)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		j = c
		k = d
		l = f
		n = e
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	R = c + 20
	if d&1 == 0 {
		goto R
	}
	x = R
S:
	if x == 0 {
		z = d
		A = f
		B = e
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if ax == 10 {
		z = d
		A = f
		B = e
		goto d
	}
	if e&2048 != 0 {
		D = c
		G = d
		H = f
		I = e
		goto G
	}
	S = x + 24
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if ay != 10 {
		U = c
		V = d
		W = f
		X = e
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	y = base.B2i32(h == 0)
	goto t
R:
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	x = aw
	goto S
u:
	if y != 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5620(m, c, h)
	a = m.M
	b = m.StepsLeft
	T = 1
	aB = m.G1
	if aB == T {
		j = c
		k = d
		l = y
		n = e
		o = T
		goto a
	}
	goto b
x:
	m.StepsLeft = b
	return 2
y:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25212547)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		j = c
		k = s
		l = t
		n = u
		o = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aH = *(*int32)(unsafe.Add(a, _consts[12]))
	C = aH
	goto C
D:
	m.StepsLeft = b - 1
	Fn5050(m, C, 25212510, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		j = C
		k = z
		l = A
		n = B
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn5194(m, D)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		j = D
		k = G
		l = H
		n = I
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	J = aP
	goto M
N:
	m.StepsLeft = b - 1
	Fn5050(m, J, 25184739, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = J
		k = V
		l = W
		n = X
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4977(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, am, an, ao, ap, aq, u, ar, as, at, au, av, b, v, w, U int32
	var E, aw, ax, ay, az, aA, aB, aC, g, aD, j, aE, O, V, W, P int32
	var h, d, i, aF, F, Q, R, aG, X, aH, aI, Y, aJ, aK, Z, aL int32
	var f, aM, aa, ab, k, G, x, ac, ad, aN, aO, ae, aP, e, aQ, aR int32
	var aS, aT, af, aU, ag, ah, H, y, aV, l, z, A, B, C, aW, aX int32
	var aY, S, I, J, K, L, aZ, a0, N, a1, a2, a3, T, ai, aj, ak int32
	var al, a4, a5, a6, n, o, p, q, r, s, a7, a8, a9, ba, bb, bc int32
	var D, bd, be, bf int32
	t = 0
	am = m.G1
	if am == 2 {
		goto e
	}
	b = l0
	v = t
	w = t
	U = t
	E = t
f:
	aw = m.G1
	if aw == 2 {
		goto g
	}
	g = t
h:
	aD = m.G1
	if aD != 0 {
		goto i
	}
	j = base.B2i32(b == 0)
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	P = v
	h = w
	d = j
	i = E
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	R = P
n:
	aG = m.G1
	X = 0
	if base.B2i32(aG == X)|base.B2i32(g == X) != 0 {
		goto o
	}
p:
	aI = m.G1
	if aI == 0 {
		goto q
	}
	Y = R
r:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto s
	}
	Z = b + 20
	if h&1 == 0 {
		goto t
	}
	f = Z
u:
	if f == 0 {
		S = b
		I = f
		J = h
		K = d
		L = i
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM == 10 {
		S = b
		I = f
		J = h
		K = d
		L = i
		goto d
	}
	if i&2048 != 0 {
		T = b
		ai = f
		aj = h
		ak = d
		al = i
		goto v
	}
	aa = f + 20
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	k = f
	G = ab
	x = aa
	ac = base.B2i32(ab != 10)
w:
	if ac != 0 {
		goto x
	}
	ad = 1
y:
	if ad == 0 {
		H = b
		y = G
		goto b
	}
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	e = G
A:
	aQ = m.G1
	if aQ == 0 {
		goto B
	}
C:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	ag = b
	ah = e
G:
	H = ag
	y = ah
b:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	l = H
	z = k
	A = y
	B = d
	C = x
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	aY = m.G1
	if aY == 0 {
		goto K
	}
	S = l
	I = z
	J = A
	K = B
	L = C
d:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	N = S
M:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	T = N
	ai = I
	aj = J
	ak = K
	al = L
v:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	a6 = m.G1
	if a6 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	as = *(*int32)(unsafe.Add(a, uint32(u)+12))
	at = *(*int32)(unsafe.Add(a, uint32(u)+16))
	au = *(*int32)(unsafe.Add(a, uint32(u)+8))
	av = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b = ar
	v = av
	w = au
	U = as
	E = at
	goto f
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = s
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(D))) = n
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = r
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	m.StepsLeft = c
	return 0
g:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto h
i:
	j = U
	goto j
k:
	if j != 0 {
		l = b
		z = v
		A = w
		B = j
		C = E
		goto c
	}
	if b&3 != 0 {
		l = b
		z = v
		A = w
		B = j
		C = E
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&31 != 12 {
		l = b
		z = v
		A = w
		B = j
		C = O
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+16)))
	W = V & -2
	P = W
	h = V
	d = W
	i = O
	goto l
m:
	F = P
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if F == 27747312 {
		Y = F
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(F+52)))
	if Q != 0 {
		F = Q
		goto T
	}
	R = Q
	goto n
o:
	m.StepsLeft = c - 1
	Fn5090(m, d, 27747312)
	a = m.M
	c = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		n = b
		o = R
		p = h
		q = d
		r = i
		s = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	k = Y
	G = h
	x = i
	ac = d
	goto w
t:
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = aL
	goto u
x:
	ad = aJ
	goto y
z:
	m.StepsLeft = c - 1
	aO = Fn4976(m, b, k)
	a = m.M
	c = m.StepsLeft
	ae = 1
	aP = m.G1
	if aP == ae {
		n = b
		o = k
		p = G
		q = d
		r = x
		s = ae
		goto a
	}
	e = aO
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(x))) = e
	if e == 0 {
		H = b
		y = e
		goto b
	}
	if e&3 != 0 {
		H = b
		y = e
		goto b
	}
	goto C
D:
	m.StepsLeft = c - 1
	Fn5620(m, b, e)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		n = b
		o = k
		p = e
		q = d
		r = x
		s = 2
		goto a
	}
	goto E
F:
	af = k + 20
	aU = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = af
	ah = aU
	goto G
H:
	m.StepsLeft = c
	return y
I:
	m.StepsLeft = c - 1
	Fn5091(m, l, 25212547)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		n = l
		o = z
		p = A
		q = B
		r = C
		s = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = *(*int32)(unsafe.Add(a, _consts[12]))
	N = a0
	goto M
N:
	m.StepsLeft = c - 1
	Fn5050(m, N, 25212510, 0)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		n = N
		o = I
		p = J
		q = K
		r = L
		s = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = c - 1
	Fn5194(m, T)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		n = T
		o = ai
		p = aj
		q = ak
		r = al
		s = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aT, aU, aV, aW, aX, g, aY, aZ, a0, a1, a2, a3, a4, ak, c int32
	var N, O, n, al, o, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, am int32
	var A, p, be, an, ao, bf, ap, aq, P, e, f, bg, B, Q, R, bh int32
	var ar, bi, bj, as, bk, at, bl, h, bm, au, av, S, q, bn, T, bo int32
	var bp, bq, br, bs, C, bt, bu, bv, bw, i, D, aw, U, bx, by, bz int32
	var bA, bB, bC, bD, V, bE, bF, E, bG, ax, bH, bI, d, bJ, W, bK int32
	var bL, ay, bM, bN, az, bO, aA, aB, aC, bP, bQ, bR, bS, bT, bU, F int32
	var bV, bW, bX, X, aD, bY, Y, bZ, G, b0, Z, b1, b2, b3, b4, b5 int32
	var H, b6, b7, b8, b9, aa, ab, aE, aF, ca, cb, cc, cd, ce, cf, cg int32
	var ac, ch, ci, aG, cj, ad, r, ck, cl, I, cm, aH, aI, cn, co, J int32
	var cp, aJ, cq, aK, ae, cr, cs, aL, ct, aM, aN, cu, cv, cw, cx, cy int32
	var cz, K, cA, cB, cC, aO, cD, aP, cE, aQ, aR, aS, s, l, t, u int32
	var cF, cG, cH, af, ag, ah, ai, cI, cJ, aj, cK, cL, cM, v, w, x int32
	var y, z, cN, cO, cP, cQ, cR, cS, j, cT, cU, cV int32
	L = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	ak = l0
	c = l1
	N = l2
	O = l3
	n = l4
	al = L
	o = L
j:
	a5 = m.G1
	if a5 == 2 {
		goto k
	}
	k = L
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	A = ak
	p = al
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	P = A
	e = n
	f = o
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	R = P
r:
	bh = m.G1
	ar = 0
	if base.B2i32(bh == ar)|base.B2i32(k == ar) != 0 {
		goto s
	}
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	as = R
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	S = as
	q = c
x:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	Y = S
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	G = Y
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	aP = G
D:
	cE = m.G1
	if cE == 0 {
		goto E
	}
	s = aP
	l = q
	t = e
	u = f
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	af = s
	ag = l
	ah = t
	ai = u
e:
	cI = m.G1
	if cI == 0 {
		goto I
	}
	aj = af
J:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	cM = m.G1
	if cM == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = aY
	c = a4
	N = aZ
	O = a0
	n = a1
	al = a2
	o = a3
	goto j
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = z
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = y
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 28
	m.StepsLeft = b
	return 0
k:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto l
m:
	bd = m.G0
	am = bd - 16
	m.G0 = am
	A = base.B2i32(c == 0)
	p = am
	goto n
o:
	if A != 0 {
		s = A
		l = c
		t = n
		u = o
		goto b
	}
	an = c & 3
	if an != 0 {
		s = an
		l = c
		t = n
		u = o
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(ao&31 != 12)
	if ao&31 != 12 {
		s = bf
		l = c
		t = n
		u = o
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aq = ap & -2
	P = aq
	e = aq
	f = ap
	goto p
q:
	B = P
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27747312 {
		as = B
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if Q != 0 {
		B = Q
		goto N
	}
	R = Q
	goto r
s:
	m.StepsLeft = b - 1
	Fn5090(m, e, 27747312)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		v = R
		w = c
		x = e
		y = f
		z = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	at = c + 20
	if f&1 == 0 {
		goto O
	}
	h = at
P:
	bm = base.B2i32(h == 0)
	if h == 0 {
		af = bm
		ag = h
		ah = e
		ai = f
		goto e
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = base.B2i32(au == 10)
	if au == 10 {
		af = av
		ag = h
		ah = e
		ai = f
		goto e
	}
	S = av
	q = h
	goto x
O:
	bl = *(*int32)(unsafe.Add(a, uint32(at)))
	h = bl
	goto P
y:
	T = 0
	bo = m.G1
	if bo == 2 {
		goto Q
	}
	i = N
	D = O
	aw = T
	U = T
R:
	bx = m.G1
	if bx == 2 {
		goto S
	}
	V = T
T:
	bE = m.G1
	if bE == 0 {
		goto U
	}
	E = aw
V:
	bG = m.G1
	ax = 0
	if base.B2i32(bG == ax)|base.B2i32(V == ax) != 0 {
		goto W
	}
	d = E
X:
	bJ = m.G1
	if bJ != 0 {
		goto Y
	}
	W = base.B2i32(i <= 0)
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
ab:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(V == 1) != 0 {
		goto ac
	}
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
c:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	bY = m.G1
	if bY == aD {
		v = S
		w = q
		x = e
		y = f
		z = aD
		goto a
	}
	Y = X
	goto z
Q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i = bt
	D = bw
	aw = bu
	U = bv
	goto R
f:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aC
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aB
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	X = 0
	goto d
S:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	V = bD
	goto T
U:
	bF = *(*int32)(unsafe.Add(a, _consts[42]))
	E = bF
	goto V
W:
	m.StepsLeft = b - 1
	bH = Fn3978(m, E, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		aA = E
		aB = U
		aC = 0
		goto f
	}
	d = bH
	goto X
Y:
	W = U
	goto Z
aa:
	if W != 0 {
		goto c
	}
	if D == 0 {
		goto c
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3982(m, d, 0, i, D, d)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bM = m.G1
	if bM == ay {
		aA = d
		aB = W
		aC = ay
		goto f
	}
	goto ad
ae:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az&-4161537 | i<<15
	X = d
	goto d
af:
	X = d
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Y
	G = p + 12
	goto B
C:
	Z = 0
	b1 = m.G1
	if b1 == 2 {
		goto ag
	}
	aa = 1
	ab = G
	aE = Z
	aF = Z
ah:
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	ac = Z
aj:
	ch = m.G1
	if ch == 0 {
		goto ak
	}
	ad = aE
	r = aF
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	I = aa
an:
	cm = m.G1
	aH = 0
	if base.B2i32(cm == aH)|base.B2i32(ac == aH) != 0 {
		goto ao
	}
ap:
	co = m.G1
	if co == 0 {
		goto aq
	}
	J = I
ar:
	cp = m.G1
	if cp == 0 {
		goto as
	}
at:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(ac == 1) != 0 {
		goto au
	}
	aL = J
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		v = G
		w = q
		x = e
		y = f
		z = 2
		goto a
	}
	aP = aO
	goto D
ag:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aa = b6
	ab = b7
	aE = b9
	aF = b8
	goto ah
h:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aN
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ad
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aO = 0
	goto g
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ac = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	ci = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(ci+24)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[43])))
	ad = aG + 196828
	r = cj
	goto al
am:
	if r != 0 {
		J = aa
		goto ar
	}
	cl = *(*int32)(unsafe.Add(a, _consts[44]))
	I = cl
	goto an
ao:
	aI = 0
	m.StepsLeft = b - 1
	Fn5050(m, I, 25220165, aI)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aM = I
		aN = aI
		goto h
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45]))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ
	goto at
au:
	aK = 0
	ae = 1
	m.StepsLeft = b - 1
	cr = Fn4834(m, r, J, ab, aK, aK, ae)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == ae {
		aM = J
		aN = ae
		goto h
	}
	aL = cr
	goto av
aw:
	aO = aL
	goto g
E:
	aQ = q + 24
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if aR != 10 {
		goto ax
	}
	aS = 2
ay:
	m.G0 = p + 16
	m.StepsLeft = b
	return aS
ax:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 10
	aS = aR
	goto ay
F:
	m.StepsLeft = b - 1
	Fn5091(m, l, 25212547)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		v = s
		w = l
		x = t
		y = u
		z = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aj = cJ
	goto J
K:
	m.StepsLeft = b - 1
	Fn5050(m, aj, 25212510, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		v = aj
		w = ag
		x = ah
		y = ai
		z = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, ct, cu, cv, cw, cx, f, cy, cz, cA, cB, cC, cD, cE, P, r int32
	var s, an, bc, bd, be, cF, cG, cH, cI, cJ, cK, cL, n, cM, cN, ao int32
	var c, t, o, cO, u, cP, bf, bg, g, cQ, cR, cS, cT, cU, v, cV int32
	var cW, cX, cY, cZ, ap, aq, bh, bi, bj, c0, c1, c2, c3, c4, c5, c6 int32
	var ar, c7, c8, bk, as, at, c9, bl, bm, bn, bo, p, au, av, aw, bp int32
	var da, bq, db, ax, br, Q, ay, az, w, aA, dc, bs, bt, dd, de, R int32
	var df, x, dg, bu, dh, bv, di, bw, bx, dj, dk, dl, dm, dn, do, y int32
	var dp, dq, dr, by, ds, aB, dt, bz, e, du, bA, d, z, dv, S, A int32
	var dw, B, dx, dy, dz, dA, dB, h, dC, dD, dE, dF, dG, dH, dI, aC int32
	var C, aD, bB, bC, T, U, dJ, dK, dL, dM, dN, dO, dP, V, dQ, dR int32
	var bD, W, X, dS, dT, Y, dU, bE, bF, dV, dW, D, dX, bG, Z, dY int32
	var bH, dZ, bI, d0, i, d1, bJ, d2, bK, aE, aF, d3, d4, d5, aG, d6 int32
	var aH, aI, aJ, aK, aL, d7, d8, d9, ea, eb, ec, j, ed, ee, ef, bL int32
	var bM, eg, aa, eh, aM, aN, ei, bN, ab, bO, ac, aO, ej, ad, bP, ae int32
	var E, af, ek, k, el, em, en, eo, ep, F, eq, er, es, et, eu, aP int32
	var aQ, bQ, bR, bS, ev, ew, ex, ey, ez, eA, eB, aR, eC, eD, bT, aS int32
	var aT, eE, bU, bV, bW, bX, q, aU, aV, aW, bY, eF, bZ, eG, aX, b0 int32
	var ag, aY, aZ, G, a0, eH, b1, b2, eI, eJ, ah, eK, H, eL, b3, eM int32
	var b4, eN, b5, b6, eO, eP, eQ, eR, eS, eT, I, eU, eV, eW, b7, eX int32
	var b8, eY, ai, eZ, a1, b9, e0, ca, e1, cb, a2, aj, a3, a4, e2, ak int32
	var a5, a6, a7, e3, cc, e4, e5, e6, e7, e8, cd, e9, fa, a8, ce, fb int32
	var fc, fd, fe, ff, fg, fh, cf, fi, fj, al, fk, a9, ba, fl, cg, fm int32
	var fn, fo, fp, fq, fr, fs, ft, ch, fu, fv, fw, fx, fy, ci, cj, ck int32
	var cl, fz, cm, fA, fB, fC, fD, fE, fF, fG, cn, fH, fI, fJ, fK, fL int32
	var fM, fN, co, fO, fP, cp, cq, bb, fQ, cr, fR, fS, fT, fU, fV, fW int32
	var fX, cs, fY, fZ, f0, f1, f2, f3, f4, J, K, L, N, O, f5, f6 int32
	var f7, f8, f9, ga, l, gb, gc, gd int32
	am = 0
	ct = m.G1
	if ct == 2 {
		goto l
	}
	P = l0
	r = l1
	s = l2
	an = l3
	bc = l4
	bd = am
	be = am
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	n = am
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	c = bc
	t = bd
	o = be
q:
	cO = m.G1
	if cO == 0 {
		goto r
	}
	u = P
s:
	cP = m.G1
	bf = 0
	if base.B2i32(cP == bf)|base.B2i32(n == bf) != 0 {
		goto t
	}
	aB = s
u:
	dt = m.G1
	if dt == 0 {
		a2 = u
		aj = aB
		a3 = c
		a4 = t
		goto v
	}
	bz = u
	e = aB
w:
	du = m.G1
	if du == 0 {
		goto x
	}
	d = bz
	z = t
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	S = c
	A = z
A:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	aa = S
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	aM = aa
	aN = A
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
	bO = aM
G:
	ac = bO
	aO = aN
H:
	ej = m.G1
	if ej == 0 {
		goto I
	}
	bP = e
J:
	ae = bP
	E = ac
	af = aO
e:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
	b8 = ae
L:
	eY = m.G1
	if eY == 0 {
		goto M
	}
	cb = d
N:
	a2 = cb
	aj = b8
	a3 = E
	a4 = af
v:
	e2 = m.G1
	if e2 == 0 {
		goto O
	}
	ak = a2
	a5 = aj
	a6 = a3
	a7 = a4
P:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
R:
	fy = m.G1
	if fy == 0 {
		goto S
	}
	ci = ak
	cj = a5
	ck = a6
	cl = a7
T:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(n == 4) != 0 {
		goto U
	}
V:
	f4 = m.G1
	if f4 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 28
	cx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = cy
	r = cE
	s = cz
	an = cA
	bc = cB
	bd = cC
	be = cD
	goto m
a:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = O
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = o
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 28
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	n = cL
	goto o
p:
	cN = m.G0
	ao = cN - 16
	m.G0 = ao
	c = ao
	t = base.B2i32(s != 1)
	o = ao
	goto q
r:
	if t != 0 {
		bz = P
		e = s
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	u = c + 8
	goto s
t:
	bg = 2
	g = 0
	cQ = m.G1
	if cQ == bg {
		goto X
	}
	ap = bg
	aq = u
	bh = g
	bi = g
	bj = g
Y:
	c0 = m.G1
	if c0 == 2 {
		goto Z
	}
	ar = g
aa:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	bo = g
	p = bh
	au = bi
	av = g
	aw = bj
	bp = g
ac:
	da = m.G1
	if da == 0 {
		goto ad
	}
	aA = p
ae:
	dc = m.G1
	bs = 0
	if base.B2i32(dc == bs)|base.B2i32(ar == bs) != 0 {
		goto af
	}
ag:
	de = m.G1
	if de == 0 {
		goto ah
	}
	R = aA
ai:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ar == 1) != 0 {
		goto aj
	}
	bv = R
ak:
	di = m.G1
	if di == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		J = u
		K = s
		L = c
		N = t
		O = 0
		goto a
	}
	aB = by
	goto u
X:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ap = cV
	aq = cW
	bh = cX
	bi = cZ
	bj = cY
	goto Y
g:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bx
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = au
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 20
	by = 0
	goto f
Z:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ar = c6
	goto aa
ab:
	c8 = m.G0
	bk = 16
	as = c8 - bk
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	c9 = *(*int32)(unsafe.Add(a, uint32(at+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(c9+bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bm & 2147418113
	bo = base.B2i32(bn == 858980353)
	p = bl
	au = at
	av = bn
	aw = as
	bp = bm
	goto ac
ad:
	if bo != 0 {
		w = p
		goto b
	}
	if av == 1145307137 {
		w = p
		goto b
	}
	if bp&2 == 0 {
		goto am
	}
	Q = p
	ay = av
an:
	if ay == 858980353 {
		w = Q
		goto b
	}
	if ay == 1145307137 {
		w = Q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(Q-4)))
	if az != 0 {
		R = az
		goto ai
	}
	w = az
b:
	aA = w
	goto ae
am:
	bq = p
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	ax = db & -4
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	if br&2 == 0 {
		bq = ax
		goto ao
	}
	Q = ax
	ay = br & 2147418113
	goto an
af:
	bt = 0
	m.StepsLeft = b - 1
	Fn10835(m, 25235191, 2, bt)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bw = aA
		bx = bt
		goto g
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	x = 0
	m.StepsLeft = b - 1
	dg = Fn11046(m, au, R, ap, aq, x, x, x, x, x)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dh = m.G1
	if dh == bu {
		bw = R
		bx = bu
		goto g
	}
	bv = dg
	goto ak
al:
	m.G0 = aw + 16
	by = bv
	goto f
x:
	bA = e + 1
	d = bA
	z = base.B2i32(uint32(bA) < 256)
	goto y
z:
	if z != 0 {
		aM = c
		aN = z
		goto E
	}
	if 1073741824 <= uint32(d) {
		ak = d
		a5 = e
		a6 = c
		a7 = z
		goto P
	}
	S = o + 4
	A = d << 2
	goto A
B:
	B = 0
	dx = m.G1
	if dx == 2 {
		goto ap
	}
	aC = S
	C = A
	aD = 1
	bB = B
	bC = B
	T = B
	U = B
aq:
	dJ = m.G1
	if dJ == 2 {
		goto ar
	}
	V = B
as:
	dQ = m.G1
	if dQ == 0 {
		goto at
	}
	W = bB
	X = bC
au:
	dS = m.G1
	if dS == 0 {
		goto av
	}
	Y = aC
aw:
	dU = m.G1
	bE = 0
	if base.B2i32(dU == bE)|base.B2i32(V == bE) != 0 {
		goto ax
	}
ay:
	dW = m.G1
	if dW == 0 {
		goto az
	}
	D = Y
aA:
	dX = m.G1
	if dX == 0 {
		goto aB
	}
	Z = W
aC:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(V == 1) != 0 {
		goto aD
	}
	i = Z
aE:
	d1 = m.G1
	if d1 == 0 {
		goto aF
	}
	aE = T
	aF = U
aG:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(V == 2) != 0 {
		goto aH
	}
	aG = D
aI:
	d6 = m.G1
	if d6 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bM = 1
	eg = m.G1
	if eg == bM {
		J = d
		K = e
		L = S
		N = A
		O = bM
		goto a
	}
	aa = bL
	goto C
ap:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 28
	dB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	dD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dH = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aC = dC
	C = dI
	aD = dD
	bB = dE
	bC = dF
	T = dG
	U = dH
	goto aq
d:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aL
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aK
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 28
	bL = 0
	goto h
ar:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	V = dP
	goto as
at:
	dR = m.G0
	bD = dR - 16
	m.G0 = bD
	W = base.B2i32(0 <= C)
	X = bD
	goto au
av:
	if W != 0 {
		D = aC
		goto aA
	}
	dT = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = dT
	goto aw
ax:
	bF = 0
	m.StepsLeft = b - 1
	Fn5050(m, Y, 25356822, bF)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		aH = Y
		aI = W
		aJ = T
		aK = U
		aL = bF
		goto d
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	bG = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bG
	Z = bG
	goto aC
aD:
	bH = 0
	m.StepsLeft = b - 1
	dZ = Fn5612(m, Z, bH, 32794, 1610612736, bH, 16)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d0 = m.G1
	if d0 == bI {
		aH = D
		aI = Z
		aJ = T
		aK = U
		aL = bI
		goto d
	}
	i = dZ
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5622(m, i)
	a = m.M
	b = m.StepsLeft
	bJ = i + 12
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(bJ))) = uint8(d2)
	bK = i + 4
	*(*int64)(unsafe.Add(a, uint32(bK))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	aE = bJ
	aF = bK
	goto aG
aH:
	m.StepsLeft = b - 1
	d4 = Fn5789(m, C)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aH = D
		aI = i
		aJ = aE
		aK = aF
		aL = 2
		goto d
	}
	aG = d4
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = C
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(aD)
	m.G0 = X + 16
	bL = aG
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
	ac = aa
	aO = A
	goto H
F:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bN
	ab = aM - (d<<2+15)&-16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = r
	if e <= bN {
		ae = e
		E = ab
		af = aN
		goto e
	}
	bO = ab
	goto G
I:
	ad = e << 2
	if ad == 0 {
		ae = ad
		E = ac
		af = aO
		goto e
	}
	base.MemoryCopy(m, ac+4, an, ad)
	bP = ad
	goto J
K:
	k = 0
	el = m.G1
	if el == 2 {
		goto aK
	}
	aP = d
	aQ = E
	bQ = k
	bR = k
	bS = k
aL:
	ev = m.G1
	if ev == 2 {
		goto aM
	}
	aR = k
aN:
	eC = m.G1
	if eC == 0 {
		goto aO
	}
	bX = k
	q = bQ
	aU = bR
	aV = k
	aW = bS
	bY = k
aP:
	eF = m.G1
	if eF == 0 {
		goto aQ
	}
	a0 = q
aR:
	eH = m.G1
	b1 = 0
	if base.B2i32(eH == b1)|base.B2i32(aR == b1) != 0 {
		goto aS
	}
aT:
	eJ = m.G1
	if eJ == 0 {
		goto aU
	}
	ah = a0
aV:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aR == 1) != 0 {
		goto aW
	}
	b4 = ah
aX:
	eN = m.G1
	if eN == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eX = m.G1
	if eX == 1 {
		J = d
		K = ae
		L = E
		N = af
		O = 2
		goto a
	}
	b8 = b7
	goto L
aK:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 20
	ep = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	er = *(*int32)(unsafe.Add(a, uint32(F)+4))
	es = *(*int32)(unsafe.Add(a, uint32(F)+8))
	et = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aP = eq
	aQ = er
	bQ = es
	bR = eu
	bS = et
	goto aL
j:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = b6
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aP
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aU
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	b7 = 0
	goto i
aM:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aR = eB
	goto aN
aO:
	eD = m.G0
	bT = 16
	aS = eD - bT
	m.G0 = aS
	aT = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = aT
	eE = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	bU = *(*int32)(unsafe.Add(a, uint32(eE+bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = bV & 2147418113
	bX = base.B2i32(bW == 858980353)
	q = bU
	aU = aT
	aV = bW
	aW = aS
	bY = bV
	goto aP
aQ:
	if bX != 0 {
		G = q
		goto c
	}
	if aV == 1145307137 {
		G = q
		goto c
	}
	if bY&2 == 0 {
		goto aZ
	}
	ag = q
	aY = aV
a0:
	if aY == 858980353 {
		G = ag
		goto c
	}
	if aY == 1145307137 {
		G = ag
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag-4)))
	if aZ != 0 {
		ah = aZ
		goto aV
	}
	G = aZ
c:
	a0 = G
	goto aR
aZ:
	bZ = q
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bZ-4)))
	aX = eG & -4
	b0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if b0&2 == 0 {
		bZ = aX
		goto a1
	}
	ag = aX
	aY = b0 & 2147418113
	goto a0
aS:
	b2 = 0
	m.StepsLeft = b - 1
	Fn10835(m, 25235191, 2, b2)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		b5 = a0
		b6 = b2
		goto j
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	H = 0
	m.StepsLeft = b - 1
	eL = Fn11046(m, aU, ah, aP, aQ, H, H, H, H, H)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eM = m.G1
	if eM == b3 {
		b5 = ah
		b6 = b3
		goto j
	}
	b4 = eL
	goto aX
aY:
	m.G0 = aW + 16
	b7 = b4
	goto i
M:
	ai = o + 4
	eZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if eZ == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if a1 == b9 {
		goto k
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ca = a1 + 4
	e1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(ca))) = 0
	m.StepsLeft = b - 1
	Fn5814(m, e1, e0)
	a = m.M
	b = m.StepsLeft
k:
	cb = ai
	goto N
O:
	if aj == 10 {
		ci = a2
		cj = aj
		ck = a3
		cl = a4
		goto T
	}
	m.G0 = o + 16
	m.StepsLeft = b
	return 2
Q:
	cc = 0
	e4 = m.G1
	if e4 == 2 {
		goto a2
	}
	a8 = ak
	ce = cc
a3:
	fb = m.G1
	if fb == 2 {
		goto a4
	}
	cf = cc
a5:
	fi = m.G1
	if fi == 0 {
		goto a6
	}
	a9 = a8
	ba = ce
a7:
	fl = m.G1
	cg = 0
	if base.B2i32(fl == cg)|base.B2i32(cf == cg) != 0 {
		goto a8
	}
a9:
	fn = m.G1
	if fn == 0 {
		goto ba
	}
bb:
	fx = m.G1
	if fx == 1 {
		J = ak
		K = a5
		L = a6
		N = a7
		O = 3
		goto a
	}
	goto R
a2:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 8
	e8 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	fa = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	a8 = e9
	ce = fa
	goto a3
bc:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = a9
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = ba
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	goto bb
a4:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	cf = fh
	goto a5
a6:
	fj = m.G0
	al = fj - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al))) = a8
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 4
	fk = *(*int32)(unsafe.Add(a, _consts[12]))
	a9 = fk
	ba = al
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5050(m, a9, 25349995, ba)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bc
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cm = 0
	fA = m.G1
	if fA == 2 {
		goto bd
	}
	cn = cm
be:
	fH = m.G1
	if fH == 2 {
		goto bf
	}
	co = cm
bg:
	fO = m.G1
	if fO == 0 {
		goto bh
	}
	bb = cn
bi:
	fQ = m.G1
	cr = 0
	if base.B2i32(fQ == cr)|base.B2i32(co == cr) != 0 {
		goto bj
	}
bk:
	fS = m.G1
	if fS == 0 {
		goto bl
	}
bm:
	f3 = m.G1
	if f3 == 1 {
		J = ci
		K = cj
		L = ck
		N = cl
		O = 4
		goto a
	}
	goto V
bd:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cn = fG
	goto be
bn:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cs = 4
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + cs
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = bb
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + cs
	goto bm
bf:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	co = fN
	goto bg
bh:
	fP = m.G0
	cp = fP - 16
	m.G0 = cp
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = cq
	bb = cq
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn11149(m, bb, 2)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		goto bn
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5317(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cC, cD, cE, cF, cG, t, cH, cI, cJ, cK, cL, P, br, bs, av int32
	var u, cM, cN, cO, cP, cQ, cR, cS, e, cT, bt, bu, Q, c, cU, bv int32
	var h, cV, cW, cX, cY, cZ, R, c0, c1, c2, c3, i, bw, bx, by, c4 int32
	var c5, c6, c7, c8, c9, da, bz, db, dc, aw, S, dd, de, bA, bB, bC int32
	var bD, T, ax, ay, bE, df, U, dg, dh, bF, v, V, di, bG, dj, bH int32
	var dk, dl, az, dm, bI, dn, do, dp, bJ, aA, dq, dr, ds, dt, du, dv int32
	var dw, W, dx, dy, dz, bK, dA, j, dB, aB, dC, dD, w, dE, dF, X int32
	var dG, dH, dI, dJ, dK, x, dL, dM, dN, dO, dP, aC, Y, bL, aD, bM int32
	var dQ, dR, dS, dT, dU, dV, dW, aE, dX, bN, aF, aG, aH, dY, bO, dZ int32
	var d0, k, d1, bP, d2, d3, bQ, aI, d4, bR, d5, d6, bS, bT, bU, d7 int32
	var d8, d9, ea, eb, ec, y, ed, ee, ef, bV, bW, eg, aJ, eh, z, ei int32
	var bX, ej, aK, ek, aL, aM, el, em, aN, en, bY, Z, aa, eo, aO, ep int32
	var bZ, A, aP, ab, B, eq, C, b0, ac, er, aQ, D, es, aR, b1, et int32
	var eu, aS, b2, ev, ew, aT, b3, ex, ey, b4, ad, ez, aU, aV, ae, af int32
	var ag, eA, ah, eB, eC, eD, eE, eF, E, eG, eH, eI, eJ, eK, aW, ai int32
	var b5, aX, b6, eL, eM, eN, eO, eP, eQ, eR, aY, eS, b7, aZ, a0, a1 int32
	var eT, b8, eU, eV, l, eW, b9, eX, eY, ca, a2, eZ, cb, e0, e1, cc int32
	var cd, ce, e2, e3, e4, e5, e6, e7, F, e8, e9, fa, cf, fb, a3, fc int32
	var aj, ak, al, fd, fe, am, ff, an, fg, fh, fi, fj, fk, G, fl, fm int32
	var fn, fo, fp, a4, ao, cg, a5, ch, fq, fr, fs, ft, fu, fv, fw, a6 int32
	var fx, ci, a7, a8, a9, fy, cj, fz, fA, n, fB, ck, fC, fD, cl, ba int32
	var fE, cm, fF, fG, cn, co, cp, fH, fI, fJ, fK, fL, fM, H, fN, fO int32
	var fP, cq, fQ, cr, f, I, ap, fR, fS, cs, ct, fT, J, fU, fV, fW int32
	var fX, fY, K, fZ, f0, f1, f2, f3, d, bb, cu, bc, bd, f4, f5, f6 int32
	var f7, f8, f9, ga, aq, gb, gc, be, g, gd, cv, ge, gf, ar, gg, cw int32
	var bf, as, gh, gi, cx, gj, cy, gk, gl, gm, cz, gn, at, au, L, gp int32
	var bg, gq, gr, bh, gs, bi, bj, cA, gt, gu, bk, bl, gv, cB, gw, gx int32
	var gy, bm, bn, bo, bp, bq, gz, gA, gB, gC, gD, gE, N, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, gN, o, p, q, r, gO, gP, gQ, gR, gS, gT int32
	var O, gU, gV, gW int32
	_, _ = gw, gL
	s = 0
	cC = m.G1
	if cC == 2 {
		goto s
	}
	P = l0
	br = s
	bs = s
	av = s
	u = s
t:
	cM = m.G1
	if cM == 2 {
		goto u
	}
	e = s
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	Q = br
	c = bs
x:
	cU = m.G1
	bv = 0
	if base.B2i32(cU == bv)|base.B2i32(e == bv) != 0 {
		goto y
	}
	j = Q
z:
	dB = m.G1
	if dB != 0 {
		goto A
	}
	aB = base.B2i32(j == 2)
B:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	w = aB
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	aJ = j
H:
	eh = m.G1
	if eh == 0 {
		f = aJ
		I = w
		ap = u
		goto f
	}
	z = aJ
I:
	ei = m.G1
	if ei == 0 {
		goto J
	}
	ab = w
	B = u
K:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	ae = z
	af = ab
	ag = B
M:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	a3 = ae
O:
	fc = m.G1
	if fc == 0 {
		f = a3
		I = af
		ap = ag
		goto f
	}
	aj = a3
	ak = af
	al = ag
g:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	am = aj
Q:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 3) != 0 {
		goto R
	}
	cr = am
S:
	f = cr
	I = ak
	ap = al
f:
	fR = m.G1
	fS = m.G1
	if fS != 0 {
		goto T
	}
	if f == 2 {
		goto b
	}
	cs = base.B2i32(P != 2)
U:
	if cs != 0 {
		goto V
	}
	ct = 1
W:
	if ct != 0 {
		goto X
	}
Y:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
b:
	gN = m.G1
	if gN == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
s:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(t)))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	P = cH
	br = cK
	bs = cL
	av = cI
	u = cJ
	goto t
a:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = r
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = q
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 20
	m.StepsLeft = b
	return
u:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	e = cS
	goto v
w:
	bt = m.G0
	bu = bt + -64
	m.G0 = bu
	Q = bt + -8
	c = bu
	goto x
y:
	h = 0
	cV = m.G1
	if cV == 2 {
		goto ac
	}
	i = Q
	bw = h
	bx = h
	by = h
ad:
	c4 = m.G1
	if c4 == 2 {
		goto ae
	}
	bz = h
af:
	db = m.G1
	if db == 0 {
		goto ag
	}
	bD = h
	T = bw
	ax = bx
	ay = by
	bE = h
ah:
	df = m.G1
	if df == 0 {
		goto ai
	}
	v = T
	V = ay
aj:
	di = m.G1
	if v != 0 {
		goto ak
	}
	bG = 1
al:
	if bG != 0 {
		goto am
	}
	bI = v
an:
	dn = m.G1
	if dn == 0 {
		goto ao
	}
	bJ = bI
ap:
	aA = bJ
h:
	dq = m.G1
	if dq == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		o = Q
		p = av
		q = u
		r = 0
		goto a
	}
	j = bK
	goto z
ac:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	i = c0
	bw = c2
	bx = c3
	by = c1
	goto ad
ar:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = i
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ax
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	bK = 0
	goto i
ae:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bz = da
	goto af
ag:
	dc = m.G0
	aw = dc - 16
	m.G0 = aw
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = S
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	de = *(*int32)(unsafe.Add(a, uint32(S+4)))
	bA = 2
	bB = dd + de<<(uint(bA)%32)
	bC = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bD = bB
	T = bA
	ax = aw
	ay = bC
	bE = base.B2i32(uint32(bB) <= uint32(bC))
	goto ah
ai:
	if bE == 0 {
		goto as
	}
at:
	if i == 0 {
		aA = T
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aA = T
	goto h
au:
	v = base.B2i32(i == 0)
	V = U
	goto aj
as:
	U = ay
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(U+16)))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if dh&128 == 0 {
		goto au
	}
	bF = U + 28
	if uint32(bF) < uint32(bD) {
		U = bF
		goto av
	}
	goto at
ak:
	bG = di
	goto al
am:
	dj = m.G1
	bH = 0
	if base.B2i32(dj == bH)|base.B2i32(bz == bH) != 0 {
		goto aw
	}
	az = v
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
az:
	bI = az
	goto an
aw:
	m.StepsLeft = b - 1
	dk = Fn11390(m, V)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto ar
	}
	az = dk
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	goto az
ao:
	do = *(*int32)(unsafe.Add(a, uint32(V+8)))
	m.StepsLeft = b - 1
	dp = Fn7123(m, do)
	a = m.M
	b = m.StepsLeft
	bJ = dp
	goto ap
aq:
	m.G0 = ax + 16
	bK = aA
	goto i
A:
	aB = av
	goto B
C:
	if aB != 0 {
		goto b
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	w = dD
	goto D
E:
	if w != 0 {
		z = j
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto F
G:
	X = 0
	dG = m.G1
	if dG == 2 {
		goto aA
	}
	aC = 25384253
	Y = c
	bL = X
	aD = X
	bM = X
aB:
	dQ = m.G1
	if dQ == 2 {
		goto aC
	}
	aE = X
aD:
	dX = m.G1
	if dX == 0 {
		goto aE
	}
	aG = bL
	aH = bM
aF:
	dY = m.G1
	bO = 0
	if base.B2i32(dY == bO)|base.B2i32(aE == bO) != 0 {
		goto aG
	}
	k = aG
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	aI = aD
aJ:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aE == 1) != 0 {
		goto aK
	}
aL:
	d6 = m.G1
	if d6 == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bW = 1
	eg = m.G1
	if eg == bW {
		o = j
		p = w
		q = u
		r = bW
		goto a
	}
	aJ = bV
	goto H
aA:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	dM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aC = dL
	Y = dP
	bL = dM
	aD = dN
	bM = dO
	goto aB
k:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bU
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aC
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aH
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 20
	bV = 0
	goto j
aC:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aE = dW
	goto aD
aE:
	bN = m.G0
	aF = bN - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = Y
	aG = bN
	aH = aF
	goto aF
aG:
	m.StepsLeft = b - 1
	dZ = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		bS = aG
		bT = aD
		bU = 0
		goto k
	}
	k = dZ
	goto aH
aI:
	bP = k + 16
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if d2&32 != 0 {
		goto aN
	}
	bQ = bP
aO:
	aI = bQ
	goto aJ
aN:
	d3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = d3
	goto aO
aK:
	m.StepsLeft = b - 1
	Fn9376(m, k, aI, aC, Y)
	a = m.M
	b = m.StepsLeft
	bR = 1
	d5 = m.G1
	if d5 == bR {
		bS = k
		bT = aI
		bU = bR
		goto k
	}
	goto aL
aM:
	m.G0 = aH + 16
	bV = k
	goto j
J:
	bX = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bX
	ej = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	aK = *(*int32)(unsafe.Add(a, uint32(ej+16)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ek&2 == 0 {
		goto aP
	}
	bY = aK
aQ:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(bY-8)))
	if aa == Z {
		A = Z
		goto c
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aa)))
	switch int32(uint32(eo)>>12)&31 - 2 {
	case 0:
		goto aR
	default:
		A = Z
	case 4:
		goto aS
	}
c:
	aP = A
aT:
	ab = aP
	B = base.B2i32(aP == 0)
	goto K
aP:
	aL = aK
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL-8)))
	if aM != 0 {
		goto aV
	}
aW:
	em = *(*int32)(unsafe.Add(a, uint32(aL-4)))
	aN = em & -4
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if en&2 == 0 {
		aL = aN
		goto aU
	}
	bY = aN
	goto aQ
aV:
	el = *(*int32)(unsafe.Add(a, uint32(aM)))
	if el&126976 == 24576 {
		A = aM
		goto c
	}
	goto aW
aR:
	aO = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if aO == 0 {
		A = Z
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aO)))
	if ep&126976 == 24576 {
		goto aX
	}
	bZ = 0
aY:
	A = bZ
	goto c
aS:
	aP = aa
	goto aT
aX:
	bZ = aO
	goto aY
L:
	if B != 0 {
		aj = z
		ak = ab
		al = B
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if C == 0 {
		aj = z
		ak = C
		al = B
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ac = 0
	er = m.G0
	aQ = er - 16
	if 174 < uint32(C) {
		goto aZ
	}
	D = C
a0:
	if D == 0 {
		aU = ac
		goto l
	}
	es = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(es) <= uint32(D) {
		aU = ac
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = aR
	b1 = aR + 20
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aR+16))))
	if et&1 == 0 {
		goto a1
	}
	aS = b1
a2:
	b2 = int32(uint32(D) >> 9)
	ev = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(ev) <= uint32(b2) {
		ad = ac
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aT = *(*int32)(unsafe.Add(a, uint32(ew+b2<<2)))
	if aT == 0 {
		ad = ac
		goto m
	}
	b3 = aT + 20
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aT+16))))
	if ex&1 == 0 {
		goto a3
	}
	b4 = b3
a4:
	ad = b4 + D&511<<3 + 8
m:
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aQ + 12
	if ad == 0 {
		goto a5
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	aU = ez
l:
	aV = aU
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = z
	ae = c + 32
	af = aV
	ag = b0
	goto M
aZ:
	D = int32(uint32(C) >> 4)
	goto a0
a1:
	eu = *(*int32)(unsafe.Add(a, uint32(b1)))
	aS = eu
	goto a2
a3:
	ey = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = ey
	goto a4
a5:
	aV = 0
	goto a6
N:
	ah = 0
	eB = m.G1
	if eB == 2 {
		goto a7
	}
	aW = 25384192
	ai = ae
	b5 = ah
	aX = ah
	b6 = ah
a8:
	eL = m.G1
	if eL == 2 {
		goto a9
	}
	aY = ah
ba:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	a0 = b5
	a1 = b6
bc:
	eT = m.G1
	b8 = 0
	if base.B2i32(eT == b8)|base.B2i32(aY == b8) != 0 {
		goto bd
	}
	l = a0
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	a2 = aX
bg:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aY == 1) != 0 {
		goto bh
	}
bi:
	e1 = m.G1
	if e1 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fb = m.G1
	if fb == 1 {
		o = ae
		p = af
		q = ag
		r = 2
		goto a
	}
	a3 = cf
	goto O
a7:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 20
	eF = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(E)))
	eH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(E)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aW = eG
	ai = eK
	b5 = eH
	aX = eI
	b6 = eJ
	goto a8
o:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = ce
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a1
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	cf = 0
	goto n
a9:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	aY = eR
	goto ba
bb:
	b7 = m.G0
	aZ = b7 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = ai
	a0 = b7
	a1 = aZ
	goto bc
bd:
	m.StepsLeft = b - 1
	eU = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		cc = a0
		cd = aX
		ce = 0
		goto o
	}
	l = eU
	goto be
bf:
	b9 = l + 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if eX&32 != 0 {
		goto bk
	}
	ca = b9
bl:
	a2 = ca
	goto bg
bk:
	eY = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = eY
	goto bl
bh:
	m.StepsLeft = b - 1
	Fn9376(m, l, a2, aW, ai)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e0 = m.G1
	if e0 == cb {
		cc = l
		cd = a2
		ce = cb
		goto o
	}
	goto bi
bj:
	m.G0 = a1 + 16
	cf = l
	goto n
P:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aj
	fe = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fe
	am = c + 16
	goto Q
R:
	an = 0
	fg = m.G1
	if fg == 2 {
		goto bm
	}
	a4 = 25384182
	ao = am
	cg = an
	a5 = an
	ch = an
bn:
	fq = m.G1
	if fq == 2 {
		goto bo
	}
	a6 = an
bp:
	fx = m.G1
	if fx == 0 {
		goto bq
	}
	a8 = cg
	a9 = ch
br:
	fy = m.G1
	cj = 0
	if base.B2i32(fy == cj)|base.B2i32(a6 == cj) != 0 {
		goto bs
	}
	n = a8
bt:
	fB = m.G1
	if fB == 0 {
		goto bu
	}
	ba = a5
bv:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(a6 == 1) != 0 {
		goto bw
	}
bx:
	fG = m.G1
	if fG == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fQ = m.G1
	if fQ == 1 {
		o = am
		p = ak
		q = al
		r = 3
		goto a
	}
	cr = cq
	goto S
bm:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 20
	fk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	fm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(G)+16))
	fp = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = fl
	ao = fp
	cg = fm
	a5 = fn
	ch = fo
	goto bn
q:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cp
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a9
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 20
	cq = 0
	goto p
bo:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	a6 = fw
	goto bp
bq:
	ci = m.G0
	a7 = ci - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = ao
	a8 = ci
	a9 = a7
	goto br
bs:
	m.StepsLeft = b - 1
	fz = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		cn = a8
		co = a5
		cp = 0
		goto q
	}
	n = fz
	goto bt
bu:
	ck = n + 16
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if fC&32 != 0 {
		goto bz
	}
	cl = ck
bA:
	ba = cl
	goto bv
bz:
	fD = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = fD
	goto bA
bw:
	m.StepsLeft = b - 1
	Fn9376(m, n, ba, a4, ao)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fF = m.G1
	if fF == cm {
		cn = n
		co = ba
		cp = cm
		goto q
	}
	goto bx
by:
	m.G0 = a9 + 16
	cq = n
	goto p
T:
	cs = I
	goto U
V:
	ct = fR
	goto W
X:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(e == 4) != 0 {
		goto bB
	}
bC:
	gJ = m.G1
	if gJ == 0 {
		goto b
	}
	goto Y
bB:
	J = 0
	fU = m.G1
	if fU == 2 {
		goto bD
	}
	d = f
	bb = J
	cu = J
	bc = J
	bd = J
bE:
	f4 = m.G1
	if f4 == 2 {
		goto bF
	}
	aq = J
bG:
	gb = m.G1
	if gb == 0 {
		goto bH
	}
	g = cu
bI:
	gd = m.G1
	cv = 0
	if base.B2i32(gd == cv)|base.B2i32(aq == cv) != 0 {
		goto bJ
	}
	ar = bb
bK:
	gg = m.G1
	if gg == 0 {
		goto bL
	}
	bf = bc
	as = bd
bM:
	gh = m.G1
	if gh == 0 {
		goto bN
	}
	at = d
	au = ar
	L = bf
bO:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(aq == 1) != 0 {
		goto bP
	}
	bh = at
bQ:
	gs = m.G1
	if gs == 0 {
		goto bR
	}
	bi = bh
	bj = au
	cA = L
bS:
	gt = m.G1
	if gt == 0 {
		goto bT
	}
	bk = bi
	bl = cA
bU:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(aq == 2) != 0 {
		goto bV
	}
d:
	gy = m.G1
	if gy == 0 {
		goto bW
	}
r:
	gI = m.G1
	if gI == 1 {
		o = f
		p = I
		q = ap
		r = 4
		goto a
	}
	goto bC
bD:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 20
	fY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	f0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f1 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d = fZ
	bb = f2
	cu = f3
	bc = f0
	bd = f1
	goto bE
e:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bq
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = bp
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 20
	goto r
bF:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 4
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	aq = ga
	goto bG
bH:
	gc = m.G0
	be = gc - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = d
	g = be
	goto bI
bJ:
	m.StepsLeft = b - 1
	ge = Fn8360(m)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		bm = d
		bn = bb
		bo = bc
		bp = bd
		bq = 0
		goto e
	}
	ar = ge
	goto bK
bL:
	cw = *(*int32)(unsafe.Add(a, _consts[48]))
	bf = cw
	as = base.B2i32(ar == cw)
	goto bM
bN:
	if as == 0 {
		goto bX
	}
bY:
	cy = d + 16
	gk = *(*int32)(unsafe.Add(a, uint32(d+12)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if gl&32 != 0 {
		goto bZ
	}
	cz = cy
b0:
	gn = *(*int32)(unsafe.Add(a, _consts[49]))
	at = gn
	au = cz
	L = gk
	goto bO
bX:
	gi = *(*int32)(unsafe.Add(a, uint32(bf+12)))
	cx = *(*int32)(unsafe.Add(a, uint32(gi+8)))
	gj = base.B2i32(0 <= cx)
	if 0 <= cx {
		bi = d
		bj = ar
		cA = gj
		goto bS
	}
	goto bY
bZ:
	gm = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = gm
	goto b0
bP:
	bg = 1
	m.StepsLeft = b - 1
	gq = Fn12649(m, au, bg, L, at)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == bg {
		bm = at
		bn = au
		bo = L
		bp = as
		bq = bg
		goto e
	}
	bh = gq
	goto bQ
bR:
	if uint32(L) <= uint32(bh) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 8
	goto d
bT:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bi
	gu = *(*int32)(unsafe.Add(a, _consts[50]))
	bk = gu
	bl = g + 12
	goto bU
bV:
	cB = 1
	m.StepsLeft = b - 1
	gw = Fn10967(m, bj, bk, cB, bl)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == cB {
		bm = bk
		bn = bj
		bo = bl
		bp = as
		bq = 2
		goto e
	}
	goto d
bW:
	m.G0 = g + 16
	goto r
Z:
	m.StepsLeft = b - 1
	gL = Fn9626(m, P, f)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		o = f
		p = I
		q = ap
		r = 5
		goto a
	}
	goto b
aa:
	m.G0 = c - -64
	goto ab
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, a8, a9, ba, bb, bc, i, bd, be, bf, bg, bh, bi, au, U, d int32
	var c, w, V, bj, bk, bl, bm, bn, bo, bp, p, bq, br, av, f, bs int32
	var aw, W, bt, bu, bv, bw, bx, x, by, bz, bA, bB, j, y, ax, ay int32
	var bC, bD, bE, bF, bG, bH, bI, X, bJ, bK, az, q, g, bL, bM, aA int32
	var bN, bO, aB, z, bP, aC, bQ, bR, Y, Z, bS, aD, bT, bU, aE, aF int32
	var aG, aH, bV, bW, bX, bY, bZ, b0, A, b1, b2, b3, aI, b4, B, b5 int32
	var aJ, aa, h, b6, b7, aK, aL, b8, b9, ab, ac, ad, C, D, ae, af int32
	var ca, ag, cb, cc, cd, ce, cf, ah, cg, ch, ci, e, aM, aN, cj, ck int32
	var cl, cm, cn, co, cp, r, cq, cr, aO, E, k, cs, ct, cu, s, cv int32
	var aP, cw, aQ, cx, cy, ai, cz, t, cA, aR, cB, aS, cC, aj, cD, F int32
	var cE, cF, cG, aT, cH, cI, aU, G, aV, cJ, cK, cL, aW, cM, H, I int32
	var J, cN, cO, cP, cQ, cR, cS, ak, cT, cU, cV, aX, aY, cW, al, cX int32
	var aZ, a0, am, cY, a1, a2, a3, an, l, ao, cZ, a4, a5, u, n, K int32
	var c0, c1, c2, ap, c3, L, aq, c4, c5, c6, ar, c7, as, N, v, c8 int32
	var c9, da, a6, a7, db, O, P, Q, R, S, T, dc, dd, de, df, dg int32
	var dh, o, di, dj, dk int32
	at = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	au = l0
	U = l1
	d = l2
	c = l3
	w = l4
	V = at
l:
	bj = m.G1
	if bj == 2 {
		goto m
	}
	p = at
n:
	bq = m.G1
	if bq == 0 {
		goto o
	}
	f = au
p:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(p == aw) != 0 {
		goto q
	}
	B = U
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	aa = w
	h = V
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	ae = aa
	af = h
v:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	al = c
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	a2 = al
	a3 = ae
z:
	an = a2
	l = a3
	ao = af
d:
	cZ = m.G1
	if cZ == 0 {
		goto A
	}
	u = B
	n = an
	K = ao
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	L = u
	aq = d
D:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	ar = n
F:
	c7 = m.G1
	if c7 == 0 {
		a7 = ar
		goto G
	}
	as = L
	N = aq
	v = ar
e:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 3) != 0 {
		goto H
	}
	a6 = v
I:
	a7 = a6
G:
	db = m.G1
	if db == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = bd
	U = bi
	d = be
	c = bf
	w = bg
	V = bh
	goto l
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = T
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = S
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 24
	m.StepsLeft = b
	return 0
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	p = bp
	goto n
o:
	br = m.G0
	av = br - 16
	m.G0 = av
	f = av
	goto p
q:
	W = 0
	bt = m.G1
	if bt == 2 {
		goto K
	}
	j = w
	y = 25176207
	ax = W
	ay = W
L:
	bC = m.G1
	if bC == 2 {
		goto M
	}
	X = W
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	q = ax
	g = ay
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	bM = m.G1
	aA = 0
	if base.B2i32(bM == aA)|base.B2i32(X == aA) != 0 {
		goto R
	}
S:
	bO = m.G1
	if bO != 0 {
		goto T
	}
	aB = base.B2i32(j != 2)
U:
	z = aB
f:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	aC = z
W:
	bQ = m.G1
	if bQ == 0 {
		goto X
	}
	Y = j
	Z = y
Y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(X == 1) != 0 {
		goto Z
	}
aa:
	bU = m.G1
	if bU == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b4 = m.G1
	if b4 == 1 {
		O = U
		P = d
		Q = c
		R = w
		S = V
		T = 0
		goto a
	}
	B = aI
	goto r
K:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = by
	y = bz
	ax = bB
	ay = bA
	goto L
h:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aG
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aI = 0
	goto g
M:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	X = bI
	goto N
O:
	bK = m.G0
	az = bK - 32
	m.G0 = az
	q = 1
	g = az
	goto P
Q:
	switch j {
	case 0:
		goto ac
	default:
	case 6:
		z = q
		goto f
	}
	aC = q
	goto W
ac:
	z = 0
	goto f
R:
	m.StepsLeft = b - 1
	Fn5068(m, 27758720, g)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		aE = j
		aF = y
		aG = q
		aH = 0
		goto h
	}
	goto S
T:
	aB = q
	goto U
V:
	m.G0 = g + 32
	aI = z
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = bR
	Z = g + 16
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5050(m, Y, 27758720, Z)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bT = m.G1
	if bT == aD {
		aE = Y
		aF = Z
		aG = aC
		aH = aD
		goto h
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	aJ = 2
	aa = aJ
	h = base.B2i32(c&-9 == aJ)
	goto t
u:
	if h != 0 {
		an = c
		l = aa
		ao = h
		goto d
	}
	b7 = base.B2i32(c == 0)
	if c == 0 {
		C = b7
		D = h
		goto c
	}
	aK = c & 3
	if aK != 0 {
		C = aK
		D = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	b8 = base.B2i32(aL&31 != 12)
	if aL&31 != 12 {
		C = b8
		D = h
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = b9 & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = base.B2i32(ab != 27749136)
	if ac == 0 {
		goto ae
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if ad != 0 {
		ab = ad
		goto ad
	}
	C = ad
	D = ac
c:
	ae = C
	af = D
	goto v
ae:
	an = c
	l = c
	ao = ac
	goto d
w:
	ag = 0
	cb = m.G1
	if cb == 2 {
		goto af
	}
	e = c
	aM = ag
	aN = ag
ag:
	cj = m.G1
	if cj == 2 {
		goto ah
	}
	r = ag
ai:
	cq = m.G1
	if cq == 0 {
		goto aj
	}
	E = aM
	k = aN
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	s = E
am:
	cv = m.G1
	if s != 0 {
		goto an
	}
	aP = 1
ao:
	if aP != 0 {
		goto ap
	}
	t = s
aq:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 1) != 0 {
		goto ar
	}
	aj = e
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	F = aj
au:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(r == 2) != 0 {
		goto av
	}
	aT = F
aw:
	cH = m.G1
	if cH == 0 {
		goto ax
	}
	aU = aT
ay:
	G = aU
	aV = t
az:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(r == 3) != 0 {
		goto aA
	}
	aW = G
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = 1
	cW = m.G1
	if cW == aY {
		O = B
		P = d
		Q = c
		R = ae
		S = af
		T = aY
		goto a
	}
	al = aX
	goto x
af:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	e = cg
	aM = ci
	aN = ch
	goto ag
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = J
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 12
	aX = 0
	goto i
ah:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	r = cp
	goto ai
aj:
	cr = m.G0
	aO = cr - 16
	m.G0 = aO
	E = base.B2i32(e == 0)
	k = aO
	goto ak
al:
	if E != 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if ct&31 == 5 {
		G = e
		aV = E
		goto az
	}
j:
	cu = *(*int32)(unsafe.Add(a, _consts[51]))
	s = cu
	goto am
an:
	aP = cv
	goto ao
ap:
	cw = m.G1
	aQ = 0
	if base.B2i32(cw == aQ)|base.B2i32(r == aQ) != 0 {
		goto aD
	}
	ai = s
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
aG:
	t = ai
	goto aq
aD:
	m.StepsLeft = b - 1
	cx = Fn9960(m, 25246354, 7)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		H = e
		I = s
		J = 0
		goto b
	}
	ai = cx
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[51])) = ai
	goto aG
ar:
	aR = 0
	m.StepsLeft = b - 1
	cB = Fn11029(m, e, t, aR, aR, e)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cC = m.G1
	if cC == aS {
		H = e
		I = t
		J = aS
		goto b
	}
	aj = cB
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aj
	F = k + 12
	goto au
av:
	m.StepsLeft = b - 1
	cF = Fn9582(m, F)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		H = F
		I = t
		J = 2
		goto b
	}
	aT = cF
	goto aw
ax:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = cI
	goto ay
aA:
	m.StepsLeft = b - 1
	cK = Fn5411(m, G)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		H = G
		I = aV
		J = 3
		goto b
	}
	aW = cK
	goto aB
aC:
	m.G0 = k + 16
	aX = aW
	goto i
y:
	aZ = 12
	a0 = f + aZ
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = al
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(am+aZ)))
	if cY != 0 {
		goto aH
	}
	a1 = 2
aI:
	a2 = am
	a3 = a1
	goto z
aH:
	a1 = am
	goto aI
A:
	if B != 0 {
		goto aJ
	}
	a4 = 64
aK:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	u = a5
	n = a4
	K = a5 & 8192
	goto B
aJ:
	a4 = 0
	goto aK
C:
	if K == 0 {
		goto aL
	}
	if u&4161536 != 32768 {
		as = u
		N = d
		v = n
		goto e
	}
	ap = d + 12
aM:
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	L = c3
	aq = ap
	goto D
aL:
	c1 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if c1 != 1 {
		as = u
		N = d
		v = n
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ap = c2
	goto aM
E:
	m.StepsLeft = b - 1
	c5 = Fn5375(m, L, l, n)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		O = L
		P = aq
		Q = n
		R = l
		S = K
		T = 2
		goto a
	}
	ar = c5
	goto F
H:
	m.StepsLeft = b - 1
	c9 = Fn5376(m, N, l, v)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		O = as
		P = N
		Q = v
		R = l
		S = K
		T = 3
		goto a
	}
	a6 = c9
	goto I
J:
	m.G0 = f + 16
	m.StepsLeft = b
	return a7
}
func Fn5421(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aN, aO, aP, aQ, aR, q, aS, aT, aU, aV, c, aa, ab, C, aW int32
	var aX, aY, aZ, a0, a1, a2, g, a3, a4, ac, u, d, a5, ad, ae, af int32
	var D, a6, ag, ah, a7, a8, a9, ba, bb, bc, bd, h, be, bf, bg, bh int32
	var bi, bj, bk, E, bl, F, bm, bn, ai, aj, ak, G, bo, al, bp, bq int32
	var br, am, bs, bt, an, bu, bv, bw, bx, by, ao, bz, bA, bB, bC, bD int32
	var ap, bE, H, bF, bG, e, bH, aq, bI, bJ, bK, bL, bM, bN, bO, v int32
	var bP, bQ, bR, bS, bT, bU, bV, w, bW, ar, bX, as, bY, bZ, x, b0 int32
	var at, au, b1, b2, I, b3, av, b4, b5, b6, J, b7, b8, b9, K, L int32
	var ca, cb, cc, cd, ce, aw, cf, cg, ch, ci, cj, ax, ck, cl, cm, cn int32
	var ay, az, co, cp, cq, aA, aB, cr, cs, y, ct, cu, cv, z, cw, aC int32
	var o, r, cx, aD, cy, cz, p, cA, aE, N, aF, O, cB, cC, P, Q int32
	var cD, aG, R, cE, cF, cG, S, T, cH, cI, cJ, cK, cL, cM, U, cN int32
	var cO, cP, A, V, W, cQ, cR, cS, cT, cU, cV, cW, X, cX, aH, cY int32
	var cZ, Y, c0, aI, c1, c2, aJ, aK, c3, c4, c5, c6, c7, c8, Z, c9 int32
	var da, db, dc, dd, i, j, k, l, de, df, dg, dh, di, dj, s, dk int32
	var dl, dm int32
	var dn, f, do, dp, aL, B, aM, n int64
	t = 0
	aN = m.G1
	if aN == 2 {
		goto j
	}
	c = l0
	aa = t
	ab = t
	f = 0
	C = t
k:
	aW = m.G1
	if aW == 2 {
		goto l
	}
	g = t
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	u = aa
	d = ab
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	D = u
q:
	a6 = m.G1
	ag = 0
	if base.B2i32(a6 == ag)|base.B2i32(g == ag) != 0 {
		goto r
	}
	H = D
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	e = H
u:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto x
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e+12))))
	ay = base.B2i32(cn&2 == 0)
y:
	if ay != 0 {
		goto z
	}
	az = 1
A:
	if az != 0 {
		goto B
	}
	aB = c
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	y = aB
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	z = y
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	o = z
	r = e
b:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	p = o
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	O = r
L:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	aL = f
N:
	P = p
	Q = O
	B = aL
e:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	aG = P
	R = Q
	aM = B
P:
	cE = m.G1
	if cE == 0 {
		goto Q
	}
	S = aG
	T = d
R:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	dd = m.G1
	if dd == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	dn = *(*int64)(unsafe.Add(a, uint32(q)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = aS
	aa = aV
	ab = aT
	f = dn
	C = aU
	goto k
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = l
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = C
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
l:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	g = a2
	goto m
n:
	a4 = m.G0
	ac = a4 - 144
	m.G0 = ac
	u = base.B2i32(c == 0)
	d = ac
	goto o
p:
	if u != 0 {
		o = c
		r = u
		goto b
	}
	ad = c & 3
	if ad != 0 {
		o = c
		r = ad
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = base.B2i32(ae&31 != 11)
	if ae&31 != 11 {
		o = c
		r = af
		goto b
	}
	D = af
	goto q
r:
	ah = 0
	a7 = m.G1
	if a7 == 2 {
		goto V
	}
	h = c
W:
	be = m.G1
	if be == 2 {
		goto X
	}
	E = ah
Y:
	bl = m.G1
	if bl != 0 {
		goto Z
	}
	F = base.B2i32(h == 0)
aa:
	bm = m.G1
	bn = m.G1
	if bn != 0 {
		goto ab
	}
	if F != 0 {
		goto c
	}
	if h&3 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if ai&2048 != 0 {
		goto c
	}
	aj = base.B2i32(ai&16415 != 16389)
ac:
	if aj != 0 {
		goto ad
	}
	ak = 1
ae:
	G = 0
	bo = m.G1
	if base.B2i32(bo == G)|base.B2i32(E == G) != 0 {
		goto af
	}
	al = G
ag:
	if al != 0 {
		goto ah
	}
ai:
	bq = m.G1
	if bq == 0 {
		goto aj
	}
c:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(E == 1) != 0 {
		goto ak
	}
al:
	bt = m.G1
	if bt == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G1
	if bE == 1 {
		i = c
		j = D
		k = d
		n = f
		l = 0
		goto a
	}
	H = ap
	goto s
V:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	h = bd
	goto W
g:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ao
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = h
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + ao
	ap = 0
	goto f
X:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	E = bk
	goto Y
Z:
	F = ah
	goto aa
ab:
	aj = F
	goto ac
ad:
	ak = bm
	goto ae
af:
	al = ak
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn9531(m, h)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = 0
		goto g
	}
	goto ai
aj:
	ap = h
	goto f
ak:
	m.StepsLeft = b - 1
	Fn5194(m, h)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		an = am
		goto g
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bG = *(*int32)(unsafe.Add(a, uint32(H+12)))
	e = bG
	goto u
v:
	aq = 0
	bI = m.G1
	if bI == 2 {
		goto an
	}
	v = e
ao:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	w = aq
aq:
	bW = m.G1
	if bW != 0 {
		goto ar
	}
	ar = base.B2i32(v == 0)
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
	x = v
au:
	b0 = m.G1
	at = 0
	if base.B2i32(b0 == at)|base.B2i32(w == at) != 0 {
		goto av
	}
aw:
	b2 = m.G1
	if b2 == 0 {
		goto ax
	}
	I = x
ay:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(w == 1) != 0 {
		goto az
	}
aA:
	b5 = m.G1
	if b5 == 0 {
		goto aB
	}
	J = I
aC:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(w == 2) != 0 {
		goto aD
	}
aE:
	b9 = m.G1
	if b9 == 0 {
		goto aF
	}
h:
	ax = 1
	ck = m.G1
	if ck == ax {
		i = c
		j = e
		k = d
		n = f
		l = ax
		goto a
	}
	goto w
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	v = bO
	goto ao
d:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = L
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + aw
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = K
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aw
	goto h
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	w = bV
	goto aq
ar:
	ar = aq
	goto as
at:
	if ar != 0 {
		bZ = *(*int32)(unsafe.Add(a, _consts[52]))
		x = bZ
		goto au
	}
	as = *(*int32)(unsafe.Add(a, uint32(v+8)))
	bY = base.B2i32(as < 0)
	if as < 0 {
		I = bY
		goto ay
	}
	goto h
av:
	au = 0
	m.StepsLeft = b - 1
	Fn5050(m, x, 25238196, au)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		K = x
		L = au
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	m.StepsLeft = b - 1
	Fn10160(m)
	a = m.M
	b = m.StepsLeft
	av = 1
	b4 = m.G1
	if b4 == av {
		K = I
		L = av
		goto d
	}
	goto aA
aB:
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	J = b6
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5050(m, J, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		K = J
		L = 2
		goto d
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = C
	goto y
z:
	az = cl
	goto A
B:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto aG
	}
	aA = c
aH:
	aB = aA
	goto C
aG:
	m.StepsLeft = b - 1
	cp = Fn6291(m, c, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		i = c
		j = e
		k = d
		n = f
		l = 2
		goto a
	}
	aA = cp
	goto aH
D:
	cs = *(*int32)(unsafe.Add(a, uint32(e+8)))
	y = cs
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn12439(m, y, d)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = y
		j = e
		k = d
		n = f
		l = 3
		goto a
	}
	z = cu
	goto G
H:
	aC = base.B2i32(z == -1)
	if z == -1 {
		aG = aC
		R = e
		aM = f
		goto P
	}
	do = *(*int64)(unsafe.Add(a, uint32(d)+48))
	P = aC
	Q = e
	B = do
	goto e
I:
	aD = 0
	m.StepsLeft = b - 1
	cy = Fn10848(m, o, 3121, aD, aD)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = o
		j = r
		k = d
		n = f
		l = 4
		goto a
	}
	p = cy
	goto J
K:
	aE = 0
	N = base.B2i32(p&1 == aE)
	if N != aE {
		O = N
		goto L
	}
	aF = p >> 1
	P = aF
	Q = N
	B = base.I64_extend_i32_s(aF)
	goto e
M:
	m.StepsLeft = b - 1
	dp = Fn7449(m, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		i = p
		j = O
		k = d
		n = f
		l = 5
		goto a
	}
	aL = dp
	goto N
O:
	m.G0 = d + 144
	m.StepsLeft = b
	return B
Q:
	cF = *(*int32)(unsafe.Add(a, _consts[19]))
	cG = *(*int32)(unsafe.Add(a, uint32(R+24)))
	S = cF
	T = cG
	goto R
S:
	cI = m.G1
	if cI == 2 {
		goto aI
	}
	A = 25253987
	V = S
	W = T
aJ:
	cQ = m.G1
	if cQ == 2 {
		goto aK
	}
	X = 0
aL:
	cX = m.G1
	aH = 0
	if base.B2i32(cX == aH)|base.B2i32(X == aH) != 0 {
		goto aM
	}
	Y = A
aN:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(X == 1) != 0 {
		goto aO
	}
aP:
	c2 = m.G1
	if c2 == 0 {
		goto aQ
	}
aR:
	dc = m.G1
	if dc == 1 {
		i = S
		j = R
		k = T
		n = aM
		l = 6
		goto a
	}
	goto T
aI:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	cO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(U)+8))
	A = cN
	V = cO
	W = cP
	goto aJ
i:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aK
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	goto aR
aK:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	X = cW
	goto aL
aM:
	m.StepsLeft = b - 1
	cY = Fn5186(m, A, V, W)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		aJ = A
		aK = 0
		goto i
	}
	Y = cY
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5224(m, Y)
	a = m.M
	b = m.StepsLeft
	aI = 1
	c1 = m.G1
	if c1 == aI {
		aJ = Y
		aK = aI
		goto i
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5754(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, V, D int32
	var W, X, E, F, G, a3, a4, a5, a6, a7, a8, a9, k, ba, Y, Z int32
	var bb, p, H, q, bc, aa, bd, be, ab, bf, l, ac, h, ad, f, ae int32
	var af, bg, ag, ah, I, c, i, bh, ai, aj, ak, bi, J, d, bj, K int32
	var bk, bl, bm, bn, bo, bp, bq, al, br, bs, bt, bu, bv, bw, bx, L int32
	var by, am, z, an, bz, N, ao, O, bA, ap, n, aq, bB, P, ar, bC int32
	var bD, r, as, at, au, bE, av, Q, bF, aw, ax, bG, bH, R, bI, ay int32
	var bJ, bK, az, aA, bL, bM, bN, bO, bP, aB, bQ, bR, bS, bT, bU, aC int32
	var bV, bW, aD, aE, aF, bX, S, A, bY, bZ, b0, b1, aG, T, b2, b3 int32
	var B, b4, b5, b6, o, aH, aI, aJ, aK, b7, aL, b8, b9, ca, cb, cc int32
	var aM, cd, ce, U, C, cf, cg, ch, ci, cj, ck, cl, aN, cm, cn, aO int32
	var co, aP, cp, cq, cr, cs, ct, cu, cv, cw, aQ, cx, cy, cz, cA, cB int32
	var cC, s, t, u, v, w, x, y, cD, cE, cF, cG, cH, cI, j, cJ int32
	var cK, cL int32
	e = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	V = e
	D = e
	W = e
	X = e
	E = e
	F = e
	G = e
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	k = e
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	p = V
	H = W
	q = X
l:
	bc = m.G1
	aa = 0
	if base.B2i32(bc == aa)|base.B2i32(k == aa) != 0 {
		goto m
	}
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	l = D
	ac = H
	h = F
p:
	ad = p
	f = ac
	ae = E
	af = G
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto r
	}
	I = ad
	c = ae
	i = af
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	d = I
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	bW = m.G1
	if bW == 0 {
		goto x
	}
	A = d
y:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	aG = A
C:
	T = aG
D:
	b2 = m.G1
	if b2 == 0 {
		goto E
	}
	B = T
F:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
	}
	aI = B
	aJ = f
	aK = c
J:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	cB = m.G1
	if cB == 0 {
		goto M
	}
N:
	cC = m.G1
	if cC == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	V = aW
	D = a2
	W = aX
	X = aY
	E = aZ
	F = a0
	G = a1
	goto h
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 28
	m.StepsLeft = b
	return
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	k = a9
	goto j
k:
	Y = m.G0
	Z = Y - 16
	m.G0 = Z
	bb = *(*int32)(unsafe.Add(a, _consts[53]))
	p = bb
	H = Y
	q = Z
	goto l
m:
	m.StepsLeft = b - 1
	Fn5755(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		s = p
		t = D
		u = H
		v = E
		w = F
		x = G
		y = 0
		goto a
	}
	goto n
o:
	ab = p + 584
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	l = ab
	ac = bf
	h = p + 580
	goto p
r:
	if f == 0 {
		goto N
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	I = ag
	c = ah
	i = base.B2i32(ah == 0)
	goto s
t:
	if i != 0 {
		T = I
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, _consts[35]))
	if ai != 0 {
		J = ai
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if ak == 0 {
		goto Q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	J = bi
b:
	d = J
	goto u
Q:
	J = 0
	goto b
v:
	K = 0
	bk = m.G1
	if bk == 2 {
		goto R
	}
	al = K
S:
	br = m.G1
	if br == 2 {
		goto T
	}
	L = K
U:
	by = m.G1
	if by == 0 {
		goto V
	}
	z = al
	an = K
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	Q = z
Y:
	bF = m.G1
	aw = 0
	if base.B2i32(bF == aw)|base.B2i32(L == aw) != 0 {
		goto Z
	}
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	R = Q
ac:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(L == 1) != 0 {
		goto ad
	}
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
c:
	aC = 1
	bV = m.G1
	if bV == aC {
		s = d
		t = l
		u = f
		v = c
		w = h
		x = i
		y = aC
		goto a
	}
	goto w
R:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	al = bq
	goto S
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aA
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + aB
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = az
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + aB
	goto c
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	L = bx
	goto U
V:
	am = *(*int32)(unsafe.Add(a, uint32(c+132)))
	z = am
	an = base.B2i32(am == 0)
	goto W
X:
	if an == 0 {
		goto ag
	}
ah:
	goto c
ai:
	Q = n
	goto Y
ag:
	N = *(*int32)(unsafe.Add(a, uint32(d+136)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+132)))
	O = ao + z
	if uint32(O) <= uint32(N) {
		goto aj
	}
	if N != 0 {
		goto ak
	}
	ap = 64
al:
	n = ap
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) < uint32(O) {
		n = n << 1
		goto am
	}
	aq = d + 128
	bB = *(*int32)(unsafe.Add(a, uint32(aq)))
	m.StepsLeft = b - 1
	P = Fn12710(m, bB, n<<2)
	a = m.M
	b = m.StepsLeft
	if P == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d+136))) = n
	*(*int32)(unsafe.Add(a, uint32(aq))) = P
	ar = 132
	bC = *(*int32)(unsafe.Add(a, uint32(c+ar)))
	bD = *(*int32)(unsafe.Add(a, uint32(d+ar)))
	r = bC
	as = P
	at = bD
an:
	if 1073741824 <= uint32(r) {
		R = r
		goto ac
	}
	if r == 0 {
		goto e
	}
	au = r << 2
	if au == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, at<<2+as, bE, au)
e:
	av = 132
	*(*int32)(unsafe.Add(a, uint32(d+av))) = O
	*(*int32)(unsafe.Add(a, uint32(c+av))) = 0
	goto ah
aj:
	bA = *(*int32)(unsafe.Add(a, uint32(d+128)))
	r = z
	as = bA
	at = ao
	goto an
ak:
	ap = N
	goto al
Z:
	ax = 0
	m.StepsLeft = b - 1
	Fn5080(m, 25167490, ax)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		az = Q
		aA = ax
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	Fn5724(m, 4, R)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bJ = m.G1
	if bJ == ay {
		az = R
		aA = ay
		goto d
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	if aD != 0 {
		S = aD
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if aF == 0 {
		goto ao
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	S = bX
f:
	A = S
	goto y
ao:
	S = 0
	goto f
z:
	m.StepsLeft = b - 1
	Fn8323(m, A, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		s = A
		t = l
		u = f
		v = c
		w = h
		x = i
		y = 2
		goto a
	}
	goto A
B:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	aG = b1
	goto C
E:
	b3 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	B = b3
	goto F
G:
	m.StepsLeft = b - 1
	Fn5751(m, B)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		s = B
		t = l
		u = f
		v = c
		w = h
		x = i
		y = 3
		goto a
	}
	goto H
I:
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	aH = base.B2i32(uint32(o) < uint32(f))
	if uint32(o) < uint32(f) {
		ad = o
		f = o
		ae = aH
		af = i
		goto q
	}
	aI = o
	aJ = o
	aK = aH
	goto J
K:
	aL = 0
	b8 = m.G1
	if b8 == 2 {
		goto ap
	}
	U = 25242372
	C = aL
aq:
	cf = m.G1
	if cf == 2 {
		goto ar
	}
	aN = aL
as:
	cm = m.G1
	if cm == 0 {
		goto at
	}
au:
	co = m.G1
	aP = 0
	if base.B2i32(co == aP)|base.B2i32(aN == aP) != 0 {
		goto av
	}
aw:
	cq = m.G1
	if cq == 0 {
		goto ax
	}
ay:
	cA = m.G1
	if cA == 1 {
		s = aI
		t = l
		u = aJ
		v = aK
		w = h
		x = i
		y = 4
		goto a
	}
	goto L
ap:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	ce = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	U = cd
	C = ce
	goto aq
az:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = U
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = C
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	goto ay
ar:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aN = cl
	goto as
at:
	cn = m.G0
	aO = cn - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = C
	goto au
av:
	m.StepsLeft = b - 1
	Fn5078(m, U, C)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto az
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5081(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = q + 16
	goto P
}
func Fn5797(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ap, aq, ar, as, at, d, au, av, aw, ax, ay, j, k, F, G int32
	var H, az, aA, aB, aC, aD, aE, aF, u, aG, aH, v, w, I, x, J int32
	var aI, l, aJ, n, aK, aL, K, aM, aN, aO, aP, L, aQ, N, aR, y int32
	var aS, o, b, z, aT, O, A, B, P, aU, e, Q, aV, R, S, C int32
	var D, T, aW, f, aX, aY, g, aZ, a0, U, a1, a2, a3, a4, V, a5 int32
	var W, X, p, q, r, s, a6, Y, a7, a8, Z, aa, ab, ac, a9, ad int32
	var ba, bb, bc, bd, be, ae, bf, bg, E, t, bh, bi, bj, bk, bl, bm int32
	var bn, af, bo, bp, ag, bq, ah, br, bs, bt, bu, bv, bw, bx, by, ai int32
	var bz, bA, bB, aj, bC, bD, ak, al, am, an, ao, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	i = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = l0
	k = l1
	F = i
	G = i
	H = i
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	u = i
h:
	aG = m.G1
	if aG == 0 {
		goto i
	}
	o = F
	b = G
	z = H
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	p = j
	q = k
	r = o
	s = z
l:
	a6 = m.G1
	Y = 0
	if base.B2i32(a6 == Y)|base.B2i32(u == Y) != 0 {
		goto m
	}
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	Z = p
	aa = q
	ab = r
	ac = s
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(u == 1) != 0 {
		goto q
	}
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	m.StepsLeft = c
	return
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = au
	k = av
	F = ay
	G = aw
	H = ax
	goto f
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ao
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = am
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	m.StepsLeft = c
	return
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	u = aF
	goto h
i:
	aH = m.G0
	v = aH - 32
	m.G0 = v
	w = 0
	I = *(*int32)(unsafe.Add(a, _consts[35]))
	if I == w {
		goto t
	}
	l = I
u:
	if l != 0 {
		goto v
	}
w:
	n = l
d:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aK == 1 {
		goto x
	}
y:
	if n == 0 {
		goto z
	}
	L = n + 328
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	N = aQ
B:
	y = N
C:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	o = aS & 64
	b = v
	z = y
	goto j
D:
	aR = *(*int32)(unsafe.Add(a, uint32(l+328)))
	y = aR
	goto C
t:
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	if x == 0 {
		n = w
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if J == 0 {
		n = w
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J+12)))
	l = aI
	goto u
v:
	aJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if aJ == 0 {
		goto D
	}
	goto w
x:
	aL = *(*int32)(unsafe.Add(a, _consts[53]))
	K = aL + 616
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if aM != 0 {
		L = K
		goto A
	}
	goto y
z:
	aN = *(*int32)(unsafe.Add(a, _consts[53]))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO+328)))
	N = aP
	goto B
k:
	if o != 0 {
		Z = j
		aa = k
		ab = o
		ac = z
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	O = *(*int32)(unsafe.Add(a, _consts[35]))
	if O != 0 {
		e = O
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	B = 0
	if A == B {
		e = B
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if P == 0 {
		e = B
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(P+12)))
	e = aU
b:
	Q = e + 156
	aV = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2839
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(Q))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	S = *(*int32)(unsafe.Add(a, _consts[35]))
	if S == R {
		goto E
	}
	f = S
F:
	if f == 0 {
		g = f
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	if aX != 0 {
		g = f
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f+328)))
	X = aY
G:
	p = aV
	q = X
	r = b + 16
	s = e
	goto l
a:
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if aZ == 1 {
		goto H
	}
I:
	if g == 0 {
		goto J
	}
	V = g + 328
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(V)))
	W = a5
L:
	X = W
	goto G
E:
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	D = 0
	if C == D {
		g = D
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if T == 0 {
		g = D
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(T+12)))
	f = aW
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, _consts[53]))
	U = a0 + 616
	a1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if a1 != 0 {
		V = U
		goto K
	}
	goto I
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[53]))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+328)))
	W = a4
	goto L
m:
	m.StepsLeft = c - 1
	Fn5799(m, q, r)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		ak = p
		al = q
		am = r
		an = s
		ao = 0
		goto c
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(s+156))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return
q:
	ad = 0
	ba = m.G1
	if ba == 2 {
		goto M
	}
	E = 25327770
	t = ad
N:
	bh = m.G1
	if bh == 2 {
		goto O
	}
	af = ad
P:
	bo = m.G1
	if bo == 0 {
		goto Q
	}
R:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(af == ah) != 0 {
		goto S
	}
T:
	bs = m.G1
	if bs == 0 {
		goto U
	}
V:
	aj = 1
	bC = m.G1
	if bC == aj {
		ak = Z
		al = aa
		am = ab
		an = ac
		ao = aj
		goto c
	}
	goto r
M:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 8
	be = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(ae)))
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	E = bf
	t = bg
	goto N
W:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = t
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	goto V
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	af = bn
	goto P
Q:
	bp = m.G0
	ag = bp - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = t
	goto R
S:
	m.StepsLeft = c - 1
	Fn5078(m, E, t)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = c - 1
	Fn5081(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a3, a4, a5, a6, a7, e, a8, a9, ba, bb, bc, Q, f, g, ao int32
	var u, bd, be, bf, bg, bh, bi, bj, i, bk, bl, ap, c, aq, bm, ar int32
	var R, bn, S, bo, as, T, at, bp, v, bq, U, br, bs, au, bt, av int32
	var w, bu, aw, ax, bv, bw, bx, by, bz, x, bA, bB, bC, bD, V, y int32
	var z, ay, bE, bF, bG, bH, bI, bJ, bK, A, bL, bM, d, bN, j, B int32
	var bO, az, bP, aA, bQ, bR, aB, bS, W, bT, bU, k, bV, X, bW, bX int32
	var aC, bY, bZ, Y, b0, b1, b2, b3, Z, aa, ab, b4, b5, b6, b7, b8 int32
	var b9, C, ca, cb, cc, cd, ce, l, cf, aD, ac, ad, aE, cg, n, ch int32
	var ci, o, cj, ck, aF, cl, cm, cn, co, aG, cp, aH, aI, aJ, ae, af int32
	var aK, aL, aM, cq, D, p, E, q, cr, cs, aN, ct, r, cu, ag, ah int32
	var ai, aj, cv, cw, cx, aO, aP, aQ, aR, cy, aS, cz, cA, cB, cC, cD int32
	var cE, cF, aT, cG, cH, cI, cJ, cK, cL, cM, s, cN, cO, F, cP, cQ int32
	var t, cR, aU, cS, aV, aW, cT, cU, ak, cV, aX, cW, cX, G, cY, al int32
	var cZ, c0, am, c1, aY, c2, c3, aZ, c4, c5, c6, H, I, c7, c8, c9 int32
	var da, db, a0, dc, dd, de, df, dg, dh, di, J, K, L, N, O, dj int32
	var dk, dl, dm, dn, do, h, dp, dq, dr int32
	var ds, a1, a2, an int64
	_, _ = b1, cZ
	P = 0
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	Q = l0
	f = l1
	g = l2
	ao = l3
	u = P
	a1 = 0
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	i = P
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	c = ao
	aq = P
	an = a1
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	w = Q
n:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(i == aw) != 0 {
		goto o
	}
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	l = w
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	p = f
	E = g
	q = u
t:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	r = E
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	ag = l
	ah = p
	ai = r
	aj = q
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	cx = m.G1
	if cx == 0 {
		goto A
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ds = *(*int64)(unsafe.Add(a, uint32(e)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	Q = a8
	f = a9
	g = ba
	ao = bb
	u = bc
	a1 = ds
	goto h
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = O
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 28
	m.StepsLeft = b
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	i = bj
	goto j
k:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	a2 = base.I64_extend_i32_u(f) * base.I64_extend_i32_u(g)
	c = ap
	aq = base.B2i32(int64(uint64(a2)>>32) == 0)
	an = a2
	goto l
m:
	if aq != 0 {
		l = Q
		goto r
	}
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	R = 0
	bn = m.G0
	S = bn - 16
	m.G0 = S
	bo = *(*int32)(unsafe.Add(a, _consts[53]))
	if bo != 0 {
		goto F
	}
	av = R
G:
	m.G0 = S + 16
	if av != 0 {
		ag = ar
		ah = f
		ai = g
		aj = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	w = ar
	goto n
F:
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if as == 0 {
		goto H
	}
	v = as
I:
	if v != 0 {
		goto J
	}
K:
	U = v
f:
	m.StepsLeft = b - 1
	br = Fn5596(m, U)
	a = m.M
	b = m.StepsLeft
	au = br
L:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(au+16))))
	av = int32(uint32(bt)>>6) & 1
	goto G
M:
	bs = *(*int32)(unsafe.Add(a, uint32(v+328)))
	au = bs
	goto L
H:
	m.StepsLeft = b - 1
	T = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	if T == 0 {
		U = R
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if at == 0 {
		U = R
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(at+12)))
	v = bp
	goto I
J:
	bq = *(*int32)(unsafe.Add(a, _consts[36]))
	if bq == 0 {
		goto M
	}
	goto K
o:
	ax = 0
	bv = m.G1
	if bv == 2 {
		goto N
	}
	V = w
	y = 25172870
	z = c
	ay = ax
O:
	bE = m.G1
	if bE == 2 {
		goto P
	}
	A = ax
Q:
	bL = m.G1
	if bL == 0 {
		goto R
	}
	j = V
	B = ay
S:
	bO = m.G1
	if j != 0 {
		goto T
	}
	az = 1
U:
	if az != 0 {
		goto V
	}
	W = j
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	k = z
Y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto Z
	}
	aC = W
aa:
	bY = m.G1
	if bY == 0 {
		goto ab
	}
	Y = aC
ac:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(A == 2) != 0 {
		goto ad
	}
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
ag:
	cd = m.G1
	if cd == 1 {
		J = w
		K = f
		L = g
		N = u
		O = 0
		goto a
	}
	goto p
N:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(x)))
	bB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = bA
	y = bD
	z = bB
	ay = bC
	goto O
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ab
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = B
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	goto ag
P:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	A = bK
	goto Q
R:
	bM = m.G0
	d = bM - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	bN = Fn10288(m)
	a = m.M
	b = m.StepsLeft
	j = base.B2i32(bN == 0)
	B = d
	goto S
T:
	az = bO
	goto U
V:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(A == aA) != 0 {
		goto ah
	}
	aB = j
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	W = aB
	goto W
ah:
	m.StepsLeft = b - 1
	bQ = Fn10179(m, 2803, B)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Z = j
		aa = z
		ab = 0
		goto d
	}
	aB = bQ
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bU = *(*int32)(unsafe.Add(a, _consts[49]))
	k = bU
	goto Y
Z:
	X = 1
	m.StepsLeft = b - 1
	bW = Fn12649(m, 25378513, 8, X, k)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == X {
		Z = W
		aa = k
		ab = X
		goto d
	}
	aC = bW
	goto aa
ab:
	bZ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Y = bZ
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn12409(m, k, y, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		Z = Y
		aa = k
		ab = 2
		goto d
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
	if aD == 0 {
		goto ak
	}
	n = aD
al:
	if n == 0 {
		o = n
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, _consts[36]))
	if ch != 0 {
		o = n
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n+328)))
	aI = ci
am:
	aJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if aJ == 0 {
		goto an
	}
	aM = aJ
ao:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aM+320))))
	D = cq ^ 1
e:
	p = aI
	E = D & 1
	q = base.I32_wrap_i64(an)
	goto t
b:
	cj = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if cj == 1 {
		goto ap
	}
aq:
	if o == 0 {
		goto ar
	}
	aG = o + 328
as:
	cp = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = cp
at:
	aI = aH
	goto am
ak:
	ac = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	ad = 0
	if ac == ad {
		o = ad
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aE == 0 {
		o = ad
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	n = cg
	goto al
ap:
	ck = *(*int32)(unsafe.Add(a, _consts[53]))
	aF = ck + 616
	cl = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cl != 0 {
		aG = aF
		goto as
	}
	goto aq
ar:
	cm = *(*int32)(unsafe.Add(a, _consts[53]))
	cn = *(*int32)(unsafe.Add(a, uint32(cm+32)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+328)))
	aH = co
	goto at
an:
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ae
	af = 1
	if ae == 0 {
		D = af
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aK == 0 {
		D = af
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if aL == 0 {
		D = af
		goto e
	}
	aM = aL
	goto ao
u:
	m.StepsLeft = b - 1
	cs = Fn5810(m, p, l, q, E)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ct = m.G1
	if ct == aN {
		J = l
		K = p
		L = E
		N = q
		O = aN
		goto a
	}
	r = cs
	goto v
w:
	if r == 0 {
		aO = l
		aP = p
		aQ = r
		aR = q
		goto B
	}
	m.G0 = c + 16
	m.StepsLeft = b
	return r
y:
	m.StepsLeft = b - 1
	Fn5601(m)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		J = ag
		K = ah
		L = ai
		N = aj
		O = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aS = 0
	cz = m.G1
	if cz == 2 {
		goto au
	}
	aT = aS
av:
	cG = m.G1
	if cG == 2 {
		goto aw
	}
	s = aS
ax:
	cN = m.G1
	if cN == 0 {
		goto ay
	}
	F = aT
az:
	cP = m.G1
	if cP == 0 {
		goto aA
	}
	t = F
aB:
	cR = m.G1
	if t != 0 {
		goto aC
	}
	aU = 1
aD:
	if aU != 0 {
		goto aE
	}
	aX = t
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
	G = aX
aH:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(s == 1) != 0 {
		goto aI
	}
aJ:
	am = G
aK:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(s == 2) != 0 {
		goto aL
	}
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	aZ = am
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(s == 3) != 0 {
		goto aP
	}
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
aS:
	dh = m.G1
	if dh == 1 {
		J = aO
		K = aP
		L = aQ
		N = aR
		O = 3
		goto a
	}
	goto D
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aT = cF
	goto av
c:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = I
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a0 = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + a0
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = H
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + a0
	goto aS
aw:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	s = cM
	goto ax
ay:
	m.StepsLeft = b - 1
	cO = Fn10180(m)
	a = m.M
	b = m.StepsLeft
	F = cO
	goto az
aA:
	if F != 0 {
		aZ = F
		goto aO
	}
	m.StepsLeft = b - 1
	cQ = Fn10288(m)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(cQ == 0)
	goto aB
aC:
	aU = cR
	goto aD
aE:
	cS = m.G1
	aV = 0
	if base.B2i32(cS == aV)|base.B2i32(s == aV) != 0 {
		goto aT
	}
	ak = t
aU:
	cV = m.G1
	if cV == 0 {
		am = ak
		goto aK
	}
	aX = ak
	goto aF
aT:
	aW = 0
	m.StepsLeft = b - 1
	cT = Fn10179(m, 2821, aW)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		H = t
		I = aW
		goto c
	}
	ak = cT
	goto aU
aG:
	cX = *(*int32)(unsafe.Add(a, _consts[49]))
	G = cX
	goto aH
aI:
	al = 1
	m.StepsLeft = b - 1
	cZ = Fn12649(m, 25388720, 34, al, G)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == al {
		H = G
		I = al
		goto c
	}
	goto aJ
aL:
	aY = 1
	m.StepsLeft = b - 1
	Fn12555(m, aY)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == aY {
		H = am
		I = 2
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	m.StepsLeft = b - 1
	Fn5601(m)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		H = aZ
		I = 3
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5814(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, p, ak, B, q, r, C, al, f, am, an, g, ao, ap, D, aq int32
	var ar, as, at, E, au, F, c, G, H, I, J, h, d, e, K, L int32
	var i, N, O, s, P, t, j, Q, R, u, av, S, T, aw, U, ax int32
	var V, k, W, X, v, Y, w, l, Z, aa, x, ab, n, ac, ad, y int32
	var ae, z, o, af, ag, A, ay, ah, az, ai, aA int32
	aj = m.G0
	p = aj - 16
	m.G0 = p
	if l0 == 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, _consts[53]))
	if ak != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12708(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = p + 16
	m.StepsLeft = b
	return
e:
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	if B == 0 {
		goto f
	}
	f = B
g:
	if f == 0 {
		g = f
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[36]))
	if am != 0 {
		g = f
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(f+328)))
	c = an
h:
	if l0 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	H = G & 3
	if H == 1 {
		goto d
	}
	I = -8
	if H != 0 {
		goto i
	}
	J = I
j:
	h = G&I + J
k:
	m.StepsLeft = b - 1
	Fn12708(m, l0)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(h) <= 8191 {
		goto l
	}
	if d == 0 {
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = T
	if T < d {
		goto m
	}
	V = 0 - d
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	W = k - V
	if uint32(W) <= uint32(k) {
		goto o
	}
	X = 0
p:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == v {
		goto q
	}
	Y = v
r:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if k != v {
		goto n
	}
	w = c + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	Z = l - V
	if uint32(Z) <= uint32(l) {
		goto t
	}
	aa = 0
u:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == x {
		goto v
	}
	ab = x
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = ab
	if l != x {
		goto s
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = n - h
	if uint32(ac) <= uint32(n) {
		goto x
	}
	ad = 0
y:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == y {
		goto z
	}
	ae = y
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if n != y {
		goto c
	}
	z = c + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	af = o - h
	if uint32(af) <= uint32(o) {
		goto C
	}
	ag = 0
D:
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = base.B2i32(o == A)
	if o == A {
		goto E
	}
	ah = A
F:
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ay == 0 {
		goto B
	}
	goto a
b:
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ao == 1 {
		goto G
	}
H:
	if g == 0 {
		goto I
	}
	E = g + 328
J:
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	F = au
K:
	c = F
	goto h
f:
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	r = 0
	if q == r {
		g = r
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if C == 0 {
		g = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(C+12)))
	f = al
	goto g
G:
	ap = *(*int32)(unsafe.Add(a, _consts[53]))
	D = ap + 616
	aq = *(*int32)(unsafe.Add(a, uint32(D)))
	if aq != 0 {
		E = D
		goto J
	}
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+32)))
	at = *(*int32)(unsafe.Add(a, uint32(as+328)))
	F = at
	goto K
d:
	h = 0
	goto k
i:
	J = -4
	goto j
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = az + e
	ai = c + 4
	aA = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aA + e
	goto a
l:
	e = d - h
	*(*int32)(unsafe.Add(a, _consts[55])) = e
	if 4294950912 < uint32(e+-8192) {
		goto a
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = K
	if K < e {
		goto L
	}
	L = 0 - e
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	N = i - L
	if uint32(N) <= uint32(i) {
		goto N
	}
	O = 0
O:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == s {
		goto P
	}
	P = s
Q:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if i != s {
		goto M
	}
	t = c + 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	Q = j - L
	if uint32(Q) <= uint32(j) {
		goto S
	}
	R = 0
T:
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	av = base.B2i32(j == u)
	if j == u {
		goto U
	}
	S = u
V:
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	if av == 0 {
		goto R
	}
	goto a
N:
	O = N
	goto O
P:
	P = O
	goto Q
S:
	R = Q
	goto T
U:
	S = R
	goto V
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + d
	U = c + 4
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + d
	goto c
o:
	X = W
	goto p
q:
	Y = X
	goto r
t:
	aa = Z
	goto u
v:
	ab = aa
	goto w
x:
	ad = ac
	goto y
z:
	ae = ad
	goto A
C:
	ag = af
	goto D
E:
	ah = ag
	goto F
}
func Fn6036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, cS, cT, cU, cV, cW, G, cX, cY, cZ, c0, l, n, ba, bb, c1 int32
	var c2, c3, c4, c5, c6, c7, e, c8, c9, bc, c, H, da, db, I, dc int32
	var J, dd, bd, t, de, df, dg, dh, di, K, dj, dk, dl, dm, L, be int32
	var bf, bg, dn, do, dp, dq, dr, ds, dt, bh, du, dv, au, bi, bj, bk int32
	var bl, bm, dw, N, dx, bn, O, bo, P, dy, bp, dz, bq, br, bs, bt int32
	var bu, dA, av, aw, dB, bv, ax, dC, dD, dE, dF, dG, dH, dI, dJ, Q int32
	var dK, dL, dM, dN, u, dO, bw, dP, dQ, dR, dS, dT, R, dU, dV, dW int32
	var dX, d, S, v, bx, dY, dZ, d0, d1, d2, d3, d4, ay, d5, by, bz int32
	var d6, o, d7, bA, d8, bB, d9, ea, T, eb, ec, az, ed, bC, U, aA int32
	var ee, bD, bE, bF, aB, V, ef, eg, bG, eh, bH, ei, bI, bJ, bK, ej int32
	var ek, el, em, en, eo, W, ep, eq, er, w, bL, es, aC, et, eu, f int32
	var ev, bM, ew, ex, aD, ey, bN, ez, eA, X, x, eB, Y, eC, eD, eE int32
	var eF, eG, y, eH, eI, eJ, eK, eL, aE, Z, bO, aF, bP, eM, eN, eO int32
	var eP, eQ, eR, eS, aG, eT, bQ, aH, aI, aJ, eU, bR, eV, eW, r, eX int32
	var bS, eY, eZ, bT, aK, e0, bU, e1, e2, bV, bW, bX, e3, e4, e5, e6 int32
	var e7, e8, z, e9, fa, fb, bY, fc, aa, fd, fe, ff, fg, fh, fi, bZ int32
	var fj, fk, ab, aL, fl, fm, fn, fo, fp, fq, fr, aM, fs, b0, ft, fu int32
	var aN, fv, b1, fw, fx, b2, b3, fy, fz, fA, fB, fC, fD, b4, fE, fF int32
	var fG, fH, fI, p, b5, A, fJ, fK, ac, fL, ad, fM, B, fN, fO, fP int32
	var fQ, fR, ae, fS, fT, fU, fV, af, b6, b7, b8, fW, fX, fY, fZ, f0 int32
	var f1, f2, b9, f3, f4, aO, ca, cb, cc, cd, ce, f5, ag, f6, cf, ah int32
	var cg, ai, f7, ch, f8, ci, cj, ck, cl, cm, f9, aP, aQ, ga, cn, aR int32
	var gb, gc, gd, ge, gf, gg, gh, gi, aj, gj, gk, gl, gm, aS, gn, co int32
	var gp, gq, gr, gs, gt, cp, gu, gv, q, cq, gw, gx, gy, gz, gA, gB int32
	var gC, cr, gD, cs, ct, gE, ak, gF, cu, gG, gH, aT, al, cv, C, D int32
	var aU, gI, gJ, am, aV, cw, cx, an, gK, gL, gM, gN, gO, gP, cy, gQ int32
	var gR, gS, aW, gT, aX, gU, gV, g, gW, cz, gX, gY, aY, gZ, cA, g0 int32
	var g1, ao, g2, ap, g3, g4, g5, g6, g7, E, g8, g9, ha, hb, hc, aZ int32
	var aq, cB, a0, cC, hd, he, hf, hg, hh, hi, hj, a1, hk, cD, a2, a3 int32
	var a4, hl, cE, hm, hn, s, ho, cF, hp, hq, cG, a5, hr, cH, hs, ht int32
	var cI, cJ, cK, hu, hv, hw, hx, hy, hz, F, hA, hB, hC, cL, hD, a6 int32
	var hE, hF, hG, hH, hI, hJ, cM, hK, hL, ar, a7, hM, hN, hO, hP, hQ int32
	var hR, hS, a8, hT, cN, hU, hV, a9, hW, cO, hX, hY, cP, cQ, hZ, h0 int32
	var h1, h2, h3, h4, cR, h5, h6, h7, h8, h9, ia, h, i, j, k, ib int32
	var ic, id, ie, ig, ih, as, ii, ij, ik int32
	at = 0
	cS = m.G1
	if cS == 2 {
		goto z
	}
	l = l0
	n = l1
	ba = at
	bb = at
A:
	c1 = m.G1
	if c1 == 2 {
		goto B
	}
	e = at
C:
	c8 = m.G1
	if c8 == 0 {
		goto D
	}
	c = ba
	H = bb
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	I = H
G:
	dc = m.G1
	if dc == 0 {
		goto H
	}
	J = I
I:
	dd = m.G1
	bd = 0
	if base.B2i32(dd == bd)|base.B2i32(e == bd) != 0 {
		goto J
	}
K:
	u = J
L:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	aC = n
N:
	et = m.G1
	if et == 0 {
		goto O
	}
	X = l
	x = aC
P:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(e == 2) != 0 {
		goto Q
	}
	aa = X
R:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	fI = m.G1
	if fI == 0 {
		goto U
	}
	p = aa
	b5 = x
	A = u
V:
	fJ = m.G1
	if fJ == 0 {
		goto W
	}
	ac = b5
X:
	fL = m.G1
	if fL == 0 {
		goto Y
	}
	ad = ac
Z:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
ab:
	aS = ad
ac:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	aX = aS
ae:
	gU = m.G1
	if gU == 0 {
		goto af
	}
	ao = aX
ag:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
	a6 = p
ai:
	hE = m.G1
	if base.B2i32(hE == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
ak:
	h9 = m.G1
	if h9 == 0 {
		goto al
	}
e:
	ia = m.G1
	if ia == 0 {
		goto am
	}
an:
	m.StepsLeft = b
	return
z:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(G)))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l = cX
	n = c0
	ba = cY
	bb = cZ
	goto A
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = k
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(as))) = h
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = j
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 16
	m.StepsLeft = b
	return
B:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	e = c7
	goto C
D:
	c9 = m.G0
	bc = c9 - 32
	m.G0 = bc
	c = bc
	H = base.B2i32(n == 0)
	goto E
F:
	if H != 0 {
		p = l
		b5 = n
		A = H
		goto V
	}
	db = *(*int32)(unsafe.Add(a, _consts[35]))
	I = db
	goto G
H:
	if I != 0 {
		u = I
		goto L
	}
	J = c + 28
	goto I
J:
	t = 0
	de = m.G1
	if de == 2 {
		goto ao
	}
	L = J
	be = t
	bf = t
	bg = t
ap:
	dn = m.G1
	if dn == 2 {
		goto aq
	}
	bh = t
ar:
	du = m.G1
	if du == 0 {
		goto as
	}
	bn = t
	O = be
	bo = bf
	P = bg
at:
	dy = m.G1
	if dy == 0 {
		goto au
	}
	aw = bo
av:
	dB = m.G1
	bv = 0
	if base.B2i32(dB == bv)|base.B2i32(bh == bv) != 0 {
		goto aw
	}
f:
	dD = m.G1
	if dD == 0 {
		goto ax
	}
g:
	dN = m.G1
	if dN == 1 {
		h = l
		i = n
		j = J
		k = 0
		goto a
	}
	goto K
ao:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(K)))
	dk = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dj
	be = dm
	bf = dk
	bg = dl
	goto ap
ay:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = ax
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	goto g
aq:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bh = dt
	goto ar
as:
	dv = m.G0
	au = dv - 16
	m.G0 = au
	bi = *(*int32)(unsafe.Add(a, _consts[53]))
	bj = *(*int32)(unsafe.Add(a, _consts[35]))
	if bj != 0 {
		N = bj
		goto h
	}
	m.StepsLeft = b - 1
	bk = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bk
	bl = 0
	bm = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if bm == bl {
		N = bl
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	N = dw
h:
	dx = *(*int32)(unsafe.Add(a, uint32(bi+44)))
	bn = base.B2i32(N != dx)
	O = au
	bo = N
	P = bi
	goto at
au:
	if bn == 0 {
		goto az
	}
	br = *(*int32)(unsafe.Add(a, _consts[35]))
	if br != 0 {
		av = br
		goto i
	}
	m.StepsLeft = b - 1
	bs = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bs
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(bs+28)))
	if bu == bt {
		av = bt
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	av = dA
i:
	aw = av
	goto av
az:
	bp = P + 48
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dz + 1
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	goto f
aw:
	ax = 0
	m.StepsLeft = b - 1
	Fn11451(m, aw, P, ax, ax, L)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto ay
	}
	goto f
ax:
	m.G0 = O + 16
	goto g
M:
	bw = 0
	dP = m.G1
	if dP == 2 {
		goto aA
	}
	d = l
	S = n
	v = 1
	bx = bw
aB:
	dY = m.G1
	if dY == 2 {
		goto aC
	}
	ay = bw
aD:
	d5 = m.G1
	if d5 == 0 {
		goto aE
	}
	o = bx
aF:
	d7 = m.G1
	if v != 0 {
		goto aG
	}
	bA = 1
aH:
	if bA == 0 {
		az = v
		goto j
	}
	d8 = m.G1
	bB = 0
	if base.B2i32(d8 == bB)|base.B2i32(ay == bB) != 0 {
		goto aI
	}
	T = v
aJ:
	eb = m.G1
	if eb == 0 {
		goto aK
	}
	az = T
j:
	ed = m.G1
	if ed == 0 {
		goto aL
	}
	aB = d
	V = az
aM:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(ay == 1) != 0 {
		goto aN
	}
	bH = aB
aO:
	ei = m.G1
	if ei == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bL = 1
	es = m.G1
	if es == bL {
		h = l
		i = n
		j = u
		k = bL
		goto a
	}
	aC = w
	goto N
aA:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	dV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = dU
	S = dX
	v = dV
	bx = dW
	goto aB
k:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = bK
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bI
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = o
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 16
	w = 0
	goto b
aC:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	ay = d4
	goto aD
aE:
	if d == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	by = Fn12683(m, d, 61)
	a = m.M
	b = m.StepsLeft
	if by == d {
		goto l
	}
	bz = by - d
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(bz+d))))
	if d6 == 0 {
		goto aQ
	}
l:
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	w = -1
	goto b
aQ:
	o = bz
	goto aF
aG:
	bA = d7
	goto aH
aI:
	m.StepsLeft = b - 1
	d9 = Fn12547(m, d)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bI = d
		bJ = v
		bK = 0
		goto k
	}
	T = d9
	goto aJ
aK:
	ec = base.B2i32(T == 0)
	if T == 0 {
		az = ec
		goto j
	}
	w = 0
	goto b
aL:
	m.StepsLeft = b - 1
	bC = Fn12691(m, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	U = Fn12704(m, o+bC+2)
	a = m.M
	b = m.StepsLeft
	if U == 0 {
		goto aR
	}
	if o != 0 {
		goto aS
	}
aT:
	aA = U + o
	ee = 61
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ee)
	bD = bC + 1
	if bD != 0 {
		goto aU
	}
	bF = aA
aV:
	aB = bF
	V = U
	goto aM
aR:
	w = -1
	goto b
aS:
	base.MemoryCopy(m, U, d, o)
	goto aT
aU:
	bE = aA + 1
	base.MemoryCopy(m, bE, S, bD)
	bF = bE
	goto aV
aN:
	m.StepsLeft = b - 1
	eg = Fn12548(m, V, o, V)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eh = m.G1
	if eh == bG {
		bI = aB
		bJ = V
		bK = bG
		goto k
	}
	bH = eg
	goto aO
aP:
	w = bH
	goto b
O:
	eu = *(*int32)(unsafe.Add(a, _consts[35]))
	if eu == 0 {
		goto aW
	}
aX:
	if aC == 0 {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	X = c + 16
	x = eA
	goto P
aW:
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	ev = *(*int32)(unsafe.Add(a, uint32(f+184)))
	bM = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if ev != bM {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(f+188)))
	ex = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if ew != ex {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10066(m, f, bM)
	a = m.M
	b = m.StepsLeft
m:
	aD = f + 48
	ey = *(*int32)(unsafe.Add(a, uint32(aD)))
	bN = ey - 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = bN
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bN
	ez = *(*int32)(unsafe.Add(a, uint32(aD)))
	if ez == 0 {
		goto aY
	}
aZ:
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto aZ
Q:
	Y = 0
	eC = m.G1
	if eC == 2 {
		goto a0
	}
	aE = 25352702
	Z = X
	bO = Y
	aF = Y
	bP = Y
a1:
	eM = m.G1
	if eM == 2 {
		goto a2
	}
	aG = Y
a3:
	eT = m.G1
	if eT == 0 {
		goto a4
	}
	aI = bO
	aJ = bP
a5:
	eU = m.G1
	bR = 0
	if base.B2i32(eU == bR)|base.B2i32(aG == bR) != 0 {
		goto a6
	}
	r = aI
a7:
	eX = m.G1
	if eX == 0 {
		goto a8
	}
	aK = aF
a9:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(aG == 1) != 0 {
		goto ba
	}
bb:
	e2 = m.G1
	if e2 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fc = m.G1
	if fc == 1 {
		h = X
		i = x
		j = u
		k = 2
		goto a
	}
	aa = bY
	goto R
a0:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 20
	eG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(y)))
	eI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aE = eH
	Z = eL
	bO = eI
	aF = eJ
	bP = eK
	goto a1
o:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = bX
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = bW
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aJ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	bY = 0
	goto n
a2:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aG = eS
	goto a3
a4:
	bQ = m.G0
	aH = bQ - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = Z
	aI = bQ
	aJ = aH
	goto a5
a6:
	m.StepsLeft = b - 1
	eV = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		bV = aI
		bW = aF
		bX = 0
		goto o
	}
	r = eV
	goto a7
a8:
	bS = r + 16
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if eY&32 != 0 {
		goto bd
	}
	bT = bS
be:
	aK = bT
	goto a9
bd:
	eZ = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = eZ
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9376(m, r, aK, aE, Z)
	a = m.M
	b = m.StepsLeft
	bU = 1
	e1 = m.G1
	if e1 == bU {
		bV = r
		bW = aK
		bX = bU
		goto o
	}
	goto bb
bc:
	m.G0 = aJ + 16
	bY = r
	goto n
S:
	fe = m.G1
	if fe == 2 {
		goto bf
	}
	ab = x
	aL = aa
bg:
	fl = m.G1
	if fl == 2 {
		goto bh
	}
	aM = 0
bi:
	fs = m.G1
	b0 = 0
	if base.B2i32(fs == b0)|base.B2i32(aM == b0) != 0 {
		goto bj
	}
	aN = ab
bk:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aM == 1) != 0 {
		goto bl
	}
bm:
	fx = m.G1
	if fx == 0 {
		goto bn
	}
bo:
	fH = m.G1
	if fH == 1 {
		h = aa
		i = x
		j = u
		k = 3
		goto a
	}
	goto T
bf:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fk = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ab = fj
	aL = fk
	goto bg
p:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = b3
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b2
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = aL
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	goto bo
bh:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aM = fr
	goto bi
bj:
	m.StepsLeft = b - 1
	ft = Fn5178(m, ab, aL)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		b2 = ab
		b3 = 0
		goto p
	}
	aN = ft
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn5224(m, aN)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	fw = m.G1
	if fw == b1 {
		b2 = aN
		b3 = b1
		goto p
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fK = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = fK
	goto X
Y:
	if ac != 0 {
		aS = ac
		goto ac
	}
	ad = c + 28
	goto Z
aa:
	B = 0
	fN = m.G1
	if fN == 2 {
		goto bp
	}
	af = ad
	b6 = B
	b7 = B
	b8 = B
bq:
	fW = m.G1
	if fW == 2 {
		goto br
	}
	b9 = B
bs:
	f3 = m.G1
	if f3 == 0 {
		goto bt
	}
	cf = B
	ah = b6
	cg = b7
	ai = b8
bu:
	f7 = m.G1
	if f7 == 0 {
		goto bv
	}
	aQ = cg
bw:
	ga = m.G1
	cn = 0
	if base.B2i32(ga == cn)|base.B2i32(b9 == cn) != 0 {
		goto bx
	}
q:
	gc = m.G1
	if gc == 0 {
		goto by
	}
r:
	gm = m.G1
	if gm == 1 {
		h = p
		i = ad
		j = A
		k = 4
		goto a
	}
	goto ab
bp:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 16
	fR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(ae)))
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = fS
	b6 = fV
	b7 = fT
	b8 = fU
	goto bq
bz:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = aR
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 16
	goto r
br:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 4
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	b9 = f2
	goto bs
bt:
	f4 = m.G0
	aO = f4 - 16
	m.G0 = aO
	ca = *(*int32)(unsafe.Add(a, _consts[53]))
	cb = *(*int32)(unsafe.Add(a, _consts[35]))
	if cb != 0 {
		ag = cb
		goto s
	}
	m.StepsLeft = b - 1
	cc = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = cc
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(cc+28)))
	if ce == cd {
		ag = cd
		goto s
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ce+12)))
	ag = f5
s:
	f6 = *(*int32)(unsafe.Add(a, uint32(ca+44)))
	cf = base.B2i32(ag != f6)
	ah = aO
	cg = ag
	ai = ca
	goto bu
bv:
	if cf == 0 {
		goto bA
	}
	cj = *(*int32)(unsafe.Add(a, _consts[35]))
	if cj != 0 {
		aP = cj
		goto t
	}
	m.StepsLeft = b - 1
	ck = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ck
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	if cm == cl {
		aP = cl
		goto t
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	aP = f9
t:
	aQ = aP
	goto bw
bA:
	ch = ai + 48
	f8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = f8 + 1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	*(*int32)(unsafe.Add(a, uint32(af))) = ci
	goto q
bx:
	aR = 0
	m.StepsLeft = b - 1
	Fn11451(m, aQ, ai, aR, aR, af)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		goto bz
	}
	goto q
by:
	m.G0 = ah + 16
	goto r
ad:
	co = 0
	gp = m.G1
	if gp == 2 {
		goto bB
	}
	q = p
	cq = co
bC:
	gw = m.G1
	if gw == 2 {
		goto bD
	}
	cr = co
bE:
	gD = m.G1
	if gD == 0 {
		goto bF
	}
	ak = cq
bG:
	gF = m.G1
	cu = 0
	if base.B2i32(gF == cu)|base.B2i32(cr == cu) != 0 {
		goto bH
	}
bI:
	gH = m.G1
	if gH == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gT = m.G1
	if gT == 1 {
		h = p
		i = aS
		j = A
		k = 5
		goto a
	}
	aX = aW
	goto ae
bB:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 8
	gt = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(gt)))
	gu = *(*int32)(unsafe.Add(a, uint32(cp)))
	gv = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	q = gu
	cq = gv
	goto bC
bK:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = 0
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = q
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = ak
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	aW = 0
	goto c
bD:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	cr = gC
	goto bE
bF:
	m.StepsLeft = b - 1
	cs = Fn12683(m, q, 61)
	a = m.M
	b = m.StepsLeft
	if q != cs {
		goto bL
	}
bM:
	*(*int32)(unsafe.Add(a, _consts[19])) = 28
	aW = -1
	goto c
bN:
	ak = ct
	goto bG
bL:
	ct = cs - q
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(ct+q))))
	if gE == 0 {
		goto bN
	}
	goto bM
bH:
	m.StepsLeft = b - 1
	Fn12517(m)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto bK
	}
	goto bI
bJ:
	aT = 0
	al = *(*int32)(unsafe.Add(a, _consts[56]))
	if al == aT {
		an = aT
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if cv == 0 {
		an = aT
		goto d
	}
	C = al
	D = cv
	aU = al
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gI = Fn12693(m, q, D, ak)
	a = m.M
	b = m.StepsLeft
	if gI != 0 {
		goto u
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(ak+D))))
	if gJ != 61 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn12549(m, D, 0)
	a = m.M
	b = m.StepsLeft
	am = C
bP:
	aV = aU + 4
	cw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cw != 0 {
		C = am
		D = cw
		aU = aV
		goto bO
	}
	cx = 0
	if am == aV {
		an = cx
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	an = cx
d:
	aW = an
	goto c
u:
	if C != aU {
		goto bQ
	}
bR:
	am = C + 4
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	goto bR
af:
	gV = *(*int32)(unsafe.Add(a, _consts[35]))
	if gV == 0 {
		goto bS
	}
bT:
	if aX == 0 {
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	ao = g1
	goto ag
bS:
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	gW = *(*int32)(unsafe.Add(a, uint32(g+184)))
	cz = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if gW != cz {
		goto v
	}
	gX = *(*int32)(unsafe.Add(a, uint32(g+188)))
	gY = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if gX != gY {
		goto v
	}
	m.StepsLeft = b - 1
	Fn10066(m, g, cz)
	a = m.M
	b = m.StepsLeft
v:
	aY = g + 48
	gZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	cA = gZ - 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = cA
	*(*int32)(unsafe.Add(a, uint32(c+28))) = cA
	g0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if g0 == 0 {
		goto bU
	}
bV:
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto bV
ah:
	ap = 0
	g3 = m.G1
	if g3 == 2 {
		goto bW
	}
	aZ = 25352700
	aq = c
	cB = ap
	a0 = ap
	cC = ap
bX:
	hd = m.G1
	if hd == 2 {
		goto bY
	}
	a1 = ap
bZ:
	hk = m.G1
	if hk == 0 {
		goto b0
	}
	a3 = cB
	a4 = cC
b1:
	hl = m.G1
	cE = 0
	if base.B2i32(hl == cE)|base.B2i32(a1 == cE) != 0 {
		goto b2
	}
	s = a3
b3:
	ho = m.G1
	if ho == 0 {
		goto b4
	}
	a5 = a0
b5:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(a1 == 1) != 0 {
		goto b6
	}
b7:
	ht = m.G1
	if ht == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hD = m.G1
	if hD == 1 {
		h = p
		i = ao
		j = A
		k = 6
		goto a
	}
	a6 = cL
	goto ai
bW:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 20
	g7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(E)))
	g9 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(E)+12))
	hb = *(*int32)(unsafe.Add(a, uint32(E)+16))
	hc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = g8
	aq = hc
	cB = g9
	a0 = ha
	cC = hb
	goto bX
x:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = cK
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cI
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = cJ
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = a4
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 20
	cL = 0
	goto w
bY:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 4
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	a1 = hj
	goto bZ
b0:
	cD = m.G0
	a2 = cD - 16
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = aq
	a3 = cD
	a4 = a2
	goto b1
b2:
	m.StepsLeft = b - 1
	hm = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		cI = a3
		cJ = a0
		cK = 0
		goto x
	}
	s = hm
	goto b3
b4:
	cF = s + 16
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if hp&32 != 0 {
		goto b9
	}
	cG = cF
ca:
	a5 = cG
	goto b5
b9:
	hq = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = hq
	goto ca
b6:
	m.StepsLeft = b - 1
	Fn9376(m, s, a5, aZ, aq)
	a = m.M
	b = m.StepsLeft
	cH = 1
	hs = m.G1
	if hs == cH {
		cI = s
		cJ = a5
		cK = cH
		goto x
	}
	goto b7
b8:
	m.G0 = a4 + 16
	cL = s
	goto w
aj:
	hF = m.G1
	if hF == 2 {
		goto cb
	}
	ar = ao
	a7 = a6
cc:
	hM = m.G1
	if hM == 2 {
		goto cd
	}
	a8 = 0
ce:
	hT = m.G1
	cN = 0
	if base.B2i32(hT == cN)|base.B2i32(a8 == cN) != 0 {
		goto cf
	}
	a9 = ar
cg:
	hW = m.G1
	if base.B2i32(hW == 0)|base.B2i32(a8 == 1) != 0 {
		goto ch
	}
ci:
	hY = m.G1
	if hY == 0 {
		goto cj
	}
ck:
	h8 = m.G1
	if h8 == 1 {
		h = a6
		i = ao
		j = A
		k = 7
		goto a
	}
	goto ak
cb:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 8
	hJ = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(cM)))
	hL = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	ar = hK
	a7 = hL
	goto cc
y:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = cQ
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cP
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = a7
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 8
	goto ck
cd:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	a8 = hS
	goto ce
cf:
	m.StepsLeft = b - 1
	hU = Fn5178(m, ar, a7)
	a = m.M
	b = m.StepsLeft
	hV = m.G1
	if hV == 1 {
		cP = ar
		cQ = 0
		goto y
	}
	a9 = hU
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn5224(m, a9)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hX = m.G1
	if hX == cO {
		cP = a9
		cQ = cO
		goto y
	}
	goto ci
cj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	m.G0 = c + 32
	goto an
}
func Fn6308(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, c, d int32
	var at, T, U, V, A, be, bf, bg, bh, bi, bj, bk, j, bl, bm, B int32
	var bn, bo, bp, au, bq, av, C, o, f, br, aw, bs, bt, D, W, bu int32
	var ax, X, bv, ay, Y, bw, bx, by, bz, bA, az, bB, bC, aA, aB, bD int32
	var bE, bF, bG, bH, bI, bJ, aC, bK, bL, E, bM, Z, aD, bN, bO, aa int32
	var ab, F, bP, aE, bQ, bR, ac, bS, aF, bT, bU, aG, G, bV, bW, bX int32
	var bY, bZ, b0, b1, aH, b2, b3, b4, ad, b5, ae, b6, b7, aI, p, q int32
	var b8, k, b9, ca, aJ, cb, l, cc, aK, af, cd, ag, H, I, ah, ai int32
	var ce, aL, cf, cg, aj, ch, aM, aN, aO, aP, aQ, aR, aS, ci, ak, al int32
	var J, K, am, L, an, cj, aT, ck, cl, cm, cn, co, N, cp, cq, cr int32
	var cs, n, ao, ap, aq, ct, cu, cv, cw, cx, cy, cz, r, cA, aU, cB int32
	var cC, g, cD, aV, cE, cF, aW, cG, cH, aX, cI, cJ, O, cK, cL, cM int32
	var aY, cN, P, Q, R, cO, cP, cQ, cR, cS, cT, S, cU, cV, cW, aZ int32
	var cX, ar, cY, cZ, c0, c1, c2, c3, c4, c5, as, c6, c7, c8, c9, da int32
	var db, dc, dd, a0, de, df, dg, dh, di, dj, dk, a1, dl, dm, dn, do int32
	var dp, dq, dr, s, t, u, v, w, x, y, z, ds, dt, du, dv, dw int32
	var dx, h, dy, dz, dA int32
	i = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	d = l1
	at = i
	T = i
	U = i
	V = i
	A = i
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	j = i
i:
	bl = m.G1
	if bl == 0 {
		goto j
	}
	B = at
k:
	bn = m.G1
	if bn == 0 {
		goto l
	}
	av = B
	C = T
	o = U
	f = V
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	D = av
	W = C
o:
	bu = m.G1
	if D != 0 {
		goto p
	}
	ax = 1
q:
	X = 0
	bv = m.G1
	if base.B2i32(bv == X)|base.B2i32(j == X) != 0 {
		goto r
	}
	ay = X
s:
	if ay != 0 {
		goto t
	}
	ae = D
u:
	b6 = m.G1
	if b6 != 0 {
		goto v
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aI = b7
w:
	p = W
	q = aI
x:
	b8 = m.G1
	if b8 != 0 {
		goto y
	}
	k = c + 84
z:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	l = o
B:
	cc = m.G1
	if cc == 0 {
		goto C
	}
	H = c
	I = d
	ah = q
	ai = p
D:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 2) != 0 {
		goto E
	}
	aj = I
F:
	ch = m.G1
	if ch == 0 {
		goto G
	}
H:
	aM = H
	aN = aj
	aO = ah
	aP = ai
	aQ = l
	aR = f
	aS = k
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	ak = aM
	al = aN
	J = aO
	K = aP
	am = aQ
	L = aR
	an = aS
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
	ar = ak
M:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	dr = m.G1
	if dr == 0 {
		goto P
	}
	m.StepsLeft = b
	return
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	d = bd
	at = a8
	T = a9
	U = ba
	V = bb
	A = bc
	goto g
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = z
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 28
	m.StepsLeft = b
	return
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	j = bk
	goto i
j:
	bm = *(*int32)(unsafe.Add(a, uint32(c+84)))
	B = bm
	goto k
l:
	if B != 0 {
		aM = c
		aN = d
		aO = B
		aP = T
		aQ = U
		aR = V
		aS = A
		goto I
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c+76)))
	bp = *(*int32)(unsafe.Add(a, uint32(c+80)))
	au = c + 72
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	av = au
	C = bq
	o = bp
	f = bo & -28673
	goto m
n:
	if C != 0 {
		bs = *(*int32)(unsafe.Add(a, uint32(C+4)))
		bt = *(*int32)(unsafe.Add(a, uint32(c+68)))
		D = bt
		W = bs
		goto o
	}
	aw = 25404223
	p = aw
	q = aw
	goto x
p:
	ax = bu
	goto q
r:
	ay = ax
	goto s
t:
	Y = 0
	bw = m.G1
	if bw == 2 {
		goto Q
	}
	aA = Y
	aB = Y
R:
	bD = m.G1
	if bD == 2 {
		goto S
	}
	aC = Y
T:
	bK = m.G1
	if bK == 0 {
		goto U
	}
	E = aB
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	ab = aA
	F = E
X:
	bP = m.G1
	aE = 0
	if base.B2i32(bP == aE)|base.B2i32(aC == aE) != 0 {
		goto Y
	}
	ac = ab
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	aG = F
ab:
	G = aG
c:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b5 = m.G1
	if b5 == 1 {
		s = c
		t = d
		u = D
		v = W
		w = o
		x = f
		y = A
		z = 0
		goto a
	}
	ae = ad
	goto u
Q:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(az)))
	bC = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bC
	aB = bB
	goto R
ad:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = F
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = ab
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 8
	ad = 0
	goto d
S:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aC = bJ
	goto T
U:
	bL = *(*int32)(unsafe.Add(a, _consts[57]))
	E = bL
	goto V
W:
	if E != 0 {
		G = E
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[58]))
	if !(0 <= Z) {
		ab = Z
		F = 0
		goto X
	}
	aD = Z & 16777215
	bN = *(*int32)(unsafe.Add(a, _consts[59]))
	if aD < bN {
		goto ae
	}
	aa = 0
af:
	*(*int32)(unsafe.Add(a, _consts[57])) = aa
	ad = aa
	goto d
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[60])))
	aa = bO
	goto af
Y:
	m.StepsLeft = b - 1
	bQ = Fn4629(m)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ad
	}
	ac = bQ
	goto Z
aa:
	if ac < 0 {
		G = F
		goto c
	}
	aF = ac & 16777215
	bT = *(*int32)(unsafe.Add(a, _consts[59]))
	if bT <= aF {
		G = 0
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[60])))
	aG = bU
	goto ab
ac:
	ad = G
	goto d
v:
	aI = ae
	goto w
y:
	k = A
	goto z
A:
	m.StepsLeft = b - 1
	ca = Fn10494(m, p, q, f, o)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cb = m.G1
	if cb == aJ {
		s = c
		t = d
		u = q
		v = p
		w = o
		x = f
		y = k
		z = aJ
		goto a
	}
	l = ca
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l == 0 {
		ak = c
		al = d
		J = q
		K = p
		am = l
		L = f
		an = k
		goto K
	}
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	aK = c + 100
	af = 131072
	cd = base.B2i32(af < d)
	if af < d {
		goto ag
	}
	ag = af
ah:
	*(*int32)(unsafe.Add(a, uint32(aK))) = ag
	H = c + 88
	I = ag
	ah = aK
	ai = cd
	goto D
ag:
	ag = d
	goto ah
E:
	aL = 1
	m.StepsLeft = b - 1
	cf = Fn5713(m, I, aL)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aL {
		s = H
		t = I
		u = ah
		v = ai
		w = l
		x = f
		y = k
		z = 2
		goto a
	}
	aj = cf
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	goto H
J:
	m.StepsLeft = b
	return
L:
	aT = 0
	ck = m.G1
	if ck == 2 {
		goto ai
	}
	n = K
	ao = J
	ap = L
	aq = aT
aj:
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	r = aT
al:
	cA = m.G1
	aU = 0
	if base.B2i32(cA == aU)|base.B2i32(r == aU) != 0 {
		goto am
	}
	g = aq
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 1) != 0 {
		goto ao
	}
ap:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto aq
	}
	aX = n
ar:
	cI = m.G1
	if cI == 0 {
		goto as
	}
	O = aX
at:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(r == 3) != 0 {
		goto au
	}
	aY = O
av:
	cN = m.G1
	if cN == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		s = ak
		t = al
		u = J
		v = K
		w = am
		x = L
		y = an
		z = 3
		goto a
	}
	ar = aZ
	goto M
ai:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	cq = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = cp
	ao = cs
	ap = cq
	aq = cr
	goto aj
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = R
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aZ = 0
	goto e
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	r = cz
	goto al
am:
	m.StepsLeft = b - 1
	cB = Fn9517(m, 25367167, 26)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		P = n
		Q = aq
		R = 0
		goto b
	}
	g = cB
	goto an
ao:
	m.StepsLeft = b - 1
	Fn10490(m, n, ao, ap, g)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cE = m.G1
	if cE == aV {
		P = n
		Q = g
		R = aV
		goto b
	}
	goto ap
aq:
	aW = 1
	m.StepsLeft = b - 1
	cG = Fn9532(m, g, 25367127, aW)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == aW {
		P = n
		Q = g
		R = 2
		goto b
	}
	aX = cG
	goto ar
as:
	cJ = *(*int32)(unsafe.Add(a, _consts[61]))
	O = cJ
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn5054(m, O, g)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		P = O
		Q = g
		R = 3
		goto b
	}
	aY = cL
	goto av
aw:
	aZ = aY
	goto e
N:
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	as = ar
ay:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	a0 = 0
aA:
	if base.B2i32(c6 == 0)|base.B2i32(a0 == 0) != 0 {
		goto aB
	}
aC:
	df = m.G1
	if df == 0 {
		goto aD
	}
aE:
	dq = m.G1
	if dq == 1 {
		s = ar
		t = al
		u = J
		v = K
		w = am
		x = L
		y = an
		z = 4
		goto a
	}
	goto O
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	as = c5
	goto ay
aF:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + a1
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = as
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + a1
	goto aE
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a0 = dd
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5248(m, as, 6, 10)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aF
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6325(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aj, ak, al, am, an, u, ao, ap, aq, ar, c, R, d, v, as int32
	var at, au, av, aw, ax, ay, e, az, o, aA, B, C, w, p, aB, S int32
	var D, aC, T, aD, aE, l, aF, U, f, n, x, aG, V, aH, W, aI int32
	var aJ, aK, X, y, Y, Z, aL, aM, aN, aa, aO, ab, aP, q, r, s int32
	var aQ, aR, aS, E, F, G, aT, aU, z, aV, aW, aX, H, I, J, K int32
	var aY, L, aZ, a0, a1, a2, a3, ac, a4, a5, ad, ae, a6, a7, a8, a9 int32
	var ba, bb, bc, af, bd, be, N, ag, O, P, bf, ah, bg, bh, bi, bj int32
	var bk, bl, bm, bn, ai, bo, bp, bq, br, bs, bt, Q, bu, bv, bw, g int32
	var h, i, j, k, bx, by, bz, bA, bB, bC, A, bD, bE, bF int32
	t = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	c = l0
	R = t
	d = t
	v = t
e:
	as = m.G1
	if as == 2 {
		goto f
	}
	e = t
g:
	az = m.G1
	if az != 0 {
		goto h
	}
	o = base.B2i32(c == 0)
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	w = o
	p = v
k:
	aB = m.G1
	if w != 0 {
		goto l
	}
	S = 1
m:
	D = 0
	aC = m.G1
	if base.B2i32(aC == D)|base.B2i32(e == D) != 0 {
		goto n
	}
	T = D
o:
	if T != 0 {
		goto p
	}
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	f = w
	n = d
	x = p
s:
	aG = m.G1
	if n != 0 {
		goto t
	}
	V = 1
u:
	if V != 0 {
		goto v
	}
w:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+104)))
	y = X
	Y = base.B2i32(X == 0)
y:
	if Y != 0 {
		goto z
	}
	Z = 1
A:
	if Z != 0 {
		goto B
	}
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	q = f
	r = n
	s = y
b:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
F:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	E = q
	F = r
	G = s
H:
	aT = m.G1
	if aT == 0 {
		goto I
	}
	z = c
J:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	H = z
	I = E
	J = F
	K = G
N:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bs = m.G1
	if bs == 0 {
		goto Q
	}
	Q = H
R:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(u)+12))
	c = ao
	R = ap
	d = ar
	v = aq
	goto e
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = k
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	m.StepsLeft = b
	return 0
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	e = ay
	goto g
h:
	o = R
	goto i
j:
	if o != 0 {
		q = o
		r = d
		s = v
		goto b
	}
	if c&3 != 0 {
		q = o
		r = d
		s = v
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B & 2048
	if C != 0 {
		q = B
		r = d
		s = C
		goto b
	}
	w = base.B2i32(B&16415 != 16389)
	p = C
	goto k
l:
	S = aB
	goto m
n:
	T = S
	goto o
p:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = c
		h = w
		i = d
		j = p
		k = 0
		goto a
	}
	goto q
r:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if l == 0 {
		E = l
		F = d
		G = p
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if aF < 0 {
		H = c
		I = l
		J = d
		K = p
		goto N
	}
	U = *(*int32)(unsafe.Add(a, uint32(l+84)))
	f = l
	n = base.B2i32(U == 0)
	x = U
	goto s
t:
	V = aG
	goto u
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 1) != 0 {
		goto V
	}
W:
	goto w
V:
	m.StepsLeft = b - 1
	Fn10488(m, x)
	a = m.M
	b = m.StepsLeft
	W = 1
	aI = m.G1
	if aI == W {
		g = c
		h = f
		i = n
		j = x
		k = W
		goto a
	}
	goto W
x:
	y = x
	Y = n
	goto y
z:
	Z = aJ
	goto A
B:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
Y:
	goto C
X:
	m.StepsLeft = b - 1
	Fn10488(m, y)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		g = c
		h = f
		i = n
		j = y
		k = 2
		goto a
	}
	goto Y
D:
	aa = f + 116
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO & -32513
	ab = f + 12
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP&-4101 | 4
	m.StepsLeft = b
	return c
E:
	m.StepsLeft = b - 1
	Fn5194(m, c)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		g = c
		h = q
		i = r
		j = s
		k = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aU = *(*int32)(unsafe.Add(a, _consts[52]))
	z = aU
	goto J
K:
	m.StepsLeft = b - 1
	Fn5050(m, z, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		g = z
		h = E
		i = F
		j = G
		k = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	L = 0
	aZ = m.G1
	if aZ == 2 {
		goto Z
	}
	ad = L
	ae = L
aa:
	a6 = m.G1
	if a6 == 2 {
		goto ab
	}
	af = L
ac:
	bd = m.G1
	if bd == 0 {
		goto ad
	}
	O = ad
	P = ae
ae:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(af == ah) != 0 {
		goto af
	}
ag:
	bh = m.G1
	if bh == 0 {
		goto ah
	}
c:
	br = m.G1
	if br == 1 {
		g = H
		h = I
		i = J
		j = K
		k = 5
		goto a
	}
	goto P
Z:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = a5
	ae = a4
	goto aa
ai:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = P
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = O
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto c
ab:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto ac
ad:
	be = m.G0
	N = be - 16
	m.G0 = N
	m.StepsLeft = b - 1
	ag = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	O = ag
	P = N
	goto ae
af:
	m.StepsLeft = b - 1
	Fn10159(m, O)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto ai
	}
	goto ag
ah:
	m.G0 = P + 16
	goto c
Q:
	bt = *(*int32)(unsafe.Add(a, _consts[52]))
	Q = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn5050(m, Q, 27750608, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		g = Q
		h = I
		i = J
		j = K
		k = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6488(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aI, aJ, aK, aL, aM, r, aN, aO, aP, aQ, aR, n, G, y, z int32
	var A, aS, aT, aU, aV, aW, aX, aY, d, aZ, ad, a0, a1, H, a2, B int32
	var a3, c, ae, af, C, a4, a5, ag, e, I, a6, ah, a7, a8, s, a9 int32
	var ai, ba, bb, aj, bc, J, bd, t, be, bf, ak, K, al, bg, bh, u int32
	var bi, o, bj, bk, bl, bm, bn, f, bo, bp, bq, br, bs, bt, bu, bv int32
	var L, N, O, P, Q, am, an, ao, bw, bx, by, bz, bA, bB, bC, ap int32
	var bD, bE, R, S, bF, bG, aq, D, T, U, V, bH, ar, bI, bJ, as int32
	var bK, bL, bM, bN, bO, bP, bQ, g, bR, bS, bT, at, bU, W, bV, E int32
	var X, Y, bW, bX, bY, au, p, av, v, bZ, b0, aw, b1, w, b2, b3 int32
	var b4, b5, ax, b6, Z, b7, b8, b9, F, ca, ay, aa, az, aA, aB, cb int32
	var aC, cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, cl, cm, cn, co, cp int32
	var aE, cq, cr, ab, cs, aF, aG, ct, cu, cv, cw, cx, cy, cz, aH, cA int32
	var cB, cC, cD, cE, cF, cG, ac, cH, h, i, j, k, l, cI, cJ, cK int32
	var cL, cM, cN, x, cO, cP, cQ int32
	q = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	n = l0
	G = q
	y = q
	z = q
	A = q
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	d = q
h:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(d == ad) != 0 {
		goto i
	}
	H = G
j:
	a2 = m.G1
	if a2 != 0 {
		goto k
	}
	B = base.B2i32(H == 0)
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	c = z
n:
	ae = B
	af = y
	C = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	e = ae
	I = af
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	s = I
s:
	a9 = m.G1
	if s != 0 {
		goto t
	}
	ai = 1
u:
	if ai != 0 {
		goto v
	}
	t = s
w:
	be = m.G1
	if be == 0 {
		goto x
	}
	u = C
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
	W = e
A:
	bV = m.G1
	if bV == 0 {
		p = W
		av = t
		v = u
		goto B
	}
	E = W
	X = t
	Y = u
C:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	au = E
E:
	p = au
	av = X
	v = Y
B:
	bZ = m.G1
	if bZ == 0 {
		goto F
	}
	w = av
G:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	Z = p
K:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	F = Z
M:
	ca = m.G1
	if F != 0 {
		goto N
	}
	ay = 1
O:
	if ay == 0 {
		ae = F
		af = w
		C = v
		goto o
	}
	aa = F
	az = w
	aA = c
	aB = v
P:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	cG = m.G1
	if cG == 0 {
		goto S
	}
	ac = aa
b:
	cH = m.G1
	if cH == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aN
	G = aR
	y = aO
	z = aP
	A = aQ
	goto f
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = l
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = b
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
	goto h
i:
	m.StepsLeft = b - 1
	a0 = Fn6368(m, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		h = G
		i = y
		j = z
		k = A
		l = 0
		goto a
	}
	H = a0
	goto j
k:
	B = H
	goto l
m:
	if B != 0 {
		aa = B
		az = y
		aA = z
		aB = A
		goto P
	}
	c = n + 20
	goto n
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	e = ag
	I = base.B2i32(ag == 0)
	goto q
r:
	if I != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	a7 = base.B2i32(ah&31 == 11)
	if ah&31 == 11 {
		E = e
		X = a7
		Y = C
		goto C
	}
c:
	a8 = *(*int32)(unsafe.Add(a, _consts[62]))
	s = a8
	goto s
t:
	ai = a9
	goto u
v:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	J = s
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
X:
	t = J
	goto w
U:
	m.StepsLeft = b - 1
	bb = Fn9960(m, 25297262, 4)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bc = m.G1
	if bc == aj {
		h = e
		i = s
		j = c
		k = C
		l = aj
		goto a
	}
	J = bb
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[62])) = J
	goto X
x:
	bf = m.G0
	ak = 16
	K = bf - ak
	m.G0 = K
	m.StepsLeft = b - 1
	al = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = al
	bg = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	bh = Fn10794(m, bg)
	a = m.M
	b = m.StepsLeft
	m.G0 = K + ak
	u = base.B2i32(bh != 0)
	goto y
z:
	o = 0
	bj = m.G1
	if bj == 2 {
		goto Y
	}
	L = e
	N = t
	O = o
	P = o
	Q = u
	am = o
	an = o
	ao = o
Z:
	bw = m.G1
	if bw == 2 {
		goto aa
	}
	ap = o
ab:
	bD = m.G1
	if bD == 0 {
		goto ac
	}
	D = Q
	T = am
	U = an
	V = ao
ad:
	bH = m.G1
	ar = 0
	if base.B2i32(bH == ar)|base.B2i32(ap == ar) != 0 {
		goto ae
	}
	as = D
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		h = e
		i = t
		j = c
		k = u
		l = 2
		goto a
	}
	W = at
	goto A
Y:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 32
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	br = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	L = bo
	N = bp
	O = bq
	P = br
	Q = bs
	am = bv
	an = bt
	ao = bu
	goto Z
ah:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = T
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	at = 0
	goto d
aa:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ap = bC
	goto ab
ac:
	bE = m.G0
	R = bE - 16
	m.G0 = R
	S = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	bF = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	if Q != 0 {
		goto ai
	}
	aq = 0
aj:
	D = aq
	T = bG
	U = R
	V = S
	goto ad
ai:
	aq = 3
	goto aj
ae:
	m.StepsLeft = b - 1
	bI = Fn11035(m, V, L, N, O, P, D, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ah
	}
	as = bI
	goto af
ag:
	m.G0 = U + 16
	at = as
	goto d
D:
	m.StepsLeft = b - 1
	bX = Fn6433(m, E)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		h = E
		i = X
		j = c
		k = Y
		l = 3
		goto a
	}
	au = bX
	goto E
F:
	if p != 2 {
		ac = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b0+41))))
	b1 = base.B2i32(aw == 255)
	if aw == 255 {
		ac = p
		goto b
	}
	w = b1
	goto G
H:
	m.StepsLeft = b - 1
	Fn6371(m, n)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		h = p
		i = w
		j = c
		k = v
		l = 4
		goto a
	}
	goto I
J:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = b5 + 41
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(b6)
	Z = ax
	goto K
L:
	m.StepsLeft = b - 1
	b8 = Fn6368(m, n)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		h = Z
		i = w
		j = c
		k = v
		l = 5
		goto a
	}
	F = b8
	goto M
N:
	ay = ca
	goto O
Q:
	aC = 0
	cc = m.G1
	if cc == 2 {
		goto ak
	}
	aD = aC
al:
	cj = m.G1
	if cj == 2 {
		goto am
	}
	aE = aC
an:
	cq = m.G1
	if cq == 0 {
		goto ao
	}
	ab = aD
ap:
	cs = m.G1
	aF = 0
	if base.B2i32(cs == aF)|base.B2i32(aE == aF) != 0 {
		goto aq
	}
ar:
	cu = m.G1
	if cu == 0 {
		goto as
	}
at:
	cF = m.G1
	if cF == 1 {
		h = aa
		i = az
		j = aA
		k = aB
		l = 6
		goto a
	}
	goto R
ak:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto al
au:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aG
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + aH
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + aH
	goto at
am:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aE = cp
	goto an
ao:
	cr = *(*int32)(unsafe.Add(a, _consts[63]))
	ab = cr
	goto ap
aq:
	aG = 0
	m.StepsLeft = b - 1
	Fn5050(m, ab, 25292633, aG)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b
	return ac
}
func Fn6619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, bf, c, ab int32
	var ac, aw, ax, x, y, bg, bh, bi, bj, bk, bl, bm, h, bn, bo, ay int32
	var k, e, bp, bq, az, aA, ad, J, f, br, K, ae, af, bs, aB, bt int32
	var bu, aC, bv, aD, bw, aE, L, i, bx, by, aF, bz, l, bA, bB, N int32
	var bC, bD, bE, bF, bG, O, bH, bI, bJ, bK, d, z, aG, A, bL, bM int32
	var bN, bO, bP, bQ, bR, B, bS, n, bT, bU, aH, aI, ag, P, C, bV int32
	var Q, ah, ai, bW, aJ, bX, bY, aK, bZ, aL, aM, b0, aN, R, aj, b1 int32
	var b2, aO, b3, S, b4, ak, al, D, E, F, b5, b6, b7, aP, aQ, aR int32
	var b8, b9, am, ca, cb, cc, T, U, V, W, X, cd, ce, cf, cg, ch int32
	var ci, Y, cj, ck, cl, aS, cm, Z, cn, an, co, cp, cq, cr, cs, o int32
	var ct, cu, cv, cw, cx, cy, ao, ap, aq, aa, aT, aU, cz, cA, cB, cC int32
	var cD, cE, cF, aV, cG, cH, ar, aW, as, at, cI, aX, cJ, cK, aY, cL int32
	var cM, cN, cO, cP, cQ, cR, p, cS, cT, cU, aZ, cV, au, cW, q, G int32
	var H, I, cX, cY, cZ, a0, a1, a2, a3, c0, c1, av, c2, c3, c4, r int32
	var s, t, u, v, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	w = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	c = l0
	ab = l1
	ac = l2
	aw = w
	ax = w
	x = w
	y = w
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	h = w
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	k = aw
	e = ax
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	ad = k
	J = x
	f = y
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	af = ad
p:
	bs = m.G1
	aB = 0
	if base.B2i32(bs == aB)|base.B2i32(h == aB) != 0 {
		goto q
	}
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	aC = af
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	L = aC
	i = J
v:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	l = L
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	Z = c
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	au = Z
D:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	q = au
	G = l
	H = i
	I = f
c:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	a0 = q
	a1 = G
	a2 = H
	a3 = I
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
	av = a0
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = a9
	ab = bf
	ac = ba
	aw = bb
	ax = bc
	x = bd
	y = be
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = v
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = u
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 28
	m.StepsLeft = b
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	h = bm
	goto j
k:
	bo = m.G0
	ay = bo - 16
	m.G0 = ay
	k = base.B2i32(c == 0)
	e = ay
	goto l
m:
	if k != 0 {
		q = c
		G = k
		H = x
		I = y
		goto c
	}
	if c&3 != 0 {
		q = c
		G = k
		H = x
		I = y
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		q = c
		G = k
		H = x
		I = y
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aA = az & -2
	ad = aA
	J = aA
	f = az
	goto n
o:
	K = ad
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27750832 {
		aC = K
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if ae != 0 {
		K = ae
		goto O
	}
	af = ae
	goto p
q:
	m.StepsLeft = b - 1
	Fn5090(m, J, 27750832)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		r = c
		s = af
		t = J
		u = f
		v = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aD = c + 20
	if f&1 != 0 {
		goto P
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bw
Q:
	L = aE
	i = e + 12
	goto v
P:
	aE = aD
	goto Q
w:
	m.StepsLeft = b - 1
	by = Fn6611(m, L, e, i)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bz = m.G1
	if bz == aF {
		r = c
		s = L
		t = i
		u = f
		v = aF
		goto a
	}
	l = by
	goto x
y:
	if l == 0 {
		a0 = c
		a1 = l
		a2 = i
		a3 = f
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	goto z
A:
	N = 0
	bC = m.G1
	if bC == 2 {
		goto R
	}
	d = c
	z = N
	aG = N
	A = N
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	B = N
U:
	bS = m.G1
	if bS != 0 {
		goto V
	}
	n = base.B2i32(d == 0)
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
	ag = z
	P = n
	C = A
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	ai = ag
aa:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(B == aJ) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aK = ai
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	R = aK
	aj = P
ag:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(B == 1) != 0 {
		goto ah
	}
	S = aj
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	D = R
	E = S
	F = C
d:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(B == 2) != 0 {
		goto ak
	}
al:
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	aP = D
	aQ = E
	aR = F
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	am = d
ap:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(B == 3) != 0 {
		goto aq
	}
ar:
	cc = m.G1
	if cc == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		r = c
		s = l
		t = i
		u = f
		v = 2
		goto a
	}
	Z = aS
	goto B
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(O)))
	bI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = bH
	z = bK
	aG = bJ
	A = bI
	goto S
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = X
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = T
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = W
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	aS = 0
	goto e
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	B = bR
	goto U
V:
	n = aG
	goto W
X:
	if n != 0 {
		D = z
		E = n
		F = A
		goto d
	}
	if d&3 != 0 {
		D = z
		E = n
		F = A
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if bU&31 != 12 {
		D = z
		E = n
		F = A
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aI = aH & -2
	ag = aI
	P = aI
	C = aH
	goto Y
Z:
	Q = ag
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == 27750832 {
		aK = Q
		goto ae
	}
	ah = *(*int32)(unsafe.Add(a, uint32(Q+52)))
	if ah != 0 {
		Q = ah
		goto at
	}
	ai = ah
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5090(m, P, 27750832)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		T = d
		U = ai
		V = P
		W = C
		X = 0
		goto b
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	aL = d + 20
	aM = C & 1
	if aM != 0 {
		goto au
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = b0
av:
	R = aN
	aj = aM
	goto ag
au:
	aN = aL
	goto av
ah:
	m.StepsLeft = b - 1
	b2 = Fn6607(m, R)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b3 = m.G1
	if b3 == aO {
		T = d
		U = R
		V = aj
		W = C
		X = aO
		goto b
	}
	S = b2
	goto ai
aj:
	ak = S + 16
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == -1 {
		aP = ak
		aQ = S
		aR = al
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = al + 1
	aS = d
	goto e
ak:
	m.StepsLeft = b - 1
	Fn5091(m, d, 25218823)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		T = d
		U = D
		V = E
		W = F
		X = 2
		goto b
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	b9 = *(*int32)(unsafe.Add(a, _consts[64]))
	am = b9
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5050(m, am, 25375640, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		T = am
		U = aP
		V = aQ
		W = aR
		X = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	an = 0
	co = m.G1
	if co == 2 {
		goto aw
	}
	ao = 3316
	ap = e
	aq = 3317
	aa = Z
	aT = an
	aU = an
ax:
	cz = m.G1
	if cz == 2 {
		goto ay
	}
	aV = an
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
	as = aT
	at = aU
aB:
	cI = m.G1
	aX = 0
	if base.B2i32(cI == aX)|base.B2i32(aV == aX) != 0 {
		goto aC
	}
	aY = aa
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cV = m.G1
	if cV == 1 {
		r = Z
		s = l
		t = i
		u = f
		v = 3
		goto a
	}
	au = aZ
	goto D
aw:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 24
	cs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ao = ct
	ap = cu
	aq = cv
	aa = cw
	aT = cy
	aU = cx
	goto ax
aF:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = as
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 24
	aZ = 0
	goto f
ay:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aV = cF
	goto az
aA:
	cH = m.G0
	ar = cH - 16
	m.G0 = ar
	m.StepsLeft = b - 1
	aW = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aW
	as = aW
	at = ar
	goto aB
aC:
	m.StepsLeft = b - 1
	cJ = Fn5267(m, as, ao, ap, aq, aa)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aF
	}
	aY = cJ
	goto aD
aE:
	m.G0 = at + 16
	aZ = aY
	goto f
E:
	m.G0 = e + 16
	m.StepsLeft = b
	return au
F:
	m.StepsLeft = b - 1
	Fn5091(m, q, 25218823)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		r = q
		s = G
		t = H
		u = I
		v = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	c1 = *(*int32)(unsafe.Add(a, _consts[65]))
	av = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn5050(m, av, 25376921, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		r = av
		s = a1
		t = a2
		u = a3
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, d, e, h, X int32
	var Y, aK, aL, aM, aN, aO, aP, aQ, s, aR, Z, aS, aa, ab, f, i int32
	var aT, aU, aV, aW, C, g, j, t, aX, D, aY, aZ, ac, a0, a1, a2 int32
	var a3, k, ad, ae, a4, a5, a6, u, v, w, c, l, a7, af, ag, a8 int32
	var a9, ba, bb, bc, E, bd, be, bf, x, n, ah, bg, y, bh, bi, bj int32
	var bk, bl, bm, bn, F, bo, ai, bp, bq, z, br, aj, bs, ak, bt, bu int32
	var al, am, bv, bw, bx, by, bz, bA, G, bB, bC, bD, an, bE, o, bF int32
	var ao, ap, A, bG, H, bH, bI, I, bJ, bK, J, K, L, N, bL, aq int32
	var ar, O, as, bM, at, bN, bO, bP, bQ, bR, au, bS, bT, P, av, bU int32
	var bV, bW, bX, bY, bZ, b0, aw, b1, b2, B, b3, Q, R, b4, ax, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, ay, cd, ce, cf, cg, ch, S, T, U int32
	var V, W, ci, cj, ck, cl, cm, cn, q, co, cp, cq int32
	var az int64
	r = 0
	aA = m.G1
	if aA == 2 {
		goto h
	}
	d = l0
	e = l1
	h = l2
	X = r
	Y = r
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	s = r
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	ab = r
	f = X
	i = Y
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	w = h
	c = f
	l = i
o:
	a7 = m.G1
	af = 0
	if base.B2i32(a7 == af)|base.B2i32(s == af) != 0 {
		goto p
	}
	o = w
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	A = e
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(s == 1) != 0 {
		goto t
	}
	I = c
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
w:
	J = A
	K = o
	L = I
	N = l
d:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	aq = J
	ar = K
	O = L
	as = N
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	m.StepsLeft = b
	return
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	d = aF
	e = aG
	h = aH
	X = aI
	Y = aJ
	goto i
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = W
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = V
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto k
l:
	Z = 0
	if e != 0 {
		goto C
	}
	aa = Z
D:
	ab = base.B2i32(h == 0)
	f = aa
	i = Z
	goto m
C:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = aS
	goto D
n:
	if ab != 0 {
		g = f
		j = i
		goto a
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h - -64))))
	if aU&4 == 0 {
		g = f
		j = i
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if aV != 0 {
		g = f
		j = i
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if aW != 0 {
		g = f
		j = i
		goto a
	}
	C = 3
	if uint32(f) < uint32(C) {
		J = e
		K = h
		L = f
		N = C
		goto d
	}
	g = f - 3
	j = C
a:
	t = d + 4
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aX+8))) = g
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(D+84))))
	switch aY & 31 {
	case 0, 3:
		goto E
	default:
	}
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a2 & -33554433
F:
	if g == 0 {
		J = e
		K = t
		L = g
		N = j
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	az = *(*int64)(unsafe.Add(a, uint32(a3+16)))
	k = base.I32_wrap_i64(az)
	if k&1 == 0 {
		goto G
	}
	u = base.I32_wrap_i64(int64(uint64(az)>>48)) & 255
	v = int32(uint32(k)>>1) & 127
c:
	w = u - v
	c = g
	l = j
	goto o
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aZ != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(D+80)))
	if ac != 0 {
		goto H
	}
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = a1 | 33554432
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if a0 != 2 {
		goto e
	}
	goto I
J:
	ae = 0
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if a4&48 == ae {
		u = ad
		v = ae
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+24)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k+28)))
	u = a5
	v = a6
	goto c
G:
	ad = 0
	if k != -24 {
		goto J
	}
	u = ad
	v = 0
	goto c
p:
	ag = 0
	a8 = m.G1
	if a8 == 2 {
		goto K
	}
	x = c
	n = w
	ah = ag
L:
	bg = m.G1
	if bg != 0 {
		goto M
	}
	y = x + n
N:
	bh = m.G1
	if bh == 2 {
		goto O
	}
	F = ag
P:
	bo = m.G1
	ai = 0
	if base.B2i32(bo == ai)|base.B2i32(F == ai) != 0 {
		goto Q
	}
	z = y
R:
	br = m.G1
	if base.B2i32(br == 0)&base.B2i32(uint32(n) < 1073741824) != 0 {
		goto S
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(F == 1) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bE = m.G1
	if bE == 1 {
		S = e
		T = w
		U = c
		V = l
		W = 0
		goto b
	}
	o = an
	goto q
K:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 12
	bc = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	be = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	x = bd
	n = bf
	ah = be
	goto L
g:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = am
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = x
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = al
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	an = 0
	goto f
M:
	y = ah
	goto N
O:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	F = bn
	goto P
Q:
	m.StepsLeft = b - 1
	bp = Fn5713(m, y, 4)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		al = y
		am = 0
		goto g
	}
	z = bp
	goto R
S:
	aj = n << 2
	if aj != 0 {
		goto W
	}
X:
	an = z
	goto f
W:
	base.MemoryFill(m, z+x<<2, int32(0), aj)
	goto X
T:
	m.StepsLeft = b - 1
	Fn5724(m, 4, n)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		al = z
		am = ak
		goto g
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if 1073741824 <= uint32(c) {
		aq = e
		ar = o
		O = c
		as = l
		goto y
	}
	ao = c << 2
	if ao != 0 {
		goto Y
	}
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(ap+24))) = o
	if uint32(c) <= 16 {
		goto aa
	}
	A = int32(uint32(c+3) >> 2)
	goto s
Y:
	base.MemoryCopy(m, o, l<<2+e+4, ao)
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(ap - -64))) = 0
	m.StepsLeft = b
	return
t:
	H = 1
	m.StepsLeft = b - 1
	bH = Fn5628(m, A, H)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == H {
		S = A
		T = o
		U = c
		V = l
		W = H
		goto b
	}
	I = bH
	goto u
v:
	bK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bK - -64))) = I
	goto w
x:
	m.StepsLeft = b
	return
z:
	at = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	P = 4
	av = at
ac:
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	aw = at
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	Q = P
	R = av
ag:
	b4 = m.G1
	ax = 0
	if base.B2i32(b4 == ax)|base.B2i32(aw == ax) != 0 {
		goto ah
	}
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
ak:
	cg = m.G1
	if cg == 1 {
		S = aq
		T = ar
		U = O
		V = as
		W = 2
		goto b
	}
	goto A
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(au)))
	bT = *(*int32)(unsafe.Add(a, uint32(au)+4))
	P = bS
	av = bT
	goto ac
al:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Q
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 8
	goto ak
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aw = b0
	goto ae
af:
	b2 = m.G0
	B = b2 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = O
	b3 = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = b3
	R = B
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5050(m, Q, 25349995, R)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6794(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, R, S, T, U, V, j, W, X, Y, Z, e, d, B, C, aa int32
	var ab, ac, ad, ae, af, ag, g, ah, ai, f, aj, ak, D, b, h, E int32
	var al, am, F, t, k, an, G, H, ao, ap, I, u, aq, ar, J, v int32
	var w, as, K, x, at, l, au, L, av, y, n, aw, o, ax, ay, az int32
	var z, aA, N, A, aB, aC, aD, O, P, aE, p, q, r, aF, aG, aH int32
	var aI, aJ, aK, s, aL, aM, aN int32
	var Q int64
	i = 0
	R = m.G1
	if R == 2 {
		goto d
	}
	e = l0
	d = l1
	B = i
	C = i
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	g = i
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	b = B
	h = C
	E = i
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	k = h
k:
	an = m.G1
	G = 0
	if base.B2i32(an == G)|base.B2i32(g == G) != 0 {
		goto l
	}
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	x = k
b:
	at = m.G1
	if at != 0 {
		goto o
	}
	l = b + 32
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	y = d
	n = l
c:
	aw = m.G1
	if aw != 0 {
		goto s
	}
	o = b + 32
t:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	z = o
v:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	A = z
x:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	O = e
z:
	P = O
A:
	aE = m.G1
	if aE == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 16
	V = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e = W
	d = X
	B = Y
	C = Z
	goto e
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	m.StepsLeft = c
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto g
h:
	ai = m.G0
	f = ai - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = f + 32
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+84))))
	D = ak & 31
	b = f
	h = D
	E = base.B2i32(7 < uint32(D))
	goto i
j:
	if E != 0 {
		x = h
		goto b
	}
	am = base.B2i32(int32(1)<<(uint(h)%32)&193 == 0)
	if int32(1)<<(uint(h)%32)&193 == 0 {
		x = am
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	t = b + 16
	*(*int32)(unsafe.Add(a, uint32(d+108))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	k = t
	goto k
l:
	H = 0
	m.StepsLeft = c - 1
	Fn6795(m, e, d, b, H, d)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		p = d
		q = k
		r = H
		goto a
	}
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if I != 0 {
		goto C
	}
	J = k
D:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v == 0 {
		y = v
		n = J
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(w+4))) = v
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(as+8))) = w
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	y = K
	n = w
	goto c
C:
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(u+4))) = I
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aq+8))) = u
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar
	J = u
	goto D
o:
	l = x
	goto p
q:
	m.StepsLeft = c - 1
	Fn6795(m, e, d, l, 0, d)
	a = m.M
	c = m.StepsLeft
	L = 1
	av = m.G1
	if av == L {
		p = d
		q = l
		r = L
		goto a
	}
	goto r
s:
	o = y
	goto t
u:
	m.StepsLeft = c - 1
	ay = Fn6748(m, e, o)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		p = o
		q = n
		r = 2
		goto a
	}
	z = ay
	goto v
w:
	N = 0
	if z == N {
		P = N
		goto A
	}
	A = b + 32
	goto x
y:
	m.StepsLeft = c - 1
	aC = Fn6749(m, e, A)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		p = A
		q = n
		r = 3
		goto a
	}
	O = aC
	goto z
B:
	m.G0 = b + 48
	m.StepsLeft = c
	return P
}
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, n, aB, aC, aD, aE, aF, f, c, E, S int32
	var T, aG, aH, aI, aJ, aK, aL, aM, g, aN, aO, U, V, W, X, aP int32
	var u, Y, o, v, aQ, aR, Z, aS, w, x, aT, aa, aU, aV, d, aW int32
	var aX, y, aY, aZ, ab, a0, p, a1, a2, q, a3, ac, a4, ad, a5, a6 int32
	var a7, a8, a9, F, ba, bb, bc, z, G, ae, bd, be, bf, bg, bh, bi int32
	var bj, af, bk, bl, H, bm, ag, bn, bo, ah, bp, bq, br, bs, bt, bu int32
	var bv, I, bw, bx, by, ai, bz, J, bA, A, bB, aj, bC, bD, bE, bF int32
	var bG, K, bH, bI, bJ, B, L, ak, bK, bL, bM, bN, bO, bP, bQ, al int32
	var bR, bS, N, bT, am, bU, bV, an, bW, bX, bY, bZ, b0, b1, b2, O int32
	var b3, b4, b5, ao, b6, ap, e, b7, aq, b8, P, r, C, b9, ar, ca int32
	var cb, cc, D, cd, ce, cf, as, cg, at, au, Q, av, ch, ci, R, cj int32
	var ck, cl, h, i, j, k, l, cm, cn, co, cp, cq, cr, s, cs, ct int32
	var cu int32
	_ = ce
	t = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	f = l0
	c = l1
	E = l2
	S = t
	T = t
f:
	aG = m.G1
	if aG == 2 {
		goto g
	}
	g = t
h:
	aN = m.G1
	if aN == 0 {
		goto i
	}
	u = E
	Y = t
	o = S
	v = T
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	w = u
	x = v
l:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto m
	}
	d = x
n:
	aW = m.G1
	if aW == 0 {
		goto o
	}
	y = w
p:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	p = f
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	q = y
t:
	a3 = m.G1
	if q != 0 {
		goto u
	}
	ac = 1
v:
	if ac != 0 {
		goto w
	}
	A = p
x:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	ap = A
z:
	e = ap
A:
	b7 = m.G1
	if b7 == 0 {
		goto B
	}
	r = c
	C = q
C:
	b9 = m.G1
	if r != 0 {
		goto D
	}
	ar = 1
E:
	if ar != 0 {
		goto F
	}
	as = r
G:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	at = e
	au = as
	Q = C
	av = d
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
	R = at
K:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 6) != 0 {
		goto L
	}
M:
	cl = m.G1
	if cl == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = aB
	c = aC
	E = aD
	S = aF
	T = aE
	goto f
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = l
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	m.StepsLeft = b
	return 0
g:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	g = aM
	goto h
i:
	aO = m.G0
	U = aO - 16
	m.G0 = U
	V = 4
	W = (E-1)&-4 + V
	X = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	aP = *(*int32)(unsafe.Add(a, uint32(X+V)))
	u = W
	Y = base.B2i32(uint32(aP) <= uint32(W))
	o = U
	v = X
	goto j
k:
	if Y != 0 {
		at = f
		au = c
		Q = u
		av = v
		goto I
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = aR + u
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = Z
	x = aS
	goto l
m:
	m.StepsLeft = b - 1
	aU = Fn6777(m, f, x)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		h = f
		i = c
		j = w
		k = x
		l = 0
		goto a
	}
	d = aU
	goto n
o:
	aX = *(*int32)(unsafe.Add(a, uint32(w+4)))
	y = aX
	goto p
q:
	m.StepsLeft = b - 1
	aZ = Fn6777(m, f, y)
	a = m.M
	b = m.StepsLeft
	ab = 1
	a0 = m.G1
	if a0 == ab {
		h = f
		i = c
		j = y
		k = d
		l = ab
		goto a
	}
	p = aZ
	goto r
s:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	q = base.B2i32(a2&31 != 14)
	goto t
u:
	ac = a3
	goto v
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	J = p
P:
	bA = m.G1
	if bA == 0 {
		e = J
		goto A
	}
	A = J
	goto x
O:
	ad = 0
	a5 = m.G1
	if a5 == 2 {
		goto Q
	}
	z = d
	G = p
	ae = ad
R:
	bd = m.G1
	if bd == 2 {
		goto S
	}
	af = ad
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
	H = ae
V:
	bm = m.G1
	ag = 0
	if base.B2i32(bm == ag)|base.B2i32(af == ag) != 0 {
		goto W
	}
	ah = z
X:
	bp = m.G1
	if bp == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bz = m.G1
	if bz == 1 {
		h = p
		i = c
		j = q
		k = d
		l = 2
		goto a
	}
	J = ai
	goto P
Q:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	bb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	z = ba
	G = bb
	ae = bc
	goto R
Z:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(I))) = z
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ai = 0
	goto b
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	af = bj
	goto T
U:
	bl = *(*int32)(unsafe.Add(a, _consts[67]))
	H = bl
	goto V
W:
	m.StepsLeft = b - 1
	bn = Fn4483(m, H, z, G)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto Z
	}
	ah = bn
	goto X
Y:
	ai = ah
	goto b
y:
	aj = 0
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	B = d
	L = A
	ak = aj
ab:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	al = aj
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	N = ak
af:
	bT = m.G1
	am = 0
	if base.B2i32(bT == am)|base.B2i32(al == am) != 0 {
		goto ag
	}
	an = B
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b6 = m.G1
	if b6 == 1 {
		h = A
		i = c
		j = q
		k = d
		l = 3
		goto a
	}
	ap = ao
	goto z
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	B = bH
	L = bI
	ak = bJ
	goto ab
aj:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = B
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 12
	ao = 0
	goto c
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	al = bQ
	goto ad
ae:
	bS = *(*int32)(unsafe.Add(a, _consts[68]))
	N = bS
	goto af
ag:
	m.StepsLeft = b - 1
	bU = Fn8631(m, N, B, L)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto aj
	}
	an = bU
	goto ah
ai:
	ao = an
	goto c
B:
	aq = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if aq < 0 {
		goto ak
	}
	P = aq
al:
	r = base.B2i32(P&64 == 0)
	C = P
	goto C
ak:
	if e == 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
d:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = b8
	goto al
D:
	ar = b9
	goto E
F:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 4) != 0 {
		goto am
	}
	D = r
an:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 5) != 0 {
		goto ao
	}
ap:
	as = D
	goto G
am:
	m.StepsLeft = b - 1
	cb = Fn7616(m, e)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		h = e
		i = r
		j = C
		k = d
		l = 4
		goto a
	}
	D = cb
	goto an
ao:
	m.StepsLeft = b - 1
	ce = Fn8373(m, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		h = e
		i = D
		j = C
		k = d
		l = 5
		goto a
	}
	goto ap
H:
	m.G0 = o + 16
	m.StepsLeft = b
	return e
J:
	*(*int32)(unsafe.Add(a, uint32(o))) = Q
	ci = *(*int32)(unsafe.Add(a, _consts[66]))
	R = ci
	goto K
L:
	m.StepsLeft = b - 1
	Fn5050(m, R, 25281075, o)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		h = R
		i = au
		j = Q
		k = av
		l = 6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7074(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, L, N, O, P, Q, j, R, S, T, k, b, t, U, V, W int32
	var X, Y, Z, aa, l, ab, u, v, n, o, d, ac, ad, w, ae, af int32
	var ag, x, ah, e, ai, y, aj, z, ak, al, A, am, B, an, ao, C int32
	var f, D, E, ap, F, aq, ar, p, as, q, at, au, G, av, g, aw int32
	var r, ax, H, ay, az, h, aA, aB, I, J, aC, aD, aE, aF, aG, aH int32
	var s, aI, aJ, aK int32
	var K, aL, aM int64
	i = 0
	L = m.G1
	if L == 2 {
		goto d
	}
	k = l0
	b = l1
	t = i
e:
	U = m.G1
	if U == 2 {
		goto f
	}
	l = i
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
	n = k
	o = i
	d = t
i:
	ac = m.G1
	ad = m.G1
	if ad != 0 {
		goto j
	}
	if o == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+80)))
	h = ao
l:
	aA = m.G1
	if aA == 0 {
		goto m
	}
n:
	m.StepsLeft = c
	return
d:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 12
	Q = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	S = *(*int32)(unsafe.Add(a, uint32(j)+4))
	T = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k = R
	b = S
	t = T
	goto e
b:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = J
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 12
	m.StepsLeft = c
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	l = aa
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(k+4)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u+86))))
	n = v
	o = v & 128
	d = u
	goto i
c:
	ax = m.G1
	if ax == 0 {
		goto o
	}
p:
	h = r
	goto l
j:
	f = n
	D = o
q:
	if D != 0 {
		goto r
	}
	E = 1
s:
	if E != 0 {
		goto t
	}
	q = f
u:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	g = q
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
y:
	r = g
	goto c
a:
	C = *(*int32)(unsafe.Add(a, uint32(d+80)))
	f = C
	D = base.B2i32(C == 0)
	goto q
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 8191 < uint32(w) {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if 127 < uint32(ae) {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 127 < uint32(af) {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if 7 < uint32(ag) {
		goto a
	}
	x = b + 16
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 511 < uint32(ah) {
		goto a
	}
	e = d + 88
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	y = ai&-8192 | w
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	z = 8
	ak = n&32895 | aj<<(uint(z)%32)&32512
	*(*uint16)(unsafe.Add(a, uint32(d+86))) = uint16(ak)
	al = *(*int32)(unsafe.Add(a, uint32(b+z)))
	A = al<<13&1040384 | y&-1040385
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	B = A&-7340033 | am<<20&7340032
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B&8388607 | an<<23
	m.StepsLeft = c
	return
r:
	E = ac
	goto s
t:
	ap = m.G1
	F = 0
	if base.B2i32(ap == F)|base.B2i32(l == F) != 0 {
		goto z
	}
	p = f
A:
	as = m.G1
	if as == 0 {
		r = p
		goto c
	}
	q = p
	goto u
z:
	m.StepsLeft = c - 1
	aq = Fn5809(m, f, 44, 24)
	a = m.M
	c = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		I = f
		J = 0
		goto b
	}
	p = aq
	goto A
v:
	m.StepsLeft = c - 1
	au = Fn5789(m, 44)
	a = m.M
	c = m.StepsLeft
	G = 1
	av = m.G1
	if av == G {
		I = q
		J = G
		goto b
	}
	g = au
	goto w
x:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g))) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	goto y
o:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = r
	H = d + 86
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	az = ay | 128
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(az)
	goto p
m:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(h+40))) = aB
	aL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h+32))) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h+24))) = aM
	goto n
}
func Fn7096(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, i, ak, al, am, an, ao, ap, c, B, C int32
	var u, D, v, aq, ar, as, at, au, av, aw, g, ax, R, S, ay, az int32
	var aA, aB, aC, E, aD, aE, aF, F, G, H, aG, aH, aI, aJ, aK, aL int32
	var aM, T, aN, w, aO, U, aP, aQ, V, aR, aS, aT, aU, aV, aW, aX int32
	var I, aY, aZ, a0, W, a1, d, a2, X, Y, J, f, a3, K, a4, a5 int32
	var e, a6, L, a7, a8, a9, ba, bb, Z, N, j, bc, x, s, bd, O int32
	var P, be, bf, y, bg, bh, bi, bj, bk, bl, bm, bn, z, bo, bp, bq int32
	var br, bs, bt, bu, bv, aa, bw, bx, by, bz, bA, bB, bC, ab, bD, bE int32
	var bF, bG, bH, ac, bI, ad, bJ, bK, ae, t, A, bL, Q, bM, bN, bO int32
	var bP, bQ, bR, bS, k, l, n, o, p, q, bT, bU, bV, bW, bX, bY int32
	var r, bZ, b0, b1 int32
	h = 0
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
	B = h
	C = h
	u = h
	D = h
	v = h
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	g = h
h:
	ax = m.G1
	R = 0
	if base.B2i32(ax == R)|base.B2i32(g == R) != 0 {
		goto i
	}
	d = C
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	J = B
	f = D
l:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
	e = J
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	N = u
	j = v
p:
	bc = m.G1
	if bc == 0 {
		goto q
	}
	x = e
	s = N
r:
	bd = m.G1
	if bd == 0 {
		goto s
	}
	P = x
t:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	y = P
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(g == 3) != 0 {
		goto w
	}
	ad = y
x:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	ae = ad
z:
	t = ae
	A = s
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
C:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 4) != 0 {
		goto D
	}
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
G:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 24
	aj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	an = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = ak
	B = ap
	C = al
	u = am
	D = an
	v = ao
	goto f
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = q
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	m.StepsLeft = b
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	g = aw
	goto h
i:
	S = 0
	ay = m.G1
	if ay == 2 {
		goto K
	}
	F = 7
	G = S
	H = 16
L:
	aG = m.G1
	if aG == 2 {
		goto M
	}
	T = S
N:
	aN = m.G1
	if aN == 0 {
		goto O
	}
	w = F
P:
	aO = m.G1
	U = 0
	if base.B2i32(aO == U)|base.B2i32(T == U) != 0 {
		goto Q
	}
	V = w
R:
	aR = m.G1
	if aR == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a1 = m.G1
	if a1 == 1 {
		k = B
		l = C
		n = u
		o = D
		p = v
		q = 0
		goto a
	}
	d = W
	goto j
K:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	aE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = aD
	G = aE
	H = aF
	goto L
T:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(I))) = w
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = H
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	W = 0
	goto c
M:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	T = aM
	goto N
O:
	w = F<<12 | 256 | 26
	goto P
Q:
	m.StepsLeft = b - 1
	aP = Fn5616(m, G, w, H)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto T
	}
	V = aP
	goto R
S:
	W = V
	goto c
k:
	X = d + 12
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	Y = d + 4
	*(*int64)(unsafe.Add(a, uint32(Y))) = 0
	J = X
	f = Y
	goto l
m:
	K = 1
	m.StepsLeft = b - 1
	a4 = Fn5628(m, K, 104)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == K {
		k = J
		l = d
		n = u
		o = f
		p = v
		q = K
		goto a
	}
	e = a4
	goto n
o:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = L
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = L
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+86)))
	a9 = a8 & 65503
	*(*uint16)(unsafe.Add(a, uint32(e)+86)) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	bb = ba & 224
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(bb)
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	N = base.B2i32(Z&256 == L)
	j = Z
	goto p
q:
	if N != 0 {
		x = base.B2i32(c == 0)
		s = c & 3
		goto r
	}
	t = e
	A = c & 3
	goto A
s:
	if x != 0 {
		y = x
		goto b
	}
	O = s | j&2048
	if O != 0 {
		y = O
		goto b
	}
	P = O
	goto t
u:
	m.StepsLeft = b - 1
	Fn10574(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = P
		l = d
		n = s
		o = f
		p = j
		q = 2
		goto a
	}
	goto v
w:
	bh = m.G1
	if bh == 2 {
		goto U
	}
	z = c
V:
	bo = m.G1
	bp = m.G1
	if bp == 2 {
		goto W
	}
	aa = 0
X:
	if base.B2i32(bo == 0)|base.B2i32(aa == 0) != 0 {
		goto Y
	}
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		k = y
		l = d
		n = s
		o = f
		p = j
		q = 3
		goto a
	}
	ad = ac
	goto x
U:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	z = bn
	goto V
ab:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ab
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = z
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ab
	ac = 0
	goto d
W:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	aa = bv
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8330(m, z)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ab
	}
	goto Z
aa:
	ac = z
	goto d
y:
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = bK
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(t+28))) = c
	Q = 0
	if base.B2i32(A == Q)&base.B2i32(c != Q) != Q {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t+32))) = c
	m.StepsLeft = b
	return d
D:
	m.StepsLeft = b - 1
	Fn5620(m, d, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		k = t
		l = d
		n = A
		o = f
		p = j
		q = 4
		goto a
	}
	goto E
F:
	bP = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(bP+32))) = c
	goto G
H:
	m.StepsLeft = b - 1
	Fn5620(m, d, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		k = t
		l = d
		n = A
		o = f
		p = j
		q = 5
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return d
}
func Fn7169(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bG, bH, bI, bJ, bK, g, bL, bM, bN, bO, bP, bQ, d, Z, aF int32
	var aa, E, F, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aG, c, b0 int32
	var aH, b1, b2, ab, b3, aI, b4, aJ, q, G, b5, aK, ac, b6, aL, aM int32
	var H, r, i, b7, I, b8, b9, ca, cb, cc, J, cd, ce, cf, cg, ad int32
	var aN, aO, aP, ch, ci, cj, ck, cl, cm, cn, ae, co, cp, af, cq, K int32
	var L, ag, N, cr, aQ, cs, ct, O, cu, cv, aR, aS, cw, cx, aT, cy int32
	var aU, aV, cz, aW, aX, cA, cB, cC, cD, cE, cF, P, cG, cH, cI, aY int32
	var aZ, cJ, j, cK, a0, cL, Q, k, cM, cN, R, cO, cP, cQ, cR, cS int32
	var s, cT, cU, cV, cW, cX, ah, S, a1, ai, a2, cY, cZ, c0, c1, c2 int32
	var c3, c4, aj, c5, a3, ak, al, am, c6, a4, c7, c8, l, c9, a5, da int32
	var db, a6, an, dc, a7, dd, de, a8, a9, ba, df, dg, dh, di, dj, dk int32
	var t, dl, dm, dn, bb, do, ao, dp, bc, dq, dr, ap, n, bd, ds, be int32
	var dt, bf, bg, T, u, aq, bh, bi, du, ar, dv, dw, dx, dy, dz, as int32
	var dA, dB, dC, v, bj, bk, dD, dE, dF, dG, dH, dI, dJ, bl, dK, bm int32
	var dL, U, V, dM, bn, at, dN, dO, e, dP, au, bo, dQ, bp, bq, dR int32
	var dS, dT, dU, dV, dW, av, dX, dY, dZ, br, d0, aw, d1, bs, ax, d2 int32
	var W, d3, X, d4, d5, d6, d7, d8, w, d9, ea, eb, ec, ed, ay, Y int32
	var bt, az, bu, ee, ef, eg, eh, ei, ej, ek, aA, el, bv, aB, aC, aD int32
	var em, bw, en, eo, o, ep, bx, eq, er, by, aE, es, bz, et, eu, bA int32
	var bB, bC, ev, ew, ex, ey, ez, eA, x, eB, eC, eD, bD, eE, bE, bF int32
	var eF, y, z, A, B, C, D, eG, eH, eI, eJ, eK, eL, p, eM, eN int32
	var eO int32
	f = 0
	bG = m.G1
	if bG == 2 {
		goto l
	}
	d = l0
	Z = f
	aF = f
	aa = f
	E = f
	F = f
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	h = f
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	c = aF
q:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(h == aH) != 0 {
		goto r
	}
	ab = Z
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	H = d
	r = ab
	i = aa
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	j = F
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	Q = H
	k = E
y:
	cM = m.G1
	if cM == 0 {
		goto z
	}
A:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	ao = Q
C:
	dp = m.G1
	if dp == 0 {
		bF = ao
		goto D
	}
	bc = ao
E:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	n = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if n == 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	if bd&31 == 5 {
		bf = n
		goto G
	}
c:
	if bd&8192 != 0 {
		goto H
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n+20)))
	be = ds
I:
	dt = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = dt
G:
	bg = *(*int32)(unsafe.Add(a, uint32(ap+36)))
	T = bf
	u = bg
	aq = ap
	bh = base.B2i32(0 <= bg+1073741824)
J:
	if bh != 0 {
		goto K
	}
	bi = 1
L:
	if bi != 0 {
		goto M
	}
	ax = u
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	W = T
P:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bE = W
R:
	bF = bE
D:
	eF = m.G1
	if eF == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bL
	Z = bQ
	aF = bM
	aa = bN
	E = bO
	F = bP
	goto m
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = D
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = C
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 24
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto o
p:
	bZ = m.G0
	aG = bZ - 32
	m.G0 = aG
	c = aG
	goto q
r:
	m.StepsLeft = b - 1
	b1 = Fn7117(m, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		y = d
		z = Z
		A = aa
		B = E
		C = F
		D = 0
		goto a
	}
	ab = b1
	goto s
t:
	aI = ab + 4
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d == 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	q = d + 4
b:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G == 0 {
		goto T
	}
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if b5&8220 != 0 {
		goto U
	}
	aL = G
V:
	aM = aL
W:
	H = aM
	r = b4
	i = aI
	goto u
d:
	switch d {
	case 0:
		q = 28506500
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
	aJ = 28507996
aa:
	q = aJ
	goto b
Y:
	q = 28506496
	goto b
X:
	q = 28506492
	goto b
Z:
	aJ = 28506428
	goto aa
T:
	aM = 0
	goto W
U:
	aK = G
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aK+20)))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if b6&8220 != 0 {
		aK = ac
		goto ab
	}
	aL = ac
	goto V
v:
	I = 0
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	ad = H
	aN = I
	aO = I
	aP = I
ad:
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	ae = I
af:
	co = m.G1
	if co == 0 {
		goto ag
	}
	K = ad
	L = aN
	ag = aO
	N = aP
ah:
	cr = m.G1
	aQ = 0
	if base.B2i32(cr == aQ)|base.B2i32(ae == aQ) != 0 {
		goto ai
	}
	O = K
aj:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto ak
	}
	aR = base.B2i32(O == 2)
al:
	if aR != 0 {
		goto am
	}
	aS = 1
an:
	if aS != 0 {
		goto ao
	}
	aV = L
ap:
	cz = m.G1
	if cz == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aZ = 1
	cJ = m.G1
	if cJ == aZ {
		y = H
		z = r
		A = i
		B = E
		C = F
		D = aZ
		goto a
	}
	j = aY
	goto w
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = cd
	aN = cf
	aO = cg
	aP = ce
	goto ad
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aX
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aW
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = N
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aY = 0
	goto e
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ae = cn
	goto af
ag:
	cp = m.G0
	af = cp - 16
	m.G0 = af
	m.StepsLeft = b - 1
	cq = Fn7592(m, ad)
	a = m.M
	b = m.StepsLeft
	K = cq
	L = 2
	ag = af
	N = af + 15
	goto ah
ai:
	m.StepsLeft = b - 1
	cs = Fn10573(m, K, N, 4931)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aW = K
		aX = 0
		goto f
	}
	O = cs
	goto aj
ak:
	aR = N
	goto al
am:
	aS = cu
	goto an
ao:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ae == 1) != 0 {
		goto ar
	}
	aU = L
as:
	aV = aU
	goto ap
ar:
	m.StepsLeft = b - 1
	cx = Fn9527(m, O)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cy = m.G1
	if cy == aT {
		aW = O
		aX = aT
		goto f
	}
	aU = cx
	goto as
aq:
	m.G0 = ag + 16
	aY = aV
	goto e
x:
	a0 = r + 32
	cL = *(*int32)(unsafe.Add(a, uint32(a0)))
	Q = a0
	k = cL
	goto y
z:
	if k != 0 {
		bc = Q
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	goto A
B:
	R = 0
	cO = m.G1
	if cO == 2 {
		goto at
	}
	ah = 25331536
	S = c
	a1 = R
	ai = R
	a2 = R
au:
	cY = m.G1
	if cY == 2 {
		goto av
	}
	aj = R
aw:
	c5 = m.G1
	if c5 == 0 {
		goto ax
	}
	al = a1
	am = a2
ay:
	c6 = m.G1
	a4 = 0
	if base.B2i32(c6 == a4)|base.B2i32(aj == a4) != 0 {
		goto az
	}
	l = al
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	an = ai
aC:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aj == 1) != 0 {
		goto aD
	}
aE:
	de = m.G1
	if de == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		y = Q
		z = r
		A = i
		B = k
		C = j
		D = 2
		goto a
	}
	ao = bb
	goto C
at:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 20
	cS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ah = cT
	S = cX
	a1 = cU
	ai = cV
	a2 = cW
	goto au
h:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ba
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = am
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bb = 0
	goto g
av:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aj = c4
	goto aw
ax:
	a3 = m.G0
	ak = a3 - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = S
	al = a3
	am = ak
	goto ay
az:
	m.StepsLeft = b - 1
	c7 = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		a8 = al
		a9 = ai
		ba = 0
		goto h
	}
	l = c7
	goto aA
aB:
	a5 = l + 16
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if da&32 != 0 {
		goto aG
	}
	a6 = a5
aH:
	an = a6
	goto aC
aG:
	db = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = db
	goto aH
aD:
	m.StepsLeft = b - 1
	Fn9376(m, l, an, ah, S)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dd = m.G1
	if dd == a7 {
		a8 = l
		a9 = an
		ba = a7
		goto h
	}
	goto aE
aF:
	m.G0 = am + 16
	bb = l
	goto g
F:
	T = bc
	u = r
	aq = i
	bh = i
	goto J
H:
	be = n + 12
	goto I
K:
	bi = dq
	goto L
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 3) != 0 {
		goto aI
	}
	aw = u
aJ:
	d1 = m.G1
	if d1 != 0 {
		goto aK
	}
	bs = aw >> 1
aL:
	ax = bs
	goto N
aI:
	ar = 0
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	v = u
	bj = ar
	bk = ar
aN:
	dD = m.G1
	if dD == 2 {
		goto aO
	}
	bl = ar
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
	U = bj
	V = bk
aR:
	dM = m.G1
	bn = 0
	if base.B2i32(dM == bn)|base.B2i32(bl == bn) != 0 {
		goto aS
	}
	e = U
aT:
	dP = m.G1
	if dP == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		y = T
		z = u
		A = aq
		B = k
		C = j
		D = 3
		goto a
	}
	aw = br
	goto aJ
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(as)))
	dB = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(as)+8))
	v = dA
	bj = dB
	bk = dC
	goto aN
aV:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = 0
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(av))) = v
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	br = 0
	goto i
aO:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bl = dJ
	goto aP
aQ:
	bm = v >> 31
	dL = *(*int32)(unsafe.Add(a, _consts[11]))
	U = dL
	V = bm ^ v - bm
	goto aR
aS:
	at = 1
	m.StepsLeft = b - 1
	dN = Fn4188(m, U, at, at)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == at {
		goto aV
	}
	e = dN
	goto aT
aU:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au&16384 != 0 {
		goto aW
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = V
	bp = au
	bq = 1
aX:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bq
	if v < 0 {
		goto aY
	}
aZ:
	br = e
	goto i
aW:
	bo = au&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	bp = bo
	bq = V
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp & -8193
	goto aZ
aK:
	bs = aw
	goto aL
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	W = c + 16
	goto P
Q:
	X = 0
	d4 = m.G1
	if d4 == 2 {
		goto a0
	}
	ay = 25331646
	Y = W
	bt = X
	az = X
	bu = X
a1:
	ee = m.G1
	if ee == 2 {
		goto a2
	}
	aA = X
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	aC = bt
	aD = bu
a5:
	em = m.G1
	bw = 0
	if base.B2i32(em == bw)|base.B2i32(aA == bw) != 0 {
		goto a6
	}
	o = aC
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	aE = az
a9:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(aA == 1) != 0 {
		goto ba
	}
bb:
	eu = m.G1
	if eu == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		y = W
		z = ax
		A = aq
		B = k
		C = j
		D = 4
		goto a
	}
	bE = bD
	goto R
a0:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(w)))
	ea = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ay = d9
	Y = ed
	bt = ea
	az = eb
	bu = ec
	goto a1
k:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bC
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bA
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aD
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	bD = 0
	goto j
a2:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aA = ek
	goto a3
a4:
	bv = m.G0
	aB = bv - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = Y
	aC = bv
	aD = aB
	goto a5
a6:
	m.StepsLeft = b - 1
	en = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bA = aC
		bB = az
		bC = 0
		goto k
	}
	o = en
	goto a7
a8:
	bx = o + 16
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eq&32 != 0 {
		goto bd
	}
	by = bx
be:
	aE = by
	goto a9
bd:
	er = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = er
	goto be
ba:
	m.StepsLeft = b - 1
	Fn9376(m, o, aE, ay, Y)
	a = m.M
	b = m.StepsLeft
	bz = 1
	et = m.G1
	if et == bz {
		bA = o
		bB = aE
		bC = bz
		goto k
	}
	goto bb
bc:
	m.G0 = aD + 16
	bD = o
	goto j
S:
	m.G0 = c + 32
	m.StepsLeft = b
	return bF
}
func Fn7272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aL, aM, aN, aO, aP, h, aQ, aR, aS, aT, aU, aV, e, g, am int32
	var an, R, A, aW, aX, aY, aZ, a0, a1, a2, i, a3, B, C, a4, ao int32
	var a5, j, S, a6, T, ap, a7, aq, l, D, n, c, d, f, a8, E int32
	var F, a9, ar, U, V, ba, as, bb, bc, at, W, o, bd, au, av, G int32
	var be, H, bf, I, bg, bh, aw, bi, X, bj, ax, bk, ay, az, aA, J int32
	var p, q, bl, bm, bn, Y, bo, r, K, L, N, O, P, bp, bq, br int32
	var bs, bt, bu, Z, bv, bw, bx, Q, aa, ab, by, bz, bA, bB, bC, bD int32
	var bE, ac, bF, aB, bG, bH, ad, bI, aC, bJ, bK, aD, aE, bL, bM, bN int32
	var bO, bP, bQ, ae, bR, bS, bT, bU, bV, af, ag, ah, ai, aj, ak, bW int32
	var aF, bX, bY, bZ, b0, b1, b2, b3, aG, b4, b5, b6, b7, b8, b9, ca int32
	var aH, cb, cc, al, cd, aI, aJ, ce, cf, cg, ch, ci, cj, ck, aK, cl int32
	var cm, cn, co, cp, cq, cr, s, t, u, v, w, x, y, cs, ct, cu int32
	var cv, cw, cx, k, cy, cz, cA int32
	z = 0
	aL = m.G1
	if aL == 2 {
		goto g
	}
	e = l0
	g = l1
	am = l2
	an = z
	R = z
	A = z
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	i = z
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	B = am
	C = an
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	l = e
	D = g
	n = B
	c = C
	d = R
	f = A
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	E = l
	F = D
p:
	a9 = m.G1
	if a9 == 0 {
		goto q
	}
	V = E
r:
	ba = m.G1
	as = 0
	if base.B2i32(ba == as)|base.B2i32(i == as) != 0 {
		goto s
	}
	at = F
t:
	W = V
	o = at
b:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	av = W
	G = o
v:
	be = m.G1
	if be != 0 {
		goto w
	}
	H = base.B2i32(c&1 == 0)
x:
	bf = m.G1
	if bf == 0 {
		goto y
	}
	I = H
z:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	X = I
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	ax = X
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	az = ax
	aA = n
F:
	J = az
	p = G
	q = aA
c:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	Y = J
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	r = Y
	K = p
	L = q
	N = c
	O = d
	P = f
d:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	af = r
	ag = K
	ah = L
	ai = N
	aj = O
	ak = P
e:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	cr = m.G1
	if cr == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 24
	aP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aQ
	g = aV
	am = aR
	an = aS
	R = aT
	A = aU
	goto h
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = y
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	m.StepsLeft = b
	return 0
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	i = a2
	goto j
k:
	B = 1
	C = base.B2i32(e <= 0)
	goto l
m:
	if C != 0 {
		r = e
		K = g
		L = B
		N = C
		O = R
		P = A
		goto d
	}
	ao = 2
	if e != 1 {
		goto P
	}
	j = B
	S = ao
Q:
	if uint32(e) <= uint32(j) {
		T = ao
		ap = j
		goto R
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j<<2+g)))
	T = a6
	ap = j + 1
R:
	if ap != e {
		r = e
		K = g
		L = j
		N = S
		O = T
		P = A
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = 2
	l = e - aq
	D = -1
	n = aq
	c = S
	d = T
	f = a7
	goto n
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	j = 2
	S = a5
	goto Q
o:
	switch l {
	case 0:
		av = l
		G = D
		goto v
	case 1:
	default:
		J = l
		p = D
		q = n
		goto c
	}
	E = base.B2i32(d == 2)
	F = -1
	goto p
q:
	if E != 0 {
		W = E
		o = F
		goto b
	}
	ar = 0
	U = base.B2i32(d&1 == ar)
	if U != ar {
		V = U
		goto r
	}
	W = U
	o = d >> 1
	goto b
s:
	m.StepsLeft = b - 1
	bb = Fn7421(m, d)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		s = V
		t = F
		u = n
		v = c
		w = d
		x = f
		y = 0
		goto a
	}
	at = bb
	goto t
u:
	au = base.B2i32(c != 2)
	if c != 2 {
		J = au
		p = o
		q = c
		goto c
	}
	af = au
	ag = o
	ah = c
	ai = c
	aj = d
	ak = f
	goto e
w:
	H = av
	goto x
y:
	if H != 0 {
		ax = H
		goto D
	}
	I = c >> 1
	goto z
A:
	m.StepsLeft = b - 1
	bh = Fn7273(m, f, 2, I)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bi = m.G1
	if bi == aw {
		s = I
		t = G
		u = n
		v = c
		w = d
		x = f
		y = aw
		goto a
	}
	X = bh
	goto B
C:
	m.StepsLeft = b
	return X
E:
	ay = base.B2i32(c == 2)
	if c == 2 {
		af = ay
		ag = G
		ah = c
		ai = c
		aj = d
		ak = f
		goto e
	}
	az = ay
	aA = c
	goto F
G:
	m.StepsLeft = b - 1
	bm = Fn7273(m, f, q, p)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = J
		t = p
		u = q
		v = c
		w = d
		x = f
		y = 2
		goto a
	}
	Y = bm
	goto H
I:
	m.StepsLeft = b
	return Y
J:
	bq = m.G1
	if bq == 2 {
		goto S
	}
	Q = r
	aa = 1
	ab = 3
T:
	by = m.G1
	if by == 2 {
		goto U
	}
	ac = 0
V:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(ac == aB) != 0 {
		goto W
	}
	ad = Q
X:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(ac == 1) != 0 {
		goto Y
	}
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
ab:
	bU = m.G1
	if bU == 1 {
		s = r
		t = K
		u = L
		v = N
		w = O
		x = P
		y = 3
		goto a
	}
	goto K
S:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(Z)))
	bw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	Q = bv
	aa = bw
	ab = bx
	goto T
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aE
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 12
	goto ab
U:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ac = bE
	goto V
W:
	m.StepsLeft = b - 1
	bG = Fn10814(m, Q, aa, ab)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		aD = Q
		aE = 0
		goto f
	}
	ad = bG
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5224(m, ad)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bJ = m.G1
	if bJ == aC {
		aD = ad
		aE = aC
		goto f
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aF = 0
	bX = m.G1
	if bX == 2 {
		goto ac
	}
	aG = aF
ad:
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	aH = aF
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
	al = aG
ah:
	cd = m.G1
	aI = 0
	if base.B2i32(cd == aI)|base.B2i32(aH == aI) != 0 {
		goto ai
	}
aj:
	cf = m.G1
	if cf == 0 {
		goto ak
	}
al:
	cq = m.G1
	if cq == 1 {
		s = af
		t = ag
		u = ah
		v = ai
		w = aj
		x = ak
		y = 4
		goto a
	}
	goto N
ac:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aG = b3
	goto ad
am:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aJ
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aK
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = al
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aK
	goto al
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aH = ca
	goto af
ag:
	cc = *(*int32)(unsafe.Add(a, _consts[31]))
	al = cc
	goto ah
ai:
	aJ = 0
	m.StepsLeft = b - 1
	Fn5050(m, al, 25292950, aJ)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, c, l int32
	var n, o, w, p, L, al, am, an, ao, ap, aq, ar, q, as, at, N int32
	var e, au, O, av, aw, ax, ay, az, r, aA, aB, aC, aD, s, x, y int32
	var z, aE, aF, aG, aH, aI, aJ, aK, aL, P, Q, aM, aN, R, aO, aP int32
	var aQ, aR, aS, aT, aU, t, aV, aW, aX, S, aY, d, aZ, a0, A, h int32
	var T, i, j, U, V, k, a1, B, C, u, a2, W, a3, a4, v, a5 int32
	var X, a6, a7, Y, a8, a9, D, E, ba, bb, bc, F, G, H, I, J int32
	var bd, be, bf, bg, bh, bi, g, bj, bk, bl int32
	K = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	c = l0
	l = l1
	n = l2
	o = l3
	w = l4
	p = l5
	L = K
h:
	al = m.G1
	if al == 2 {
		goto i
	}
	q = K
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	e = L
l:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(q == O) != 0 {
		goto m
	}
	d = o
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	B = c
	C = l
	u = n
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	v = B
r:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if a7 == 0 {
		goto u
	}
	Y = v
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	D = Y
	E = C
x:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ae
	l = ak
	n = af
	o = ag
	w = ah
	p = ai
	L = aj
	goto h
c:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = J
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 28
	m.StepsLeft = b
	return 0
i:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto j
k:
	at = m.G0
	N = at - 32
	m.G0 = N
	e = N
	goto l
m:
	av = m.G1
	if av == 2 {
		goto B
	}
	s = c
	x = l
	y = n
	z = o
C:
	aE = m.G1
	aF = m.G1
	if aF == 2 {
		goto D
	}
	P = 0
E:
	if base.B2i32(aE == 0)|base.B2i32(P == 0) != 0 {
		goto F
	}
	R = s
G:
	aO = m.G1
	if aO == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = m.G1
	if aY == 1 {
		F = c
		G = l
		H = n
		I = o
		J = 0
		goto c
	}
	d = S
	goto n
B:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = aA
	x = aB
	y = aC
	z = aD
	goto C
I:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 0
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = z
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	S = 0
	goto d
D:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = aL
	goto E
F:
	Q = 1
	m.StepsLeft = b - 1
	aM = Fn10881(m, s, x, y, z, Q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == Q {
		goto I
	}
	R = aM
	goto G
H:
	S = R
	goto d
o:
	a0 = base.B2i32(c == 0)
	if c == 0 {
		h = a0
		goto e
	}
	A = c & 3
	if A != 0 {
		h = A
		goto e
	}
	i = A
	j = c + 4
a:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	k = d + 4
b:
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	B = base.B2i32(U == a1)
	C = i
	u = U
	goto p
e:
	switch c {
	case 0:
		i = h
		j = 28506500
		goto a
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	T = 28507996
M:
	i = h
	j = T
	goto a
K:
	i = h
	j = 28506496
	goto a
J:
	i = h
	j = 28506492
	goto a
L:
	T = 28506428
	goto M
f:
	switch d {
	case 0:
		k = 28506500
		goto b
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if d&1 != 0 {
		goto P
	}
	V = 28507996
Q:
	k = V
	goto b
O:
	k = 28506496
	goto b
N:
	k = 28506492
	goto b
P:
	V = 28506428
	goto Q
q:
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = u
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
		a4 = *(*int32)(unsafe.Add(a, _consts[27]))
		v = a4
		goto r
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w+128))))
	a3 = base.B2i32(W == 0)
	if W == 0 {
		Y = a3
		goto v
	}
	m.G0 = e + 32
	m.StepsLeft = b
	return d
s:
	m.StepsLeft = b - 1
	Fn5050(m, v, 25279817, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	a6 = m.G1
	if a6 == X {
		F = v
		G = C
		H = u
		I = d
		J = X
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	a9 = *(*int32)(unsafe.Add(a, _consts[27]))
	D = a9
	E = e + 16
	goto x
y:
	m.StepsLeft = b - 1
	Fn5050(m, D, 25201791, E)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = D
		G = E
		H = u
		I = d
		J = 2
		goto c
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a4, b8, b9, ca, cb, cc, A, cd, ce, cf, cg, f, i, ah, a5, ch int32
	var ci, cj, ck, cl, cm, cn, g, co, cp, a6, cq, B, t, cr, a7, a8 int32
	var cs, ct, cu, C, cv, a9, ai, cw, cx, cy, cz, cA, aj, cB, cC, cD int32
	var h, ba, bb, cE, cF, cG, cH, cI, cJ, cK, D, cL, cM, bc, u, ak int32
	var cN, E, bd, be, cO, cP, bf, al, F, cQ, bg, cR, cS, bh, am, cT int32
	var cU, G, cV, bi, cW, cX, bj, bk, cY, cZ, an, c0, c1, c2, ao, ap int32
	var aq, c3, c4, c5, c6, c7, c8, ar, c9, da, db, dc, d, dd, H, de int32
	var df, dg, dh, di, I, dj, dk, dl, dm, j, bl, bm, bn, dn, do, dp int32
	var dq, dr, ds, dt, v, du, bo, dv, dw, J, q, w, dx, bp, bq, dy int32
	var dz, e, dA, dB, br, dC, K, dD, dE, dF, dG, dH, as, dI, dJ, bs int32
	var dK, bt, L, at, dL, dM, dN, N, O, P, Q, R, dO, dP, dQ, dR int32
	var dS, dT, S, dU, dV, dW, bu, bv, dX, c, dY, dZ, d0, d1, d2, d3 int32
	var bw, d4, d5, T, au, d6, d7, d8, d9, ea, eb, ec, ed, bx, by, ee int32
	var ef, bz, eg, eh, ei, ej, ek, el, em, bA, en, eo, ep, bB, eq, bC int32
	var er, bD, es, bE, et, eu, U, ev, bF, ew, ex, ey, ez, eA, av, eB int32
	var eC, eD, r, bG, aw, eE, eF, eG, eH, eI, eJ, eK, V, eL, eM, x int32
	var eN, bH, eO, bI, eP, eQ, ax, eR, s, eS, W, eT, eU, bJ, eV, p int32
	var eW, ay, eX, eY, eZ, e0, az, aA, aB, aC, e1, e2, e3, e4, e5, e6 int32
	var aD, e7, e8, e9, aE, fa, aF, fb, aG, fc, fd, fe, ff, fg, X, fh int32
	var fi, fj, fk, y, aH, bK, bL, fl, fm, fn, fo, fp, fq, fr, aI, fs int32
	var ft, aJ, fu, fv, z, Y, Z, fw, bM, fx, bN, fy, fz, aK, fA, aL int32
	var fB, bO, aa, aM, fC, aN, fD, fE, bP, fF, bQ, bR, bS, bT, fG, fH int32
	var fI, fJ, fK, fL, ab, fM, fN, fO, bU, fP, bV, fQ, fR, bW, aO, bX int32
	var fS, fT, ac, fU, ad, fV, fW, fX, fY, fZ, f0, aP, f1, f2, f3, aQ int32
	var aR, aS, f4, f5, f6, f7, f8, f9, ga, gb, bY, aT, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, aU, gl, gm, gn, gp, bZ, gq, b0, aV, aW, gr int32
	var gs, ae, gt, gu, gv, aX, b1, b2, gw, b3, gx, gy, gz, gA, gB, aY int32
	var gC, gD, gE, af, aZ, a0, gF, gG, gH, gI, gJ, gK, gL, a1, gM, b4 int32
	var gN, gO, a2, gP, b5, gQ, gR, b6, b7, gS, gT, gU, gV, gW, gX, a3 int32
	var gY, gZ, g0, g1, g2, k, l, n, o, g3, g4, g5, g6, g7, g8, ag int32
	var g9, ha, hb int32
	_ = gc
	a4 = 0
	b8 = m.G1
	if b8 == 2 {
		goto p
	}
	f = l0
	i = l1
	ah = l2
	a5 = a4
q:
	ch = m.G1
	if ch == 2 {
		goto r
	}
	g = a4
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	B = ah
	t = a5
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	a8 = B
w:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	C = a8
y:
	cv = m.G1
	a9 = 0
	if base.B2i32(cv == a9)|base.B2i32(g == a9) != 0 {
		goto z
	}
A:
	d = C
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	c = f
D:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	bC = i
F:
	er = m.G1
	if er == 0 {
		goto G
	}
	U = bC
H:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aF = U
J:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	bV = aF
L:
	fQ = m.G1
	if fQ == 0 {
		goto M
	}
	ac = bV
N:
	fU = m.G1
	if fU == 0 {
		goto O
	}
	ad = ac
P:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	bZ = ad
S:
	gq = m.G1
	if gq == 0 {
		goto T
	}
	b0 = c
	aV = bZ
	aW = d
U:
	gr = m.G1
	if gr == 0 {
		goto V
	}
	ae = b0
W:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	gv = m.G1
	if gv == 0 {
		goto Z
	}
	aX = ae
	b1 = aV
	b2 = aW
aa:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
ac:
	g2 = m.G1
	if g2 == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(A)))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	f = cd
	i = cg
	ah = ce
	a5 = cf
	goto q
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = o
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = k
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = t
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 16
	m.StepsLeft = b
	return 0
r:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	g = cn
	goto s
t:
	cp = m.G0
	a6 = cp - 16
	m.G0 = a6
	cq = *(*int32)(unsafe.Add(a, _consts[69]))
	B = base.B2i32(cq != ah)
	t = a6
	goto u
v:
	if B != 0 {
		b0 = f
		aV = i
		aW = B
		goto U
	}
	a7 = base.B2i32(2 <= uint32(f))
	if 2 <= uint32(f) {
		aX = f
		b1 = i
		b2 = a7
		goto aa
	}
	a8 = a7
	goto w
x:
	if f != 0 {
		cu = *(*int32)(unsafe.Add(a, uint32(i)))
		C = cu
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	d = ct
	goto B
z:
	ai = 0
	cw = m.G1
	if cw == 2 {
		goto ae
	}
	h = C
	ba = ai
	bb = ai
af:
	cE = m.G1
	if cE == 2 {
		goto ag
	}
	D = ai
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	u = ba
	ak = bb
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	al = h
	F = ak
al:
	cQ = m.G1
	bg = 0
	if base.B2i32(cQ == bg)|base.B2i32(D == bg) != 0 {
		goto am
	}
an:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
	bh = al
	am = F
ap:
	cT = m.G1
	if cT == 0 {
		goto aq
	}
	G = bh
ar:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(D == 1) != 0 {
		goto as
	}
at:
	cX = m.G1
	if cX == 0 {
		goto au
	}
	bj = G
	bk = am
av:
	cY = m.G1
	if cY == 0 {
		goto aw
	}
	an = bj
ax:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(D == 2) != 0 {
		goto ay
	}
az:
	c2 = m.G1
	if c2 == 0 {
		goto aA
	}
i:
	dc = m.G1
	if dc == 1 {
		k = f
		l = i
		n = C
		o = 0
		goto a
	}
	goto A
ae:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	h = cB
	ba = cD
	bb = cC
	goto af
d:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aq
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = u
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	goto i
ag:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	D = cK
	goto ah
ai:
	cM = m.G0
	bc = cM - 16
	m.G0 = bc
	u = bc
	ak = base.B2i32(h == 0)
	goto aj
ak:
	if ak != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if E&31 != 2 {
		goto e
	}
	bd = 8194
	if E&bd == bd {
		bh = h
		am = E
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, _consts[69]))
	cO = base.B2i32(be == h)
	if be == h {
		bj = cO
		bk = E
		goto av
	}
	m.G0 = u + 16
	goto i
e:
	cP = *(*int32)(unsafe.Add(a, _consts[31]))
	m.StepsLeft = b - 1
	bf = Fn7593(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	al = bf
	F = cP
	goto al
am:
	m.StepsLeft = b - 1
	Fn5050(m, F, 25366954, u)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ao = al
		ap = F
		aq = 0
		goto d
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cU = *(*int32)(unsafe.Add(a, _consts[31]))
	G = cU
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5050(m, G, 25192523, 0)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cW = m.G1
	if cW == bi {
		ao = G
		ap = am
		aq = bi
		goto d
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cZ = *(*int32)(unsafe.Add(a, _consts[31]))
	an = cZ
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5050(m, an, 25192866, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ao = an
		ap = bk
		aq = 2
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	H = 0
	de = m.G1
	if de == 2 {
		goto aB
	}
	j = d
	bl = H
	bm = H
	bn = H
aC:
	dn = m.G1
	if dn == 2 {
		goto aD
	}
	v = H
aE:
	du = m.G1
	if du == 0 {
		goto aF
	}
	J = bl
	q = bm
	w = bn
aG:
	dx = m.G1
	bp = 0
	if base.B2i32(dx == bp)|base.B2i32(v == bp) != 0 {
		goto aH
	}
	e = J
aI:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(v == 1) != 0 {
		goto aJ
	}
	K = w
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
aM:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(v == 2) != 0 {
		goto aN
	}
aO:
	dG = m.G1
	if dG == 0 {
		goto aP
	}
	as = q
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
	at = j
aS:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(v == 3) != 0 {
		goto aT
	}
b:
	dN = m.G1
	if dN == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bv = 1
	dX = m.G1
	if dX == bv {
		k = f
		l = i
		n = d
		o = bv
		goto a
	}
	c = bu
	goto D
aB:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 16
	di = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	dk = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j = dj
	bl = dm
	bm = dk
	bn = dl
	goto aC
c:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = R
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(S))) = N
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	bu = 0
	goto j
aD:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	v = dt
	goto aE
aF:
	bo = j + 94
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	dw = *(*int32)(unsafe.Add(a, _consts[69]))
	J = dw
	q = bo
	w = int32(uint32(dv&32) >> 5)
	goto aG
aH:
	bq = 0
	m.StepsLeft = b - 1
	dy = Fn4382(m, 2, J, bq, w)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		N = j
		O = J
		P = q
		Q = w
		R = bq
		goto c
	}
	e = dy
	goto aI
aJ:
	m.StepsLeft = b - 1
	dB = Fn9997(m, 0)
	a = m.M
	b = m.StepsLeft
	br = 1
	dC = m.G1
	if dC == br {
		N = j
		O = e
		P = q
		Q = w
		R = br
		goto c
	}
	K = dB
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+32))) = K
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4381(m, e)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		N = j
		O = e
		P = q
		Q = K
		R = 2
		goto c
	}
	goto aO
aP:
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	as = base.B2i32(dH&32 == 0)
	goto aQ
aR:
	if as != 0 {
		goto b
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ&65536 != 0 {
		goto aV
	}
	bs = 96
aW:
	dK = *(*int32)(unsafe.Add(a, uint32(j)))
	if dK&65536 != 0 {
		goto aX
	}
	bt = 96
aY:
	L = *(*int32)(unsafe.Add(a, uint32(bt+j)))
	*(*int32)(unsafe.Add(a, uint32(e+bs))) = L
	if L == 0 {
		goto b
	}
	if L&3 != 0 {
		goto b
	}
	at = L
	goto aS
aV:
	bs = 104
	goto aW
aX:
	bt = 104
	goto aY
aT:
	m.StepsLeft = b - 1
	Fn5620(m, e, at)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		N = at
		O = e
		P = as
		Q = K
		R = 3
		goto c
	}
	goto b
aU:
	bu = e
	goto j
E:
	dZ = m.G1
	if dZ == 2 {
		goto aZ
	}
	T = c
	au = d
a0:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a1
	}
	bx = 0
a2:
	if base.B2i32(d6 == 0)|base.B2i32(bx == 0) != 0 {
		goto a3
	}
	bz = T
a4:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eq = m.G1
	if eq == 1 {
		k = c
		l = i
		n = d
		o = 2
		goto a
	}
	bC = bB
	goto F
aZ:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 8
	d3 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(bw)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	T = d4
	au = d5
	goto a0
a6:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = by
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = T
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = au
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 8
	bB = 0
	goto k
a1:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bx = ed
	goto a2
a3:
	by = 0
	m.StepsLeft = b - 1
	ee = Fn4380(m, T, au, by)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto a6
	}
	bz = ee
	goto a4
a5:
	bB = bz
	goto k
G:
	bD = 90
	es = int32(*(*uint8)(unsafe.Add(a, uint32(d+bD))))
	*(*uint8)(unsafe.Add(a, uint32(c+bD))) = uint8(es)
	bE = 68
	et = *(*int32)(unsafe.Add(a, uint32(d+bE)))
	*(*int32)(unsafe.Add(a, uint32(c+bE))) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d+4)))
	U = eu
	goto H
I:
	bF = 0
	ew = m.G1
	if ew == 2 {
		goto a7
	}
	r = c
	bG = U
	aw = bF
a8:
	eE = m.G1
	if eE == 2 {
		goto a9
	}
	V = bF
ba:
	eL = m.G1
	if eL == 0 {
		goto bb
	}
	x = bG
bc:
	eN = m.G1
	if x != 0 {
		goto bd
	}
	bH = 1
be:
	if bH != 0 {
		goto bf
	}
	s = r
bg:
	eS = m.G1
	if eS != 0 {
		goto bh
	}
	W = s + 4
bi:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(V == 1) != 0 {
		goto bj
	}
	p = x
bk:
	eW = m.G1
	if eW == 0 {
		goto bl
	}
	ay = W
bm:
	eX = m.G1
	if eX == 0 {
		goto bn
	}
bo:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(V == 2) != 0 {
		goto bp
	}
f:
	e0 = m.G1
	if e0 == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fa = m.G1
	if fa == 1 {
		k = c
		l = U
		n = d
		o = 3
		goto a
	}
	aF = aE
	goto J
a7:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 12
	eA = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	eC = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	r = eB
	bG = eD
	aw = eC
	goto a8
h:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aC
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aB
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	aE = 0
	goto g
a9:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	V = eK
	goto ba
bb:
	eM = *(*int32)(unsafe.Add(a, uint32(r)))
	x = base.B2i32(eM&31 != 2)
	goto bc
bd:
	bH = eN
	goto be
bf:
	eO = m.G1
	bI = 0
	if base.B2i32(eO == bI)|base.B2i32(V == bI) != 0 {
		goto br
	}
	ax = r
bs:
	eR = m.G1
	if eR == 0 {
		goto bt
	}
	s = ax
	goto bg
br:
	m.StepsLeft = b - 1
	eP = Fn4400(m, r)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		az = r
		aA = x
		aB = aw
		aC = 0
		goto h
	}
	ax = eP
	goto bs
bt:
	aE = ax
	goto g
bh:
	W = aw
	goto bi
bj:
	m.StepsLeft = b - 1
	eU = Fn4402(m, s)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eV = m.G1
	if eV == bJ {
		az = s
		aA = x
		aB = W
		aC = bJ
		goto h
	}
	p = eU
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(W))) = p
	ay = base.B2i32(p == 0)
	goto bm
bn:
	if ay != 0 {
		goto f
	}
	if p&3 != 0 {
		goto f
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5620(m, s, p)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		az = s
		aA = p
		aB = ay
		aC = 2
		goto h
	}
	goto f
bq:
	aE = p
	goto g
K:
	aG = 0
	fc = m.G1
	if fc == 2 {
		goto bu
	}
	y = d
	aH = c
	bK = aG
	bL = aG
bv:
	fl = m.G1
	if fl == 2 {
		goto bw
	}
	aI = aG
bx:
	fs = m.G1
	if fs == 0 {
		goto by
	}
	z = aH
	Y = bK
	Z = bL
bz:
	fw = m.G1
	if z != 0 {
		goto bA
	}
	bM = 1
bB:
	if bM != 0 {
		goto bC
	}
	aL = z
bD:
	fB = m.G1
	if fB == 0 {
		goto bE
	}
	aa = y
	aM = Y
bF:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aI == 1) != 0 {
		goto bG
	}
	bP = aa
bH:
	fF = m.G1
	if fF == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fP = m.G1
	if fP == 1 {
		k = c
		l = aF
		n = d
		o = 4
		goto a
	}
	bV = bU
	goto L
bu:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 16
	fg = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(X)))
	fi = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(X)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	y = fh
	aH = fk
	bK = fi
	bL = fj
	goto bv
m:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bT
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 16
	bU = 0
	goto l
bw:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aI = fr
	goto bx
by:
	ft = m.G0
	aJ = ft - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aH
	fu = *(*int32)(unsafe.Add(a, _consts[0]))
	fv = *(*int32)(unsafe.Add(a, _consts[70]))
	z = fv
	Y = fu
	Z = aJ
	goto bz
bA:
	bM = fw
	goto bB
bC:
	fx = m.G1
	bN = 0
	if base.B2i32(fx == bN)|base.B2i32(aI == bN) != 0 {
		goto bJ
	}
	aK = z
bK:
	fA = m.G1
	if fA == 0 {
		goto bL
	}
bM:
	aL = aK
	goto bD
bJ:
	m.StepsLeft = b - 1
	fy = Fn9960(m, 25287365, 9)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		bQ = y
		bR = z
		bS = Y
		bT = 0
		goto m
	}
	aK = fy
	goto bK
bL:
	*(*int32)(unsafe.Add(a, _consts[70])) = aK
	goto bM
bE:
	if y != 0 {
		goto bN
	}
	bO = Y
bO:
	aa = bO
	aM = Z + 12
	goto bF
bN:
	bO = y
	goto bO
bG:
	aN = 1
	m.StepsLeft = b - 1
	fD = Fn10932(m, aa, aL, aN, aM)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == aN {
		bQ = aa
		bR = aL
		bS = aM
		bT = aN
		goto m
	}
	bP = fD
	goto bH
bI:
	m.G0 = Z + 16
	bU = bP
	goto l
M:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	fR = m.G0
	bW = 16
	aO = fR - bW
	m.G0 = aO
	m.StepsLeft = b - 1
	bX = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bX
	fS = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	m.StepsLeft = b - 1
	fT = Fn10795(m, fS)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + bW
	ac = base.B2i32(base.B2i32(fT != 0) == 0)
	goto N
O:
	if ac != 0 {
		bZ = ac
		goto S
	}
	ad = t + 12
	goto P
Q:
	fW = m.G1
	if fW == 2 {
		goto bP
	}
	aQ = 1
	aR = ad
	aS = c
bQ:
	f4 = m.G1
	f5 = m.G1
	if f5 == 2 {
		goto bR
	}
	bY = 0
bS:
	if base.B2i32(f4 == 0)|base.B2i32(bY == 0) != 0 {
		goto bT
	}
bU:
	ge = m.G1
	if ge == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gp = m.G1
	if gp == 1 {
		k = c
		l = ad
		n = d
		o = 5
		goto a
	}
	goto R
bP:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 12
	f0 = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aQ = f1
	aR = f2
	aS = f3
	goto bQ
bV:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aT
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aS
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 12
	goto n
bR:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bY = gb
	goto bS
bT:
	aT = 0
	m.StepsLeft = b - 1
	gc = Fn11072(m, aS, aT, aQ, aR, aT)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bV
	}
	goto bU
T:
	m.G0 = t + 16
	m.StepsLeft = b
	return c
V:
	gs = *(*int32)(unsafe.Add(a, _consts[31]))
	ae = gs
	goto W
X:
	m.StepsLeft = b - 1
	Fn5050(m, ae, 25192562, 0)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = ae
		l = aV
		n = aW
		o = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	b3 = 0
	gx = m.G1
	if gx == 2 {
		goto bW
	}
	af = aX
	aZ = b3
	a0 = 1
bX:
	gF = m.G1
	if gF == 2 {
		goto bY
	}
	a1 = b3
bZ:
	gM = m.G1
	b4 = 0
	if base.B2i32(gM == b4)|base.B2i32(a1 == b4) != 0 {
		goto b0
	}
	a2 = af
b1:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(a1 == 1) != 0 {
		goto b2
	}
b3:
	gR = m.G1
	if gR == 0 {
		goto b4
	}
b5:
	g1 = m.G1
	if g1 == 1 {
		k = aX
		l = b1
		n = b2
		o = 7
		goto a
	}
	goto ac
bW:
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA - 12
	gB = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = *(*int32)(unsafe.Add(a, uint32(aY)))
	gD = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	af = gC
	aZ = gD
	a0 = gE
	goto bX
o:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = b7
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = b6
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 12
	goto b5
bY:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	a1 = gL
	goto bZ
b0:
	m.StepsLeft = b - 1
	gN = Fn10814(m, af, aZ, a0)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		b6 = af
		b7 = 0
		goto o
	}
	a2 = gN
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn5224(m, a2)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	gQ = m.G1
	if gQ == b5 {
		b6 = a2
		b7 = b5
		goto o
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7811(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, ai, c, e int32
	var w, x, y, z, A, aj, ak, al, am, an, ao, ap, r, aq, ar, B int32
	var as, C, i, D, E, F, G, at, s, au, H, I, t, J, h, u int32
	var av, v, aw, K, L, j, N, O, ax, ay, P, k, l, az, n, aA int32
	var Q, aB, aC, o, aD, aE, p, q, aF, R, aG, aH, S, aI, aJ, aK int32
	var T, U, V, W, aL, aM, aN, aO, aP, aQ, f, aR, aS, aT int32
	g = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	e = l1
	w = g
	x = g
	y = g
	z = g
	A = g
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	r = g
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	t = w
	J = x
	h = y
	u = z
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	K = t
	L = J
k:
	j = K
	N = L
	O = A
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = m.G1
	if ax == 0 {
		goto m
	}
	k = N
	l = O
n:
	az = m.G1
	if az == 0 {
		goto o
	}
	n = j
p:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(r == Q) != 0 {
		goto q
	}
r:
	aC = m.G1
	if aC == 0 {
		goto b
	}
	o = n
s:
	aD = m.G1
	if aD == 0 {
		goto t
	}
	p = k
	q = l
u:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
b:
	aI = m.G1
	if aI == 0 {
		goto y
	}
a:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 28
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c = ac
	e = ad
	w = ae
	x = af
	y = ag
	z = ai
	A = ah
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = W
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 28
	m.StepsLeft = b
	return
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto g
h:
	ar = *(*int32)(unsafe.Add(a, uint32(e+48)))
	B = c + 224
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ar&134219720 | as&-134219721
	C = *(*int32)(unsafe.Add(a, uint32(e+32)))
	*(*int32)(unsafe.Add(a, uint32(c+216))) = C
	i = *(*int32)(unsafe.Add(a, uint32(c+128)))
	D = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if D == 0 {
		goto B
	}
	F = D
C:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = F
D:
	if C <= 0 {
		goto E
	}
	G = i + 16
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	s = at
F:
	*(*int32)(unsafe.Add(a, uint32(i+24))) = s
	au = *(*int32)(unsafe.Add(a, uint32(e+40)))
	*(*int32)(unsafe.Add(a, uint32(i+28))) = au
	H = c + 168
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	t = base.B2i32(I == 0)
	J = s
	h = I
	u = H
	goto i
B:
	E = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if E == 0 {
		goto D
	}
	F = E
	goto C
E:
	s = 0
	goto F
j:
	if t != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+24)))
	aw = base.B2i32(v == 0)
	if v == 0 {
		goto a
	}
	K = v
	L = aw
	goto k
m:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	P = int32(uint32(ay)>>8)&127 - 14
	k = P
	l = base.B2i32(uint32(P) < 3)
	goto n
o:
	if l != 0 {
		o = j
		goto s
	}
	n = j + 4
	goto p
q:
	m.StepsLeft = b - 1
	Fn7788(m, c, n, 25275306)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		T = n
		U = k
		V = l
		W = 0
		goto c
	}
	goto r
t:
	aE = *(*int32)(unsafe.Add(a, uint32(k<<2)+uint32(_consts[71])))
	p = aE
	q = o + 4
	goto u
v:
	m.StepsLeft = b - 1
	Fn7788(m, c, q, p)
	a = m.M
	b = m.StepsLeft
	R = 1
	aG = m.G1
	if aG == R {
		T = o
		U = p
		V = q
		W = R
		goto c
	}
	goto w
x:
	S = *(*int32)(unsafe.Add(a, uint32(o+24)))
	if S != 0 {
		j = S
		N = p
		O = q
		goto l
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(h+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+28))) = h
	goto a
z:
	aK = *(*int32)(unsafe.Add(a, uint32(e+44)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	goto A
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, T, U, V, W, X, h, Y, Z, aa, ab, ac, f, e, g, j int32
	var v, ad, ae, af, ag, ah, ai, aj, r, ak, w, x, al, y, z, d int32
	var A, am, k, an, B, s, ao, ap, aq, C, D, ar, as, l, n, at int32
	var E, au, av, b, aw, t, F, G, H, I, J, K, u, ax, L, ay int32
	var az, o, p, aA, aB, N, aC, O, aD, P, Q, R, aE, aF, aG, aH int32
	var aI, aJ, i, aK, aL, aM int32
	var S, aN, aO, aP int64
	q = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	f = l0
	e = l1
	g = l2
	j = l3
	v = q
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	r = q
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	d = v
	A = q
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	l = e
	n = j
k:
	at = m.G1
	E = 0
	if base.B2i32(at == E)|base.B2i32(r == E) != 0 {
		goto l
	}
	b = l
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	o = b
	p = n
a:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	O = f
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = Y
	e = Z
	g = aa
	j = ab
	v = ac
	goto e
b:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = R
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	r = aj
	goto g
h:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w&32512 == 19968 {
		goto r
	}
	y = e
	z = w
s:
	d = y
	A = base.B2i32(z&32512 != 11008)
	goto i
r:
	x = *(*int32)(unsafe.Add(a, uint32(e+24)))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	y = x
	z = al
	goto s
j:
	if A != 0 {
		o = e
		p = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k != 0 {
		goto t
	}
	B = d
u:
	s = *(*int32)(unsafe.Add(a, uint32(B+24)))
	if s == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if ao&32512 != 11520 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if ap == 0 {
		o = e
		p = j
		goto a
	}
c:
	if k != 0 {
		goto v
	}
	C = d
w:
	D = d + 28
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ar + 1
	as = *(*int32)(unsafe.Add(a, uint32(f+204)))
	l = as
	n = C
	goto k
t:
	an = *(*int32)(unsafe.Add(a, uint32(k+28)))
	B = an
	goto u
v:
	aq = *(*int32)(unsafe.Add(a, uint32(k+28)))
	C = aq
	goto w
l:
	m.StepsLeft = c - 1
	au = Fn7380(m, l, 43, 36, 4)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		P = l
		Q = n
		R = 0
		goto b
	}
	b = au
	goto m
n:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = S
	*(*int64)(unsafe.Add(a, uint32(b+12))) = S
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	t = 12
	F = g + t
	aN = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b+t))) = aN
	G = 4
	H = g + G
	aO = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(b+G))) = aO
	I = f + 208
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J + K
	u = 32
	*(*int32)(unsafe.Add(a, uint32(b+u))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	L = 28
	*(*int32)(unsafe.Add(a, uint32(b+L))) = K
	*(*int32)(unsafe.Add(a, uint32(n+u))) = b
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	*(*int32)(unsafe.Add(a, uint32(b+20))) = J
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ay&32767 | ax<<15
	az = *(*int32)(unsafe.Add(a, uint32(d+u)))
	*(*int32)(unsafe.Add(a, uint32(az+L))) = b
	aP = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(d+t))) = aP
	m.StepsLeft = c
	return d
o:
	m.StepsLeft = c - 1
	aB = Fn7854(m, f, o, g, p)
	a = m.M
	c = m.StepsLeft
	N = 1
	aC = m.G1
	if aC == N {
		P = o
		Q = p
		R = N
		goto b
	}
	O = aB
	goto p
q:
	m.StepsLeft = c
	return O
}
func Fn7862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, j, Y, Z, aa, ab, ac, e, f, g, n int32
	var x, ad, ae, af, ag, ah, ai, aj, q, ak, y, al, r, c, am, z int32
	var an, A, B, C, s, ao, ap, aq, ar, D, as, at, t, au, h, av int32
	var E, F, aw, d, G, o, ax, H, u, ay, az, aA, I, v, aB, J int32
	var aC, w, aD, K, aE, L, N, i, p, aF, aG, O, aH, P, aI, Q int32
	var R, S, aJ, aK, aL, aM, aN, aO, k, aP, aQ, aR int32
	var aS int64
	l = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	e = l0
	f = l1
	g = l2
	n = l3
	x = l
f:
	ad = m.G1
	if ad == 2 {
		goto g
	}
	q = l
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	r = l
	c = x
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	C = r
	s = l
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ar = m.G1
	D = 0
	if base.B2i32(ar == D)|base.B2i32(q == D) != 0 {
		goto o
	}
	t = e
p:
	au = m.G1
	if au == 0 {
		goto q
	}
	h = t
a:
	av = m.G1
	if av == 0 {
		goto r
	}
	i = h
	p = g
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	P = i
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	e = Y
	f = Z
	g = aa
	n = ab
	x = ac
	goto f
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = S
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 20
	m.StepsLeft = b
	return 0
g:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = aj
	goto h
i:
	y = *(*int32)(unsafe.Add(a, uint32(g+24)))
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	r = base.B2i32(al&32512 != 11008)
	c = y
	goto j
k:
	if r != 0 {
		i = e
		p = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if z != 0 {
		goto v
	}
	A = c
w:
	B = *(*int32)(unsafe.Add(a, uint32(A+24)))
	C = base.B2i32(B == 0)
	s = B
	goto l
v:
	an = *(*int32)(unsafe.Add(a, uint32(z+28)))
	A = an
	goto w
m:
	if C != 0 {
		h = e
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if ap&32512 != 11520 {
		h = e
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if aq != 0 {
		h = e
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	as = Fn7955(m, e, f, g, n)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		Q = e
		R = g
		S = 0
		goto c
	}
	t = as
	goto p
q:
	m.StepsLeft = b
	return t
r:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E&32512 == 19968 {
		goto x
	}
	d = f
	G = E
y:
	if G&32512 != 11008 {
		i = h
		p = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if o != 0 {
		goto z
	}
	H = d
A:
	u = *(*int32)(unsafe.Add(a, uint32(H+24)))
	if u == 0 {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if ay&32512 != 11520 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if az == 0 {
		i = h
		p = d
		goto b
	}
d:
	if o != 0 {
		goto B
	}
	I = d
C:
	v = 28
	aB = *(*int32)(unsafe.Add(a, uint32(c+v)))
	J = d + v
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB + aC
	w = 32
	*(*int32)(unsafe.Add(a, uint32(I+w))) = c
	aD = *(*int32)(unsafe.Add(a, uint32(d+w)))
	K = *(*int32)(unsafe.Add(a, uint32(c+w)))
	if K != 0 {
		goto D
	}
	L = c
E:
	*(*int32)(unsafe.Add(a, uint32(aD+v))) = L
	N = 12
	aS = *(*int64)(unsafe.Add(a, uint32(c+N)))
	*(*int64)(unsafe.Add(a, uint32(d+N))) = aS
	m.StepsLeft = b
	return d
x:
	F = *(*int32)(unsafe.Add(a, uint32(f+24)))
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	d = F
	G = aw
	goto y
z:
	ax = *(*int32)(unsafe.Add(a, uint32(o+28)))
	H = ax
	goto A
B:
	aA = *(*int32)(unsafe.Add(a, uint32(o+28)))
	I = aA
	goto C
D:
	aE = *(*int32)(unsafe.Add(a, uint32(K+28)))
	L = aE
	goto E
s:
	m.StepsLeft = b - 1
	aG = Fn7955(m, i, f, c, n)
	a = m.M
	b = m.StepsLeft
	O = 1
	aH = m.G1
	if aH == O {
		Q = i
		R = p
		S = O
		goto c
	}
	P = aG
	goto t
u:
	m.StepsLeft = b
	return P
}
func Fn7895(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bK, bL, bM, bN, bO, q, bP, bQ, bR, bS, bT, d, g, aP, r int32
	var aQ, bU, bV, bW, bX, bY, bZ, b0, p, b1, b2, aR, X, h, b3, F int32
	var b4, aS, aT, G, b5, Y, s, b6, Z, aU, b7, b8, aa, aV, b9, ca int32
	var ab, aW, cb, cc, aX, H, cd, ac, aY, I, ad, ce, aZ, n, cf, cg int32
	var ch, ci, cj, i, ck, cl, cm, cn, co, cp, cq, cr, cs, e, t, ae int32
	var J, af, a0, a1, a2, ag, ct, cu, cv, cw, cx, cy, cz, ah, cA, cB int32
	var a3, cC, cD, cE, a4, a5, cF, cG, K, L, ai, aj, cH, a6, cI, cJ int32
	var a7, cK, a8, cL, cM, a9, cN, cO, cP, N, ak, al, am, cQ, cR, ba int32
	var cS, bb, cT, bc, bd, be, bf, bg, cU, cV, cW, cX, cY, cZ, j, c0 int32
	var c1, c2, c3, c4, c, an, c5, c6, bh, c7, ao, c8, O, c9, u, bi int32
	var ap, aq, da, o, db, dc, dd, de, df, k, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, f, v, ar, P, as, bj, bk, bl, at, dp, dq, dr, ds int32
	var dt, du, dv, au, dw, dx, bm, dy, dz, dA, bn, bo, dB, dC, Q, R int32
	var av, aw, dD, bp, dE, dF, bq, dG, br, dH, dI, bs, dJ, dK, dL, S int32
	var ax, ay, az, dM, dN, bt, dO, bu, dP, bv, bw, bx, by, bz, dQ, dR int32
	var dS, dT, dU, dV, l, dW, dX, dY, dZ, aA, aB, d0, bA, d1, d2, T int32
	var U, d3, d4, d5, d6, bB, aC, aD, d7, d8, aE, d9, ea, eb, aF, aG int32
	var aH, ec, ed, w, V, x, bC, ee, aI, bD, ef, bE, bF, eg, W, bG int32
	var eh, bH, aJ, aK, ei, aL, ej, bI, bJ, ek, el, aM, em, y, aN, aO int32
	var en, eo, z, A, B, C, ep, eq, er, es, et, eu, D, ev, ew, ex int32
	E = 0
	bK = m.G1
	if bK == 2 {
		goto p
	}
	d = l0
	g = l1
	aP = E
	r = E
	aQ = E
q:
	bU = m.G1
	if bU == 2 {
		goto r
	}
	p = E
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	X = aP
	h = aQ
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	F = X
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	I = g
	ad = F
y:
	ce = m.G1
	aZ = 0
	if base.B2i32(ce == aZ)|base.B2i32(p == aZ) != 0 {
		goto z
	}
A:
	c4 = m.G1
	if c4 == 0 {
		goto a
	}
	c = I
	an = ad
B:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	ao = an
D:
	c8 = m.G1
	if c8 == 0 {
		goto E
	}
	O = ao
F:
	c9 = m.G1
	if c9 == 0 {
		goto G
	}
	ap = O
	aq = r
H:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(p == 2) != 0 {
		goto I
	}
J:
	aA = ap
	aB = aq
d:
	d0 = m.G1
	if d0 == 0 {
		goto K
	}
	T = aA
	U = aB
L:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 3) != 0 {
		goto M
	}
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
	aC = T
	aD = U
P:
	d7 = m.G1
	if d7 == 0 {
		goto Q
	}
	aE = aD
R:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(p == 4) != 0 {
		goto S
	}
e:
	eb = m.G1
	if eb == 0 {
		goto T
	}
a:
	eo = m.G1
	if eo == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
p:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 20
	bO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bP
	g = bT
	aP = bQ
	r = bR
	aQ = bS
	goto q
b:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = C
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = h
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	m.StepsLeft = b
	return
r:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	p = b0
	goto s
t:
	b2 = m.G0
	aR = b2 - 32
	m.G0 = aR
	X = base.B2i32(g == 0)
	h = aR
	goto u
v:
	if X != 0 {
		goto a
	}
	F = base.B2i32(uint32(g) < 175)
	goto w
x:
	if F == 0 {
		goto W
	}
	aT = F
X:
	G = 0
	b5 = m.G0
	Y = b5 - 16
	if 174 < uint32(g) {
		goto Y
	}
	s = g
Z:
	if s == 0 {
		ac = G
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(b6) <= uint32(s) {
		ac = G
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	aU = Z + 20
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if b7&1 == 0 {
		goto aa
	}
	aa = aU
ab:
	aV = int32(uint32(s) >> 9)
	b9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if uint32(b9) <= uint32(aV) {
		H = G
		goto g
	}
	ca = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(ca+aV<<2)))
	if ab == 0 {
		H = G
		goto g
	}
	aW = ab + 20
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if cb&1 == 0 {
		goto ac
	}
	aX = aW
ad:
	H = aX + s&511<<3 + 8
g:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = Y + 12
	if H == 0 {
		goto ae
	}
	cd = *(*int32)(unsafe.Add(a, uint32(H+4)))
	ac = cd
f:
	aY = ac
af:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aY
	I = h + 16
	ad = aT
	goto y
W:
	aS = base.B2i32(g&14 == 0)
	if g&14 == 0 {
		c = g
		an = aS
		goto B
	}
	aT = aS
	goto X
Y:
	s = int32(uint32(g) >> 4)
	goto Z
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aa = b8
	goto ab
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cc
	goto ad
ae:
	aY = 0
	goto af
z:
	n = 0
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	e = d
	t = n
	ae = 25387889
	J = I
	af = n
	a0 = n
	a1 = n
	a2 = n
	ag = n
ah:
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	ah = n
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	K = t
	L = a0
	ai = a1
	aj = a2
al:
	cH = m.G1
	a6 = 0
	if base.B2i32(cH == a6)|base.B2i32(ah == a6) != 0 {
		goto am
	}
	a7 = K
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	N = e
	ak = a7
	al = af
	am = ag
ap:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ah == 1) != 0 {
		goto aq
	}
	bb = N
ar:
	cT = m.G1
	if cT == 0 {
		goto as
	}
h:
	c3 = m.G1
	if c3 == 1 {
		z = I
		A = ad
		B = r
		C = 0
		goto b
	}
	goto A
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 36
	cj = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	co = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = ck
	t = cs
	ae = cl
	J = cm
	af = cn
	a0 = co
	a1 = cp
	a2 = cq
	ag = cr
	goto ah
i:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bg
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = bf
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 36
	goto h
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	ah = cz
	goto aj
ak:
	cB = m.G0
	a3 = cB - 16
	m.G0 = a3
	if t != 0 {
		goto at
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e+40)))
	cE = *(*int32)(unsafe.Add(a, uint32(e+36)))
	a4 = cD - cE
	a5 = e + 144
au:
	cF = *(*int32)(unsafe.Add(a, uint32(a5)))
	cG = *(*int32)(unsafe.Add(a, uint32(e+180)))
	K = cG
	L = a3
	ai = a4
	aj = cF
	goto al
at:
	cC = *(*int32)(unsafe.Add(a, uint32(t+12)))
	a4 = cC
	a5 = t + 8
	goto au
am:
	m.StepsLeft = b - 1
	cI = Fn6292(m, K)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		bc = e
		bd = K
		be = af
		bf = ag
		bg = 0
		goto i
	}
	a7 = cI
	goto an
ao:
	a8 = e + 240
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	cM = cL | 4096
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(cM)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	a9 = e + 260
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	cO = *(*int32)(unsafe.Add(a, uint32(e+152)))
	cP = *(*int32)(unsafe.Add(a, uint32(e+156)))
	N = cP
	ak = a9
	al = cN
	am = cO
	goto ap
aq:
	m.StepsLeft = b - 1
	cR = Fn5049(m, al, am, aj, ai, N, ae, J)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cS = m.G1
	if cS == ba {
		bc = N
		bd = ak
		be = al
		bf = am
		bg = ba
		goto i
	}
	bb = cR
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb
	m.G0 = L + 16
	goto h
C:
	m.StepsLeft = b - 1
	c6 = Fn7936(m, d, c)
	a = m.M
	b = m.StepsLeft
	bh = 1
	c7 = m.G1
	if c7 == bh {
		z = c
		A = an
		B = r
		C = bh
		goto b
	}
	ao = c6
	goto D
E:
	if ao == 0 {
		goto a
	}
	O = base.B2i32(uint32(c) < 3904)
	goto F
G:
	if O != 0 {
		aA = O
		aB = r
		goto d
	}
	u = int32(uint32(c)>>4) - 243
	bi = base.B2i32(9 < uint32(u))
	if 9 < uint32(u) {
		aA = u
		aB = bi
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	ap = u
	aq = bi
	goto H
I:
	o = 0
	db = m.G1
	if db == 2 {
		goto av
	}
	f = d
	v = o
	ar = 25216488
	P = h
	as = o
	bj = o
	bk = o
	bl = o
	at = o
aw:
	dp = m.G1
	if dp == 2 {
		goto ax
	}
	au = o
ay:
	dw = m.G1
	if dw == 0 {
		goto az
	}
	Q = v
	R = bj
	av = bk
	aw = bl
aA:
	dD = m.G1
	bp = 0
	if base.B2i32(dD == bp)|base.B2i32(au == bp) != 0 {
		goto aB
	}
	bq = Q
aC:
	dG = m.G1
	if dG == 0 {
		goto aD
	}
	S = f
	ax = bq
	ay = as
	az = at
aE:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(au == 1) != 0 {
		goto aF
	}
	bu = S
aG:
	dP = m.G1
	if dP == 0 {
		goto aH
	}
j:
	dZ = m.G1
	if dZ == 1 {
		z = c
		A = ap
		B = aq
		C = 2
		goto b
	}
	goto J
av:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 36
	df = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(k)))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+8))
	di = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+32))
	do = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = dg
	v = do
	ar = dh
	P = di
	as = dj
	bj = dk
	bk = dl
	bl = dm
	at = dn
	goto aw
k:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bz
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bx
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = by
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 36
	goto j
ax:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	au = dv
	goto ay
az:
	dx = m.G0
	bm = dx - 16
	m.G0 = bm
	if v != 0 {
		goto aI
	}
	dz = *(*int32)(unsafe.Add(a, uint32(f+40)))
	dA = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bn = dz - dA
	bo = f + 144
aJ:
	dB = *(*int32)(unsafe.Add(a, uint32(bo)))
	dC = *(*int32)(unsafe.Add(a, uint32(f+180)))
	Q = dC
	R = bm
	av = bn
	aw = dB
	goto aA
aI:
	dy = *(*int32)(unsafe.Add(a, uint32(v+12)))
	bn = dy
	bo = v + 8
	goto aJ
aB:
	m.StepsLeft = b - 1
	dE = Fn6292(m, Q)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bv = f
		bw = Q
		bx = as
		by = at
		bz = 0
		goto k
	}
	bq = dE
	goto aC
aD:
	br = f + 240
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	dI = dH | 4096
	*(*uint16)(unsafe.Add(a, uint32(br))) = uint16(dI)
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	bs = f + 260
	dJ = *(*int32)(unsafe.Add(a, uint32(bs)))
	dK = *(*int32)(unsafe.Add(a, uint32(f+152)))
	dL = *(*int32)(unsafe.Add(a, uint32(f+156)))
	S = dL
	ax = bs
	ay = dJ
	az = dK
	goto aE
aF:
	m.StepsLeft = b - 1
	dN = Fn5049(m, ay, az, aw, av, S, ar, P)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dO = m.G1
	if dO == bt {
		bv = S
		bw = ax
		bx = ay
		by = az
		bz = bt
		goto k
	}
	bu = dN
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu
	m.G0 = R + 16
	goto j
K:
	bA = d + 128
	d1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+4)))
	T = bA
	U = d2
	goto L
M:
	m.StepsLeft = b - 1
	Fn7937(m, d, 15527, 25194269, U, c)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		z = c
		A = T
		B = U
		C = 3
		goto b
	}
	goto N
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(T)))
	bB = *(*int32)(unsafe.Add(a, uint32(d6+8)))
	aC = bB
	aD = base.B2i32(bB == 0)
	goto P
Q:
	if aD != 0 {
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d+144)))
	aE = d8
	goto R
S:
	m.StepsLeft = b - 1
	Fn7937(m, d, 15529, 25288606, aC, aE)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		z = c
		A = aC
		B = aE
		C = 4
		goto b
	}
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	aF = h + 28
	aG = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+4)))
	if 2 <= uint32(aH) {
		goto aK
	}
	bI = aH
aL:
	bJ = 0
	if bI != 1 {
		y = bJ
		goto c
	}
	if uint32(c) < 3904 {
		goto l
	}
	if c&14 != 0 {
		goto l
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		y = bJ
		goto c
	}
l:
	ek = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	el = Fn6770(m, c, ek)
	a = m.M
	b = m.StepsLeft
	aN = el
m:
	if aN == 0 {
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aO == 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = en | -2147483648
	goto a
c:
	aN = y
	goto m
aM:
	aM = 1
	if aF == 0 {
		y = aM
		goto c
	}
	if w == 0 {
		y = aM
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = em + W
	y = aM
	goto c
aK:
	ec = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	w = ec
	V = aH
	x = ed
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(x) < 2 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if bC <= 0 {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(x)))
	aI = ee
	bD = bC
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aI)))
	if c == ef {
		goto aP
	}
	bE = bD - 1
	if bE != 0 {
		aI = aI + 4
		bD = bE
		goto aO
	}
n:
	bF = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if 0 < bF {
		goto aQ
	}
aR:
	aJ = *(*int32)(unsafe.Add(a, uint32(V+12)))
	aK = 0
	if aF == aK {
		aL = aK
		goto o
	}
	if w == 0 {
		aL = aK
		goto o
	}
	ei = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aL = ei
o:
	ej = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if 1 < uint32(aJ) {
		w = aL
		V = aJ
		x = ej
		goto aN
	}
	bI = aJ
	goto aL
aP:
	aN = 1
	goto m
aQ:
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	W = 0
	bG = bF
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(W+eg)))
	if eh == c {
		goto aM
	}
	bH = bG - 1
	if bH != 0 {
		W = W + 4
		bG = bH
		goto aS
	}
	goto aR
U:
	m.G0 = h + 32
	goto V
}
func Fn8090(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bu, bv, bw, bx, by, p, bz, bA, bB, bC, bD, c, z, A, az int32
	var aA, bE, bF, bG, bH, bI, bJ, bK, f, bL, aB, T, aC, q, B, bM int32
	var aD, U, bN, aE, aF, d, C, bO, aG, D, bP, bQ, bR, bS, bT, r int32
	var bU, bV, bW, bX, bY, V, E, aH, W, aI, bZ, b0, b1, b2, b3, b4 int32
	var b5, X, b6, aJ, Y, Z, aa, b7, aK, b8, b9, h, ca, aL, cb, cc int32
	var aM, ab, cd, aN, ce, cf, aO, aP, aQ, cg, ch, ci, cj, ck, cl, s int32
	var cm, cn, co, aR, cp, e, cq, g, aS, cr, cs, aT, ct, i, aU, cu int32
	var aV, cv, aW, cw, aX, F, cx, aY, cy, cz, cA, cB, cC, G, cD, cE int32
	var cF, cG, ac, ad, t, aZ, cH, cI, cJ, cK, cL, cM, cN, a0, cO, cP int32
	var ae, af, cQ, a1, cR, cS, a2, cT, cU, cV, cW, cX, cY, cZ, H, c0 int32
	var c1, c2, a3, a4, c3, ag, c4, ah, ai, c5, a5, I, J, c6, a6, c7 int32
	var c8, c9, da, db, K, dc, dd, de, df, aj, ak, u, a7, dg, dh, di int32
	var dj, dk, dl, dm, a8, dn, do, al, am, dp, a9, dq, dr, ba, ds, dt int32
	var du, dv, dw, dx, dy, L, dz, dA, dB, bb, dC, an, dD, bc, N, dE int32
	var dF, O, dG, bd, dH, dI, dJ, dK, dL, P, dM, dN, dO, dP, ao, ap int32
	var v, be, dQ, dR, dS, dT, dU, dV, dW, bf, dX, dY, aq, ar, dZ, bg int32
	var d0, d1, bh, d2, d3, d4, d5, d6, d7, d8, Q, d9, ea, eb, bi, ec int32
	var bj, j, w, ed, ee, bk, bl, ef, bm, eg, eh, ei, ej, ek, as, el int32
	var em, en, at, x, au, eo, ep, eq, er, es, et, eu, av, ev, ew, R int32
	var ex, bn, bo, ey, ez, aw, eA, eB, ax, eC, eD, bp, eE, eF, bq, br int32
	var bs, eG, eH, eI, eJ, eK, eL, ay, eM, eN, eO, eP, eQ, bt, eR, eS int32
	var eT, k, l, n, o, eU, eV, eW, eX, eY, eZ, y, e0, e1, e2 int32
	_, _ = eD, eR
	S = 0
	bu = m.G1
	if bu == 2 {
		goto m
	}
	c = l0
	z = l1
	A = l2
	az = S
	aA = S
n:
	bE = m.G1
	if bE == 2 {
		goto o
	}
	f = S
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	d = az
	C = aA
r:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(f == aG) != 0 {
		goto s
	}
	e = C
t:
	cq = m.G1
	if cq == 0 {
		goto u
	}
	F = z
v:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	ag = c
x:
	c4 = m.G1
	if c4 == 0 {
		j = ag
		w = F
		goto c
	}
	ah = ag
	ai = F
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	I = ah
	J = ai
A:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	an = I
C:
	dD = m.G1
	if dD == 0 {
		j = an
		w = J
		goto c
	}
	bc = an
	N = J
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	O = bc
F:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	bj = O
H:
	j = bj
	w = N
c:
	ed = m.G1
	ee = m.G1
	if ee != 0 {
		goto I
	}
	bk = base.B2i32(A == 0)
J:
	if bk != 0 {
		goto K
	}
	bl = 1
L:
	if bl != 0 {
		goto M
	}
N:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	eT = m.G1
	if eT == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bz
	z = bD
	A = bA
	az = bB
	aA = bC
	goto n
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = o
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = n
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	m.StepsLeft = b
	return 0
o:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f = bK
	goto p
q:
	aB = m.G0
	T = aB + -64
	m.G0 = T
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	q = c + 4
b:
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B == 0 {
		goto R
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if bM&8220 != 0 {
		goto S
	}
	aE = B
T:
	aF = aE
U:
	*(*int32)(unsafe.Add(a, uint32(T)+48)) = aF
	d = T
	C = aB + -16
	goto r
d:
	switch c {
	case 0:
		q = 28506500
		goto b
	default:
	case 2:
		goto V
	case 6:
		goto W
	}
	if c&1 != 0 {
		goto X
	}
	aC = 28507996
Y:
	q = aC
	goto b
W:
	q = 28506496
	goto b
V:
	q = 28506492
	goto b
X:
	aC = 28506428
	goto Y
R:
	aF = 0
	goto U
S:
	aD = B
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	if bN&8220 != 0 {
		aD = U
		goto Z
	}
	aE = U
	goto T
s:
	D = 0
	bP = m.G1
	if bP == 2 {
		goto aa
	}
	V = 25336048
	E = C
	aH = D
	W = D
	aI = D
ab:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	X = D
ad:
	b6 = m.G1
	if b6 == 0 {
		goto ae
	}
	Z = aH
	aa = aI
af:
	b7 = m.G1
	aK = 0
	if base.B2i32(b7 == aK)|base.B2i32(X == aK) != 0 {
		goto ag
	}
	h = Z
ah:
	ca = m.G1
	if ca == 0 {
		goto ai
	}
	ab = W
aj:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(X == 1) != 0 {
		goto ak
	}
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		k = c
		l = z
		n = C
		o = 0
		goto a
	}
	e = aR
	goto t
aa:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 20
	bT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(r)))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	V = bU
	E = bY
	aH = bV
	W = bW
	aI = bX
	goto ab
f:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aQ
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	aR = 0
	goto e
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	X = b5
	goto ad
ae:
	aJ = m.G0
	Y = aJ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = E
	Z = aJ
	aa = Y
	goto af
ag:
	m.StepsLeft = b - 1
	b8 = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aO = Z
		aP = W
		aQ = 0
		goto f
	}
	h = b8
	goto ah
ai:
	aL = h + 16
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cb&32 != 0 {
		goto an
	}
	aM = aL
ao:
	ab = aM
	goto aj
an:
	cc = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = cc
	goto ao
ak:
	m.StepsLeft = b - 1
	Fn9376(m, h, ab, V, E)
	a = m.M
	b = m.StepsLeft
	aN = 1
	ce = m.G1
	if ce == aN {
		aO = h
		aP = ab
		aQ = aN
		goto f
	}
	goto al
am:
	m.G0 = aa + 16
	aR = h
	goto e
u:
	g = z
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if aS != 3 {
		goto aq
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+20)))
	g = cs
	goto ap
ar:
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	i = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	if aU&31 == 5 {
		aW = i
		goto as
	}
g:
	if aU&8192 != 0 {
		goto at
	}
	cu = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aV = cu
au:
	cv = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cv
as:
	cw = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(cw+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	F = aX
	goto v
aq:
	switch aS {
	case 0:
	case 1:
		bc = c
		N = g
		goto D
	case 2:
		ah = c
		ai = g
		goto y
	default:
		j = c
		w = g
		goto c
	}
	goto ar
at:
	aV = i + 12
	goto au
w:
	aY = 0
	cy = m.G1
	if cy == 2 {
		goto av
	}
	ac = e
	ad = 25294822
	t = d
	aZ = aY
aw:
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	a0 = aY
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	af = aZ
aA:
	cQ = m.G1
	a1 = 0
	if base.B2i32(cQ == a1)|base.B2i32(a0 == a1) != 0 {
		goto aB
	}
	a2 = t
aC:
	cT = m.G1
	if cT == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a4 = 1
	c3 = m.G1
	if c3 == a4 {
		k = c
		l = F
		n = e
		o = a4
		goto a
	}
	ag = a3
	goto x
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	cE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ac = cD
	ad = cE
	t = cF
	aZ = cG
	goto aw
aE:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = af
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	a3 = 0
	goto h
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a0 = cN
	goto ay
az:
	cP = m.G0
	ae = cP - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = t
	af = ae
	goto aA
aB:
	m.StepsLeft = b - 1
	cR = Fn9371(m, ac, ad, t)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aE
	}
	a2 = cR
	goto aC
aD:
	m.G0 = af + 16
	a3 = a2
	goto h
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	I = d + 16
	J = a5
	goto A
B:
	a6 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	aj = e
	ak = 25366195
	u = I
	a7 = a6
aG:
	dg = m.G1
	if dg == 2 {
		goto aH
	}
	a8 = a6
aI:
	dn = m.G1
	if dn == 0 {
		goto aJ
	}
	am = a7
aK:
	dp = m.G1
	a9 = 0
	if base.B2i32(dp == a9)|base.B2i32(a8 == a9) != 0 {
		goto aL
	}
	ba = u
aM:
	ds = m.G1
	if ds == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dC = m.G1
	if dC == 1 {
		k = I
		l = J
		n = e
		o = 2
		goto a
	}
	an = bb
	goto C
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	de = *(*int32)(unsafe.Add(a, uint32(K)+8))
	df = *(*int32)(unsafe.Add(a, uint32(K)+12))
	aj = dc
	ak = dd
	u = de
	a7 = df
	goto aG
aO:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bb = 0
	goto i
aH:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a8 = dm
	goto aI
aJ:
	do = m.G0
	al = do - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = u
	am = al
	goto aK
aL:
	m.StepsLeft = b - 1
	dq = Fn9371(m, aj, ak, u)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aO
	}
	ba = dq
	goto aM
aN:
	m.G0 = am + 16
	bb = ba
	goto i
E:
	dF = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dF
	O = d + 32
	goto F
G:
	bd = 0
	dH = m.G1
	if dH == 2 {
		goto aP
	}
	ao = e
	ap = 25224342
	v = O
	be = bd
aQ:
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bf = bd
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	ar = be
aU:
	dZ = m.G1
	bg = 0
	if base.B2i32(dZ == bg)|base.B2i32(bf == bg) != 0 {
		goto aV
	}
	bh = v
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ec = m.G1
	if ec == 1 {
		k = O
		l = N
		n = e
		o = 3
		goto a
	}
	bj = bi
	goto H
aP:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 16
	dL = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	dN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ao = dM
	ap = dN
	v = dO
	be = dP
	goto aQ
aY:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	bi = 0
	goto j
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bf = dW
	goto aS
aT:
	dY = m.G0
	aq = dY - 16
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = v
	ar = aq
	goto aU
aV:
	m.StepsLeft = b - 1
	d0 = Fn9371(m, ao, ap, v)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aY
	}
	bh = d0
	goto aW
aX:
	m.G0 = ar + 16
	bi = bh
	goto j
I:
	bk = j
	goto J
K:
	bl = ed
	goto L
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(f == 4) != 0 {
		goto aZ
	}
a0:
	goto N
aZ:
	bm = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	at = e
	x = A
	au = bm
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	av = bm
a4:
	ev = m.G1
	if ev == 0 {
		goto a5
	}
	R = at
a6:
	ex = m.G1
	bn = 0
	if base.B2i32(ex == bn)|base.B2i32(av == bn) != 0 {
		goto a7
	}
a8:
	ez = m.G1
	if ez == 0 {
		goto a9
	}
	aw = R
ba:
	eA = m.G1
	if eA == 0 {
		goto bb
	}
	ax = au
bc:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(av == 1) != 0 {
		goto bd
	}
be:
	eF = m.G1
	if eF == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eP = m.G1
	if eP == 1 {
		k = j
		l = w
		n = e
		o = 4
		goto a
	}
	goto a0
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(as)))
	em = *(*int32)(unsafe.Add(a, uint32(as)+4))
	en = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = el
	x = em
	au = en
	goto a2
l:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = bs
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bq
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = br
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	goto k
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	av = eu
	goto a4
a5:
	if x != 0 {
		aw = at
		goto ba
	}
	ew = *(*int32)(unsafe.Add(a, _consts[12]))
	R = ew
	goto a6
a7:
	bo = 0
	m.StepsLeft = b - 1
	Fn5050(m, R, 25235114, bo)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bq = R
		br = au
		bs = bo
		goto l
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	m.StepsLeft = b - 1
	eB = Fn12691(m, x)
	a = m.M
	b = m.StepsLeft
	ax = eB
	goto bc
bd:
	m.StepsLeft = b - 1
	eD = Fn9532(m, aw, x, ax)
	a = m.M
	b = m.StepsLeft
	bp = 1
	eE = m.G1
	if eE == bp {
		bq = aw
		br = ax
		bs = bp
		goto l
	}
	goto be
O:
	bt = 1
	m.StepsLeft = b - 1
	eR = Fn9532(m, e, 25332240, bt)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == bt {
		k = j
		l = w
		n = e
		o = 5
		goto a
	}
	goto P
Q:
	m.G0 = d - -64
	m.StepsLeft = b
	return e
}
func Fn8107(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, c, n, Z int32
	var aa, h, i, aC, aD, aE, aF, aG, aH, aI, o, aJ, e, d, aK, aL int32
	var aM, x, ab, ac, ad, ae, j, p, y, af, aN, z, aO, q, ag, Q int32
	var R, S, aP, ah, aQ, aR, T, A, aS, U, V, aT, ai, aj, aU, ak int32
	var aV, W, aW, al, am, r, s, t, k, u, v, aX, B, X, C, D int32
	var E, F, aY, aZ, an, a0, G, a1, a2, w, a3, ao, a4, a5, a6, Y int32
	var a7, H, a8, ap, a9, ba, aq, bb, I, J, K, L, N, O, P, bc int32
	var bd, be, bf, bg, bh, l, bi, bj, bk int32
	f = 0
	ar = m.G1
	if ar == 2 {
		goto c
	}
	c = l0
	n = f
	Z = f
	aa = f
	h = f
	i = f
d:
	aC = m.G1
	if aC == 2 {
		goto e
	}
	o = f
f:
	aJ = m.G1
	if aJ == 0 {
		goto g
	}
	e = Z
	d = aa
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	ae = n
	j = e
	p = i
j:
	y = ae
	af = h
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN != 0 {
		goto l
	}
	z = base.B2i32(y != 27855904)
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	R = y
	S = z
o:
	aP = m.G1
	ah = 0
	if base.B2i32(aP == ah)|base.B2i32(o == ah) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	T = R
	A = S
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	V = T
u:
	aT = m.G1
	if aT == 0 {
		r = c
		s = V
		t = j
		k = d
		u = A
		v = p
		goto a
	}
	ai = V
	aj = A
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	al = c
	am = d
x:
	r = al
	s = ai
	t = j
	k = am
	u = aj
	v = p
a:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	B = r
	X = s
	C = t
	D = k
	E = u
	F = v
z:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
	G = X
B:
	a1 = m.G1
	if a1 == 0 {
		goto C
	}
	w = B
D:
	a3 = m.G1
	if w != 0 {
		goto E
	}
	ao = 1
F:
	if ao != 0 {
		goto G
	}
	H = w
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	aq = H
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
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
	c = aw
	n = aB
	Z = ax
	aa = ay
	h = az
	i = aA
	goto d
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = P
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = O
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 24
	m.StepsLeft = b
	return 0
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	o = aI
	goto f
g:
	e = base.B2i32(c == 0)
	d = 10
	goto h
i:
	if e != 0 {
		r = c
		s = n
		t = e
		k = d
		u = h
		v = i
		goto a
	}
	if c&3 != 0 {
		r = c
		s = n
		t = e
		k = d
		u = h
		v = i
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		r = c
		s = n
		t = e
		k = d
		u = h
		v = i
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	x = aM & -2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27855776 {
		B = c
		X = x
		C = e
		D = d
		E = h
		F = i
		goto z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if ab != 0 {
		x = ab
		goto L
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	ae = ad
	j = ad
	p = ac
	goto j
l:
	z = af
	goto m
n:
	if z != 0 {
		T = y
		A = z
		goto s
	}
	q = j
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = base.B2i32(q == 27855904)
	if q == 27855904 {
		ai = q
		aj = ag
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if Q != 0 {
		q = Q
		goto M
	}
	R = Q
	S = ag
	goto o
p:
	m.StepsLeft = b - 1
	Fn5090(m, j, 27855904)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		I = c
		J = R
		K = j
		L = d
		N = S
		O = p
		P = 0
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	U = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if U != 0 {
		y = U
		af = A
		goto k
	}
	V = U
	goto u
w:
	ak = c + 20
	if p&1 == 0 {
		goto N
	}
	W = ak
O:
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	al = W
	am = aW
	goto x
N:
	aV = *(*int32)(unsafe.Add(a, uint32(ak)))
	W = aV
	goto O
y:
	m.StepsLeft = b
	return k
A:
	m.StepsLeft = b - 1
	aZ = Fn8108(m, B)
	a = m.M
	b = m.StepsLeft
	an = 1
	a0 = m.G1
	if a0 == an {
		I = B
		J = X
		K = C
		L = D
		N = E
		O = F
		P = an
		goto b
	}
	G = aZ
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, _consts[72]))
	w = a2
	goto D
E:
	ao = a3
	goto F
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(o == 2) != 0 {
		goto P
	}
	Y = w
Q:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	H = Y
	goto H
P:
	m.StepsLeft = b - 1
	a5 = Fn9960(m, 25214939, 8)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		I = w
		J = G
		K = C
		L = D
		N = E
		O = F
		P = 2
		goto b
	}
	Y = a5
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[72])) = Y
	goto S
I:
	ap = 0
	m.StepsLeft = b - 1
	a9 = Fn10848(m, G, H, ap, ap)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		I = H
		J = G
		K = C
		L = D
		N = E
		O = F
		P = 3
		goto b
	}
	aq = a9
	goto J
K:
	m.StepsLeft = b
	return aq
}
func Fn8159(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ae, af, ag, ah, ai, t, aj, ak, al, am, c, O, p, q, an int32
	var ao, ap, aq, ar, as, at, g, au, h, av, aw, P, Q, u, D, d int32
	var ax, v, E, F, ay, R, az, aA, S, aB, T, U, aC, V, aD, W int32
	var X, G, Y, Z, aE, aa, aF, ab, i, e, f, aG, ac, aH, aI, w int32
	var aJ, aK, ad, aL, H, aM, I, aN, aO, x, aP, aQ, aR, y, aS, aT int32
	var aU, J, aV, K, aW, aX, L, aY, aZ, a0, N, a1, r, z, A, B int32
	var a2, a3, a4, j, k, l, n, o, a5, a6, a7, a8, a9, ba, C, bb int32
	var bc, bd int32
	s = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	c = l0
	O = s
	p = s
	q = s
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	g = s
f:
	au = m.G1
	if au != 0 {
		goto g
	}
	h = base.B2i32(c == 0)
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	u = h
	D = p
	d = q
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	F = D
l:
	ay = m.G1
	R = 0
	if base.B2i32(ay == R)|base.B2i32(g == R) != 0 {
		goto m
	}
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	S = F
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	W = c
	X = u
r:
	G = W
	Y = X
	Z = S
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = m.G1
	if aE == 0 {
		goto t
	}
	i = G
	e = Y
	f = Z
u:
	aG = m.G1
	if e != 0 {
		goto v
	}
	ac = 1
w:
	if ac != 0 {
		goto x
	}
	K = i
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	L = K
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
	N = L
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	r = N
	z = e
	A = f
	B = d
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 5) != 0 {
		goto E
	}
F:
	a4 = m.G1
	if a4 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)+8))
	al = *(*int32)(unsafe.Add(a, uint32(t)+12))
	am = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aj
	O = am
	p = ak
	q = al
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = o
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	g = at
	goto f
g:
	h = O
	goto h
i:
	if h != 0 {
		r = c
		z = h
		A = p
		B = q
		goto b
	}
	if c&3 != 0 {
		r = c
		z = h
		A = p
		B = q
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw&31 != 12 {
		r = c
		z = h
		A = p
		B = q
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	u = Q
	D = Q
	d = P
	goto j
k:
	v = D
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 27855904 {
		S = v
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if E != 0 {
		v = E
		goto H
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn5090(m, u, 27855904)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		j = c
		k = u
		l = F
		n = d
		o = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = c + 20
	U = d & 1
	if U != 0 {
		goto I
	}
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	V = aC
J:
	aD = *(*int32)(unsafe.Add(a, uint32(V+16)))
	W = aD
	X = U
	goto r
I:
	V = T
	goto J
t:
	aa = *(*int32)(unsafe.Add(a, uint32(G+8)))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	ab = aF & 15
	i = aa
	e = base.B2i32(ab == 6)
	f = ab
	goto u
v:
	ac = aG
	goto w
x:
	aH = m.G1
	if aH == 0 {
		goto K
	}
	w = i
L:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	H = w
N:
	aM = m.G1
	if aM == 0 {
		goto O
	}
	I = H
P:
	aN = m.G1
	if aN == 0 {
		goto Q
	}
	x = I
R:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	y = x
T:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 3) != 0 {
		goto U
	}
	J = y
V:
	aV = m.G1
	if aV == 0 {
		goto W
	}
	K = J
	goto y
K:
	switch f {
	case 0:
	default:
		L = i
		goto A
	case 4:
		I = i
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i+8)))
	w = aI
	goto L
M:
	m.StepsLeft = b - 1
	aK = Fn8173(m, w)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aL = m.G1
	if aL == ad {
		j = w
		k = e
		l = f
		n = d
		o = ad
		goto a
	}
	H = aK
	goto N
O:
	m.StepsLeft = b
	return H
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(I+8)))
	x = aO
	goto R
S:
	m.StepsLeft = b - 1
	aQ = Fn8081(m, x, 0)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = x
		k = e
		l = f
		n = d
		o = 2
		goto a
	}
	y = aQ
	goto T
U:
	m.StepsLeft = b - 1
	aT = Fn8173(m, y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		j = y
		k = e
		l = f
		n = d
		o = 3
		goto a
	}
	J = aT
	goto V
W:
	m.StepsLeft = b
	return J
z:
	aX = *(*int32)(unsafe.Add(a, uint32(K+8)))
	G = aX
	Y = e
	Z = f
	goto s
B:
	m.StepsLeft = b - 1
	aZ = Fn8173(m, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = L
		k = e
		l = f
		n = d
		o = 4
		goto a
	}
	N = aZ
	goto C
D:
	m.StepsLeft = b
	return N
E:
	m.StepsLeft = b - 1
	Fn5091(m, r, 25282144)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = r
		k = z
		l = A
		n = B
		o = 5
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bz, bA, bB, bC, bD, u, bE, bF, bG, bH, bI, d, i, Q, aF int32
	var aG, bJ, bK, bL, bM, bN, bO, bP, g, bQ, bR, aH, R, j, bS, aI int32
	var S, T, B, aJ, U, bT, aK, bU, k, aL, v, bV, aM, bW, aN, V int32
	var bX, bY, bZ, b0, b1, C, b2, b3, b4, b5, W, X, Y, Z, b6, b7 int32
	var b8, b9, ca, cb, cc, aa, cd, aO, ce, cf, l, cg, aP, ch, ci, aQ int32
	var ab, cj, aR, ck, cl, aS, aT, aU, cm, cn, co, cp, cq, cr, D, cs int32
	var ct, cu, aV, cv, ac, cw, E, cx, cy, aW, cz, aX, cA, f, n, aY int32
	var aZ, cB, a0, cC, w, x, cD, a1, cE, cF, cG, cH, cI, cJ, cK, cL int32
	var F, cM, cN, cO, cP, cQ, cR, cS, cT, a2, a3, cU, cV, a4, cW, cX int32
	var cY, cZ, c0, c1, a5, c2, c3, c4, c5, c6, a6, c7, G, c8, h, c9 int32
	var H, da, a7, ad, db, ae, dc, dd, de, df, dg, af, dh, di, dj, c int32
	var a8, a9, dk, dl, dm, dn, do, dp, dq, I, dr, ba, ag, e, ds, bb int32
	var bc, dt, ah, ai, bd, be, aj, ak, du, bf, dv, dw, bg, bh, dx, bi int32
	var bj, J, dy, dz, al, dA, am, dB, dC, bk, bl, an, bm, dD, K, ao int32
	var ap, dE, dF, dG, aq, ar, as, at, dH, dI, dJ, dK, dL, dM, au, dN int32
	var dO, dP, av, dQ, bn, dR, bo, dS, bp, bq, aw, y, L, dT, dU, N int32
	var dV, ax, dW, dX, dY, dZ, d0, O, d1, d2, d3, d4, ay, az, aA, aB int32
	var d5, d6, d7, d8, d9, ea, eb, aC, ec, br, ed, ee, o, ef, bs, eg int32
	var eh, bt, aD, ei, bu, ej, ek, bv, bw, bx, el, em, en, eo, ep, eq int32
	var P, er, es, et, by, eu, aE, ev, ew, ex, ey, p, q, r, s, t int32
	var ez, eA, eB, eC, eD, eE, z, eF, eG, eH int32
	_ = ew
	A = 0
	bz = m.G1
	if bz == 2 {
		goto l
	}
	d = l0
	i = l1
	Q = l2
	aF = A
	aG = A
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	g = A
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	R = A
	j = aF
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	B = Q
	aJ = R
	U = aG
s:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	k = B
	aL = aJ
	v = U
u:
	bV = m.G1
	if aL != 0 {
		goto v
	}
	aM = 1
w:
	if aM != 0 {
		goto x
	}
	E = i
y:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aX = d
A:
	cA = m.G1
	if cA == 0 {
		goto b
	}
	f = aX
	n = E
	aY = k
	aZ = v
B:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	w = aY
	x = aZ
D:
	cD = m.G1
	if w != 0 {
		goto E
	}
	a1 = 1
F:
	if a1 != 0 {
		goto G
	}
	h = w
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	ad = x
J:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	bn = h
L:
	dR = m.G1
	if dR == 0 {
		goto M
	}
	bp = f
	bq = bn
N:
	aw = bp
	y = bq
	L = ad
e:
	dT = m.G1
	if dT == 0 {
		goto O
	}
	N = aw
P:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto Q
	}
	aE = N
R:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
b:
	ey = m.G1
	if ey == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
l:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bE
	i = bF
	Q = bG
	aF = bI
	aG = bH
	goto m
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = t
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = p
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 20
	m.StepsLeft = b
	return
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto o
p:
	bR = m.G0
	aH = bR - 16
	m.G0 = aH
	R = base.B2i32(d == 0)
	j = aH
	goto q
r:
	if R != 0 {
		goto b
	}
	aI = 8
	S = d + aI
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	B = base.B2i32(aI < T)
	aJ = S
	U = T
	goto s
t:
	if B != 0 {
		f = d
		n = i
		aY = B
		aZ = U
		goto B
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	bU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	k = bU
	aL = base.B2i32(aK != 2)
	v = aK
	goto u
v:
	aM = bV
	goto w
x:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto V
	}
	ac = i
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	E = ac
	goto y
V:
	V = 0
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	W = i
	X = k
	Y = V
	Z = V
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	aa = V
ab:
	cd = m.G1
	aO = 0
	if base.B2i32(cd == aO)|base.B2i32(aa == aO) != 0 {
		goto ac
	}
	l = Z
ad:
	cg = m.G1
	if cg == 0 {
		goto ae
	}
	ab = Y
af:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(aa == 1) != 0 {
		goto ag
	}
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		p = d
		q = i
		r = k
		s = v
		t = 0
		goto a
	}
	ac = aV
	goto W
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)))
	b3 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	W = b2
	X = b5
	Y = b3
	Z = b4
	goto Z
g:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aU
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = W
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aT
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	aV = 0
	goto f
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aa = cc
	goto ab
ac:
	m.StepsLeft = b - 1
	ce = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aS = Y
		aT = Z
		aU = 0
		goto g
	}
	l = ce
	goto ad
ae:
	aP = l + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ch&32 != 0 {
		goto aj
	}
	aQ = aP
ak:
	ab = aQ
	goto af
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = ci
	goto ak
ag:
	m.StepsLeft = b - 1
	Fn9376(m, l, ab, W, X)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		aS = ab
		aT = l
		aU = aR
		goto g
	}
	goto ah
ai:
	aV = l
	goto f
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ac
	goto b
z:
	m.StepsLeft = b - 1
	cy = Fn9371(m, v, E, k)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cz = m.G1
	if cz == aW {
		p = d
		q = E
		r = k
		s = v
		t = aW
		goto a
	}
	aX = cy
	goto A
C:
	a0 = f + 4
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	w = cC
	x = a0
	goto D
E:
	a1 = cD
	goto F
G:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 2) != 0 {
		goto al
	}
	G = w
am:
	c8 = m.G1
	if c8 == 0 {
		goto an
	}
	h = G
	goto H
al:
	cF = m.G1
	if cF == 2 {
		goto ao
	}
	F = 9
ap:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto aq
	}
	a2 = 0
ar:
	if base.B2i32(cM == 0)|base.B2i32(a2 == 0) != 0 {
		goto as
	}
	a4 = F
at:
	cW = m.G1
	if cW == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c7 = m.G1
	if c7 == 1 {
		p = f
		q = n
		r = w
		s = x
		t = 2
		goto a
	}
	G = a6
	goto am
ao:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	F = cL
	goto ap
av:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a3
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + a5
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = F
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + a5
	a6 = 0
	goto h
aq:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	a2 = cT
	goto ar
as:
	a3 = 0
	m.StepsLeft = b - 1
	cU = Fn3978(m, a3, F)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto av
	}
	a4 = cU
	goto at
au:
	a6 = a4
	goto h
an:
	*(*int32)(unsafe.Add(a, uint32(x))) = G
	aw = f
	y = G
	L = x
	goto e
I:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if H&8192 != 0 {
		goto aw
	}
	da = *(*int32)(unsafe.Add(a, uint32(h+12)))
	a7 = da
ax:
	if a7 != 9 {
		aw = f
		y = h
		L = H
		goto e
	}
	ad = H
	goto J
aw:
	a7 = int32(uint32(H)>>15) & 127
	goto ax
K:
	ae = 0
	dc = m.G1
	if dc == 2 {
		goto ay
	}
	c = h
	a8 = ae
	a9 = ae
az:
	dk = m.G1
	if dk == 2 {
		goto aA
	}
	I = ae
aB:
	dr = m.G1
	if dr == 0 {
		goto aC
	}
	ag = a8
	e = a9
aD:
	ds = m.G1
	if ds == 0 {
		goto aE
	}
	aj = ag
	ak = e
aF:
	du = m.G1
	bf = 0
	if base.B2i32(du == bf)|base.B2i32(I == bf) != 0 {
		goto aG
	}
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
	bg = aj
	bh = ak
aJ:
	dx = m.G1
	if dx != 0 {
		goto aK
	}
	bi = c + 12
aL:
	bj = bg
	J = bi
aM:
	dy = m.G1
	if dy == 0 {
		goto aN
	}
	al = bj
aO:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(I == 1) != 0 {
		goto aP
	}
	bk = c
aQ:
	bl = bk
	an = al
	bm = J
aR:
	dD = m.G1
	if dD == 0 {
		goto aS
	}
	K = bl
	ao = an
	ap = bm
i:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(I == 2) != 0 {
		goto aT
	}
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dQ = m.G1
	if dQ == 1 {
		p = f
		q = n
		r = h
		s = ad
		t = 3
		goto a
	}
	bn = av
	goto L
ay:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	di = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(af)+8))
	c = dh
	a8 = di
	a9 = dj
	goto az
d:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = at
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	av = 0
	goto c
aA:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	I = dq
	goto aB
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = ba & 8192
	e = ba
	goto aD
aE:
	if ag == 0 {
		goto aW
	}
	ah = e & 4161536
	if ah != 0 {
		bg = ah
		bh = e
		goto aJ
	}
	ai = ah
aX:
	if c == 0 {
		K = c
		ao = ai
		ap = e
		goto i
	}
	if e&2048|c&3 != 0 {
		K = c
		ao = ai
		ap = e
		goto i
	}
	bd = 2
	be = base.B2i32(e&16415 != 16389)
	if e&16415 != 16389 {
		bl = c
		an = bd
		bm = be
		goto aR
	}
	aj = bd
	ak = be
	goto aF
aW:
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = base.B2i32(bb == 0)
	if bb == 0 {
		ai = bc
		goto aX
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bj = bc
	J = dt
	goto aM
aG:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aq = c
		ar = aj
		as = ak
		at = 0
		goto d
	}
	goto aH
aI:
	av = 2
	goto c
aK:
	bi = bh
	goto aL
aN:
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	al = dz
	goto aO
aP:
	am = 1
	m.StepsLeft = b - 1
	dB = Fn4003(m, c, am)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == am {
		aq = c
		ar = al
		as = J
		at = am
		goto d
	}
	bk = dB
	goto aQ
aS:
	av = an
	goto c
aT:
	m.StepsLeft = b - 1
	Fn5194(m, K)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aq = K
		ar = ao
		as = ap
		at = 2
		goto d
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bo = f + 4
	dS = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bo
	bq = dS
	goto N
O:
	dU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	N = dU
	goto P
Q:
	ax = 0
	dW = m.G1
	if dW == 2 {
		goto aY
	}
	ay = n
	az = N
	aA = ax
	aB = ax
aZ:
	d5 = m.G1
	if d5 == 2 {
		goto a0
	}
	aC = ax
a1:
	ec = m.G1
	br = 0
	if base.B2i32(ec == br)|base.B2i32(aC == br) != 0 {
		goto a2
	}
	o = aB
a3:
	ef = m.G1
	if ef == 0 {
		goto a4
	}
	aD = aA
a5:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(aC == 1) != 0 {
		goto a6
	}
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eu = m.G1
	if eu == 1 {
		p = N
		q = n
		r = y
		s = L
		t = 4
		goto a
	}
	aE = by
	goto R
aY:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(O)))
	d2 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ay = d1
	az = d4
	aA = d2
	aB = d3
	goto aZ
k:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bx
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ay
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bw
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 16
	by = 0
	goto j
a0:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aC = eb
	goto a1
a2:
	m.StepsLeft = b - 1
	ed = Fn9525(m, 120)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		bv = aA
		bw = aB
		bx = 0
		goto k
	}
	o = ed
	goto a3
a4:
	bs = o + 16
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if eg&32 != 0 {
		goto a9
	}
	bt = bs
ba:
	aD = bt
	goto a5
a9:
	eh = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = eh
	goto ba
a6:
	m.StepsLeft = b - 1
	Fn9376(m, o, aD, ay, az)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ej = m.G1
	if ej == bu {
		bv = aD
		bw = o
		bx = bu
		goto k
	}
	goto a7
a8:
	by = o
	goto j
S:
	m.StepsLeft = b - 1
	ew = Fn3998(m, y, aE)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		p = aE
		q = n
		r = y
		s = L
		t = 5
		goto a
	}
	goto b
T:
	m.G0 = j + 16
	goto U
}
func Fn8624(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, av, aw, ax, ay, az, n, aA, aB, aC, aD, e, b, ac, ad, aE int32
	var aF, aG, aH, aI, aJ, aK, h, aL, aM, E, F, i, aN, aO, ae, o int32
	var aP, af, aQ, j, aR, f, aS, aT, ag, aU, aV, G, H, aW, ah, aX int32
	var aY, I, aZ, ai, a0, a1, aj, ak, a2, a3, J, K, a4, L, a5, a6 int32
	var a7, a8, a9, p, ba, bb, bc, bd, k, q, N, O, be, bf, bg, bh int32
	var bi, bj, bk, r, bl, al, bm, bn, g, bo, s, bp, am, an, P, bq int32
	var br, ao, bs, Q, bt, R, bu, bv, bw, S, T, U, V, bx, by, bz int32
	var bA, bB, bC, t, bD, bE, bF, W, ap, bG, X, bH, d, bI, u, bJ int32
	var bK, bL, bM, bN, bO, v, bP, bQ, bR, bS, w, Y, Z, aa, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, aq, ar, b1, b2, as, b3, b4, b5, b6, b7 int32
	var b8, b9, x, ca, cb, cc, at, cd, ab, ce, cf, y, cg, ch, ci, au int32
	var l, cj, z, A, B, ck, cl, cm, cn, co, cp, C, cq, cr, cs int32
	D = 0
	av = m.G1
	if av == 2 {
		goto h
	}
	e = l0
	b = l1
	ac = D
	ad = D
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	h = D
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	F = ac
	i = ad
m:
	aN = m.G1
	if aN == 0 {
		goto n
	}
	o = F
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	j = o
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	H = j
s:
	aW = m.G1
	ah = 0
	if base.B2i32(aW == ah)|base.B2i32(h == ah) != 0 {
		goto t
	}
	I = H
u:
	aZ = m.G1
	if aZ == 0 {
		l = I
		goto b
	}
	ai = I
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	K = ai
x:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	X = K
z:
	bH = m.G1
	if bH == 0 {
		l = X
		goto b
	}
	d = X
a:
	bI = m.G1
	if bI != 0 {
		goto A
	}
	u = i + 12
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	ab = u
D:
	ce = m.G1
	if ce == 0 {
		goto E
	}
	y = d
F:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	au = y
H:
	l = au
b:
	cj = m.G1
	if cj == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 16
	az = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aA
	b = aD
	ac = aB
	ad = aC
	goto i
c:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = B
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = c
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	h = aK
	goto k
l:
	aM = m.G0
	E = aM - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = b
	F = base.B2i32(e&b&1 == 0)
	i = E
	goto m
n:
	if F != 0 {
		goto f
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if aO&1 != 0 {
		goto f
	}
	if b < e {
		l = 1
		goto b
	}
	if e < b {
		goto J
	}
	ae = 0
K:
	l = ae
	goto b
f:
	o = base.B2i32(e == 0)
	goto o
J:
	ae = -1
	goto K
p:
	if o != 0 {
		d = o
		goto a
	}
	af = e & 3
	if af != 0 {
		d = af
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	j = aQ&31 - 4
	goto q
r:
	switch j {
	case 0:
		ai = j
		goto v
	case 1:
	default:
		d = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aS = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != aS {
		d = f
		goto a
	}
	if b == 0 {
		d = f
		goto a
	}
	if b&3 != 0 {
		d = f
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)))
	if aT&31 != 5 {
		d = f
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aU = base.B2i32(ag != f)
	if ag != f {
		d = aU
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	G = aV & 4
	if G != 0 {
		d = G
		goto a
	}
	H = G
	goto s
t:
	m.StepsLeft = c - 1
	aX = Fn9631(m, e, b)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		z = b
		A = H
		B = 0
		goto c
	}
	I = aX
	goto u
w:
	a1 = base.B2i32(b == 0)
	if b == 0 {
		d = a1
		goto a
	}
	aj = b & 3
	if aj != 0 {
		d = aj
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	a2 = base.B2i32(ak&31 != 4)
	if ak&31 != 4 {
		d = a2
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	J = a3 & 2
	if J != 0 {
		d = J
		goto a
	}
	K = J
	goto x
y:
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	k = e
	q = b
	N = L
	O = L
M:
	be = m.G1
	if be == 2 {
		goto N
	}
	r = L
O:
	bl = m.G1
	al = 0
	if base.B2i32(bl == al)|base.B2i32(r == al) != 0 {
		goto P
	}
	g = N
Q:
	bo = m.G1
	if bo != 0 {
		goto R
	}
	s = base.B2i32(g == 2)
S:
	bp = m.G1
	if bp == 0 {
		goto T
	}
	P = k
U:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 1) != 0 {
		goto V
	}
	Q = P
W:
	bt = m.G1
	if bt == 0 {
		goto X
	}
	R = Q
Y:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 2) != 0 {
		goto Z
	}
aa:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = 1
	bG = m.G1
	if bG == ap {
		z = b
		A = K
		B = ap
		goto c
	}
	X = W
	goto z
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	k = ba
	q = bd
	N = bb
	O = bc
	goto M
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = V
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(t))) = S
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = U
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	W = 0
	goto d
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	r = bk
	goto O
P:
	m.StepsLeft = c - 1
	bm = Fn7420(m, k, q)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		S = k
		T = N
		U = O
		V = 0
		goto e
	}
	g = bm
	goto Q
R:
	s = O
	goto S
T:
	if s != 0 {
		R = k
		goto Y
	}
	am = 0
	an = base.B2i32(g&1 == am)
	if an != am {
		P = an
		goto U
	}
	W = g >> 1
	goto d
V:
	m.StepsLeft = c - 1
	br = Fn7421(m, g)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bs = m.G1
	if bs == ao {
		S = P
		T = g
		U = s
		V = ao
		goto e
	}
	Q = br
	goto W
X:
	W = Q
	goto d
Z:
	m.StepsLeft = c - 1
	Fn4470(m, R, q, 25239939)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		S = R
		T = g
		U = s
		V = 2
		goto e
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	u = b
	goto B
C:
	bK = m.G1
	if bK == 2 {
		goto ac
	}
	w = e
	Y = 135
	Z = 1
	aa = u
ad:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto ae
	}
	aq = 0
af:
	if base.B2i32(bT == 0)|base.B2i32(aq == 0) != 0 {
		goto ag
	}
	as = w
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		z = u
		A = d
		B = 2
		goto c
	}
	ab = at
	goto D
ac:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bP
	Y = bQ
	Z = bR
	aa = bS
	goto ad
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	at = 0
	goto g
ae:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto af
ag:
	ar = 1
	m.StepsLeft = c - 1
	b1 = Fn10881(m, w, Y, Z, aa, ar)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == ar {
		goto aj
	}
	as = b1
	goto ah
ai:
	at = as
	goto g
E:
	cf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	y = cf
	goto F
G:
	m.StepsLeft = c - 1
	ch = Fn4203(m, ab, e, y)
	a = m.M
	c = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		z = ab
		A = y
		B = 3
		goto c
	}
	au = ch
	goto H
I:
	m.G0 = i + 16
	m.StepsLeft = c
	return l
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var a6, f, F, G, ab, a7, a8, ac, H, ad, ae, af, l, ag, a9, ah int32
	var s, ai, aj, t, ba, ak, u, al, am, v, bb, I, w, an, ao, x int32
	var bc, ap, aq, c, d, h, bd, A, J, be, ar, as, at, au, K, L int32
	var B, n, o, C, av, bf, aw, ax, N, ay, az, O, bg, g, y, bh int32
	var bi, bj, bk, P, i, aA, bl, bm, aB, aC, aD, bn, D, Q, bo, bp int32
	var aE, aF, aG, aH, aI, aJ, bq, E, R, br, bs, aK, aL, aM, j, S int32
	var k, aN, T, aO, U, V, aP, bt, W, aQ, aR, X, p, q, bu, r int32
	var aS, bv, bw, aT, bx, aU, aV, aW, aX, aY, by, z, aZ, bz, Y, Z int32
	var a0, bA, bB, a1, aa, a2, a3, bC, bD, a4, a5, e int32
	a6 = m.G0
	f = a6 - 1024
	m.G0 = f
	if l3 < l1 {
		goto m
	}
	if l1 == l3 {
		goto n
	}
	if l1 <= 0 {
		goto o
	}
	if l1 == 1 {
		goto p
	}
	az = *(*int32)(unsafe.Add(b, uint32(l4+12)))
	if az != 1 {
		goto q
	}
	if uint32(l1) <= 4 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(b, _consts[74]))
	if bl != l4 {
		goto e
	}
	m.StepsLeft = a - 1
	bm = Fn8721(m, l0, l1, l2, l3)
	b = m.M
	a = m.StepsLeft
	e = bm
a:
	m.G0 = f + 1024
	m.StepsLeft = a
	return e
m:
	e = -1
	goto a
n:
	if l1 != 0 {
		goto s
	}
t:
	ae = 0
u:
	if ae != 0 {
		goto v
	}
	af = 0
w:
	e = af
	goto a
s:
	F = l0
	G = l2
	ab = l1
x:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	ac = a7 - a8
	if ac != 0 {
		ae = ac
		goto u
	}
	H = 1
	ad = ab - H
	if ad != 0 {
		F = F + H
		G = G + H
		ab = ad
		goto x
	}
	goto t
v:
	af = -1
	goto w
o:
	e = 0
	goto a
p:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	ag = 0
	if l2&3 == ag {
		goto f
	}
	if l3 == 0 {
		goto f
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(l2))))
	if a9 == l&255 {
		goto y
	}
	ah = 1
	s = l3 - ah
	ai = 0
	aj = base.B2i32(s != ai)
	t = l2 + ah
	if t&3 == ai {
		c = t
		d = s
		h = aj
		goto b
	}
	if s == 0 {
		c = t
		d = s
		h = aj
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if ba == l&255 {
		n = t
		o = s
		goto d
	}
	ak = 2
	u = l3 - ak
	al = 0
	am = base.B2i32(u != al)
	v = l2 + ak
	if v&3 == al {
		c = v
		d = u
		h = am
		goto b
	}
	if u == 0 {
		c = v
		d = u
		h = am
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	if bb == l&255 {
		n = v
		o = u
		goto d
	}
	I = 3
	w = l3 - I
	an = 0
	ao = base.B2i32(w != an)
	x = l2 + I
	if x&I == an {
		c = x
		d = w
		h = ao
		goto b
	}
	if w == 0 {
		c = x
		d = w
		h = ao
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(x))))
	if bc == l&255 {
		n = x
		o = w
		goto d
	}
	ap = 4
	aq = l3 - ap
	c = l2 + ap
	d = aq
	h = base.B2i32(aq != 0)
b:
	if h == 0 {
		goto g
	}
	bd = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if bd == l&255 {
		L = c
		B = d
		goto h
	}
	if uint32(d) < 4 {
		L = c
		B = d
		goto h
	}
	A = c
	J = d
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	be = *(*int32)(unsafe.Add(b, uint32(A)))
	ar = be ^ l&255*16843009
	as = -2139062144
	if (16843008-ar|ar)&as != as {
		n = A
		o = J
		goto d
	}
	at = 4
	au = A + at
	K = J - at
	if 3 < uint32(K) {
		A = au
		J = K
		goto z
	}
	L = au
	B = K
h:
	if B == 0 {
		goto g
	}
	n = L
	o = B
d:
	C = n
	av = o
A:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if l&255 == bf {
		goto B
	}
	aw = 1
	ax = av - aw
	if ax != 0 {
		C = C + aw
		av = ax
		goto A
	}
g:
	N = 0
C:
	if N != 0 {
		goto D
	}
	ay = -1
E:
	e = ay
	goto a
f:
	c = l2
	d = l3
	h = base.B2i32(l3 != ag)
	goto b
y:
	n = l2
	o = l3
	goto d
B:
	N = C
	goto C
D:
	ay = N - l2
	goto E
e:
	j = l1 + 1
	S = -1024
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = S + f
	*(*int32)(unsafe.Add(b, uint32(k+1052))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1048))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1044))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1040))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1036))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1032))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1028))) = j
	*(*int32)(unsafe.Add(b, uint32(k+1024))) = j
	aN = S + 32
	if aN != 0 {
		S = aN
		goto F
	}
	T = l0 + l1
	if uint32(T) <= uint32(l0) {
		goto i
	}
	aO = l1 & 3
	if aO != 0 {
		goto G
	}
	X = l0
H:
	if uint32(l1) < 4 {
		goto i
	}
	p = X
	q = T - X
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	r = 2
	*(*int32)(unsafe.Add(b, uint32(f+bu<<(uint(r)%32)))) = q
	aS = 1
	bv = int32(*(*uint8)(unsafe.Add(b, uint32(p+aS))))
	*(*int32)(unsafe.Add(b, uint32(f+bv<<(uint(r)%32)))) = q - aS
	bw = int32(*(*uint8)(unsafe.Add(b, uint32(p+r))))
	*(*int32)(unsafe.Add(b, uint32(f+bw<<(uint(r)%32)))) = q - r
	aT = 3
	bx = int32(*(*uint8)(unsafe.Add(b, uint32(p+aT))))
	*(*int32)(unsafe.Add(b, uint32(f+bx<<(uint(r)%32)))) = q - aT
	aU = 4
	aV = p + aU
	if aV != T {
		p = aV
		q = q - aU
		goto I
	}
i:
	aW = -1
	aX = l1 + l2
	aY = l2 + l3
	if uint32(aY) < uint32(aX) {
		e = aW
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	z = l2
	aZ = aX
J:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bz = int32(*(*uint8)(unsafe.Add(b, uint32(z))))
	if by != bz {
		goto j
	}
	if l1 != 0 {
		goto K
	}
k:
	a3 = 0
L:
	if a3 != 0 {
		goto j
	}
	e = z - l2
	goto a
M:
	aH = 0
	aI = l3 - l1
	if aH <= aI {
		goto N
	}
O:
	aM = -1
P:
	e = aM
	goto a
Q:
	aB = 0
	aC = l3 - l1
	if aB <= aC {
		goto R
	}
S:
	aG = -1
T:
	e = aG
	goto a
q:
	switch az - 2 {
	case 0:
		goto Q
	default:
		goto e
	case 2:
		goto M
	}
r:
	O = 0
	if l1 == O {
		goto U
	}
	if uint32(l3) < uint32(l1) {
		P = O
		goto l
	}
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	m.StepsLeft = a - 1
	g = Fn12673(m, l2, bg, l3)
	b = m.M
	a = m.StepsLeft
	if l1 == 1 {
		goto V
	}
	if g == 0 {
		goto W
	}
	y = l2 - g + l3
	if uint32(y) < uint32(l1) {
		P = O
		goto l
	}
	switch l1 - 2 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	m.StepsLeft = a - 1
	bk = Fn12678(m, g, y+g, l0, l1)
	b = m.M
	a = m.StepsLeft
	P = bk
l:
	i = P
c:
	if i != 0 {
		goto aa
	}
	aA = -1
ab:
	e = aA
	goto a
U:
	i = l2
	goto c
V:
	i = g
	goto c
W:
	i = g
	goto c
Z:
	m.StepsLeft = a - 1
	bj = Fn12677(m, g, y, l0)
	b = m.M
	a = m.StepsLeft
	i = bj
	goto c
Y:
	m.StepsLeft = a - 1
	bi = Fn12676(m, g, y, l0)
	b = m.M
	a = m.StepsLeft
	i = bi
	goto c
X:
	m.StepsLeft = a - 1
	bh = Fn12675(m, g, y, l0)
	b = m.M
	a = m.StepsLeft
	i = bh
	goto c
aa:
	aA = i - l2
	goto ab
R:
	aD = 1
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	D = l2
	Q = aB
ac:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if bn != bo {
		goto ad
	}
	m.StepsLeft = a - 1
	bp = Fn12340(m, l0+aD, D+1, l1-aD)
	b = m.M
	a = m.StepsLeft
	if bp == 0 {
		aG = 0 - Q
		goto T
	}
ad:
	aE = 2
	aF = Q - aE
	if 1 < aC+2+aF {
		D = D + aE
		Q = aF
		goto ac
	}
	goto S
N:
	aJ = 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	E = l2
	R = aH
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	br = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if bq != br {
		goto af
	}
	m.StepsLeft = a - 1
	bs = Fn12340(m, l0+aJ, E+1, l1-aJ)
	b = m.M
	a = m.StepsLeft
	if bs == 0 {
		aM = 0 - R
		goto P
	}
af:
	aK = 4
	aL = R - aK
	if 3 < aI+4+aL {
		E = E + aK
		R = aL
		goto ae
	}
	goto O
G:
	U = l0
	V = l1
	aP = aO
ag:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(U))))
	*(*int32)(unsafe.Add(b, uint32(f+bt<<2))) = V
	W = 1
	aQ = U + W
	aR = aP - W
	if aR != 0 {
		U = aQ
		V = V - W
		aP = aR
		goto ag
	}
	X = aQ
	goto H
ah:
	e = aW
	goto a
j:
	bC = int32(*(*uint8)(unsafe.Add(b, uint32(aZ))))
	bD = *(*int32)(unsafe.Add(b, uint32(f+bC<<2)))
	a4 = z + bD
	a5 = a4 + l1
	if uint32(a5) <= uint32(aY) {
		z = a4
		aZ = a5
		goto J
	}
	goto ah
K:
	Y = l0
	Z = z
	a0 = l1
ai:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bA = int32(*(*uint8)(unsafe.Add(b, uint32(Y))))
	bB = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	a1 = bA - bB
	if a1 != 0 {
		a3 = a1
		goto L
	}
	aa = 1
	a2 = a0 - aa
	if a2 != 0 {
		Y = Y + aa
		Z = Z + aa
		a0 = a2
		goto ai
	}
	goto k
	goto k
}
func Fn9149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, y, z, A, B, C, D, Z, E, F, G, h, aE, aF, aG int32
	var aH, aI, aJ, aK, p, aL, aM, q, aN, aa, H, aO, aP, aQ, aR, aS int32
	var j, aT, aU, aV, aW, aX, I, J, r, ab, ac, aY, aZ, a0, a1, a2 int32
	var a3, a4, ad, a5, a6, K, ae, a7, a8, a9, L, N, ba, af, bb, bc int32
	var ag, bd, be, bf, bg, bh, bi, bj, k, bk, bl, bm, ah, bn, d, bo int32
	var O, bp, ai, bq, l, aj, i, n, o, br, bs, ak, al, P, s, t int32
	var bt, u, Q, R, bu, am, bv, bw, an, bx, by, f, v, w, x, bz int32
	var bA, bB, S, T, U, V, W, X, bC, bD, bE, bF, bG, bH, e, bI int32
	var bJ, bK int32
	var Y int64
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	y = l0
	z = l1
	A = l2
	B = l3
	C = l4
	D = l5
	Z = g
	E = g
	F = g
	G = g
	h = g
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	p = g
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	q = Z
i:
	aN = m.G1
	aa = 0
	if base.B2i32(aN == aa)|base.B2i32(p == aa) != 0 {
		goto j
	}
	d = E
k:
	bo = m.G1
	if bo == 0 {
		goto l
	}
	i = q
	n = F
	o = G
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	P = i
	s = o
	t = h
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	R = P
q:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	an = R
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	v = an
	w = s
	x = t
a:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 2) != 0 {
		goto w
	}
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 44
	as = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = at
	z = aD
	A = au
	B = av
	C = aw
	D = ax
	Z = ay
	E = az
	F = aA
	G = aB
	h = aC
	goto e
b:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = X
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 44
	m.StepsLeft = b
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto g
h:
	aM = *(*int32)(unsafe.Add(a, _consts[75]))
	q = aM
	goto i
j:
	H = 0
	aO = m.G1
	if aO == 2 {
		goto z
	}
	I = q
	J = 28
	r = 27862396
	ab = H
	ac = H
A:
	aY = m.G1
	if aY == 2 {
		goto B
	}
	ad = H
C:
	a5 = m.G1
	if a5 == 0 {
		goto D
	}
	L = ab
	N = ac
E:
	ba = m.G1
	af = 0
	if base.B2i32(ba == af)|base.B2i32(ad == af) != 0 {
		goto F
	}
	ag = r
G:
	bd = m.G1
	if bd == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		S = q
		T = E
		U = F
		V = G
		W = h
		X = 0
		goto b
	}
	d = ah
	goto k
z:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 20
	aS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	I = aT
	J = aU
	r = aV
	ab = aX
	ac = aW
	goto A
I:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	ah = 0
	goto c
B:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ad = a4
	goto C
D:
	a6 = m.G0
	K = a6 - 16
	m.G0 = K
	m.StepsLeft = b - 1
	ae = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	a7 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+328)))
	L = a9
	N = K
	goto E
F:
	m.StepsLeft = b - 1
	bb = Fn5627(m, L, I, J, r)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto I
	}
	ag = bb
	goto G
H:
	m.G0 = N + 16
	ah = ag
	goto c
l:
	O = d + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	ai = bp & 1
	if ai == 0 {
		goto J
	}
	l = O
K:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l))) = Y
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(l+24))) = aj
	i = base.B2i32(d == aj)
	n = O
	o = ai
	goto m
J:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	l = bq
	goto K
n:
	if i != 0 {
		v = i
		w = o
		x = h
		goto a
	}
	if d&3 != 0 {
		v = i
		w = o
		x = h
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 12 {
		v = i
		w = o
		x = h
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d+16)))
	al = ak & -2
	P = al
	s = al
	t = ak
	goto o
p:
	u = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27862396 {
		an = u
		goto u
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if Q != 0 {
		u = Q
		goto L
	}
	R = Q
	goto q
r:
	m.StepsLeft = b - 1
	Fn5090(m, s, 27862396)
	a = m.M
	b = m.StepsLeft
	am = 1
	bv = m.G1
	if bv == am {
		S = R
		T = d
		U = n
		V = s
		W = t
		X = am
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if t&1 == 0 {
		goto M
	}
	f = n
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	*(*int32)(unsafe.Add(a, uint32(f+20))) = D
	*(*int32)(unsafe.Add(a, uint32(f+16))) = C
	*(*int32)(unsafe.Add(a, uint32(f+12))) = B
	*(*int32)(unsafe.Add(a, uint32(f+8))) = A
	*(*int32)(unsafe.Add(a, uint32(f+4))) = z
	m.StepsLeft = b
	return d
M:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	f = by
	goto N
w:
	m.StepsLeft = b - 1
	Fn5091(m, d, 25231652)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		S = v
		T = d
		U = n
		V = w
		W = x
		X = 2
		goto b
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9230(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, an, ao, ap, aq, ar, r, as, at, au, av, aw, c, d, A, O int32
	var e, ax, ay, az, aA, aB, aC, aD, f, aE, o, aF, B, C, D, aG int32
	var P, aH, Q, aI, aJ, aK, R, p, aL, s, aM, S, T, G, g, h int32
	var aN, E, H, I, aO, U, aP, aQ, V, aR, W, aS, X, q, aT, aU int32
	var aV, t, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4, aa, a5, a6 int32
	var a7, a8, a9, ba, bb, ab, bc, bd, J, be, ac, ad, bf, bg, bh, bi int32
	var bj, bk, bl, ae, bm, bn, bo, bp, bq, br, bs, F, K, L, N, bt int32
	var bu, bv, af, ag, ah, ai, bw, u, v, w, x, bx, by, bz, aj, ak int32
	var al, am, bA, bB, bC, i, j, k, l, n, bD, bE, bF, bG, bH, bI int32
	var y, bJ, bK, bL int32
	_ = bu
	z = 0
	an = m.G1
	if an == 2 {
		goto c
	}
	c = l0
	d = l1
	A = z
	O = z
	e = z
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	f = z
f:
	aE = m.G1
	if aE != 0 {
		goto g
	}
	o = base.B2i32(c == 0)
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	C = A
	D = o
j:
	aG = m.G1
	if D != 0 {
		goto k
	}
	P = 1
l:
	if P != 0 {
		goto m
	}
	p = C
n:
	aL = m.G1
	if aL != 0 {
		goto o
	}
	s = base.B2i32(uint32(p) < 33554432)
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	G = p
	g = s
	h = e
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	I = G
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	V = I
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	q = V
z:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	t = d
B:
	aW = m.G1
	if t != 0 {
		goto C
	}
	Y = 1
D:
	if Y == 0 {
		af = t
		ag = q
		ah = g
		ai = h
		goto E
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	bs = m.G1
	if bs == 0 {
		goto H
	}
	F = t
	K = q
	L = g
	N = h
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	af = F
	ag = K
	ah = L
	ai = N
E:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	u = af
	v = ag
	w = ah
	x = ai
b:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	aj = u
	ak = v
	al = w
	am = x
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	at = *(*int32)(unsafe.Add(a, uint32(r)+8))
	au = *(*int32)(unsafe.Add(a, uint32(r)+12))
	av = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = as
	d = aw
	A = at
	O = au
	e = av
	goto d
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = n
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	m.StepsLeft = b
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	f = aD
	goto f
g:
	o = O
	goto h
i:
	if o != 0 {
		u = d
		v = A
		w = o
		x = e
		goto b
	}
	if c&3 != 0 {
		u = d
		v = A
		w = o
		x = e
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&2048 != 0 {
		u = d
		v = B
		w = o
		x = e
		goto b
	}
	C = B
	D = base.B2i32(B&16415 != 16389)
	goto j
k:
	P = aG
	goto l
m:
	aH = m.G1
	Q = 0
	if base.B2i32(aH == Q)|base.B2i32(f == Q) != 0 {
		goto T
	}
U:
	aJ = m.G1
	if aJ != 0 {
		goto V
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	R = aK
W:
	p = R
	goto n
T:
	m.StepsLeft = b - 1
	Fn9531(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = d
		j = C
		k = D
		l = e
		n = 0
		goto a
	}
	goto U
V:
	R = C
	goto W
o:
	s = D
	goto p
q:
	if s != 0 {
		F = d
		K = p
		L = s
		N = e
		goto I
	}
	if p&31 != 12 {
		aj = d
		ak = p
		al = s
		am = e
		goto P
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = S & -2
	G = T
	g = T
	h = S
	goto r
s:
	E = G
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27862460 {
		V = E
		goto x
	}
	H = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if H != 0 {
		E = H
		goto X
	}
	I = H
	goto t
u:
	m.StepsLeft = b - 1
	Fn5090(m, g, 27862460)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		i = d
		j = I
		k = g
		l = h
		n = U
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	W = c + 20
	if h&1 != 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aS
Z:
	q = X
	goto z
Y:
	X = W
	goto Z
A:
	m.StepsLeft = b - 1
	aU = Fn9444(m, q, d)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = d
		j = q
		k = g
		l = h
		n = 2
		goto a
	}
	t = aU
	goto B
C:
	Y = aW
	goto D
F:
	Z = 0
	aY = m.G1
	if aY == 2 {
		goto aa
	}
	aa = Z
ab:
	a5 = m.G1
	if a5 == 2 {
		goto ac
	}
	ab = Z
ad:
	bc = m.G1
	if bc == 0 {
		goto ae
	}
	J = aa
af:
	be = m.G1
	ac = 0
	if base.B2i32(be == ac)|base.B2i32(ab == ac) != 0 {
		goto ag
	}
ah:
	bg = m.G1
	if bg == 0 {
		goto ai
	}
aj:
	br = m.G1
	if br == 1 {
		i = t
		j = q
		k = g
		l = h
		n = 3
		goto a
	}
	goto G
aa:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	aa = a4
	goto ab
ak:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ae
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ae
	goto aj
ac:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = bb
	goto ad
ae:
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	J = bd
	goto af
ag:
	ad = 0
	m.StepsLeft = b - 1
	Fn5050(m, J, 25231235, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ak
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	m.StepsLeft = b - 1
	bu = Fn9212(m, c, F)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		i = F
		j = K
		k = L
		l = N
		n = 4
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return c
M:
	m.StepsLeft = b - 1
	Fn5194(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25185224)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		i = aj
		j = ak
		k = al
		l = am
		n = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9238(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aH, aI, aJ, aK, aL, w, aM, aN, aO, aP, r, ad, I, i, aQ int32
	var aR, aS, aT, aU, aV, aW, c, aX, aY, ae, J, af, aZ, a0, x, a1 int32
	var a2, K, ag, a3, ah, a4, a5, y, ai, aj, a6, ak, z, L, a7, al int32
	var A, a8, a9, ba, bb, bc, l, bd, be, bf, bg, bh, bi, B, N, O int32
	var P, Q, am, bj, bk, bl, bm, bn, bo, bp, an, bq, br, R, bs, ao int32
	var bt, bu, ap, bv, bw, bx, by, bz, bA, bB, n, bC, bD, bE, aq, bF int32
	var S, bG, o, T, p, bH, bI, ar, bJ, U, bK, bL, q, as, bM, bN int32
	var bO, V, bP, C, bQ, bR, bS, D, bT, bU, bV, j, bW, bX, at, au int32
	var av, bY, aw, ax, E, W, s, bZ, X, b0, b1, b2, b3, b4, t, b5 int32
	var b6, b7, b8, b9, Y, Z, F, ay, az, ca, cb, cc, cd, ce, cf, cg int32
	var aA, ch, ci, aa, aB, cj, ck, cl, ab, ac, cm, aC, cn, co, aD, cp int32
	var cq, cr, cs, ct, cu, cv, u, cw, cx, cy, aE, cz, k, cA, aF, cB int32
	var cC, aG, G, cD, cE, cF, cG, cH, cI, d, e, f, g, h, cJ, cK int32
	var cL, cM, cN, cO, H, cP, cQ, cR int32
	_ = cE
	v = 0
	aH = m.G1
	if aH == 2 {
		goto d
	}
	r = l0
	ad = v
	I = v
	i = v
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	c = v
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	x = ad
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	z = x
	L = I
k:
	a7 = m.G1
	al = 0
	if base.B2i32(a7 == al)|base.B2i32(c == al) != 0 {
		goto l
	}
	S = r
m:
	bG = m.G1
	if bG == 0 {
		goto n
	}
	o = S
	T = z
	p = L
o:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 1) != 0 {
		goto p
	}
	U = T
q:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto r
	}
	q = base.B2i32(U != 2)
s:
	if q != 0 {
		goto t
	}
	as = 1
u:
	if as != 0 {
		goto v
	}
	C = o
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
	D = C
y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 4) != 0 {
		goto z
	}
	j = q
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	E = D
	W = p
	s = i
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
	k = E
E:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	G = W
G:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 6) != 0 {
		goto H
	}
I:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(c == 7) != 0 {
		goto J
	}
K:
	cI = m.G1
	if cI == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 16
	aL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	r = aM
	ad = aP
	I = aN
	i = aO
	goto e
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = h
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = d
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	m.StepsLeft = b
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	c = aW
	goto g
h:
	aY = m.G0
	ae = 16
	J = aY - ae
	m.G0 = J
	m.StepsLeft = b - 1
	af = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	aZ = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	a0 = Fn10795(m, aZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = J + ae
	x = base.B2i32(a0 != 0)
	goto i
j:
	if x != 0 {
		o = r
		T = x
		p = I
		goto o
	}
	a2 = m.G0
	K = a2 - 16
	m.G0 = K
	m.StepsLeft = b - 1
	ag = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ag
	a3 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10819(m, a3)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto M
	}
	y = 0
N:
	m.G0 = K + 16
	ai = 0
	aj = base.B2i32(y&1 == ai)
	if aj == ai {
		goto O
	}
	m.StepsLeft = b - 1
	a6 = Fn9968(m, y)
	a = m.M
	b = m.StepsLeft
	ak = a6
P:
	z = ak
	L = aj
	goto k
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	y = a5
	goto N
O:
	ak = y<<8 | 14
	goto P
l:
	A = 0
	a8 = m.G1
	if a8 == 2 {
		goto Q
	}
	B = r
	N = z
	O = A
	P = A
	Q = 4394
	am = A
R:
	bj = m.G1
	if bj == 2 {
		goto S
	}
	an = A
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
	R = am
V:
	bs = m.G1
	ao = 0
	if base.B2i32(bs == ao)|base.B2i32(an == ao) != 0 {
		goto W
	}
	ap = B
X:
	bv = m.G1
	if bv == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bF = m.G1
	if bF == 1 {
		d = r
		e = z
		f = L
		g = i
		h = 0
		goto a
	}
	S = aq
	goto m
Q:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 24
	bc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	B = bd
	N = be
	O = bf
	P = bg
	Q = bh
	am = bi
	goto R
Z:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 24
	aq = 0
	goto b
S:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	an = bp
	goto T
U:
	m.StepsLeft = b - 1
	br = Fn5261(m)
	a = m.M
	b = m.StepsLeft
	R = br
	goto V
W:
	m.StepsLeft = b - 1
	bt = Fn4884(m, B, N, O, P, Q, R)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto Z
	}
	ap = bt
	goto X
Y:
	aq = ap
	goto b
n:
	m.StepsLeft = b
	return S
p:
	m.StepsLeft = b - 1
	bI = Fn8079(m)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bJ = m.G1
	if bJ == ar {
		d = o
		e = T
		f = p
		g = i
		h = ar
		goto a
	}
	U = bI
	goto q
r:
	q = U
	goto s
t:
	as = bK
	goto u
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(c == 2) != 0 {
		goto aa
	}
	V = o
ab:
	bP = m.G1
	if bP == 0 {
		goto ac
	}
	C = V
	goto w
aa:
	m.StepsLeft = b - 1
	bN = Fn9278(m, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		d = o
		e = q
		f = p
		g = i
		h = 2
		goto a
	}
	V = bN
	goto ab
ac:
	m.StepsLeft = b
	return V
x:
	m.StepsLeft = b - 1
	bR = Fn9231(m, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		d = C
		e = q
		f = p
		g = i
		h = 3
		goto a
	}
	D = bR
	goto y
z:
	m.StepsLeft = b - 1
	bU = Fn6016(m, D)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		d = D
		e = q
		f = p
		g = i
		h = 4
		goto a
	}
	j = bU
	goto A
B:
	bX = *(*int32)(unsafe.Add(a, _consts[76]))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if at&8192 != 0 {
		goto ad
	}
	av = j + 12
	bY = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = av
	ax = bY
ae:
	E = bX
	W = aw
	s = ax
	goto C
ad:
	au = int32(uint32(at) >> 15)
	aw = au
	ax = au & 127
	goto ae
D:
	X = 0
	b0 = m.G1
	if b0 == 2 {
		goto af
	}
	Y = E
	Z = 24
	F = 27862460
	ay = X
	az = X
ag:
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	aA = X
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	ab = ay
	ac = az
ak:
	cm = m.G1
	aC = 0
	if base.B2i32(cm == aC)|base.B2i32(aA == aC) != 0 {
		goto al
	}
	aD = F
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cz = m.G1
	if cz == 1 {
		d = E
		e = j
		f = W
		g = s
		h = 5
		goto a
	}
	k = aE
	goto E
af:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	Y = b5
	Z = b6
	F = b7
	ay = b9
	az = b8
	goto ag
ao:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = 0
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ab
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aE = 0
	goto c
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aA = cg
	goto ai
aj:
	ci = m.G0
	aa = ci - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	aB = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aB
	cj = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+328)))
	ab = cl
	ac = aa
	goto ak
al:
	m.StepsLeft = b - 1
	cn = Fn5627(m, ab, Y, Z, F)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ao
	}
	aD = cn
	goto am
an:
	m.G0 = ac + 16
	aE = aD
	goto c
F:
	aF = k + 20
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if cB&1 != 0 {
		goto ap
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cC
aq:
	G = aG
	goto G
ap:
	aG = aF
	goto aq
H:
	m.StepsLeft = b - 1
	cE = Fn9436(m, G, 27862532, s)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		d = k
		e = j
		f = G
		g = s
		h = 6
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn9270(m, k, j)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		d = k
		e = j
		f = G
		g = s
		h = 7
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return k
}
func Fn9529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, f, x, g, k, I, J, U, V, aE, aF, aG, aH, aI, aJ, aK int32
	var j, aL, aM, W, X, Y, u, l, aN, Z, y, h, aO, z, aP, aa int32
	var A, B, aQ, ab, ac, aR, aS, K, aT, i, n, o, aU, ad, aV, aW int32
	var ae, aX, aY, aZ, a0, a1, af, a2, a3, C, ag, a4, L, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, ah, bd, be, N, bf, ai, bg, bh, O, bi, bj int32
	var bk, bl, bm, bn, aj, bo, bp, bq, ak, br, D, bs, bt, bu, al, E int32
	var P, Q, R, bv, S, v, F, G, bw, bx, H, by, bz, bA, am, an int32
	var ao, ap, bB, bC, T, bD, bE, bF, p, q, r, s, t, bG, bH, bI int32
	var bJ, bK, bL, e, bM, bN, bO int32
	w = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	c = l0
	f = l1
	x = l2
	g = l3
	k = l4
	I = l5
	J = l6
	U = w
	V = w
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	j = w
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	Y = w
	u = U
	l = V
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	y = f
	h = l
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	A = y
	B = k
o:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(j == ab) != 0 {
		goto p
	}
	K = c
q:
	aT = m.G1
	if aT == 0 {
		E = K
		P = A
		Q = B
		R = h
		goto b
	}
	i = K
	n = A
	o = B
r:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	D = h
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
	al = i
x:
	E = al
	P = n
	Q = o
	R = D
b:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	S = E
	v = P
	F = Q
	G = R
c:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	H = S
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(j == 4) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	am = H
	an = v
	ao = F
	ap = G
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	T = am
G:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(j == 5) != 0 {
		goto H
	}
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = av
	f = aw
	x = ax
	g = ay
	k = az
	I = aA
	J = aB
	U = aD
	V = aC
	goto g
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 36
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto i
j:
	aM = m.G0
	W = aM - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Y = base.B2i32(f < 0-X)
	u = W
	l = X
	goto k
l:
	if Y != 0 {
		S = c
		v = f
		F = k
		G = l
		goto c
	}
	if l < f {
		S = c
		v = f
		F = k
		G = l
		goto c
	}
	Z = f >> 31 & l
	y = Z + f
	h = Z
	goto m
n:
	if k != 0 {
		i = c
		n = y
		o = k
		goto r
	}
	z = c + 12
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	aP = base.B2i32(g == 0)
	if g == 0 {
		E = c
		P = aP
		Q = z
		R = h
		goto b
	}
	aa = base.B2i32(g < 0)
	if g < 0 {
		am = c
		an = aa
		ao = z
		ap = h
		goto E
	}
	A = aa
	B = z
	goto o
p:
	ac = 0
	m.StepsLeft = b - 1
	aR = Fn9530(m, c, x, g, ac)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		p = c
		q = A
		r = B
		s = h
		t = ac
		goto a
	}
	K = aR
	goto q
s:
	m.StepsLeft = b - 1
	Fn9531(m, i)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		p = i
		q = n
		r = o
		s = h
		t = ad
		goto a
	}
	goto t
u:
	ae = 0
	aX = m.G1
	if aX == 2 {
		goto K
	}
	C = i
	ag = ae
L:
	a4 = m.G1
	if a4 != 0 {
		goto M
	}
	L = 0
N:
	a5 = m.G1
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	ah = ae
P:
	if base.B2i32(a5 == 0)|base.B2i32(ah == 0) != 0 {
		goto Q
	}
	N = C
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G1
	if br == 1 {
		p = i
		q = n
		r = o
		s = h
		t = 2
		goto a
	}
	D = ak
	goto v
T:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = L
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	ak = 0
	goto d
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	a3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	C = a2
	ag = a3
	goto L
M:
	L = ag
	goto N
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ah = bc
	goto P
Q:
	m.StepsLeft = b - 1
	bd = Fn4575(m, C)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto T
	}
	N = bd
	goto R
S:
	if N < 0 {
		O = L
		goto e
	}
	ai = N & 16777215
	bg = *(*int32)(unsafe.Add(a, _consts[59]))
	if bg <= ai {
		O = 0
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[60])))
	O = bh
e:
	ak = O
	goto d
w:
	m.StepsLeft = b - 1
	bt = Fn9526(m, i, n, x, g, o, D, I, J)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		p = i
		q = n
		r = o
		s = D
		t = 3
		goto a
	}
	al = bt
	goto x
y:
	m.G0 = u + 16
	m.StepsLeft = b
	return E
z:
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	bx = *(*int32)(unsafe.Add(a, _consts[66]))
	H = bx
	goto A
B:
	m.StepsLeft = b - 1
	Fn5050(m, H, 25249819, u)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		p = H
		q = v
		r = F
		s = G
		t = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bC = *(*int32)(unsafe.Add(a, _consts[12]))
	T = bC
	goto G
H:
	m.StepsLeft = b - 1
	Fn5050(m, T, 25356898, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		p = T
		q = an
		r = ao
		s = ap
		t = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, aA, aB, aC, aD, aE, r, aF, aG, aH, aI, aJ, l, d, c, U int32
	var V, aK, aL, aM, aN, aO, aP, aQ, e, aR, W, f, x, aS, y, aT int32
	var X, Y, Z, H, I, aU, aa, aV, o, p, aW, aX, aY, aZ, a0, a1 int32
	var a2, a3, s, a4, a5, a6, a7, a8, a9, ba, ab, bb, bc, bd, J, be int32
	var ac, ad, bf, bg, bh, bi, bj, bk, bl, ae, bm, bn, bo, bp, bq, af int32
	var br, bs, ag, bt, bu, bv, bw, bx, by, bz, n, bA, bB, bC, bD, bE int32
	var bF, bG, K, bH, L, bI, bJ, ah, ai, aj, N, bK, ak, bL, bM, bN int32
	var al, bO, bP, am, bQ, bR, bS, bT, bU, an, bV, bW, bX, bY, bZ, b0 int32
	var ao, t, b1, z, b2, b3, A, b4, b5, b6, ap, b7, u, b8, O, b9 int32
	var ca, B, cb, P, cc, cd, q, ce, cf, cg, ch, ci, cj, aq, ck, cl int32
	var Q, C, cm, cn, co, cp, cq, cr, cs, R, ct, ar, cu, cv, S, cw int32
	var cx, as, cy, at, au, cz, cA, cB, cC, cD, cE, av, cF, cG, cH, cI int32
	var D, v, aw, cJ, cK, E, cL, cM, cN, F, cO, ax, T, ay, az, cP int32
	var cQ, cR, cS, g, h, i, j, k, cT, cU, cV, cW, cX, cY, w, cZ int32
	var c0, c1 int32
	_, _ = cx, cQ
	G = 0
	aA = m.G1
	if aA == 2 {
		goto j
	}
	l = l0
	d = l1
	c = l2
	U = G
	V = G
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	e = G
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	f = U
	x = V
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	y = x
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	H = f
	I = y
s:
	aU = m.G1
	aa = 0
	if base.B2i32(aU == aa)|base.B2i32(e == aa) != 0 {
		goto t
	}
u:
	o = H
	p = I
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	ao = o
	t = p
z:
	b1 = m.G1
	if b1 != 0 {
		goto A
	}
	z = base.B2i32(l != 1)
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	A = l
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	ap = A
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	u = ap
H:
	b8 = m.G1
	if b8 != 0 {
		goto I
	}
	O = base.B2i32(u < 2)
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	B = O
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	q = B
N:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	D = u
	v = d
	aw = t
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	E = aw
S:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	F = E
U:
	cO = m.G1
	if cO == 0 {
		goto V
	}
	ay = D
	az = v
W:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
e:
	cS = m.G1
	if cS == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l = aF
	d = aJ
	c = aG
	U = aH
	V = aI
	goto k
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = k
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 20
	m.StepsLeft = b
	return 0
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	e = aQ
	goto m
n:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	f = W
	x = base.B2i32(W&542720 == 0)
	goto o
p:
	if x != 0 {
		ao = f
		t = x
		goto z
	}
	y = base.B2i32(c == 0)
	goto q
r:
	if y != 0 {
		o = f
		p = y
		goto c
	}
	X = c & 3
	if X != 0 {
		o = f
		p = X
		goto c
	}
	Y = base.B2i32(f&16415 != 16389)
	if f&16415 != 16389 {
		o = f
		p = Y
		goto c
	}
	Z = f & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	H = Z
	I = Y
	goto s
t:
	m.StepsLeft = b - 1
	Fn5196(m, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = l
		h = d
		i = H
		j = I
		k = 0
		goto a
	}
	goto u
v:
	aX = m.G1
	if aX == 2 {
		goto Z
	}
	s = c
aa:
	a4 = m.G1
	if a4 == 2 {
		goto ab
	}
	ab = 0
ac:
	bb = m.G1
	if bb == 0 {
		goto ad
	}
	J = s
ae:
	be = m.G1
	ac = 0
	if base.B2i32(be == ac)|base.B2i32(ab == ac) != 0 {
		goto af
	}
ag:
	bg = m.G1
	if bg == 0 {
		goto ah
	}
b:
	af = 1
	br = m.G1
	if br == af {
		g = l
		h = d
		i = o
		j = p
		k = af
		goto a
	}
	goto w
Z:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	s = a3
	goto aa
ai:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + ae
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = J
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ae
	goto b
ab:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ab = ba
	goto ac
ad:
	if s == 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	if bc&8 == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, _consts[27]))
	J = bd
	goto ae
af:
	ad = 0
	m.StepsLeft = b - 1
	Fn5050(m, J, 25291438, ad)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto ai
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ag = 0
	bt = m.G1
	if bt == 2 {
		goto aj
	}
	n = c
ak:
	bA = m.G1
	if bA == 2 {
		goto al
	}
	K = ag
am:
	bH = m.G1
	if bH != 0 {
		goto an
	}
	L = base.B2i32(n == 0)
ao:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto ap
	}
	if L != 0 {
		goto d
	}
	if n&3 != 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if ah&2048 != 0 {
		goto d
	}
	ai = base.B2i32(ah&16415 != 16389)
aq:
	if ai != 0 {
		goto ar
	}
	aj = 1
as:
	N = 0
	bK = m.G1
	if base.B2i32(bK == N)|base.B2i32(K == N) != 0 {
		goto at
	}
	ak = N
au:
	if ak != 0 {
		goto av
	}
aw:
	bM = m.G1
	if bM == 0 {
		goto f
	}
d:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(K == 1) != 0 {
		goto ax
	}
ay:
	bP = m.G1
	if bP == 0 {
		goto az
	}
f:
	b0 = m.G1
	if b0 == 1 {
		g = l
		h = d
		i = o
		j = p
		k = 2
		goto a
	}
	goto y
aj:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = bz
	goto ak
g:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = am
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + an
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = n
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + an
	goto f
al:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto am
an:
	L = ag
	goto ao
ap:
	ai = L
	goto aq
ar:
	aj = bI
	goto as
at:
	ak = aj
	goto au
av:
	m.StepsLeft = b - 1
	Fn9531(m, n)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		am = 0
		goto g
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5194(m, n)
	a = m.M
	b = m.StepsLeft
	al = 1
	bO = m.G1
	if bO == al {
		am = al
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	z = ao
	goto B
C:
	if z != 0 {
		u = l
		goto H
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	A = b3
	goto D
E:
	m.StepsLeft = b - 1
	b5 = Fn9626(m, c, A)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		g = A
		h = d
		i = z
		j = t
		k = 3
		goto a
	}
	ap = b5
	goto F
G:
	m.StepsLeft = b
	return c
I:
	O = z
	goto J
K:
	if O != 0 {
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, _consts[77]))
	B = ca
	goto L
M:
	P = 0
	m.StepsLeft = b - 1
	cc = Fn9487(m, P, P, P, B)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		g = u
		h = d
		i = B
		j = t
		k = 4
		goto a
	}
	q = cc
	goto N
O:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	Q = q
	C = c
aB:
	cm = m.G1
	if cm == 2 {
		goto aC
	}
	R = 0
aD:
	ct = m.G1
	ar = 0
	if base.B2i32(ct == ar)|base.B2i32(R == ar) != 0 {
		goto aE
	}
	S = C
aF:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(R == 1) != 0 {
		goto aG
	}
h:
	cI = m.G1
	if cI == 1 {
		g = u
		h = d
		i = q
		j = t
		k = 5
		goto a
	}
	goto P
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	cl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	Q = ck
	C = cl
	goto aB
i:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = au
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	goto h
aC:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	R = cs
	goto aD
aE:
	m.StepsLeft = b - 1
	cu = Fn4575(m, C)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		at = C
		au = 0
		goto i
	}
	S = cu
	goto aF
aG:
	m.StepsLeft = b - 1
	cx = Fn4607(m, Q, S)
	a = m.M
	b = m.StepsLeft
	as = 1
	cy = m.G1
	if cy == as {
		at = S
		au = as
		goto i
	}
	goto h
R:
	cK = *(*int32)(unsafe.Add(a, uint32(v)))
	E = cK
	goto S
T:
	m.StepsLeft = b - 1
	cM = Fn9626(m, q, E)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		g = D
		h = v
		i = q
		j = E
		k = 6
		goto a
	}
	F = cM
	goto U
V:
	ax = v + 4
	T = D - 1
	if T != 0 {
		D = T
		v = ax
		aw = F
		goto Q
	}
	ay = T
	az = ax
	goto W
X:
	m.StepsLeft = b - 1
	cQ = Fn9621(m, c, F)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		g = ay
		h = az
		i = q
		j = F
		k = 7
		goto a
	}
	goto e
Y:
	m.StepsLeft = b
	return c
}
func Fn9887(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aT, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, a3, s, af, G int32
	var H, ag, w, a4, a5, a6, a7, a8, a9, ba, f, bb, ah, ai, I, u int32
	var bc, aj, J, bd, be, bf, bg, bh, ak, bi, bj, al, K, bk, bl, bm int32
	var bn, bo, bp, bq, L, br, bs, x, bt, am, bu, bv, d, bw, bx, N int32
	var by, bz, an, bA, bB, bC, ao, ap, aq, bD, bE, bF, bG, bH, bI, ar int32
	var bJ, bK, bL, as, bM, c, bN, at, au, O, y, bO, av, g, i, P int32
	var z, bP, Q, bQ, bR, bS, bT, bU, R, bV, bW, bX, v, aw, ax, bY int32
	var bZ, b0, b1, b2, b3, b4, ay, b5, b6, b7, S, T, b8, az, b9, ca int32
	var aA, cb, cc, cd, ce, cf, cg, ch, U, ci, cj, ck, aB, aC, cl, h int32
	var cm, cn, co, cp, cq, cr, aD, cs, ct, A, V, cu, cv, cw, cx, cy int32
	var cz, cA, cB, aE, aF, cC, cD, aG, cE, aH, cF, cG, cH, cI, cJ, cK int32
	var aI, cL, cM, cN, aJ, cO, W, cP, X, B, cQ, cR, cS, aK, cT, Y int32
	var aL, aM, aN, Z, aa, C, D, cU, cV, cW, e, cX, aO, E, cY, aP int32
	var cZ, ab, ac, c0, c1, F, c2, aQ, ad, aR, aS, c3, c4, ae, c5, c6 int32
	var c7, j, k, l, n, o, p, c8, c9, da, db, dc, dd, t, de, df int32
	var dg int32
	_ = bz
	q = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	s = l0
	af = q
	G = q
	H = q
	ag = q
	w = q
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	f = q
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	I = af
	u = ag
l:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(f == aj) != 0 {
		goto m
	}
	c = H
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	O = I
	y = G
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	av = s
r:
	g = av
	i = O
	P = y
	z = w
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	h = P
u:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	W = z
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	B = W
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
	aK = i
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
	aM = g
	aN = aK
C:
	Z = aM
	aa = aN
	C = h
	D = B
D:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	e = aa
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	E = Z
H:
	cY = m.G1
	if cY == 0 {
		goto I
	}
	ac = E
J:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
L:
	F = ac
b:
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	aQ = F
	ad = e
	aR = C
	aS = D
N:
	c3 = m.G1
	if c3 == 0 {
		goto O
	}
	ae = aQ
P:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 6) != 0 {
		goto Q
	}
R:
	c7 = m.G1
	if c7 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = aY
	af = a3
	G = aZ
	H = a0
	ag = a1
	w = a2
	goto h
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = p
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = o
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto j
k:
	ah = m.G0
	ai = ah - 16
	m.G0 = ai
	I = ah
	u = ai
	goto l
m:
	J = 0
	bd = m.G1
	if bd == 2 {
		goto T
	}
	al = J
	K = J
U:
	bk = m.G1
	if bk == 2 {
		goto V
	}
	L = J
W:
	br = m.G1
	if br == 0 {
		goto X
	}
	x = al
Y:
	bt = m.G1
	am = 0
	if base.B2i32(bt == am)|base.B2i32(L == am) != 0 {
		goto Z
	}
	d = x
aa:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
	N = K
ac:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(L == 1) != 0 {
		goto ad
	}
ae:
	bB = m.G1
	if bB == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bM = m.G1
	if bM == 1 {
		j = s
		k = I
		l = G
		n = H
		o = w
		p = 0
		goto a
	}
	c = as
	goto n
T:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = bi
	K = bj
	goto U
d:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aq
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	as = 0
	goto c
V:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	L = bq
	goto W
X:
	bs = *(*int32)(unsafe.Add(a, _consts[13]))
	x = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	bu = Fn5616(m, x, 8, 40)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		ao = x
		ap = K
		aq = 0
		goto d
	}
	d = bu
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bx | 16777216
	N = d + 16
	goto ac
ad:
	m.StepsLeft = b - 1
	bz = Fn9381(m, N, 27749872, 0)
	a = m.M
	b = m.StepsLeft
	an = 1
	bA = m.G1
	if bA == an {
		ao = d
		ap = N
		aq = an
		goto d
	}
	goto ae
af:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bC | 32768
	m.StepsLeft = b - 1
	Fn5622(m, d)
	a = m.M
	b = m.StepsLeft
	as = d
	goto c
o:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = at
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	O = au
	y = base.B2i32(au == at)
	goto p
q:
	if y != 0 {
		Z = s
		aa = O
		C = y
		D = w
		goto D
	}
	av = s + 4
	goto r
t:
	Q = 0
	bQ = m.G1
	if bQ == 2 {
		goto ag
	}
	v = i
	aw = Q
	ax = Q
ah:
	bY = m.G1
	if bY == 2 {
		goto ai
	}
	ay = Q
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	S = aw
	T = ax
al:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(ay == az) != 0 {
		goto am
	}
	aA = v
an:
	cb = m.G1
	if cb == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	cl = m.G1
	if cl == aC {
		j = g
		k = i
		l = P
		n = c
		o = z
		p = aC
		goto a
	}
	h = aB
	goto u
ag:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+8))
	v = bV
	aw = bX
	ax = bW
	goto ah
ap:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(U))) = v
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aB = 0
	goto e
ai:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ay = b4
	goto aj
ak:
	m.StepsLeft = b - 1
	b6 = Fn12691(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	b7 = Fn4627(m)
	a = m.M
	b = m.StepsLeft
	S = b6
	T = b7
	goto al
am:
	m.StepsLeft = b - 1
	b9 = Fn9988(m, v, S, T)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ap
	}
	aA = b9
	goto an
ao:
	aB = aA
	goto e
v:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	A = c
	V = h
ar:
	cu = m.G1
	cv = m.G1
	if cv == 2 {
		goto as
	}
	aE = 0
at:
	if base.B2i32(cu == 0)|base.B2i32(aE == 0) != 0 {
		goto au
	}
	aG = A
av:
	cE = m.G1
	if cE == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		j = g
		k = i
		l = h
		n = c
		o = z
		p = 2
		goto a
	}
	W = aJ
	goto w
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(aD)))
	ct = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	A = cs
	V = ct
	goto ar
ax:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aF
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = A
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = V
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aJ = 0
	goto f
as:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aE = cB
	goto at
au:
	aF = 0
	m.StepsLeft = b - 1
	cC = Fn5987(m, A, V, aF)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ax
	}
	aG = cC
	goto av
aw:
	if aG != 0 {
		goto ay
	}
	aH = 0
az:
	aJ = aH
	goto f
ay:
	aH = 6
	goto az
x:
	X = W & -3
	if X != 0 {
		aQ = g
		ad = i
		aR = h
		aS = X
		goto N
	}
	B = X
	goto y
z:
	m.StepsLeft = b - 1
	cR = Fn6004(m, c, h, 6)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = g
		k = i
		l = h
		n = c
		o = B
		p = 3
		goto a
	}
	aK = cR
	goto A
B:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	aL = g + 4
	if Y != 0 {
		g = aL
		i = Y
		P = h
		z = B
		goto s
	}
	aM = aL
	aN = Y
	goto C
E:
	m.StepsLeft = b - 1
	cV = Fn6015(m, c)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		j = Z
		k = aa
		l = C
		n = c
		o = D
		p = 4
		goto a
	}
	e = cV
	goto F
G:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = aO
	E = base.B2i32(e == aO)
	goto H
I:
	if E != 0 {
		F = E
		goto b
	}
	aP = e & 3
	if aP != 0 {
		F = aP
		goto b
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ab = cZ & 8
	if ab != 0 {
		F = ab
		goto b
	}
	ac = ab
	goto J
K:
	m.StepsLeft = b - 1
	Fn10574(m, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		j = ac
		k = e
		l = C
		n = c
		o = D
		p = 5
		goto a
	}
	goto L
M:
	m.G0 = u + 16
	m.StepsLeft = b
	return e
O:
	*(*int32)(unsafe.Add(a, uint32(u))) = ad
	c4 = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = c4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5050(m, ae, 25205088, u)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		j = ae
		k = ad
		l = aR
		n = c
		o = aS
		p = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10013(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, e, R, D int32
	var S, T, E, aK, aL, aM, aN, aO, aP, aQ, i, aR, aS, U, F, V int32
	var aT, j, o, k, aU, W, p, aV, aW, aX, aY, aZ, l, a0, a1, a2 int32
	var a3, a4, G, H, q, X, Y, a5, a6, a7, a8, a9, ba, bb, Z, bc int32
	var bd, I, aa, be, bf, bg, J, K, bh, ab, bi, bj, ac, bk, bl, bm int32
	var bn, bo, bp, bq, n, br, bs, bt, ad, bu, d, bv, ae, bw, af, bx int32
	var ag, L, c, by, bz, bA, bB, bC, bD, bE, bF, r, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, ah, bO, bP, bQ, bR, bS, bT, bU, ai, bV, bW, bX int32
	var bY, bZ, aj, ak, b0, al, b1, am, b2, b3, N, an, s, t, u, b4 int32
	var O, P, ao, ap, aq, ar, as, at, au, v, w, b5, av, b6, b7, Q int32
	var b8, aw, ax, b9, ca, cb, x, y, z, A, B, C, cc, cd, ce, cf int32
	var cg, ch, h, ci, cj, ck int32
	var ay int64
	f = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	e = l0
	R = f
	D = f
	S = f
	T = f
	E = f
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	i = f
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	j = R
	o = S
	k = T
i:
	aU = m.G1
	W = 0
	if base.B2i32(aU == W)|base.B2i32(i == W) != 0 {
		goto j
	}
	d = E
k:
	bv = m.G1
	if bv == 0 {
		goto l
	}
	L = D
	c = o
m:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 1) != 0 {
		goto n
	}
	al = L
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	s = e
	t = j
	u = al
q:
	b4 = m.G1
	if b4 == 0 {
		goto r
	}
	v = t
	w = u
s:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
	Q = v
u:
	b8 = m.G1
	if b8 == 0 {
		goto v
	}
w:
	aw = Q
	ax = w
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aE
	R = aJ
	D = aF
	S = aG
	T = aH
	E = aI
	goto e
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = C
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = aQ
	goto g
h:
	aS = m.G0
	U = 16
	F = aS - U
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = e
	V = e + U
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	j = V
	o = aT & -2
	k = F
	goto i
j:
	p = 0
	aV = m.G1
	if aV == 2 {
		goto B
	}
	G = p
	H = 16
	q = o
	X = p
	Y = p
C:
	a5 = m.G1
	if a5 == 2 {
		goto D
	}
	Z = p
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	J = X
	K = Y
G:
	bh = m.G1
	ab = 0
	if base.B2i32(bh == ab)|base.B2i32(Z == ab) != 0 {
		goto H
	}
	ac = q
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bu = m.G1
	if bu == 1 {
		x = e
		y = j
		z = D
		A = o
		B = E
		C = 0
		goto a
	}
	d = ad
	goto k
B:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	G = a0
	H = a1
	q = a2
	X = a4
	Y = a3
	goto C
K:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = 0
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = J
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	ad = 0
	goto b
D:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	Z = bb
	goto E
F:
	bd = m.G0
	I = bd - 16
	m.G0 = I
	m.StepsLeft = b - 1
	aa = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	be = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+328)))
	J = bg
	K = I
	goto G
H:
	m.StepsLeft = b - 1
	bi = Fn5627(m, J, G, H, q)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto K
	}
	ac = bi
	goto I
J:
	m.G0 = K + 16
	ad = ac
	goto b
l:
	ae = d + 20
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	af = bw & 1
	if af != 0 {
		goto L
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = bx
M:
	L = af
	c = ag
	goto m
L:
	ag = ae
	goto M
n:
	bz = m.G1
	if bz == 2 {
		goto N
	}
	r = d
O:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto P
	}
	ah = 0
Q:
	if base.B2i32(bG == 0)|base.B2i32(ah == 0) != 0 {
		goto R
	}
S:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	b0 = m.G1
	if b0 == ak {
		x = e
		y = j
		z = L
		A = c
		B = d
		C = ak
		goto a
	}
	al = aj
	goto o
N:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	r = bF
	goto O
U:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + ai
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = r
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + ai
	aj = 0
	goto c
P:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ah = bN
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8330(m, r)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto U
	}
	goto S
T:
	aj = r
	goto c
p:
	am = e + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if b2&1 == 0 {
		goto V
	}
	N = am
W:
	an = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ay
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	s = N
	t = an
	u = base.B2i32(2147483646 < uint32(an))
	goto q
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(am)))
	N = b3
	goto W
r:
	if u != 0 {
		aw = t
		ax = u
		goto x
	}
	O = t + 1
	P = 2
	ao = 3
	ap = int32(uint32(O) >> (uint(ao) % 32))
	aq = ap | int32(uint32(O|int32(uint32(O)>>(uint(P)%32))|ap)>>(uint(P)%32))
	ar = 4
	as = aq | int32(uint32(aq)>>(uint(ar)%32))
	at = as | int32(uint32(as)>>8)
	au = (at|int32(uint32(at)>>16))<<(uint(P)%32) + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	v = au << (uint(ao) % 32)
	w = c + 12
	goto s
t:
	av = 1
	m.StepsLeft = b - 1
	b6 = Fn5628(m, av, v)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == av {
		x = s
		y = v
		z = w
		A = c
		B = d
		C = 2
		goto a
	}
	Q = b6
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = Q
	goto w
y:
	m.StepsLeft = b - 1
	Fn10006(m, s, 4665, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		x = s
		y = aw
		z = ax
		A = c
		B = d
		C = 3
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.G0 = k + 16
	m.StepsLeft = b
	return d
}
func Fn10090(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, d, c, i, j int32
	var I, ah, ai, aj, ak, al, am, an, k, ao, ap, J, A, l, aq, ar int32
	var K, L, N, f, r, as, B, O, at, P, au, av, aw, Q, ax, e int32
	var ay, s, t, R, S, C, az, T, D, E, u, aA, U, aB, aC, n int32
	var o, p, aD, aE, aF, v, F, G, aG, aH, H, aI, aJ, aK, w, x int32
	var y, z, aL, aM, aN, aO, aP, aQ, q, aR, aS, aT int32
	var V, W int64
	g = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	d = l0
	c = l1
	i = g
	j = g
	I = g
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	k = g
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	A = g
	l = I
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	N = A
	f = i
	r = j
l:
	as = m.G1
	if as == 0 {
		goto m
	}
n:
	at = m.G1
	P = 0
	if base.B2i32(at == P)|base.B2i32(k == P) != 0 {
		goto o
	}
p:
	av = m.G1
	if av == 0 {
		goto q
	}
r:
	aw = m.G1
	if aw == 0 {
		goto s
	}
	D = d
	E = f
	u = r
t:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	aC = m.G1
	if aC == 0 {
		goto w
	}
	n = D
	o = E
	p = u
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	v = n
	F = o
	G = p
c:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	H = v
B:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	d = ac
	c = ad
	i = ag
	j = ae
	I = af
	goto f
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = z
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = b
	return 0
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	k = an
	goto h
i:
	ap = m.G0
	J = ap - 16
	m.G0 = J
	A = base.B2i32(c == 0)
	l = J
	goto j
k:
	if A != 0 {
		n = d
		o = i
		p = j
		goto b
	}
	if c&3 != 0 {
		n = d
		o = i
		p = j
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar&31 != 12 {
		n = d
		o = i
		p = j
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	N = L
	f = K
	r = L
	goto l
m:
	B = N
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27865792 {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if O != 0 {
		B = O
		goto F
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5090(m, r, 27865792)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		w = d
		x = f
		y = r
		z = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Q = c + 20
	if f&1 == 0 {
		goto G
	}
	e = Q
H:
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	if V == 0 {
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+28)))
	W = *(*int64)(unsafe.Add(a, uint32(d+32)))
	if W == 0 {
		goto d
	}
	if V == W {
		goto d
	}
	v = 25219813
	F = f
	G = e
	goto c
G:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	e = ax
	goto H
I:
	v = 25291478
	F = f
	G = e
	goto c
d:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	s = ay + 208
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
		goto K
	}
	if t != e {
		s = t + 12
		goto J
	}
K:
	R = 0
	S = base.B2i32(t == R)
	if S == R {
		goto L
	}
	T = S
M:
	D = T
	E = s
	u = e
	goto t
L:
	C = e + 12
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	*(*int32)(unsafe.Add(a, uint32(C))) = 0
	T = C
	goto M
u:
	m.StepsLeft = b - 1
	Fn10088(m, u)
	a = m.M
	b = m.StepsLeft
	U = 1
	aB = m.G1
	if aB == U {
		w = D
		x = E
		y = u
		z = U
		goto a
	}
	goto v
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return c
x:
	m.StepsLeft = b - 1
	Fn5091(m, c, 25171224)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		w = n
		x = o
		y = p
		z = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	aH = *(*int32)(unsafe.Add(a, _consts[78]))
	H = aH
	goto B
C:
	m.StepsLeft = b - 1
	Fn5050(m, H, 25208608, l)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		w = H
		x = F
		y = G
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, e, af, ag, ah, ai, aj, ak, al, am, g int32
	var c, D, E, l, N, O, n, an, ao, ap, aq, ar, as, at, o, au int32
	var av, P, h, p, aw, ax, Q, R, F, i, t, ay, u, G, H, az int32
	var S, aA, aB, T, aC, U, aD, d, aE, v, aF, w, I, aG, aH, V int32
	var aI, J, aJ, j, q, r, s, aK, aL, aM, K, W, X, Y, aN, aO int32
	var L, aP, aQ, aR, x, y, z, A, B, C, aS, aT, aU, aV, aW, aX int32
	var f, aY, aZ, a0 int32
	var Z, a1 int64
	k = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	g = l0
	c = l1
	D = l2
	E = l3
	l = k
	N = k
	O = k
	n = k
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	o = k
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	h = N
	p = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	F = l
	i = h
	t = n
j:
	ay = m.G1
	if ay == 0 {
		goto k
	}
	H = F
l:
	az = m.G1
	S = 0
	if base.B2i32(az == S)|base.B2i32(o == S) != 0 {
		goto m
	}
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	T = H
p:
	aC = m.G1
	if aC == 0 {
		goto q
	}
	w = T
	I = t
r:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	J = c
t:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	j = J
	q = w
	r = i
	s = I
b:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	aM = m.G1
	if aM == 0 {
		goto x
	}
	K = j
	W = q
	X = r
	Y = s
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	L = g
A:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 32
	ae = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = af
	c = am
	D = ag
	E = ah
	l = ai
	N = aj
	O = ak
	n = al
	goto d
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = C
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 32
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	o = at
	goto f
g:
	av = m.G0
	P = av - 16
	m.G0 = P
	h = base.B2i32(c == 0)
	p = P
	goto h
i:
	if h != 0 {
		j = c
		q = l
		r = h
		s = n
		goto b
	}
	if c&3 != 0 {
		j = c
		q = l
		r = h
		s = n
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		j = c
		q = l
		r = h
		s = n
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	F = R
	i = R
	t = Q
	goto j
k:
	u = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 27866496 {
		T = u
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if G != 0 {
		u = G
		goto E
	}
	H = G
	goto l
m:
	m.StepsLeft = b - 1
	Fn5090(m, i, 27866496)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		x = g
		y = c
		z = H
		A = i
		B = t
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = c + 20
	if t&1 == 0 {
		goto F
	}
	d = U
G:
	aE = *(*int32)(unsafe.Add(a, _consts[53]))
	Z = *(*int64)(unsafe.Add(a, uint32(aE+192)))
	v = d + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(v)))
	if Z != a1 {
		goto H
	}
I:
	aF = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aF == 0 {
		K = c
		W = d
		X = i
		Y = v
		goto y
	}
	w = d
	I = v
	goto r
F:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	d = aD
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(v))) = Z
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto I
s:
	m.StepsLeft = b - 1
	aH = Fn10101(m, g, c, w, D, E)
	a = m.M
	b = m.StepsLeft
	V = 1
	aI = m.G1
	if aI == V {
		x = g
		y = c
		z = w
		A = i
		B = I
		C = V
		goto a
	}
	J = aH
	goto t
u:
	m.G0 = p + 16
	m.StepsLeft = b
	return J
v:
	m.StepsLeft = b - 1
	Fn5091(m, j, 25257591)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = g
		y = j
		z = q
		A = r
		B = s
		C = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	aO = *(*int32)(unsafe.Add(a, _consts[31]))
	L = aO
	goto A
B:
	m.StepsLeft = b - 1
	Fn5050(m, L, 25285955, p)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		x = L
		y = K
		z = W
		A = X
		B = Y
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10107(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, T, c, U, i int32
	var j, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, V, u, l, aP, W int32
	var X, aQ, Y, Z, G, v, f, aR, w, H, I, aS, aa, aT, aU, ab int32
	var aV, ac, aW, d, aX, x, aY, ad, y, n, J, aZ, ae, af, a0, K int32
	var a1, a2, a3, a4, a5, L, a6, a7, a8, o, ag, ah, a9, ba, bb, bc int32
	var bd, be, bf, ai, bg, aj, bh, z, A, bi, ak, N, bj, bk, e, bl int32
	var O, al, bm, am, an, bn, bo, bp, bq, br, bs, P, bt, bu, bv, ao int32
	var ap, bw, aq, ar, Q, bx, p, g, q, r, by, bz, bA, as, R, at int32
	var au, bB, bC, S, bD, bE, bF, B, C, D, E, F, bG, bH, bI, bJ int32
	var bK, bL, s, bM, bN, bO int32
	var av, bP int64
	t = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	T = l0
	c = l1
	U = t
	i = t
	j = t
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	k = t
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	u = T
	l = U
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	I = G
m:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(k == aa) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ab = I
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	y = ab
	n = c
	J = v
s:
	aZ = m.G1
	if aZ|y == 0 {
		goto t
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	aq = n
v:
	ar = y
	Q = aq
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	p = ar
	g = Q
	q = J
	r = f
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	as = p
	R = g
	at = q
	au = r
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	S = as
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = aB
	c = aF
	U = aC
	i = aD
	j = aE
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = F
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto g
h:
	aO = m.G0
	V = aO - 16
	m.G0 = V
	u = base.B2i32(c == 0)
	l = V
	goto i
j:
	if u != 0 {
		p = u
		g = c
		q = i
		r = j
		goto b
	}
	W = c & 3
	if W != 0 {
		p = W
		g = c
		q = i
		r = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(X&31 != 12)
	if X&31 != 12 {
		p = aQ
		g = c
		q = i
		r = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	G = Z
	v = Y
	f = Z
	goto k
l:
	w = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27866496 {
		ab = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto H
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5090(m, f, 27866496)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		B = I
		C = c
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	if v&1 == 0 {
		goto I
	}
	d = ac
J:
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	av = *(*int64)(unsafe.Add(a, uint32(aX+192)))
	x = d + 8
	bP = *(*int64)(unsafe.Add(a, uint32(x)))
	if av != bP {
		goto K
	}
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aY == 0 {
		as = d
		R = c
		at = x
		au = f
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+20)))
	y = base.B2i32(ad+1073741824 < 0)
	n = ad
	J = x
	goto s
I:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = aW
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto L
t:
	ae = 1
	af = n << (uint(ae) % 32)
	ar = af
	Q = af | ae
	goto w
u:
	K = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	o = n
	ag = K
	ah = K
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ai = K
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	z = ag
	A = ah
R:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(ai == ak) != 0 {
		goto S
	}
	e = z
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	bw = m.G1
	if bw == ap {
		B = y
		C = n
		D = J
		E = f
		F = ap
		goto a
	}
	aq = ao
	goto v
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	o = a6
	ag = a7
	ah = a8
	goto N
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = A
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ao = 0
	goto c
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto P
Q:
	aj = o >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	z = bh
	A = aj ^ o - aj
	goto R
S:
	N = 1
	m.StepsLeft = b - 1
	bj = Fn4188(m, z, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == N {
		goto V
	}
	e = bj
	goto T
U:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = A
	am = O
	an = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if o < 0 {
		goto Y
	}
Z:
	ao = e
	goto c
W:
	al = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = A
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto Z
x:
	m.G0 = l + 16
	m.StepsLeft = b
	return Q
y:
	m.StepsLeft = b - 1
	Fn5091(m, g, 25257591)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	S = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn5050(m, S, 25285955, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		B = S
		C = R
		D = at
		E = au
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10110(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, h, aB, aC, aD, aE, aF, T, c, U, i int32
	var j, aG, aH, aI, aJ, aK, aL, aM, k, aN, aO, V, u, l, aP, W int32
	var X, aQ, Y, Z, G, v, f, aR, w, H, I, aS, aa, aT, aU, ab int32
	var aV, ac, aW, d, aX, x, aY, ad, y, n, J, aZ, ae, af, a0, K int32
	var a1, a2, a3, a4, a5, L, a6, a7, a8, o, ag, ah, a9, ba, bb, bc int32
	var bd, be, bf, ai, bg, aj, bh, z, A, bi, ak, N, bj, bk, e, bl int32
	var O, al, bm, am, an, bn, bo, bp, bq, br, bs, P, bt, bu, bv, ao int32
	var ap, bw, aq, ar, Q, bx, p, g, q, r, by, bz, bA, as, R, at int32
	var au, bB, bC, S, bD, bE, bF, B, C, D, E, F, bG, bH, bI, bJ int32
	var bK, bL, s, bM, bN, bO int32
	var av, bP int64
	t = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	T = l0
	c = l1
	U = t
	i = t
	j = t
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	k = t
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	u = T
	l = U
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	I = G
m:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(k == aa) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ab = I
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	y = ab
	n = c
	J = v
s:
	aZ = m.G1
	if aZ|y == 0 {
		goto t
	}
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	aq = n
v:
	ar = y
	Q = aq
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	p = ar
	g = Q
	q = J
	r = f
b:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	as = p
	R = g
	at = q
	au = r
B:
	bB = m.G1
	if bB == 0 {
		goto C
	}
	S = as
D:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	T = aB
	c = aF
	U = aC
	i = aD
	j = aE
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = F
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = b
	return 0
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	k = aM
	goto g
h:
	aO = m.G0
	V = aO - 16
	m.G0 = V
	u = base.B2i32(c == 0)
	l = V
	goto i
j:
	if u != 0 {
		p = u
		g = c
		q = i
		r = j
		goto b
	}
	W = c & 3
	if W != 0 {
		p = W
		g = c
		q = i
		r = j
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(X&31 != 12)
	if X&31 != 12 {
		p = aQ
		g = c
		q = i
		r = j
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = Y & -2
	G = Z
	v = Y
	f = Z
	goto k
l:
	w = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27866496 {
		ab = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto H
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5090(m, f, 27866496)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		B = I
		C = c
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	if v&1 == 0 {
		goto I
	}
	d = ac
J:
	aX = *(*int32)(unsafe.Add(a, _consts[53]))
	av = *(*int64)(unsafe.Add(a, uint32(aX+192)))
	x = d + 8
	bP = *(*int64)(unsafe.Add(a, uint32(x)))
	if av != bP {
		goto K
	}
L:
	aY = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aY == 0 {
		as = d
		R = c
		at = x
		au = f
		goto B
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+32)))
	y = base.B2i32(ad+1073741824 < 0)
	n = ad
	J = x
	goto s
I:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	d = aW
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = av
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto L
t:
	ae = 1
	af = n << (uint(ae) % 32)
	ar = af
	Q = af | ae
	goto w
u:
	K = 0
	a1 = m.G1
	if a1 == 2 {
		goto M
	}
	o = n
	ag = K
	ah = K
N:
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	ai = K
P:
	bg = m.G1
	if bg == 0 {
		goto Q
	}
	z = ag
	A = ah
R:
	bi = m.G1
	ak = 0
	if base.B2i32(bi == ak)|base.B2i32(ai == ak) != 0 {
		goto S
	}
	e = z
T:
	bl = m.G1
	if bl == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ap = 1
	bw = m.G1
	if bw == ap {
		B = y
		C = n
		D = J
		E = f
		F = ap
		goto a
	}
	aq = ao
	goto v
M:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	o = a6
	ag = a7
	ah = a8
	goto N
V:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(P))) = o
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = A
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	ao = 0
	goto c
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ai = bf
	goto P
Q:
	aj = o >> 31
	bh = *(*int32)(unsafe.Add(a, _consts[11]))
	z = bh
	A = aj ^ o - aj
	goto R
S:
	N = 1
	m.StepsLeft = b - 1
	bj = Fn4188(m, z, N, N)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == N {
		goto V
	}
	e = bj
	goto T
U:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if O&16384 != 0 {
		goto W
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = A
	am = O
	an = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = an
	if o < 0 {
		goto Y
	}
Z:
	ao = e
	goto c
W:
	al = O&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	am = al
	an = A
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = am & -8193
	goto Z
x:
	m.G0 = l + 16
	m.StepsLeft = b
	return Q
y:
	m.StepsLeft = b - 1
	Fn5091(m, g, 25257591)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	bC = *(*int32)(unsafe.Add(a, _consts[31]))
	S = bC
	goto D
E:
	m.StepsLeft = b - 1
	Fn5050(m, S, 25285955, l)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		B = S
		C = R
		D = at
		E = au
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10119(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, f, ac, ad, ae, af, ag, G, d, g, h int32
	var H, ah, ai, aj, ak, al, am, an, i, ao, ap, I, q, j, aq, J int32
	var K, ar, L, N, z, e, r, as, s, A, B, at, O, au, av, P int32
	var aw, Q, ax, c, ay, C, t, R, D, az, u, E, aA, S, aB, aC int32
	var k, l, n, aD, aE, aF, T, U, V, aG, aH, F, aI, aJ, aK, v int32
	var w, x, y, aL, aM, aN, aO, aP, aQ, o, aR, aS, aT int32
	var W, aU int64
	p = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	G = l0
	d = l1
	g = p
	h = p
	H = p
d:
	ah = m.G1
	if ah == 2 {
		goto e
	}
	i = p
f:
	ao = m.G1
	if ao == 0 {
		goto g
	}
	q = G
	j = H
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	z = q
	e = g
	r = h
j:
	as = m.G1
	if as == 0 {
		goto k
	}
	B = z
l:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(i == O) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	P = B
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	u = P
	E = r
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	k = u
	l = e
	n = E
b:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	aF = m.G1
	if aF == 0 {
		goto x
	}
	T = k
	U = l
	V = n
y:
	aG = m.G1
	if aG == 0 {
		goto z
	}
	F = T
A:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	aK = m.G1
	if aK == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 20
	ab = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = ac
	d = ad
	g = ag
	h = ae
	H = af
	goto d
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 20
	m.StepsLeft = b
	return 0
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	i = an
	goto f
g:
	ap = m.G0
	I = ap - 16
	m.G0 = I
	q = base.B2i32(d == 0)
	j = I
	goto h
i:
	if q != 0 {
		k = q
		l = g
		n = h
		goto b
	}
	J = d & 3
	if J != 0 {
		k = J
		l = g
		n = h
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = base.B2i32(K&31 != 12)
	if K&31 != 12 {
		k = ar
		l = g
		n = h
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = L & -2
	z = N
	e = N
	r = L
	goto j
k:
	s = z
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 27866560 {
		P = s
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if A != 0 {
		s = A
		goto E
	}
	B = A
	goto l
m:
	m.StepsLeft = b - 1
	Fn5090(m, e, 27866560)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		v = B
		w = e
		x = r
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = d + 20
	if r&1 == 0 {
		goto F
	}
	c = Q
G:
	ay = *(*int32)(unsafe.Add(a, _consts[53]))
	W = *(*int64)(unsafe.Add(a, uint32(ay+192)))
	C = c + 8
	aU = *(*int64)(unsafe.Add(a, uint32(C)))
	if W != aU {
		goto H
	}
	D = C
I:
	az = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if az == 0 {
		T = c
		U = e
		V = D
		goto y
	}
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
	u = c + 44
	E = D
	goto r
F:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = ax
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(C))) = W
	t = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = t
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = R
	*(*int32)(unsafe.Add(a, uint32(c+40))) = R
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = t
	D = t
	goto I
s:
	m.StepsLeft = b - 1
	Fn10105(m, u, 2147483647)
	a = m.M
	b = m.StepsLeft
	S = 1
	aB = m.G1
	if aB == S {
		v = u
		w = e
		x = E
		y = S
		goto a
	}
	goto t
u:
	m.G0 = j + 16
	m.StepsLeft = b
	return d
v:
	m.StepsLeft = b - 1
	Fn5091(m, d, 25257572)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		v = k
		w = l
		x = n
		y = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	aH = *(*int32)(unsafe.Add(a, _consts[31]))
	F = aH
	goto A
B:
	m.StepsLeft = b - 1
	Fn5050(m, F, 25285955, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		v = F
		w = U
		x = V
		y = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10194(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bb, bc, bd, be, bf, u, bg, bh, bi, bj, bk, d, W, as, X int32
	var at, bl, bm, bn, bo, bp, bq, br, h, bs, au, av, Y, C, bt, aw int32
	var D, bu, bv, bw, bx, by, E, bz, bA, bB, bC, f, j, v, ax, bD int32
	var bE, bF, bG, bH, bI, bJ, Z, bK, k, bL, bM, ay, az, aA, F, G int32
	var bN, aa, aB, bO, aC, bP, bQ, bR, aD, bS, aE, H, I, bT, bU, ab int32
	var bV, aF, bW, bX, aG, aH, aI, aJ, bY, bZ, b0, b1, b2, b3, J, b4 int32
	var b5, b6, aK, b7, c, b8, aL, i, e, b9, aM, ca, cb, aN, cc, ac int32
	var K, cd, ad, ce, cf, aO, cg, aP, ch, ci, cj, aQ, ck, ae, af, cl int32
	var L, N, ag, cm, cn, O, P, Q, co, ah, ai, aj, cp, R, cq, cr int32
	var cs, ct, cu, aR, cv, cw, w, aS, cx, cy, cz, cA, cB, cC, cD, l int32
	var cE, cF, ak, aT, cG, g, aU, cH, aV, cI, aW, cJ, cK, S, cL, cM int32
	var cN, aX, cO, al, cP, cQ, T, x, cR, aY, cS, cT, U, cU, cV, cW int32
	var am, aZ, cX, cY, cZ, y, z, A, c0, c1, c2, c3, c4, c5, a0, c6 int32
	var c7, c8, c9, da, V, an, ao, db, dc, dd, de, df, dg, dh, di, n int32
	var dj, dk, dl, dm, dn, do, dp, ap, dq, a1, dr, ds, a2, dt, du, a3 int32
	var aq, dv, a4, dw, dx, a5, a6, dy, dz, dA, dB, dC, a7, dD, dE, dF int32
	var dG, dH, dI, dJ, a8, a9, ba, dK, dL, ar, dM, dN, dO, o, p, q int32
	var r, s, dP, dQ, dR, dS, dT, dU, B, dV, dW, dX int32
	t = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	d = l0
	W = t
	as = t
	X = t
	at = t
i:
	bl = m.G1
	if bl == 2 {
		goto j
	}
	h = t
k:
	bs = m.G1
	if bs == 0 {
		goto l
	}
	Y = as
	C = at
m:
	bt = m.G1
	aw = 0
	if base.B2i32(bt == aw)|base.B2i32(h == aw) != 0 {
		goto n
	}
	c = W
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	i = Y
	e = X
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	K = i
s:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	aO = K
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	L = c
	N = aO
	ag = e
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	O = L
	P = N
	Q = ag
c:
	co = m.G1
	if co == 0 {
		goto z
	}
	ah = O
	ai = P
	aj = Q
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto B
	}
C:
	da = m.G1
	if da == 0 {
		goto D
	}
	V = ah
	an = ai
	ao = aj
E:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	dJ = m.G1
	if dJ == 0 {
		goto H
	}
	a8 = V
	a9 = an
	ba = ao
I:
	dK = m.G1
	if dK == 0 {
		goto J
	}
	ar = d
K:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
M:
	dO = m.G1
	if dO == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = bg
	W = bk
	as = bh
	X = bi
	at = bj
	goto i
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = s
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = C
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	m.StepsLeft = b
	return 0
j:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	h = br
	goto k
l:
	au = m.G0
	av = au - 16
	m.G0 = av
	Y = au
	C = av
	goto m
n:
	D = 0
	bu = m.G1
	if bu == 2 {
		goto O
	}
	f = d
	j = 27870608
	v = D
	ax = D
P:
	bD = m.G1
	if bD == 2 {
		goto Q
	}
	Z = D
R:
	bK = m.G1
	if bK != 0 {
		goto S
	}
	k = base.B2i32(f == 0)
T:
	bL = m.G1
	if bL == 0 {
		goto U
	}
	aA = D
	F = v
	G = k
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
X:
	bO = m.G1
	aC = 0
	if base.B2i32(bO == aC)|base.B2i32(Z == aC) != 0 {
		goto Y
	}
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	H = F
	I = G
d:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	ab = j
ae:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(Z == 1) != 0 {
		goto af
	}
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b7 = m.G1
	if b7 == 1 {
		o = d
		p = W
		q = Y
		r = X
		s = 0
		goto a
	}
	c = aK
	goto o
O:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f = bz
	j = bA
	v = bC
	ax = bB
	goto P
f:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aJ
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	aK = 0
	goto e
Q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	Z = bJ
	goto R
S:
	k = ax
	goto T
U:
	if k != 0 {
		H = v
		I = k
		goto d
	}
	if f&3 != 0 {
		H = v
		I = k
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(f)))
	if bM&31 != 12 {
		H = v
		I = k
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = ay & -2
	aA = az
	F = ay
	G = az
	goto V
W:
	aa = aA
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j == aa {
		goto ab
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if aB != 0 {
		aa = aB
		goto ai
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5090(m, G, j)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		aG = j
		aH = F
		aI = G
		aJ = 0
		goto f
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	aD = f + 20
	if F&1 != 0 {
		goto aj
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bS
ak:
	aK = aE
	goto e
aj:
	aE = aD
	goto ak
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = bU
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5091(m, f, ab)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bW = m.G1
	if bW == aF {
		aG = ab
		aH = H
		aI = I
		aJ = aF
		goto f
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	i = aL
	e = aL & 16
	goto q
r:
	if e != 0 {
		O = c
		P = i
		Q = e
		goto c
	}
	aM = 3
	if i&aM == aM {
		O = c
		P = i
		Q = e
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+36)))
	if c == cb {
		ah = c
		ai = i
		aj = e
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aN
	cc = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if c == cc {
		V = c
		an = i
		ao = e
		goto E
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+180)))
	if ac == 0 {
		a8 = c
		a9 = ac
		ba = e
		goto I
	}
	K = ac
	goto s
t:
	ad = 1
	m.StepsLeft = b - 1
	ce = Fn3998(m, K, ad)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == ad {
		o = d
		p = c
		q = K
		r = e
		s = ad
		goto a
	}
	aO = ce
	goto u
v:
	aP = c + 160
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	ci = ch & 127
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(ci)
	cj = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aQ = cj + 16
	ck = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ae = ck | 2
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c+192)))
	if af == 0 {
		O = c
		P = af
		Q = ae
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c+196)))
	L = cl
	N = af
	ag = ae
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		o = d
		p = L
		q = N
		r = ag
		s = 2
		goto a
	}
	goto y
z:
	m.G0 = C + 16
	m.StepsLeft = b
	return d
B:
	R = 0
	cq = m.G1
	if cq == 2 {
		goto al
	}
	w = R
	aS = R
am:
	cx = m.G1
	if cx == 2 {
		goto an
	}
	l = R
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
	g = aS
	aU = R
aq:
	cH = m.G1
	aV = 0
	if aU&base.B2i32(cH == aV) == aV {
		goto ar
	}
	am = w
	aZ = g
as:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 4) != 0 {
		goto at
	}
au:
	cZ = m.G1
	if cZ == 0 {
		goto av
	}
aw:
	c9 = m.G1
	if c9 == 1 {
		o = d
		p = ah
		q = ai
		r = aj
		s = 3
		goto a
	}
	goto C
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aR)))
	cw = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	w = cv
	aS = cw
	goto am
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = A
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = y
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = z
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	goto aw
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	l = cD
	goto ao
ap:
	cF = m.G0
	ak = cF - 16
	m.G0 = ak
	m.StepsLeft = b - 1
	aT = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aT
	cG = *(*int32)(unsafe.Add(a, uint32(aT+12)))
	g = ak
	aU = base.B2i32(cG == 0)
	goto aq
ar:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(l == aW) != 0 {
		goto ax
	}
	S = w
ay:
	cL = m.G1
	if cL == 0 {
		goto az
	}
aA:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 1) != 0 {
		goto aB
	}
	al = S
aC:
	cP = m.G1
	if cP == 0 {
		goto aD
	}
	T = al
	x = g
aE:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 2) != 0 {
		goto aF
	}
	U = T
aG:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(l == 3) != 0 {
		goto aH
	}
aI:
	cW = m.G1
	if cW == 0 {
		goto aJ
	}
	am = U
	aZ = x
	goto as
ax:
	m.StepsLeft = b - 1
	cJ = Fn8207(m, w)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		y = w
		z = g
		A = 0
		goto b
	}
	S = cJ
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = S
	goto aA
aB:
	m.StepsLeft = b - 1
	cN = Fn8240(m, 25182954)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cO = m.G1
	if cO == aX {
		y = S
		z = g
		A = aX
		goto b
	}
	al = cN
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	cQ = *(*int32)(unsafe.Add(a, _consts[79]))
	T = g + 4
	x = cQ
	goto aE
aF:
	aY = 2
	m.StepsLeft = b - 1
	cS = Fn7627(m, aY, T, x)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		y = T
		z = x
		A = aY
		goto b
	}
	U = cS
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5224(m, U)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		y = U
		z = x
		A = 3
		goto b
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn5241(m, am)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		y = am
		z = aZ
		A = 4
		goto b
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	dc = m.G1
	if dc == 2 {
		goto aK
	}
	n = V
aL:
	dj = m.G1
	if dj == 2 {
		goto aM
	}
	ap = 0
aN:
	dq = m.G1
	a1 = 0
	if base.B2i32(dq == a1)|base.B2i32(ap == a1) != 0 {
		goto aO
	}
aP:
	ds = m.G1
	if ds == 0 {
		goto aQ
	}
	aq = n
aR:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(ap == 1) != 0 {
		goto aS
	}
aT:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
aV:
	dI = m.G1
	if dI == 1 {
		o = d
		p = V
		q = an
		r = ao
		s = 4
		goto a
	}
	goto G
aK:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	n = di
	goto aL
g:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = a6
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + a7
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = a5
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + a7
	goto aV
aM:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	ap = dp
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10181(m, n)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		a5 = n
		a6 = 0
		goto g
	}
	goto aP
aQ:
	a2 = n + 160
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	du = dt&236 | 16
	*(*uint8)(unsafe.Add(a, uint32(a2))) = uint8(du)
	a3 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(a3+76))) = 17
	aq = a3
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn10153(m, aq, 8)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dw = m.G1
	if dw == a4 {
		a5 = aq
		a6 = a4
		goto g
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dL = *(*int32)(unsafe.Add(a, _consts[78]))
	ar = dL
	goto K
L:
	m.StepsLeft = b - 1
	Fn5050(m, ar, 25293798, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = ar
		p = a8
		q = a9
		r = ba
		s = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10482(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bU, bV, bW, bX, bY, D, bZ, b0, b1, b2, j, aK, aL, ae, b3 int32
	var b4, b5, b6, b7, b8, b9, f, ca, cb, af, cc, E, c, cd, F, ce int32
	var aM, s, cf, cg, ch, ci, cj, G, ck, cl, cm, cn, H, aN, aO, aP int32
	var co, cp, cq, cr, cs, ct, cu, aQ, cv, cw, ag, aR, aS, aT, aU, aV int32
	var cx, I, cy, aW, J, aX, K, cz, aY, cA, aZ, a0, a1, a2, a3, cB int32
	var ah, ai, cC, a4, aj, cD, cE, cF, cG, cH, cI, cJ, cK, L, cL, cM int32
	var cN, cO, a5, cP, cQ, N, g, cR, cS, a6, cT, ak, cU, al, cV, a7 int32
	var cW, cX, t, u, cY, a8, cZ, v, c0, c1, c2, c3, c4, w, c5, c6 int32
	var c7, c8, c9, h, a9, ba, bb, bc, da, db, dc, dd, de, df, dg, am int32
	var dh, di, x, dj, O, bd, be, bf, bg, an, k, l, ao, dk, bh, dl int32
	var dm, P, dn, do, bi, dp, n, dq, dr, ds, bj, bk, dt, du, dv, dw int32
	var dx, dy, y, dz, dA, dB, bl, dC, i, dD, dE, d, dF, bm, dG, dH int32
	var ap, dI, bn, dJ, Q, dK, bo, dL, dM, dN, dO, dP, R, dQ, dR, dS int32
	var dT, aq, ar, S, bp, dU, dV, dW, dX, dY, dZ, d0, bq, d1, d2, z int32
	var as, at, d3, br, au, d4, d5, bs, d6, d7, d8, d9, ea, eb, ec, T int32
	var ed, ee, ef, bt, eg, av, eh, ei, aw, ej, bu, ek, U, el, A, em int32
	var en, eo, ep, eq, V, er, es, et, eu, W, bv, bw, bx, ev, ew, ex int32
	var ey, ez, eA, eB, by, eC, eD, ax, bz, bA, bB, bC, bD, eE, X, eF int32
	var bE, Y, bF, Z, eG, bG, eH, bH, bI, bJ, bK, bL, eI, ay, az, eJ int32
	var bM, aA, eK, eL, eM, eN, eO, eP, eQ, eR, aa, eS, eT, eU, eV, eW int32
	var bN, aB, eX, aC, eY, bO, eZ, e0, e1, e2, e3, ab, e4, e5, e6, e7 int32
	var aD, aE, aF, bP, e8, e9, fa, fb, fc, fd, fe, bQ, ff, fg, B, aG int32
	var aH, fh, bR, aI, fi, fj, fk, fl, fm, fn, fo, fp, fq, ac, fr, fs int32
	var ft, fu, fv, fw, e, fx, bS, fy, fz, aJ, fA, bT, fB, fC, fD, o int32
	var p, q, r, fE, fF, fG, fH, fI, fJ, ad, fK, fL, fM int32
	var fN, fO, fP, fQ int64
	_ = fi
	C = 0
	bU = m.G1
	if bU == 2 {
		goto s
	}
	j = l0
	aK = C
	aL = C
	ae = C
t:
	b3 = m.G1
	if b3 == 2 {
		goto u
	}
	f = C
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	E = aK
	c = aL
x:
	cd = m.G1
	if cd == 0 {
		goto y
	}
	F = E
z:
	ce = m.G1
	aM = 0
	if base.B2i32(ce == aM)|base.B2i32(f == aM) != 0 {
		goto A
	}
B:
	a5 = F
C:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	N = a5
	g = ae
E:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	ak = N
G:
	cU = m.G1
	if cU != 0 {
		goto H
	}
	al = base.B2i32(ak == 0)
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	t = j
	u = al
K:
	cY = m.G1
	if t != 0 {
		goto L
	}
	a8 = 1
M:
	if a8 != 0 {
		goto N
	}
	bN = t
	aB = u
O:
	eX = m.G1
	if eX != 0 {
		goto P
	}
	aC = c + 16
Q:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
b:
	fv = m.G1
	if fv == 0 {
		goto S
	}
c:
	fC = m.G1
	if fC == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	j = bZ
	aK = b2
	aL = b0
	ae = b1
	goto t
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = r
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = q
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 16
	m.StepsLeft = b
	return 0
u:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	f = b9
	goto v
w:
	cb = m.G0
	af = cb - 32
	m.G0 = af
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = 0
	cc = *(*int32)(unsafe.Add(a, _consts[35]))
	E = cc
	c = af
	goto x
y:
	if E != 0 {
		a5 = E
		goto C
	}
	F = c + 12
	goto z
A:
	s = 0
	cf = m.G1
	if cf == 2 {
		goto U
	}
	H = F
	aN = s
	aO = s
	aP = s
V:
	co = m.G1
	if co == 2 {
		goto W
	}
	aQ = s
X:
	cv = m.G1
	if cv == 0 {
		goto Y
	}
	aW = s
	J = aN
	aX = aO
	K = aP
Z:
	cz = m.G1
	if cz == 0 {
		goto aa
	}
	ai = aX
ab:
	cC = m.G1
	a4 = 0
	if base.B2i32(cC == a4)|base.B2i32(aQ == a4) != 0 {
		goto ac
	}
d:
	cE = m.G1
	if cE == 0 {
		goto ad
	}
e:
	cO = m.G1
	if cO == 1 {
		o = j
		p = F
		q = ae
		r = 0
		goto a
	}
	goto B
U:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(G)))
	cl = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = ck
	aN = cn
	aO = cl
	aP = cm
	goto V
ae:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aj
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto e
W:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aQ = cu
	goto X
Y:
	cw = m.G0
	ag = cw - 16
	m.G0 = ag
	aR = *(*int32)(unsafe.Add(a, _consts[53]))
	aS = *(*int32)(unsafe.Add(a, _consts[35]))
	if aS != 0 {
		I = aS
		goto f
	}
	m.StepsLeft = b - 1
	aT = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aT
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	if aV == aU {
		I = aU
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	I = cx
f:
	cy = *(*int32)(unsafe.Add(a, uint32(aR+44)))
	aW = base.B2i32(I != cy)
	J = ag
	aX = I
	K = aR
	goto Z
aa:
	if aW == 0 {
		goto af
	}
	a0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a0 != 0 {
		ah = a0
		goto g
	}
	m.StepsLeft = b - 1
	a1 = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		ah = a2
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	ah = cB
g:
	ai = ah
	goto ab
af:
	aY = K + 48
	cA = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cA + 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	goto d
ac:
	aj = 0
	m.StepsLeft = b - 1
	Fn11451(m, ai, K, aj, aj, H)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ae
	}
	goto d
ad:
	m.G0 = J + 16
	goto e
D:
	cQ = *(*int32)(unsafe.Add(a, _consts[80]))
	N = cQ
	g = c + 28
	goto E
F:
	m.StepsLeft = b - 1
	cS = Fn9397(m, N, j, g)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cT = m.G1
	if cT == a6 {
		o = j
		p = N
		q = g
		r = a6
		goto a
	}
	ak = cS
	goto G
H:
	al = ak
	goto I
J:
	if al != 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	if cW != 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, _consts[35]))
	t = cX
	u = a7
	goto K
L:
	a8 = cY
	goto M
N:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 2) != 0 {
		goto ag
	}
	i = t
ah:
	dD = m.G1
	if dD == 0 {
		goto ai
	}
	Q = u
aj:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 3) != 0 {
		goto ak
	}
	av = Q
al:
	eh = m.G1
	if eh == 0 {
		goto am
	}
	U = i
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(f == 4) != 0 {
		goto ao
	}
ap:
	eW = m.G1
	if eW == 0 {
		goto b
	}
	bN = U
	aB = av
	goto O
ag:
	v = 0
	c0 = m.G1
	if c0 == 2 {
		goto aq
	}
	h = u
	a9 = v
	ba = v
	bb = v
	bc = v
ar:
	da = m.G1
	if da == 2 {
		goto as
	}
	am = v
at:
	dh = m.G1
	if dh == 0 {
		goto au
	}
	an = a9
	k = ba
	l = bb
	ao = bc
av:
	dk = m.G1
	bh = 0
	if base.B2i32(dk == bh)|base.B2i32(am == bh) != 0 {
		goto aw
	}
	P = ao
ax:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(am == 1) != 0 {
		goto ay
	}
	n = an
az:
	dq = m.G1
	if dq == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dC = m.G1
	if dC == 1 {
		o = t
		p = u
		q = g
		r = 2
		goto a
	}
	i = bl
	goto ah
aq:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 20
	c4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = c5
	a9 = c9
	ba = c6
	bb = c7
	bc = c8
	goto ar
i:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bk
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bj
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	bl = 0
	goto h
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	am = dg
	goto at
au:
	di = m.G0
	x = di - 32
	m.G0 = x
	dj = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = dj
	fN = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = fO
	O = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bd = int32(12) << (uint(O) % 32)
	if 5 <= uint32(O) {
		goto aB
	}
	bf = O
	bg = 0
aC:
	an = bf
	k = x
	l = int32(int64(bg) + int64(bd))
	ao = bd
	goto av
aB:
	be = *(*int32)(unsafe.Add(a, uint32(O<<3)+uint32(_consts[81])))
	bf = be
	bg = be << 2
	goto aC
aw:
	m.StepsLeft = b - 1
	dl = Fn5789(m, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		bj = ao
		bk = 0
		goto i
	}
	P = dl
	goto ax
ay:
	m.StepsLeft = b - 1
	do = Fn5789(m, 24)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dp = m.G1
	if dp == bi {
		bj = P
		bk = bi
		goto i
	}
	n = do
	goto az
aA:
	if l == 0 {
		goto j
	}
	if l == 0 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h+20)))
	base.MemoryCopy(m, P, dr, l)
j:
	ds = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ds
	fP = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(n))) = fQ
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	m.G0 = k + 32
	bl = n
	goto h
ai:
	dE = *(*int32)(unsafe.Add(a, _consts[35]))
	if dE == 0 {
		goto aD
	}
aE:
	Q = c + 16
	goto aj
aD:
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	dF = *(*int32)(unsafe.Add(a, uint32(d+184)))
	bm = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if dF != bm {
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d+188)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if dG != dH {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10066(m, d, bm)
	a = m.M
	b = m.StepsLeft
k:
	ap = d + 48
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	bn = dI - 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bn
	dJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dJ == 0 {
		goto aF
	}
aG:
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto aG
ak:
	bo = 0
	dL = m.G1
	if dL == 2 {
		goto aH
	}
	aq = i
	ar = 4893
	S = Q
	bp = bo
aI:
	dU = m.G1
	if dU == 2 {
		goto aJ
	}
	bq = bo
aK:
	d1 = m.G1
	if d1 == 0 {
		goto aL
	}
	as = ar
	at = bp
aM:
	d3 = m.G1
	br = 0
	if base.B2i32(d3 == br)|base.B2i32(bq == br) != 0 {
		goto aN
	}
	bs = S
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eg = m.G1
	if eg == 1 {
		o = i
		p = Q
		q = g
		r = 3
		goto a
	}
	av = bt
	goto al
aH:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(R)))
	dR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(R)+12))
	aq = dQ
	ar = dR
	S = dS
	bp = dT
	goto aI
aQ:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = au
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bt = 0
	goto l
aJ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bq = d0
	goto aK
aL:
	d2 = m.G0
	z = d2 - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ar
	as = z + 8
	at = z
	goto aM
aN:
	au = 0
	m.StepsLeft = b - 1
	d4 = Fn9417(m, aq, 4441, au, as, au)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto aQ
	}
	bs = d4
	goto aO
aP:
	m.G0 = at + 16
	bt = bs
	goto l
am:
	ei = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if 5 <= uint32(aw) {
		goto aR
	}
	bu = 0
aS:
	m.StepsLeft = b - 1
	Fn5814(m, ei, int32(int64(bu)+int64(int32(12)<<(uint(aw)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, i, 24)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, _consts[35]))
	if ek != 0 {
		goto c
	}
	U = c + 12
	goto an
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(aw<<3)+uint32(_consts[81])))
	bu = ej << 2
	goto aS
ao:
	A = 0
	em = m.G1
	if em == 2 {
		goto aT
	}
	W = U
	bv = A
	bw = A
	bx = A
aU:
	ev = m.G1
	if ev == 2 {
		goto aV
	}
	by = A
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	bE = A
	Y = bv
	bF = bw
	Z = bx
aY:
	eG = m.G1
	if eG == 0 {
		goto aZ
	}
	az = bF
a0:
	eJ = m.G1
	bM = 0
	if base.B2i32(eJ == bM)|base.B2i32(by == bM) != 0 {
		goto a1
	}
m:
	eL = m.G1
	if eL == 0 {
		goto a2
	}
n:
	eV = m.G1
	if eV == 1 {
		o = U
		p = av
		q = g
		r = 4
		goto a
	}
	goto ap
aT:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 16
	eq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	es = *(*int32)(unsafe.Add(a, uint32(V)+4))
	et = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(V)+12))
	W = er
	bv = eu
	bw = es
	bx = et
	goto aU
a3:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = aA
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = W
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = Y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	goto n
aV:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	by = eB
	goto aW
aX:
	eD = m.G0
	ax = eD - 16
	m.G0 = ax
	bz = *(*int32)(unsafe.Add(a, _consts[53]))
	bA = *(*int32)(unsafe.Add(a, _consts[35]))
	if bA != 0 {
		X = bA
		goto o
	}
	m.StepsLeft = b - 1
	bB = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		X = bC
		goto o
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	X = eE
o:
	eF = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	bE = base.B2i32(X != eF)
	Y = ax
	bF = X
	Z = bz
	goto aY
aZ:
	if bE == 0 {
		goto a4
	}
	bI = *(*int32)(unsafe.Add(a, _consts[35]))
	if bI != 0 {
		ay = bI
		goto p
	}
	m.StepsLeft = b - 1
	bJ = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		ay = bK
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	ay = eI
p:
	az = ay
	goto a0
a4:
	bG = Z + 48
	eH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = eH + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	goto m
a1:
	aA = 0
	m.StepsLeft = b - 1
	Fn11451(m, az, Z, aA, aA, W)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto a3
	}
	goto m
a2:
	m.G0 = Y + 16
	goto n
P:
	aC = bN
	goto Q
R:
	bO = 0
	eZ = m.G1
	if eZ == 2 {
		goto a5
	}
	aD = aB
	aE = 4893
	aF = aC
	bP = bO
a6:
	e8 = m.G1
	if e8 == 2 {
		goto a7
	}
	bQ = bO
a8:
	ff = m.G1
	if ff == 0 {
		goto a9
	}
	aG = aE
	aH = bP
ba:
	fh = m.G1
	bR = 0
	if base.B2i32(fh == bR)|base.B2i32(bQ == bR) != 0 {
		goto bb
	}
bc:
	fk = m.G1
	if fk == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fu = m.G1
	if fu == 1 {
		o = aC
		p = aB
		q = g
		r = 5
		goto a
	}
	goto b
a5:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aD = e4
	aE = e5
	aF = e6
	bP = e7
	goto a6
be:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = aI
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aH
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto q
a7:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	bQ = fe
	goto a8
a9:
	fg = m.G0
	B = fg - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aE
	aG = B + 8
	aH = B
	goto ba
bb:
	aI = 0
	m.StepsLeft = b - 1
	fi = Fn9417(m, aD, 4441, aI, aG, aI)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		goto be
	}
	goto bc
bd:
	m.G0 = aH + 16
	goto q
S:
	fw = *(*int32)(unsafe.Add(a, _consts[35]))
	if fw != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, _consts[53]))
	fx = *(*int32)(unsafe.Add(a, uint32(e+184)))
	bS = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if fx != bS {
		goto r
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e+188)))
	fz = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if fy != fz {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10066(m, e, bS)
	a = m.M
	b = m.StepsLeft
r:
	aJ = e + 48
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bT = fA - 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bT
	*(*int32)(unsafe.Add(a, uint32(c+12))) = bT
	fB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if fB == 0 {
		goto bf
	}
bg:
	goto c
bf:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto bg
T:
	fD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.G0 = c + 32
	m.StepsLeft = b
	return fD
}
func Fn10598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, a2, a3, a4, a5, a6, g, a7, a8, a9, ba, bb, bc, bd, e, n int32
	var k, ai, aj, L, N, be, bf, bg, bh, bi, bj, bk, o, bl, bm, ak int32
	var bn, t, h, bo, u, bp, al, p, bq, br, bs, bt, bu, v, bv, bw int32
	var bx, by, w, am, an, ao, bz, bA, bB, bC, bD, bE, bF, ap, bG, bH int32
	var O, aq, ar, as, at, au, bI, x, bJ, av, y, aw, z, bK, ax, bL int32
	var ay, az, aA, aB, aC, bM, P, Q, bN, aD, R, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, A, bW, bX, bY, bZ, aE, b0, aF, S, T, B, aG, aH int32
	var aI, aJ, aK, U, aL, aM, V, aN, aO, W, aP, aQ, b1, X, b2, aR int32
	var aS, d, q, r, b3, b4, Y, Z, aT, aU, b5, b6, b7, b8, aV, b9 int32
	var aa, ca, C, cb, cc, aW, cd, c, ce, cf, cg, i, ch, D, ci, ab int32
	var cj, ck, cl, cm, cn, co, ac, cp, cq, cr, ad, s, ae, cs, ct, cu int32
	var cv, cw, cx, cy, aX, cz, aY, af, cA, aZ, cB, cC, cD, cE, cF, cG int32
	var cH, cI, ag, cJ, cK, cL, cM, E, cN, cO, f, cP, a0, cQ, cR, ah int32
	var cS, a1, cT, F, G, H, I, J, K, cU, cV, cW, cX, cY, cZ, j int32
	var c0, c1, c2 int32
	l = 0
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	e = l0
	n = l1
	k = l2
	ai = l
	aj = l
	L = l
	N = l
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	o = l
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	t = ai
	h = aj
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	u = t
r:
	bp = m.G1
	al = 0
	if base.B2i32(bp == al)|base.B2i32(o == al) != 0 {
		goto s
	}
t:
	aE = u
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	d = aE
	q = L
	r = N
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	C = n
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(o == 1) != 0 {
		goto z
	}
	c = k
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	i = d
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	ab = C
E:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	E = i
b:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 28
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = a7
	n = bd
	k = a8
	ai = a9
	aj = ba
	L = bb
	N = bc
	goto l
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = K
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = J
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 28
	m.StepsLeft = b
	return 0
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	o = bk
	goto n
o:
	bm = m.G0
	ak = bm - 16
	m.G0 = ak
	bn = *(*int32)(unsafe.Add(a, _consts[35]))
	t = bn
	h = ak
	goto p
q:
	if t != 0 {
		aE = t
		goto u
	}
	u = h + 8
	goto r
s:
	p = 0
	bq = m.G1
	if bq == 2 {
		goto I
	}
	w = u
	am = p
	an = p
	ao = p
J:
	bz = m.G1
	if bz == 2 {
		goto K
	}
	ap = p
L:
	bG = m.G1
	if bG == 0 {
		goto M
	}
	av = p
	y = am
	aw = an
	z = ao
N:
	bK = m.G1
	if bK == 0 {
		goto O
	}
	Q = aw
P:
	bN = m.G1
	aD = 0
	if base.B2i32(bN == aD)|base.B2i32(ap == aD) != 0 {
		goto Q
	}
c:
	bP = m.G1
	if bP == 0 {
		goto R
	}
d:
	bZ = m.G1
	if bZ == 1 {
		F = n
		G = k
		H = u
		I = L
		J = N
		K = 0
		goto a
	}
	goto t
I:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+8))
	by = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bv
	am = by
	an = bw
	ao = bx
	goto J
S:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = R
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	goto d
K:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ap = bF
	goto L
M:
	bH = m.G0
	O = bH - 16
	m.G0 = O
	aq = *(*int32)(unsafe.Add(a, _consts[53]))
	ar = *(*int32)(unsafe.Add(a, _consts[35]))
	if ar != 0 {
		x = ar
		goto e
	}
	m.StepsLeft = b - 1
	as = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = as
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if au == at {
		x = at
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(au+12)))
	x = bI
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(aq+44)))
	av = base.B2i32(x != bJ)
	y = O
	aw = x
	z = aq
	goto N
O:
	if av == 0 {
		goto T
	}
	az = *(*int32)(unsafe.Add(a, _consts[35]))
	if az != 0 {
		P = az
		goto f
	}
	m.StepsLeft = b - 1
	aA = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if aC == aB {
		P = aB
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	P = bM
f:
	Q = P
	goto P
T:
	ax = z + 48
	bL = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = bL + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	goto c
Q:
	R = 0
	m.StepsLeft = b - 1
	Fn11451(m, Q, z, R, R, w)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto S
	}
	goto c
R:
	m.G0 = y + 16
	goto d
v:
	aF = *(*int32)(unsafe.Add(a, _consts[82]))
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(aF)))
	if T <= S {
		X = S
		goto g
	}
	if 174 < uint32(e) {
		goto U
	}
	B = e
V:
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	aH = 2
	aI = aG + T<<(uint(aH)%32)
	aJ = 1
	aK = T - aJ
	U = B & aK
	aL = *(*int32)(unsafe.Add(a, uint32(aI+U<<(uint(aH)%32))))
	if B != int32(uint32(aL)>>(uint(aJ)%32)) {
		goto W
	}
	aQ = U
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(aG+aQ<<2)))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b1
	X = 1
g:
	b2 = *(*int32)(unsafe.Add(a, _consts[35]))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X != 0 {
		goto Y
	}
	aS = 0
Z:
	d = aS
	q = b2
	r = aR
	goto w
U:
	B = int32(uint32(e) >> 4)
	goto V
W:
	aM = U
	V = 1
	aN = aL
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN&1 == 0 {
		X = S
		goto g
	}
	aO = 1
	W = (aM + V) & aK
	aP = *(*int32)(unsafe.Add(a, uint32(aI+W<<2)))
	if B != int32(uint32(aP)>>(uint(aO)%32)) {
		aM = W
		V = V + aO
		aN = aP
		goto aa
	}
	aQ = W
	goto X
Y:
	aS = aR
	goto Z
x:
	if q != 0 {
		goto h
	}
	b4 = m.G0
	Y = 16
	Z = b4 - Y
	m.G0 = Z
	m.StepsLeft = b - 1
	aT = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(aT+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU+Y)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+32)))
	m.G0 = Z + Y
	if b7 == b5 {
		goto h
	}
	if d != 0 {
		goto ab
	}
	aV = 1
ac:
	b9 = aV & 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b9)
	E = d
	goto b
h:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(aa)
	ca = base.B2i32(n == aa)
	if n == aa {
		E = d
		goto b
	}
	if d != 0 {
		E = d
		goto b
	}
	C = ca
	goto y
ab:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r+8))))
	aV = b8 ^ 1
	goto ac
z:
	m.StepsLeft = b - 1
	cc = Fn5789(m, 40)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cd = m.G1
	if cd == aW {
		F = C
		G = k
		H = d
		I = q
		J = r
		K = aW
		goto a
	}
	c = cc
	goto A
B:
	m.StepsLeft = b - 1
	cf = Fn5789(m, 12)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		F = C
		G = c
		H = d
		I = q
		J = r
		K = 2
		goto a
	}
	i = cf
	goto C
D:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4938
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4939
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 4940
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 4941
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	ci = *(*int32)(unsafe.Add(a, _consts[82]))
	ab = ci
	goto E
F:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	ad = ab
	s = e
	ae = i
ae:
	cs = m.G1
	if cs == 2 {
		goto af
	}
	aX = 0
ag:
	cz = m.G1
	if cz == 0 {
		goto ah
	}
	af = s
ai:
	cA = m.G1
	aZ = 0
	if base.B2i32(cA == aZ)|base.B2i32(aX == aZ) != 0 {
		goto aj
	}
ak:
	cC = m.G1
	if cC == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cM = m.G1
	if cM == 1 {
		F = ab
		G = c
		H = i
		I = q
		J = r
		K = 3
		goto a
	}
	goto G
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = cp
	s = cq
	ae = cr
	goto ae
al:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	goto i
af:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aX = cy
	goto ag
ah:
	if 174 < uint32(s) {
		goto am
	}
	aY = s
an:
	af = aY
	goto ai
am:
	aY = int32(uint32(s) >> 4)
	goto an
aj:
	m.StepsLeft = b - 1
	Fn10004(m, ad, af, ae)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto al
	}
	goto ak
H:
	cO = *(*int32)(unsafe.Add(a, _consts[35]))
	if cO == 0 {
		goto ao
	}
ap:
	m.G0 = h + 16
	m.StepsLeft = b
	return E
ao:
	f = *(*int32)(unsafe.Add(a, _consts[53]))
	cP = *(*int32)(unsafe.Add(a, uint32(f+184)))
	a0 = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if cP != a0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f+188)))
	cR = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cQ != cR {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10066(m, f, a0)
	a = m.M
	b = m.StepsLeft
j:
	ah = f + 48
	cS = *(*int32)(unsafe.Add(a, uint32(ah)))
	a1 = cS - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = a1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = a1
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cT == 0 {
		goto aq
	}
ar:
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn10616(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bc, bd, be, bf, bg, q, bh, bi, bj, bk, bl, bm, c, e, aq int32
	var ar, K, L, bn, bo, bp, bq, br, bs, bt, f, bu, bv, as, A, v int32
	var bw, N, bx, by, bz, at, au, O, P, bA, av, aw, bB, bC, bD, bE int32
	var bF, Q, bG, bH, bI, B, R, S, bJ, bK, bL, bM, bN, bO, bP, T int32
	var bQ, ax, bR, bS, U, bT, ay, bU, bV, az, aA, bW, bX, bY, bZ, b0 int32
	var b1, V, b2, b3, b4, b5, b6, W, X, b7, aB, b8, b9, ca, cb, cc int32
	var cd, ce, aC, cf, cg, ch, ci, cj, ck, cl, aD, cm, cn, C, co, aE int32
	var aF, cp, cq, aG, cr, cs, ct, cu, cv, cw, aH, cx, cy, cz, cA, cB int32
	var aI, aJ, cC, aK, h, g, cD, cE, aL, aM, cF, cG, cH, Y, cI, Z int32
	var cJ, aa, cK, cL, cM, cN, cO, ab, cP, cQ, cR, d, aN, aO, cS, cT int32
	var cU, cV, cW, cX, cY, w, cZ, c0, aP, ac, x, c1, c2, aQ, aR, aS int32
	var D, c3, aT, c4, c5, ad, c6, r, aU, c7, aV, c8, i, y, c9, da int32
	var aW, db, E, dc, ae, F, dd, de, df, aX, af, aY, dg, ag, aZ, dh int32
	var di, ah, dj, dk, dl, G, H, I, dm, dn, do, dp, dq, dr, ai, ds int32
	var dt, du, a0, dv, s, dw, J, dx, a1, dy, dz, z, dA, dB, dC, dD int32
	var dE, j, dF, dG, aj, dH, a2, a3, ak, a4, dI, al, a5, dJ, am, dK int32
	var dL, dM, dN, dO, a6, dP, dQ, a7, a8, dR, dS, dT, dU, dV, dW, dX int32
	var a9, dY, dZ, an, d0, d1, ao, ap, d2, ba, d3, d4, d5, d6, d7, d8 int32
	var d9, ea, bb, eb, ec, ed, ee, ef, k, l, n, o, p, eg, eh, ei int32
	var ej, ek, el, t, em, en, eo int32
	u = 0
	bc = m.G1
	if bc == 2 {
		goto h
	}
	c = l0
	e = l1
	aq = u
	ar = u
	K = u
	L = u
i:
	bn = m.G1
	if bn == 2 {
		goto j
	}
	f = u
k:
	bu = m.G1
	if bu == 0 {
		goto l
	}
	A = aq
	v = ar
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	O = A
	P = K
o:
	bA = m.G1
	av = 0
	if base.B2i32(bA == av)|base.B2i32(f == av) != 0 {
		goto p
	}
q:
	b6 = m.G1
	if b6 == 0 {
		goto r
	}
	W = O
	X = P
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	aK = W
u:
	h = X
	g = aK
v:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto w
	}
	aL = base.B2i32(g != 2)
x:
	if aL != 0 {
		goto y
	}
	aM = 1
z:
	if aM != 0 {
		goto A
	}
	Z = c
B:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	s = Z
D:
	dw = m.G1
	if dw != 0 {
		goto E
	}
	J = v + 15
F:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	z = J
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 5) != 0 {
		goto K
	}
	j = s
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	a2 = j
	a3 = z
N:
	ak = a2
	a4 = a3
O:
	dI = m.G1
	if dI == 0 {
		goto P
	}
	al = ak
	a5 = a4
Q:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bh
	e = bm
	aq = bi
	ar = bj
	K = bk
	L = bl
	goto i
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = p
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = L
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
j:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	f = bt
	goto k
l:
	bv = m.G0
	as = bv - 16
	m.G0 = as
	A = base.B2i32(c <= 0)
	v = as
	goto m
n:
	if A != 0 {
		at = A
		au = K
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	bx = base.B2i32(c == 1)
	if c == 1 {
		W = bx
		X = N
		goto s
	}
	by = base.B2i32(c != 2)
	if c != 2 {
		at = by
		au = N
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	h = N
	g = bz
	goto v
d:
	O = at
	P = au
	goto o
p:
	aw = 2
	bB = m.G1
	if bB == aw {
		goto U
	}
	B = c
	R = 1
	S = aw
V:
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	T = 0
X:
	bQ = m.G1
	ax = 0
	if base.B2i32(bQ == ax)|base.B2i32(T == ax) != 0 {
		goto Y
	}
	U = B
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(T == 1) != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
ad:
	b5 = m.G1
	if b5 == 1 {
		k = c
		l = e
		n = O
		o = P
		p = 0
		goto a
	}
	goto q
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	B = bG
	R = bH
	S = bI
	goto V
e:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aA
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = az
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto ad
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	T = bP
	goto X
Y:
	m.StepsLeft = b - 1
	bR = Fn10814(m, B, R, S)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		az = B
		aA = 0
		goto e
	}
	U = bR
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5224(m, U)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bU = m.G1
	if bU == ay {
		az = U
		aA = ay
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aB = 0
	b8 = m.G1
	if b8 == 2 {
		goto ae
	}
	aC = aB
af:
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	aD = aB
ah:
	cm = m.G1
	if cm == 0 {
		goto ai
	}
	C = aC
aj:
	co = m.G1
	aE = 0
	if base.B2i32(co == aE)|base.B2i32(aD == aE) != 0 {
		goto ak
	}
	aG = C
al:
	cr = m.G1
	if cr == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = 1
	cC = m.G1
	if cC == aJ {
		k = c
		l = e
		n = W
		o = X
		p = aJ
		goto a
	}
	aK = aI
	goto u
ae:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = ce
	goto af
an:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aF
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aH
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = C
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aH
	aI = 0
	goto f
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aD = cl
	goto ah
ai:
	cn = *(*int32)(unsafe.Add(a, _consts[37]))
	C = cn
	goto aj
ak:
	aF = 0
	m.StepsLeft = b - 1
	cp = Fn8067(m, C, aF)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto an
	}
	aG = cp
	goto al
am:
	aI = aG
	goto f
w:
	aL = L
	goto x
y:
	aM = cD
	goto z
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 2) != 0 {
		goto ao
	}
	Y = c
ap:
	cI = m.G1
	if cI == 0 {
		ak = Y
		a4 = e
		goto O
	}
	Z = Y
	goto B
ao:
	m.StepsLeft = b - 1
	cG = Fn10617(m, c, e)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		k = c
		l = e
		n = g
		o = h
		p = 2
		goto a
	}
	Y = cG
	goto ap
C:
	aa = 0
	cK = m.G1
	if cK == 2 {
		goto aq
	}
	d = h
	aN = aa
	aO = aa
ar:
	cS = m.G1
	if cS == 2 {
		goto as
	}
	w = aa
at:
	cZ = m.G1
	if cZ == 0 {
		goto au
	}
	ac = aN
	x = aO
av:
	c1 = m.G1
	if c1|ac == 0 {
		goto aw
	}
	D = ac
ax:
	c3 = m.G1
	aT = 0
	if base.B2i32(c3 == aT)|base.B2i32(w == aT) != 0 {
		goto ay
	}
	ad = d
az:
	c6 = m.G1
	if c6 == 0 {
		af = ad
		aY = D
		goto aA
	}
	r = ad
	aU = D
aB:
	c7 = m.G1
	if c7 == 0 {
		goto aC
	}
	i = r
	y = aU
c:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(w == 1) != 0 {
		goto aD
	}
	E = y
aE:
	dc = m.G1
	if base.B2i32(dc == 0)&base.B2i32(E == 2) != 0 {
		ag = i
		aZ = E
		goto aF
	}
	ae = i
	F = E
aG:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(w == 2) != 0 {
		goto aH
	}
	aX = ae
aI:
	af = aX
	aY = F
aA:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	ag = af
	aZ = aY
aF:
	dh = m.G1
	if dh == 0 {
		goto aK
	}
	ah = ag
aL:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(w == 3) != 0 {
		goto aM
	}
aN:
	dl = m.G1
	if dl == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dv = m.G1
	if dv == 1 {
		k = Z
		l = e
		n = g
		o = h
		p = 3
		goto a
	}
	s = a0
	goto D
aq:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	d = cP
	aN = cR
	aO = cQ
	goto ar
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = I
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = G
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = x
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 12
	a0 = 0
	goto g
as:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	w = cY
	goto at
au:
	c0 = m.G0
	aP = c0 - 16
	m.G0 = aP
	ac = base.B2i32(d&255 == 14)
	x = aP
	goto av
aw:
	c2 = base.B2i32(d == 0)
	if d == 0 {
		i = d
		y = c2
		goto c
	}
	aQ = d & 3
	if aQ != 0 {
		i = d
		y = aQ
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.B2i32(aR&31 != 20)
	if aR&31 != 20 {
		r = d
		aU = aS
		goto aB
	}
	D = aS
	goto ax
ay:
	m.StepsLeft = b - 1
	c4 = Fn9950(m, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		G = d
		H = D
		I = 0
		goto b
	}
	ad = c4
	goto az
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	c8 = base.B2i32(aV&31 != 5)
	if aV&31 != 5 {
		i = r
		y = c8
		goto c
	}
	ae = r
	F = r
	goto aG
aD:
	m.StepsLeft = b - 1
	da = Fn7639(m, i, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	aW = 1
	db = m.G1
	if db == aW {
		G = i
		H = y
		I = aW
		goto b
	}
	E = da
	goto aE
aH:
	m.StepsLeft = b - 1
	de = Fn9962(m, F)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		G = ae
		H = F
		I = 2
		goto b
	}
	aX = de
	goto aI
aJ:
	m.G0 = x + 16
	a0 = af
	goto g
aK:
	*(*int32)(unsafe.Add(a, uint32(x))) = ag
	di = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = di
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5050(m, ah, 25250431, x)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		G = ah
		H = aZ
		I = 3
		goto b
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	J = e
	goto F
G:
	a1 = 1
	m.StepsLeft = b - 1
	dy = Fn10598(m, s, a1, J)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == a1 {
		k = s
		l = J
		n = g
		o = h
		p = 4
		goto a
	}
	z = dy
	goto H
I:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(v)+15)))
	if dB == 1 {
		al = s
		a5 = z
		goto Q
	}
	goto J
K:
	m.StepsLeft = b - 1
	dD = Fn5789(m, 16)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = s
		l = z
		n = g
		o = h
		p = 5
		goto a
	}
	j = dD
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 4947
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(z)))
	aj = dG + 28
	dH = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dH
	*(*int32)(unsafe.Add(a, uint32(aj))) = j
	a2 = 2
	a3 = aj
	goto N
P:
	m.G0 = v + 16
	m.StepsLeft = b
	return ak
R:
	am = 0
	dK = m.G1
	if dK == 2 {
		goto aP
	}
	a7 = am
	a8 = am
aQ:
	dR = m.G1
	if dR == 2 {
		goto aR
	}
	a9 = am
aS:
	dY = m.G1
	if dY == 0 {
		goto aT
	}
	ao = a7
	ap = a8
aU:
	d2 = m.G1
	ba = 0
	if base.B2i32(d2 == ba)|base.B2i32(a9 == ba) != 0 {
		goto aV
	}
aW:
	d4 = m.G1
	if d4 == 0 {
		goto aX
	}
aY:
	ee = m.G1
	if ee == 1 {
		k = al
		l = a5
		n = g
		o = h
		p = 6
		goto a
	}
	goto S
aP:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 8
	dO = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(a6)))
	dQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	a7 = dQ
	a8 = dP
	goto aQ
aZ:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ap
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ao
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto aY
aR:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	a9 = dX
	goto aS
aT:
	dZ = m.G0
	an = dZ - 16
	m.G0 = an
	d0 = *(*int32)(unsafe.Add(a, _consts[83]))
	m.StepsLeft = b - 1
	d1 = Fn9970(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an))) = d1
	ao = d0
	ap = an
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5050(m, ao, 25210587, ap)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, al, am, an, ao, ap, g, aq, ar, as, at, au, av, d, l, h int32
	var B, C, D, aw, ax, ay, az, aA, aB, aC, t, aD, aE, E, F, G int32
	var c, H, n, u, aF, q, I, v, aG, aH, J, K, w, x, L, aI int32
	var N, y, O, aJ, P, i, r, o, s, Q, aK, R, S, p, T, U int32
	var V, aL, W, X, Y, Z, z, aM, aa, ab, ac, ad, ae, aN, aO, af int32
	var aP, f, aQ, ag, A, aR, ah, aS, aT, e, aU, aV, aW, ai, aX, aY int32
	var aj, ak, aZ, a0, a1, a2, a3, a4, j, a5, a6, a7 int32
	_ = aW
	k = 0
	al = m.G1
	if al == 2 {
		goto j
	}
	d = l0
	l = l1
	h = l3
	B = k
	C = k
	D = k
k:
	aw = m.G1
	if aw == 2 {
		goto l
	}
	t = k
m:
	aD = m.G1
	if aD == 0 {
		goto n
	}
	c = B
	H = k
	n = C
	u = D
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	A = d
q:
	aR = m.G1
	ah = 0
	if base.B2i32(aR == ah)|base.B2i32(t == ah) != 0 {
		goto r
	}
s:
	aT = m.G1
	if aT == 0 {
		goto c
	}
	e = A
a:
	aU = m.G1
	if aU == 0 {
		goto t
	}
u:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
c:
	aY = m.G1
	if aY == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
j:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aq
	l = av
	h = ar
	B = as
	C = at
	D = au
	goto k
f:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ak
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = u
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	m.StepsLeft = b
	return
l:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto m
n:
	aE = m.G0
	E = aE - 16
	m.G0 = E
	F = l + 12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	c = G
	H = base.B2i32(G == 0)
	n = E
	u = F
	goto o
p:
	if H != 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if q == 0 {
		e = d
		goto a
	}
	I = c & 3
	if I == 0 {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if K&67108864 != 0 {
		e = d
		goto a
	}
	w = K
g:
	if q&3 != 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(q)))
	if x&31 != 26 {
		goto d
	}
	if x&127002 == 53274 {
		goto d
	}
	if x&131072 != 0 {
		goto z
	}
	L = 1610612736
A:
	N = L
B:
	if w != N {
		e = d
		goto a
	}
	if I != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 != 26 {
		goto e
	}
	if y&127002 == 53274 {
		goto e
	}
	if y&131072 != 0 {
		goto C
	}
	O = 1610612736
D:
	P = O
E:
	i = 0
	if 174 < uint32(l2) {
		goto F
	}
	r = l2
G:
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	s = o + P&524287*20
	Q = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if Q == 0 {
		goto h
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if uint32(aK) < 10 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	S = R + Q<<4 - 16
	if S == 0 {
		f = i
		goto b
	}
	p = S
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if r != T {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ad = o + aL&524287*20
J:
	ae = 20
	aN = base.I32_div_s(ad-o, ae)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(o+aN&524287*ae+16))))
	af = 1
	aP = aO - af
	*(*uint8)(unsafe.Add(a, uint32(n+15))) = uint8(aP)
	f = af
b:
	if f == 0 {
		e = d
		goto a
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	*(*int32)(unsafe.Add(a, uint32(c+aQ<<2+12))) = h
	if h == 0 {
		goto c
	}
	ag = h & 3
	if ag != 0 {
		goto c
	}
	A = ag
	goto q
y:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(v&31 == 26)&base.B2i32(v&127002 != 53274) == 0 {
		goto K
	}
	if v&131072 != 0 {
		goto L
	}
	J = 1610612736
M:
	w = J
	goto g
K:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	if aG&4 != 0 {
		e = d
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = aH
	goto g
L:
	J = 1879048193
	goto M
d:
	aI = *(*int32)(unsafe.Add(a, uint32(q+8)))
	N = aI
	goto B
z:
	L = 1879048193
	goto A
e:
	aJ = *(*int32)(unsafe.Add(a, uint32(c+8)))
	P = aJ
	goto E
C:
	O = 1879048193
	goto D
F:
	r = int32(uint32(l2) >> 4)
	goto G
h:
	Y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if Y == 524287 {
		f = i
		goto b
	}
	Z = Y
	z = s
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if aM == r {
		ad = z
		goto J
	}
	aa = 524287
	ab = o + Z&aa*20
	ac = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if ac != aa {
		Z = ac
		z = ab
		goto N
	}
	f = i
	goto b
O:
	f = i
	goto b
i:
	X = R + W<<4 - 16
	if X != 0 {
		p = X
		goto H
	}
	goto O
I:
	if uint32(r) < uint32(T) {
		goto P
	}
	V = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if V != 0 {
		W = V
		goto i
	}
	f = i
	goto b
P:
	U = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if U == 0 {
		f = i
		goto b
	}
	W = U
	goto i
r:
	m.StepsLeft = b - 1
	Fn5620(m, c, h)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		aj = A
		ak = 0
		goto f
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	goto u
v:
	m.StepsLeft = b - 1
	aW = Fn10631(m, e, l)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aX = m.G1
	if aX == ai {
		aj = e
		ak = ai
		goto f
	}
	goto c
w:
	m.G0 = n + 16
	goto x
}
func Fn10736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bd, be, bf, bg, bh, e, bi, bj, bk, bl, bm, bn, bo, bp, c int32
	var l, p, aj, I, ak, q, r, bq, br, bs, bt, bu, bv, bw, s, bx int32
	var by, al, bz, t, d, bA, u, bB, am, n, bC, bD, bE, bF, bG, v int32
	var bH, bI, bJ, bK, w, an, ao, ap, bL, bM, bN, bO, bP, bQ, bR, aq int32
	var bS, bT, J, ar, as, at, au, av, bU, x, bV, aw, y, ax, z, bW int32
	var ay, bX, az, aA, aB, aC, aD, bY, K, L, bZ, aE, N, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, A, b8, b9, ca, cb, aF, cc, cd, f, O, ce int32
	var aG, cf, P, cg, Q, ch, ci, cj, ck, cl, aH, cm, cn, aI, aJ, co int32
	var cp, cq, cr, cs, ct, cu, aK, cv, cw, aL, cx, B, C, cy, cz, aM int32
	var D, cA, aN, cB, cC, aO, R, cD, cE, cF, cG, cH, cI, cJ, aP, cK int32
	var cL, cM, aQ, aR, cN, j, cO, cP, cQ, cR, aS, k, S, cS, aT, cT int32
	var E, T, U, cU, cV, cW, aU, cX, cY, aV, o, aW, cZ, aX, F, c0 int32
	var aY, V, G, W, H, aZ, a0, a1, a2, a3, X, a4, a5, Y, a6, a7 int32
	var Z, a8, a9, c1, aa, ba, ab, c2, g, c3, bb, c4, c5, ac, c6, bc int32
	var c7, ad, ae, af, ag, ah, ai, c8, c9, da, db, dc, dd, h, de, df int32
	var dg int32
	var dh, di int64
	i = 0
	bd = m.G1
	if bd == 2 {
		goto n
	}
	c = l0
	l = l1
	p = l2
	aj = i
	I = i
	ak = i
	q = i
	r = i
o:
	bq = m.G1
	if bq == 2 {
		goto p
	}
	s = i
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	t = aj
	d = ak
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	u = t
u:
	bB = m.G1
	am = 0
	if base.B2i32(bB == am)|base.B2i32(s == am) != 0 {
		goto v
	}
w:
	aF = u
x:
	cc = m.G1
	if cc == 0 {
		goto y
	}
	f = aF
	O = I
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	P = O
B:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(s == 1) != 0 {
		goto C
	}
	j = P
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	k = q
	S = r
F:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	E = c
	T = j
	U = S
H:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(s == 2) != 0 {
		goto I
	}
	aU = E
J:
	cX = m.G1
	if cX == 0 {
		goto K
	}
	aV = k
L:
	o = aV
a:
	if o != 0 {
		goto M
	}
	aW = f
N:
	cZ = m.G1
	if cZ != 0 {
		goto O
	}
	aX = aW
P:
	F = aX
b:
	c0 = m.G1
	if c0 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bi
	l = bp
	p = bj
	aj = bk
	I = bl
	ak = bm
	q = bn
	r = bo
	goto o
c:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = ai
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ah
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 32
	m.StepsLeft = b
	return 0
p:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	s = bw
	goto q
r:
	by = m.G0
	al = by - 16
	m.G0 = al
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	t = bz
	d = al
	goto s
t:
	if t != 0 {
		aF = t
		goto x
	}
	u = d + 8
	goto u
v:
	n = 0
	bC = m.G1
	if bC == 2 {
		goto R
	}
	w = u
	an = n
	ao = n
	ap = n
S:
	bL = m.G1
	if bL == 2 {
		goto T
	}
	aq = n
U:
	bS = m.G1
	if bS == 0 {
		goto V
	}
	aw = n
	y = an
	ax = ao
	z = ap
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	L = ax
Y:
	bZ = m.G1
	aE = 0
	if base.B2i32(bZ == aE)|base.B2i32(aq == aE) != 0 {
		goto Z
	}
d:
	b1 = m.G1
	if b1 == 0 {
		goto aa
	}
e:
	cb = m.G1
	if cb == 1 {
		ad = c
		ae = u
		af = I
		ag = q
		ah = r
		ai = 0
		goto c
	}
	goto w
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bH
	an = bK
	ao = bI
	ap = bJ
	goto S
ab:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = N
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	goto e
T:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aq = bR
	goto U
V:
	bT = m.G0
	J = bT - 16
	m.G0 = J
	ar = *(*int32)(unsafe.Add(a, _consts[53]))
	as = *(*int32)(unsafe.Add(a, _consts[35]))
	if as != 0 {
		x = as
		goto f
	}
	m.StepsLeft = b - 1
	at = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if av == au {
		x = au
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(av+12)))
	x = bU
f:
	bV = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	aw = base.B2i32(x != bV)
	y = J
	ax = x
	z = ar
	goto W
X:
	if aw == 0 {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, _consts[35]))
	if aA != 0 {
		K = aA
		goto g
	}
	m.StepsLeft = b - 1
	aB = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aB
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	if aD == aC {
		K = aC
		goto g
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	K = bY
g:
	L = K
	goto Y
ac:
	ay = z + 48
	bX = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bX + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	*(*int32)(unsafe.Add(a, uint32(w))) = az
	goto d
Z:
	N = 0
	m.StepsLeft = b - 1
	Fn11451(m, L, z, N, N, w)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ab
	}
	goto d
aa:
	m.G0 = y + 16
	goto e
y:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	f = c + 16
	O = base.B2i32(cd&1 == 0)
	goto z
A:
	if O != 0 {
		F = f
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+96)))
	cf = base.B2i32(aG == 0)
	if aG == 0 {
		F = f
		goto b
	}
	P = cf
	goto B
C:
	Q = 0
	ch = m.G1
	if ch == 2 {
		goto ad
	}
	aI = Q
	aJ = Q
ae:
	co = m.G1
	if co == 2 {
		goto af
	}
	aK = Q
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	B = aI
	C = aJ
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	D = B
ak:
	cA = m.G1
	aN = 0
	if base.B2i32(cA == aN)|base.B2i32(aK == aN) != 0 {
		goto al
	}
	aO = D
am:
	R = aO
h:
	cD = m.G1
	if cD == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = 1
	cN = m.G1
	if cN == aR {
		ad = c
		ae = f
		af = P
		ag = q
		ah = r
		ai = aR
		goto c
	}
	j = aQ
	goto D
ad:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aH)))
	cn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	aI = cm
	aJ = cn
	goto ae
ao:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = D
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = C
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aQ = 0
	goto i
af:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aK = cu
	goto ag
ah:
	cw = m.G0
	aL = cw - 16
	m.G0 = aL
	cx = *(*int32)(unsafe.Add(a, _consts[86]))
	B = cx
	C = aL
	goto ai
aj:
	if B == 0 {
		goto ap
	}
	cz = *(*int32)(unsafe.Add(a, _consts[87]))
	if cz == 0 {
		R = B
		goto h
	}
	m.StepsLeft = b - 1
	aM = Fn11107(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aM
	D = aM
	goto ak
ap:
	R = 28490624
	goto h
al:
	m.StepsLeft = b - 1
	cB = Fn11161(m, D)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto ao
	}
	aO = cB
	goto am
an:
	m.G0 = C + 16
	aQ = R
	goto i
E:
	if j == 0 {
		goto j
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if cP != 0 {
		goto j
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if cQ != 1 {
		F = f
		goto b
	}
j:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aS = 0
	k = aS
	S = base.B2i32(cR&1 == aS)
	goto F
G:
	if S != 0 {
		o = k
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aT == 0 {
		o = k
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j)))
	E = aT
	T = cT
	U = d + 12
	goto H
I:
	m.StepsLeft = b - 1
	cV = Fn9397(m, E, T, U)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ad = E
		ae = f
		af = T
		ag = k
		ah = U
		ai = 2
		goto c
	}
	aU = cV
	goto J
K:
	if aU == 0 {
		o = k
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = cY
	goto L
M:
	aW = o
	goto N
O:
	aX = f
	goto P
Q:
	aY = 0
	V = *(*int32)(unsafe.Add(a, uint32(F+20)))
	if V == aY {
		ab = aY
		goto k
	}
	G = 0
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W <= G {
		aa = G
		goto l
	}
	if 174 < uint32(l) {
		goto aq
	}
	H = l
ar:
	aZ = *(*int32)(unsafe.Add(a, uint32(V+12)))
	a0 = 2
	a1 = aZ + W<<(uint(a0)%32)
	a2 = 1
	a3 = W - a2
	X = H & a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a1+X<<(uint(a0)%32))))
	if H != int32(uint32(a4)>>(uint(a2)%32)) {
		goto as
	}
	a9 = X
at:
	c1 = *(*int32)(unsafe.Add(a, uint32(aZ+a9<<2)))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c1
	aa = 1
l:
	if aa == 0 {
		ab = G
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = *(*int64)(unsafe.Add(a, uint32(ba)))
	*(*int64)(unsafe.Add(a, uint32(p))) = dh
	di = *(*int64)(unsafe.Add(a, uint32(ba)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = di
	ab = 1
k:
	c2 = *(*int32)(unsafe.Add(a, _consts[35]))
	if c2 == 0 {
		goto au
	}
av:
	m.G0 = d + 16
	m.StepsLeft = b
	return ab
aq:
	H = int32(uint32(l) >> 4)
	goto ar
as:
	a5 = X
	Y = 1
	a6 = a4
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a6&1 == 0 {
		aa = G
		goto l
	}
	a7 = 1
	Z = (a5 + Y) & a3
	a8 = *(*int32)(unsafe.Add(a, uint32(a1+Z<<2)))
	if H != int32(uint32(a8)>>(uint(a7)%32)) {
		a5 = Z
		Y = Y + a7
		a6 = a8
		goto aw
	}
	a9 = Z
	goto at
au:
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	c3 = *(*int32)(unsafe.Add(a, uint32(g+184)))
	bb = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if c3 != bb {
		goto m
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g+188)))
	c5 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c4 != c5 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn10066(m, g, bb)
	a = m.M
	b = m.StepsLeft
m:
	ac = g + 48
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	bc = c6 - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bc
	*(*int32)(unsafe.Add(a, uint32(d+8))) = bc
	c7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if c7 == 0 {
		goto ax
	}
ay:
	goto av
ax:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10048(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto ay
}
func Fn10894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, aZ, f, c, d int32
	var g, ac, ad, a0, a1, a2, a3, a4, a5, a6, F, a7, a8, s, o, a9 int32
	var G, p, ae, ba, j, v, af, bb, ag, ah, ai, H, aj, bc, I, w int32
	var J, bd, ak, be, bf, K, bg, al, bh, bi, L, am, bj, bk, N, O int32
	var P, an, bl, bm, ao, Q, ap, aq, ar, as, at, R, bn, bo, k, h int32
	var l, n, bp, x, bq, S, br, bs, bt, bu, bv, y, bw, bx, by, bz int32
	var bA, T, z, q, au, av, bB, bC, bD, bE, bF, bG, bH, U, bI, aw int32
	var A, ax, ay, az, bJ, B, V, W, bK, bL, bM, X, bN, bO, Y, Z int32
	var E, aa, bP, aA, bQ, bR, i, bS, bT, bU, aB, bV, t, bW, bX, aC int32
	var aD, bY, bZ, b0, b1, b2, b3, C, b4, b5, b6, aE, aF, b7, ab, b8 int32
	var aG, b9, aH, ca, aI, aJ, e, cb, aK, aL, aM, aN, aO, cc, cd, ce int32
	var cf, cg, ch, u, ci, cj, ck int32
	D = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	f = l0
	c = l1
	d = l2
	g = l3
	ac = D
	ad = D
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	F = D
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	s = ac
	o = ad
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	j = s
	v = o
	af = D
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	I = f
	w = g
	J = v
r:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(F == ak) != 0 {
		goto s
	}
	K = I
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	as = K
	at = w
	R = J
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
x:
	k = as
	h = at
	l = j
	n = R
b:
	bp = m.G1
	if bp != 0 {
		goto y
	}
	x = 10
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(F == 1) != 0 {
		goto A
	}
	ab = h
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aJ = x
D:
	e = aJ
a:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+20))
	f = aU
	c = aV
	d = aW
	g = aX
	ac = aY
	ad = aZ
	goto j
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aO
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aN
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	F = a6
	goto l
m:
	a8 = int32(*(*uint16)(unsafe.Add(a, _consts[88])))
	s = a8 & 8192
	o = base.B2i32(c != d)
	goto n
o:
	if o == 0 {
		goto F
	}
	if s != 0 {
		k = f
		h = g
		l = s
		n = o
		goto b
	}
	p = 0
	if c == p {
		e = p
		goto a
	}
	if c&3 != 0 {
		goto G
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, _consts[3]))
	j = p
	v = ae
	af = base.B2i32(ae != ba)
	goto p
F:
	if s != 0 {
		k = f
		h = g
		l = s
		n = o
		goto b
	}
	G = 6
	if c == 0 {
		e = G
		goto a
	}
	if c&3 == 0 {
		k = f
		h = g
		l = G
		n = o
		goto b
	}
	e = G
	goto a
G:
	if c&1 == 0 {
		e = p
		goto a
	}
	if d == 0 {
		e = p
		goto a
	}
	if d&3 == 0 {
		k = f
		h = g
		l = p
		n = o
		goto b
	}
	e = p
	goto a
q:
	if af != 0 {
		as = f
		at = g
		R = v
		goto v
	}
	if d == 0 {
		k = f
		h = g
		l = j
		n = v
		goto b
	}
	if d&3 != 0 {
		k = f
		h = g
		l = j
		n = v
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = base.B2i32(ag&31 != 5)
	if ag&31 != 5 {
		k = f
		h = g
		l = j
		n = ah
		goto b
	}
	ai = 12
	H = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+ai)))
	bc = base.B2i32(H != aj)
	if H != aj {
		e = j
		goto a
	}
	I = bc
	w = H
	J = ah
	goto r
s:
	m.StepsLeft = b - 1
	be = Fn9630(m, c, d)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		aK = I
		aL = w
		aM = j
		aN = J
		aO = 0
		goto e
	}
	K = be
	goto t
u:
	if K == 0 {
		e = j
		goto a
	}
	al = c + 16
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bh&32 != 0 {
		goto H
	}
	L = al
I:
	am = d + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if bj&32 != 0 {
		goto J
	}
	N = am
K:
	if N == L {
		goto L
	}
	if w != 0 {
		goto M
	}
N:
	aq = 0
O:
	if aq != 0 {
		goto P
	}
	ar = 6
Q:
	m.StepsLeft = b
	return ar
H:
	bi = *(*int32)(unsafe.Add(a, uint32(al)))
	L = bi
	goto I
J:
	bk = *(*int32)(unsafe.Add(a, uint32(am)))
	N = bk
	goto K
L:
	m.StepsLeft = b
	return 6
M:
	O = L
	P = N
	an = w
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ao = bl - bm
	if ao != 0 {
		aq = ao
		goto O
	}
	Q = 1
	ap = an - Q
	if ap != 0 {
		O = O + Q
		P = P + Q
		an = ap
		goto R
	}
	goto N
P:
	ar = 0
	goto Q
w:
	bo = *(*int32)(unsafe.Add(a, _consts[33]))
	if bo == R {
		e = j
		goto a
	}
	goto x
y:
	x = l
	goto z
A:
	S = 0
	br = m.G1
	if br == 2 {
		goto S
	}
	T = k
	z = h
	q = c
	au = S
	av = S
T:
	bB = m.G1
	if bB == 2 {
		goto U
	}
	U = S
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	B = q
	V = au
	W = av
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	Y = T
	Z = z
	E = B
	aa = V
Z:
	bP = m.G1
	aA = 0
	if base.B2i32(bP == aA)|base.B2i32(U == aA) != 0 {
		goto aa
	}
	i = aa
ab:
	bS = m.G1
	if bS == 0 {
		goto ac
	}
ad:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(U == 1) != 0 {
		goto ae
	}
af:
	t = i
c:
	bW = m.G1
	if bW == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aK = k
		aL = h
		aM = x
		aN = n
		aO = aF
		goto e
	}
	ab = aE
	goto B
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(y)))
	bx = *(*int32)(unsafe.Add(a, uint32(y)+8))
	by = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	T = bw
	z = bA
	q = bx
	au = by
	av = bz
	goto T
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aD
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = W
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 20
	aE = 0
	goto f
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	U = bH
	goto V
W:
	if q == 0 {
		goto h
	}
	if q&3 != 0 {
		goto h
	}
	A = q + 4
d:
	ax = *(*int32)(unsafe.Add(a, uint32(A)))
	ay = 4
	az = *(*int32)(unsafe.Add(a, uint32(z+ay)))
	bJ = *(*int32)(unsafe.Add(a, uint32(az+ay)))
	B = az
	V = base.B2i32(ax != bJ)
	W = ax
	goto X
h:
	switch q {
	case 0:
		A = 28506500
		goto d
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if q&1 != 0 {
		goto aj
	}
	aw = 28507996
ak:
	A = aw
	goto d
ai:
	A = 28506496
	goto d
ah:
	A = 28506492
	goto d
aj:
	aw = 28506428
	goto ak
Y:
	if V != 0 {
		goto al
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B+8)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+2)))
	if bM&128 == 0 {
		t = B
		goto c
	}
al:
	X = 27870496
	if B == X {
		t = X
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(z)))
	Y = z + 4
	Z = bO
	E = bN
	aa = X
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn10837(m, Z, W)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aC = aa
		aD = 0
		goto g
	}
	i = bQ
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Y))) = i
	if E == 0 {
		t = i
		goto c
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bT&64 != 0 {
		t = i
		goto c
	}
	if i&3 != 0 {
		t = i
		goto c
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5620(m, E, i)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		aC = i
		aD = aB
		goto g
	}
	goto af
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(t+8)))
	aE = bX
	goto f
C:
	if ab == 0 {
		e = x
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if b9&15 != 1 {
		e = x
		goto a
	}
	if c == d {
		goto am
	}
	aH = 0
an:
	ca = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	if ca != 3689 {
		goto ao
	}
	aI = aH
ap:
	aJ = aI
	goto D
am:
	aH = 6
	goto an
ao:
	aI = 10
	goto ap
E:
	m.StepsLeft = b
	return e
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bM, bN, bO, bP, bQ, p, bR, bS, bT, bU, bV, bW, aN, c, J int32
	var aO, q, r, bX, bY, bZ, b0, b1, b2, b3, k, b4, b5, aP, K, l int32
	var b6, A, b7, aQ, b8, aR, aS, b9, ca, cb, cc, cd, ce, cf, aT, cg int32
	var ch, ci, cj, ck, cl, cm, aU, cn, co, L, cp, aV, cq, cr, al, cs int32
	var ct, cu, cv, cw, cx, aW, cy, cz, cA, cB, cC, aX, cD, am, cE, an int32
	var cF, N, cG, cH, cI, cJ, cK, O, cL, cM, cN, cO, n, aY, aZ, a0 int32
	var cP, cQ, cR, cS, cT, cU, cV, P, cW, a1, cX, Q, cY, cZ, a2, R int32
	var s, S, c0, a3, c1, c2, o, c3, T, c4, c5, a4, c6, c7, c8, c9 int32
	var da, a5, db, ao, ap, aq, dc, dd, de, df, dg, dh, U, di, dj, dk int32
	var a6, a7, dl, ar, dm, V, dn, a8, as, at, a9, do, ba, d, f, g int32
	var dp, dq, dr, ds, dt, du, dv, dw, W, dx, dy, dz, dA, dB, dC, dD int32
	var dE, bb, dF, dG, bc, dH, dI, dJ, dK, dL, dM, bd, dN, dO, dP, dQ int32
	var dR, be, dS, h, dT, dU, bf, bg, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var X, d3, d4, d5, d6, d7, d8, d9, ea, bh, eb, ec, bi, ed, ee, ef int32
	var eg, eh, ei, bj, ej, ek, el, em, en, bk, eo, e, ep, eq, er, Y int32
	var es, et, eu, ev, ew, B, ex, ey, ez, eA, eB, i, C, au, av, aw int32
	var eC, eD, eE, eF, eG, eH, eI, Z, eJ, aa, eK, eL, bl, eM, bm, bn int32
	var eN, bo, ab, bp, ac, D, E, eO, bq, eP, eQ, j, eR, eS, ad, br int32
	var ax, eT, eU, bs, eV, bt, ae, bu, bv, bw, eW, eX, eY, ay, az, aA int32
	var aB, aC, eZ, e0, e1, e2, e3, e4, F, e5, e6, e7, bx, e8, by, bz int32
	var bA, e9, bB, bC, bD, aD, af, aE, aF, aG, fa, G, ag, ah, ai, aj int32
	var fb, bE, fc, fd, fe, ff, fg, aH, fh, fi, fj, H, aI, bF, fk, fl int32
	var fm, fn, fo, fp, fq, aJ, fr, fs, ak, bG, ft, bH, bI, fu, fv, fw int32
	var fx, aK, fy, bJ, fz, fA, bK, bL, fB, fC, fD, fE, fF, fG, aL, fH int32
	var fI, fJ, fK, fL, t, u, v, w, x, y, fM, fN, fO, fP, fQ, fR int32
	var z, fS, fT, fU int32
	var aM int64
	I = 0
	bM = m.G1
	if bM == 2 {
		goto o
	}
	aN = l0
	c = l1
	J = l2
	aO = I
	q = I
	r = I
p:
	bX = m.G1
	if bX == 2 {
		goto q
	}
	k = I
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	K = aN
	l = aO
t:
	b6 = m.G1
	if b6 == 0 {
		goto u
	}
	A = J
v:
	b7 = m.G1
	if A != 0 {
		goto w
	}
	aQ = 1
x:
	if aQ != 0 {
		goto y
	}
	an = A
z:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	ar = an
B:
	dm = m.G1
	if dm == 0 {
		aD = c
		af = ar
		aE = l
		aF = q
		aG = r
		goto f
	}
	V = ar
C:
	dn = m.G1
	if dn == 0 {
		goto D
	}
	d = l
	f = q
	g = r
E:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	h = V
G:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto H
	}
	bf = base.B2i32(c == 2)
I:
	if bf != 0 {
		goto J
	}
	bg = 1
K:
	if bg != 0 {
		goto L
	}
	bz = c
	bA = h
M:
	e9 = m.G1
	if e9 == 0 {
		goto N
	}
	bD = bz
O:
	aD = bD
	af = bA
	aE = d
	aF = f
	aG = g
f:
	fa = m.G1
	if fa == 0 {
		goto P
	}
	G = aD
	ag = af
	ah = aE
	ai = aF
	aj = aG
b:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	fL = m.G1
	if fL == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aN = bR
	c = bW
	J = bS
	aO = bT
	q = bU
	r = bV
	goto p
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = y
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 24
	m.StepsLeft = b
	return 0
q:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	k = b3
	goto r
s:
	b5 = m.G0
	aP = b5 - 16
	m.G0 = aP
	K = aP
	l = base.B2i32(J != 2)
	goto t
u:
	if l != 0 {
		V = J
		goto C
	}
	A = base.B2i32(c != 2)
	goto v
w:
	aQ = b7
	goto x
y:
	b8 = m.G1
	aR = 0
	if base.B2i32(b8 == aR)|base.B2i32(k == aR) != 0 {
		goto T
	}
	am = A
U:
	cE = m.G1
	if cE == 0 {
		aD = c
		af = am
		aE = l
		aF = q
		aG = r
		goto f
	}
	an = am
	goto z
T:
	aS = 0
	b9 = m.G1
	if b9 == 2 {
		goto V
	}
	aT = aS
W:
	cg = m.G1
	if cg == 2 {
		goto X
	}
	aU = aS
Y:
	cn = m.G1
	if cn == 0 {
		goto Z
	}
	L = aT
aa:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(aU == aV) != 0 {
		goto ab
	}
	al = L
ac:
	cs = m.G1
	if cs == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cD = m.G1
	if cD == 1 {
		t = c
		u = A
		v = l
		w = q
		x = r
		y = 0
		goto a
	}
	am = aX
	goto U
V:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aT = cf
	goto W
ae:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aW
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = L
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aW
	aX = 0
	goto g
X:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aU = cm
	goto Y
Z:
	co = *(*int32)(unsafe.Add(a, _consts[13]))
	L = co
	goto aa
ab:
	m.StepsLeft = b - 1
	cq = Fn5616(m, L, 8, 40)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ae
	}
	al = cq
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(al+12))) = 2
	aX = al
	goto g
A:
	N = 0
	cG = m.G1
	if cG == 2 {
		goto af
	}
	n = c
	aY = N
	aZ = N
	a0 = N
ag:
	cP = m.G1
	if cP == 2 {
		goto ah
	}
	P = N
ai:
	cW = m.G1
	if cW == 0 {
		goto aj
	}
	R = aY
	s = aZ
	S = a0
ak:
	c0 = m.G1
	a3 = 0
	if base.B2i32(c0 == a3)|base.B2i32(P == a3) != 0 {
		goto al
	}
	o = R
am:
	c3 = m.G1
	if c3 == 0 {
		goto an
	}
	T = S
ao:
	c4 = m.G1
	if c4 == 0 {
		goto ap
	}
aq:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(P == 1) != 0 {
		goto ar
	}
c:
	c7 = m.G1
	if c7 == 0 {
		goto as
	}
at:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(P == 2) != 0 {
		goto au
	}
	a5 = n
av:
	db = m.G1
	if db == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = 1
	dl = m.G1
	if dl == a7 {
		t = c
		u = an
		v = l
		w = q
		x = r
		y = a7
		goto a
	}
	ar = a6
	goto B
af:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	cM = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(O)+4))
	n = cL
	aY = cO
	aZ = cM
	a0 = cN
	goto ag
d:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	a6 = 0
	goto h
ah:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	P = cV
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a1&32768 == 0 {
		goto ax
	}
	cX = *(*int32)(unsafe.Add(a, uint32(n+28)))
	Q = cX
ay:
	cY = *(*int32)(unsafe.Add(a, _consts[13]))
	cZ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if 4 < uint32(Q) {
		goto i
	}
	if uint32(Q) <= 2 {
		goto i
	}
	a2 = Q<<3 + 20
az:
	R = a2
	s = cZ
	S = cY
	goto ak
ax:
	Q = int32(uint32(a1)>>16) & 15
	goto ay
i:
	a2 = 40
	goto az
al:
	m.StepsLeft = b - 1
	c1 = Fn5616(m, S, 8, R)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ao = R
		ap = S
		aq = 0
		goto d
	}
	o = c1
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = s
	T = base.B2i32(s == 0)
	goto ao
ap:
	if T != 0 {
		goto c
	}
	if s&3 != 0 {
		goto c
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5620(m, o, s)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	c6 = m.G1
	if c6 == a4 {
		ao = o
		ap = T
		aq = a4
		goto d
	}
	goto c
as:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 0
	goto at
au:
	m.StepsLeft = b - 1
	c9 = Fn5971(m, o, n)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ao = o
		ap = T
		aq = 2
		goto d
	}
	a5 = c9
	goto av
aw:
	a6 = a5
	goto h
D:
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a8
	as = a8 + 8
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at + 28
	a9 = at + 32
	do = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(at+4)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	d = as
	f = ba
	g = do
	goto E
F:
	dq = m.G1
	if dq == 2 {
		goto aA
	}
	W = V
aB:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto aC
	}
	bb = 0
aD:
	if base.B2i32(dx == 0)|base.B2i32(bb == 0) != 0 {
		goto aE
	}
	bc = W
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		t = c
		u = V
		v = d
		w = f
		x = g
		y = 2
		goto a
	}
	h = be
	goto G
aA:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	W = dw
	goto aB
aH:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bd = 4
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + bd
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = W
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bd
	be = 0
	goto j
aC:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bb = dE
	goto aD
aE:
	m.StepsLeft = b - 1
	dF = Fn7636(m, W, 8, 25247415, 3409)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aH
	}
	bc = dF
	goto aF
aG:
	be = bc
	goto j
H:
	bf = f
	goto I
J:
	bg = dT
	goto K
L:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(k == 3) != 0 {
		goto aI
	}
	e = c
aJ:
	ep = m.G1
	if ep == 0 {
		goto aK
	}
aL:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(k == 4) != 0 {
		goto aM
	}
	by = h
aN:
	bz = e
	bA = by
	goto M
aI:
	dW = m.G1
	if dW == 2 {
		goto aO
	}
	X = c
aP:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	bh = 0
aR:
	if base.B2i32(d3 == 0)|base.B2i32(bh == 0) != 0 {
		goto aS
	}
	bi = X
aT:
	ed = m.G1
	if ed == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		t = c
		u = h
		v = d
		w = f
		x = g
		y = 3
		goto a
	}
	e = bk
	goto aJ
aO:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	X = d2
	goto aP
aV:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bj
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = X
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + bj
	bk = 0
	goto k
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bh = ea
	goto aR
aS:
	m.StepsLeft = b - 1
	eb = Fn7636(m, X, 8, 25247415, 3409)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aV
	}
	bi = eb
	goto aT
aU:
	bk = bi
	goto k
aK:
	if e == 0 {
		G = e
		ag = h
		ah = d
		ai = f
		aj = g
		goto b
	}
	if e&3 != 0 {
		G = e
		ag = h
		ah = d
		ai = f
		aj = g
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	if eq&31 != 8 {
		G = e
		ag = h
		ah = d
		ai = f
		aj = g
		goto b
	}
	goto aL
aM:
	Y = 0
	es = m.G1
	if es == 2 {
		goto aW
	}
	i = e
	C = h
	au = Y
	av = Y
	aw = Y
aX:
	eC = m.G1
	if eC == 2 {
		goto aY
	}
	Z = Y
aZ:
	eJ = m.G1
	if eJ != 0 {
		goto a0
	}
	aa = base.B2i32(au == 0)
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
	ac = aa
	D = av
	E = aw
a3:
	eO = m.G1
	bq = 0
	if base.B2i32(eO == bq)|base.B2i32(Z == bq) != 0 {
		goto a4
	}
	j = ac
a5:
	eR = m.G1
	if eR == 0 {
		goto a6
	}
	ax = D
a7:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(Z == 1) != 0 {
		goto a8
	}
	bt = i
a9:
	ae = bt
	bu = j
	bv = ax
	bw = E
ba:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(Z == 2) != 0 {
		goto bb
	}
bc:
	eY = m.G1
	if eY == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e8 = m.G1
	if e8 == 1 {
		t = e
		u = h
		v = d
		w = f
		x = g
		y = 4
		goto a
	}
	by = bx
	goto aN
aW:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(B)))
	ey = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	i = ex
	C = eB
	au = ey
	av = ez
	aw = eA
	goto aX
e:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aC
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aB
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 20
	bx = 0
	goto l
aY:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	Z = eI
	goto aZ
a0:
	aa = au
	goto a1
a2:
	if aa != 0 {
		ae = i
		bu = aa
		bv = av
		bw = aw
		goto ba
	}
	eL = *(*int32)(unsafe.Add(a, _consts[13]))
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if bl&32768 == 0 {
		goto be
	}
	eM = *(*int32)(unsafe.Add(a, uint32(i+28)))
	bm = eM
bf:
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if bn&32768 == 0 {
		goto bg
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C+28)))
	bo = eN
bh:
	ab = bm + bo
	if 4 < uint32(ab) {
		goto m
	}
	if uint32(ab) <= 2 {
		goto m
	}
	bp = ab<<3 + 20
bi:
	ac = bp
	D = ab
	E = eL
	goto a3
m:
	bp = 40
	goto bi
be:
	bm = int32(uint32(bl)>>16) & 15
	goto bf
bg:
	bo = int32(uint32(bn)>>16) & 15
	goto bh
a4:
	m.StepsLeft = b - 1
	eP = Fn5616(m, E, 8, ac)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		ay = i
		az = ac
		aA = D
		aB = E
		aC = 0
		goto e
	}
	j = eP
	goto a5
a6:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = 2
	if 5 <= uint32(D) {
		goto bj
	}
	br = D
bk:
	ax = br
	goto a7
bj:
	eS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = eS | 32768
	ad = j + 16
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(ad)+16)) = aM
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = aM
	*(*int64)(unsafe.Add(a, uint32(ad))) = aM
	br = ad
	goto bk
a8:
	m.StepsLeft = b - 1
	eU = Fn5971(m, j, i)
	a = m.M
	b = m.StepsLeft
	bs = 1
	eV = m.G1
	if eV == bs {
		ay = i
		az = j
		aA = ax
		aB = E
		aC = bs
		goto e
	}
	bt = eU
	goto a9
bb:
	m.StepsLeft = b - 1
	Fn5958(m, C, 2913, ae)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		ay = ae
		az = bu
		aA = bv
		aB = bw
		aC = 2
		goto e
	}
	goto bc
bd:
	bx = ae
	goto l
N:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(bB+4))) = g
	bC = bB - 28
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	bD = bC
	goto O
P:
	m.G0 = K + 16
	m.StepsLeft = b
	return af
Q:
	bE = 0
	fc = m.G1
	if fc == 2 {
		goto bl
	}
	H = G
	aI = 8
	bF = bE
bm:
	fk = m.G1
	if fk == 2 {
		goto bn
	}
	aJ = bE
bo:
	fr = m.G1
	fs = m.G1
	if fs != 0 {
		goto bp
	}
	ak = base.B2i32(H != 10)
bq:
	if ak != 0 {
		goto br
	}
	bG = 1
bs:
	if bG != 0 {
		goto bt
	}
bu:
	fw = m.G1
	if fw == 0 {
		goto bv
	}
	aK = ak
bw:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aJ == 1) != 0 {
		goto bx
	}
by:
	fA = m.G1
	if fA == 0 {
		goto bz
	}
bA:
	fK = m.G1
	if fK == 1 {
		t = G
		u = ag
		v = ah
		w = ai
		x = aj
		y = 5
		goto a
	}
	goto R
bl:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aH)))
	fi = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	H = fh
	aI = fi
	bF = fj
	goto bm
n:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bL
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = H
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bK
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 12
	goto bA
bn:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aJ = fq
	goto bo
bp:
	ak = bF
	goto bq
br:
	bG = fr
	goto bs
bt:
	ft = m.G1
	bH = 0
	if base.B2i32(ft == bH)|base.B2i32(aJ == bH) != 0 {
		goto bB
	}
bC:
	fv = m.G1
	if fv == 0 {
		goto bD
	}
	goto bu
bB:
	bI = 0
	m.StepsLeft = b - 1
	Fn5080(m, 25280699, bI)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		bK = ak
		bL = bI
		goto n
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	m.StepsLeft = b - 1
	fx = Fn5094(m, H)
	a = m.M
	b = m.StepsLeft
	aK = fx
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5093(m, H, aK, aI)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	fz = m.G1
	if fz == bJ {
		bK = aK
		bL = bJ
		goto n
	}
	goto by
bz:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, aT, aU, aV, aW, aX, q, aY, aZ, a0, a1, a2, c, h, r, aj int32
	var R, a3, a4, a5, a6, a7, a8, a9, i, ba, B, bb, C, d, ak, S int32
	var s, al, bc, bd, am, an, ao, T, U, D, be, ap, bf, bg, bh, bi int32
	var bj, bk, bl, E, bm, bn, bo, bp, bq, br, bs, bt, aq, t, bu, bv int32
	var ar, bw, bx, by, bz, bA, bB, as, bC, bD, bE, bF, bG, at, bH, F int32
	var bI, bJ, bK, bL, G, u, bM, bN, H, bO, bP, au, bQ, V, bR, W int32
	var X, Y, bS, bT, bU, bV, bW, bX, bY, bZ, I, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, av, v, b8, b9, aw, ca, cb, cc, cd, ce, cf, ax, cg int32
	var ch, ci, cj, ck, ay, cl, az, J, j, K, cm, cn, co, cp, cq, cr int32
	var Z, cs, ct, cu, L, aa, ab, cv, cw, cx, cy, cz, cA, cB, ac, cC int32
	var aA, cD, cE, cF, aB, cG, cH, aC, cI, cJ, cK, cL, cM, cN, ad, cO int32
	var cP, cQ, cR, cS, ae, cT, cU, cV, cW, cX, N, cY, cZ, c0, c1, e int32
	var f, af, ag, c2, c3, c4, c5, c6, c7, c8, k, c9, aD, da, db, g int32
	var dc, dd, aE, aF, de, df, aG, dg, dh, di, dj, aH, dk, O, dl, dm int32
	var dn, ah, do, dp, dq, dr, w, x, y, z, ds, dt, du, dv, dw, dx int32
	var P, dy, dz, dA, dB, dC, aI, aJ, aK, dD, aL, dE, dF, dG, dH, dI int32
	var dJ, dK, aM, dL, dM, dN, dO, dP, dQ, dR, aN, dS, dT, aO, aP, ai int32
	var dU, aQ, aR, dV, dW, dX, dY, dZ, d0, d1, aS, d2, d3, d4, d5, d6 int32
	var d7, d8, l, n, o, p, d9, ea, eb, ec, ed, ee, A, ef, eg, eh int32
	_, _, _, _ = bP, cF, df, dp
	Q = 0
	aT = m.G1
	if aT == 2 {
		goto h
	}
	c = l0
	h = l1
	r = l3
	aj = Q
	R = Q
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	i = Q
k:
	ba = m.G1
	if ba != 0 {
		goto l
	}
	B = base.B2i32(h == 0)
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	T = h
	U = B
	D = R
o:
	be = m.G1
	ap = 0
	if base.B2i32(be == ap)|base.B2i32(i == ap) != 0 {
		goto p
	}
	F = U
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	G = T
	u = D
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	H = G
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	V = H
x:
	bR = m.G1
	if bR == 0 {
		goto y
	}
	W = V
	X = F
	Y = u
z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	az = X
B:
	J = W
	j = az
	K = Y
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	aI = J
	aJ = j
	aK = K
I:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto J
	}
K:
	d8 = m.G1
	if d8 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	c = aY
	h = aZ
	r = a0
	aj = a1
	R = a2
	goto i
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = p
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 20
	m.StepsLeft = b
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto k
l:
	B = aj
	goto m
n:
	if B != 0 {
		W = h
		X = B
		Y = R
		goto z
	}
	C = c + 8
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = 28
	S = d - ak
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(S) <= uint32(s+ak) {
		aI = h
		aJ = d
		aK = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = l2
	al = 4
	*(*int64)(unsafe.Add(a, uint32(s+al))) = 8762034562910912512
	bc = *(*int32)(unsafe.Add(a, uint32(h+al)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	am = 8
	*(*int64)(unsafe.Add(a, uint32(d-am))) = 0
	*(*int32)(unsafe.Add(a, uint32(d-20))) = h
	*(*int32)(unsafe.Add(a, uint32(d-16))) = 2
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	an = 12
	*(*int32)(unsafe.Add(a, uint32(d-an))) = s + am
	ao = d - 24
	*(*int32)(unsafe.Add(a, uint32(ao))) = s + an
	*(*int32)(unsafe.Add(a, uint32(C))) = S
	T = ao
	U = d
	D = C
	goto o
p:
	bf = m.G1
	if bf == 2 {
		goto M
	}
	E = c
N:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto O
	}
	aq = 0
P:
	if base.B2i32(bm == 0)|base.B2i32(aq == 0) != 0 {
		goto Q
	}
	ar = E
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		l = T
		n = U
		o = D
		p = 0
		goto a
	}
	F = at
	goto q
M:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	E = bl
	goto N
T:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = t
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + as
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + as
	at = 0
	goto d
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	aq = bt
	goto P
Q:
	t = 0
	m.StepsLeft = b - 1
	bu = Fn11401(m, E, t, -1, t, t, t)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto T
	}
	ar = bu
	goto R
S:
	at = ar
	goto d
r:
	bJ = *(*int32)(unsafe.Add(a, uint32(D)))
	bK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	G = base.B2i32(bK&(bL^-1) == 0)
	u = bJ
	goto s
t:
	if G != 0 {
		V = G
		goto x
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+28)))
	H = bN
	goto u
v:
	m.StepsLeft = b - 1
	bP = Fn10044(m, H, 0)
	a = m.M
	b = m.StepsLeft
	au = 1
	bQ = m.G1
	if bQ == au {
		l = H
		n = F
		o = u
		p = au
		goto a
	}
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u + 28
	J = V
	j = F
	K = u
	goto C
A:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	I = c
V:
	b0 = m.G1
	b1 = m.G1
	if b1 == 2 {
		goto W
	}
	av = 0
X:
	if base.B2i32(b0 == 0)|base.B2i32(av == 0) != 0 {
		goto Y
	}
	aw = I
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cl = m.G1
	if cl == 1 {
		l = W
		n = X
		o = Y
		p = 2
		goto a
	}
	az = ay
	goto B
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	I = bZ
	goto V
ab:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + ax
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = I
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + ax
	ay = 0
	goto e
W:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	av = b7
	goto X
Y:
	v = 0
	m.StepsLeft = b - 1
	b8 = Fn11401(m, I, v, -1, v, v, v)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto ab
	}
	aw = b8
	goto Z
aa:
	ay = aw
	goto e
D:
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	L = r
	aa = 3553
	ab = j
ad:
	cv = m.G1
	if cv == 2 {
		goto ae
	}
	ac = 0
af:
	cC = m.G1
	aA = 0
	if base.B2i32(cC == aA)|base.B2i32(ac == aA) != 0 {
		goto ag
	}
ah:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ac == 1) != 0 {
		goto ai
	}
aj:
	cH = m.G1
	if cH == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = J
		n = j
		o = K
		p = 3
		goto a
	}
	goto E
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(Z)))
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	L = cs
	aa = ct
	ab = cu
	goto ad
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aC
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = L
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	goto f
ae:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ac = cB
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10672(m, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aC = 0
		goto g
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	cF = Fn10676(m, L, aa, ab)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cG = m.G1
	if cG == aB {
		aC = aB
		goto g
	}
	goto aj
F:
	ae = 0
	cT = m.G1
	if cT == 2 {
		goto ak
	}
	e = r
	f = j
	af = ae
	ag = ae
al:
	c2 = m.G1
	if c2 == 2 {
		goto am
	}
	k = ae
an:
	c9 = m.G1
	aD = 0
	if base.B2i32(c9 == aD)|base.B2i32(k == aD) != 0 {
		goto ao
	}
	g = af
ap:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto aq
	}
	aE = base.B2i32(g&-3 == 0)
ar:
	if aE != 0 {
		goto as
	}
	aF = 1
at:
	if aF != 0 {
		goto au
	}
	O = e
av:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(k == 3) != 0 {
		goto aw
	}
	ah = f
ax:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(k == 4) != 0 {
		goto ay
	}
az:
	dr = m.G1
	if dr == 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dB = m.G1
	if dB == 1 {
		l = J
		n = j
		o = K
		p = 4
		goto a
	}
	goto G
ak:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	e = cY
	f = c1
	af = cZ
	ag = c0
	goto al
b:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = z
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(P))) = w
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ag
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	goto c
am:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	k = c8
	goto an
ao:
	m.StepsLeft = b - 1
	da = Fn11407(m, f)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		w = e
		x = f
		y = af
		z = 0
		goto b
	}
	g = da
	goto ap
aq:
	aE = ag
	goto ar
as:
	aF = dc
	goto at
au:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 1) != 0 {
		goto aA
	}
aB:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 2) != 0 {
		goto aC
	}
	aH = e
aD:
	dk = m.G1
	if dk == 0 {
		goto c
	}
	O = aH
	goto av
aA:
	m.StepsLeft = b - 1
	df = Fn10675(m, e, 3537, g)
	a = m.M
	b = m.StepsLeft
	aG = 1
	dg = m.G1
	if dg == aG {
		w = e
		x = f
		y = g
		z = aG
		goto b
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	di = Fn10675(m, e, 3553, g)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		w = e
		x = f
		y = g
		z = 2
		goto b
	}
	aH = di
	goto aD
aw:
	m.StepsLeft = b - 1
	dm = Fn5102(m, f)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		w = O
		x = f
		y = g
		z = 3
		goto b
	}
	ah = dm
	goto ax
ay:
	m.StepsLeft = b - 1
	dp = Fn10675(m, O, 3537, ah)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		w = O
		x = ah
		y = g
		z = 4
		goto b
	}
	goto az
H:
	m.StepsLeft = b
	return r
J:
	aL = 0
	dE = m.G1
	if dE == 2 {
		goto aE
	}
	aM = aL
aF:
	dL = m.G1
	if dL == 2 {
		goto aG
	}
	aN = aL
aH:
	dS = m.G1
	if dS == 0 {
		goto aI
	}
	ai = aM
aJ:
	dU = m.G1
	aQ = 0
	if base.B2i32(dU == aQ)|base.B2i32(aN == aQ) != 0 {
		goto aK
	}
aL:
	dW = m.G1
	if dW == 0 {
		goto aM
	}
aN:
	d7 = m.G1
	if d7 == 1 {
		l = aI
		n = aJ
		o = aK
		p = 5
		goto a
	}
	goto K
aE:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aM = dK
	goto aF
aO:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + aS
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ai
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + aS
	goto aN
aG:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	aN = dR
	goto aH
aI:
	dT = m.G0
	aO = dT - 16
	m.G0 = aO
	aP = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aP
	ai = aP
	goto aJ
aK:
	aR = 1
	m.StepsLeft = b - 1
	Fn10806(m, ai, aR)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == aR {
		goto aO
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var i, n, o, p, x, y, N, O, P, am, an, ao, ap, aq, ar, as int32
	var z, at, q, c, g, A, au, Q, av, aw, B, C, r, D, E, ax int32
	var j, d, F, s, t, ay, R, G, az, k, u, v, H, aA, S, aB int32
	var aC, w, I, aD, J, aE, h, K, L, aF, aG, T, aH, U, aI, V int32
	var W, X, aJ, aK, aL, aM, aN, aO, f, aP, aQ, aR int32
	l = 0
	Y = m.G1
	if Y == 2 {
		goto h
	}
	i = l0
	n = l1
	o = l2
	p = l3
	x = l4
	y = l5
	N = l
	O = l
	P = l
i:
	am = m.G1
	if am == 2 {
		goto j
	}
	z = l
k:
	at = m.G1
	if at == 0 {
		goto l
	}
	j = x
	d = y
	F = N
	s = O
	t = P
m:
	ay = m.G1
	if ay == 0 {
		goto n
	}
	v = j
	H = s
o:
	aA = m.G1
	S = 0
	if base.B2i32(aA == S)|base.B2i32(z == S) != 0 {
		goto p
	}
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	w = v
	I = H
e:
	aD = m.G1
	if aD == 0 {
		goto s
	}
	K = w
	L = I
t:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	U = i
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 36
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+28))
	al = *(*int32)(unsafe.Add(a, uint32(e)+32))
	i = ad
	n = ae
	o = af
	p = ag
	x = ah
	y = ai
	N = al
	O = aj
	P = ak
	goto i
f:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = X
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 36
	m.StepsLeft = b
	return 0
j:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	z = as
	goto k
l:
	q = x
	c = y
	g = 0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = c & 3
	switch A - 1 {
	case 0, 2:
		goto d
	default:
	}
	if c&255 == 14 {
		goto d
	}
	if c == 0 {
		goto g
	}
	if A != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 == 20 {
		goto d
	}
g:
	Q = c + 20
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if av&1 == 0 {
		goto x
	}
	B = Q
y:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if C&2048 != 0 {
		goto z
	}
	r = g
A:
	D = B + 4
	E = int32(uint32(C&512) >> 9)
	switch C&255 - 1 {
	case 0:
		goto B
	case 1, 2:
		goto C
	default:
	}
	q = E
	c = D | 1
	g = r
	goto c
D:
	j = q
	d = c
	F = g
	s = base.B2i32(g == 0)
	t = A
	goto m
d:
	goto D
x:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	B = aw
	goto y
z:
	r = c
	goto A
C:
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	q = E
	c = ax
	g = r
	goto c
B:
	q = E
	c = D | 3
	g = r
	goto c
n:
	if s != 0 {
		w = j
		I = s
		goto e
	}
	R = d & 3
	switch R - 1 {
	case 0:
		k = 0
		goto a
	default:
	case 2:
		goto E
	}
	if d&255 != 14 {
		goto F
	}
G:
	u = 2
H:
	if u != 0 {
		w = j
		I = u
		goto e
	}
	v = j & 1
	H = u
	goto o
a:
	u = k
	goto H
E:
	k = 1
	goto a
F:
	G = 3
	if d == 0 {
		k = G
		goto a
	}
	if R != 0 {
		k = G
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&31 != 20 {
		k = G
		goto a
	}
	goto G
p:
	m.StepsLeft = b - 1
	Fn11315(m, i, n, o, p, v, d, F)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		V = v
		W = H
		X = 0
		goto f
	}
	goto q
r:
	m.StepsLeft = b
	return 10
s:
	switch t - 1 {
	case 0:
		goto I
	default:
	case 2:
		h = 4993
		goto b
	}
	if d&255 != 14 {
		goto J
	}
K:
	h = 4996
b:
	K = w & 1
	L = h
	goto t
I:
	h = 4994
	goto b
J:
	J = 4995
	if d == 0 {
		h = J
		goto b
	}
	if t != 0 {
		h = J
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE&31 != 20 {
		h = J
		goto b
	}
	goto K
u:
	m.StepsLeft = b - 1
	aG = m.T0[L].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, i, n, o, p, K, d)
	a = m.M
	b = m.StepsLeft
	T = 1
	aH = m.G1
	if aH == T {
		V = K
		W = L
		X = T
		goto f
	}
	U = aG
	goto v
w:
	m.StepsLeft = b
	return U
}
func Fn11437(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, aJ, aK, aL, aM, aN, x, aO, aP, y, U, aQ, aR, aS, aT, aU int32
	var aV, aW, V, aX, aY, k, z, c, aZ, W, A, a0, a1, a2, a3, a4 int32
	var X, a5, a6, l, Y, a7, a8, a9, ba, bb, bc, bd, Z, be, aa, h int32
	var ab, bf, bg, bh, ac, bi, bj, ad, bk, bl, bm, bn, bo, bp, bq, br int32
	var ae, bs, bt, bu, bv, bw, B, af, bx, by, n, o, ag, p, q, d int32
	var bz, e, ah, r, C, ai, D, s, E, aj, F, ak, al, am, bA, bB int32
	var f, t, g, i, G, an, H, u, I, ao, J, ap, aq, ar, bC, bD int32
	var K, bE, bF, bG, bH, bI, bJ, L, bK, bL, bM int32
	var bN, j, N, as, bO, v, bP, bQ, bR, O, at, au, bS, av, P, bT int64
	var bU, bV, aw, ax, ay, Q, az, bW, w, bX, bY, bZ, R, aA, aB, b0 int64
	var aC, S, b1, b2, b3, aD, aE, aF, aG, aH, aI int64
	T = 0
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	y = l0
	j = l1
	U = T
l:
	aQ = m.G1
	if aQ == 2 {
		goto m
	}
	V = T
n:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	z = y
	c = U
p:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(V == W) != 0 {
		goto q
	}
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bN = *(*int64)(unsafe.Add(a, uint32(x)+4))
	y = aO
	j = bN
	U = aP
	goto l
t:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = z
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return 0
m:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	V = aW
	goto n
o:
	aY = m.G0
	k = aY - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = y
	z = k + 12
	c = k
	goto p
q:
	A = 0
	a0 = m.G1
	if a0 == 2 {
		goto u
	}
	l = z
	Y = A
v:
	a7 = m.G1
	if a7 == 2 {
		goto w
	}
	Z = A
x:
	be = m.G1
	if be == 0 {
		goto y
	}
	h = Y
	ab = A
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
B:
	bh = m.G1
	ac = 0
	if base.B2i32(bh == ac)|base.B2i32(Z == ac) != 0 {
		goto C
	}
	ad = h
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
e:
	bl = m.G1
	if bl == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		goto t
	}
	goto r
u:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(X)))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	l = a5
	Y = a6
	goto v
F:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = l
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = h
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	goto f
w:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	Z = bd
	goto x
y:
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	h = aa
	ab = base.B2i32(aa == 0)
	goto z
A:
	if ab != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg&31 == 5 {
		goto e
	}
g:
	goto B
C:
	m.StepsLeft = b - 1
	bi = Fn7636(m, h, 5, 25250488, 3377)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto F
	}
	ad = bi
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	goto e
s:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = B + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if bx&32 != 0 {
		goto G
	}
	n = af
H:
	o = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int64)(unsafe.Add(a, uint32(c))) = -3750763034362895579
	ag = 0
	if o != 0 {
		goto I
	}
	t = ag
J:
	if uint32(o) <= uint32(t) {
		goto a
	}
	g = t + n
	i = o - t
	G = 0
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	if i == G {
		S = Q
		goto h
	}
	an = i & 3
	if 4 <= uint32(i) {
		goto K
	}
	aA = Q
	ao = G
L:
	J = g + ao
	aB = aA
	ap = an
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = int64(*(*uint8)(unsafe.Add(a, uint32(J))))
	aC = (aB ^ b0) * 1099511628211
	aq = 1
	ar = ap - aq
	if ar != 0 {
		J = J + aq
		aB = aC
		ap = ar
		goto M
	}
	S = aC
h:
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	switch i - 7 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto P
	default:
	}
a:
	aG = 1
	aH = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(aH) <= uint64(aG) {
		goto Q
	}
	aI = aH
R:
	K = base.B2i32(aI == j)
i:
	m.G0 = c + 16
	m.StepsLeft = b
	return K
G:
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	n = by
	goto H
I:
	p = 0
	q = ag
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = p + 1
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(p+n))))
	if bz != 10 {
		f = q
		goto b
	}
	e = q + n
	ah = p - q
	r = ah + 1
	C = 0
	N = *(*int64)(unsafe.Add(a, uint32(c)))
	if r == C {
		P = N
		goto j
	}
	ai = r & 3
	if 4 <= uint32(r) {
		goto T
	}
	at = N
	aj = C
U:
	F = e + aj
	au = at
	ak = ai
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int64(*(*uint8)(unsafe.Add(a, uint32(F))))
	av = (au ^ bS) * 1099511628211
	al = 1
	am = ak - al
	if am != 0 {
		F = F + al
		au = av
		ak = am
		goto V
	}
	P = av
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	switch ah - 6 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	default:
	}
	f = d
b:
	if d != o {
		p = d
		q = f
		goto S
	}
	t = f
	goto J
T:
	as = N
	D = C
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = e + D
	bO = int64(*(*uint8)(unsafe.Add(a, uint32(s))))
	v = 1099511628211
	bP = int64(*(*uint8)(unsafe.Add(a, uint32(s+1))))
	bQ = int64(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	bR = int64(*(*uint8)(unsafe.Add(a, uint32(s+3))))
	O = ((((as^bO)*v^bP)*v^bQ)*v ^ bR) * v
	E = D + 4
	if r&-4 != E {
		as = O
		D = E
		goto Z
	}
	if ai == 0 {
		P = O
		goto j
	}
	at = O
	aj = E
	goto U
c:
	aw = 1
	ax = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(ax) <= uint64(aw) {
		goto aa
	}
	ay = ax
ab:
	if ay != j {
		f = d
		goto b
	}
	K = 1
	goto i
X:
	bV = *(*int64)(unsafe.Add(a, uint32(e)))
	if bV != 747420810142375775 {
		f = d
		goto b
	}
	goto c
Y:
	bT = *(*int64)(unsafe.Add(a, uint32(e)))
	bU = int64(*(*uint8)(unsafe.Add(a, uint32(e+8))))
	if bT^963593592256159583|(bU^10) == 0 {
		goto c
	}
	f = d
	goto b
W:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e+3)))
	if bA^1313169247|(bB^1600078926) == 0 {
		goto c
	}
	f = d
	goto b
aa:
	ay = aw
	goto ab
K:
	az = Q
	H = G
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = g + H
	bW = int64(*(*uint8)(unsafe.Add(a, uint32(u))))
	w = 1099511628211
	bX = int64(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	bY = int64(*(*uint8)(unsafe.Add(a, uint32(u+2))))
	bZ = int64(*(*uint8)(unsafe.Add(a, uint32(u+3))))
	R = ((((az^bW)*w^bX)*w^bY)*w ^ bZ) * w
	I = H + 4
	if i&-4 != I {
		az = R
		H = I
		goto ac
	}
	if an == 0 {
		S = R
		goto h
	}
	aA = R
	ao = I
	goto L
d:
	aD = 1
	aE = *(*int64)(unsafe.Add(a, uint32(c)))
	if uint64(aE) <= uint64(aD) {
		goto ad
	}
	aF = aE
ae:
	if aF != j {
		goto a
	}
	K = 1
	goto i
N:
	bC = *(*int32)(unsafe.Add(a, uint32(g+3)))
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if bC^1600078926|(bD^1313169247) != 0 {
		goto a
	}
	goto d
O:
	b3 = *(*int64)(unsafe.Add(a, uint32(g)))
	if b3 != 747420810142375775 {
		goto a
	}
	goto d
P:
	b1 = *(*int64)(unsafe.Add(a, uint32(g)))
	b2 = int64(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	if b1^963593592256159583|(b2^10) == 0 {
		goto d
	}
	goto a
ad:
	aF = aD
	goto ae
Q:
	aI = aG
	goto R
}
func Fn11579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ap, aq, ar, as, at, j, au, av, aw, ax, ay, az, f, p, q int32
	var S, H, I, aA, aB, aC, aD, aE, aF, aG, u, aH, v, aI, T, U int32
	var V, d, W, e, w, X, x, g, c, aJ, Y, aK, r, y, s, aL int32
	var Z, aM, aN, h, aO, i, z, k, aP, aQ, A, B, aR, aS, aa, aT int32
	var l, aU, ab, J, aV, ac, ad, ae, af, t, ag, ah, aW, ai, C, D int32
	var E, F, G, aX, aj, aY, aZ, a0, a1, a2, a3, a4, ak, a5, a6, a7 int32
	var a8, a9, ba, bb, al, bc, bd, K, be, am, an, bf, bg, bh, bi, bj int32
	var bk, bl, bm, ao, bn, bo, bp, bq, br, bs, bt, L, N, O, P, Q int32
	var R, bu, bv, bw, bx, by, bz, n, bA, bB, bC int32
	_ = bf
	o = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	f = l0
	p = l1
	q = l2
	S = o
	H = o
	I = o
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	u = o
g:
	aH = m.G1
	if aH != 0 {
		goto h
	}
	v = base.B2i32(uint32(0-q) < uint32(p))
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	w = q
	X = o
	x = v
	g = H
	c = I
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	r = f
	y = w
	s = x
m:
	aL = m.G1
	Z = 0
	if base.B2i32(aL == Z)|base.B2i32(u == Z) != 0 {
		goto n
	}
	h = y
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	i = r
	z = h
	k = s
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	A = z
	B = c
s:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	l = A
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	ad = i
	ae = k
w:
	af = ad
	t = l
	ag = ae
	ah = B
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	C = af
	D = t
	E = ag
	F = g
	G = ah
b:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(u == 2) != 0 {
		goto z
	}
A:
	bt = m.G1
	if bt == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	av = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+16))
	az = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f = au
	p = av
	q = aw
	S = ax
	H = az
	I = ay
	goto e
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
	m.StepsLeft = b
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	u = aG
	goto g
h:
	v = S
	goto i
j:
	if v != 0 {
		C = f
		D = q
		E = v
		F = H
		G = I
		goto b
	}
	T = q - 1
	U = T + p
	V = 8
	d = *(*int32)(unsafe.Add(a, uint32(f+V)))
	if uint32(d) < uint32(V) {
		e = 8192
		goto a
	}
	if uint32(d) < 16 {
		e = 16384
		goto a
	}
	if uint32(d) < 24 {
		e = 32768
		goto a
	}
	if uint32(d) < 32 {
		e = 65536
		goto a
	}
	if uint32(d) < 40 {
		e = 131072
		goto a
	}
	if uint32(d) < 48 {
		e = 262144
		goto a
	}
	if 55 < uint32(d) {
		goto C
	}
	W = 524288
D:
	e = W
a:
	w = d
	X = base.B2i32(uint32(U) <= uint32(int32(uint32(e)>>1)))
	x = e
	g = T
	c = U
	goto k
C:
	W = 1048576
	goto D
l:
	if X != 0 {
		i = f
		z = w
		k = x
		goto q
	}
	if 4294967284 <= uint32(c) {
		C = f
		D = w
		E = x
		F = g
		G = c
		goto b
	}
	Y = f + 4
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	r = Y
	y = c + 12
	s = aK
	goto m
n:
	m.StepsLeft = b - 1
	aM = Fn5789(m, y)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		L = r
		N = y
		O = s
		P = g
		Q = c
		R = 0
		goto c
	}
	h = aM
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(h+4))) = c
	af = r
	t = h
	ag = s
	ah = c
	goto x
r:
	if z == -1 {
		C = i
		D = z
		E = k
		F = g
		G = c
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	A = k + 12
	B = aQ
	goto s
t:
	m.StepsLeft = b - 1
	aS = Fn5789(m, A)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aT = m.G1
	if aT == aa {
		L = i
		N = A
		O = k
		P = g
		Q = B
		R = aa
		goto c
	}
	l = aS
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	ab = 8
	*(*int32)(unsafe.Add(a, uint32(l+ab))) = 0
	*(*int32)(unsafe.Add(a, uint32(l+4))) = k
	J = i + ab
	aV = *(*int32)(unsafe.Add(a, uint32(J)))
	ac = aV + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	ad = J
	ae = ac
	goto w
y:
	ai = g & (-12 - t)
	*(*int32)(unsafe.Add(a, uint32(t+8))) = p + ai
	m.StepsLeft = b
	return ai + t + 12
z:
	aj = 0
	aY = m.G1
	if aY == 2 {
		goto E
	}
	ak = aj
F:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	al = aj
H:
	bc = m.G1
	if bc == 0 {
		goto I
	}
	K = ak
J:
	be = m.G1
	am = 0
	if base.B2i32(be == am)|base.B2i32(al == am) != 0 {
		goto K
	}
L:
	bh = m.G1
	if bh == 0 {
		goto M
	}
N:
	bs = m.G1
	if bs == 1 {
		L = C
		N = D
		O = E
		P = F
		Q = G
		R = 2
		goto c
	}
	goto A
E:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ak = a4
	goto F
O:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ao
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = K
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + ao
	goto N
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	al = bb
	goto H
I:
	bd = *(*int32)(unsafe.Add(a, _consts[49]))
	K = bd
	goto J
K:
	an = 1
	m.StepsLeft = b - 1
	bf = Fn12649(m, 25393367, 33, an, K)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == an {
		goto O
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11954(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aF, aG, aH, aI, aJ, c, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, i, v, X, Y, Z, aa, w, x, y, z, aU, aV, aW, aX, aY int32
	var aZ, a0, A, a1, a2, ab, ac, ad, a3, B, p, g, q, a4, ae, af int32
	var ag, j, k, l, C, D, h, n, a5, a6, f, r, ah, ai, E, F int32
	var a7, a8, a9, ba, bb, s, t, bc, aj, bd, be, ak, u, G, al, am int32
	var an, ao, ap, aq, H, I, J, K, L, N, O, bf, P, Q, R, S int32
	var T, U, V, bg, ar, bh, bi, bj, bk, bl, bm, bn, as, bo, bp, bq int32
	var br, bs, bt, bu, at, bv, bw, o, W, bx, au, by, bz, bA, bB, bC int32
	var bD, bE, bF, av, bG, bH, bI, bJ, bK, aw, bL, bM, ax, ay, az, aA int32
	var aB, aC, aD, aE, bN, bO, bP, bQ, bR, bS, d, bT, bU, bV int32
	var bW int64
	_ = by
	e = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	i = l0
	v = l1
	X = e
	Y = e
	Z = e
	aa = e
	w = e
	x = e
	y = e
	z = e
f:
	aU = m.G1
	if aU == 2 {
		goto g
	}
	A = e
h:
	a1 = m.G1
	if a1 == 0 {
		goto i
	}
	B = X
	p = Y
	g = Z
	q = aa
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	af = p
	ag = w
	j = x
	k = y
	l = z
l:
	C = i
	D = B
	h = af
	n = ag
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	s = C
	t = D
o:
	bc = m.G1
	aj = 0
	if base.B2i32(bc == aj)|base.B2i32(A == aj) != 0 {
		goto p
	}
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	an = s
	ao = t
	ap = h
	aq = n
s:
	H = an
	I = ao
	J = ap
	K = aq
	L = j
	N = k
	O = l
a:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	P = H
	Q = I
	R = J
	S = K
	T = L
	U = N
	V = O
b:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
v:
	bM = m.G1
	if bM == 0 {
		goto w
	}
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 40
	aJ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = aK
	v = aT
	X = aL
	Y = aM
	Z = aN
	aa = aO
	w = aP
	x = aQ
	y = aR
	z = aS
	goto f
c:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aE
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aC
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 40
	m.StepsLeft = b
	return
g:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	A = a0
	goto h
i:
	a2 = m.G0
	ab = a2 - 16
	m.G0 = ab
	ac = i + 460
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = ad
	p = base.B2i32(a3 == 0)
	g = ab
	q = ac
	goto j
k:
	if p != 0 {
		H = i
		I = B
		J = p
		K = w
		L = x
		N = y
		O = z
		goto a
	}
	ae = 0
	af = ae
	ag = ae
	j = i + 276
	k = i + 4
	l = i + 172
	goto l
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	f = *(*int32)(unsafe.Add(a, uint32(h+a6)))
	if f == 0 {
		H = C
		I = f
		J = h
		K = n
		L = j
		N = k
		O = l
		goto a
	}
	r = 24
	ah = 20
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch ai - 107 {
	case 0:
		E = r
		F = ah
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		P = r
		Q = f
		R = h
		S = n
		T = j
		U = k
		V = l
		goto b
	case 18:
		goto x
	default:
	}
	if ai != 17 {
		P = r
		Q = f
		R = h
		S = n
		T = j
		U = k
		V = l
		goto b
	}
	E = r
	F = ah
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(E+f)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(F+f)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a8 + a9
	ba = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bb = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bW = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = bW
	s = ba
	t = bb
	goto o
x:
	E = 12
	F = 8
	goto d
p:
	m.StepsLeft = b - 1
	Fn11651(m, k, j, t, s, 144, g)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ax = s
		ay = t
		az = h
		aA = n
		aB = j
		aC = k
		aD = l
		aE = 0
		goto c
	}
	goto q
r:
	ak = h + 4
	u = n + 1
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	am = base.B2i32(uint32(u) < uint32(al))
	if uint32(u) < uint32(al) {
		C = am
		D = G
		h = ak
		n = u
		goto m
	}
	an = am
	ao = G
	ap = ak
	aq = u
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(q))) = v
	m.G0 = g + 16
	m.StepsLeft = b
	return
u:
	ar = 0
	bh = m.G1
	if bh == 2 {
		goto y
	}
	as = ar
z:
	bo = m.G1
	if bo == 2 {
		goto A
	}
	at = ar
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	W = as
D:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(at == au) != 0 {
		goto E
	}
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
H:
	aw = 1
	bL = m.G1
	if bL == aw {
		ax = P
		ay = Q
		az = R
		aA = S
		aB = T
		aC = U
		aD = V
		aE = aw
		goto c
	}
	goto v
y:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	as = bn
	goto z
I:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + av
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + av
	goto H
A:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	at = bu
	goto B
C:
	bw = m.G0
	o = bw - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 14045
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25190480
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(o))) = 25373349
	W = o
	goto D
E:
	m.StepsLeft = b - 1
	by = Fn12643(m, 28475344, 25402246, W)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto I
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn12496(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, av, aw, J int32
	var h, i, q, y, K, L, N, ax, ay, az, aA, aB, aC, aD, d, aE int32
	var T, aF, aG, r, aH, aI, aJ, s, t, aK, aL, U, aM, e, aN, aO int32
	var aP, aQ, aR, z, aS, V, W, c, O, P, Q, aT, aU, aV, x, aW int32
	var aX, aY, R, X, A, Y, aZ, Z, B, aa, a0, S, ab, C, ac, a1 int32
	var ad, D, ae, a2, af, E, ag, a3, ah, F, ai, a4, a5, a6, u, v int32
	var a7, a8, a9, f, ba, bb, bc, bd, be, G, bf, aj, bg, H, I, bh int32
	var j, k, l, n, o, bi, bj, bk, bl, bm, bn, p, bo, bp, bq int32
	w = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	J = l0
	h = l1
	i = l2
	q = l3
	y = w
	K = w
	L = w
	N = w
d:
	ax = m.G1
	if ax == 2 {
		goto e
	}
	d = w
f:
	aE = m.G1
	T = 0
	if base.B2i32(aE == T)|base.B2i32(d == T) != 0 {
		goto g
	}
	r = L
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	s = K
	t = N
j:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
	e = y
l:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 2) != 0 {
		goto m
	}
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(d == 3) != 0 {
		goto o
	}
	z = s
p:
	aS = m.G1
	if aS == 0 {
		goto q
	}
	W = r
r:
	c = e
	O = z
	P = W
	Q = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(d == 4) != 0 {
		goto t
	}
	x = P
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	u = O
	v = Q
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 5) != 0 {
		goto x
	}
	f = c
y:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(d == 6) != 0 {
		goto z
	}
A:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 7) != 0 {
		goto B
	}
	G = u
C:
	bf = m.G1
	if bf == 0 {
		goto D
	}
E:
	H = f
	I = G
b:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 32
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+24))
	av = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = ap
	h = aw
	i = aq
	q = ar
	y = as
	K = at
	L = au
	N = av
	goto d
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = o
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = n
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 32
	m.StepsLeft = b
	return 0
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	d = aD
	goto f
g:
	m.StepsLeft = b - 1
	aF = Fn12239(m, i, q)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		j = y
		k = K
		l = L
		n = N
		o = 0
		goto a
	}
	r = aF
	goto h
i:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	s = aI
	t = aJ
	goto j
k:
	m.StepsLeft = b - 1
	aL = Fn5789(m, 576)
	a = m.M
	b = m.StepsLeft
	U = 1
	aM = m.G1
	if aM == U {
		j = y
		k = s
		l = r
		n = t
		o = U
		goto a
	}
	e = aL
	goto l
m:
	m.StepsLeft = b - 1
	Fn11941(m, h, e, s, t, q)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		j = e
		k = s
		l = r
		n = t
		o = 2
		goto a
	}
	goto n
o:
	m.StepsLeft = b - 1
	aQ = Fn11949(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		j = e
		k = s
		l = r
		n = t
		o = 3
		goto a
	}
	z = aQ
	goto p
q:
	if r != 0 {
		H = e
		I = z
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+260))
	if V != 0 {
		H = e
		I = z
		goto b
	}
	W = V
	goto r
t:
	m.StepsLeft = b - 1
	aU = Fn12239(m, i, q)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		j = c
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	x = aU
	goto u
v:
	aX = *(*int32)(unsafe.Add(a, uint32(c+432)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+428)))
	m.StepsLeft = b - 1
	Fn5814(m, aX, aY)
	a = m.M
	b = m.StepsLeft
	R = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if X != 0 {
		goto G
	}
H:
	Z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if Z != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	S = c + 16
	ab = *(*int32)(unsafe.Add(a, uint32(S)))
	if ab != 0 {
		goto K
	}
L:
	ad = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if ad != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(S))) = 0
	m.StepsLeft = b - 1
	Fn5814(m, c, 576)
	a = m.M
	b = m.StepsLeft
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if af != 0 {
		goto O
	}
P:
	ah = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if ah != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	u = a5
	v = a6
	goto w
G:
	A = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	aZ = *(*int32)(unsafe.Add(a, uint32(A+4)))
	m.StepsLeft = b - 1
	Fn5814(m, A, aZ+12)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		A = Y
		goto S
	}
	goto H
I:
	B = Z
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	a0 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	m.StepsLeft = b - 1
	Fn5814(m, B, a0+12)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		B = aa
		goto T
	}
	goto J
K:
	C = ab
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	a1 = *(*int32)(unsafe.Add(a, uint32(C+4)))
	m.StepsLeft = b - 1
	Fn5814(m, C, a1+12)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		C = ac
		goto U
	}
	goto L
M:
	D = ad
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	m.StepsLeft = b - 1
	Fn5814(m, D, a2+12)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		D = ae
		goto V
	}
	goto N
O:
	E = af
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	a3 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	m.StepsLeft = b - 1
	Fn5814(m, E, a3+12)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		E = ag
		goto W
	}
	goto P
Q:
	F = ah
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	a4 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	m.StepsLeft = b - 1
	Fn5814(m, F, a4+12)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		F = ai
		goto X
	}
	goto R
x:
	m.StepsLeft = b - 1
	a8 = Fn5789(m, 576)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		j = c
		k = u
		l = x
		n = v
		o = 5
		goto a
	}
	f = a8
	goto y
z:
	m.StepsLeft = b - 1
	Fn11941(m, h, f, u, v, q)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		j = f
		k = u
		l = x
		n = v
		o = 6
		goto a
	}
	goto A
B:
	m.StepsLeft = b - 1
	bd = Fn11949(m, f)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		j = f
		k = u
		l = x
		n = v
		o = 7
		goto a
	}
	G = bd
	goto C
D:
	if x != 0 {
		H = f
		I = G
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+260))
	bg = base.B2i32(aj == 0)
	if aj == 0 {
		c = f
		O = G
		P = bg
		Q = v
		goto s
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	m.StepsLeft = b
	return I
}
func Fn12095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var i, k, j, r, I, J, ad, ae, af, a1, a2, a3, a4, a5, a6, a7 int32
	var t, a8, a9, ag, ah, b, n, o, ba, bb, ai, bc, aj, u, ak, al int32
	var bd, be, bf, am, bg, bh, v, w, x, y, z, bi, an, A, bj, bk int32
	var bl, bm, bn, e, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, B, K int32
	var L, N, O, P, Q, R, S, ao, by, bz, bA, bB, bC, bD, bE, ap int32
	var bF, aq, l, ar, bG, bH, T, as, at, C, bI, au, bJ, bK, av, d int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV, aw, bW, U, bX int32
	var D, E, F, G, H, bY, ax, bZ, b0, b1, b2, b3, b4, b5, ay, b6 int32
	var b7, b8, b9, ca, cb, cc, az, cd, ce, p, V, cf, aA, cg, ch, ci int32
	var cj, ck, cl, cm, cn, aB, co, cp, cq, cr, cs, aC, ct, cu, aD, aE int32
	var aF, aG, aH, cv, aI, cw, cx, cy, cz, cA, cB, cC, aJ, cD, cE, cF int32
	var cG, cH, cI, cJ, aK, cK, cL, q, W, cM, aL, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aM, cV, cW, cX, cY, cZ, c0, c1, X, Y, Z, aa, ab int32
	var ac, c2, c3, c4, c5, c6, c7, h, c8, c9, da int32
	var db, dc, dd, de, df, dg int64
	_, _ = cg, cN
	s = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	i = l0
	k = l1
	j = l2
	r = l3
	I = l4
	J = l5
	ad = s
	ae = s
	af = s
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	t = s
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	b = ad
	n = ae
	o = af
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	v = i
	w = k
	x = j
	y = n
	z = o
l:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(t == an) != 0 {
		goto m
	}
	U = x
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	D = v
	E = w
	F = U
	G = y
	H = z
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	cu = m.G1
	if cu == 0 {
		goto r
	}
	aD = D
	aE = E
	aF = F
	aG = G
	aH = H
s:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aS
	k = a0
	j = aT
	r = aU
	I = aV
	J = aW
	ad = aX
	ae = aY
	af = aZ
	goto f
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ac
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 36
	m.StepsLeft = c
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	t = a7
	goto h
i:
	a9 = m.G0
	ag = a9 - 48
	m.G0 = ag
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	b = ag
	n = ah - 89
	o = ah
	goto j
k:
	switch n {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		D = i
		E = k
		F = j
		G = n
		H = o
		goto b
	default:
	}
	if o != 19 {
		D = i
		E = k
		F = j
		G = n
		H = o
		goto b
	}
w:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb != 22 {
		aD = i
		aE = k
		aF = j
		aG = n
		aH = o
		goto s
	}
	ai = i + 28
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bc + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	u = 8
	ak = k + u
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	bd = *(*int32)(unsafe.Add(a, uint32(r+12)))
	be = *(*int32)(unsafe.Add(a, uint32(r+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + (be - al)
	bf = *(*int32)(unsafe.Add(a, uint32(j+u)))
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf - am
	bg = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am - bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(ak)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	v = b + 24
	w = b + 16
	x = bh
	y = b + u
	z = aj
	goto l
m:
	A = 0
	bj = m.G1
	if bj == 2 {
		goto x
	}
	B = x
	K = z
	L = A
	N = v
	O = w
	P = y
	Q = r
	R = I
	S = J
	ao = A
y:
	by = m.G1
	if by == 2 {
		goto z
	}
	ap = A
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	l = ao
	ar = A
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
E:
	bI = m.G1
	au = 0
	if base.B2i32(bI == au)|base.B2i32(ap == au) != 0 {
		goto F
	}
	av = l
G:
	d = av
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		X = v
		Y = w
		Z = x
		aa = y
		ab = z
		ac = 0
		goto a
	}
	U = aw
	goto n
x:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 40
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = bo
	K = bx
	L = bp
	N = bq
	O = br
	P = bs
	Q = bt
	R = bu
	S = bv
	ao = bw
	goto y
J:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 40
	aw = 0
	goto c
z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ap = bE
	goto A
B:
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	l = aq
	ar = base.B2i32(aq == 0)
	goto C
D:
	if ar != 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l+8)))
	as = bH - T
	at = l + T
	C = (-12 - at) & 3
	if uint32(as) < uint32(C) {
		goto d
	}
	if !(uint32(as-C) < 44) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = C + T + 44
		d = C + (at + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = c - 1
	bJ = Fn11579(m, B, 44, 4)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto J
	}
	av = bJ
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(L)
	bM = 94
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bM)
	de = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dg
	aw = d
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = c
	return U
p:
	ax = 0
	bZ = m.G1
	if bZ == 2 {
		goto K
	}
	ay = ax
L:
	b6 = m.G1
	if b6 == 2 {
		goto M
	}
	az = ax
N:
	cd = m.G1
	if cd == 0 {
		goto O
	}
	V = ay
P:
	cf = m.G1
	aA = 0
	if base.B2i32(cf == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
T:
	aC = 1
	ct = m.G1
	if ct == aC {
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		ac = aC
		goto a
	}
	goto q
K:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ay = b5
	goto L
U:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aB
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aB
	goto T
M:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto N
O:
	ce = m.G0
	p = ce - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5423
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25260354
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(p))) = 25363559
	V = p
	goto P
Q:
	m.StepsLeft = c - 1
	cg = Fn12643(m, 28475344, 25402246, V)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aI = 0
	cw = m.G1
	if cw == 2 {
		goto V
	}
	aJ = aI
W:
	cD = m.G1
	if cD == 2 {
		goto X
	}
	aK = aI
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	W = aJ
aa:
	cM = m.G1
	aL = 0
	if base.B2i32(cM == aL)|base.B2i32(aK == aL) != 0 {
		goto ab
	}
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
ae:
	c0 = m.G1
	if c0 == 1 {
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = aH
		ac = 2
		goto a
	}
	goto u
V:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aJ = cC
	goto W
af:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aM
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = W
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aM
	goto ae
X:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aK = cJ
	goto Y
Z:
	cL = m.G0
	q = cL - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5424
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25260354
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(q))) = 25316711
	W = q
	goto aa
ab:
	m.StepsLeft = c - 1
	cN = Fn12643(m, 28475344, 25402246, W)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var i, k, j, r, I, J, ad, ae, af, a1, a2, a3, a4, a5, a6, a7 int32
	var t, a8, a9, ag, ah, b, n, o, ba, bb, ai, bc, aj, u, ak, al int32
	var bd, be, bf, am, bg, bh, v, w, x, y, z, bi, an, A, bj, bk int32
	var bl, bm, bn, e, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, B, K int32
	var L, N, O, P, Q, R, S, ao, by, bz, bA, bB, bC, bD, bE, ap int32
	var bF, aq, l, ar, bG, bH, T, as, at, C, bI, au, bJ, bK, av, d int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV, aw, bW, U, bX int32
	var D, E, F, G, H, bY, ax, bZ, b0, b1, b2, b3, b4, b5, ay, b6 int32
	var b7, b8, b9, ca, cb, cc, az, cd, ce, p, V, cf, aA, cg, ch, ci int32
	var cj, ck, cl, cm, cn, aB, co, cp, cq, cr, cs, aC, ct, cu, aD, aE int32
	var aF, aG, aH, cv, aI, cw, cx, cy, cz, cA, cB, cC, aJ, cD, cE, cF int32
	var cG, cH, cI, cJ, aK, cK, cL, q, W, cM, aL, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, aM, cV, cW, cX, cY, cZ, c0, c1, X, Y, Z, aa, ab int32
	var ac, c2, c3, c4, c5, c6, c7, h, c8, c9, da int32
	var db, dc, dd, de, df, dg int64
	_, _ = cg, cN
	s = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	i = l0
	k = l1
	j = l2
	r = l3
	I = l4
	J = l5
	ad = s
	ae = s
	af = s
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	t = s
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	b = ad
	n = ae
	o = af
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	v = i
	w = k
	x = j
	y = n
	z = o
l:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(t == an) != 0 {
		goto m
	}
	U = x
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	D = v
	E = w
	F = U
	G = y
	H = z
b:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	cu = m.G1
	if cu == 0 {
		goto r
	}
	aD = D
	aE = E
	aF = F
	aG = G
	aH = H
s:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 36
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aS
	k = a0
	j = aT
	r = aU
	I = aV
	J = aW
	ad = aX
	ae = aY
	af = aZ
	goto f
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ac
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 36
	m.StepsLeft = c
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	t = a7
	goto h
i:
	a9 = m.G0
	ag = a9 - 48
	m.G0 = ag
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	b = ag
	n = ah - 89
	o = ah
	goto j
k:
	switch n {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		D = i
		E = k
		F = j
		G = n
		H = o
		goto b
	default:
	}
	if o != 19 {
		D = i
		E = k
		F = j
		G = n
		H = o
		goto b
	}
w:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if bb != 141 {
		aD = i
		aE = k
		aF = j
		aG = n
		aH = o
		goto s
	}
	ai = i + 28
	bc = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = bc + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	u = 8
	ak = k + u
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = al
	bd = *(*int32)(unsafe.Add(a, uint32(r+12)))
	be = *(*int32)(unsafe.Add(a, uint32(r+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bd + (be - al)
	bf = *(*int32)(unsafe.Add(a, uint32(j+u)))
	am = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf - am
	bg = *(*int32)(unsafe.Add(a, uint32(i+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am - bg
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	db = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(ak)))
	dd = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	v = b + 24
	w = b + 16
	x = bh
	y = b + u
	z = aj
	goto l
m:
	A = 0
	bj = m.G1
	if bj == 2 {
		goto x
	}
	B = x
	K = z
	L = A
	N = v
	O = w
	P = y
	Q = r
	R = I
	S = J
	ao = A
y:
	by = m.G1
	if by == 2 {
		goto z
	}
	ap = A
A:
	bF = m.G1
	if bF == 0 {
		goto B
	}
	l = ao
	ar = A
C:
	bG = m.G1
	if bG == 0 {
		goto D
	}
E:
	bI = m.G1
	au = 0
	if base.B2i32(bI == au)|base.B2i32(ap == au) != 0 {
		goto F
	}
	av = l
G:
	d = av
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		X = v
		Y = w
		Z = x
		aa = y
		ab = z
		ac = 0
		goto a
	}
	U = aw
	goto n
x:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 40
	bn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = bo
	K = bx
	L = bp
	N = bq
	O = br
	P = bs
	Q = bt
	R = bu
	S = bv
	ao = bw
	goto y
J:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = 0
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 40
	aw = 0
	goto c
z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ap = bE
	goto A
B:
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	l = aq
	ar = base.B2i32(aq == 0)
	goto C
D:
	if ar != 0 {
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l+8)))
	as = bH - T
	at = l + T
	C = (-12 - at) & 3
	if uint32(as) < uint32(C) {
		goto d
	}
	if !(uint32(as-C) < 44) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = C + T + 44
		d = C + (at + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = c - 1
	bJ = Fn11579(m, B, 44, 4)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto J
	}
	av = bJ
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = K
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(L)
	bM = 96
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(bM)
	de = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = de
	df = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dg
	aw = d
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = c
	return U
p:
	ax = 0
	bZ = m.G1
	if bZ == 2 {
		goto K
	}
	ay = ax
L:
	b6 = m.G1
	if b6 == 2 {
		goto M
	}
	az = ax
N:
	cd = m.G1
	if cd == 0 {
		goto O
	}
	V = ay
P:
	cf = m.G1
	aA = 0
	if base.B2i32(cf == aA)|base.B2i32(az == aA) != 0 {
		goto Q
	}
R:
	ci = m.G1
	if ci == 0 {
		goto S
	}
T:
	aC = 1
	ct = m.G1
	if ct == aC {
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		ac = aC
		goto a
	}
	goto q
K:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ay = b5
	goto L
U:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aB
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aB
	goto T
M:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto N
O:
	ce = m.G0
	p = ce - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5463
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25260059
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(p))) = 25363559
	V = p
	goto P
Q:
	m.StepsLeft = c - 1
	cg = Fn12643(m, 28475344, 25402246, V)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aI = 0
	cw = m.G1
	if cw == 2 {
		goto V
	}
	aJ = aI
W:
	cD = m.G1
	if cD == 2 {
		goto X
	}
	aK = aI
Y:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	W = aJ
aa:
	cM = m.G1
	aL = 0
	if base.B2i32(cM == aL)|base.B2i32(aK == aL) != 0 {
		goto ab
	}
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
ae:
	c0 = m.G1
	if c0 == 1 {
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = aH
		ac = 2
		goto a
	}
	goto u
V:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aJ = cC
	goto W
af:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aM
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = W
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aM
	goto ae
X:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aK = cJ
	goto Y
Z:
	cL = m.G0
	q = cL - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5464
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25260059
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25298897
	*(*int32)(unsafe.Add(a, uint32(q))) = 25316668
	W = q
	goto aa
ab:
	m.StepsLeft = c - 1
	cN = Fn12643(m, 28475344, 25402246, W)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn12496(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aS, aT, aU, aV, aW, q, aX, aY, aZ, a0, a1, a2, a3, w, x int32
	var ac, K, L, C, y, a4, a5, a6, a7, a8, a9, ba, h, bb, bc, ad int32
	var f, bd, ae, af, be, bf, bg, bh, bi, bj, bk, N, bl, bm, bn, bo int32
	var bp, bq, br, bs, ag, ah, bt, bu, D, bv, bw, bx, by, bz, bA, ai int32
	var bB, bC, bD, bE, bF, aj, bG, c, bH, E, bI, bJ, ak, bK, d, bL int32
	var bM, bN, bO, u, z, r, bP, al, bQ, bR, bS, bT, bU, am, bV, bW int32
	var F, an, bX, O, bY, bZ, b0, b1, b2, b3, b4, b5, ao, b6, b7, P int32
	var b8, ap, b9, ca, Q, cb, cc, cd, ce, cf, cg, aq, ch, ci, cj, ar int32
	var ck, s, cl, as, cm, cn, co, cp, cq, cr, cs, R, ct, cu, cv, cw int32
	var cx, cy, cz, cA, at, au, cB, cC, av, cD, cE, cF, cG, cH, cI, aw int32
	var cJ, cK, cL, cM, cN, ax, cO, e, cP, ay, cQ, cR, cS, cT, cU, A int32
	var cV, cW, cX, cY, cZ, S, T, U, V, W, c0, c1, c2, c3, c4, c5 int32
	var c6, X, c7, az, c8, c9, G, da, aA, db, dc, aB, aC, dd, de, df int32
	var dg, dh, di, B, dj, dk, dl, aD, dm, g, dn, do, dp, aE, dq, H int32
	var dr, ds, dt, aF, I, aG, du, aH, J, aI, dv, dw, dx, dy, dz, aJ int32
	var aK, dA, Y, aL, dB, aM, dC, dD, aN, aO, aP, dE, dF, Z, dG, dH int32
	var aa, dI, dJ, dK, dL, dM, dN, dO, dP, ab, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, aQ, dY, dZ, d0, d1, d2, d3, d4, aR, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, i, j, k, l, n, o, p, ed, ee, ef, eg, eh, ei int32
	var t, ej, ek, el int32
	v = 0
	aS = m.G1
	if aS == 2 {
		goto i
	}
	w = l0
	x = l1
	ac = l2
	K = v
	L = v
	C = v
	y = v
j:
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	h = v
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	f = ac
n:
	bd = m.G1
	ae = 0
	if base.B2i32(bd == ae)|base.B2i32(h == ae) != 0 {
		goto o
	}
	c = L
p:
	bH = m.G1
	if bH != 0 {
		goto q
	}
	E = f + 12
r:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	d = x
t:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	u = w
	z = E
	r = C
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	s = y
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	e = z
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	g = u
B:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 5) != 0 {
		goto C
	}
	aE = r
D:
	dq = m.G1
	if dq != 0 {
		goto E
	}
	H = f + 4
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 6) != 0 {
		goto G
	}
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	Z = g
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	aa = Z
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 7) != 0 {
		goto M
	}
N:
	eb = m.G1
	if eb == 0 {
		goto O
	}
P:
	ec = m.G1
	if ec == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 28
	aW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	w = aX
	x = a3
	ac = aY
	K = aZ
	L = a1
	C = a0
	y = a2
	goto j
a:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = p
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = o
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 28
	m.StepsLeft = b
	return 0
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	h = ba
	goto l
m:
	bc = m.G0
	ad = bc - 16
	m.G0 = ad
	f = ad
	goto n
o:
	af = 0
	be = m.G1
	if be == 2 {
		goto R
	}
	N = af
S:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto T
	}
	ag = af
U:
	if base.B2i32(bl == 0)|base.B2i32(ag == 0) != 0 {
		goto V
	}
	D = N
W:
	bv = m.G1
	if bv == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bG = m.G1
	if bG == 1 {
		i = w
		j = x
		k = K
		l = L
		n = C
		o = y
		p = 0
		goto a
	}
	c = aj
	goto p
R:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	N = bk
	goto S
Y:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ai
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = N
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + ai
	aj = 0
	goto b
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ag = bs
	goto U
V:
	ah = 1
	m.StepsLeft = b - 1
	bt = Fn5628(m, ah, 52)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == ah {
		goto Y
	}
	D = bt
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 1
	aj = D
	goto b
q:
	E = K
	goto r
s:
	m.StepsLeft = b - 1
	bJ = Fn12294(m, w, x, c, E)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bK = m.G1
	if bK == ak {
		i = w
		j = x
		k = E
		l = c
		n = C
		o = y
		p = ak
		goto a
	}
	d = bJ
	goto t
u:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	u = bM
	z = bO
	r = bN
	goto v
w:
	al = 0
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	F = z
	an = al
aa:
	bX = m.G1
	if bX != 0 {
		goto ab
	}
	O = 0
ac:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ad
	}
	ao = al
ae:
	if base.B2i32(bY == 0)|base.B2i32(ao == 0) != 0 {
		goto af
	}
	P = F
ag:
	b8 = m.G1
	if b8 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		i = u
		j = d
		k = z
		l = c
		n = r
		o = y
		p = 2
		goto a
	}
	s = ar
	goto x
ai:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = F
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = O
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ar = 0
	goto c
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	bW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bV
	an = bW
	goto aa
ab:
	O = an
	goto ac
ad:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ao = b5
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn4575(m, F)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto ai
	}
	P = b6
	goto ag
ah:
	if P < 0 {
		Q = O
		goto d
	}
	ap = P & 16777215
	b9 = *(*int32)(unsafe.Add(a, _consts[59]))
	if b9 <= ap {
		Q = 0
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ap<<4)+uint32(_consts[60])))
	Q = ca
d:
	ar = Q
	goto c
y:
	as = 0
	cm = m.G1
	if cm == 2 {
		goto aj
	}
	R = as
ak:
	ct = m.G1
	cu = m.G1
	if cu == 2 {
		goto al
	}
	at = as
am:
	if base.B2i32(ct == 0)|base.B2i32(at == 0) != 0 {
		goto an
	}
	av = R
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		i = u
		j = d
		k = z
		l = c
		n = r
		o = s
		p = 3
		goto a
	}
	e = ax
	goto z
aj:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	R = cs
	goto ak
aq:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + aw
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + aw
	ax = 0
	goto e
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	at = cA
	goto am
an:
	au = 1
	m.StepsLeft = b - 1
	cB = Fn5628(m, au, 12)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == au {
		goto aq
	}
	av = cB
	goto ao
ap:
	ax = av
	goto e
A:
	ay = 0
	cQ = m.G1
	if cQ == 2 {
		goto ar
	}
	S = e
	T = u
	U = r
	V = c
	W = ay
as:
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	X = ay
au:
	c7 = m.G1
	az = 0
	if base.B2i32(c7 == az)|base.B2i32(X == az) != 0 {
		goto av
	}
	G = W
aw:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(X == 1) != 0 {
		goto ax
	}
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
		i = u
		j = d
		k = e
		l = c
		n = r
		o = s
		p = 4
		goto a
	}
	g = aD
	goto B
ar:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+16))
	S = cV
	T = cW
	U = cX
	V = cY
	W = cZ
	goto as
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aC
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aB
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 20
	aD = 0
	goto f
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	X = c6
	goto au
av:
	m.StepsLeft = b - 1
	c8 = Fn5789(m, 576)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aB = W
		aC = 0
		goto g
	}
	G = c8
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn11941(m, S, G, T, U, V)
	a = m.M
	b = m.StepsLeft
	aA = 1
	db = m.G1
	if db == aA {
		aB = G
		aC = aA
		goto g
	}
	goto ay
az:
	aD = G
	goto f
C:
	m.StepsLeft = b - 1
	do = Fn11949(m, g)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		i = g
		j = d
		k = e
		l = c
		n = r
		o = s
		p = 5
		goto a
	}
	aE = do
	goto D
E:
	H = aE
	goto F
G:
	m.StepsLeft = b - 1
	Fn12296(m, H, g, c, s)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = g
		j = d
		k = e
		l = c
		n = H
		o = s
		p = 6
		goto a
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn11608(m, g+424)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11581(m, g+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn11581(m, g+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, g, 576)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF != 0 {
		goto aA
	}
aB:
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aH != 0 {
		goto aC
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	m.StepsLeft = b - 1
	Fn5814(m, e, 12)
	a = m.M
	b = m.StepsLeft
	dw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	switch dw - 2 {
	case 0:
		goto aE
	default:
	case 2:
		goto aF
	}
h:
	m.StepsLeft = b - 1
	Fn5814(m, d, 32)
	a = m.M
	b = m.StepsLeft
	aJ = 0
	aK = c + 32
	dA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dA != 0 {
		goto aG
	}
	aP = 0
aH:
	dE = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn5814(m, dE, aP)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5814(m, c, 52)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = f + 12
	dF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Z = base.B2i32(dF == 0)
	goto J
aA:
	I = aF
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	du = *(*int32)(unsafe.Add(a, uint32(I+4)))
	m.StepsLeft = b - 1
	Fn5814(m, I, du+12)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		I = aG
		goto aI
	}
	goto aB
aC:
	J = aH
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	dv = *(*int32)(unsafe.Add(a, uint32(J+4)))
	m.StepsLeft = b - 1
	Fn5814(m, J, dv+12)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		J = aI
		goto aJ
	}
	goto aD
aF:
	dz = *(*int32)(unsafe.Add(a, uint32(d+12)))
	m.StepsLeft = b - 1
	Fn11609(m, dz)
	a = m.M
	b = m.StepsLeft
	goto h
aE:
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	dy = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5814(m, dx, dy)
	a = m.M
	b = m.StepsLeft
	goto h
aG:
	Y = aJ
	aL = aJ
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aM = dB + Y
	dC = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	dD = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = b - 1
	Fn5814(m, dC, dD<<3)
	a = m.M
	b = m.StepsLeft
	aN = aL + 1
	aO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if uint32(aN) < uint32(aO) {
		Y = Y + 12
		aL = aN
		goto aK
	}
	aP = aO * 12
	goto aH
K:
	if Z != 0 {
		goto P
	}
	dH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = dH
	goto L
M:
	dJ = m.G1
	if dJ == 2 {
		goto aL
	}
	ab = aa
aM:
	dQ = m.G1
	dR = m.G1
	if dR == 2 {
		goto aN
	}
	aQ = 0
aO:
	if base.B2i32(dQ == 0)|base.B2i32(aQ == 0) != 0 {
		goto aP
	}
aQ:
	dZ = m.G1
	if dZ == 0 {
		goto aR
	}
aS:
	ea = m.G1
	if ea == 1 {
		i = aa
		j = d
		k = e
		l = c
		n = H
		o = s
		p = 7
		goto a
	}
	goto N
aL:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	ab = dP
	goto aM
aT:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = 0
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aR = 4
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + aR
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ab
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + aR
	goto aS
aN:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aQ = dX
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5248(m, ab, 6, 10)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aT
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.G0 = f + 16
	m.StepsLeft = b
	return 2
}
func Fn12411(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var G, c, l, H, n, o, p, q, I, r, s, t, u, v, J, w int32
	var x, K, y, L, z, A, B, N, C, O, e, D, P, i int32
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, E int64
	var j, b, k, F, af, ag, f, g, h, ah, ai, aj, ak int64
	var al float64
	G = m.G0
	c = G - 16
	m.G0 = c
	switch l1 - 9 {
	case 0:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		H = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = H
	case 1:
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 4
		Q = int64(*(*int32)(unsafe.Add(a, uint32(n))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 2:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 3:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		r = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 8
		U = *(*int64)(unsafe.Add(a, uint32(r)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 4:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*int32)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 5:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 6:
		s = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 4
		V = int64(*(*int16)(unsafe.Add(a, uint32(s))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 7:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint16)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 8:
		u = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 4
		X = int64(*(*int8)(unsafe.Add(a, uint32(u))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 9:
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 4
		Y = int64(*(*uint8)(unsafe.Add(a, uint32(v))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 10:
		J = *(*int32)(unsafe.Add(a, uint32(l2)))
		w = (J + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 8
		Z = *(*int64)(unsafe.Add(a, uint32(w)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 11:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 12:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (K + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ab = *(*int64)(unsafe.Add(a, uint32(y)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	case 13:
		L = *(*int32)(unsafe.Add(a, uint32(l2)))
		z = (L + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = z + 8
		ac = *(*int64)(unsafe.Add(a, uint32(z)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	case 14:
		A = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = A + 4
		ad = int64(*(*int32)(unsafe.Add(a, uint32(A))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	case 15:
		B = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = B + 4
		ae = int64(*(*uint32)(unsafe.Add(a, uint32(B))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 16:
		N = *(*int32)(unsafe.Add(a, uint32(l2)))
		C = (N + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = C + 8
		al = *(*float64)(unsafe.Add(a, uint32(C)))
		E = 0
		O = m.G0
		e = O - 16
		m.G0 = e
		j = base.I64_reinterpret_f64(al)
		b = j & 4503599627370495
		k = int64(uint64(j)>>52) & 2047
		if k != E {
			if k != 2047 {
				f = k + 15360
				g = int64(uint64(b) >> 4)
				h = b << 60
			} else {
				f = 32767
				g = int64(uint64(b) >> 4)
				h = b << 60
			}
		} else {
			if b == 0 {
				F = 0
				f = F
				g = E
				h = F
			} else {
				D = base.I32_wrap_i64(base.I64_clz(b))
				m.StepsLeft = d - 1
				Fn12725(m, e, b, 0, D+49)
				a = m.M
				d = m.StepsLeft
				af = *(*int64)(unsafe.Add(a, uint32(e)+8))
				ag = *(*int64)(unsafe.Add(a, uint32(e)))
				f = base.I64_extend_i32_u(15372 - D)
				g = af ^ 281474976710656
				h = ag
			}
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = j&int64(-9223372036854775807-1) | f<<48 | g
		m.G0 = e + 16
		ah = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
		ai = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	case 17:
		P = *(*int32)(unsafe.Add(a, uint32(l2)))
		i = (P + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 16
		aj = *(*int64)(unsafe.Add(a, uint32(i)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		ak = *(*int64)(unsafe.Add(a, uint32(i)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	default:
	}
	m.G0 = c + 16
	m.StepsLeft = d
	return
}
func Fn12626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	c = k
a:
	return c
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[20]))
	if f == 0 {
		goto f
	}
	h = f
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[19])) = 25
l:
	k = -1
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	g = 28745668
	*(*int32)(unsafe.Add(b, _consts[20])) = g
	h = g
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[19])) = 25
	goto l
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn12649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, al, am, an, ao, ap, e, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, f, l, p, b, L, C, N, D, O, E, aA, aB, aC, aD, aE int32
	var aF, aG, F, aH, aI, q, d, aJ, P, Q, R, G, aK, S, aL, T int32
	var U, V, r, s, j, aM, aN, t, aO, W, aP, aQ, H, aR, X, u int32
	var aS, v, aT, Y, aU, I, n, aV, Z, aW, w, J, k, K, aX, aY int32
	var aa, aZ, x, a0, a1, ab, ac, ad, y, i, z, A, B, a2, a3, ae int32
	var o, a4, af, a5, ag, ah, ai, aj, ak, a6, a7, a8, a9, ba, bb, g int32
	var bc, bd, be int32
	h = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	f = l0
	l = l1
	p = l2
	b = l3
	L = h
	C = h
	N = h
	D = h
	O = h
	E = h
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	F = h
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	q = L
	d = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	r = q
	s = C
	j = O
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	t = r
m:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(F == W) != 0 {
		goto n
	}
	H = s
o:
	aR = m.G1
	if aR == 0 {
		o = H
		goto a
	}
	X = t
	u = H
p:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	v = 0
r:
	aT = m.G1
	if aT == 0 {
		goto s
	}
	w = X
	J = u
	k = v
	K = E
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(F == 1) != 0 {
		goto u
	}
	x = J
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	ab = f
	ac = w
	ad = j
x:
	y = ab
	i = ac
	z = x
	A = k
	B = ad
b:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ae = z
z:
	o = ae
a:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 40
	ap = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(e)+16))
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	av = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+36))
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aq
	l = az
	p = ar
	b = as
	L = at
	C = av
	N = au
	D = aw
	O = ax
	E = ay
	goto e
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ak
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aj
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 40
	m.StepsLeft = c
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	F = aG
	goto g
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q = aI
	d = l * p
	goto i
j:
	if q != 0 {
		goto B
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q - 1 | Q
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if R&8 != 0 {
		goto C
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + aK
	S = 0
D:
	if S != 0 {
		o = P
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	T = P
	U = aL
E:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = base.B2i32(uint32(d) <= uint32(U-V))
	s = T
	j = V
	goto k
B:
	T = C
	U = q
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b))) = R | 32
	S = -1
	goto D
l:
	if r != 0 {
		X = r
		u = s
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = aN
	goto m
n:
	m.StepsLeft = c - 1
	aP = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, f, d)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		ag = t
		ah = s
		ai = D
		aj = E
		ak = 0
		goto c
	}
	H = aP
	goto o
q:
	v = D
	goto r
s:
	if d == 0 {
		goto F
	}
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aU < Y {
		goto G
	}
	I = f + d
	n = Y
H:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n+I-1))))
	if aV == 10 {
		goto I
	}
	Z = n - 1
	if d+Z != 0 {
		n = Z
		goto H
	}
	y = f
	i = d
	z = I
	A = 0
	B = j
	goto b
F:
	y = f
	i = d
	z = u
	A = v
	B = j
	goto b
G:
	y = f
	i = d
	z = u
	A = v
	B = j
	goto b
I:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+32))
	w = n
	J = I
	k = n + d
	K = aW
	goto t
u:
	m.StepsLeft = c - 1
	aY = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, b, f, k)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aZ = m.G1
	if aZ == aa {
		ag = w
		ah = J
		ai = k
		aj = K
		ak = aa
		goto c
	}
	x = aY
	goto v
w:
	if uint32(x) < uint32(k) {
		o = x
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ab = f + k
	ac = 0 - w
	ad = a1
	goto x
y:
	if i != 0 {
		goto J
	}
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + a3
	ae = i + A
	goto z
J:
	base.MemoryCopy(m, B, y, i)
	goto K
A:
	if o != d {
		a5 = base.I32_div_u_s(o, l)
		m.StepsLeft = c
		return a5
	}
	if l != 0 {
		goto L
	}
	af = 0
M:
	m.StepsLeft = c
	return af
L:
	af = p
	goto M
}
