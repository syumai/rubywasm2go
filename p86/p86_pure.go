package p86

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p76"
	"unsafe"
)

func Fn725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn740(m, c, i)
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
	cC = Fn632(m, c, z)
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
func Fn1052(m *base.Module, l0 int32, l1 int32) {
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
	dP = Fn12637(m, H, b1, s, Y)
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
	dV = Fn9518(m, aq, aa, s)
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
	gC = *(*int64)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(ch)+5)) = gC
	gD = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ch))) = gD
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	d0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	au = d0
	d = cg
	goto I
J:
	m.StepsLeft = b - 1
	Fn1049(m, c, au)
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
	ep = Fn4561(m, q)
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
	es = Fn4568(m, a8)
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
	ex = Fn5597(m, q)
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
	eP = Fn12637(m, d, cC, u, ae)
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
	eU = Fn9518(m, ag, d, u)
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
	gE = *(*int64)(unsafe.Add(a, _consts[2]))
	*(*int64)(unsafe.Add(a, uint32(bk)+5)) = gE
	gF = *(*int64)(unsafe.Add(a, _consts[3]))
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
	fj = Fn4561(m, r)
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
	fm = Fn4568(m, bp)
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
	fr = Fn5597(m, r)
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
	Fn1049(m, c, aJ)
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
	fN = Fn4561(m, n)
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
	fQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if fQ <= c5 {
		Q = 0
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c5<<4)+uint32(_consts[5])))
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
	fZ = Fn12637(m, d, df, v, ai)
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
	f4 = Fn9518(m, aj, d, v)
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
	f9 = int32(*(*uint16)(unsafe.Add(a, _consts[6])))
	*(*uint16)(unsafe.Add(a, uint32(bH)+8)) = uint16(f9)
	gG = *(*int64)(unsafe.Add(a, _consts[7]))
	*(*int64)(unsafe.Add(a, uint32(bH))) = gG
	bI = bH
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1054(m, c, n)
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
	ge = *(*int32)(unsafe.Add(a, _consts[8]))
	aU = ge
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5036(m, aU, 25218770, 0)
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
	gj = *(*int32)(unsafe.Add(a, _consts[8]))
	aV = gj
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5036(m, aV, 25218770, 0)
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
	gp = *(*int32)(unsafe.Add(a, _consts[8]))
	bT = gp
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn5036(m, bT, 25218770, 0)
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
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, eE, eF, eG, eH, eI, p, eJ, eK, eL, eM, eN, eO, eP, eQ, eR int32
	var eS, ac, aK, bu, cA, bv, bw, cB, bx, by, bz, eT, eU, eV, eW, eX int32
	var eY, eZ, d, e0, e1, cC, aL, B, e2, e3, cD, c, cE, bA, v, w int32
	var x, e4, e5, ad, e6, cF, e7, cG, e8, e9, bB, fa, aM, fb, fc, cH int32
	var bC, cI, fd, fe, aN, ff, aO, fg, fh, fi, fj, fk, C, fl, fm, fn int32
	var fo, fp, fq, fr, fs, bD, bE, bF, bG, bH, cJ, cK, cL, ft, fu, fv int32
	var fw, fx, fy, fz, cM, fA, fB, bI, bJ, fC, fD, cN, aP, bK, bL, bM int32
	var fE, cO, fF, fG, cP, fH, fI, fJ, fK, fL, fM, fN, D, fO, fP, fQ int32
	var cQ, cR, fR, n, fS, fT, cS, bN, cT, fU, fV, ae, fW, cU, fX, af int32
	var fY, fZ, f0, f1, f2, ag, f3, f4, f5, f6, f7, ah, J, K, cV, bO int32
	var f8, f9, ga, gb, gc, gd, ge, L, gf, gg, aQ, gh, gi, gj, aR, gk int32
	var cW, cX, gl, gm, bP, gn, E, aS, gp, cY, gq, gr, gs, gt, bQ, gu int32
	var gv, cZ, aT, gw, gx, gy, bR, gz, gA, gB, bS, gC, gD, ai, aj, ak int32
	var gE, gF, gG, gH, gI, gJ, al, gK, gL, gM, bT, gN, bU, gO, aU, gP int32
	var c0, gQ, aV, gR, gS, gT, gU, gV, bV, gW, gX, gY, aW, bW, c1, gZ int32
	var g0, g1, g2, g3, g4, g5, c2, g6, g7, bX, g8, c3, c4, g9, ha, c5 int32
	var hb, hc, hd, he, hf, hg, hh, bY, hi, hj, hk, c6, hl, c7, N, hm int32
	var aX, hn, ho, hp, hq, hr, bZ, hs, ht, hu, q, am, c8, hv, hw, hx int32
	var hy, hz, hA, hB, an, hC, O, hD, hE, c9, da, db, P, Q, hF, b0 int32
	var dc, hG, dd, hH, hI, hJ, de, hK, ao, df, ap, aq, hL, dg, hM, hN int32
	var dh, b1, b2, hO, hP, aY, hQ, hR, hS, di, dj, dk, hT, hU, b3, hV int32
	var hW, hX, aZ, a0, a1, a2, hY, hZ, h0, h1, h2, h3, b4, h4, h5, h6 int32
	var dl, h7, a3, h8, h9, ia, R, ib, dm, ic, dn, do, id, dp, ie, a4 int32
	var a5, b5, ig, ih, ii, dq, ij, dr, ik, ds, b6, S, l, y, il, a6 int32
	var im, in, io, ip, iq, b7, ir, is, it, r, ar, dt, iu, iv, iw, ix int32
	var iy, iz, iA, as, iB, T, iC, iD, du, dv, dw, U, V, iE, b8, dx int32
	var iF, dy, iG, iH, iI, dz, iJ, at, dA, au, av, iK, dB, iL, iM, dC int32
	var b9, ca, iN, iO, a7, iP, iQ, iR, dD, dE, dF, iS, iT, cb, iU, iV int32
	var iW, a8, a9, ba, bb, iX, iY, iZ, i0, i1, i2, cc, i3, i4, i5, dG int32
	var i6, bc, i7, i8, i9, dH, ja, jb, aw, jc, dI, jd, je, jf, cd, jg int32
	var bd, jh, dJ, ji, jj, W, dK, jk, ax, jl, jm, jn, jo, dL, s, jp int32
	var jq, jr, z, js, be, jt, ju, jv, jw, jx, ce, jy, jz, jA, t, ay int32
	var dM, jB, jC, jD, jE, jF, jG, jH, az, jI, X, jJ, jK, dN, dO, dP int32
	var Y, Z, jL, cf, dQ, jM, dR, jN, jO, jP, dS, jQ, aA, dT, aB, aC int32
	var jR, dU, jS, jT, dV, cg, ch, jU, jV, bf, jW, jX, jY, dW, dX, dY int32
	var jZ, j0, ci, j1, j2, j3, bg, bh, bi, bj, j4, j5, j6, j7, j8, j9 int32
	var cj, ka, kb, kc, dZ, kd, H, ke, kf, o, kg, kh, ki, d0, bk, kj int32
	var kk, aD, kl, d1, km, kn, ko, ck, kp, bl, kq, d2, kr, ks, aa, d3 int32
	var kt, aE, ku, kv, kw, kx, d4, cl, ky, kz, aF, F, kA, d5, kB, kC int32
	var kD, cm, kE, aG, kF, bm, kG, kH, cn, kI, kJ, kK, kL, kM, co, kN int32
	var kO, kP, aH, d6, d7, kQ, kR, kS, kT, kU, kV, kW, d8, kX, d9, kY int32
	var bn, bo, kZ, ea, cp, k0, k1, I, k2, cq, eb, k3, ec, ed, k4, k5 int32
	var k6, k7, k8, k9, cr, la, lb, lc, ee, ld, ef, eg, bp, le, lf, eh int32
	var lg, lh, ei, ej, G, bq, li, lj, aI, lk, ek, ll, lm, ln, cs, lo int32
	var br, lp, el, lq, lr, ab, em, ls, aJ, lt, lu, lv, lw, en, bs, lx int32
	var eo, ep, ly, lz, eq, ct, er, lA, lB, es, et, eu, ev, ew, ex, ey int32
	var lC, ez, lD, lE, lF, lG, lH, cu, lI, lJ, lK, bt, cv, cw, lL, lM int32
	var lN, lO, lP, lQ, lR, cx, lS, eA, lT, lU, cy, lV, eB, lW, lX, eC int32
	var eD, lY, lZ, l3, l4, l5, l6, cz, l7, l8, l9, ma, mb, e, f, g int32
	var h, i, j, k, mc, md, me, mf, mg, mh, u, mi, mj, mk int32
	A = 0
	eE = m.G1
	if eE == 2 {
		goto q
	}
	ac = l0
	aK = l1
	bu = l2
	cA = A
	bv = A
	bw = A
	cB = A
	bx = A
	by = A
	bz = A
r:
	eT = m.G1
	if eT == 2 {
		goto s
	}
	d = A
t:
	e0 = m.G1
	if e0 == 0 {
		goto u
	}
	aL = cA
	B = cB
v:
	e2 = m.G1
	if e2 == 0 {
		goto w
	}
	cD = bx
	c = by
x:
	cE = aL
	bA = bv
	v = bw
	w = cD
	x = bz
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e4 = m.G1
	if e4 == 0 {
		goto z
	}
	ad = cE
A:
	e6 = m.G1
	if ad != 0 {
		goto B
	}
	cF = 1
C:
	if cF != 0 {
		goto D
	}
	aM = ad
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	aN = bA
G:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	n = aM
I:
	fS = m.G1
	if fS == 0 {
		goto J
	}
	ae = aN
K:
	fW = m.G1
	if ae != 0 {
		goto L
	}
	cU = 1
M:
	if cU != 0 {
		goto N
	}
	aU = ae
O:
	gP = m.G1
	if w != 0 {
		goto P
	}
	c0 = 1
Q:
	if c0 != 0 {
		goto R
	}
	N = w
S:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	a3 = aU
U:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(d == 5) != 0 {
		goto V
	}
	R = a3
W:
	ib = m.G1
	if ib == 0 {
		goto X
	}
	a4 = R
	a5 = v
	b5 = x
Y:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	dq = a4
aa:
	ij = m.G1
	if ij == 0 {
		goto ab
	}
	ds = dq
ac:
	b6 = ds
	S = a5
	l = N
	y = b5
ad:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
	bc = b6
af:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(d == 8) != 0 {
		goto ag
	}
	dH = bc
ah:
	ja = m.G1
	if ja == 0 {
		goto ai
	}
	aw = dH
aj:
	jc = m.G1
	if aw != 0 {
		goto ak
	}
	dI = 1
al:
	if dI != 0 {
		goto am
	}
	bd = aw
an:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(d == 10) != 0 {
		goto ao
	}
	W = bd
ap:
	dK = 1
	jk = m.G1
	if jk != 0 {
		goto aq
	}
	ax = base.B2i32(W&dK == 0)
ar:
	jl = m.G1
	if ax|jl == 0 {
		s = W >> (uint(dK) % 32)
		goto as
	}
	jm = m.G1
	if base.B2i32(jm == 0)|base.B2i32(d == 11) != 0 {
		goto at
	}
	dL = W
au:
	s = dL
as:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(d == 12) != 0 {
		goto av
	}
	z = ax
aw:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(d == 13) != 0 {
		goto ax
	}
	H = n
ay:
	ke = m.G1
	if ke == 0 {
		goto az
	}
	o = y
aA:
	kg = m.G1
	if base.B2i32(kg == 0)|base.B2i32(d == 14) != 0 {
		goto aB
	}
aC:
	ki = m.G1
	if ki == 0 {
		goto aD
	}
	bk = H
aE:
	kj = m.G1
	if kj == 0 {
		goto aF
	}
	aD = bk
aG:
	kl = m.G1
	if aD != 0 {
		goto aH
	}
	d1 = 1
aI:
	if d1 != 0 {
		goto aJ
	}
	bl = aD
aK:
	kq = m.G1
	if base.B2i32(kq == 0)|base.B2i32(d == 16) != 0 {
		goto aL
	}
	aa = bl
aM:
	d3 = 1
	kt = m.G1
	if kt != 0 {
		goto aN
	}
	aE = base.B2i32(aa&d3 == 0)
aO:
	ku = m.G1
	if aE|ku == 0 {
		cl = aa >> (uint(d3) % 32)
		goto aP
	}
	kv = m.G1
	if base.B2i32(kv == 0)|base.B2i32(d == 17) != 0 {
		goto aQ
	}
	d4 = aa
aR:
	cl = d4
aP:
	ky = m.G1
	if ky == 0 {
		goto aS
	}
	aF = cl
	F = s
aT:
	kA = m.G1
	if aF != 0 {
		goto aU
	}
	d5 = 1
aV:
	if d5 != 0 {
		goto aW
	}
	aG = aF
aX:
	kF = m.G1
	if kF != 0 {
		goto aY
	}
	bm = base.B2i32(F+1073741824 < 0)
aZ:
	kG = m.G1
	if bm|kG != 0 {
		goto a0
	}
	eg = 1
	bp = F<<(uint(eg)%32) | eg
a1:
	le = m.G1
	if le == 0 {
		goto a2
	}
a3:
	lf = m.G1
	if base.B2i32(lf == 0)|base.B2i32(d == 20) != 0 {
		goto a4
	}
	ei = aG
a5:
	ej = ei
	G = F
	bq = bp
a6:
	li = m.G1
	if li == 0 {
		goto a7
	}
	aI = ej
a8:
	lk = m.G1
	if aI != 0 {
		goto a9
	}
	ek = 1
ba:
	if ek != 0 {
		goto bb
	}
	br = aI
bc:
	lp = m.G1
	if base.B2i32(lp == 0)|base.B2i32(d == 22) != 0 {
		goto bd
	}
	ab = br
be:
	em = 1
	ls = m.G1
	if ls != 0 {
		goto bf
	}
	aJ = base.B2i32(ab&em == 0)
bg:
	lt = m.G1
	if aJ|lt == 0 {
		bs = ab >> (uint(em) % 32)
		goto bh
	}
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(d == 23) != 0 {
		goto bi
	}
	en = ab
bj:
	bs = en
bh:
	lx = m.G1
	if lx == 0 {
		goto bk
	}
	ep = bs
bl:
	ly = m.G1
	if ly == 0 {
		goto bm
	}
	et = ep
	eu = G
	ev = aJ
	ew = l
	ex = c
	ey = o
bn:
	lC = m.G1
	if base.B2i32(lC == 0)|base.B2i32(d == 24) != 0 {
		goto bo
	}
bp:
	mb = m.G1
	if mb == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 40
	eI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	eK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(p)+16))
	eN = *(*int32)(unsafe.Add(a, uint32(p)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(p)+24))
	eP = *(*int32)(unsafe.Add(a, uint32(p)+28))
	eQ = *(*int32)(unsafe.Add(a, uint32(p)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+36))
	eS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ac = eJ
	aK = eS
	bu = eK
	cA = eL
	bv = eM
	bw = eN
	cB = eO
	bx = eP
	by = eQ
	bz = eR
	goto r
a:
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(md))) = k
	me = m.G2
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(me))) = mg + 4
	mh = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(mh)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = j
	mi = m.G2
	mj = m.G2
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	*(*int32)(unsafe.Add(a, uint32(mi))) = mk + 40
	m.StepsLeft = b
	return 0
s:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	d = eZ
	goto t
u:
	e1 = m.G0
	cC = e1 - 16
	m.G0 = cC
	aL = base.B2i32(uint32(ac-3) <= 4294967293)
	B = cC
	goto v
w:
	if aL != 0 {
		et = aL
		eu = bv
		ev = bw
		ew = bx
		ex = by
		ey = bz
		goto bn
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	cD = 0
	c = e3
	goto x
z:
	e5 = *(*int32)(unsafe.Add(a, _consts[9]))
	ad = e5
	goto A
B:
	cF = e6
	goto C
D:
	e7 = m.G1
	cG = 0
	if base.B2i32(e7 == cG)|base.B2i32(d == cG) != 0 {
		goto br
	}
	bB = ad
bs:
	fa = m.G1
	if fa == 0 {
		goto bt
	}
bu:
	aM = bB
	goto E
br:
	m.StepsLeft = b - 1
	e8 = Fn9946(m, 25172468, 3)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		e = ad
		f = bA
		g = v
		h = w
		i = c
		j = x
		k = 0
		goto a
	}
	bB = e8
	goto bs
bt:
	*(*int32)(unsafe.Add(a, _consts[9])) = bB
	goto bu
F:
	fc = m.G0
	cH = 16
	bC = fc - cH
	m.G0 = bC
	m.StepsLeft = b - 1
	cI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = cI
	fd = *(*int32)(unsafe.Add(a, uint32(cI+8)))
	m.StepsLeft = b - 1
	fe = Fn10780(m, fd)
	a = m.M
	b = m.StepsLeft
	m.G0 = bC + cH
	aN = base.B2i32(fe != 0)
	goto G
H:
	aO = 0
	fg = m.G1
	if fg == 2 {
		goto bv
	}
	bD = bu
	bE = aM
	bF = ac
	bG = aK
	bH = aN
	cJ = aO
	cK = aO
	cL = aO
bw:
	ft = m.G1
	if ft == 2 {
		goto bx
	}
	cM = aO
by:
	fA = m.G1
	if fA == 0 {
		goto bz
	}
	aP = bH
	bK = cJ
	bL = cK
	bM = cL
bA:
	fE = m.G1
	cO = 0
	if base.B2i32(fE == cO)|base.B2i32(cM == cO) != 0 {
		goto bB
	}
	cP = aP
bC:
	fH = m.G1
	if fH == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cR = 1
	fR = m.G1
	if fR == cR {
		e = aM
		f = aN
		g = v
		h = w
		i = c
		j = x
		k = cR
		goto a
	}
	n = cQ
	goto I
bv:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 32
	fk = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(C)))
	fm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(C)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(C)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(C)+20))
	fr = *(*int32)(unsafe.Add(a, uint32(C)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(C)+28))
	bD = fl
	bE = fm
	bF = fn
	bG = fo
	bH = fp
	cJ = fs
	cK = fq
	cL = fr
	goto bw
bE:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = 0
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bL
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = bM
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bK
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 32
	cQ = 0
	goto j
bx:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	cM = fz
	goto by
bz:
	fB = m.G0
	bI = fB - 16
	m.G0 = bI
	bJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = bJ
	fC = *(*int32)(unsafe.Add(a, uint32(bJ+8)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+12)))
	if bH != 0 {
		goto bF
	}
	cN = 1
bG:
	aP = cN
	bK = fD
	bL = bI
	bM = bJ
	goto bA
bF:
	cN = 4
	goto bG
bB:
	m.StepsLeft = b - 1
	fF = Fn11021(m, bM, bD, bE, bF, bG, aP, bK)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bE
	}
	cP = fF
	goto bC
bD:
	m.G0 = bL + 16
	cQ = cP
	goto j
J:
	fT = m.G0
	cS = 16
	bN = fT - cS
	m.G0 = bN
	m.StepsLeft = b - 1
	cT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = cT
	fU = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	m.StepsLeft = b - 1
	fV = Fn10781(m, fU)
	a = m.M
	b = m.StepsLeft
	m.G0 = bN + cS
	ae = base.B2i32(base.B2i32(fV != 0) == 0)
	goto K
L:
	cU = fW
	goto M
N:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(d == 2) != 0 {
		goto bH
	}
	bU = ae
bI:
	gO = m.G1
	if gO == 0 {
		b6 = bU
		S = v
		l = w
		y = x
		goto ad
	}
	aU = bU
	goto O
bH:
	af = 0
	fY = m.G1
	if fY == 2 {
		goto bJ
	}
	ah = af
	J = af
	K = n
	cV = af
	bO = af
bK:
	f8 = m.G1
	if f8 == 2 {
		goto bL
	}
	L = af
bM:
	gf = m.G1
	if gf == 0 {
		goto bN
	}
	aQ = cV
bO:
	gh = m.G1
	if gh == 0 {
		goto bP
	}
	aR = aQ
bQ:
	gk = m.G1
	cW = 0
	if base.B2i32(gk == cW)|base.B2i32(L == cW) != 0 {
		goto bR
	}
	bP = ah
bS:
	gn = m.G1
	if gn == 0 {
		goto bT
	}
	E = bP
	aS = aR
bU:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(L == 1) != 0 {
		goto bV
	}
bW:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(L == 2) != 0 {
		goto bX
	}
	bQ = aS
bY:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto bZ
	}
	cZ = base.B2i32(bQ == 2)
b0:
	if base.B2i32(gu == 0)&cZ == 0 {
		goto b1
	}
b2:
	gD = m.G1
	if gD == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gN = m.G1
	if gN == 1 {
		e = n
		f = ae
		g = v
		h = w
		i = c
		j = x
		k = 2
		goto a
	}
	bU = bT
	goto bI
bJ:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 20
	f2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	f4 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	f7 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = f3
	J = f7
	K = f4
	cV = f5
	bO = f6
	goto bK
b:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = ak
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bO
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 20
	bT = 0
	goto f
bL:
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb - 4
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	L = ge
	goto bM
bN:
	m.StepsLeft = b - 1
	gg = Fn5246(m)
	a = m.M
	b = m.StepsLeft
	aQ = gg
	goto bO
bP:
	if aQ != 0 {
		E = ah
		aS = aQ
		goto bU
	}
	m.StepsLeft = b - 1
	gi = Fn5255(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gj = Fn9954(m, gi)
	a = m.M
	b = m.StepsLeft
	aR = gj
	goto bQ
bR:
	cX = 0
	m.StepsLeft = b - 1
	gl = Fn4871(m, K, aR, ah, J, cX)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		ai = ah
		aj = aR
		ak = cX
		goto b
	}
	bP = gl
	goto bS
bT:
	bT = bP
	goto f
bV:
	m.StepsLeft = b - 1
	Fn1917(m, E, J, 25266254)
	a = m.M
	b = m.StepsLeft
	cY = 1
	gq = m.G1
	if gq == cY {
		ai = E
		aj = aS
		ak = cY
		goto b
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	gs = Fn1916(m, E, J, K)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		ai = E
		aj = aS
		ak = 2
		goto b
	}
	bQ = gs
	goto bY
bZ:
	cZ = bO
	goto b0
b1:
	aT = bQ
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(L == 3) != 0 {
		goto b5
	}
	bR = aT
b6:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(L == 4) != 0 {
		goto b7
	}
	bS = bR
b8:
	gC = m.G1
	if base.B2i32(gC == 0)&base.B2i32(bS != 2) != 0 {
		aT = bS
		goto b4
	}
	goto b2
b5:
	m.StepsLeft = b - 1
	gx = Fn11033(m, aT)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		ai = E
		aj = aT
		ak = 3
		goto b
	}
	bR = gx
	goto b6
b7:
	m.StepsLeft = b - 1
	gA = Fn1916(m, E, J, K)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		ai = E
		aj = bR
		ak = 4
		goto b
	}
	bS = gA
	goto b8
b3:
	bT = K
	goto f
P:
	c0 = gP
	goto Q
R:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(d == 3) != 0 {
		goto b9
	}
	c7 = w
ca:
	N = c7
	goto S
b9:
	aV = 0
	gR = m.G1
	if gR == 2 {
		goto cb
	}
	aW = aV
	bW = aV
	c1 = aV
cc:
	gZ = m.G1
	if gZ == 2 {
		goto cd
	}
	c2 = aV
ce:
	g6 = m.G1
	if g6 == 0 {
		goto cf
	}
	bX = c1
cg:
	g8 = m.G1
	c3 = 0
	if base.B2i32(g8 == c3)|base.B2i32(c2 == c3) != 0 {
		goto ch
	}
	c5 = aW
ci:
	hb = m.G1
	if hb == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hl = m.G1
	if hl == 1 {
		e = n
		f = aU
		g = v
		h = w
		i = c
		j = x
		k = 3
		goto a
	}
	c7 = c6
	goto ca
cb:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 12
	gV = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(bV)))
	gX = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	aW = gW
	bW = gX
	c1 = gY
	goto cc
ck:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = c4
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aW
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(bY)+8)) = bX
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 12
	c6 = 0
	goto k
cd:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	c2 = g5
	goto ce
cf:
	g7 = *(*int32)(unsafe.Add(a, _consts[11]))
	bX = g7
	goto cg
ch:
	c4 = 0
	m.StepsLeft = b - 1
	g9 = Fn9504(m, bX, aW, bW, c4)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		goto ck
	}
	c5 = g9
	goto ci
cj:
	c6 = c5
	goto k
T:
	aX = 0
	hn = m.G1
	if hn == 2 {
		goto cl
	}
	q = n
	am = aX
	c8 = aX
cm:
	hv = m.G1
	if hv == 2 {
		goto cn
	}
	an = aX
co:
	hC = m.G1
	if hC != 0 {
		goto cp
	}
	O = base.B2i32(q == 0)
cq:
	hD = m.G1
	if hD == 0 {
		goto cr
	}
	db = aX
	P = am
	Q = O
cs:
	hF = m.G1
	if hF == 0 {
		goto ct
	}
cu:
	hG = m.G1
	dd = 0
	if base.B2i32(hG == dd)|base.B2i32(an == dd) != 0 {
		goto cv
	}
cw:
	hI = m.G1
	if hI == 0 {
		goto cx
	}
cy:
	hJ = m.G1
	if hJ == 0 {
		goto cz
	}
	ap = P
	aq = Q
g:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(an == 1) != 0 {
		goto cA
	}
cB:
	hN = m.G1
	if hN == 0 {
		goto cC
	}
	dh = q
	b1 = ap
	b2 = aq
cD:
	hO = m.G1
	if hO == 0 {
		goto cE
	}
	aY = dh
cF:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(an == 2) != 0 {
		goto cG
	}
cH:
	hS = m.G1
	if hS == 0 {
		goto cI
	}
	di = aY
	dj = b1
	dk = b2
cJ:
	hT = m.G1
	if hT == 0 {
		goto cK
	}
	b3 = di
cL:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(an == 3) != 0 {
		goto cM
	}
cN:
	hX = m.G1
	if hX == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	h7 = m.G1
	if h7 == 1 {
		e = n
		f = aU
		g = v
		h = N
		i = c
		j = x
		k = 4
		goto a
	}
	a3 = dl
	goto U
cl:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 12
	hr = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ht = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	q = hs
	am = hu
	c8 = ht
	goto cm
c:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = a2
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = a0
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 12
	dl = 0
	goto l
cn:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	an = hB
	goto co
cp:
	O = c8
	goto cq
cr:
	if O != 0 {
		ap = am
		aq = O
		goto g
	}
	if q&3 != 0 {
		ap = am
		aq = O
		goto g
	}
	hE = *(*int32)(unsafe.Add(a, uint32(q)))
	if hE&31 != 12 {
		ap = am
		aq = O
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	da = c9 & -2
	db = da
	P = c9
	Q = da
	goto cs
ct:
	b0 = db
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b0 == 27705632 {
		goto cy
	}
	dc = *(*int32)(unsafe.Add(a, uint32(b0)+52))
	if dc != 0 {
		b0 = dc
		goto cP
	}
	goto cu
cv:
	m.StepsLeft = b - 1
	Fn5076(m, Q, 27705632)
	a = m.M
	b = m.StepsLeft
	hH = m.G1
	if hH == 1 {
		aZ = q
		a0 = P
		a1 = Q
		a2 = 0
		goto c
	}
	goto cw
cx:
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	de = q + 20
	if P&1 == 0 {
		goto cQ
	}
	ao = de
cR:
	df = *(*int32)(unsafe.Add(a, uint32(ao)))
	if df&1 == 0 {
		dh = ao
		b1 = P
		b2 = Q
		goto cD
	}
	if df&64 != 0 {
		di = ao
		dj = P
		dk = Q
		goto cJ
	}
	dl = ao
	goto l
cQ:
	hK = *(*int32)(unsafe.Add(a, uint32(de)))
	ao = hK
	goto cR
cA:
	m.StepsLeft = b - 1
	Fn5077(m, q, 25269095)
	a = m.M
	b = m.StepsLeft
	dg = 1
	hM = m.G1
	if hM == dg {
		aZ = q
		a0 = ap
		a1 = aq
		a2 = dg
		goto c
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	hP = *(*int32)(unsafe.Add(a, _consts[12]))
	aY = hP
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn5036(m, aY, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		aZ = aY
		a0 = b1
		a1 = b2
		a2 = 2
		goto c
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	hU = *(*int32)(unsafe.Add(a, _consts[13]))
	b3 = hU
	goto cL
cM:
	m.StepsLeft = b - 1
	Fn5036(m, b3, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		aZ = b3
		a0 = dj
		a1 = dk
		a2 = 3
		goto c
	}
	goto cN
cO:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	h9 = Fn1908(m, a3, 2)
	a = m.M
	b = m.StepsLeft
	ia = m.G1
	if ia == 1 {
		e = n
		f = a3
		g = v
		h = N
		i = c
		j = x
		k = 5
		goto a
	}
	R = h9
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = R
	dm = R + 16
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	dn = 0
	do = base.B2i32(ic&32 == dn)
	if do == dn {
		goto cS
	}
	dp = dm
cT:
	ie = *(*int32)(unsafe.Add(a, uint32(R)+12))
	a4 = ie
	a5 = dp
	b5 = do
	goto Y
cS:
	id = *(*int32)(unsafe.Add(a, uint32(dm)))
	dp = id
	goto cT
Z:
	m.StepsLeft = b - 1
	ih = Fn9518(m, N, a5, a4)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		e = n
		f = a4
		g = a5
		h = N
		i = c
		j = b5
		k = 6
		goto a
	}
	dq = ih
	goto aa
ab:
	dr = B + 12
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dr
	ik = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = ik
	goto ac
ae:
	a6 = 0
	im = m.G1
	if im == 2 {
		goto cU
	}
	r = n
	ar = a6
	dt = a6
cV:
	iu = m.G1
	if iu == 2 {
		goto cW
	}
	as = a6
cX:
	iB = m.G1
	if iB != 0 {
		goto cY
	}
	T = base.B2i32(r == 0)
cZ:
	iC = m.G1
	if iC == 0 {
		goto c0
	}
	dw = a6
	U = ar
	V = T
c1:
	iE = m.G1
	if iE == 0 {
		goto c2
	}
c3:
	iF = m.G1
	dy = 0
	if base.B2i32(iF == dy)|base.B2i32(as == dy) != 0 {
		goto c4
	}
c5:
	iH = m.G1
	if iH == 0 {
		goto c6
	}
c7:
	iI = m.G1
	if iI == 0 {
		goto c8
	}
	au = U
	av = V
h:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(as == 1) != 0 {
		goto c9
	}
da:
	iM = m.G1
	if iM == 0 {
		goto db
	}
	dC = r
	b9 = au
	ca = av
dc:
	iN = m.G1
	if iN == 0 {
		goto dd
	}
	a7 = dC
de:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(as == 2) != 0 {
		goto df
	}
dg:
	iR = m.G1
	if iR == 0 {
		goto dh
	}
	dD = a7
	dE = b9
	dF = ca
di:
	iS = m.G1
	if iS == 0 {
		goto dj
	}
	cb = dD
dk:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(as == 3) != 0 {
		goto dl
	}
dm:
	iW = m.G1
	if iW == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i6 = m.G1
	if i6 == 1 {
		e = n
		f = b6
		g = S
		h = l
		i = c
		j = y
		k = 7
		goto a
	}
	bc = dG
	goto af
cU:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(b7)))
	is = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	it = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	r = ir
	ar = it
	dt = is
	goto cV
d:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = bb
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = a8
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(cc)+8)) = a9
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 12
	dG = 0
	goto m
cW:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	as = iA
	goto cX
cY:
	T = dt
	goto cZ
c0:
	if T != 0 {
		au = ar
		av = T
		goto h
	}
	if r&3 != 0 {
		au = ar
		av = T
		goto h
	}
	iD = *(*int32)(unsafe.Add(a, uint32(r)))
	if iD&31 != 12 {
		au = ar
		av = T
		goto h
	}
	du = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dv = du & -2
	dw = dv
	U = du
	V = dv
	goto c1
c2:
	b8 = dw
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == 27705632 {
		goto c7
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b8)+52))
	if dx != 0 {
		b8 = dx
		goto do
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn5076(m, V, 27705632)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		a8 = r
		a9 = U
		ba = V
		bb = 0
		goto d
	}
	goto c5
c6:
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	dz = r + 20
	if U&1 == 0 {
		goto dp
	}
	at = dz
dq:
	dA = *(*int32)(unsafe.Add(a, uint32(at)))
	if dA&1 == 0 {
		dC = at
		b9 = U
		ca = V
		goto dc
	}
	if dA&64 != 0 {
		dD = at
		dE = U
		dF = V
		goto di
	}
	dG = at
	goto m
dp:
	iJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	at = iJ
	goto dq
c9:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25269095)
	a = m.M
	b = m.StepsLeft
	dB = 1
	iL = m.G1
	if iL == dB {
		a8 = r
		a9 = au
		ba = av
		bb = dB
		goto d
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	iO = *(*int32)(unsafe.Add(a, _consts[12]))
	a7 = iO
	goto de
df:
	m.StepsLeft = b - 1
	Fn5036(m, a7, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		a8 = a7
		a9 = b9
		ba = ca
		bb = 2
		goto d
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	iT = *(*int32)(unsafe.Add(a, _consts[13]))
	cb = iT
	goto dk
dl:
	m.StepsLeft = b - 1
	Fn5036(m, cb, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a8 = cb
		a9 = dE
		ba = dF
		bb = 3
		goto d
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	i8 = Fn1908(m, bc, 2)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		e = n
		f = bc
		g = S
		h = l
		i = c
		j = y
		k = 8
		goto a
	}
	dH = i8
	goto ah
ai:
	jb = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = jb
	goto aj
ak:
	dI = jc
	goto al
am:
	jd = m.G1
	if base.B2i32(jd == 0)|base.B2i32(d == 9) != 0 {
		goto dr
	}
	cd = aw
ds:
	jg = m.G1
	if jg == 0 {
		goto dt
	}
du:
	bd = cd
	goto an
dr:
	m.StepsLeft = b - 1
	je = Fn9946(m, 25194507, 3)
	a = m.M
	b = m.StepsLeft
	jf = m.G1
	if jf == 1 {
		e = n
		f = aw
		g = S
		h = l
		i = c
		j = y
		k = 9
		goto a
	}
	cd = je
	goto ds
dt:
	*(*int32)(unsafe.Add(a, _consts[14])) = cd
	goto du
ao:
	dJ = 0
	m.StepsLeft = b - 1
	ji = Fn10834(m, c, bd, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		e = n
		f = bd
		g = S
		h = l
		i = c
		j = y
		k = 10
		goto a
	}
	W = ji
	goto ap
aq:
	ax = S
	goto ar
at:
	m.StepsLeft = b - 1
	jn = Fn7407(m, W)
	a = m.M
	b = m.StepsLeft
	jo = m.G1
	if jo == 1 {
		e = n
		f = W
		g = ax
		h = l
		i = c
		j = y
		k = 11
		goto a
	}
	dL = jn
	goto au
av:
	m.StepsLeft = b - 1
	jq = Fn1864(m, n)
	a = m.M
	b = m.StepsLeft
	jr = m.G1
	if jr == 1 {
		e = n
		f = s
		g = ax
		h = l
		i = c
		j = y
		k = 12
		goto a
	}
	z = jq
	goto aw
ax:
	be = 0
	jt = m.G1
	if jt == 2 {
		goto dv
	}
	t = n
	ay = be
	dM = be
dw:
	jB = m.G1
	if jB == 2 {
		goto dx
	}
	az = be
dy:
	jI = m.G1
	if jI != 0 {
		goto dz
	}
	X = base.B2i32(t == 0)
dA:
	jJ = m.G1
	if jJ == 0 {
		goto dB
	}
	dP = be
	Y = ay
	Z = X
dC:
	jL = m.G1
	if jL == 0 {
		goto dD
	}
dE:
	jM = m.G1
	dR = 0
	if base.B2i32(jM == dR)|base.B2i32(az == dR) != 0 {
		goto dF
	}
dG:
	jO = m.G1
	if jO == 0 {
		goto dH
	}
dI:
	jP = m.G1
	if jP == 0 {
		goto dJ
	}
	aB = Y
	aC = Z
i:
	jR = m.G1
	if base.B2i32(jR == 0)|base.B2i32(az == 1) != 0 {
		goto dK
	}
dL:
	jT = m.G1
	if jT == 0 {
		goto dM
	}
	dV = t
	cg = aB
	ch = aC
dN:
	jU = m.G1
	if jU == 0 {
		goto dO
	}
	bf = dV
dP:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(az == 2) != 0 {
		goto dQ
	}
dR:
	jY = m.G1
	if jY == 0 {
		goto dS
	}
	dW = bf
	dX = cg
	dY = ch
dT:
	jZ = m.G1
	if jZ == 0 {
		goto dU
	}
	ci = dW
dV:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(az == 3) != 0 {
		goto dW
	}
dX:
	j3 = m.G1
	if j3 == 0 {
		goto dY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	kd = m.G1
	if kd == 1 {
		e = n
		f = s
		g = z
		h = l
		i = c
		j = y
		k = 13
		goto a
	}
	H = dZ
	goto ay
dv:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 12
	jx = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(ce)))
	jz = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	t = jy
	ay = jA
	dM = jz
	goto dw
e:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = bj
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = bg
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(cj)+8)) = bh
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 12
	dZ = 0
	goto n
dx:
	jC = m.G2
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jE - 4
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	az = jH
	goto dy
dz:
	X = dM
	goto dA
dB:
	if X != 0 {
		aB = ay
		aC = X
		goto i
	}
	if t&3 != 0 {
		aB = ay
		aC = X
		goto i
	}
	jK = *(*int32)(unsafe.Add(a, uint32(t)))
	if jK&31 != 12 {
		aB = ay
		aC = X
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dO = dN & -2
	dP = dO
	Y = dN
	Z = dO
	goto dC
dD:
	cf = dP
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cf == 27705632 {
		goto dI
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(cf)+52))
	if dQ != 0 {
		cf = dQ
		goto dZ
	}
	goto dE
dF:
	m.StepsLeft = b - 1
	Fn5076(m, Z, 27705632)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == 1 {
		bg = t
		bh = Y
		bi = Z
		bj = 0
		goto e
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	dS = t + 20
	if Y&1 == 0 {
		goto d0
	}
	aA = dS
d1:
	dT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if dT&1 == 0 {
		dV = aA
		cg = Y
		ch = Z
		goto dN
	}
	if dT&64 != 0 {
		dW = aA
		dX = Y
		dY = Z
		goto dT
	}
	dZ = aA
	goto n
d0:
	jQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	aA = jQ
	goto d1
dK:
	m.StepsLeft = b - 1
	Fn5077(m, t, 25269095)
	a = m.M
	b = m.StepsLeft
	dU = 1
	jS = m.G1
	if jS == dU {
		bg = t
		bh = aB
		bi = aC
		bj = dU
		goto e
	}
	goto dL
dM:
	base.Wasm_trap_unreachable()
	for {
	}
dO:
	jV = *(*int32)(unsafe.Add(a, _consts[12]))
	bf = jV
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn5036(m, bf, 25238089, 0)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		bg = bf
		bh = cg
		bi = ch
		bj = 2
		goto e
	}
	goto dR
dS:
	base.Wasm_trap_unreachable()
	for {
	}
dU:
	j0 = *(*int32)(unsafe.Add(a, _consts[13]))
	ci = j0
	goto dV
dW:
	m.StepsLeft = b - 1
	Fn5036(m, ci, 25191530, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		bg = ci
		bh = dX
		bi = dY
		bj = 3
		goto e
	}
	goto dX
dY:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	kf = *(*int32)(unsafe.Add(a, uint32(H)+128))
	o = kf
	goto aA
aB:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, H)
	a = m.M
	b = m.StepsLeft
	kh = m.G1
	if kh == 1 {
		e = H
		f = s
		g = z
		h = l
		i = c
		j = o
		k = 14
		goto a
	}
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(H)+104)) = 8589934594
	d0 = 2
	*(*int32)(unsafe.Add(a, uint32(H)+80)) = d0
	bk = base.B2i32(z == d0)
	goto aE
aF:
	if bk != 0 {
		ej = bk
		G = s
		bq = z
		goto a6
	}
	kk = *(*int32)(unsafe.Add(a, _consts[15]))
	aD = kk
	goto aG
aH:
	d1 = kl
	goto aI
aJ:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(d == 15) != 0 {
		goto d2
	}
	ck = aD
d3:
	kp = m.G1
	if kp == 0 {
		goto d4
	}
d5:
	bl = ck
	goto aK
d2:
	m.StepsLeft = b - 1
	kn = Fn9946(m, 25246015, 6)
	a = m.M
	b = m.StepsLeft
	ko = m.G1
	if ko == 1 {
		e = aD
		f = s
		g = z
		h = l
		i = c
		j = o
		k = 15
		goto a
	}
	ck = kn
	goto d3
d4:
	*(*int32)(unsafe.Add(a, _consts[15])) = ck
	goto d5
aL:
	d2 = 0
	m.StepsLeft = b - 1
	kr = Fn10834(m, z, bl, d2, d2)
	a = m.M
	b = m.StepsLeft
	ks = m.G1
	if ks == 1 {
		e = bl
		f = s
		g = z
		h = l
		i = c
		j = o
		k = 16
		goto a
	}
	aa = kr
	goto aM
aN:
	aE = z
	goto aO
aQ:
	m.StepsLeft = b - 1
	kw = Fn7407(m, aa)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		e = aa
		f = s
		g = aE
		h = l
		i = c
		j = o
		k = 17
		goto a
	}
	d4 = kw
	goto aR
aS:
	kz = *(*int32)(unsafe.Add(a, _consts[16]))
	aF = kz
	F = s - cl
	goto aT
aU:
	d5 = kA
	goto aV
aW:
	kB = m.G1
	if base.B2i32(kB == 0)|base.B2i32(d == 18) != 0 {
		goto d6
	}
	cm = aF
d7:
	kE = m.G1
	if kE == 0 {
		goto d8
	}
d9:
	aG = cm
	goto aX
d6:
	m.StepsLeft = b - 1
	kC = Fn9946(m, 25332263, 4)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		e = aF
		f = F
		g = aE
		h = l
		i = c
		j = o
		k = 18
		goto a
	}
	cm = kC
	goto d7
d8:
	*(*int32)(unsafe.Add(a, _consts[16])) = cm
	goto d9
aY:
	bm = aE
	goto aZ
a0:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(d == 19) != 0 {
		goto ea
	}
	ef = bm
eb:
	bp = ef
	goto a1
ea:
	cn = 0
	kI = m.G1
	if kI == 2 {
		goto ec
	}
	aH = F
	d6 = cn
	d7 = cn
ed:
	kQ = m.G1
	if kQ == 2 {
		goto ee
	}
	d8 = cn
ef:
	kX = m.G1
	if kX == 0 {
		goto eg
	}
	bn = d6
	bo = d7
eh:
	kZ = m.G1
	ea = 0
	if base.B2i32(kZ == ea)|base.B2i32(d8 == ea) != 0 {
		goto ei
	}
	I = bn
ej:
	k2 = m.G1
	if k2 == 0 {
		goto ek
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ld = m.G1
	if ld == 1 {
		e = aG
		f = F
		g = bm
		h = l
		i = c
		j = o
		k = 19
		goto a
	}
	ef = ee
	goto eb
ec:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(co)))
	kO = *(*int32)(unsafe.Add(a, uint32(co)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(co)+8))
	aH = kN
	d6 = kO
	d7 = kP
	goto ed
el:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aH
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = bo
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 12
	ee = 0
	goto o
ee:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	d8 = kW
	goto ef
eg:
	d9 = aH >> 31
	kY = *(*int32)(unsafe.Add(a, _consts[17]))
	bn = kY
	bo = d9 ^ aH - d9
	goto eh
ei:
	cp = 1
	m.StepsLeft = b - 1
	k0 = Fn4174(m, bn, cp, cp)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == cp {
		goto el
	}
	I = k0
	goto ej
ek:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if cq&16384 != 0 {
		goto em
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bo
	ec = cq
	ed = 1
en:
	*(*int32)(unsafe.Add(a, uint32(I+12))) = ed
	if aH < 0 {
		goto eo
	}
ep:
	ee = I
	goto o
em:
	eb = cq&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(I))) = eb
	ec = eb
	ed = bo
	goto en
eo:
	*(*int32)(unsafe.Add(a, uint32(I))) = ec & -8193
	goto ep
a2:
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	goto a3
a4:
	eh = 1
	m.StepsLeft = b - 1
	lg = Fn10834(m, c, aG, eh, B)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == eh {
		e = aG
		f = F
		g = bp
		h = l
		i = c
		j = o
		k = 20
		goto a
	}
	ei = lg
	goto a5
a7:
	lj = *(*int32)(unsafe.Add(a, _consts[18]))
	aI = lj
	goto a8
a9:
	ek = lk
	goto ba
bb:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(d == 21) != 0 {
		goto eq
	}
	cs = aI
er:
	lo = m.G1
	if lo == 0 {
		goto es
	}
et:
	br = cs
	goto bc
eq:
	m.StepsLeft = b - 1
	lm = Fn9946(m, 25254421, 4)
	a = m.M
	b = m.StepsLeft
	ln = m.G1
	if ln == 1 {
		e = aI
		f = G
		g = bq
		h = l
		i = c
		j = o
		k = 21
		goto a
	}
	cs = lm
	goto er
es:
	*(*int32)(unsafe.Add(a, _consts[18])) = cs
	goto et
bd:
	el = 0
	m.StepsLeft = b - 1
	lq = Fn10834(m, c, br, el, el)
	a = m.M
	b = m.StepsLeft
	lr = m.G1
	if lr == 1 {
		e = br
		f = G
		g = bq
		h = l
		i = c
		j = o
		k = 22
		goto a
	}
	ab = lq
	goto be
bf:
	aJ = bq
	goto bg
bi:
	m.StepsLeft = b - 1
	lv = Fn7407(m, ab)
	a = m.M
	b = m.StepsLeft
	lw = m.G1
	if lw == 1 {
		e = ab
		f = G
		g = aJ
		h = l
		i = c
		j = o
		k = 23
		goto a
	}
	en = lv
	goto bj
bk:
	eo = base.B2i32(G < bs)
	if G < bs {
		cE = eo
		bA = G
		v = aJ
		w = l
		x = o
		goto y
	}
	ep = eo
	goto bl
bm:
	lz = m.G0
	eq = 16
	ct = lz - eq
	m.G0 = ct
	m.StepsLeft = b - 1
	er = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = er
	lA = *(*int32)(unsafe.Add(a, uint32(er+8)))
	m.StepsLeft = b - 1
	lB = Fn10781(m, lA)
	a = m.M
	b = m.StepsLeft
	m.G0 = ct + eq
	m.G0 = B + 16
	if lB != 0 {
		goto eu
	}
	es = l
ev:
	m.StepsLeft = b
	return es
eu:
	es = 2
	goto ev
bo:
	ez = 2
	lD = m.G1
	if lD == ez {
		goto ew
	}
	bt = ac
	cv = 1
	cw = ez
ex:
	lL = m.G1
	if lL == 2 {
		goto ey
	}
	cx = 0
ez:
	lS = m.G1
	eA = 0
	if base.B2i32(lS == eA)|base.B2i32(cx == eA) != 0 {
		goto eA
	}
	cy = bt
eB:
	lV = m.G1
	if base.B2i32(lV == 0)|base.B2i32(cx == 1) != 0 {
		goto eC
	}
eD:
	lX = m.G1
	if lX == 0 {
		goto eE
	}
eF:
	ma = m.G1
	if ma == 1 {
		e = et
		f = eu
		g = ev
		h = ew
		i = ex
		j = ey
		k = 24
		goto a
	}
	goto bp
ew:
	lE = m.G2
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lE))) = lG - 12
	lH = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(lH)))
	lI = *(*int32)(unsafe.Add(a, uint32(cu)))
	lJ = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	bt = lI
	cv = lJ
	cw = lK
	goto ex
p:
	lY = m.G2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = eD
	l3 = m.G2
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = l5 + 4
	l6 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(cz)+8)) = cw
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 + 12
	goto eF
ey:
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO - 4
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	cx = lR
	goto ez
eA:
	m.StepsLeft = b - 1
	lT = Fn10800(m, bt, cv, cw)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		eC = bt
		eD = 0
		goto p
	}
	cy = lT
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn5210(m, cy)
	a = m.M
	b = m.StepsLeft
	eB = 1
	lW = m.G1
	if lW == eB {
		eC = cy
		eD = eB
		goto p
	}
	goto eD
eE:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1895(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, c0, c1, c2, c3, c4, w, c5, c6, c7, c8, c9, da, db, dc, J int32
	var bA, aW, aX, bB, bC, Q, ad, dd, de, df, dg, dh, di, dj, f, dk int32
	var dl, bD, bE, u, aY, q, dm, dn, bF, bG, do, x, R, c, ae, dp int32
	var bH, bI, dq, dr, ds, dt, du, dv, dw, y, dx, dy, dz, dA, dB, dC int32
	var dD, bJ, dE, bK, dF, dG, dH, bL, dI, dJ, bM, bN, dK, dL, dM, dN int32
	var dO, dP, bO, dQ, dR, dS, dT, dU, bP, dV, d, dW, af, dX, S, ag int32
	var dY, aZ, dZ, d0, bQ, d1, bR, d2, T, ah, ai, d3, aj, d4, a0, d5 int32
	var d6, d7, d8, d9, bS, ea, eb, ak, bT, ec, ed, ee, ef, eg, eh, ei int32
	var bU, ej, bV, C, bW, ek, el, em, bX, en, eo, a1, ep, bY, eq, er int32
	var es, et, eu, ev, ew, bZ, ex, ey, ez, b0, eA, b1, a2, a3, eB, s int32
	var e, b2, p, eC, eD, eE, al, t, eF, am, eG, a4, eH, eI, eJ, eK int32
	var eL, b3, eM, eN, an, b4, eO, eP, eQ, eR, eS, eT, eU, b5, eV, b6 int32
	var D, b7, eW, eX, eY, b8, eZ, e0, a5, e1, b9, e2, e3, e4, e5, e6 int32
	var e7, e8, ca, e9, fa, fb, cb, fc, cc, cd, fd, ao, fe, ce, ff, fg int32
	var a6, fh, cf, fi, cg, U, K, fj, ch, fk, fl, fm, fn, ap, fo, fp int32
	var a7, fq, fr, fs, ci, aq, E, ft, ar, fu, cj, ck, fv, fw, cl, as int32
	var a8, at, fx, fy, fz, cm, a9, au, av, fA, fB, cn, aw, ax, ay, fC int32
	var fD, fE, co, ba, bb, fF, V, fG, bc, cp, az, W, bd, aA, fH, cq int32
	var cr, fI, fJ, cs, aB, be, fK, fL, ct, cu, fM, cv, fN, cw, aC, aD int32
	var z, r, fO, fP, fQ, aE, L, fR, X, fS, cx, fT, fU, fV, bf, fW int32
	var bg, fX, aF, fY, bh, fZ, f0, f1, f2, f3, cy, f4, f5, aG, cz, f6 int32
	var f7, f8, f9, ga, gb, gc, cA, gd, cB, F, cC, ge, gf, gg, cD, gh int32
	var gi, bi, gj, cE, gk, gl, gm, gn, gp, gq, gr, cF, gs, gt, gu, cG int32
	var gv, cH, gw, aH, cI, gx, gy, cJ, gz, aI, Y, A, gA, gB, gC, gD int32
	var G, gE, cK, gF, gG, gH, bj, gI, bk, gJ, aJ, gK, gL, gM, gN, gO int32
	var bl, gP, gQ, gR, aK, bm, cL, gS, gT, gU, gV, gW, gX, gY, cM, gZ int32
	var g0, bn, g1, cN, cO, g2, g3, cP, g4, g5, g6, g7, g8, g9, ha, bo int32
	var hb, hc, hd, cQ, he, bp, hf, aL, Z, aa, hg, hh, hi, hj, hk, ab int32
	var hl, cR, hm, H, hn, cS, ho, hp, hq, cT, aM, bq, aN, hr, hs, ht int32
	var N, I, O, P, hu, cU, br, bs, bt, hv, hw, aO, hx, hy, hz, aP int32
	var aQ, aR, aS, ac, aT, aU, hA, cV, hB, hC, hD, hE, hF, bu, hG, hH int32
	var hI, aV, bv, bw, hJ, hK, hL, hM, hN, hO, hP, bx, hQ, cW, hR, hS int32
	var by, hT, cX, hU, hV, cY, cZ, hW, hX, hY, hZ, h0, h1, bz, h2, h3 int32
	var h4, h5, h6, g, h, i, j, k, l, n, o, h7, h8, h9, ia, ib int32
	var ic, B, id, ie, ig int32
	v = 0
	c0 = m.G1
	if c0 == 2 {
		goto p
	}
	J = l0
	bA = v
	aW = v
	aX = v
	bB = v
	bC = v
	Q = v
	ad = v
q:
	dd = m.G1
	if dd == 2 {
		goto r
	}
	f = v
s:
	dk = m.G1
	if dk == 0 {
		goto t
	}
	u = bA
	aY = bB
	q = bC
u:
	dm = m.G1
	if dm == 0 {
		goto v
	}
	x = J
	R = aW
	c = aX
	ae = aY
w:
	dp = m.G1
	bH = 0
	if base.B2i32(dp == bH)|base.B2i32(f == bH) != 0 {
		goto x
	}
	d = ad
y:
	dW = m.G1
	if dW != 0 {
		goto z
	}
	af = base.B2i32(d == 2)
A:
	dX = m.G1
	if dX == 0 {
		goto B
	}
	S = af
	ag = Q
C:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	bQ = ag
E:
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
	T = u
	ah = R
	ai = bQ
G:
	d3 = m.G1
	if d3 == 0 {
		goto H
	}
	aj = ai
I:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	b1 = ah
K:
	a2 = b1
	a3 = aj
L:
	eB = m.G1
	if eB|T == 0 {
		aP = x
		aQ = T
		aR = a2
		aS = c
		ac = S
		aT = a3
		aU = d
		goto c
	}
	s = T
	e = a2
	b2 = S
	p = a3
M:
	eC = m.G1
	if eC == 0 {
		goto N
	}
	al = x
	t = b2
O:
	eF = m.G1
	if eF == 0 {
		goto P
	}
	am = al
Q:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 3) != 0 {
		goto R
	}
	cc = am
S:
	cd = cc
T:
	fd = m.G1
	if fd != 0 {
		goto U
	}
	ao = base.B2i32(e == 2)
V:
	fe = m.G1
	if fe == 0 {
		goto W
	}
	a6 = ao
X:
	fh = m.G1
	if fh == 0 {
		goto Y
	}
	U = a6
	K = s
Z:
	fj = m.G1
	if U != 0 {
		goto aa
	}
	ch = 1
ab:
	if ch != 0 {
		goto ac
	}
ad:
	fn = m.G1
	if fn != 0 {
		goto ae
	}
	ap = 16384 - K
af:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 5) != 0 {
		goto ag
	}
ah:
	a7 = ap
ai:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
ak:
	fs = m.G1
	if fs == 0 {
		goto al
	}
	aq = a7
	E = K
am:
	ft = m.G1
	if ft == 0 {
		goto an
	}
	as = aq
	a8 = E
	at = t
ao:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 7) != 0 {
		goto ap
	}
	cm = as
aq:
	a9 = cm
	au = a8
	av = at
e:
	fA = m.G1
	if fA == 0 {
		goto ar
	}
	aw = a9
	ax = au
	ay = av
as:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	fE = m.G1
	if fE == 0 {
		aC = aw
		aD = ax
		z = e
		r = ay
		goto d
	}
	co = aw
	ba = ax
	bb = ay
av:
	fF = m.G1
	if fF == 0 {
		goto aw
	}
	az = co
	W = ba
	bd = e
	aA = bb
ax:
	fH = m.G1
	if fH == 0 {
		goto ay
	}
	aB = bd
	be = aA
az:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(f == 9) != 0 {
		goto aA
	}
aB:
	ct = aB
	cu = be
aC:
	fM = m.G1
	if fM == 0 {
		goto aD
	}
	cw = az
aE:
	aC = cw
	aD = W
	z = ct
	r = cu
d:
	fO = m.G1
	if fO == 0 {
		goto aF
	}
	aE = aC
	L = aD
aG:
	fR = m.G1
	if fR == 0 {
		goto aH
	}
	X = aE
aI:
	fS = m.G1
	if X != 0 {
		goto aJ
	}
	cx = 1
aK:
	if cx != 0 {
		goto aL
	}
	bg = L
aM:
	fX = m.G1
	if fX != 0 {
		goto aN
	}
	aF = q + 12
aO:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(f == 11) != 0 {
		goto aP
	}
	cH = aF
aQ:
	gw = m.G1
	if gw == 0 {
		goto aR
	}
	aI = cH
	Y = bg
	A = z
aS:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(f == 12) != 0 {
		goto aT
	}
aU:
	gC = m.G1
	if gC == 0 {
		goto aV
	}
	G = aI
aW:
	gE = m.G1
	if G != 0 {
		goto aX
	}
	cK = 1
aY:
	if cK != 0 {
		goto aZ
	}
	bk = Y
a0:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 14) != 0 {
		goto a1
	}
	bp = bk
a2:
	hf = m.G1
	if hf == 0 {
		N = G
		I = bp
		O = A
		P = r
		goto b
	}
	aL = G
	Z = bp
	aa = A
a3:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 15) != 0 {
		goto a4
	}
a5:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(f == 16) != 0 {
		goto a6
	}
	ab = Z
a7:
	hl = m.G1
	if hl == 0 {
		goto a8
	}
	aM = aL
	bq = aa
	aN = r
a9:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(f == 17) != 0 {
		goto ba
	}
bb:
	ht = m.G1
	if ht == 0 {
		goto bc
	}
bd:
	N = aM
	I = ab
	O = bq
	P = aN
b:
	hu = m.G1
	if hu == 0 {
		goto be
	}
	cU = N
	br = I
	bs = O
	bt = P
bf:
	hv = m.G1
	if hv == 0 {
		goto bg
	}
	aO = cU
bh:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 18) != 0 {
		goto bi
	}
bj:
	hz = m.G1
	if hz == 0 {
		goto bk
	}
	aP = aO
	aQ = br
	aR = bs
	aS = c
	ac = bt
	aT = p
	aU = d
c:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 19) != 0 {
		goto bl
	}
bm:
	h6 = m.G1
	if h6 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 32
	c4 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(w)))
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	da = *(*int32)(unsafe.Add(a, uint32(w)+24))
	db = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	J = c5
	bA = dc
	aW = c6
	aX = c7
	bB = c8
	bC = c9
	Q = da
	ad = db
	goto q
a:
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = o
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib + 4
	ic = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = n
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 32
	m.StepsLeft = b
	return 0
r:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	f = dj
	goto s
t:
	dl = m.G0
	bD = dl - 16
	m.G0 = bD
	bE = *(*int32)(unsafe.Add(a, uint32(J)+4))
	u = bE
	aY = base.B2i32(0 < bE)
	q = bD
	goto u
v:
	if aY != 0 {
		dn = *(*int32)(unsafe.Add(a, uint32(J)))
		bF = *(*int32)(unsafe.Add(a, uint32(J)+8))
		bG = 2
		do = *(*int32)(unsafe.Add(a, uint32(bF+u<<(uint(bG)%32)-4)))
		x = bF
		R = bG
		c = dn
		ae = do
		goto w
	}
	aP = J
	aQ = u
	aR = aW
	aS = aX
	ac = u
	aT = Q
	aU = ad
	goto c
x:
	bI = 0
	dq = m.G1
	if dq == 2 {
		goto bo
	}
	y = ae
bp:
	dx = m.G1
	if dx == 2 {
		goto bq
	}
	bJ = bI
br:
	dE = m.G1
	if dE != 0 {
		goto bs
	}
	bK = base.B2i32(y == 0)
bt:
	dF = m.G1
	if dF == 0 {
		goto bu
	}
bv:
	dH = m.G1
	bL = 0
	if base.B2i32(dH == bL)|base.B2i32(bJ == bL) != 0 {
		goto bw
	}
	bM = y
bx:
	bN = bM
by:
	dK = m.G1
	if dK == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		g = x
		h = u
		i = R
		j = c
		k = ae
		l = Q
		n = ad
		o = 0
		goto a
	}
	d = bP
	goto y
bo:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	y = dw
	goto bp
bA:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bO
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = y
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bO
	bP = 0
	goto f
bq:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bJ = dD
	goto br
bs:
	bK = bI
	goto bt
bu:
	if bK != 0 {
		goto g
	}
	if y&3 != 0 {
		goto g
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if dG&31 == 8 {
		bN = y
		goto by
	}
g:
	goto bv
bw:
	m.StepsLeft = b - 1
	dI = Fn7625(m, y, 8, 25247368, 3409)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto bA
	}
	bM = dI
	goto bx
bz:
	bP = bN
	goto f
z:
	af = ae
	goto A
B:
	if af != 0 {
		s = u
		e = R
		b2 = af
		p = Q
		goto M
	}
	S = 0
	ag = q + 12
	goto C
D:
	aZ = 1
	m.StepsLeft = b - 1
	dZ = Fn4452(m, d, 28480036, 0, aZ, ag)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == aZ {
		g = x
		h = u
		i = R
		j = c
		k = S
		l = ag
		n = d
		o = aZ
		goto a
	}
	bQ = dZ
	goto E
F:
	bR = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	T = u - 1
	ah = bR
	ai = base.B2i32(d2&-9 == bR)
	goto G
H:
	if ai != 0 {
		a2 = ah
		a3 = ai
		goto L
	}
	aj = q + 12
	goto I
J:
	a0 = 0
	d5 = m.G1
	if d5 == 2 {
		goto bB
	}
	ak = aj
	bT = a0
bC:
	ec = m.G1
	if ec == 2 {
		goto bD
	}
	bU = a0
bE:
	ej = m.G1
	if ej == 0 {
		goto bF
	}
	C = bT
	bW = a0
bG:
	ek = m.G1
	if ek == 0 {
		goto bH
	}
bI:
	em = m.G1
	bX = 0
	if base.B2i32(em == bX)|base.B2i32(bU == bX) != 0 {
		goto bJ
	}
	a1 = C
bK:
	ep = m.G1
	if ep == 0 {
		goto bL
	}
bM:
	bY = a1
bN:
	eq = m.G1
	if eq == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eA = m.G1
	if eA == 1 {
		g = x
		h = T
		i = ah
		j = c
		k = S
		l = aj
		n = d
		o = 2
		goto a
	}
	b1 = b0
	goto K
bB:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bS)))
	eb = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ak = ea
	bT = eb
	goto bC
bP:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = C
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	b0 = 0
	goto h
bD:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bU = ei
	goto bE
bF:
	bV = *(*int32)(unsafe.Add(a, uint32(ak)))
	C = bV
	bW = base.B2i32(bV == 0)
	goto bG
bH:
	if bW != 0 {
		goto i
	}
	if C&3 != 0 {
		goto i
	}
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if el&31 == 5 {
		bY = C
		goto bN
	}
i:
	goto bI
bJ:
	m.StepsLeft = b - 1
	en = Fn7622(m, C, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bP
	}
	a1 = en
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(ak))) = a1
	goto bM
bO:
	b0 = bY
	goto h
N:
	eD = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = eD
	if s != 1 {
		aP = x
		aQ = s
		aR = e
		aS = c
		ac = s
		aT = p
		aU = d
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	al = base.B2i32(eE == 2)
	t = s
	goto O
P:
	if al != 0 {
		cd = al
		goto T
	}
	am = q + 12
	goto Q
R:
	a4 = 0
	eH = m.G1
	if eH == 2 {
		goto bQ
	}
	an = am
	b4 = a4
bR:
	eO = m.G1
	if eO == 2 {
		goto bS
	}
	b5 = a4
bT:
	eV = m.G1
	if eV == 0 {
		goto bU
	}
	D = b4
	b7 = a4
bV:
	eW = m.G1
	if eW == 0 {
		goto bW
	}
bX:
	eY = m.G1
	b8 = 0
	if base.B2i32(eY == b8)|base.B2i32(b5 == b8) != 0 {
		goto bY
	}
	a5 = D
bZ:
	e1 = m.G1
	if e1 == 0 {
		goto b0
	}
b1:
	b9 = a5
b2:
	e2 = m.G1
	if e2 == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fc = m.G1
	if fc == 1 {
		g = am
		h = s
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 3
		goto a
	}
	cc = cb
	goto S
bQ:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(b3)))
	eN = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	an = eM
	b4 = eN
	goto bR
b4:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = an
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = D
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 8
	cb = 0
	goto j
bS:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b5 = eU
	goto bT
bU:
	b6 = *(*int32)(unsafe.Add(a, uint32(an)))
	D = b6
	b7 = base.B2i32(b6 == 0)
	goto bV
bW:
	if b7 != 0 {
		goto k
	}
	if D&3 != 0 {
		goto k
	}
	eX = *(*int32)(unsafe.Add(a, uint32(D)))
	if eX&31 == 5 {
		b9 = D
		goto b2
	}
k:
	goto bX
bY:
	m.StepsLeft = b - 1
	eZ = Fn7622(m, D, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto b4
	}
	a5 = eZ
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(an))) = a5
	goto b1
b3:
	cb = b9
	goto j
U:
	ao = cd
	goto V
W:
	if ao != 0 {
		co = ao
		ba = s
		bb = t
		goto av
	}
	ce = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ff = base.B2i32(e == ce)
	if e == ce {
		cU = ff
		br = s
		bs = e
		bt = t
		goto bf
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = base.B2i32(fg&32 == 0)
	goto X
Y:
	if a6 == 0 {
		goto b5
	}
b6:
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	U = base.B2i32(cg < 16384)
	K = cg
	goto Z
b5:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = base.B2i32(e == cf)
	if e == cf {
		aw = fi
		ax = s
		ay = t
		goto as
	}
	goto b6
aa:
	ch = fj
	goto ab
ac:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(f == 4) != 0 {
		goto b7
	}
b8:
	fm = m.G1
	if fm == 0 {
		a7 = U
		goto ai
	}
	goto ad
b7:
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = U
		h = K
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 4
		goto a
	}
	goto b8
ae:
	ap = U
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9572(m, e, ap)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		g = ap
		h = K
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 5
		goto a
	}
	goto ah
aj:
	m.StepsLeft = b - 1
	Fn9514(m, e, 0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		g = a7
		h = K
		i = e
		j = c
		k = t
		l = p
		n = d
		o = 6
		goto a
	}
	goto ak
al:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = base.B2i32(ci == 2)
	E = ci
	goto am
an:
	if aq != 0 {
		a9 = aq
		au = E
		av = t
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fu = base.B2i32(ar <= 0)
	if ar <= 0 {
		a9 = fu
		au = E
		av = ar
		goto e
	}
	cj = E + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	fv = base.B2i32(ck&32 == 0)
	if ck&32 == 0 {
		goto b9
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = fw
ca:
	as = cl
	a8 = fv
	at = ar
	goto ao
b9:
	cl = cj
	goto ca
ap:
	m.StepsLeft = b - 1
	fy = Fn9518(m, e, as, at)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = as
		h = a8
		i = e
		j = c
		k = at
		l = p
		n = d
		o = 7
		goto a
	}
	cm = fy
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	fB = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = fB | 32
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	aC = cn
	aD = au
	z = e
	r = av
	goto d
at:
	m.StepsLeft = b - 1
	Fn9517(m, e)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		g = aw
		h = ax
		i = e
		j = c
		k = ay
		l = p
		n = d
		o = 8
		goto a
	}
	goto au
aw:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	fG = base.B2i32(V&32 == 0)
	if V&32 == 0 {
		aC = fG
		aD = ba
		z = V
		r = bb
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(c))) = V & -33
	cp = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	az = cp
	W = bc
	bd = V
	aA = base.B2i32(cp <= 0)
	goto ax
ay:
	if aA != 0 {
		ct = bd
		cu = aA
		goto aC
	}
	cq = W + 16
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	fI = base.B2i32(cr&32 == 0)
	if cr&32 == 0 {
		goto cb
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = fJ
cc:
	aB = cs
	be = fI
	goto az
cb:
	cs = cq
	goto cc
aA:
	m.StepsLeft = b - 1
	Fn1896(m, c, aB, az)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		g = az
		h = W
		i = aB
		j = c
		k = be
		l = p
		n = d
		o = 9
		goto a
	}
	goto aB
aD:
	cv = q + 8
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = cv
	fN = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = fN
	goto aE
aF:
	fP = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aE = base.B2i32(fQ&4 == 0)
	L = fP
	goto aG
aH:
	if aE != 0 {
		aL = aE
		Z = L
		aa = z
		goto a3
	}
	X = base.B2i32(L != 2)
	goto aI
aJ:
	cx = fS
	goto aK
aL:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 10) != 0 {
		goto cd
	}
	bf = L
ce:
	fW = m.G1
	if fW == 0 {
		N = X
		I = bf
		O = z
		P = r
		goto b
	}
	bg = bf
	goto aM
cd:
	m.StepsLeft = b - 1
	fU = Fn1886(m, c)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		g = X
		h = L
		i = z
		j = c
		k = r
		l = p
		n = d
		o = 10
		goto a
	}
	bf = fU
	goto ce
aN:
	aF = X
	goto aO
aP:
	bh = 0
	fZ = m.G1
	if fZ == 2 {
		goto cf
	}
	aG = aF
	cz = bh
cg:
	f6 = m.G1
	if f6 == 2 {
		goto ch
	}
	cA = bh
ci:
	gd = m.G1
	if gd == 0 {
		goto cj
	}
	F = cz
	cC = bh
ck:
	ge = m.G1
	if ge == 0 {
		goto cl
	}
cm:
	gg = m.G1
	cD = 0
	if base.B2i32(gg == cD)|base.B2i32(cA == cD) != 0 {
		goto cn
	}
	bi = F
co:
	gj = m.G1
	if gj == 0 {
		goto cp
	}
cq:
	cE = bi
cr:
	gk = m.G1
	if gk == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gv = m.G1
	if gv == 1 {
		g = aF
		h = bg
		i = z
		j = c
		k = r
		l = p
		n = d
		o = 11
		goto a
	}
	cH = cG
	goto aQ
cf:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	aG = f4
	cz = f5
	goto cg
ct:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = 0
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aG
	*(*int32)(unsafe.Add(a, uint32(cF)+4)) = F
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 8
	cG = 0
	goto l
ch:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cA = gc
	goto ci
cj:
	cB = *(*int32)(unsafe.Add(a, uint32(aG)))
	F = cB
	cC = base.B2i32(cB == 0)
	goto ck
cl:
	if cC != 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	gf = *(*int32)(unsafe.Add(a, uint32(F)))
	if gf&31 == 5 {
		cE = F
		goto cr
	}
m:
	goto cm
cn:
	m.StepsLeft = b - 1
	gh = Fn7622(m, F, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		goto ct
	}
	bi = gh
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bi
	goto cq
cs:
	cG = cE
	goto l
aR:
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cI = aH + 16
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if gx&32 != 0 {
		goto cu
	}
	cJ = cI
cv:
	gz = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = gz
	Y = aH
	A = cJ
	goto aS
cu:
	gy = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = gy
	goto cv
aT:
	m.StepsLeft = b - 1
	Fn1896(m, c, A, aI)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		g = aI
		h = Y
		i = A
		j = c
		k = r
		l = p
		n = d
		o = 12
		goto a
	}
	goto aU
aV:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	G = base.B2i32(gD&32 == 0)
	goto aW
aX:
	cK = gE
	goto aY
aZ:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(f == 13) != 0 {
		goto cw
	}
	bj = Y
cx:
	gI = m.G1
	if gI == 0 {
		N = G
		I = bj
		O = A
		P = r
		goto b
	}
	bk = bj
	goto a0
cw:
	m.StepsLeft = b - 1
	gG = Fn1886(m, c)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		g = G
		h = Y
		i = A
		j = c
		k = r
		l = p
		n = d
		o = 13
		goto a
	}
	bj = gG
	goto cx
a1:
	aJ = 0
	gK = m.G1
	if gK == 2 {
		goto cy
	}
	aK = aJ
	bm = aJ
	cL = aJ
cz:
	gS = m.G1
	if gS == 2 {
		goto cA
	}
	cM = aJ
cB:
	gZ = m.G1
	if gZ == 0 {
		goto cC
	}
	bn = cL
cD:
	g1 = m.G1
	cN = 0
	if base.B2i32(g1 == cN)|base.B2i32(cM == cN) != 0 {
		goto cE
	}
	cP = aK
cF:
	g4 = m.G1
	if g4 == 0 {
		goto cG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	he = m.G1
	if he == 1 {
		g = G
		h = bk
		i = A
		j = c
		k = r
		l = p
		n = d
		o = 14
		goto a
	}
	bp = cQ
	goto a2
cy:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 12
	gO = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(bl)))
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	aK = gP
	bm = gQ
	cL = gR
	goto cz
cH:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = cO
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aK
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = bn
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 12
	cQ = 0
	goto n
cA:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	cM = gY
	goto cB
cC:
	g0 = *(*int32)(unsafe.Add(a, _consts[11]))
	bn = g0
	goto cD
cE:
	cO = 0
	m.StepsLeft = b - 1
	g2 = Fn9504(m, bn, aK, bm, cO)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto cH
	}
	cP = g2
	goto cF
cG:
	cQ = cP
	goto n
a4:
	m.StepsLeft = b - 1
	Fn1897(m, c, Z)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		g = aL
		h = Z
		i = aa
		j = c
		k = r
		l = p
		n = d
		o = 15
		goto a
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	hj = Fn1886(m, c)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		g = aL
		h = Z
		i = aa
		j = c
		k = r
		l = p
		n = d
		o = 16
		goto a
	}
	ab = hj
	goto a7
a8:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	hm = base.B2i32(cR&4 == 0)
	if cR&4 == 0 {
		N = hm
		I = ab
		O = aa
		P = r
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hn = base.B2i32(H == 2)
	if H == 2 {
		N = hn
		I = ab
		O = H
		P = r
		goto b
	}
	cS = H + 16
	ho = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if hp&32 != 0 {
		goto cI
	}
	cT = cS
cJ:
	aM = cT
	bq = H
	aN = ho
	goto a9
cI:
	hq = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = hq
	goto cJ
ba:
	m.StepsLeft = b - 1
	Fn1896(m, c, aM, aN)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		g = aM
		h = ab
		i = bq
		j = c
		k = aN
		l = p
		n = d
		o = 17
		goto a
	}
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 2
	goto bd
be:
	m.G0 = q + 16
	m.StepsLeft = b
	return I
bg:
	hw = *(*int32)(unsafe.Add(a, _consts[19]))
	aO = hw
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5036(m, aO, 25249273, 0)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		g = aO
		h = br
		i = bs
		j = c
		k = bt
		l = p
		n = d
		o = 18
		goto a
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	cV = 1
	hB = m.G1
	if hB == 2 {
		goto cK
	}
	aV = ac
	bv = cV
	bw = cV
cL:
	hJ = m.G1
	if hJ == 2 {
		goto cM
	}
	bx = 0
cN:
	hQ = m.G1
	cW = 0
	if base.B2i32(hQ == cW)|base.B2i32(bx == cW) != 0 {
		goto cO
	}
	by = aV
cP:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(bx == 1) != 0 {
		goto cQ
	}
cR:
	hV = m.G1
	if hV == 0 {
		goto cS
	}
cT:
	h5 = m.G1
	if h5 == 1 {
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
	goto bm
cK:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 12
	hF = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(hF)))
	hG = *(*int32)(unsafe.Add(a, uint32(bu)))
	hH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aV = hG
	bv = hH
	bw = hI
	goto cL
o:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = cZ
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cY
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bw
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 12
	goto cT
cM:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	bx = hP
	goto cN
cO:
	m.StepsLeft = b - 1
	hR = Fn10800(m, aV, bv, bw)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		cY = aV
		cZ = 0
		goto o
	}
	by = hR
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn5210(m, by)
	a = m.M
	b = m.StepsLeft
	cX = 1
	hU = m.G1
	if hU == cX {
		cY = by
		cZ = cX
		goto o
	}
	goto cR
cS:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, dm, dn, do, dp, dq, p, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, d, S, ap, bz, b9, ca, aM, aN, aO, aP, aQ, aR, dD int32
	var dE, dF, dG, dH, dI, dJ, f, dK, dL, cb, aq, c, dM, aS, cc, cd int32
	var ce, cf, cg, ch, ci, g, bA, aT, cj, ck, e, bB, l, bC, bD, dN int32
	var cl, bE, aU, dO, cm, q, ar, H, as, cn, co, cp, dP, cq, cr, j int32
	var n, k, dQ, cs, ct, bF, dR, dS, aV, F, dT, aW, dU, cu, cv, dV int32
	var cw, dW, aX, dX, dY, cx, dZ, aY, d0, d1, d2, d3, aZ, I, d4, d5 int32
	var d6, o, d7, d8, cy, d9, cz, ea, cA, bG, bH, bI, eb, a0, cB, cC int32
	var cD, cE, bJ, bK, bL, bM, bN, ec, cF, at, T, bO, a1, a2, a3, au int32
	var ed, av, bP, cG, cH, bQ, cI, ee, bR, bS, bT, cJ, cK, cL, bU, bV int32
	var bW, bX, bY, bZ, ef, cM, a4, K, a5, a6, a7, a8, a9, ba, eg, cN int32
	var eh, cO, b0, U, L, V, W, X, Y, Z, aa, ei, cP, cQ, bb, ej int32
	var ek, el, aw, ax, N, ay, az, aA, aB, aC, aD, em, en, bc, eo, ep int32
	var bd, eq, er, es, b1, et, eu, ev, ew, ex, cR, cS, cT, b2, ey, ez int32
	var be, eA, eB, aE, ab, ac, O, ad, P, ae, af, ag, ah, eC, bf, eD int32
	var eE, eF, h, Q, cU, cV, J, ai, aj, ak, al, am, eG, cW, bg, i int32
	var eH, bh, eI, eJ, eK, cX, eL, cY, cZ, c0, bi, eM, eN, eO, aF, eP int32
	var eQ, bj, eR, eS, bk, eT, eU, eV, b3, eW, eX, eY, eZ, e0, c1, c2 int32
	var c3, b4, e1, e2, bl, e3, e4, aG, an, ao, e5, bm, e6, e7, e8, e9 int32
	var c4, c5, c6, b5, c7, b6, c8, bn, c9, da, db, b7, dc, fa, dd, aH int32
	var bo, aI, aJ, bp, R, bq, aK, br, bs, bt, aL, bu, fb, fc, de, fd int32
	var df, b8, dg, dh, di, fe, bv, bw, bx, by, ff, fg, dj, dk, dl, fh int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, fi, fj, fk int32
	var fl, fm, fn, E, fo, fp, fq int32
	_, _, _, _ = eu, ew, eX, eZ
	G = 0
	dm = m.G1
	if dm == 2 {
		goto k
	}
	d = l0
	S = l1
	ap = l2
	bz = G
	b9 = G
	ca = G
	aM = G
	aN = G
	aO = G
	aP = G
	aQ = G
	aR = G
l:
	dD = m.G1
	if dD == 2 {
		goto m
	}
	f = G
n:
	dK = m.G1
	if dK == 0 {
		goto o
	}
	aq = b9
	c = ca
p:
	dM = m.G1
	if dM == 0 {
		goto q
	}
	cf = bz
	cg = aq
	ch = aM
	ci = aO
	g = aQ
r:
	bA = S
	aT = ap
	cj = cf
	ck = cg
	e = ch
	bB = aN
	l = ci
	bC = aP
	bD = aR
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto t
	}
	bE = cj
	aU = ck
u:
	dO = m.G1
	if dO == 0 {
		goto v
	}
	cm = aU
w:
	q = bA
	ar = aT
	H = bE
	as = cm
	cn = bB
	co = bC
	cp = bD
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto y
	}
	j = cn
	n = co
	k = cp
z:
	dQ = m.G1
	if dQ == 0 {
		goto A
	}
	aV = ar
	F = as
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	aW = aV
D:
	dU = m.G1
	cu = 0
	if base.B2i32(dU == cu)|base.B2i32(f == cu) != 0 {
		goto E
	}
F:
	cw = aW
G:
	dW = m.G1
	if dW != 0 {
		goto H
	}
	aX = c + 32
I:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
	aY = aX
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	aZ = q
	I = aY
M:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(f == 2) != 0 {
		goto N
	}
O:
	d6 = m.G1
	if d6 == 0 {
		goto P
	}
	bG = aZ
	bH = I
	bI = F
Q:
	eb = m.G1
	if eb == 0 {
		goto R
	}
	cD = j
	cE = n
S:
	bJ = bG
	bK = bH
	bL = bI
	bM = cD
	bN = cE
T:
	ec = m.G1
	if ec == 0 {
		goto U
	}
	at = bJ
	T = bK
	bO = H
	a1 = bL
	a2 = bM
	a3 = bN
	au = k
f:
	ed = m.G1
	if ed == 0 {
		goto V
	}
	bU = bO
	bV = a1
	bW = e
	bX = a2
	bY = l
	bZ = a3
W:
	ef = m.G1
	if ef == 0 {
		aH = d
		bo = at
		aI = T
		aJ = bU
		bp = bV
		R = c
		bq = f
		aK = bW
		br = bX
		bs = bY
		bt = bZ
		aL = g
		bu = au
		goto d
	}
	cM = at
	a4 = T
	K = bU
	a5 = bV
	a6 = bW
	a7 = bX
	a8 = bY
	a9 = bZ
	ba = au
X:
	eg = m.G1
	if eg == 0 {
		goto Y
	}
	b0 = cM
	U = a4
	L = K
	V = a5
	W = a6
	X = a7
	Y = a8
	Z = a9
	aa = ba
g:
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	bb = b0
aa:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	el = m.G1
	if el == 0 {
		aE = d
		ab = bb
		ac = U
		O = L
		ad = V
		P = W
		ae = X
		af = Y
		ag = Z
		ah = aa
		goto b
	}
	aw = bb
	ax = U
	N = L
	ay = V
	az = W
	aA = X
	aB = Y
	aC = Z
	aD = aa
h:
	em = m.G1
	if em == 0 {
		goto ad
	}
	bc = d
ae:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	bd = bc
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 4) != 0 {
		goto ah
	}
	b1 = ay
ai:
	et = m.G1
	if et == 0 {
		goto aj
	}
	cS = bd
ak:
	cT = cS
	b2 = b1
al:
	ey = m.G1
	if ey == 0 {
		goto am
	}
	be = cT
an:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 5) != 0 {
		goto ao
	}
ap:
	aE = be
	ab = aw
	ac = ax
	O = N
	ad = b2
	P = az
	ae = aA
	af = aB
	ag = aC
	ah = aD
b:
	eC = m.G1
	if eC != 0 {
		goto aq
	}
	bf = c + 32
ar:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 6) != 0 {
		goto as
	}
at:
	eF = m.G1
	if eF == 0 {
		df = O
		b8 = c
		dg = P
		dh = g
		goto au
	}
	h = bf
	Q = ab
	cU = ac
	cV = O
	J = ad
	ai = P
	aj = ae
	ak = af
	al = ag
	am = ah
av:
	eG = m.G1
	if eG == 0 {
		goto aw
	}
	bg = cU
	i = cV
ax:
	eH = m.G1
	if eH == 0 {
		goto ay
	}
	bh = bg
az:
	eI = m.G1
	if eI == 0 {
		goto aA
	}
	bi = bh
aB:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 7) != 0 {
		goto aC
	}
aD:
	eO = m.G1
	if eO == 0 {
		aG = h
		an = bi
		ao = J
		goto c
	}
	aF = bi
i:
	eP = m.G1
	if eP == 0 {
		goto aE
	}
	bj = h
aF:
	eR = m.G1
	if eR == 0 {
		goto aG
	}
	bk = bj
aH:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 8) != 0 {
		goto aI
	}
	b3 = J
aJ:
	eW = m.G1
	if eW == 0 {
		goto aK
	}
	c2 = bk
aL:
	c3 = c2
	b4 = b3
aM:
	e1 = m.G1
	if e1 == 0 {
		goto aN
	}
	bl = c3
aO:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(f == 9) != 0 {
		goto aP
	}
aQ:
	aG = bl
	an = aF
	ao = b4
c:
	e5 = m.G1
	if e5 != 0 {
		goto aR
	}
	bm = c + 32
aS:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 10) != 0 {
		goto aT
	}
aU:
	e8 = m.G1
	if e8 == 0 {
		goto aV
	}
	c4 = bm
	c5 = Q
	c6 = an
	b5 = i
	c7 = ao
	b6 = c
	c8 = f
	bn = ai
	c9 = aj
	da = ak
	db = al
	b7 = g
	dc = am
aW:
	fa = m.G1
	dd = 0
	if base.B2i32(fa == dd)&base.B2i32(dd <= bn) != 0 {
		bv = b5
		bw = b6
		bx = bn
		by = b7
		goto e
	}
	aH = c4
	bo = c5
	aI = c6
	aJ = b5
	bp = c7
	R = b6
	bq = c8
	aK = bn
	br = c9
	bs = da
	bt = db
	aL = b7
	bu = dc
d:
	fb = m.G1
	if fb == 0 {
		goto aX
	}
aY:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(bq == 11) != 0 {
		goto aZ
	}
a0:
	df = aJ
	b8 = R
	dg = aK
	dh = aL
au:
	di = 0
	fe = m.G1
	if fe == di {
		dk = b8
		dl = di
		goto a1
	}
	bv = df
	bw = b8
	bx = dg
	by = dh
e:
	ff = m.G1
	if ff != 0 {
		goto a2
	}
	fg = *(*int32)(unsafe.Add(a, uint32(by+bx<<4)+4))
	dj = fg
a3:
	dk = bw
	dl = dj
a1:
	fh = m.G1
	if fh == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 48
	dq = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(p)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+12))
	du = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(p)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(p)+36))
	dA = *(*int32)(unsafe.Add(a, uint32(p)+40))
	dB = *(*int32)(unsafe.Add(a, uint32(p)+44))
	dC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = dr
	S = dC
	ap = ds
	bz = dt
	b9 = du
	ca = dv
	aM = dw
	aN = dx
	aO = dy
	aP = dz
	aQ = dA
	aR = dB
	goto l
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = D
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(E)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(E)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(E)+44)) = C
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 48
	m.StepsLeft = b
	return 0
m:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	f = dJ
	goto n
o:
	dL = m.G0
	cb = dL - 336
	m.G0 = cb
	aq = base.B2i32(ap == 0)
	c = cb
	goto p
q:
	if aq != 0 {
		aH = d
		bo = S
		aI = ap
		aJ = bz
		bp = aq
		R = c
		bq = f
		aK = aM
		br = aN
		bs = aO
		bt = aP
		aL = aQ
		bu = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if aS <= 0 {
		aH = d
		bo = S
		aI = ap
		aJ = aS
		bp = aq
		R = c
		bq = f
		aK = aM
		br = aN
		bs = aO
		bt = aP
		aL = aQ
		bu = aR
		goto d
	}
	cc = aS - 1
	cd = cc << 4
	ce = *(*int32)(unsafe.Add(a, uint32(S)+16))
	cf = aS
	cg = cd
	ch = cc
	ci = cd + ce
	g = ce
	goto r
t:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	bE = cl
	aU = base.B2i32(cl == 0)
	goto u
v:
	if aU != 0 {
		at = bA
		T = aT
		bO = bE
		a1 = aU
		a2 = bB
		a3 = bC
		au = bD
		goto f
	}
	cm = aT
	goto w
y:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	j = cq
	n = cr
	k = base.B2i32(cq != cr)
	goto z
A:
	if k != 0 {
		bG = q
		bH = ar
		bI = as
		goto Q
	}
	if j != 0 {
		bJ = q
		bK = ar
		bL = as
		bM = j
		bN = n
		goto T
	}
	cs = base.B2i32(e != 1)
	if e != 1 {
		c4 = d
		c5 = q
		c6 = ar
		b5 = H
		c7 = cs
		b6 = c
		c8 = f
		bn = e
		c9 = j
		da = l
		db = n
		b7 = g
		dc = k
		goto aW
	}
	ct = c + 32
	bF = 0
	base.MemoryFill(m, ct|4, bF, int32(128))
	base.MemoryFill(m, c+236, bF, int32(100))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = q
	dR = *(*int32)(unsafe.Add(a, uint32(q)+288))
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = dR
	*(*int32)(unsafe.Add(a, uint32(q)+288)) = ct
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(q)+83)))
	aV = base.B2i32(dS == bF)
	F = cs
	goto B
C:
	if aV != 0 {
		cw = aV
		goto G
	}
	aW = c + 32
	goto D
E:
	cv = 0
	m.StepsLeft = b - 1
	Fn2311(m, aW, 25167726, cv)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		r = d
		s = q
		t = aW
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = cv
		goto a
	}
	goto F
H:
	aX = cw
	goto I
J:
	m.StepsLeft = b - 1
	dY = Fn2331(m, aX)
	a = m.M
	b = m.StepsLeft
	cx = 1
	dZ = m.G1
	if dZ == cx {
		r = d
		s = q
		t = aX
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = cx
		goto a
	}
	aY = dY
	goto K
L:
	d1 = base.B2i32(aY == 0)
	if aY == 0 {
		h = d
		Q = q
		cU = d1
		cV = H
		J = F
		ai = e
		aj = j
		ak = l
		al = n
		am = k
		goto av
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aZ = d3
	I = c + 16
	goto M
N:
	m.StepsLeft = b - 1
	Fn2326(m, d, aZ, 25208578, I)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		r = d
		s = aZ
		t = I
		u = H
		v = F
		w = c
		x = e
		y = j
		z = l
		A = n
		B = g
		C = k
		D = 2
		goto a
	}
	goto O
P:
	o = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d7 = base.B2i32(o == 0)
	if o == 0 {
		aE = d
		ab = d7
		ac = I
		O = o
		ad = F
		P = e
		ae = j
		af = l
		ag = n
		ah = k
		goto b
	}
	d8 = base.B2i32(d == 0)
	if d == 0 {
		aw = d8
		ax = I
		N = o
		ay = F
		az = e
		aA = j
		aB = l
		aC = n
		aD = k
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+380))
	d9 = base.B2i32(uint32(cy) <= uint32(o))
	if uint32(cy) <= uint32(o) {
		b0 = d9
		U = I
		L = o
		V = F
		W = e
		X = j
		Y = l
		Z = n
		aa = k
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+372))
	ea = base.B2i32(uint32(o) < uint32(cz))
	if uint32(o) < uint32(cz) {
		cM = ea
		a4 = I
		K = o
		a5 = F
		a6 = e
		a7 = j
		a8 = l
		a9 = n
		ba = k
		goto X
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(o))) = cA
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = o
	aE = d
	ab = cA
	ac = I
	O = o
	ad = F
	P = e
	ae = j
	af = l
	ag = n
	ah = k
	goto b
R:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[20]))))
	cC = base.B2i32(a0 != cB)
	if a0 != cB {
		at = bG
		T = bH
		bO = H
		a1 = bI
		a2 = cC
		a3 = a0
		au = k
		goto f
	}
	cD = cC
	cE = a0
	goto S
U:
	cF = 1
	q = bJ
	ar = bK
	H = H + cF
	as = bL + cF
	cn = bM
	co = bN
	cp = k
	goto x
V:
	if e != 0 {
		bR = a1
		bS = a2
		bT = a3
		goto j
	}
	av = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(av)+uint32(_consts[21]))))
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(T+av))))
	cH = base.B2i32(bP != cG)
	if cH == 0 {
		goto a6
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[20]))))
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+uint32(_consts[20]))))
	ee = base.B2i32(bQ != cI)
	if bQ != cI {
		bR = ee
		bS = bQ
		bT = cH
		goto j
	}
a7:
	av = av + 1
	goto a5
j:
	cJ = l - 16
	cK = base.B2i32(0 < e)
	cL = e - 1
	if 0 < e {
		bA = at
		aT = T
		cj = cK
		ck = bR
		e = cL
		bB = bS
		l = cJ
		bC = bT
		bD = au
		goto s
	}
	bU = cK
	bV = bR
	bW = cL
	bX = bS
	bY = cJ
	bZ = bT
	goto W
a6:
	if bP != 0 {
		goto a7
	}
	bv = av
	bw = c
	bx = 0
	by = g
	goto e
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+376))
	eh = base.B2i32(uint32(K) < uint32(cN))
	if uint32(K) < uint32(cN) {
		b0 = eh
		U = a4
		L = K
		V = a5
		W = a6
		X = a7
		Y = a8
		Z = a9
		aa = ba
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(K))) = cO
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = K
	aE = d
	ab = cO
	ac = a4
	O = K
	ad = a5
	P = a6
	ae = a7
	af = a8
	ag = a9
	ah = ba
	goto b
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(d)+552))
	cQ = base.B2i32(cP == 0)
	if cP == 0 {
		aw = cQ
		ax = U
		N = L
		ay = V
		az = W
		aA = X
		aB = Y
		aC = Z
		aD = aa
		goto h
	}
	bb = cQ
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2242(m, d, L)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		r = d
		s = bb
		t = U
		u = L
		v = V
		w = c
		x = W
		y = X
		z = Y
		A = Z
		B = g
		C = aa
		D = 3
		goto a
	}
	goto ac
ad:
	en = *(*int32)(unsafe.Add(a, _consts[22]))
	bc = base.B2i32(en == 0)
	goto ae
af:
	if bc != 0 {
		cT = bc
		b2 = ay
		goto al
	}
	ep = *(*int32)(unsafe.Add(a, _consts[23]))
	bd = ep
	goto ag
ah:
	m.StepsLeft = b - 1
	er = m.T0[bd].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		r = bd
		s = aw
		t = ax
		u = N
		v = ay
		w = c
		x = az
		y = aA
		z = aB
		A = aC
		B = g
		C = aD
		D = 4
		goto a
	}
	b1 = er
	goto ai
aj:
	eu = 28480488
	ev = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ev - b1
	ew = 28480524
	ex = *(*int32)(unsafe.Add(a, _consts[25]))
	cR = ex - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = cR
	cS = cR
	goto ak
am:
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	be = ez
	goto an
ao:
	m.StepsLeft = b - 1
	m.T0[be].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		r = be
		s = aw
		t = ax
		u = N
		v = b2
		w = c
		x = az
		y = aA
		z = aB
		A = aC
		B = g
		C = aD
		D = 5
		goto a
	}
	goto ap
aq:
	bf = aE
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2332(m, bf)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		r = bf
		s = ab
		t = ac
		u = O
		v = ad
		w = c
		x = P
		y = ae
		z = af
		A = ag
		B = g
		C = ah
		D = 6
		goto a
	}
	goto at
aw:
	cW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bg = base.B2i32(cW == 0)
	i = cW
	goto ax
ay:
	if bg != 0 {
		aG = h
		an = bg
		ao = J
		goto c
	}
	bh = base.B2i32(h == 0)
	goto az
aA:
	if bh != 0 {
		aF = bh
		goto i
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(h)+380))
	if uint32(eJ) <= uint32(i) {
		goto a8
	}
	eK = *(*int32)(unsafe.Add(a, uint32(h)+372))
	if uint32(eK) <= uint32(i) {
		goto a9
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+376))
	if !(uint32(i) < uint32(eL)) {
		cY = *(*int32)(unsafe.Add(a, uint32(h)+360))
		*(*int32)(unsafe.Add(a, uint32(i))) = cY
		*(*int32)(unsafe.Add(a, uint32(h)+360)) = i
		aG = h
		an = cY
		ao = J
		goto c
	}
a8:
	cZ = *(*int32)(unsafe.Add(a, uint32(h)+552))
	c0 = base.B2i32(cZ == 0)
	if cZ == 0 {
		aF = c0
		goto i
	}
	bi = c0
	goto aB
a9:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+368))
	*(*int32)(unsafe.Add(a, uint32(i))) = cX
	*(*int32)(unsafe.Add(a, uint32(h)+368)) = i
	aG = h
	an = cX
	ao = J
	goto c
aC:
	m.StepsLeft = b - 1
	Fn2242(m, h, i)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		r = h
		s = Q
		t = bi
		u = i
		v = J
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 7
		goto a
	}
	goto aD
aE:
	eQ = *(*int32)(unsafe.Add(a, _consts[22]))
	bj = base.B2i32(eQ == 0)
	goto aF
aG:
	if bj != 0 {
		c3 = bj
		b4 = J
		goto aM
	}
	eS = *(*int32)(unsafe.Add(a, _consts[23]))
	bk = eS
	goto aH
aI:
	m.StepsLeft = b - 1
	eU = m.T0[bk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		r = bk
		s = Q
		t = aF
		u = i
		v = J
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 8
		goto a
	}
	b3 = eU
	goto aJ
aK:
	eX = 28480488
	eY = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = eY - b3
	eZ = 28480524
	e0 = *(*int32)(unsafe.Add(a, _consts[25]))
	c1 = e0 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = c1
	c2 = c1
	goto aL
aN:
	e2 = *(*int32)(unsafe.Add(a, _consts[26]))
	bl = e2
	goto aO
aP:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		r = bl
		s = Q
		t = aF
		u = i
		v = b4
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 9
		goto a
	}
	goto aQ
aR:
	bm = aG
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2332(m, bm)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		r = bm
		s = Q
		t = an
		u = i
		v = ao
		w = c
		x = ai
		y = aj
		z = ak
		A = al
		B = g
		C = am
		D = 10
		goto a
	}
	goto aU
aV:
	e9 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	bv = i
	bw = c
	bx = 1
	by = e9
	goto e
aX:
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	goto aY
aZ:
	de = 1
	m.StepsLeft = b - 1
	Fn2326(m, aH, de, 25203102, R)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == de {
		r = aH
		s = bo
		t = aI
		u = aJ
		v = bp
		w = R
		x = aK
		y = br
		z = bs
		A = bt
		B = aL
		C = bu
		D = 11
		goto a
	}
	goto a0
a2:
	dj = bv
	goto a3
a4:
	m.G0 = dk + 336
	m.StepsLeft = b
	return dl
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 65924
	*(*int32)(unsafe.Add(a, uint32(u))) = 25227828
	an = 11
	goto t
u:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, u)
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
	cI = *(*int32)(unsafe.Add(a, _consts[27]))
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
	cP = *(*int32)(unsafe.Add(a, _consts[28]))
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
	c7 = *(*int32)(unsafe.Add(a, _consts[27]))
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
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = 65956
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 25227828
	ac = u + 16
	aC = 11
	goto W
X:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, ac)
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
	Fn2304(m, d)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[29]))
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
	dJ = Fn2574(m, aL, z)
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
	ec = Fn2574(m, aP, aM)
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
	aR = *(*int32)(unsafe.Add(a, _consts[30]))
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
	eA = Fn2659(m, d)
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
	eI = *(*int32)(unsafe.Add(a, _consts[31]))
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
	Fn2373(m, c)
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
func Fn2527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cs, ct, cu, cv, cw, f, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var c, H, t, o, aT, aU, aV, aW, aX, cG, cH, cI, cJ, cK, cL, cM int32
	var p, cN, aY, aZ, a0, a1, a2, ak, P, a3, a4, a5, a6, a7, al, a8 int32
	var a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, am, an, u int32
	var I, J, cO, cP, Q, cQ, R, cR, cS, v, S, cT, cU, T, cV, bm int32
	var cW, cX, ao, cY, cZ, c0, c1, c2, bn, bo, bp, ap, c3, c4, U, c5 int32
	var bq, c6, aq, ar, as, c7, br, bs, V, bt, W, bu, at, bv, bw, au int32
	var bx, av, by, aw, ax, w, e, q, X, c8, c9, ay, da, bz, K, L int32
	var db, bA, dc, dd, de, df, dg, x, dh, bB, Y, Z, di, bC, dj, dk int32
	var dl, dm, aa, dn, do, dp, bD, dq, i, dr, az, bE, k, d, l, bF int32
	var bG, ab, bH, bI, aA, aB, aC, aD, aE, aF, aG, ac, aH, bJ, bK, bL int32
	var ad, aI, bM, aJ, bN, aK, ae, bO, bP, bQ, bR, N, aL, bS, g, bT int32
	var bU, bV, bW, bX, bY, bZ, af, b0, ag, b1, b2, b3, b4, b5, ah, aM int32
	var b6, aN, b7, aO, aP, b8, b9, ca, cb, aQ, cc, cd, aR, aS, ds, O int32
	var ce, cf, cg, ch, ci, dt, cj, ck, du, y, z, A, B, C, D, E int32
	var dv, dw, dx, dy, dz, dA, h, dB, dC, dD int32
	var cl, dE, dF, ai, aj, cm, cn, j, n, co, r, cp, dG, cq, dH, dI int64
	var cr, F, G int64
	_, _ = cZ, c1
	s = 0
	cl = 0
	cs = m.G1
	if cs == 2 {
		goto f
	}
	c = l0
	H = l1
	t = l2
	o = l3
	aT = s
	aU = s
	aV = s
	aW = s
	aX = s
	ai = cl
	aj = cl
g:
	cG = m.G1
	if cG == 2 {
		goto h
	}
	p = s
i:
	cN = m.G1
	if cN == 0 {
		goto j
	}
	am = aT
	an = aU
	u = aV
	I = aW
	J = aX
k:
	cO = m.G1
	if cO == 0 {
		goto l
	}
	Q = am
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	v = Q
	S = an
o:
	cT = m.G1
	if cT == 0 {
		goto p
	}
	T = S
q:
	cV = m.G1
	bm = 0
	if base.B2i32(cV == bm)|base.B2i32(p == bm) != 0 {
		goto r
	}
	ao = u
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
	bo = T
u:
	bp = bo
	ap = ao
v:
	c3 = m.G1
	if c3 == 0 {
		goto w
	}
	U = bp
x:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
z:
	aq = v
	ar = U
	as = ap
c:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	aw = o
	ax = aq
	w = ar
	e = as
	q = I
	X = J
	j = ai
	n = aj
B:
	c8 = m.G1
	if c8 == 0 {
		goto C
	}
	ay = aw
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	K = ay
	L = ax
F:
	db = m.G1
	if K != 0 {
		goto G
	}
	bA = 1
H:
	if bA != 0 {
		goto I
	}
J:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
	x = L
L:
	dh = m.G1
	if dh == 0 {
		goto M
	}
	Y = K
	Z = X
N:
	di = m.G1
	if Y != 0 {
		goto O
	}
	bC = 1
P:
	if bC != 0 {
		goto Q
	}
R:
	dl = m.G1
	if dl == 0 {
		goto S
	}
	aa = Y
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(p == 5) != 0 {
		goto U
	}
	bD = aa
V:
	dq = m.G1
	if dq != 0 {
		goto W
	}
	co = base.I64_extend_i32_s(bD)
X:
	i = x
	r = co
d:
	dr = m.G1
	if dr == 0 {
		goto Y
	}
	aR = i
	aS = e
e:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
	ce = aR
	cf = aS
aa:
	cg = ce
	ch = cf
	ci = q
ab:
	dt = m.G1
	if dt == 0 {
		goto ac
	}
	cj = ci
ad:
	ck = cj
ae:
	du = m.G1
	if du == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 52
	cw = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dE = *(*int64)(unsafe.Add(a, uint32(f)+36))
	dF = *(*int64)(unsafe.Add(a, uint32(f)+44))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cx
	H = cF
	t = cy
	o = cz
	aT = cA
	aU = cB
	aV = cC
	aW = cD
	aX = cE
	ai = dE
	aj = dF
	goto g
a:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = E
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = D
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = F
	*(*int64)(unsafe.Add(a, uint32(h)+44)) = G
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 52
	m.StepsLeft = b
	return 0
h:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	p = cM
	goto i
j:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if aY == 0 {
		goto ag
	}
	aZ = aY
	a0 = 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = a0 + 1
	a2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if a2 != 0 {
		aZ = a2
		a0 = a1
		goto ah
	}
	ak = a1
ai:
	P = -1
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if a3 != 0 {
		goto aj
	}
	al = P
ak:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if a8 != 0 {
		goto al
	}
	bd = P
am:
	be = -1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	if bf != 0 {
		goto an
	}
	bk = be
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+340))
	am = base.B2i32(bd+ak+(bk+al)-bl < -1)
	an = bl
	u = al
	I = 5
	J = ak
	goto k
ag:
	ak = 2
	goto ai
aj:
	a4 = a3
	a5 = P
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = a5 + 1
	a7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a7 != 0 {
		a4 = a7
		a5 = a6
		goto ap
	}
	al = a6
	goto ak
al:
	a9 = P
	ba = a8
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = a9 + 1
	bc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bc != 0 {
		a9 = bb
		ba = bc
		goto aq
	}
	bd = bb
	goto am
an:
	bg = be
	bh = bf
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = bg + 1
	bj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if bj != 0 {
		bg = bi
		bh = bj
		goto ar
	}
	bk = bi
	goto ao
l:
	if am != 0 {
		ck = I
		goto ae
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	Q = base.B2i32(cP == 0)
	goto m
n:
	if Q != 0 {
		aq = Q
		ar = an
		as = u
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+376))
	cR = base.B2i32(R == 0)
	if R == 0 {
		aq = R
		ar = cR
		as = u
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, _consts[22]))
	v = R
	S = base.B2i32(cS == 0)
	goto o
p:
	if S != 0 {
		bp = S
		ap = u
		goto v
	}
	cU = *(*int32)(unsafe.Add(a, _consts[23]))
	T = cU
	goto q
r:
	m.StepsLeft = b - 1
	cW = m.T0[T].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		y = o
		z = v
		A = T
		B = u
		C = I
		D = J
		F = ai
		G = aj
		E = 0
		goto a
	}
	ao = cW
	goto s
t:
	cZ = 28480488
	c0 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = c0 - ao
	c1 = 28480524
	c2 = *(*int32)(unsafe.Add(a, _consts[25]))
	bn = c2 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bn
	bo = bn
	goto u
w:
	c4 = *(*int32)(unsafe.Add(a, _consts[26]))
	U = c4
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c6 = m.G1
	if c6 == bq {
		y = o
		z = v
		A = U
		B = ap
		C = I
		D = J
		F = ai
		G = aj
		E = bq
		goto a
	}
	goto z
A:
	br = 7
	if t <= br {
		goto as
	}
	bs = t
at:
	V = bs & 2147483640
	bt = 65528
	if uint32(V) < uint32(bt) {
		goto au
	}
	W = bt
av:
	bu = 0
	if bu < o {
		goto aw
	}
	at = bu
ax:
	bv = 0
	bw = base.B2i32(V == bv)
	if bw == bv {
		goto ay
	}
	av = at
	by = J
az:
	cm = base.I64_extend_i32_u(W)
	cn = cm * base.I64_extend_i32_u(av)
	aw = base.B2i32(cn != 0)
	ax = av
	w = V
	e = W
	q = bw
	X = by
	j = cn
	n = cm
	goto B
as:
	bs = br
	goto at
au:
	W = V
	goto av
aw:
	at = o
	goto ax
ay:
	au = base.I32_div_u_s(int32(2147418112), W)
	if au < o {
		goto aA
	}
	bx = at
aB:
	av = bx
	by = au
	goto az
aA:
	bx = au
	goto aB
C:
	if aw != 0 {
		ay = base.B2i32(H == 0)
		goto D
	}
	c9 = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+334)) = uint16(c9)
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	aR = ax
	aS = e
	goto e
E:
	if ay != 0 {
		bz = *(*int32)(unsafe.Add(a, _consts[29]))
		K = base.B2i32(bz == 0)
		L = bz
		goto F
	}
	i = H
	r = j
	goto d
G:
	bA = db
	goto H
I:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 2) != 0 {
		goto aC
	}
aD:
	goto J
aC:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		y = K
		z = L
		A = w
		B = e
		C = q
		D = X
		F = j
		G = n
		E = 2
		goto a
	}
	goto aD
K:
	m.StepsLeft = b - 1
	df = Fn2251(m, j)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		y = K
		z = L
		A = w
		B = e
		C = q
		D = X
		F = j
		G = n
		E = 3
		goto a
	}
	x = df
	goto L
M:
	bB = *(*int32)(unsafe.Add(a, _consts[30]))
	Y = base.B2i32(bB == 0)
	Z = bB
	goto N
O:
	bC = di
	goto P
Q:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(p == 4) != 0 {
		goto aE
	}
aF:
	goto R
aE:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		y = Y
		z = x
		A = w
		B = e
		C = q
		D = Z
		F = j
		G = n
		E = 4
		goto a
	}
	goto aF
S:
	if x != 0 {
		dm = *(*int32)(unsafe.Add(a, _consts[23]))
		aa = dm
		goto T
	}
	i = 0
	r = j
	goto d
U:
	m.StepsLeft = b - 1
	do = m.T0[aa].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		y = aa
		z = x
		A = w
		B = e
		C = q
		D = Z
		F = j
		G = n
		E = 5
		goto a
	}
	bD = do
	goto V
W:
	co = j
	goto X
Y:
	if 384 <= t {
		goto aG
	}
	if 256 <= t {
		goto aH
	}
	az = 0
	if w == az {
		goto aI
	}
	dI = base.I64_div_s(r, n)
	k = base.I32_wrap_i64(dI)
	d = e
	l = az
b:
	*(*int64)(unsafe.Add(a, uint32(c)+356)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = i
	*(*uint16)(unsafe.Add(a, uint32(c)+334)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(d)
	if i == 0 {
		aR = i
		aS = d
		goto e
	}
	if 0 < k {
		goto aJ
	}
	N = i
	aL = q
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+372)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = 0
	if 0 < l {
		goto aL
	}
	aQ = N
	cc = aL
aM:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(base.B2i32(H == cd))
	cg = aQ
	ch = k + l
	ci = cc
	goto ab
aG:
	cp = base.I64_div_s(r, base.I64_extend_i32_u(e+384))
	dG = base.I64_div_s(r-n*base.I64_extend32_s(cp), int64(128))
	k = base.I32_wrap_i64(cp)
	d = e
	l = base.I32_wrap_i64(dG)
	goto b
aH:
	cq = base.I64_div_s(r, base.I64_extend_i32_u(e+128))
	dH = base.I64_div_s(r-n*base.I64_extend32_s(cq), int64(128))
	k = base.I32_wrap_i64(cq)
	d = e
	l = base.I32_wrap_i64(dH)
	goto b
aI:
	bE = 0
	k = bE
	d = bE
	l = az
	goto b
aJ:
	bF = k & 7
	bG = 0
	if 8 <= uint32(k) {
		goto aN
	}
	bK = i
	bL = bG
aO:
	aI = bK
	aJ = bL
	aK = bF
	ad = aI
	bM = aJ
	bN = aK
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bM
	ae = ad + d
	bO = bN - 1
	if bO != 0 {
		aI = ae
		aJ = ad
		aK = bO
		ad = aI
		bM = aJ
		bN = aK
		goto aP
	}
	bP = ae
	bQ = ae
	bR = ae - d
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = bR
	N = bP
	aL = bQ
	goto aK
aN:
	ab = i
	bH = bG
	bI = k & 2147483640
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bH
	aA = ab + d
	*(*int32)(unsafe.Add(a, uint32(aA))) = ab
	aB = aA + d
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	aC = aB + d
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	aD = aC + d
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	aE = aD + d
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	aF = aE + d
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	aG = aF + d
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	ac = aG + d
	aH = bI - 8
	if aH != 0 {
		ab = ac
		bH = aG
		bI = aH
		goto aR
	}
	bJ = ac - d
	if bF == 0 {
		bP = ac
		bQ = aH
		bR = bJ
		goto aQ
	}
	bK = ac
	bL = bJ
	goto aO
aL:
	bS = l & 7
	if 8 <= uint32(l) {
		goto aS
	}
	b3 = N
	b4 = 0
	b5 = aL
aT:
	aM = b3
	aN = bS
	aO = b4
	ah = aM
	b6 = aN
	b7 = aO
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = b7
	aP = ah + 128
	b8 = b6 - 1
	if b8 != 0 {
		aM = aP
		aN = b8
		aO = ah
		ah = aM
		b6 = aN
		b7 = aO
		goto aU
	}
	b9 = aP
	ca = b5
	cb = aP - 128
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = cb
	aQ = b9
	cc = ca
	goto aM
aS:
	g = N
	bT = l & 2147483640
	bU = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	bV = g + 896
	bW = g + 768
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	bX = g + 640
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = g + 512
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	bZ = g + 384
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	af = g + 256
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = g + 128
	*(*int32)(unsafe.Add(a, uint32(af))) = b0
	*(*int32)(unsafe.Add(a, uint32(b0))) = g
	ag = g + 1024
	b1 = bT - 8
	if b1 != 0 {
		g = ag
		bT = b1
		bU = bV
		goto aW
	}
	b2 = ag - 128
	if bS == 0 {
		b9 = ag
		ca = af
		cb = b2
		goto aV
	}
	b3 = ag
	b4 = b2
	b5 = af
	goto aT
Z:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = O
	cr = 0
	*(*int64)(unsafe.Add(a, uint32(c)+364)) = cr
	*(*int64)(unsafe.Add(a, uint32(c)+372)) = cr
	*(*uint8)(unsafe.Add(a, uint32(c)+336)) = uint8(O)
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 1
	ce = O
	cf = O
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = ch
	cj = 0
	goto ad
af:
	m.StepsLeft = b
	return ck
}
func Fn2639(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, v, b8, b9, ca, cb, cc, b, a0, as, F int32
	var f, cd, ce, cf, cg, ch, ci, cj, e, ck, cl, G, cm, a1, cn, co int32
	var at, cp, H, au, cq, a2, w, I, a3, cr, cs, ct, J, cu, a4, cv int32
	var cw, a5, K, a6, a7, a8, a9, ba, bb, bc, bd, cx, cy, be, cz, n int32
	var x, av, cA, L, cB, cC, aw, cD, N, ax, cE, cF, cG, bf, cH, ay int32
	var o, cI, bg, p, O, cJ, cK, P, cL, cM, Q, cN, cO, cP, az, cQ int32
	var cR, bh, cS, cT, bi, bj, bk, bl, aA, cU, cV, R, cW, cX, bm, y int32
	var cY, bn, bo, S, g, cZ, c0, aB, c1, c2, c3, T, U, c4, bp, c5 int32
	var c6, V, W, c7, bq, c8, c9, br, da, db, bs, bt, bu, dc, aC, d int32
	var q, dd, de, X, df, dg, Y, dh, di, Z, dj, bv, dk, dl, aa, ab int32
	var dm, bw, dn, do, bx, by, bz, dp, aD, bA, aE, dq, dr, ac, ds, bB int32
	var dt, du, dv, ad, ae, af, dw, bC, dx, dy, bD, bE, bF, bG, dz, dA int32
	var aF, aG, aH, dB, dC, bH, aI, aJ, r, dD, bI, bJ, bK, z, ag, A int32
	var dE, dF, s, dG, dH, dI, ah, dJ, dK, bL, bM, bN, aK, aL, dL, aM int32
	var ai, bO, dM, B, aj, aN, dN, dO, dP, bP, dQ, aO, aP, aQ, dR, bQ int32
	var dS, C, D, dT, bR, dU, aR, t, dV, dW, ak, dX, dY, dZ, aS, d0 int32
	var bS, al, d1, d2, d3, am, bT, bU, d4, bV, bW, an, ao, ap, d5, d6 int32
	var aT, aU, aV, aW, d7, d8, aX, d9, ea, aq, eb, ec, bX, aY, bY, ed int32
	var ar, aZ, ee, ef, eg, eh, bZ, ei, ej, ek, b0, b1, el, em, en, h int32
	var i, j, k, l, eo, ep, eq, er, es, et, E, eu, ev, ew int32
	var b2 int64
	_, _ = cR, cS
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto i
	}
	b = l0
	a0 = u
	as = u
	F = u
	f = u
j:
	cd = m.G1
	if cd == 2 {
		goto k
	}
	e = u
l:
	ck = m.G1
	if ck == 0 {
		goto m
	}
	G = a0
n:
	cm = m.G1
	a1 = 0
	if base.B2i32(cm == a1)|base.B2i32(e == a1) != 0 {
		goto o
	}
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	H = G
	au = as
r:
	cq = m.G1
	if cq == 0 {
		goto s
	}
	a2 = H
t:
	w = a2
	I = au
	a3 = F
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cr = m.G1
	if cr == 0 {
		goto v
	}
	J = a3
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cw = m.G1
	if cw == 0 {
		goto z
	}
	a8 = w
	a9 = I
	ba = J
A:
	bb = a8
	bc = a9
	bd = ba
B:
	cx = m.G1
	if cx == 0 {
		goto C
	}
	n = bb
	x = bc
	av = bd
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	N = n
	ax = av
F:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	bf = N
H:
	cH = m.G1
	if cH == 0 {
		goto I
	}
J:
	ay = bf
	o = ax
c:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	p = ay
	O = x
L:
	cJ = m.G1
	if cJ == 0 {
		goto M
	}
	P = O
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	Q = P
P:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 3) != 0 {
		goto Q
	}
	az = Q
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	bj = az
	bk = o
T:
	bl = bj
	aA = bk
U:
	cU = m.G1
	if cU == 0 {
		goto V
	}
	R = bl
W:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	bm = R
	y = aA
Z:
	cY = m.G1
	if cY == 0 {
		goto aa
	}
	S = p
	g = bm
ab:
	cZ = m.G1
	if cZ == 0 {
		goto ac
	}
	aB = S
ad:
	c1 = m.G1
	if c1 == 0 {
		goto ae
	}
	T = aB
	U = y
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
	V = T
	W = U
ah:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 5) != 0 {
		goto ai
	}
	br = V
aj:
	da = m.G1
	if da == 0 {
		goto ak
	}
	bs = br
al:
	bt = bs
	bu = W
am:
	dc = m.G1
	if dc == 0 {
		goto an
	}
ao:
	d = bt
	q = bu
d:
	dd = m.G1
	if dd == 0 {
		goto ap
	}
	X = g
aq:
	df = m.G1
	if df == 0 {
		goto ar
	}
	Y = X
as:
	dh = m.G1
	if dh == 0 {
		goto at
	}
	Z = Y
au:
	dj = m.G1
	if dj == 0 {
		goto av
	}
	aa = Z
	ab = q
aw:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 6) != 0 {
		goto ax
	}
	bx = aa
ay:
	by = bx
	bz = ab
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
aB:
	bA = by
	aE = bz
aC:
	dq = m.G1
	if dq == 0 {
		goto aD
	}
	ac = bA
aE:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	ad = ac
	ae = aE
	af = f
aG:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(e == 7) != 0 {
		goto aH
	}
	bD = ad
aI:
	bE = bD
	bF = ae
	bG = af
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
aL:
	aF = bE
	aG = bF
	aH = bG
aM:
	dB = m.G1
	if dB == 0 {
		goto aN
	}
	bH = d
	aI = aF
	aJ = aG
	r = aH
aO:
	dD = m.G1
	if dD == 0 {
		goto aP
	}
	z = bH
	ag = aI
	A = aJ
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	s = ag
aS:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(e == 8) != 0 {
		goto aT
	}
	ah = z
aU:
	dJ = m.G1
	if dJ == 0 {
		goto aV
	}
	bN = ah
aW:
	aK = bN
	aL = s
e:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	B = aK
	aj = aL
	aN = A
aY:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 9) != 0 {
		goto aZ
	}
	bP = aj
a0:
	dQ = m.G1
	if dQ == 0 {
		goto a1
	}
a2:
	aO = B
	aP = bP
	aQ = aN
f:
	dR = m.G1
	if dR == 0 {
		goto a3
	}
	C = aP
	D = aQ
a4:
	dT = m.G1
	if dT == 0 {
		goto a5
	}
	aR = aO
	t = r
a6:
	dV = m.G1
	if dV == 0 {
		goto a7
	}
	ak = aR
a8:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 10) != 0 {
		goto a9
	}
	aS = ak
ba:
	d0 = m.G1
	if d0 != 0 {
		goto bb
	}
	bS = base.B2i32(aS == 0)
bc:
	al = bS
bd:
	d1 = m.G1
	if d1 == 0 {
		goto be
	}
	bV = al
	bW = C
bf:
	an = bV
	ao = bW
	ap = t
b:
	d5 = m.G1
	if d5 == 0 {
		goto bg
	}
bh:
	aT = an
	aU = ao
	aV = D
	aW = ap
g:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
	aX = aT
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
	aq = aX
bl:
	eb = m.G1
	if eb == 0 {
		goto bm
	}
	ar = aq
	aZ = aU
bn:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 11) != 0 {
		goto bo
	}
bp:
	eg = m.G1
	if eg == 0 {
		goto bq
	}
	bZ = ar
br:
	ei = m.G1
	if ei == 0 {
		goto bs
	}
	b0 = bZ
bt:
	b1 = b0
bu:
	el = m.G1
	if el == 0 {
		goto bv
	}
h:
	em = m.G1
	if em == 0 {
		goto bw
	}
bx:
	m.StepsLeft = c
	return
i:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b = b8
	a0 = cc
	as = b9
	F = ca
	f = cb
	goto j
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = l
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = k
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = c
	return
k:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	e = cj
	goto l
m:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	G = cl
	goto n
o:
	m.StepsLeft = c - 1
	Fn2365(m, G)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		h = G
		i = as
		j = F
		k = f
		l = 0
		goto a
	}
	goto p
q:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	cp = *(*int32)(unsafe.Add(a, uint32(b)+104))
	H = base.B2i32(cp <= at)
	au = at
	goto r
s:
	if H != 0 {
		bb = H
		bc = au
		bd = F
		goto B
	}
	a2 = 16
	goto t
v:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+w)))
	J = ct
	goto w
x:
	m.StepsLeft = c - 1
	Fn2365(m, J)
	a = m.M
	c = m.StepsLeft
	a4 = 1
	cv = m.G1
	if cv == a4 {
		h = w
		i = I
		j = J
		k = f
		l = a4
		goto a
	}
	goto y
z:
	a5 = w + 48
	K = I + 1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a7 = base.B2i32(K < a6)
	if K < a6 {
		w = a5
		I = K
		a3 = a7
		goto u
	}
	a8 = a5
	a9 = K
	ba = a7
	goto A
C:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	be = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(be)))
	n = cz
	x = be
	av = base.B2i32(cy == 0)
	goto D
E:
	if av == 0 {
		goto by
	}
	cC = base.B2i32(n == 0)
	if n == 0 {
		ay = cC
		o = n
		goto c
	}
	aw = n
bz:
	cD = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	N = cD
	ax = aw
	goto F
by:
	L = 27709960
	cB = base.B2i32(n == L)
	if n == L {
		aw = L
		goto bz
	}
	ay = cB
	o = L
	goto c
G:
	m.StepsLeft = c - 1
	cF = m.T0[N].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	c = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		h = N
		i = x
		j = ax
		k = f
		l = 2
		goto a
	}
	bf = cF
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto J
K:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	p = bg
	O = base.B2i32(bg == 0)
	goto L
M:
	if O != 0 {
		bm = O
		y = o
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, _consts[22]))
	P = base.B2i32(cK == 0)
	goto N
O:
	if P != 0 {
		bl = P
		aA = o
		goto U
	}
	cM = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = cM
	goto P
Q:
	m.StepsLeft = c - 1
	cO = m.T0[Q].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	c = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		h = p
		i = Q
		j = o
		k = f
		l = 3
		goto a
	}
	az = cO
	goto R
S:
	cR = 28480488
	bh = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bh - az
	cS = 28480524
	cT = *(*int32)(unsafe.Add(a, _consts[25]))
	bi = cT - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bi
	bj = bi
	bk = bh
	goto T
V:
	cV = *(*int32)(unsafe.Add(a, _consts[26]))
	R = cV
	goto W
X:
	m.StepsLeft = c - 1
	m.T0[R].(func(*base.Module, int32))(m, p)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		h = p
		i = R
		j = aA
		k = f
		l = 4
		goto a
	}
	goto Y
aa:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(b)+232))
	S = base.B2i32(bo == bn)
	g = bo
	goto ab
ac:
	if S != 0 {
		bH = S
		aI = g
		aJ = y
		r = f
		goto aO
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	aB = base.B2i32(c0 == 6)
	goto ad
ae:
	if aB == 0 {
		goto bA
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+44)))
	if c2 == 0 {
		goto bB
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+43)))
	T = g
	U = c3
	goto af
bA:
	d = g
	q = y
	goto d
bB:
	d = g
	q = y
	goto d
ag:
	if U != 0 {
		bt = T
		bu = U
		goto am
	}
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	V = bp
	W = c6
	goto ah
ai:
	bq = 1
	m.StepsLeft = c - 1
	c8 = m.T0[W].(func(*base.Module, int32, int32, int32, int32) int32)(m, V, 0, bq, 9)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == bq {
		h = V
		i = g
		j = W
		k = f
		l = 5
		goto a
	}
	br = c8
	goto aj
ak:
	db = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bs = db
	goto al
an:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = aC
	*(*uint8)(unsafe.Add(a, uint32(g)+44)) = uint8(aC)
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(aC)
	goto ao
ap:
	de = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	X = base.B2i32(de < 0)
	goto aq
ar:
	if X != 0 {
		aF = X
		aG = q
		aH = f
		goto aM
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+44)))
	Y = base.B2i32(dg == 0)
	goto as
at:
	if Y != 0 {
		bA = Y
		aE = q
		goto aC
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	Z = di
	goto au
av:
	if Z != 0 {
		by = Z
		bz = q
		goto az
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(bv)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	aa = bv
	ab = dl
	goto aw
ax:
	bw = 1
	m.StepsLeft = c - 1
	dn = m.T0[ab].(func(*base.Module, int32, int32, int32, int32) int32)(m, aa, 0, bw, 9)
	a = m.M
	c = m.StepsLeft
	do = m.G1
	if do == bw {
		h = d
		i = aa
		j = ab
		k = f
		l = 6
		goto a
	}
	bx = dn
	goto ay
aA:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aD
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(aD)
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(aD)
	goto aB
aD:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	ac = dr
	goto aE
aF:
	if ac != 0 {
		bE = ac
		bF = aE
		bG = f
		goto aJ
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(bB)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+56))
	dv = int32(*(*int16)(unsafe.Add(a, uint32(d)+40)))
	ad = bB
	ae = dv + 3
	af = du
	goto aG
aH:
	bC = 1
	m.StepsLeft = c - 1
	dx = m.T0[af].(func(*base.Module, int32, int32, int32, int32) int32)(m, ad, ae, bC, 5)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == bC {
		h = d
		i = ad
		j = ae
		k = af
		l = 7
		goto a
	}
	bD = dx
	goto aI
aK:
	dA = 65535
	*(*uint16)(unsafe.Add(a, uint32(d)+40)) = uint16(dA)
	goto aL
aN:
	dC = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(dC)
	aT = d
	aU = aF
	aV = aG
	aW = aH
	goto g
aP:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if bI != 0 {
		aT = bI
		aU = aI
		aV = aJ
		aW = r
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	z = bJ
	ag = bK
	A = base.B2i32(bK == 0)
	goto aQ
aR:
	if A != 0 {
		aK = z
		aL = ag
		goto e
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	s = dF
	goto aS
aT:
	m.StepsLeft = c - 1
	dH = m.T0[s].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		h = z
		i = s
		j = A
		k = r
		l = 8
		goto a
	}
	ah = dH
	goto aU
aV:
	dK = base.B2i32(ah&2048 == 0)
	if ah&2048 == 0 {
		aK = dK
		aL = s
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	bM = base.B2i32(bL&5 == 1)
	if bL&5 == 1 {
		aO = bM
		aP = s
		aQ = A
		goto f
	}
	bN = bM
	goto aW
aX:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)))
	bO = base.B2i32(ai == 0)
	if ai == 0 {
		aO = aM
		aP = ai
		aQ = bO
		goto f
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	B = aM
	aj = dM
	aN = bO
	goto aY
aZ:
	m.StepsLeft = c - 1
	dO = m.T0[aj].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = B
		i = aj
		j = aN
		k = r
		l = 9
		goto a
	}
	bP = dO
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	goto a2
a3:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dS = *(*int32)(unsafe.Add(a, uint32(bQ)))
	C = bQ
	D = dS
	goto a4
a5:
	if D != 0 {
		dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		aR = 1
		t = dU
		goto a6
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(bR)
	an = bR
	ao = C
	ap = r
	goto b
a7:
	if t != 0 {
		al = aR
		goto bd
	}
	dW = *(*int32)(unsafe.Add(a, uint32(D)+32))
	ak = dW
	goto a8
a9:
	m.StepsLeft = c - 1
	dY = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, C, 0)
	a = m.M
	c = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		h = ak
		i = C
		j = D
		k = t
		l = 10
		goto a
	}
	aS = dY
	goto ba
bb:
	bS = aS
	goto bc
be:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if d2 != 5 {
		goto bC
	}
bD:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(am)
	if al != 0 {
		an = al
		ao = am
		ap = t
		goto b
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	bU = base.B2i32(bT != 6)
	if bT != 6 {
		an = bU
		ao = am
		ap = t
		goto b
	}
	d4 = 5
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d4)
	bV = bU
	bW = am
	goto bf
bC:
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(d3)
	goto bD
bg:
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(d6)
	goto bh
bi:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aX = base.B2i32(d8 == 0)
	goto bj
bk:
	if aX != 0 {
		goto h
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	aq = ea
	goto bl
bm:
	if aq != 0 {
		bZ = aq
		goto br
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ec + 1
	bX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bX != 0 {
		goto bE
	}
bF:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+228))
	ar = 0
	aZ = ed
	goto bn
bE:
	aY = bX
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = 1
	bY = *(*int32)(unsafe.Add(a, uint32(aY)+48))
	if bY != 0 {
		aY = bY
		goto bG
	}
	goto bF
bo:
	m.StepsLeft = c - 1
	Fn2572(m, aZ, 0)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ar
		i = aZ
		j = aV
		k = aW
		l = 11
		goto a
	}
	goto bp
bq:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(eh)
	b1 = ar
	goto bu
bs:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = base.B2i32(ek == 0)
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 1427
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(b1)
	goto h
bw:
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b2
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b2
	goto bx
}
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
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
	bz = cr
	ah = g
	aF = g
	bG = g
	bH = g
	aG = g
	a9 = cr
	aH = g
	aI = g
	aJ = g
	aK = g
	T = g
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
	aA = bz
	N = aF
	n = aG
	j = a9
	r = aH
	o = aI
	s = aJ
	t = aK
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
	S = ct
	bQ = aj
	bR = T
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
	bB = ba
	bl = V
	bm = aS
	bn = O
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
	bb = bB
	am = bo
	an = bm
	aV = bn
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
	bc = bb
	a0 = am
	a1 = an
	ap = n
	aB = j
	aq = r
	ar = o
	as = s
	at = t
	au = aV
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
	bC = cv
	a4 = a0
	cf = a1
	bt = h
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
	bz = ev
	ah = cL
	aF = cM
	bG = cN
	bH = cO
	aG = cP
	a9 = ew
	aH = cQ
	aI = cR
	aJ = cS
	aK = cT
	T = cU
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
		bc = bz
		a0 = ah
		a1 = aF
		ap = aG
		aB = a9
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = T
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
		bc = bA
		a0 = ah
		a1 = aF
		ap = aG
		aB = a9
		aq = aH
		ar = aI
		as = aJ
		at = aK
		au = T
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
	aA = cs
	N = c9
	n = bK
	j = ez
	r = bL
	o = c8
	s = c7
	t = da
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
		K = aA
		z = ah
		A = N
		B = h
		C = n
		L = j
		D = r
		E = o
		F = s
		G = t
		H = T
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
		bb = aA
		am = aj
		an = N
		aV = T
		goto d
	}
	aM = base.B2i32(q == 0)
	goto q
r:
	if aM != 0 {
		b3 = aM
		bj = ab
		bk = q
		bB = aA
		bl = aj
		bm = N
		bn = T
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
		K = S
		z = aO
		A = N
		B = h
		C = n
		L = j
		D = r
		E = o
		F = s
		G = t
		H = O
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
		bb = S
		am = V
		an = N
		aV = O
		goto d
	}
	cu = base.I64_extend_i32_s(U) + S
	bh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bh != 0 {
		aN = U
		ac = bh
		S = cu
		bQ = V
		bR = O
		goto t
	}
	bU = bh
	ba = cu
	goto z
B:
	dq = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dt = *(*int32)(unsafe.Add(a, _consts[23]))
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
		K = ba
		z = V
		A = aP
		B = h
		C = n
		L = j
		D = r
		E = o
		F = s
		G = t
		H = O
		I = 2
		goto a
	}
	bi = dv
	goto G
H:
	dy = 28480488
	bX = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = bX - bi
	dz = 28480524
	dA = *(*int32)(unsafe.Add(a, _consts[25]))
	bY = dA - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bY
	bZ = bY
	b0 = bX
	goto I
K:
	dC = *(*int32)(unsafe.Add(a, _consts[26]))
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
		K = ba
		z = V
		A = aS
		B = h
		C = n
		L = j
		D = r
		E = o
		F = s
		G = t
		H = O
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
		K = bB
		z = bl
		A = bm
		B = h
		C = n
		L = j
		D = r
		E = o
		F = s
		G = t
		H = bn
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
		K = bb
		z = am
		A = an
		B = h
		C = n
		L = j
		D = r
		E = o
		F = s
		G = t
		H = aV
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
	dX = Fn2655(m, b, f)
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
		K = be
		z = a0
		A = a1
		B = h
		C = ap
		L = aB
		D = aq
		E = ar
		F = as
		G = at
		H = au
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
		d7 = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ea = Fn2247(m)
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
		K = bg
		z = a4
		A = az
		B = a5
		C = ap
		L = aB
		D = aq
		E = ar
		F = as
		G = at
		H = au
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
	ef = Fn2251(m, bE)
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
		K = bg
		z = a7
		A = cj
		B = a6
		C = ap
		L = aB
		D = aq
		E = ar
		F = as
		G = at
		H = au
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
		bC = cA
		a4 = a8
		cf = cp
		bt = cm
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
func Fn2755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, dk, dl, dm, dn, do, J, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, d, bT, e, bU, a8, ap, ag, bV, bW, bX, dz, dA, dB, dC, dD int32
	var dE, dF, i, dG, dH, bY, a9, dI, bZ, ba, c, f, g, dJ, dK, dL int32
	var dM, ah, h, dN, b0, dO, b1, b2, dP, dQ, dR, dS, E, dT, b3, dU int32
	var b4, dV, dW, dX, b5, ai, aP, dY, b6, aQ, aq, dZ, b7, d0, d1, b8 int32
	var bb, F, ar, d2, b9, aR, ca, aS, d3, aT, cb, ad, as, aU, d4, bc int32
	var cc, cd, bd, be, ce, cf, cg, ch, ci, bf, bg, bh, d5, d6, at, au int32
	var av, d7, d8, d9, ea, aV, aW, K, eb, cj, ec, ed, ck, ee, cl, z int32
	var aX, ef, eg, cm, eh, L, ei, ej, cn, ek, el, em, en, eo, co, ep int32
	var eq, A, cp, er, es, et, eu, ev, ew, ex, cq, ey, ez, eA, eB, eC int32
	var cr, eD, cs, bi, eE, ct, cu, eF, eG, cv, cw, aw, eH, cx, eI, eJ int32
	var eK, eL, eM, eN, cy, eO, eP, eQ, eR, eS, eT, cz, bj, eU, eV, eW int32
	var ax, eX, eY, eZ, cA, aY, e0, e1, cB, cC, bk, e2, e3, ae, S, e4 int32
	var e5, aZ, e6, e7, e8, bl, e9, bm, aj, af, ak, fa, a0, cD, bn, bo int32
	var bp, fb, bq, cE, al, ay, am, az, aA, aB, aC, aD, aE, aF, aG, fc int32
	var fd, fe, k, aa, B, l, ab, br, N, an, O, P, G, ff, fg, bs int32
	var cF, cG, fh, aH, cH, cI, a1, fi, bt, bu, bv, cJ, fj, fk, cK, a2 int32
	var bw, cL, fl, fm, cM, cN, bx, cO, cP, cQ, by, cR, fn, fo, cS, cT int32
	var cU, cV, cW, cX, cY, a3, fp, fq, bz, bA, bB, cZ, fr, fs, c0, c1 int32
	var bC, c2, c3, c4, j, ft, c5, fu, fv, fw, fx, bD, bE, a4, bF, T int32
	var aI, H, fy, fz, bG, ao, fA, bH, fB, c6, c7, aJ, aK, aL, fC, c8 int32
	var c9, da, bI, bJ, bK, fD, fE, C, U, V, n, W, X, Y, Z, D int32
	var I, Q, fF, fG, fH, fI, fJ, a5, fK, fL, fM, db, bL, fN, bM, fO int32
	var fP, fQ, fR, fS, a6, fT, fU, fV, fW, bN, bO, aM, dc, fX, fY, fZ int32
	var f0, f1, f2, f3, dd, f4, f5, bP, bQ, f6, de, f7, f8, df, f9, ga int32
	var gb, gc, gd, ge, gf, a7, gg, gh, gi, dg, gj, dh, gk, gl, aN, aO int32
	var gm, o, p, q, r, s, t, u, v, w, x, y, gn, gp, gq, gr int32
	var gs, gt, R, gu, gv, gw int32
	var di, bR, dj, bS int64
	ac = 0
	dk = m.G1
	if dk == 2 {
		goto u
	}
	d = l0
	bT = l1
	e = l2
	bU = l3
	a8 = ac
	ap = ac
	ag = ac
	bV = ac
	bW = ac
	bX = ac
v:
	dz = m.G1
	if dz == 2 {
		goto w
	}
	i = ac
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	ba = bT
	c = bU
	f = bV
	g = bW
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	ah = ba
	h = bX
B:
	dN = m.G1
	if ah != 0 {
		goto C
	}
	b0 = 1
D:
	if b0 != 0 {
		goto E
	}
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	E = a8
H:
	dT = m.G1
	if E != 0 {
		goto I
	}
	b3 = 1
J:
	if b3 != 0 {
		goto K
	}
L:
	dX = m.G1
	if dX == 0 {
		goto M
	}
	ai = ah
	aP = ap
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
	aQ = aP
	aq = ag
P:
	dZ = m.G1
	if dZ == 0 {
		goto Q
	}
	bb = ai
	F = aQ
	ar = aq
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	bf = bb
	bg = E
	bh = ar
T:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
V:
	at = bf
	au = bg
	av = bh
e:
	d7 = m.G1
	if d7 == 0 {
		goto W
	}
	aV = at
	aW = au
	K = av
X:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
	ck = aV
Z:
	ee = m.G1
	if ee == 0 {
		goto aa
	}
	z = ck
	aX = aW
ab:
	ef = m.G1
	if ef == 0 {
		goto ac
	}
	L = aX
ad:
	ei = m.G1
	if ei == 0 {
		goto ae
	}
af:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	eS = m.G1
	if eS == 0 {
		ae = z
		S = L
		goto c
	}
ai:
	eT = m.G1
	if eT == 0 {
		goto aj
	}
	bj = z
ak:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(i == 5) != 0 {
		goto al
	}
	ax = bj
am:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(i == 6) != 0 {
		goto an
	}
ao:
	eZ = m.G1
	if eZ == 0 {
		ae = ax
		S = L
		goto c
	}
	cA = ax
	aY = L
ap:
	e0 = m.G1
	if e0 == 0 {
		goto aq
	}
	bk = cA
ar:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 7) != 0 {
		goto as
	}
at:
	ae = bk
	S = aY
c:
	e4 = m.G1
	if e4 == 0 {
		goto au
	}
	aZ = ae
av:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(i == 8) != 0 {
		goto aw
	}
	bl = aZ
ax:
	e9 = m.G1
	if e9 == 0 {
		C = d
		U = bl
		V = e
		n = c
		W = S
		X = F
		Y = i
		Z = K
		D = f
		I = g
		Q = h
		goto b
	}
	bm = bl
	aj = S
	af = F
	ak = K
k:
	fa = m.G1
	if fa == 0 {
		goto ay
	}
	cD = bm
	bn = aj
	bo = af
	bp = ak
az:
	fb = m.G1
	if fb == 0 {
		goto aA
	}
	cE = cD
aB:
	al = d
	ay = cE
	am = e
	az = c
	aA = bn
	aB = bo
	aC = i
	aD = bp
	aE = f
	aF = g
	aG = h
l:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(aC == 9) != 0 {
		goto aC
	}
aD:
	fe = m.G1
	if fe == 0 {
		C = al
		U = ay
		V = am
		n = az
		W = aA
		X = aB
		Y = aC
		Z = aD
		D = aE
		I = aF
		Q = aG
		goto b
	}
	k = al
	aa = ay
	B = am
	l = az
	ab = aA
	br = aB
	N = aC
	an = aD
	O = aE
	P = aF
	G = aG
m:
	ff = m.G1
	if ff == 0 {
		goto aE
	}
	j = br
aF:
	ft = m.G1
	if j != 0 {
		goto aG
	}
	c5 = 1
aH:
	if c5 != 0 {
		goto aI
	}
aJ:
	fx = m.G1
	if fx == 0 {
		goto aK
	}
	bI = aa
	bJ = ab
	bK = an
aL:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(N == 11) != 0 {
		goto aM
	}
aN:
	C = k
	U = bI
	V = B
	n = l
	W = bJ
	X = j
	Y = N
	Z = bK
	D = O
	I = P
	Q = G
b:
	fF = m.G1
	if fF == 0 {
		goto aO
	}
	db = V
	bL = I
aP:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(Y == 12) != 0 {
		goto aQ
	}
	dh = n
aR:
	gk = m.G1
	if gk == 0 {
		goto aS
	}
aT:
	aN = D
	aO = bL
f:
	gm = m.G1
	if gm == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 40
	do = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(J)))
	dq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+20))
	du = *(*int32)(unsafe.Add(a, uint32(J)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(J)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d = dp
	bT = dy
	e = dq
	bU = dr
	a8 = ds
	ap = dt
	ag = du
	bV = dv
	bW = dw
	bX = dx
	goto v
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = y
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(R)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(R)+36)) = x
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 40
	m.StepsLeft = b
	return 0
w:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	i = dF
	goto x
y:
	dH = m.G0
	bY = dH - 16
	m.G0 = bY
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(a9)+24))
	*(*int32)(unsafe.Add(a, uint32(a9)+24)) = dI | 64
	bZ = 0
	ba = base.B2i32(e == bZ)
	c = a9
	f = bY
	g = bZ
	goto z
A:
	if ba != 0 {
		aN = f
		aO = g
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dL + 1
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	ah = base.B2i32(dM == 0)
	h = dK
	goto B
C:
	b0 = dN
	goto D
E:
	dO = m.G1
	b1 = 0
	if base.B2i32(dO == b1)|base.B2i32(i == b1) != 0 {
		goto aV
	}
aW:
	dQ = m.G1
	if dQ == 0 {
		goto aX
	}
	goto F
aV:
	b2 = 0
	m.StepsLeft = b - 1
	Fn2819(m, d, e, b2)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		o = d
		p = ah
		q = e
		r = c
		s = a8
		t = ap
		u = ag
		v = f
		w = g
		x = h
		y = b2
		goto a
	}
	goto aW
aX:
	aN = f
	aO = 1
	goto f
G:
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = dS
	goto H
I:
	b3 = dT
	goto J
K:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(i == 1) != 0 {
		goto aY
	}
aZ:
	dW = m.G1
	if dW == 0 {
		C = d
		U = ah
		V = e
		n = c
		W = E
		X = ap
		Y = i
		Z = ag
		D = f
		I = g
		Q = h
		goto b
	}
	goto L
aY:
	m.StepsLeft = b - 1
	Fn2819(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	dV = m.G1
	if dV == b4 {
		o = d
		p = ah
		q = e
		r = c
		s = E
		t = ap
		u = ag
		v = f
		w = g
		x = h
		y = b4
		goto a
	}
	goto aZ
M:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = b5
	aP = base.B2i32(b5 == 0)
	goto N
O:
	if aP != 0 {
		cD = ai
		bn = E
		bo = aP
		bp = ag
		goto az
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aQ = b6
	aq = base.B2i32(b6&223 != 67)
	goto P
Q:
	if aq != 0 {
		bm = ai
		aj = E
		af = aQ
		ak = aq
		goto k
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+1)))
	d0 = base.B2i32(b7&223 != 82)
	if b7&223 != 82 {
		bm = d0
		aj = E
		af = aQ
		ak = aq
		goto k
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(h)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	bb = b8
	F = d1
	ar = base.B2i32(9 < uint32((b8-48)&255))
	goto R
S:
	if ar != 0 {
		cc = E
		cd = ar
		goto n
	}
	b9 = bb
	aR = E + 1
	ca = ar
	di = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = di*10 + base.I64_extend_i32_u(b9)&255 - 48
	if 4294967295 < uint64(bR) {
		cc = aR
		cd = ca
		goto n
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	d3 = base.B2i32(246 <= uint32((aS-58)&255))
	if 246 <= uint32((aS-58)&255) {
		b9 = aS
		aR = aR + 1
		ca = d3
		di = bR
		goto a0
	}
	aT = base.I32_wrap_i64(bR)
	cb = aS & 255
	if cb != 0 {
		goto a1
	}
	ad = aT
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ad
	if cb != 0 {
		bd = aT
		be = ad
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aU = base.B2i32(uint32(aT) <= uint32(as))
	if uint32(aT) <= uint32(as) {
		at = as
		au = aU
		av = ad
		goto e
	}
	d4 = base.B2i32(as == 0)
	if as == 0 {
		at = d4
		au = aU
		av = ad
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if bc != 0 {
		cg = bc
		ch = aU
		ci = ad
		goto p
	}
	at = bc
	au = aU
	av = ad
	goto e
p:
	bf = cg
	bg = ch
	bh = ci
	goto T
o:
	ce = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		at = cf
		au = bd
		av = be
		goto e
	}
	cg = cf
	ch = bd
	ci = be
	goto p
n:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 0
	bd = cc
	be = cd
	goto o
a1:
	ad = 0
	goto a2
U:
	m.StepsLeft = b - 1
	Fn2819(m, d, e, 25274624)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = d
		p = bf
		q = e
		r = c
		s = bg
		t = F
		u = bh
		v = f
		w = g
		x = h
		y = 2
		goto a
	}
	goto V
W:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	d9 = d8 & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+202)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = ea
	aW = f + 12
	K = f + 8
	goto X
Y:
	cj = 0
	m.StepsLeft = b - 1
	ec = Fn2502(m, c, aV, -1, cj, cj, aW, K)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		o = d
		p = aV
		q = e
		r = c
		s = aW
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 3
		goto a
	}
	ck = ec
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(c)+200)) = uint8(F)
	cl = *(*int32)(unsafe.Add(a, uint32(c)+64))
	z = cl
	aX = base.B2i32(cl == 0)
	goto ab
ac:
	if aX != 0 {
		cA = z
		aY = aX
		goto ap
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+202)))
	cm = eg & 1
	if cm != 0 {
		ae = z
		S = cm
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if eh < z {
		goto a3
	}
a4:
	L = z - 7
	goto ad
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	goto a4
ae:
	switch L {
	case 0:
	default:
		goto ai
	case 2:
		ae = z
		S = L
		goto c
	}
	goto af
ag:
	cn = 0
	ek = m.G1
	if ek == 2 {
		goto a5
	}
	A = c
	cp = cn
a6:
	er = m.G1
	if er == 2 {
		goto a7
	}
	cq = cn
a8:
	ey = m.G1
	if ey == 0 {
		goto a9
	}
	bi = cp
ba:
	eE = m.G1
	ct = 0
	if base.B2i32(eE == ct)|base.B2i32(cq == ct) != 0 {
		goto bb
	}
bc:
	eG = m.G1
	if eG == 0 {
		goto bd
	}
d:
	eR = m.G1
	if eR == 1 {
		o = d
		p = z
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 4
		goto a
	}
	goto ah
a5:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(co)))
	eq = *(*int32)(unsafe.Add(a, uint32(co)+4))
	A = ep
	cp = eq
	goto a6
be:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = cu
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = A
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bi
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	goto d
a7:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	cq = ex
	goto a8
a9:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(A)+83)))
	if ez != 0 {
		goto d
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+84)))
	if eA != 0 {
		goto d
	}
	eB = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+83)) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(A)+220))
	if 0 < eC {
		goto bf
	}
bg:
	cr = 0
	*(*uint16)(unsafe.Add(a, uint32(A)+332)) = uint16(cr)
	eD = *(*int32)(unsafe.Add(a, uint32(A)+328))
	*(*int32)(unsafe.Add(a, uint32(A)+328)) = eD + 1
	cs = *(*int32)(unsafe.Add(a, uint32(A)+288))
	if cs == cr {
		goto d
	}
	bi = cs
	goto ba
bf:
	*(*int32)(unsafe.Add(a, uint32(A)+320)) = 1
	goto bg
bb:
	cu = 0
	m.StepsLeft = b - 1
	Fn2311(m, bi, 25167726, cu)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto be
	}
	goto bc
bd:
	cv = *(*int32)(unsafe.Add(a, uint32(A)+288))
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = 7
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+164))
	if cw == 0 {
		goto d
	}
	aw = cw
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 7
	eH = *(*int32)(unsafe.Add(a, uint32(aw)+40))
	*(*int32)(unsafe.Add(a, uint32(aw)+40)) = eH + 1
	cx = *(*int32)(unsafe.Add(a, uint32(aw)+164))
	if cx != 0 {
		aw = cx
		goto bh
	}
	goto d
aj:
	cz = base.B2i32(z&255 == 6)
	if z&255 == 6 {
		ae = cz
		S = L
		goto c
	}
	bj = cz
	goto ak
al:
	m.StepsLeft = b - 1
	eV = Fn2322(m, c)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		o = d
		p = bj
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 5
		goto a
	}
	ax = eV
	goto am
an:
	m.StepsLeft = b - 1
	Fn2819(m, d, e, ax)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		o = d
		p = ax
		q = e
		r = c
		s = L
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 6
		goto a
	}
	goto ao
aq:
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(e1))))
	cC = base.B2i32(cB == 0)
	if cB == 0 {
		ae = cC
		S = aY
		goto c
	}
	bk = cC
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2819(m, d, e, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		o = d
		p = bk
		q = e
		r = c
		s = aY
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 7
		goto a
	}
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 28466240
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aZ = e5
	goto av
aw:
	m.StepsLeft = b - 1
	e7 = Fn2305(m, aZ)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		o = d
		p = aZ
		q = e
		r = c
		s = S
		t = F
		u = K
		v = f
		w = g
		x = h
		y = 8
		goto a
	}
	bl = e7
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		al = d
		ay = a0
		am = e
		az = c
		aA = aj
		aB = af
		aC = i
		aD = ak
		aE = f
		aF = g
		aG = h
		goto l
	}
	if af != 0 {
		al = d
		ay = a0
		am = e
		az = c
		aA = aj
		aB = af
		aC = i
		aD = ak
		aE = f
		aF = g
		aG = h
		goto l
	}
	k = d
	aa = a0
	B = e
	l = c
	ab = aj
	br = af
	N = i
	an = ak
	O = f
	P = g
	G = h
	goto m
aA:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bq != 0 {
		k = d
		aa = bq
		B = e
		l = c
		ab = bn
		br = bo
		N = i
		an = bp
		O = f
		P = g
		G = h
		goto m
	}
	cE = bq
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2819(m, al, am, 0)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		o = al
		p = ay
		q = am
		r = az
		s = aA
		t = aB
		u = aD
		v = aE
		w = aF
		x = aG
		y = 9
		goto a
	}
	goto aD
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(fg+G<<4)))
	cF = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if cF < cG {
		goto bi
	}
bj:
	c4 = 0
bk:
	j = c4
	goto aF
bi:
	fh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = cF
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = base.B2i32(uint32(aH) < 2)
	cI = fh + (aH^cH)<<4
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if bs == 0 {
		goto h
	}
	fi = *(*int32)(unsafe.Add(a, uint32(cI)))
	bt = fi
	bu = bs
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if bv == cJ {
		goto bn
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+uint32(_consts[20]))))
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(cJ)+uint32(_consts[20]))))
	if fj != fk {
		goto bo
	}
bp:
	cK = 1
	bt = bt + cK
	bu = bu + cK
	goto bm
i:
	c3 = aH + 1
	if c3 != cG {
		aH = c3
		goto bl
	}
	goto bj
h:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cM == 0 {
		goto bq
	}
	cN = cM
	bx = aa + 1
	cO = 0
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = (cO + cN&223) * -1640531535
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if cQ != 0 {
		cN = cQ
		bx = bx + 1
		cO = cP
		goto br
	}
	by = cP
bs:
	cR = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	if cR != 0 {
		goto bt
	}
	cT = a1 + 28
	cU = a1 + 32
bu:
	cV = 28480884
	cW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if cW == 0 {
		bC = cV
		goto j
	}
	cX = cU
	cY = cW
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	fp = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if by != fp {
		goto q
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	bz = fq
	bA = aa
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if bB == cZ {
		goto bx
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[20]))))
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+uint32(_consts[20]))))
	if fr != fs {
		goto q
	}
by:
	c0 = 1
	bz = bz + c0
	bA = bA + c0
	goto bw
bo:
	if cH != aH {
		goto i
	}
	a2 = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[21]))))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a2+bs))))
	if bw == cL {
		goto bA
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+uint32(_consts[20]))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+uint32(_consts[20]))))
	if fl != fm {
		goto i
	}
bB:
	a2 = a2 + 1
	goto bz
bn:
	if bv != 0 {
		goto bp
	}
	goto h
bA:
	if bw != 0 {
		goto bB
	}
	goto h
bq:
	by = 0
	goto bs
bt:
	fn = *(*int32)(unsafe.Add(a, uint32(a1)+24))
	fo = base.I32_rem_u_s(by, fn)
	cS = cR + fo<<3
	cT = cS
	cU = cS + 4
	goto bu
j:
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if c2 != 0 {
		c4 = c2
		goto bk
	}
	goto i
bC:
	bC = cV
	goto j
q:
	c1 = cY - 1
	if c1 != 0 {
		cX = a3
		cY = c1
		goto bv
	}
	goto bC
bx:
	if bB != 0 {
		goto by
	}
	bC = a3
	goto j
aG:
	c5 = ft
	goto aH
aI:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(N == 10) != 0 {
		goto bD
	}
bE:
	fw = m.G1
	if fw == 0 {
		C = k
		U = aa
		V = B
		n = l
		W = ab
		X = j
		Y = N
		Z = an
		D = O
		I = P
		Q = G
		goto b
	}
	goto aJ
bD:
	m.StepsLeft = b - 1
	Fn2819(m, k, B, 25171496)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = k
		p = aa
		q = B
		r = l
		s = ab
		t = j
		u = an
		v = O
		w = P
		x = G
		y = 10
		goto a
	}
	goto bE
aK:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 9 < uint32((bD-48)&255) {
		c6 = bD
		c7 = ab
		goto r
	}
	bE = bD
	a4 = ab + 1
	dj = 0
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = dj*10 + base.I64_extend_i32_u(bE)&255 - 48
	if 4294967295 < uint64(bS) {
		c6 = bE
		c7 = a4
		goto r
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if 246 <= uint32((bF-58)&255) {
		bE = bF
		a4 = a4 + 1
		dj = bS
		goto bF
	}
	T = base.I32_wrap_i64(bS)
	aI = bF & 255
	if aI != 0 {
		goto bG
	}
	H = T
bH:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = H
	if aI != 0 {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	if uint32(H) < 2 {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if uint32(fy) < uint32(T) {
		aJ = aI
		aK = H
		aL = T
		goto g
	}
	fz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	if bG == 0 {
		C = k
		U = bG
		V = B
		n = l
		W = H
		X = j
		Y = N
		Z = T
		D = O
		I = P
		Q = G
		goto b
	}
	ao = bG
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao != j {
		goto bJ
	}
bK:
	bH = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if bH != 0 {
		ao = bH
		goto bI
	}
	C = k
	U = bH
	V = B
	n = l
	W = H
	X = j
	Y = N
	Z = T
	D = O
	I = P
	Q = G
	goto b
s:
	bI = c8
	bJ = c9
	bK = da
	goto aL
g:
	fC = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if fC == 0 {
		C = k
		U = aJ
		V = B
		n = l
		W = aK
		X = j
		Y = N
		Z = aL
		D = O
		I = P
		Q = G
		goto b
	}
	c8 = aJ
	c9 = aK
	da = aL
	goto s
r:
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	aJ = c6
	aK = c7
	aL = an
	goto g
bG:
	H = 0
	goto bH
bL:
	fB = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	if fB != 0 {
		c8 = ao
		c9 = H
		da = T
		goto s
	}
	C = k
	U = ao
	V = B
	n = l
	W = H
	X = j
	Y = N
	Z = T
	D = O
	I = P
	Q = G
	goto b
bJ:
	fA = *(*int32)(unsafe.Add(a, uint32(ao)+44))
	if H == fA {
		goto bL
	}
	goto bK
aM:
	m.StepsLeft = b - 1
	Fn2819(m, k, B, 25274624)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = k
		p = bI
		q = B
		r = l
		s = bJ
		t = j
		u = bK
		v = O
		w = P
		x = G
		y = 11
		goto a
	}
	goto aN
aO:
	fG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	if fH != 0 {
		aN = D
		aO = I
		goto f
	}
	fI = *(*int32)(unsafe.Add(a, uint32(n)+180))
	fJ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(fJ+Q<<4)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(a5)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(a5)+44))
	if uint32(fK+fL+fM) <= uint32(fI) {
		aN = D
		aO = I
		goto f
	}
	db = a5
	bL = 1
	goto aP
aQ:
	bM = 0
	fO = m.G1
	if fO == 2 {
		goto bM
	}
	bN = n
	bO = 25191179
	aM = bM
	dc = bM
bN:
	fX = m.G1
	if fX == 2 {
		goto bO
	}
	dd = bM
bP:
	f4 = m.G1
	if f4 == 0 {
		goto bQ
	}
	bQ = dc
bR:
	f6 = m.G1
	de = 0
	if base.B2i32(f6 == de)|base.B2i32(dd == de) != 0 {
		goto bS
	}
	df = aM
bT:
	f9 = m.G1
	if f9 == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gj = m.G1
	if gj == 1 {
		o = C
		p = U
		q = db
		r = n
		s = W
		t = X
		u = Z
		v = D
		w = bL
		x = Q
		y = 12
		goto a
	}
	dh = dg
	goto aR
bM:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 16
	fS = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(a6)))
	fU = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	bN = fT
	bO = fU
	aM = fV
	dc = fW
	goto bN
bV:
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = 0
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 4
	gf = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = bN
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bQ
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 16
	dg = 0
	goto t
bO:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	dd = f3
	goto bP
bQ:
	f5 = m.G0
	bP = f5 - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aM
	bQ = bP
	goto bR
bS:
	m.StepsLeft = b - 1
	f7 = Fn2329(m, bN, bO, aM)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		goto bV
	}
	df = f7
	goto bT
bU:
	m.G0 = bQ + 16
	dg = df
	goto t
aS:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 1
	gl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(gl))) = dh
	goto aT
aU:
	m.G0 = aN + 16
	m.StepsLeft = b
	return aO
}
func Fn2759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, di, dj, dk, dl, dm, y, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var c, o, C, a3, am, b0, b1, b2, t, dw, dx, dy, dz, dA, dB, dC int32
	var e, dD, dE, b3, a4, dF, dG, W, p, u, dH, an, dI, b4, dJ, dK int32
	var a5, dL, P, dM, dN, dO, dP, dQ, H, dR, dS, dT, dU, dV, dW, dX int32
	var D, E, a6, b5, b6, b7, a7, dY, dZ, d0, d1, d2, d3, d4, a8, d5 int32
	var a9, d6, b8, ao, ap, ba, d7, b9, Q, bb, ca, d8, bc, d9, cb, cc int32
	var X, aq, ea, cd, ce, eb, ec, Y, ed, bd, be, bf, ee, bg, cf, ar int32
	var bh, bi, ef, eg, cg, eh, bj, Z, ei, ej, ek, el, bk, bl, bm, em int32
	var en, ch, eo, ci, cj, ep, ck, cl, cm, cn, eq, er, es, et, eu, ev int32
	var I, ew, ex, ey, co, cp, ez, as, eA, cq, eB, at, au, av, eC, eD int32
	var eE, aw, eF, ax, J, eG, eH, cr, cs, eI, bn, v, ay, eJ, ct, eK int32
	var eL, eM, cu, cv, cw, aa, d, eN, eO, eP, az, aA, eQ, eR, eS, w int32
	var eT, ab, eU, cx, cy, ac, cz, eV, eW, aB, aC, eX, eY, eZ, e0, K int32
	var q, cA, e1, cB, e2, L, aD, e3, ad, cC, e4, cD, e5, e6, cE, cF int32
	var cG, e7, cH, e8, aE, aF, x, e9, fa, fb, aG, fc, aH, N, fd, fe int32
	var bo, cI, bp, z, ff, cJ, cK, fg, fh, R, fi, fj, fk, fl, fm, fn int32
	var fo, fp, aI, fq, fr, fs, ft, fu, fv, fw, cL, fx, ae, fy, aJ, fz int32
	var fA, bq, fB, cM, fC, fD, fE, fF, fG, fH, cN, fI, fJ, fK, fL, fM int32
	var fN, fO, aK, fP, fQ, fR, aL, fS, fT, r, fU, fV, aM, fW, br, fX int32
	var fY, fZ, f0, f1, bs, f2, f3, f4, A, cO, cP, f5, f6, f7, f8, f9 int32
	var ga, gb, aN, gc, gd, ge, aO, S, gf, cQ, cR, cS, cT, bt, bu, gg int32
	var cU, gh, gi, bv, gj, T, bw, F, gk, gl, aP, gm, gn, cV, gp, aQ int32
	var cW, cX, gq, gr, cY, gs, bx, gt, by, gu, gv, gw, cZ, c0, gx, bz int32
	var bA, bB, bC, gy, gz, gA, gB, gC, gD, bD, gE, gF, gG, af, gH, ag int32
	var gI, c1, c2, aR, bE, gJ, gK, gL, gM, gN, gO, gP, gQ, aS, gR, gS int32
	var gT, gU, gV, gW, gX, c3, gY, ah, gZ, aT, g0, g1, bF, g2, c4, g3 int32
	var g4, g5, g6, g7, g8, c5, g9, ha, hb, hc, hd, he, hf, c6, c7, hg int32
	var hh, hi, aU, ai, hj, hk, hl, aj, hm, hn, ho, hp, hq, hr, hs, ht int32
	var aV, hu, hv, hw, hx, hy, hz, hA, c8, hB, ak, hC, aW, hD, hE, bG int32
	var hF, c9, hG, hH, hI, hJ, hK, hL, da, hM, hN, hO, hP, hQ, hR, hS int32
	var bH, bI, bJ, bK, aX, hT, hU, hV, bL, db, U, dc, V, dd, de, hW int32
	var hX, df, hY, dg, bM, bN, bO, hZ, aY, bP, bQ, bR, bS, bT, h0, h1 int32
	var h2, bU, h3, dh, bV, bW, O, bX, bY, h4, h5, h6, aZ, a0, h7, h8 int32
	var h9, a1, ia, al, ib, a2, ic, id, bZ, ie, ig, s, ih, f, g, h int32
	var i, j, k, l, n, ii, ij, ik, il, im, in, B, io, ip, iq int32
	G = 0
	di = m.G1
	if di == 2 {
		goto p
	}
	c = l0
	o = l1
	C = l2
	a3 = G
	am = G
	b0 = G
	b1 = G
	b2 = G
	t = G
q:
	dw = m.G1
	if dw == 2 {
		goto r
	}
	e = G
s:
	dD = m.G1
	if dD == 0 {
		goto t
	}
	W = b0
	p = b1
	u = b2
u:
	dH = m.G1
	if dH == 0 {
		goto v
	}
	an = a3
w:
	dI = m.G1
	b4 = 0
	if base.B2i32(dI == b4)|base.B2i32(e == b4) != 0 {
		goto x
	}
y:
	dK = m.G1
	if dK == 0 {
		s = an
		goto b
	}
	a5 = an
z:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	as = a5
B:
	eA = m.G1
	if eA == 0 {
		goto C
	}
	at = as
	au = am
	av = W
D:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aw = at
F:
	eF = m.G1
	if eF == 0 {
		goto G
	}
	bn = aw
	v = au
	ay = av
H:
	eJ = m.G1
	if eJ == 0 {
		goto I
	}
	aa = bn
	d = ay
J:
	eN = m.G1
	if eN == 0 {
		goto K
	}
	az = o
	aA = C
L:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	w = aa
N:
	eT = m.G1
	if eT == 0 {
		goto O
	}
	aB = az
	aC = aA
P:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	eZ = m.G1
	if eZ == 0 {
		goto S
	}
	K = aB
	q = aC
	cA = w
T:
	e1 = m.G1
	if e1 == 0 {
		goto U
	}
	L = cA
	aD = v
V:
	e3 = m.G1
	if e3|aD == 0 {
		goto W
	}
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	cE = L
	cF = aD
	cG = t
Z:
	e7 = m.G1
	if e7 == 0 {
		goto aa
	}
	aE = cE
	aF = cF
	x = cG
ab:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 6) != 0 {
		goto ac
	}
	aG = aE
ad:
	fc = m.G1
	if fc == 0 {
		goto ae
	}
	bp = aG
	z = aF
af:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	R = bp
ah:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	fO = m.G1
	if fO == 0 {
		goto ak
	}
	aK = K
al:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(e == 9) != 0 {
		goto am
	}
	aL = R
an:
	fS = m.G1
	if fS == 0 {
		goto ao
	}
	r = aK
ap:
	fU = m.G1
	if fU == 0 {
		goto aq
	}
	aM = aL
ar:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
	ag = aM
at:
	gI = m.G1
	if gI == 0 {
		goto au
	}
	c2 = z
av:
	aR = ag
	bE = c2
aw:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(e == 11) != 0 {
		goto ax
	}
ay:
	hf = m.G1
	if hf == 0 {
		s = aR
		goto b
	}
	c6 = aR
	c7 = bE
az:
	hg = m.G1
	if hg == 0 {
		goto aA
	}
	aU = c6
	ai = c7
aB:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 12) != 0 {
		goto aC
	}
	aj = aU
aD:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	hS = m.G1
	if hS == 0 {
		goto aG
	}
aH:
	bH = r
	bI = q
	bJ = aj
	bK = ai
	aX = x
h:
	hT = m.G1
	if hT == 0 {
		goto aI
	}
	aY = bH
	bP = bI
	bQ = bJ
	bR = bK
	bS = d
	bT = aX
aJ:
	h0 = m.G1
	if base.B2i32(h0 == 0)|base.B2i32(e == 14) != 0 {
		goto aK
	}
	bU = bQ
aL:
	h3 = m.G1
	if h3 == 0 {
		s = bU
		goto b
	}
	dh = aY
	bV = bP
	bW = bU
	O = bR
	bX = bS
	bY = bT
aM:
	h4 = m.G1
	if h4 == 0 {
		goto aN
	}
	aZ = c
	a0 = dh
aO:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(e == 15) != 0 {
		goto aP
	}
	a1 = bW
aQ:
	ia = m.G1
	if ia == 0 {
		goto aR
	}
	bZ = aZ
aS:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(e == 16) != 0 {
		goto aT
	}
aU:
	s = a1
b:
	ih = m.G1
	if ih == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 36
	dm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	do = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ds = *(*int32)(unsafe.Add(a, uint32(y)+24))
	dt = *(*int32)(unsafe.Add(a, uint32(y)+28))
	du = *(*int32)(unsafe.Add(a, uint32(y)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = dn
	o = dv
	C = do
	a3 = dp
	am = dq
	b0 = dr
	b1 = ds
	b2 = dt
	t = du
	goto q
a:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = n
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = l
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 36
	m.StepsLeft = b
	return 0
r:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	e = dC
	goto s
t:
	dE = m.G0
	b3 = dE - 32
	m.G0 = b3
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(a4)+48))
	W = base.B2i32(uint32(o) <= uint32(dG))
	p = b3
	u = a4
	goto u
v:
	if W != 0 {
		a5 = a3
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 84548
	*(*int32)(unsafe.Add(a, uint32(p))) = 25227828
	an = 11
	goto w
x:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, p)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		f = c
		g = o
		h = C
		i = an
		j = am
		k = W
		l = t
		n = 0
		goto a
	}
	goto y
A:
	P = 0
	dM = m.G1
	if dM == 2 {
		goto aW
	}
	D = c
	E = o
	a6 = P
	b5 = P
	b6 = P
	b7 = P
	a7 = P
aX:
	dY = m.G1
	if dY == 2 {
		goto aY
	}
	a8 = P
aZ:
	d5 = m.G1
	if d5 == 0 {
		goto a0
	}
	ao = b5
	ap = b6
	ba = b7
a1:
	d7 = m.G1
	if d7 == 0 {
		goto a2
	}
	b9 = ao
a3:
	Q = b9
	bb = ap
	ca = a7
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = m.G1
	if d8 != 0 {
		goto a5
	}
	bc = base.B2i32(E == 0)
a6:
	d9 = m.G1
	if bc|d9 == 0 {
		goto a7
	}
	X = bb
	aq = bc
a8:
	ea = m.G1
	cd = 0
	if base.B2i32(ea == cd)|base.B2i32(a8 == cd) != 0 {
		goto a9
	}
	Y = Q
ba:
	ed = m.G1
	if ed == 0 {
		goto bb
	}
	bd = Y
	be = X
	bf = aq
bc:
	ee = m.G1
	if ee == 0 {
		goto bd
	}
	cf = bd
be:
	ar = cf
	bh = be
	bi = bf
i:
	ef = m.G1
	if ef == 0 {
		goto bf
	}
	bm = ar
bg:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(a8 == 1) != 0 {
		goto bh
	}
	ci = bm
bi:
	cj = ci
bj:
	ep = m.G1
	if ep == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cp = 1
	ez = m.G1
	if ez == cp {
		f = c
		g = o
		h = C
		i = a5
		j = am
		k = W
		l = t
		n = cp
		goto a
	}
	as = co
	goto B
aW:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 28
	dQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(H)))
	dS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dV = *(*int32)(unsafe.Add(a, uint32(H)+20))
	dW = *(*int32)(unsafe.Add(a, uint32(H)+24))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+4))
	D = dR
	E = dX
	a6 = dS
	b5 = dT
	b6 = dU
	b7 = dV
	a7 = dW
	goto aX
k:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = cn
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(I))) = D
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = cl
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = ba
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = cm
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 28
	co = 0
	goto j
aY:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	a8 = d4
	goto aZ
a0:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = d6
	b8 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ao = base.B2i32(b8 == 0)
	ap = b8
	ba = a9
	goto a1
a2:
	if ao != 0 {
		ar = ao
		bh = ap
		bi = a7
		goto i
	}
	b9 = ap
	goto a3
a5:
	bc = ca
	goto a6
a7:
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+64))
	cc = base.B2i32(cb != E)
	if cb != E {
		bd = Q
		be = bb
		bf = cc
		goto bc
	}
	X = Q
	aq = cc
	goto a8
a9:
	ce = 0
	m.StepsLeft = b - 1
	eb = Fn2367(m, X, E, ce)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		ck = Q
		cl = X
		cm = aq
		cn = ce
		goto k
	}
	Y = eb
	goto ba
bb:
	if Y != 0 {
		cj = Y
		goto bj
	}
	ar = Y
	bh = X
	bi = aq
	goto i
bd:
	bg = *(*int32)(unsafe.Add(a, uint32(bd)+24))
	if bg != 0 {
		Q = bg
		bb = be
		ca = bf
		goto a4
	}
	cf = bg
	goto be
bf:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(D)+11)))
	if eg == 0 {
		bl = ar
		goto l
	}
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(cg)
	eh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	if bj == cg {
		bl = bj
		goto l
	}
	Z = bj
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if ei&16 == 0 {
		goto m
	}
	ej = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+11)) = uint8(ej)
	ek = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	if ek != E {
		goto m
	}
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(el)
m:
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if bk != 0 {
		Z = bk
		goto bl
	}
	bl = bk
l:
	bm = bl
	goto bg
bh:
	m.StepsLeft = b - 1
	en = Fn2799(m, ba, E, 0, a6)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eo = m.G1
	if eo == ch {
		ck = bm
		cl = bh
		cm = bi
		cn = ch
		goto k
	}
	ci = en
	goto bi
bk:
	co = cj
	goto j
C:
	if as != 0 {
		s = as
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	eB = *(*int32)(unsafe.Add(a, uint32(cq)+220))
	at = cq
	au = eB
	av = p + 28
	goto D
E:
	m.StepsLeft = b - 1
	eD = m.T0[au].(func(*base.Module, int32, int32, int32, int32) int32)(m, at, o, av, 0)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		f = c
		g = o
		h = C
		i = at
		j = au
		k = av
		l = t
		n = 2
		goto a
	}
	aw = eD
	goto F
G:
	if aw != 0 {
		s = aw
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+28))
	J = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if o != eG {
		goto bm
	}
bn:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = cs
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+17)))
	bn = ax
	v = J
	ay = base.B2i32(eI == cs)
	goto H
bm:
	*(*int32)(unsafe.Add(a, uint32(J)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = o
	eH = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+56)) = eH
	if o == 1 {
		goto bo
	}
	cr = 0
bp:
	*(*uint8)(unsafe.Add(a, uint32(J)+9)) = uint8(cr)
	goto bn
bo:
	cr = 100
	goto bp
I:
	if ay != 0 {
		dh = o
		bV = C
		bW = bn
		O = v
		bX = ay
		bY = t
		goto aM
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ct)+4)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+56))
	cu = *(*int32)(unsafe.Add(a, uint32(eM+52)))
	cv = 16711935
	cw = base.I32_rotr(cu&cv, int32(8)) | base.I32_rotr(cu, int32(24))&cv
	aa = base.B2i32(cw != o)
	d = cw
	goto J
K:
	if aa != 0 {
		K = o
		q = C
		cA = aa
		goto T
	}
	eO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(v)+52))
	az = eP
	aA = eO
	goto L
M:
	m.StepsLeft = b - 1
	eR = Fn2817(m, az, v, aA)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		f = c
		g = az
		h = aA
		i = aa
		j = v
		k = d
		l = t
		n = 3
		goto a
	}
	w = eR
	goto N
O:
	ab = *(*int32)(unsafe.Add(a, uint32(v)+72))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	cx = 0
	cy = base.B2i32(eU&32 == cx)
	if cy != cx {
		aB = ab
		aC = cy
		goto P
	}
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+144))
	*(*int32)(unsafe.Add(a, uint32(ac)+144)) = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = cz
	eV = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	*(*int32)(unsafe.Add(a, uint32(ac)+128)) = eV - 1
	eW = base.B2i32(w == 0)
	if w == 0 {
		bH = eW
		bI = ac
		bJ = w
		bK = cz
		aX = t
		goto h
	}
	s = w
	goto b
Q:
	m.StepsLeft = b - 1
	Fn2304(m, aB)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		f = c
		g = aB
		h = aC
		i = w
		j = v
		k = d
		l = t
		n = 4
		goto a
	}
	goto R
S:
	e0 = base.B2i32(w == 0)
	if w == 0 {
		bH = e0
		bI = aC
		bJ = w
		bK = v
		aX = t
		goto h
	}
	s = w
	goto b
U:
	cB = *(*int32)(unsafe.Add(a, uint32(v)+72))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+28)))
	L = cB
	aD = base.B2i32(e2&32 == 0)
	goto V
W:
	ad = *(*int32)(unsafe.Add(a, uint32(L)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+144))
	*(*int32)(unsafe.Add(a, uint32(ad)+144)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = cC
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+128))
	cD = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(ad)+128)) = cD
	cE = cD
	cF = ad
	cG = cC
	goto Z
X:
	m.StepsLeft = b - 1
	Fn2304(m, L)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		f = c
		g = K
		h = q
		i = L
		j = aD
		k = d
		l = t
		n = 5
		goto a
	}
	goto Y
aa:
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	e8 = *(*int32)(unsafe.Add(a, uint32(cH)+220))
	aE = cH
	aF = p + 28
	x = e8
	goto ab
ac:
	m.StepsLeft = b - 1
	fa = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, aE, d, aF, 0)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = c
		g = K
		h = q
		i = aE
		j = aF
		k = d
		l = x
		n = 6
		goto a
	}
	aG = fa
	goto ad
ae:
	if aG != 0 {
		s = aG
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(p)+28))
	N = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if d != fd {
		goto bq
	}
	cI = aH
br:
	bp = cI
	z = N
	goto af
bq:
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = d
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = fe
	if d == 1 {
		goto bs
	}
	bo = 0
bt:
	*(*uint8)(unsafe.Add(a, uint32(N)+9)) = uint8(bo)
	cI = bo
	goto br
bs:
	bo = 100
	goto bt
ag:
	cJ = 1
	cK = 0
	m.StepsLeft = b - 1
	fg = Fn2687(m, u, z, cJ, cK, K, cK)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == cJ {
		f = c
		g = K
		h = q
		i = bp
		j = z
		k = d
		l = x
		n = 7
		goto a
	}
	R = fg
	goto ah
ai:
	fj = m.G1
	if fj == 2 {
		goto bu
	}
	aI = z
bv:
	fq = m.G1
	if fq == 2 {
		goto bw
	}
	cL = 0
bx:
	fx = m.G1
	if fx == 0 {
		goto by
	}
	bq = aI
bz:
	fB = m.G1
	cM = 0
	if base.B2i32(fB == cM)|base.B2i32(cL == cM) != 0 {
		goto bA
	}
d:
	fN = m.G1
	if fN == 1 {
		f = c
		g = K
		h = q
		i = R
		j = z
		k = d
		l = x
		n = 8
		goto a
	}
	goto aj
bu:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	aI = fp
	goto bv
bB:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cN = 4
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + cN
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bq
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + cN
	goto d
bw:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	cL = fw
	goto bx
by:
	if aI == 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aI)+72))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	if fy&32 == 0 {
		bq = ae
		goto bz
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(aJ)+144))
	*(*int32)(unsafe.Add(a, uint32(aJ)+144)) = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aJ)+128))
	*(*int32)(unsafe.Add(a, uint32(aJ)+128)) = fA - 1
	goto d
bA:
	m.StepsLeft = b - 1
	Fn2304(m, bq)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		goto bB
	}
	goto d
ak:
	if R != 0 {
		s = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	aK = p + 24
	goto al
am:
	m.StepsLeft = b - 1
	fQ = Fn2640(m, u, d, aK, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		f = c
		g = aK
		h = q
		i = R
		j = z
		k = d
		l = x
		n = 9
		goto a
	}
	aL = fQ
	goto an
ao:
	fT = *(*int32)(unsafe.Add(a, uint32(p)+24))
	r = fT
	goto ap
aq:
	if aL != 0 {
		aR = aL
		bE = z
		goto aw
	}
	fV = *(*int32)(unsafe.Add(a, uint32(r)+72))
	aM = fV
	goto ar
as:
	br = 0
	fX = m.G1
	if fX == 2 {
		goto bC
	}
	A = aM
	cO = br
	cP = br
bD:
	f5 = m.G1
	if f5 == 2 {
		goto bE
	}
	aN = br
bF:
	gc = m.G1
	if gc == 0 {
		goto bG
	}
	aO = cO
	S = cP
bH:
	gf = m.G1
	if gf == 0 {
		goto bI
	}
	bt = aO
	bu = S
bJ:
	gg = m.G1
	cU = 0
	if base.B2i32(gg == cU)|base.B2i32(aN == cU) != 0 {
		goto bK
	}
	bv = A
bL:
	gj = m.G1
	if gj == 0 {
		goto bM
	}
	T = bv
	bw = bt
	F = bu
n:
	gk = m.G1
	if gk == 0 {
		goto bN
	}
	aP = bw
bO:
	gm = m.G1
	gn = m.G1
	if gn != 0 {
		goto bP
	}
	if aP != 0 {
		c0 = aP
		goto bQ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(F)+156))
	gp = *(*int32)(unsafe.Add(a, uint32(F)+168))
	aQ = cV
	cW = base.B2i32(uint32(cV) <= uint32(gp))
bR:
	if cW != 0 {
		goto bS
	}
	cX = 1
bT:
	if cX != 0 {
		goto bU
	}
	by = T
bV:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(aN == 2) != 0 {
		goto bW
	}
	cZ = aQ
bX:
	c0 = cZ
bQ:
	gx = m.G1
	if gx == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	gH = m.G1
	if gH == 1 {
		f = c
		g = r
		h = q
		i = aM
		j = z
		k = d
		l = x
		n = 10
		goto a
	}
	ag = af
	goto at
bC:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	A = f2
	cO = f3
	cP = f4
	goto bD
g:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = bC
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bz
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bB
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 12
	af = 0
	goto c
bE:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	aN = gb
	goto bF
bG:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+28)))
	ge = *(*int32)(unsafe.Add(a, uint32(A)+20))
	aO = base.B2i32(gd&4 == 0)
	S = ge
	goto bH
bI:
	if aO != 0 {
		T = A
		bw = aO
		F = S
		goto n
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+28))
	cR = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cS = base.B2i32(uint32(cQ) < uint32(cR))
	if uint32(cQ) < uint32(cR) {
		T = A
		bw = cS
		F = S
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(S)+104))
	if cT != 0 {
		bt = cS
		bu = cT
		goto bJ
	}
	af = 0
	goto c
bK:
	m.StepsLeft = b - 1
	gh = Fn2342(m, A)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		bz = A
		bA = bt
		bB = bu
		bC = 0
		goto g
	}
	bv = gh
	goto bL
bM:
	af = bv
	goto c
bN:
	gl = *(*int32)(unsafe.Add(a, uint32(F)+44))
	aP = gl
	goto bO
bP:
	aQ = aP
	cW = F
	goto bR
bS:
	cX = gm
	goto bT
bU:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(aN == 1) != 0 {
		goto bZ
	}
	bx = T
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
	by = bx
	goto bV
bZ:
	m.StepsLeft = b - 1
	gr = Fn2343(m, T)
	a = m.M
	b = m.StepsLeft
	cY = 1
	gs = m.G1
	if gs == cY {
		bz = T
		bA = aQ
		bB = F
		bC = cY
		goto g
	}
	bx = gr
	goto b0
b1:
	af = bx
	goto c
bW:
	m.StepsLeft = b - 1
	gv = Fn2344(m, by)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		bz = by
		bA = aQ
		bB = F
		bC = 2
		goto g
	}
	cZ = gv
	goto bX
bY:
	af = c0
	goto c
au:
	c1 = base.B2i32(ag == 0)
	if ag == 0 {
		c6 = ag
		c7 = c1
		goto az
	}
	c2 = c1
	goto av
ax:
	gK = m.G1
	if gK == 2 {
		goto b2
	}
	aS = r
b3:
	gR = m.G1
	if gR == 2 {
		goto b4
	}
	c3 = 0
b5:
	gY = m.G1
	if gY == 0 {
		goto b6
	}
	bF = aS
b7:
	g2 = m.G1
	c4 = 0
	if base.B2i32(g2 == c4)|base.B2i32(c3 == c4) != 0 {
		goto b8
	}
e:
	he = m.G1
	if he == 1 {
		f = c
		g = r
		h = q
		i = aR
		j = bE
		k = d
		l = x
		n = 11
		goto a
	}
	goto ay
b2:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	aS = gQ
	goto b3
b9:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	c5 = 4
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + c5
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bF
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + c5
	goto e
b4:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c3 = gX
	goto b5
b6:
	if aS == 0 {
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+72))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+28)))
	if gZ&32 == 0 {
		bF = ah
		goto b7
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)+144))
	*(*int32)(unsafe.Add(a, uint32(aT)+144)) = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+16)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(aT)+128))
	*(*int32)(unsafe.Add(a, uint32(aT)+128)) = g1 - 1
	goto e
b8:
	m.StepsLeft = b - 1
	Fn2304(m, bF)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto b9
	}
	goto e
aA:
	hh = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(r)+52))
	aU = hi
	ai = hh
	goto aB
aC:
	m.StepsLeft = b - 1
	hk = Fn2817(m, aU, r, ai)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		f = c
		g = r
		h = q
		i = aU
		j = ai
		k = d
		l = x
		n = 12
		goto a
	}
	aj = hk
	goto aD
aE:
	hn = m.G1
	if hn == 2 {
		goto ca
	}
	aV = r
cb:
	hu = m.G1
	if hu == 2 {
		goto cc
	}
	c8 = 0
cd:
	hB = m.G1
	if hB == 0 {
		goto ce
	}
	bG = aV
cf:
	hF = m.G1
	c9 = 0
	if base.B2i32(hF == c9)|base.B2i32(c8 == c9) != 0 {
		goto cg
	}
f:
	hR = m.G1
	if hR == 1 {
		f = c
		g = r
		h = q
		i = aj
		j = ai
		k = d
		l = x
		n = 13
		goto a
	}
	goto aF
ca:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	aV = ht
	goto cb
ch:
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = 0
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	da = 4
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + da
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = bG
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + da
	goto f
cc:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	c8 = hA
	goto cd
ce:
	if aV == 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+28)))
	if hC&32 == 0 {
		bG = ak
		goto cf
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	hD = *(*int32)(unsafe.Add(a, uint32(aW)+144))
	*(*int32)(unsafe.Add(a, uint32(aW)+144)) = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	*(*int32)(unsafe.Add(a, uint32(aW)+128)) = hE - 1
	goto f
cg:
	m.StepsLeft = b - 1
	Fn2304(m, bG)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		goto ch
	}
	goto f
aG:
	if aj != 0 {
		s = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	goto aH
aI:
	hU = *(*int32)(unsafe.Add(a, _consts[34]))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bL = base.I32_div_u_s(hU, hV)
	db = bL + 2
	U = d
	dc = aX
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = U - 1
	if U == db {
		U = V
		goto o
	}
	if 2 <= uint32(V) {
		goto ci
	}
	bN = dc
	bO = 0
cj:
	hZ = base.B2i32(bO == V)
	if bO == V {
		U = V
		dc = bN
		goto o
	}
	aY = U - 1
	bP = db
	bQ = hZ
	bR = bL
	bS = V
	bT = bN
	goto aJ
ci:
	dd = 3
	de = U - dd
	hW = *(*int32)(unsafe.Add(a, uint32(u)+40))
	hX = base.I32_div_u_s(hW, int32(5))
	df = 1
	hY = base.I32_rem_u_s(de, hX+df)
	dg = de - hY
	if dg+df == bL {
		goto ck
	}
	bM = 2
cl:
	bN = bM
	bO = dg + bM
	goto cj
ck:
	bM = dd
	goto cl
aK:
	m.StepsLeft = b - 1
	h1 = Fn2339(m, c, 4, aY)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		f = c
		g = aY
		h = bP
		i = bQ
		j = bR
		k = bS
		l = bT
		n = 14
		goto a
	}
	bU = h1
	goto aL
aN:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(O)+52))
	aZ = h6
	a0 = h5
	goto aO
aP:
	m.StepsLeft = b - 1
	h8 = Fn2817(m, aZ, O, a0)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		f = aZ
		g = a0
		h = bV
		i = bW
		j = O
		k = bX
		l = bY
		n = 15
		goto a
	}
	a1 = h8
	goto aQ
aR:
	al = *(*int32)(unsafe.Add(a, uint32(O)+72))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(al)+28)))
	if ib&32 == 0 {
		bZ = al
		goto aS
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(al)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(a2)+144))
	*(*int32)(unsafe.Add(a, uint32(a2)+144)) = al
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(a2)+128))
	*(*int32)(unsafe.Add(a, uint32(a2)+128)) = id - 1
	s = a1
	goto b
aT:
	m.StepsLeft = b - 1
	Fn2304(m, bZ)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		f = bZ
		g = a0
		h = bV
		i = a1
		j = O
		k = bX
		l = bY
		n = 16
		goto a
	}
	goto aU
aV:
	m.G0 = p + 32
	m.StepsLeft = b
	return s
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	cP = Fn3070(m, r, X, a0, a0)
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
	Fn3154(m, b, O, an, 16)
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
	Fn2243(m, r, O)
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
	dl = Fn3070(m, v, ap, bC, bC)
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
	Fn3047(m, b, Q, q)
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
	Fn2243(m, v, Q)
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
	Fn3187(m, aM, aN, aj, aL, q)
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
	Fn2486(m, aS, aV, aU)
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
	dW = Fn2482(m, p, 98, g, h, ak)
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
func Fn3424(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dn = Fn3177(m, ag, D, ah, aL)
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
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[35]))))
	R = bQ
	S = bR
	F = base.B2i32(bQ != bR)
	goto V
W:
	if F == 0 {
		goto ay
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[20]))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[20]))))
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
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[36]))))
	bT = base.B2i32(aO == aP)
	if bT == 0 {
		goto aA
	}
	if aO != 0 {
		goto j
	}
	G = aP
	H = bT
	ao = 27728936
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
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 1432
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1513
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
	ao = 27728928
	goto d
aB:
	am = 0
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(am+v))))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[37]))))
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
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[20]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[20]))))
	if dA == dB {
		goto j
	}
	goto aB
aE:
	G = aR
	H = bU
	ao = 27728944
	goto d
aD:
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+uint32(_consts[20]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[20]))))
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
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[38]))))
	aU = base.B2i32(aS == aT)
	if aU == 0 {
		goto aH
	}
	if aS == 0 {
		G = aT
		H = aU
		ao = 27728952
		goto d
	}
aI:
	an = an + 1
	goto aG
aH:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[20]))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[20]))))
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
	dI = Fn2466(m, aq, ap)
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
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2316(m, g)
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
	dA = Fn2312(m, g, p, 0)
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
	Fn2458(m, H, 0)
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
	eR = Fn2259(m, x)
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
	eh = Fn2460(m, ee, J+8, ef, eg)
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
	eo = Fn2460(m, el, K+8, em, en)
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
	fd = Fn2259(m, z)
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
	eB = Fn2460(m, ey, L+8, ez, eA)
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
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, cS, cT, cU, cV, cW, i, cX, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, x, bL, F, bM, bN, aT, al, bO, P, bP, am, c8, c9, da int32
	var db, dc, dd, de, j, df, dg, bQ, aU, bR, an, G, c, aV, Q, dh int32
	var U, bS, bT, di, dj, bU, aW, aX, aY, aZ, dk, bV, bW, dl, dm, bX int32
	var ao, V, d, dn, bY, ap, H, do, W, bZ, b0, dp, dq, a0, a1, a2 int32
	var dr, a3, ds, dt, b1, aq, R, f, du, A, ar, dv, dw, b2, X, dx int32
	var dy, dz, dA, a4, b3, as, dB, a5, e, dC, a6, a7, Y, dD, at, au int32
	var av, dE, dF, dG, dH, b4, dI, a8, dJ, b5, dK, dL, b6, b7, b8, dM int32
	var b9, a9, ba, bb, bc, Z, B, dN, ca, bd, be, bf, aw, dO, bg, aa int32
	var bh, bi, dP, S, dQ, bj, ax, bk, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, g, dR, ck, cl, bl, cm, bm, bn, ay, bo, h, dS, az, aA, aB int32
	var cn, aC, bp, co, ab, C, bq, dT, cp, cq, aD, aE, aF, dU, dV, dW int32
	var dX, cr, dY, br, dZ, cs, d0, d1, aG, ac, aH, d2, ct, cu, ad, d3 int32
	var d4, aI, bs, bt, cv, bu, T, d5, d6, ae, aJ, d7, d8, d9, D, aK int32
	var ea, eb, ec, z, ed, I, ee, bv, ef, eg, eh, ei, ej, af, ek, el int32
	var em, en, eo, J, aL, K, cw, bw, ep, eq, er, es, et, eu, ev, cx int32
	var ew, ex, cy, cz, ey, bx, by, cA, cB, ez, cC, eA, eB, eC, eD, eE int32
	var eF, eG, eH, eI, eJ, ag, eK, eL, eM, eN, eO, eP, cD, cE, eQ, bz int32
	var eR, eS, eT, eU, eV, ah, eW, eX, eY, eZ, e0, L, aM, N, cF, bA int32
	var e1, e2, e3, e4, e5, e6, e7, cG, e8, e9, cH, cI, fa, bB, bC, cJ int32
	var cK, fb, cL, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, ai, fm, fn int32
	var fo, fp, fq, fr, cM, fs, ft, fu, fv, fw, aN, fx, fy, fz, fA, bD int32
	var bE, aO, cN, fB, fC, fD, fE, fF, fG, fH, cO, fI, fJ, bF, bG, fK int32
	var cP, fL, fM, fN, fO, fP, fQ, fR, fS, aP, fT, fU, fV, fW, fX, fY int32
	var fZ, l, n, o, p, q, r, s, t, u, v, f0, f1, f2, f3, f4 int32
	var f5, k, f6, f7, f8 int32
	var f9, aQ, ga, cQ, gb, O, aj, gc, bH, gd, ge, bI, gf, bJ, ak, cR int64
	var aR, aS, E, gg, w int64
	var bK float64
	_ = dA
	y = 0
	cS = m.G1
	if cS == 2 {
		goto p
	}
	x = l0
	bL = l1
	F = l2
	bM = y
	bN = y
	aT = y
	al = y
	bO = y
	aQ = 0
	P = y
	bP = y
	am = y
q:
	c8 = m.G1
	if c8 == 2 {
		goto r
	}
	j = y
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	an = bL
	G = bM
	c = bN
	aV = bO
	Q = bP
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	aX = an
	aY = aT
	aZ = aV
w:
	dk = m.G1
	bV = 0
	if base.B2i32(dk == bV)|base.B2i32(j == bV) != 0 {
		goto x
	}
	bX = aZ
y:
	ao = aX
	V = aY
	d = bX
d:
	dn = m.G1
	if dn == 0 {
		goto z
	}
	ap = ao
	H = G
A:
	do = m.G1
	if do == 0 {
		goto B
	}
	a1 = ap
	a2 = V
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(j == 1) != 0 {
		goto D
	}
	b1 = Q
E:
	aq = a1
	R = a2
	f = b1
e:
	du = m.G1
	if du == 0 {
		goto F
	}
	a4 = aq
	b3 = F
	as = H
	aj = aQ
G:
	dB = m.G1
	if dB == 0 {
		goto H
	}
	a5 = al
	e = am
I:
	dC = m.G1
	if dC == 0 {
		goto J
	}
	at = a4
	au = b3
	av = a5
K:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(j == 2) != 0 {
		goto L
	}
M:
	dG = m.G1
	if dG == 0 {
		goto N
	}
	a8 = at
O:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(j == 3) != 0 {
		goto P
	}
Q:
	dL = m.G1
	if dL == 0 {
		goto b
	}
	b6 = a8
	b7 = au
	b8 = av
R:
	dM = m.G1
	if dM != 0 {
		goto S
	}
	b9 = 0
T:
	a9 = b6
	ba = b7
	bb = as
	bc = R
	Z = b8
	bH = aj
	B = b9
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto U
	}
	cb = a9
	cc = ba
	cd = bb
	ce = bc
	cf = Z
V:
	cg = cb
	ch = cc
	ci = cd
	cj = ce
	g = cf
	bI = bH
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto X
	}
	bn = cg
	ay = ch
	bo = ci
	h = cj
Y:
	dS = m.G1
	if dS == 0 {
		goto Z
	}
	aD = bn
	aE = ay
	aF = bo
	aR = bI
aa:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(j == 4) != 0 {
		goto ab
	}
ac:
	dW = m.G1
	if dW == 0 {
		goto ad
	}
	br = aD
ae:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 5) != 0 {
		goto af
	}
ag:
	d1 = m.G1
	if d1 == 0 {
		goto b
	}
	aG = br
	ac = aE
	aH = aF
	aS = aR
k:
	d2 = m.G1
	if d2 == 0 {
		goto ah
	}
	ct = aG
	cu = ac
	ad = aH
	E = aS
ai:
	d3 = m.G1
	if d3 == 0 {
		goto aj
	}
	cv = ct
	bu = cu
	T = B
ak:
	d5 = m.G1
	if d5 == 0 {
		goto al
	}
	D = cv
	aK = ad
am:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 6) != 0 {
		goto an
	}
	z = bu
ao:
	ed = m.G1
	if ed != 0 {
		goto ap
	}
	I = aK + g
aq:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(j == 7) != 0 {
		goto ar
	}
as:
	eO = m.G1
	eP = m.G1
	if eP != 0 {
		goto at
	}
	cD = base.B2i32(0 <= e)
au:
	if cD != 0 {
		goto av
	}
	cE = 1
aw:
	if cE != 0 {
		goto ax
	}
ay:
	fq = m.G1
	if fq == 0 {
		goto az
	}
aA:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(j == 9) != 0 {
		goto aB
	}
aC:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(j == 10) != 0 {
		goto aD
	}
b:
	fZ = m.G1
	if fZ == 0 {
		goto aE
	}
aF:
	m.StepsLeft = b
	return
p:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 52
	cW = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	f9 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+44))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = cX
	bL = c7
	F = cY
	bM = cZ
	bN = c0
	aT = c1
	al = c2
	bO = c3
	aQ = f9
	P = c4
	bP = c5
	am = c6
	goto q
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = v
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = u
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 52
	m.StepsLeft = b
	return
r:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	j = de
	goto s
t:
	dg = m.G0
	bQ = dg - 48
	m.G0 = bQ
	aU = 0
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	an = base.B2i32(bR == aU)
	G = bR
	c = bQ
	aV = aU
	Q = aU
	goto u
v:
	if an != 0 {
		ao = an
		V = aT
		d = aV
		goto d
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	bS = 514
	if U&bS != bS {
		goto aG
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	di = base.B2i32(bT != 1)
	if bT == 1 {
		dj = *(*int32)(unsafe.Add(a, uint32(G)+8))
		ao = di
		V = U
		d = dj
		goto d
	}
aG:
	bU = 0
	aW = U & 1
	if aW != 0 {
		ao = aW
		V = U
		d = bU
		goto d
	}
	aX = aW
	aY = U
	aZ = bU
	goto w
x:
	bW = 1
	m.StepsLeft = b - 1
	dl = Fn2260(m, G, bW)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bW {
		l = aX
		n = F
		o = G
		p = aY
		q = al
		r = aZ
		w = aQ
		s = P
		t = Q
		u = am
		v = 0
		goto a
	}
	bX = dl
	goto y
z:
	bY = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ap = base.B2i32(bY == 0)
	H = bY
	goto A
B:
	if ap != 0 {
		aq = ap
		R = V
		f = Q
		goto e
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	bZ = 514
	if W&bZ != bZ {
		goto aH
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	dp = base.B2i32(b0 != 1)
	if b0 == 1 {
		dq = *(*int32)(unsafe.Add(a, uint32(H)+8))
		aq = dp
		R = W
		f = dq
		goto e
	}
aH:
	a0 = W & 1
	if a0 != 0 {
		aq = a0
		R = W
		f = Q
		goto e
	}
	a1 = a0
	a2 = W
	goto C
D:
	a3 = 1
	m.StepsLeft = b - 1
	ds = Fn2260(m, H, a3)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == a3 {
		l = a1
		n = F
		o = H
		p = a2
		q = al
		r = d
		w = aQ
		s = P
		t = Q
		u = am
		v = a3
		goto a
	}
	b1 = ds
	goto E
F:
	A = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(A)+16)))
	if ar&36 != 0 {
		goto aI
	}
	if ar&8 != 0 {
		goto aJ
	}
	cQ = 0
	if ar&18 == 0 {
		O = cQ
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dv == 0 {
		O = cQ
		goto c
	}
	dw = m.G0
	b2 = 16
	X = dw - b2
	m.G0 = X
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	m.StepsLeft = b - 1
	dA = Fn2460(m, dx, X+8, dy, dz)
	a = m.M
	b = m.StepsLeft
	gb = *(*int64)(unsafe.Add(a, uint32(X)+8))
	m.G0 = X + b2
	O = gb
c:
	a4 = base.B2i32(d == 0)
	b3 = A
	as = ar
	aj = O
	goto G
aI:
	ga = *(*int64)(unsafe.Add(a, uint32(A)))
	O = ga
	goto c
aJ:
	bK = *(*float64)(unsafe.Add(a, uint32(A)))
	if base.F64_lt(bK, float64(-9.223372036854775e+18)) != 0 {
		goto aK
	}
	if base.F64_gt(bK, float64(9.223372036854775e+18)) != 0 {
		goto aL
	}
	O = base.I64_trunc_sat_f64_s(bK)
	goto c
aK:
	O = int64(-9223372036854775807 - 1)
	goto c
aL:
	O = 9223372036854775807
	goto c
H:
	if a4 != 0 {
		goto b
	}
	a5 = 0
	e = base.I32_wrap_i64(aj)
	goto I
J:
	a6 = a5
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b - 1
	gc = Fn2455(m, a6+d, c+44)
	a = m.M
	b = m.StepsLeft
	a7 = a6 + base.I32_wrap_i64(gc)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dD = base.B2i32(Y == 22)
	if Y == 22 {
		b6 = dD
		b7 = Y
		b8 = a7
		goto R
	}
	if Y != 186 {
		a6 = a7
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 125909
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25227828
	at = c + 32
	au = Y
	av = a7
	goto K
L:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, at)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		l = at
		n = au
		o = as
		p = R
		q = av
		r = d
		w = aj
		s = P
		t = f
		u = e
		v = 2
		goto a
	}
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 11
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+16)))
	dI = base.B2i32(b4&1 == 0)
	if b4&1 == 0 {
		goto b
	}
	a8 = dI
	goto O
P:
	b5 = 1
	m.StepsLeft = b - 1
	Fn2400(m, x, 25290773, -1, b5, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == b5 {
		l = a8
		n = au
		o = as
		p = R
		q = av
		r = d
		w = aj
		s = P
		t = f
		u = e
		v = 3
		goto a
	}
	goto Q
S:
	b9 = P
	goto T
U:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ca
	bd = Z + d
	be = ca
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gd = Fn2455(m, be+bd, c+44)
	a = m.M
	b = m.StepsLeft
	bf = be + base.I32_wrap_i64(gd)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aw&-2 == 184 {
		be = bf
		goto aN
	}
	dO = base.B2i32(aw != 22)
	if aw != 22 {
		bj = dO
		ax = bf
		bk = aw
		goto l
	}
	bg = bf
	aa = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ge = Fn2455(m, bg+bd, c+44)
	a = m.M
	b = m.StepsLeft
	bh = bg + base.I32_wrap_i64(ge)
	bi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch bi - 22 {
	case 0:
		goto aP
	case 1:
		goto aQ
	default:
	}
	dP = base.B2i32(bi != 186)
	if bi != 186 {
		S = aa
		goto f
	}
	bj = dP
	ax = bh
	bk = aa
l:
	cb = bj
	cc = ax
	cd = bd
	ce = bk
	cf = ax + Z
	goto V
aR:
	bj = dQ
	ax = bh
	bk = S
	goto l
f:
	dQ = base.B2i32(0 < S)
	if 0 < S {
		bg = bh
		aa = S
		goto aO
	}
	goto aR
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 22
	S = aa - 1
	goto f
aP:
	S = aa + 1
	goto f
X:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ck
	cl = g + d
	bl = ck
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gf = Fn2455(m, bl+cl, c+44)
	a = m.M
	b = m.StepsLeft
	cm = bl + base.I32_wrap_i64(gf)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if bm&-2 == 184 {
		bl = cm
		goto aS
	}
	bn = base.B2i32(bm != 22)
	ay = cm
	bo = bm
	h = cl
	goto Y
Z:
	if bn == 0 {
		goto aT
	}
	ab = ay
	C = bo
	ak = bI
aU:
	bq = C - 23
	switch bq {
	case 0, 2:
		ct = bq
		cu = ab
		ad = C
		E = ak
		goto ai
	case 1:
		aG = bq
		ac = ab
		aH = C
		aS = ak
		goto k
	default:
	}
	dT = base.B2i32(C != 186)
	if C != 186 {
		aG = dT
		ac = ab
		aH = C
		aS = ak
		goto k
	}
	cp = ab
	cq = C
	cR = ak
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 126098
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25227828
	aD = c + 16
	aE = cp
	aF = cq
	aR = cR
	goto aa
aT:
	az = 1
	aA = ay
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	bJ = Fn2455(m, aA+h, c+44)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	switch aB - 22 {
	case 0:
		goto aX
	case 1:
		goto aY
	default:
	}
	if aB != 186 {
		aC = az
		bp = aB
		goto g
	}
	cp = aA
	cq = aB
	cR = bJ
	goto aV
aZ:
	ab = co
	C = bp
	ak = bJ
	goto aU
g:
	co = base.I32_wrap_i64(bJ) + aA
	if 0 < aC {
		az = aC
		aA = co
		goto aW
	}
	goto aZ
aY:
	cn = 22
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cn
	aC = az - 1
	bp = cn
	goto g
aX:
	aC = az + 1
	bp = 22
	goto g
ab:
	m.StepsLeft = b - 1
	Fn2236(m, 11, 25302969, aD)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		l = aD
		n = aE
		o = aF
		p = h
		q = g
		r = d
		w = aR
		s = B
		t = f
		u = e
		v = 4
		goto a
	}
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = 11
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+16)))
	dY = base.B2i32(cr&1 == 0)
	if cr&1 == 0 {
		goto b
	}
	br = dY
	goto ae
af:
	cs = 1
	m.StepsLeft = b - 1
	Fn2400(m, x, 25290773, -1, cs, 0)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == cs {
		l = br
		n = aE
		o = aF
		p = h
		q = g
		r = d
		w = aR
		s = B
		t = f
		u = e
		v = 5
		goto a
	}
	goto ag
ah:
	cg = aG
	ch = ac
	ci = aH
	cj = h
	g = ac + g
	bI = aS
	goto W
aj:
	d4 = base.B2i32(B < e)
	aI = B + 1
	if B < e {
		a9 = aI
		ba = d4
		bb = ad
		bc = h
		Z = g
		bH = E
		B = aI
		goto j
	}
	bs = base.B2i32(ad != 23)
	bt = bs & base.B2i32(e < 0)
	if bt != 0 {
		a9 = bt
		ba = bs
		bb = ad
		bc = h
		Z = g
		bH = E
		B = aI
		goto j
	}
	cv = bt
	bu = bs
	T = aI
	goto ak
al:
	d6 = m.G0
	ae = d6 - 16
	m.G0 = ae
	aJ = 0
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 0
	m.StepsLeft = b - 1
	gg = Fn2455(m, aJ+h, ae+12)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if 4294967293 < uint32(d7-186) {
		aJ = base.I32_wrap_i64(gg) + aJ
		goto a0
	}
	m.G0 = ae + 16
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+20))
	D = d9
	aK = aJ
	goto am
an:
	m.StepsLeft = b - 1
	eb = Fn2271(m, D)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = D
		n = bu
		o = aK
		p = h
		q = g
		r = d
		w = E
		s = T
		t = f
		u = e
		v = 6
		goto a
	}
	z = eb
	goto ao
ap:
	I = aK
	goto aq
ar:
	bv = 0
	ef = m.G1
	if ef == 2 {
		goto a1
	}
	J = z
	aL = d
	K = I
	cw = bv
	bw = bv
a2:
	ep = m.G1
	if ep == 2 {
		goto a3
	}
	cx = bv
a4:
	ew = m.G1
	ex = m.G1
	if ex != 0 {
		goto a5
	}
	cy = *(*int32)(unsafe.Add(a, uint32(J)+16))
	cz = cy + K
	ey = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bx = cz
	by = cy
	cA = base.B2i32(uint32(cz) < uint32(ey))
a6:
	if cA != 0 {
		goto a7
	}
	cB = 1
a8:
	if cB != 0 {
		goto a9
	}
ba:
	eC = m.G1
	if eC == 0 {
		goto bb
	}
h:
	eN = m.G1
	if eN == 1 {
		l = D
		n = z
		o = I
		p = h
		q = g
		r = d
		w = E
		s = T
		t = f
		u = e
		v = 7
		goto a
	}
	goto as
a1:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 20
	ej = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	el = *(*int32)(unsafe.Add(a, uint32(af)+4))
	em = *(*int32)(unsafe.Add(a, uint32(af)+8))
	en = *(*int32)(unsafe.Add(a, uint32(af)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(af)+16))
	J = ek
	aL = el
	K = em
	cw = eo
	bw = en
	goto a2
bc:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = bx
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
	goto h
a3:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	cx = ev
	goto a4
a5:
	bx = cw
	by = bw
	cA = bw
	goto a6
a7:
	cB = ew
	goto a8
a9:
	ez = m.G1
	cC = 0
	if base.B2i32(ez == cC)|base.B2i32(cx == cC) != 0 {
		goto bd
	}
be:
	eB = m.G1
	if eB == 0 {
		goto h
	}
	goto ba
bd:
	m.StepsLeft = b - 1
	Fn2257(m, J, aL, K)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto bc
	}
	goto be
bb:
	if K == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bx
	if K == 0 {
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	base.MemoryCopy(m, by+eD, aL, K)
m:
	goto h
at:
	cD = D
	goto au
av:
	cE = eO
	goto aw
ax:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(j == 8) != 0 {
		goto bf
	}
bg:
	goto ay
bf:
	bz = 0
	eR = m.G1
	if eR == 2 {
		goto bh
	}
	L = z
	aM = 25348839
	N = 1
	cF = bz
	bA = bz
bi:
	e1 = m.G1
	if e1 == 2 {
		goto bj
	}
	cG = bz
bk:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto bl
	}
	cH = *(*int32)(unsafe.Add(a, uint32(L)+16))
	cI = cH + N
	fa = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bB = cI
	bC = cH
	cJ = base.B2i32(uint32(cI) < uint32(fa))
bm:
	if cJ != 0 {
		goto bn
	}
	cK = 1
bo:
	if cK != 0 {
		goto bp
	}
bq:
	fe = m.G1
	if fe == 0 {
		goto br
	}
i:
	fp = m.G1
	if fp == 1 {
		l = D
		n = z
		o = I
		p = h
		q = g
		r = d
		w = E
		s = T
		t = f
		u = e
		v = 8
		goto a
	}
	goto bg
bh:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(ah)))
	eX = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	L = eW
	aM = eX
	N = eY
	cF = e0
	bA = eZ
	goto bi
bs:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = L
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bB
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	goto i
bj:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	cG = e7
	goto bk
bl:
	bB = cF
	bC = bA
	cJ = bA
	goto bm
bn:
	cK = e8
	goto bo
bp:
	fb = m.G1
	cL = 0
	if base.B2i32(fb == cL)|base.B2i32(cG == cL) != 0 {
		goto bt
	}
bu:
	fd = m.G1
	if fd == 0 {
		goto i
	}
	goto bq
bt:
	m.StepsLeft = b - 1
	Fn2257(m, L, aM, N)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bs
	}
	goto bu
br:
	if N == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bB
	if N == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(L)+4))
	base.MemoryCopy(m, bC+ff, aM, N)
n:
	goto i
az:
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I + d
	goto aA
aB:
	cM = 0
	fs = m.G1
	if fs == 2 {
		goto bv
	}
	bD = z
	bE = 25200643
	aO = c
	cN = cM
bw:
	fB = m.G1
	if fB == 2 {
		goto bx
	}
	cO = cM
by:
	fI = m.G1
	if fI == 0 {
		goto bz
	}
	bG = cN
bA:
	fK = m.G1
	cP = 0
	if base.B2i32(fK == cP)|base.B2i32(cO == cP) != 0 {
		goto bB
	}
bC:
	fM = m.G1
	if fM == 0 {
		goto bD
	}
o:
	fW = m.G1
	if fW == 1 {
		l = D
		n = z
		o = I
		p = h
		q = g
		r = d
		w = E
		s = T
		t = f
		u = e
		v = 9
		goto a
	}
	goto aC
bv:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(aN)))
	fy = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	bD = fx
	bE = fy
	aO = fz
	cN = fA
	goto bw
bE:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = 0
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = bD
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bG
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	goto o
bx:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cO = fH
	goto by
bz:
	fJ = m.G0
	bF = fJ - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = aO
	bG = bF
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn2256(m, bD, bE, aO)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		goto bE
	}
	goto bC
bD:
	m.G0 = bG + 16
	goto o
aD:
	m.StepsLeft = b - 1
	Fn2414(m, x, z, 2)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		l = D
		n = z
		o = I
		p = h
		q = g
		r = d
		w = E
		s = T
		t = f
		u = e
		v = 10
		goto a
	}
	goto b
aE:
	m.G0 = c + 48
	goto aF
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn3749(m, af)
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
	Fn3750(m, s)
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
	eT = Fn2489(m, ag)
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
	e4 = Fn3794(m, P, aN, Q, R, S, t)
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
	fl = Fn3682(m, g, aj)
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
	Fn3793(m, fB)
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
	Fn3791(m, ft)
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
	Fn3791(m, fw)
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
	fL = Fn3772(m, g, c)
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
	fU = Fn3773(m, bo, c)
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
	f5 = Fn3774(m, ch, c)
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
func Fn3700(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, dH, dI, dJ, dK, dL, A, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, e, G, bW, bX, bY, U, V, bZ, W, X, Y, dX, dY, dZ int32
	var d0, d1, d2, d3, h, d4, d5, b0, d6, a0, d, d7, d8, d9, ea, O int32
	var Z, c, eb, b1, ec, b2, ed, ee, ao, ef, b3, a1, eg, eh, b4, ei int32
	var B, ej, ek, b5, aa, b6, el, a2, em, b7, a3, ap, en, b8, b9, a4 int32
	var ca, cb, eo, cc, ab, aq, cd, ep, u, P, eq, er, es, ac, ad, a5 int32
	var ar, et, a6, a7, eu, ev, ce, cf, Q, a8, as, cg, ew, ch, ci, ex int32
	var ey, ez, cj, at, ck, cl, a9, ba, cm, eA, bb, cn, bc, J, eB, eC int32
	var eD, eE, eF, eG, eH, eI, co, bd, cp, v, R, cq, cr, cs, eJ, eK int32
	var ae, af, be, au, eL, bf, bg, eM, eN, ct, cu, S, bh, av, cv, eO int32
	var cw, cx, eP, eQ, eR, cy, aw, cz, cA, bi, bj, cB, eS, bk, cC, bl int32
	var K, eT, eU, eV, eW, eX, eY, eZ, e0, cD, ax, bm, bn, w, cE, cF int32
	var cG, cH, cI, e1, ag, ah, bo, ay, e2, bp, bq, e3, e4, cJ, cK, T int32
	var br, az, cL, e5, cM, cN, e6, e7, e8, cO, aA, cP, cQ, bs, bt, cR int32
	var e9, bu, cS, bv, L, fa, fb, fc, fd, fe, ff, fg, fh, cT, bw, bx int32
	var by, cU, cV, cW, cX, cY, bz, bA, cZ, bB, bC, fi, fj, aB, fk, c0 int32
	var z, c1, ai, c2, aj, ak, x, fl, c3, c4, aC, f, fm, fn, fo, fp int32
	var fq, fr, fs, aD, ft, c5, c6, C, c7, E, c8, fu, fv, c9, da, g int32
	var bD, fw, fx, fy, db, bE, fz, fA, fB, dc, bF, fC, fD, fE, aE, fF int32
	var dd, bG, fG, fH, fI, de, bH, fJ, fK, fL, df, bI, fM, fN, fO, dg int32
	var aF, fP, fQ, fR, fS, fT, bJ, fU, dh, aG, di, dj, dk, dl, dm, dn int32
	var bK, bL, bM, fV, aH, do, dp, dq, dr, fW, fX, fY, ds, dt, al, N int32
	var aI, aJ, aK, aL, aM, fZ, f0, f1, f2, aN, f3, f4, aO, f5, f6, f7 int32
	var bN, f8, f9, ga, gb, gc, du, dv, dw, dx, gd, ge, bO, gf, gg, gh int32
	var i, j, k, l, n, o, p, q, r, s, gi, gj, gk, gl, gm, gn int32
	var D, gp, gq, gr int32
	var gs, am, aP, dy, dz, H, bP, dA, I, bQ, dB, y, bR, dC, dD, bS int64
	var dE, gt, aQ, gu, an, dF, gv, aR, gw, aS, gx, aT, dG, bT, gy, aU int64
	var gz, aV, gA, aW, gB, aX, gC, aY, bU, bV, aZ, t int64
	_, _ = f9, gb
	F = 0
	dH = m.G1
	if dH == 2 {
		goto g
	}
	e = l0
	G = l1
	bW = F
	am = 0
	bX = F
	bY = F
	U = F
	V = F
	bZ = F
	W = F
	X = F
	Y = F
h:
	dX = m.G1
	if dX == 2 {
		goto i
	}
	h = F
j:
	d4 = m.G1
	if d4 == 0 {
		goto k
	}
	a0 = bW
	d = bY
l:
	d7 = m.G1
	if d7 == 0 {
		goto m
	}
	O = a0
	Z = bX
	c = bZ
n:
	eb = m.G1
	if Z != 0 {
		goto o
	}
	b1 = 1
p:
	if b1 != 0 {
		goto q
	}
	a1 = Z
r:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	B = a1
t:
	ej = m.G1
	if ej == 0 {
		goto u
	}
	a3 = B
	ap = U
c:
	en = m.G1
	if en == 0 {
		goto v
	}
	b9 = O
	dy = am
	a4 = a3
	ca = ap
	cb = V
w:
	eo = m.G1
	if eo == 0 {
		goto x
	}
y:
	cc = b9
	dz = dy
	ab = a4
	aq = ca
	cd = cb
z:
	ep = m.G1
	if ep == 0 {
		goto A
	}
	cV = cc
	dD = dz
	cW = aq
	cX = cd
	cY = X
B:
	bz = cV
	bS = dD
	bA = ab
	cZ = cW
	bB = cX
	bC = cY
C:
	fi = m.G1
	if fi == 0 {
		goto D
	}
	aB = cZ
E:
	fk = m.G1
	if fk == 0 {
		goto F
	}
	c0 = bC
	z = Y
G:
	c1 = bz
	dE = bS
	ai = bA
	c2 = aB
	aj = bB
	ak = W
	x = c0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl == 0 {
		goto I
	}
	aC = c1
	aQ = dE
	f = c2
J:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	fo = m.G1
	if fo == 0 {
		goto M
	}
	an = aQ
N:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	aD = aC
R:
	ft = m.G1
	if ft == 0 {
		goto S
	}
	c5 = aD
	c6 = aj
T:
	C = c5
	dF = an
	c7 = ai
	E = c6
	c8 = ak
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = m.G1
	if fu == 0 {
		goto V
	}
	aR = dF
	g = c7
	bD = c8
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(h == 4) != 0 {
		goto X
	}
Y:
	fy = m.G1
	if fy == 0 {
		goto Z
	}
	aS = aR
	bE = bD
aa:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	fB = m.G1
	if fB == 0 {
		goto ad
	}
	aT = aS
	bF = bE
ae:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 6) != 0 {
		goto af
	}
ag:
	fE = m.G1
	if fE == 0 {
		goto ah
	}
	bT = aT
	aE = bF
ai:
	fF = m.G1
	if fF == 0 {
		goto aj
	}
	aU = bT
	bG = aE
ak:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
am:
	fI = m.G1
	if fI == 0 {
		goto an
	}
	aV = aU
	bH = bG
ao:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
aq:
	fL = m.G1
	if fL == 0 {
		goto ar
	}
	aW = aV
	bI = bH
as:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
au:
	fO = m.G1
	if fO == 0 {
		goto av
	}
	aX = aW
	aF = bI
aw:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
ay:
	fR = m.G1
	if fR == 0 {
		goto az
	}
	aY = aX
aA:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(h == 11) != 0 {
		goto aB
	}
aC:
	bU = aY
	bJ = aF
aD:
	fU = m.G1
	if fU == 0 {
		goto aE
	}
	dk = C
	dl = g
	dm = E
aF:
	dn = dk
	bV = bU
	bK = dl
	bL = dm
	bM = bJ
aG:
	fV = m.G1
	if fV == 0 {
		goto aH
	}
	dq = dn
	dr = x
aI:
	fW = m.G1
	if fW == 0 {
		goto aJ
	}
	ds = dq
	dt = bK
aK:
	al = ds
	aZ = bV
	N = dt
	aI = f
	aJ = bL
	aK = bM
	aL = dr
	aM = z
aL:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(h == 12) != 0 {
		goto aM
	}
aN:
	f1 = m.G1
	if f1 == 0 {
		goto aO
	}
	aN = e
aP:
	f3 = m.G1
	if f3 == 0 {
		goto aQ
	}
	aO = aN
aR:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 13) != 0 {
		goto aS
	}
	bN = c
aT:
	f8 = m.G1
	if f8 == 0 {
		goto aU
	}
	dv = aO
aV:
	dw = dv
	dx = bN
aW:
	gd = m.G1
	if gd == 0 {
		goto aX
	}
	bO = dw
aY:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(h == 14) != 0 {
		goto aZ
	}
b:
	gh = m.G1
	if gh == 0 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return
g:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 52
	dL = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	dN = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gs = *(*int64)(unsafe.Add(a, uint32(A)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dP = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dQ = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(A)+32))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dT = *(*int32)(unsafe.Add(a, uint32(A)+40))
	dU = *(*int32)(unsafe.Add(a, uint32(A)+44))
	dV = *(*int32)(unsafe.Add(a, uint32(A)+48))
	dW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	e = dM
	G = dW
	bW = dN
	am = gs
	bX = dO
	bY = dP
	U = dQ
	V = dR
	bZ = dS
	W = dT
	X = dU
	Y = dV
	goto h
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = s
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+48)) = r
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 52
	m.StepsLeft = b
	return
i:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	h = d3
	goto j
k:
	d5 = m.G0
	b0 = d5 - 16
	m.G0 = b0
	d6 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	a0 = d6
	d = b0
	goto l
m:
	if a0 != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(e)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+120))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	ea = *(*int32)(unsafe.Add(a, _consts[32]))
	O = d9
	Z = ea
	c = e + 44
	goto n
o:
	b1 = eb
	goto p
q:
	ec = m.G1
	b2 = 0
	if base.B2i32(ec == b2)|base.B2i32(h == b2) != 0 {
		goto a2
	}
	ao = Z
a3:
	ef = m.G1
	if ao != 0 {
		goto a4
	}
	b3 = 1
a5:
	if b3 == 0 {
		a3 = ao
		ap = U
		goto c
	}
	a1 = ao
	goto r
a2:
	m.StepsLeft = b - 1
	ed = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		i = e
		j = O
		t = am
		k = Z
		l = U
		n = V
		o = c
		p = W
		q = X
		r = Y
		s = 0
		goto a
	}
	ao = ed
	goto a3
a4:
	b3 = ef
	goto a5
s:
	m.StepsLeft = b - 1
	eh = Fn2254(m, 0, 64)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	ei = m.G1
	if ei == b4 {
		i = e
		j = O
		t = am
		k = a1
		l = U
		n = V
		o = c
		p = W
		q = X
		r = Y
		s = b4
		goto a
	}
	B = eh
	goto t
u:
	ek = base.B2i32(B == 0)
	if B == 0 {
		a3 = B
		ap = ek
		goto c
	}
	b5 = 0
	if b5 < O {
		goto a6
	}
	aa = b5
a7:
	*(*uint8)(unsafe.Add(a, uint32(B)+3)) = uint8(aa)
	b6 = 8
	el = int32(uint32(aa) >> (uint(b6) % 32))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(el)
	a2 = int32(uint32(aa) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(B)+1)) = uint8(a2)
	em = int32(uint32(aa) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 64
	aP = *(*int64)(unsafe.Add(a, uint32(G)+16))
	b7 = base.B2i32(aP != 0)
	if aP != 0 {
		b9 = b7
		dy = aP
		a4 = B
		ca = b6
		cb = a2
		goto w
	}
	cc = b7
	dz = aP
	ab = B
	aq = 4
	cd = a2
	goto z
a6:
	aa = O
	goto a7
v:
	*(*int32)(unsafe.Add(a, uint32(c))) = 7
	b8 = 0
	bz = b8
	bS = am
	bA = b8
	cZ = ap
	bB = V
	bC = X
	goto C
x:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 16777471
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8
	goto y
A:
	u = ab + aq
	P = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if uint32(P) <= 127 {
		goto a8
	}
	if uint32(P) <= 16383 {
		goto a9
	}
	H = base.I64_extend_i32_s(P)
	if uint64(H) <= 72057594037927935 {
		goto ba
	}
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(H)
	bc = base.I32_wrap_i64(H)
	J = 128
	eB = int32(uint32(bc)>>8) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+7)) = uint8(eB)
	eC = int32(uint32(bc)>>15) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+6)) = uint8(eC)
	eD = int32(uint32(bc)>>22) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+5)) = uint8(eD)
	eE = base.I32_wrap_i64(int64(uint64(H)>>29)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(eE)
	eF = base.I32_wrap_i64(int64(uint64(H)>>36)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+3)) = uint8(eF)
	eG = base.I32_wrap_i64(int64(uint64(H)>>43)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(eG)
	eH = base.I32_wrap_i64(int64(uint64(H)>>50)) | J
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eH)
	eI = base.I32_wrap_i64(int64(uint64(H)>>57)) | J
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(eI)
	co = 9
bb:
	bd = co
d:
	cp = bd + aq
	v = cp + ab
	R = *(*int32)(unsafe.Add(a, uint32(G)+24))
	cq = base.B2i32(127 < uint32(R))
	if cq == 0 {
		goto bc
	}
	cr = base.B2i32(16383 < uint32(R))
	if cr == 0 {
		goto bd
	}
	I = base.I64_extend_i32_s(R)
	if uint64(I) <= 72057594037927935 {
		goto be
	}
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(I)
	bl = base.I32_wrap_i64(I)
	K = 128
	eT = int32(uint32(bl)>>8) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+7)) = uint8(eT)
	eU = int32(uint32(bl)>>15) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(eU)
	eV = int32(uint32(bl)>>22) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+5)) = uint8(eV)
	eW = base.I32_wrap_i64(int64(uint64(I)>>29)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(eW)
	eX = base.I32_wrap_i64(int64(uint64(I)>>36)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+3)) = uint8(eX)
	eY = base.I32_wrap_i64(int64(uint64(I)>>43)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(eY)
	eZ = base.I32_wrap_i64(int64(uint64(I)>>50)) | K
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(eZ)
	e0 = base.I32_wrap_i64(int64(uint64(I)>>57)) | K
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(e0)
	cD = 9
bf:
	ax = cr
	bm = cD
e:
	bn = bm + cp
	w = bn + ab
	y = *(*int64)(unsafe.Add(a, uint32(G)+8))
	cE = base.B2i32(127 < uint64(y))
	if cE == 0 {
		goto bg
	}
	cF = base.B2i32(16383 < uint64(y))
	if cF == 0 {
		goto bh
	}
	if uint64(y) <= 72057594037927935 {
		goto bi
	}
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(y)
	bv = base.I32_wrap_i64(y)
	L = 128
	fa = int32(uint32(bv)>>8) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(fa)
	fb = int32(uint32(bv)>>15) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+6)) = uint8(fb)
	fc = int32(uint32(bv)>>22) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+5)) = uint8(fc)
	fd = base.I32_wrap_i64(int64(uint64(y)>>29)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(fd)
	fe = base.I32_wrap_i64(int64(uint64(y)>>36)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+3)) = uint8(fe)
	ff = base.I32_wrap_i64(int64(uint64(y)>>43)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(ff)
	fg = base.I32_wrap_i64(int64(uint64(y)>>50)) | L
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(fg)
	fh = base.I32_wrap_i64(int64(uint64(y)>>57)) | L
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fh)
	cT = 9
bj:
	bw = cF
	bx = ax
	by = cT
f:
	cU = by + bn
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cU
	cV = cU
	dD = y
	cW = bn
	cX = bw
	cY = bx
	goto B
a8:
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(P)
	bd = 1
	goto d
a9:
	eq = P & 127
	*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(eq)
	er = int32(uint32(P)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(er)
	bd = 2
	goto d
ba:
	es = m.G0
	ac = es - 16
	bP = H
	ad = 1
	a5 = ac + 3
	ar = 0
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = base.I32_wrap_i64(bP) | 128
	*(*uint8)(unsafe.Add(a, uint32(ar+(ac+6)))) = uint8(et)
	a6 = 1
	a7 = ar + a6
	dA = int64(uint64(bP) >> 7)
	if dA != 0 {
		bP = dA
		ad = ad + a6
		a5 = a5 + a6
		ar = a7
		goto bk
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+6)))
	ev = eu & 127
	*(*uint8)(unsafe.Add(a, uint32(ac)+6)) = uint8(ev)
	ce = ad & 3
	cf = 0
	if 4 <= uint32(ad) {
		goto bl
	}
	ck = ar
	cl = cf
bm:
	a9 = u + cl
	ba = ac + 6 + ck
	cm = ce
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(eA)
	bb = 1
	cn = cm - bb
	if cn != 0 {
		a9 = a9 + bb
		ba = ba - bb
		cm = cn
		goto bn
	}
bo:
	co = a7
	goto bb
bl:
	Q = a5
	a8 = cf
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = u + a8
	cg = 3
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cg))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(ew)
	ch = 1
	ci = 2
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ci))))
	*(*uint8)(unsafe.Add(a, uint32(as+ch))) = uint8(ex)
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(Q+ch))))
	*(*uint8)(unsafe.Add(a, uint32(as+ci))) = uint8(ey)
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(as+cg))) = uint8(ez)
	cj = 4
	at = a8 + cj
	if ad&-4 != at {
		Q = Q - cj
		a8 = at
		goto bp
	}
	if ce == 0 {
		goto bo
	}
	ck = at ^ -1 + a7
	cl = at
	goto bm
bc:
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(R)
	ax = cq
	bm = 1
	goto e
bd:
	cs = R & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+1)) = uint8(cs)
	eJ = int32(uint32(R)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eJ)
	ax = cs
	bm = 2
	goto e
be:
	eK = m.G0
	ae = eK - 16
	bQ = I
	af = 1
	be = ae + 3
	au = 0
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = base.I32_wrap_i64(bQ) | 128
	*(*uint8)(unsafe.Add(a, uint32(au+(ae+6)))) = uint8(eL)
	bf = 1
	bg = au + bf
	dB = int64(uint64(bQ) >> 7)
	if dB != 0 {
		bQ = dB
		af = af + bf
		be = be + bf
		au = bg
		goto bq
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+6)))
	eN = eM & 127
	*(*uint8)(unsafe.Add(a, uint32(ae)+6)) = uint8(eN)
	ct = af & 3
	cu = 0
	if 4 <= uint32(af) {
		goto br
	}
	cz = au
	cA = cu
bs:
	bi = v + cA
	bj = ae + 6 + cz
	cB = ct
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(eS)
	bk = 1
	cC = cB - bk
	if cC != 0 {
		bi = bi + bk
		bj = bj - bk
		cB = cC
		goto bt
	}
bu:
	cD = bg
	goto bf
br:
	S = be
	bh = cu
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = v + bh
	cv = 3
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(S+cv))))
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(eO)
	cw = 1
	cx = 2
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(S+cx))))
	*(*uint8)(unsafe.Add(a, uint32(av+cw))) = uint8(eP)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(S+cw))))
	*(*uint8)(unsafe.Add(a, uint32(av+cx))) = uint8(eQ)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(av+cv))) = uint8(eR)
	cy = 4
	aw = bh + cy
	if af&-4 != aw {
		S = S - cy
		bh = aw
		goto bv
	}
	if ct == 0 {
		goto bu
	}
	cz = aw ^ -1 + bg
	cA = aw
	goto bs
bg:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(y)
	bw = cE
	bx = ax
	by = 1
	goto f
bh:
	cG = base.I32_wrap_i64(y)
	cH = cG & 127
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(cH)
	cI = int32(uint32(cG)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(cI)
	bw = cI
	bx = cH
	by = 2
	goto f
bi:
	e1 = m.G0
	ag = e1 - 16
	bR = y
	ah = 1
	bo = ag + 3
	ay = 0
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = base.I32_wrap_i64(bR) | 128
	*(*uint8)(unsafe.Add(a, uint32(ay+(ag+6)))) = uint8(e2)
	bp = 1
	bq = ay + bp
	dC = int64(uint64(bR) >> 7)
	if dC != 0 {
		bR = dC
		ah = ah + bp
		bo = bo + bp
		ay = bq
		goto bw
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+6)))
	e4 = e3 & 127
	*(*uint8)(unsafe.Add(a, uint32(ag)+6)) = uint8(e4)
	cJ = ah & 3
	cK = 0
	if 4 <= uint32(ah) {
		goto bx
	}
	cP = ay
	cQ = cK
by:
	bs = w + cQ
	bt = ag + 6 + cP
	cR = cJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(e9)
	bu = 1
	cS = cR - bu
	if cS != 0 {
		bs = bs + bu
		bt = bt - bu
		cR = cS
		goto bz
	}
bA:
	cT = bq
	goto bj
bx:
	T = bo
	br = cK
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = w + br
	cL = 3
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cL))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(e5)
	cM = 1
	cN = 2
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cN))))
	*(*uint8)(unsafe.Add(a, uint32(az+cM))) = uint8(e6)
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(T+cM))))
	*(*uint8)(unsafe.Add(a, uint32(az+cN))) = uint8(e7)
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(az+cL))) = uint8(e8)
	cO = 4
	aA = br + cO
	if ah&-4 != aA {
		T = T - cO
		br = aA
		goto bB
	}
	if cJ == 0 {
		goto bA
	}
	cP = aA ^ -1 + bq
	cQ = aA
	goto by
D:
	fj = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aB = base.B2i32(fj <= 0)
	goto E
F:
	if aB != 0 {
		al = bz
		aZ = bS
		N = bA
		aI = aB
		aJ = bB
		aK = W
		aL = bC
		aM = Y
		goto aL
	}
	c0 = 0
	z = G + 32
	goto G
I:
	c3 = x * 12
	c4 = z + c3
	gt = int64(*(*int32)(unsafe.Add(a, uint32(c4))))
	aC = c3
	aQ = gt
	f = c4
	goto J
K:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aQ)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		i = e
		j = aC
		t = aQ
		k = ai
		l = f
		n = aj
		o = c
		p = ak
		q = x
		r = z
		s = 2
		goto a
	}
	goto L
M:
	gu = int64(*(*int32)(unsafe.Add(a, uint32(f)+4)))
	an = gu
	goto N
O:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, an)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		i = e
		j = aC
		t = an
		k = ai
		l = f
		n = aj
		o = c
		p = ak
		q = x
		r = z
		s = 3
		goto a
	}
	goto P
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = base.B2i32(fs <= 0)
	goto R
S:
	if aD != 0 {
		dn = aD
		bV = an
		bK = ai
		bL = aj
		bM = ak
		goto aG
	}
	c5 = 48
	c6 = 0
	goto T
V:
	fv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = fv + C
	da = c9 - 48
	gv = int64(*(*int32)(unsafe.Add(a, uint32(da))))
	aR = gv
	g = c9
	bD = da
	goto W
X:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aR)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		i = e
		j = C
		t = aR
		k = g
		l = f
		n = E
		o = c
		p = bD
		q = x
		r = z
		s = 4
		goto a
	}
	goto Y
Z:
	db = g - 44
	gw = int64(*(*int32)(unsafe.Add(a, uint32(db))))
	aS = gw
	bE = db
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aS)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		i = e
		j = C
		t = aS
		k = g
		l = f
		n = E
		o = c
		p = bE
		q = x
		r = z
		s = 5
		goto a
	}
	goto ac
ad:
	dc = g - 40
	gx = int64(*(*int32)(unsafe.Add(a, uint32(dc))))
	aT = gx
	bF = dc
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aT)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = e
		j = C
		t = aT
		k = g
		l = f
		n = E
		o = c
		p = bF
		q = x
		r = z
		s = 6
		goto a
	}
	goto ag
ah:
	dG = *(*int64)(unsafe.Add(a, uint32(G)+16))
	bT = dG
	aE = base.B2i32(dG == 0)
	goto ai
aj:
	if aE != 0 {
		bU = bT
		bJ = aE
		goto aD
	}
	dd = g - 32
	gy = *(*int64)(unsafe.Add(a, uint32(dd)))
	aU = gy
	bG = dd
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aU)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		i = e
		j = C
		t = aU
		k = g
		l = f
		n = E
		o = c
		p = bG
		q = x
		r = z
		s = 7
		goto a
	}
	goto am
an:
	de = g - 24
	gz = *(*int64)(unsafe.Add(a, uint32(de)))
	aV = gz
	bH = de
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aV)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		i = e
		j = C
		t = aV
		k = g
		l = f
		n = E
		o = c
		p = bH
		q = x
		r = z
		s = 8
		goto a
	}
	goto aq
ar:
	df = g - 16
	gA = int64(*(*int32)(unsafe.Add(a, uint32(df))))
	aW = gA
	bI = df
	goto as
at:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aW)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		i = e
		j = C
		t = aW
		k = g
		l = f
		n = E
		o = c
		p = bI
		q = x
		r = z
		s = 9
		goto a
	}
	goto au
av:
	dg = g - 8
	gB = *(*int64)(unsafe.Add(a, uint32(dg)))
	aX = gB
	aF = dg
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aX)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = e
		j = C
		t = aX
		k = g
		l = f
		n = E
		o = c
		p = aF
		q = x
		r = z
		s = 10
		goto a
	}
	goto ay
az:
	gC = *(*int64)(unsafe.Add(a, uint32(g)))
	aY = gC
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3687(m, c, d, aY)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		i = e
		j = C
		t = aY
		k = g
		l = f
		n = E
		o = c
		p = aF
		q = x
		r = z
		s = 11
		goto a
	}
	goto aC
aE:
	dh = C + 56
	aG = E + 1
	di = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dj = base.B2i32(aG < di)
	if aG < di {
		C = dh
		dF = bU
		c7 = dj
		E = aG
		c8 = bJ
		goto U
	}
	dk = dh
	dl = dj
	dm = aG
	goto aF
aH:
	aH = x + 1
	do = *(*int32)(unsafe.Add(a, uint32(G)+28))
	dp = base.B2i32(aH < do)
	if aH < do {
		c1 = dp
		dE = bV
		ai = bK
		c2 = f
		aj = bL
		ak = bM
		x = aH
		goto H
	}
	dq = dp
	dr = aH
	goto aI
aJ:
	fX = *(*int32)(unsafe.Add(a, uint32(d)))
	fY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = fY
	dt = fX
	goto aK
aM:
	m.StepsLeft = b - 1
	Fn3743(m, e, 10, N, al)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		i = e
		j = al
		t = aZ
		k = N
		l = aI
		n = aJ
		o = c
		p = aK
		q = aL
		r = aM
		s = 12
		goto a
	}
	goto aN
aO:
	if N == 0 {
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[22]))
	aN = base.B2i32(f2 == 0)
	goto aP
aQ:
	if aN != 0 {
		dw = aN
		dx = c
		goto aW
	}
	f4 = *(*int32)(unsafe.Add(a, _consts[23]))
	aO = f4
	goto aR
aS:
	m.StepsLeft = b - 1
	f6 = m.T0[aO].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		i = aO
		j = al
		t = aZ
		k = N
		l = aI
		n = aJ
		o = c
		p = aK
		q = aL
		r = aM
		s = 13
		goto a
	}
	bN = f6
	goto aT
aU:
	f9 = 28480488
	ga = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ga - bN
	gb = 28480524
	gc = *(*int32)(unsafe.Add(a, _consts[25]))
	du = gc - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = du
	dv = du
	goto aV
aX:
	ge = *(*int32)(unsafe.Add(a, _consts[26]))
	bO = ge
	goto aY
aZ:
	m.StepsLeft = b - 1
	m.T0[bO].(func(*base.Module, int32))(m, N)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		i = bO
		j = al
		t = aZ
		k = N
		l = aI
		n = aJ
		o = dx
		p = aK
		q = aL
		r = aM
		s = 14
		goto a
	}
	goto b
a0:
	m.G0 = d + 16
	goto a1
}
func Fn3704(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp, c, I, n, aK int32
	var ao, bq, br, bs, bt, bu, bv, bw, f, bx, by, J, bz, bA, bB, B int32
	var e, bC, aL, bD, aM, bE, bF, K, bG, aN, aO, bH, bI, L, bJ, bK int32
	var N, bL, bM, aP, bN, t, bO, bP, bQ, C, bR, bS, bT, o, bU, bV int32
	var O, bW, bX, bY, ap, bZ, b0, b1, aq, b2, b3, b4, P, b5, ar, aQ int32
	var b6, b7, Q, b8, b9, ca, u, cb, aR, aS, aT, d, cc, cd, ce, D int32
	var cf, aU, cg, ch, ci, R, cj, aV, aW, ck, cl, S, cm, cn, T, co int32
	var cp, cq, v, cr, cs, ct, cu, U, cv, cw, cx, l, cy, cz, cA, V int32
	var cB, cC, cD, as, cE, cF, cG, at, cH, cI, cJ, W, cK, aX, au, cL int32
	var cM, X, cN, cO, cP, w, cQ, aY, aZ, av, Y, cR, a0, Z, aa, cS int32
	var a1, ab, cT, cU, ac, cV, cW, ad, cX, cY, cZ, aw, c0, c1, c2, c3 int32
	var c4, a2, a3, a4, ae, c5, c6, E, c7, c8, c9, af, ag, ah, da, ax int32
	var ay, az, db, a5, a6, a7, aA, dc, a8, a9, ba, dd, aB, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, g, h, i, j, do, dp, dq, dr, ds int32
	var dt, q, du, dv, dw int32
	var dx, dy, F, r, aC, bb, x, bc, ai, y, aj, z, aD, aE, aF, s int64
	var aG, ak, A, al, aH, am, G, an, aI, bd, be, bf, aJ, k int64
	_, _, _, _, _, _ = b0, b3, cF, cI, c1, c3
	H = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	c = l0
	I = l1
	F = l2
	n = H
	aK = H
	ao = H
	r = 0
j:
	bq = m.G1
	if bq == 2 {
		goto k
	}
	f = H
l:
	bx = m.G1
	if bx == 0 {
		goto m
	}
	J = aK
n:
	bz = m.G1
	if bz == 0 {
		goto o
	}
	B = J
	e = ao
p:
	bC = m.G1
	if B != 0 {
		goto q
	}
	aL = 1
r:
	if aL != 0 {
		goto s
	}
	aO = B
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	L = aO
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	N = L
x:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	t = N
z:
	bO = m.G1
	if bO == 0 {
		goto A
	}
	C = n
	y = r
B:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	o = t
D:
	bU = m.G1
	if bU == 0 {
		goto E
	}
	O = C
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	ap = O
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	ar = ap
	aQ = o
	aj = y
J:
	b6 = m.G1
	if b6 == 0 {
		goto K
	}
	Q = aQ
L:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	u = Q
N:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	aS = ar
P:
	aT = aS
	d = u
	z = aj
Q:
	cc = m.G1
	if cc == 0 {
		goto R
	}
	D = aT
S:
	cf = m.G1
	if D != 0 {
		goto T
	}
	aU = 1
U:
	if aU != 0 {
		goto V
	}
	aW = D
W:
	ck = m.G1
	if ck == 0 {
		goto X
	}
	S = aW
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	T = S
aa:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 6) != 0 {
		goto ab
	}
	v = e
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	U = T
	A = z
ae:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	l = v
ag:
	cy = m.G1
	if cy == 0 {
		goto ah
	}
	V = U
ai:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
	as = V
ak:
	cE = m.G1
	if cE == 0 {
		goto al
	}
	aX = as
	au = l
	al = A
am:
	cL = m.G1
	if cL == 0 {
		goto an
	}
	X = aX
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 9) != 0 {
		goto ap
	}
	w = au
aq:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
	aZ = X
as:
	av = aZ
	Y = w
	aH = al
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	Z = av
	aa = Y
	am = aH
b:
	cS = m.G1
	if cS == 0 {
		goto av
	}
aw:
	a1 = Z
	ab = aa
	G = am
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	ac = a1
az:
	cV = m.G1
	if cV == 0 {
		goto aA
	}
	ad = ac
aB:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 10) != 0 {
		goto aC
	}
	aw = ab
aD:
	c0 = m.G1
	if c0 == 0 {
		goto aE
	}
	a3 = ad
aF:
	a4 = a3
	ae = aw
aG:
	c5 = m.G1
	if c5 == 0 {
		goto aH
	}
	E = a4
aI:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 11) != 0 {
		goto aJ
	}
aK:
	c9 = m.G1
	if c9 == 0 {
		goto aL
	}
	af = E
	ag = d
	ah = ae
	an = G
c:
	da = m.G1
	if da == 0 {
		goto aM
	}
aN:
	ax = af
	ay = ag
	az = ah
	aI = an
f:
	db = m.G1
	if db != 0 {
		goto aO
	}
	a5 = 7
aP:
	a6 = ax
	a7 = az
	bd = aI
	aA = a5
aQ:
	dc = m.G1
	if dc == 0 {
		goto aR
	}
aS:
	a8 = a6
	a9 = aA
	ba = a7
	be = bd
aT:
	dd = m.G1
	if dd == 0 {
		goto aU
	}
	aB = a9
	aJ = be
aV:
	de = m.G1
	if de == 0 {
		goto aW
	}
aX:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 12) != 0 {
		goto aY
	}
g:
	dl = m.G1
	if dl == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 36
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	dx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dy = *(*int64)(unsafe.Add(a, uint32(p)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = bl
	I = bp
	F = dx
	n = bm
	aK = bn
	ao = bo
	r = dy
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = j
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = k
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 36
	m.StepsLeft = b
	return 0
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	f = bw
	goto l
m:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	J = by
	goto n
o:
	if J != 0 {
		a8 = n
		a9 = J
		ba = ao
		be = r
		goto aT
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = *(*int32)(unsafe.Add(a, _consts[32]))
	B = bB
	e = bA
	goto p
q:
	aL = bC
	goto r
s:
	bD = m.G1
	aM = 0
	if base.B2i32(bD == aM)|base.B2i32(f == aM) != 0 {
		goto a0
	}
	K = B
a1:
	bG = m.G1
	if K != 0 {
		goto a2
	}
	aN = 1
a3:
	if aN == 0 {
		af = n
		ag = K
		ah = e
		an = r
		goto c
	}
	aO = K
	goto t
a0:
	m.StepsLeft = b - 1
	bE = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		g = n
		h = B
		i = e
		k = r
		j = 0
		goto a
	}
	K = bE
	goto a1
a2:
	aN = bG
	goto a3
u:
	bI = *(*int32)(unsafe.Add(a, _consts[22]))
	L = base.B2i32(bI == 0)
	goto v
w:
	if L != 0 {
		ar = n
		aQ = L
		aj = r
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, _consts[39]))
	N = bK
	goto x
y:
	m.StepsLeft = b - 1
	bM = m.T0[N].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aP = 1
	bN = m.G1
	if bN == aP {
		g = n
		h = N
		i = e
		k = r
		j = aP
		goto a
	}
	t = bM
	goto z
A:
	bP = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(bP) <= 23 {
		goto a4
	}
a5:
	aC = *(*int64)(unsafe.Add(a, _consts[41]))
	if aC <= 0 {
		ai = aC
		goto d
	}
	bb = base.I64_extend_i32_s(t)
	x = int64(*(*uint32)(unsafe.Add(a, _consts[24])))
	if aC-bb <= x {
		goto a6
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	ai = x
d:
	bQ = *(*int32)(unsafe.Add(a, _consts[43]))
	C = bQ
	y = ai
	goto B
a4:
	*(*int32)(unsafe.Add(a, _consts[40])) = 24
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	bc = *(*int64)(unsafe.Add(a, _consts[44]))
	if bc == 0 {
		ai = x
		goto d
	}
	if x < bc-bb {
		ai = x
		goto d
	}
	af = n
	ag = t
	ah = e
	an = x
	goto c
C:
	m.StepsLeft = b - 1
	bS = m.T0[C].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		g = C
		h = t
		i = e
		k = y
		j = 2
		goto a
	}
	o = bS
	goto D
E:
	if o == 0 {
		af = C
		ag = o
		ah = e
		an = y
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, _consts[23]))
	O = bV
	goto F
G:
	m.StepsLeft = b - 1
	bX = m.T0[O].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = O
		h = o
		i = e
		k = y
		j = 3
		goto a
	}
	ap = bX
	goto H
I:
	b0 = 28480488
	b1 = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = b1 + ap
	*(*int32)(unsafe.Add(a, _consts[24])) = aq
	b2 = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(b2) < uint32(aq) {
		goto a7
	}
a8:
	b3 = 28480524
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	P = b4 + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = P
	b5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(b5) < uint32(P) {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	aT = P
	d = o
	z = y
	goto Q
a7:
	*(*int32)(unsafe.Add(a, _consts[45])) = aq
	goto a8
a9:
	*(*int32)(unsafe.Add(a, _consts[46])) = P
	goto ba
K:
	b7 = *(*int32)(unsafe.Add(a, _consts[43]))
	Q = b7
	goto L
M:
	m.StepsLeft = b - 1
	b9 = m.T0[Q].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		g = ar
		h = Q
		i = e
		k = aj
		j = 4
		goto a
	}
	u = b9
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	aR = base.B2i32(u == 0)
	if u == 0 {
		ax = aR
		ay = u
		az = e
		aI = aj
		goto f
	}
	aS = aR
	goto P
R:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1024
	cd = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	ce = *(*int32)(unsafe.Add(a, _consts[32]))
	D = ce
	goto S
T:
	aU = cf
	goto U
V:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 5) != 0 {
		goto bb
	}
	R = D
bc:
	cj = m.G1
	if R != 0 {
		goto bd
	}
	aV = 1
be:
	if aV == 0 {
		Z = R
		aa = e
		am = z
		goto b
	}
	aW = R
	goto W
bb:
	m.StepsLeft = b - 1
	ch = Fn2247(m)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = D
		h = d
		i = e
		k = z
		j = 5
		goto a
	}
	R = ch
	goto bc
bd:
	aV = cj
	goto be
X:
	cl = *(*int32)(unsafe.Add(a, _consts[22]))
	S = base.B2i32(cl == 0)
	goto Y
Z:
	if S != 0 {
		aX = S
		au = e
		al = z
		goto am
	}
	cn = *(*int32)(unsafe.Add(a, _consts[39]))
	T = cn
	goto aa
ab:
	m.StepsLeft = b - 1
	cp = m.T0[T].(func(*base.Module, int32) int32)(m, 4096)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		g = T
		h = d
		i = e
		k = z
		j = 6
		goto a
	}
	v = cp
	goto ac
ad:
	cs = *(*int32)(unsafe.Add(a, _consts[40]))
	if uint32(cs) <= 4095 {
		goto bf
	}
bg:
	aE = *(*int64)(unsafe.Add(a, _consts[41]))
	if aE <= 0 {
		ak = aE
		goto e
	}
	aF = base.I64_extend_i32_s(v)
	s = int64(*(*uint32)(unsafe.Add(a, _consts[24])))
	if aE-aF <= s {
		goto bh
	}
	*(*int32)(unsafe.Add(a, _consts[42])) = 0
	ak = s
e:
	cu = *(*int32)(unsafe.Add(a, _consts[43]))
	U = cu
	A = ak
	goto ae
bf:
	*(*int32)(unsafe.Add(a, _consts[40])) = 4096
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[42])) = 1
	aG = *(*int64)(unsafe.Add(a, _consts[44]))
	if aG == 0 {
		ak = s
		goto e
	}
	ct = base.B2i32(aG-aF <= s)
	if aG-aF <= s {
		Z = ct
		aa = v
		am = s
		goto b
	}
	ak = s
	goto e
af:
	m.StepsLeft = b - 1
	cw = m.T0[U].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		g = U
		h = d
		i = v
		k = A
		j = 7
		goto a
	}
	l = cw
	goto ag
ah:
	cz = base.B2i32(l == 0)
	if l == 0 {
		Z = cz
		aa = l
		am = A
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, _consts[23]))
	V = cA
	goto ai
aj:
	m.StepsLeft = b - 1
	cC = m.T0[V].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		g = V
		h = d
		i = l
		k = A
		j = 8
		goto a
	}
	as = cC
	goto ak
al:
	cF = 28480488
	cG = *(*int32)(unsafe.Add(a, _consts[24]))
	at = cG + as
	*(*int32)(unsafe.Add(a, _consts[24])) = at
	cH = *(*int32)(unsafe.Add(a, _consts[45]))
	if uint32(cH) < uint32(at) {
		goto bi
	}
bj:
	cI = 28480524
	cJ = *(*int32)(unsafe.Add(a, _consts[25]))
	W = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[25])) = W
	cK = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(cK) < uint32(W) {
		goto bk
	}
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	av = W
	Y = l
	aH = A
	goto at
bi:
	*(*int32)(unsafe.Add(a, _consts[45])) = at
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[46])) = W
	goto bl
an:
	cM = *(*int32)(unsafe.Add(a, _consts[43]))
	X = cM
	goto ao
ap:
	m.StepsLeft = b - 1
	cO = m.T0[X].(func(*base.Module, int32) int32)(m, 4096)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = X
		h = d
		i = au
		k = al
		j = 9
		goto a
	}
	w = cO
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	aY = base.B2i32(w == 0)
	if w == 0 {
		a1 = aY
		ab = w
		G = al
		goto ax
	}
	aZ = aY
	goto as
au:
	a0 = 0
	base.MemoryFill(m, Y, a0, int32(4096))
	a6 = av
	a7 = Y
	bd = aH
	aA = a0
	goto aQ
av:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto aw
ay:
	cU = *(*int32)(unsafe.Add(a, _consts[22]))
	ac = base.B2i32(cU == 0)
	goto az
aA:
	if ac != 0 {
		a4 = ac
		ae = ab
		goto aG
	}
	cW = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = cW
	goto aB
aC:
	m.StepsLeft = b - 1
	cY = m.T0[ad].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		g = ad
		h = d
		i = ab
		k = G
		j = 10
		goto a
	}
	aw = cY
	goto aD
aE:
	c1 = 28480488
	c2 = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = c2 - aw
	c3 = 28480524
	c4 = *(*int32)(unsafe.Add(a, _consts[25]))
	a2 = c4 - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = a2
	a3 = a2
	goto aF
aH:
	c6 = *(*int32)(unsafe.Add(a, _consts[26]))
	E = c6
	goto aI
aJ:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = E
		h = d
		i = ae
		k = G
		j = 11
		goto a
	}
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	ax = E
	ay = d
	az = ae
	aI = G
	goto f
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	goto aN
aO:
	a5 = ay
	goto aP
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA
	goto aS
aU:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aB = base.B2i32(F < bf)
	aJ = bf
	goto aV
aW:
	if aB != 0 {
		goto h
	}
	if F == aJ {
		goto bm
	}
bn:
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+140))
	di = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if di <= dh {
		goto g
	}
h:
	goto aX
bm:
	df = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if df == 0 {
		goto h
	}
	goto bn
aY:
	m.StepsLeft = b - 1
	Fn3696(m, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = a8
		h = aB
		i = ba
		k = aJ
		j = 12
		goto a
	}
	goto g
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	if I == 0 {
		goto bo
	}
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	m.StepsLeft = b
	return dn
bo:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dm + 1
	goto bp
}
func Fn3820(m *base.Module, l0 int32, l1 int32) {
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
	ai = 0
	A = j
	E = j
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
	R = bc
	bK = bH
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
		be = J
		a3 = f
		a4 = l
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
	cJ = bd
	ct = f
	cu = l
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
	be = cJ
	a3 = ct
	a4 = cu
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
	bf = be
	a8 = a3
	a9 = a4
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
	ai = eS
	A = cX
	E = cY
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
		bf = ai
		a8 = A
		a9 = E
		goto aW
	}
	db = *(*int32)(unsafe.Add(a, _consts[32]))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i = dc*12 + 32
	S = db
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
	df = Fn2247(m)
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
		x = ai
		u = A
		v = E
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
	dk = Fn2251(m, aj)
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
		x = aj
		u = A
		v = E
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
		be = bb
		a3 = A
		a4 = E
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
		cJ = bc
		ct = A
		cu = E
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
	dw = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dz = Fn2247(m)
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
		x = R
		u = f
		v = l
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
	dE = Fn2251(m, ak)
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
		x = ak
		u = f
		v = l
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
	dN = *(*int32)(unsafe.Add(a, _consts[22]))
	az = base.B2i32(dN == 0)
	goto ah
ai:
	if az != 0 {
		b1 = az
		aQ = U
		goto ao
	}
	dP = *(*int32)(unsafe.Add(a, _consts[23]))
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
		x = J
		u = f
		v = l
		w = 4
		goto a
	}
	aP = dR
	goto al
am:
	dU = 28480488
	dV = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = dV - aP
	dW = 28480524
	dX = *(*int32)(unsafe.Add(a, _consts[25]))
	bZ = dX - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = bZ
	b0 = bZ
	goto an
ap:
	dZ = *(*int32)(unsafe.Add(a, _consts[26]))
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
		x = J
		u = f
		v = l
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
	d6 = *(*int32)(unsafe.Add(a, _consts[22]))
	aD = base.B2i32(d6 == 0)
	goto aA
aB:
	if aD != 0 {
		cc = aD
		goto aH
	}
	d8 = *(*int32)(unsafe.Add(a, _consts[23]))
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
		x = J
		u = f
		v = l
		w = 6
		goto a
	}
	aR = ea
	goto aE
aF:
	ed = 28480488
	ee = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, _consts[24])) = ee - aR
	ef = 28480524
	eg = *(*int32)(unsafe.Add(a, _consts[25]))
	ca = eg - 1
	*(*int32)(unsafe.Add(a, _consts[25])) = ca
	cb = ca
	goto aG
aI:
	ei = *(*int32)(unsafe.Add(a, _consts[26]))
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
		x = J
		u = f
		v = l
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
		R = bd
		bK = f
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
	ew = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ez = Fn2247(m)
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
		x = bf
		u = a8
		v = a9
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
	eE = Fn2254(m, af, bg)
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
		x = bg
		u = a8
		v = a9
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
func Fn4045(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, fo, fp, fq, fr, fs, f, ft, fu, fv, fw, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, d, aL, cS, bR, H, bS, y, z, am, A, cT, B int32
	var C, fG, fH, fI, fJ, fK, fL, fM, i, fN, cU, cV, bT, aM, fO, cW int32
	var fP, fQ, an, fR, fS, cX, cY, cZ, fT, c0, aN, D, S, fU, c1, c2 int32
	var c3, fV, c4, aO, bU, fW, fX, c5, fY, bV, fZ, c6, c, aP, f0, ao int32
	var f1, c7, f2, aQ, f3, f4, f5, f6, f7, T, f8, f9, ga, gb, gc, gd int32
	var U, aR, aS, c8, c9, da, ge, gf, gg, gh, gi, gj, gk, bW, gl, gm int32
	var aT, db, dc, gn, gp, gq, aU, ap, bX, gr, dd, de, gs, gt, I, gu int32
	var gv, df, V, bY, aV, bZ, gw, dg, dh, di, dj, gx, dk, dl, dm, dn int32
	var do, gy, dp, gz, gA, dq, dr, ds, dt, du, gB, gC, gD, gE, gF, gG int32
	var W, gH, gI, gJ, dv, gK, b0, gL, b1, gM, dw, aW, gN, b2, gO, gP int32
	var gQ, gR, gS, X, gT, gU, gV, gW, gX, gY, b3, aX, aY, aZ, dx, dy int32
	var gZ, g0, g1, g2, g3, g4, g5, b4, g6, g7, b5, dz, g8, g9, ha, a0 int32
	var a1, b6, hb, dA, dB, hc, hd, J, he, hf, dC, a2, a3, b7, hg, dD int32
	var dE, dF, hh, dG, dH, dI, dJ, hi, dK, hj, hk, dL, dM, dN, dO, hl int32
	var hm, hn, ho, hp, hq, Y, hr, hs, ht, dP, hu, aq, hv, dQ, dR, a4 int32
	var a5, hw, dS, hx, hy, b8, hz, dT, dU, ar, e, hA, b9, hB, ca, a6 int32
	var cb, a7, hC, N, a8, dV, dW, cc, cd, ce, dX, dY, dZ, d0, d1, O int32
	var Z, as, a9, d2, d3, d4, d5, E, hD, d6, d7, d8, d9, ea, hE, eb int32
	var hF, cf, ec, ed, ee, P, F, aa, ef, eg, hG, eh, cg, ab, hH, ei int32
	var hI, hJ, ej, ek, el, ba, bb, hK, hL, hM, ch, hN, bc, bd, at, hO int32
	var hP, be, bf, bg, hQ, hR, hS, bh, hT, em, en, eo, ci, cj, ck, hU int32
	var hV, ep, cl, eq, er, es, et, eu, ev, ew, hW, ex, ey, ez, cm, eA int32
	var bi, cn, co, cp, eB, au, av, hX, cq, cr, hY, cs, hZ, h0, h1, h2 int32
	var h3, ct, h4, h5, h6, cu, eC, cv, h7, h8, h9, ia, ib, ic, id, cw int32
	var ie, ig, bj, ih, eD, ii, ij, aw, ik, eE, il, im, eF, cx, in, io int32
	var eG, ip, iq, eH, eI, eJ, ir, is, it, iu, iv, iw, cy, ix, iy, iz int32
	var eK, iA, ac, iB, eL, ad, eM, K, ax, bk, eN, eO, ay, Q, iC, eP int32
	var bl, bm, iD, eQ, iE, iF, iG, eR, eS, eT, eU, L, eV, ae, j, eW int32
	var R, eX, cz, iH, bn, iI, iJ, iK, eY, eZ, iL, bo, bp, bq, iM, br int32
	var iN, iO, iP, iQ, iR, bs, iS, iT, iU, iV, k, cA, az, e0, iW, iX int32
	var iY, iZ, i0, i1, i2, bt, i3, af, i4, i5, e1, e2, e3, aA, aB, i6 int32
	var cB, e4, i7, e5, i8, i9, ja, e6, jb, e7, bu, jc, jd, e8, je, cC int32
	var jf, aC, bv, bw, jg, jh, ji, cD, cE, cF, cG, jj, jk, jl, jm, jn int32
	var jo, bx, jp, jq, jr, e9, js, by, jt, cH, fa, cI, ju, ag, jv, jw int32
	var fb, fc, jx, bz, bA, cJ, bB, cK, jy, jz, jA, fd, cL, cM, cN, jB int32
	var bC, bD, aD, cO, aE, bE, bF, jC, jD, bG, jE, bH, jF, jG, jH, jI int32
	var jJ, aF, jK, jL, jM, jN, jO, G, ah, aG, fe, aH, jP, jQ, jR, jS int32
	var jT, jU, jV, aI, jW, ai, jX, jY, ff, fg, cP, aj, ak, jZ, bI, cQ int32
	var cR, j0, fh, j1, j2, fi, j3, fj, j4, fk, bJ, j5, j6, fl, j7, aJ int32
	var j8, j9, ka, kb, bK, bL, bM, kc, kd, ke, bN, bO, bP, bQ, kf, kg int32
	var kh, ki, kj, kk, aK, kl, km, kn, fm, ko, fn, kp, al, kq, l, n int32
	var o, p, q, r, s, t, u, v, w, x, kr, ks, kt, ku, kv, kw int32
	var g, kx, ky, kz int32
	_ = io
	h = 0
	fo = m.G1
	if fo == 2 {
		goto x
	}
	d = l0
	aL = l1
	cS = h
	bR = h
	H = h
	bS = h
	y = h
	z = h
	am = h
	A = h
	cT = h
	B = h
	C = h
y:
	fG = m.G1
	if fG == 2 {
		goto z
	}
	i = h
A:
	fN = m.G1
	if fN == 0 {
		goto B
	}
	bT = cS
	aM = cT
C:
	fO = m.G1
	cW = 0
	if base.B2i32(fO == cW)|base.B2i32(i == cW) != 0 {
		goto D
	}
	an = bT
E:
	fR = m.G1
	if fR == 0 {
		goto F
	}
	aN = aL
	D = bR
	S = bS
G:
	fU = m.G1
	if fU == 0 {
		goto H
	}
	aO = aN
	bU = an
I:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	bV = am
K:
	fZ = m.G1
	if fZ == 0 {
		al = bV
		goto b
	}
	c6 = aO
	c = bU
	aP = bV
L:
	f0 = m.G1
	if f0 == 0 {
		goto M
	}
	ao = c6
N:
	f1 = m.G1
	if ao != 0 {
		goto O
	}
	c7 = 1
P:
	if c7 != 0 {
		goto Q
	}
	b1 = aP
R:
	gM = m.G1
	if gM == 0 {
		goto S
	}
	aW = ao
T:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(i == 3) != 0 {
		goto U
	}
	aq = b1
V:
	hv = m.G1
	if hv == 0 {
		goto W
	}
	a4 = aW
	a5 = D
X:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
	b8 = H
Z:
	hz = m.G1
	if hz == 0 {
		goto aa
	}
ab:
	dT = a4
	dU = a5
	ar = b8
	e = aq
ac:
	hA = m.G1
	if hA == 0 {
		goto ad
	}
	a6 = dT
	cb = dU
	a7 = S
ae:
	hC = m.G1
	if hC == 0 {
		goto af
	}
	dY = cb
	dZ = ar
	d0 = a7
	d1 = z
	O = A
	Z = B
	as = C
ag:
	a9 = a6
	d2 = dY
	d3 = dZ
	d4 = d0
	d5 = y
	E = d1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = m.G1
	if hD == 0 {
		goto ai
	}
	ed = a9
	ee = d2
	P = d4
aj:
	F = ed
	aa = ee
	ef = d3
	eg = d5
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = m.G1
	if hG == 0 {
		goto al
	}
	cg = ef
	ab = eg
am:
	hH = m.G1
	if hH == 0 {
		goto an
	}
	ba = cg
	bb = ab
ao:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(i == 5) != 0 {
		goto ap
	}
	ch = F
aq:
	hN = m.G1
	if hN == 0 {
		eo = ch
		ci = aa
		cj = ba
		ck = bb
		goto ar
	}
	bc = ch
	bd = ba
	at = bb
k:
	hO = m.G1
	if hO == 0 {
		goto as
	}
	be = bc
	bf = aa
	bg = bd
at:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(i == 6) != 0 {
		goto au
	}
	bh = bg
av:
	hT = m.G1
	if hT == 0 {
		goto aw
	}
	en = bh
ax:
	eo = be
	ci = bf
	cj = en
	ck = at
ar:
	hU = m.G1
	if hU == 0 {
		goto ay
	}
	ep = eo
	cl = ci
	eq = cj
	er = P
	es = ck
	et = E
	eu = O
	ev = Z
	ew = as
az:
	hW = m.G1
	if hW == 0 {
		goto aA
	}
	ey = ep
	ez = eq
aB:
	cm = ey
	eA = cl
	bi = ez
	cn = er
	co = es
	cp = et
	eB = eu
	au = ev
	av = ew
aC:
	hX = m.G1
	if hX == 0 {
		goto aD
	}
	cq = eA
	cr = eB
aE:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(i == 7) != 0 {
		goto aF
	}
	ac = cm
aG:
	iB = m.G1
	if iB == 0 {
		goto aH
	}
	eL = ac
	ad = bi
	eM = cp
aI:
	K = eL
	ax = c
	bk = cq
	eN = cn
	eO = co
	ay = eM
	Q = cr
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = m.G1
	if iC == 0 {
		goto aK
	}
	bl = eN
	bm = eO
aL:
	iD = m.G1
	if iD == 0 {
		goto aM
	}
	eT = K
	eU = bk
	L = bl
	eV = bm
	ae = ay
aN:
	j = eT
	eW = ax
	R = eU
	eX = eV
	cz = Q
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = m.G1
	if iH == 0 {
		goto aP
	}
	bo = eW
	bp = eX
	bq = cz
aQ:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(i == 8) != 0 {
		goto aR
	}
	by = bo
aS:
	jt = m.G1
	if jt == 0 {
		goto aT
	}
	cJ = by
	bB = bp
	cK = bq
aU:
	jy = m.G1
	if base.B2i32(jy == 0)|base.B2i32(i == 9) != 0 {
		goto aV
	}
	fd = cJ
aW:
	cL = fd
	cM = bB
	cN = cK
aX:
	jB = m.G1
	if jB == 0 {
		goto aY
	}
	bC = j
	bD = cL
	aD = R
	cO = L
	aE = cM
	bE = ae
	bF = cN
l:
	jC = m.G1
	if jC == 0 {
		goto aZ
	}
	bG = cO
a0:
	jE = m.G1
	if base.B2i32(jE == 0)|base.B2i32(i == 10) != 0 {
		goto a1
	}
	fn = bG
a2:
	kp = m.G1
	if kp == 0 {
		goto a3
	}
	al = e
b:
	kq = m.G1
	if kq == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 52
	fs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(f)))
	fu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+32))
	fB = *(*int32)(unsafe.Add(a, uint32(f)+36))
	fC = *(*int32)(unsafe.Add(a, uint32(f)+40))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+44))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+48))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ft
	aL = fF
	cS = fu
	bR = fv
	H = fx
	bS = fw
	y = fy
	z = fz
	am = fB
	A = fA
	cT = fC
	B = fD
	C = fE
	goto y
a:
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(ks))) = x
	kt = m.G2
	ku = m.G2
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	*(*int32)(unsafe.Add(a, uint32(kt))) = kv + 4
	kw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 52
	m.StepsLeft = b
	return 0
z:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 4
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	i = fM
	goto A
B:
	cU = m.G0
	cV = cU - 16
	m.G0 = cV
	bT = cU
	aM = cV
	goto C
D:
	m.StepsLeft = b - 1
	fP = Fn7622(m, aL, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		l = aL
		n = bT
		o = bR
		p = H
		q = bS
		r = y
		s = z
		t = am
		u = A
		v = B
		w = C
		x = 0
		goto a
	}
	an = fP
	goto E
F:
	fS = *(*int32)(unsafe.Add(a, _consts[47]))
	cX = *(*int32)(unsafe.Add(a, uint32(an)))
	cY = 0
	cZ = base.B2i32(cX&8192 == cY)
	if cZ == cY {
		goto a5
	}
	fT = *(*int32)(unsafe.Add(a, uint32(an+12)))
	c0 = fT
a6:
	aN = c0
	D = fS
	S = cZ
	goto G
a5:
	c0 = int32(uint32(cX)>>15) & 127
	goto a6
H:
	if aN != 0 {
		c6 = aN
		c = an
		aP = am
		goto L
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	c2 = 0
	c3 = base.B2i32(c1&8192 == c2)
	if c3 == c2 {
		goto a7
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	c4 = fV
a8:
	aO = c4
	bU = c3
	goto I
a7:
	c4 = int32(uint32(c1)>>15) & 127
	goto a8
J:
	m.StepsLeft = b - 1
	fX = Fn3996(m, d, D, 0, aO)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	fY = m.G1
	if fY == c5 {
		l = aO
		n = bU
		o = D
		p = H
		q = S
		r = y
		s = z
		t = am
		u = A
		v = B
		w = C
		x = c5
		goto a
	}
	bV = fX
	goto K
M:
	ao = 0
	goto N
O:
	c7 = f1
	goto P
Q:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(i == 2) != 0 {
		goto a9
	}
	b0 = aP
ba:
	gL = m.G1
	if gL == 0 {
		dT = ao
		dU = D
		ar = H
		e = b0
		goto ac
	}
	b1 = b0
	goto R
a9:
	aQ = 0
	f3 = m.G1
	if f3 == 2 {
		goto bb
	}
	U = D
	aR = 8199
	aS = 24
	c8 = aQ
	c9 = aQ
	da = aQ
bc:
	ge = m.G1
	if ge == 2 {
		goto bd
	}
	bW = aQ
be:
	gl = m.G1
	if gl == 0 {
		goto bf
	}
	aU = c8
	ap = c9
	bX = da
bg:
	gr = m.G1
	dd = 0
	if base.B2i32(gr == dd)|base.B2i32(bW == dd) != 0 {
		goto bh
	}
	I = aS
bi:
	gu = m.G1
	gv = m.G1
	if gv != 0 {
		goto bj
	}
	df = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if I&3 != 0 {
		bY = U
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if V&31 != 26 {
		bY = V
		goto e
	}
	if V&127002 == 53274 {
		bY = V
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V & -131078
	dh = V
	di = df
	dj = ap
bk:
	gx = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dk = dh
	dl = di
	dm = dj
	dn = base.B2i32(gx&64 == 0)
bl:
	if dn != 0 {
		goto bm
	}
	do = 1
bn:
	if do != 0 {
		goto bo
	}
bp:
	gA = m.G1
	if gA == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gK = m.G1
	if gK == 1 {
		l = ao
		n = c
		o = D
		p = H
		q = S
		r = y
		s = z
		t = aP
		u = A
		v = B
		w = C
		x = 2
		goto a
	}
	b0 = dv
	goto ba
bb:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 24
	f7 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f7)))
	f8 = *(*int32)(unsafe.Add(a, uint32(T)))
	f9 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gc = *(*int32)(unsafe.Add(a, uint32(T)+20))
	gd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = f8
	aR = gd
	aS = f9
	c8 = ga
	c9 = gb
	da = gc
	goto bc
n:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = du
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = dr
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ds
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dt
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = bX
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 24
	dv = 0
	goto m
bd:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bW = gk
	goto be
bf:
	gm = m.G0
	aT = gm - 16
	m.G0 = aT
	m.StepsLeft = b - 1
	db = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = db
	dc = 12
	gn = *(*int32)(unsafe.Add(a, uint32(db+28)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn+dc)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp+328)))
	aU = aT
	ap = gq
	bX = aT + dc
	goto bg
bh:
	de = 1
	m.StepsLeft = b - 1
	gs = Fn5599(m, ap, U, aR, de, aS, bX)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == de {
		dq = U
		dr = aR
		ds = aS
		dt = ap
		du = 0
		goto n
	}
	I = gs
	goto bi
bj:
	dk = U
	dl = aR
	dm = ap
	dn = U
	goto bl
e:
	aV = int32(uint32(df-12) >> 2)
	bZ = 127
	gw = base.B2i32(uint32(aV) < uint32(bZ))
	if uint32(aV) < uint32(bZ) {
		goto br
	}
	dg = bZ
bs:
	*(*int32)(unsafe.Add(a, uint32(I+8))) = dg<<19 | 1610612736
	dh = bY
	di = aV
	dj = gw
	goto bk
br:
	dg = aV
	goto bs
bm:
	do = gu
	goto bn
bo:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(bW == 1) != 0 {
		goto bt
	}
bu:
	goto bp
bt:
	m.StepsLeft = b - 1
	Fn5600(m, I)
	a = m.M
	b = m.StepsLeft
	dp = 1
	gz = m.G1
	if gz == dp {
		dq = dk
		dr = dl
		ds = I
		dt = dm
		du = dp
		goto n
	}
	goto bu
bq:
	m.G0 = aU + 16
	dv = I
	goto m
S:
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = dw
	aW = dw
	goto T
U:
	b2 = 0
	gO = m.G1
	if gO == 2 {
		goto bv
	}
	b3 = aW
	aX = D
	aY = 7
	aZ = 24
	dx = b2
	dy = b2
bw:
	gZ = m.G1
	if gZ == 2 {
		goto bx
	}
	b4 = b2
by:
	g6 = m.G1
	if g6 == 0 {
		goto bz
	}
	a0 = b3
	a1 = dx
	b6 = dy
bA:
	hb = m.G1
	dA = 0
	if base.B2i32(hb == dA)|base.B2i32(b4 == dA) != 0 {
		goto bB
	}
	J = a0
bC:
	he = m.G1
	hf = m.G1
	if hf != 0 {
		goto bD
	}
	dC = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if J&3 != 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a2&31 != 26 {
		goto f
	}
	if a2&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a2 & -131078
	dE = a2
	dF = dC
bE:
	hh = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
	dG = dE
	dH = dF
	dI = base.B2i32(hh&64 == 0)
bF:
	if dI != 0 {
		goto bG
	}
	dJ = 1
bH:
	if dJ != 0 {
		goto bI
	}
bJ:
	hk = m.G1
	if hk == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hu = m.G1
	if hu == 1 {
		l = aW
		n = c
		o = D
		p = H
		q = S
		r = y
		s = z
		t = b1
		u = A
		v = B
		w = C
		x = 3
		goto a
	}
	aq = dP
	goto V
bv:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 24
	gS = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(X)))
	gU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gW = *(*int32)(unsafe.Add(a, uint32(X)+16))
	gX = *(*int32)(unsafe.Add(a, uint32(X)+20))
	gY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b3 = gT
	aX = gY
	aY = gU
	aZ = gV
	dx = gW
	dy = gX
	goto bw
p:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = dO
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = dM
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = b6
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 24
	dP = 0
	goto o
bx:
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 4
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	b4 = g5
	goto by
bz:
	g7 = m.G0
	b5 = g7 - 16
	m.G0 = b5
	dz = 12
	g8 = *(*int32)(unsafe.Add(a, uint32(b3+28)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8+dz)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9+328)))
	a0 = ha
	a1 = b5
	b6 = b5 + dz
	goto bA
bB:
	dB = 1
	m.StepsLeft = b - 1
	hc = Fn5599(m, a0, aX, aY, dB, aZ, b6)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == dB {
		dL = a0
		dM = aY
		dN = aZ
		dO = 0
		goto p
	}
	J = hc
	goto bC
bD:
	dG = aY
	dH = aZ
	dI = aX
	goto bF
f:
	a3 = int32(uint32(dC-12) >> 2)
	b7 = 127
	hg = base.B2i32(uint32(a3) < uint32(b7))
	if uint32(a3) < uint32(b7) {
		goto bL
	}
	dD = b7
bM:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = dD<<19 | 1610612736
	dE = hg
	dF = a3
	goto bE
bL:
	dD = a3
	goto bM
bG:
	dJ = he
	goto bH
bI:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(b4 == 1) != 0 {
		goto bN
	}
bO:
	goto bJ
bN:
	m.StepsLeft = b - 1
	Fn5600(m, J)
	a = m.M
	b = m.StepsLeft
	dK = 1
	hj = m.G1
	if hj == dK {
		dL = J
		dM = dG
		dN = dH
		dO = dK
		goto p
	}
	goto bO
bK:
	m.G0 = a1 + 16
	dP = J
	goto o
W:
	dQ = aq + 20
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = aq + 12
	*(*int64)(unsafe.Add(a, uint32(dR))) = 0
	a4 = dQ
	a5 = dR
	goto X
Y:
	dS = 4
	m.StepsLeft = b - 1
	hx = Fn5699(m, 0, dS)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		l = a4
		n = c
		o = a5
		p = H
		q = S
		r = y
		s = z
		t = aq
		u = A
		v = B
		w = C
		x = dS
		goto a
	}
	b8 = hx
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	*(*int32)(unsafe.Add(a, uint32(a4))) = b8
	goto ab
ad:
	b9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b9&8192 != 0 {
		goto bP
	}
	hB = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ca = hB
bQ:
	a6 = b9
	cb = ca
	a7 = base.B2i32(ca < 17)
	goto ae
bP:
	ca = int32(uint32(b9)>>15) & 127
	goto bQ
af:
	if a7 != 0 {
		cc = cb
		cd = ar
		ce = a7
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N&8192 == 0 {
		goto bR
	}
	dW = base.B2i32(557055 < uint32(N&4161536))
	if 557055 < uint32(N&4161536) {
		ep = a6
		cl = N
		eq = ar
		er = dW
		es = y
		et = z
		eu = A
		ev = B
		ew = C
		goto az
	}
	cc = N
	cd = ar
	ce = dW
q:
	dX = 12
	dY = cc
	dZ = cd
	d0 = ce
	d1 = 0
	O = c + dX
	Z = d + dX
	as = d + 20
	goto ag
bR:
	a8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dV = base.B2i32(a8 < 17)
	if a8 < 17 {
		cc = N
		cd = a8
		ce = dV
		goto q
	}
	cm = a6
	eA = N
	bi = a8
	cn = dV
	co = y
	cp = z
	eB = A
	au = B
	av = C
	goto aC
ai:
	d6 = a9 & 8192
	if d6 == 0 {
		goto bS
	}
	d8 = int32(uint32(a9)>>15) & 127
	if d8 <= E {
		al = e
		goto b
	}
	d9 = d8
bT:
	ea = 2
	if d9 == 0 {
		cf = ea
		goto r
	}
	if E < 0 {
		cf = ea
		goto r
	}
	if d6 != 0 {
		goto bU
	}
	hE = *(*int32)(unsafe.Add(a, uint32(as)))
	eb = hE
bV:
	hF = *(*int32)(unsafe.Add(a, uint32(eb+E<<2)))
	cf = hF
r:
	ec = 0
	ed = ec
	ee = ec
	P = cf
	goto aj
bS:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if d7 <= E {
		al = e
		goto b
	}
	d9 = d7
	goto bT
bU:
	eb = Z
	goto bV
al:
	eh = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = eh & 8192
	ab = eh
	goto am
an:
	if cg == 0 {
		goto bW
	}
	ej = base.B2i32(uint32(F) < uint32(int32(uint32(ab)>>15)&127))
	if uint32(F) < uint32(int32(uint32(ab)>>15)&127) {
		bc = F
		bd = O
		at = ej
		goto k
	}
	ek = O
	el = ej
bX:
	ba = ek
	bb = el
	goto ao
bW:
	ei = *(*int32)(unsafe.Add(a, uint32(O)))
	hI = base.B2i32(ei <= F)
	if ei <= F {
		ek = hI
		el = ab
		goto bX
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bc = F
	bd = hJ
	at = ab
	goto k
ap:
	m.StepsLeft = b - 1
	hL = Fn3984(m, e, P)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		l = F
		n = c
		o = aa
		p = ba
		q = P
		r = bb
		s = E
		t = e
		u = O
		v = Z
		w = as
		x = 5
		goto a
	}
	ch = hL
	goto aq
as:
	hP = *(*int32)(unsafe.Add(a, uint32(aa+bd)))
	be = bc + 1
	bf = aa + 4
	bg = hP
	goto at
au:
	m.StepsLeft = b - 1
	hR = Fn4046(m, P, bg)
	a = m.M
	b = m.StepsLeft
	hS = m.G1
	if hS == 1 {
		l = be
		n = c
		o = bf
		p = bg
		q = P
		r = at
		s = E
		t = e
		u = O
		v = Z
		w = as
		x = 6
		goto a
	}
	bh = hR
	goto av
aw:
	em = base.B2i32(bh == 0)
	if bh == 0 {
		F = be
		aa = bf
		ef = em
		eg = at
		goto ak
	}
	en = em
	goto ax
ay:
	hV = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = hV
	d2 = ci
	d3 = cj
	d4 = P
	d5 = ck
	E = E + 1
	goto ah
aA:
	ex = int32(uint32(cl) >> 15)
	ey = ex
	ez = ex & 127
	goto aB
aD:
	cq = 0
	cr = c + 12
	goto aE
aF:
	cs = 0
	hZ = m.G1
	if hZ == 2 {
		goto bY
	}
	cu = bi
	eC = cs
	cv = cs
bZ:
	h7 = m.G1
	if h7 == 2 {
		goto b0
	}
	cw = cs
b1:
	ie = m.G1
	if ie == 0 {
		goto b2
	}
	bj = eC
b3:
	ih = m.G1
	eD = 0
	if base.B2i32(ih == eD)|base.B2i32(cw == eD) != 0 {
		goto b4
	}
	aw = bj
b5:
	ik = m.G1
	if ik == 0 {
		goto b6
	}
	cx = cv
b7:
	in = m.G1
	if base.B2i32(in == 0)|base.B2i32(cw == 1) != 0 {
		goto b8
	}
b9:
	iq = m.G1
	if iq == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iA = m.G1
	if iA == 1 {
		l = cm
		n = c
		o = cq
		p = bi
		q = cn
		r = co
		s = cp
		t = e
		u = cr
		v = au
		w = av
		x = 7
		goto a
	}
	ac = eK
	goto aG
bY:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 12
	h3 = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	h5 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	cu = h4
	eC = h6
	cv = h5
	goto bZ
t:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = eJ
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cu
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = eH
	*(*int32)(unsafe.Add(a, uint32(cy)+8)) = eI
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 12
	eK = 0
	goto s
b0:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	cw = id
	goto b1
b2:
	ig = *(*int32)(unsafe.Add(a, _consts[49]))
	bj = ig
	goto b3
b4:
	m.StepsLeft = b - 1
	ii = Fn5612(m, bj, 24, 27862220)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		eH = bj
		eI = cv
		eJ = 0
		goto t
	}
	aw = ii
	goto b5
b6:
	eE = aw + 20
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if il&1 != 0 {
		goto cb
	}
	im = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = im
cc:
	cx = eF
	goto b7
cb:
	eF = eE
	goto cc
b8:
	m.StepsLeft = b - 1
	io = Fn9422(m, cx, 27862292, cu)
	a = m.M
	b = m.StepsLeft
	eG = 1
	ip = m.G1
	if ip == eG {
		eH = aw
		eI = cx
		eJ = eG
		goto t
	}
	goto b9
ca:
	eK = aw
	goto s
aH:
	if ac == 0 {
		goto u
	}
	if ac&3 != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ac+4))) = 0
u:
	eL = 0
	ad = ac
	eM = c + 20
	goto aI
aK:
	eP = *(*int32)(unsafe.Add(a, uint32(ax)))
	bl = eP
	bm = eP & 8192
	goto aL
aM:
	if bm == 0 {
		goto cd
	}
	iG = base.B2i32(uint32(K) < uint32(int32(uint32(bl)>>15)&127))
	if uint32(K) < uint32(int32(uint32(bl)>>15)&127) {
		bC = K
		bD = ax
		aD = bk
		cO = iG
		aE = Q
		bE = ay
		bF = Q
		goto l
	}
	eR = Q
ce:
	eS = 0
	eT = eS
	eU = eS
	L = d + 12
	eV = eR
	ae = d + 20
	goto aN
cd:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	iE = base.B2i32(eQ <= K)
	if eQ <= K {
		eR = bm
		goto ce
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ay)))
	bC = K
	bD = ax
	aD = bk
	cO = iE
	aE = iF
	bE = ay
	bF = Q
	goto l
aP:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&8192 == 0 {
		goto cf
	}
	iK = base.B2i32(int32(uint32(bn)>>15)&127 <= j)
	if int32(uint32(bn)>>15)&127 <= j {
		al = e
		goto b
	}
	eY = L
	eZ = iK
cg:
	iL = *(*int32)(unsafe.Add(a, uint32(eY+R)))
	bo = iL
	bp = bn
	bq = eZ
	goto aQ
cf:
	iI = *(*int32)(unsafe.Add(a, uint32(L)))
	if iI <= j {
		al = e
		goto b
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	eY = iJ
	eZ = cz
	goto cg
aR:
	br = 0
	iN = m.G1
	if iN == 2 {
		goto ch
	}
	k = ad
	cA = bo
	az = br
	e0 = br
ci:
	iW = m.G1
	if iW == 2 {
		goto cj
	}
	bt = br
ck:
	i3 = m.G1
	if i3 != 0 {
		goto cl
	}
	af = base.B2i32(k == 0)
cm:
	i4 = m.G1
	if i4 == 0 {
		goto cn
	}
	e3 = br
	aA = az
	aB = af
co:
	i6 = m.G1
	if i6 == 0 {
		goto cp
	}
cq:
	i7 = m.G1
	e5 = 0
	if base.B2i32(i7 == e5)|base.B2i32(bt == e5) != 0 {
		goto cr
	}
cs:
	i9 = m.G1
	if i9 == 0 {
		goto ct
	}
cu:
	ja = m.G1
	if ja == 0 {
		goto cv
	}
	bu = k
cw:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(bt == 1) != 0 {
		goto cx
	}
	cC = bu
cy:
	jf = m.G1
	if jf == 0 {
		goto cz
	}
	aC = cC
	bv = aA
	bw = aB
g:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(bt == 2) != 0 {
		goto cA
	}
cB:
	ji = m.G1
	if ji == 0 {
		goto cC
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	js = m.G1
	if js == 1 {
		l = j
		n = bo
		o = R
		p = ad
		q = L
		r = bp
		s = ae
		t = e
		u = bq
		v = au
		w = av
		x = 8
		goto a
	}
	by = e9
	goto aS
ch:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 16
	iR = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(bs)))
	iT = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	iV = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	k = iS
	cA = iT
	az = iV
	e0 = iU
	goto ci
h:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = cG
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + 4
	jo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cD
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cE
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr + 16
	e9 = 0
	goto v
cj:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	bt = i2
	goto ck
cl:
	af = e0
	goto cm
cn:
	if af != 0 {
		aC = k
		bv = az
		bw = af
		goto g
	}
	if k&3 != 0 {
		aC = k
		bv = az
		bw = af
		goto g
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if i5&31 != 12 {
		aC = k
		bv = az
		bw = af
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(k+16)))
	e2 = e1 & -2
	e3 = e2
	aA = e1
	aB = e2
	goto co
cp:
	cB = e3
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == 27862220 {
		goto cu
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(cB+52)))
	if e4 != 0 {
		cB = e4
		goto cD
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn5076(m, aB, 27862220)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		cD = k
		cE = aA
		cF = aB
		cG = 0
		goto h
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	e6 = k + 20
	if aA&1 != 0 {
		goto cE
	}
	jb = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = jb
cF:
	bu = e7
	goto cw
cE:
	e7 = e6
	goto cF
cx:
	m.StepsLeft = b - 1
	jd = Fn9430(m, bu, cA)
	a = m.M
	b = m.StepsLeft
	e8 = 1
	je = m.G1
	if je == e8 {
		cD = bu
		cE = aA
		cF = aB
		cG = e8
		goto h
	}
	cC = jd
	goto cy
cz:
	e9 = base.B2i32(cC != 0)
	goto v
cA:
	m.StepsLeft = b - 1
	Fn5077(m, aC, 25185210)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == 1 {
		cD = aC
		cE = bv
		cF = bw
		cG = 2
		goto h
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	if by != 0 {
		cL = by
		cM = bp
		cN = bq
		goto aX
	}
	cH = 2
	fa = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = fa & 8192
	if cI != 0 {
		goto cG
	}
	ju = *(*int32)(unsafe.Add(a, uint32(L)))
	ag = ju
cH:
	if ag == 0 {
		bz = ag
		bA = cH
		goto i
	}
	if j < 0 {
		bz = ag
		bA = cH
		goto i
	}
	jv = base.B2i32(ag <= j)
	if ag <= j {
		bz = jv
		bA = cH
		goto i
	}
	if cI != 0 {
		goto cI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ae)))
	fb = jw
cJ:
	fc = fb + R
	jx = *(*int32)(unsafe.Add(a, uint32(fc)))
	bz = fc
	bA = jx
i:
	cJ = bz
	bB = bA
	cK = cI
	goto aU
cG:
	ag = int32(uint32(fa)>>15) & 127
	goto cH
cI:
	fb = L
	goto cJ
aV:
	m.StepsLeft = b - 1
	jz = Fn3984(m, e, bB)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		l = j
		n = cJ
		o = R
		p = ad
		q = L
		r = bB
		s = ae
		t = e
		u = cK
		v = au
		w = av
		x = 9
		goto a
	}
	fd = jz
	goto aW
aY:
	j = j + 1
	eW = cL
	R = R + 4
	eX = cM
	cz = cN
	goto aO
aZ:
	jD = *(*int32)(unsafe.Add(a, uint32(aD+aE)))
	bG = jD
	goto a0
a1:
	bH = 0
	jF = m.G1
	if jF == 2 {
		goto cK
	}
	G = ad
	ah = bG
	aG = bH
	fe = bH
	aH = bH
cL:
	jP = m.G1
	if jP == 2 {
		goto cM
	}
	aI = bH
cN:
	jW = m.G1
	if jW != 0 {
		goto cO
	}
	ai = base.B2i32(G == 0)
cP:
	jX = m.G1
	if jX == 0 {
		goto cQ
	}
	cP = aG
	aj = ai
	ak = aH
cR:
	jZ = m.G1
	if jZ == 0 {
		goto cS
	}
	cR = cP
cT:
	j0 = m.G1
	fh = 0
	if base.B2i32(j0 == fh)|base.B2i32(aI == fh) != 0 {
		goto cU
	}
cV:
	j2 = m.G1
	if j2 == 0 {
		goto cW
	}
	fi = cR
cX:
	j3 = m.G1
	if j3 == 0 {
		goto cY
	}
	bJ = fi
cZ:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(aI == 1) != 0 {
		goto c0
	}
	aJ = bJ
c1:
	j8 = m.G1
	if j8 == 0 {
		goto c2
	}
c3:
	j9 = m.G1
	if base.B2i32(j9 == 0)|base.B2i32(aI == 2) != 0 {
		goto c4
	}
c:
	kb = m.G1
	if kb == 0 {
		goto c5
	}
	bK = aJ
	bL = aj
	bM = ak
j:
	kc = m.G1
	if base.B2i32(kc == 0)|base.B2i32(aI == 3) != 0 {
		goto c6
	}
c7:
	ke = m.G1
	if ke == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ko = m.G1
	if ko == 1 {
		l = bC
		n = bD
		o = aD
		p = ad
		q = bG
		r = aE
		s = bE
		t = e
		u = bF
		v = au
		w = av
		x = 10
		goto a
	}
	fn = fm
	goto a2
cK:
	jG = m.G2
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = jI - 20
	jJ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jK = *(*int32)(unsafe.Add(a, uint32(aF)))
	jL = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	jN = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	jO = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	G = jK
	ah = jO
	aG = jL
	fe = jM
	aH = jN
	goto cL
d:
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = bQ
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj + 4
	kk = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = G
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bO
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = bP
	kl = m.G2
	km = m.G2
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = kn + 20
	fm = 0
	goto w
cM:
	jQ = m.G2
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jS - 4
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	aI = jV
	goto cN
cO:
	ai = fe
	goto cP
cQ:
	if ai != 0 {
		bK = aG
		bL = ai
		bM = aH
		goto j
	}
	if G&3 != 0 {
		bK = aG
		bL = ai
		bM = aH
		goto j
	}
	jY = *(*int32)(unsafe.Add(a, uint32(G)))
	if jY&31 != 12 {
		bK = aG
		bL = ai
		bM = aH
		goto j
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fg = ff & -2
	cP = fg
	aj = fg
	ak = ff
	goto cR
cS:
	bI = cP
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bI == 27862220 {
		fi = bI
		goto cX
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bI+52)))
	if cQ != 0 {
		bI = cQ
		goto c9
	}
	cR = cQ
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn5076(m, aj, 27862220)
	a = m.M
	b = m.StepsLeft
	j1 = m.G1
	if j1 == 1 {
		bN = cR
		bO = aj
		bP = ak
		bQ = 0
		goto d
	}
	goto cV
cW:
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	fj = G + 20
	if ak&1 != 0 {
		goto da
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = j4
db:
	bJ = fk
	goto cZ
da:
	fk = fj
	goto db
c0:
	m.StepsLeft = b - 1
	j6 = Fn9432(m, bJ, ah)
	a = m.M
	b = m.StepsLeft
	fl = 1
	j7 = m.G1
	if j7 == fl {
		bN = bJ
		bO = aj
		bP = ak
		bQ = fl
		goto d
	}
	aJ = j6
	goto c1
c2:
	if aJ != 0 {
		goto c
	}
	if ah == 0 {
		goto c
	}
	if ah&3 != 0 {
		goto c
	}
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn5606(m, G, ah)
	a = m.M
	b = m.StepsLeft
	ka = m.G1
	if ka == 1 {
		bN = aJ
		bO = aj
		bP = ak
		bQ = 2
		goto d
	}
	goto c
c5:
	fm = base.B2i32(aJ == 0)
	goto w
c6:
	m.StepsLeft = b - 1
	Fn5077(m, G, 25185210)
	a = m.M
	b = m.StepsLeft
	kd = m.G1
	if kd == 1 {
		bN = bK
		bO = bL
		bP = bM
		bQ = 3
		goto d
	}
	goto c7
c8:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	K = bC + 1
	ax = bD
	bk = aD + 4
	eN = fn
	eO = aE
	ay = bE
	Q = bF
	goto aJ
a4:
	m.G0 = aM + 16
	m.StepsLeft = b
	return al
}
func Fn4179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b1, b2, b3, b4, b5, h, b6, b7, b8, b9, ca, cb, cc, s, av int32
	var aw, ax, ay, az, aA, cd, ce, cf, cg, ch, ci, cj, aB, ck, N, O int32
	var P, w, Q, aC, cl, x, R, S, cm, aD, aE, aF, aG, l, y, t int32
	var z, T, A, aH, cn, U, V, B, co, aI, aJ, aK, n, o, p, aL int32
	var W, X, aM, aN, Y, aO, aP, aQ, C, i, d, c, e, aR, Z, D int32
	var cp, aS, aT, k, aU, aV, aW, aX, q, r, aY, aa, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, ab, ac, a7, a8, a9, ba, bb, bc, bd, be, cq, ad int32
	var bf, bg, bh, ae, bi, E, u, bj, bk, bl, bm, af, ag, cr, bn, bo int32
	var cs, ct, cu, cv, cw, bp, cx, cy, ah, bq, cz, cA, cB, cC, cD, cE int32
	var cF, br, cG, cH, F, cI, ai, aj, cJ, bs, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, bt, cS, cT, cU, cV, cW, bu, ak, bv, cX, bw, bx, cY, al int32
	var am, by, an, cZ, G, H, ao, bz, f, c0, c1, c2, c3, c4, c5, c6 int32
	var j, c7, c8, c9 int32
	var I, da, db, ap, aq, v, bA, dc, bB, dd, de, bC, J, df, dg, bD int64
	var dh, di, bE, dj, ar, bF, bG, dk, bH, dl, bI, bJ, K, bK, bL, bM int64
	var dm, bN, dn, bO, bP, do, bQ, dp, bR, as, at, bS, au, bT, dq, bU int64
	var bV, dr, bW, bX, L, bY, ds, bZ, b0 int64
	g = 0
	I = 0
	b1 = m.G1
	if b1 == 2 {
		goto h
	}
	s = l4
	av = g
	aw = g
	ax = g
	ap = I
	ay = g
	az = g
	aA = g
	aq = I
i:
	cd = m.G1
	if cd == 2 {
		goto j
	}
	aB = g
k:
	ck = m.G1
	if ck == 0 {
		goto l
	}
	C = av
	i = aw
	d = ax
	c = ay
	e = az
	aR = g
	Z = aA
	D = g
m:
	cp = m.G1
	if cp == 0 {
		goto n
	}
	ag = C
o:
	cr = m.G1
	bn = 0
	if base.B2i32(cr == bn)|base.B2i32(aB == bn) != 0 {
		goto p
	}
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bu = s
	ak = ag
	at = ap
	bv = Z
	bS = aq
s:
	cX = m.G1
	if cX|bu == 0 {
		an = ak
		L = at
		goto c
	}
	bw = ak
	au = at
	bx = bv
	bT = bS
t:
	cY = m.G1
	if cY == 0 {
		goto u
	}
	by = bw
	bX = au
v:
	an = by
	L = bX
c:
	cZ = m.G1
	if cZ == 0 {
		goto w
	}
	bz = an
x:
	f = bz
a:
	c0 = m.G1
	if c0 == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 44
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	da = *(*int64)(unsafe.Add(a, uint32(h)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+32))
	db = *(*int64)(unsafe.Add(a, uint32(h)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	s = b6
	av = cc
	aw = b7
	ax = b8
	ap = da
	ay = b9
	az = ca
	aA = cb
	aq = db
	goto i
z:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = Z
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = aq
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 44
	m.StepsLeft = b
	return 0
j:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aB = cj
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(l5)))
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	P = *(*int32)(unsafe.Add(a, uint32(l3)))
	if P != 0 {
		goto A
	}
B:
	aG = 0
	l = aG
	y = O
	t = aG
d:
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if N == 0 {
		n = l
		o = g
		p = z
		goto b
	}
	T = z + N<<2
	A = 0 - N
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = T - 4
	cn = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cn != 0 {
		goto D
	}
	aK = A + 1
	if aK != 0 {
		T = aH
		A = aK
		goto C
	}
	n = l
	o = 0
	p = z
b:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto E
	}
	aM = W
	aN = aL
F:
	if uint32(t) <= uint32(o) {
		goto G
	}
	Y = o
	aO = y
	aP = t
	aQ = p
H:
	C = Y
	i = aO
	d = aM
	c = aP
	e = aN
	aR = base.B2i32(1 < uint32(Y))
	Z = p
	D = aQ
	goto m
A:
	w = P
	Q = O + P<<2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = Q - 4
	cl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cl != 0 {
		goto J
	}
	aF = w - 1
	if aF != 0 {
		w = aF
		Q = aC
		goto I
	}
	goto B
J:
	x = O
	R = w
	S = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = *(*int32)(unsafe.Add(a, uint32(x)))
	if cm != 0 {
		goto L
	}
	aD = 1
	aE = R - aD
	if aE != 0 {
		x = x + 4
		R = aE
		S = S + aD
		goto K
	}
	l = w
	y = Q
	t = 0
	goto d
L:
	l = S
	y = x
	t = R
	goto d
D:
	U = l
	V = 0 - A
	B = z
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if co != 0 {
		n = U
		o = V
		p = B
		goto b
	}
	aI = 1
	aJ = V - aI
	if aJ != 0 {
		U = U + aI
		V = aJ
		B = B + 4
		goto M
	}
	n = l - A
	o = 0
	p = T
	goto b
E:
	X = n << 2
	if X != 0 {
		goto N
	}
O:
	aM = W + X
	aN = aL - n
	goto F
N:
	base.MemoryFill(m, W, int32(0), X)
	goto O
G:
	Y = t
	aO = p
	aP = o
	aQ = y
	goto H
n:
	if aR == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = C
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	*(*int32)(unsafe.Add(a, uint32(l5))) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	f = 0
	goto a
Q:
	ag = k
	goto o
P:
	if C == 0 {
		goto R
	}
	k = *(*int32)(unsafe.Add(a, uint32(D)))
	if k == 1 {
		goto S
	}
	if k&(k-1) == 0 {
		goto T
	}
	if c != 1 {
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if cq != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	ad = 1
	if e == ad {
		f = ad
		goto a
	}
	bf = e<<2 - 4
	if bf == 0 {
		f = ad
		goto a
	}
	base.MemoryFill(m, d+4, int32(0), bf)
	m.StepsLeft = b
	return 1
R:
	aS = 1
	if e == 0 {
		f = aS
		goto a
	}
	aT = e << 2
	if aT == 0 {
		f = aS
		goto a
	}
	base.MemoryFill(m, d, int32(0), aT)
	m.StepsLeft = b
	return 1
S:
	if 1073741824 <= uint32(c) {
		goto Q
	}
	if c == 0 {
		goto f
	}
	aU = c << 2
	if aU == 0 {
		goto f
	}
	base.MemoryCopy(m, d, i, aU)
f:
	aV = 1
	if c == e {
		f = aV
		goto a
	}
	aW = (e - c) << 2
	if aW == 0 {
		f = aV
		goto a
	}
	base.MemoryFill(m, d+c<<2, int32(0), aW)
	m.StepsLeft = b
	return 1
T:
	if c != 0 {
		goto U
	}
	ba = 0
V:
	bb = d + c<<2
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	bc = 1
	bd = e + (c ^ -1)
	if bd == 0 {
		f = bc
		goto a
	}
	be = bd << 2
	if be == 0 {
		f = bc
		goto a
	}
	base.MemoryFill(m, bb+4, int32(0), be)
	m.StepsLeft = b
	return 1
U:
	aX = c & 3
	v = base.I64_extend_i32_u(31 - base.I32_clz(k))
	if uint32(c) < 4 {
		goto W
	}
	q = d
	r = i
	aY = c & -4
	bA = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	bB = dc << (uint(v) % 64)
	dd = bB | bA
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(dd)
	aa = 4
	de = int64(*(*uint32)(unsafe.Add(a, uint32(r+aa))))
	bC = de << (uint(v) % 64)
	J = 32
	df = bC | int64(uint64(bB)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aa))) = uint32(df)
	aZ = 8
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(r+aZ))))
	bD = dg << (uint(v) % 64)
	dh = bD | int64(uint64(bC)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+aZ))) = uint32(dh)
	a0 = 12
	di = int64(*(*uint32)(unsafe.Add(a, uint32(r+a0))))
	bE = di << (uint(v) % 64)
	dj = bE | int64(uint64(bD)>>(uint(J)%64))
	*(*uint32)(unsafe.Add(a, uint32(q+a0))) = uint32(dj)
	a1 = 16
	a2 = q + a1
	a3 = r + a1
	ar = int64(uint64(bE) >> (uint(J) % 64))
	a4 = aY - aa
	if a4 != 0 {
		q = a2
		r = a3
		aY = a4
		bA = ar
		goto X
	}
	if aX == 0 {
		bJ = ar
		goto Y
	}
	a5 = a2
	a6 = a3
	bF = ar
Z:
	ab = a5
	ac = a6
	a7 = aX
	bG = bF
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	bH = dk << (uint(v) % 64)
	dl = bH | bG
	*(*uint32)(unsafe.Add(a, uint32(ab))) = uint32(dl)
	a8 = 4
	bI = int64(uint64(bH) >> 32)
	a9 = a7 - 1
	if a9 != 0 {
		ab = ab + a8
		ac = ac + a8
		a7 = a9
		bG = bI
		goto aa
	}
	bJ = bI
Y:
	ba = base.I32_wrap_i64(bJ)
	goto V
W:
	a5 = d
	a6 = i
	bF = I
	goto Z
e:
	if e == 0 {
		ae = k
		goto g
	}
	bg = e << 2
	if bg != 0 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if bh != 0 {
		ae = bh
		goto g
	}
	m.StepsLeft = b
	return 1
g:
	if c == 0 {
		goto ad
	}
	K = base.I64_extend_i32_u(ae)
	bK = 0
	bi = 0
	if c == 1 {
		bw = ae
		au = bK
		bx = bi
		bT = K
		goto t
	}
	E = i
	bL = bK
	u = d
	bj = bi
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = 0
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	bN = bL + K*dm
	if bN != bM {
		goto af
	}
	bP = bM
ag:
	do = int64(*(*uint32)(unsafe.Add(a, uint32(E+4))))
	bQ = bP + K*do
	if bQ == 0 {
		goto ah
	}
	bk = u + 4
	dp = int64(*(*uint32)(unsafe.Add(a, uint32(bk))))
	bR = bQ + dp
	*(*uint32)(unsafe.Add(a, uint32(bk))) = uint32(bR)
	as = int64(uint64(bR) >> 32)
ai:
	bl = 8
	bm = E + bl
	af = bj + 2
	if c&-2 != af {
		E = bm
		bL = as
		u = u + bl
		bj = af
		goto ae
	}
	bu = c & 1
	ak = bm
	at = as
	bv = af
	bS = K
	goto s
ab:
	base.MemoryFill(m, d, int32(0), bg)
	goto ac
ad:
	m.StepsLeft = b
	return 1
af:
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(u))))
	bO = bN + dn
	*(*uint32)(unsafe.Add(a, uint32(u))) = uint32(bO)
	bP = int64(uint64(bO) >> 32)
	goto ag
ah:
	as = 0
	goto ai
p:
	bo = 0
	cs = m.G1
	if cs == 2 {
		goto aj
	}
	ah = 4
	bq = bo
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	br = bo
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	ai = ah
	aj = bq
ao:
	cJ = m.G1
	bs = 0
	if base.B2i32(cJ == bs)|base.B2i32(br == bs) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
as:
	cV = m.G1
	if cV == 1 {
		goto z
	}
	goto q
aj:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(bp)))
	cy = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	ah = cx
	bq = cy
	goto ak
at:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto as
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	br = cF
	goto am
an:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	cI = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = cI
	aj = F
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25349837, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto at
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	al = bx << 2
	dq = int64(*(*uint32)(unsafe.Add(a, uint32(i+al))))
	bU = au + bT*dq
	bV = 0
	if bU == bV {
		an = al
		L = bV
		goto c
	}
	am = al + d
	dr = int64(*(*uint32)(unsafe.Add(a, uint32(am))))
	bW = bU + dr
	*(*uint32)(unsafe.Add(a, uint32(am))) = uint32(bW)
	by = am
	bX = int64(uint64(bW) >> 32)
	goto v
w:
	G = 1
	if uint32(e) <= uint32(c) {
		f = G
		goto a
	}
	if L == 0 {
		f = G
		goto a
	}
	H = d + c<<2
	bY = L
	ao = c + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(H))))
	bZ = bY + ds
	*(*uint32)(unsafe.Add(a, uint32(H))) = uint32(bZ)
	if uint32(e) <= uint32(ao) {
		f = G
		goto a
	}
	b0 = int64(uint64(bZ) >> 32)
	if b0 != 0 {
		H = H + 4
		bY = b0
		ao = ao + 1
		goto au
	}
	bz = G
	goto x
y:
	m.StepsLeft = b
	return f
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, eF, eG, eH, eI, eJ, w, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, c, D, x, cC, J, E, cD, y, h, e, f, g, eW int32
	var eX, eY, eZ, e0, e1, e2, i, e3, cE, cF, bQ, K, e4, cG, bR, e5 int32
	var e6, e7, e8, e9, fa, fb, F, fc, fd, fe, ff, fg, fh, fi, aS, fj int32
	var bS, fk, cH, cI, cJ, fl, fm, cK, aT, fn, cL, fo, fp, aU, fq, cM int32
	var fr, fs, aV, ft, cN, fu, fv, bT, bU, fw, fx, fy, fz, fA, cO, fB int32
	var fC, fD, fE, fF, fG, fH, ar, fI, cP, cQ, bV, fJ, cR, fK, fL, fM int32
	var fN, fO, cS, fP, fQ, aW, cT, fR, fS, fT, fU, fV, fW, fX, bW, fY int32
	var fZ, as, f0, cU, f1, cV, f2, f3, bX, f4, bY, f5, f6, cW, f7, cX int32
	var f8, cY, cZ, f9, ga, gb, gc, gd, ge, c0, gf, gg, gh, c1, c2, gi int32
	var aX, gj, gk, aY, gl, bZ, c3, b0, gm, b1, gn, gp, gq, gr, gs, c4 int32
	var gt, gu, c5, c6, gv, gw, gx, gy, gz, gA, gB, c7, gC, gD, c8, gE int32
	var aZ, a0, gF, gG, c9, a1, gH, da, gI, gJ, db, b2, gK, gL, gM, gN int32
	var gO, gP, gQ, dc, gR, gS, gT, dd, gU, L, gV, gW, de, df, gX, a2 int32
	var Y, gY, a3, gZ, g0, a4, at, au, g1, g2, g3, a5, g4, dg, g5, dh int32
	var di, a6, Z, a7, a8, g6, dj, dk, dl, dm, b3, G, H, A, g7, g8 int32
	var I, g9, b4, ha, hb, a9, hc, V, hd, he, Q, dn, hf, hg, b5, do int32
	var dp, dq, dr, R, ds, S, dt, ba, du, bb, bc, bd, N, be, hh, dv int32
	var bf, d, hi, av, hj, b6, dw, b7, dx, hk, bg, hl, b8, hm, hn, bh int32
	var bi, ho, hp, hq, hr, hs, bj, ht, hu, dy, hv, W, dz, dA, j, dB int32
	var bk, b9, aw, ax, hw, hx, hy, dC, ca, hz, bl, B, hA, cb, cc, dD int32
	var dE, cd, aa, hB, ce, hC, hD, hE, hF, hG, dF, hH, hI, dG, dH, hJ int32
	var hK, hL, hM, hN, hO, hP, dI, hQ, hR, dJ, hS, bm, bn, hT, hU, dK int32
	var bo, hV, dL, hW, hX, dM, cf, hY, hZ, h0, h1, h2, h3, h4, dN, h5 int32
	var h6, h7, dO, h8, O, h9, ia, dP, ib, dQ, ab, bp, ic, bq, id, ie int32
	var br, ay, az, ig, ih, ii, bs, ij, dR, ik, dS, dT, ac, bt, bu, bv int32
	var dU, il, dV, X, ad, T, U, bw, im, cg, dW, in, io, ip, ch, iq int32
	var ci, dX, dY, cj, ae, ir, ck, is, it, iu, iv, iw, dZ, ix, iy, d0 int32
	var d1, iz, iA, iB, iC, iD, iE, iF, d2, iG, iH, d3, iI, bx, by, iJ int32
	var iK, d4, bz, iL, d5, iM, iN, d6, cl, iO, iP, iQ, iR, iS, iT, iU int32
	var d7, iV, iW, iX, d8, iY, P, iZ, i0, i1, i2, d9, af, bA, i3, bB int32
	var i4, i5, bC, aA, aB, i6, i7, i8, bD, i9, ea, ja, eb, ec, ag, bE int32
	var bF, bG, jb, ed, ee, ef, eg, bH, bI, bJ, bK, jc, jd, bL, je, cm int32
	var jf, jg, eh, bM, aC, aD, aE, aF, aG, jh, bN, ei, ej, ek, el, ah int32
	var ai, aj, ak, al, am, an, ao, ap, aq, ji, aH, aI, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, jj, em, jk, jl, jm, jn, jo, cn, jp, jq, jr, aR int32
	var co, en, js, jt, ju, jv, jw, jx, jy, cp, jz, jA, bO, eo, jB, ep int32
	var eq, jC, jD, jE, jF, cq, jG, er, jH, jI, es, et, jJ, jK, jL, jM int32
	var jN, jO, cr, jP, jQ, jR, jS, jT, eu, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, jU, jV, bP, jW, jX, jY, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, jZ, j0, cB, j1, j2, j3, k, l, n, o, p, q, r, s int32
	var t, u, v, j4, j5, j6, j7, j8, j9, z, ka, kb, kc int32
	var kd int64
	C = 0
	eF = m.G1
	if eF == 2 {
		goto D
	}
	c = l0
	D = l1
	x = l2
	cC = C
	J = C
	E = C
	cD = C
	y = C
	h = C
	e = C
	f = C
	g = C
E:
	eW = m.G1
	if eW == 2 {
		goto F
	}
	i = C
G:
	e3 = m.G1
	if e3 == 0 {
		goto H
	}
	bQ = cC
	K = cD
I:
	e4 = m.G1
	cG = 0
	if base.B2i32(e4 == cG)|base.B2i32(i == cG) != 0 {
		goto J
	}
K:
	fH = m.G1
	if fH != 0 {
		goto L
	}
	ar = base.B2i32(D == 0)
M:
	fI = m.G1
	if fI == 0 {
		goto N
	}
	bV = ar
O:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	aX = bV
Q:
	gj = m.G1
	if gj == 0 {
		goto R
	}
	aY = aX
S:
	gl = m.G1
	if gl == 0 {
		goto T
	}
	b0 = aY
U:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	L = E
W:
	gV = m.G1
	if gV == 0 {
		goto X
	}
	a2 = b0
	Y = J
Y:
	gY = m.G1
	if gY == 0 {
		goto Z
	}
	a4 = a2
	at = L
	au = y
aa:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
	a5 = a4
ac:
	g4 = m.G1
	if g4 == 0 {
		goto ad
	}
	dh = a5
	di = Y
ae:
	a6 = dh
	Z = di
	a7 = at
	a8 = au
d:
	g6 = m.G1
	if g6 != 0 {
		goto af
	}
	dj = c + 16
	if Z != 0 {
		goto ag
	}
	dk = dj
ah:
	dl = dj
	dm = dk
ai:
	b3 = dl
	G = a7
	H = a8
	A = dm
j:
	g7 = m.G1
	if g7 == 0 {
		goto aj
	}
	I = b3
ak:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(i == 4) != 0 {
		goto al
	}
	a9 = x
am:
	hc = m.G1
	if hc == 0 {
		goto an
	}
	V = a9
ao:
	hd = m.G1
	if hd == 0 {
		goto ap
	}
	dq = c
	dr = V
	R = h
	ds = e
	S = g
aq:
	dt = dq
	ba = dr
	du = I
	bb = A
	bc = G
	bd = H
	N = ds
	be = f
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hh = m.G1
	if hh == 0 {
		goto as
	}
	bf = dt
	d = du
at:
	hi = m.G1
	if hi == 0 {
		goto au
	}
	dz = bf
	dA = bd
av:
	j = dz
	dB = ba
	bk = bb
	b9 = bc
	aw = dA
	ax = be
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hw = m.G1
	if hw == 0 {
		goto ax
	}
	bl = dB
	B = aw
ay:
	hA = m.G1
	if hA == 0 {
		goto az
	}
	cd = bl
	aa = b9
aA:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(i == 5) != 0 {
		goto aB
	}
	O = bk
aC:
	h9 = m.G1
	if h9 == 0 {
		goto aD
	}
	ab = cd
	bp = ax
aE:
	ic = m.G1
	if ic == 0 {
		goto aF
	}
	br = O
	ay = aa
	az = bp
aG:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(i == 6) != 0 {
		goto aH
	}
	bs = br
aI:
	ij = m.G1
	if ij == 0 {
		goto aJ
	}
	dS = ab
	dT = bs
aK:
	ac = dS
	bt = dT
	bu = ay
	bv = az
e:
	if ac != 0 {
		goto aL
	}
	dU = j + 16
aM:
	il = m.G1
	if il != 0 {
		goto aN
	}
	dV = dU
aO:
	X = ac
	ad = bt
	T = bu
	U = bv
	bw = dV
k:
	im = m.G1
	if im == 0 {
		goto aP
	}
	dW = bw
aQ:
	in = m.G1
	if in == 0 {
		goto aR
	}
	ch = dW
aS:
	iq = m.G1
	if iq == 0 {
		goto aT
	}
	cj = ch
	ae = ad
aU:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(i == 7) != 0 {
		goto aV
	}
	P = X
aW:
	iZ = m.G1
	if iZ == 0 {
		goto aX
	}
	af = cj
	bA = T
aY:
	i3 = m.G1
	if i3 == 0 {
		goto aZ
	}
	bC = P
	aA = ae
	aB = bA
a0:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(i == 8) != 0 {
		goto a1
	}
	bD = bC
a2:
	i9 = m.G1
	if i9 == 0 {
		goto a3
	}
	eb = af
	ec = bD
a4:
	ag = eb
	bE = ec
	bF = aA
	bG = aB
f:
	jb = m.G1
	if jb != 0 {
		goto a5
	}
	ed = d + 16
	if ag != 0 {
		goto a6
	}
	ee = ed
a7:
	ef = ed
	eg = ee
a8:
	bH = ef
	bI = bF
	bJ = bG
	bK = eg
l:
	jc = m.G1
	if jc == 0 {
		goto a9
	}
	bL = bK
ba:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(i == 9) != 0 {
		goto bb
	}
	eh = bL
bc:
	bM = eh
	aC = bH
	aD = bI
	aE = bJ
	aF = B
	aG = U
g:
	jh = m.G1
	if jh == 0 {
		goto bd
	}
	ek = bM
	el = N
be:
	ah = ek
	ai = aC
	aj = d
	ak = aD
	al = aE
	am = aF
	an = R
	ao = el
	ap = aG
	aq = S
b:
	ji = m.G1
	if ji == 0 {
		goto bf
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
	jj = m.G1
	if base.B2i32(jj == 0)|base.B2i32(i == 10) != 0 {
		goto bg
	}
bh:
	jT = m.G1
	if jT == 0 {
		goto bi
	}
	eu = aH
	cs = aI
	ct = aJ
	cu = aK
	cv = aL
	cw = aM
	cx = aN
	cy = aO
	cz = aP
	cA = aQ
bj:
	jU = m.G1
	if jU == 0 {
		goto bk
	}
	bP = eu
bl:
	jW = m.G1
	if base.B2i32(jW == 0)|base.B2i32(i == 11) != 0 {
		goto bm
	}
bn:
	jY = m.G1
	if jY == 0 {
		goto bo
	}
	ev = bP
	ew = cs
	ex = ct
	ey = cu
	ez = cv
	eA = cw
	eB = cx
	eC = cy
	eD = cz
	eE = cA
bp:
	jZ = m.G1
	if jZ == 0 {
		goto bq
	}
	cB = ev
br:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(i == 12) != 0 {
		goto bs
	}
bt:
	j3 = m.G1
	if j3 == 0 {
		goto bu
	}
	m.StepsLeft = b
	return
D:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 48
	eJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(w)))
	eL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(w)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+24))
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(w)+32))
	eS = *(*int32)(unsafe.Add(a, uint32(w)+36))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+40))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+44))
	eV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = eK
	D = eV
	x = eL
	cC = eM
	J = eN
	E = eO
	cD = eP
	y = eQ
	h = eR
	e = eS
	f = eT
	g = eU
	goto E
a:
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = v
	j6 = m.G2
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j8 + 4
	j9 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(j9)))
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
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 48
	m.StepsLeft = b
	return
F:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	i = e2
	goto G
H:
	cE = m.G0
	cF = cE - 16
	m.G0 = cF
	bQ = cE
	K = cF
	goto I
J:
	bR = 0
	e5 = m.G1
	if e5 == 2 {
		goto bv
	}
	F = c
bw:
	fc = m.G1
	if fc == 2 {
		goto bx
	}
	aS = bR
by:
	fj = m.G1
	if fj != 0 {
		goto bz
	}
	bS = base.B2i32(F == 0)
bA:
	fk = m.G1
	if fk == 0 {
		goto bB
	}
	cI = bS
	cJ = bR
bC:
	fl = m.G1
	if fl == 0 {
		goto bD
	}
	aT = F
bE:
	fn = m.G1
	cL = 0
	if base.B2i32(fn == cL)|base.B2i32(aS == cL) != 0 {
		goto bF
	}
bG:
	fp = m.G1
	if fp == 0 {
		goto bH
	}
	aU = aT
bI:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(aS == 1) != 0 {
		goto bJ
	}
bK:
	fs = m.G1
	if fs == 0 {
		goto m
	}
	aV = aU
n:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aS == 2) != 0 {
		goto bL
	}
bM:
	fv = m.G1
	if fv == 0 {
		goto bN
	}
m:
	fG = m.G1
	if fG == 1 {
		k = c
		l = x
		n = bQ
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
	goto K
bv:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	F = fb
	goto bw
i:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bU
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cO = 4
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cO
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = bT
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + cO
	goto m
bx:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	aS = fi
	goto by
bz:
	bS = bR
	goto bA
bB:
	if bS != 0 {
		aV = F
		goto n
	}
	if F&3 != 0 {
		aV = F
		goto n
	}
	cH = *(*int32)(unsafe.Add(a, uint32(F)))
	cI = cH
	cJ = base.B2i32(cH&2048 == 0)
	goto bC
bD:
	if cJ != 0 {
		aU = F
		goto bI
	}
	if cI&8223 == 8194 {
		goto bO
	}
	cK = F
bP:
	aT = cK
	goto bE
bO:
	fm = *(*int32)(unsafe.Add(a, uint32(F+68)))
	cK = fm
	goto bP
bF:
	m.StepsLeft = b - 1
	Fn5180(m, aT)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		bT = aT
		bU = 0
		goto i
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn4363(m, aU)
	a = m.M
	b = m.StepsLeft
	cM = 1
	fr = m.G1
	if fr == cM {
		bT = aU
		bU = cM
		goto i
	}
	goto bK
bL:
	cN = 2
	m.StepsLeft = b - 1
	Fn5039(m, aV, cN)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		bT = aV
		bU = cN
		goto i
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	ar = bQ
	goto M
N:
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
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	cQ = base.B2i32(cP&31 != 3)
	if cP&31 != 3 {
		aH = c
		aI = x
		aJ = cQ
		aK = J
		aL = E
		aM = y
		aN = h
		aO = e
		aP = f
		aQ = g
		goto h
	}
	bV = cQ
	goto O
P:
	cR = 0
	fK = m.G1
	if fK == 2 {
		goto bQ
	}
	aW = D
	cT = cR
bR:
	fR = m.G1
	if fR == 2 {
		goto bS
	}
	bW = cR
bT:
	fY = m.G1
	if fY == 0 {
		goto bU
	}
	as = cT
bV:
	f0 = m.G1
	if as != 0 {
		goto bW
	}
	cU = 1
bX:
	if cU != 0 {
		goto bY
	}
	bY = as
bZ:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(bW == 1) != 0 {
		goto b0
	}
	cX = aW
b1:
	f8 = m.G1
	if f8 == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	c2 = 1
	gi = m.G1
	if gi == c2 {
		k = c
		l = x
		n = bV
		o = J
		p = E
		q = y
		r = h
		s = e
		t = f
		u = g
		v = c2
		goto a
	}
	aX = c1
	goto Q
bQ:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(cS)))
	fQ = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	aW = fP
	cT = fQ
	goto bR
p:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = cZ
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aW
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = cY
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	c1 = 0
	goto o
bS:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	bW = fX
	goto bT
bU:
	fZ = *(*int32)(unsafe.Add(a, _consts[50]))
	as = fZ
	goto bV
bW:
	cU = f0
	goto bX
bY:
	f1 = m.G1
	cV = 0
	if base.B2i32(f1 == cV)|base.B2i32(bW == cV) != 0 {
		goto b3
	}
	bX = as
b4:
	f4 = m.G1
	if f4 == 0 {
		goto b5
	}
b6:
	bY = bX
	goto bZ
b3:
	m.StepsLeft = b - 1
	f2 = Fn9946(m, 25302458, 17)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		cY = as
		cZ = 0
		goto p
	}
	bX = f2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[50])) = bX
	goto b6
b0:
	m.StepsLeft = b - 1
	f6 = Fn10646(m, aW, bY)
	a = m.M
	b = m.StepsLeft
	cW = 1
	f7 = m.G1
	if f7 == cW {
		cY = bY
		cZ = cW
		goto p
	}
	cX = f6
	goto b1
b2:
	c1 = cX
	goto o
R:
	if aX != 2 {
		eu = c
		cs = x
		ct = aX
		cu = J
		cv = E
		cw = y
		cx = h
		cy = e
		cz = f
		cA = g
		goto bj
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aY = base.B2i32(gk&1 == 0)
	goto S
T:
	if aY == 0 {
		goto b7
	}
	c3 = aY
b8:
	b3 = c3
	G = E
	H = y
	A = c + 16
	goto j
b9:
	b0 = bZ
	goto U
b7:
	bZ = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if bZ != 0 {
		goto b9
	}
	c3 = bZ
	goto b8
V:
	b1 = 0
	gn = m.G1
	if gn == 2 {
		goto ca
	}
	c5 = b1
	c6 = b1
cb:
	gv = m.G1
	if gv == 2 {
		goto cc
	}
	c7 = b1
cd:
	gC = m.G1
	if gC == 0 {
		goto ce
	}
	aZ = c5
	a0 = c6
cf:
	gF = m.G1
	if gF == 0 {
		goto cg
	}
	a1 = aZ
ch:
	gH = m.G1
	da = 0
	if base.B2i32(gH == da)|base.B2i32(c7 == da) != 0 {
		goto ci
	}
	db = a1
cj:
	b2 = db
q:
	gK = m.G1
	if gK == 0 {
		goto ck
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gU = m.G1
	if gU == 1 {
		k = c
		l = x
		n = b0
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
	L = dd
	goto W
ca:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(c4)))
	gu = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	c5 = gt
	c6 = gu
	goto cb
cl:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = 0
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a1
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = a0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 8
	dd = 0
	goto r
cc:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	c7 = gB
	goto cd
ce:
	gD = m.G0
	c8 = gD - 16
	m.G0 = c8
	gE = *(*int32)(unsafe.Add(a, _consts[51]))
	aZ = gE
	a0 = c8
	goto cf
cg:
	if aZ == 0 {
		goto cm
	}
	gG = *(*int32)(unsafe.Add(a, _consts[52]))
	if gG == 0 {
		b2 = aZ
		goto q
	}
	m.StepsLeft = b - 1
	c9 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = c9
	a1 = c9
	goto ch
cm:
	b2 = 28490368
	goto q
ci:
	m.StepsLeft = b - 1
	gI = Fn11147(m, a1)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		goto cl
	}
	db = gI
	goto cj
ck:
	m.G0 = a0 + 16
	dd = b2
	goto r
X:
	if L == 0 {
		goto s
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(L+72))))
	if gW != 0 {
		goto s
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(L+73))))
	if de == 0 {
		b3 = de
		G = L
		H = y
		A = c + 16
		goto j
	}
s:
	df = 0
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a2 = base.B2i32(gX&1 == df)
	Y = df
	goto Y
Z:
	if a2 != 0 {
		a6 = a2
		Z = Y
		a7 = L
		a8 = y
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c+96)))
	gZ = base.B2i32(a3 == 0)
	if a3 == 0 {
		a6 = gZ
		Z = Y
		a7 = L
		a8 = a3
		goto d
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)))
	a4 = g0
	at = K + 4
	au = a3
	goto aa
ab:
	m.StepsLeft = b - 1
	g2 = Fn9383(m, au, a4, at)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		k = c
		l = x
		n = a4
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
	a5 = g2
	goto ac
ad:
	dg = base.B2i32(a5 == 0)
	if a5 == 0 {
		a6 = dg
		Z = Y
		a7 = at
		a8 = au
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dh = dg
	di = g5
	goto ae
af:
	dl = a6
	dm = Z
	goto ai
ag:
	dk = Z
	goto ah
aj:
	g8 = *(*int32)(unsafe.Add(a, uint32(A+44)))
	I = g8
	goto ak
al:
	b4 = 1
	m.StepsLeft = b - 1
	ha = Fn4400(m, c, I, D, b4, b4, x)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == b4 {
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
	a9 = ha
	goto am
an:
	if a9 < 0 {
		ev = c
		ew = a9
		ex = I
		ey = A
		ez = G
		eA = H
		eB = h
		eC = e
		eD = f
		eE = g
		goto bp
	}
	V = base.B2i32(c == 0)
	goto ao
ap:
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
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	if he&31 != 3 {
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
	dn = Q + 12
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+2)))
	if hf&4 != 0 {
		goto cn
	}
	b5 = dn
co:
	do = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	dp = base.B2i32(do == 0)
	if do == 0 {
		ah = Q
		ai = dp
		aj = I
		ak = A
		al = G
		am = H
		an = b5
		ao = e
		ap = f
		aq = g
		goto b
	}
	dq = Q
	dr = dp
	R = b5
	ds = 0
	S = Q + 4
	goto aq
cn:
	hg = *(*int32)(unsafe.Add(a, uint32(dn)))
	b5 = hg
	goto co
as:
	dv = *(*int32)(unsafe.Add(a, uint32(R+N<<2)))
	bf = base.B2i32(dv == 0)
	d = dv
	goto at
au:
	if bf != 0 {
		bM = bf
		aC = ba
		aD = bb
		aE = bc
		aF = bd
		aG = be
		goto g
	}
	av = 0
	hj = m.G0
	b6 = hj - 16
	m.G0 = b6
	if d == av {
		W = av
		goto c
	}
	if d&3 != 0 {
		W = av
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, _consts[53]))
	if dw == 0 {
		goto cp
	}
	bg = dw
cq:
	if bg != 0 {
		goto cr
	}
cs:
	b8 = bg
t:
	m.StepsLeft = b - 1
	hm = Fn5582(m, b8)
	a = m.M
	b = m.StepsLeft
	bh = hm
ct:
	bi = 0
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	if ho == bi {
		goto u
	}
	hp = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp+36)))
	if hq == bh {
		goto u
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bh+16))))
	if hr&128 == 0 {
		W = bi
		goto c
	}
u:
	hs = *(*int32)(unsafe.Add(a, uint32(bh+1340)))
	if hs == 0 {
		W = bi
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(bj+28))))
	if ht&1 == 0 {
		W = bi
		goto c
	}
	kd = *(*int64)(unsafe.Add(a, uint32(bj+8)))
	hu = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	dy = base.I32_wrap_i64(int64(uint64(kd*base.I64_extend_i32_u(d-hu)) >> 48))
	hv = *(*int32)(unsafe.Add(a, uint32(bj+int32(uint32(dy)>>3)&8188+316)))
	W = int32(uint32(hv^-1)>>(uint(dy)%32)) & 1
c:
	m.G0 = b6 + 16
	if W != 0 {
		bM = W
		aC = ba
		aD = bb
		aE = bc
		aF = bd
		aG = be
		goto g
	}
	dz = d
	dA = 1
	goto av
cu:
	hn = *(*int32)(unsafe.Add(a, uint32(bg+328)))
	bh = hn
	goto ct
cp:
	m.StepsLeft = b - 1
	b7 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b6)+12)) = b7
	if b7 == 0 {
		b8 = av
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(b7+28)))
	if dx == 0 {
		b8 = av
		goto t
	}
	hk = *(*int32)(unsafe.Add(a, uint32(dx+12)))
	bg = hk
	goto cq
cr:
	hl = *(*int32)(unsafe.Add(a, _consts[55]))
	if hl == 0 {
		goto cu
	}
	goto cs
ax:
	if j&3 != 0 {
		ca = aw
		goto v
	}
	hx = *(*int32)(unsafe.Add(a, uint32(j)))
	if hx&31 != 28 {
		ca = aw
		goto v
	}
	hy = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if hy != D {
		goto cv
	}
	dC = 0
cw:
	ca = dC
v:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	bl = base.B2i32(hz&1 == 0)
	B = ca
	goto ay
cv:
	dC = aw
	goto cw
az:
	if bl == 0 {
		goto cx
	}
	dD = bl
	dE = b9
cy:
	X = dD
	ad = bk
	T = dE
	U = ax
	bw = j + 16
	goto k
cz:
	cd = cc
	aa = cb
	goto aA
cx:
	cb = j + 96
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc != 0 {
		goto cz
	}
	dD = cc
	dE = cb
	goto cy
aB:
	ce = 0
	hC = m.G1
	if hC == 2 {
		goto cA
	}
	dG = ce
	dH = ce
cB:
	hJ = m.G1
	if hJ == 2 {
		goto cC
	}
	dI = ce
cD:
	hQ = m.G1
	if hQ == 0 {
		goto cE
	}
	bm = dG
	bn = dH
cF:
	hT = m.G1
	if hT == 0 {
		goto cG
	}
	bo = bm
cH:
	hV = m.G1
	dL = 0
	if base.B2i32(hV == dL)|base.B2i32(dI == dL) != 0 {
		goto cI
	}
	dM = bo
cJ:
	cf = dM
w:
	hY = m.G1
	if hY == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h8 = m.G1
	if h8 == 1 {
		k = j
		l = cd
		n = d
		o = bk
		p = aa
		q = B
		r = R
		s = N
		t = ax
		u = S
		v = 5
		goto a
	}
	O = dO
	goto aC
cA:
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF - 8
	hG = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(hG)))
	hH = *(*int32)(unsafe.Add(a, uint32(dF)))
	hI = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	dG = hH
	dH = hI
	goto cB
cL:
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = 0
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 4
	h4 = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bo
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bn
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 + 8
	dO = 0
	goto x
cC:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	dI = hP
	goto cD
cE:
	hR = m.G0
	dJ = hR - 16
	m.G0 = dJ
	hS = *(*int32)(unsafe.Add(a, _consts[51]))
	bm = hS
	bn = dJ
	goto cF
cG:
	if bm == 0 {
		goto cM
	}
	hU = *(*int32)(unsafe.Add(a, _consts[52]))
	if hU == 0 {
		cf = bm
		goto w
	}
	m.StepsLeft = b - 1
	dK = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = dK
	bo = dK
	goto cH
cM:
	cf = 28490368
	goto w
cI:
	m.StepsLeft = b - 1
	hW = Fn11147(m, bo)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		goto cL
	}
	dM = hW
	goto cJ
cK:
	m.G0 = bn + 16
	dO = cf
	goto x
aD:
	if O == 0 {
		goto y
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(O+72))))
	if ia != 0 {
		goto y
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(O+73))))
	if dP == 0 {
		X = dP
		ad = O
		T = aa
		U = ax
		bw = j + 16
		goto k
	}
y:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	dQ = 0
	ab = dQ
	bp = base.B2i32(ib&1 == dQ)
	goto aE
aF:
	if bp != 0 {
		ac = ab
		bt = O
		bu = aa
		bv = bp
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aa)))
	id = base.B2i32(bq == 0)
	if bq == 0 {
		ac = ab
		bt = O
		bu = bq
		bv = id
		goto e
	}
	ie = *(*int32)(unsafe.Add(a, uint32(O)))
	br = ie
	ay = bq
	az = K + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	ih = Fn9383(m, ay, br, az)
	a = m.M
	b = m.StepsLeft
	ii = m.G1
	if ii == 1 {
		k = j
		l = ab
		n = d
		o = br
		p = ay
		q = B
		r = R
		s = N
		t = az
		u = S
		v = 6
		goto a
	}
	bs = ih
	goto aI
aJ:
	dR = base.B2i32(bs == 0)
	if bs == 0 {
		ac = ab
		bt = dR
		bu = ay
		bv = az
		goto e
	}
	ik = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dS = ik
	dT = dR
	goto aK
aL:
	dU = ac
	goto aM
aN:
	dV = j
	goto aO
aP:
	cg = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	if cg != 0 {
		j = cg
		dB = X
		bk = ad
		b9 = T
		aw = B
		ax = U
		goto aw
	}
	dW = cg
	goto aQ
aR:
	io = base.B2i32(B == 0)
	if B == 0 {
		bM = io
		aC = X
		aD = ad
		aE = T
		aF = B
		aG = U
		goto g
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ch = base.B2i32(ip&1 == 0)
	goto aS
aT:
	if ch == 0 {
		goto cN
	}
	dY = ad
cO:
	bH = X
	bI = dY
	bJ = T
	bK = d + 16
	goto l
cP:
	cj = dX
	ae = ci
	goto aU
cN:
	ci = d + 96
	dX = *(*int32)(unsafe.Add(a, uint32(ci)))
	if dX != 0 {
		goto cP
	}
	dY = ci
	goto cO
aV:
	ck = 0
	is = m.G1
	if is == 2 {
		goto cQ
	}
	d0 = ck
	d1 = ck
cR:
	iz = m.G1
	if iz == 2 {
		goto cS
	}
	d2 = ck
cT:
	iG = m.G1
	if iG == 0 {
		goto cU
	}
	bx = d0
	by = d1
cV:
	iJ = m.G1
	if iJ == 0 {
		goto cW
	}
	bz = bx
cX:
	iL = m.G1
	d5 = 0
	if base.B2i32(iL == d5)|base.B2i32(d2 == d5) != 0 {
		goto cY
	}
	d6 = bz
cZ:
	cl = d6
z:
	iO = m.G1
	if iO == 0 {
		goto c0
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iY = m.G1
	if iY == 1 {
		k = cj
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
	P = d8
	goto aW
cQ:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 8
	iw = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(dZ)))
	iy = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	d0 = ix
	d1 = iy
	goto cR
c1:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = 0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bz
	*(*int32)(unsafe.Add(a, uint32(d7)+4)) = by
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 8
	d8 = 0
	goto A
cS:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	d2 = iF
	goto cT
cU:
	iH = m.G0
	d3 = iH - 16
	m.G0 = d3
	iI = *(*int32)(unsafe.Add(a, _consts[51]))
	bx = iI
	by = d3
	goto cV
cW:
	if bx == 0 {
		goto c2
	}
	iK = *(*int32)(unsafe.Add(a, _consts[52]))
	if iK == 0 {
		cl = bx
		goto z
	}
	m.StepsLeft = b - 1
	d4 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = d4
	bz = d4
	goto cX
c2:
	cl = 28490368
	goto z
cY:
	m.StepsLeft = b - 1
	iM = Fn11147(m, bz)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto c1
	}
	d6 = iM
	goto cZ
c0:
	m.G0 = by + 16
	d8 = cl
	goto A
aX:
	if P == 0 {
		goto B
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+72))))
	if i0 != 0 {
		goto B
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(P+73))))
	if i1 == 0 {
		bH = P
		bI = ae
		bJ = T
		bK = d + 16
		goto l
	}
B:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	d9 = 0
	af = d9
	bA = base.B2i32(i2&1 == d9)
	goto aY
aZ:
	if bA != 0 {
		ag = af
		bE = P
		bF = ae
		bG = bA
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ae)))
	i4 = base.B2i32(bB == 0)
	if bB == 0 {
		ag = af
		bE = P
		bF = bB
		bG = i4
		goto f
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(P)))
	bC = i5
	aA = bB
	aB = K + 12
	goto a0
a1:
	m.StepsLeft = b - 1
	i7 = Fn9383(m, aA, bC, aB)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		k = af
		l = bC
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
	bD = i7
	goto a2
a3:
	ea = base.B2i32(bD == 0)
	if bD == 0 {
		ag = af
		bE = ea
		bF = aA
		bG = aB
		goto f
	}
	ja = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eb = ja
	ec = ea
	goto a4
a5:
	ef = bE
	eg = ag
	goto a8
a6:
	ee = ag
	goto a7
a9:
	jd = *(*int32)(unsafe.Add(a, uint32(bK+44)))
	bL = jd
	goto ba
bb:
	cm = 1
	m.StepsLeft = b - 1
	jf = Fn4400(m, d, bL, D, cm, cm, 0)
	a = m.M
	b = m.StepsLeft
	jg = m.G1
	if jg == cm {
		k = bL
		l = bH
		n = d
		o = bI
		p = bJ
		q = B
		r = R
		s = N
		t = U
		u = S
		v = 9
		goto a
	}
	eh = jf
	goto bc
bd:
	bN = N + 1
	ei = *(*int32)(unsafe.Add(a, uint32(S)))
	ej = base.B2i32(uint32(bN) < uint32(ei))
	if uint32(bN) < uint32(ei) {
		dt = ej
		ba = aC
		du = d
		bb = aD
		bc = aE
		bd = aF
		N = bN
		be = aG
		goto ar
	}
	ek = ej
	el = bN
	goto be
bf:
	m.G0 = K + 16
	m.StepsLeft = b
	return
bg:
	em = 0
	jk = m.G1
	if jk == 2 {
		goto c3
	}
	aR = D
	co = 3
	en = em
c4:
	js = m.G1
	if js == 2 {
		goto c5
	}
	cp = em
c6:
	jz = m.G1
	jA = m.G1
	if jA != 0 {
		goto c7
	}
	bO = base.B2i32(aR != 10)
c8:
	if bO != 0 {
		goto c9
	}
	eo = 1
da:
	if eo != 0 {
		goto db
	}
dc:
	jE = m.G1
	if jE == 0 {
		goto dd
	}
	cq = bO
de:
	jG = m.G1
	if base.B2i32(jG == 0)|base.B2i32(cp == 1) != 0 {
		goto df
	}
dg:
	jI = m.G1
	if jI == 0 {
		goto dh
	}
di:
	jS = m.G1
	if jS == 1 {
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
	goto bh
c3:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 12
	jo = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(jo)))
	jp = *(*int32)(unsafe.Add(a, uint32(cn)))
	jq = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	jr = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	aR = jp
	co = jq
	en = jr
	goto c4
C:
	jJ = m.G2
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = et
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 4
	jO = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(jO)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aR
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(cr)+8)) = es
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR + 12
	goto di
c5:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	cp = jy
	goto c6
c7:
	bO = en
	goto c8
c9:
	eo = jz
	goto da
db:
	jB = m.G1
	ep = 0
	if base.B2i32(jB == ep)|base.B2i32(cp == ep) != 0 {
		goto dj
	}
dk:
	jD = m.G1
	if jD == 0 {
		goto dl
	}
	goto dc
dj:
	eq = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, eq)
	a = m.M
	b = m.StepsLeft
	jC = m.G1
	if jC == 1 {
		es = bO
		et = eq
		goto C
	}
	goto dk
dl:
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	jF = Fn5080(m, aR)
	a = m.M
	b = m.StepsLeft
	cq = jF
	goto de
df:
	m.StepsLeft = b - 1
	Fn5079(m, aR, cq, co)
	a = m.M
	b = m.StepsLeft
	er = 1
	jH = m.G1
	if jH == er {
		es = cq
		et = er
		goto C
	}
	goto dg
dh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	jV = *(*int32)(unsafe.Add(a, _consts[19]))
	bP = jV
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn5036(m, bP, 25286271, 0)
	a = m.M
	b = m.StepsLeft
	jX = m.G1
	if jX == 1 {
		k = bP
		l = cs
		n = ct
		o = cu
		p = cv
		q = cw
		r = cx
		s = cy
		t = cz
		u = cA
		v = 11
		goto a
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	j0 = *(*int32)(unsafe.Add(a, _consts[19]))
	cB = j0
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5036(m, cB, 25287476, 0)
	a = m.M
	b = m.StepsLeft
	j2 = m.G1
	if j2 == 1 {
		k = cB
		l = ew
		n = ex
		o = ey
		p = ez
		q = eA
		r = eB
		s = eC
		t = eD
		u = eE
		v = 12
		goto a
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, eF, eG, eH, eI, eJ, r, eK, eL, eM, eN, eO, eP, eQ, eR, N int32
	var aj, O, cf, cg, d, e, g, eS, eT, eU, eV, eW, eX, eY, f, eZ int32
	var e0, ch, c, z, e1, e2, a7, e3, ci, a8, cj, e4, e5, a9, ak, e6 int32
	var e7, ba, ck, e8, cl, e9, fa, al, fb, cm, am, an, fc, cn, bb, fd int32
	var fe, ff, fg, fh, A, fi, fj, fk, fl, fm, fn, ao, bc, bd, be, bf int32
	var co, fo, fp, fq, fr, fs, ft, fu, cp, fv, fw, bg, fx, cq, fy, fz int32
	var cr, fA, fB, fC, fD, fE, fF, fG, B, fH, fI, fJ, cs, fK, bh, fL int32
	var P, ct, fM, ap, cu, aq, fN, bi, cv, fO, ar, bj, cw, fP, Q, bk int32
	var fQ, fR, cx, fS, fT, fU, fV, cy, fW, cz, as, bl, fX, cA, fY, fZ int32
	var f0, f1, f2, bm, f3, f4, f5, at, bn, bo, f6, f7, f8, f9, ga, gb int32
	var gc, bp, gd, cB, ge, gf, bq, gg, cC, gh, gi, cD, cE, gj, gk, gl int32
	var gm, gn, gp, br, gq, gr, gs, cF, gt, gu, cG, bs, cH, cI, gv, gw int32
	var cJ, v, cK, cL, C, gx, cM, gy, R, q, gz, gA, gB, gC, cN, gD int32
	var cO, au, w, gE, bt, gF, gG, gH, gI, gJ, D, gK, gL, gM, gN, gO int32
	var gP, bu, bv, bw, av, cP, cQ, gQ, gR, gS, gT, gU, gV, gW, cR, gX int32
	var gY, bx, cS, by, bz, gZ, cT, g0, g1, cU, g2, g3, g4, g5, g6, g7 int32
	var g8, E, g9, ha, hb, cV, hc, cW, hd, he, S, hf, hg, F, hh, hi int32
	var hj, hk, hl, T, hm, hn, ho, hp, hq, cX, cY, cZ, bA, aw, hr, hs int32
	var ht, hu, hv, hw, hx, ax, hy, hz, c0, hA, hB, U, ay, az, hC, c1 int32
	var hD, c2, hE, hF, bB, hG, aA, hH, c3, aB, hI, hJ, c4, hK, V, hL int32
	var c5, c6, bC, bD, hM, hN, hO, c7, hP, c8, hQ, bE, bF, bG, bH, hR int32
	var hS, hT, hU, hV, hW, W, hX, hY, hZ, c9, h0, bI, h1, da, X, aC int32
	var h2, aD, db, h3, G, aE, h4, bJ, h5, Y, aF, aG, h6, h7, dc, h8 int32
	var h9, ia, ib, dd, ic, de, df, dg, dh, aH, bK, Z, id, ie, ig, ih int32
	var di, ii, dj, ij, aI, bL, ik, aJ, il, aa, im, in, io, ip, iq, aK int32
	var ir, is, it, iu, aL, dk, dl, dm, iv, iw, ix, iy, iz, iA, iB, dn int32
	var iC, iD, bM, do, dp, dq, dr, ds, iE, aM, iF, dt, aN, du, aO, iG int32
	var dv, iH, dw, dx, dy, dz, dA, iI, bN, bO, iJ, dB, bP, iK, iL, iM int32
	var iN, iO, iP, iQ, iR, aP, iS, iT, iU, iV, dC, iW, iX, bQ, iY, dD int32
	var dE, aQ, aR, iZ, bR, dF, i0, ab, aS, i1, i2, ac, aT, i3, i4, dG int32
	var i5, i6, i7, i8, dH, i9, dI, dJ, dK, ja, bS, dL, bT, aU, bU, ad int32
	var H, jb, s, ae, af, dM, dN, jc, dO, x, aV, jd, je, jf, dP, aW int32
	var aX, jg, bV, jh, ji, jj, jk, jl, I, jm, jn, jo, jp, jq, jr, bW int32
	var bX, bY, aY, dQ, dR, js, jt, ju, jv, jw, jx, jy, dS, jz, jA, bZ int32
	var dT, b0, b1, jB, dU, jC, jD, dV, jE, jF, jG, jH, jI, jJ, jK, J int32
	var jL, jM, jN, dW, jO, dX, b2, aZ, jP, a0, dY, dZ, d0, d1, d2, d3 int32
	var b3, b4, jQ, jR, t, jS, d4, jT, jU, b5, jV, d5, jW, jX, d6, jY int32
	var d7, d8, d9, ea, jZ, b6, a1, b7, b8, ag, j0, eb, ah, a2, ec, j1 int32
	var b9, j2, j3, ed, j4, a3, j5, j6, j7, j8, j9, ee, ca, ef, cb, eg int32
	var eh, ei, ej, ek, el, ka, kb, em, en, eo, ep, eq, er, es, et, kc int32
	var cc, eu, a4, kd, ev, ke, kf, kg, kh, ki, ew, kj, kk, a5, ex, kl int32
	var km, kn, ko, kp, kq, kr, ey, ks, kt, a6, ku, ez, cd, kv, kw, K int32
	var kx, eA, ky, eB, kz, kA, kB, kC, kD, kE, eC, kF, kG, kH, eD, kI int32
	var eE, ce, kJ, h, i, j, k, l, n, o, p, kK, kL, kM, kN, kO int32
	var kP, u, kQ, kR, kS int32
	var ai, L int64
	_ = j6
	y = 0
	eF = m.G1
	if eF == 2 {
		goto t
	}
	N = l0
	aj = l1
	O = l2
	cf = y
	cg = y
	d = y
	e = y
	g = y
u:
	eS = m.G1
	if eS == 2 {
		goto v
	}
	f = y
w:
	eZ = m.G1
	if eZ == 0 {
		goto x
	}
	c = cf
	z = cg
y:
	e1 = m.G1
	if e1 == 0 {
		goto z
	}
	a9 = N
	ak = aj
A:
	e6 = m.G1
	if e6 == 0 {
		goto B
	}
	am = a9
	an = ak
C:
	fc = m.G1
	cn = 0
	if base.B2i32(fc == cn)|base.B2i32(f == cn) != 0 {
		goto D
	}
	bh = am
E:
	fL = m.G1
	if fL == 0 {
		ce = bh
		goto e
	}
	P = bh
	ct = an
F:
	fM = m.G1
	if fM == 0 {
		goto G
	}
	as = P
	bl = ct
H:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(f == 1) != 0 {
		goto I
	}
J:
	gu = m.G1
	if gu == 0 {
		goto K
	}
	cG = as
	bs = bl
	cH = O
	cI = z
L:
	gv = m.G1
	if gv != 0 {
		goto M
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bs+328)))
	cJ = gw
N:
	v = cG
	cK = cH
	cL = cI
	C = cJ
O:
	gx = m.G1
	if gx == 0 {
		goto P
	}
	R = cK
	q = cL
Q:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 2) != 0 {
		goto R
	}
S:
	gB = m.G1
	if gB == 0 {
		goto T
	}
	au = C
	w = R
U:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	cW = au
W:
	hd = m.G1
	if hd == 0 {
		goto X
	}
	S = cW
Y:
	hf = m.G1
	if hf == 0 {
		goto Z
	}
aa:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(f == 4) != 0 {
		goto ab
	}
	bI = v
ac:
	h1 = m.G1
	if h1 == 0 {
		goto ad
	}
	aH = bI
	bK = S
	Z = w
ae:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
ag:
	ig = m.G1
	if ig == 0 {
		goto ah
	}
	aI = aH
	bL = bK
ai:
	ik = m.G1
	if ik == 0 {
		goto aj
	}
	aJ = aI
ak:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 6) != 0 {
		goto al
	}
am:
	dC = aJ
an:
	iW = m.G1
	if iW == 0 {
		goto ao
	}
	bT = dC
	aU = bL
	bU = Z
	ad = q
	H = g
ap:
	jb = m.G1
	if jb == 0 {
		goto aq
	}
	s = aU
	ae = e
ar:
	af = bT
	dM = bU
	dN = d
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = m.G1
	if jc == 0 {
		goto at
	}
	x = dM
	aV = dN
au:
	jd = m.G1
	if jd == 0 {
		goto av
	}
	aW = x
	aX = aV
aw:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(f == 7) != 0 {
		goto ax
	}
	dX = aW
ay:
	b2 = dX
	aZ = aX
f:
	jP = m.G1
	if jP == 0 {
		goto az
	}
	dZ = af
	d0 = b2
aA:
	d1 = dZ
	d2 = s
	d3 = d0
	b3 = aZ
	b4 = ae
aB:
	jQ = m.G1
	if jQ == 0 {
		goto aC
	}
	a1 = d1
	b7 = d2
	b8 = d3
	ag = ad
aD:
	j0 = m.G1
	if j0 == 0 {
		goto aE
	}
	eb = a1
aF:
	ah = eb
	a2 = b7
	ec = b8
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = m.G1
	if j1 == 0 {
		goto aH
	}
	a3 = ec
aI:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(f == 8) != 0 {
		goto aJ
	}
aK:
	j8 = m.G1
	if j8 == 0 {
		goto aL
	}
	eg = ah
	eh = a2
	ei = a3
aM:
	ej = eg
	ek = eh
	el = ei
aN:
	ka = m.G1
	if ka == 0 {
		goto aO
	}
	em = ej
aP:
	en = em
	eo = ek
	ep = el
	eq = ag
	er = b3
	es = b4
	et = H
aQ:
	kc = m.G1
	if kc == 0 {
		goto aR
	}
	a4 = en
aS:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(f == 9) != 0 {
		goto aT
	}
	eE = a4
aU:
	ce = eE
e:
	kJ = m.G1
	if kJ == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 32
	eJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	eL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(r)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eQ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	eR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = eK
	aj = eR
	O = eL
	cf = eM
	cg = eN
	d = eO
	e = eP
	g = eQ
	goto u
a:
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = p
	kM = m.G2
	kN = m.G2
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kO + 4
	kP = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = o
	kQ = m.G2
	kR = m.G2
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	*(*int32)(unsafe.Add(a, uint32(kQ))) = kS + 32
	m.StepsLeft = b
	return 0
v:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	f = eY
	goto w
x:
	e0 = m.G0
	ch = e0 - 96
	m.G0 = ch
	c = ch
	z = base.B2i32(2 <= uint32(N))
	goto y
z:
	if z != 0 {
		as = N
		bl = aj
		goto H
	}
	if N != 0 {
		goto aW
	}
	a7 = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	e3 = m.G0
	ci = 16
	a8 = e3 - ci
	m.G0 = a8
	m.StepsLeft = b - 1
	cj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cj
	e4 = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	m.StepsLeft = b - 1
	e5 = Fn10781(m, e4)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + ci
	a9 = a7
	ak = base.B2i32(e5 != 0)
	goto A
aW:
	e2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a7 = e2
	goto aX
B:
	if ak != 0 {
		P = a9
		ct = ak
		goto F
	}
	e7 = m.G0
	ba = e7 - 16
	m.G0 = ba
	m.StepsLeft = b - 1
	ck = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ck
	e8 = *(*int32)(unsafe.Add(a, uint32(ck+8)))
	m.StepsLeft = b - 1
	cl = Fn10805(m, e8)
	a = m.M
	b = m.StepsLeft
	if cl != 0 {
		goto aY
	}
	al = 0
aZ:
	m.G0 = ba + 16
	if al&1 != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	fb = Fn9954(m, al)
	a = m.M
	b = m.StepsLeft
	cm = fb
a1:
	am = cm
	an = c + 12
	goto C
aY:
	e9 = *(*int32)(unsafe.Add(a, uint32(cl+8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+32)))
	al = fa
	goto aZ
a0:
	cm = al<<8 | 14
	goto a1
D:
	bb = 0
	fd = m.G1
	if fd == 2 {
		goto a2
	}
	ao = O
	bc = am
	bd = 1
	be = an
	bf = bb
	co = bb
a3:
	fo = m.G1
	if fo == 2 {
		goto a4
	}
	cp = bb
a5:
	fv = m.G1
	if fv == 0 {
		goto a6
	}
	bg = co
a7:
	fx = m.G1
	cq = 0
	if base.B2i32(fx == cq)|base.B2i32(cp == cq) != 0 {
		goto a8
	}
	cr = ao
a9:
	fA = m.G1
	if fA == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fK = m.G1
	if fK == 1 {
		h = am
		i = an
		j = O
		k = z
		l = d
		n = e
		o = g
		p = 0
		goto a
	}
	bh = cs
	goto E
a2:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(A)))
	fj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(A)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ao = fi
	bc = fj
	bd = fk
	be = fl
	bf = fm
	co = fn
	goto a3
bb:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bg
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 24
	cs = 0
	goto g
a4:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cp = fu
	goto a5
a6:
	m.StepsLeft = b - 1
	fw = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	bg = fw
	goto a7
a8:
	m.StepsLeft = b - 1
	fy = Fn4870(m, ao, bc, bd, be, bf, bg)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		goto bb
	}
	cr = fy
	goto a9
ba:
	cs = cr
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = P
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ap
	cu = *(*int32)(unsafe.Add(a, _consts[53]))
	if cu == ap {
		goto bc
	}
	ar = cu
	bj = z
bd:
	if ar != 0 {
		goto be
	}
bf:
	Q = ar
	bk = bj
h:
	fQ = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if fQ == 1 {
		goto bg
	}
bh:
	if Q == 0 {
		goto bi
	}
	cy = Q + 328
bj:
	fW = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = fW
bk:
	v = P
	cK = Q
	cL = bk
	C = cz
	goto O
bc:
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aq
	fN = base.B2i32(aq == 0)
	if aq == 0 {
		Q = ap
		bk = fN
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	cv = base.B2i32(bi == 0)
	if bi == 0 {
		Q = ap
		bk = cv
		goto h
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	ar = fO
	bj = cv
	goto bd
be:
	cw = *(*int32)(unsafe.Add(a, _consts[55]))
	fP = base.B2i32(cw == 0)
	if cw == 0 {
		cG = P
		bs = ar
		cH = fP
		cI = bj
		goto L
	}
	goto bf
bg:
	fR = *(*int32)(unsafe.Add(a, _consts[57]))
	cx = fR + 616
	fS = *(*int32)(unsafe.Add(a, uint32(cx)))
	if fS != 0 {
		cy = cx
		goto bj
	}
	goto bh
bi:
	fT = *(*int32)(unsafe.Add(a, _consts[57]))
	fU = *(*int32)(unsafe.Add(a, uint32(fT+32)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU+328)))
	cz = fV
	goto bk
I:
	cA = 0
	fY = m.G1
	if fY == 2 {
		goto bl
	}
	at = as
	bn = cA
	bo = 1
bm:
	f6 = m.G1
	if f6 == 2 {
		goto bn
	}
	bp = cA
bo:
	gd = m.G1
	cB = 0
	if base.B2i32(gd == cB)|base.B2i32(bp == cB) != 0 {
		goto bp
	}
	bq = at
bq:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(bp == 1) != 0 {
		goto br
	}
bs:
	gi = m.G1
	if gi == 0 {
		goto bt
	}
bu:
	cF = 1
	gt = m.G1
	if gt == cF {
		h = as
		i = bl
		j = O
		k = z
		l = d
		n = e
		o = g
		p = cF
		goto a
	}
	goto J
bl:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 12
	f2 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bm)))
	f4 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	at = f3
	bn = f4
	bo = f5
	goto bm
i:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = cE
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(br))) = cD
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = bo
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	goto bu
bn:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	bp = gc
	goto bo
bp:
	m.StepsLeft = b - 1
	ge = Fn10800(m, at, bn, bo)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cD = at
		cE = 0
		goto i
	}
	bq = ge
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5210(m, bq)
	a = m.M
	b = m.StepsLeft
	cC = 1
	gh = m.G1
	if gh == cC {
		cD = bq
		cE = cC
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cJ = bs
	goto N
P:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2852
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	cM = C + 16
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(cM))))
	R = cM
	q = gy
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5648(m, C)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		h = v
		i = C
		j = R
		k = q
		l = d
		n = e
		o = g
		p = 2
		goto a
	}
	goto S
T:
	gC = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	cN = 32
	gD = gC | cN
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(gD)
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ai
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(base.B2i32(q&cN == 0))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = ai
	cO = c + 36
	au = cO
	w = cO
	goto U
V:
	bt = 0
	gF = m.G1
	if gF == 2 {
		goto bv
	}
	bu = 2801
	bv = au
	bw = 2802
	av = w
	cP = bt
	cQ = bt
bw:
	gQ = m.G1
	if gQ == 2 {
		goto bx
	}
	cR = bt
by:
	gX = m.G1
	if gX == 0 {
		goto bz
	}
	by = cP
	bz = cQ
bA:
	gZ = m.G1
	cT = 0
	if base.B2i32(gZ == cT)|base.B2i32(cR == cT) != 0 {
		goto bB
	}
	cU = av
bC:
	g2 = m.G1
	if g2 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hc = m.G1
	if hc == 1 {
		h = v
		i = au
		j = w
		k = q
		l = d
		n = e
		o = g
		p = 3
		goto a
	}
	cW = cV
	goto W
bv:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 24
	gJ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(D)))
	gL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gN = *(*int32)(unsafe.Add(a, uint32(D)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(D)+20))
	bu = gK
	bv = gL
	bw = gM
	av = gN
	cP = gP
	cQ = gO
	goto bw
bE:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = 0
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bu
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = by
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 24
	cV = 0
	goto j
bx:
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT - 4
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	cR = gW
	goto by
bz:
	gY = m.G0
	bx = gY - 16
	m.G0 = bx
	m.StepsLeft = b - 1
	cS = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = cS
	by = cS
	bz = bx
	goto bA
bB:
	m.StepsLeft = b - 1
	g0 = Fn5253(m, by, bu, bv, bw, av)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		goto bE
	}
	cU = g0
	goto bC
bD:
	m.G0 = bz + 16
	cV = cU
	goto j
X:
	he = *(*int32)(unsafe.Add(a, _consts[53]))
	S = he
	goto Y
Z:
	if S != 0 {
		en = v
		eo = S
		ep = w
		eq = q
		er = d
		es = e
		et = g
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	goto aa
ab:
	F = 0
	hh = m.G1
	if hh == 2 {
		goto bF
	}
	cX = F
	cY = F
	cZ = F
	bA = F
	aw = F
bG:
	hr = m.G1
	if hr == 2 {
		goto bH
	}
	ax = F
bI:
	hy = m.G1
	if hy == 0 {
		goto bJ
	}
	U = cX
	ay = cY
	az = cZ
bK:
	hC = m.G1
	if ay != 0 {
		goto bL
	}
	c1 = 1
bM:
	if c1 != 0 {
		goto bN
	}
	aA = U
bO:
	hH = m.G1
	if hH == 0 {
		goto bP
	}
	aB = ay
bQ:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ax == 1) != 0 {
		goto bR
	}
	V = aA
bS:
	hL = m.G1
	if hL == 0 {
		goto bT
	}
	bC = aB
	bD = aw
bU:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ax == 2) != 0 {
		goto bV
	}
	c7 = bA
bW:
	hP = m.G1
	if hP == 0 {
		goto bX
	}
bY:
	c8 = V
bZ:
	hQ = m.G1
	if hQ == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h0 = m.G1
	if h0 == 1 {
		h = v
		i = S
		j = w
		k = q
		l = d
		n = e
		o = g
		p = 4
		goto a
	}
	bI = c9
	goto ac
bF:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 20
	hl = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = *(*int32)(unsafe.Add(a, uint32(T)))
	hn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ho = *(*int32)(unsafe.Add(a, uint32(T)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(T)+16))
	hq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cX = hm
	cY = hq
	cZ = hn
	bA = hp
	aw = ho
	goto bG
d:
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bH
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 4
	hW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bE
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bA
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 20
	c9 = 0
	goto k
bH:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ax = hx
	goto bI
bJ:
	hz = m.G0
	c0 = hz - 16
	m.G0 = c0
	hA = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	hB = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	U = hA
	ay = base.B2i32(hB == 0)
	az = c0
	goto bK
bL:
	c1 = hC
	goto bM
bN:
	hD = m.G1
	c2 = 0
	if base.B2i32(hD == c2)|base.B2i32(ax == c2) != 0 {
		goto b1
	}
	bB = U
b2:
	hG = m.G1
	if hG == 0 {
		c8 = bB
		goto bZ
	}
	aA = bB
	goto bO
b1:
	m.StepsLeft = b - 1
	hE = Fn5602(m, U, 8199, 24)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		bE = U
		bF = ay
		bG = aw
		bH = 0
		goto d
	}
	bB = hE
	goto b2
bP:
	m.StepsLeft = b - 1
	c3 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c3
	aB = c3
	goto bQ
bR:
	m.StepsLeft = b - 1
	hJ = Fn5601(m, aB, aA, 7, 24)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	hK = m.G1
	if hK == c4 {
		bE = aA
		bF = aB
		bG = aw
		bH = c4
		goto d
	}
	V = hJ
	goto bS
bT:
	c5 = V + 20
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = V + 12
	*(*int64)(unsafe.Add(a, uint32(c6))) = 0
	bC = c5
	bD = c6
	goto bU
bV:
	m.StepsLeft = b - 1
	hN = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		bE = V
		bF = bC
		bG = bD
		bH = 2
		goto d
	}
	c7 = hN
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	*(*int32)(unsafe.Add(a, uint32(bC))) = c7
	goto bY
b0:
	m.G0 = az + 16
	c9 = c8
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bI
	da = *(*int32)(unsafe.Add(a, _consts[53]))
	if da == 0 {
		goto b3
	}
	G = da
	aE = w
b4:
	h4 = base.B2i32(G == 0)
	if G == 0 {
		Y = G
		aF = h4
		aG = aE
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[55]))
	if bJ != 0 {
		Y = G
		aF = bJ
		aG = aE
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(G+328)))
	df = bJ
	dg = aE
	dh = h5
b5:
	aH = dh
	bK = df
	Z = dg
	goto ae
b:
	h6 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if h6 == 1 {
		goto b6
	}
b7:
	if Y == 0 {
		goto b8
	}
	dd = Y + 328
b9:
	ic = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = ic
ca:
	df = aF
	dg = aG
	dh = de
	goto b5
b3:
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = X
	aC = 0
	h2 = base.B2i32(X == aC)
	if X == aC {
		Y = aC
		aF = X
		aG = h2
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X+28)))
	db = base.B2i32(aD == 0)
	if aD == 0 {
		Y = aC
		aF = aD
		aG = db
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	G = h3
	aE = db
	goto b4
b6:
	h7 = *(*int32)(unsafe.Add(a, _consts[57]))
	dc = h7 + 616
	h8 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if h8 != 0 {
		dd = dc
		goto b9
	}
	goto b7
b8:
	h9 = *(*int32)(unsafe.Add(a, _consts[57]))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+32)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia+328)))
	de = ib
	goto ca
af:
	m.StepsLeft = b - 1
	Fn5648(m, aH)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		h = aH
		i = bK
		j = Z
		k = q
		l = d
		n = e
		o = g
		p = 5
		goto a
	}
	goto ag
ah:
	ih = *(*int32)(unsafe.Add(a, _consts[57]))
	di = ih + 608
	ii = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = ii + 1
	*(*int32)(unsafe.Add(a, uint32(di))) = dj
	ij = *(*int32)(unsafe.Add(a, _consts[53]))
	aI = ij
	bL = dj
	goto ai
aj:
	if aI != 0 {
		dC = aI
		goto an
	}
	aJ = c + 16
	goto ak
al:
	aa = 0
	im = m.G1
	if im == 2 {
		goto cb
	}
	aL = aJ
	dk = aa
	dl = aa
	dm = aa
cc:
	iv = m.G1
	if iv == 2 {
		goto cd
	}
	dn = aa
ce:
	iC = m.G1
	if iC == 0 {
		goto cf
	}
	dt = aa
	aN = dk
	du = dl
	aO = dm
cg:
	iG = m.G1
	if iG == 0 {
		goto ch
	}
	bO = du
ci:
	iJ = m.G1
	dB = 0
	if base.B2i32(iJ == dB)|base.B2i32(dn == dB) != 0 {
		goto cj
	}
l:
	iL = m.G1
	if iL == 0 {
		goto ck
	}
m:
	iV = m.G1
	if iV == 1 {
		h = aJ
		i = bL
		j = Z
		k = q
		l = d
		n = e
		o = g
		p = 6
		goto a
	}
	goto am
cb:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 16
	iq = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(aK)))
	is = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	it = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	aL = ir
	dk = iu
	dl = is
	dm = it
	goto cc
cl:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bP
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aL
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = aN
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	goto m
cd:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 4
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	dn = iB
	goto ce
cf:
	iD = m.G0
	bM = iD - 16
	m.G0 = bM
	do = *(*int32)(unsafe.Add(a, _consts[57]))
	dp = *(*int32)(unsafe.Add(a, _consts[53]))
	if dp != 0 {
		aM = dp
		goto n
	}
	m.StepsLeft = b - 1
	dq = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = dq
	dr = 0
	ds = *(*int32)(unsafe.Add(a, uint32(dq+28)))
	if ds == dr {
		aM = dr
		goto n
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	aM = iE
n:
	iF = *(*int32)(unsafe.Add(a, uint32(do+44)))
	dt = base.B2i32(aM != iF)
	aN = bM
	du = aM
	aO = do
	goto cg
ch:
	if dt == 0 {
		goto cm
	}
	dx = *(*int32)(unsafe.Add(a, _consts[53]))
	if dx != 0 {
		bN = dx
		goto o
	}
	m.StepsLeft = b - 1
	dy = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = dy
	dz = 0
	dA = *(*int32)(unsafe.Add(a, uint32(dy+28)))
	if dA == dz {
		bN = dz
		goto o
	}
	iI = *(*int32)(unsafe.Add(a, uint32(dA+12)))
	bN = iI
o:
	bO = bN
	goto ci
cm:
	dv = aO + 48
	iH = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = iH + 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = dw
	*(*int32)(unsafe.Add(a, uint32(aL))) = dw
	goto l
cj:
	bP = 0
	m.StepsLeft = b - 1
	Fn11437(m, bO, aO, bP, bP, aL)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		goto cl
	}
	goto l
ck:
	m.G0 = aN + 16
	goto m
ao:
	iX = *(*int32)(unsafe.Add(a, _consts[53]))
	if iX != 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[57]))
	iY = *(*int32)(unsafe.Add(a, uint32(bQ+184)))
	dD = *(*int32)(unsafe.Add(a, uint32(bQ+44)))
	if iY == dD {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10050(m, bQ, dD)
	a = m.M
	b = m.StepsLeft
p:
	dE = *(*int32)(unsafe.Add(a, _consts[53]))
	if dE == 0 {
		goto cn
	}
	ab = dE
	aS = Z
co:
	if ab == 0 {
		ac = ab
		aT = aS
		goto c
	}
	i1 = *(*int32)(unsafe.Add(a, _consts[55]))
	if i1 != 0 {
		ac = ab
		aT = aS
		goto c
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	dJ = aS
	dK = i2
cp:
	ja = *(*int32)(unsafe.Add(a, _consts[57]))
	bS = ja + 8
	dL = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = dL
	aU = base.B2i32(dL == bS)
	bU = dJ
	ad = bS
	H = dK
	goto ap
c:
	i3 = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if i3 == 1 {
		goto cq
	}
cr:
	if ac == 0 {
		goto cs
	}
	dH = ac + 328
ct:
	i9 = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = i9
cu:
	dJ = aT
	dK = dI
	goto cp
cn:
	aQ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	aR = 0
	iZ = base.B2i32(aQ == aR)
	if aQ == aR {
		ac = aR
		aT = iZ
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aQ+28)))
	dF = base.B2i32(bR == 0)
	if bR == 0 {
		ac = aR
		aT = dF
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	ab = i0
	aS = dF
	goto co
cq:
	i4 = *(*int32)(unsafe.Add(a, _consts[57]))
	dG = i4 + 616
	i5 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if i5 != 0 {
		dH = dG
		goto ct
	}
	goto cr
cs:
	i6 = *(*int32)(unsafe.Add(a, _consts[57]))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6+32)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+328)))
	dI = i8
	goto cu
aq:
	if aU != 0 {
		d1 = bT
		d2 = aU
		d3 = bU
		b3 = d
		b4 = e
		goto aB
	}
	s = c + 56
	ae = c + 40
	goto ar
at:
	dO = *(*int32)(unsafe.Add(a, uint32(af+60)))
	x = dO
	aV = base.B2i32(dO == 0)
	goto au
av:
	if aV != 0 {
		b2 = x
		aZ = aV
		goto f
	}
	je = base.B2i32(x == H)
	if x == H {
		b2 = x
		aZ = je
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	L = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = L
	*(*int64)(unsafe.Add(a, uint32(s))) = L
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2853
	jf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+41)) = uint8(jf)
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c + 20
	dP = c + 36
	aW = dP
	aX = dP
	goto aw
ax:
	bV = 0
	jh = m.G1
	if jh == 2 {
		goto cv
	}
	bW = 2801
	bX = aW
	bY = 2802
	aY = aX
	dQ = bV
	dR = bV
cw:
	js = m.G1
	if js == 2 {
		goto cx
	}
	dS = bV
cy:
	jz = m.G1
	if jz == 0 {
		goto cz
	}
	b0 = dQ
	b1 = dR
cA:
	jB = m.G1
	dU = 0
	if base.B2i32(jB == dU)|base.B2i32(dS == dU) != 0 {
		goto cB
	}
	dV = aY
cC:
	jE = m.G1
	if jE == 0 {
		goto cD
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jO = m.G1
	if jO == 1 {
		h = af
		i = s
		j = aW
		k = ad
		l = aX
		n = ae
		o = H
		p = 7
		goto a
	}
	dX = dW
	goto ay
cv:
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk - 24
	jl = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jl)))
	jm = *(*int32)(unsafe.Add(a, uint32(I)))
	jn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(I)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(I)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(I)+20))
	bW = jm
	bX = jn
	bY = jo
	aY = jp
	dQ = jr
	dR = jq
	goto cw
cE:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = 0
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = b0
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 24
	dW = 0
	goto q
cx:
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv - 4
	jw = m.G2
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	dS = jy
	goto cy
cz:
	jA = m.G0
	bZ = jA - 16
	m.G0 = bZ
	m.StepsLeft = b - 1
	dT = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = dT
	b0 = dT
	b1 = bZ
	goto cA
cB:
	m.StepsLeft = b - 1
	jC = Fn5253(m, b0, bW, bX, bY, aY)
	a = m.M
	b = m.StepsLeft
	jD = m.G1
	if jD == 1 {
		goto cE
	}
	dV = jC
	goto cC
cD:
	m.G0 = b1 + 16
	dW = dV
	goto q
az:
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	dY = base.B2i32(ad != a0)
	if ad != a0 {
		af = a0
		dM = dY
		dN = aZ
		goto as
	}
	dZ = a0
	d0 = dY
	goto aA
aC:
	jR = *(*int32)(unsafe.Add(a, _consts[53]))
	if jR == 0 {
		goto cF
	}
cG:
	jX = *(*int32)(unsafe.Add(a, _consts[57]))
	d6 = jX + 608
	jY = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = jY - 1
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = 0
	ea = base.B2i32(d8&8192 == d9)
	if ea == d9 {
		goto cH
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(d7+12)))
	b6 = jZ
cI:
	a1 = base.B2i32(b6 <= 0)
	b7 = b6
	b8 = ea
	ag = c + 24
	goto aD
cF:
	t = *(*int32)(unsafe.Add(a, _consts[57]))
	jS = *(*int32)(unsafe.Add(a, uint32(t+184)))
	d4 = *(*int32)(unsafe.Add(a, uint32(t+44)))
	if jS != d4 {
		goto r
	}
	jT = *(*int32)(unsafe.Add(a, uint32(t+188)))
	jU = *(*int32)(unsafe.Add(a, uint32(t+48)))
	if jT != jU {
		goto r
	}
	m.StepsLeft = b - 1
	Fn10052(m, t, d4)
	a = m.M
	b = m.StepsLeft
r:
	b5 = t + 48
	jV = *(*int32)(unsafe.Add(a, uint32(b5)))
	d5 = jV - 1
	*(*int32)(unsafe.Add(a, uint32(b5))) = d5
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d5
	jW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if jW == 0 {
		goto cJ
	}
cK:
	goto cG
cJ:
	*(*int32)(unsafe.Add(a, uint32(t+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, t+40)
	a = m.M
	b = m.StepsLeft
	goto cK
cH:
	b6 = int32(uint32(d8)>>15) & 127
	goto cI
aE:
	if a1 != 0 {
		ej = a1
		ek = b7
		el = b8
		goto aN
	}
	eb = 0
	goto aF
aH:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(b9)+1)))
	if j2&32 != 0 {
		goto cL
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(b9+20)))
	ed = j3
cM:
	j4 = *(*int32)(unsafe.Add(a, uint32(ed+ah)))
	a3 = j4
	goto aI
cL:
	ed = b9 + 12
	goto cM
aJ:
	m.StepsLeft = b - 1
	j6 = Fn11033(m, a3)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		h = ah
		i = a2
		j = a3
		k = ag
		l = b3
		n = b4
		o = H
		p = 8
		goto a
	}
	goto aK
aL:
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ee = 1
	ca = j9 + ee
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ca
	ef = ah + 4
	cb = a2 - ee
	if cb != 0 {
		ah = ef
		a2 = cb
		ec = ca
		goto aG
	}
	eg = ef
	eh = cb
	ei = ca
	goto aM
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ag
	kb = *(*int32)(unsafe.Add(a, uint32(ag)))
	em = kb
	goto aP
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if !(uint32(cc) <= 1073741823) {
		a4 = cc
		goto aS
	}
	eu = 1
	ce = cc<<(uint(eu)%32) | eu
	goto e
aT:
	ev = 0
	ke = m.G1
	if ke == 2 {
		goto cN
	}
	a5 = a4
	ex = ev
cO:
	kl = m.G1
	if kl == 2 {
		goto cP
	}
	ey = ev
cQ:
	ks = m.G1
	if ks == 0 {
		goto cR
	}
	a6 = ex
cS:
	ku = m.G1
	ez = 0
	if base.B2i32(ku == ez)|base.B2i32(ey == ez) != 0 {
		goto cT
	}
	K = a6
cU:
	kx = m.G1
	if kx == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	kI = m.G1
	if kI == 1 {
		h = a4
		i = eo
		j = ep
		k = eq
		l = er
		n = es
		o = et
		p = 9
		goto a
	}
	eE = eD
	goto aU
cN:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 8
	ki = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(ew)))
	kk = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	a5 = kj
	ex = kk
	goto cO
cW:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = 0
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = a5
	*(*int32)(unsafe.Add(a, uint32(eC)+4)) = a6
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 8
	eD = 0
	goto s
cP:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ey = kr
	goto cQ
cR:
	kt = *(*int32)(unsafe.Add(a, _consts[17]))
	a6 = kt
	goto cS
cT:
	cd = 1
	m.StepsLeft = b - 1
	kv = Fn4174(m, a6, cd, cd)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == cd {
		goto cW
	}
	K = kv
	goto cU
cV:
	eA = *(*int32)(unsafe.Add(a, uint32(K)))
	if eA&16384 != 0 {
		goto cX
	}
	ky = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = a5
	eB = 1
cY:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = eB
	eD = K
	goto s
cX:
	*(*int32)(unsafe.Add(a, uint32(K))) = eA&-16744449 | 32768
	eB = a5
	goto cY
aV:
	m.G0 = c + 96
	m.StepsLeft = b
	return ce
}
func Fn6049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dW = Fn7622(m, aJ, 8, 25247368, 3409)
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
	b7 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = b7
	d0 = *(*int32)(unsafe.Add(a, uint32(b7+8)))
	m.StepsLeft = b - 1
	d1 = Fn10781(m, d0)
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
	cb = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = cb
	d4 = *(*int32)(unsafe.Add(a, uint32(cb+8)))
	m.StepsLeft = b - 1
	d5 = Fn10781(m, d4)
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
	ce = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = ce
	d7 = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	m.StepsLeft = b - 1
	cf = Fn10805(m, d7)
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
	ea = Fn9954(m, aL)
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
	bt = 2893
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
	ev = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	bu = ev
	goto bf
bg:
	m.StepsLeft = b - 1
	ex = Fn4870(m, aO, bq, br, bs, bt, bu)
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
	e2 = Fn10800(m, aQ, bA, bB)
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
	Fn5210(m, bD)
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
	Fn9517(m, c)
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
	fU = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	cC = Fn11093(m)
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
	fP = Fn5599(m, aj, Y, aY, cF, aZ, bG)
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
	Fn5600(m, O)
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
	cX = 27749744
bW:
	a4 = f + 16
	a5 = cX
	goto Z
bV:
	cX = 27749632
	goto bW
aa:
	m.StepsLeft = b - 1
	gc = Fn9367(m, a4, a5, W)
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
	gz = Fn3964(m, c6, a8)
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
	Fn5944(m, c, 3025, h)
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
	gW = Fn5973(m, d, al, am)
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
	g0 = Fn11033(m, bb)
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
	g8 = Fn5973(m, f, bc, 0)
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
	Fn9517(m, c)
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
	hg = Fn5981(m, c, bf, 0)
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
	hj = Fn5990(m, c, K, P)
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
	hm = Fn5990(m, f, K, 2)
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
	hq = Fn4034(m, h)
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
	Fn9421(m, bk)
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
	Fn5180(m, ac)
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
func Fn6309(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, d2, d3, d4, d5, d6, y, d7, d8, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, c, e, ca, at, au, cb, cc, cd, Y, Z, ce, ei, ej, ek int32
	var el, em, en, eo, g, ep, eq, cf, er, es, et, eu, ah, d, v, L int32
	var a7, ev, av, cg, ch, ci, a8, a9, ew, cj, ex, ey, ck, cl, cm, N int32
	var ez, ai, eA, eB, eC, cn, eD, eE, aw, ax, aa, ay, eF, co, eG, eH int32
	var eI, eJ, eK, az, eL, eM, eN, eO, ba, bb, bc, cp, eP, eQ, eR, eS int32
	var eT, eU, eV, cq, eW, eX, ab, bd, aA, aB, eY, cr, cs, eZ, e0, aC int32
	var e1, ct, e2, cu, e3, e4, e5, e6, e7, e8, aD, e9, fa, fb, cv, cw int32
	var fc, C, fd, aj, cx, fe, be, ff, fg, cy, ak, bf, aE, aF, fh, aG int32
	var fi, fj, fk, bg, fl, cz, cA, cB, bh, al, O, Q, R, fm, fn, fo int32
	var aH, fp, fq, fr, aI, cC, cD, cE, cF, bi, aJ, fs, bj, ft, fu, fv int32
	var fw, fx, bk, fy, fz, fA, am, cG, cH, fB, fC, fD, fE, fF, fG, fH int32
	var cI, fI, cJ, fJ, aK, aL, fK, cK, bl, fL, fM, S, fN, bm, cL, fO int32
	var cM, cN, fP, fQ, fR, fS, fT, fU, bn, fV, fW, fX, cO, fY, cP, G int32
	var H, f, j, I, fZ, bo, cQ, cR, bp, aM, w, f0, f1, f2, cS, bq int32
	var ac, f3, f4, an, f5, cT, f6, f7, f8, br, f9, bs, ga, ad, gb, gc int32
	var gd, aN, ge, gf, gg, bt, cU, cV, bu, cW, bv, aO, gh, bw, gi, gj int32
	var gk, gl, gm, bx, gn, gp, gq, ao, cX, cY, gr, gs, gt, gu, gv, gw int32
	var gx, cZ, gy, c0, gz, aP, aQ, gA, c1, by, gB, gC, T, gD, bz, c2 int32
	var gE, c3, c4, gF, gG, gH, gI, gJ, gK, bA, gL, gM, gN, c5, gO, c6 int32
	var P, x, h, gP, gQ, bB, c7, c8, gR, gS, c9, D, gT, gU, gV, aR int32
	var gW, da, db, gX, bC, gY, gZ, g0, g1, g2, bD, g3, g4, g5, ap, dc int32
	var dd, g6, g7, g8, g9, ha, hb, hc, de, hd, df, he, aS, aT, hf, dg int32
	var bE, hg, hh, U, hi, bF, dh, hj, di, dj, hk, hl, hm, hn, ho, hp int32
	var bG, hq, hr, hs, dk, ht, dl, bH, aq, hu, aU, hv, bI, hw, hx, hy int32
	var hz, hA, aV, hB, hC, hD, hE, bJ, bK, dm, dn, hF, hG, hH, hI, hJ int32
	var hK, hL, do, hM, hN, aW, hO, aX, bL, bM, hP, dp, dq, hQ, hR, dr int32
	var hS, hT, hU, hV, hW, hX, hY, aY, hZ, h0, h1, ds, h2, ae, h3, h4 int32
	var dt, du, dv, V, z, E, F, h5, dw, ar, h6, dx, h7, h8, h9, ia int32
	var ib, ic, id, ie, aZ, ig, ih, ii, ij, ik, il, im, bN, in, dy, io int32
	var ip, iq, dz, ir, bO, is, dA, it, iu, iv, iw, ix, dB, iy, iz, iA int32
	var iB, iC, bP, iD, bQ, iE, bR, iF, a0, iG, iH, iI, dC, W, af, iJ int32
	var a1, dD, a2, iK, bS, iL, iM, iN, iO, iP, bT, iQ, iR, iS, as, dE int32
	var dF, iT, iU, iV, iW, iX, iY, iZ, dG, i0, dH, i1, a3, a4, i2, dI int32
	var bU, i3, i4, X, i5, bV, dJ, i6, dK, dL, i7, i8, i9, ja, jb, jc int32
	var bW, jd, je, jf, dM, jg, dN, J, i, K, jh, ji, dO, jj, dP, dQ int32
	var dR, bX, bY, jk, jl, jm, jn, jo, jp, jq, jr, bZ, js, jt, ju, jv int32
	var jw, jx, jy, jz, dS, jA, jB, jC, jD, jE, jF, jG, dT, jH, jI, jJ int32
	var jK, jL, jM, jN, b0, jO, a5, jP, jQ, jR, jS, jT, jU, jV, jW, ag int32
	var jX, jY, jZ, j0, j1, j2, j3, dU, j4, j5, dV, j6, j7, dW, j8, j9 int32
	var ka, kb, kc, kd, dX, ke, kf, kg, kh, ki, b1, kj, b2, kk, kl, b3 int32
	var km, kn, ko, kp, kq, kr, b4, ks, kt, ku, a6, b5, b6, kv, kw, kx int32
	var ky, kz, kA, kB, b7, kC, dY, kD, kE, b8, kF, dZ, kG, kH, d0, d1 int32
	var kI, kJ, kK, kL, kM, kN, b9, kO, kP, kQ, kR, kS, k, l, n, o int32
	var p, q, r, s, t, u, kT, kU, kV, kW, kX, kY, A, kZ, k0, k1 int32
	B = 0
	d2 = m.G1
	if d2 == 2 {
		goto s
	}
	c = l0
	e = l1
	ca = B
	at = B
	au = B
	cb = B
	cc = B
	cd = B
	Y = B
	Z = B
	ce = B
t:
	ei = m.G1
	if ei == 2 {
		goto u
	}
	g = B
v:
	ep = m.G1
	if ep == 0 {
		goto w
	}
	ah = ca
	d = cb
	v = cc
	L = cd
	a7 = ce
x:
	ev = m.G1
	if ev == 0 {
		goto y
	}
	a8 = ah
	a9 = at
z:
	ew = m.G1
	cj = 0
	if base.B2i32(ew == cj)|base.B2i32(g == cj) != 0 {
		goto A
	}
	ck = au
B:
	cl = a8
	cm = a9
	N = ck
C:
	ez = m.G1
	if ez == 0 {
		goto D
	}
	aw = cl
	ax = cm
	aa = Y
	ay = Z
E:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 1) != 0 {
		goto F
	}
	C = ax
G:
	fd = m.G1
	if fd == 0 {
		goto H
	}
	cy = aw
	ak = C
	bf = N
	aE = aa
	aF = ay
I:
	fh = m.G1
	if fh == 0 {
		goto J
	}
	aG = cy
K:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
	bg = bf
M:
	fl = m.G1
	if fl == 0 {
		goto N
	}
	cB = aG
O:
	bh = cB
	al = ak
	O = bg
	Q = aE
	R = aF
P:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	aH = bh
R:
	fp = m.G1
	if fp == 0 {
		goto S
	}
	bi = aH
	aJ = al
T:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
	cP = O
V:
	G = bi
	H = aJ
	f = cP
	j = Q
	I = R
b:
	fZ = m.G1
	if fZ == 0 {
		goto W
	}
	bp = G
	aM = H
	w = I
X:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
Z:
	f2 = m.G1
	if f2 == 0 {
		goto aa
	}
	bq = bp
	ac = aM
ab:
	f3 = m.G1
	if f3 == 0 {
		goto ac
	}
	an = bq
ad:
	f5 = m.G1
	if an != 0 {
		goto ae
	}
	cT = 1
af:
	if cT != 0 {
		goto ag
	}
	bs = an
ah:
	ga = m.G1
	if ga != 0 {
		goto ai
	}
	ad = 1
aj:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 7) != 0 {
		goto ak
	}
	aN = bs
al:
	ge = m.G1
	if ge == 0 {
		goto am
	}
	bv = aN
	aO = f
an:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(g == 8) != 0 {
		goto ao
	}
	c6 = aO
ap:
	P = bv
	x = ad
	h = c6
c:
	gP = m.G1
	if gP == 0 {
		goto aq
	}
	D = v
ar:
	gT = m.G1
	if gT == 0 {
		goto as
	}
	aR = P
at:
	gW = m.G1
	if gW|aR == 0 {
		goto au
	}
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(g == 9) != 0 {
		goto av
	}
	dl = j
aw:
	bH = aR
	aq = dl
ax:
	hu = m.G1
	if hu != 0 {
		goto ay
	}
	aU = 0
az:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(g == 10) != 0 {
		goto aA
	}
	ae = D
aB:
	h3 = m.G1
	if h3 == 0 {
		goto aC
	}
	du = bH
	dv = aU
aD:
	V = du
	z = dv
	E = ae
	F = aq
e:
	h5 = m.G1
	if h5 == 0 {
		goto aE
	}
	ar = V
aF:
	h6 = m.G1
	if ar != 0 {
		goto aG
	}
	dx = 1
aH:
	if dx != 0 {
		goto aI
	}
	bR = d
aJ:
	iF = m.G1
	if iF != 0 {
		goto aK
	}
	a0 = L + 12
aL:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(g == 12) != 0 {
		goto aM
	}
	dC = bR
aN:
	W = a0
	af = dC
aO:
	iJ = m.G1
	if iJ == 0 {
		goto aP
	}
	a2 = af
aQ:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(g == 13) != 0 {
		goto aR
	}
	dN = h
aS:
	J = W
	i = dN
	K = a2
d:
	jh = m.G1
	if jh == 0 {
		goto aT
	}
	bY = e
aU:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(g == 14) != 0 {
		goto aV
	}
aW:
	jN = m.G1
	if jN == 0 {
		goto aX
	}
	b0 = bY
h:
	jO = m.G1
	if jO == 0 {
		goto aY
	}
	a5 = b0
i:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(g == 15) != 0 {
		goto aZ
	}
	b2 = a5
a0:
	kk = m.G1
	if kk == 0 {
		goto a1
	}
	b3 = c
a2:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(g == 16) != 0 {
		goto a3
	}
a4:
	kS = m.G1
	if kS == 0 {
		goto a5
	}
	m.StepsLeft = b
	return
s:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 44
	d6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ed = *(*int32)(unsafe.Add(a, uint32(y)+28))
	ee = *(*int32)(unsafe.Add(a, uint32(y)+32))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+40))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = d7
	e = eh
	ca = d8
	at = d9
	au = ea
	cb = eb
	cc = ec
	cd = ed
	Y = ee
	Z = ef
	ce = eg
	goto t
a:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = u
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(A)+40)) = a7
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 44
	m.StepsLeft = b
	return
u:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	g = eo
	goto v
w:
	eq = m.G0
	cf = eq - 16
	m.G0 = cf
	er = *(*int32)(unsafe.Add(a, uint32(c+12)))
	es = *(*int32)(unsafe.Add(a, uint32(c+4)))
	et = *(*int32)(unsafe.Add(a, uint32(c+8)))
	eu = *(*int32)(unsafe.Add(a, uint32(c+104)))
	ah = eu
	d = et
	v = es
	L = cf
	a7 = er
	goto x
y:
	if ah == 0 {
		cl = ah
		cm = at
		N = 2
		goto C
	}
	if e == 0 {
		goto a6
	}
	ch = ah
	ci = at
a7:
	a8 = ch
	a9 = ci
	goto z
a6:
	av = *(*int32)(unsafe.Add(a, uint32(c+124)))
	cg = base.B2i32(av != 2)
	if av != 2 {
		cy = cg
		ak = av
		bf = au
		aE = Y
		aF = Z
		goto I
	}
	ch = cg
	ci = av
	goto a7
A:
	m.StepsLeft = b - 1
	ex = Fn6555(m, c, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		k = c
		l = e
		n = a8
		o = a9
		p = au
		q = d
		r = v
		s = Y
		t = Z
		u = 0
		goto a
	}
	ck = ex
	goto B
D:
	ai = *(*int32)(unsafe.Add(a, uint32(c+40)))
	eA = base.B2i32(ai == 0)
	if ai == 0 {
		G = eA
		H = ai
		f = N
		j = Y
		I = Z
		goto b
	}
	eB = base.B2i32(e == 0)
	if e == 0 {
		bh = eB
		al = ai
		O = N
		Q = Y
		R = Z
		goto P
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c+8)))
	cn = c + 36
	eD = *(*int32)(unsafe.Add(a, uint32(cn)))
	eE = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aw = eD + eE
	ax = ai
	aa = cn
	ay = eC
	goto E
F:
	co = 0
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	ba = ay
	bb = aw
	bc = ax
	cp = co
a9:
	eP = m.G1
	if eP == 2 {
		goto ba
	}
	cq = co
bb:
	eW = m.G1
	if eW == 0 {
		goto bc
	}
	bd = bb
	aA = bc
	aB = cp
bd:
	eY = m.G1
	cr = 0
	if base.B2i32(eY == cr)|base.B2i32(cq == cr) != 0 {
		goto be
	}
	aC = aA
bf:
	e1 = m.G1
	if e1 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cw = 1
	fc = m.G1
	if fc == cw {
		k = c
		l = e
		n = aw
		o = ax
		p = N
		q = d
		r = v
		s = aa
		t = ay
		u = cw
		goto a
	}
	C = cv
	goto G
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 16
	eK = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(az)))
	eM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(az)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(az)+12))
	ba = eL
	bb = eM
	bc = eN
	cp = eO
	goto a9
bh:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ba
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aB
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	cv = 0
	goto j
ba:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	cq = eV
	goto bb
bc:
	eX = m.G0
	ab = eX - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bb
	bd = ab + 8
	aA = ab + 4
	aB = ab
	goto bd
be:
	cs = 1
	m.StepsLeft = b - 1
	eZ = Fn12469(m, ba, bd, cs, aA)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == cs {
		goto bh
	}
	aC = eZ
	goto bf
bg:
	if aC != 0 {
		goto bi
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cu = e2
bj:
	m.G0 = aB + 16
	cv = cu
	goto j
bi:
	if aC == 76 {
		goto bk
	}
	ct = aC
bl:
	*(*int32)(unsafe.Add(a, _consts[58])) = ct
	cu = -1
	goto bj
bk:
	ct = 8
	goto bl
H:
	aj = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cx = base.B2i32(C < aj)
	if cx == 0 {
		goto bm
	}
	fe = base.B2i32(C < 0)
	if C < 0 {
		G = fe
		H = C
		f = N
		j = aa
		I = aj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+40))) = aj - C
	be = c + 36
	ff = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = C + ff
	fg = 28745332
	*(*int32)(unsafe.Add(a, _consts[58])) = 6
	G = fg
	H = C
	f = N
	j = be
	I = aj
	goto b
bm:
	*(*int64)(unsafe.Add(a, uint32(aa))) = 0
	G = cx
	H = C
	f = N
	j = aa
	I = aj
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = c
	aG = L + 4
	goto K
L:
	m.StepsLeft = b - 1
	fj = Fn10079(m, ak, 3096, aG)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		k = c
		l = e
		n = aG
		o = ak
		p = bf
		q = d
		r = v
		s = aE
		t = aF
		u = 2
		goto a
	}
	bg = fj
	goto M
N:
	cz = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cA = base.B2i32(cz == 0)
	if cz == 0 {
		G = cA
		H = ak
		f = bg
		j = aE
		I = aF
		goto b
	}
	cB = cA
	goto O
Q:
	m.StepsLeft = b - 1
	fn = Fn6262(m, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		k = c
		l = e
		n = bh
		o = al
		p = O
		q = d
		r = v
		s = Q
		t = R
		u = 3
		goto a
	}
	aH = fn
	goto R
S:
	fq = base.B2i32(0 <= aH)
	if 0 <= aH {
		G = fq
		H = al
		f = O
		j = Q
		I = R
		goto b
	}
	fr = base.B2i32(O != 2)
	if O != 2 {
		G = fr
		H = al
		f = O
		j = Q
		I = R
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, _consts[58]))
	cC = 0
	cD = base.B2i32(aI+1073741824 < cC)
	if cD != cC {
		bi = cD
		aJ = aI
		goto T
	}
	cE = 1
	cF = aI << (uint(cE) % 32)
	G = cF
	H = aI
	f = cF | cE
	j = Q
	I = R
	goto b
U:
	bj = 0
	ft = m.G1
	if ft == 2 {
		goto bn
	}
	am = aJ
	cG = bj
	cH = bj
bo:
	fB = m.G1
	if fB == 2 {
		goto bp
	}
	cI = bj
bq:
	fI = m.G1
	if fI == 0 {
		goto br
	}
	aK = cG
	aL = cH
bs:
	fK = m.G1
	cK = 0
	if base.B2i32(fK == cK)|base.B2i32(cI == cK) != 0 {
		goto bt
	}
	S = aK
bu:
	fN = m.G1
	if fN == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fY = m.G1
	if fY == 1 {
		k = c
		l = e
		n = bi
		o = aJ
		p = O
		q = d
		r = v
		s = Q
		t = R
		u = 4
		goto a
	}
	cP = cO
	goto V
bn:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 12
	fx = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bk)))
	fz = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	am = fy
	cG = fz
	cH = fA
	goto bo
bw:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = am
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = aL
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 12
	cO = 0
	goto k
bp:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cI = fH
	goto bq
br:
	cJ = am >> 31
	fJ = *(*int32)(unsafe.Add(a, _consts[17]))
	aK = fJ
	aL = cJ ^ am - cJ
	goto bs
bt:
	bl = 1
	m.StepsLeft = b - 1
	fL = Fn4174(m, aK, bl, bl)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == bl {
		goto bw
	}
	S = fL
	goto bu
bv:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if bm&16384 != 0 {
		goto bx
	}
	fO = *(*int32)(unsafe.Add(a, uint32(S+16)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = aL
	cM = bm
	cN = 1
by:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = cN
	if am < 0 {
		goto bz
	}
bA:
	cO = S
	goto k
bx:
	cL = bm&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(S))) = cL
	cM = cL
	cN = aL
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(S))) = cM & -8193
	goto bA
W:
	*(*int64)(unsafe.Add(a, uint32(c+4))) = -4294967296
	bo = c + 12
	cQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	cR = cQ & -4
	*(*int32)(unsafe.Add(a, uint32(bo))) = cR
	bp = bo
	aM = cQ
	w = cR
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10179(m, c)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		k = c
		l = e
		n = bp
		o = aM
		p = f
		q = d
		r = v
		s = j
		t = w
		u = 5
		goto a
	}
	goto Z
aa:
	cS = base.B2i32(d < 3)
	bq = cS
	ac = cS | int32(uint32(aM&65536)>>16)
	goto ab
ac:
	if ac != 0 {
		P = bq
		x = ac
		h = f
		goto c
	}
	f4 = base.B2i32(v == 0)
	if v == 0 {
		P = f4
		x = ac
		h = f
		goto c
	}
	an = base.B2i32(e == 0)
	goto ad
ae:
	cT = f5
	goto af
ag:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(g == 6) != 0 {
		goto bB
	}
	br = an
bC:
	f9 = m.G1
	if f9 == 0 {
		goto bD
	}
	bs = br
	goto ah
bB:
	m.StepsLeft = b - 1
	f7 = Fn12626(m, v)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		k = c
		l = e
		n = an
		o = ac
		p = f
		q = d
		r = v
		s = j
		t = w
		u = 6
		goto a
	}
	br = f7
	goto bC
bD:
	P = br
	x = 1
	h = f
	goto c
ai:
	ad = ac
	goto aj
ak:
	m.StepsLeft = b - 1
	gc = Fn10151(m, 3097, v, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		k = c
		l = e
		n = bs
		o = ad
		p = f
		q = d
		r = v
		s = j
		t = w
		u = 7
		goto a
	}
	aN = gc
	goto al
am:
	gf = base.B2i32(0 <= aN)
	if 0 <= aN {
		P = gf
		x = ad
		h = f
		goto c
	}
	gg = base.B2i32(f != 2)
	if f != 2 {
		P = gg
		x = ad
		h = f
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, _consts[58]))
	cU = 0
	cV = base.B2i32(bt+1073741824 < cU)
	if cV != cU {
		bv = cV
		aO = bt
		goto an
	}
	bu = 1
	cW = bt << (uint(bu) % 32)
	P = cW
	x = bu
	h = cW | bu
	goto c
ao:
	bw = 0
	gi = m.G1
	if gi == 2 {
		goto bE
	}
	ao = aO
	cX = bw
	cY = bw
bF:
	gr = m.G1
	if gr == 2 {
		goto bG
	}
	cZ = bw
bH:
	gy = m.G1
	if gy == 0 {
		goto bI
	}
	aP = cX
	aQ = cY
bJ:
	gA = m.G1
	c1 = 0
	if base.B2i32(gA == c1)|base.B2i32(cZ == c1) != 0 {
		goto bK
	}
	T = aP
bL:
	gD = m.G1
	if gD == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gO = m.G1
	if gO == 1 {
		k = c
		l = e
		n = bv
		o = ad
		p = aO
		q = d
		r = v
		s = j
		t = w
		u = 8
		goto a
	}
	c6 = c5
	goto ap
bE:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 12
	gm = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gm)))
	gn = *(*int32)(unsafe.Add(a, uint32(bx)))
	gp = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ao = gn
	cX = gp
	cY = gq
	goto bF
bN:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = aQ
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 12
	c5 = 0
	goto l
bG:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	cZ = gx
	goto bH
bI:
	c0 = ao >> 31
	gz = *(*int32)(unsafe.Add(a, _consts[17]))
	aP = gz
	aQ = c0 ^ ao - c0
	goto bJ
bK:
	by = 1
	m.StepsLeft = b - 1
	gB = Fn4174(m, aP, by, by)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == by {
		goto bN
	}
	T = gB
	goto bL
bM:
	bz = *(*int32)(unsafe.Add(a, uint32(T)))
	if bz&16384 != 0 {
		goto bO
	}
	gE = *(*int32)(unsafe.Add(a, uint32(T+16)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = aQ
	c3 = bz
	c4 = 1
bP:
	*(*int32)(unsafe.Add(a, uint32(T+12))) = c4
	if ao < 0 {
		goto bQ
	}
bR:
	c5 = T
	goto l
bO:
	c2 = bz&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	c3 = c2
	c4 = aQ
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(T))) = c3 & -8193
	goto bR
aq:
	gQ = m.G0
	bB = gQ - 16
	m.G0 = bB
	m.StepsLeft = b - 1
	c7 = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+28)))
	gR = *(*int32)(unsafe.Add(a, uint32(c8+248)))
	if gR == 0 {
		goto bS
	}
	c9 = 2
bT:
	m.G0 = bB + 16
	D = c9
	goto ar
bS:
	gS = *(*int32)(unsafe.Add(a, uint32(c8+244)))
	c9 = gS
	goto bT
as:
	if x != 0 {
		V = P
		z = x
		E = D
		F = j
		goto e
	}
	gU = base.B2i32(d < 0)
	if d < 0 {
		V = gU
		z = x
		E = D
		F = j
		goto e
	}
	gV = base.B2i32(D == 2)
	if D == 2 {
		V = gV
		z = x
		E = D
		F = j
		goto e
	}
	aR = base.B2i32(1073741823 < uint32(d))
	goto at
au:
	da = 1
	db = d << (uint(da) % 32)
	bH = db
	aq = db | da
	goto ax
av:
	bC = 0
	gY = m.G1
	if gY == 2 {
		goto bU
	}
	ap = d
	dc = bC
	dd = bC
bV:
	g6 = m.G1
	if g6 == 2 {
		goto bW
	}
	de = bC
bX:
	hd = m.G1
	if hd == 0 {
		goto bY
	}
	aS = dc
	aT = dd
bZ:
	hf = m.G1
	dg = 0
	if base.B2i32(hf == dg)|base.B2i32(de == dg) != 0 {
		goto b0
	}
	U = aS
b1:
	hi = m.G1
	if hi == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ht = m.G1
	if ht == 1 {
		k = c
		l = e
		n = aR
		o = x
		p = h
		q = d
		r = D
		s = j
		t = w
		u = 9
		goto a
	}
	dl = dk
	goto aw
bU:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 12
	g2 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ap = g3
	dc = g4
	dd = g5
	goto bV
b3:
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = 0
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 4
	hp = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aT
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 12
	dk = 0
	goto m
bW:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	de = hc
	goto bX
bY:
	df = ap >> 31
	he = *(*int32)(unsafe.Add(a, _consts[17]))
	aS = he
	aT = df ^ ap - df
	goto bZ
b0:
	bE = 1
	m.StepsLeft = b - 1
	hg = Fn4174(m, aS, bE, bE)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == bE {
		goto b3
	}
	U = hg
	goto b1
b2:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if bF&16384 != 0 {
		goto b4
	}
	hj = *(*int32)(unsafe.Add(a, uint32(U+16)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = aT
	di = bF
	dj = 1
b5:
	*(*int32)(unsafe.Add(a, uint32(U+12))) = dj
	if ap < 0 {
		goto b6
	}
b7:
	dk = U
	goto m
b4:
	dh = bF&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(U))) = dh
	di = dh
	dj = aT
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(U))) = di & -8193
	goto b7
ay:
	aU = x
	goto az
aA:
	bI = 0
	hw = m.G1
	if hw == 2 {
		goto b8
	}
	bJ = D
	bK = aq
	dm = bI
	dn = bI
b9:
	hF = m.G1
	if hF == 2 {
		goto ca
	}
	do = bI
cb:
	hM = m.G1
	if hM == 0 {
		goto cc
	}
	aX = bK
	bL = dm
	bM = dn
cd:
	hP = m.G1
	dp = 0
	if base.B2i32(hP == dp)|base.B2i32(do == dp) != 0 {
		goto ce
	}
	dr = aX
cf:
	hS = m.G1
	if hS == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h2 = m.G1
	if h2 == 1 {
		k = c
		l = e
		n = bH
		o = aU
		p = h
		q = d
		r = D
		s = aq
		t = w
		u = 10
		goto a
	}
	ae = ds
	goto aB
b8:
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz - 16
	hA = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = *(*int32)(unsafe.Add(a, uint32(aV)))
	hC = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bJ = hB
	bK = hC
	dm = hE
	dn = hD
	goto b9
ch:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = 0
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bM
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bL
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	ds = 0
	goto n
ca:
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI - 4
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	do = hL
	goto cb
cc:
	hN = m.G0
	aW = hN - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bK
	hO = *(*int32)(unsafe.Add(a, _consts[59]))
	aX = hO
	bL = aW + 12
	bM = aW
	goto cd
ce:
	dq = 1
	m.StepsLeft = b - 1
	hQ = Fn11014(m, bJ, aX, dq, bL)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == dq {
		goto ch
	}
	dr = hQ
	goto cf
cg:
	m.G0 = bM + 16
	ds = dr
	goto n
aC:
	h4 = base.B2i32(ae == 10)
	if ae == 10 {
		V = h4
		z = aU
		E = ae
		F = aq
		goto e
	}
	dt = ae & -3
	du = dt
	dv = base.B2i32(dt != 0)
	goto aD
aE:
	if z != 0 {
		J = V
		i = h
		K = d
		goto d
	}
	if d < 0 {
		J = V
		i = h
		K = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = d
	dw = 1
	ar = base.B2i32(int32(uint32(a7^-1)>>(uint(dw)%32))&dw|e == 0)
	goto aF
aG:
	dx = h6
	goto aH
aI:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(g == 11) != 0 {
		goto ci
	}
	bQ = d
cj:
	iE = m.G1
	if iE == 0 {
		W = ar
		af = bQ
		goto aO
	}
	bR = bQ
	goto aJ
ci:
	h8 = m.G1
	if h8 == 2 {
		goto ck
	}
	aZ = d
cl:
	ig = m.G1
	if ig == 2 {
		goto cm
	}
	bN = 0
cn:
	in = m.G1
	dy = 0
	if base.B2i32(in == dy)|base.B2i32(bN == dy) != 0 {
		goto co
	}
cp:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(bN == 1) != 0 {
		goto cq
	}
	bO = aZ
cr:
	is = m.G1
	if is == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	iD = m.G1
	if iD == 1 {
		k = c
		l = e
		n = ar
		o = z
		p = h
		q = d
		r = E
		s = F
		t = w
		u = 11
		goto a
	}
	bQ = bP
	goto cj
ck:
	h9 = m.G2
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ib - 4
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	aZ = ie
	goto cl
o:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = dA
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	dB = 4
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + dB
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = aZ
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + dB
	bP = 0
	goto f
cm:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	bN = im
	goto cn
co:
	m.StepsLeft = b - 1
	Fn12529(m)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		dA = 0
		goto o
	}
	goto cp
cq:
	m.StepsLeft = b - 1
	iq = Fn12453(m, aZ)
	a = m.M
	b = m.StepsLeft
	dz = 1
	ir = m.G1
	if ir == dz {
		dA = dz
		goto o
	}
	bO = iq
	goto cr
cs:
	if bO != 0 {
		*(*int32)(unsafe.Add(a, _consts[58])) = bO
		bP = -1
		goto f
	}
	bP = 0
	goto f
aK:
	a0 = ar
	goto aL
aM:
	m.StepsLeft = b - 1
	iH = Fn10151(m, 3098, a0, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		k = c
		l = e
		n = a0
		o = z
		p = h
		q = bR
		r = E
		s = F
		t = w
		u = 12
		goto a
	}
	dC = iH
	goto aN
aP:
	if 0 <= af {
		J = W
		i = h
		K = af
		goto d
	}
	if e != 0 {
		J = W
		i = h
		K = af
		goto d
	}
	if h != 2 {
		J = W
		i = h
		K = af
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	if !(0 <= a1+1073741824) {
		a2 = a1
		goto aQ
	}
	dD = 1
	J = W
	i = a1<<(uint(dD)%32) | dD
	K = a1
	goto d
aR:
	bS = 0
	iL = m.G1
	if iL == 2 {
		goto ct
	}
	as = a2
	dE = bS
	dF = bS
cu:
	iT = m.G1
	if iT == 2 {
		goto cv
	}
	dG = bS
cw:
	i0 = m.G1
	if i0 == 0 {
		goto cx
	}
	a3 = dE
	a4 = dF
cy:
	i2 = m.G1
	dI = 0
	if base.B2i32(i2 == dI)|base.B2i32(dG == dI) != 0 {
		goto cz
	}
	X = a3
cA:
	i5 = m.G1
	if i5 == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jg = m.G1
	if jg == 1 {
		k = c
		l = e
		n = W
		o = z
		p = h
		q = a2
		r = E
		s = F
		t = w
		u = 13
		goto a
	}
	dN = dM
	goto aS
ct:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 12
	iP = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	iR = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	as = iQ
	dE = iR
	dF = iS
	goto cu
cC:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = as
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = a4
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 12
	dM = 0
	goto p
cv:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 4
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	dG = iZ
	goto cw
cx:
	dH = as >> 31
	i1 = *(*int32)(unsafe.Add(a, _consts[17]))
	a3 = i1
	a4 = dH ^ as - dH
	goto cy
cz:
	bU = 1
	m.StepsLeft = b - 1
	i3 = Fn4174(m, a3, bU, bU)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == bU {
		goto cC
	}
	X = i3
	goto cA
cB:
	bV = *(*int32)(unsafe.Add(a, uint32(X)))
	if bV&16384 != 0 {
		goto cD
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(X+16)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = a4
	dK = bV
	dL = 1
cE:
	*(*int32)(unsafe.Add(a, uint32(X+12))) = dL
	if as < 0 {
		goto cF
	}
cG:
	dM = X
	goto p
cD:
	dJ = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(X))) = dJ
	dK = dJ
	dL = a4
	goto cE
cF:
	*(*int32)(unsafe.Add(a, uint32(X))) = dK & -8193
	goto cG
aT:
	if e != 0 {
		b0 = e
		goto h
	}
	ji = base.B2i32(i == 2)
	if i == 2 {
		b0 = ji
		goto h
	}
	dO = i & 1
	if dO != 0 {
		a5 = dO
		goto i
	}
	jj = base.B2i32(i == 0)
	if i == 0 {
		bX = jj
		goto q
	}
	dP = i & 2
	if dP != 0 {
		bX = dP
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	dR = base.B2i32(dQ&31 == 10)
	if dQ&31 == 10 {
		a5 = dR
		goto i
	}
	bX = dR
q:
	bY = bX
	goto aU
aV:
	jl = m.G1
	if jl == 2 {
		goto cH
	}
	bZ = i
cI:
	js = m.G1
	jt = m.G1
	if jt == 2 {
		goto cJ
	}
	dS = 0
cK:
	if base.B2i32(js == 0)|base.B2i32(dS == 0) != 0 {
		goto cL
	}
cM:
	jB = m.G1
	if jB == 0 {
		goto cN
	}
cO:
	jM = m.G1
	if jM == 1 {
		k = c
		l = bY
		n = J
		o = z
		p = i
		q = K
		r = E
		s = F
		t = w
		u = 14
		goto a
	}
	goto aW
cH:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	bZ = jr
	goto cI
cP:
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + dT
	jH = m.G2
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = bZ
	jJ = m.G2
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = jL + dT
	goto cO
cJ:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 4
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	dS = jz
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn5234(m, bZ, 6, 10)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.G0 = L + 16
	m.StepsLeft = b
	return
aZ:
	jQ = m.G1
	if jQ == 2 {
		goto cQ
	}
	ag = i
cR:
	jX = m.G1
	if jX == 2 {
		goto cS
	}
	dU = 0
cT:
	j4 = m.G1
	if base.B2i32(j4 == 0)&(ag&1) != 0 {
		goto cU
	}
	j5 = m.G1
	dV = 0
	if base.B2i32(j5 == dV)|base.B2i32(dU == dV) != 0 {
		goto cV
	}
	dW = ag
cW:
	j8 = m.G1
	if j8 == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	kj = m.G1
	if kj == 1 {
		k = c
		l = a5
		n = J
		o = z
		p = i
		q = K
		r = E
		s = F
		t = w
		u = 15
		goto a
	}
	b2 = b1
	goto a0
cQ:
	jR = m.G2
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jT - 4
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	ag = jW
	goto cR
cY:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	dX = 4
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + dX
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = ag
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + dX
	b1 = 0
	goto g
cS:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	dU = j3
	goto cT
cU:
	b1 = ag >> 1
	goto g
cV:
	m.StepsLeft = b - 1
	j6 = Fn7407(m, ag)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		goto cY
	}
	dW = j6
	goto cW
cX:
	b1 = dW
	goto g
a1:
	kl = *(*int32)(unsafe.Add(a, uint32(c+24)))
	b3 = kl
	goto a2
a3:
	kn = m.G1
	if kn == 2 {
		goto cZ
	}
	a6 = 25246620
	b5 = b2
	b6 = b3
c0:
	kv = m.G1
	if kv == 2 {
		goto c1
	}
	b7 = 0
c2:
	kC = m.G1
	dY = 0
	if base.B2i32(kC == dY)|base.B2i32(b7 == dY) != 0 {
		goto c3
	}
	b8 = a6
c4:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(b7 == 1) != 0 {
		goto c5
	}
c6:
	kH = m.G1
	if kH == 0 {
		goto c7
	}
c8:
	kR = m.G1
	if kR == 1 {
		k = b3
		l = b2
		n = J
		o = z
		p = i
		q = K
		r = E
		s = F
		t = w
		u = 16
		goto a
	}
	goto a4
cZ:
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(b4)))
	kt = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	a6 = ks
	b5 = kt
	b6 = ku
	goto c0
r:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = d1
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = d0
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b9)+8)) = b6
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 12
	goto c8
c1:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	b7 = kB
	goto c2
c3:
	m.StepsLeft = b - 1
	kD = Fn5172(m, a6, b5, b6)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		d0 = a6
		d1 = 0
		goto r
	}
	b8 = kD
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn5210(m, b8)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	kG = m.G1
	if kG == dZ {
		d0 = b8
		d1 = dZ
		goto r
	}
	goto c6
c7:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6567(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, d1, d2, d3, d4, d5, g, d6, d7, d8, d9, ea, eb, ec, ed, ee int32
	var ef, eg, eh, ei, o, bp, bq, cj, ck, br, bs, bt, bu, cl, bv, bw int32
	var bx, ej, ek, el, em, en, eo, ep, p, eq, er, cm, at, d, es, cn int32
	var et, co, eu, ev, au, ac, ew, cp, av, ex, ey, ez, eA, eB, ad, eC int32
	var eD, eE, eF, by, bz, cq, cr, eG, eH, eI, eJ, eK, eL, eM, cs, eN int32
	var eO, bA, aw, bB, ax, eP, ct, eQ, eR, ay, eS, cu, eT, eU, eV, eW int32
	var eX, eY, ae, eZ, e0, e1, e2, e3, e4, cv, e5, bC, bD, e6, bE, j int32
	var e7, e8, cw, cx, e, k, af, bF, bG, ag, bH, ah, ai, aj, e9, bI int32
	var fa, cy, Q, az, aA, fb, cz, fc, fd, cA, fe, R, ff, fg, bJ, fh int32
	var fi, fj, aB, fk, fl, cB, cC, l, fm, cD, cE, cF, bK, n, aC, aD int32
	var q, cG, fn, fo, fp, aE, h, fq, cH, fr, fs, ft, fu, fv, aF, fw int32
	var fx, fy, fz, bL, bM, bN, cI, fA, fB, fC, fD, fE, fF, fG, cJ, fH int32
	var fI, S, bO, aG, aH, fJ, cK, cL, fK, fL, aI, fM, cM, fN, cN, fO int32
	var fP, fQ, fR, fS, fT, aJ, fU, fV, fW, cO, fX, aK, fY, fZ, aL, cP int32
	var cQ, K, c, J, f0, f1, aM, f2, f3, aN, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, aO, gc, gd, ge, gf, gg, gh, gi, gj, cR, gk, gl, cS, gm int32
	var cT, gn, gp, gq, gr, gs, gt, gu, cU, gv, gw, gx, gy, gz, cV, gA int32
	var aP, gB, gC, gD, aQ, gE, gF, gG, bP, gH, cW, gI, gJ, aR, gK, gL int32
	var gM, aS, aT, gN, cX, gO, gP, gQ, gR, gS, cY, gT, gU, aU, cZ, gV int32
	var bQ, gW, gX, gY, gZ, g0, g1, g2, g3, c0, g4, g5, bR, g6, g7, g8 int32
	var c1, g9, ha, hb, hc, hd, he, c2, hf, hg, hh, c3, hi, aV, hj, hk int32
	var aW, c4, c5, bS, bT, hl, c6, bU, I, hm, hn, c7, aX, ak, ho, T int32
	var hp, hq, hr, hs, ht, U, hu, hv, hw, hx, hy, hz, aY, aZ, a0, a1 int32
	var V, c8, hA, hB, hC, hD, hE, hF, hG, bV, hH, hI, c9, L, da, hJ int32
	var db, bW, hK, dc, dd, hL, hM, bX, hN, bY, hO, de, hP, df, hQ, dg int32
	var bZ, hR, dh, di, hS, hT, hU, hV, hW, hX, W, hY, hZ, h0, dj, h1 int32
	var a2, h2, dk, dl, dm, X, h3, h4, dn, h5, a3, h6, h7, h8, h9, ia int32
	var ib, ic, id, a4, ie, ig, ih, ii, ij, ik, il, im, do, in, io, dp int32
	var ip, dq, iq, ir, is, it, iu, iv, iw, dr, ix, iy, iz, iA, iB, ds int32
	var iC, b0, iD, a5, iE, iF, a6, iG, iH, iI, dt, du, iJ, iK, iL, a7 int32
	var a8, iM, dv, iN, iO, iP, iQ, iR, dw, iS, iT, a9, dx, iU, b1, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, dy, i3, i4, b2, i5, i6, i7, dz, i8 int32
	var i9, ja, jb, jc, jd, dA, je, jf, jg, dB, jh, al, ji, dC, dD, dE int32
	var am, an, jj, ba, jk, jl, jm, b3, jn, b4, b5, bb, b6, jo, ao, Y int32
	var N, O, jp, jq, jr, bc, js, dF, jt, ju, jv, jw, jx, bd, jy, jz int32
	var jA, jB, b7, b8, b9, dG, jC, jD, jE, jF, jG, jH, jI, dH, jJ, jK int32
	var Z, ca, be, bf, jL, dI, dJ, jM, jN, bg, jO, dK, jP, dL, jQ, jR int32
	var jS, jT, jU, jV, bh, jW, jX, jY, dM, jZ, ap, j0, dN, dO, bi, aq int32
	var bj, bk, j1, dP, cb, dQ, cc, j2, dR, j3, j4, cd, j5, j6, ar, j7 int32
	var s, t, u, v, w, x, y, z, A, B, C, D, j8, j9, ka, kb int32
	var kc, kd, i, ke, kf, kg int32
	var ce, kh, ki, kj, dS, bl, dT, kk, dU, aa, H, as, kl, cf, km, dV int64
	var dW, ab, bm, cg, dX, ch, ci, dY, f, P, E, dZ, kn, ko, bn, d0 int64
	var bo, F, G int64
	r = 0
	ce = 0
	d1 = m.G1
	if d1 == 2 {
		goto s
	}
	o = l0
	bp = r
	bq = r
	cj = r
	dS = ce
	ck = r
	br = r
	bs = r
	bt = r
	bl = ce
	dT = ce
	bu = r
	cl = r
	bv = r
	bw = r
	bx = r
t:
	ej = m.G1
	if ej == 2 {
		goto u
	}
	p = r
v:
	eq = m.G1
	if eq == 0 {
		goto w
	}
	at = cj
	aa = dS
	d = ck
	H = dT
x:
	es = m.G1
	if es == 0 {
		goto y
	}
	au = at
	as = bl
	ac = cl
z:
	ew = m.G1
	cp = 0
	if base.B2i32(ew == cp)|base.B2i32(p == cp) != 0 {
		goto A
	}
	ab = aa
B:
	e3 = m.G1
	if e3 == 0 {
		goto C
	}
	bC = au
	bm = ab
	cg = as
	bD = ac
d:
	e6 = m.G1
	if e6 != 0 {
		goto D
	}
	dX = bm
E:
	bE = bC
	ch = bm
	ci = dX
	j = bD
e:
	e7 = m.G1
	if e7 == 0 {
		goto F
	}
	cw = bE
	dY = ch
	cx = br
	e = bu
	k = bw
G:
	af = bp
	bF = bq
	bG = cw
	f = dY
	ag = cx
	bH = bs
	ah = bt
	P = ci
	ai = bv
	aj = bx
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = m.G1
	if e9 == 0 {
		goto H
	}
	Q = bF
	az = bG
	aA = bH
I:
	fb = m.G1
	cz = 0
	if j&base.B2i32(fb == cz) == cz {
		goto J
	}
	bJ = aA
K:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(p == 2) != 0 {
		goto L
	}
	aB = bJ
M:
	fk = m.G1
	if fk == 0 {
		goto N
	}
	cB = az
O:
	cC = cB
	l = aB
	E = P
P:
	fm = m.G1
	if fm == 0 {
		goto Q
	}
	cD = cC
	cE = ai
R:
	cF = af
	bK = Q
	n = cD
	aC = ag
	aD = ah
	q = cE
	cG = aj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = m.G1
	if fn == 0 {
		goto T
	}
	aE = cF
	h = cG
U:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(p == 3) != 0 {
		goto V
	}
	aK = bK
W:
	fY = m.G1
	fZ = m.G1
	if fZ != 0 {
		goto X
	}
	aL = base.B2i32(0 <= aK)
Y:
	if aL != 0 {
		goto Z
	}
	cP = 1
aa:
	if cP != 0 {
		goto ab
	}
	bi = aL
	aq = aK
	bj = aC
	bk = aD
ac:
	j1 = m.G1
	if j1 == 0 {
		goto ad
	}
	dQ = n
	cc = q
ae:
	j2 = m.G1
	if j2 == 0 {
		goto af
	}
ag:
	j4 = m.G1
	if j4 == 0 {
		ar = d
		goto b
	}
	cd = d
g:
	j5 = m.G1
	if j5 == 0 {
		goto ah
	}
ai:
	ar = cd
b:
	j7 = m.G1
	if j7 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 76
	d5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(g)))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kh = *(*int64)(unsafe.Add(a, uint32(g)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ec = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ki = *(*int64)(unsafe.Add(a, uint32(g)+40))
	kj = *(*int64)(unsafe.Add(a, uint32(g)+48))
	ed = *(*int32)(unsafe.Add(a, uint32(g)+56))
	ee = *(*int32)(unsafe.Add(a, uint32(g)+60))
	ef = *(*int32)(unsafe.Add(a, uint32(g)+64))
	eg = *(*int32)(unsafe.Add(a, uint32(g)+68))
	eh = *(*int32)(unsafe.Add(a, uint32(g)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = d6
	bp = ei
	bq = d8
	cj = d7
	dS = kh
	ck = d9
	br = ea
	bs = eb
	bt = ec
	bl = ki
	dT = kj
	bu = ed
	cl = ee
	bv = ef
	bw = eg
	bx = eh
	goto t
a:
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = D
	ka = m.G2
	kb = m.G2
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = kc + 4
	kd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(kd)))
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
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg + 76
	m.StepsLeft = b
	return 0
u:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	p = ep
	goto v
w:
	er = m.G0
	cm = er - 20496
	m.G0 = cm
	kk = *(*int64)(unsafe.Add(a, uint32(o+16)))
	dU = *(*int64)(unsafe.Add(a, uint32(o+24)))
	at = base.B2i32(0 <= dU)
	aa = dU
	d = cm
	H = kk
	goto x
y:
	if at == 0 {
		goto ak
	}
	cn = 1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(o+40))))
	co = et & cn
	if co == 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(o+32)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+8)))
	au = ev
	as = -1
	ac = cn
	goto z
ak:
	bC = at
	bm = aa
	cg = bl
	bD = 1
	goto d
al:
	bC = co
	bm = aa
	cg = bl
	bD = 0
	goto d
A:
	av = 0
	ex = m.G1
	if ex == 2 {
		goto am
	}
	by = au
	cf = aa
	bz = av
	cq = av
	cr = av
an:
	eG = m.G1
	if eG == 2 {
		goto ao
	}
	cs = av
ap:
	eN = m.G1
	if eN == 0 {
		goto aq
	}
	aw = bz
	bB = cq
	ax = cr
ar:
	eP = m.G1
	ct = 0
	if base.B2i32(eP == ct)|base.B2i32(cs == ct) != 0 {
		goto as
	}
	ay = aw
at:
	eS = m.G1
	if eS == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e2 = m.G1
	if e2 == 1 {
		s = bp
		t = bq
		u = au
		F = aa
		v = br
		w = bs
		x = bt
		G = as
		y = bu
		z = ac
		A = bv
		B = bw
		C = bx
		D = 0
		goto a
	}
	ab = dW
	goto B
am:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 24
	eB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(ad)))
	kl = *(*int64)(unsafe.Add(a, uint32(ad)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	by = eC
	cf = kl
	bz = eD
	cq = eF
	cr = eE
	goto an
av:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = by
	*(*int64)(unsafe.Add(a, uint32(ae)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = bB
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	dW = 0
	goto h
ao:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cs = eM
	goto ap
aq:
	eO = m.G0
	bA = eO - 16
	m.G0 = bA
	aw = bz & 255
	bB = bA + 8
	ax = bA
	goto ar
as:
	m.StepsLeft = b - 1
	eQ = Fn12466(m, by, cf, aw, bB)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto av
	}
	ay = eQ
	goto at
au:
	if ay != 0 {
		goto aw
	}
	km = *(*int64)(unsafe.Add(a, uint32(ax)+8))
	dV = km
ax:
	m.G0 = ax + 16
	dW = dV
	goto h
aw:
	if ay == 76 {
		goto ay
	}
	cu = ay
az:
	*(*int32)(unsafe.Add(a, _consts[58])) = cu
	dV = -1
	goto ax
ay:
	cu = 70
	goto az
C:
	e4 = base.B2i32(0 <= ab)
	if 0 <= ab {
		bE = e4
		ch = ab
		ci = as
		j = ac
		goto e
	}
	cv = *(*int32)(unsafe.Add(a, _consts[58]))
	e5 = base.B2i32(cv == 0)
	if cv == 0 {
		bE = e5
		ch = ab
		ci = as
		j = ac
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o+56))) = 25242513
	cd = d
	goto g
D:
	dX = cg
	goto E
F:
	e8 = base.B2i32(H == 0)
	if H == 0 {
		ar = d
		goto b
	}
	cw = e8
	dY = H
	cx = o - -64
	e = o + 36
	k = o + 48
	goto G
H:
	if 16384 <= f {
		goto aA
	}
	bI = base.I32_wrap_i64(f)
aB:
	fa = base.B2i32(0 <= H)
	if 0 <= H {
		goto aC
	}
	cy = 16384
aD:
	Q = cy
	az = fa
	aA = bI
	goto I
aA:
	bI = 16384
	goto aB
aC:
	cy = bI
	goto aD
J:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(p == 1) != 0 {
		goto aE
	}
	R = aA
aF:
	ff = m.G1
	if ff == 0 {
		goto aG
	}
	bJ = R
	goto K
aE:
	m.StepsLeft = b - 1
	fd = Fn6569(m, 0, o, d, Q, P)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fe = m.G1
	if fe == cA {
		s = af
		t = Q
		u = az
		F = f
		v = ag
		w = aA
		x = ah
		G = P
		y = e
		z = j
		A = ai
		B = k
		C = aj
		D = cA
		goto a
	}
	R = fd
	goto aF
aG:
	fg = base.B2i32(R <= 0)
	if R <= 0 {
		ar = d
		goto b
	}
	cC = fg
	l = R
	E = P + base.I64_extend_i32_u(R)
	goto P
L:
	m.StepsLeft = b - 1
	fi = Fn6569(m, 0, o, d, Q, -1)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		s = af
		t = Q
		u = az
		F = f
		v = ag
		w = bJ
		x = ah
		G = P
		y = e
		z = j
		A = ai
		B = k
		C = aj
		D = 2
		goto a
	}
	aB = fi
	goto M
N:
	fl = base.B2i32(aB <= 0)
	if aB <= 0 {
		ar = d
		goto b
	}
	cB = fl
	goto O
Q:
	cD = l
	cE = 0
	goto R
T:
	fo = *(*int32)(unsafe.Add(a, uint32(e)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+8)))
	aE = fp
	h = d + q
	goto U
V:
	cH = 0
	fr = m.G1
	if fr == 2 {
		goto aH
	}
	bL = aE
	bM = h
	bN = n
	cI = cH
aI:
	fA = m.G1
	if fA == 2 {
		goto aJ
	}
	cJ = cH
aK:
	fH = m.G1
	if fH == 0 {
		goto aL
	}
	bO = bM
	aG = bN
	aH = cI
aM:
	fJ = m.G1
	cK = 0
	if base.B2i32(fJ == cK)|base.B2i32(cJ == cK) != 0 {
		goto aN
	}
	aI = aG
aO:
	fM = m.G1
	if fM == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fX = m.G1
	if fX == 1 {
		s = aE
		t = bK
		u = n
		F = f
		v = aC
		w = l
		x = aD
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 3
		goto a
	}
	aK = cO
	goto W
aH:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 16
	fv = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(aF)))
	fx = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	bL = fw
	bM = fx
	bN = fy
	cI = fz
	goto aI
aQ:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = 0
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bL
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = aH
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	cO = 0
	goto i
aJ:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	cJ = fG
	goto aK
aL:
	fI = m.G0
	S = fI - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bN
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bM
	bO = S + 8
	aG = S + 4
	aH = S
	goto aM
aN:
	cL = 1
	m.StepsLeft = b - 1
	fK = Fn12469(m, bL, bO, cL, aG)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == cL {
		goto aQ
	}
	aI = fK
	goto aO
aP:
	if aI != 0 {
		goto aR
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cN = fN
aS:
	m.G0 = aH + 16
	cO = cN
	goto i
aR:
	if aI == 76 {
		goto aT
	}
	cM = aI
aU:
	*(*int32)(unsafe.Add(a, _consts[58])) = cM
	cN = -1
	goto aS
aT:
	cM = 8
	goto aU
X:
	aL = aE
	goto Y
Z:
	cP = fY
	goto aa
ab:
	cQ = aL
	K = aK
	c = aC
	J = aD
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 == 0 {
		goto aW
	}
	aM = cQ
aX:
	f2 = m.G1
	if f2 == 0 {
		goto aY
	}
	aN = aM
aZ:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(p == 4) != 0 {
		goto a0
	}
	aP = aN
a1:
	gB = m.G1
	if gB == 0 {
		goto a2
	}
	aQ = aP
a3:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(p == 5) != 0 {
		goto a4
	}
	bP = aQ
a5:
	gH = m.G1
	if gH == 0 {
		ao = bP
		Y = K
		N = c
		O = J
		goto c
	}
	cW = bP
a6:
	gI = m.G1
	if gI == 0 {
		goto a7
	}
	aR = cW
a8:
	gK = m.G1
	if gK == 0 {
		goto a9
	}
	aS = aR
	aT = K
ba:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(p == 6) != 0 {
		goto bb
	}
	aV = J
bc:
	hj = m.G1
	hk = m.G1
	if hk != 0 {
		goto bd
	}
	aW = base.B2i32(aV != 2)
be:
	if aW != 0 {
		goto bf
	}
	c4 = 1
bg:
	if c4 != 0 {
		goto bh
	}
	dE = aW
	am = aT
	an = aV
bi:
	jj = m.G1
	if jj == 0 {
		goto bj
	}
	ba = dE
bk:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(p == 11) != 0 {
		goto bl
	}
	b3 = ba
bm:
	jn = m.G1
	if jn == 0 {
		ao = b3
		Y = am
		N = c
		O = an
		goto c
	}
	b4 = b3
	b5 = am
	bb = c
	b6 = an
j:
	jo = m.G1
	if jo == 0 {
		goto bn
	}
	ao = b4
	Y = b5
	N = bb
	O = b6
c:
	jp = m.G1
	if jp == 0 {
		goto bo
	}
	bc = ao
bp:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(p == 12) != 0 {
		goto bq
	}
	ap = Y
br:
	j0 = m.G1
	if j0 == 0 {
		goto bs
	}
	dO = bc
bt:
	bi = dO
	aq = ap
	bj = N
	bk = O
	goto ac
aW:
	f1 = *(*int32)(unsafe.Add(a, _consts[58]))
	aM = base.B2i32(f1 != 27)
	goto aX
aY:
	if aM != 0 {
		cW = aM
		goto a6
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = f3
	goto aZ
a0:
	f5 = m.G1
	if f5 == 2 {
		goto bu
	}
	aO = aN
bv:
	gc = m.G1
	gd = m.G1
	if gd == 2 {
		goto bw
	}
	cR = 0
bx:
	if base.B2i32(gc == 0)|base.B2i32(cR == 0) != 0 {
		goto by
	}
	cS = aO
bz:
	gm = m.G1
	if gm == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gA = m.G1
	if gA == 1 {
		s = aN
		t = K
		u = n
		F = f
		v = c
		w = l
		x = J
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 4
		goto a
	}
	aP = cV
	goto a1
bu:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	aO = gb
	goto bv
bB:
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = 0
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + cU
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = aO
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + cU
	cV = 0
	goto k
bw:
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg - 4
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	cR = gj
	goto bx
by:
	m.StepsLeft = b - 1
	gk = Fn5081(m, aO, 27870368)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto bB
	}
	cS = gk
	goto bz
bA:
	cT = *(*int32)(unsafe.Add(a, uint32(cS+24)))
	gn = *(*int32)(unsafe.Add(a, uint32(cT+16)))
	gp = *(*int32)(unsafe.Add(a, uint32(cT+20)))
	cV = base.B2i32(gn&(gp^-1)&10 != 0)
	goto k
a2:
	gC = base.B2i32(aP == 0)
	if aP == 0 {
		ao = gC
		Y = K
		N = c
		O = J
		goto c
	}
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = gD
	goto a3
a4:
	m.StepsLeft = b - 1
	gF = Fn10165(m, 3296, aQ)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		s = aQ
		t = K
		u = n
		F = f
		v = c
		w = l
		x = J
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 5
		goto a
	}
	bP = gF
	goto a5
a7:
	gJ = *(*int32)(unsafe.Add(a, _consts[58]))
	aR = base.B2i32(gJ == 6)
	goto a8
a9:
	if aR != 0 {
		gL = *(*int32)(unsafe.Add(a, uint32(e)))
		gM = *(*int32)(unsafe.Add(a, uint32(c)))
		aS = gM
		aT = gL
		goto ba
	}
	b4 = aR
	b5 = K
	bb = 25258207
	b6 = J
	goto j
bb:
	cX = 0
	gO = m.G1
	if gO == 2 {
		goto bC
	}
	aU = aS
	cZ = cX
bD:
	gV = m.G1
	if gV != 0 {
		goto bE
	}
	bQ = 2
bF:
	gW = m.G1
	gX = m.G1
	if gX == 2 {
		goto bG
	}
	c0 = cX
bH:
	if base.B2i32(gW == 0)|base.B2i32(c0 == 0) != 0 {
		goto bI
	}
	bR = aU
bJ:
	g6 = m.G1
	if g6 == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hi = m.G1
	if hi == 1 {
		s = aS
		t = aT
		u = n
		F = f
		v = c
		w = l
		x = J
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 6
		goto a
	}
	aV = c3
	goto bc
bL:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aU
	*(*int32)(unsafe.Add(a, uint32(c2)+4)) = bQ
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 8
	c3 = 0
	goto l
bC:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 8
	gS = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(gS)))
	gT = *(*int32)(unsafe.Add(a, uint32(cY)))
	gU = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	aU = gT
	cZ = gU
	goto bD
bE:
	bQ = cZ
	goto bF
bG:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	c0 = g3
	goto bH
bI:
	m.StepsLeft = b - 1
	g4 = Fn5081(m, aU, 27870368)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		goto bL
	}
	bR = g4
	goto bJ
bK:
	g7 = *(*int32)(unsafe.Add(a, uint32(bR+248)))
	if g7 != 0 {
		goto bM
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bR+244)))
	c1 = g8
bN:
	c3 = c1
	goto l
bM:
	c1 = bQ
	goto bN
bd:
	aW = aS
	goto be
bf:
	c4 = hj
	goto bg
bh:
	c5 = aW
	bS = aT
	bT = aV
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = m.G1
	if hl == 0 {
		goto bP
	}
	bU = c5
	I = bS
bQ:
	hm = m.G1
	if hm == 0 {
		goto bR
	}
	aX = bU
	ak = bT
bS:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(p == 7) != 0 {
		goto bT
	}
	a2 = aX
bU:
	h2 = m.G1
	if h2 == 0 {
		goto bV
	}
	dl = a2
bW:
	dm = dl
	X = ak
bX:
	h3 = m.G1
	if h3 == 0 {
		goto bY
	}
	a3 = dm
bZ:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(p == 8) != 0 {
		goto b0
	}
	b0 = a3
b1:
	iD = m.G1
	if iD != 0 {
		goto b2
	}
	a5 = base.B2i32(b0 == 0)
b3:
	iE = m.G1
	if iE == 0 {
		goto b4
	}
	a6 = a5
b5:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(p == 9) != 0 {
		goto b6
	}
	dt = a6
b7:
	du = dt
b8:
	iJ = m.G1
	if iJ == 0 {
		goto b9
	}
	a7 = du
	a8 = I
ca:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(p == 10) != 0 {
		goto cb
	}
	al = X
cc:
	ji = m.G1
	if ji == 0 {
		goto cd
	}
	dD = a7
ce:
	dE = dD
	am = a8
	an = al
	goto bi
bP:
	c6 = *(*int32)(unsafe.Add(a, uint32(bS+8)))
	bU = base.B2i32(c6 != -1)
	I = c6
	goto bQ
bR:
	if bU != 0 {
		c7 = 1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = c7
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = I
		aX = d + 16396
		ak = I + c7
		goto bS
	}
	hn = 28745332
	*(*int32)(unsafe.Add(a, _consts[58])) = 8
	dm = hn
	X = bT
	goto bX
bT:
	T = 0
	hp = m.G1
	if hp == 2 {
		goto cf
	}
	aY = ak
	aZ = T
	a0 = aX
	a1 = T
	V = T
	c8 = T
cg:
	hA = m.G1
	if hA == 2 {
		goto ch
	}
	bV = T
ci:
	hH = m.G1
	if hH == 0 {
		goto cj
	}
	L = c8
	da = T
ck:
	hJ = m.G1
	if hJ == 0 {
		goto cl
	}
	bW = V
cm:
	hK = m.G1
	dc = 0
	if base.B2i32(hK == dc)|base.B2i32(bV == dc) != 0 {
		goto cn
	}
	bX = bW
co:
	hN = m.G1
	if hN == 0 {
		bZ = bX
		goto m
	}
	bY = bX
cp:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(bV == 1) != 0 {
		goto cq
	}
	dg = bY
cr:
	bZ = dg
m:
	hR = m.G1
	if hR == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	h1 = m.G1
	if h1 == 1 {
		s = aX
		t = I
		u = n
		F = f
		v = c
		w = l
		x = ak
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 7
		goto a
	}
	a2 = dj
	goto bU
cf:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 24
	ht = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	hv = *(*int32)(unsafe.Add(a, uint32(U)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(U)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(U)+16))
	hz = *(*int32)(unsafe.Add(a, uint32(U)+20))
	aY = hu
	aZ = hv
	a0 = hw
	a1 = hx
	V = hy
	c8 = hz
	goto cg
o:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = di
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aY
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = dh
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = L
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
	dj = 0
	goto n
ch:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bV = hG
	goto ci
cj:
	hI = m.G0
	c9 = hI - 16
	m.G0 = c9
	L = c9
	da = base.B2i32(V == 0)
	goto ck
cl:
	if da != 0 {
		bY = V
		goto cp
	}
	dZ = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if !(1000000 <= uint64(dZ)) {
		*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
		kn = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(L))) = kn
		db = base.I32_wrap_i64(dZ) * 1000
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = db
		bW = db
		goto cm
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = 28
	bZ = -1
	goto m
cn:
	dd = 0
	m.StepsLeft = b - 1
	hL = Fn12425(m, aY, aZ, a0, a1, L, dd)
	a = m.M
	b = m.StepsLeft
	hM = m.G1
	if hM == 1 {
		dh = bW
		di = dd
		goto o
	}
	bX = hL
	goto co
cq:
	de = 0
	m.StepsLeft = b - 1
	hP = Fn12425(m, aY, aZ, a0, a1, de, de)
	a = m.M
	b = m.StepsLeft
	df = 1
	hQ = m.G1
	if hQ == df {
		dh = bY
		di = df
		goto o
	}
	dg = hP
	goto cr
cs:
	m.G0 = L + 16
	dj = bZ
	goto n
bV:
	dk = base.B2i32(0 <= a2)
	if 0 <= a2 {
		ao = dk
		Y = I
		N = c
		O = ak
		goto c
	}
	dl = dk
	goto bW
bY:
	h4 = *(*int32)(unsafe.Add(a, _consts[58]))
	dn = base.B2i32(h4 == 27)
	if dn != 0 {
		h5 = *(*int32)(unsafe.Add(a, uint32(c)))
		a3 = h5
		goto bZ
	}
	b4 = dn
	b5 = I
	bb = 25186257
	b6 = X
	goto j
b0:
	h7 = m.G1
	if h7 == 2 {
		goto ct
	}
	a4 = a3
cu:
	ie = m.G1
	ig = m.G1
	if ig == 2 {
		goto cv
	}
	do = 0
cw:
	if base.B2i32(ie == 0)|base.B2i32(do == 0) != 0 {
		goto cx
	}
	dp = a4
cy:
	ip = m.G1
	if ip == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	iC = m.G1
	if iC == 1 {
		s = a3
		t = I
		u = n
		F = f
		v = c
		w = l
		x = X
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 8
		goto a
	}
	b0 = ds
	goto b1
ct:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	a4 = id
	goto cu
cA:
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(it))) = 0
	iu = m.G2
	iv = m.G2
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	dr = 4
	*(*int32)(unsafe.Add(a, uint32(iu))) = iw + dr
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = a4
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + dr
	ds = 0
	goto p
cv:
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij - 4
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	do = im
	goto cw
cx:
	m.StepsLeft = b - 1
	in = Fn5081(m, a4, 27870368)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		goto cA
	}
	dp = in
	goto cy
cz:
	dq = *(*int32)(unsafe.Add(a, uint32(dp+24)))
	iq = *(*int32)(unsafe.Add(a, uint32(dq+16)))
	ir = *(*int32)(unsafe.Add(a, uint32(dq+20)))
	ds = base.B2i32(iq&(ir^-1)&10 != 0)
	goto p
b2:
	a5 = b0
	goto b3
b4:
	if a5 != 0 {
		du = a5
		goto b8
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	a6 = iF
	goto b5
b6:
	m.StepsLeft = b - 1
	iH = Fn10165(m, 3296, a6)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		s = a6
		t = I
		u = n
		F = f
		v = c
		w = l
		x = X
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 9
		goto a
	}
	dt = iH
	goto b7
b9:
	iK = *(*int32)(unsafe.Add(a, uint32(e)))
	iL = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = iL
	a8 = iK
	goto ca
cb:
	dv = 0
	iN = m.G1
	if iN == 2 {
		goto cB
	}
	a9 = a7
	dx = dv
cC:
	iU = m.G1
	if iU != 0 {
		goto cD
	}
	b1 = 2
cE:
	iV = m.G1
	iW = m.G1
	if iW == 2 {
		goto cF
	}
	dy = dv
cG:
	if base.B2i32(iV == 0)|base.B2i32(dy == 0) != 0 {
		goto cH
	}
	b2 = a9
cI:
	i5 = m.G1
	if i5 == 0 {
		goto cJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jh = m.G1
	if jh == 1 {
		s = a7
		t = a8
		u = n
		F = f
		v = c
		w = l
		x = X
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 10
		goto a
	}
	al = dB
	goto cc
cK:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = a9
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = b1
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 8
	dB = 0
	goto q
cB:
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ - 8
	iR = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = *(*int32)(unsafe.Add(a, uint32(dw)))
	iT = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	a9 = iS
	dx = iT
	goto cC
cD:
	b1 = dx
	goto cE
cF:
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ - 4
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	dy = i2
	goto cG
cH:
	m.StepsLeft = b - 1
	i3 = Fn5081(m, a9, 27870368)
	a = m.M
	b = m.StepsLeft
	i4 = m.G1
	if i4 == 1 {
		goto cK
	}
	b2 = i3
	goto cI
cJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(b2+248)))
	if i6 != 0 {
		goto cL
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(b2+244)))
	dz = i7
cM:
	dB = dz
	goto q
cL:
	dz = b1
	goto cM
cd:
	dC = base.B2i32(al == 2)
	if al == 2 {
		c5 = dC
		bS = a8
		bT = al
		goto bO
	}
	dD = dC
	goto ce
bj:
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = am
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = an
	ba = d + 16396
	goto bk
bl:
	m.StepsLeft = b - 1
	jl = Fn10165(m, 3293, ba)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		s = ba
		t = am
		u = n
		F = f
		v = c
		w = l
		x = an
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 11
		goto a
	}
	b3 = jl
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(o+56))) = bb
	cd = d
	goto g
bo:
	jq = *(*int32)(unsafe.Add(a, uint32(e)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq+8)))
	bc = jr
	goto bp
bq:
	dF = 0
	jt = m.G1
	if jt == 2 {
		goto cN
	}
	b7 = bc
	b8 = h
	b9 = n
	dG = dF
cO:
	jC = m.G1
	if jC == 2 {
		goto cP
	}
	dH = dF
cQ:
	jJ = m.G1
	if jJ == 0 {
		goto cR
	}
	ca = b8
	be = b9
	bf = dG
cS:
	jL = m.G1
	dI = 0
	if base.B2i32(jL == dI)|base.B2i32(dH == dI) != 0 {
		goto cT
	}
	bg = be
cU:
	jO = m.G1
	if jO == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	jZ = m.G1
	if jZ == 1 {
		s = bc
		t = Y
		u = n
		F = f
		v = N
		w = l
		x = O
		G = E
		y = e
		z = j
		A = q
		B = k
		C = h
		D = 12
		goto a
	}
	ap = dM
	goto br
cN:
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw - 16
	jx = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(jx)))
	jy = *(*int32)(unsafe.Add(a, uint32(bd)))
	jz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	jB = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	b7 = jy
	b8 = jz
	b9 = jA
	dG = jB
	goto cO
cW:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = 0
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = bf
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 16
	dM = 0
	goto r
cP:
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF - 4
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	dH = jI
	goto cQ
cR:
	jK = m.G0
	Z = jK - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = b8
	ca = Z + 8
	be = Z + 4
	bf = Z
	goto cS
cT:
	dJ = 1
	m.StepsLeft = b - 1
	jM = Fn12469(m, b7, ca, dJ, be)
	a = m.M
	b = m.StepsLeft
	jN = m.G1
	if jN == dJ {
		goto cW
	}
	bg = jM
	goto cU
cV:
	if bg != 0 {
		goto cX
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	dL = jP
cY:
	m.G0 = bf + 16
	dM = dL
	goto r
cX:
	if bg == 76 {
		goto cZ
	}
	dK = bg
c0:
	*(*int32)(unsafe.Add(a, _consts[58])) = dK
	dL = -1
	goto cY
cZ:
	dK = 8
	goto c0
bs:
	dN = base.B2i32(ap < 0)
	if ap < 0 {
		cQ = dN
		K = ap
		c = N
		J = O
		goto aV
	}
	dO = dN
	goto bt
ad:
	ko = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = ko + base.I64_extend_i32_u(aq)
	dP = aq + q
	cb = n - aq
	if cb != 0 {
		cF = bi
		bK = aq
		n = cb
		aC = bj
		aD = bk
		q = dP
		cG = h
		goto S
	}
	dQ = cb
	cc = dP
	goto ae
af:
	bn = 0
	dR = base.B2i32(H < bn)
	if H < bn {
		goto c1
	}
	d0 = base.I64_extend_i32_u(l)
c2:
	bo = f - d0
	if H < bn {
		af = bi
		bF = dR
		bG = dQ
		f = bo
		ag = bj
		bH = l
		ah = bk
		P = E
		ai = cc
		aj = h
		goto f
	}
	j3 = base.B2i32(0 < bo)
	if 0 < bo {
		af = bi
		bF = dR
		bG = j3
		f = bo
		ag = bj
		bH = l
		ah = bk
		P = E
		ai = cc
		aj = h
		goto f
	}
	goto ag
c1:
	d0 = bn
	goto c2
ah:
	j6 = *(*int32)(unsafe.Add(a, _consts[58]))
	*(*int32)(unsafe.Add(a, uint32(o+44))) = j6
	goto ai
aj:
	m.G0 = ar + 20496
	m.StepsLeft = b
	return 0
}
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aD = Fn6968(m, cO)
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
	aH = Fn6968(m, cS)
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
	aN = Fn6968(m, cW)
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
	dc = Fn6969(m, f, s, ab, ac, g, p)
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
	Fn6745(m, f, s, d, N, ae)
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
	dx = Fn6733(m, f, ag, -1, 14, bU, bU)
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
	dB = Fn6743(m, f, c, ah, 0)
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
	dI = Fn6969(m, f, s, ak, al, g, v)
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
	dP = Fn6969(m, f, s, ao, as, g, ap)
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
func Fn8164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, dP, dQ, dR, dS, dT, z, dU, dV, dW, dX, dY, dZ, d0, d1, K int32
	var r, d, L, cc, a4, cd, ak, d2, d3, d4, d5, d6, d7, d8, e, d9 int32
	var ea, ce, al, o, eb, ec, E, N, ed, cf, ee, ef, A, eg, am, eh int32
	var ei, S, ej, a5, ek, el, an, em, cg, ch, en, x, eo, ep, ao, ci int32
	var cj, eq, ap, a6, ck, aq, er, T, a7, U, es, ar, et, eu, ev, ew int32
	var ex, as, ey, ez, eA, eB, F, cl, cm, cn, eC, eD, eE, eF, eG, eH int32
	var eI, co, eJ, eK, a8, cp, V, eL, eM, a9, at, ba, bb, eN, cq, eO int32
	var eP, au, eQ, cr, eR, eS, bc, eT, eU, eV, eW, eX, eY, av, eZ, e0 int32
	var e1, cs, e2, bd, e3, aw, e4, e5, e6, ax, be, bf, bg, bh, e7, ct int32
	var e8, e9, fa, fb, fc, bi, fd, fe, ff, ay, bj, bk, fg, fh, fi, fj int32
	var fk, fl, fm, bl, fn, cu, fo, fp, bm, fq, cv, fr, fs, cw, cx, ft int32
	var fu, fv, fw, fx, fy, bn, fz, fA, fB, fC, fD, W, X, G, B, H int32
	var fE, fF, az, fG, bo, fH, fI, fJ, fK, fL, bp, fM, fN, fO, p, cy int32
	var cz, fP, fQ, fR, fS, fT, fU, fV, Y, fW, fX, cA, bq, Z, fY, fZ int32
	var cB, cC, cD, aA, f0, cE, f1, f2, br, f3, O, cF, f4, cG, f5, I int32
	var aa, f6, f7, cH, f8, aB, f9, bs, aC, ga, gb, gc, cI, bt, cJ, gd int32
	var bu, cK, ge, gf, bv, gg, gh, gi, aD, aE, aF, gj, gk, gl, gm, gn int32
	var gp, bw, gq, gr, gs, cL, gt, cM, cN, c, gu, gv, ab, aG, gw, gx int32
	var bx, cO, cP, gy, cQ, C, q, aH, s, gz, aI, gA, cR, cS, cT, by int32
	var gB, cU, gC, gD, gE, gF, gG, cV, gH, gI, aJ, cW, gJ, gK, gL, gM int32
	var gN, gO, gP, bz, gQ, gR, ac, gS, cX, gT, cY, gU, gV, bA, gW, bB int32
	var gX, gY, cZ, gZ, c0, g0, c1, c2, g1, g2, g3, g4, g5, g6, c3, g7 int32
	var g8, g9, c4, ha, aK, c5, hb, c6, f, aL, hc, hd, he, c7, c8, c9 int32
	var bC, bD, hf, hg, hh, bE, hi, aM, da, db, dc, aN, bF, bG, hj, hk int32
	var hl, y, ad, t, ae, hm, hn, ho, aO, J, hp, hq, hr, hs, ht, hu int32
	var aP, hv, hw, hx, hy, af, bH, bI, bJ, hz, hA, hB, hC, hD, hE, hF int32
	var hG, dd, hH, hI, de, hJ, hK, hL, hM, hN, hO, hP, aQ, hQ, hR, hS int32
	var df, hT, dg, hU, hV, ag, hW, dh, hX, hY, hZ, h0, h1, h2, h3, h4 int32
	var aR, h5, h6, h7, h8, h9, ia, ib, ic, di, dj, id, ie, dk, ig, ih int32
	var ii, ij, ik, il, dl, im, in, io, ip, iq, dm, ir, aS, is, it, aT int32
	var iu, iv, iw, ix, iy, iz, aU, iA, iB, iC, iD, ah, bK, bL, bM, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, dn, iM, iN, do, iO, iP, iQ, iR, iS int32
	var iT, iU, aV, iV, iW, iX, dp, iY, dq, dr, bN, iZ, ds, i0, aW, ai int32
	var u, aX, v, i1, i2, dt, i3, bO, bP, i4, bQ, i5, i6, i7, i8, i9 int32
	var bR, ja, jb, jc, P, bS, bT, jd, je, jf, jg, jh, ji, jj, aY, jk int32
	var du, jl, jm, aj, jn, jo, dv, jp, aZ, jq, jr, dw, dx, js, jt, ju int32
	var bU, bV, bW, jv, jw, jx, jy, jz, jA, bX, jB, jC, jD, dy, jE, w int32
	var jF, dz, bY, bZ, jG, jH, dA, jI, jJ, b0, jK, jL, jM, a0, Q, jN int32
	var jO, jP, dB, dC, b1, jQ, jR, jS, jT, jU, jV, jW, jX, a1, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, dD, dE, j6, j7, dF, j8, j9, ka, kb, kc int32
	var kd, dG, ke, kf, kg, kh, ki, dH, kj, a2, kk, dI, kl, b2, b3, b4 int32
	var b5, b6, km, kn, dJ, a3, b7, b8, b9, ca, ko, kp, kq, dK, dL, dM int32
	var dN, dO, kr, ks, cb, kt, ku, kv, g, h, i, j, k, l, n, kw int32
	var kx, ky, kz, kA, kB, D, kC, kD, kE int32
	R = 0
	dP = m.G1
	if dP == 2 {
		goto y
	}
	K = l0
	r = l1
	d = l2
	L = l3
	cc = R
	a4 = R
	cd = R
	ak = R
z:
	d2 = m.G1
	if d2 == 2 {
		goto A
	}
	e = R
B:
	d9 = m.G1
	if d9 == 0 {
		goto C
	}
	al = cc
	o = cd
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	E = al
	N = a4
F:
	ed = m.G1
	cf = 0
	if base.B2i32(ed == cf)|base.B2i32(e == cf) != 0 {
		goto G
	}
	A = ak
H:
	eg = m.G1
	if eg != 0 {
		goto I
	}
	am = base.B2i32(K != 1)
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	S = am
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	an = N
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	cg = S
	ch = an
P:
	en = m.G1
	if en == 0 {
		goto Q
	}
	T = cg
	a7 = r
	U = ch
R:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	bd = a7
T:
	e3 = m.G1
	if e3 == 0 {
		goto U
	}
	aw = bd
V:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
X:
	e6 = m.G1
	if e6 == 0 {
		goto Y
	}
	ax = T
	be = aw
	bf = E
	bg = U
	bh = A
Z:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 4) != 0 {
		goto aa
	}
ab:
	fD = m.G1
	if fD == 0 {
		goto ac
	}
	W = ax
	X = be
	G = bf
	B = bg
	H = bh
e:
	fE = m.G1
	if fE == 0 {
		goto ad
	}
	az = W
ae:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	cM = H
ag:
	cN = az
	c = cM
ah:
	gu = m.G1
	if gu == 0 {
		goto ai
	}
	ab = cN
	aG = X
aj:
	gw = m.G1
	if gw == 0 {
		goto ak
	}
	C = ab
	q = aG
	aH = G
	s = B
al:
	gz = m.G1
	if gz == 0 {
		goto am
	}
	aI = aH
an:
	gA = m.G1
	if gA == 0 {
		goto ao
	}
	by = aI
ap:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(e == 6) != 0 {
		goto aq
	}
	aK = by
ar:
	if aK == 2 {
		goto as
	}
	c5 = aK
at:
	hb = m.G1
	if hb != 0 {
		goto au
	}
	c6 = c5
av:
	f = c6
	aL = aK
f:
	hc = m.G1
	if hc == 0 {
		goto aw
	}
	bD = aL
ax:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(e == 7) != 0 {
		goto ay
	}
	bE = bD
az:
	hi = m.G1
	if hi == 0 {
		goto aA
	}
	aN = C
	bF = d
	bG = bE
aB:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(e == 8) != 0 {
		goto aC
	}
aD:
	hl = m.G1
	if hl == 0 {
		goto aE
	}
	y = aN
	ad = f
	t = bF
	ae = bG
b:
	hm = m.G1
	if hm == 0 {
		goto aF
	}
	aO = ad
	J = ae
aG:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(e == 9) != 0 {
		goto aH
	}
	dg = aO
aI:
	hU = m.G1
	if hU == 0 {
		goto aJ
	}
	ag = dg
aK:
	hW = m.G1
	if ag != 0 {
		goto aL
	}
	dh = 1
aM:
	if dh != 0 {
		goto aN
	}
	dr = y
	bN = ag
aO:
	iZ = m.G1
	if iZ == 0 {
		goto aP
	}
	aW = dr
	ai = bN
	u = t
	aX = J
	v = s
aQ:
	i1 = m.G1
	if i1 == 0 {
		goto aR
	}
	bP = aW
aS:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(e == 12) != 0 {
		goto aT
	}
	w = aX
aU:
	jF = m.G1
	if jF == 0 {
		goto aV
	}
	a0 = bP
	Q = ai
aW:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(e == 13) != 0 {
		goto aX
	}
aY:
	jP = m.G1
	if jP == 0 {
		goto aZ
	}
	b1 = a0
a0:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(e == 14) != 0 {
		goto a1
	}
	a2 = b1
a2:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(e == 15) != 0 {
		goto a3
	}
a4:
	b2 = a2
	b3 = Q
	b4 = u
	b5 = w
	b6 = v
k:
	km = m.G1
	if km == 0 {
		goto a5
	}
	a3 = b2
	b7 = b3
	b8 = b4
	b9 = b5
	ca = b6
a6:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(e == 16) != 0 {
		goto a7
	}
a8:
	kq = m.G1
	if kq == 0 {
		goto a9
	}
	dK = a3
	dL = b7
	dM = b8
	dN = b9
	dO = ca
ba:
	kr = m.G1
	if kr == 0 {
		goto bb
	}
	cb = dK
bc:
	kt = m.G1
	if base.B2i32(kt == 0)|base.B2i32(e == 17) != 0 {
		goto bd
	}
be:
	kv = m.G1
	if kv == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 32
	dT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	dV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+24))
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	d1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	K = dU
	r = d1
	d = dV
	L = dW
	cc = dX
	a4 = dY
	cd = dZ
	ak = d0
	goto z
a:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = n
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = l
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 32
	m.StepsLeft = b
	return 0
A:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	e = d8
	goto B
C:
	ea = m.G0
	ce = ea - 32
	m.G0 = ce
	al = base.B2i32(uint32(K-3) <= 4294967293)
	o = ce
	goto D
E:
	if al != 0 {
		ax = K
		be = r
		bf = al
		bg = a4
		bh = ak
		goto Z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ec
	E = 1
	N = o + 24
	goto F
G:
	m.StepsLeft = b - 1
	ee = Fn9969(m, N)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		g = K
		h = r
		i = d
		j = E
		k = N
		l = ak
		n = 0
		goto a
	}
	A = ee
	goto H
I:
	am = K
	goto J
K:
	if am != 0 {
		cg = am
		ch = N
		goto P
	}
	ei = *(*int32)(unsafe.Add(a, _consts[63]))
	S = ei
	goto L
M:
	a5 = 1
	m.StepsLeft = b - 1
	ek = Fn8053(m, S, a5)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == a5 {
		g = S
		h = r
		i = d
		j = E
		k = N
		l = A
		n = a5
		goto a
	}
	an = ek
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = an
	W = S
	X = r
	G = E
	B = an
	H = A
	goto e
Q:
	x = *(*int32)(unsafe.Add(a, uint32(r+4)))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = x
	if x == 0 {
		aq = r
		goto g
	}
	if x&3 != 0 {
		aq = r
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if eo&31 != 12 {
		aq = r
		goto g
	}
	ep = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ao = ep & -2
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = base.B2i32(ao != 27855664)
	if ci == 0 {
		goto bh
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if cj != 0 {
		ao = cj
		goto bg
	}
	eq = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ap = eq & -2
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = base.B2i32(ap != 27855536)
	if a6 == 0 {
		goto bj
	}
	ck = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if ck != 0 {
		ap = ck
		goto bi
	}
	aq = a6
g:
	er = *(*int32)(unsafe.Add(a, _consts[64]))
	T = er
	a7 = aq
	U = x
	goto R
bh:
	W = ao
	X = ci
	G = 0
	B = x
	H = A
	goto e
bj:
	W = ap
	X = a6
	G = 1
	B = x
	H = A
	goto e
S:
	ar = 0
	et = m.G1
	if et == 2 {
		goto bk
	}
	F = U
	cl = ar
	cm = ar
	cn = ar
bl:
	eC = m.G1
	if eC == 2 {
		goto bm
	}
	co = ar
bn:
	eJ = m.G1
	if eJ == 0 {
		goto bo
	}
	a9 = F
	at = cl
	ba = cm
	bb = cn
bp:
	eN = m.G1
	cq = 0
	if base.B2i32(eN == cq)|base.B2i32(co == cq) != 0 {
		goto bq
	}
	au = at
br:
	eQ = m.G1
	if eQ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e2 = m.G1
	if e2 == 1 {
		g = T
		h = a7
		i = d
		j = E
		k = U
		l = A
		n = 2
		goto a
	}
	bd = cs
	goto T
bk:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 16
	ex = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(as)))
	ez = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(as)+12))
	F = ey
	cl = ez
	cm = eB
	cn = eA
	goto bl
bt:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = ba
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	cs = 0
	goto l
bm:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	co = eI
	goto bn
bo:
	eK = m.G0
	a8 = eK - 16
	m.G0 = a8
	if F == 0 {
		goto m
	}
	if F&3 != 0 {
		goto m
	}
	V = F + 4
c:
	eL = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	eM = Fn7578(m, eL)
	a = m.M
	b = m.StepsLeft
	a9 = 0
	at = eM
	ba = a8 + 15
	bb = a8
	goto bp
m:
	switch F {
	case 0:
		V = 28506244
		goto c
	default:
	case 2:
		goto bu
	case 6:
		goto bv
	}
	if F&1 != 0 {
		goto bw
	}
	cp = 28507740
bx:
	V = cp
	goto c
bv:
	V = 28506240
	goto c
bu:
	V = 28506236
	goto c
bw:
	cp = 28506172
	goto bx
bq:
	m.StepsLeft = b - 1
	eO = Fn10559(m, at, ba, 4920)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		goto bt
	}
	au = eO
	goto br
bs:
	if au == 2 {
		bc = a9
		goto n
	}
	cr = au + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if eR&32 == 0 {
		bc = cr
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cr)))
	bc = eS
n:
	m.G0 = bb + 16
	cs = bc
	goto l
U:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bd
	aw = o + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25358371, aw)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = T
		h = aw
		i = d
		j = E
		k = U
		l = A
		n = 3
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ct = 2
	e8 = m.G1
	if e8 == ct {
		goto by
	}
	ay = ax
	bj = 1
	bk = ct
bz:
	fg = m.G1
	if fg == 2 {
		goto bA
	}
	bl = 0
bB:
	fn = m.G1
	cu = 0
	if base.B2i32(fn == cu)|base.B2i32(bl == cu) != 0 {
		goto bC
	}
	bm = ay
bD:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(bl == 1) != 0 {
		goto bE
	}
bF:
	fs = m.G1
	if fs == 0 {
		goto bG
	}
bH:
	fC = m.G1
	if fC == 1 {
		g = ax
		h = be
		i = d
		j = bf
		k = bg
		l = bh
		n = 4
		goto a
	}
	goto ab
by:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 12
	fc = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	fe = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ay = fd
	bj = fe
	bk = ff
	goto bz
o:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = cx
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = cw
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = bk
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 12
	goto bH
bA:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	bl = fm
	goto bB
bC:
	m.StepsLeft = b - 1
	fo = Fn10800(m, ay, bj, bk)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		cw = ay
		cx = 0
		goto o
	}
	bm = fo
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn5210(m, bm)
	a = m.M
	b = m.StepsLeft
	cv = 1
	fr = m.G1
	if fr == cv {
		cw = bm
		cx = cv
		goto o
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	if H != 0 {
		cN = W
		c = H
		goto ah
	}
	fF = *(*int32)(unsafe.Add(a, uint32(o)+24))
	az = fF
	goto ae
af:
	bo = 0
	fH = m.G1
	if fH == 2 {
		goto bI
	}
	p = az
	cy = bo
	cz = bo
bJ:
	fP = m.G1
	if fP == 2 {
		goto bK
	}
	Y = bo
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	bq = cy
	Z = cz
bN:
	fY = m.G1
	if fY|bq == 0 {
		goto bO
	}
	aA = bq
bP:
	f0 = m.G1
	cE = 0
	if base.B2i32(f0 == cE)|base.B2i32(Y == cE) != 0 {
		goto bQ
	}
	br = p
bR:
	f3 = m.G1
	if f3 == 0 {
		bt = br
		cJ = aA
		goto bS
	}
	O = br
	cF = aA
bT:
	f4 = m.G1
	if f4 == 0 {
		goto bU
	}
	I = O
	aa = cF
h:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(Y == 1) != 0 {
		goto bV
	}
	aB = aa
bW:
	f9 = m.G1
	if base.B2i32(f9 == 0)&base.B2i32(aB == 2) != 0 {
		bu = I
		cK = aB
		goto bX
	}
	bs = I
	aC = aB
bY:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(Y == 2) != 0 {
		goto bZ
	}
	cI = bs
b0:
	bt = cI
	cJ = aC
bS:
	gd = m.G1
	if gd == 0 {
		goto b1
	}
	bu = bt
	cK = cJ
bX:
	ge = m.G1
	if ge == 0 {
		goto b2
	}
	bv = bu
b3:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(Y == 3) != 0 {
		goto b4
	}
b5:
	gi = m.G1
	if gi == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gt = m.G1
	if gt == 1 {
		g = az
		h = X
		i = d
		j = G
		k = B
		l = H
		n = 5
		goto a
	}
	cM = cL
	goto ag
bI:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bp)))
	fN = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	p = fM
	cy = fO
	cz = fN
	goto bJ
d:
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = aF
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 4
	gp = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aD
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = Z
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 12
	cL = 0
	goto p
bK:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	Y = fV
	goto bL
bM:
	fX = m.G0
	cA = fX - 16
	m.G0 = cA
	bq = base.B2i32(p&255 == 14)
	Z = cA
	goto bN
bO:
	fZ = base.B2i32(p == 0)
	if p == 0 {
		I = p
		aa = fZ
		goto h
	}
	cB = p & 3
	if cB != 0 {
		I = p
		aa = cB
		goto h
	}
	cC = *(*int32)(unsafe.Add(a, uint32(p)))
	cD = base.B2i32(cC&31 != 20)
	if cC&31 != 20 {
		O = p
		cF = cD
		goto bT
	}
	aA = cD
	goto bP
bQ:
	m.StepsLeft = b - 1
	f1 = Fn9936(m, p)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		aD = p
		aE = aA
		aF = 0
		goto d
	}
	br = f1
	goto bR
bU:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	f5 = base.B2i32(cG&31 != 5)
	if cG&31 != 5 {
		I = O
		aa = f5
		goto h
	}
	bs = O
	aC = O
	goto bY
bV:
	m.StepsLeft = b - 1
	f7 = Fn7625(m, I, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cH = 1
	f8 = m.G1
	if f8 == cH {
		aD = I
		aE = aa
		aF = cH
		goto d
	}
	aB = f7
	goto bW
bZ:
	m.StepsLeft = b - 1
	gb = Fn9948(m, aC)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		aD = bs
		aE = aC
		aF = 2
		goto d
	}
	cI = gb
	goto b0
b1:
	m.G0 = Z + 16
	cL = bt
	goto p
b2:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	gf = *(*int32)(unsafe.Add(a, _consts[64]))
	bv = gf
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn5036(m, bv, 25250384, Z)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		aD = bv
		aE = cK
		aF = 3
		goto d
	}
	goto b5
b6:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gv = *(*int32)(unsafe.Add(a, uint32(B+16)))
	ab = B + 20
	aG = gv & 1
	goto aj
ak:
	if G != 0 {
		aW = ab
		ai = aG
		u = d
		aX = G
		v = B
		goto aQ
	}
	if aG == 0 {
		goto b7
	}
	bx = ab
b8:
	cO = 16
	cP = bx + cO
	gy = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(gy+cO)))
	C = bx
	q = cQ
	aH = base.B2i32(d == cQ)
	s = cP
	goto al
b7:
	gx = *(*int32)(unsafe.Add(a, uint32(ab)))
	bx = gx
	goto b8
am:
	if aH != 0 {
		y = C
		ad = q
		t = d
		ae = aH
		goto b
	}
	aI = base.B2i32(q == 0)
	goto an
ao:
	if aI != 0 {
		f = q
		aL = aI
		goto f
	}
	cR = q & 3
	if cR != 0 {
		f = q
		aL = cR
		goto f
	}
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	cT = base.B2i32(cS&8223 != 8195)
	if cS&8223 != 8195 {
		f = q
		aL = cT
		goto f
	}
	by = cT
	goto ap
aq:
	cU = 0
	gC = m.G1
	if gC == 2 {
		goto b9
	}
	aJ = q
	cW = cU
ca:
	gJ = m.G1
	if gJ == 2 {
		goto cb
	}
	bz = cU
cc:
	gQ = m.G1
	if gQ == 0 {
		goto cd
	}
	ac = cW
ce:
	gS = m.G1
	if ac != 0 {
		goto cf
	}
	cX = 1
cg:
	if cX != 0 {
		goto ch
	}
	bB = ac
ci:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(bz == 1) != 0 {
		goto cj
	}
	c0 = aJ
ck:
	g0 = m.G1
	if g0 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ha = m.G1
	if ha == 1 {
		g = C
		h = q
		i = d
		j = by
		k = s
		l = c
		n = 6
		goto a
	}
	aK = c4
	goto ar
b9:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 8
	gG = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = *(*int32)(unsafe.Add(a, uint32(cV)))
	gI = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	aJ = gH
	cW = gI
	goto ca
r:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = c2
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aJ
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = c1
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	c4 = 0
	goto q
cb:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	bz = gP
	goto cc
cd:
	gR = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = gR
	goto ce
cf:
	cX = gS
	goto cg
ch:
	gT = m.G1
	cY = 0
	if base.B2i32(gT == cY)|base.B2i32(bz == cY) != 0 {
		goto cm
	}
	bA = ac
cn:
	gW = m.G1
	if gW == 0 {
		goto co
	}
cp:
	bB = bA
	goto ci
cm:
	m.StepsLeft = b - 1
	gU = Fn9946(m, 25302458, 17)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		c1 = ac
		c2 = 0
		goto r
	}
	bA = gU
	goto cn
co:
	*(*int32)(unsafe.Add(a, _consts[50])) = bA
	goto cp
cj:
	m.StepsLeft = b - 1
	gY = Fn10646(m, aJ, bB)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	gZ = m.G1
	if gZ == cZ {
		c1 = bB
		c2 = cZ
		goto r
	}
	c0 = gY
	goto ck
cl:
	c4 = c0
	goto q
as:
	c5 = q
	goto at
au:
	c6 = q
	goto av
aw:
	hd = base.B2i32(f == d)
	if f == d {
		y = C
		ad = f
		t = d
		ae = hd
		goto b
	}
	he = base.B2i32(f == 0)
	if f == 0 {
		bC = he
		goto s
	}
	c7 = f & 3
	if c7 != 0 {
		bC = c7
		goto s
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	c9 = base.B2i32(c8&31 == 3)
	if c8&31 == 3 {
		y = C
		ad = f
		t = d
		ae = c9
		goto b
	}
	bC = c9
s:
	bD = bC
	goto ax
ay:
	m.StepsLeft = b - 1
	hg = Fn7609(m, d, f)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		g = C
		h = f
		i = d
		j = bD
		k = s
		l = c
		n = 7
		goto a
	}
	bE = hg
	goto az
aA:
	aM = bE & -3
	if aM != 0 {
		y = C
		ad = f
		t = d
		ae = aM
		goto b
	}
	da = *(*int32)(unsafe.Add(a, _consts[64]))
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	dc = base.B2i32(db&8223 == 8194)
	if db&8223 == 8194 {
		a3 = da
		b7 = f
		b8 = dc
		b9 = aM
		ca = s
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	aN = da
	bF = dc
	bG = aM
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5036(m, aN, 25387922, o)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		g = aN
		h = f
		i = bF
		j = bG
		k = s
		l = c
		n = 8
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ho = *(*int32)(unsafe.Add(a, uint32(s)))
	aO = ho
	J = hn & 7
	goto aG
aH:
	hq = m.G1
	if hq == 2 {
		goto cq
	}
	af = t
	bH = c
	bI = aO
	bJ = J
cr:
	hz = m.G1
	hA = m.G1
	if hA == 2 {
		goto cs
	}
	dd = 0
ct:
	if base.B2i32(hz == 0)|base.B2i32(dd == 0) != 0 {
		goto cu
	}
	de = af
cv:
	hJ = m.G1
	if hJ == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hT = m.G1
	if hT == 1 {
		g = y
		h = aO
		i = t
		j = J
		k = s
		l = c
		n = 9
		goto a
	}
	dg = df
	goto aI
cq:
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht - 16
	hu = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = *(*int32)(unsafe.Add(a, uint32(aP)))
	hw = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	af = hv
	bH = hw
	bI = hx
	bJ = hy
	goto cr
cx:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = af
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bJ
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 16
	df = 0
	goto t
cs:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 4
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	dd = hG
	goto ct
cu:
	m.StepsLeft = b - 1
	hH = Fn10946(m, af, bH, bI, bJ, af)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto cx
	}
	de = hH
	goto cv
cw:
	df = de
	goto t
aJ:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	ag = base.B2i32(hV&8 == 0)
	goto aK
aL:
	dh = hW
	goto aM
aN:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 10) != 0 {
		goto cy
	}
	aS = ag
cz:
	is = m.G1
	if is == 0 {
		goto cA
	}
	aT = y
cB:
	iu = m.G1
	if base.B2i32(iu == 0)|base.B2i32(e == 11) != 0 {
		goto cC
	}
	dq = aT
cD:
	dr = dq
	bN = aS
	goto aO
cy:
	hY = m.G1
	if hY == 2 {
		goto cE
	}
	aR = t
cF:
	h5 = m.G1
	h6 = m.G1
	if h6 == 2 {
		goto cG
	}
	di = 0
cH:
	if base.B2i32(h5 == 0)|base.B2i32(di == 0) != 0 {
		goto cI
	}
	dk = aR
cJ:
	ig = m.G1
	if ig == 0 {
		goto cK
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ir = m.G1
	if ir == 1 {
		g = y
		h = ag
		i = t
		j = J
		k = s
		l = c
		n = 10
		goto a
	}
	aS = dm
	goto cz
cE:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 4
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	aR = h4
	goto cF
cL:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = 0
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	dl = 4
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + dl
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = aR
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + dl
	dm = 0
	goto u
cG:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	di = ic
	goto cH
cI:
	dj = 1
	m.StepsLeft = b - 1
	id = Fn4402(m, aR, dj, 10)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == dj {
		goto cL
	}
	dk = id
	goto cJ
cK:
	dm = dk
	goto u
cA:
	it = *(*int32)(unsafe.Add(a, uint32(y+16)))
	aT = it
	goto cB
cC:
	iv = m.G1
	if iv == 2 {
		goto cM
	}
	ah = aS
	bK = c
	bL = aT
	bM = 1
cN:
	iE = m.G1
	iF = m.G1
	if iF == 2 {
		goto cO
	}
	dn = 0
cP:
	if base.B2i32(iE == 0)|base.B2i32(dn == 0) != 0 {
		goto cQ
	}
	do = ah
cR:
	iO = m.G1
	if iO == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	iY = m.G1
	if iY == 1 {
		g = aT
		h = aS
		i = t
		j = J
		k = s
		l = c
		n = 11
		goto a
	}
	dq = dp
	goto cD
cM:
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy - 16
	iz = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = *(*int32)(unsafe.Add(a, uint32(aU)))
	iB = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ah = iA
	bK = iB
	bL = iC
	bM = iD
	goto cN
cT:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = 0
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ah
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bL
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bM
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 16
	dp = 0
	goto v
cO:
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI - 4
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	dn = iL
	goto cP
cQ:
	m.StepsLeft = b - 1
	iM = Fn10946(m, ah, bK, bL, bM, ah)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		goto cT
	}
	do = iM
	goto cR
cS:
	dp = do
	goto v
aP:
	ds = o + 28
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ds
	i0 = *(*int32)(unsafe.Add(a, uint32(ds)))
	b2 = i0
	b3 = bN
	b4 = t
	b5 = J
	b6 = s
	goto k
aR:
	if ai != 0 {
		goto cU
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	dt = i2
cV:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+1)))
	bO = i3 & 8
	if bO != 0 {
		dK = bO
		dL = ai
		dM = u
		dN = aX
		dO = v
		goto ba
	}
	bP = bO
	goto aS
cU:
	dt = aW
	goto cV
aT:
	bQ = 0
	i5 = m.G1
	if i5 == 2 {
		goto cW
	}
	P = v
	bS = bQ
	bT = bQ
cX:
	jd = m.G1
	if jd == 2 {
		goto cY
	}
	aY = bQ
cZ:
	jk = m.G1
	du = 0
	if base.B2i32(jk == du)|base.B2i32(aY == du) != 0 {
		goto c0
	}
	aj = bS
c1:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(aY == 1) != 0 {
		goto c2
	}
	aZ = P
c3:
	jq = m.G1
	jr = m.G1
	if jr != 0 {
		goto c4
	}
	dw = base.B2i32(aZ == 2)
c5:
	if dw != 0 {
		goto c6
	}
	dx = 1
c7:
	if dx != 0 {
		goto c8
	}
c9:
	ju = m.G1
	if ju == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	jE = m.G1
	if jE == 1 {
		g = bP
		h = ai
		i = u
		j = aX
		k = v
		l = c
		n = 12
		goto a
	}
	w = dy
	goto aU
cW:
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 12
	i9 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(bR)))
	jb = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	P = ja
	bS = jc
	bT = jb
	goto cX
i:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = bW
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bU
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = bT
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 12
	dy = 0
	goto w
cY:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	aY = jj
	goto cZ
c0:
	m.StepsLeft = b - 1
	jl = Fn11106(m, P)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		bU = P
		bV = bS
		bW = 0
		goto i
	}
	aj = jl
	goto c1
c2:
	m.StepsLeft = b - 1
	jo = Fn8034(m, P)
	a = m.M
	b = m.StepsLeft
	dv = 1
	jp = m.G1
	if jp == dv {
		bU = P
		bV = aj
		bW = dv
		goto i
	}
	aZ = jo
	goto c3
c4:
	dw = bT
	goto c5
c6:
	dx = jq
	goto c7
c8:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(aY == 2) != 0 {
		goto db
	}
dc:
	goto c9
db:
	m.StepsLeft = b - 1
	Fn8035(m, aj, aZ)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		bU = aZ
		bV = aj
		bW = 2
		goto i
	}
	goto dc
da:
	dy = aj
	goto w
aV:
	dz = w
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = *(*int32)(unsafe.Add(a, uint32(dz+20)))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if bZ != 3 {
		goto de
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	dz = jG
	goto dd
j:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	a0 = jM & 7
	Q = bZ
	goto aW
df:
	jH = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	if jH == 0 {
		goto j
	}
	dA = w + 20
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if jI&1 == 0 {
		goto dg
	}
	b0 = dA
dh:
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	jL = jK | 768
	*(*uint16)(unsafe.Add(a, uint32(b0))) = uint16(jL)
	goto j
de:
	switch bZ - 1 {
	case 0, 1:
		goto j
	default:
	}
	goto df
dg:
	jJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	b0 = jJ
	goto dh
aX:
	m.StepsLeft = b - 1
	Fn10915(m, u, c, 4, w, a0)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		g = a0
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 13
		goto a
	}
	goto aY
aZ:
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dC = base.B2i32(dB&8 == 0)
	if dB&8 == 0 {
		b2 = dC
		b3 = Q
		b4 = u
		b5 = w
		b6 = v
		goto k
	}
	b1 = dC
	goto a0
a1:
	jR = m.G1
	if jR == 2 {
		goto di
	}
	a1 = u
dj:
	jY = m.G1
	jZ = m.G1
	if jZ == 2 {
		goto dk
	}
	dD = 0
dl:
	if base.B2i32(jY == 0)|base.B2i32(dD == 0) != 0 {
		goto dm
	}
	dF = a1
dn:
	j8 = m.G1
	if j8 == 0 {
		goto do
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	kj = m.G1
	if kj == 1 {
		g = b1
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 14
		goto a
	}
	a2 = dH
	goto a2
di:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	a1 = jX
	goto dj
dp:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	dG = 4
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + dG
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = a1
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + dG
	dH = 0
	goto x
dk:
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 - 4
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	dD = j5
	goto dl
dm:
	dE = 1
	m.StepsLeft = b - 1
	j6 = Fn4402(m, a1, dE, 10)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == dE {
		goto dp
	}
	dF = j6
	goto dn
do:
	dH = dF
	goto x
a3:
	dI = 1
	m.StepsLeft = b - 1
	Fn10915(m, a2, c, 4, v, dI)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == dI {
		g = a2
		h = Q
		i = u
		j = w
		k = v
		l = c
		n = 15
		goto a
	}
	goto a4
a5:
	if c&1 != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	kn = Fn9954(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = kn
dr:
	m.G0 = o + 32
	m.StepsLeft = b
	return dJ
dq:
	dJ = c<<8 | 14
	goto dr
a7:
	m.StepsLeft = b - 1
	Fn5036(m, a3, 25192244, 0)
	a = m.M
	b = m.StepsLeft
	kp = m.G1
	if kp == 1 {
		g = a3
		h = b7
		i = b8
		j = b9
		k = ca
		l = c
		n = 16
		goto a
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ks = *(*int32)(unsafe.Add(a, _consts[19]))
	cb = ks
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5036(m, cb, 25190129, 0)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		g = cb
		h = dL
		i = dM
		j = dN
		k = dO
		l = c
		n = 17
		goto a
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8841(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, eh, ei, ej, ek, el, f, em, en, eo, ep, eq, er, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, d, cc, p, cd, U, q, r, bg, s, t int32
	var ce, u, an, k, l, eB, eC, eD, eE, eF, eG, eH, n, eI, eJ, ao int32
	var eK, ap, v, o, eL, eM, eN, aq, c, eO, cf, cg, eP, eQ, eR, eS int32
	var eT, ch, eU, eV, ar, ci, eW, bh, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var cj, e5, e6, bi, e7, ck, e8, e9, bj, fa, fb, fc, fd, fe, ff, cl int32
	var fg, fh, fi, cm, fj, i, fk, fl, as, fm, cn, fn, fo, co, fp, X int32
	var fq, fr, bk, fs, cp, cq, cr, cs, Y, Z, ct, ft, fu, fv, fw, fx int32
	var cu, fy, cv, cw, bl, cx, fz, cy, at, aa, fA, cz, cA, au, av, fB int32
	var ab, fC, fD, fE, fF, fG, N, fH, fI, fJ, fK, fL, fM, fN, bm, ac int32
	var bn, cB, cC, aw, ax, fO, fP, fQ, fR, fS, fT, fU, ay, fV, fW, cD int32
	var az, aA, fX, fY, aB, fZ, cE, cF, f0, f1, ad, f2, cG, aC, f3, cH int32
	var f4, cI, f5, O, f6, cJ, f7, cK, bo, bp, f8, f9, ga, bq, gb, br int32
	var bs, bt, bu, bv, gc, gd, ge, gf, gg, gh, P, gi, gj, gk, cL, gl int32
	var cM, cN, bw, h, gm, cO, cP, bx, gn, cQ, cR, cS, cT, cU, ae, Q int32
	var cV, aD, gp, gq, gr, aE, gs, gt, cW, cX, cY, aF, by, bz, cZ, bA int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, bB, aG, j, aH, aI, aJ int32
	var bC, aK, aL, V, gu, gv, gw, gx, gy, gz, aM, gA, gB, gC, gD, bD int32
	var bE, bF, bG, gE, gF, gG, gH, gI, gJ, gK, gL, da, gM, gN, gO, gP int32
	var gQ, gR, gS, aN, gT, gU, gV, gW, gX, db, dc, gY, gZ, dd, aO, R int32
	var g0, de, df, dg, dh, W, aP, di, aQ, aR, dj, dk, g1, dl, bH, S int32
	var af, g2, g3, g4, g5, g6, g7, bI, g8, g9, ha, aS, bJ, bK, hb, hc int32
	var hd, he, hf, hg, hh, hi, dm, dn, hj, hk, do, hl, hm, hn, ho, hp int32
	var hq, hr, bL, hs, ht, hu, dp, hv, aT, hw, bM, dq, bN, dr, ds, dt int32
	var du, bO, aU, bP, aV, aW, aX, ag, hx, hy, hz, ah, hA, aY, hB, dv int32
	var dw, dx, ai, aj, ak, al, K, dy, am, L, hC, hD, bQ, hE, dz, hF int32
	var dA, dB, dC, aZ, hG, hH, hI, bR, hJ, hK, hL, hM, hN, dD, hO, a0 int32
	var hP, hQ, hR, bS, hS, hT, dE, a1, hU, dF, dG, dH, bT, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, dS, hV, a2, hW, bU, dT, hX, dU, hY int32
	var dV, bV, a3, a4, T, a5, a6, a7, a8, a9, ba, bb, bc, hZ, dW, bd int32
	var dX, dY, be, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, h0 int32
	var b8, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, h1, eb, h2 int32
	var h3, h4, h5, h6, ec, h7, h8, b9, ed, h9, ia, ib, ic, id, ie, ig int32
	var ee, ih, ii, bf, ij, ca, cb, ik, ef, il, im, in, io, ip, iq, ir int32
	var is, eg, it, iu, iv, iw, ix, w, x, y, z, A, B, C, D, E int32
	var F, G, H, I, J, iy, iz, iA, iB, iC, iD, g, iE, iF, iG int32
	e = 0
	eh = m.G1
	if eh == 2 {
		goto m
	}
	d = l0
	cc = e
	p = e
	cd = e
	U = e
	q = e
	r = e
	bg = e
	s = e
	t = e
	ce = e
	u = e
	an = e
	k = e
	l = e
n:
	eB = m.G1
	if eB == 2 {
		goto o
	}
	n = e
p:
	eI = m.G1
	if eI == 0 {
		goto q
	}
	ap = cc
	v = cd
	o = ce
r:
	eL = m.G1
	if eL == 0 {
		goto s
	}
	aq = ap
	c = bg
t:
	eO = m.G1
	cf = 0
	if base.B2i32(eO == cf)|base.B2i32(n == cf) != 0 {
		goto u
	}
	i = an
v:
	fk = m.G1
	if fk == 0 {
		goto w
	}
	as = aq
x:
	fm = m.G1
	if as != 0 {
		goto y
	}
	cn = 1
z:
	if cn != 0 {
		goto A
	}
	cx = U
B:
	fz = m.G1
	if fz == 0 {
		goto C
	}
	at = as
	aa = cx
D:
	fA = m.G1
	if fA == 0 {
		goto E
	}
	au = at
	av = aa
F:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	cM = u
H:
	cN = au
	bw = av
	h = cM
I:
	gm = m.G1
	if gm == 0 {
		goto J
	}
	bB = cN
	aG = p
	j = v
	aH = bw
	aI = q
	aJ = r
	bC = s
	aK = t
	aL = k
	V = l
K:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	gX = m.G1
	if gX == 0 {
		goto N
	}
	aO = bB
	R = bC
O:
	g0 = m.G1
	if g0 == 0 {
		goto P
	}
	de = aO
	df = aG
	dg = aI
	dh = aJ
Q:
	W = de
	aP = df
	di = aH
	aQ = dg
	aR = dh
	dj = aK
	dk = aL
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = m.G1
	if g1 == 0 {
		goto S
	}
	bH = di
	S = dj
	af = dk
T:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(n == 4) != 0 {
		goto U
	}
	aT = bH
V:
	hw = m.G1
	if hw == 0 {
		goto W
	}
	dr = W
	ds = aP
	dt = aQ
	du = aR
X:
	bO = dr
	aU = ds
	bP = aT
	aV = dt
	aW = du
	aX = S
	ag = af
Y:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(n == 5) != 0 {
		goto Z
	}
	ah = bP
aa:
	hA = m.G1
	if hA != 0 {
		goto ab
	}
	aY = base.B2i32(c <= 0)
ac:
	hB = m.G1
	if hB == 0 {
		goto ad
	}
	dv = aY
	dw = aV
	dx = aW
	ai = R
	aj = aX
	ak = i
	al = V
ae:
	K = dv
	dy = aU
	am = dw
	L = dx
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = m.G1
	if hC == 0 {
		goto ag
	}
	bQ = dy
ah:
	hE = m.G1
	if hE == 0 {
		goto ai
	}
	aZ = bQ
aj:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(n == 6) != 0 {
		goto ak
	}
	bR = aZ
al:
	hJ = m.G1
	if hJ == 0 {
		goto am
	}
	a0 = bR
an:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(n == 7) != 0 {
		goto ao
	}
	bS = a0
ap:
	hS = m.G1
	if hS != 0 {
		goto aq
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bS+4)))
	dE = hT
ar:
	a1 = dE
as:
	hU = m.G1
	if hU == 0 {
		goto at
	}
	dI = K
	dJ = am
	dK = L
au:
	dL = dI
	dM = a1
	dN = dJ
	dO = dK
	dP = ai
	dQ = aj
	dR = ak
	dS = al
av:
	hV = m.G1
	if hV == 0 {
		goto aw
	}
	dV = dL
ax:
	bV = dV
	a3 = dM
	a4 = j
	T = ah
	a5 = dN
	a6 = dO
	a7 = dP
	a8 = dQ
	a9 = h
	ba = dR
	bb = ag
	bc = dS
c:
	hZ = m.G1
	if hZ == 0 {
		goto ay
	}
	dY = bV
az:
	be = dY
	bW = a3
	bX = a4
	bY = T
	bZ = a5
	b0 = a6
	b1 = c
	b2 = a7
	b3 = a8
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
d:
	h0 = m.G1
	if h0 == 0 {
		goto aA
	}
	b8 = be
	dZ = bW
	d0 = bX
	d1 = bY
	d2 = bZ
	d3 = b0
	d4 = b1
	d5 = b2
	d6 = b3
	d7 = b4
	d8 = b5
	d9 = b6
	ea = b7
aB:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(n == 8) != 0 {
		goto aC
	}
aD:
	ix = m.G1
	if ix == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 60
	el = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(f)))
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	er = *(*int32)(unsafe.Add(a, uint32(f)+28))
	es = *(*int32)(unsafe.Add(a, uint32(f)+32))
	et = *(*int32)(unsafe.Add(a, uint32(f)+36))
	eu = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ev = *(*int32)(unsafe.Add(a, uint32(f)+44))
	ew = *(*int32)(unsafe.Add(a, uint32(f)+48))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ey = *(*int32)(unsafe.Add(a, uint32(f)+56))
	ez = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = em
	cc = eA
	p = en
	cd = eo
	U = ez
	q = ep
	r = eq
	bg = er
	s = es
	t = et
	ce = eu
	u = ev
	an = ew
	k = ex
	l = ey
	goto n
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = J
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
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
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 60
	m.StepsLeft = b
	return 0
o:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	n = eH
	goto p
q:
	eJ = m.G0
	ao = eJ - 16
	m.G0 = ao
	eK = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 2
	ap = eK
	v = ao
	o = ao
	goto r
s:
	if ap != 0 {
		be = ap
		bW = p
		bX = v
		bY = U
		bZ = q
		b0 = r
		b1 = bg
		b2 = s
		b3 = t
		b4 = u
		b5 = an
		b6 = k
		b7 = l
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d+28)))
	eN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aq = eN
	c = eM
	goto t
u:
	cg = 0
	eP = m.G1
	if eP == 2 {
		goto aF
	}
	ar = aq
	ci = cg
aG:
	eW = m.G1
	if eW != 0 {
		goto aH
	}
	bh = 0
aI:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto aJ
	}
	cj = cg
aK:
	if base.B2i32(eX == 0)|base.B2i32(cj == 0) != 0 {
		goto aL
	}
	bi = ar
aM:
	e7 = m.G1
	if e7 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fj = m.G1
	if fj == 1 {
		w = aq
		x = p
		y = v
		z = U
		A = q
		B = r
		C = c
		D = s
		E = t
		F = u
		G = an
		H = k
		I = l
		J = 0
		goto a
	}
	i = cm
	goto v
aO:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ar
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = bh
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	cm = 0
	goto e
aF:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(ch)))
	eV = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ar = eU
	ci = eV
	goto aG
aH:
	bh = ci
	goto aI
aJ:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	cj = e4
	goto aK
aL:
	m.StepsLeft = b - 1
	e5 = Fn4561(m, ar)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto aO
	}
	bi = e5
	goto aM
aN:
	if bi < 0 {
		bj = bh
		goto f
	}
	ck = bi & 16777215
	e8 = *(*int32)(unsafe.Add(a, _consts[4]))
	if e8 <= ck {
		bj = 0
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ck<<4)+uint32(_consts[5])))
	bj = e9
f:
	cm = bj
	goto e
w:
	fl = *(*int32)(unsafe.Add(a, uint32(i+8)))
	as = base.B2i32(fl != 1)
	goto x
y:
	cn = fm
	goto z
A:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(n == 1) != 0 {
		goto aP
	}
	X = U
aQ:
	fq = m.G1
	if fq == 0 {
		goto aR
	}
	cx = X
	goto B
aP:
	m.StepsLeft = b - 1
	fo = Fn5699(m, c, 8)
	a = m.M
	b = m.StepsLeft
	co = 1
	fp = m.G1
	if fp == co {
		w = as
		x = p
		y = v
		z = U
		A = q
		B = r
		C = c
		D = s
		E = t
		F = u
		G = i
		H = k
		I = l
		J = co
		goto a
	}
	X = fo
	goto aQ
aR:
	fr = base.B2i32(c <= 0)
	if c <= 0 {
		bV = fr
		a3 = p
		a4 = v
		T = X
		a5 = q
		a6 = r
		a7 = s
		a8 = t
		a9 = u
		ba = i
		bb = k
		bc = l
		goto c
	}
	bk = d + 36
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	cp = fs & 8192
	cq = d + 28
	cr = d + 44
	cs = d + 48
	Y = 0
	Z = X
	ct = c
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cp != 0 {
		goto aT
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y+bk)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(cq)))
	cu = fx<<2 + bk
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(cu+Y)))
	*(*int32)(unsafe.Add(a, uint32(Z+4))) = fy
	cv = Y + 4
	cw = Z + 8
	bl = ct - 1
	if bl != 0 {
		Y = cv
		Z = cw
		ct = bl
		goto aS
	}
	bV = cv
	a3 = cp
	a4 = cw
	T = X
	a5 = bk
	a6 = bl
	a7 = cr
	a8 = cq
	a9 = u
	ba = cs
	bb = k
	bc = l
	goto c
aT:
	ft = *(*int32)(unsafe.Add(a, uint32(cr)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft+Y)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = fv
	goto aU
C:
	cy = c << 1
	at = cy
	aa = base.B2i32(127 < uint32(cy))
	goto D
E:
	if aa == 0 {
		goto aV
	}
	if 536870912 <= uint32(at) {
		b8 = at
		dZ = p
		d0 = v
		d1 = aa
		d2 = q
		d3 = r
		d4 = c
		d5 = s
		d6 = t
		d7 = u
		d8 = i
		d9 = k
		ea = l
		goto aB
	}
	au = c << 4
	av = o + 12
	goto F
aV:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	cz = c << 4
	cA = v - cz
	m.G0 = cA
	cN = cz
	bw = aa
	h = cA
	goto I
G:
	ab = 0
	fC = m.G1
	if fC == 2 {
		goto aW
	}
	bm = av
	ac = au
	bn = 1
	cB = ab
	cC = ab
	aw = ab
	ax = ab
aX:
	fO = m.G1
	if fO == 2 {
		goto aY
	}
	ay = ab
aZ:
	fV = m.G1
	if fV == 0 {
		goto a0
	}
	az = cB
	aA = cC
a1:
	fX = m.G1
	if fX == 0 {
		goto a2
	}
	aB = bm
a3:
	fZ = m.G1
	cE = 0
	if base.B2i32(fZ == cE)|base.B2i32(ay == cE) != 0 {
		goto a4
	}
a5:
	f1 = m.G1
	if f1 == 0 {
		goto a6
	}
	ad = aB
a7:
	f2 = m.G1
	if f2 == 0 {
		goto a8
	}
	aC = az
a9:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(ay == 1) != 0 {
		goto ba
	}
	O = aC
bb:
	f6 = m.G1
	if f6 == 0 {
		goto bc
	}
	bo = aw
	bp = ax
bd:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(ay == 2) != 0 {
		goto be
	}
	bq = ad
bf:
	gb = m.G1
	if gb == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	gl = m.G1
	if gl == 1 {
		w = au
		x = p
		y = v
		z = av
		A = q
		B = r
		C = c
		D = s
		E = t
		F = u
		G = i
		H = k
		I = l
		J = 2
		goto a
	}
	cM = cL
	goto H
aW:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 28
	fG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(N)))
	fI = *(*int32)(unsafe.Add(a, uint32(N)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(N)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(N)+20))
	fM = *(*int32)(unsafe.Add(a, uint32(N)+24))
	fN = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bm = fH
	ac = fN
	bn = fI
	cB = fJ
	cC = fK
	aw = fL
	ax = fM
	goto aX
b:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bv
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = bu
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 28
	cL = 0
	goto g
aY:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ay = fU
	goto aZ
a0:
	fW = m.G0
	cD = fW - 16
	m.G0 = cD
	az = base.B2i32(0 <= ac)
	aA = cD
	goto a1
a2:
	if az != 0 {
		ad = bm
		goto a7
	}
	fY = *(*int32)(unsafe.Add(a, _consts[19]))
	aB = fY
	goto a3
a4:
	cF = 0
	m.StepsLeft = b - 1
	Fn5036(m, aB, 25356664, cF)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		br = aB
		bs = az
		bt = aw
		bu = ax
		bv = cF
		goto b
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	m.StepsLeft = b - 1
	cG = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = cG
	aC = cG
	goto a9
ba:
	cH = 0
	m.StepsLeft = b - 1
	f4 = Fn5598(m, aC, cH, 32794, 1610612736, cH, 16)
	a = m.M
	b = m.StepsLeft
	cI = 1
	f5 = m.G1
	if f5 == cI {
		br = ad
		bs = aC
		bt = aw
		bu = ax
		bv = cI
		goto b
	}
	O = f4
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5608(m, O)
	a = m.M
	b = m.StepsLeft
	cJ = O + 12
	f7 = 0
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(f7)
	cK = O + 4
	*(*int64)(unsafe.Add(a, uint32(cK))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = O
	bo = cJ
	bp = cK
	goto bd
be:
	m.StepsLeft = b - 1
	f9 = Fn5775(m, ac)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		br = ad
		bs = O
		bt = bo
		bu = bp
		bv = 2
		goto b
	}
	bq = f9
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(O+8))) = ac
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(bn)
	m.G0 = aA + 16
	cL = bq
	goto g
J:
	cO = 0
	cP = base.B2i32(cO < c)
	if cP == cO {
		goto bh
	}
	bx = d + 36
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	cQ = gn & 8192
	cR = d + 28
	cS = d + 44
	cT = d + 48
	cU = 0
	ae = cU
	Q = cU
	cV = c
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ == 0 {
		goto bj
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cS)))
	aE = *(*int32)(unsafe.Add(a, uint32(gr+ae)))
	gs = base.B2i32(aE < 0)
	if aE < 0 {
		aF = Q
		by = aE
		bz = gs
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Q<<3+h))) = aE
	gt = *(*int32)(unsafe.Add(a, uint32(cT)))
	cW = gt
bk:
	cX = Q<<3 + h + 8
	cY = *(*int32)(unsafe.Add(a, uint32(ae+cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY
	aF = Q + 2
	by = cY
	bz = cX
h:
	cZ = ae + 4
	bA = cV - 1
	if bA != 0 {
		ae = cZ
		Q = aF
		cV = bA
		goto bi
	}
	c0 = cZ
	c1 = cQ
	c2 = aF
	c3 = cR
	c4 = by
	c5 = bA
	c6 = cS
	c7 = bx
	c8 = bz
	c9 = cT
bl:
	bB = c0
	aG = c1
	j = c2
	aH = c3
	aI = c4
	aJ = c5
	bC = c6
	aK = c7
	aL = c8
	V = c9
	goto K
bh:
	c0 = cP
	c1 = p
	c2 = 0
	c3 = bw
	c4 = q
	c5 = r
	c6 = s
	c7 = t
	c8 = k
	c9 = l
	goto bl
bj:
	aD = *(*int32)(unsafe.Add(a, uint32(ae+bx)))
	gp = base.B2i32(aD < 0)
	if aD < 0 {
		aF = Q
		by = aD
		bz = gp
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(Q<<3+h))) = aD
	gq = *(*int32)(unsafe.Add(a, uint32(cR)))
	cW = bx + gq<<2
	goto bk
L:
	gv = m.G1
	if gv == 2 {
		goto bm
	}
	bD = h
	bE = j
	bF = 8
	bG = 4266
bn:
	gE = m.G1
	gF = m.G1
	if gF == 2 {
		goto bo
	}
	da = 0
bp:
	if base.B2i32(gE == 0)|base.B2i32(da == 0) != 0 {
		goto bq
	}
i:
	gW = m.G1
	if gW == 1 {
		w = bB
		x = aG
		y = j
		z = aH
		A = aI
		B = aJ
		C = c
		D = bC
		E = aK
		F = h
		G = i
		H = aL
		I = V
		J = 3
		goto a
	}
	goto M
bm:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 16
	gz = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gz)))
	gA = *(*int32)(unsafe.Add(a, uint32(aM)))
	gB = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	bD = gA
	bE = gB
	bF = gC
	bG = gD
	goto bn
br:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bG
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	goto i
bo:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 4
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	da = gL
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn12649(m, bD, bE, bF, 5338, bG)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto br
	}
	goto i
N:
	db = *(*int32)(unsafe.Add(a, uint32(d+12)))
	dc = db + 16
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(db)+1)))
	if gY&32 != 0 {
		goto bs
	}
	dd = dc
bt:
	aO = base.B2i32(j <= 0)
	R = dd
	goto O
bs:
	gZ = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = gZ
	goto bt
P:
	if aO != 0 {
		bO = aO
		aU = aG
		bP = aH
		aV = aI
		aW = aJ
		aX = aK
		ag = aL
		goto Y
	}
	de = h
	df = R
	dg = j
	dh = 0
	goto Q
S:
	dl = *(*int32)(unsafe.Add(a, uint32(W)))
	bH = dl
	S = R + dl
	af = W + 4
	goto T
U:
	g3 = m.G1
	if g3 == 2 {
		goto bu
	}
	aS = aP
	bJ = S
	bK = i
bv:
	hb = m.G1
	hc = m.G1
	if hc == 2 {
		goto bw
	}
	dm = 0
bx:
	if base.B2i32(hb == 0)|base.B2i32(dm == 0) != 0 {
		goto by
	}
	do = aS
bz:
	hl = m.G1
	if hl == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hv = m.G1
	if hv == 1 {
		w = W
		x = aP
		y = j
		z = bH
		A = aQ
		B = aR
		C = c
		D = R
		E = S
		F = h
		G = i
		H = af
		I = V
		J = 4
		goto a
	}
	aT = dp
	goto V
bu:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 12
	g7 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(g7)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bI)))
	g9 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	aS = g8
	bJ = g9
	bK = ha
	goto bv
bB:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = dn
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aS
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bK
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 12
	dp = 0
	goto j
bw:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 4
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	dm = hi
	goto bx
by:
	dn = 0
	m.StepsLeft = b - 1
	hj = Fn9561(m, aS, bJ, bK, dn)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto bB
	}
	do = hj
	goto bz
bA:
	dp = do
	goto j
W:
	bM = aT + aR
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	dq = W + 8
	bN = aQ - 1
	if bN != 0 {
		W = dq
		aP = S
		di = aT
		aQ = bN
		aR = bM
		dj = S
		dk = af
		goto R
	}
	dr = dq
	ds = S
	dt = bN
	du = bM
	goto X
Z:
	m.StepsLeft = b - 1
	hy = Fn5699(m, c, 8)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		w = bO
		x = aU
		y = j
		z = bP
		A = aV
		B = aW
		C = c
		D = R
		E = aX
		F = h
		G = i
		H = ag
		I = V
		J = 5
		goto a
	}
	ah = hy
	goto aa
ab:
	aY = bO
	goto ac
ad:
	if aY != 0 {
		dL = aY
		dM = aU
		dN = aV
		dO = aW
		dP = R
		dQ = aX
		dR = i
		dS = V
		goto av
	}
	dv = ah
	dw = c
	dx = 0
	ai = d + 36
	aj = d + 44
	ak = d + 28
	al = d + 48
	goto ae
ag:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bQ = hD & 32
	goto ah
ai:
	if bQ == 0 {
		goto bC
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aj)))
	dA = *(*int32)(unsafe.Add(a, uint32(L+hF)))
	if 0 <= dA {
		dC = dA
		goto k
	}
bD:
	dB = -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dB
	a1 = dB
	goto as
k:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = dC
	aZ = o + 4
	goto aj
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(d+L+36)))
	if dz < 0 {
		goto bD
	}
	dC = dz
	goto k
ak:
	m.StepsLeft = b - 1
	hH = Fn12648(m, aZ, h, j, 8, 4266)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		w = K
		x = aZ
		y = j
		z = ah
		A = am
		B = L
		C = c
		D = ai
		E = aj
		F = h
		G = ak
		H = ag
		I = al
		J = 6
		goto a
	}
	bR = hH
	goto al
am:
	hK = *(*int32)(unsafe.Add(a, uint32(bR+4)))
	*(*int32)(unsafe.Add(a, uint32(K))) = hK
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if hL&32 != 0 {
		goto bE
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ak)))
	dD = ai + hN<<2
bF:
	hO = *(*int32)(unsafe.Add(a, uint32(dD+L)))
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = hO
	a0 = o + 4
	goto an
bE:
	hM = *(*int32)(unsafe.Add(a, uint32(al)))
	dD = hM
	goto bF
ao:
	m.StepsLeft = b - 1
	hQ = Fn12648(m, a0, h, j, 8, 4266)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		w = K
		x = a0
		y = j
		z = ah
		A = am
		B = L
		C = c
		D = ai
		E = aj
		F = h
		G = ak
		H = ag
		I = al
		J = 7
		goto a
	}
	bS = hQ
	goto ap
aq:
	dE = bS
	goto ar
at:
	dF = 4
	*(*int32)(unsafe.Add(a, uint32(K+dF))) = a1
	dG = L + dF
	dH = K + 8
	bT = am - 1
	if bT != 0 {
		K = dH
		dy = a1
		am = bT
		L = dG
		goto af
	}
	dI = dH
	dJ = bT
	dK = dG
	goto au
aw:
	a2 = o + 12
	hW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if hW == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(a2)))
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = dT
	if bU == dT {
		goto l
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bU+8)))
	dU = bU + 4
	hY = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int64)(unsafe.Add(a, uint32(dU))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, hY, hX)
	a = m.M
	b = m.StepsLeft
l:
	dV = a2
	goto ax
ay:
	dW = d + 24
	bd = *(*int32)(unsafe.Add(a, uint32(dW)))
	if bd != 0 {
		goto bG
	}
	dX = T
bH:
	*(*int32)(unsafe.Add(a, uint32(dW))) = dX
	if bd != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	dY = T
	goto az
bG:
	dX = bd
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5800(m, T, c<<3)
	a = m.M
	b = m.StepsLeft
	be = bd
	bW = a3
	bX = a4
	bY = T
	bZ = a5
	b0 = a6
	b1 = c
	b2 = a7
	b3 = a8
	b4 = a9
	b5 = ba
	b6 = bb
	b7 = bc
	goto d
aA:
	m.G0 = o + 16
	m.StepsLeft = b
	return be
aC:
	eb = 0
	h2 = m.G1
	if h2 == 2 {
		goto bJ
	}
	b9 = b8
	ed = eb
bK:
	h9 = m.G1
	if h9 == 2 {
		goto bL
	}
	ee = eb
bM:
	ih = m.G1
	if ih == 0 {
		goto bN
	}
	ca = b9
	cb = ed
bO:
	ik = m.G1
	ef = 0
	if base.B2i32(ik == ef)|base.B2i32(ee == ef) != 0 {
		goto bP
	}
bQ:
	im = m.G1
	if im == 0 {
		goto bR
	}
bS:
	iw = m.G1
	if iw == 1 {
		w = b8
		x = dZ
		y = d0
		z = d1
		A = d2
		B = d3
		C = d4
		D = d5
		E = d6
		F = d7
		G = d8
		H = d9
		I = ea
		J = 8
		goto a
	}
	goto aD
bJ:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 8
	h6 = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(ec)))
	h8 = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	b9 = h7
	ed = h8
	goto bK
bT:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = 0
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ca
	*(*int32)(unsafe.Add(a, uint32(eg)+4)) = cb
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 8
	goto bS
bL:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 4
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ee = ig
	goto bM
bN:
	ii = m.G0
	bf = ii - 16
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf))) = b9
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = 8
	ij = *(*int32)(unsafe.Add(a, _consts[19]))
	ca = ij
	cb = bf
	goto bO
bP:
	m.StepsLeft = b - 1
	Fn5036(m, ca, 25349837, cb)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		goto bT
	}
	goto bQ
bR:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a9 = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l2)+23)) = a9
	bx = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bx
	by = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = by
	bz = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bz
	k = -1
b:
	m.G0 = x + 16
	m.StepsLeft = p
	return k
f:
	bf = int32(*(*uint16)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(l2)+24)) = uint16(bf)
	bH = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[72]))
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
	be = *(*int32)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = be
	bF = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[75]))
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
	aa = int32(*(*int8)(unsafe.Add(a, uint32(bc)+uint32(_consts[76]))))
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
	bA = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l2)+14)) = bA
	bB = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bB
	bC = *(*int64)(unsafe.Add(a, _consts[79]))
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
	T = int32(*(*int8)(unsafe.Add(a, uint32(ba)+uint32(_consts[76]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a8)
	bu = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bu
	bv = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bv
	bw = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bw
	k = -1
	goto b
d:
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a7)
	br = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = br
	bs = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bs
	bt = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bt
	k = -1
	goto b
k:
	bo = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l2)+14)) = bo
	bp = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, _consts[86]))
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
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(a6)
	bl = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[89]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bm
	bn = *(*int64)(unsafe.Add(a, _consts[90]))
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
	bg = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(l2)+30)) = bg
	bh = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(l2)+24)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bj
	bk = *(*int64)(unsafe.Add(a, _consts[95]))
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
	bd = *(*int32)(unsafe.Add(a, _consts[96]))
	*(*int32)(unsafe.Add(a, uint32(l2)+15)) = bd
	bD = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bD
	bE = *(*int64)(unsafe.Add(a, _consts[98]))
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
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var v, dc, dd, de, df, dg, k, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, h, f, g, bx, by, bz, r, i, s, l, j, ds, dt, du int32
	var dv, dw, dx, dy, n, dz, dA, bA, bB, dB, o, p, b, dC, dD, bC int32
	var aB, bD, dE, aC, aD, dF, ad, S, ae, T, dG, bE, dH, dI, af, dJ int32
	var bF, dK, ag, ah, dL, bG, bH, U, bI, J, V, bJ, dM, bK, dN, dO int32
	var ai, W, dP, dQ, bL, dR, aj, dS, bM, dT, aE, bN, ak, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, dU, bZ, X, b0, b1, b2, b3, dV int32
	var dW, dX, b4, dY, b5, b6, aF, aG, aH, aI, aJ, dZ, b7, aK, d0, b8 int32
	var b9, d1, d2, aL, al, aM, d3, d4, d5, aN, d6, ca, cb, cc, aO, aP int32
	var aQ, aR, aS, Y, cd, ce, d7, d8, am, an, d9, ea, eb, ao, ec, aT int32
	var ed, aU, aV, cf, cg, ch, ee, Z, ci, cj, ck, aW, aX, aY, aZ, ef int32
	var cl, cm, K, cn, eg, eh, ap, aa, ei, ej, ek, aq, el, em, ar, co int32
	var cp, a0, cq, a1, a2, a3, cr, cs, ct, en, L, cu, cv, a4, a5, a6 int32
	var a7, a8, eo, ep, cw, eq, ab, as, er, cx, cy, es, et, at, a9, N int32
	var eu, ev, ew, ba, ex, cz, ey, bb, cA, cB, ez, eA, cC, cD, cE, bc int32
	var eB, cF, cG, cH, cI, cJ, cK, cL, cM, cN, eC, cO, bd, cP, cQ, cR int32
	var be, cS, cT, cU, cV, cW, cX, eD, O, P, au, cY, cZ, Q, bf, bg int32
	var bh, bi, bj, bk, eE, bl, eF, eG, bm, av, eH, eI, eJ, aw, eK, c0 int32
	var bn, c1, c2, eL, c3, c4, t, I, ac, c5, c6, u, bo, bp, bq, br int32
	var bs, bt, eM, c7, ax, ay, eN, bu, eO, c8, eP, az, R, eQ, eR, eS int32
	var aA, eT, eU, c9, eV, bv, da, eW, eX, bw, eY, eZ, e0, db, d, e int32
	var e1, w, x, y, z, A, B, C, D, E, F, G, H, e2, e3, e4 int32
	var e5, e6, e7, q, e8, e9, fa int32
	v = 0
	dc = m.G1
	if dc == 2 {
		goto c
	}
	h = l0
	f = l1
	g = l2
	bx = v
	by = v
	bz = v
	r = v
	i = v
	s = v
	l = v
	j = v
d:
	ds = m.G1
	if ds == 2 {
		goto e
	}
	n = v
f:
	dz = m.G1
	if dz == 0 {
		goto g
	}
	o = bx
	p = by
	b = bz
h:
	dC = m.G1
	if dC == 0 {
		goto i
	}
	ad = o
	S = p
	ae = r
	T = s
j:
	dG = m.G1
	bE = 0
	if base.B2i32(dG == bE)|base.B2i32(n == bE) != 0 {
		goto k
	}
	af = ad
l:
	dJ = m.G1
	if dJ == 0 {
		goto m
	}
	ag = af
	ah = l
n:
	dL = m.G1
	if dL == 0 {
		goto o
	}
	bG = S
	bH = ae
	U = j
p:
	bI = ag
	J = bG
	V = bH
	bJ = i
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = m.G1
	if dM == 0 {
		goto r
	}
	ai = bI
	W = bJ
s:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	aj = ai
u:
	dS = m.G1
	if dS == 0 {
		goto v
	}
	bQ = aj
	bR = J
	bS = V
	bT = W
w:
	bU = bQ
	bV = bR
	bW = bS
	bX = bT
	bY = U
x:
	dU = m.G1
	if dU != 0 {
		goto y
	}
	bZ = 0
z:
	X = bZ
	b0 = bV
	b1 = bW
	b2 = bX
	b3 = bY
A:
	dV = m.G1
	if dV == 0 {
		goto B
	}
	b5 = X
	b6 = b0
	aF = b1
	aG = b2
	aH = T
	aI = ah
	aJ = b3
C:
	dZ = m.G1
	if dZ == 0 {
		goto D
	}
	aL = h
	al = b5
	aM = b6
E:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aN = al
G:
	d6 = m.G1
	if d6 == 0 {
		d = aN
		e = b
		goto a
	}
	ca = aL
	cb = aN
	cc = aM
	aO = aF
	aP = aG
	aQ = aH
	aR = aI
	aS = aJ
H:
	Y = ca
	cd = cb
	ce = cc
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d7 = m.G1
	if d7 == 0 {
		goto J
	}
	am = cd
	an = ce
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
	ao = am
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	cf = Y
	cg = ao
	ch = an
O:
	ee = m.G1
	if ee == 0 {
		goto P
	}
	Z = cf
	ci = cg
	cj = ch
	ck = aO
	aW = aP
	aX = aQ
	aY = aR
	aZ = aS
Q:
	ef = m.G1
	if ef != 0 {
		goto R
	}
	cl = Z
S:
	cm = ci
	K = cl
	cn = ck
T:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eg = m.G1
	if eg == 0 {
		goto U
	}
	ap = cm
	aa = cn
V:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(n == 4) != 0 {
		goto W
	}
	aq = ap
X:
	el = m.G1
	if el == 0 {
		goto Y
	}
	cr = aq
	cs = K
	ct = aa
Z:
	en = m.G1
	if en == 0 {
		goto aa
	}
	L = Z
	cu = cr
	cv = cs
	a4 = ct
	a5 = aW
	a6 = aX
	a7 = aY
	a8 = aZ
ab:
	eo = m.G1
	if eo == 0 {
		goto ac
	}
	ab = cu
	as = cv
ad:
	er = m.G1
	if er == 0 {
		goto ae
	}
	at = L
	a9 = g
	N = as
af:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(n == 5) != 0 {
		goto ag
	}
	ba = at
ah:
	ex = m.G1
	if ex == 0 {
		goto ai
	}
	bb = ba
	cA = a9
	cB = N
aj:
	ez = m.G1
	if ez != 0 {
		goto ak
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	cC = eA - ab
al:
	cD = cA
	cE = cB
	bc = cC
am:
	eB = m.G1
	if eB == 0 {
		goto an
	}
	cF = bc
	cG = cD
	cH = ab
	cI = cE
	cJ = a4
	cK = a5
	cL = a6
	cM = a7
	cN = a8
ao:
	eC = m.G1
	if eC == 0 {
		goto ap
	}
	cO = cF
	bd = f
	cP = cG
	cQ = cH
	cR = cI
	be = b
	cS = n
	cT = cJ
	cU = cK
	cV = cL
	cW = cM
	cX = cN
aq:
	eD = m.G1
	if eD == 0 {
		goto ar
	}
	O = cO
	P = bd
	au = cP
	cY = cQ
	cZ = cR
	Q = be
	bf = cS
	bg = cT
	bh = cU
	bi = cV
	bj = cW
	bk = cX
as:
	eE = m.G1
	if eE == 0 {
		goto at
	}
	bm = cY
	av = cZ
au:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(bf == 6) != 0 {
		goto av
	}
	aw = bm
aw:
	eK = m.G1
	if eK == 0 {
		goto ax
	}
	t = O
	I = P
	ac = au
	c5 = aw
	c6 = av
	u = Q
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
ay:
	eM = m.G1
	if eM == 0 {
		goto az
	}
	ax = c5
	ay = c6
aA:
	eN = m.G1
	if eN == 0 {
		goto aB
	}
	az = ax
	R = ay
aC:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(bo == 7) != 0 {
		goto aD
	}
	aA = az
aE:
	eT = m.G1
	if eT == 0 {
		goto aF
	}
	bv = aA
	da = R
aG:
	eW = m.G1
	if eW == 0 {
		goto aH
	}
	bw = t
aI:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(bo == 8) != 0 {
		goto aJ
	}
	db = bv
aK:
	d = db
	e = u
a:
	e1 = m.G1
	if e1 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 44
	dg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(k)))
	di = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(k)+20))
	dm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(k)+28))
	do = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = dh
	f = dr
	g = di
	bx = dj
	by = dk
	bz = dl
	r = dm
	i = dn
	s = do
	l = dp
	j = dq
	goto d
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = H
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = G
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 44
	m.StepsLeft = c
	return 0
e:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	n = dy
	goto f
g:
	dA = m.G0
	bA = dA - 16
	m.G0 = bA
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	dB = *(*int32)(unsafe.Add(a, uint32(h)))
	o = bB
	p = dB
	b = bA
	goto h
i:
	switch p {
	case 0:
		L = h
		cu = o
		cv = p
		a4 = r
		a5 = i
		a6 = s
		a7 = l
		a8 = j
		goto ab
	case 1, 3:
		cO = h
		bd = f
		cP = g
		cQ = o
		cR = p
		be = b
		cS = n
		cT = r
		cU = i
		cV = s
		cW = l
		cX = j
		goto aq
	case 2:
		cF = h
		cG = g
		cH = o
		cI = p
		cJ = r
		cK = i
		cL = s
		cM = l
		cN = j
		goto ao
	case 4:
	case 5:
		O = h
		P = f
		au = g
		cY = o
		cZ = p
		Q = b
		bf = n
		bg = r
		bh = i
		bi = s
		bj = l
		bk = j
		goto as
	case 6:
		t = h
		I = f
		ac = g
		c5 = o
		c6 = p
		u = b
		bo = n
		bp = r
		bq = i
		br = s
		bs = l
		bt = j
		goto ay
	default:
		d = o
		e = b
		goto a
	case 8:
		ca = h
		cb = o
		cc = p
		aO = r
		aP = i
		aQ = s
		aR = l
		aS = j
		goto H
	case 9:
		Z = h
		ci = o
		cj = p
		ck = r
		aW = i
		aX = s
		aY = l
		aZ = j
		goto Q
	case 10:
		b5 = o
		b6 = p
		aF = r
		aG = i
		aH = s
		aI = l
		aJ = j
		goto C
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	if dD&128 != 0 {
		d = 0
		e = b
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if bC != 0 {
		goto aM
	}
	aB = h + 12
aN:
	bD = *(*int32)(unsafe.Add(a, uint32(aB)))
	dE = *(*int32)(unsafe.Add(a, uint32(g+60)))
	if dE < bD {
		goto aO
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g+104)))
	if aC != 0 {
		goto aP
	}
	aD = g + 72
aQ:
	dF = *(*int32)(unsafe.Add(a, uint32(aD+bD<<2)))
	ad = dF
	S = aB
	ae = aC
	T = aD
	goto j
aM:
	aB = bC
	goto aN
aO:
	d = -208
	e = b
	goto a
aP:
	aD = aC
	goto aQ
k:
	m.StepsLeft = c - 1
	dH = Fn8884(m, ad, f, g)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		w = h
		x = f
		y = g
		z = ad
		A = S
		B = b
		C = ae
		D = i
		E = T
		F = l
		G = j
		H = 0
		goto b
	}
	af = dH
	goto l
m:
	if af != 0 {
		d = af
		e = b
		goto a
	}
	bF = h + 8
	dK = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = base.B2i32(dK < 2)
	ah = bF
	goto n
o:
	if ag != 0 {
		bU = ag
		bV = S
		bW = ae
		bX = i
		bY = j
		goto x
	}
	bG = S + 4
	bH = 1
	U = g + 60
	goto p
r:
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(dN < bK) {
		dO = *(*int32)(unsafe.Add(a, uint32(T+bK<<2)))
		ai = dO
		W = b + 12
		goto s
	}
	d = -208
	e = b
	goto a
t:
	m.StepsLeft = c - 1
	dQ = Fn8884(m, ai, W, g)
	a = m.M
	c = m.StepsLeft
	bL = 1
	dR = m.G1
	if dR == bL {
		w = h
		x = f
		y = g
		z = ai
		A = J
		B = b
		C = V
		D = W
		E = T
		F = ah
		G = U
		H = bL
		goto b
	}
	aj = dQ
	goto u
v:
	if aj != 0 {
		X = aj
		b0 = J
		b1 = V
		b2 = W
		b3 = U
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = base.B2i32(uint32(dT) <= uint32(bM))
	if aE == 0 {
		goto aR
	}
aS:
	bN = J + 4
	ak = V + 1
	bO = *(*int32)(unsafe.Add(a, uint32(ah)))
	bP = base.B2i32(ak < bO)
	if ak < bO {
		bI = bP
		J = bN
		V = ak
		bJ = aE
		goto q
	}
	bQ = bP
	bR = bN
	bS = ak
	bT = aE
	goto w
aR:
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	goto aS
y:
	bZ = bU
	goto z
B:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	if dW&128 == 0 {
		d = X
		e = b
		goto a
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g+8)))
	b4 = *(*int32)(unsafe.Add(a, uint32(dX+12)))
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(dY) <= uint32(b4) {
		d = X
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	d = X
	e = b
	goto a
D:
	b7 = h + 20
	aK = *(*int32)(unsafe.Add(a, uint32(b7)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+4))))
	b8 = 0
	b9 = base.B2i32(d0&128 == b8)
	if b9 != b8 {
		aL = b9
		al = aK
		aM = b7
		goto E
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+4))))
	if d1&1 != 0 {
		d2 = *(*int32)(unsafe.Add(a, uint32(aK+28)))
		*(*int32)(unsafe.Add(a, uint32(f))) = d2
		d = 0
		e = b
		goto a
	}
	d = 0
	e = b
	goto a
F:
	m.StepsLeft = c - 1
	d4 = Fn8884(m, al, f, g)
	a = m.M
	c = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		w = aL
		x = f
		y = g
		z = al
		A = aM
		B = b
		C = aF
		D = aG
		E = aH
		F = aI
		G = aJ
		H = 2
		goto b
	}
	aN = d4
	goto G
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	am = b + 12
	an = d8
	goto K
L:
	m.StepsLeft = c - 1
	ea = Fn8884(m, an, am, g)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		w = Y
		x = f
		y = g
		z = am
		A = an
		B = b
		C = aO
		D = aP
		E = aQ
		F = aR
		G = aS
		H = 3
		goto b
	}
	ao = ea
	goto M
N:
	if ao != 0 {
		d = ao
		e = b
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = aT + ed
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if aV != 0 {
		Y = aV
		cd = aT
		ce = aU
		goto I
	}
	cf = aV
	cg = aT
	ch = aU
	goto O
P:
	d = 0
	e = b
	goto a
R:
	cl = cj
	goto S
U:
	eh = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ap = eh
	aa = b + 12
	goto V
W:
	m.StepsLeft = c - 1
	ej = Fn8884(m, ap, aa, g)
	a = m.M
	c = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		w = Z
		x = f
		y = g
		z = ap
		A = K
		B = b
		C = aa
		D = aW
		E = aX
		F = aY
		G = aZ
		H = 4
		goto b
	}
	aq = ej
	goto X
Y:
	if aq != 0 {
		d = aq
		e = b
		goto a
	}
	if Z == K {
		goto aT
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = base.B2i32(uint32(co) <= uint32(ar))
	if uint32(co) <= uint32(ar) {
		a1 = ar
		a2 = cp
		goto aU
	}
	a0 = ar
	cq = cp
aV:
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	a1 = a0
	a2 = cq
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if a3 != 0 {
		cm = a1
		K = a3
		cn = a2
		goto T
	}
	cr = a1
	cs = a3
	ct = a2
	goto Z
aT:
	em = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a0 = em
	cq = aa
	goto aV
aa:
	d = 0
	e = b
	goto a
ac:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(L+12))))
	cw = 4
	eq = *(*int32)(unsafe.Add(a, uint32(L+cw)))
	ab = eq
	as = base.B2i32(ep&cw == 0)
	goto ad
ae:
	if as != 0 {
		bb = L
		cA = g
		cB = as
		goto aj
	}
	cx = 8
	cy = g + cx
	es = *(*int32)(unsafe.Add(a, uint32(cy)))
	et = *(*int32)(unsafe.Add(a, uint32(L+cx)))
	at = et
	a9 = cy
	N = es
	goto af
ag:
	m.StepsLeft = c - 1
	ev = Fn8914(m, N, ab, at)
	a = m.M
	c = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		w = at
		x = f
		y = a9
		z = ab
		A = N
		B = b
		C = a4
		D = a5
		E = a6
		F = a7
		G = a8
		H = 5
		goto b
	}
	ba = ev
	goto ah
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(N+12)))
	ey = base.I32_div_s(ba+2, int32(3))
	cD = cz
	cE = N
	bc = cz * ey
	goto am
ak:
	cC = bb
	goto al
an:
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	d = 0
	e = b
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	d = 0
	e = b
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	d = 0
	e = be
	goto a
at:
	bl = 0
	eF = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if eF <= bl {
		d = bl
		e = Q
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bm = bl
	av = eG
	goto au
av:
	m.StepsLeft = c - 1
	eI = Fn8884(m, av, P, au)
	a = m.M
	c = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		w = O
		x = P
		y = au
		z = bm
		A = av
		B = Q
		C = bg
		D = bh
		E = bi
		F = bj
		G = bk
		H = 6
		goto b
	}
	aw = eI
	goto aw
ax:
	if aw != 0 {
		d = aw
		e = Q
		goto a
	}
	c0 = 0
	bn = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if bn != 0 {
		goto aW
	}
	c4 = c0
aX:
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	d = c0
	e = Q
	goto a
aW:
	c1 = -1
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	eL = base.I32_div_u_s(c1, bn)
	if uint32(eL) <= uint32(c2) {
		goto aY
	}
	c3 = c2 * bn
aZ:
	c4 = c3
	goto aX
aY:
	c3 = c1
	goto aZ
az:
	c7 = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if base.I32_popcnt(c7) == 1 {
		ax = 0
		ay = base.I32_ctz(c7)
		goto aA
	}
	d = 0
	e = u
	goto a
aB:
	switch ay {
	case 0:
	case 1, 2, 3:
		bv = ax
		da = ay
		goto aG
	default:
		d = ax
		e = u
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bu&1 != 0 {
		goto a0
	}
	if bu&8 != 0 {
		goto a1
	}
	c8 = t + 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = bu | 8
	eP = *(*int32)(unsafe.Add(a, uint32(t+24)))
	az = eP
	R = c8
	goto aC
a0:
	eO = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	d = 0
	e = u
	goto a
a1:
	d = 0
	e = u
	goto a
aD:
	m.StepsLeft = c - 1
	eR = Fn8884(m, az, I, ac)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		w = t
		x = I
		y = ac
		z = az
		A = R
		B = u
		C = bp
		D = bq
		E = br
		F = bs
		G = bt
		H = 7
		goto b
	}
	aA = eR
	goto aE
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	c9 = eU & -9
	*(*int32)(unsafe.Add(a, uint32(R))) = c9
	if aA != 0 {
		d = aA
		e = u
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(R))) = c9 | 1
	*(*int32)(unsafe.Add(a, uint32(t+28))) = eV
	d = 0
	e = u
	goto a
aH:
	eX = *(*int32)(unsafe.Add(a, uint32(t+24)))
	bw = eX
	goto aI
aJ:
	m.StepsLeft = c - 1
	eZ = Fn8884(m, bw, I, ac)
	a = m.M
	c = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		w = bw
		x = I
		y = ac
		z = bv
		A = da
		B = u
		C = bp
		D = bq
		E = br
		F = bs
		G = bt
		H = 8
		goto b
	}
	db = eZ
	goto aK
aL:
	m.G0 = e + 16
	m.StepsLeft = c
	return d
}
func Fn9060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, by, bz, bA, bB, bC, y, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, V, l, e, f, aC, W, aD, X, aE, Y, Z, aa int32
	var ab, bQ, bR, bS, bT, bU, bV, bW, g, bX, ac, F, ad, aF, P, ae int32
	var A, G, bY, aG, aH, bZ, b0, b1, b2, b3, af, b4, b5, b6, ag, H int32
	var aI, b7, b8, b9, ca, cb, cc, cd, aJ, ce, cf, ah, ai, cg, aK, ch int32
	var ci, aL, cj, ck, cl, cm, cn, co, cp, aj, cq, cr, cs, aM, ct, aN int32
	var cu, aO, aP, cv, aQ, aR, aS, c, I, D, aT, aU, aV, aW, aX, cw int32
	var aY, aZ, a0, a1, a2, Q, J, K, L, d, cx, a3, cy, cz, R, a4 int32
	var a5, a6, cA, ak, cB, a7, E, a8, a9, ba, bb, bc, cC, bd, be, bf int32
	var bg, bh, N, h, i, j, k, cD, cE, cF, al, bi, cG, am, n, S int32
	var cH, bj, cI, cJ, cK, cL, cM, an, cN, cO, cP, ao, O, bk, cQ, cR int32
	var cS, cT, cU, cV, cW, bl, cX, cY, ap, aq, cZ, bm, c0, c1, bn, c2 int32
	var c3, c4, c5, c6, c7, c8, ar, c9, da, db, bo, dc, C, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, x, dq, bp, dr, ds, dt int32
	var du, dv, as, dw, dx, dy, at, T, bq, dz, dA, dB, dC, dD, dE, dF int32
	var br, dG, dH, au, av, dI, bs, dJ, dK, dL, dM, dN, dO, dP, dQ, dR int32
	var aw, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bt, d3, d4, d5 int32
	var d6, d7, d8, d9, bu, ea, eb, ec, ed, ee, ax, ef, eg, eh, ay, U int32
	var bv, ei, ej, ek, el, em, en, eo, bw, ep, eq, az, aA, er, bx, es int32
	var et, eu, ev, ew, ex, ey, ez, eA, aB, eB, eC, eD, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, o, p, q, r, s, t, u, v, w, eO int32
	var eP, eQ, eR, eS, eT, z, eU, eV, eW int32
	_, _ = dJ, es
	B = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	V = l0
	l = l1
	e = l2
	f = l3
	aC = B
	W = B
	aD = B
	X = B
	aE = B
	Y = B
	Z = B
	aa = B
	ab = B
h:
	bQ = m.G1
	if bQ == 2 {
		goto i
	}
	g = B
j:
	bX = m.G1
	if bX == 0 {
		goto k
	}
	P = V
	ae = aC
	A = aD
	G = aE
l:
	bY = m.G1
	aG = 0
	if base.B2i32(bY == aG)|base.B2i32(g == aG) != 0 {
		goto m
	}
	aN = P
n:
	cu = m.G1
	if cu == 0 {
		goto o
	}
	aR = aN
	aS = ae
	c = W
	I = Y
p:
	D = aR
	aT = aS
	aU = X
	aV = Z
	aW = aa
	aX = ab
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto r
	}
	Q = aT
	J = aU
	K = aV
	L = aW
	d = aX
s:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	cz = m.G1
	if cz == 0 {
		goto v
	}
	a5 = D
	a6 = Q
w:
	cA = m.G1
	if cA != 0 {
		goto x
	}
	ak = base.B2i32(l == 0)
y:
	cB = m.G1
	if cB == 0 {
		goto z
	}
	a7 = ak
A:
	E = a7
	a8 = a6
	a9 = J
	ba = I
	bb = K
	bc = L
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = m.G1
	if cC == 0 {
		goto C
	}
	N = a8
	h = a9
	i = ba
	j = bb
	k = bc
D:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
F:
	cF = m.G1
	if cF == 0 {
		goto G
	}
	bi = E
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	n = bi
	S = N
J:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	C = S
L:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 6) != 0 {
		goto Q
	}
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(g == 8) != 0 {
		goto U
	}
V:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(g == 9) != 0 {
		goto W
	}
X:
	dp = m.G1
	if dp == 0 {
		goto Y
	}
	x = C
Z:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 10) != 0 {
		goto aa
	}
ab:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 11) != 0 {
		goto ac
	}
ad:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 12) != 0 {
		goto ae
	}
af:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 13) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 14) != 0 {
		goto ai
	}
aj:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 15) != 0 {
		goto ak
	}
al:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(g == 16) != 0 {
		goto am
	}
an:
	d8 = m.G1
	if d8 == 0 {
		goto ao
	}
ap:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 17) != 0 {
		goto aq
	}
ar:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(g == 18) != 0 {
		goto as
	}
at:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(g == 19) != 0 {
		goto au
	}
av:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 20) != 0 {
		goto aw
	}
ax:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(g == 21) != 0 {
		goto ay
	}
b:
	eN = m.G1
	if eN == 0 {
		goto az
	}
aA:
	m.StepsLeft = b
	return
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 52
	bC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(y)))
	bE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+40))
	bN = *(*int32)(unsafe.Add(a, uint32(y)+44))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+48))
	bP = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = bD
	l = bP
	e = bE
	f = bF
	aC = bG
	W = bH
	aD = bI
	X = bJ
	aE = bK
	Y = bL
	Z = bM
	aa = bN
	ab = bO
	goto h
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = w
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(z)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+48)) = v
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 52
	m.StepsLeft = b
	return
i:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	g = bW
	goto j
k:
	ac = m.G0
	F = ac + -64
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+56)) = V
	if e != 0 {
		goto aB
	}
	ad = 27861429
aC:
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = ad
	if e != 0 {
		goto aD
	}
	aF = 27861429
aE:
	*(*int32)(unsafe.Add(a, uint32(F)+48)) = aF
	P = ac + -16
	ae = ac
	A = F
	G = ad
	goto l
aB:
	ad = 27861424
	goto aC
aD:
	aF = 27861929
	goto aE
m:
	aH = 0
	bZ = m.G1
	if bZ == 2 {
		goto aF
	}
	ag = 25397040
	H = P
	aI = aH
aG:
	b7 = m.G1
	if b7 == 2 {
		goto aH
	}
	aJ = aH
aI:
	ce = m.G1
	if ce == 0 {
		goto aJ
	}
	ai = aI
aK:
	cg = m.G1
	aK = 0
	if base.B2i32(cg == aK)|base.B2i32(aJ == aK) != 0 {
		goto aL
	}
	aL = H
aM:
	cj = m.G1
	if cj == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ct = m.G1
	if ct == 1 {
		o = P
		p = ae
		q = W
		r = X
		s = Y
		t = Z
		u = aa
		v = ab
		w = 0
		goto a
	}
	aN = aM
	goto n
aF:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 12
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = b4
	H = b5
	aI = b6
	goto aG
aO:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	aM = 0
	goto c
aH:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aJ = cd
	goto aI
aJ:
	cf = m.G0
	ah = cf - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = H
	ai = ah
	goto aK
aL:
	m.StepsLeft = b - 1
	ch = Fn12397(m, 28475344, ag, H)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		goto aO
	}
	aL = ch
	goto aM
aN:
	m.G0 = ai + 16
	aM = aL
	goto c
o:
	if l != 0 {
		goto aP
	}
	aO = 168
aQ:
	aP = 16
	cv = base.B2i32(80 < f)
	if 80 < f {
		goto aR
	}
	aQ = aP
aS:
	aR = 0
	aS = cv
	c = aQ
	I = aO
	goto p
aP:
	aO = 160
	goto aQ
aR:
	aQ = int32(uint32(f-79)>>1) + aP
	goto aS
r:
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[100]))))
	a0 = 1
	a1 = aY + aZ
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(D)+uint32(_consts[101]))))
	Q = a1
	J = a1 + a2
	K = aY
	L = aZ - a0
	d = a2 - a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn9040(m, K, L, Q, d, J, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cy = m.G1
	if cy == a3 {
		o = D
		p = Q
		q = c
		r = J
		s = I
		t = K
		u = L
		v = d
		w = a3
		goto a
	}
	goto u
v:
	R = D + 8
	a4 = base.B2i32(I != R)
	if I != R {
		D = R
		aT = a4
		aU = J
		aV = K
		aW = L
		aX = d
		goto q
	}
	a5 = R
	a6 = a4
	goto w
x:
	ak = a5
	goto y
z:
	if ak != 0 {
		goto b
	}
	a7 = -104
	goto A
C:
	bd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[102])))
	be = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[103]))))
	bf = 1
	bg = bd + be
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(E)+uint32(_consts[104]))))
	N = bg
	h = bg + bh
	i = be - bf
	j = bd
	k = bh - bf
	goto D
E:
	m.StepsLeft = b - 1
	Fn9040(m, j, i, N, k, h, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		o = E
		p = N
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 2
		goto a
	}
	goto F
G:
	al = E + 8
	if al != 0 {
		E = al
		a8 = N
		a9 = h
		ba = i
		bb = j
		bc = k
		goto B
	}
	bi = al
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = G
	if e != 0 {
		goto aT
	}
	am = 27861429
aU:
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = am
	n = am
	S = A + 32
	goto J
aT:
	am = 27861928
	goto aU
K:
	bj = 0
	cI = m.G1
	if cI == 2 {
		goto aV
	}
	ao = 25390142
	O = S
	bk = bj
aW:
	cQ = m.G1
	if cQ == 2 {
		goto aX
	}
	bl = bj
aY:
	cX = m.G1
	if cX == 0 {
		goto aZ
	}
	aq = bk
a0:
	cZ = m.G1
	bm = 0
	if base.B2i32(cZ == bm)|base.B2i32(bl == bm) != 0 {
		goto a1
	}
	bn = O
a2:
	c2 = m.G1
	if c2 == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		o = n
		p = S
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 3
		goto a
	}
	C = bo
	goto L
aV:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = cN
	O = cO
	bk = cP
	goto aW
a4:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	bo = 0
	goto d
aX:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	bl = cW
	goto aY
aZ:
	cY = m.G0
	ap = cY - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = O
	aq = ap
	goto a0
a1:
	m.StepsLeft = b - 1
	c0 = Fn12397(m, 28475344, ao, O)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a4
	}
	bn = c0
	goto a2
a3:
	m.G0 = aq + 16
	bo = bn
	goto d
M:
	m.StepsLeft = b - 1
	Fn9040(m, 25344464, 5, 25344470, 0, 25344471, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 4
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn9040(m, 25344739, 7, 25344747, 0, 25344748, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9040(m, 25348510, 9, 25348520, 0, 25348521, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 6
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn9040(m, 25347944, 9, 25347954, 0, 25347955, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 7
		goto a
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn9040(m, 25348026, 15, 25348042, 0, 25348043, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 8
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn9040(m, 25347871, 8, 25347880, 0, 25347881, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		o = n
		p = C
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 9
		goto a
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	x = A + 16
	goto Z
aa:
	bp = 0
	dr = m.G1
	if dr == 2 {
		goto a5
	}
	at = 25390158
	T = x
	bq = bp
a6:
	dz = m.G1
	if dz == 2 {
		goto a7
	}
	br = bp
a8:
	dG = m.G1
	if dG == 0 {
		goto a9
	}
	av = bq
ba:
	dI = m.G1
	bs = 0
	if base.B2i32(dI == bs)|base.B2i32(br == bs) != 0 {
		goto bb
	}
bc:
	dL = m.G1
	if dL == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dV = m.G1
	if dV == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 10
		goto a
	}
	goto ab
a5:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(as)))
	dx = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+8))
	at = dw
	T = dx
	bq = dy
	goto a6
be:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto e
a7:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	br = dF
	goto a8
a9:
	dH = m.G0
	au = dH - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = T
	av = au
	goto ba
bb:
	m.StepsLeft = b - 1
	dJ = Fn12397(m, 28475344, at, T)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto be
	}
	goto bc
bd:
	m.G0 = av + 16
	goto e
ac:
	m.StepsLeft = b - 1
	Fn9040(m, 25348321, 4, 25348326, 0, 25348327, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 11
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn9040(m, 25348148, 15, 25348164, 0, 25348165, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 12
		goto a
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9040(m, 25348273, 12, 25348286, 0, 25348287, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 13
		goto a
	}
	goto ah
ai:
	bt = 14
	m.StepsLeft = b - 1
	Fn9040(m, 25348096, bt, 25348111, 0, 25348112, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = bt
		goto a
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn9040(m, 25348377, 7, 25348385, 0, 25348386, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 15
		goto a
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn9040(m, 25348202, 21, 25348224, 0, 25348225, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 16
		goto a
	}
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	goto ap
aq:
	bu = 0
	ea = m.G1
	if ea == 2 {
		goto bf
	}
	ay = 25390173
	U = A
	bv = bu
bg:
	ei = m.G1
	if ei == 2 {
		goto bh
	}
	bw = bu
bi:
	ep = m.G1
	if ep == 0 {
		goto bj
	}
	aA = bv
bk:
	er = m.G1
	bx = 0
	if base.B2i32(er == bx)|base.B2i32(bw == bx) != 0 {
		goto bl
	}
bm:
	eu = m.G1
	if eu == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eE = m.G1
	if eE == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 17
		goto a
	}
	goto ar
bf:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	eg = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = ef
	U = eg
	bv = eh
	goto bg
bo:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 12
	goto f
bh:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bw = eo
	goto bi
bj:
	eq = m.G0
	az = eq - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = U
	aA = az
	goto bk
bl:
	m.StepsLeft = b - 1
	es = Fn12397(m, 28475344, ay, U)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bo
	}
	goto bm
bn:
	m.G0 = aA + 16
	goto f
as:
	m.StepsLeft = b - 1
	Fn9040(m, 25344309, 10, 25344320, 0, 25344321, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 18
		goto a
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn9040(m, 25344272, 12, 25344285, 0, 25344286, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 19
		goto a
	}
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9040(m, 25344239, 11, 25344251, 0, 25344252, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 20
		goto a
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn9040(m, 25168348, 19, 25168368, 0, 25168369, l, e, c, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		o = n
		p = x
		q = c
		r = h
		s = i
		t = j
		u = k
		v = d
		w = 21
		goto a
	}
	goto b
az:
	m.G0 = A - -64
	goto aA
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	dX = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aW = dX
	goto aG
aH:
	aX = 0
	m.StepsLeft = b - 1
	dZ = Fn9473(m, aX, aX, am, aW)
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
	et = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aZ = et
	goto aQ
aR:
	a0 = 0
	m.StepsLeft = b - 1
	ev = Fn9473(m, a0, a0, an, aZ)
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
	eN = Fn9518(m, g, aq, 4)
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
	eU = Fn9518(m, g, at, 4)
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
	e2 = Fn9518(m, g, au, cq)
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
	ft = *(*int32)(unsafe.Add(a, _consts[19]))
	aC = ft
	goto a8
a9:
	cx = 0
	m.StepsLeft = b - 1
	Fn5036(m, aC, 25356664, cx)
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
	cy = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cy
	aD = cy
	goto be
bf:
	cz = 0
	m.StepsLeft = b - 1
	fz = Fn5598(m, aD, cz, 32794, 1610612736, cz, 16)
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
	Fn5608(m, y)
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
	fE = Fn5775(m, Q)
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
	fV = Fn9059(m, E, A, c, k)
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
	f3 = Fn9059(m, V, U, c, cK)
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
	Fn5800(m, gb, ga)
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
	gd = Fn9476(m, g, 0)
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
	gg = Fn9476(m, i, 0)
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
func Fn9531(m *base.Module, l0 int32) int32 {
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
	fO = *(*int32)(unsafe.Add(a, _consts[53]))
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
	z = *(*int32)(unsafe.Add(a, _consts[11]))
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
	dD = Fn9480(m, aS, b, aS)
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
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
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
	eb = int32(*(*uint8)(unsafe.Add(a, _consts[48])))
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
	d6 = Fn5599(m, ak, ah, ai, bH, aj, aX)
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
	Fn5600(m, p)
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
	Fn10560(m, c)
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
	eC = Fn4561(m, b)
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
	eF = *(*int32)(unsafe.Add(a, _consts[4]))
	if eF <= cc {
		a3 = 0
		goto m
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cc<<4)+uint32(_consts[5])))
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
	fa = *(*int32)(unsafe.Add(a, _consts[19]))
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
	fc = Fn5585(m)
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
	Fn5586(m, a8, 25280965, l)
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
	fh = Fn5775(m, aC)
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
	Fn5587(m)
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
	Fn5606(m, b, c)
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
	fP = Fn11093(m)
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
	Fn8316(m, aI)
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
	gq = Fn4561(m, c)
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
	gt = *(*int32)(unsafe.Add(a, _consts[4]))
	if gt <= cZ {
		bo = 0
		goto s
	}
	gu = *(*int32)(unsafe.Add(a, uint32(cZ<<4)+uint32(_consts[5])))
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
func Fn9685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ei = Fn4561(m, q)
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
	el = *(*int32)(unsafe.Add(a, _consts[4]))
	if el <= cl {
		bk = 0
		goto j
	}
	em = *(*int32)(unsafe.Add(a, uint32(cl<<4)+uint32(_consts[5])))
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
	er = Fn9563(m, q, d)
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
	ew = Fn7407(m, J)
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
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn10875(m, bu, bt, cC, bp)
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
	fC = Fn10800(m, aM, bx, by)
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
	Fn5210(m, bA)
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
	fZ = Fn9564(m, c)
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
	f4 = Fn9587(m, G, P, aQ, d)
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
	gs = Fn8741(m, aU, bG, bH, bI, cQ, cR)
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
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	g2 = Fn9564(m, c)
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
	g9 = Fn4561(m, c)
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
	hc = *(*int32)(unsafe.Add(a, _consts[4]))
	if hc <= da {
		bQ = 0
		goto p
	}
	hd = *(*int32)(unsafe.Add(a, uint32(da<<4)+uint32(_consts[5])))
	bQ = hd
p:
	he = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = bQ
	a0 = he & 3145728
	goto aD
aE:
	m.StepsLeft = b - 1
	hg = Fn9561(m, am, al, aZ, a0)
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
	hA = *(*int32)(unsafe.Add(a, _consts[17]))
	a5 = hA
	a6 = di ^ ao - di
	goto ch
ci:
	bV = 1
	m.StepsLeft = b - 1
	hC = Fn4174(m, a5, bV, bV)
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
	hU = Fn7622(m, V, 5, 25250441, 3377)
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
	hY = Fn9637(m, p, ab, U, 0)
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
	h2 = Fn9564(m, p)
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
	h8 = Fn4561(m, p)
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
	ib = *(*int32)(unsafe.Add(a, _consts[4]))
	if ib <= dB {
		b5 = 0
		goto s
	}
	ic = *(*int32)(unsafe.Add(a, uint32(dB<<4)+uint32(_consts[5])))
	b5 = ic
s:
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	bd = b5
	be = id & 3145728
	goto a6
a7:
	m.StepsLeft = b - 1
	ig = Fn9561(m, aq, ap, bd, be)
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
	iA = *(*int32)(unsafe.Add(a, _consts[17]))
	bf = iA
	bg = dL ^ at - dL
	goto cz
cA:
	b9 = 1
	m.StepsLeft = b - 1
	iC = Fn4174(m, bf, b9, b9)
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
func Fn10356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aw, d2, d3, d4, d5, d6, A, d7, d8, d9, ea, eb, ec, J, K, c int32
	var cp, u, cq, ed, ee, ef, eg, eh, ei, ej, d, ek, el, cr, q, L int32
	var em, ax, en, N, eo, ay, e, ep, eq, cs, ct, O, az, er, cu, bf int32
	var es, cv, cw, aA, et, cx, bg, eu, ev, ew, ex, ey, P, ez, eA, eB int32
	var eC, eD, bh, bi, aB, cy, cz, eE, eF, eG, eH, eI, eJ, eK, cA, eL int32
	var eM, bj, cB, eN, eO, eP, bk, bl, eQ, cC, eR, eS, cD, eT, eU, eV int32
	var eW, eX, eY, eZ, Q, e0, e1, e2, cE, e3, y, e4, cF, e5, e6, aC int32
	var bm, e7, cG, bn, R, e8, e9, cH, fa, S, fb, fc, fd, aD, fe, cI int32
	var aE, aF, B, ff, fg, fh, T, fi, U, fj, cJ, V, fk, fl, aG, C int32
	var aH, fm, cK, fn, fo, fp, fq, fr, W, fs, ft, fu, fv, fw, aI, bo int32
	var bp, bq, br, fx, fy, fz, fA, fB, fC, fD, fE, cL, cM, fF, fG, cN int32
	var fH, fI, fJ, fK, fL, fM, fN, X, fO, fP, fQ, cO, fR, r, fS, aJ int32
	var fT, cP, Y, aK, fU, cQ, bs, fV, cR, cS, aL, fW, bt, fX, fY, fZ int32
	var f0, f1, Z, f2, f3, f4, f5, f6, bu, bv, aM, cT, cU, f7, f8, f9 int32
	var ga, gb, gc, gd, cV, ge, gf, bw, cW, gg, gh, gi, bx, by, gj, cX int32
	var gk, gl, cY, gm, gn, gp, gq, gr, gs, gt, aa, gu, gv, gw, cZ, gx int32
	var v, gy, c0, gz, gA, aN, bz, gB, gC, bA, gD, gE, gF, ab, gG, gH int32
	var gI, aO, gJ, c1, bB, bC, bD, gK, c2, gL, gM, gN, gO, gP, c3, gQ int32
	var gR, bE, c4, gS, gT, gU, gV, gW, gX, gY, c5, gZ, g0, bF, g1, bG int32
	var bH, g2, c6, g3, g4, g5, g6, g7, g8, g9, ha, c7, hb, hc, hd, he int32
	var hf, c8, n, bI, D, hg, c9, ac, aP, hh, da, bJ, hi, db, dc, aQ int32
	var hj, bK, hk, hl, hm, hn, ho, ad, hp, hq, hr, hs, ht, bL, bM, aR int32
	var dd, de, hu, hv, hw, hx, hy, hz, hA, df, hB, hC, bN, dg, hD, hE int32
	var hF, bO, bP, hG, dh, hH, hI, di, hJ, hK, hL, hM, hN, hO, hP, ae int32
	var hQ, hR, hS, dj, hT, w, hU, dk, hV, hW, aS, bQ, hX, dl, bR, af int32
	var hY, hZ, h0, aT, h1, h2, h3, bS, h4, aU, aV, l, bT, aW, h5, h6 int32
	var h7, x, h8, dm, ag, aX, h9, dn, bU, ia, do, dp, aY, ib, bV, ic int32
	var id, ie, ig, ih, ah, ii, ij, ik, il, im, bW, bX, aZ, dq, dr, in int32
	var io, ip, iq, ir, is, it, ds, iu, iv, bY, dt, iw, ix, iy, bZ, b0 int32
	var iz, du, iA, iB, dv, iC, iD, iE, iF, iG, iH, iI, ai, iJ, iK, iL int32
	var dw, iM, s, iN, dx, iO, iP, a0, b1, iQ, dy, b2, E, iR, iS, iT int32
	var a1, iU, dz, iV, iW, iX, iY, iZ, b3, i0, i1, i2, p, a2, b4, i3 int32
	var i4, i5, i6, i7, i8, i9, F, ja, dA, jb, jc, t, jd, aj, je, b5 int32
	var ak, jf, dB, jg, dC, jh, ji, jj, jk, al, jl, dD, jm, jn, a3, jo int32
	var jp, jq, jr, a4, js, jt, ju, am, an, ao, jv, jw, jx, jy, jz, jA int32
	var b6, jB, jC, jD, dE, jE, a5, jF, jG, jH, b7, jI, b8, a6, o, a7 int32
	var G, jJ, dF, ap, a8, jK, dG, b9, jL, dH, dI, a9, jM, ca, jN, jO int32
	var jP, jQ, jR, aq, jS, jT, jU, jV, jW, cb, cc, ba, dJ, dK, jX, jY int32
	var jZ, j0, j1, j2, j3, dL, j4, j5, cd, dM, j6, j7, j8, ce, cf, j9 int32
	var dN, ka, kb, dO, kc, kd, ke, kf, kg, kh, ki, ar, kj, kk, kl, dP int32
	var km, z, kn, dQ, ko, kp, bb, cg, kq, dR, ch, bc, kr, ks, kt, bd int32
	var ku, kv, kw, dS, H, as, at, au, av, kx, ci, dT, dU, dV, dW, ky int32
	var dX, kz, kA, kB, kC, kD, cj, kE, kF, kG, be, ck, cl, kH, kI, kJ int32
	var kK, kL, kM, kN, cm, kO, dY, kP, kQ, cn, kR, dZ, kS, kT, d0, d1 int32
	var kU, kV, kW, kX, kY, kZ, co, k0, k1, k2, k3, k4, f, g, h, i int32
	var j, k, k5, k6, k7, k8, k9, la, I, lb, lc, ld int32
	aw = 0
	d2 = m.G1
	if d2 == 2 {
		goto C
	}
	J = l0
	K = l1
	c = l2
	cp = aw
	u = aw
	cq = aw
D:
	ed = m.G1
	if ed == 2 {
		goto E
	}
	d = aw
F:
	ek = m.G1
	if ek == 0 {
		goto G
	}
	q = cp
	L = cq
H:
	em = m.G1
	if em == 0 {
		goto I
	}
	ax = J
J:
	en = m.G1
	if en == 0 {
		goto K
	}
	ay = ax
	e = K
L:
	ep = m.G1
	if ep == 0 {
		goto M
	}
	aA = ay
N:
	et = m.G1
	cx = 0
	if base.B2i32(et == cx)|base.B2i32(d == cx) != 0 {
		goto O
	}
	y = q
P:
	e4 = m.G1
	if e4 == 0 {
		goto Q
	}
	bn = aA
	R = u
R:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 1) != 0 {
		goto S
	}
	S = bn
T:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(d == 2) != 0 {
		goto U
	}
	aD = y
V:
	fe = m.G1
	if aD != 0 {
		goto W
	}
	cI = 1
X:
	if cI == 0 {
		H = S
		as = e
		at = c
		au = aD
		av = R
		goto c
	}
	aE = S
	aF = aD
	B = R
l:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 3) != 0 {
		goto Y
	}
	T = aE
Z:
	fi = m.G1
	if fi != 0 {
		goto aa
	}
	U = T - 2
ab:
	fj = m.G1
	if fj == 0 {
		goto ac
	}
	aG = T
	C = U
	aH = B
ad:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 4) != 0 {
		goto ae
	}
	r = aH
af:
	fS = m.G1
	if fS != 0 {
		goto ag
	}
	aJ = base.B2i32(r == 2)
ah:
	fT = m.G1
	if fT == 0 {
		goto ai
	}
	aL = aJ
aj:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	v = C
al:
	gy = m.G1
	if gy == 0 {
		goto am
	}
	bA = aL
an:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
	ab = bA
ap:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
	aO = c
ar:
	gJ = m.G1
	if aO != 0 {
		goto as
	}
	c1 = 1
at:
	if c1 == 0 {
		H = ab
		as = e
		at = aO
		au = v
		av = r
		goto c
	}
	bB = ab
	bC = aO
	bD = v
au:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(d == 8) != 0 {
		goto av
	}
aw:
	hf = m.G1
	if hf == 0 {
		goto ax
	}
	c8 = bB
	n = bC
	bI = bD
	D = r
ay:
	hg = m.G1
	if hg == 0 {
		goto az
	}
	aQ = c8
aA:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(d == 9) != 0 {
		goto aB
	}
	w = e
aC:
	hU = m.G1
	if hU == 0 {
		goto aD
	}
	bR = aQ
	af = bI
aE:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
	aT = bR
aG:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(d == 11) != 0 {
		goto aH
	}
	bS = aT
aI:
	h4 = m.G1
	if h4 == 0 {
		H = bS
		as = w
		at = n
		au = af
		av = D
		goto c
	}
	aU = bS
	aV = w
	l = n
	bT = af
	aW = D
aJ:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	x = bT
aL:
	h8 = m.G1
	if h8 == 0 {
		goto aM
	}
	aY = aU
aN:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(d == 13) != 0 {
		goto aO
	}
	s = aV
aP:
	iN = m.G1
	if iN == 0 {
		goto aQ
	}
	b2 = aY
	E = aW
aR:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(d == 14) != 0 {
		goto aS
	}
	a1 = b2
aT:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(d == 15) != 0 {
		goto aU
	}
	a5 = a1
aV:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(d == 16) != 0 {
		goto aW
	}
	b7 = a5
aX:
	jI = m.G1
	if jI == 0 {
		H = b7
		as = s
		at = l
		au = x
		av = E
		goto c
	}
	b8 = b7
	a6 = s
	o = l
	a7 = x
	G = E
m:
	jJ = m.G1
	if jJ == 0 {
		goto aY
	}
	a9 = b8
aZ:
	jM = m.G1
	if base.B2i32(jM == 0)|base.B2i32(d == 17) != 0 {
		goto a0
	}
	z = a6
a1:
	kn = m.G1
	if kn == 0 {
		goto a2
	}
	ch = a9
	bc = a7
a3:
	kr = m.G1
	if base.B2i32(kr == 0)|base.B2i32(d == 18) != 0 {
		goto a4
	}
	bd = ch
a5:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(d == 19) != 0 {
		goto a6
	}
	dS = bd
a7:
	H = dS
	as = z
	at = o
	au = bc
	av = G
c:
	kx = m.G1
	if kx == 0 {
		goto a8
	}
	ci = H
	dT = as
	dU = at
	dV = au
	dW = av
a9:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(d == 20) != 0 {
		goto ba
	}
bb:
	k4 = m.G1
	if k4 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(A)))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+4))
	J = d7
	K = ec
	c = d8
	cp = d9
	u = ea
	cq = eb
	goto D
a:
	k5 = m.G2
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 + 4
	la = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = L
	lb = m.G2
	lc = m.G2
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = ld + 24
	m.StepsLeft = b
	return 0
E:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	d = ej
	goto F
G:
	el = m.G0
	cr = el - 16
	m.G0 = cr
	q = base.B2i32(2 <= uint32(J))
	L = cr
	goto H
I:
	if q != 0 {
		ci = J
		dT = K
		dU = c
		dV = q
		dW = u
		goto a9
	}
	ax = base.B2i32(J == 0)
	goto J
K:
	if ax != 0 {
		b8 = ax
		a6 = K
		o = c
		a7 = q
		G = u
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	eo = base.B2i32(N == 2)
	if N == 2 {
		b8 = eo
		a6 = N
		o = c
		a7 = q
		G = u
		goto m
	}
	ay = N & 1
	e = N
	goto L
M:
	if ay != 0 {
		aE = ay
		aF = q
		B = u
		goto l
	}
	if e == 0 {
		goto n
	}
	if e&2 != 0 {
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = eq&31 - 5
	switch cs {
	case 0, 5:
		aE = cs
		aF = q
		B = u
		goto l
	default:
	}
n:
	if c == 0 {
		goto o
	}
	if c&3 != 0 {
		goto o
	}
	O = c + 4
d:
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if az == 0 {
		goto bd
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if er&8220 != 0 {
		goto be
	}
	cv = az
bf:
	cw = cv
bg:
	aA = cw
	goto N
o:
	switch c {
	case 0:
		O = 28506244
		goto d
	default:
	case 2:
		goto bh
	case 6:
		goto bi
	}
	if c&1 != 0 {
		goto bj
	}
	ct = 28507740
bk:
	O = ct
	goto d
bi:
	O = 28506240
	goto d
bh:
	O = 28506236
	goto d
bj:
	ct = 28506172
	goto bk
bd:
	cw = 0
	goto bg
be:
	cu = az
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(cu+20)))
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if es&8220 != 0 {
		cu = bf
		goto bl
	}
	cv = bf
	goto bf
O:
	bg = 0
	eu = m.G1
	if eu == 2 {
		goto bm
	}
	bh = aA
	bi = 32
	aB = 27866816
	cy = bg
	cz = bg
bn:
	eE = m.G1
	if eE == 2 {
		goto bo
	}
	cA = bg
bp:
	eL = m.G1
	if eL == 0 {
		goto bq
	}
	bk = cy
	bl = cz
br:
	eQ = m.G1
	cC = 0
	if base.B2i32(eQ == cC)|base.B2i32(cA == cC) != 0 {
		goto bs
	}
	cD = aB
bt:
	eT = m.G1
	if eT == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e3 = m.G1
	if e3 == 1 {
		f = aA
		g = e
		h = c
		i = q
		j = u
		k = 0
		goto a
	}
	y = cE
	goto P
bm:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 20
	ey = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	eA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+16))
	bh = ez
	bi = eA
	aB = eB
	cy = eD
	cz = eC
	goto bn
bv:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bk
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 20
	cE = 0
	goto p
bo:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	cA = eK
	goto bp
bq:
	eM = m.G0
	bj = eM - 16
	m.G0 = bj
	m.StepsLeft = b - 1
	cB = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = cB
	eN = *(*int32)(unsafe.Add(a, uint32(cB+28)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN+12)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO+328)))
	bk = eP
	bl = bj
	goto br
bs:
	m.StepsLeft = b - 1
	eR = Fn5613(m, bk, bh, bi, aB)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bv
	}
	cD = eR
	goto bt
bu:
	m.G0 = bl + 16
	cE = cD
	goto p
Q:
	cF = y + 20
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if e5&1 == 0 {
		goto bw
	}
	aC = cF
bx:
	*(*int64)(unsafe.Add(a, uint32(aC))) = 1
	*(*int32)(unsafe.Add(a, uint32(aC+20))) = 2
	bm = aC + 28
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	cG = e7&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bm))) = uint16(cG)
	bn = bm
	R = cG
	goto R
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	aC = e6
	goto bx
S:
	m.StepsLeft = b - 1
	e9 = Fn10354(m, y, c)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fa = m.G1
	if fa == cH {
		f = bn
		g = e
		h = c
		i = y
		j = R
		k = cH
		goto a
	}
	S = e9
	goto T
U:
	m.StepsLeft = b - 1
	fc = Fn10404(m, e, S)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		f = S
		g = e
		h = c
		i = y
		j = R
		k = 2
		goto a
	}
	aD = fc
	goto V
W:
	cI = fe
	goto X
Y:
	m.StepsLeft = b - 1
	fg = Fn10324(m, e)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = aE
		g = e
		h = c
		i = aF
		j = B
		k = 3
		goto a
	}
	T = fg
	goto Z
aa:
	U = aF
	goto ab
ac:
	switch U {
	case 0:
	default:
		aU = T
		aV = e
		l = c
		bT = U
		aW = B
		goto aJ
	case 8:
		c8 = T
		n = c
		bI = U
		D = B
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = e
	if c == 0 {
		goto q
	}
	if c&3 != 0 {
		goto q
	}
	V = c + 4
e:
	fk = *(*int32)(unsafe.Add(a, _consts[105]))
	fl = *(*int32)(unsafe.Add(a, uint32(V)))
	aG = fl
	C = fk
	aH = L + 12
	goto ad
q:
	switch c {
	case 0:
		V = 28506244
		goto e
	default:
	case 2:
		goto by
	case 6:
		goto bz
	}
	if c&1 != 0 {
		goto bA
	}
	cJ = 28507740
bB:
	V = cJ
	goto e
bz:
	V = 28506240
	goto e
by:
	V = 28506236
	goto e
bA:
	cJ = 28506172
	goto bB
ae:
	cK = 2
	fn = m.G1
	if fn == cK {
		goto bC
	}
	aI = aG
	bo = C
	bp = 1
	bq = aH
	br = cK
bD:
	fx = m.G1
	fy = m.G1
	if fy == 2 {
		goto bE
	}
	cL = 0
bF:
	if base.B2i32(fx == 0)|base.B2i32(cL == 0) != 0 {
		goto bG
	}
	cN = aI
bH:
	fH = m.G1
	if fH == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	fR = m.G1
	if fR == 1 {
		f = aG
		g = e
		h = c
		i = C
		j = aH
		k = 4
		goto a
	}
	r = cO
	goto af
bC:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 20
	fr = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(W)))
	ft = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(W)+12))
	fw = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aI = fs
	bo = ft
	bp = fu
	bq = fv
	br = fw
	goto bD
bJ:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cM
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = br
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	cO = 0
	goto r
bE:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	cL = fE
	goto bF
bG:
	cM = 0
	m.StepsLeft = b - 1
	fF = Fn10849(m, aI, bo, bp, bq, br, cM)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bJ
	}
	cN = fF
	goto bH
bI:
	cO = cN
	goto r
ag:
	aJ = aG
	goto ah
ai:
	if aJ != 0 {
		bB = aJ
		bC = c
		bD = C
		goto au
	}
	if c == 0 {
		goto s
	}
	if c&3 != 0 {
		goto s
	}
	Y = c + 4
f:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aK == 0 {
		goto bK
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(aK))))
	if fU&8220 != 0 {
		goto bL
	}
	cR = aK
bM:
	cS = cR
bN:
	aL = cS
	goto aj
s:
	switch c {
	case 0:
		Y = 28506244
		goto f
	default:
	case 2:
		goto bO
	case 6:
		goto bP
	}
	if c&1 != 0 {
		goto bQ
	}
	cP = 28507740
bR:
	Y = cP
	goto f
bP:
	Y = 28506240
	goto f
bO:
	Y = 28506236
	goto f
bQ:
	cP = 28506172
	goto bR
bK:
	cS = 0
	goto bN
bL:
	cQ = aK
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int32)(unsafe.Add(a, uint32(cQ+20)))
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if fV&8220 != 0 {
		cQ = bs
		goto bS
	}
	cR = bs
	goto bM
ak:
	bt = 0
	fX = m.G1
	if fX == 2 {
		goto bT
	}
	bu = aL
	bv = 32
	aM = 27866816
	cT = bt
	cU = bt
bU:
	f7 = m.G1
	if f7 == 2 {
		goto bV
	}
	cV = bt
bW:
	ge = m.G1
	if ge == 0 {
		goto bX
	}
	bx = cT
	by = cU
bY:
	gj = m.G1
	cX = 0
	if base.B2i32(gj == cX)|base.B2i32(cV == cX) != 0 {
		goto bZ
	}
	cY = aM
b0:
	gm = m.G1
	if gm == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gx = m.G1
	if gx == 1 {
		f = aL
		g = e
		h = c
		i = C
		j = r
		k = 5
		goto a
	}
	v = cZ
	goto al
bT:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	f3 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	bu = f2
	bv = f3
	aM = f4
	cT = f6
	cU = f5
	goto bU
b2:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bu
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bx
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	cZ = 0
	goto t
bV:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cV = gd
	goto bW
bX:
	gf = m.G0
	bw = gf - 16
	m.G0 = bw
	m.StepsLeft = b - 1
	cW = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = cW
	gg = *(*int32)(unsafe.Add(a, uint32(cW+28)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg+12)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+328)))
	bx = gi
	by = bw
	goto bY
bZ:
	m.StepsLeft = b - 1
	gk = Fn5613(m, bx, bu, bv, aM)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto b2
	}
	cY = gk
	goto b0
b1:
	m.G0 = by + 16
	cZ = cY
	goto t
am:
	c0 = v + 20
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if gz&1 == 0 {
		goto b3
	}
	aN = c0
b4:
	*(*int64)(unsafe.Add(a, uint32(aN))) = 1
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 2
	bz = aN + 28
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(bz))))
	gC = gB&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bz))) = uint16(gC)
	bA = bz
	goto an
b3:
	gA = *(*int32)(unsafe.Add(a, uint32(c0)))
	aN = gA
	goto b4
ao:
	m.StepsLeft = b - 1
	gE = Fn10354(m, v, c)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		f = bA
		g = e
		h = c
		i = v
		j = r
		k = 6
		goto a
	}
	ab = gE
	goto ap
aq:
	m.StepsLeft = b - 1
	gH = Fn10404(m, r, ab)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		f = ab
		g = e
		h = c
		i = v
		j = r
		k = 7
		goto a
	}
	aO = gH
	goto ar
as:
	c1 = gJ
	goto at
av:
	c2 = 0
	gL = m.G1
	if gL == 2 {
		goto b5
	}
	bE = e
	c4 = c2
b6:
	gS = m.G1
	if gS == 2 {
		goto b7
	}
	c5 = c2
b8:
	gZ = m.G1
	if gZ == 0 {
		goto b9
	}
	bG = bE
	bH = c4
ca:
	g2 = m.G1
	c6 = 0
	if base.B2i32(g2 == c6)|base.B2i32(c5 == c6) != 0 {
		goto cb
	}
cc:
	g4 = m.G1
	if g4 == 0 {
		goto cd
	}
ce:
	he = m.G1
	if he == 1 {
		f = bB
		g = e
		h = bC
		i = bD
		j = r
		k = 8
		goto a
	}
	goto aw
b5:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 8
	gP = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(gP)))
	gQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	gR = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	bE = gQ
	c4 = gR
	goto b6
cf:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bG
	*(*int32)(unsafe.Add(a, uint32(c7)+4)) = bH
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	goto ce
b7:
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV - 4
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	c5 = gY
	goto b8
b9:
	g0 = m.G0
	bF = g0 - 16
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = bE
	g1 = *(*int32)(unsafe.Add(a, _consts[19]))
	bG = g1
	bH = bF
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn5036(m, bG, 25386661, bH)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	if n == 0 {
		goto u
	}
	if n&3 != 0 {
		goto u
	}
	ac = n + 4
g:
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aP == 0 {
		goto cg
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if hh&8220 != 0 {
		goto ch
	}
	db = aP
ci:
	dc = db
cj:
	aQ = dc
	goto aA
u:
	switch n {
	case 0:
		ac = 28506244
		goto g
	default:
	case 2:
		goto ck
	case 6:
		goto cl
	}
	if n&1 != 0 {
		goto cm
	}
	c9 = 28507740
cn:
	ac = c9
	goto g
cl:
	ac = 28506240
	goto g
ck:
	ac = 28506236
	goto g
cm:
	c9 = 28506172
	goto cn
cg:
	dc = 0
	goto cj
ch:
	da = aP
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(da+20)))
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(bJ))))
	if hi&8220 != 0 {
		da = bJ
		goto co
	}
	db = bJ
	goto ci
aB:
	bK = 0
	hk = m.G1
	if hk == 2 {
		goto cp
	}
	bL = aQ
	bM = 32
	aR = 27866816
	dd = bK
	de = bK
cq:
	hu = m.G1
	if hu == 2 {
		goto cr
	}
	df = bK
cs:
	hB = m.G1
	if hB == 0 {
		goto ct
	}
	bO = dd
	bP = de
cu:
	hG = m.G1
	dh = 0
	if base.B2i32(hG == dh)|base.B2i32(df == dh) != 0 {
		goto cv
	}
	di = aR
cw:
	hJ = m.G1
	if hJ == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hT = m.G1
	if hT == 1 {
		f = aQ
		g = e
		h = n
		i = bI
		j = D
		k = 9
		goto a
	}
	w = dj
	goto aC
cp:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 20
	ho = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(ad)))
	hq = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bL = hp
	bM = hq
	aR = hr
	dd = ht
	de = hs
	goto cq
cy:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = 0
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = bL
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = bO
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 20
	dj = 0
	goto v
cr:
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx - 4
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	df = hA
	goto cs
ct:
	hC = m.G0
	bN = hC - 16
	m.G0 = bN
	m.StepsLeft = b - 1
	dg = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dg
	hD = *(*int32)(unsafe.Add(a, uint32(dg+28)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD+12)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE+328)))
	bO = hF
	bP = bN
	goto cu
cv:
	m.StepsLeft = b - 1
	hH = Fn5613(m, bO, bL, bM, aR)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		goto cy
	}
	di = hH
	goto cw
cx:
	m.G0 = bP + 16
	dj = di
	goto v
aD:
	dk = w + 20
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if hV&1 == 0 {
		goto cz
	}
	aS = dk
cA:
	*(*int64)(unsafe.Add(a, uint32(aS))) = 1
	*(*int32)(unsafe.Add(a, uint32(aS+20))) = 2
	bQ = aS + 28
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	dl = hX&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(bQ))) = uint16(dl)
	bR = bQ
	af = dl
	goto aE
cz:
	hW = *(*int32)(unsafe.Add(a, uint32(dk)))
	aS = hW
	goto cA
aF:
	m.StepsLeft = b - 1
	hZ = Fn10354(m, w, n)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		f = bR
		g = w
		h = n
		i = af
		j = D
		k = 10
		goto a
	}
	aT = hZ
	goto aG
aH:
	m.StepsLeft = b - 1
	h2 = Fn10322(m, aT)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		f = aT
		g = w
		h = n
		i = af
		j = D
		k = 11
		goto a
	}
	bS = h2
	goto aI
aK:
	m.StepsLeft = b - 1
	h6 = Fn10326(m, aU)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == 1 {
		f = aU
		g = aV
		h = l
		i = bT
		j = aW
		k = 12
		goto a
	}
	x = h6
	goto aL
aM:
	if l == 0 {
		goto w
	}
	if l&3 != 0 {
		goto w
	}
	ag = l + 4
h:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aX == 0 {
		goto cB
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if h9&8220 != 0 {
		goto cC
	}
	do = aX
cD:
	dp = do
cE:
	aY = dp
	goto aN
w:
	switch l {
	case 0:
		ag = 28506244
		goto h
	default:
	case 2:
		goto cF
	case 6:
		goto cG
	}
	if l&1 != 0 {
		goto cH
	}
	dm = 28507740
cI:
	ag = dm
	goto h
cG:
	ag = 28506240
	goto h
cF:
	ag = 28506236
	goto h
cH:
	dm = 28506172
	goto cI
cB:
	dp = 0
	goto cE
cC:
	dn = aX
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(dn+20)))
	ia = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	if ia&8220 != 0 {
		dn = bU
		goto cJ
	}
	do = bU
	goto cD
aO:
	bV = 0
	ic = m.G1
	if ic == 2 {
		goto cK
	}
	bW = aY
	bX = 32
	aZ = 27866816
	dq = bV
	dr = bV
cL:
	in = m.G1
	if in == 2 {
		goto cM
	}
	ds = bV
cN:
	iu = m.G1
	if iu == 0 {
		goto cO
	}
	bZ = dq
	b0 = dr
cP:
	iz = m.G1
	du = 0
	if base.B2i32(iz == du)|base.B2i32(ds == du) != 0 {
		goto cQ
	}
	dv = aZ
cR:
	iC = m.G1
	if iC == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iM = m.G1
	if iM == 1 {
		f = aY
		g = aV
		h = l
		i = x
		j = aW
		k = 13
		goto a
	}
	s = dw
	goto aP
cK:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 20
	ih = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ih)))
	ii = *(*int32)(unsafe.Add(a, uint32(ah)))
	ij = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	il = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	im = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	bW = ii
	bX = ij
	aZ = ik
	dq = im
	dr = il
	goto cL
cT:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bW
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b0
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = bZ
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 20
	dw = 0
	goto x
cM:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	ds = it
	goto cN
cO:
	iv = m.G0
	bY = iv - 16
	m.G0 = bY
	m.StepsLeft = b - 1
	dt = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bY)+12)) = dt
	iw = *(*int32)(unsafe.Add(a, uint32(dt+28)))
	ix = *(*int32)(unsafe.Add(a, uint32(iw+12)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix+328)))
	bZ = iy
	b0 = bY
	goto cP
cQ:
	m.StepsLeft = b - 1
	iA = Fn5613(m, bZ, bW, bX, aZ)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		goto cT
	}
	dv = iA
	goto cR
cS:
	m.G0 = b0 + 16
	dw = dv
	goto x
aQ:
	dx = s + 20
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if iO&1 == 0 {
		goto cU
	}
	a0 = dx
cV:
	*(*int64)(unsafe.Add(a, uint32(a0))) = 1
	*(*int32)(unsafe.Add(a, uint32(a0+20))) = 2
	b1 = a0 + 28
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	dy = iQ&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(b1))) = uint16(dy)
	b2 = b1
	E = dy
	goto aR
cU:
	iP = *(*int32)(unsafe.Add(a, uint32(dx)))
	a0 = iP
	goto cV
aS:
	m.StepsLeft = b - 1
	iS = Fn10354(m, s, l)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		f = b2
		g = s
		h = l
		i = x
		j = E
		k = 14
		goto a
	}
	a1 = iS
	goto aT
aU:
	dz = 0
	iV = m.G1
	if iV == 2 {
		goto cW
	}
	p = a1
	a2 = x
	b4 = dz
cX:
	i3 = m.G1
	if i3 == 2 {
		goto cY
	}
	F = dz
cZ:
	ja = m.G1
	dA = 0
	if base.B2i32(ja == dA)|base.B2i32(F == dA) != 0 {
		goto c0
	}
	t = a2
c1:
	jd = m.G1
	if jd != 0 {
		goto c2
	}
	aj = base.B2i32(p == 0)
c3:
	je = m.G1
	if je == 0 {
		goto c4
	}
	ak = aj
c5:
	jf = m.G1
	if ak != 0 {
		goto c6
	}
	dB = 1
c7:
	if dB != 0 {
		goto c8
	}
c9:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(F == 2) != 0 {
		goto da
	}
	al = ak
db:
	jl = m.G1
	if jl == 0 {
		goto dc
	}
	a3 = al
dd:
	jo = m.G1
	if jo == 0 {
		goto de
	}
df:
	jp = m.G1
	if base.B2i32(jp == 0)|base.B2i32(F == 3) != 0 {
		goto dg
	}
j:
	jr = m.G1
	if jr == 0 {
		goto dh
	}
	a4 = a3
k:
	js = m.G1
	if base.B2i32(js == 0)|base.B2i32(F == 4) != 0 {
		goto di
	}
dj:
	ju = m.G1
	if ju == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jE = m.G1
	if jE == 1 {
		f = a1
		g = s
		h = l
		i = x
		j = E
		k = 15
		goto a
	}
	a5 = dE
	goto aV
cW:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 12
	iZ = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	i1 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	p = i0
	a2 = i2
	b4 = i1
	goto cX
b:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = ao
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = p
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = an
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 12
	dE = 0
	goto y
cY:
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 - 4
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	F = i9
	goto cZ
c0:
	m.StepsLeft = b - 1
	jb = Fn10333(m, a2)
	a = m.M
	b = m.StepsLeft
	jc = m.G1
	if jc == 1 {
		am = a2
		an = b4
		ao = 0
		goto b
	}
	t = jb
	goto c1
c2:
	aj = b4
	goto c3
c4:
	if aj != 0 {
		a4 = aj
		goto k
	}
	if p&3 != 0 {
		a4 = aj
		goto k
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b5&2048 != 0 {
		a4 = b5
		goto k
	}
	ak = base.B2i32(b5&16415 != 16389)
	goto c5
c6:
	dB = jf
	goto c7
c8:
	jg = m.G1
	if base.B2i32(jg == 0)|base.B2i32(F == 1) != 0 {
		goto dl
	}
dm:
	goto c9
dl:
	m.StepsLeft = b - 1
	Fn9517(m, p)
	a = m.M
	b = m.StepsLeft
	dC = 1
	jh = m.G1
	if jh == dC {
		am = t
		an = ak
		ao = dC
		goto b
	}
	goto dm
da:
	m.StepsLeft = b - 1
	jj = Fn10321(m, p)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		am = t
		an = ak
		ao = 2
		goto b
	}
	al = jj
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(al+20))) = 2
	*(*int32)(unsafe.Add(a, uint32(al+16))) = t
	dD = al + 28
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	jn = jm&34815 | 4096
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(jn)
	a3 = base.B2i32(t == 0)
	goto dd
de:
	if a3 != 0 {
		goto j
	}
	if t&3 != 0 {
		goto j
	}
	goto df
dg:
	m.StepsLeft = b - 1
	Fn5606(m, p, t)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		am = t
		an = a3
		ao = 3
		goto b
	}
	goto j
dh:
	dE = p
	goto y
di:
	m.StepsLeft = b - 1
	Fn5180(m, p)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		am = t
		an = a4
		ao = 4
		goto b
	}
	goto dj
dk:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	m.StepsLeft = b - 1
	jG = Fn10340(m, a5)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		f = a5
		g = s
		h = l
		i = x
		j = E
		k = 16
		goto a
	}
	b7 = jG
	goto aX
aY:
	if o == 0 {
		goto z
	}
	if o&3 != 0 {
		goto z
	}
	ap = o + 4
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a8 == 0 {
		goto dn
	}
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if jK&8220 != 0 {
		goto do
	}
	dH = a8
dp:
	dI = dH
dq:
	a9 = dI
	goto aZ
z:
	switch o {
	case 0:
		ap = 28506244
		goto i
	default:
	case 2:
		goto dr
	case 6:
		goto ds
	}
	if o&1 != 0 {
		goto dt
	}
	dF = 28507740
du:
	ap = dF
	goto i
ds:
	ap = 28506240
	goto i
dr:
	ap = 28506236
	goto i
dt:
	dF = 28506172
	goto du
dn:
	dI = 0
	goto dq
do:
	dG = a8
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(dG+20)))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if jL&8220 != 0 {
		dG = b9
		goto dv
	}
	dH = b9
	goto dp
a0:
	ca = 0
	jN = m.G1
	if jN == 2 {
		goto dw
	}
	cb = a9
	cc = 32
	ba = 27866816
	dJ = ca
	dK = ca
dx:
	jX = m.G1
	if jX == 2 {
		goto dy
	}
	dL = ca
dz:
	j4 = m.G1
	if j4 == 0 {
		goto dA
	}
	ce = dJ
	cf = dK
dB:
	j9 = m.G1
	dN = 0
	if base.B2i32(j9 == dN)|base.B2i32(dL == dN) != 0 {
		goto dC
	}
	dO = ba
dD:
	kc = m.G1
	if kc == 0 {
		goto dE
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	km = m.G1
	if km == 1 {
		f = a9
		g = a6
		h = o
		i = a7
		j = G
		k = 17
		goto a
	}
	z = dP
	goto a1
dw:
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ - 20
	jR = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(jR)))
	jS = *(*int32)(unsafe.Add(a, uint32(aq)))
	jT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	jW = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	cb = jS
	cc = jT
	ba = jU
	dJ = jW
	dK = jV
	goto dx
dF:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = 0
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 4
	ki = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cb
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cf
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = ce
	kj = m.G2
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = kl + 20
	dP = 0
	goto A
dy:
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 - 4
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	dL = j3
	goto dz
dA:
	j5 = m.G0
	cd = j5 - 16
	m.G0 = cd
	m.StepsLeft = b - 1
	dM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cd)+12)) = dM
	j6 = *(*int32)(unsafe.Add(a, uint32(dM+28)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6+12)))
	j8 = *(*int32)(unsafe.Add(a, uint32(j7+328)))
	ce = j8
	cf = cd
	goto dB
dC:
	m.StepsLeft = b - 1
	ka = Fn5613(m, ce, cb, cc, ba)
	a = m.M
	b = m.StepsLeft
	kb = m.G1
	if kb == 1 {
		goto dF
	}
	dO = ka
	goto dD
dE:
	m.G0 = cf + 16
	dP = dO
	goto A
a2:
	dQ = z + 20
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if ko&1 == 0 {
		goto dG
	}
	bb = dQ
dH:
	*(*int64)(unsafe.Add(a, uint32(bb))) = 1
	*(*int32)(unsafe.Add(a, uint32(bb+20))) = 2
	cg = bb + 28
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	dR = kq&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(cg))) = uint16(dR)
	ch = cg
	bc = dR
	goto a3
dG:
	kp = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bb = kp
	goto dH
a4:
	m.StepsLeft = b - 1
	ks = Fn10354(m, z, o)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		f = ch
		g = z
		h = o
		i = bc
		j = G
		k = 18
		goto a
	}
	bd = ks
	goto a5
a6:
	m.StepsLeft = b - 1
	kv = Fn10341(m, bd)
	a = m.M
	b = m.StepsLeft
	kw = m.G1
	if kw == 1 {
		f = bd
		g = z
		h = o
		i = bc
		j = G
		k = 19
		goto a
	}
	dS = kv
	goto a7
a8:
	m.G0 = L + 16
	m.StepsLeft = b
	return H
ba:
	dX = 0
	kz = m.G1
	if kz == 2 {
		goto dI
	}
	be = ci
	ck = dX
	cl = 1
dJ:
	kH = m.G1
	if kH == 2 {
		goto dK
	}
	cm = dX
dL:
	kO = m.G1
	dY = 0
	if base.B2i32(kO == dY)|base.B2i32(cm == dY) != 0 {
		goto dM
	}
	cn = be
dN:
	kR = m.G1
	if base.B2i32(kR == 0)|base.B2i32(cm == 1) != 0 {
		goto dO
	}
dP:
	kT = m.G1
	if kT == 0 {
		goto dQ
	}
dR:
	k3 = m.G1
	if k3 == 1 {
		f = ci
		g = dT
		h = dU
		i = dV
		j = dW
		k = 20
		goto a
	}
	goto bb
dI:
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC - 12
	kD = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = *(*int32)(unsafe.Add(a, uint32(cj)))
	kF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	be = kE
	ck = kF
	cl = kG
	goto dJ
B:
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = d1
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY + 4
	kZ = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(co))) = d0
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = ck
	*(*int32)(unsafe.Add(a, uint32(co)+8)) = cl
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 + 12
	goto dR
dK:
	kI = m.G2
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = kK - 4
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	cm = kN
	goto dL
dM:
	m.StepsLeft = b - 1
	kP = Fn10800(m, be, ck, cl)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		d0 = be
		d1 = 0
		goto B
	}
	cn = kP
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn5210(m, cn)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	kS = m.G1
	if kS == dZ {
		d0 = cn
		d1 = dZ
		goto B
	}
	goto dP
dQ:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, fP, fQ, fR, fS, fT, v, fU, fV, fW, fX, fY, fZ, f0, f1, e int32
	var aG, d6, d7, d8, bW, bX, bY, f2, f3, f4, f5, f6, f7, f8, g, f9 int32
	var ga, d9, ea, gb, aH, aI, d, gc, bZ, gd, ge, K, b0, b1, b2, b3 int32
	var aJ, b4, eb, b5, b6, gf, Z, b7, ec, gg, gh, aK, al, ed, ee, z int32
	var gi, am, b8, aL, b9, ef, ca, cb, gj, A, cc, eg, aM, gk, cd, eh int32
	var gl, ce, aN, ei, ej, cf, cg, gm, gn, gp, L, ch, ci, cj, ck, aO int32
	var cl, ek, cm, cn, gq, aa, co, el, gr, gs, aP, an, em, en, N, gt int32
	var aQ, cp, aR, cq, eo, cr, cs, gu, O, ct, gv, gw, cu, aS, ep, eq int32
	var er, es, et, eu, B, aT, ab, cv, cw, ao, gx, ev, aU, aV, aW, aX int32
	var gy, ew, gz, gA, cx, cy, aY, cz, gB, ex, gC, aZ, a0, cA, gD, ey int32
	var gE, gF, c, ez, r, a1, a2, ac, s, gG, gH, a3, gI, eA, gJ, gK int32
	var eB, gL, a4, ap, a5, gM, gN, gO, P, gP, eC, gQ, ad, aq, gR, gS int32
	var gT, t, gU, gV, gW, gX, cB, eD, gY, gZ, eE, cC, eF, eG, eH, cD int32
	var a6, a7, g0, a8, g1, g2, g3, cE, g4, cF, g5, g6, a9, ba, bb, g7 int32
	var eI, g8, g9, ar, as, at, au, ha, eJ, cG, eK, bc, bd, be, av, C int32
	var hb, eL, eM, hc, eN, bf, aw, D, ae, hd, he, hf, cH, hg, bg, hh int32
	var hi, hj, cI, hk, eO, bh, ax, hl, hm, hn, bi, bj, ho, hp, eP, eQ int32
	var hq, eR, hr, cJ, af, hs, eS, ht, cK, hu, hv, Q, cL, cM, cN, cO int32
	var bk, cP, eT, cQ, cR, hw, ag, cS, eU, hx, hy, bl, ay, eV, eW, E int32
	var hz, az, cT, bm, cU, eX, cV, cW, hA, F, cX, eY, bn, hB, cY, eZ int32
	var hC, cZ, bo, e0, e1, c0, c1, hD, hE, hF, R, c2, c3, c4, c5, bp int32
	var c6, e2, c7, c8, hG, ah, c9, e3, hH, hI, bq, aA, e4, e5, S, hJ int32
	var br, da, bs, db, e6, dc, dd, hK, T, de, hL, hM, df, bt, e7, e8 int32
	var e9, fa, fb, fc, G, bu, ai, dg, dh, aB, hN, fd, bv, bw, bx, by int32
	var hO, hP, hQ, di, dj, bz, dk, hR, fe, hS, bA, bB, dl, hT, hU, hV int32
	var dm, ff, dn, fg, fh, fi, fj, hW, fk, f, fl, do, dp, fm, fn, dq int32
	var hX, dr, hY, hZ, U, ds, dt, du, dv, bC, dw, fo, dx, dy, h0, aj int32
	var dz, fp, h1, h2, bD, aC, fq, fr, H, h3, aD, dA, bE, dB, fs, dC int32
	var dD, h4, I, dE, ft, bF, h5, dF, fu, h6, dG, bG, fv, fw, dH, dI int32
	var h7, h8, h9, V, dJ, dK, dL, dM, bH, dN, fx, dO, dP, ia, ak, dQ int32
	var fy, ib, ic, bI, aE, fz, fA, W, id, bJ, dR, bK, dS, fB, dT, dU int32
	var ie, X, dV, ig, ih, dW, bL, fC, fD, fE, fF, fG, fH, dX, Y, bM int32
	var bN, bO, ii, fI, bP, bQ, aF, ij, ik, il, dY, dZ, bR, im, in, io int32
	var d0, d1, ip, iq, d2, ir, fJ, u, is, h, i, j, k, l, n, o int32
	var p, it, iu, iv, iw, ix, iy, w, iz, iA, iB int32
	var iC, bS, fK, d3, d4, x, fL, iD, fM, bT, y, fN, iE, fO, bU, bV int64
	var iF, d5, iG, q int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gf, gj, gq, gu, hw, hA, hG, hK, h0, h4, ia, ie
	J = 0
	fP = m.G1
	if fP == 2 {
		goto z
	}
	e = l0
	aG = l1
	d6 = J
	d7 = J
	d8 = J
	bW = J
	bX = J
	bS = 0
	bY = J
A:
	f2 = m.G1
	if f2 == 2 {
		goto B
	}
	g = J
C:
	f9 = m.G1
	if f9 == 0 {
		goto D
	}
	aH = d6
	aI = d7
	d = d8
E:
	gc = m.G1
	if gc == 0 {
		goto F
	}
	B = aG
	aT = aH
	ab = aI
	cv = bW
	cw = bX
	ao = bY
G:
	gx = m.G1
	if gx == 0 {
		goto H
	}
	aU = e
	aV = aT
	aW = cv
	aX = cw
	d3 = bS
I:
	gy = m.G1
	ew = 0
	if base.B2i32(gy == ew)|base.B2i32(g == ew) != 0 {
		goto J
	}
K:
	gA = m.G1
	if gA == 0 {
		u = ab
		goto b
	}
	cx = aU
	cy = aV
	aY = aW
	cz = aX
	d4 = d3
L:
	gB = m.G1
	if gB == 0 {
		goto M
	}
	aZ = cx
	a0 = cy
	cA = cz
N:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(g == 1) != 0 {
		goto O
	}
P:
	gF = m.G1
	if gF == 0 {
		u = ab
		goto b
	}
	c = aZ
	ez = B
	r = a0
	a1 = ab
	a2 = aY
	ac = cA
	x = d4
	s = ao
Q:
	gG = m.G1
	if gG == 0 {
		goto R
	}
	a3 = ez
S:
	gI = m.G1
	if gI == 0 {
		goto T
	}
	a4 = a3
	ap = a1
	a5 = a2
U:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 2) != 0 {
		goto V
	}
	P = a4
W:
	gP = m.G1
	if gP == 0 {
		goto X
	}
	ad = ap
	aq = a5
Y:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(g == 3) != 0 {
		goto Z
	}
	t = r
aa:
	gU = m.G1
	if gU == 0 {
		goto ab
	}
	eG = P
ac:
	eH = eG
	cD = t
	a6 = ad
	a7 = aq
ad:
	g0 = m.G1
	if g0 != 0 {
		goto ae
	}
	a8 = d + 28
af:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(g == 4) != 0 {
		goto ag
	}
	cE = a8
ah:
	g4 = m.G1
	if g4 == 0 {
		goto ai
	}
	a9 = cE
	ba = cD
	bb = a6
	bT = x
aj:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 5) != 0 {
		goto ak
	}
al:
	g9 = m.G1
	if g9 == 0 {
		u = bb
		goto b
	}
	ar = a9
	as = ba
	at = bb
	au = a7
	y = bT
c:
	ha = m.G1
	if ha == 0 {
		goto am
	}
	bc = ar
	bd = as
	be = at
	av = au
	C = ac
an:
	hb = m.G1
	if hb == 0 {
		goto ao
	}
	bf = bc
	aw = bd
	D = be
	ae = av
ap:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(g == 6) != 0 {
		goto aq
	}
	cH = bf
ar:
	hg = m.G1
	if hg == 0 {
		goto as
	}
	bg = cH
at:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(g == 7) != 0 {
		goto au
	}
	cI = bg
av:
	hk = m.G1
	if hk == 0 {
		goto aw
	}
	bh = cI
	ax = aw
ax:
	hl = m.G1
	if hl == 0 {
		goto ay
	}
	bi = bh
	bj = ax
	bU = y
az:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(g == 8) != 0 {
		goto aA
	}
aB:
	eP = bi
	eQ = bj
	bV = bU
aC:
	hq = m.G1
	if hq == 0 {
		goto aD
	}
	cJ = eP
	af = eQ
aE:
	hs = m.G1
	if hs == 0 {
		goto aF
	}
	G = cJ
	bu = af
	ai = D
	dg = ae
	dh = C
	aB = s
aG:
	hN = m.G1
	if hN == 0 {
		goto aH
	}
	bv = c
	bw = bu
	bx = dg
	by = dh
aI:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(g == 9) != 0 {
		goto aJ
	}
aK:
	hQ = m.G1
	if hQ == 0 {
		u = ai
		goto b
	}
	di = bv
	dj = bw
	bz = bx
	dk = by
aL:
	hR = m.G1
	if hR == 0 {
		goto aM
	}
	bA = di
	bB = dj
	dl = dk
aN:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(g == 10) != 0 {
		goto aO
	}
aP:
	hV = m.G1
	if hV == 0 {
		u = ai
		goto b
	}
	dm = bA
	ff = G
	dn = bB
	fg = ai
	fh = bz
	fi = dl
	fj = aB
aQ:
	hW = m.G1
	if hW == 0 {
		goto aR
	}
	f = dm
	fl = ff
	do = dn
	dp = fg
	fm = fh
	fn = fi
	d5 = bV
	dq = fj
aS:
	hX = m.G1
	if hX == 0 {
		goto aT
	}
	dX = fl
	Y = do
	bM = dp
	bN = fm
	bO = fn
aU:
	ii = m.G1
	if ii == 0 {
		goto aV
	}
	bP = f
	bQ = dX
	aF = bM
aW:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(g == 11) != 0 {
		goto aX
	}
aY:
	il = m.G1
	if il == 0 {
		d2 = aF
		goto d
	}
	dY = bP
	dZ = bQ
	bR = aF
aZ:
	im = m.G1
	if im == 0 {
		goto a0
	}
	d0 = dY
	d1 = dZ
a1:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(g == 12) != 0 {
		goto a2
	}
a3:
	d2 = bR
d:
	ir = m.G1
	if ir != 0 {
		goto a4
	}
	fJ = 0
a5:
	u = fJ
b:
	is = m.G1
	if is == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 40
	fT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(v)))
	fV = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fY = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	iC = *(*int64)(unsafe.Add(a, uint32(v)+28))
	f0 = *(*int32)(unsafe.Add(a, uint32(v)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = fU
	aG = f1
	d6 = fV
	d7 = fW
	d8 = fX
	bW = fY
	bX = fZ
	bS = iC
	bY = f0
	goto A
a:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = p
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 40
	m.StepsLeft = b
	return 0
B:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	g = f8
	goto C
D:
	ga = m.G0
	d9 = ga - 48
	m.G0 = d9
	ea = *(*int32)(unsafe.Add(a, uint32(e+12)))
	gb = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aH = ea
	aI = base.B2i32(uint32(ea) < uint32(gb))
	d = d9
	goto E
F:
	if aI != 0 {
		c = e
		ez = aG
		r = aH
		a1 = aI
		a2 = bW
		ac = bX
		x = bS
		s = bY
		goto Q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bZ == 0 {
		goto a7
	}
	ge = *(*int32)(unsafe.Add(a, uint32(e+8)))
	K = aG - ge
	b0 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if b0 == 0 {
		z = K
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	if b3 == b2 {
		aK = b2
		al = K
		goto f
	}
	aJ = b2
	b4 = b3
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = 1
	b5 = int32(uint32(b4-aJ)>>(uint(eb)%32)) + aJ
	b6 = *(*int32)(unsafe.Add(a, uint32(b1+b5<<3)))
	gf = base.B2i32(uint32(K) < uint32(b6))
	if uint32(K) < uint32(b6) {
		goto a9
	}
	Z = b5 + eb
ba:
	if uint32(K) < uint32(b6) {
		goto bb
	}
	b7 = b4
bc:
	if uint32(Z) < uint32(b7) {
		aJ = Z
		b4 = b7
		goto a8
	}
	if Z == 0 {
		goto bd
	}
	ec = b1 + Z<<3
	gg = *(*int32)(unsafe.Add(a, uint32(ec-8)))
	gh = *(*int32)(unsafe.Add(a, uint32(ec-4)))
	aK = Z
	al = K - gg + gh
f:
	if uint32(b3) <= uint32(aK) {
		z = al
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b1+aK<<3+4)))
	if uint32(al) < uint32(ed) {
		goto be
	}
	ee = ed
bf:
	z = ee
e:
	gi = *(*int32)(unsafe.Add(a, uint32(e+28)))
	am = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bZ+4)))
	if b8 == 0 {
		goto g
	}
	aL = 0
	b9 = b8
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 1
	ca = int32(uint32(b9-aL)>>(uint(ef)%32)) + aL
	cb = *(*int32)(unsafe.Add(a, uint32(am+ca<<3)))
	gj = base.B2i32(uint32(z) < uint32(cb))
	if uint32(z) < uint32(cb) {
		goto bh
	}
	A = ca + ef
bi:
	if uint32(z) < uint32(cb) {
		goto bj
	}
	cc = b9
bk:
	if uint32(A) < uint32(cc) {
		aL = A
		b9 = cc
		goto bg
	}
	if A == 0 {
		aM = A
		goto bl
	}
	eg = *(*int32)(unsafe.Add(a, uint32(am+A<<3-8)))
	if eg != z {
		cd = A
		eh = eg
		goto bm
	}
	aM = A - 1
bl:
	if aM == 0 {
		goto g
	}
	gk = *(*int32)(unsafe.Add(a, uint32(am+aM<<3-8)))
	cd = aM
	eh = gk
bm:
	gl = *(*int32)(unsafe.Add(a, uint32(am+cd<<3-4)))
	ce = cd
	aN = gl + (z - eh)
bn:
	if uint32(b8) <= uint32(ce) {
		cf = aN
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am+ce<<3+4)))
	if uint32(aN) < uint32(ei) {
		goto bo
	}
	ej = ei
bp:
	cf = ej
h:
	cg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if cg == 0 {
		goto bq
	}
	gp = *(*int32)(unsafe.Add(a, uint32(e+8)))
	L = aH - gp
	ch = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if ch == 0 {
		N = L
		goto i
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = 0
	ck = *(*int32)(unsafe.Add(a, uint32(ch+4)))
	if ck == cj {
		aP = cj
		an = L
		goto j
	}
	aO = cj
	cl = ck
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = 1
	cm = int32(uint32(cl-aO)>>(uint(ek)%32)) + aO
	cn = *(*int32)(unsafe.Add(a, uint32(ci+cm<<3)))
	gq = base.B2i32(uint32(L) < uint32(cn))
	if uint32(L) < uint32(cn) {
		goto bs
	}
	aa = cm + ek
bt:
	if uint32(L) < uint32(cn) {
		goto bu
	}
	co = cl
bv:
	if uint32(aa) < uint32(co) {
		aO = aa
		cl = co
		goto br
	}
	if aa == 0 {
		goto bw
	}
	el = ci + aa<<3
	gr = *(*int32)(unsafe.Add(a, uint32(el-8)))
	gs = *(*int32)(unsafe.Add(a, uint32(el-4)))
	aP = aa
	an = L - gr + gs
j:
	if uint32(ck) <= uint32(aP) {
		N = an
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(ci+aP<<3+4)))
	if uint32(an) < uint32(em) {
		goto bx
	}
	en = em
by:
	N = en
i:
	gt = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	cp = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if cp == 0 {
		goto k
	}
	aR = 0
	cq = cp
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 1
	cr = int32(uint32(cq-aR)>>(uint(eo)%32)) + aR
	cs = *(*int32)(unsafe.Add(a, uint32(aQ+cr<<3)))
	gu = base.B2i32(uint32(N) < uint32(cs))
	if uint32(N) < uint32(cs) {
		goto bA
	}
	O = cr + eo
bB:
	if uint32(N) < uint32(cs) {
		goto bC
	}
	ct = cq
bD:
	if uint32(O) < uint32(ct) {
		aR = O
		cq = ct
		goto bz
	}
	if O == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aQ+O<<3-8)))
	gw = *(*int32)(unsafe.Add(a, uint32(aQ+O<<3-4)))
	cu = O
	aS = gw + (N - gv)
bE:
	if uint32(cp) <= uint32(cu) {
		er = aS
		goto bF
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aQ+cu<<3+4)))
	if uint32(aS) < uint32(ep) {
		goto bG
	}
	eq = ep
bH:
	er = eq
bF:
	es = er
bI:
	et = e + 62
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	B = cf
	aT = es
	ab = 0
	cv = et
	cw = eu
	ao = base.B2i32(eu != 8)
	goto G
a7:
	gd = *(*int32)(unsafe.Add(a, uint32(e+32)))
	cf = gd
	goto h
a9:
	Z = aJ
	goto ba
bb:
	b7 = b5
	goto bc
bd:
	aK = 0
	al = K
	goto f
be:
	ee = al
	goto bf
g:
	ce = 0
	aN = z + gi
	goto bn
bh:
	A = aL
	goto bi
bj:
	cc = ca
	goto bk
bo:
	ej = aN
	goto bp
bq:
	gm = *(*int32)(unsafe.Add(a, uint32(e+32)))
	gn = *(*int32)(unsafe.Add(a, uint32(e+36)))
	es = gn + gm
	goto bI
bs:
	aa = aO
	goto bt
bu:
	co = cm
	goto bv
bw:
	aP = 0
	an = L
	goto j
bx:
	en = an
	goto by
k:
	cu = 0
	aS = N + gt
	goto bE
bA:
	O = aR
	goto bB
bC:
	ct = cr
	goto bD
bG:
	eq = aS
	goto bH
H:
	if ao != 0 {
		cx = e
		cy = aT
		aY = cv
		cz = cw
		d4 = bS
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 22
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25227973
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	fK = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = fK
	aU = ev + 276
	aV = aT - B
	aW = ev + 4
	aX = d + 16
	d3 = fK
	goto I
J:
	m.StepsLeft = b - 1
	Fn11637(m, aW, aU, B, aV, 253, aX)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		h = aU
		i = B
		j = aV
		k = ab
		l = aW
		n = aX
		q = d3
		o = ao
		p = 0
		goto a
	}
	goto K
M:
	ex = cz + 1
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(ex)
	gC = *(*int32)(unsafe.Add(a, uint32(cx+4)))
	aZ = gC
	a0 = cy - B
	cA = ex
	goto N
O:
	m.StepsLeft = b - 1
	Fn12177(m, aZ, B, a0, 25227973, 22)
	a = m.M
	b = m.StepsLeft
	ey = 1
	gE = m.G1
	if gE == ey {
		h = aZ
		i = B
		j = a0
		k = ab
		l = aY
		n = cA
		q = d4
		o = ao
		p = ey
		goto a
	}
	goto P
R:
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a3 = base.B2i32(uint32((gH-48)&255) < 10)
	goto S
T:
	if a3 != 0 {
		eH = a3
		cD = r
		a6 = a1
		a7 = a2
		goto ad
	}
	eA = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	gJ = base.B2i32(0 <= eA)
	if 0 <= eA {
		ar = gJ
		as = r
		at = a1
		au = a2
		y = x
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	eB = c + 40
	gL = *(*int32)(unsafe.Add(a, uint32(eB)))
	a4 = gL
	ap = eB
	a5 = gK - r
	goto U
V:
	m.StepsLeft = b - 1
	gN = Fn11647(m, a4, r, a5)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		h = c
		i = a4
		j = r
		k = ap
		l = a5
		n = ac
		q = x
		o = s
		p = 2
		goto a
	}
	P = gN
	goto W
X:
	eC = base.B2i32(P == 0)
	if P == 0 {
		ar = P
		as = r
		at = ap
		au = eC
		y = x
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	ad = gQ
	aq = eC
	goto Y
Z:
	m.StepsLeft = b - 1
	gS = Fn11646(m, ad, r, P)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		h = c
		i = P
		j = r
		k = ad
		l = aq
		n = ac
		q = x
		o = s
		p = 3
		goto a
	}
	t = gS
	goto aa
ab:
	gV = base.B2i32(t < 0)
	if t < 0 {
		ar = gV
		as = t
		at = ad
		au = aq
		y = x
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW+472)))
	if uint32(t) <= 130047 {
		goto bJ
	}
	cC = 0
bK:
	eF = base.B2i32(cC == 0)
	if cC == 0 {
		ar = eF
		as = t
		at = ad
		au = aq
		y = x
		goto c
	}
	eG = eF
	goto ac
bJ:
	cB = 3
	eD = 8
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(eD)%32)))+uint32(_consts[106]))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t)>>(uint(cB)%32))&31|gY<<5)+uint32(_consts[107]))))
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(t&7|gZ<<(uint(cB)%32))+uint32(_consts[108]))))
	cC = base.B2i32(uint32(int32(uint32(eE&240)>>4)) <= uint32(gX)) & int32(uint32(eE&eD)>>(uint(cB)%32))
	goto bK
ae:
	a8 = eH
	goto af
ag:
	m.StepsLeft = b - 1
	g2 = Fn12195(m, c, 41, a8)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		h = c
		i = a8
		j = cD
		k = a6
		l = a7
		n = ac
		q = x
		o = s
		p = 4
		goto a
	}
	cE = g2
	goto ah
ai:
	if cE == 0 {
		d2 = a6
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if cF == 0 {
		goto bL
	}
	fL = base.I64_extend_i32_s(cF)
	if cF < 0 {
		goto bM
	}
	fM = fL
bN:
	g5 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = g6
	ba = g5
	bb = 1
	bT = fM
	goto aj
bL:
	u = 1
	goto b
bM:
	iD = int64(*(*uint32)(unsafe.Add(a, uint32(c - -64))))
	fM = iD + fL + 1
	goto bN
ak:
	eI = 1
	m.StepsLeft = b - 1
	Fn12191(m, c, eI, a9, ba, bT)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == eI {
		h = c
		i = a9
		j = ba
		k = bb
		l = a7
		n = ac
		q = bT
		o = s
		p = 5
		goto a
	}
	goto al
am:
	eJ = c + 12
	cG = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	bc = eJ
	bd = cG
	be = cG + 1
	av = eK
	C = base.B2i32(eK == 60)
	goto an
ao:
	if C == 0 {
		goto bO
	}
	eM = av
bP:
	*(*int32)(unsafe.Add(a, uint32(bc))) = be
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if hc == 60 {
		goto bQ
	}
	eN = 39
bR:
	bf = eN
	aw = d + 28
	D = 0
	ae = eM
	goto ap
bO:
	eL = base.B2i32(av != 39)
	if av != 39 {
		f = c
		fl = bc
		do = bd
		dp = be
		fm = eL
		fn = C
		d5 = y
		dq = s
		goto aS
	}
	eM = eL
	goto bP
bQ:
	eN = 62
	goto bR
aq:
	m.StepsLeft = b - 1
	he = Fn12192(m, c, bf, aw)
	a = m.M
	b = m.StepsLeft
	hf = m.G1
	if hf == 1 {
		h = c
		i = bf
		j = aw
		k = D
		l = ae
		n = C
		q = y
		o = s
		p = 6
		goto a
	}
	cH = he
	goto ar
as:
	if cH == 0 {
		u = D
		goto b
	}
	bg = d + 28
	goto at
au:
	m.StepsLeft = b - 1
	hi = Fn12193(m, c, bg)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		h = c
		i = bg
		j = aw
		k = D
		l = ae
		n = C
		q = y
		o = s
		p = 7
		goto a
	}
	cI = hi
	goto av
aw:
	if cI == 0 {
		u = D
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bh = base.B2i32(eO == 0)
	ax = eO
	goto ax
ay:
	if bh != 0 {
		eP = bh
		eQ = ax
		bV = y
		goto aC
	}
	fN = base.I64_extend_i32_s(ax)
	if ax < 0 {
		goto bS
	}
	fO = fN
bT:
	hm = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hn = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bi = hn
	bj = hm
	bU = fO
	goto az
bS:
	iE = int64(*(*uint32)(unsafe.Add(a, uint32(c - -64))))
	fO = iE + fN + 1
	goto bT
aA:
	m.StepsLeft = b - 1
	Fn12191(m, c, 2, bi, bj, bU)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		h = c
		i = bi
		j = bj
		k = D
		l = ae
		n = C
		q = bU
		o = s
		p = 8
		goto a
	}
	goto aB
aD:
	eR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	hr = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cJ = base.B2i32(uint32(hr) <= uint32(eR))
	af = eR
	goto aE
aF:
	if cJ == 0 {
		goto bU
	}
bV:
	cK = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if cK == 0 {
		goto bW
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Q = af - hv
	cL = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if cL == 0 {
		E = Q
		goto l
	}
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = 0
	cO = *(*int32)(unsafe.Add(a, uint32(cL+4)))
	if cO == cN {
		bl = cN
		ay = Q
		goto m
	}
	bk = cN
	cP = cO
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	cQ = int32(uint32(cP-bk)>>(uint(eT)%32)) + bk
	cR = *(*int32)(unsafe.Add(a, uint32(cM+cQ<<3)))
	hw = base.B2i32(uint32(Q) < uint32(cR))
	if uint32(Q) < uint32(cR) {
		goto bY
	}
	ag = cQ + eT
bZ:
	if uint32(Q) < uint32(cR) {
		goto b0
	}
	cS = cP
b1:
	if uint32(ag) < uint32(cS) {
		bk = ag
		cP = cS
		goto bX
	}
	if ag == 0 {
		goto b2
	}
	eU = cM + ag<<3
	hx = *(*int32)(unsafe.Add(a, uint32(eU-8)))
	hy = *(*int32)(unsafe.Add(a, uint32(eU-4)))
	bl = ag
	ay = Q - hx + hy
m:
	if uint32(cO) <= uint32(bl) {
		E = ay
		goto l
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cM+bl<<3+4)))
	if uint32(ay) < uint32(eV) {
		goto b3
	}
	eW = eV
b4:
	E = eW
l:
	hz = *(*int32)(unsafe.Add(a, uint32(c+28)))
	az = *(*int32)(unsafe.Add(a, uint32(cK)))
	cT = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	if cT == 0 {
		goto n
	}
	bm = 0
	cU = cT
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = 1
	cV = int32(uint32(cU-bm)>>(uint(eX)%32)) + bm
	cW = *(*int32)(unsafe.Add(a, uint32(az+cV<<3)))
	hA = base.B2i32(uint32(E) < uint32(cW))
	if uint32(E) < uint32(cW) {
		goto b6
	}
	F = cV + eX
b7:
	if uint32(E) < uint32(cW) {
		goto b8
	}
	cX = cU
b9:
	if uint32(F) < uint32(cX) {
		bm = F
		cU = cX
		goto b5
	}
	if F == 0 {
		bn = F
		goto ca
	}
	eY = *(*int32)(unsafe.Add(a, uint32(az+F<<3-8)))
	if eY != E {
		cY = F
		eZ = eY
		goto cb
	}
	bn = F - 1
ca:
	if bn == 0 {
		goto n
	}
	hB = *(*int32)(unsafe.Add(a, uint32(az+bn<<3-8)))
	cY = bn
	eZ = hB
cb:
	hC = *(*int32)(unsafe.Add(a, uint32(az+cY<<3-4)))
	cZ = cY
	bo = hC + (E - eZ)
cc:
	if uint32(cT) <= uint32(cZ) {
		c0 = bo
		goto o
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(az+cZ<<3+4)))
	if uint32(bo) < uint32(e0) {
		goto cd
	}
	e1 = e0
ce:
	c0 = e1
o:
	c1 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if c1 == 0 {
		goto cf
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = af - hF
	c2 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if c2 == 0 {
		S = R
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(c2+4)))
	if c5 == c4 {
		bq = c4
		aA = R
		goto q
	}
	bp = c4
	c6 = c5
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = 1
	c7 = int32(uint32(c6-bp)>>(uint(e2)%32)) + bp
	c8 = *(*int32)(unsafe.Add(a, uint32(c3+c7<<3)))
	hG = base.B2i32(uint32(R) < uint32(c8))
	if uint32(R) < uint32(c8) {
		goto ch
	}
	ah = c7 + e2
ci:
	if uint32(R) < uint32(c8) {
		goto cj
	}
	c9 = c6
ck:
	if uint32(ah) < uint32(c9) {
		bp = ah
		c6 = c9
		goto cg
	}
	if ah == 0 {
		goto cl
	}
	e3 = c3 + ah<<3
	hH = *(*int32)(unsafe.Add(a, uint32(e3-8)))
	hI = *(*int32)(unsafe.Add(a, uint32(e3-4)))
	bq = ah
	aA = R - hH + hI
q:
	if uint32(c5) <= uint32(bq) {
		S = aA
		goto p
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c3+bq<<3+4)))
	if uint32(aA) < uint32(e4) {
		goto cm
	}
	e5 = e4
cn:
	S = e5
p:
	hJ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	br = *(*int32)(unsafe.Add(a, uint32(c1)))
	da = *(*int32)(unsafe.Add(a, uint32(c1+4)))
	if da == 0 {
		goto r
	}
	bs = 0
	db = da
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = 1
	dc = int32(uint32(db-bs)>>(uint(e6)%32)) + bs
	dd = *(*int32)(unsafe.Add(a, uint32(br+dc<<3)))
	hK = base.B2i32(uint32(S) < uint32(dd))
	if uint32(S) < uint32(dd) {
		goto cp
	}
	T = dc + e6
cq:
	if uint32(S) < uint32(dd) {
		goto cr
	}
	de = db
cs:
	if uint32(T) < uint32(de) {
		bs = T
		db = de
		goto co
	}
	if T == 0 {
		goto r
	}
	hL = *(*int32)(unsafe.Add(a, uint32(br+T<<3-8)))
	hM = *(*int32)(unsafe.Add(a, uint32(br+T<<3-4)))
	df = T
	bt = hM + (S - hL)
ct:
	if uint32(da) <= uint32(df) {
		e9 = bt
		goto cu
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(br+df<<3+4)))
	if uint32(bt) < uint32(e7) {
		goto cv
	}
	e8 = e7
cw:
	e9 = e8
cu:
	fa = e9
cx:
	fb = c + 62
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	G = c0
	bu = fa
	ai = 0
	dg = fb
	dh = fc
	aB = base.B2i32(fc != 8)
	goto aG
bU:
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ht = base.B2i32(eS == 41)
	if eS == 41 {
		dm = c
		ff = ht
		dn = af
		fg = D
		fh = ae
		fi = C
		fj = s
		goto aQ
	}
	goto bV
bW:
	hu = *(*int32)(unsafe.Add(a, uint32(c+32)))
	c0 = hu
	goto o
bY:
	ag = bk
	goto bZ
b0:
	cS = cQ
	goto b1
b2:
	bl = 0
	ay = Q
	goto m
b3:
	eW = ay
	goto b4
n:
	cZ = 0
	bo = E + hz
	goto cc
b6:
	F = bm
	goto b7
b8:
	cX = cV
	goto b9
cd:
	e1 = bo
	goto ce
cf:
	hD = *(*int32)(unsafe.Add(a, uint32(c+32)))
	hE = *(*int32)(unsafe.Add(a, uint32(c+36)))
	fa = hE + hD
	goto cx
ch:
	ah = bp
	goto ci
cj:
	c9 = c7
	goto ck
cl:
	bq = 0
	aA = R
	goto q
cm:
	e5 = aA
	goto cn
r:
	df = 0
	bt = S + hJ
	goto ct
cp:
	T = bs
	goto cq
cr:
	de = dc
	goto cs
cv:
	e8 = bt
	goto cw
aH:
	if aB != 0 {
		di = c
		dj = bu
		bz = dg
		dk = dh
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 22
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25227973
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	iF = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iF
	bv = fd + 276
	bw = bu - G
	bx = fd + 4
	by = d + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn11637(m, bx, bv, G, bw, 253, by)
	a = m.M
	b = m.StepsLeft
	hP = m.G1
	if hP == 1 {
		h = bv
		i = G
		j = bw
		k = ai
		l = bx
		n = by
		q = bV
		o = aB
		p = 9
		goto a
	}
	goto aK
aM:
	fe = dk + 1
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(fe)
	hS = *(*int32)(unsafe.Add(a, uint32(di+4)))
	bA = hS
	bB = dj - G
	dl = fe
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn12177(m, bA, G, bB, 25227973, 22)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		h = bA
		i = G
		j = bB
		k = ai
		l = bz
		n = dl
		q = bV
		o = aB
		p = 10
		goto a
	}
	goto aP
aR:
	fk = 1
	*(*int32)(unsafe.Add(a, uint32(dm+12))) = dn + fk
	u = fk
	goto b
aT:
	dr = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dr == 0 {
		goto cy
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	U = do - hZ
	ds = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if ds == 0 {
		H = U
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = 0
	dv = *(*int32)(unsafe.Add(a, uint32(ds+4)))
	if dv == du {
		bD = du
		aC = U
		goto t
	}
	bC = du
	dw = dv
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 1
	dx = int32(uint32(dw-bC)>>(uint(fo)%32)) + bC
	dy = *(*int32)(unsafe.Add(a, uint32(dt+dx<<3)))
	h0 = base.B2i32(uint32(U) < uint32(dy))
	if uint32(U) < uint32(dy) {
		goto cA
	}
	aj = dx + fo
cB:
	if uint32(U) < uint32(dy) {
		goto cC
	}
	dz = dw
cD:
	if uint32(aj) < uint32(dz) {
		bC = aj
		dw = dz
		goto cz
	}
	if aj == 0 {
		goto cE
	}
	fp = dt + aj<<3
	h1 = *(*int32)(unsafe.Add(a, uint32(fp-8)))
	h2 = *(*int32)(unsafe.Add(a, uint32(fp-4)))
	bD = aj
	aC = U - h1 + h2
t:
	if uint32(dv) <= uint32(bD) {
		H = aC
		goto s
	}
	fq = *(*int32)(unsafe.Add(a, uint32(dt+bD<<3+4)))
	if uint32(aC) < uint32(fq) {
		goto cF
	}
	fr = fq
cG:
	H = fr
s:
	h3 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	aD = *(*int32)(unsafe.Add(a, uint32(dr)))
	dA = *(*int32)(unsafe.Add(a, uint32(dr+4)))
	if dA == 0 {
		goto u
	}
	bE = 0
	dB = dA
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fs = 1
	dC = int32(uint32(dB-bE)>>(uint(fs)%32)) + bE
	dD = *(*int32)(unsafe.Add(a, uint32(aD+dC<<3)))
	h4 = base.B2i32(uint32(H) < uint32(dD))
	if uint32(H) < uint32(dD) {
		goto cI
	}
	I = dC + fs
cJ:
	if uint32(H) < uint32(dD) {
		goto cK
	}
	dE = dB
cL:
	if uint32(I) < uint32(dE) {
		bE = I
		dB = dE
		goto cH
	}
	if I == 0 {
		bF = I
		goto cM
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aD+I<<3-8)))
	if ft != H {
		dF = I
		fu = ft
		goto cN
	}
	bF = I - 1
cM:
	if bF == 0 {
		goto u
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aD+bF<<3-8)))
	dF = bF
	fu = h5
cN:
	h6 = *(*int32)(unsafe.Add(a, uint32(aD+dF<<3-4)))
	dG = dF
	bG = h6 + (H - fu)
cO:
	if uint32(dA) <= uint32(dG) {
		dH = bG
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aD+dG<<3+4)))
	if uint32(bG) < uint32(fv) {
		goto cP
	}
	fw = fv
cQ:
	dH = fw
v:
	dI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if dI == 0 {
		goto cR
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	V = dp - h9
	dJ = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if dJ == 0 {
		W = V
		goto w
	}
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = 0
	dM = *(*int32)(unsafe.Add(a, uint32(dJ+4)))
	if dM == dL {
		bI = dL
		aE = V
		goto x
	}
	bH = dL
	dN = dM
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = 1
	dO = int32(uint32(dN-bH)>>(uint(fx)%32)) + bH
	dP = *(*int32)(unsafe.Add(a, uint32(dK+dO<<3)))
	ia = base.B2i32(uint32(V) < uint32(dP))
	if uint32(V) < uint32(dP) {
		goto cT
	}
	ak = dO + fx
cU:
	if uint32(V) < uint32(dP) {
		goto cV
	}
	dQ = dN
cW:
	if uint32(ak) < uint32(dQ) {
		bH = ak
		dN = dQ
		goto cS
	}
	if ak == 0 {
		goto cX
	}
	fy = dK + ak<<3
	ib = *(*int32)(unsafe.Add(a, uint32(fy-8)))
	ic = *(*int32)(unsafe.Add(a, uint32(fy-4)))
	bI = ak
	aE = V - ib + ic
x:
	if uint32(dM) <= uint32(bI) {
		W = aE
		goto w
	}
	fz = *(*int32)(unsafe.Add(a, uint32(dK+bI<<3+4)))
	if uint32(aE) < uint32(fz) {
		goto cY
	}
	fA = fz
cZ:
	W = fA
w:
	id = *(*int32)(unsafe.Add(a, uint32(f+28)))
	bJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dR = *(*int32)(unsafe.Add(a, uint32(dI+4)))
	if dR == 0 {
		goto y
	}
	bK = 0
	dS = dR
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = 1
	dT = int32(uint32(dS-bK)>>(uint(fB)%32)) + bK
	dU = *(*int32)(unsafe.Add(a, uint32(bJ+dT<<3)))
	ie = base.B2i32(uint32(W) < uint32(dU))
	if uint32(W) < uint32(dU) {
		goto c1
	}
	X = dT + fB
c2:
	if uint32(W) < uint32(dU) {
		goto c3
	}
	dV = dS
c4:
	if uint32(X) < uint32(dV) {
		bK = X
		dS = dV
		goto c0
	}
	if X == 0 {
		goto y
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bJ+X<<3-8)))
	ih = *(*int32)(unsafe.Add(a, uint32(bJ+X<<3-4)))
	dW = X
	bL = ih + (W - ig)
c5:
	if uint32(dR) <= uint32(dW) {
		fE = bL
		goto c6
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bJ+dW<<3+4)))
	if uint32(bL) < uint32(fC) {
		goto c7
	}
	fD = fC
c8:
	fE = fD
c6:
	fF = fE
c9:
	fG = f + 62
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(fG))))
	dX = fG
	Y = dH
	bM = fF
	bN = fH
	bO = base.B2i32(fH != 8)
	goto aU
cy:
	hY = *(*int32)(unsafe.Add(a, uint32(f+32)))
	dH = hY
	goto v
cA:
	aj = bC
	goto cB
cC:
	dz = dx
	goto cD
cE:
	bD = 0
	aC = U
	goto t
cF:
	fr = aC
	goto cG
u:
	dG = 0
	bG = H + h3
	goto cO
cI:
	I = bE
	goto cJ
cK:
	dE = dC
	goto cL
cP:
	fw = bG
	goto cQ
cR:
	h7 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	h8 = *(*int32)(unsafe.Add(a, uint32(f+36)))
	fF = h8 + h7
	goto c9
cT:
	ak = bH
	goto cU
cV:
	dQ = dO
	goto cW
cX:
	bI = 0
	aE = V
	goto x
cY:
	fA = aE
	goto cZ
y:
	dW = 0
	bL = W + id
	goto c5
c1:
	X = bK
	goto c2
c3:
	dV = dT
	goto c4
c7:
	fD = bL
	goto c8
aV:
	if bO != 0 {
		dY = f
		dZ = dX
		bR = bM
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25227268
	fI = *(*int32)(unsafe.Add(a, uint32(f)))
	iG = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d))) = iG
	bP = fI + 276
	bQ = fI + 4
	aF = bM - Y
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn11637(m, bQ, bP, Y, aF, 253, d)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		h = bP
		i = bQ
		j = Y
		k = aF
		l = bN
		n = bO
		q = d5
		o = dq
		p = 11
		goto a
	}
	goto aY
a0:
	in = bN + 1
	*(*uint8)(unsafe.Add(a, uint32(dZ))) = uint8(in)
	io = *(*int32)(unsafe.Add(a, uint32(dY+4)))
	d0 = io
	d1 = bR - Y
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn12177(m, d0, Y, d1, 25227268, 27)
	a = m.M
	b = m.StepsLeft
	iq = m.G1
	if iq == 1 {
		h = d0
		i = d1
		j = Y
		k = bR
		l = bN
		n = bO
		q = d5
		o = dq
		p = 12
		goto a
	}
	goto a3
a4:
	fJ = d2
	goto a5
a6:
	m.G0 = d + 48
	m.StepsLeft = b
	return u
}
