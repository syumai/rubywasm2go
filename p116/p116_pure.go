package p116

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p106"
	"math"
	"unsafe"
)

func Fn427(m *base.Module, l0 int32) int32 {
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
	aG = base.B2i32(J == 25600884)
	if J == 25600884 {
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
	Fn5091(m, U, 25600884)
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
		K = 28506500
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
	aO = 28507996
aa:
	K = aO
	goto b
Y:
	K = 28506496
	goto b
X:
	K = 28506492
	goto b
Z:
	aO = 28506428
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
	bJ = Fn487(m, c)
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
	Fn499(m, c)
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
	Fn499(m, c)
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
	ax = 25331885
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
	ch = Fn9372(m, aw, ax, T)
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
	Fn5092(m, d, 25261353)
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
func Fn615(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, b4, b5, b6, b7, b8, t, b9, ca, cb, cc, cd, ce, B, a5, o int32
	var a6, p, q, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, at, a7, co int32
	var au, a8, cp, cq, S, n, cr, cs, av, a9, ct, ba, cu, cv, bb, cw int32
	var C, cx, bc, D, cy, cz, cA, cB, cC, u, cD, cE, cF, cG, cH, cI int32
	var T, aw, ax, ay, az, bd, cJ, cK, cL, cM, cN, cO, cP, be, cQ, cR int32
	var aA, cS, bf, cT, cU, bg, cV, cW, cX, cY, cZ, c0, c1, v, c2, c3 int32
	var c4, bh, c5, aB, c6, c, E, c7, c8, bi, bj, aC, r, U, c9, F int32
	var bk, aD, aE, aF, da, bl, db, dc, bm, aG, dd, V, de, bn, aH, W int32
	var X, d, df, aI, dg, dh, di, dj, dk, G, dl, dm, dn, do, H, e int32
	var bo, bp, dp, dq, dr, ds, dt, du, dv, Y, dw, dx, bq, dy, Z, w int32
	var dz, br, bs, dA, dB, aa, dC, dD, I, dE, dF, bt, dG, ab, dH, bu int32
	var bv, bw, dI, dJ, bx, by, dK, aJ, dL, dM, aK, aL, aM, dN, dO, dP int32
	var dQ, dR, dS, J, dT, dU, dV, dW, dX, ac, bz, dY, bA, bB, bC, ad int32
	var K, x, dZ, aN, d0, d1, d2, d3, d4, ae, d5, d6, d7, d8, af, aO int32
	var bD, bE, d9, ea, eb, ec, ed, ee, ef, bF, eg, eh, ei, aP, aQ, ej int32
	var bG, ek, el, bH, em, en, eo, ep, eq, er, es, ag, et, eu, ev, bI int32
	var ew, ah, ex, ey, ez, aR, eA, eB, bJ, bK, aS, L, y, eC, ai, aT int32
	var aU, eD, eE, eF, bL, eG, eH, bM, aV, aj, N, eI, eJ, eK, eL, eM int32
	var eN, bN, eO, eP, ak, al, eQ, eR, eS, eT, eU, eV, eW, bO, eX, eY int32
	var eZ, bP, e0, e1, e2, e3, e4, e5, e6, bQ, e7, e8, e9, fa, fb, bR int32
	var aW, bS, bT, am, aX, aY, aZ, a0, fc, z, O, P, Q, R, fd, fe int32
	var ff, an, ao, ap, aq, ar, fg, bU, fh, fi, fj, fk, fl, fm, fn, bV int32
	var fo, fp, fq, fr, fs, ft, fu, bW, fv, fw, a1, fx, bX, bY, fy, fz int32
	var fA, fB, fC, fD, fE, bZ, fF, fG, fH, fI, fJ, fK, fL, a2, b0, b1 int32
	var b2, b3, fM, fN, fO, g, h, i, j, k, l, fP, fQ, fR, fS, fT int32
	var fU, A, fV, fW, fX int32
	var fY, a3, fZ, f0, as, f1, a4, f2 int64
	s = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	B = l0
	a5 = s
	o = s
	a6 = s
	p = s
	q = s
k:
	cf = m.G1
	if cf == 2 {
		goto l
	}
	f = s
m:
	cm = m.G1
	if cm == 0 {
		goto n
	}
	S = a5
	n = a6
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	C = S
q:
	cx = m.G1
	bc = 0
	if base.B2i32(cx == bc)|base.B2i32(f == bc) != 0 {
		goto r
	}
	aB = B
s:
	c6 = m.G1
	if c6 == 0 {
		am = aB
		aX = C
		aY = o
		aZ = p
		a0 = q
		goto f
	}
	c = aB
	E = C
t:
	c7 = m.G1
	if c7 == 0 {
		goto u
	}
	aC = E
	r = p
	U = q
v:
	c9 = m.G1
	if c9 == 0 {
		goto w
	}
	aE = aC
	aF = o
x:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	bm = aE
	aG = aF
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	W = bm
	X = aG
	d = U
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dX = m.G1
	if dX == 0 {
		goto G
	}
	bA = W
	bB = X
	bC = r
H:
	ad = bA
	K = bB
	x = bC
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ah = ad
K:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aR = ah
M:
	eA = m.G1
	if eA == 0 {
		goto N
	}
	aS = aR
	L = K
	y = x
O:
	eC = m.G1
	if eC == 0 {
		goto P
	}
	aU = aS
Q:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	eF = m.G1
	if eF == 0 {
		goto T
	}
	bL = aU
U:
	eG = m.G1
	if eG == 0 {
		goto V
	}
	aj = bL
	N = L
W:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	fb = m.G1
	if fb == 0 {
		goto Z
	}
	bS = aj
	bT = y
aa:
	am = c
	aX = bS
	aY = N
	aZ = bT
	a0 = d
f:
	fc = m.G1
	if fc == 0 {
		goto ab
	}
	z = am
	O = aX
	P = aY
	Q = aZ
	R = a0
c:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
ad:
	ff = m.G1
	if ff == 0 {
		goto ae
	}
	an = z
	ao = O
	ap = P
	aq = Q
	ar = R
g:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(f == 8) != 0 {
		goto af
	}
ag:
	fL = m.G1
	if fL == 0 {
		goto ah
	}
	a2 = an
	b0 = ao
	b1 = ap
	b2 = aq
	b3 = ar
ai:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	fO = m.G1
	if fO == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+4))
	B = b9
	a5 = ce
	o = ca
	a6 = cb
	p = cc
	q = cd
	goto k
a:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = l
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = k
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	m.StepsLeft = b
	return 0
l:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto m
n:
	cn = m.G0
	at = 16
	a7 = cn - at
	m.G0 = a7
	co = m.G0
	au = co - at
	m.G0 = au
	m.StepsLeft = b - 1
	a8 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a8
	cp = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	m.StepsLeft = b - 1
	cq = Fn10797(m, cp)
	a = m.M
	b = m.StepsLeft
	m.G0 = au + at
	S = base.B2i32(cq != 0)
	n = a7
	goto o
p:
	if S != 0 {
		c = B
		E = S
		goto t
	}
	cs = m.G0
	av = cs - 16
	m.G0 = av
	m.StepsLeft = b - 1
	a9 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = a9
	ct = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	ba = Fn10821(m, ct)
	a = m.M
	b = m.StepsLeft
	if ba != 0 {
		goto am
	}
	bb = 0
an:
	m.G0 = av + 16
	m.StepsLeft = b - 1
	cw = Fn9970(m, bb)
	a = m.M
	b = m.StepsLeft
	C = cw
	goto q
am:
	cu = *(*int32)(unsafe.Add(a, uint32(ba+8)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+32)))
	bb = cv
	goto an
r:
	D = 0
	cy = m.G1
	if cy == 2 {
		goto ao
	}
	T = B
	aw = C
	ax = D
	ay = D
	az = D
	bd = D
ap:
	cJ = m.G1
	if cJ == 2 {
		goto aq
	}
	be = D
ar:
	cQ = m.G1
	if cQ == 0 {
		goto as
	}
	aA = bd
at:
	cS = m.G1
	bf = 0
	if base.B2i32(cS == bf)|base.B2i32(be == bf) != 0 {
		goto au
	}
	bg = T
av:
	cV = m.G1
	if cV == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c5 = m.G1
	if c5 == 1 {
		g = B
		h = C
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aB = bh
	goto s
ao:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(u)))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	T = cD
	aw = cE
	ax = cF
	ay = cG
	az = cH
	bd = cI
	goto ap
ax:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = aA
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	bh = 0
	goto h
aq:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	be = cP
	goto ar
as:
	m.StepsLeft = b - 1
	cR = Fn5262(m)
	a = m.M
	b = m.StepsLeft
	aA = cR
	goto at
au:
	m.StepsLeft = b - 1
	cT = Fn4885(m, T, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto ax
	}
	bg = cT
	goto av
aw:
	bh = bg
	goto h
u:
	if c == 0 {
		z = c
		O = E
		P = o
		Q = p
		R = q
		goto c
	}
	if c&3 != 0 {
		z = c
		O = E
		P = o
		Q = p
		R = q
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c8&31 != 12 {
		z = c
		O = E
		P = o
		Q = p
		R = q
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = bi & -2
	aC = bj
	r = bi
	U = bj
	goto v
w:
	F = aC
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(F == 25612580)
	if F == 25612580 {
		bm = F
		aG = bk
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if aD != 0 {
		F = aD
		goto ay
	}
	aE = aD
	aF = bk
	goto x
y:
	m.StepsLeft = b - 1
	Fn5091(m, U, 25612580)
	a = m.M
	b = m.StepsLeft
	bl = 1
	db = m.G1
	if db == bl {
		g = c
		h = aE
		i = aF
		j = r
		k = U
		l = bl
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	V = c + 20
	if r&1 != 0 {
		goto az
	}
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	bn = de
aA:
	aH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if aH == 0 {
		an = c
		ao = aH
		ap = aG
		aq = r
		ar = V
		goto g
	}
	W = aH
	X = n + 8
	d = V
	goto D
az:
	bn = V
	goto aA
E:
	aI = 0
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	H = X
	e = W
	bo = aI
	bp = aI
	a3 = 0
aC:
	dp = m.G1
	if dp == 2 {
		goto aD
	}
	Y = aI
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	Z = bo
	w = bp
aG:
	dz = m.G1
	br = 0
	if base.B2i32(dz == br)|base.B2i32(Y == br) != 0 {
		goto aH
	}
	as = a3
aI:
	dB = m.G1
	if dB != 0 {
		goto aJ
	}
	aa = base.B2i32(as < 0)
aK:
	dC = m.G1
	if dC == 0 {
		goto aL
	}
	I = aa
aM:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(Y == 1) != 0 {
		goto aN
	}
	ab = w
aO:
	dH = m.G1
	bu = 0
	if base.B2i32(dH == bu)&base.B2i32(bu <= ab) != 0 {
		bx = I
		by = ab
		goto aP
	}
	bv = I
	bw = ab
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
	bx = bv
	by = bw
aP:
	dK = m.G1
	if dK == 0 {
		goto aS
	}
aT:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(Y == 2) != 0 {
		goto aU
	}
b:
	dW = m.G1
	if dW == 1 {
		g = c
		h = W
		i = X
		j = r
		k = d
		l = 2
		goto a
	}
	goto F
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(G)))
	dm = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fY = *(*int64)(unsafe.Add(a, uint32(G)+16))
	do = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = dl
	e = do
	bo = dm
	bp = dn
	a3 = fY
	goto aC
d:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aM
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aL
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = a4
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 24
	goto b
aD:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	Y = dv
	goto aE
aF:
	if e != 0 {
		bq = e + 44
		base.MemoryFill(m, bq, int32(0), int32(1024))
		dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
		Z = dy
		w = bq
		goto aG
	}
	m.StepsLeft = b - 1
	dx = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dx))) = 28
	fZ = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(H))) = fZ
	goto b
aH:
	bs = 0
	m.StepsLeft = b - 1
	f0 = Fn12452(m, Z, 0, bs)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		aK = Z
		aL = w
		a4 = a3
		aM = bs
		goto d
	}
	as = f0
	goto aI
aJ:
	aa = Z
	goto aK
aL:
	if aa != 0 {
		bv = aa
		bw = w
		goto aQ
	}
	dD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = dD
	goto aM
aN:
	m.StepsLeft = b - 1
	dF = Fn12455(m, I, w, 1024)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dG = m.G1
	if dG == bt {
		aK = I
		aL = w
		a4 = as
		aM = bt
		goto d
	}
	ab = dF
	goto aO
aR:
	f1 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(H))) = f1
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dJ | 2
	goto b
aS:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aJ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn258(m, H, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		aK = bx
		aL = by
		a4 = as
		aM = 2
		goto d
	}
	goto b
G:
	ac = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bz = base.B2i32(ac == 0)
	if ac == 0 {
		am = c
		aX = ac
		aY = bz
		aZ = r
		a0 = d
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bA = ac
	bB = bz
	bC = dY
	goto H
J:
	aN = 0
	d0 = m.G1
	if d0 == 2 {
		goto aV
	}
	af = ad
	aO = x
	bD = aN
	bE = aN
aW:
	d9 = m.G1
	if d9 == 2 {
		goto aX
	}
	bF = aN
aY:
	eg = m.G1
	if eg == 0 {
		goto aZ
	}
	aP = bD
	aQ = bE
a0:
	ej = m.G1
	bG = 0
	if base.B2i32(ej == bG)|base.B2i32(bF == bG) != 0 {
		goto a1
	}
	bH = af
a2:
	em = m.G1
	if em == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ew = m.G1
	if ew == 1 {
		g = c
		h = ad
		i = K
		j = x
		k = d
		l = 3
		goto a
	}
	ah = bI
	goto K
aV:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 16
	d4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = d5
	aO = d6
	bD = d8
	bE = d7
	goto aW
a4:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	bI = 0
	goto i
aX:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bF = ef
	goto aY
aZ:
	eh = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	ei = Fn4594(m)
	a = m.M
	b = m.StepsLeft
	aP = eh
	aQ = ei
	goto a0
a1:
	m.StepsLeft = b - 1
	ek = Fn9489(m, aP, af, aO, aQ)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a4
	}
	bH = ek
	goto a2
a3:
	bI = bH
	goto i
L:
	m.StepsLeft = b - 1
	ey = Fn11049(m, ah)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		g = c
		h = ah
		i = K
		j = x
		k = d
		l = 4
		goto a
	}
	aR = ey
	goto M
N:
	eB = *(*int32)(unsafe.Add(a, uint32(c)))
	if eB&31 != 12 {
		a2 = c
		b0 = aR
		b1 = K
		b2 = x
		b3 = d
		goto ai
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = bJ & -2
	aS = bK
	L = bK
	y = bJ
	goto O
P:
	ai = aS
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 25612580 {
		bL = ai
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	if aT != 0 {
		ai = aT
		goto a5
	}
	aU = aT
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5091(m, L, 25612580)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = c
		h = aU
		i = L
		j = y
		k = d
		l = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	if y&1 != 0 {
		goto a6
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = eH
a7:
	aV = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if aV == 0 {
		an = c
		ao = aV
		ap = L
		aq = y
		ar = d
		goto g
	}
	aj = aV
	N = n + 8
	goto W
a6:
	bM = d
	goto a7
X:
	eJ = m.G1
	if eJ == 2 {
		goto a8
	}
	ak = N
	al = aj
a9:
	eQ = m.G1
	if eQ == 2 {
		goto ba
	}
	bO = 0
bb:
	eX = m.G1
	if eX|al == 0 {
		goto bc
	}
	eZ = m.G1
	bP = 0
	if base.B2i32(eZ == bP)|base.B2i32(bO == bP) != 0 {
		goto bd
	}
e:
	fa = m.G1
	if fa == 1 {
		g = c
		h = aj
		i = N
		j = y
		k = d
		l = 6
		goto a
	}
	goto Y
a8:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 8
	eN = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(bN)))
	eP = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	ak = eO
	al = eP
	goto a9
be:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ak
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = al
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	goto e
ba:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bO = eW
	goto bb
bc:
	m.StepsLeft = b - 1
	eY = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eY))) = 28
	f2 = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ak))) = f2
	goto e
bd:
	m.StepsLeft = b - 1
	Fn258(m, ak, al)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto be
	}
	goto e
Z:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aW != 0 {
		ad = aW
		K = N
		x = bR
		goto I
	}
	bS = aW
	bT = bR
	goto aa
ab:
	m.G0 = n + 16
	m.StepsLeft = b
	return am
ac:
	m.StepsLeft = b - 1
	Fn5092(m, z, 25237887)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = z
		h = O
		i = P
		j = Q
		k = R
		l = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bU = 0
	fh = m.G1
	if fh == 2 {
		goto bf
	}
	bV = bU
bg:
	fo = m.G1
	if fo == 2 {
		goto bh
	}
	bW = bU
bi:
	fv = m.G1
	if fv == 0 {
		goto bj
	}
	a1 = bV
bk:
	fx = m.G1
	bX = 0
	if base.B2i32(fx == bX)|base.B2i32(bW == bX) != 0 {
		goto bl
	}
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
bo:
	fK = m.G1
	if fK == 1 {
		g = an
		h = ao
		i = ap
		j = aq
		k = ar
		l = 8
		goto a
	}
	goto ag
bf:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bV = fn
	goto bg
bp:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = bY
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + bZ
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = a1
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + bZ
	goto bo
bh:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bW = fu
	goto bi
bj:
	fw = *(*int32)(unsafe.Add(a, _consts[3]))
	a1 = fw
	goto bk
bl:
	bY = 0
	m.StepsLeft = b - 1
	Fn5051(m, a1, 25269815, bY)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bp
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn5092(m, a2, 25237887)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		g = a2
		h = b0
		i = b1
		j = b2
		k = b3
		l = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn628(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cC, cD, cE, cF, cG, w, cH, cI, cJ, cK, cL, cM, cN, g, bf int32
	var bg, G, H, I, r, cO, cP, cQ, cR, cS, cT, cU, e, cV, cW, bh int32
	var C, c, cX, cY, bi, bj, aH, A, x, cZ, J, bk, aI, aJ, aK, c0 int32
	var bl, c1, c2, bm, ac, c3, bn, c4, bo, ad, bp, d, aL, c5, D, c6 int32
	var c7, c8, c9, da, K, db, dc, dd, de, df, bq, br, bs, aM, ae, dg int32
	var dh, di, dj, dk, dl, dm, af, dn, do, bt, dp, dq, L, ag, ah, dr int32
	var bu, ds, bv, dt, du, aN, dv, ai, dw, bw, aj, dx, dy, bx, dz, N int32
	var dA, by, bz, aO, aP, dB, dC, dD, bA, dE, bB, dF, aQ, aR, aS, aT int32
	var dG, dH, dI, dJ, dK, dL, O, dM, dN, dO, bC, bD, dP, h, dQ, ak int32
	var dR, aU, dS, dT, dU, dV, dW, P, dX, dY, dZ, d0, Q, f, bE, bF int32
	var d1, d2, d3, d4, d5, d6, d7, al, d8, d9, bG, ea, am, E, eb, bH int32
	var bI, ec, ed, an, ee, ef, R, eg, eh, bJ, ei, ao, ej, bK, bL, bM int32
	var ek, el, bN, bO, em, aV, en, eo, aW, aX, aY, ep, eq, er, es, et int32
	var eu, S, ev, ew, ex, ey, ez, bP, aZ, ap, eA, bQ, T, bR, bS, a0 int32
	var eB, aq, ar, eC, eD, eE, eF, eG, U, s, t, eH, a1, eI, eJ, eK int32
	var eL, eM, as, eN, eO, eP, eQ, at, a2, bT, bU, eR, eS, eT, eU, eV int32
	var eW, eX, bV, eY, eZ, e0, a3, a4, e1, bW, e2, e3, bX, e4, e5, e6 int32
	var e7, e8, e9, fa, au, fb, fc, fd, bY, fe, V, ff, a5, fg, fh, fi int32
	var fj, fk, av, fl, fm, fn, fo, aw, a6, bZ, b0, fp, fq, fr, fs, ft int32
	var fu, fv, b1, fw, fx, fy, a7, a8, fz, b2, fA, fB, b3, fC, fD, fE int32
	var fF, fG, fH, fI, ax, fJ, fK, fL, b4, fM, B, fN, b5, fO, fP, fQ int32
	var fR, fS, b6, fT, fU, ay, b7, fV, fW, fX, fY, fZ, f0, f1, b8, f2 int32
	var f3, az, aA, f4, b9, f5, f6, ca, f7, f8, f9, ga, gb, gc, gd, cb int32
	var ge, gf, gg, cc, gh, aB, gi, gj, gk, cd, gl, aC, gm, gn, gp, gq int32
	var gr, gs, ce, gt, gu, aD, aE, gv, gw, gx, gy, gz, gA, gB, cf, gC int32
	var gD, gE, cg, gF, gG, gH, gI, gJ, gK, gL, ch, gM, gN, gO, gP, gQ int32
	var a9, ci, cj, ck, cl, cm, gR, F, W, X, Y, Z, aa, gS, gT, gU int32
	var cn, co, cp, cq, cr, cs, gV, ct, gW, gX, gY, gZ, g0, g1, g2, cu int32
	var g3, g4, g5, g6, g7, g8, g9, cv, ha, hb, ba, hc, cw, cx, hd, he int32
	var hf, hg, hh, hi, hj, cy, hk, hl, hm, hn, ho, hp, hq, i, j, k int32
	var l, n, o, p, hr, hs, ht, hu, hv, hw, y, hx, hy, hz int32
	var hA, u, hB, bb, hC, hD, aF, hE, bc, bd, be, v, hF, hG, aG, cz int64
	var cA, ab, cB, q int64
	z = 0
	cC = m.G1
	if cC == 2 {
		goto k
	}
	g = l0
	bf = z
	bg = z
	G = z
	H = z
	u = 0
	I = z
	r = z
l:
	cO = m.G1
	if cO == 2 {
		goto m
	}
	e = z
n:
	cV = m.G1
	if cV == 0 {
		goto o
	}
	C = bf
	c = bg
p:
	cX = m.G1
	if cX == 0 {
		goto q
	}
	aH = C
	A = G
	x = H
r:
	cZ = m.G1
	if cZ == 0 {
		goto s
	}
	aJ = aH
	aK = I
t:
	c0 = m.G1
	bl = 0
	if base.B2i32(c0 == bl)|base.B2i32(e == bl) != 0 {
		goto u
	}
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	bm = aJ
	ac = aK
x:
	c3 = m.G1
	if c3 == 0 {
		goto y
	}
	d = g
	aL = bm
z:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	h = ac
B:
	dQ = m.G1
	if dQ != 0 {
		goto C
	}
	ak = c + 16
D:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
F:
	ez = m.G1
	if ez == 0 {
		goto G
	}
	aZ = ak
	ap = A
	be = u
H:
	eA = m.G1
	if ap != 0 {
		goto I
	}
	bQ = 1
J:
	if bQ != 0 {
		goto K
	}
	cj = aZ
	ck = ap
	cl = x
	cA = be
	cm = r
L:
	gR = m.G1
	if gR == 0 {
		goto M
	}
	F = d
	W = cj
	X = ck
	Y = cl
	ab = cA
	Z = h
	aa = cm
c:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(e == 9) != 0 {
		goto N
	}
O:
	gU = m.G1
	if gU == 0 {
		goto P
	}
	cn = F
	co = W
	cp = X
	cq = Y
	cB = ab
	cr = Z
	cs = aa
Q:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 10) != 0 {
		goto R
	}
S:
	hq = m.G1
	if hq == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 36
	cG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(w)))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+16))
	hA = *(*int64)(unsafe.Add(a, uint32(w)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(w)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g = cH
	bf = cN
	bg = cI
	G = cJ
	H = cK
	u = hA
	I = cL
	r = cM
	goto l
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = p
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(y)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = o
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 36
	m.StepsLeft = b
	return 0
m:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	e = cU
	goto n
o:
	cW = m.G0
	bh = cW - 32
	m.G0 = bh
	C = base.B2i32(g == 0)
	c = bh
	goto p
q:
	if C != 0 {
		F = g
		W = C
		X = G
		Y = H
		ab = u
		Z = I
		aa = r
		goto c
	}
	if g&3 != 0 {
		F = g
		W = C
		X = G
		Y = H
		ab = u
		Z = I
		aa = r
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if cY&31 != 12 {
		F = g
		W = C
		X = G
		Y = H
		ab = u
		Z = I
		aa = r
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bj = bi & -2
	aH = bj
	A = bj
	x = bi
	goto r
s:
	J = aH
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = base.B2i32(J == 25612580)
	if J == 25612580 {
		bm = J
		ac = bk
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if aI != 0 {
		J = aI
		goto U
	}
	aJ = aI
	aK = bk
	goto t
u:
	m.StepsLeft = b - 1
	Fn5091(m, A, 25612580)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = g
		j = aJ
		k = A
		l = x
		q = u
		n = aK
		o = r
		p = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bn = g + 20
	if x&1 != 0 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = c4
W:
	ad = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = base.B2i32(ad == 0)
	if ad == 0 {
		cn = ad
		co = bp
		cp = A
		cq = x
		cB = u
		cr = ac
		cs = r
		goto Q
	}
	d = ad
	aL = bp
	goto z
V:
	bo = bn
	goto W
A:
	D = 0
	c6 = m.G1
	if c6 == 2 {
		goto X
	}
	bq = D
	br = D
	bs = D
	aM = D
	ae = D
Y:
	dg = m.G1
	if dg == 2 {
		goto Z
	}
	af = D
aa:
	dn = m.G1
	if dn == 0 {
		goto ab
	}
	L = bq
	ag = br
	ah = bs
ac:
	dr = m.G1
	if ag != 0 {
		goto ad
	}
	bu = 1
ae:
	if bu != 0 {
		goto af
	}
	ai = L
ag:
	dw = m.G1
	if dw == 0 {
		goto ah
	}
	aj = ag
ai:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(af == 1) != 0 {
		goto aj
	}
	N = ai
ak:
	dA = m.G1
	if dA == 0 {
		goto al
	}
	aO = aj
	aP = ae
am:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(af == 2) != 0 {
		goto an
	}
	bA = aM
ao:
	dE = m.G1
	if dE == 0 {
		goto ap
	}
aq:
	bB = N
ar:
	dF = m.G1
	if dF == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bD = 1
	dP = m.G1
	if dP == bD {
		i = d
		j = aL
		k = A
		l = x
		q = u
		n = ac
		o = r
		p = bD
		goto a
	}
	h = bC
	goto B
X:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	de = *(*int32)(unsafe.Add(a, uint32(K)+16))
	df = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bq = db
	br = df
	bs = dc
	aM = de
	ae = dd
	goto Y
d:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aT
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aM
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	bC = 0
	goto g
Z:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	af = dm
	goto aa
ab:
	do = m.G0
	bt = do - 16
	m.G0 = bt
	dp = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dq = Fn5770(m, 24)
	a = m.M
	b = m.StepsLeft
	L = dp
	ag = base.B2i32(dq == 0)
	ah = bt
	goto ac
ad:
	bu = dr
	goto ae
af:
	ds = m.G1
	bv = 0
	if base.B2i32(ds == bv)|base.B2i32(af == bv) != 0 {
		goto at
	}
	aN = L
au:
	dv = m.G1
	if dv == 0 {
		bB = aN
		goto ar
	}
	ai = aN
	goto ag
at:
	m.StepsLeft = b - 1
	dt = Fn5617(m, L, 8199, 24)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aQ = L
		aR = ag
		aS = ae
		aT = 0
		goto d
	}
	aN = dt
	goto au
ah:
	m.StepsLeft = b - 1
	bw = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bw
	aj = bw
	goto ai
aj:
	m.StepsLeft = b - 1
	dy = Fn5616(m, aj, ai, 7, 24)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dz = m.G1
	if dz == bx {
		aQ = ai
		aR = aj
		aS = ae
		aT = bx
		goto d
	}
	N = dy
	goto ak
al:
	by = N + 20
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = N + 12
	*(*int64)(unsafe.Add(a, uint32(bz))) = 0
	aO = by
	aP = bz
	goto am
an:
	m.StepsLeft = b - 1
	dC = Fn5714(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aQ = N
		aR = aO
		aS = aP
		aT = 2
		goto d
	}
	bA = dC
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	*(*int32)(unsafe.Add(a, uint32(aO))) = bA
	goto aq
as:
	m.G0 = ah + 16
	bC = bB
	goto g
C:
	ak = aL
	goto D
E:
	aU = 0
	dS = m.G1
	if dS == 2 {
		goto av
	}
	Q = ak
	f = d
	bE = aU
	bF = aU
	bb = 0
aw:
	d1 = m.G1
	if d1 == 2 {
		goto ax
	}
	al = aU
ay:
	d8 = m.G1
	if d8 == 0 {
		goto az
	}
	am = bE
	E = bF
aA:
	eb = m.G1
	bH = 0
	if base.B2i32(eb == bH)|base.B2i32(al == bH) != 0 {
		goto aB
	}
	aF = bb
aC:
	ed = m.G1
	if ed != 0 {
		goto aD
	}
	an = base.B2i32(aF < 0)
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	R = an
aG:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(al == 1) != 0 {
		goto aH
	}
	ao = E
aI:
	ej = m.G1
	bK = 0
	if base.B2i32(ej == bK)&base.B2i32(bK <= ao) != 0 {
		bN = R
		bO = ao
		goto aJ
	}
	bL = R
	bM = ao
aK:
	ek = m.G1
	if ek == 0 {
		goto aL
	}
	bN = bL
	bO = bM
aJ:
	em = m.G1
	if em == 0 {
		goto aM
	}
aN:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(al == 2) != 0 {
		goto aO
	}
b:
	ey = m.G1
	if ey == 1 {
		i = d
		j = ak
		k = A
		l = x
		q = u
		n = h
		o = r
		p = 2
		goto a
	}
	goto F
av:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 24
	dW = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	dY = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hB = *(*int64)(unsafe.Add(a, uint32(P)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = dX
	f = d0
	bE = dY
	bF = dZ
	bb = hB
	goto aw
e:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = aY
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aX
	*(*int64)(unsafe.Add(a, uint32(S)+16)) = bc
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 24
	goto b
ax:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	al = d7
	goto ay
az:
	if f != 0 {
		bG = f + 44
		base.MemoryFill(m, bG, int32(0), int32(1024))
		ea = *(*int32)(unsafe.Add(a, uint32(f)+4))
		am = ea
		E = bG
		goto aA
	}
	m.StepsLeft = b - 1
	d9 = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d9))) = 28
	hC = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(Q))) = hC
	goto b
aB:
	bI = 0
	m.StepsLeft = b - 1
	hD = Fn12452(m, am, 0, bI)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		aW = am
		aX = E
		bc = bb
		aY = bI
		goto e
	}
	aF = hD
	goto aC
aD:
	an = am
	goto aE
aF:
	if an != 0 {
		bL = an
		bM = E
		goto aK
	}
	ef = *(*int32)(unsafe.Add(a, uint32(f)+4))
	R = ef
	goto aG
aH:
	m.StepsLeft = b - 1
	eh = Fn12455(m, R, E, 1024)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	ei = m.G1
	if ei == bJ {
		aW = R
		aX = E
		bc = aF
		aY = bJ
		goto e
	}
	ao = eh
	goto aI
aL:
	hE = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(Q))) = hE
	el = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = el | 2
	goto b
aM:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = aV
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aV
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn258(m, Q, f)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		aW = bN
		aX = bO
		bc = aF
		aY = 2
		goto e
	}
	goto b
G:
	bd = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bd
	bP = base.I32_wrap_i64(bd)
	aZ = bP
	ap = base.B2i32(bP == 0)
	be = bd
	goto H
I:
	bQ = eA
	goto J
K:
	T = aZ
	bR = ap
	bS = x
	v = be
	a0 = r
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = m.G1
	if eB == 0 {
		goto aQ
	}
	aq = bR
	ar = bS
aR:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 3) != 0 {
		goto aS
	}
aT:
	eE = m.G1
	if eE == 0 {
		goto aU
	}
	U = aq
	s = ar
	t = a0
aV:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 4) != 0 {
		goto aW
	}
	V = T
aX:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 5) != 0 {
		goto aY
	}
	B = U
aZ:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(e == 6) != 0 {
		goto a0
	}
	aB = V
a1:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(e == 7) != 0 {
		goto a2
	}
	cd = aB
a3:
	gl = m.G1
	if gl != 0 {
		goto a4
	}
	aC = c + 16
a5:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(e == 8) != 0 {
		goto a6
	}
a7:
	gQ = m.G1
	if gQ == 0 {
		goto a8
	}
	ci = aC
	cz = v
a9:
	cj = ci
	ck = B
	cl = s
	cA = cz
	cm = t
	goto L
aQ:
	hF = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = hF
	aq = c + 16
	ar = c + 8
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn253(m, aq, d, ar)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = d
		j = T
		k = aq
		l = ar
		q = v
		n = h
		o = a0
		p = 3
		goto a
	}
	goto aT
aU:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = eG
	s = eF
	t = base.I32_wrap_i64(int64(uint64(v) >> 32))
	goto aV
aW:
	a1 = 0
	eI = m.G1
	if eI == 2 {
		goto ba
	}
	at = T
	a2 = t
	bT = a1
	bU = a1
bb:
	eR = m.G1
	if eR == 2 {
		goto bc
	}
	bV = a1
bd:
	eY = m.G1
	if eY == 0 {
		goto be
	}
	a3 = bT
	a4 = bU
bf:
	e1 = m.G1
	bW = 0
	if base.B2i32(e1 == bW)|base.B2i32(bV == bW) != 0 {
		goto bg
	}
	bX = at
bh:
	e4 = m.G1
	if e4 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fe = m.G1
	if fe == 1 {
		i = d
		j = T
		k = U
		l = s
		q = v
		n = h
		o = t
		p = 4
		goto a
	}
	V = bY
	goto aX
ba:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 16
	eM = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(as)))
	eO = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(as)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = eN
	a2 = eO
	bT = eQ
	bU = eP
	goto bb
bj:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a3
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	bY = 0
	goto h
bc:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bV = eX
	goto bd
be:
	eZ = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	e0 = Fn4594(m)
	a = m.M
	b = m.StepsLeft
	a3 = eZ
	a4 = e0
	goto bf
bg:
	m.StepsLeft = b - 1
	e2 = Fn9489(m, a3, at, a2, a4)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bj
	}
	bX = e2
	goto bh
bi:
	bY = bX
	goto h
aY:
	a5 = 0
	fg = m.G1
	if fg == 2 {
		goto bk
	}
	aw = U
	a6 = s
	bZ = a5
	b0 = a5
bl:
	fp = m.G1
	if fp == 2 {
		goto bm
	}
	b1 = a5
bn:
	fw = m.G1
	if fw == 0 {
		goto bo
	}
	a7 = bZ
	a8 = b0
bp:
	fz = m.G1
	b2 = 0
	if base.B2i32(fz == b2)|base.B2i32(b1 == b2) != 0 {
		goto bq
	}
	b3 = aw
br:
	fC = m.G1
	if fC == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fM = m.G1
	if fM == 1 {
		i = d
		j = V
		k = U
		l = s
		q = v
		n = h
		o = t
		p = 5
		goto a
	}
	B = b4
	goto aZ
bk:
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
	a6 = fm
	bZ = fo
	b0 = fn
	goto bl
bt:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a7
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 16
	b4 = 0
	goto i
bm:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	b1 = fv
	goto bn
bo:
	fx = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	fy = Fn4594(m)
	a = m.M
	b = m.StepsLeft
	a7 = fx
	a8 = fy
	goto bp
bq:
	m.StepsLeft = b - 1
	fA = Fn9489(m, a7, aw, a6, a8)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bt
	}
	b3 = fA
	goto br
bs:
	b4 = b3
	goto i
a0:
	b5 = 0
	fO = m.G1
	if fO == 2 {
		goto bu
	}
	ay = B
	b7 = b5
bv:
	fV = m.G1
	if fV == 2 {
		goto bw
	}
	b8 = b5
bx:
	f2 = m.G1
	if f2 == 0 {
		goto by
	}
	aA = b7
bz:
	f4 = m.G1
	b9 = 0
	if base.B2i32(f4 == b9)|base.B2i32(b8 == b9) != 0 {
		goto bA
	}
	ca = ay
bB:
	f7 = m.G1
	if f7 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gh = m.G1
	if gh == 1 {
		i = d
		j = V
		k = B
		l = s
		q = v
		n = h
		o = t
		p = 6
		goto a
	}
	aB = cc
	goto a1
bu:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(b6)))
	fU = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	ay = fT
	b7 = fU
	goto bv
bD:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = 0
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ay
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = aA
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 8
	cc = 0
	goto j
bw:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	b8 = f1
	goto bx
by:
	f3 = m.G0
	az = f3 - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(az))) = V
	aA = az
	goto bz
bA:
	m.StepsLeft = b - 1
	f5 = Fn3981(m, 2, aA)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bD
	}
	ca = f5
	goto bB
bC:
	m.G0 = aA + 16
	cc = ca
	goto j
a2:
	m.StepsLeft = b - 1
	gj = Fn3999(m, h, aB)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		i = d
		j = aB
		k = B
		l = s
		q = v
		n = h
		o = t
		p = 7
		goto a
	}
	cd = gj
	goto a3
a4:
	aC = cd
	goto a5
a6:
	gn = m.G1
	if gn == 2 {
		goto bE
	}
	aD = aC
	aE = d
bF:
	gv = m.G1
	if gv == 2 {
		goto bG
	}
	cf = 0
bH:
	gC = m.G1
	if gC|aE == 0 {
		goto bI
	}
	gE = m.G1
	cg = 0
	if base.B2i32(gE == cg)|base.B2i32(cf == cg) != 0 {
		goto bJ
	}
f:
	gP = m.G1
	if gP == 1 {
		i = d
		j = aC
		k = B
		l = s
		q = v
		n = h
		o = t
		p = 8
		goto a
	}
	goto a7
bE:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(ce)))
	gu = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aD = gt
	aE = gu
	goto bF
bK:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = 0
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aD
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aE
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	goto f
bG:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	cf = gB
	goto bH
bI:
	m.StepsLeft = b - 1
	gD = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gD))) = 28
	hG = *(*int64)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aD))) = hG
	goto f
bJ:
	m.StepsLeft = b - 1
	Fn258(m, aD, aE)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		goto bK
	}
	goto f
a8:
	aG = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aG
	a9 = base.I32_wrap_i64(aG)
	if a9 != 0 {
		T = a9
		bR = B
		bS = s
		v = aG
		a0 = t
		goto aP
	}
	ci = a9
	cz = aG
	goto a9
M:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
N:
	m.StepsLeft = b - 1
	Fn5092(m, F, 25237887)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		i = F
		j = W
		k = X
		l = Y
		q = ab
		n = Z
		o = aa
		p = 9
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ct = 0
	gW = m.G1
	if gW == 2 {
		goto bL
	}
	cu = ct
bM:
	g3 = m.G1
	if g3 == 2 {
		goto bN
	}
	cv = ct
bO:
	ha = m.G1
	if ha == 0 {
		goto bP
	}
	ba = cu
bQ:
	hc = m.G1
	cw = 0
	if base.B2i32(hc == cw)|base.B2i32(cv == cw) != 0 {
		goto bR
	}
bS:
	he = m.G1
	if he == 0 {
		goto bT
	}
bU:
	hp = m.G1
	if hp == 1 {
		i = cn
		j = co
		k = cp
		l = cq
		q = cB
		n = cr
		o = cs
		p = 10
		goto a
	}
	goto S
bL:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	cu = g2
	goto bM
bV:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = cx
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + cy
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = ba
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + cy
	goto bU
bN:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cv = g9
	goto bO
bP:
	hb = *(*int32)(unsafe.Add(a, _consts[3]))
	ba = hb
	goto bQ
bR:
	cx = 0
	m.StepsLeft = b - 1
	Fn5051(m, ba, 25269815, cx)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto bV
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn642(m *base.Module, l0 int32, l1 int32) int32 {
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
	bZ = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bZ
	dd = *(*int32)(unsafe.Add(a, uint32(bZ+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+8)))
	m.G0 = a7 + bY
	df = *(*int32)(unsafe.Add(a, _consts[5]))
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
	dz = Fn5096(m, ae, 27870656)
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
	dF = Fn10004(m, b6, af, G+12)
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
	ca = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = ca
	dU = *(*int32)(unsafe.Add(a, uint32(ca+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+8)))
	m.G0 = bc + b9
	dW = *(*int32)(unsafe.Add(a, _consts[5]))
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
	ej = Fn5096(m, d, 27870656)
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
	eo = Fn10007(m, i, I)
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
	er = Fn9999(m, 0)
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
	ew = Fn10005(m, al, I, h)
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
	Fn5194(m, N, 25196398, 0)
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
	e6 = Fn7448(m, aw, ay)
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
	fb = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = fb
	aB = j + 16
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5051(m, aA, 25367619, aB)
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
	fg = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = fg
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5051(m, aC, 25367672, y)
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
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 25172147
	fw = *(*int32)(unsafe.Add(a, _consts[7]))
	aD = fw
	aE = t + 16
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5051(m, aD, 25208644, aE)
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
	cs = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = cs
	fD = *(*int32)(unsafe.Add(a, uint32(cs+28)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+8)))
	m.G0 = bu + cr
	fF = *(*int32)(unsafe.Add(a, _consts[5]))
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
	fZ = Fn5096(m, aI, 27870656)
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
	f5 = Fn10004(m, cy, aJ, Q+12)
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
	cC = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = cC
	gk = *(*int32)(unsafe.Add(a, uint32(cC+28)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+8)))
	m.G0 = bz + cB
	gm = *(*int32)(unsafe.Add(a, _consts[5]))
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
	gK = Fn5096(m, e, 27870656)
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
	gP = Fn10007(m, l, S)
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
	gS = Fn9999(m, 0)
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
	gX = Fn10005(m, aP, S, k)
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
	Fn5194(m, W, 25196398, 0)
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
	hx = Fn7448(m, aY, a0)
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
	hC = *(*int32)(unsafe.Add(a, _consts[6]))
	a2 = hC
	a3 = n + 16
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5051(m, a2, 25367619, a3)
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
	hH = *(*int32)(unsafe.Add(a, _consts[6]))
	a4 = hH
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn5051(m, a4, 25367672, C)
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
	*(*int32)(unsafe.Add(a, uint32(t))) = 25171991
	hX = *(*int32)(unsafe.Add(a, _consts[7]))
	bQ = hX
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5051(m, bQ, 25208644, t)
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
func Fn1080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aS = Fn1440(m, b)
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
	z = Fn12706(m, 1)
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
	a1 = Fn1440(m, b)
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
	a9 = Fn12706(m, L)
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
	a8 = Fn12712(m, J, L)
	a = m.M
	d = m.StepsLeft
	n = a8
	goto M
A:
	al = 0
	m.StepsLeft = d - 1
	bg = Fn1075(m, b, c, al, al)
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
	S = Fn12706(m, an)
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
func Fn1142(m *base.Module, l0 int32) {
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
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if R != 0 {
		E = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aP = Fn5790(m, 32)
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
	aT = Fn5790(m, 16)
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
	aX = Fn5714(m, 8, 4)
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
	a1 = Fn5790(m, 16)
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
	a5 = Fn5714(m, 8, Z)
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
	ba = Fn5790(m, 16)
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
	be = Fn5714(m, 8, 4)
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
	Fn7772(m, d, y, 25356322, 694)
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
	Fn7772(m, d, B, 25356341, 15437)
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
	O = 25236431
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
	Fn5079(m, O, C)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5082(m)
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
func Fn1288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	al = Fn5629(m, F, 16)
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
	ao = Fn5629(m, u, u)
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
	at = Fn7381(m, w, 65, 28, 4)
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
	aI = Fn7381(m, x, 43, 36, 4)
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
	aP = Fn7381(m, y, 66, 36, K)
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
func Fn1445(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25169237
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bJ
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25369749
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25173957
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
	aN = Fn12706(m, H)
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
	aM = Fn12712(m, F, H)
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
	aY = Fn12706(m, N)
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
	aX = Fn12712(m, p, N)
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
	bo = Fn12706(m, T)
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
	bn = Fn12712(m, r, T)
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
func Fn1446(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 25169237
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25369749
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
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25173808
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
	aN = Fn12706(m, H)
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
	aM = Fn12712(m, F, H)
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
	aY = Fn12706(m, N)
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
	aX = Fn12712(m, p, N)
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
	bp = Fn12706(m, U)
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
	bo = Fn12712(m, r, U)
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
func Fn1590(m *base.Module, l0 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	D = bz
	E = bF
	aq = bE
	ar = bA
	F = bB
	t = bC
	u = bD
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
	n = 25743852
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
	Fn5091(m, J, n)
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
	Fn5092(m, g, au)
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
	cv = *(*int32)(unsafe.Add(a, _consts[10]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[11]))
	if cx == k {
		q = e
		V = k
		z = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[12]))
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
	cR = Fn4576(m, P)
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
		cX = *(*int32)(unsafe.Add(a, _consts[13]))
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
	S = Fn4583(m, y)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(S+12)))
	if cV != 1 {
		U = S
		goto i
	}
	m.StepsLeft = b - 1
	cW = Fn4573(m, S)
	a = m.M
	b = m.StepsLeft
	if cW != 0 {
		U = S
		goto i
	}
	goto aI
az:
	m.StepsLeft = b - 1
	Fn5051(m, T, 25186925, 0)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[14]))
	az = c3
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5051(m, az, 25205918, x)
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
	ds = Fn1611(m, c, 16, ae)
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
	dw = *(*int32)(unsafe.Add(a, _consts[15]))
	aJ = dw
	goto M
N:
	m.StepsLeft = b - 1
	Fn5051(m, aJ, 25186602, 0)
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
func Fn1776(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn1770(m, l0)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[16]))) = J
	if l1 == 4 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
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
	Fn1799(m, l0, Y, bb-q, 0)
	a = m.M
	e = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bc
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(k)+28))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if Z == 16 {
		goto j
	}
	if Z < 8 {
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae + 1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(ae+bh))) = uint8(bi)
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = uint16(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	af = bk - 8
l:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18]))) = af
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
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = s + l
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(s+an))) = uint8(n)
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = t + l
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
	*(*uint8)(unsafe.Add(a, uint32(t+ao))) = uint8(n)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17]))) = u + l
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[21])))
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
	au = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[17])))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[22])))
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
	Fn1799(m, l0, y, w-o, 0)
	a = m.M
	e = m.StepsLeft
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ax
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(i)+28))
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if z == 16 {
		goto t
	}
	if z < 8 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(E+aC))) = uint8(aD)
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint16(aE)
	aF = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	F = aF - 8
v:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))) = F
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
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(A+ay))) = uint8(az)
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + B
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(C+aA))) = uint8(aB)
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[19]))) = uint16(D)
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
	Fn1799(m, l0, K, aQ-p, 1)
	a = m.M
	e = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = aR
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(j)+28))
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	if L == 16 {
		goto C
	}
	if L < 8 {
		goto D
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R + 1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(R+aW))) = uint8(aX)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint16(aY)
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	S = aZ - 8
E:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = S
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
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(N+aS))) = uint8(aT)
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P + O
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(P+aU))) = uint8(aV)
	Q = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint16(Q)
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
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
	*(*uint8)(unsafe.Add(a, uint32(aa+bd))) = uint8(be)
	ac = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ac + ab
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(ac+bf))) = uint8(bg)
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = uint16(ad)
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
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aU = 28480392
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
		bF = *(*int32)(unsafe.Add(a, _consts[26]))
		s = bF
		goto q
	}
	as = *(*int32)(unsafe.Add(a, _consts[23]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ax
	V = ax
	W = U
	goto av
aw:
	az = 0
	m.StepsLeft = b - 1
	b0 = Fn10863(m, V, T, u, az)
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
	aC = 28480376
aB:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ce
	cf = *(*int32)(unsafe.Add(a, _consts[27]))
	w = cf
	goto u
aA:
	aC = 28480384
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
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aG
	ab = aG
	ac = aa
	goto aH
aI:
	aI = 0
	m.StepsLeft = b - 1
	cA = Fn10863(m, ab, Z, y, aI)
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
	cO = *(*int32)(unsafe.Add(a, _consts[28]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aP
	ag = aP
	ah = af
	goto aR
aS:
	aR = 0
	m.StepsLeft = b - 1
	c9 = Fn10863(m, ag, ae, C, aR)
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
	aj = 28480400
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
	ds = *(*int32)(unsafe.Add(a, _consts[24]))
	H = ds
	goto I
J:
	m.StepsLeft = b - 1
	du = Fn5989(m, k, H)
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
	dP = Fn7448(m, K, aW)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[25]))
	L = d6
	goto V
W:
	m.StepsLeft = b - 1
	d8 = Fn5989(m, k, L)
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
	et = Fn7448(m, N, a6)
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
	eJ = *(*int32)(unsafe.Add(a, _consts[29]))
	P = eJ
	goto ai
aj:
	m.StepsLeft = b - 1
	eL = Fn5989(m, k, P)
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
	e5 = Fn7448(m, Q, bg)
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
func Fn1992(m *base.Module, l0 int32, l1 int32) int32 {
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
	bn = *(*int32)(unsafe.Add(a, _consts[30]))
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
	bE = Fn10658(m, H, U, 2)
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
	at = 27706116
am:
	A = base.B2i32(c == 0)
	k = at
	goto q
al:
	at = 27706052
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
	Fn5091(m, I, k)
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
	ci = Fn7637(m, o, 5, 25250524, 3377)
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
	Fn1975(m, d, g)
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
	Fn1977(m, d, 0, e, aQ)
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
	Fn5092(m, c, S)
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
	cW = *(*int32)(unsafe.Add(a, _consts[15]))
	aj = cW
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5051(m, aj, 25186695, 0)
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
func Fn2243(m *base.Module, l0 int32) int32 {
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
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cy = Fn5770(m, 24)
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
	cB = Fn5617(m, O, 8199, 24)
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
	a5 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = a5
	ak = a5
	goto at
au:
	m.StepsLeft = b - 1
	cG = Fn5616(m, ak, aj, 7, 24)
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
	cK = Fn5714(m, 0, 4)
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
	cZ = Fn2229(m, L)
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
	dj = *(*int32)(unsafe.Add(a, _consts[31]))
	am = dj
	goto aL
aM:
	m.StepsLeft = b - 1
	dl = Fn5617(m, am, 8, 40)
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
	dB = *(*int32)(unsafe.Add(a, _consts[32]))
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
	dE = Fn9962(m, 25195691, 7)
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
	*(*int32)(unsafe.Add(a, _consts[32])) = aL
	goto aT
G:
	bl = 0
	m.StepsLeft = b - 1
	dI = Fn10850(m, L, E, bl, bl)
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
	dR = Fn3999(m, d, f)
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
	bG = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bG
	aP = bG
	aQ = aO
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn10161(m, aP)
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
	eo = Fn2229(m, L)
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
	eu = Fn4009(m, K, c)
	a = m.M
	b = m.StepsLeft
	ap = et
	U = eu
	goto aa
ab:
	m.StepsLeft = b - 1
	ew = Fn6005(m, f, ap, U)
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
	Fn5081(m, 25280735, bN)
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
	eV = Fn5095(m, W)
	a = m.M
	b = m.StepsLeft
	aW = eV
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5094(m, W, aW, aU)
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
func Fn2512(m *base.Module, l0 int32, l1 int64) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, n, aI, aJ, aK, aL, aM, aN, i, O, ad int32
	var P, ae, y, aO, aP, aQ, aR, aS, aT, aU, j, aV, af, ag, Q, h int32
	var aW, D, aX, ah, aY, aZ, R, a0, a1, a2, A, c, a3, ai, E, F int32
	var a4, a5, aj, a6, e, a7, G, a8, S, ak, B, b, g, a9, ba, bb int32
	var z, bc, bd, be, bf, bg, bh, al, am, H, bi, bj, bk, T, bl, bm int32
	var I, bn, bo, J, bp, bq, br, U, bs, bt, bu, bv, bw, an, ao, ap int32
	var bx, by, C, bz, bA, bB, aq, V, ar, bC, as, bD, at, k, o, l int32
	var p, bE, W, bF, bG, bH, bI, bJ, au, bK, bL, f, K, bM, bN, bO int32
	var bP, bQ, bR, bS, av, bT, bU, L, aw, bV, bW, ax, N, bX, ay, bY int32
	var X, Y, Z, bZ, az, b0, b1, aA, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var aB, ca, cb, cc, aa, cd, aC, ab, ce, q, r, s, t, u, v, cf int32
	var cg, ch, ci, cj, ck, w, cl, cm, cn int32
	var co, ac int64
	_, _ = bt, bv
	x = 0
	aD = m.G1
	if aD == 2 {
		goto g
	}
	i = l0
	ac = l1
	O = x
	ad = x
	P = x
	ae = x
	y = x
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	j = x
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	Q = ad
	h = ae
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	D = Q
n:
	aX = m.G1
	ah = 0
	if base.B2i32(aX == ah)|base.B2i32(j == ah) != 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		ab = D
		goto d
	}
	R = D
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	A = O
	c = P
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	E = A
	F = R
u:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	e = i
w:
	a7 = m.G1
	if a7 != 0 {
		goto x
	}
	G = base.B2i32(e == 0)
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	B = G
	b = F
	g = y
A:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	bb = m.G1
	if bb == 0 {
		goto D
	}
	z = B
E:
	bc = m.G1
	if bc == 0 {
		goto F
	}
	H = z
G:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 3) != 0 {
		goto H
	}
I:
	bk = m.G1
	if bk == 0 {
		k = e
		o = H
		l = b
		p = g
		goto b
	}
	T = H
e:
	bl = m.G1
	if bl == 0 {
		goto J
	}
	I = T
K:
	bn = m.G1
	if bn == 0 {
		goto L
	}
	J = I
M:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	U = J
O:
	bs = m.G1
	if bs == 0 {
		goto P
	}
	ao = U
Q:
	ap = ao
R:
	bx = m.G1
	if bx == 0 {
		goto S
	}
	C = ap
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(j == 5) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		k = e
		o = C
		l = b
		p = g
		goto b
	}
	aq = C
	V = b
	ar = g
W:
	bC = m.G1
	if bC == 0 {
		goto X
	}
	at = e
Y:
	k = at
	o = aq
	l = V
	p = ar
b:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(j == 6) != 0 {
		goto Z
	}
	aC = l
aa:
	ab = aC
d:
	ce = m.G1
	if ce == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 32
	aH = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+28))
	co = *(*int64)(unsafe.Add(a, uint32(n)+4))
	i = aI
	ac = co
	O = aJ
	ad = aK
	P = aL
	ae = aM
	y = aN
	goto h
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = v
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 32
	m.StepsLeft = d
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	j = aU
	goto j
k:
	af = m.G0
	ag = af - 32
	m.G0 = ag
	Q = af
	h = ag
	goto l
m:
	if i != 0 {
		R = Q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25337577
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 108295
	*(*int32)(unsafe.Add(a, uint32(h))) = 25261385
	D = 21
	goto n
o:
	m.StepsLeft = d - 1
	Fn2251(m, 21, 25303156, h)
	a = m.M
	d = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		q = i
		r = O
		s = D
		t = P
		u = y
		v = 0
		goto a
	}
	goto p
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = a2
	c = a1
	goto s
t:
	if A != 0 {
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(A)+36)) = ai
		E = h + 28
		F = ai
		goto u
	}
	k = 4
	o = A
	l = R
	p = y
	goto b
v:
	m.StepsLeft = d - 1
	a5 = Fn2487(m, i, ac, E)
	a = m.M
	d = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		q = i
		r = E
		s = F
		t = c
		u = y
		v = aj
		goto a
	}
	e = a5
	goto w
x:
	G = E
	goto y
z:
	if G != 0 {
		aq = G
		V = F
		ar = y
		goto W
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	if S != 0 {
		goto ac
	}
	ak = 0
ad:
	B = ak
	b = S
	g = h + 16
	goto A
ac:
	ak = 25208644
	goto ad
B:
	m.StepsLeft = d - 1
	Fn2341(m, c, e, B, g)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		q = e
		r = B
		s = b
		t = c
		u = g
		v = 2
		goto a
	}
	goto C
D:
	if b == 0 {
		k = e
		o = B
		l = b
		p = g
		goto b
	}
	z = base.B2i32(c == 0)
	goto E
F:
	if z != 0 {
		T = z
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(bd) <= uint32(b) {
		goto ae
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(be) <= uint32(b) {
		goto af
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(b) < uint32(bg)) {
		bh = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = bh
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = b
		k = e
		o = z
		l = b
		p = g
		goto b
	}
ae:
	al = *(*int32)(unsafe.Add(a, uint32(c)+552))
	am = base.B2i32(al == 0)
	if al == 0 {
		T = am
		goto e
	}
	H = am
	goto G
af:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = b
	k = e
	o = z
	l = b
	p = g
	goto b
H:
	m.StepsLeft = d - 1
	Fn2257(m, c, b)
	a = m.M
	d = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		q = e
		r = H
		s = b
		t = c
		u = g
		v = 3
		goto a
	}
	goto I
J:
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	I = base.B2i32(bm == 0)
	goto K
L:
	if I != 0 {
		ap = I
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
	J = bo
	goto M
N:
	m.StepsLeft = d - 1
	bq = m.T0[J].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	d = m.StepsLeft
	br = m.G1
	if br == 1 {
		q = e
		r = J
		s = b
		t = c
		u = g
		v = 4
		goto a
	}
	U = bq
	goto O
P:
	bt = 28480744
	bu = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bu - U
	bv = 28480780
	bw = *(*int32)(unsafe.Add(a, _consts[36]))
	an = bw - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = an
	ao = an
	goto Q
S:
	by = *(*int32)(unsafe.Add(a, _consts[37]))
	C = by
	goto T
U:
	m.StepsLeft = d - 1
	m.T0[C].(func(*base.Module, int32))(m, b)
	a = m.M
	d = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		q = e
		r = C
		s = b
		t = c
		u = g
		v = 5
		goto a
	}
	goto V
X:
	as = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bD == as {
		ab = V
		goto d
	}
	at = as
	goto Y
Z:
	W = 0
	bF = m.G1
	if bF == 2 {
		goto ag
	}
	f = c
	K = k
ah:
	bM = m.G1
	if bM == 2 {
		goto ai
	}
	av = W
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	L = W
	aw = W
al:
	bV = m.G1
	if bV == 0 {
		goto am
	}
	Z = K
an:
	bZ = m.G1
	az = 0
	if base.B2i32(bZ == az)|base.B2i32(av == az) != 0 {
		goto ao
	}
ap:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	aA = Z
ar:
	b2 = m.G1
	if b2 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cd = m.G1
	if cd == 1 {
		q = k
		r = o
		s = l
		t = c
		u = p
		v = 6
		goto a
	}
	aC = aa
	goto aa
ag:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	bL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f = bK
	K = bL
	goto ah
at:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = f
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = Z
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 8
	aa = 0
	goto c
ai:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	av = bS
	goto aj
ak:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	L = bU
	aw = base.B2i32(K == 3082)
	goto al
am:
	if aw|L&255 == 0 {
		aA = K
		goto ar
	}
	bW = base.B2i32(L&255 == 0)
	if L&255 == 0 {
		Y = bW
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if ax != 0 {
		Y = ax
		goto f
	}
	N = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = N
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(N)
	bX = *(*int32)(unsafe.Add(a, uint32(f)+328))
	ay = bX - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = ay
	if ay == N {
		goto au
	}
	X = N
av:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(X)
	Y = X
f:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	Z = Y
	goto an
au:
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	X = bY
	goto av
ao:
	m.StepsLeft = d - 1
	Fn2334(m, f, 7)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto at
	}
	goto ap
aq:
	aa = 7
	goto c
as:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aa = aA & b3
	goto c
ab:
	m.G0 = h + 32
	m.StepsLeft = d
	return ab
}
func Fn2628(m *base.Module, l0 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	aJ = base.B2i32(w <= 0)
	if w <= 0 {
		i = aJ
		j = t
		d = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[39]))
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
	*(*int32)(unsafe.Add(a, _consts[38])) = q
	aM = *(*int32)(unsafe.Add(a, uint32(f+q<<2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if q != 0 {
		i = g
		j = q
		d = f
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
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
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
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
	aU = 28480744
	ab = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = ab - N
	aV = 28480780
	aW = *(*int32)(unsafe.Add(a, _consts[36]))
	ac = aW - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = ac
	ad = ac
	ae = ab
	goto r
t:
	aY = *(*int32)(unsafe.Add(a, _consts[37]))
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
	*(*int32)(unsafe.Add(a, _consts[39])) = 0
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
	a6 = *(*int32)(unsafe.Add(a, _consts[33]))
	k = Q
	D = base.B2i32(a6 == 0)
	goto E
F:
	if D != 0 {
		am = D
		goto L
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bd = 28480744
	be = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = be - R
	bf = 28480780
	bg = *(*int32)(unsafe.Add(a, _consts[36]))
	ak = bg - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = ak
	al = ak
	goto K
M:
	bi = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bm = *(*int32)(unsafe.Add(a, _consts[33]))
	H = base.B2i32(bm == 0)
	goto R
S:
	if H != 0 {
		ap = H
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, _consts[34]))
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
	bt = 28480744
	bu = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = bu - T
	bv = 28480780
	bw = *(*int32)(unsafe.Add(a, _consts[36]))
	an = bw - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = an
	ao = an
	goto X
Z:
	by = *(*int32)(unsafe.Add(a, _consts[37]))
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
func Fn2682(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var l, R, S, T, U, V, h, W, X, Y, Z, aa, ab, c, o, s int32
	var t, u, v, ac, ad, ae, af, ag, ah, ai, w, aj, ak, d, al, f int32
	var am, b, e, p, an, x, ao, ap, q, r, aq, y, ar, as, n, at int32
	var z, au, av, A, B, aw, ax, C, D, ay, az, E, F, aA, aB, G int32
	var H, aC, aD, aE, I, i, J, j, aF, aG, aH, aI, aJ, aK, k, aL int32
	var aM, aN int32
	var aO, aP, aQ, aR, aS, aT, K, L, N, O, P, Q, aU, aV, aW, aX int64
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int64
	var be, bf, bg, bh int64
	l = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	c = l0
	o = l1
	s = l
	t = l
	u = l
	v = l
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	w = l
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	b = s
	e = t
	p = u
h:
	an = m.G1
	if an == 0 {
		goto i
	}
	q = p
	r = v
j:
	aq = m.G1
	y = 0
	if base.B2i32(aq == y)|base.B2i32(w == y) != 0 {
		goto k
	}
b:
	as = m.G1
	if as == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+20))
	c = W
	o = X
	s = Y
	t = ab
	u = Z
	v = aa
	goto d
m:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = e
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 24
	m.StepsLeft = g
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	w = ai
	goto f
g:
	ak = m.G0
	d = ak - 96
	m.G0 = d
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = *(*int32)(unsafe.Add(a, uint32(al)))
	aO = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = aT
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	b = d
	e = f
	p = base.B2i32(am == 2)
	goto h
i:
	if p != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	q = x
	r = ap
	goto j
k:
	m.StepsLeft = g - 1
	m.T0[r].(func(*base.Module, int32))(m, q)
	a = m.M
	g = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		goto m
	}
	goto b
l:
	K = *(*int64)(unsafe.Add(a, uint32(e)+88))
	*(*int64)(unsafe.Add(a, uint32(b+40))) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)+80))
	*(*int64)(unsafe.Add(a, uint32(b+32))) = L
	N = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	n = 1
	aU = *(*int64)(unsafe.Add(a, uint32(b+88)))
	aV = *(*int64)(unsafe.Add(a, uint32(b+80)))
	aW = *(*int64)(unsafe.Add(a, uint32(b+72)))
	aX = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	aZ = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if aU^K|(aV^L)|(aW^N|(aX^O)|(aY^Q|(aZ^P))) != 0 {
		j = n
		goto a
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b)+60)))
	if at == 0 {
		j = n
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+48))
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	A = av + z
	B = au + (z + A)
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = B + (ax + A)
	D = aw + (B + C)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	az = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = D + (az + C)
	F = ay + (D + E)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = F + (aB + E)
	H = aA + (F + G)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H != aC {
		j = n
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD != H+(aE+G) {
		j = n
		goto a
	}
	I = 0
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	a2 = *(*int64)(unsafe.Add(a, uint32(c+60)))
	a3 = *(*int64)(unsafe.Add(a, uint32(b+56)))
	a4 = *(*int64)(unsafe.Add(a, uint32(c+68)))
	a5 = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	a6 = *(*int64)(unsafe.Add(a, uint32(c+76)))
	a7 = *(*int64)(unsafe.Add(a, uint32(b+72)))
	a8 = *(*int64)(unsafe.Add(a, uint32(c+84)))
	a9 = *(*int64)(unsafe.Add(a, uint32(b+80)))
	ba = *(*int64)(unsafe.Add(a, uint32(c+92)))
	bb = *(*int64)(unsafe.Add(a, uint32(b+88)))
	if a0^a1|(a2^a3)|(a4^a5|(a6^a7))|(a8^a9|(ba^bb)) == 0 {
		j = I
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	i = c + 52
	bc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bg
	bh = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = bh
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c)+66)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = (J | J<<16) & 130560
	j = I
a:
	m.G0 = b + 96
	m.StepsLeft = g
	return j
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, Z, aa, ab, ac, ad, n, ae, af, ag, ah, ai, h, u, v, I int32
	var J, aj, ak, al, am, an, ao, ap, f, aq, K, o, d, ar, L, as int32
	var N, at, au, w, av, O, P, aw, ax, x, ay, az, y, aA, aB, Q int32
	var aC, i, aD, aE, aF, p, aG, aH, aI, e, aJ, aK, z, aL, aM, aN int32
	var E, aO, aP, aQ, F, aR, aS, aT, q, aU, R, A, aV, aW, B, aX int32
	var aY, aZ, C, a0, c, G, a1, S, a2, T, a3, U, H, r, s, a4 int32
	var a5, a6, a7, j, k, l, a8, a9, ba, bb, bc, bd, t, be, bf, bg int32
	var V, W, X, Y, g, bh int64
	_, _ = aP, aS
	D = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	h = l0
	u = l1
	v = l2
	I = D
	J = D
f:
	aj = m.G1
	if aj == 2 {
		goto g
	}
	f = D
h:
	aq = m.G1
	if aq == 0 {
		goto i
	}
	o = I
	d = J
j:
	ar = m.G1
	if d != 0 {
		goto k
	}
	L = 1
l:
	if L != 0 {
		goto m
	}
	P = o
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	x = P
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	y = x
r:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	i = y
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	p = d
v:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	e = i
x:
	aJ = m.G1
	if aJ == 0 {
		goto y
	}
	z = p
z:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	E = z
B:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	R = e
	A = E
D:
	aV = m.G1
	if aV == 0 {
		goto E
	}
	B = R
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	C = B
H:
	a0 = m.G1
	if a0|C == 0 {
		r = C
		s = A
		goto b
	}
	c = C
	G = A
d:
	a1 = m.G1
	if a1 == 0 {
		goto I
	}
	r = c
	s = G
b:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
K:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 20
	ad = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = ae
	u = ai
	v = af
	I = ag
	J = ah
	goto f
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = l
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	m.StepsLeft = b
	return 0
g:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	f = ap
	goto h
i:
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	o = K
	d = base.B2i32(K == 0)
	goto j
k:
	L = ar
	goto l
m:
	as = m.G1
	N = 0
	if base.B2i32(as == N)|base.B2i32(f == N) != 0 {
		goto O
	}
	w = o
P:
	av = m.G1
	if w != 0 {
		goto Q
	}
	O = 1
R:
	if O == 0 {
		r = w
		s = d
		goto b
	}
	P = w
	goto n
O:
	m.StepsLeft = b - 1
	at = m.T0[o].(func(*base.Module, int32) int32)(m, 100)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		j = o
		k = d
		l = 0
		goto a
	}
	w = at
	goto P
Q:
	O = av
	goto R
o:
	ax = *(*int32)(unsafe.Add(a, _consts[33]))
	x = base.B2i32(ax == 0)
	goto p
q:
	if x != 0 {
		R = x
		A = d
		goto D
	}
	az = *(*int32)(unsafe.Add(a, _consts[41]))
	y = az
	goto r
s:
	m.StepsLeft = b - 1
	aB = m.T0[y].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aC = m.G1
	if aC == Q {
		j = y
		k = d
		l = Q
		goto a
	}
	i = aB
	goto t
u:
	aE = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aE) <= 63 {
		goto S
	}
T:
	V = *(*int64)(unsafe.Add(a, _consts[43]))
	if V <= 0 {
		goto c
	}
	W = base.I64_extend_i32_s(i)
	X = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if V-W <= X {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
c:
	aF = *(*int32)(unsafe.Add(a, _consts[45]))
	p = aF
	goto v
S:
	*(*int32)(unsafe.Add(a, _consts[42])) = 64
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
	Y = *(*int64)(unsafe.Add(a, _consts[46]))
	if Y == 0 {
		goto c
	}
	if X < Y-W {
		goto c
	}
	r = i
	s = d
	goto b
w:
	m.StepsLeft = b - 1
	aH = m.T0[p].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		j = i
		k = p
		l = 2
		goto a
	}
	e = aH
	goto x
y:
	if e == 0 {
		r = e
		s = p
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, _consts[34]))
	z = aK
	goto z
A:
	m.StepsLeft = b - 1
	aM = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		j = e
		k = z
		l = 3
		goto a
	}
	E = aM
	goto B
C:
	aP = 28480744
	aQ = *(*int32)(unsafe.Add(a, _consts[35]))
	F = aQ + E
	*(*int32)(unsafe.Add(a, _consts[35])) = F
	aR = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(aR) < uint32(F) {
		goto V
	}
W:
	aS = 28480780
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
	q = aT + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = q
	aU = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(q) <= uint32(aU) {
		c = e
		G = q
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = q
	c = e
	G = q
	goto d
V:
	*(*int32)(unsafe.Add(a, _consts[47])) = F
	goto W
E:
	aW = *(*int32)(unsafe.Add(a, _consts[45]))
	B = aW
	goto F
G:
	m.StepsLeft = b - 1
	aY = m.T0[B].(func(*base.Module, int32) int32)(m, 64)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		j = B
		k = A
		l = 4
		goto a
	}
	C = aY
	goto H
I:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = a2 + 9
	a3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	U = base.I32_div_s(a3, int32(2))
	if U < T {
		goto X
	}
	H = U
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = H
	bh = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = bh + base.I64_extend_i32_s(H)
	m.StepsLeft = b
	return 0
X:
	H = T
	goto Y
J:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	Fn2730(m, u)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		j = r
		k = s
		l = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return 7
}
func Fn2831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, aU, i, l int32
	var e, f, an, ao, V, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, b int32
	var W, ap, a4, a5, a6, a7, a8, a9, ba, bb, aq, ar, bc, o, X, c int32
	var B, bd, Y, be, bf, Z, aa, C, D, ab, ac, bg, as, bh, bi, at int32
	var bj, bk, au, j, g, ad, ae, bl, av, aw, E, F, bm, ax, ay, bn int32
	var af, ag, G, ah, ai, bo, bp, az, bq, aA, aB, H, p, br, aj, aC int32
	var ak, q, r, bs, I, aD, bt, J, aE, aF, bu, bv, bw, bx, by, K int32
	var L, N, O, bz, bA, bB, aG, s, al, P, Q, R, S, bC, bD, T int32
	var bE, U, bF, bG, am, bH, bI, bJ, aH, aI, bK, bL, bM, t, u, v int32
	var w, x, y, z, bN, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var bW, bX, bY, bZ int64
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	i = l0
	l = l1
	e = l2
	f = l3
	an = A
	ao = A
	V = A
h:
	aV = m.G1
	if aV == 2 {
		goto i
	}
	n = A
j:
	a2 = m.G1
	if a2 == 0 {
		goto k
	}
	o = i
	X = l
	c = an
	B = ao
l:
	bd = m.G1
	if bd == 0 {
		goto m
	}
	C = o
	D = X
	ab = B
	ac = V
n:
	bg = m.G1
	as = 0
	if base.B2i32(bg == as)|base.B2i32(n == as) != 0 {
		goto o
	}
	at = D
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	au = C
r:
	j = au
	g = at
	ad = ab
	ae = ac
b:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	E = ad
	F = ae
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	G = j
	ah = E
	ai = F
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	aA = G
x:
	aB = ah
	H = ai
	p = aA
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	aC = aB
A:
	ak = p
	q = aC
	r = H
c:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	J = ak
	aE = q
	aF = r
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	K = e
	L = f
	N = aE
	O = aF
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aG = J
G:
	s = aG
	al = g
	P = K
	Q = L
	R = N
	S = O
d:
	bC = m.G1
	if bC == 0 {
		goto H
	}
	T = al
I:
	bE = m.G1
	if bE == 0 {
		goto J
	}
	U = T
K:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	am = U
N:
	bH = m.G1
	bI = m.G1
	if bI != 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = base.B2i32(bJ == 0)
P:
	if aH != 0 {
		goto Q
	}
	aI = 1
R:
	if aI != 0 {
		goto S
	}
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = aO
	l = aU
	e = aP
	f = aQ
	an = aR
	ao = aS
	V = aT
	goto h
a:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 28
	m.StepsLeft = d
	return 0
i:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto j
k:
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = W
	ap = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ap
	bW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bX
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+17)))
	if a5&32 == W {
		goto V
	}
W:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a8
	bY = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bZ
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+17)))
	if a9&32 == 0 {
		goto X
	}
Y:
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	ar = 514
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	o = bc
	X = base.B2i32(aq&ar != ar)
	c = b
	B = aq
	goto l
V:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+56)))
	a7 = a6&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(a7)
	goto W
X:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	bb = ba&36863 | 16384
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(bb)
	goto Y
m:
	if X != 0 {
		Z = V
		goto e
	}
	Y = o & 255
	be = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	if Y != be {
		Z = Y
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	j = o
	g = bf
	ad = B
	ae = Y
	goto b
e:
	aa = B & 1
	if aa != 0 {
		j = o
		g = 0
		ad = aa
		ae = Z
		goto b
	}
	C = o & 255
	D = c + 40
	ab = aa
	ac = Z
	goto n
o:
	m.StepsLeft = d - 1
	bh = Fn2275(m, D, C)
	a = m.M
	d = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		t = C
		u = D
		v = e
		w = f
		x = ab
		y = ac
		z = 0
		goto a
	}
	at = bh
	goto p
q:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	au = bk
	goto r
s:
	av = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aw = 514
	E = av
	F = base.B2i32(av&aw != aw)
	goto t
u:
	if F != 0 {
		af = F
		goto f
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ay = base.B2i32(ax != j&255)
	if ax != j&255 {
		af = ay
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aB = E
	H = ay
	p = bn
	goto y
f:
	ag = E & 1
	if ag != 0 {
		ak = j
		q = ag
		r = af
		goto c
	}
	G = j & 255
	ah = ag
	ai = af
	goto v
w:
	m.StepsLeft = d - 1
	bp = Fn2275(m, c, G)
	a = m.M
	d = m.StepsLeft
	az = 1
	bq = m.G1
	if bq == az {
		t = G
		u = g
		v = e
		w = f
		x = ah
		y = ai
		z = az
		goto a
	}
	aA = bp
	goto x
z:
	aj = base.B2i32(g == 0)
	if g == 0 {
		ak = p
		q = aj
		r = H
		goto c
	}
	if p != 0 {
		J = p
		aE = aj
		aF = H
		goto C
	}
	aC = aj
	goto A
B:
	I = 0
	aD = base.B2i32(f == I)
	if f == I {
		s = I
		al = aD
		P = e
		Q = f
		R = q
		S = r
		goto d
	}
	bt = 7
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bt)
	s = I
	al = aD
	P = e
	Q = f
	R = q
	S = r
	goto d
D:
	bv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = by
	L = bv
	N = bw
	O = bx
	goto E
F:
	m.StepsLeft = d - 1
	bA = m.T0[K].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, L, N, g, O, J)
	a = m.M
	d = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		t = J
		u = g
		v = K
		w = L
		x = N
		y = O
		z = 2
		goto a
	}
	aG = bA
	goto G
H:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+64))
	T = base.B2i32(bD == 0)
	goto I
J:
	if T != 0 {
		am = T
		goto N
	}
	U = c + 40
	goto K
L:
	m.StepsLeft = d - 1
	Fn2399(m, U)
	a = m.M
	d = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		t = s
		u = U
		v = P
		w = Q
		x = R
		y = S
		z = 3
		goto a
	}
	goto M
O:
	aH = am
	goto P
Q:
	aI = bH
	goto R
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
aa:
	goto T
Z:
	m.StepsLeft = d - 1
	Fn2399(m, c)
	a = m.M
	d = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		t = s
		u = am
		v = P
		w = Q
		x = R
		y = S
		z = 4
		goto a
	}
	goto aa
U:
	m.G0 = c + 80
	m.StepsLeft = d
	return s
}
func Fn2907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, ab, ac, ad, ae, l, af, ag, ah, ai, aj, g, z, d, A, r int32
	var ak, al, am, an, ao, ap, aq, e, ar, K, as, at, s, au, n, av int32
	var L, aw, ax, N, ay, B, az, O, aA, aB, t, aC, aD, u, aE, aF int32
	var aG, k, aH, aI, aJ, o, aK, aL, aM, f, aN, aO, v, aP, aQ, aR int32
	var C, aS, aT, aU, D, aV, aW, aX, p, aY, P, E, aZ, a0, w, a1 int32
	var a2, a3, Q, x, F, a4, R, G, H, a5, S, I, T, a6, c, y int32
	var a7, a8, a9, ba, bb, U, bc, J, bd, h, i, j, be, bf, bg, bh int32
	var bi, bj, q, bk, bl, bm int32
	var V, W, X, Y, Z int64
	_, _, _ = aT, aW, a9
	aa = m.G1
	if aa == 2 {
		goto e
	}
	g = l0
	z = l1
	d = l2
	A = l3
	r = l4
f:
	ak = m.G1
	if ak == 2 {
		goto g
	}
	e = 0
h:
	ar = m.G1
	K = 0
	if base.B2i32(ar == K)|base.B2i32(e == K) != 0 {
		goto i
	}
	s = z
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	n = s
l:
	av = m.G1
	if n != 0 {
		goto m
	}
	L = 1
n:
	if L != 0 {
		goto o
	}
	O = n
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	t = O
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	u = t
t:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	k = u
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	o = d
x:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	f = k
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	v = o
B:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
	C = v
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	P = f
	E = C
F:
	aZ = m.G1
	if aZ == 0 {
		goto G
	}
	w = P
H:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	Q = w
J:
	x = Q
	F = E
K:
	a4 = m.G1
	if x != 0 {
		goto L
	}
	R = 1
M:
	if R == 0 {
		c = x
		y = F
		goto b
	}
	G = x
	H = F
d:
	a5 = m.G1
	if a5 == 0 {
		goto N
	}
	S = G
O:
	I = S
	T = H
P:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	c = I
	y = T
b:
	a7 = m.G1
	if a7 == 0 {
		goto R
	}
S:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	g = af
	z = ag
	d = ah
	A = ai
	r = aj
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = j
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = r
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e = aq
	goto h
i:
	m.StepsLeft = b - 1
	as = Fn2520(m, g, 25361439)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		h = z
		i = d
		j = 0
		goto a
	}
	s = as
	goto j
k:
	if s != 0 {
		I = s
		T = d
		goto P
	}
	n = base.B2i32(g == 0)
	goto l
m:
	L = av
	goto n
o:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto W
	}
	B = n
X:
	az = m.G1
	if az == 0 {
		x = B
		F = d
		goto K
	}
	O = B
	goto p
W:
	m.StepsLeft = b - 1
	ax = Fn2282(m, g, 20)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		h = n
		i = d
		j = N
		goto a
	}
	B = ax
	goto X
q:
	aB = *(*int32)(unsafe.Add(a, _consts[33]))
	t = base.B2i32(aB == 0)
	goto r
s:
	if t != 0 {
		P = t
		E = d
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, _consts[41]))
	u = aD
	goto t
u:
	m.StepsLeft = b - 1
	aF = m.T0[u].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		h = u
		i = d
		j = 2
		goto a
	}
	k = aF
	goto v
w:
	aI = *(*int32)(unsafe.Add(a, _consts[42]))
	if uint32(aI) <= 19 {
		goto Y
	}
Z:
	V = *(*int64)(unsafe.Add(a, _consts[43]))
	if V <= 0 {
		goto c
	}
	W = base.I64_extend_i32_s(k)
	X = int64(*(*uint32)(unsafe.Add(a, _consts[35])))
	if V-W <= X {
		goto aa
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = 0
c:
	aJ = *(*int32)(unsafe.Add(a, _consts[45]))
	o = aJ
	goto x
Y:
	*(*int32)(unsafe.Add(a, _consts[42])) = 20
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[44])) = 1
	Y = *(*int64)(unsafe.Add(a, _consts[46]))
	if Y == 0 {
		goto c
	}
	if X < Y-W {
		goto c
	}
	G = k
	H = d
	goto d
y:
	m.StepsLeft = b - 1
	aL = m.T0[o].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		h = k
		i = o
		j = 3
		goto a
	}
	f = aL
	goto z
A:
	if f == 0 {
		G = f
		H = o
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, _consts[34]))
	v = aO
	goto B
C:
	m.StepsLeft = b - 1
	aQ = m.T0[v].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		h = f
		i = v
		j = 4
		goto a
	}
	C = aQ
	goto D
E:
	aT = 28480744
	aU = *(*int32)(unsafe.Add(a, _consts[35]))
	D = aU + C
	*(*int32)(unsafe.Add(a, _consts[35])) = D
	aV = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(aV) < uint32(D) {
		goto ab
	}
ac:
	aW = 28480780
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	p = aX + 1
	*(*int32)(unsafe.Add(a, _consts[36])) = p
	aY = *(*int32)(unsafe.Add(a, _consts[48]))
	if uint32(p) <= uint32(aY) {
		c = f
		y = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = p
	c = f
	y = p
	goto b
ab:
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	goto ac
G:
	a0 = *(*int32)(unsafe.Add(a, _consts[45]))
	w = a0
	goto H
I:
	m.StepsLeft = b - 1
	a2 = m.T0[w].(func(*base.Module, int32) int32)(m, 20)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = w
		i = E
		j = 5
		goto a
	}
	Q = a2
	goto J
L:
	R = a4
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	S = 7
	goto O
Q:
	m.StepsLeft = b
	return I
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(c))) = Z
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	goto S
T:
	m.StepsLeft = b - 1
	a9 = Fn2526(m, g, 2, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		h = c
		i = y
		j = 6
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if bc == 98 {
		goto ad
	}
	J = 1
ae:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(J)
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(U+J)+4)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(base.B2i32(bd == 116))
	m.StepsLeft = b
	return 0
ad:
	J = 2
	goto ae
}
func Fn2965(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aX, aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, a7, a8, a9, d int32
	var f, P, af, j, ag, k, l, ba, bb, bc, bd, be, bf, bg, r, bh int32
	var ah, bi, v, n, bj, Q, R, bk, ai, S, bl, bm, T, bn, aj, w int32
	var bo, bp, s, bq, ak, br, al, am, U, bs, bt, an, bu, x, bv, bw int32
	var ao, ap, b, y, bx, z, by, aq, bz, ar, as, at, A, g, o, au int32
	var av, aw, bA, bB, ax, bC, bD, ay, az, bE, t, p, u, bF, aA, bG int32
	var aB, bH, bI, V, bJ, W, bK, aC, q, aD, aE, aF, aG, aH, X, bL int32
	var aI, B, bM, bN, bO, bP, bQ, bR, aJ, C, aK, aL, aM, aN, aO, aP int32
	var Y, D, Z, aa, ab, ac, bS, bT, aQ, bU, E, aR, aS, bV, aT, ad int32
	var bW, bX, aU, bY, ae, bZ, aV, b0, F, G, H, I, J, K, L, N int32
	var O, b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	var aW int64
	i = 0
	aX = m.G1
	if aX == 2 {
		goto f
	}
	d = l0
	f = l1
	P = i
	af = i
	j = i
	ag = i
	k = i
	l = i
g:
	ba = m.G1
	if ba == 2 {
		goto h
	}
	r = i
i:
	bh = m.G1
	if bh == 0 {
		goto j
	}
	v = af
	n = ag
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	R = v
m:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(r == ai) != 0 {
		goto n
	}
	T = R
o:
	bn = m.G1
	if T != 0 {
		goto p
	}
	aj = 1
q:
	if aj == 0 {
		goto b
	}
	w = T
c:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	s = P
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	U = w
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	x = s
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ao = d
y:
	ap = ao
	b = x
	y = U
z:
	bx = m.G1
	if bx != 0 {
		goto A
	}
	z = base.B2i32(f == 7)
B:
	by = m.G1
	if by == 0 {
		goto C
	}
	as = z
	at = f
	A = l
D:
	g = as
	o = at
	au = y
	av = j
	aw = k
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = m.G1
	if bA == 0 {
		goto F
	}
	t = au
	p = av
	u = aw
G:
	bF = m.G1
	if u != 0 {
		goto H
	}
	aA = 1
I:
	if aA != 0 {
		goto J
	}
	W = t
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aE = p
	aF = u
M:
	aG = W
	aH = aE
	X = aF
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	aM = g
	aN = o
	aO = aG
	aP = aH
P:
	Y = aM
	D = aN
	Z = aO
	aa = aP
	ab = X
	ac = A
d:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	E = aQ
	aR = base.B2i32(aQ < bU)
R:
	if aR != 0 {
		goto S
	}
	aS = 1
T:
	if aS != 0 {
		goto U
	}
	ae = E
V:
	bZ = m.G1
	if bZ == 0 {
		goto W
	}
b:
	m.StepsLeft = c
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = a2
	f = a9
	P = a3
	af = a4
	j = a5
	ag = a6
	k = a7
	l = a8
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = O
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = N
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 32
	m.StepsLeft = c
	return
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	r = bg
	goto i
j:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+388))
	v = base.B2i32(bi == 0)
	n = ah
	goto k
l:
	if v != 0 {
		w = v
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+201)))
	if Q != 0 {
		w = Q
		goto c
	}
	R = Q
	goto m
n:
	S = 0
	m.StepsLeft = c - 1
	bl = Fn3063(m, d, 22, 25315158, S, S)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		G = d
		H = f
		I = P
		J = R
		K = j
		L = k
		N = l
		O = S
		goto a
	}
	T = bl
	goto o
p:
	aj = bn
	goto q
r:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	s = bp
	goto s
t:
	if s != 0 {
		ap = d
		b = s
		y = w
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if ak == 0 {
		goto X
	}
	am = ak
Y:
	U = am
	goto u
X:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(d)+27)))
	al = br | 128
	*(*uint16)(unsafe.Add(a, uint32(d)+27)) = uint16(al)
	am = al
	goto Y
v:
	m.StepsLeft = c - 1
	bt = Fn2482(m, d)
	a = m.M
	c = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		G = d
		H = f
		I = s
		J = U
		K = j
		L = k
		N = l
		O = an
		goto a
	}
	x = bt
	goto w
x:
	bw = base.B2i32(x == 0)
	if x == 0 {
		goto b
	}
	ao = bw
	goto y
A:
	z = ap
	goto B
C:
	if z != 0 {
		Y = z
		D = f
		Z = y
		aa = j
		ab = k
		ac = l
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bz = base.B2i32(aq <= 0)
	if aq <= 0 {
		Y = bz
		D = f
		Z = y
		aa = j
		ab = k
		ac = l
		goto d
	}
	if f == 9 {
		goto Z
	}
	ar = 1
aa:
	as = 0
	at = 4
	A = ar
	goto D
Z:
	ar = 2
	goto aa
F:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(bB+o)))
	if ax != 0 {
		goto ab
	}
ac:
	ay = A
ad:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	t = ay
	p = az
	u = base.B2i32(az < bE)
	goto G
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+24)))
	if bD&1 != 0 {
		ay = 0
		goto ad
	}
	goto ac
H:
	aA = bF
	goto I
J:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 2) != 0 {
		goto ae
	}
	V = t
af:
	bJ = m.G1
	if bJ == 0 {
		aG = V
		aH = p
		X = u
		goto N
	}
	W = V
	goto K
ae:
	aB = 2
	m.StepsLeft = c - 1
	bH = Fn2497(m, b, aB, g, t, 0)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		G = g
		H = o
		I = b
		J = t
		K = p
		L = u
		N = A
		O = aB
		goto a
	}
	V = bH
	goto af
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p + 1
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q = aC + p*20
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	aE = q
	aF = aC
	goto M
O:
	aI = 1
	B = aI << (uint(g) % 32)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = int32(int64(B) | int64(bM))
	if g == aI {
		goto e
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+o)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+9)))
	if bQ == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = int32(int64(B) | int64(bR))
e:
	aJ = o + 16
	C = g + 1
	aK = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aL = base.B2i32(C < aK)
	if C < aK {
		g = C
		o = aJ
		au = aL
		av = B
		aw = X
		goto E
	}
	aM = C
	aN = aJ
	aO = aL
	aP = B
	goto P
Q:
	E = Y
	aR = D
	goto R
S:
	aS = bS
	goto T
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 3) != 0 {
		goto ag
	}
	aU = E
ah:
	bY = m.G1
	if bY == 0 {
		goto ai
	}
	ae = aU
	goto V
ag:
	aT = 1
	ad = 0
	m.StepsLeft = c - 1
	bW = Fn2497(m, b, aT, ad, ad, ad)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == aT {
		G = E
		H = D
		I = b
		J = Z
		K = aa
		L = ab
		N = ac
		O = 3
		goto a
	}
	aU = bW
	goto ah
ai:
	m.StepsLeft = c
	return
W:
	aV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae + aV
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = b0 + ae*20
	aW = 0
	*(*int64)(unsafe.Add(a, uint32(F)+1)) = aW
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(F)+9)) = aW
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 0
	goto b
}
func Fn3273(m *base.Module, l0 int32, l1 int32) {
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
	at = 28481140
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[49]))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(az)+uint32(_consts[49]))))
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
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[49]))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+uint32(_consts[49]))))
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
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[49]))))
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
func Fn3346(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aK, aL, aM, aN, aO, i, aP, aQ, aR, aS, aT, aU, aV, aW, I int32
	var d, Z, aa, ab, ac, ad, J, aX, aY, aZ, a0, a1, a2, a3, o, a4 int32
	var a5, ae, a6, af, j, K, t, a7, C, a8, L, a9, ag, ba, ah, N int32
	var ai, O, bb, aj, bc, ak, bd, f, k, P, u, Q, be, al, am, bf int32
	var bg, bh, bi, bj, an, bk, p, bl, bm, bn, bo, bp, bq, br, R, bs int32
	var bt, ao, ap, bu, aq, bv, bw, S, bx, T, by, bz, ar, bA, as, D int32
	var bB, at, au, av, bC, bD, bE, bF, bG, bH, aw, bI, bJ, bK, ax, bL int32
	var e, bM, E, bN, F, bO, ay, bP, q, bQ, bR, bS, az, aA, bT, bU int32
	var bV, bW, bX, bY, bZ, c, b0, aB, b1, b2, b3, G, b4, aC, b5, b6 int32
	var b7, b8, b9, U, ca, cb, cc, H, v, V, cd, ce, cf, cg, ch, ci int32
	var cj, W, ck, aD, cl, cm, g, cn, co, aE, cp, cq, cr, cs, aF, aG int32
	var ct, cu, cv, cw, cx, cy, X, cz, cA, cB, Y, cC, aH, cD, r, cE int32
	var cF, cG, aI, h, cH, w, x, y, z, A, cI, cJ, cK, cL, cM, cN int32
	var l, cO, cP, cQ int32
	var cR, B, s, aJ int64
	n = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	I = l0
	d = l1
	Z = n
	aa = n
	ab = n
	ac = n
	ad = n
	J = n
j:
	aX = m.G1
	if aX == 2 {
		goto k
	}
	o = n
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	j = Z
	K = aa
	t = ad
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	f = I
	k = j
	P = K
	u = ab
	Q = ac
p:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(o == al) != 0 {
		goto q
	}
	e = P
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	E = Q
t:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
	q = E
v:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto w
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+40))
	az = base.B2i32(bS == 0)
x:
	if az != 0 {
		goto y
	}
	aA = 1
z:
	if aA != 0 {
		goto A
	}
B:
	bW = m.G1
	if bW == 0 {
		goto C
	}
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	c = k
F:
	b0 = m.G1
	if b0 == 0 {
		goto G
	}
	G = f
H:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 4) != 0 {
		goto I
	}
	aH = G
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aI = c
L:
	h = aI
a:
	cH = m.G1
	if cH == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 32
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	I = aP
	d = aW
	Z = aQ
	aa = aR
	ab = aS
	ac = aT
	ad = aU
	J = aV
	goto j
b:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = A
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = J
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 32
	m.StepsLeft = b
	return 0
k:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	o = a3
	goto l
m:
	a5 = m.G0
	ae = a5 - 16
	m.G0 = ae
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	af = 0
	j = af
	K = base.B2i32(a6 == af)
	t = ae
	goto n
o:
	if K != 0 {
		h = j
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if C == 0 {
		h = j
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if a8&32 != 0 {
		h = j
		goto a
	}
	L = d
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch a9 - 136 {
	case 0, 3:
		goto O
	default:
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(C)+20)))
	if ba != 0 {
		h = j
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)))
	N = C + ah<<4 - 8
	ai = ah + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = ai - 1
	if O <= 0 {
		h = j
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	aj = N - 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+5)))
	if bc&2 == 0 {
		N = aj
		ai = O
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	f = ak
	k = 2
	P = aj
	u = bd
	Q = O
	goto p
Q:
	h = j
	goto a
O:
	ag = *(*int32)(unsafe.Add(a, uint32(L)+44))
	if ag != 0 {
		L = ag
		goto N
	}
	goto Q
q:
	am = 0
	bf = m.G1
	if bf == 2 {
		goto R
	}
	p = u
	B = 68
S:
	bl = m.G1
	if bl == 2 {
		goto T
	}
	R = am
U:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto V
	}
	ao = base.B2i32(p == 0)
W:
	if ao != 0 {
		goto X
	}
	ap = 1
Y:
	if ap != 0 {
		goto Z
	}
	T = p
aa:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(R == 1) != 0 {
		goto ab
	}
	as = T
ac:
	D = as
ad:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bL = m.G1
	if bL == 1 {
		w = f
		x = k
		y = P
		z = Q
		A = 0
		goto b
	}
	e = ax
	goto r
R:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	cR = *(*int64)(unsafe.Add(a, uint32(an)+4))
	p = bk
	B = cR
	goto S
e:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = av
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	*(*int64)(unsafe.Add(a, uint32(aw)+4)) = B
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 12
	ax = 0
	goto d
T:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	R = br
	goto U
V:
	ao = am
	goto W
X:
	ap = bs
	goto Y
Z:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(R == aq) != 0 {
		goto af
	}
	S = p
ag:
	bx = m.G1
	if bx == 0 {
		D = S
		goto ad
	}
	T = S
	goto aa
af:
	m.StepsLeft = b - 1
	bv = Fn2282(m, p, B)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		au = p
		av = 0
		goto e
	}
	S = bv
	goto ag
ab:
	m.StepsLeft = b - 1
	bz = Fn2266(m, B)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bA = m.G1
	if bA == ar {
		au = T
		av = ar
		goto e
	}
	as = bz
	goto ac
ae:
	if D == 0 {
		goto f
	}
	at = base.I32_wrap_i64(B)
	if at == 0 {
		goto f
	}
	base.MemoryFill(m, D, int32(0), at)
f:
	ax = D
	goto d
s:
	if e == 0 {
		h = k
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 0
	E = t + 8
	goto t
u:
	F = 0
	m.StepsLeft = b - 1
	bO = Fn2987(m, f, F, F, F, E, e, F)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bP = m.G1
	if bP == ay {
		w = f
		x = k
		y = e
		z = E
		A = ay
		goto b
	}
	q = bO
	goto v
w:
	az = J
	goto x
y:
	aA = bQ
	goto z
A:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto ah
	}
ai:
	bV = m.G1
	if bV == 0 {
		h = k
		goto a
	}
	goto B
ah:
	m.StepsLeft = b - 1
	Fn2846(m, u, q)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		w = f
		x = k
		y = e
		z = q
		A = 2
		goto b
	}
	goto ai
C:
	base.MemoryCopy(m, e, d, int32(68))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	goto D
E:
	m.StepsLeft = b - 1
	bY = Fn2282(m, u, 53)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		w = f
		x = k
		y = e
		z = q
		A = 3
		goto b
	}
	c = bY
	goto F
G:
	if c != 0 {
		goto aj
	}
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	G = b3
	goto H
aj:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aB
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(aB)
	b1 = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(b1)
	b2 = 180
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	goto ak
I:
	aC = 0
	b5 = m.G1
	if b5 == 2 {
		goto al
	}
	H = G
	v = c
	V = aC
am:
	cd = m.G1
	if cd == 2 {
		goto an
	}
	W = aC
ao:
	ck = m.G1
	aD = 0
	if base.B2i32(ck == aD)|base.B2i32(W == aD) != 0 {
		goto ap
	}
	g = V
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
as:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(W == 1) != 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
aw:
	cr = m.G1
	if cr == 0 {
		goto ax
	}
g:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cC = m.G1
	if cC == 1 {
		w = G
		x = c
		y = e
		z = q
		A = 4
		goto b
	}
	aH = Y
	goto J
al:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(U)))
	cb = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	H = ca
	v = cc
	V = cb
	goto am
h:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aF
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	Y = 0
	goto c
an:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	W = cj
	goto ao
ap:
	m.StepsLeft = b - 1
	cl = Fn2282(m, H, 72)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aF = V
		aG = 0
		goto h
	}
	g = cl
	goto aq
ar:
	if g != 0 {
		goto aw
	}
	if v == 0 {
		goto g
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn2258(m, H, v)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cp = m.G1
	if cp == aE {
		aF = g
		aG = aE
		goto h
	}
	goto au
av:
	Y = g
	goto c
ax:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	goto g
ay:
	Y = g
	goto c
K:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = aJ
	r = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = aJ
	cE = 139
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(cE)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = r
	cF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(cF)+48)) = e
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cG&-65794 | 65536
	aI = r
	goto L
M:
	m.G0 = t + 16
	m.StepsLeft = b
	return h
}
func Fn3494(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF&63)+uint32(_consts[50]))))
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
	cb = Fn2275(m, L, N)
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
	Fn2331(m, n)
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
	c4 = Fn2275(m, e, a7)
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
	Fn2331(m, y)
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
	Fn2331(m, q)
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
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ba = Fn2262(m)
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
	Fn2271(m, x, 25208503, p)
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
	bD = Fn2282(m, u, R)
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
	bH = Fn2266(m, R)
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
	Fn2278(m, d)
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
	cb = Fn2313(m, J, e, -1, 129, aE, K, aE)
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
	ch = Fn2337(m, N)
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
	Fn3729(m, f, 25208644, c)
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
	cn = *(*int32)(unsafe.Add(a, _consts[33]))
	P = base.B2i32(cn == 0)
	goto S
T:
	if P != 0 {
		aH = P
		goto Z
	}
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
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
	cu = 28480744
	cv = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, _consts[35])) = cv - ae
	cw = 28480780
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	aF = cx - 1
	*(*int32)(unsafe.Add(a, _consts[36])) = aF
	aG = aF
	goto Y
aa:
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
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
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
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
	br = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	S = br & 4
	if S != 0 {
		e = S
		goto a
	}
	T = S
	goto v
w:
	m.StepsLeft = c - 1
	bt = Fn9633(m, d, b)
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
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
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
	bS = Fn7421(m, t, A)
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
	bX = Fn7422(m, h)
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
	Fn4471(m, ac, A, 25239975)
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
	cx = Fn10883(m, G, aj, ak, al, aL)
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
	cN = Fn4204(m, n, d, I)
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
	cU = *(*int32)(unsafe.Add(a, _consts[52]))
	K = cU
	goto Q
R:
	m.StepsLeft = c - 1
	Fn5051(m, K, 25289833, 0)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[53]))
	L = cZ
	goto W
X:
	m.StepsLeft = c - 1
	Fn5051(m, L, 25176187, 0)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[52]))
	at = c4
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn5051(m, at, 25289833, 0)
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
func Fn4124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bf = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bf
	cE = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	bg = Fn10797(m, cE)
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
	cL = Fn11049(m, ab)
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
	br = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = br
	cR = *(*int32)(unsafe.Add(a, uint32(br+8)))
	m.StepsLeft = b - 1
	cS = Fn10797(m, cR)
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
	V = 25288781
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
	de = Fn10992(m)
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
	di = Fn11114(m, af)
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
	dn = Fn5059(m, 0, ag, ah, V, y)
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
	dq = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aC
	dr = *(*int32)(unsafe.Add(a, _consts[56]))
	aD = dq
	aE = dr
	aF = h + 12
	goto aw
ax:
	by = 1
	m.StepsLeft = b - 1
	dt = Fn10969(m, aD, aE, by, aF)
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
	dM = Fn4046(m, aj, o)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[57]))
	ak = d7
	al = bM ^ Y - bM
	goto aG
aH:
	aR = 1
	m.StepsLeft = b - 1
	d9 = Fn4189(m, ak, aR, aR)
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
	eF = Fn10816(m, an, a2, a3)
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
	Fn5225(m, a5)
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
	fe = *(*int32)(unsafe.Add(a, _consts[57]))
	aq = fe
	ar = b9 ^ Z - b9
	goto a7
a8:
	a9 = 1
	m.StepsLeft = b - 1
	fg = Fn4189(m, aq, a9, a9)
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
func Fn4817(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, bY, bZ, b0, b1, b2, i, b3, b4, b5, b6, c, e, aU, aV, b7 int32
	var b8, b9, ca, cb, cc, cd, q, ce, cf, aW, ah, y, cg, ch, aX, aY int32
	var aZ, g, ci, a0, cj, a1, ck, cl, cm, cn, co, a2, cp, N, cq, cr int32
	var cs, ct, cu, cv, cw, ai, cx, a3, cy, cz, cA, a4, a5, cB, a6, cC int32
	var cD, cE, a7, cF, cG, cH, cI, cJ, cK, a8, cL, cM, cN, cO, cP, cQ int32
	var a9, cR, cS, cT, cU, cV, aj, cW, cX, d, ba, cY, cZ, c0, c1, c2 int32
	var c3, c4, r, c5, ak, c6, c7, bb, bc, al, c8, bd, c9, da, be, db int32
	var dc, s, dd, de, bf, df, dg, dh, di, dj, dk, dl, dm, dn, bg, do int32
	var dp, bh, dq, z, A, dr, ds, dt, du, dv, dw, am, dx, dy, dz, bi int32
	var dA, dB, an, dC, bj, ao, dD, O, dE, dF, dG, dH, dI, P, dJ, dK int32
	var dL, bk, bl, bm, dM, dN, dO, dP, dQ, dR, dS, ap, dT, dU, aq, bn int32
	var dV, Q, R, ar, dW, bo, dX, dY, j, dZ, as, d0, d1, d2, bp, d3 int32
	var d4, bq, br, bs, d5, d6, d7, d8, d9, ea, S, eb, ec, ed, bt, ee int32
	var B, ef, T, eg, eh, ei, ej, ek, el, U, em, en, eo, ep, V, at int32
	var au, av, eq, er, es, et, eu, ev, ew, ex, bu, bv, ey, ez, bw, eA int32
	var eB, eC, eD, eE, eF, eG, W, eH, eI, eJ, bx, eK, aw, eL, ax, by int32
	var eM, bz, bA, k, X, eN, ay, eO, az, eP, eQ, Y, eR, eS, eT, eU int32
	var eV, Z, eW, eX, eY, bB, bC, bD, eZ, e0, e1, e2, e3, e4, e5, aA int32
	var e6, e7, aB, bE, e8, aa, ab, aC, e9, bF, fa, fb, l, fc, aD, fd int32
	var fe, ff, bG, fg, fh, bH, bI, bJ, fi, fj, fk, fl, fm, fn, ac, fo int32
	var fp, fq, bK, fr, bL, ad, fs, ft, bM, fu, C, D, E, fv, fw, fx int32
	var fy, fz, fA, n, fB, fC, fD int32
	var aE, fE, fF, fG, o, t, u, fH, aF, fI, v, bN, bO, bP, bQ, bR float64
	var aG, aH, fJ, p, fK, fL, aI, aJ, fM, aK, aL, bS, fN, F, w, aM float64
	var aN, fO, G, fP, aO, bT, fQ, bU, f, aP, h, ae, aQ, fR, aR, H float64
	var af, bV, aS, bW, fS, I, J, K float64
	var fT, x, bX, aT, L int64
	ag = 0
	aE = float64(0)
	bY = m.G1
	if bY == 2 {
		goto r
	}
	c = l0
	e = l1
	aU = ag
	o = aE
	t = aE
	aV = ag
	u = aE
	x = 0
s:
	b7 = m.G1
	if b7 == 2 {
		goto t
	}
	q = ag
u:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	ah = aU
	y = aV
w:
	cg = m.G1
	if cg == 0 {
		goto x
	}
	g = ah
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
A:
	cj = m.G1
	a1 = 0
	if base.B2i32(cj == a1)|base.B2i32(q == a1) != 0 {
		goto B
	}
	aG = o
C:
	cP = m.G1
	if cP == 0 {
		k = c
		X = g
		f = aG
		goto g
	}
	aH = aG
D:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
	aM = aH
F:
	dB = m.G1
	if dB == 0 {
		k = c
		X = g
		f = aM
		goto g
	}
	an = g
	aN = aM
i:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	ao = an
	G = aN
H:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(q == 2) != 0 {
		goto I
	}
	B = ao
J:
	ef = m.G1
	if ef == 0 {
		goto K
	}
	T = c
L:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 3) != 0 {
		goto M
	}
	aw = T
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	ax = aw
	by = B
	bT = G
P:
	eM = m.G1
	if eM == 0 {
		goto Q
	}
	bA = by
	bU = bT
R:
	k = ax
	X = bA
	f = bU
g:
	eN = m.G1
	if eN == 0 {
		goto S
	}
	ay = X
	h = t
	ae = u
	aT = x
T:
	eO = m.G1
	if eO == 0 {
		goto U
	}
	az = ay
V:
	eP = m.G1
	if eP == 0 {
		goto W
	}
	aQ = f
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(q == 4) != 0 {
		goto Y
	}
	bL = k
Z:
	ad = bL
	H = aQ
h:
	fs = m.G1
	if fs == 0 {
		goto aa
	}
	af = H
ab:
	ft = m.G1
	if ft == 0 {
		goto ac
	}
b:
	fu = m.G1
	if fu == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
r:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
	b2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fE = *(*float64)(unsafe.Add(a, uint32(i)+12))
	fF = *(*float64)(unsafe.Add(a, uint32(i)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	fG = *(*float64)(unsafe.Add(a, uint32(i)+32))
	fT = *(*int64)(unsafe.Add(a, uint32(i)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = b3
	e = b6
	aU = b4
	o = fE
	t = fF
	aV = b5
	u = fG
	x = fT
	goto s
c:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = E
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(n)+12)) = I
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = y
	*(*float64)(unsafe.Add(a, uint32(n)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = L
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 48
	m.StepsLeft = b
	return
t:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	q = cd
	goto u
v:
	cf = m.G0
	aW = cf - 16
	m.G0 = aW
	ah = base.B2i32(c == 0)
	y = aW
	goto w
x:
	if ah != 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = ch & 31
af:
	g = aZ - 4
	goto y
j:
	aX = base.I32_rotl(c, int32(31))
	if uint32(aX) <= 5 {
		goto ag
	}
ah:
	aZ = c&1 | 20
	goto af
ag:
	aY = int32(1) << (uint(aX) % 32) & 43
	if aY != 0 {
		an = aY
		aN = o
		goto i
	}
	goto ah
z:
	switch g {
	case 0:
		ax = c
		by = g
		bT = o
		goto P
	default:
		an = g
		aN = o
		goto i
	case 6:
	case 11:
		aH = o
		goto D
	case 17:
		goto ai
	}
	goto A
ai:
	a0 = c >> 1
	k = c
	X = a0
	f = base.F64_convert_i32_s(a0)
	goto g
B:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	N = c
	aF = float64(0)
ak:
	cq = m.G1
	if cq == 2 {
		goto al
	}
	ai = 0
am:
	cx = m.G1
	a3 = 0
	if base.B2i32(cx == a3)|base.B2i32(ai == a3) != 0 {
		goto an
	}
	v = aF
ao:
	cz = m.G1
	cA = m.G1
	if cA != 0 {
		goto ap
	}
	a4 = base.F64_ne(base.F64_abs(v), math.Float64frombits(uint64(0x7ff0000000000000)))
aq:
	if a4 != 0 {
		goto ar
	}
	a5 = 1
as:
	if a5 != 0 {
		goto at
	}
	bP = v
au:
	cE = m.G1
	if cE == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cO = m.G1
	if cO == 1 {
		C = c
		D = g
		I = o
		J = t
		K = u
		L = x
		E = 0
		goto c
	}
	aG = bR
	goto C
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(a2)))
	fH = *(*float64)(unsafe.Add(a, uint32(a2)+4))
	N = cp
	aF = fH
	goto ak
l:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a7
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = N
	*(*float64)(unsafe.Add(a, uint32(a8)+4)) = bQ
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	bR = float64(0)
	goto k
al:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ai = cw
	goto am
an:
	m.StepsLeft = b - 1
	fI = Fn4249(m, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		bQ = aF
		a7 = 0
		goto l
	}
	v = fI
	goto ao
ap:
	a4 = N
	goto aq
ar:
	a5 = cz
	goto as
at:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ai == 1) != 0 {
		goto aw
	}
ax:
	cD = m.G1
	if cD != 0 {
		goto ay
	}
	if base.F64_lt(v, float64(0)) != 0 {
		goto az
	}
	bN = math.Float64frombits(uint64(0x7ff0000000000000))
aA:
	bO = bN
aB:
	bP = bO
	goto au
aw:
	m.StepsLeft = b - 1
	Fn5069(m, 25273488, 0)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cC = m.G1
	if cC == a6 {
		bQ = v
		a7 = a6
		goto l
	}
	goto ax
ay:
	bO = v
	goto aB
az:
	bN = math.Float64frombits(uint64(0xfff0000000000000))
	goto aA
av:
	bR = bP
	goto k
E:
	a9 = 0
	cR = m.G1
	if cR == 2 {
		goto aC
	}
	d = c
	ba = a9
	p = float64(0)
aD:
	cY = m.G1
	if cY == 2 {
		goto aE
	}
	r = a9
aF:
	c5 = m.G1
	if c5 != 0 {
		goto aG
	}
	ak = base.B2i32(d == 0)
aH:
	c6 = m.G1
	if c6 == 0 {
		goto aI
	}
	al = ak
aJ:
	c8 = m.G1
	bd = 0
	if base.B2i32(c8 == bd)|base.B2i32(r == bd) != 0 {
		goto aK
	}
aL:
	da = m.G1
	if da == 0 {
		goto aM
	}
	be = al
aN:
	db = m.G1
	if db == 0 {
		goto aO
	}
	s = be
aP:
	dd = m.G1
	if dd == 0 {
		goto aQ
	}
aR:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(r == 1) != 0 {
		goto aS
	}
	aI = p
aT:
	dg = m.G1
	if dg == 0 {
		goto aU
	}
	aJ = aI
aV:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(r == 2) != 0 {
		goto aW
	}
	aK = aJ
aX:
	dj = m.G1
	if dj == 0 {
		goto aY
	}
	aL = aK
aZ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(r == 3) != 0 {
		goto a0
	}
a1:
	dm = m.G1
	if dm == 0 {
		goto a2
	}
	bS = aL
a3:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 4) != 0 {
		goto a4
	}
	bh = d
a5:
	dq = m.G1
	if dq == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bi = 1
	dA = m.G1
	if dA == bi {
		C = c
		D = g
		I = aH
		J = t
		K = u
		L = x
		E = bi
		goto c
	}
	aM = w
	goto F
aC:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)))
	fJ = *(*float64)(unsafe.Add(a, uint32(aj)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	d = cW
	ba = cX
	p = fJ
	goto aD
d:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = A
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(am))) = d
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = z
	*(*float64)(unsafe.Add(a, uint32(am)+8)) = F
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	w = float64(0)
	goto a
aE:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	r = c4
	goto aF
aG:
	ak = ba
	goto aH
aI:
	if ak == 0 {
		goto a7
	}
a8:
	bb = 0
	bc = base.B2i32(d&1 == bb)
	if bc == bb {
		goto a9
	}
	al = bc
	goto aJ
a7:
	c7 = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		be = c7
		goto aN
	}
	goto a8
a9:
	w = base.F64_convert_i32_s(d >> 1)
	goto a
aK:
	m.StepsLeft = b - 1
	Fn5113(m, d, 25187715)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		z = al
		F = p
		A = 0
		goto d
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	s = dc&31 - 4
	goto aP
aQ:
	switch s {
	case 0:
		goto ba
	case 1:
		aL = p
		goto aZ
	default:
		bS = p
		goto a3
	case 6:
	case 11:
		aJ = p
		goto aV
	}
	goto aR
ba:
	fK = *(*float64)(unsafe.Add(a, uint32(d+12)))
	w = fK
	goto a
aS:
	m.StepsLeft = b - 1
	fL = Fn4248(m, d)
	a = m.M
	b = m.StepsLeft
	bf = 1
	df = m.G1
	if df == bf {
		z = s
		F = p
		A = bf
		goto d
	}
	aI = fL
	goto aT
aU:
	w = aI
	goto a
aW:
	m.StepsLeft = b - 1
	fM = Fn7660(m, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		z = s
		F = aJ
		A = 2
		goto d
	}
	aK = fM
	goto aX
aY:
	w = aK
	goto a
a0:
	m.StepsLeft = b - 1
	Fn5113(m, d, 25187715)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		z = s
		F = aL
		A = 3
		goto d
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	bg = 4
	m.StepsLeft = b - 1
	do = Fn7637(m, d, bg, 25187715, 3505)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		z = s
		F = bS
		A = bg
		goto d
	}
	bh = do
	goto a5
a6:
	fN = *(*float64)(unsafe.Add(a, uint32(bh+12)))
	w = fN
	goto a
G:
	bj = e + 16
	fO = *(*float64)(unsafe.Add(a, uint32(bj)))
	ao = bj
	G = fO
	goto H
I:
	O = 0
	dE = m.G1
	if dE == 2 {
		goto bb
	}
	aO = G
	bk = O
	bl = O
	bm = O
bc:
	dM = m.G1
	if dM == 2 {
		goto bd
	}
	ap = O
be:
	dT = m.G1
	if dT == 0 {
		goto bf
	}
	Q = bk
	R = bl
	ar = bm
bg:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(ap == bo) != 0 {
		goto bh
	}
	j = Q
bi:
	dZ = m.G1
	if dZ == 0 {
		goto bj
	}
	as = R
bk:
	d0 = m.G1
	if d0 == 0 {
		goto bl
	}
bm:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ap == 1) != 0 {
		goto bn
	}
e:
	d4 = m.G1
	if d4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ee = m.G1
	if ee == 1 {
		C = c
		D = ao
		I = G
		J = t
		K = u
		L = x
		E = 2
		goto c
	}
	B = bt
	goto J
bb:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 20
	dI = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dI)))
	fP = *(*float64)(unsafe.Add(a, uint32(P)))
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(P)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(P)+8))
	aO = fP
	bk = dL
	bl = dJ
	bm = dK
	goto bc
n:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bs
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*float64)(unsafe.Add(a, uint32(S))) = aO
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = ar
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 20
	bt = 0
	goto m
bd:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ap = dS
	goto be
bf:
	dU = m.G0
	aq = dU - 16
	m.G0 = aq
	m.StepsLeft = b - 1
	bn = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bn
	dV = *(*int32)(unsafe.Add(a, _consts[58]))
	Q = bn
	R = dV
	ar = aq
	goto bg
bh:
	m.StepsLeft = b - 1
	dX = Fn5616(m, Q, R, 4, 20)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bq = Q
		br = R
		bs = 0
		goto n
	}
	j = dX
	goto bi
bj:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aO
	as = base.B2i32(j == 0)
	goto bk
bl:
	if as != 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if d1&8 != 0 {
		goto e
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn10576(m, j)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d3 = m.G1
	if d3 == bp {
		bq = j
		br = as
		bs = bp
		goto n
	}
	goto e
bo:
	m.G0 = ar + 16
	bt = j
	goto m
K:
	*(*int32)(unsafe.Add(a, uint32(e+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	T = y + 12
	goto L
M:
	eh = m.G1
	if eh == 2 {
		goto bp
	}
	V = B
	at = 43
	au = 1
	av = T
bq:
	eq = m.G1
	er = m.G1
	if er == 2 {
		goto br
	}
	bu = 0
bs:
	if base.B2i32(eq == 0)|base.B2i32(bu == 0) != 0 {
		goto bt
	}
	bw = V
bu:
	eA = m.G1
	if eA == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eK = m.G1
	if eK == 1 {
		C = T
		D = B
		I = G
		J = t
		K = u
		L = x
		E = 3
		goto c
	}
	aw = bx
	goto N
bp:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(U)))
	en = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = em
	at = en
	au = eo
	av = ep
	goto bq
bw:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = av
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bx = 0
	goto o
br:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bu = ex
	goto bs
bt:
	bv = 1
	m.StepsLeft = b - 1
	ey = Fn10883(m, V, at, au, av, bv)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bv {
		goto bw
	}
	bw = ey
	goto bu
bv:
	bx = bw
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	goto b
Q:
	bz = ax + 12
	fQ = *(*float64)(unsafe.Add(a, uint32(bz)))
	bA = bz
	bU = fQ
	goto R
S:
	aP = *(*float64)(unsafe.Add(a, uint32(e+16)))
	if base.F64_ne(aP, aP) != 0 {
		goto b
	}
	bX = base.I64_reinterpret_f64(f)
	ay = base.B2i32(uint64(bX&9223372036854775807) < 9218868437227405312)
	h = aP
	ae = base.F64_abs(f)
	aT = bX
	goto T
U:
	if ay != 0 {
		af = f
		goto ab
	}
	az = base.F64_ne(ae, math.Float64frombits(uint64(0x7ff0000000000000)))
	goto V
W:
	if az != 0 {
		ad = k
		H = f
		goto h
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		ad = k
		H = f
		goto h
	}
	if 0 <= base.I64_reinterpret_f64(h)^aT {
		ad = k
		H = f
		goto h
	}
	aQ = math.Float64frombits(uint64(0x7ff8000000000000))
	goto X
Y:
	Y = 0
	eR = m.G1
	if eR == 2 {
		goto bx
	}
	aR = h
	bB = Y
	bC = Y
	bD = Y
by:
	eZ = m.G1
	if eZ == 2 {
		goto bz
	}
	aA = Y
bA:
	e6 = m.G1
	if e6 == 0 {
		goto bB
	}
	aa = bB
	ab = bC
	aC = bD
bC:
	e9 = m.G1
	bF = 0
	if base.B2i32(e9 == bF)|base.B2i32(aA == bF) != 0 {
		goto bD
	}
	l = aa
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
	aD = ab
bG:
	fd = m.G1
	if fd == 0 {
		goto bH
	}
bI:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(aA == 1) != 0 {
		goto bJ
	}
f:
	fh = m.G1
	if fh == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fr = m.G1
	if fr == 1 {
		C = k
		D = az
		I = aQ
		J = h
		K = ae
		L = aT
		E = 4
		goto c
	}
	bL = bK
	goto Z
bx:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eV)))
	fR = *(*float64)(unsafe.Add(a, uint32(Z)))
	eW = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	eX = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	eY = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aR = fR
	bB = eY
	bC = eW
	bD = eX
	goto by
q:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = bJ
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = aR
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bI
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aC
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 20
	bK = 0
	goto p
bz:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	aA = e5
	goto bA
bB:
	e7 = m.G0
	aB = e7 - 16
	m.G0 = aB
	m.StepsLeft = b - 1
	bE = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bE
	e8 = *(*int32)(unsafe.Add(a, _consts[58]))
	aa = bE
	ab = e8
	aC = aB
	goto bC
bD:
	m.StepsLeft = b - 1
	fa = Fn5616(m, aa, ab, 4, 20)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bH = aa
		bI = ab
		bJ = 0
		goto q
	}
	l = fa
	goto bE
bF:
	*(*float64)(unsafe.Add(a, uint32(l+12))) = aR
	aD = base.B2i32(l == 0)
	goto bG
bH:
	if aD != 0 {
		goto f
	}
	if l&3 != 0 {
		goto f
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if fe&8 != 0 {
		goto f
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn10576(m, l)
	a = m.M
	b = m.StepsLeft
	bG = 1
	fg = m.G1
	if fg == bG {
		bH = l
		bI = aD
		bJ = bG
		goto q
	}
	goto f
bK:
	m.G0 = aC + 16
	bK = l
	goto p
aa:
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	*(*float64)(unsafe.Add(a, uint32(e+16))) = H
	goto b
ac:
	bV = base.F64_abs(h)
	if base.F64_eq(bV, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	aS = base.F64_add(af, h)
	*(*float64)(unsafe.Add(a, uint32(e+16))) = aS
	bM = e + 24
	if base.F64_ge(bV, ae) != 0 {
		goto bL
	}
	bW = base.F64_add(h, base.F64_sub(af, aS))
bM:
	fS = *(*float64)(unsafe.Add(a, uint32(bM)))
	*(*float64)(unsafe.Add(a, uint32(bM))) = base.F64_add(bW, fS)
	goto b
bL:
	bW = base.F64_add(af, base.F64_sub(h, aS))
	goto bM
ad:
	m.G0 = y + 16
	goto ae
}
func Fn4952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aQ = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn10797(m, bP)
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
	aR = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = aR
	bT = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	m.StepsLeft = b - 1
	aS = Fn10821(m, bT)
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
	bW = Fn9970(m, ab)
	a = m.M
	b = m.StepsLeft
	aT = bW
Z:
	bX = m.G0
	aU = 16
	aq = bX - aU
	m.G0 = aq
	m.StepsLeft = b - 1
	aV = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = aV
	bY = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	bZ = Fn10796(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + aU
	if 0 < f {
		goto aa
	}
	aW = 2462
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
	aW = 2461
	goto ab
o:
	m.StepsLeft = b - 1
	b1 = Fn4885(m, H, ac, f, Z, ad, ae)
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
	a1 = base.B2i32(L == 27748100)
	if L == 27748100 {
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
	Fn5091(m, K, 27748100)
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
	ct = *(*int32)(unsafe.Add(a, _consts[59]))
	ah = ct
	goto ak
al:
	ba = 0
	m.StepsLeft = b - 1
	cv = Fn8068(m, ah, ba)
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
	bl = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(bl+80))) = Q
	goto aC
ax:
	bn = 0
	m.StepsLeft = b - 1
	da = Fn10883(m, ay, az, aA, aB, bn)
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
	Fn5092(m, c, 25234716)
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
	ds = *(*int32)(unsafe.Add(a, _consts[15]))
	aN = ds
	goto R
S:
	m.StepsLeft = b - 1
	Fn5051(m, aN, 25234684, 0)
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
func Fn4998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bh, bi, bj, bk, bl, t, bm, bn, bo, bp, bq, br, bs, H, g int32
	var ag, aB, P, aC, aD, bt, bu, bv, bw, bx, by, bz, h, bA, bB, ah int32
	var bC, Q, ai, u, aE, k, bD, aF, bE, bF, R, aG, bG, d, aj, e int32
	var bH, aH, aI, bI, bJ, aJ, bK, bL, l, bM, aK, aL, S, bN, ak, B int32
	var bO, aM, bP, bQ, bR, I, aN, aO, aP, aQ, aR, C, i, D, f, bS int32
	var aS, v, aT, bT, bU, T, bV, al, bW, bX, bY, bZ, b0, am, b1, b2 int32
	var b3, U, V, J, b4, b5, b6, b7, b8, b9, ca, n, cb, aU, an, cc int32
	var cd, W, ce, cf, aV, cg, c, ch, ci, K, cj, aW, ck, cl, cm, aX int32
	var E, cn, co, ao, cp, aY, aZ, X, cq, cr, cs, Y, ct, L, ap, cu int32
	var cv, cw, N, cx, cy, aq, cz, cA, cB, ar, cC, a0, a1, a2, cD, cE int32
	var cF, a3, Z, cG, w, x, y, z, cH, cI, cJ, cK, cL, cM, as, cN int32
	var cO, cP, a4, cQ, O, cR, at, cS, cT, cU, cV, cW, au, cX, cY, cZ int32
	var av, j, a5, c0, c1, c2, c3, c4, c5, c6, aw, c7, c8, ax, a6, aa int32
	var c9, da, db, a7, dc, dd, ay, de, az, df, dg, a8, dh, di, a9, ba int32
	var dj, dk, dl, dm, dn, do, aA, dp, dq, dr, ds, dt, du, dv, dw, ab int32
	var bb, bc, bd, be, F, ac, ad, dx, dy, ae, bf, dz, dA, dB, dC, af int32
	var dD, dE, dF, bg, dG, dH, dI, o, p, q, r, s, dJ, dK, dL, dM int32
	var dN, dO, A, dP, dQ, dR int32
	_, _, _ = dg, du, dG
	G = 0
	bh = m.G1
	if bh == 2 {
		goto j
	}
	H = l0
	g = l1
	ag = l2
	aB = G
	P = G
	aC = G
	aD = G
k:
	bt = m.G1
	if bt == 2 {
		goto l
	}
	h = G
m:
	bA = m.G1
	if bA == 0 {
		goto n
	}
	ai = H
	u = ag
	aE = aB
	k = aD
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	d = ai
	aj = aE
	e = aC
q:
	bH = m.G1
	aH = 0
	if base.B2i32(bH == aH)|base.B2i32(h == aH) != 0 {
		goto r
	}
	aJ = aj
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	l = aJ
u:
	bM = m.G1
	if bM == 0 {
		goto v
	}
	B = P
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	bQ = m.G1
	if bQ == 0 {
		goto z
	}
	aP = d
	aQ = l
	aR = e
A:
	C = aP
	i = aQ
	D = B
	f = aR
c:
	bS = m.G1
	if bS != 0 {
		goto B
	}
	aS = 0
C:
	v = aS
	aT = D
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto E
	}
	T = aT
F:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	O = T
H:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
J:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	bc = v
	bd = O
N:
	be = bc
	F = i
	ac = bd
	ad = f
O:
	dx = m.G1
	dy = m.G1
	if dy != 0 {
		goto P
	}
	ae = base.B2i32(F == 2)
Q:
	if ae != 0 {
		goto R
	}
	bf = 1
S:
	if bf != 0 {
		goto T
	}
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	af = ae
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
d:
	dI = m.G1
	if dI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 28
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+20))
	br = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = bm
	g = bs
	ag = bn
	aB = bo
	P = bp
	aC = bq
	aD = br
	goto k
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 28
	m.StepsLeft = b
	return 0
l:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto m
n:
	bB = m.G0
	ah = bB - 16
	m.G0 = ah
	bC = base.B2i32(H == 2)
	if H == 2 {
		goto ab
	}
	Q = H
ac:
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = Q
	ai = base.B2i32(Q == 0)
	u = Q
	aE = bC
	k = ah
	goto o
ab:
	Q = ag
	goto ac
p:
	if ai != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if aF&8192 != 0 {
		goto ad
	}
	bE = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(u+20)))
	R = bE
	aG = bF
ae:
	bG = base.B2i32(R <= 0)
	if R <= 0 {
		goto d
	}
	d = aG
	aj = bG
	e = R
	goto q
ad:
	R = int32(uint32(aF)>>15) & 127
	aG = u + 12
	goto ae
r:
	aI = 1
	m.StepsLeft = b - 1
	bI = Fn9534(m, g, 25367249, aI)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == aI {
		o = d
		p = aj
		q = P
		r = e
		s = 0
		goto a
	}
	aJ = bI
	goto s
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e<<2+d-4)))
	l = bL
	goto u
v:
	if l == 0 {
		goto af
	}
	aK = 0
	aL = base.B2i32(l&3 == aK)
	if aL == aK {
		goto ag
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S&31 != 8 {
		goto ah
	}
	if S&32768 != 0 {
		goto ai
	}
	ak = int32(uint32(S)>>16) & 15
aj:
	if ak == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1
	B = k + 8
	goto w
af:
	C = d
	i = 2
	D = P
	f = e
	goto c
ag:
	C = d
	i = 2
	D = aL
	f = e
	goto c
ah:
	C = d
	i = 2
	D = S
	f = e
	goto c
ai:
	bN = *(*int32)(unsafe.Add(a, uint32(l+28)))
	ak = bN
	goto aj
ak:
	C = d
	i = 2
	D = ak
	f = e
	goto c
x:
	m.StepsLeft = b - 1
	Fn5959(m, l, 2469, B)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bP = m.G1
	if bP == aM {
		o = d
		p = l
		q = B
		r = e
		s = aM
		goto a
	}
	goto y
z:
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bR == 0 {
		goto al
	}
	I = e - 1
	aN = *(*int32)(unsafe.Add(a, uint32(I<<2+d)))
	aO = base.B2i32(I == 0)
	if I == 0 {
		be = aO
		F = aN
		ac = B
		ad = I
		goto O
	}
	aP = aO
	aQ = aN
	aR = I
	goto A
al:
	C = d
	i = 2
	D = B
	f = e
	goto c
B:
	aS = C
	goto C
E:
	m.StepsLeft = b - 1
	bU = Fn4009(m, u, v)
	a = m.M
	b = m.StepsLeft
	T = bU
	goto F
G:
	al = 0
	bW = m.G1
	if bW == 2 {
		goto am
	}
	U = T
	V = al
	J = al
an:
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	n = al
ap:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(n == aU) != 0 {
		goto aq
	}
	W = U
ar:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(n == 1) != 0 {
		goto as
	}
	c = W
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	K = V
av:
	cj = m.G1
	if K != 0 {
		goto aw
	}
	aW = 1
ax:
	if aW != 0 {
		goto ay
	}
	E = K
az:
	cn = m.G1
	if cn == 0 {
		goto aA
	}
	ao = J
aB:
	cp = m.G1
	if cp|ao == 0 {
		goto aC
	}
	X = ao
aD:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(n == 3) != 0 {
		goto aE
	}
	Y = E
aF:
	ct = m.G1
	if ct == 0 {
		goto aG
	}
	L = Y
	ap = X
aH:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 4) != 0 {
		goto aI
	}
	N = ap
aJ:
	cx = m.G1
	if cx == 0 {
		goto aK
	}
	aq = L
aL:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 5) != 0 {
		goto aM
	}
	ar = aq
aN:
	cC = m.G1
	if ar != 0 {
		goto aO
	}
	a0 = 1
aP:
	if a0 == 0 {
		Z = c
		goto e
	}
	a1 = ar
	a2 = N
aQ:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(n == 6) != 0 {
		goto aR
	}
	a3 = c
aS:
	Z = a3
e:
	cG = m.G1
	if cG == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cQ = m.G1
	if cQ == 1 {
		o = v
		p = i
		q = T
		r = f
		s = 2
		goto a
	}
	O = a4
	goto H
am:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	b2 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	U = b1
	V = b3
	J = b2
	goto an
b:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = z
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(as))) = w
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	a4 = 0
	goto f
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	n = ca
	goto ap
aq:
	an = 0
	m.StepsLeft = b - 1
	cc = Fn10969(m, U, 2865, an, an)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		w = U
		x = V
		y = J
		z = an
		goto b
	}
	W = cc
	goto ar
as:
	m.StepsLeft = b - 1
	cf = Fn9562(m, W)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cg = m.G1
	if cg == aV {
		w = W
		x = V
		y = J
		z = aV
		goto b
	}
	c = cf
	goto at
au:
	m.StepsLeft = b - 1
	ci = Fn4638(m)
	a = m.M
	b = m.StepsLeft
	K = ci
	goto av
aw:
	aW = cj
	goto ax
ay:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(n == 2) != 0 {
		goto aU
	}
	aX = K
aV:
	E = aX
	goto az
aU:
	m.StepsLeft = b - 1
	cl = Fn4634(m)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		w = c
		x = K
		y = J
		z = 2
		goto b
	}
	aX = cl
	goto aV
aA:
	co = *(*int32)(unsafe.Add(a, uint32(E+12)))
	ao = base.B2i32(co != 1)
	goto aB
aC:
	m.StepsLeft = b - 1
	aY = Fn4573(m, E)
	a = m.M
	b = m.StepsLeft
	aZ = base.B2i32(aY == 0)
	if aY == 0 {
		L = E
		ap = aZ
		goto aH
	}
	X = aZ
	goto aD
aE:
	m.StepsLeft = b - 1
	cr = Fn9510(m, c)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		w = c
		x = E
		y = X
		z = 3
		goto b
	}
	Y = cr
	goto aF
aG:
	if Y == 0 {
		a1 = Y
		a2 = X
		goto aQ
	}
	Z = c
	goto e
aI:
	m.StepsLeft = b - 1
	cv = Fn4578(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		w = c
		x = L
		y = ap
		z = 4
		goto b
	}
	N = cv
	goto aJ
aK:
	cy = base.B2i32(L == N)
	if L == N {
		Z = c
		goto e
	}
	aq = cy
	goto aL
aM:
	m.StepsLeft = b - 1
	cA = Fn9510(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		w = c
		x = aq
		y = N
		z = 5
		goto b
	}
	ar = cA
	goto aN
aO:
	a0 = cC
	goto aP
aR:
	m.StepsLeft = b - 1
	cE = Fn9656(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		w = c
		x = a1
		y = a2
		z = 6
		goto b
	}
	a3 = cE
	goto aS
aT:
	a4 = Z
	goto f
I:
	at = 0
	cS = m.G1
	if cS == 2 {
		goto aW
	}
	av = g
	j = O
	a5 = at
aX:
	c0 = m.G1
	if c0 == 2 {
		goto aY
	}
	aw = at
aZ:
	c7 = m.G1
	if c7 == 0 {
		goto a0
	}
	a6 = at
	aa = a5
a1:
	c9 = m.G1
	if c9 == 0 {
		goto a2
	}
a3:
	db = m.G1
	a7 = 0
	if base.B2i32(db == a7)|base.B2i32(aw == a7) != 0 {
		goto a4
	}
	ay = j
a5:
	de = m.G1
	if de == 0 {
		goto a6
	}
a7:
	az = ay
a8:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aw == 1) != 0 {
		goto a9
	}
ba:
	di = m.G1
	if di == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		o = v
		p = i
		q = O
		r = f
		s = 3
		goto a
	}
	goto J
aW:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(au)))
	cY = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	av = cX
	j = cY
	a5 = cZ
	goto aX
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = ba
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = av
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = aa
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	goto g
aY:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aw = c6
	goto aZ
a0:
	c8 = m.G0
	ax = c8 - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = j
	a6 = base.B2i32(j == 0)
	aa = ax
	goto a1
a2:
	if a6 != 0 {
		goto i
	}
	if j&3 != 0 {
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if da&31 == 5 {
		az = j
		goto a8
	}
i:
	goto a3
a4:
	m.StepsLeft = b - 1
	dc = Fn7637(m, j, 5, 25250524, 3377)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		a9 = j
		ba = 0
		goto h
	}
	ay = dc
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ay
	goto a7
a9:
	m.StepsLeft = b - 1
	dg = Fn9623(m, av, az)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dh = m.G1
	if dh == a8 {
		a9 = az
		ba = a8
		goto h
	}
	goto ba
bb:
	m.G0 = aa + 16
	goto g
K:
	m.StepsLeft = b - 1
	du = Fn9534(m, g, 25384525, 2)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		o = v
		p = i
		q = O
		r = f
		s = 4
		goto a
	}
	goto L
M:
	ab = v + 1
	bb = base.B2i32(f != ab)
	if f != ab {
		v = ab
		aT = bb
		goto D
	}
	bc = ab
	bd = bb
	goto N
P:
	ae = be
	goto Q
R:
	bf = dx
	goto S
T:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 5) != 0 {
		goto bc
	}
bd:
	goto U
bc:
	m.StepsLeft = b - 1
	Fn5959(m, F, 2470, g)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = ae
		p = F
		q = ac
		r = ad
		s = 5
		goto a
	}
	goto bd
V:
	dC = *(*int32)(unsafe.Add(a, uint32(g+12)))
	af = dC - 2
	goto W
X:
	m.StepsLeft = b - 1
	Fn9530(m, g, af)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		o = af
		p = F
		q = ac
		r = ad
		s = 6
		goto a
	}
	goto Y
Z:
	bg = 1
	m.StepsLeft = b - 1
	dG = Fn9534(m, g, 25367163, bg)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bg {
		o = af
		p = F
		q = ac
		r = ad
		s = 7
		goto a
	}
	goto d
aa:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 12
	m.G0 = k + 16
	m.StepsLeft = b
	return g
}
func Fn5128(m *base.Module, l0 int32, l1 int32) int32 {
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
		H = 28506500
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
	bZ = 28507996
aV:
	H = bZ
	goto c
aT:
	H = 28506496
	goto c
aS:
	H = 28506492
	goto c
aU:
	bZ = 28506428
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
		I = 28506500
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
	b3 = 28507996
a0:
	I = b3
	goto d
aY:
	I = 28506496
	goto d
aX:
	I = 28506492
	goto d
aZ:
	b3 = 28506428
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
	dS = Fn5267(m, 2562, o, ak)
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
	eg = *(*int32)(unsafe.Add(a, _consts[60]))
	an = eg
	goto a9
ba:
	m.StepsLeft = b - 1
	ei = Fn7613(m, v, an)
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
	el = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = el
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5051(m, ao, 25377321, 0)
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
	m.StepsLeft = b - 1
	ce = Fn11109(m)
	a = m.M
	b = m.StepsLeft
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
	eH = *(*int32)(unsafe.Add(a, _consts[61]))
	w = 0
	ar = eH
	goto Z
v:
	switch c {
	case 0:
		K = 28506500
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
	ck = 28507996
bt:
	K = ck
	goto e
br:
	K = 28506496
	goto e
bq:
	K = 28506492
	goto e
bs:
	ck = 28506428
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
		L = 28506500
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
	cn = 28507996
by:
	L = cn
	goto f
bw:
	L = 28506496
	goto f
bv:
	L = 28506492
	goto f
bx:
	cn = 28506428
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
	e0 = Fn10865(m, at, bv, bw, bx, 10, cr)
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
	fe = *(*int32)(unsafe.Add(a, _consts[62]))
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
	fx = Fn10865(m, aw, bz, bA, bB, 10, cv)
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
	f1 = Fn10658(m, aA, bD, 2)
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
	gv = Fn10658(m, aB, bE, 2)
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
	if bF == 27872360 {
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
	if aG == 27872360 {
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
	Fn5091(m, aE, 27872360)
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
	he = Fn11405(m, d)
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
	Fn5621(m, d, q)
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
	Fn5092(m, X, 25280540)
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
	hP = Fn10658(m, aS, bM, 2)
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
	h3 = Fn5170(m, aT, u)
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
	in = Fn10658(m, aV, bO, 2)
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
	if bP == 27872360 {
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
	if a1 == 27872360 {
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
	Fn5091(m, aZ, 27872360)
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
	i7 = Fn11405(m, e)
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
	Fn5621(m, e, s)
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
	Fn5092(m, af, 25280540)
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
	jt = Fn5170(m, bc, t)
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
func Fn5299(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = z
	b6 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	b7 = *(*int32)(unsafe.Add(a, uint32(z+8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	X = *(*int32)(unsafe.Add(a, _consts[9]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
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
	cJ = Fn10575(m, F, ao, 4933)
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
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25371347
	if ar&-3 != 0 {
		goto aH
	}
	bf = 25172449
aI:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bf
	G = e + 16
	goto A
aH:
	bf = 25404259
	goto aI
B:
	H = 0
	cY = m.G1
	if cY == 2 {
		goto aJ
	}
	s = 25344688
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
	dh = Fn10992(m)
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
	dl = Fn11114(m, J)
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
	dq = Fn5059(m, 0, K, L, s, n)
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
	dt = *(*int32)(unsafe.Add(a, _consts[55]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = au
	du = *(*int32)(unsafe.Add(a, _consts[56]))
	av = dt
	aw = du
	ax = k + 12
	goto aY
aZ:
	bl = 1
	m.StepsLeft = b - 1
	dw = Fn10969(m, av, aw, bl, ax)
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
	N = *(*int32)(unsafe.Add(a, _consts[9]))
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
	aH = Fn10824(m, bw)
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
	Fn5081(m, 25272456, bz)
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
	el = Fn11145(m)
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
	Fn5311(m, S, j)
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
	er = *(*int32)(unsafe.Add(a, _consts[52]))
	T = er
	goto R
S:
	m.StepsLeft = b - 1
	Fn5051(m, T, 25199792, 0)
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
	ew = *(*int32)(unsafe.Add(a, _consts[52]))
	U = ew
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5051(m, U, 25253236, 0)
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
	Fn5081(m, 25280735, bI)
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
	eW = Fn5095(m, w)
	a = m.M
	b = m.StepsLeft
	aQ = eW
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5094(m, w, aQ, aO)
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
	*(*int32)(unsafe.Add(a, uint32(e))) = 25249050
	fc = *(*int32)(unsafe.Add(a, _consts[52]))
	aS = fc
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5051(m, aS, 25190132, e)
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
func Fn5369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = Fn5396(m, N, z, r, q)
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
	bG = Fn4619(m, f, j, q)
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
	bS = Fn4619(m, o, j, q)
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
	bY = Fn5396(m, V, ak, r, q)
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
func Fn5688(m *base.Module, l0 int32, l1 int32) {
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
	b2 = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(g) < uint32(b2) {
		j = x
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(b3) < uint32(g) {
		j = x
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[65]))
	b5 = *(*int32)(unsafe.Add(a, _consts[66]))
	R = b5
	ag = b4
	k = 0
	goto Z
aa:
	m.StepsLeft = d - 1
	b7 = Fn12665(m, g, R, ag, 4, 2811)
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
	cs = Fn12665(m, b, W, V, 4, 2811)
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
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
	Fn5681(m, c, b)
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
	c8 = Fn12665(m, e, ay, az, 4, 2811)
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
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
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
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b0 = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	if b0&1 != 0 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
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
	ao = 25173710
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
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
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
	as = 25191090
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
	au = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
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
	aw = 25297422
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
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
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
	aA = 25175174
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
	b1 = *(*int32)(unsafe.Add(a, _consts[63]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[64]))
	b3 = base.B2i32(uint32(a0) < uint32(c))
	if uint32(a0) < uint32(c) {
		i = b3
		j = z
		k = r
		l = o
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[65]))
	b5 = *(*int32)(unsafe.Add(a, _consts[66]))
	S = b5
	s = b4
	goto x
y:
	m.StepsLeft = b - 1
	b7 = Fn12665(m, c, S, s, 4, 2811)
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
	cc = *(*int32)(unsafe.Add(a, _consts[73]))
	T = cc
	goto D
E:
	a7 = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	aD = T
	aE = 25391910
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
	cx = Fn12411(m, aD, aE, y)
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
	c5 = Fn4316(m)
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
		bw = 25320241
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
	d = 25226874
a:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	do = *(*int32)(unsafe.Add(a, _consts[73]))
	aN = do
	aO = f + 16
	goto M
m:
	d = bw
	goto a
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(aM<<2)+uint32(_consts[74])))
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
	bv = 25328186
aQ:
	d = bv
	goto a
aL:
	d = 25321087
	goto a
aM:
	d = 25326741
	goto a
aK:
	d = 25308626
	goto a
aJ:
	d = 25313114
	goto a
aI:
	d = 25318955
	goto a
aH:
	d = 25315628
	goto a
aG:
	d = 25315858
	goto a
aF:
	d = 25319845
	goto a
aE:
	d = 25319476
	goto a
aD:
	d = 25316222
	goto a
aC:
	d = 25316948
	goto a
aB:
	d = 25304613
	goto a
aA:
	d = 25317710
	goto a
ay:
	d = 25320795
	goto a
ax:
	d = 25315637
	goto a
aw:
	d = 25307589
	goto a
av:
	d = 25317678
	goto a
au:
	d = 25304323
	goto a
at:
	d = 25312797
	goto a
as:
	d = 25318090
	goto a
ar:
	d = 25307729
	goto a
aq:
	d = 25320718
	goto a
ap:
	d = 25308570
	goto a
ao:
	d = 25307713
	goto a
aO:
	d = 25328186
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
	aQ = 25401514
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
	dJ = Fn12411(m, aP, aQ, ab)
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
func Fn5948(m *base.Module, l0 int32) int32 {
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
		x = 28506500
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
	ao = 28507996
T:
	x = ao
	goto c
R:
	x = 28506496
	goto c
Q:
	x = 28506492
	goto c
S:
	ao = 28506428
	goto T
q:
	if F != 0 {
		B = y
		l = F
		n = h
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, _consts[75]))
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
	bz = Fn10841(m, Y, G, au)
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
	aA = base.B2i32(az != 2896)
	if az != 2896 {
		g = d
		N = aA
		goto e
	}
	K = aA
	goto x
y:
	m.StepsLeft = b - 1
	bS = Fn5949(m, c, 2897)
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
	bY = *(*int32)(unsafe.Add(a, _consts[76]))
	if bX != bY {
		B = g
		l = N
		n = k
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aE
	bZ = *(*int32)(unsafe.Add(a, _consts[75]))
	z = aE
	A = bZ
	goto C
D:
	ac = 0
	m.StepsLeft = b - 1
	b1 = Fn10874(m, z, c, A, ac, ac, g, ac)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[75]))
	P = b5
	goto G
H:
	aF = 0
	b7 = m.G1
	if b7 == 2 {
		goto ag
	}
	R = 2898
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
	co = Fn10222(m, R, ad, aH, ae, aI, af)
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
	cH = Fn4214(m, e, V, aP, aQ, 0, 64)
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
	cM = Fn7642(m, p)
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
func Fn6033(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	q = *(*int32)(unsafe.Add(a, _consts[2]))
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
		B = 28506500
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
	aL = 28507996
as:
	B = aL
	goto c
aq:
	B = 28506496
	goto c
ap:
	B = 28506492
	goto c
ar:
	aL = 28506428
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
	ch = *(*int32)(unsafe.Add(a, _consts[2]))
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
	cj = Fn9488(m, d)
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
	cn = Fn9543(m, r)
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
	cF = *(*int32)(unsafe.Add(a, _consts[77]))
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
	cH = Fn5949(m, e, 2895)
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
	Fn5983(m, f, e, g, N)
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
	Fn5621(m, f, e)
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
	Fn5621(m, f, g)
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
	Fn9434(m, l, R, f)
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
func Fn6276(m *base.Module, l0 int32) {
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
	var aX, cF, cG, cH, cI, cJ, cK, cL, D, cM, cN, cO, cP, E, r, cQ int32
	var aY, cR, cS, s, cT, F, cU, cV, cW, G, cX, cY, aZ, cZ, ac, c0 int32
	var c1, c2, ad, ae, af, ag, c3, c4, c5, c6, c7, c8, ah, c9, da, db int32
	var dc, dd, t, H, de, df, dg, a0, ai, dh, di, I, dj, dk, dl, aj int32
	var J, dm, ak, dn, do, dp, dq, dr, a1, ds, dt, a2, a3, du, dv, dw int32
	var dx, dy, dz, dA, a4, dB, dC, al, a5, am, an, dD, a6, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, a7, dM, dN, dO, dP, dQ, dR, K, dS, dT, dU int32
	var ao, a8, dV, ap, dW, dX, dY, dZ, d0, aq, d1, d2, d3, j, a9, ba int32
	var d4, d5, d6, d7, d8, d9, ea, L, eb, ec, ed, ee, N, u, ef, bb int32
	var eg, eh, v, ei, O, ej, ek, el, P, em, en, bc, eo, ar, ep, eq int32
	var er, as, at, au, av, es, et, eu, ev, ew, ex, aw, ey, ez, eA, eB int32
	var eC, e, f, g, eD, eE, eF, eG, eH, eI, bd, eJ, eK, eL int32
	_, _ = cY, en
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
	dd = m.G1
	if dd == 0 {
		goto ag
	}
	t = C
	H = Z
d:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(c == 8) != 0 {
		goto ah
	}
ai:
	dg = m.G1
	if dg == 0 {
		goto aj
	}
	a0 = t
	ai = H
ak:
	dh = m.G1
	if dh == 0 {
		goto al
	}
	I = a0
am:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(c == 9) != 0 {
		goto an
	}
ao:
	dl = m.G1
	if dl == 0 {
		goto ap
	}
	aj = I
	J = ai
aq:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(c == 10) != 0 {
		goto ar
	}
as:
	dQ = m.G1
	if dQ == 0 {
		goto at
	}
	K = aj
au:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(c == 11) != 0 {
		goto av
	}
aw:
	dU = m.G1
	if dU == 0 {
		goto ax
	}
	ao = K
	a8 = J
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(c == 12) != 0 {
		goto ay
	}
az:
	eC = m.G1
	if eC == 0 {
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
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = g
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = e
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = f
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 8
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
	bz = Fn6277(m, d)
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
	Fn9533(m, h)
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
	bJ = Fn6277(m, q)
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
	bO = *(*int32)(unsafe.Add(a, _consts[78]))
	y = bO
	goto L
M:
	m.StepsLeft = b - 1
	Fn5051(m, y, 25238232, 0)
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
	m.StepsLeft = b - 1
	aS = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	W = aS
	X = V
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn10161(m, W)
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
	cn = *(*int32)(unsafe.Add(a, _consts[78]))
	A = cn
	goto T
U:
	m.StepsLeft = b - 1
	Fn5051(m, A, 27750656, 0)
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
	cs = *(*int32)(unsafe.Add(a, _consts[78]))
	B = cs
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5051(m, B, 25252143, 0)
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
	cQ = m.G1
	aY = 0
	if base.B2i32(cQ == aY)|base.B2i32(D == aY) != 0 {
		goto aX
	}
	s = E
aY:
	cT = m.G1
	if cT != 0 {
		goto aZ
	}
	F = base.B2i32(r != 64)
a0:
	cU = m.G1
	if cU == 0 {
		goto a1
	}
	G = i
a2:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(D == 1) != 0 {
		goto a3
	}
a4:
	ac = G
f:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(D == 2) != 0 {
		goto a5
	}
a6:
	c2 = m.G1
	if c2 == 0 {
		goto a7
	}
a8:
	dc = m.G1
	if dc == 1 {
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
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ag
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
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
	m.StepsLeft = b - 1
	cN = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(i+24)))
	E = cP
	r = cO
	goto aW
aX:
	m.StepsLeft = b - 1
	cR = Fn5187(m, 25258142, r, E)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		ad = i
		ae = E
		af = r
		ag = 0
		goto b
	}
	s = cR
	goto aY
aZ:
	F = r
	goto a0
a1:
	if F != 0 {
		ac = i
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cV&131072 == 0 {
		ac = i
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, _consts[79]))
	G = cW
	goto a2
a3:
	m.StepsLeft = b - 1
	cY = Fn10677(m, s, G, 27)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cZ = m.G1
	if cZ == aZ {
		ad = G
		ae = s
		af = F
		ag = aZ
		goto b
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5225(m, s)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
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
	Fn5195(m, t)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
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
	di = *(*int32)(unsafe.Add(a, _consts[78]))
	I = di
	goto am
an:
	m.StepsLeft = b - 1
	Fn5051(m, I, 25238232, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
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
	dn = m.G1
	if dn == 2 {
		goto a9
	}
	a2 = ak
	a3 = ak
ba:
	du = m.G1
	if du == 2 {
		goto bb
	}
	a4 = ak
bc:
	dB = m.G1
	if dB == 0 {
		goto bd
	}
	am = a2
	an = a3
be:
	dD = m.G1
	a6 = 0
	if base.B2i32(dD == a6)|base.B2i32(a4 == a6) != 0 {
		goto bf
	}
bg:
	dF = m.G1
	if dF == 0 {
		goto bh
	}
g:
	dP = m.G1
	if dP == 1 {
		e = aj
		f = J
		g = 10
		goto a
	}
	goto as
a9:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a1)))
	dt = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = dt
	a3 = ds
	goto ba
bi:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = an
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = am
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	goto g
bb:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a4 = dA
	goto bc
bd:
	dC = m.G0
	al = dC - 16
	m.G0 = al
	m.StepsLeft = b - 1
	a5 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a5
	am = a5
	an = al
	goto be
bf:
	m.StepsLeft = b - 1
	Fn10161(m, am)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto bi
	}
	goto bg
bh:
	m.G0 = an + 16
	goto g
at:
	dR = *(*int32)(unsafe.Add(a, _consts[78]))
	K = dR
	goto au
av:
	m.StepsLeft = b - 1
	Fn5051(m, K, 27750656, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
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
	dW = m.G1
	if dW == 2 {
		goto bj
	}
	j = ao
	a9 = ap
	ba = ap
bk:
	d4 = m.G1
	if d4 == 2 {
		goto bl
	}
	L = ap
bm:
	eb = m.G1
	if eb == 0 {
		goto bn
	}
	N = a9
	u = ba
bo:
	ef = m.G1
	bb = 0
	if base.B2i32(ef == bb)|base.B2i32(L == bb) != 0 {
		goto bp
	}
	v = N
bq:
	ei = m.G1
	if ei != 0 {
		goto br
	}
	O = base.B2i32(u != 64)
bs:
	ej = m.G1
	if ej == 0 {
		goto bt
	}
	P = j
bu:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(L == 1) != 0 {
		goto bv
	}
bw:
	ar = P
h:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(L == 2) != 0 {
		goto bx
	}
by:
	er = m.G1
	if er == 0 {
		goto bz
	}
bA:
	eB = m.G1
	if eB == 1 {
		e = ao
		f = a8
		g = 12
		goto a
	}
	goto az
bj:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	j = d1
	a9 = d3
	ba = d2
	goto bk
c:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = av
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 12
	goto bA
bl:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	L = ea
	goto bm
bn:
	m.StepsLeft = b - 1
	ec = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(j+24)))
	N = ee
	u = ed
	goto bo
bp:
	m.StepsLeft = b - 1
	eg = Fn5187(m, 25258142, u, N)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		as = j
		at = N
		au = u
		av = 0
		goto c
	}
	v = eg
	goto bq
br:
	O = u
	goto bs
bt:
	if O != 0 {
		ar = j
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ek&131072 == 0 {
		ar = j
		goto h
	}
	el = *(*int32)(unsafe.Add(a, _consts[79]))
	P = el
	goto bu
bv:
	m.StepsLeft = b - 1
	en = Fn10677(m, v, P, 27)
	a = m.M
	b = m.StepsLeft
	bc = 1
	eo = m.G1
	if eo == bc {
		as = P
		at = v
		au = O
		av = bc
		goto c
	}
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn5225(m, v)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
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
func Fn6485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cy = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a6 = cx
	a7 = cB
	a8 = cy
	ag = cA
	T = cz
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
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cM = Fn5770(m, 24)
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
	cP = Fn5617(m, D, 8199, 24)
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
	m.StepsLeft = b - 1
	bc = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = bc
	Y = bc
	goto ao
ap:
	m.StepsLeft = b - 1
	cU = Fn5616(m, Y, X, 7, 24)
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
	cY = Fn5714(m, 0, 4)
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
	dd = Fn6369(m, u)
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
	dl = *(*int32)(unsafe.Add(a, _consts[80]))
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
	do = Fn9962(m, 25197948, 9)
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
	*(*int32)(unsafe.Add(a, _consts[80])) = ar
	goto aE
F:
	ds = m.G0
	bp = 16
	as = ds - bp
	m.G0 = as
	m.StepsLeft = b - 1
	bq = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	dt = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	m.StepsLeft = b - 1
	du = Fn10796(m, dt)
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
	az = *(*int32)(unsafe.Add(a, _consts[9]))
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
	dV = Fn11037(m, aC, at, au, av, aw, ab, aA)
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
	Fn6537(m, N, O, B, x)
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
	ec = Fn6545(m, B, x)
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
	Fn6372(m, u)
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
	eE = Fn7637(m, ad, 7, 25170098, 3361)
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
	Fn4052(m, t, aQ, 0, aS, aR, aP)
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
	e3 = Fn6369(m, u)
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
func Fn6578(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bi, bj, bk, bl, bm, d, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, k, aw, ax, ay, az, aA, aB, aC, aD, aE, bx, by, bz, bA, bB int32
	var bC, bD, i, bE, aF, bF, V, W, bG, bH, aG, bI, B, aH, aI, aJ int32
	var aK, aL, u, C, X, g, D, E, F, G, H, bJ, aM, bK, bL, j int32
	var bM, v, bN, I, bO, aN, aO, aP, l, bP, w, n, Y, Z, aa, aQ int32
	var aR, aS, bQ, bR, J, K, bS, aT, ab, bT, bU, bV, bW, bX, L, bY int32
	var bZ, b0, b1, h, o, N, ac, b2, b3, b4, b5, b6, b7, b8, p, b9 int32
	var aU, ad, aV, ca, cb, aW, cc, aX, aY, ae, af, cd, aZ, ce, cf, ag int32
	var O, cg, ch, a0, ci, a1, cj, a2, a3, a4, ah, ck, a5, ai, cl, cm int32
	var P, cn, co, cp, aj, ak, cq, cr, cs, ct, al, cu, cv, cw, x, y int32
	var z, cx, cy, cz, cA, cB, cC, Q, cD, cE, cF, am, a6, cG, e, cH int32
	var R, cI, a7, cJ, S, cK, cL, cM, an, ao, cN, cO, cP, a8, A, T int32
	var ap, cQ, a9, ba, aq, cR, ar, cS, cT, cU, cV, cW, bb, cX, cY, bc int32
	var bd, cZ, c0, c1, c2, c3, c4, c5, be, c6, c7, as, bf, at, au, c8 int32
	var bg, c9, da, db, dc, dd, de, df, dg, bh, dh, di, dj, dk, dl, dm int32
	var av, dn, do, dp, U, dq, q, r, s, t, dr, ds, dt, du, dv, dw int32
	var f, dx, dy, dz int32
	c = 0
	bi = m.G1
	if bi == 2 {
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
	bx = m.G1
	if bx == 2 {
		goto j
	}
	i = c
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	V = aw
	W = aD
m:
	bG = m.G1
	if bG == 0 {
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
	bJ = m.G1
	aM = 0
	if base.B2i32(bJ == aM)|base.B2i32(i == aM) != 0 {
		goto p
	}
	j = D
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	J = j
	K = E
s:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 1) != 0 {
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
	a8 = e
E:
	A = an
	T = ao
	ap = a8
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
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bn
	aw = bw
	ax = bo
	ay = bp
	az = bq
	aA = br
	aB = bs
	aC = bt
	aD = bu
	aE = bv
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
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	i = bD
	goto k
l:
	aF = k + 12
	bF = *(*int32)(unsafe.Add(a, uint32(aF)))
	V = bF
	W = aF
	goto m
n:
	if V != 0 {
		bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
		aG = k + 8
		bI = *(*int32)(unsafe.Add(a, uint32(aG)))
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		aH = B
		aI = aG
		aJ = 0
		aK = bH
		aL = bI
		u = B + 36
		C = B + 40
		X = B + 32
		goto o
	}
	U = 0
	goto c
p:
	m.StepsLeft = b - 1
	bK = Fn6562(m, g, G, H)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = g
		r = D
		s = E
		t = 0
		goto a
	}
	j = bK
	goto q
r:
	if !(0 <= j) {
		bQ = *(*int32)(unsafe.Add(a, _consts[81]))
		bR = *(*int32)(unsafe.Add(a, uint32(g)))
		J = bQ
		K = bR
		goto s
	}
	v = j + F
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if bN == 0 {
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
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == bP {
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
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bO + j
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
	aT = 2
	ab = 0
	bT = m.G1
	if bT == aT {
		goto U
	}
	h = J
	o = K
	N = 5
	ac = aT
V:
	b2 = m.G1
	if b2 == 2 {
		goto W
	}
	p = ab
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	ad = ab
	aV = ab
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	aW = ad
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	ae = h
	af = o
ad:
	cd = m.G1
	aZ = 0
	if base.B2i32(cd == aZ)|base.B2i32(p == aZ) != 0 {
		goto ae
	}
af:
	cf = m.G1
	if cf == 0 {
		goto ag
	}
	ag = ae
	O = af
ah:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(p == 1) != 0 {
		goto ai
	}
	a1 = O
aj:
	cj = m.G1
	if cj == 0 {
		goto ak
	}
	a3 = ag
al:
	a4 = a3
	ah = a1
am:
	ck = m.G1
	if ck == 0 {
		goto an
	}
	a5 = a4
	ai = ah
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	P = a5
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
	a6 = 1
	cG = m.G1
	if cG == a6 {
		q = g
		r = J
		s = K
		t = a6
		goto a
	}
	e = am
	goto u
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	bZ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	h = bY
	o = bZ
	N = b0
	ac = b1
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
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	p = b8
	goto X
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ad = aU
	aV = base.B2i32(aU == 0)
	goto Z
aa:
	if aV != 0 {
		a5 = h
		ai = o
		goto ao
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if cb < 0 {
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
		a4 = aY
		ah = aX
		goto am
	}
	ae = aY
	af = aX
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10162(m)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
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
	ch = Fn6283(m, O, N, ac)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ci = m.G1
	if ci == a0 {
		x = ag
		y = O
		z = a0
		goto b
	}
	a1 = ch
	goto aj
ak:
	m.StepsLeft = b - 1
	a2 = Fn5317(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a2))) = 6
	a3 = a2
	goto al
an:
	am = ah
	goto d
ap:
	cm = *(*int32)(unsafe.Add(a, _consts[78]))
	P = cm
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5051(m, P, 25238232, 0)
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
	Fn10162(m)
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
	ct = *(*int32)(unsafe.Add(a, _consts[78]))
	al = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5051(m, al, 27750656, 0)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[82]))
	S = cJ
	goto y
aC:
	a7 = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		an = g
		ao = a7
		goto C
	}
	A = g
	T = a7
	ap = e >> 1
	goto F
aD:
	m.StepsLeft = b
	return -1
z:
	m.StepsLeft = b - 1
	Fn5051(m, S, 25376590, 0)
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
	cO = Fn7422(m, e)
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
	a8 = cO
	goto E
G:
	if ap == 0 {
		goto aE
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ba = base.B2i32(0 <= a9)
	if 0 <= a9 {
		g = A
		D = ba
		E = T
		goto e
	}
	aq = ba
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
	bc = ar
	bd = ar
aG:
	cZ = m.G1
	if cZ == 2 {
		goto aH
	}
	be = ar
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
	at = bc
	au = bd
aK:
	c8 = m.G1
	bg = 0
	if base.B2i32(c8 == bg)|base.B2i32(be == bg) != 0 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	cY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = cY
	bd = cX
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
	bh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = au
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = at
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
	be = c5
	goto aI
aJ:
	c7 = m.G0
	as = c7 - 16
	m.G0 = as
	m.StepsLeft = b - 1
	bf = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bf
	at = bf
	au = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn10161(m, at)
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
	dm = *(*int32)(unsafe.Add(a, _consts[78]))
	av = dm
	goto L
M:
	m.StepsLeft = b - 1
	Fn5051(m, av, 27750656, 0)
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
func Fn6693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if V == 27750880 {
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
	Fn5091(m, w, 27750880)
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
	Fn12709(m, aU-24)
	a = m.M
	b = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	bV = *(*int32)(unsafe.Add(a, _consts[83]))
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
	Fn12710(m, aS)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aT = bS
	goto ad
ae:
	*(*int32)(unsafe.Add(a, _consts[81])) = 28
	goto d
af:
	aV = 2
	goto ag
x:
	m.StepsLeft = b - 1
	Fn6604(m, c, s, 0, d, t, 2)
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
	b0 = Fn6622(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 3388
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
	if Z == 27750880 {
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
	Fn5091(m, Y, 27750880)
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
	cu = Fn6608(m, aa)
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
	Fn5092(m, g, 25218859)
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
	cB = *(*int32)(unsafe.Add(a, _consts[84]))
	av = cB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5051(m, av, 25375676, 0)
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
	ax = 3389
	ay = G
	az = 3318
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
	bd = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bd
	aB = bd
	aC = aA
	goto aR
aS:
	m.StepsLeft = b - 1
	db = Fn5268(m, aB, ax, ay, az, aj)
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
	Fn5092(m, C, 25218859)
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
	dt = *(*int32)(unsafe.Add(a, _consts[85]))
	ak = dt
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5051(m, ak, 25375705, 0)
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
	dy = *(*int32)(unsafe.Add(a, _consts[84]))
	aJ = dy
	goto V
W:
	m.StepsLeft = b - 1
	Fn5051(m, aJ, 25375476, 0)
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
func Fn6749(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn6753(m, n, t)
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
	bI = Fn6748(m, n, C, -1, 27, aA, aA)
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
func Fn6775(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bD, bE, bF, bG, bH, c, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, f, L, aB, aC, al, am, l, E, aD, n, F, o int32
	var p, bV, bW, bX, bY, bZ, b0, b1, j, b2, b3, an, b4, b5, N, h int32
	var ao, b6, aE, b7, b8, b9, ca, cb, cc, cd, O, ce, cf, cg, ch, ci int32
	var cj, ck, cl, aF, aG, cm, cn, aH, co, cp, cq, cr, cs, ct, aI, cu int32
	var cv, cw, cx, cy, aJ, cz, i, cA, cB, P, Q, cC, aK, cD, cE, cF int32
	var cG, cH, R, cI, cJ, cK, cL, ap, aq, S, aL, cM, cN, cO, cP, cQ int32
	var cR, cS, aM, cT, cU, G, ar, as, cV, aN, at, cW, cX, aO, cY, cZ int32
	var c0, c1, c2, c3, c4, T, c5, c6, c7, aP, aQ, c8, aR, c9, da, aS int32
	var U, g, db, aT, aU, aV, au, V, k, q, dc, aW, aX, W, X, aY int32
	var r, Y, Z, dd, de, df, aZ, a0, H, a1, dg, dh, di, dj, dk, dl int32
	var dm, dn, do, aa, dp, dq, dr, ds, dt, du, dv, dw, a2, a3, dx, dy int32
	var a4, dz, dA, dB, dC, dD, dE, a5, dF, dG, dH, dI, dJ, a6, dK, a7 int32
	var ab, dL, av, a8, aw, a9, ba, bb, bc, bd, be, ac, ad, ae, dM, bf int32
	var bg, dN, bh, bi, bj, af, ag, I, J, K, dO, ah, dP, dQ, dR, dS int32
	var dT, bk, dU, bl, bm, ax, ai, aj, dV, dW, dX, dY, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, dZ, bx, d0, d1, d2, d3, d4, by, d5, d6 int32
	var ay, bz, d7, d8, d9, ea, eb, ec, ed, bA, ee, ef, ak, eg, az, aA int32
	var eh, bB, ei, ej, ek, el, em, en, eo, ep, bC, eq, er, es, et, eu int32
	var s, t, u, v, w, x, y, z, A, B, C, D, ev, ew, ex, ey int32
	var ez, eA, d, eB, eC, eD int32
	_, _ = dQ, dW
	e = 0
	bD = m.G1
	if bD == 2 {
		goto e
	}
	f = l0
	L = l1
	aB = e
	aC = e
	al = e
	am = e
	l = e
	E = e
	aD = e
	n = e
	F = e
	o = e
	p = e
f:
	bV = m.G1
	if bV == 2 {
		goto g
	}
	j = e
h:
	b2 = m.G1
	if b2 == 0 {
		goto i
	}
	N = aB
	h = aC
	ao = aD
j:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(j == aE) != 0 {
		goto k
	}
	i = am
l:
	cA = m.G1
	if cA == 0 {
		goto m
	}
	P = N
	Q = al
n:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	aR = P
p:
	c9 = m.G1
	if c9 == 0 {
		goto q
	}
	U = aR
	g = Q
r:
	db = m.G1
	if db == 0 {
		goto s
	}
	au = U
	V = h
	k = E
	q = F
t:
	dc = m.G1
	if dc == 0 {
		goto u
	}
	aW = V
	aX = l
	W = n
	X = o
v:
	aY = au
	r = aW
	Y = aX
	Z = p
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = m.G1
	if dd != 0 {
		goto x
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if de&32 != 0 {
		goto y
	}
	df = *(*int32)(unsafe.Add(a, uint32(X)))
	aZ = df
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ+r)))
	H = a0
	a1 = base.B2i32(a0&1 == 0)
A:
	dg = m.G1
	if a1|dg == 0 {
		goto B
	}
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(j == 2) != 0 {
		goto C
	}
	a7 = H
D:
	ab = a7
E:
	dL = m.G1
	if dL == 0 {
		goto F
	}
	a9 = r
	ba = Y
	bb = Z
G:
	bc = ab
	bd = a9
	be = ba
	ac = W
	ad = X
	ae = bb
H:
	dM = m.G1
	if dM == 0 {
		goto I
	}
	af = f
	ag = bc
	I = bd
	J = i
	K = be
J:
	dO = m.G1
	if dO == 0 {
		goto K
	}
	ah = af
L:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
N:
	dS = m.G1
	if dS == 0 {
		goto O
	}
	bl = ag
	bm = I
P:
	ax = ah
	ai = bl
	aj = bm
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 4) != 0 {
		goto R
	}
S:
	dY = m.G1
	if dY == 0 {
		goto T
	}
	bn = ax
	bo = ai
	bp = aj
	bq = J
	br = K
	bs = k
	bt = ac
	bu = q
	bv = ad
	bw = ae
U:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	m.StepsLeft = b
	return
e:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 52
	bH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = bI
	L = bU
	aB = bJ
	aC = bK
	al = bL
	am = bM
	l = bN
	E = bP
	aD = bO
	n = bQ
	F = bR
	o = bS
	p = bT
	goto f
a:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = D
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 52
	m.StepsLeft = b
	return
g:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	j = b1
	goto h
i:
	b3 = m.G0
	an = b3 - 16
	m.G0 = an
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	N = b5
	h = an
	ao = an
	goto j
k:
	b7 = m.G1
	if b7 == 2 {
		goto Y
	}
	O = N
Z:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto aa
	}
	aF = 0
ab:
	if base.B2i32(ce == 0)|base.B2i32(aF == 0) != 0 {
		goto ac
	}
	aH = O
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cz = m.G1
	if cz == 1 {
		s = f
		t = N
		u = h
		v = al
		w = am
		x = l
		y = E
		z = n
		A = F
		B = o
		C = p
		D = 0
		goto a
	}
	i = aJ
	goto l
Y:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto Z
af:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aG
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + aI
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = O
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aI
	aJ = 0
	goto b
aa:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aF = cl
	goto ab
ac:
	aG = 0
	m.StepsLeft = b - 1
	cm = Fn3979(m, aG, O)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto af
	}
	aH = cm
	goto ad
ae:
	aJ = aH
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	cB = *(*int32)(unsafe.Add(a, uint32(f)))
	P = cB
	Q = h + 8
	goto n
o:
	aK = 0
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	ap = P
	aq = 3403
	S = Q
	aL = aK
ah:
	cM = m.G1
	if cM == 2 {
		goto ai
	}
	aM = aK
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	ar = aq
	as = aL
al:
	cV = m.G1
	aN = 0
	if base.B2i32(cV == aN)|base.B2i32(aM == aN) != 0 {
		goto am
	}
	aO = S
an:
	cY = m.G1
	if cY == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aQ = 1
	c8 = m.G1
	if c8 == aQ {
		s = f
		t = P
		u = h
		v = Q
		w = i
		x = l
		y = E
		z = n
		A = F
		B = o
		C = p
		D = aQ
		goto a
	}
	aR = aP
	goto p
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(R)))
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ap = cI
	aq = cJ
	S = cK
	aL = cL
	goto ah
ap:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = at
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ap
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = as
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	aP = 0
	goto c
ai:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aM = cS
	goto aj
ak:
	cU = m.G0
	G = cU - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aq
	ar = G + 8
	as = G
	goto al
am:
	at = 0
	m.StepsLeft = b - 1
	cW = Fn9419(m, ap, 4442, at, ar, at)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto ap
	}
	aO = cW
	goto an
ao:
	m.G0 = as + 16
	aP = aO
	goto c
q:
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(da+12)))
	U = base.B2i32(1073741824 <= uint32(aS))
	g = aS
	goto r
s:
	if U != 0 {
		bn = f
		bo = U
		bp = h
		bq = i
		br = l
		bs = E
		bt = n
		bu = F
		bv = o
		bw = p
		goto U
	}
	aT = g << 2
	aU = (aT + 15) & -16
	aV = h - aU
	m.G0 = aV
	au = aU
	V = base.B2i32(g == 0)
	k = aV
	q = aT
	goto t
u:
	if V != 0 {
		bc = au
		bd = V
		be = l
		ac = n
		ad = o
		ae = p
		goto H
	}
	aW = 0
	aX = g
	W = i + 12
	X = i + 20
	goto v
x:
	H = aY
	a1 = Z
	goto A
y:
	aZ = W
	goto z
B:
	ab = H >> 1
	goto E
C:
	di = m.G1
	if di == 2 {
		goto aq
	}
	aa = H
ar:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto as
	}
	a2 = 0
at:
	if base.B2i32(dp == 0)|base.B2i32(a2 == 0) != 0 {
		goto au
	}
	a4 = aa
av:
	dz = m.G1
	if dz == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dK = m.G1
	if dK == 1 {
		s = f
		t = H
		u = r
		v = g
		w = i
		x = Y
		y = k
		z = W
		A = q
		B = X
		C = Z
		D = 2
		goto a
	}
	a7 = a6
	goto D
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aa = do
	goto ar
ax:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = a3
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a5
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aa
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a5
	a6 = 0
	goto d
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a2 = dw
	goto at
au:
	a3 = 0
	m.StepsLeft = b - 1
	dx = Fn7448(m, aa, a3)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		goto ax
	}
	a4 = dx
	goto av
aw:
	a6 = a4
	goto d
F:
	av = r + k
	*(*int32)(unsafe.Add(a, uint32(av))) = ab
	a8 = r + 4
	aw = Y - 1
	if aw != 0 {
		aY = ab
		r = a8
		Y = aw
		Z = av
		goto w
	}
	a9 = a8
	ba = aw
	bb = av
	goto G
I:
	bf = 12
	bg = f + bf
	dN = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(dN)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+bf)))
	bj = bi & 3
	af = base.B2i32(bj == 0)
	ag = bi
	I = bh
	J = bj
	K = bg
	goto J
K:
	if af != 0 {
		ax = af
		ai = ag
		aj = I
		goto Q
	}
	ah = 4 - J
	goto L
M:
	m.StepsLeft = b - 1
	dQ = Fn9534(m, I, 27751335, ah)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		s = ah
		t = ag
		u = I
		v = g
		w = J
		x = K
		y = k
		z = ac
		A = q
		B = ad
		C = ae
		D = 3
		goto a
	}
	goto N
O:
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	bk = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bl = dU
	bm = bk
	goto P
R:
	m.StepsLeft = b - 1
	dW = Fn9534(m, aj, k, q)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		s = ax
		t = ai
		u = aj
		v = g
		w = J
		x = K
		y = k
		z = ac
		A = q
		B = ad
		C = ae
		D = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(L+20))) = g
	*(*int32)(unsafe.Add(a, uint32(L+28))) = ai
	m.G0 = ao + 16
	m.StepsLeft = b
	return
V:
	bx = 0
	d0 = m.G1
	if d0 == 2 {
		goto ay
	}
	ay = 4
	bz = bx
az:
	d7 = m.G1
	if d7 == 2 {
		goto aA
	}
	bA = bx
aB:
	ee = m.G1
	if ee == 0 {
		goto aC
	}
	az = ay
	aA = bz
aD:
	eh = m.G1
	bB = 0
	if base.B2i32(eh == bB)|base.B2i32(bA == bB) != 0 {
		goto aE
	}
aF:
	ej = m.G1
	if ej == 0 {
		goto aG
	}
aH:
	et = m.G1
	if et == 1 {
		s = bn
		t = bo
		u = bp
		v = g
		w = bq
		x = br
		y = bs
		z = bt
		A = bu
		B = bv
		C = bw
		D = 5
		goto a
	}
	goto W
ay:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 8
	d4 = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(by)))
	d6 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	ay = d5
	bz = d6
	goto az
aI:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = az
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aA
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 8
	goto aH
aA:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bA = ed
	goto aB
aC:
	ef = m.G0
	ak = ef - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = ay
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g
	eg = *(*int32)(unsafe.Add(a, _consts[15]))
	az = eg
	aA = ak
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5051(m, az, 25350031, aA)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aI
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7149(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bE, bF, bG, bH, bI, c, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, t, p, aM, x, aN, af, ag, y, z, A, B, C, bV int32
	var bW, bX, bY, bZ, b0, b1, u, b2, b3, q, D, g, b4, aO, ah, b5 int32
	var b6, b7, b8, b9, ai, ca, cb, cc, d, j, aP, cd, ce, cf, cg, ch int32
	var ci, cj, aj, ck, E, cl, aQ, aR, F, aS, cm, aT, cn, co, aU, aV int32
	var aW, ak, G, cp, aX, cq, cr, H, cs, al, aY, ct, aZ, cu, a0, a1 int32
	var cv, cw, am, cx, a2, cy, cz, a3, a4, a5, a6, cA, cB, cC, cD, cE int32
	var cF, an, cG, cH, cI, a7, cJ, a8, cK, I, a9, cL, cM, cN, ba, ao int32
	var J, i, cO, cP, bb, k, l, n, o, h, ap, aq, ar, K, cQ, cR int32
	var cS, cT, as, cU, bc, cV, cW, r, L, s, cX, cY, N, v, cZ, c0 int32
	var bd, c1, O, c2, be, c3, c4, bf, bg, w, bh, at, c5, P, c6, bi int32
	var c7, Q, R, au, c8, c9, da, bj, av, aw, ax, db, dc, dd, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, de, bk, bl, df, bm, dg, dh, S, di int32
	var aH, aI, bn, dj, bo, dk, bp, bq, br, aJ, bs, bt, bu, bv, bw, bx int32
	var by, dl, dm, dn, do, dp, dq, dr, bz, ds, dt, aK, T, du, dv, dw int32
	var dx, dy, dz, dA, bA, dB, dC, bB, dD, bC, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, bD, dM, dN, dO, dP, dQ, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, dR, dS, dT, dU, dV, dW, e, dX, dY, dZ int32
	var aL int64
	f = 0
	bE = m.G1
	if bE == 2 {
		goto g
	}
	t = l0
	p = l1
	aM = f
	x = f
	aN = f
	af = f
	ag = f
	y = f
	z = f
	A = f
	B = f
	C = f
h:
	bV = m.G1
	if bV == 2 {
		goto i
	}
	u = f
j:
	b2 = m.G1
	if b2 == 0 {
		goto k
	}
	D = aM
	g = aN
l:
	b4 = m.G1
	aO = 0
	if base.B2i32(b4 == aO)|base.B2i32(u == aO) != 0 {
		goto m
	}
	a8 = D
n:
	cK = m.G1
	if cK == 0 {
		goto o
	}
	ao = a8
	J = af
	i = ag
p:
	cO = m.G1
	if cO == 0 {
		goto q
	}
	bb = p
	k = z
	l = A
	n = B
	o = C
r:
	h = bb
	ap = ao
	aq = x
	ar = J
	K = y
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = m.G1
	if cQ == 0 {
		goto t
	}
	r = ap
	L = aq
	s = ar
u:
	cX = m.G1
	if cX == 0 {
		goto v
	}
	N = L
	v = K
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
	O = N
y:
	c2 = m.G1
	if c2 == 0 {
		goto z
	}
	bf = r
	bg = O
A:
	w = bf
	bh = bg
	at = v
B:
	c5 = m.G1
	if c5 != 0 {
		goto C
	}
	P = base.B2i32(w != 24)
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	Q = P
	R = s
	au = at
F:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(u == 2) != 0 {
		goto G
	}
	bj = R
H:
	av = Q
	aw = bj
	ax = au
I:
	db = m.G1
	if db == 0 {
		goto J
	}
	ay = h
	az = w
	aA = av
	aB = aw
	aC = ax
	aD = k
	aE = l
	aF = n
	aG = o
c:
	de = m.G1
	if de == 0 {
		goto K
	}
	br = ay
	aJ = az
	bs = aA
	bt = aB
	bu = aC
	bv = aD
	bw = aE
	bx = aF
	by = aG
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
P:
	dQ = m.G1
	if dQ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 48
	bI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = bJ
	p = bU
	aM = bK
	x = bM
	aN = bL
	af = bN
	ag = bO
	y = bP
	z = bQ
	A = bR
	B = bS
	C = bT
	goto h
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = ae
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = ad
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 48
	m.StepsLeft = b
	return 0
i:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	u = b1
	goto j
k:
	b3 = m.G0
	q = b3 - 48
	m.G0 = q
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = aL
	D = q + 16
	g = q
	goto l
m:
	ah = 0
	b5 = m.G1
	if b5 == 2 {
		goto R
	}
	d = D
	j = ah
	aP = ah
S:
	cd = m.G1
	if cd == 2 {
		goto T
	}
	aj = ah
U:
	ck = m.G1
	if ck != 0 {
		goto V
	}
	E = base.B2i32(134217728 <= uint32(j))
W:
	cl = m.G1
	if cl == 0 {
		goto X
	}
	ak = j
	G = E
Y:
	cp = m.G1
	aX = 0
	if base.B2i32(cp == aX)|base.B2i32(aj == aX) != 0 {
		goto Z
	}
	H = ak
aa:
	cs = m.G1
	if cs == 0 {
		goto ab
	}
	a0 = H
	a1 = G
ac:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
	am = d
ae:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(aj == 1) != 0 {
		goto af
	}
ag:
	cz = m.G1
	if cz == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cJ = m.G1
	if cJ == 1 {
		U = p
		V = D
		W = x
		X = af
		Y = ag
		Z = y
		aa = z
		ab = A
		ac = B
		ad = C
		ae = 0
		goto a
	}
	a8 = a7
	goto n
R:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ai)))
	cb = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	d = ca
	j = cc
	aP = cb
	goto S
e:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a6
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(an))) = a3
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = a5
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a7 = 0
	goto d
T:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aj = cj
	goto U
V:
	E = aP
	goto W
X:
	if E != 0 {
		a0 = j
		a1 = E
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 27864064
	aQ = 32 - base.I32_clz(j)
	aR = 2
	if uint32(aR) < uint32(aQ) {
		goto ai
	}
	F = aR
aj:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	aS = F << 3
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aS)+uint32(_consts[86]))))
	*(*uint16)(unsafe.Add(a, uint32(d+1))) = uint16(cm)
	aT = int32(8) << (uint(F) % 32)
	cn = base.B2i32(uint32(j) < 16)
	if uint32(j) < 16 {
		goto ak
	}
	co = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[87])))
	aU = co << 2
	aV = aU
	aW = int32(int64(aT) + int64(aU))
al:
	ak = aV
	G = aW
	goto Y
ai:
	F = aQ
	goto aj
ak:
	aV = cn
	aW = aT
	goto al
Z:
	m.StepsLeft = b - 1
	cq = Fn5790(m, G)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		a3 = d
		a4 = ak
		a5 = G
		a6 = 0
		goto e
	}
	H = cq
	goto aa
ab:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = H
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 0
	al = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(al) < 5 {
		goto b
	}
	aY = int32(int64(int32(8)<<(uint(al)%32)) + int64(H))
	if aY == 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(al<<3)+uint32(_consts[87])))
	aZ = ct << 2
	if aZ == 0 {
		goto b
	}
	base.MemoryFill(m, aY, int32(0), aZ)
b:
	cu = 0
	*(*uint8)(unsafe.Add(a, uint32(d+3))) = uint8(cu)
	a7 = d
	goto d
ad:
	cw = *(*int32)(unsafe.Add(a, _consts[52]))
	am = cw
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5051(m, am, 25252519, 0)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cy = m.G1
	if cy == a2 {
		a3 = am
		a4 = a0
		a5 = a1
		a6 = a2
		goto e
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(p+4)))
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(I+86))))
	if a9&128 == 0 {
		goto am
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I+80)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM+32)))
	ba = cN
an:
	ao = a9
	J = base.B2i32(ba == 0)
	i = I
	goto p
am:
	cL = *(*int32)(unsafe.Add(a, uint32(I+88)))
	ba = int32(uint32(cL)>>13) & 127
	goto an
q:
	if J != 0 {
		ay = p
		az = ao
		aA = x
		aB = J
		aC = y
		aD = z
		aE = A
		aF = B
		aG = C
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	bb = 0
	k = cP & 2097152
	l = i + 88
	n = i + 86
	o = i + 80
	goto r
t:
	if ap&128 == 0 {
		goto ao
	}
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+24)))
	as = cT
ap:
	cU = base.B2i32(uint32(as) <= uint32(h))
	if uint32(as) <= uint32(h) {
		ay = h
		az = cU
		aA = aq
		aB = ar
		aC = K
		aD = k
		aE = l
		aF = n
		aG = o
		goto c
	}
	bc = h << 2
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = *(*int32)(unsafe.Add(a, uint32(bc+cV)))
	r = cW
	L = base.B2i32(k == 0)
	s = bc
	goto u
ao:
	cR = *(*int32)(unsafe.Add(a, uint32(l)))
	as = cR & 8191
	goto ap
v:
	if L != 0 {
		w = r
		bh = L
		at = K
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, _consts[88]))
	N = cY
	v = g + 44
	goto w
x:
	m.StepsLeft = b - 1
	c0 = Fn9399(m, N, r, v)
	a = m.M
	b = m.StepsLeft
	bd = 1
	c1 = m.G1
	if c1 == bd {
		U = h
		V = r
		W = N
		X = s
		Y = i
		Z = v
		aa = k
		ab = l
		ac = n
		ad = o
		ae = bd
		goto a
	}
	O = c0
	goto y
z:
	be = base.B2i32(O == 0)
	if O == 0 {
		br = h
		aJ = r
		bs = be
		bt = s
		bu = v
		bv = k
		bw = l
		bx = n
		by = o
		goto L
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bf = c4
	bg = be
	goto A
C:
	P = bh
	goto D
E:
	if P != 0 {
		av = P
		aw = s
		ax = at
		goto I
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bi+s+4)))
	Q = g + 16
	R = c7
	au = bi
	goto F
G:
	m.StepsLeft = b - 1
	c9 = Fn9448(m, Q, R)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		U = h
		V = w
		W = Q
		X = R
		Y = i
		Z = au
		aa = k
		ab = l
		ac = n
		ad = o
		ae = 2
		goto a
	}
	bj = c9
	goto H
J:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[89]))))
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	h = dc + h
	ap = dd
	aq = av
	ar = aw
	K = ax
	goto s
K:
	bk = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bl = 2
	df = *(*int32)(unsafe.Add(a, _consts[90]))
	if t == df {
		S = bl
		goto f
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(t+88))))
	if bm == 0 {
		S = bl
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(t+52)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg+bm<<2-4)))
	S = dh
f:
	if S != 2 {
		goto aq
	}
	aH = bk
ar:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	bn = int32(8) << (uint(aI) % 32)
	if 5 <= uint32(aI) {
		goto as
	}
	bo = bn
at:
	dk = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn5815(m, dk, bo)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + 48
	bp = 255
	if uint32(bp) <= uint32(aH) {
		goto au
	}
	bq = aH
av:
	m.StepsLeft = b
	return bq
aq:
	di = int32(*(*uint8)(unsafe.Add(a, uint32(S+90))))
	aH = bk + di
	goto ar
as:
	dj = *(*int32)(unsafe.Add(a, uint32(aI<<3)+uint32(_consts[87])))
	bo = int32(int64(dj<<2) + int64(bn))
	goto at
au:
	bq = bp
	goto av
M:
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	goto N
O:
	dn = m.G1
	if dn == 2 {
		goto aw
	}
	aK = 25224255
	T = g
ax:
	du = m.G1
	if du == 2 {
		goto ay
	}
	bA = 0
az:
	dB = m.G1
	if dB == 0 {
		goto aA
	}
aB:
	dD = m.G1
	bC = 0
	if base.B2i32(dD == bC)|base.B2i32(bA == bC) != 0 {
		goto aC
	}
aD:
	dF = m.G1
	if dF == 0 {
		goto aE
	}
aF:
	dP = m.G1
	if dP == 1 {
		U = br
		V = aJ
		W = bs
		X = bt
		Y = i
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		ad = by
		ae = 3
		goto a
	}
	goto P
aw:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(bz)))
	dt = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	aK = ds
	T = dt
	goto ax
aG:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aK
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = T
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	goto aF
ay:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bA = dA
	goto az
aA:
	dC = m.G0
	bB = dC - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = T
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5079(m, aK, T)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aG
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5082(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7416(m *base.Module, l0 int32, l1 int32) int32 {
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
	aX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aX
	cr = *(*int32)(unsafe.Add(a, _consts[58]))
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
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
	cR = Fn5614(m, W, T, U, a3, V, aB)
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
	Fn5615(m, k)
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
	e4 = Fn12616(m, base.F64_neg(P), i)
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
	di = Fn4483(m, av, au)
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
	Fn7401(m, ab, N, bn)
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
	ds = Fn10850(m, ac, 134, bo, d)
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
	e7 = Fn4249(m, ae)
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
	Fn5069(m, 25273488, 0)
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
	bx = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bx
	d3 = *(*int32)(unsafe.Add(a, _consts[58]))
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
	ey = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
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
	et = Fn5614(m, am, aj, ak, bC, al, aO)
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
	Fn5615(m, n)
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
	e8 = Fn12616(m, H, G)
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
	Fn10576(m, aq)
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
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn7889(m, c, l, d, V, i)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[92])))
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
	E = 25283211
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
	Fn5815(m, d, 56)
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
func Fn7980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, aZ, f, e, d int32
	var aa, ab, ac, a0, a1, a2, a3, a4, a5, a6, j, a7, a8, ad, ae, k int32
	var af, l, c, a9, ba, bb, ag, bc, bd, n, be, ah, ai, aj, bf, bg int32
	var J, K, bh, bi, ak, bj, o, bk, al, am, an, bl, bm, L, ao, bn int32
	var bo, A, bp, B, bq, ap, br, aq, z, N, C, bs, D, bt, bu, bv int32
	var E, bw, bx, ar, as, at, by, au, av, bz, bA, O, aw, ax, ay, bB int32
	var P, bC, bD, az, bE, bF, Q, R, S, T, bG, bH, bI, bJ, bK, bL int32
	var bM, aA, bN, bO, U, F, bP, bQ, bR, bS, bT, bU, bV, aB, bW, bX int32
	var aC, bY, aD, bZ, b0, b1, b2, b3, b4, b5, b6, aE, b7, b8, b9, ca int32
	var cb, aF, V, W, X, cc, G, cd, ce, cf, cg, ch, ci, aG, cj, ck int32
	var Y, H, cl, cm, cn, co, cp, cq, cr, aH, cs, ct, aI, cu, aJ, cv int32
	var cw, cx, cy, cz, cA, cB, cC, aK, cD, cE, cF, cG, cH, p, q, g int32
	var h, cI, aL, cJ, I, Z, cK, aM, cL, cM, cN, aN, cO, cP, aO, i int32
	var cQ, s, t, u, v, w, cR, cS, cT, cU, cV, cW, x, cX, cY, cZ int32
	y = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	f = l0
	e = l1
	d = l2
	aa = y
	ab = y
	ac = y
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	j = y
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	k = aa
	af = y
	l = ab
	c = ac
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
m:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(j == ag) != 0 {
		goto n
	}
	n = k
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	K = n
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	o = K
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	ao = o
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	A = ao
w:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	B = d
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	z = f
	N = B
	C = A
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	D = c
C:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	E = z
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	ar = E
G:
	as = ar
	at = D
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	O = as
	aw = N
	ax = C
	ay = at
J:
	bB = m.G1
	if bB == 0 {
		goto K
	}
	Q = O
	R = aw
	S = ax
	T = ay
L:
	bG = m.G1
	if bG == 0 {
		goto M
	}
N:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(j == 3) != 0 {
		goto O
	}
P:
	cb = m.G1
	if cb == 0 {
		goto Q
	}
	aF = Q
	V = R
	W = S
	X = T
R:
	cc = m.G1
	if cc == 0 {
		goto S
	}
	G = aF
T:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(j == 4) != 0 {
		goto U
	}
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	p = G
	q = V
	g = W
	h = X
b:
	cI = m.G1
	if cI == 0 {
		goto X
	}
	I = p
	Z = q
Y:
	cK = m.G1
	if I != 0 {
		goto Z
	}
	aM = 1
aa:
	if aM != 0 {
		goto ab
	}
ac:
	cP = m.G1
	if cP == 0 {
		goto ad
	}
	aO = h
ae:
	i = aO
a:
	cQ = m.G1
	if cQ == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	e = aV
	d = aW
	aa = aX
	ab = aZ
	ac = aY
	goto g
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = w
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = l
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	j = a6
	goto i
j:
	a8 = m.G0
	ad = a8 - 32
	m.G0 = ad
	ae = int32(uint32(d)>>8) & 255
	k = 0
	af = ae - 101
	l = ad
	c = ae
	goto k
l:
	switch af {
	case 0:
	case 1, 2, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15:
		p = f
		q = d
		g = k
		h = c
		goto b
	case 9:
		goto ag
	case 14:
		K = k
		goto q
	case 16:
		ao = k
		goto u
	default:
		A = k
		goto w
	}
	goto m
ag:
	ba = *(*int32)(unsafe.Add(a, _consts[93]))
	p = f
	q = d
	g = ba
	h = c
	goto b
n:
	m.StepsLeft = b - 1
	bc = Fn4577(m, 25312952)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		s = f
		t = d
		u = k
		v = c
		w = 0
		goto c
	}
	n = bc
	goto o
p:
	ah = base.B2i32(n < 0)
	if n < 0 {
		Q = ah
		R = d
		S = n
		T = c
		goto L
	}
	ai = 0
	if n < ai {
		J = ai
		goto d
	}
	aj = n & 16777215
	bf = *(*int32)(unsafe.Add(a, _consts[94]))
	if bf <= aj {
		J = 0
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aj<<4)+uint32(_consts[95])))
	J = bg
d:
	p = ah
	q = d
	g = J
	h = c
	goto b
r:
	m.StepsLeft = b - 1
	bi = Fn4577(m, 25317384)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bj = m.G1
	if bj == ak {
		s = f
		t = d
		u = K
		v = c
		w = ak
		goto c
	}
	o = bi
	goto s
t:
	al = base.B2i32(o < 0)
	if o < 0 {
		aF = al
		V = d
		W = o
		X = c
		goto R
	}
	am = 0
	if o < am {
		L = am
		goto e
	}
	an = o & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[94]))
	if bl <= an {
		L = 0
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[95])))
	L = bm
e:
	p = al
	q = d
	g = L
	h = c
	goto b
v:
	bo = *(*int32)(unsafe.Add(a, _consts[96]))
	p = f
	q = d
	g = bo
	h = c
	goto b
x:
	if c != 0 {
		p = f
		q = d
		g = A
		h = c
		goto b
	}
	B = base.B2i32(d&32 == 0)
	goto y
z:
	if B != 0 {
		O = f
		aw = B
		ax = A
		ay = c
		goto J
	}
	ap = e + 4
	br = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, _consts[93]))
	z = base.B2i32(br == aq)
	N = aq
	C = ap
	goto A
B:
	if z != 0 {
		as = z
		at = c
		goto H
	}
	D = 110
	goto C
D:
	m.StepsLeft = b - 1
	bu = Fn7981(m, e)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		s = z
		t = N
		u = C
		v = D
		w = 2
		goto c
	}
	E = bu
	goto E
F:
	bx = base.B2i32(E != 1)
	if E != 1 {
		i = D
		goto a
	}
	ar = bx
	goto G
I:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[93]))
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	if av == bz {
		i = au
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if bA != 1 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = av
	i = au
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ai
K:
	P = 0
	bC = *(*int32)(unsafe.Add(a, uint32(O+156)))
	bD = *(*int32)(unsafe.Add(a, _consts[0]))
	if bC != bD {
		i = P
		goto a
	}
	az = *(*int32)(unsafe.Add(a, _consts[93]))
	bE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if az == bE {
		i = P
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if bF != 1 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = az
	i = P
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto ak
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = 25312952
	goto N
O:
	bI = m.G1
	if bI == 2 {
		goto al
	}
	U = 25206430
	F = l
am:
	bP = m.G1
	if bP == 2 {
		goto an
	}
	aB = 0
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
	}
aq:
	bY = m.G1
	aD = 0
	if base.B2i32(bY == aD)|base.B2i32(aB == aD) != 0 {
		goto ar
	}
as:
	b0 = m.G1
	if b0 == 0 {
		goto at
	}
au:
	ca = m.G1
	if ca == 1 {
		s = Q
		t = R
		u = S
		v = T
		w = 3
		goto c
	}
	goto P
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 8
	bM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(aA)))
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	U = bN
	F = bO
	goto am
av:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = U
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = F
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	goto au
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = bV
	goto ao
ap:
	bX = m.G0
	aC = bX - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = F
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5079(m, U, F)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto av
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5082(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25317384
	G = l + 16
	goto T
U:
	ce = m.G1
	if ce == 2 {
		goto aw
	}
	Y = 25206430
	H = G
ax:
	cl = m.G1
	if cl == 2 {
		goto ay
	}
	aH = 0
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
aB:
	cu = m.G1
	aJ = 0
	if base.B2i32(cu == aJ)|base.B2i32(aH == aJ) != 0 {
		goto aC
	}
aD:
	cw = m.G1
	if cw == 0 {
		goto aE
	}
aF:
	cG = m.G1
	if cG == 1 {
		s = G
		t = V
		u = W
		v = X
		w = 4
		goto c
	}
	goto V
aw:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aG)))
	ck = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Y = cj
	H = ck
	goto ax
aG:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Y
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = H
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	goto aF
ay:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aH = cr
	goto az
aA:
	ct = m.G0
	aI = ct - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = H
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5079(m, Y, H)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aG
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5082(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aL = e + 4
	cJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	I = base.B2i32(g == cJ)
	Z = aL
	goto Y
Z:
	aM = cK
	goto aa
ab:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 5) != 0 {
		goto aH
	}
	aN = I
aI:
	cO = m.G1
	if base.B2i32(cO == 0)&base.B2i32(aN != 1) != 0 {
		i = h
		goto a
	}
	goto ac
aH:
	m.StepsLeft = b - 1
	cM = Fn7981(m, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		s = I
		t = Z
		u = g
		v = h
		w = 5
		goto c
	}
	aN = cM
	goto aI
ad:
	*(*int32)(unsafe.Add(a, uint32(Z))) = g
	aO = 0
	goto ae
af:
	m.G0 = l + 32
	m.StepsLeft = b
	return i
}
func Fn8135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dy = Fn8076(m, Z, aa)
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
	dG = Fn7422(m, O)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	d7 = Fn5770(m, 24)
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
	ea = Fn5617(m, Q, 8199, 24)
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
	b9 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b9
	ak = b9
	goto ay
az:
	m.StepsLeft = b - 1
	ef = Fn5616(m, ak, aj, 7, 24)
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
	ej = Fn5714(m, 0, 4)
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
	ez = Fn3981(m, ci, p)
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
	e3 = Fn5813(m, ap, U, 4, ao)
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
	e7 = Fn7617(m, d)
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
	fI = Fn5813(m, ax, V, 4, aw)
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
	fM = Fn7617(m, e)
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
	f0 = *(*int32)(unsafe.Add(a, _consts[97]))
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
	W = 3893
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
	gp = Fn8065(m, W, br, cR, -1)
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
	cS = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(X)+28)) = cS
	bx = X + 8
	by = cS
	goto by
bz:
	m.StepsLeft = b - 1
	gt = Fn11057(m, 5031, bx, bw, by)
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
	g2 = Fn10816(m, aG, bE, bF)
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
	Fn5225(m, bH)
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
	hz = Fn10816(m, aK, bL, bM)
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
	Fn5225(m, bO)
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
func Fn8175(m *base.Module, l0 int32) int32 {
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
	aB = base.B2i32(x == 27855952)
	if x == 27855952 {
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
	Fn5091(m, I, 27855952)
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
		y = 28506500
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
	aH = 28507996
ax:
	y = aH
	goto b
av:
	y = 28506496
	goto b
au:
	y = 28506492
	goto b
aw:
	aH = 28506428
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
	L = 27855952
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
	aO = Fn11109(m)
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
	bT = Fn5628(m, ai, af, ag, L)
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
	Fn5621(m, d, B)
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
	Fn5621(m, d, C)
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
	Fn5621(m, d, D)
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
	Fn5621(m, d, E)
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
	cG = Fn10914(m, R, aZ)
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
	Fn5621(m, d, o)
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
	Fn5092(m, G, 25282180)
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
func Fn8232(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, c, p, ap, q, aq, r, i, j, k, l, bh, bi, bj, bk, bl int32
	var bm, bn, A, bo, bp, T, g, n, bq, br, ar, as, at, B, U, au int32
	var C, bs, s, bt, av, V, W, X, bu, aw, bv, bw, ax, ay, bx, az int32
	var by, aA, aB, t, bz, aC, aD, aE, u, aF, D, v, E, aG, aH, o int32
	var w, aI, bA, aJ, bB, bC, aK, Y, bD, bE, aL, F, bF, bG, aM, aN int32
	var h, G, H, bH, x, I, bI, aO, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var J, bR, bS, bT, bU, bV, bW, bX, Z, bY, aP, bZ, b0, b1, aQ, b2 int32
	var aa, b3, aR, b4, b5, b6, b7, b8, aS, b9, ca, cb, cc, cd, ab, aT int32
	var ce, aU, aV, cf, aW, cg, ch, aX, aY, aZ, ci, a0, a1, ac, ad, ae int32
	var cj, y, K, L, N, O, P, Q, z, R, ck, cl, cm, S, cn, co int32
	var af, ag, ah, ai, aj, ak, al, am, an, ao, cp, cq, cr, cs, ct, cu int32
	var f, cv, cw, cx int32
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	p = d
	ap = d
	q = d
	aq = d
	r = d
	i = d
	j = d
	k = d
	l = d
g:
	bh = m.G1
	if bh == 2 {
		goto h
	}
	A = d
i:
	bo = m.G1
	if bo == 0 {
		goto j
	}
	g = ap
	n = aq
k:
	bq = m.G1
	if bq == 0 {
		goto l
	}
	B = p
	U = q
	au = n
	C = r
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	W = U
	X = au
o:
	bu = m.G1
	aw = 0
	if base.B2i32(bu == aw)|base.B2i32(A == aw) != 0 {
		goto p
	}
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	ax = W
	ay = X
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	aD = c
	aE = ax
	u = ay
	aF = C
	D = j
	v = k
	E = l
u:
	aG = aD
	aH = B
	o = aE
	w = aF
	aI = i
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = m.G1
	if bA == 0 {
		goto w
	}
	h = aG
	G = aH
	H = aI
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	x = G
	I = H
z:
	bI = m.G1
	if I != 0 {
		goto A
	}
	aO = 1
B:
	if aO != 0 {
		goto C
	}
	aV = x
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	a0 = h
	a1 = aV
F:
	ac = a0
	ad = a1
	ae = I
G:
	cj = m.G1
	if cj == 0 {
		goto H
	}
	y = ac
	K = ad
	L = o
	N = u
	O = w
	P = ae
	Q = D
	z = v
	R = E
a:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(A == 2) != 0 {
		goto I
	}
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	S = z
b:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+32))
	be = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = a7
	p = bf
	ap = bg
	q = a9
	aq = a8
	r = ba
	i = bb
	j = bc
	k = bd
	l = be
	goto g
c:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ao
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = an
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 40
	m.StepsLeft = b
	return 0
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	A = bn
	goto i
j:
	bp = m.G0
	T = bp - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = c
	g = T
	n = base.B2i32(c == 0)
	goto k
l:
	if n != 0 {
		y = c
		K = p
		L = q
		N = n
		O = r
		P = i
		Q = j
		z = k
		R = l
		goto a
	}
	if c&3 != 0 {
		y = c
		K = p
		L = q
		N = n
		O = r
		P = i
		Q = j
		z = k
		R = l
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if br&31 != 12 {
		y = c
		K = p
		L = q
		N = n
		O = r
		P = i
		Q = j
		z = k
		R = l
		goto a
	}
	ar = c + 16
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = as & -2
	B = at
	U = at
	au = ar
	C = as
	goto m
n:
	s = U
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = base.B2i32(s == 27856220)
	if s == 27856220 {
		ax = s
		ay = bt
		goto s
	}
	av = s + 52
	V = *(*int32)(unsafe.Add(a, uint32(av)))
	if V != 0 {
		s = V
		goto M
	}
	W = V
	X = av
	goto o
p:
	m.StepsLeft = b - 1
	Fn5091(m, B, 27856220)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		af = c
		ag = B
		ah = W
		ai = X
		aj = C
		ak = i
		al = j
		am = k
		an = l
		ao = 0
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	az = c + 20
	if C&1 == 0 {
		goto N
	}
	aA = az
O:
	aB = *(*int32)(unsafe.Add(a, _consts[81]))
	t = *(*int32)(unsafe.Add(a, uint32(aA+76)))
	bz = base.B2i32(t == 0)
	if t == 0 {
		S = aB
		goto b
	}
	aC = 0
	aD = bz
	aE = aC
	u = t + 12
	aF = aC
	D = t
	v = aB
	E = t + 20
	goto u
N:
	by = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = by
	goto O
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aJ&8192 == 0 {
		goto P
	}
	if uint32(int32(uint32(aJ)>>15)&127) <= uint32(o) {
		S = v
		goto b
	}
	aK = u
Q:
	Y = *(*int32)(unsafe.Add(a, uint32(aK+w)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if bD&32 != 0 {
		goto R
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	aL = bE
S:
	F = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if bF&32 != 0 {
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(F+20)))
	aM = bG
U:
	aN = *(*int32)(unsafe.Add(a, uint32(aM+12)))
	h = F
	G = aN
	H = base.B2i32(aN == 2)
	goto x
P:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if bB <= o {
		S = v
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	aK = bC
	goto Q
R:
	aL = Y + 12
	goto S
T:
	aM = F + 12
	goto U
y:
	if H != 0 {
		ac = h
		ad = G
		ae = H
		goto G
	}
	x = G >> 1
	I = 0
	goto z
A:
	aO = bI
	goto B
C:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 1) != 0 {
		goto V
	}
	aU = x
W:
	aV = aU
	goto D
V:
	bK = m.G1
	if bK == 2 {
		goto X
	}
	J = x
Y:
	bR = m.G1
	if bR == 2 {
		goto Z
	}
	Z = 0
aa:
	bY = m.G1
	aP = 0
	if base.B2i32(bY == aP)|base.B2i32(Z == aP) != 0 {
		goto ab
	}
ac:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(Z == 1) != 0 {
		goto ad
	}
	aa = J
ae:
	b3 = m.G1
	if b3 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = 1
	ce = m.G1
	if ce == aT {
		af = h
		ag = x
		ah = o
		ai = u
		aj = w
		ak = I
		al = D
		am = v
		an = E
		ao = aT
		goto c
	}
	aU = ab
	goto W
X:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	J = bQ
	goto Y
e:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + aS
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = J
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aS
	ab = 0
	goto d
Z:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = bX
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn12543(m)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aR = 0
		goto e
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	b1 = Fn12467(m, J)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b2 = m.G1
	if b2 == aQ {
		aR = aQ
		goto e
	}
	aa = b1
	goto ae
af:
	if aa != 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = aa
		ab = -1
		goto d
	}
	ab = 0
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cg = base.B2i32(aW&32 == 0)
	if aW&32 == 0 {
		goto ag
	}
	aX = h + 12
ah:
	aY = 12
	*(*int32)(unsafe.Add(a, uint32(aX+aY))) = 2
	aZ = g + aY
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aZ
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = ci
	a1 = cg
	goto F
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aX = ch
	goto ah
H:
	aG = ac
	aH = ad
	o = o + 1
	w = w + 4
	aI = ae
	goto v
I:
	m.StepsLeft = b - 1
	Fn5092(m, y, 25248470)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		af = y
		ag = K
		ah = L
		ai = N
		aj = O
		ak = P
		al = Q
		am = z
		an = R
		ao = 2
		goto c
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, _consts[81])) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 4
	co = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m.G0 = g + 16
	m.StepsLeft = b
	return co
}
func Fn8272(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b6, b7, b8, b9, ca, s, cb, cc, cd, ce, cf, cg, ch, c, C int32
	var bc, bd, D, E, v, ci, cj, ck, cl, cm, cn, co, d, cp, cq, be int32
	var w, l, cr, cs, bf, bg, ar, p, S, ct, F, bh, as, at, au, cu int32
	var bi, cv, cw, bj, av, cx, T, aw, cy, bk, ax, G, ay, n, o, cz int32
	var U, az, aA, cA, bl, cB, cC, t, cD, cE, bm, bn, bo, cF, cG, V int32
	var q, W, cH, X, cI, cJ, cK, cL, cM, Y, cN, cO, cP, cQ, aB, bp int32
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
	C = r
	bc = r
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
	ar = C
	p = w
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
	q = G
	W = p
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
	K = q
	L = z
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
	cc = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(s)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c = cb
	C = ch
	bc = cg
	bd = cc
	D = cd
	E = ce
	v = cf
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
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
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
		K = C
		L = w
		N = D
		O = E
		P = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = C
		L = w
		N = D
		O = E
		P = v
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if cs&31 != 12 {
		A = c
		K = C
		L = w
		N = D
		O = E
		P = v
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	ar = bg
	p = bg
	S = bf
	goto s
t:
	F = ar
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = base.B2i32(F == 27856156)
	if F == 27856156 {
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
	Fn5091(m, p, 27856156)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		e = c
		f = at
		g = p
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
		aU = T
		aV = p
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
	if U == 27856156 {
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
	Fn5091(m, p, 27856156)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cB = m.G1
	if cB == bl {
		e = c
		f = G
		g = p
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
	q = cF
	W = bo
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
		f = q
		g = W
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
	c0 = Fn7593(m, aB)
	a = m.M
	b = m.StepsLeft
	Z = c0
	aD = aC + 15
	aE = 0
	aF = aC
	goto aw
ax:
	m.StepsLeft = b - 1
	c2 = Fn10575(m, Z, aD, 4932)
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
	aI = 25379179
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
		f = q
		g = W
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
	dC = Fn9527(m, 120)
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
	Fn9378(m, x, aO, aI, ae)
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
	aQ = 25284543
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
		f = q
		g = z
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
	ef = Fn9373(m, aP, aQ, ag)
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
	et = Fn8304(m, y, q)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		e = y
		f = q
		g = z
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
	ew = Fn9534(m, J, 25332276, bL)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == bL {
		e = J
		f = q
		g = z
		h = t
		i = n
		j = o
		k = 6
		goto a
	}
	goto W
Y:
	m.StepsLeft = b - 1
	Fn5092(m, A, 25188871)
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
	eX = Fn7593(m, aZ)
	a = m.M
	b = m.StepsLeft
	al = eX
	a1 = a0 + 15
	a2 = 0
	a3 = a0
	goto a5
a6:
	m.StepsLeft = b - 1
	eZ = Fn10575(m, al, a1, 4932)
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
	a5 = 25331528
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
	fz = Fn9527(m, 120)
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
	Fn9378(m, B, bb, a5, aq)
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
func Fn8426(m *base.Module, l0 int32, l1 int32) {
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
	aX = base.B2i32(E == 27856624)
	if E == 27856624 {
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
	Fn5091(m, S, 27856624)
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
	cc = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ap = 4018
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
	cz = Fn5265(m, an, ao, ap, aq, G)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a9 != 0 {
		au = a9
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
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
	be = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = be
	cS = *(*int32)(unsafe.Add(a, uint32(be+76)))
	m.G0 = av + bd
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 0
	cT = *(*int32)(unsafe.Add(a, _consts[60]))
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
	ay = 4018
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
	dg = Fn5265(m, aw, ax, ay, az, K)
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
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	if bl != 0 {
		aD = bl
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, _consts[9]))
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
	dP = *(*int32)(unsafe.Add(a, _consts[60]))
	X = dP
	goto aI
aJ:
	m.StepsLeft = b - 1
	dR = Fn7613(m, p, X)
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
	dU = *(*int32)(unsafe.Add(a, _consts[13]))
	Y = dU
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5051(m, Y, 25377321, 0)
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
	bu = Fn11109(m)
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
	eb = Fn3981(m, 2, Z)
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
	ef = Fn3981(m, 2, P)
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
	ei = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	goto X
Y:
	bA = 0
	ek = m.G1
	if ek == 2 {
		goto aT
	}
	aN = 4019
	aO = ab
	aP = 4020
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
	eF = Fn5265(m, aN, aO, aP, aQ, Q)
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
	Fn5092(m, R, 25264218)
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
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aR = 27859760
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
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+uint32(_consts[98]))))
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
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[98]))))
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
	b6 = base.B2i32(uint32(an) < 27859928)
	if uint32(an) < 27859928 {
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
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aC = *(*int32)(unsafe.Add(a, _consts[99]))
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
	bI = Fn9026(m, J, x, q, B, C, v)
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
	Fn9001(m, bM)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn12709(m, c)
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
	Fn12709(m, c)
	a = m.M
	b = m.StepsLeft
	goto l
af:
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn9001(m, bR)
	a = m.M
	b = m.StepsLeft
	goto a
ag:
	bQ = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn12709(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto a
ah:
	bP = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn9001(m, bP)
	a = m.M
	b = m.StepsLeft
	goto a
ai:
	bO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn9001(m, bO)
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
	Fn12709(m, bN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, S)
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
	Fn12709(m, R)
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
	s = Fn12707(m, 44)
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
	bY = Fn9015(m, x, B, C, v)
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
	Fn9001(m, b2)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12709(m, d)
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
	Fn12709(m, d)
	a = m.M
	b = m.StepsLeft
	goto m
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9001(m, b7)
	a = m.M
	b = m.StepsLeft
	goto b
ao:
	b6 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12709(m, b6)
	a = m.M
	b = m.StepsLeft
	goto b
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn9001(m, b5)
	a = m.M
	b = m.StepsLeft
	goto b
aq:
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9001(m, b4)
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
	Fn12709(m, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, Y)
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
	Fn12709(m, X)
	a = m.M
	b = m.StepsLeft
	goto b
O:
	m.StepsLeft = b - 1
	b9 = Fn9026(m, L, x, q, B, C, v)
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
	w = Fn12707(m, 44)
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
	Fn9001(m, cd)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn12709(m, e)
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
	Fn9001(m, ck)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn12709(m, f)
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
	Fn12709(m, e)
	a = m.M
	b = m.StepsLeft
	goto n
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn9001(m, ci)
	a = m.M
	b = m.StepsLeft
	goto c
ay:
	ch = *(*int32)(unsafe.Add(a, uint32(e+36)))
	m.StepsLeft = b - 1
	Fn12709(m, ch)
	a = m.M
	b = m.StepsLeft
	goto c
az:
	cg = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn9001(m, cg)
	a = m.M
	b = m.StepsLeft
	goto c
aA:
	cf = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cf)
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
	Fn12709(m, ce)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, aa)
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
	Fn12709(m, Z)
	a = m.M
	b = m.StepsLeft
	goto c
d:
	m.StepsLeft = b - 1
	Fn12709(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
aC:
	cp = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cp)
	a = m.M
	b = m.StepsLeft
	goto d
aD:
	co = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn12709(m, co)
	a = m.M
	b = m.StepsLeft
	goto d
aE:
	cn = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn9001(m, cn)
	a = m.M
	b = m.StepsLeft
	goto d
aF:
	cm = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cm)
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
	Fn12709(m, cl)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, ac)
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
	Fn12709(m, ab)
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
	Fn9001(m, cu)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn12709(m, g)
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
	Fn12709(m, g)
	a = m.M
	b = m.StepsLeft
	goto p
aL:
	cz = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cz)
	a = m.M
	b = m.StepsLeft
	goto e
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(g+36)))
	m.StepsLeft = b - 1
	Fn12709(m, cy)
	a = m.M
	b = m.StepsLeft
	goto e
aN:
	cx = *(*int32)(unsafe.Add(a, uint32(g+24)))
	m.StepsLeft = b - 1
	Fn9001(m, cx)
	a = m.M
	b = m.StepsLeft
	goto e
aO:
	cw = *(*int32)(unsafe.Add(a, uint32(g+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cw)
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
	Fn12709(m, cv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, ae)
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
	Fn12709(m, ad)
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
	Fn9001(m, cC)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn12709(m, h)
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
	Fn12709(m, h)
	a = m.M
	b = m.StepsLeft
	goto q
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cH)
	a = m.M
	b = m.StepsLeft
	goto f
aT:
	cG = *(*int32)(unsafe.Add(a, uint32(h+36)))
	m.StepsLeft = b - 1
	Fn12709(m, cG)
	a = m.M
	b = m.StepsLeft
	goto f
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(h+24)))
	m.StepsLeft = b - 1
	Fn9001(m, cF)
	a = m.M
	b = m.StepsLeft
	goto f
aV:
	cE = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cE)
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
	Fn12709(m, cD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, ah)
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
	Fn12709(m, ag)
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
	Fn9001(m, cK)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn12709(m, i)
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
	Fn9001(m, cR)
	a = m.M
	b = m.StepsLeft
	bd = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn12709(m, j)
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
	Fn12709(m, i)
	a = m.M
	b = m.StepsLeft
	goto r
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cP)
	a = m.M
	b = m.StepsLeft
	goto g
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(i+36)))
	m.StepsLeft = b - 1
	Fn12709(m, cO)
	a = m.M
	b = m.StepsLeft
	goto g
a3:
	cN = *(*int32)(unsafe.Add(a, uint32(i+24)))
	m.StepsLeft = b - 1
	Fn9001(m, cN)
	a = m.M
	b = m.StepsLeft
	goto g
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cM)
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
	Fn12709(m, cL)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, ak)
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
	Fn12709(m, aj)
	a = m.M
	b = m.StepsLeft
	goto g
h:
	m.StepsLeft = b - 1
	Fn12709(m, j)
	a = m.M
	b = m.StepsLeft
	goto s
a6:
	cW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cW)
	a = m.M
	b = m.StepsLeft
	goto h
a7:
	cV = *(*int32)(unsafe.Add(a, uint32(j+36)))
	m.StepsLeft = b - 1
	Fn12709(m, cV)
	a = m.M
	b = m.StepsLeft
	goto h
a8:
	cU = *(*int32)(unsafe.Add(a, uint32(j+24)))
	m.StepsLeft = b - 1
	Fn9001(m, cU)
	a = m.M
	b = m.StepsLeft
	goto h
a9:
	cT = *(*int32)(unsafe.Add(a, uint32(j+8)))
	m.StepsLeft = b - 1
	Fn9001(m, cT)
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
	Fn12709(m, cS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12709(m, am)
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
	Fn12709(m, al)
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
func Fn9084(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aW, aX, aY, aZ, a0, p, a1, a2, a3, a4, a5, L, x, aj, ak int32
	var al, a6, a7, a8, a9, ba, bb, bc, d, bd, be, N, O, P, bf, q int32
	var am, Q, R, y, S, z, f, T, bg, an, ao, bh, bi, U, bj, bk int32
	var ap, aq, r, A, s, B, bl, V, bm, bn, W, bo, bp, ar, c, C int32
	var bq, as, br, bs, l, bt, bu, at, e, n, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, D, bE, bF, bG, bH, bI, bJ, bK, X, bL, au, bM, bN int32
	var bO, av, bP, Y, bQ, aw, bR, bS, bT, bU, bV, ax, bW, bX, bY, bZ int32
	var b0, Z, b1, ay, b2, aa, E, b3, b4, b5, az, b6, b7, F, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, G, cg, ch, ci, cj, ck, cl, cm, ab, cn int32
	var aA, co, cp, cq, aB, cr, ac, cs, aC, ct, cu, cv, cw, cx, aD, cy int32
	var cz, cA, cB, cC, ad, cD, aE, H, cE, t, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, I, cO, cP, cQ, cR, cS, cT, cU, ae, cV, aF, cW, cX int32
	var cY, aG, cZ, af, c0, aH, c1, c2, c3, c4, c5, aI, c6, c7, c8, c9 int32
	var da, ag, db, aJ, dc, dd, aK, u, aL, aM, de, aN, df, dg, dh, di int32
	var aO, o, dj, dk, aP, aQ, dl, dm, dn, do, dp, aR, J, dq, dr, ds int32
	var dt, du, dv, dw, dx, dy, K, dz, dA, dB, dC, dD, dE, dF, ah, dG int32
	var aS, dH, dI, dJ, aT, dK, ai, dL, aU, dM, dN, dO, dP, dQ, aV, dR int32
	var dS, dT, dU, dV, dW, dX, g, h, i, j, k, dY, dZ, d0, d1, d2 int32
	var d3, v, d4, d5, d6 int32
	_, _ = df, dm
	w = 0
	aW = m.G1
	if aW == 2 {
		goto m
	}
	L = l0
	x = l1
	aj = w
	ak = w
	al = w
n:
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	d = w
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	y = L
	S = x
	z = aj
	f = ak
	T = al
r:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(d == an) != 0 {
		goto s
	}
	U = y
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
	r = U
	A = S
	s = z
	B = T
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	W = B
x:
	bo = m.G1
	if bo == 0 {
		goto y
	}
	c = A
	C = W
z:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	l = C
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	e = r
	n = s
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	ay = n
G:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	E = ay
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	az = E
K:
	b6 = m.G1
	if b6 == 0 {
		goto L
	}
	F = az
M:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
	aE = F
O:
	H = aE
c:
	cE = m.G1
	if cE != 0 {
		goto P
	}
	t = base.B2i32((e|c)&1 == 0)
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	aJ = t
T:
	dc = m.G1
	dd = m.G1
	if dd != 0 {
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)+156))
	u = aK
	aL = base.B2i32(base.B2i32(aK != 1)&c == 0)
V:
	if aL != 0 {
		goto W
	}
	aM = 1
X:
	if aM != 0 {
		goto Y
	}
	o = u
Z:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto aa
	}
	aP = base.B2i32(base.B2i32(o != 2)&e == 0)
ab:
	if aP != 0 {
		goto ac
	}
	aQ = 1
ad:
	if aQ != 0 {
		goto ae
	}
	J = o
af:
	dq = m.G1
	if base.B2i32(dq == 0)&base.B2i32(4294967293 < uint32(J-3)) != 0 {
		goto b
	}
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 9) != 0 {
		goto ag
	}
b:
	dX = m.G1
	if dX == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
m:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	L = a1
	x = a5
	aj = a2
	ak = a3
	al = a4
	goto n
a:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = k
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 20
	m.StepsLeft = b
	return
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	d = bc
	goto p
q:
	be = m.G0
	N = be - 160
	m.G0 = N
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(L)))
	bf = base.B2i32(P < O)
	if P < O {
		Q = x
		R = bf
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	am = base.B2i32(q == 0)
	if q == 0 {
		Q = q
		R = am
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[100])) = q
	*(*int32)(unsafe.Add(a, _consts[101])) = P
	Q = q
	R = am
h:
	y = N + 8
	S = Q
	z = O
	f = N
	T = R
	goto r
s:
	ao = 0
	m.StepsLeft = b - 1
	bh = Fn12441(m, ao, y)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		g = y
		h = S
		i = z
		j = T
		k = ao
		goto a
	}
	U = bh
	goto t
u:
	if U == -1 {
		goto aj
	}
	ap = z
ak:
	aq = 0
	r = aq
	A = aq
	s = ap
	B = f + 8
	goto v
aj:
	bk = *(*int32)(unsafe.Add(a, _consts[81]))
	ap = base.B2i32(bk == 8)
	goto ak
w:
	V = 1
	m.StepsLeft = b - 1
	bm = Fn12441(m, V, B)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == V {
		g = r
		h = A
		i = s
		j = B
		k = V
		goto a
	}
	W = bm
	goto x
y:
	if W == -1 {
		goto al
	}
	ar = A
am:
	c = ar
	C = f + 8
	goto z
al:
	bp = *(*int32)(unsafe.Add(a, _consts[81]))
	ar = base.B2i32(bp == 8)
	goto am
A:
	as = 2
	m.StepsLeft = b - 1
	br = Fn12441(m, as, C)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		g = r
		h = c
		i = s
		j = C
		k = as
		goto a
	}
	l = br
	goto B
C:
	if l == -1 {
		goto an
	}
	at = r
ao:
	e = at
	n = base.B2i32(s == 0)
	goto D
an:
	bu = *(*int32)(unsafe.Add(a, _consts[81]))
	at = base.B2i32(bu == 8)
	goto ao
E:
	if n != 0 {
		H = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 58
	H = -1
	goto c
F:
	bx = m.G1
	if bx == 2 {
		goto ap
	}
	D = n
aq:
	bE = m.G1
	if bE == 2 {
		goto ar
	}
	X = 0
as:
	bL = m.G1
	au = 0
	if base.B2i32(bL == au)|base.B2i32(X == au) != 0 {
		goto at
	}
au:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(X == 1) != 0 {
		goto av
	}
	Y = D
aw:
	bQ = m.G1
	if bQ == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b1 = m.G1
	if b1 == 1 {
		g = e
		h = c
		i = n
		j = l
		k = 3
		goto a
	}
	ay = Z
	goto G
ap:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	D = bD
	goto aq
i:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aw
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ax
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = D
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ax
	Z = 0
	goto d
ar:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	X = bK
	goto as
at:
	m.StepsLeft = b - 1
	Fn12543(m)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aw = 0
		goto i
	}
	goto au
av:
	m.StepsLeft = b - 1
	bO = Fn12467(m, D)
	a = m.M
	b = m.StepsLeft
	av = 1
	bP = m.G1
	if bP == av {
		aw = av
		goto i
	}
	Y = bO
	goto aw
ax:
	if Y != 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = Y
		Z = -1
		goto d
	}
	Z = 0
	goto d
H:
	aa = *(*int32)(unsafe.Add(a, uint32(f)+152))
	if aa == 0 {
		H = aa
		goto c
	}
	E = aa
	goto I
J:
	m.StepsLeft = b - 1
	b4 = Fn77(m, E, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		g = e
		h = c
		i = E
		j = l
		k = 4
		goto a
	}
	az = b4
	goto K
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+152))
	F = b7
	goto M
N:
	b9 = m.G1
	if b9 == 2 {
		goto ay
	}
	G = F
az:
	cg = m.G1
	if cg == 2 {
		goto aA
	}
	ab = 0
aB:
	cn = m.G1
	aA = 0
	if base.B2i32(cn == aA)|base.B2i32(ab == aA) != 0 {
		goto aC
	}
aD:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ab == 1) != 0 {
		goto aE
	}
	ac = G
aF:
	cs = m.G1
	if cs == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cD = m.G1
	if cD == 1 {
		g = e
		h = c
		i = F
		j = l
		k = 5
		goto a
	}
	aE = ad
	goto O
ay:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	G = cf
	goto az
j:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aC
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aD
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = G
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + aD
	ad = 0
	goto e
aA:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ab = cm
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn12543(m)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aC = 0
		goto j
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cq = Fn12467(m, G)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cr = m.G1
	if cr == aB {
		aC = aB
		goto j
	}
	ac = cq
	goto aF
aG:
	if ac != 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = ac
		ad = -1
		goto e
	}
	ad = 0
	goto e
P:
	t = H
	goto Q
R:
	if t != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 58
	goto b
S:
	cH = m.G1
	if cH == 2 {
		goto aH
	}
	I = t
aI:
	cO = m.G1
	if cO == 2 {
		goto aJ
	}
	ae = 0
aK:
	cV = m.G1
	aF = 0
	if base.B2i32(cV == aF)|base.B2i32(ae == aF) != 0 {
		goto aL
	}
aM:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ae == 1) != 0 {
		goto aN
	}
	af = I
aO:
	c0 = m.G1
	if c0 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	db = m.G1
	if db == 1 {
		g = e
		h = c
		i = t
		j = l
		k = 6
		goto a
	}
	aJ = ag
	goto T
aH:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	I = cN
	goto aI
k:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aH
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aI
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = I
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aI
	ag = 0
	goto f
aJ:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ae = cU
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn12543(m)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aH = 0
		goto k
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	cY = Fn12467(m, I)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cZ = m.G1
	if cZ == aG {
		aH = aG
		goto k
	}
	af = cY
	goto aO
aP:
	if af != 0 {
		*(*int32)(unsafe.Add(a, _consts[81])) = af
		ag = -1
		goto f
	}
	ag = 0
	goto f
U:
	u = aJ
	aL = c
	goto V
W:
	aM = dc
	goto X
Y:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(d == 7) != 0 {
		goto aQ
	}
aR:
	dh = m.G1
	if dh != 0 {
		goto aS
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aO = di
aT:
	o = aO
	goto Z
aQ:
	aN = 1
	m.StepsLeft = b - 1
	df = Fn77(m, u, aN)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == aN {
		g = e
		h = c
		i = u
		j = l
		k = 7
		goto a
	}
	goto aR
aS:
	aO = u
	goto aT
aa:
	aP = e
	goto ab
ac:
	aQ = dj
	goto ad
ae:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(d == 8) != 0 {
		goto aU
	}
aV:
	do = m.G1
	if do != 0 {
		goto aW
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)+156))
	aR = dp
aX:
	J = aR
	goto af
aU:
	m.StepsLeft = b - 1
	dm = Fn77(m, o, 2)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		g = e
		h = c
		i = o
		j = l
		k = 8
		goto a
	}
	goto aV
aW:
	aR = o
	goto aX
ag:
	ds = m.G1
	if ds == 2 {
		goto aY
	}
	K = J
aZ:
	dz = m.G1
	if dz == 2 {
		goto a0
	}
	ah = 0
a1:
	dG = m.G1
	aS = 0
	if base.B2i32(dG == aS)|base.B2i32(ah == aS) != 0 {
		goto a2
	}
a3:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ah == 1) != 0 {
		goto a4
	}
	ai = K
a5:
	dL = m.G1
	if dL == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		g = e
		h = c
		i = J
		j = l
		k = 9
		goto a
	}
	goto b
aY:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	K = dy
	goto aZ
l:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aU
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + aV
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = K
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + aV
	goto g
a0:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	ah = dF
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn12543(m)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aU = 0
		goto l
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	dJ = Fn12467(m, K)
	a = m.M
	b = m.StepsLeft
	aT = 1
	dK = m.G1
	if dK == aT {
		aU = aT
		goto l
	}
	ai = dJ
	goto a5
a6:
	if ai == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = ai
	goto g
ah:
	m.G0 = f + 160
	goto ai
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, a4, a5, a6, a7, a8, b, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, f, l, w, ai, aj, ak int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, bs, bt, bu int32
	var bv, bw, bx, by, ay, bz, az, aA, aB, aC, aD, aE, aF, aG, x, y int32
	var aH, F, G, H, I, J, aI, aJ, h, g, n, K, L, o, p, bA int32
	var bB, z, bC, bD, bE, bF, bG, q, N, r, bH, bI, aK, bJ, O, P int32
	var i, bK, aL, aM, bL, aN, bM, bN, bO, A, Q, B, j, k, bP, aO int32
	var bQ, bR, s, bS, aP, bT, bU, aQ, t, u, v, C, bV, bW, aR, aS int32
	var R, bX, S, T, U, V, W, bY, aT, X, aU, aV, aW, aX, aY, bZ int32
	var aZ, D, Y, Z, aa, ab, ac, b0, ad, ae, af, E, ag, ah, b1, a0 int32
	var a1, a2, a3, b2, b3, b4, b5, b6, b7, c, b8, b9, ca int32
	d = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	f = l0
	l = l1
	w = l2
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
	ax = d
f:
	bs = m.G1
	if bs == 2 {
		goto g
	}
	ay = d
h:
	bz = m.G1
	if bz == 0 {
		goto i
	}
	aE = al
	aF = am
	aG = ao
	x = ap
	y = aq
	aH = ar
	F = as
	G = at
	H = au
	I = av
j:
	J = ai
	aI = aj
	aJ = ak
	h = aE
	g = aF
	n = an
	K = aG
	L = aH
	o = aw
	p = ax
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bA = m.G1
	if bA == 0 {
		goto l
	}
	N = aI
	r = aJ
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	O = J
	P = N
	i = K
o:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	A = O
	Q = P
	B = n
	j = o
	k = p
q:
	bP = m.G1
	aO = 0
	if base.B2i32(bP == aO)|base.B2i32(ay == aO) != 0 {
		goto r
	}
	s = B
s:
	bS = m.G1
	if bS != 0 {
		goto t
	}
	aP = -2
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if k != bT {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(y)))
	if j != bU {
		D = aP
		Y = g
		Z = s
		aa = i
		ab = j
		ac = k
		goto b
	}
	aQ = base.B2i32(s == 0)
u:
	t = s
	u = j
	v = k
	C = aQ
c:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	S = C
	T = t
	U = i
	V = u
	W = v
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	aT = S
	X = g
	aU = T
	aV = U
	aW = V
	aX = W
y:
	if X != 0 {
		goto z
	}
	aY = r
A:
	bZ = m.G1
	if bZ != 0 {
		goto B
	}
	aZ = aY
C:
	D = aZ
	Y = X
	Z = aU
	aa = aV
	ab = aW
	ac = aX
b:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	ad = D
	ae = Y
	af = Z
	E = aa
	ag = ab
	ah = ac
d:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 76
	a8 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	br = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = a9
	l = br
	w = ba
	ai = bb
	aj = bc
	ak = bd
	al = be
	am = bf
	an = bh
	ao = bg
	ap = bi
	aq = bj
	ar = bk
	as = bl
	at = bm
	au = bn
	av = bo
	aw = bp
	ax = bq
	goto f
F:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = k
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 76
	m.StepsLeft = e
	return 0
g:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ay = by
	goto h
i:
	az = f + 20
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = -1
	aC = f + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	aE = int32(int64(aB<<(uint(aD)%32))^int64(aB)) & l
	aF = aA
	aG = aD
	x = f + 12
	y = f + 16
	aH = l
	F = aC
	G = f + 2
	H = az
	I = aA
	goto j
l:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = int32(int64(g) + int64(int32(8)<<(uint(bB)%32)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	switch bC {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bG
a:
	N = base.B2i32(uint32(q) < 2)
	r = q
	goto m
I:
	bF = *(*int32)(unsafe.Add(a, uint32(z+h<<2)))
	q = bF
	goto a
H:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(z+h<<1))))
	q = bE
	goto a
G:
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(z+h))))
	q = bD
	goto a
n:
	if N != 0 {
		S = J
		T = n
		U = K
		V = o
		W = p
		goto w
	}
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	aK = I + r<<3
	bJ = *(*int32)(unsafe.Add(a, uint32(aK-16)))
	O = aK
	P = base.B2i32(bJ == l)
	i = bI
	goto o
p:
	aL = 0
	if P == aL {
		t = n
		u = o
		v = p
		C = aL
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O-12)))
	if w == aM {
		t = n
		u = o
		v = p
		C = 1
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = f + 3
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	bN = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	A = aM
	Q = aN
	B = bO
	j = bL
	k = bM
	goto q
r:
	m.StepsLeft = e - 1
	bQ = m.T0[B].(func(*base.Module, int32, int32) int32)(m, w, A)
	a = m.M
	e = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto F
	}
	s = bQ
	goto s
t:
	aQ = A
	goto u
v:
	bW = *(*int32)(unsafe.Add(a, uint32(x)))
	if bW != i {
		goto J
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = base.B2i32(g != aR)
	R = (aS | C) & 1
	if R != 0 {
		aT = R
		X = aS
		aU = t
		aV = i
		aW = u
		aX = v
		goto y
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ad = R
	ae = aR
	af = t
	E = bX
	ag = u
	ah = v
	goto d
J:
	m.StepsLeft = e
	return -2
x:
	if r != 0 {
		ad = S
		ae = g
		af = T
		E = U
		ag = V
		ah = W
		goto d
	}
	m.StepsLeft = e
	return -1
z:
	aY = -2
	goto A
B:
	aZ = aT
	goto C
D:
	m.StepsLeft = e
	return D
E:
	a0 = int32(uint32(L) >> 11)
	a1 = a0 + h*5 + 1
	a2 = -1
	a3 = int32(int64(a2<<(uint(E)%32)) ^ int64(a2))
	J = ad
	aI = a1
	aJ = a3
	h = a1 & a3
	g = ae
	n = af
	K = E
	L = a0
	o = ag
	p = ah
	goto k
}
func Fn9497(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bU, bV, bW, bX, bY, n, bZ, b0, b1, b2, b3, b4, b5, c, aN int32
	var aO, K, aP, L, o, b6, b7, b8, b9, ca, cb, cc, p, cd, ce, aQ int32
	var aR, E, an, q, cf, cg, aS, aT, N, ch, ci, O, ao, cj, aU, ap int32
	var ck, cl, cm, cn, co, P, cp, cq, cr, cs, e, F, Q, aV, ct, cu int32
	var cv, cw, cx, cy, cz, aq, cA, cB, aW, r, aX, cC, cD, cE, cF, cG int32
	var cH, aY, aZ, cI, cJ, cK, ar, cL, as, cM, cN, a0, a1, cO, cP, cQ int32
	var cR, cS, cT, R, cU, cV, cW, cX, cY, cZ, a2, u, S, c0, c1, f int32
	var G, at, c2, a3, a4, T, U, c3, a5, c4, c5, a6, c6, a7, V, c7 int32
	var a8, a9, c8, c9, au, ba, da, bb, bc, bd, i, db, be, W, dc, X int32
	var dd, de, df, dg, dh, v, di, dj, dk, dl, dm, dn, av, Y, Z, aa int32
	var bf, bg, do, dp, dq, dr, ds, dt, du, aw, dv, dw, ax, bh, dx, dy int32
	var dz, ab, ac, ay, dA, bi, bj, dB, dC, j, dD, dE, bk, ad, ae, az int32
	var dF, bl, bm, bn, dG, bo, bp, bq, br, dH, bs, dI, dJ, bt, bu, bv int32
	var bw, dK, dL, dM, dN, dO, dP, w, dQ, dR, dS, bx, dT, g, dU, af int32
	var dV, ag, H, dW, dX, dY, dZ, d0, ah, d1, d2, d3, d4, s, by, bz int32
	var ai, d5, d6, d7, d8, d9, ea, eb, aj, ec, ed, bA, ee, aA, h, bB int32
	var ef, bC, aB, ak, eg, aC, eh, bD, ei, ej, al, ek, el, bE, em, aD int32
	var en, bF, bG, eo, ep, eq, aE, aF, aG, er, es, et, eu, ev, ew, am int32
	var ex, ey, ez, bH, eA, I, eB, bI, eC, eD, aH, J, aI, aJ, aK, aL int32
	var aM, eE, bJ, eF, eG, bK, bL, d, bM, bN, bO, bP, eH, eI, eJ, eK int32
	var k, eL, x, y, z, A, B, C, D, eM, eN, eO, eP, eQ, eR, t int32
	var eS, eT, eU int32
	var bQ, bR, bS, bT int64
	l = 0
	bU = m.G1
	if bU == 2 {
		goto q
	}
	c = l0
	aN = l
	aO = l
	K = l
	aP = l
	L = l
	o = l
r:
	b6 = m.G1
	if b6 == 2 {
		goto s
	}
	p = l
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	E = aN
	an = aO
	q = aP
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	O = E
	ao = an
x:
	cj = m.G1
	aU = 0
	if base.B2i32(cj == aU)|base.B2i32(p == aU) != 0 {
		goto y
	}
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	u = O
	S = ao
B:
	c0 = m.G1
	if c0 == 0 {
		goto C
	}
	f = S
	G = K
	at = L
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	T = u
	U = at
F:
	c3 = m.G1
	if U != 0 {
		goto G
	}
	a5 = 1
H:
	if a5 != 0 {
		goto I
	}
	V = T
J:
	c7 = m.G1
	if c7 == 0 {
		goto K
	}
	bb = V
	bc = U
L:
	bd = bb
	i = bc
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	W = bd
O:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
	g = W
Q:
	dU = m.G1
	if dU == 0 {
		goto R
	}
	af = G
S:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	I = o
U:
	eB = m.G1
	if eB == 0 {
		goto V
	}
	aI = g
	aJ = f
	aK = af
	aL = i
	aM = I
W:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(p == 4) != 0 {
		goto X
	}
	bK = aI
Y:
	bL = c
	d = bK
	bM = aJ
	bN = aK
	bO = aL
	bP = aM
Z:
	eH = m.G1
	if eH == 0 {
		goto aa
	}
ab:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(p == 5) != 0 {
		goto ac
	}
ad:
	k = d
a:
	eL = m.G1
	if eL == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = bZ
	aN = b5
	aO = b0
	K = b1
	aP = b2
	L = b3
	o = b4
	goto r
b:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = D
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = C
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 28
	m.StepsLeft = b
	return 0
s:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	p = cc
	goto t
u:
	ce = m.G0
	aQ = ce - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	E = aR
	an = base.B2i32(aR&256 == 0)
	q = aQ
	goto v
w:
	if an == 0 {
		goto af
	}
	cg = base.B2i32(c == 0)
	if c == 0 {
		N = cg
		goto d
	}
	aS = c & 3
	if aS != 0 {
		N = aS
		goto d
	}
	aT = base.B2i32(E&31 != 26)
	if E&31 != 26 {
		N = aT
		goto d
	}
	if E&127002 == 53274 {
		N = aT
		goto d
	}
	k = c
	goto a
af:
	k = c
	goto a
d:
	ch = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ch&67633150 != 0 {
		ci = 0
		*(*uint8)(unsafe.Add(a, uint32(q)+11)) = uint8(ci)
		O = q + 11
		ao = N
		goto x
	}
	k = c
	goto a
y:
	ap = 0
	ck = m.G1
	if ck == 2 {
		goto ag
	}
	e = c
	F = 4452
	Q = O
	aV = ap
ah:
	ct = m.G1
	if ct == 2 {
		goto ai
	}
	aq = ap
aj:
	cA = m.G1
	if cA == 0 {
		goto ak
	}
	r = aV
	aX = ap
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
an:
	cH = m.G1
	aY = 0
	if base.B2i32(cH == aY)|base.B2i32(aq == aY) != 0 {
		goto ao
	}
ap:
	cJ = m.G1
	if cJ == 0 {
		goto g
	}
h:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	ar = F
ar:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(aq == 1) != 0 {
		goto as
	}
g:
	cN = m.G1
	if cN == 0 {
		goto at
	}
i:
	cX = m.G1
	if cX == 1 {
		x = c
		y = O
		z = ao
		A = K
		B = L
		C = o
		D = 0
		goto b
	}
	goto z
ag:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(P)))
	cq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	e = cp
	F = cq
	Q = cr
	aV = cs
	goto ah
j:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = a1
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	goto i
ai:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aq = cz
	goto aj
ak:
	cB = m.G0
	aW = cB - 16
	m.G0 = aW
	r = aW
	aX = base.B2i32(e == 0)
	goto al
am:
	if aX != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	if cD&30 != 2 {
		goto c
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(e+80)))
	if bQ == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cG = Fn4376(m, bQ)
	a = m.M
	b = m.StepsLeft
	if cG == 0 {
		goto h
	}
c:
	goto an
au:
	cE = *(*int32)(unsafe.Add(a, _consts[8]))
	if cE != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	cF = Fn8345(m)
	a = m.M
	b = m.StepsLeft
	if cF != 0 {
		goto c
	}
	goto h
ao:
	aZ = 1
	m.StepsLeft = b - 1
	Fn10669(m, e, F, Q, aZ)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aZ {
		a0 = F
		a1 = 0
		goto j
	}
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	ar = r + 4
	goto ar
as:
	as = 1
	m.StepsLeft = b - 1
	Fn10669(m, e, 4960, ar, as)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == as {
		a0 = ar
		a1 = as
		goto j
	}
	goto g
at:
	m.G0 = r + 16
	goto i
A:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+11)))
	if cZ == 1 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)))
		u = a2
		S = a2 & 8192
		goto B
	}
	k = c
	goto a
C:
	if S != 0 {
		aI = u
		aJ = S
		aK = K
		aL = L
		aM = o
		goto W
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = c1
	G = base.B2i32(uint32(u&532676608) < 12582912)
	at = 1
	goto D
E:
	if G != 0 {
		bd = u
		i = at
		goto M
	}
	a3 = 127
	a4 = int32(uint32(u)>>22) & a3
	T = a4
	U = base.B2i32(a4 != a3)
	goto F
G:
	a5 = c3
	goto H
I:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(p == 1) != 0 {
		goto av
	}
	a7 = T
aw:
	V = a7
	goto J
av:
	m.StepsLeft = b - 1
	c5 = Fn4576(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c6 = m.G1
	if c6 == a6 {
		x = c
		y = T
		z = f
		A = G
		B = U
		C = o
		D = a6
		goto b
	}
	a7 = c5
	goto aw
K:
	a8 = 0
	if V < a8 {
		au = a8
		goto k
	}
	a9 = V & 16777215
	c8 = *(*int32)(unsafe.Add(a, _consts[94]))
	if c8 <= a9 {
		au = 0
		goto k
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(a9<<4)+uint32(_consts[95])))
	au = c9
k:
	ba = au + 12
	da = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = ba
	bc = da
	goto L
N:
	be = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = be
	W = be
	goto O
P:
	X = 0
	dd = m.G1
	if dd == 2 {
		goto ax
	}
	av = W
	Y = X
	Z = 8197
	aa = 24
	bf = X
	bg = X
ay:
	do = m.G1
	if do == 2 {
		goto az
	}
	aw = X
aA:
	dv = m.G1
	if dv == 0 {
		goto aB
	}
	ab = av
	ac = bf
	ay = bg
aC:
	dA = m.G1
	bi = 0
	if base.B2i32(dA == bi)|base.B2i32(aw == bi) != 0 {
		goto aD
	}
	j = ab
aE:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if j&3 != 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if ad&31 != 26 {
		goto e
	}
	if ad&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ad & -131078
	bm = ad
	bn = bk
aG:
	dG = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	bo = bm
	bp = bn
	bq = base.B2i32(dG&64 == 0)
aH:
	if bq != 0 {
		goto aI
	}
	br = 1
aJ:
	if br != 0 {
		goto aK
	}
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dT = m.G1
	if dT == 1 {
		x = c
		y = W
		z = f
		A = G
		B = i
		C = o
		D = 2
		goto b
	}
	g = bx
	goto Q
ax:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 24
	dh = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	dj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	av = di
	Y = dn
	Z = dj
	aa = dk
	bf = dl
	bg = dm
	goto ay
m:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = bw
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ay
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 24
	bx = 0
	goto l
az:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aw = du
	goto aA
aB:
	dw = m.G0
	ax = dw - 16
	m.G0 = ax
	bh = 12
	dx = *(*int32)(unsafe.Add(a, uint32(av+28)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx+bh)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+328)))
	ab = dz
	ac = ax
	ay = ax + bh
	goto aC
aD:
	bj = 1
	m.StepsLeft = b - 1
	dB = Fn5614(m, ab, Y, Z, bj, aa, ay)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == bj {
		bt = ab
		bu = Z
		bv = aa
		bw = 0
		goto m
	}
	j = dB
	goto aE
aF:
	bo = Z
	bp = aa
	bq = Y
	goto aH
e:
	ae = int32(uint32(bk-12) >> 2)
	az = 127
	dF = base.B2i32(uint32(ae) < uint32(az))
	if uint32(ae) < uint32(az) {
		goto aN
	}
	bl = az
aO:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bl<<19 | 1610612736
	bm = dF
	bn = ae
	goto aG
aN:
	bl = ae
	goto aO
aI:
	br = dD
	goto aJ
aK:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(aw == 1) != 0 {
		goto aP
	}
aQ:
	goto aL
aP:
	m.StepsLeft = b - 1
	Fn5615(m, j)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dI = m.G1
	if dI == bs {
		bt = j
		bu = bo
		bv = bp
		bw = bs
		goto m
	}
	goto aQ
aM:
	m.G0 = ac + 16
	bx = j
	goto l
R:
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 0
	af = g + 16
	goto S
T:
	ag = 1
	H = 0
	dW = m.G1
	if dW == 2 {
		goto aR
	}
	s = f
	by = H
	bz = H
	ai = H
aS:
	d5 = m.G1
	if d5 == 2 {
		goto aT
	}
	aj = H
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	aA = by
	h = bz
	bB = H
	bS = 0
aW:
	ef = m.G1
	if ef == 0 {
		goto aX
	}
	aC = ai
aY:
	eh = m.G1
	bD = 0
	if base.B2i32(eh == bD)|base.B2i32(aj == bD) != 0 {
		goto aZ
	}
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	al = aC
a2:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aj == 1) != 0 {
		goto a3
	}
	aD = s
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	bF = aD
	bG = al
a6:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aj == 2) != 0 {
		goto a7
	}
a8:
	eq = m.G1
	if eq == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G1
	if eA == 1 {
		x = c
		y = g
		z = f
		A = af
		B = i
		C = o
		D = 3
		goto b
	}
	I = bH
	goto U
aR:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	d2 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	s = d1
	by = d4
	bz = d2
	ai = d3
	goto aS
f:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aG
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(am))) = aE
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aA
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 16
	bH = 0
	goto n
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	aj = eb
	goto aU
aV:
	ed = m.G0
	bA = ed - 32
	m.G0 = bA
	bR = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(ag)
	ee = *(*int32)(unsafe.Add(a, _consts[15]))
	aA = ee
	h = bA
	bB = base.I32_wrap_i64(int64(uint64(bR) >> 32))
	bS = bR
	goto aW
aX:
	if bB != 0 {
		ak = ai
		goto o
	}
	bT = base.I64_extend_i32_u(ag) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(bT)>>32)) != 0 {
		ak = ai
		goto o
	}
	bC = base.I32_wrap_i64(bS)
	aB = bC + base.I32_wrap_i64(bT)
	if uint32(bC) <= uint32(aB) {
		al = aB
		goto a2
	}
	ak = aB
o:
	m.StepsLeft = b - 1
	eg = Fn5600(m)
	a = m.M
	b = m.StepsLeft
	if eg != 0 {
		bF = s
		bG = ak
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	aC = ak
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5601(m, aA, 25281065, h)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aE = s
		aF = aC
		aG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	el = Fn5790(m, al)
	a = m.M
	b = m.StepsLeft
	bE = 1
	em = m.G1
	if em == bE {
		aE = s
		aF = al
		aG = bE
		goto f
	}
	aD = el
	goto a4
a5:
	m.G0 = h + 32
	bH = aD
	goto n
a7:
	m.StepsLeft = b - 1
	Fn5602(m)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		aE = bF
		aF = bG
		aG = 2
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	bI = c + 16
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eC&32 != 0 {
		goto ba
	}
	aH = bI
bb:
	J = f + i
	if J == 0 {
		goto p
	}
	if J == 0 {
		goto p
	}
	base.MemoryCopy(m, I, aH, J)
p:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = J - 1
	bL = J
	d = g
	bM = f
	bN = aH
	bO = i
	bP = I
	goto Z
ba:
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	aH = eD
	goto bb
X:
	bJ = 1
	m.StepsLeft = b - 1
	eF = Fn9546(m, 0, c, bJ)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bJ {
		x = c
		y = aI
		z = aJ
		A = aK
		B = aL
		C = aM
		D = 4
		goto b
	}
	bK = eF
	goto Y
aa:
	if d == 0 {
		k = d
		goto a
	}
	if d&3 != 0 {
		k = d
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eI&8 != 0 {
		k = d
		goto a
	}
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn10576(m, d)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		x = bL
		y = d
		z = bM
		A = bN
		B = bO
		C = bP
		D = 5
		goto b
	}
	goto ad
ae:
	m.G0 = q + 16
	m.StepsLeft = b
	return k
}
func Fn9587(m *base.Module, l0 int32, l1 int32) {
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
	a9 = Fn4576(m, h)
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
	Fn9533(m, i)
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
	bw = Fn4600(m, v)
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
	Fn4607(m, i, v)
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
	Fn5195(m, i)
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
	bU = Fn4576(m, h)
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
	bX = *(*int32)(unsafe.Add(a, _consts[94]))
	if bX <= at {
		q = 0
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at<<4)+uint32(_consts[95])))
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
	b4 = Fn4576(m, h)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[94]))
	if b7 <= aE {
		D = 0
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[95])))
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
func Fn9626(m *base.Module, l0 int32, l1 int32) int32 {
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
	co = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cp = Fn4594(m)
	a = m.M
	b = m.StepsLeft
	ao = co
	ap = cp
	goto ai
aj:
	m.StepsLeft = b - 1
	cr = Fn9489(m, ao, U, an, ap)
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
	cH = *(*int32)(unsafe.Add(a, _consts[2]))
	W = cH
	X = cG
	goto q
r:
	m.StepsLeft = b - 1
	cJ = Fn9526(m, W, X)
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
	dh = Fn5770(m, aC)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bn = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bn
	af = bn
	goto aw
ax:
	m.StepsLeft = b - 1
	dl = Fn5616(m, af, ae, 5, F)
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
	br = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = br
	ag = br
	goto aC
aD:
	m.StepsLeft = b - 1
	dq = Fn5616(m, ag, ae, 8197, 24)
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
	du = Fn5818(m, ah, s, ah, ah)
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
	dN = Fn4576(m, J)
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
	dQ = Fn4608(m, e, aj)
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
	dW = Fn4576(m, v)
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
	dZ = Fn9623(m, e, v)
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
	d4 = Fn4608(m, O, f)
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
func Fn9826(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bv = Fn7642(m, R)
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
	bB = *(*int32)(unsafe.Add(a, _consts[102]))
	T = bB
	U = r + 32
	goto t
u:
	m.StepsLeft = b - 1
	Fn5051(m, T, 25249879, U)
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
	aM = 25274464
al:
	h = aM
	goto B
ak:
	aM = 25184452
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
	bX = *(*int32)(unsafe.Add(a, _consts[13]))
	am = bX
	goto ar
as:
	aQ = 0
	m.StepsLeft = b - 1
	Fn5051(m, am, 25218666, aQ)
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
	ce = Fn4232(m, -1)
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
	ch = Fn7477(m, d, W)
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
	ck = Fn4232(m, -1)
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
	cn = Fn4204(m, G, d, v)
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
	dH = Fn7451(m, d)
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
	cP = Fn8570(m, s, aa, av, aw)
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
	cU = Fn9866(m, ab)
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
	c0 = Fn9866(m, ad)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[102]))
	ae = c3
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5051(m, ae, 25249908, B)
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
	c8 = *(*int32)(unsafe.Add(a, _consts[102]))
	aA = c8
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5051(m, aA, 25249831, 0)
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
	do = *(*int32)(unsafe.Add(a, _consts[102]))
	ag = do
	ah = r + 16
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5051(m, ag, 25249810, ah)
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
	dt = *(*int32)(unsafe.Add(a, _consts[15]))
	aE = dt
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5051(m, aE, 25274339, r)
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
func Fn10338(m *base.Module, l0 int32) int32 {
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
	if O == 27867104 {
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
	Fn5091(m, y, 27867104)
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
	Fn5092(m, g, 25267161)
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
	bW = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bX = Fn7594(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	ae = bW
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5051(m, ae, 25386514, w)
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
	Fn9533(m, d)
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
	cg = *(*int32)(unsafe.Add(a, _consts[103]))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = cg
	cU = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = cU
	S = f + 8
	goto z
A:
	m.StepsLeft = b - 1
	ci = Fn10345(m, f, S)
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
	Fn5621(m, d, E)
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
	Fn5621(m, d, F)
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
	Fn5621(m, d, G)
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
	Fn5621(m, d, H)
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
	Fn5195(m, d)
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
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	aw = cH
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5051(m, aw, 25213317, 0)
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
func Fn10364(m *base.Module, l0 int32) int32 {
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
	if Y == 27867104 {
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
	Fn5091(m, N, 27867104)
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
	Fn5092(m, j, 25267161)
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
	cR = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	cS = Fn7594(m, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K))) = cS
	ap = cR
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5051(m, ap, 25386514, K)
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
	dp = Fn4273(m, ac, ax, 47)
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
	dF = Fn10850(m, x, 3697, bj, p)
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
	d5 = Fn7642(m, ad)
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
	eo = Fn4214(m, d, ag, bz, 8, 0, 64)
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
		eK = *(*int32)(unsafe.Add(a, _consts[57]))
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
	eM = Fn4189(m, ah, 2, bL)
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
func Fn10490(m *base.Module, l0 int32) {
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
	bM = *(*int32)(unsafe.Add(a, uint32(aw<<2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bN = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aC = *(*int32)(unsafe.Add(a, _consts[105]))
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	if aD != 0 {
		E = aD
		goto f
	}
	m.StepsLeft = b - 1
	aE = Fn11109(m)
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
	aL = *(*int32)(unsafe.Add(a, _consts[8]))
	if aL != 0 {
		ag = aL
		goto g
	}
	m.StepsLeft = b - 1
	aM = Fn11109(m)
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
	Fn11453(m, ah, G, ai, ai, D)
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
	cr = *(*int32)(unsafe.Add(a, _consts[106]))
	I = cr
	v = f + 12
	goto w
x:
	m.StepsLeft = b - 1
	ct = Fn9399(m, I, 25404259, v)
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
	cz = Fn9399(m, w, i, x)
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
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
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
	g = *(*int32)(unsafe.Add(a, _consts[105]))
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
	Fn10068(m, g, aS)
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
	Fn10050(m, g+40)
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
	Fn10474(m, z)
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
	Fn5815(m, a8, a9)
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
func Fn10723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cR = Fn10709(m, c, J)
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
	dd = Fn10709(m, X, Y)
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
	dk = Fn5096(m, Z, 27869976)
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
	dp = Fn5096(m, aa, 27870040)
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
	ds = *(*int32)(unsafe.Add(a, _consts[105]))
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
	dw = Fn10087(m, Q)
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
	d7 = *(*int32)(unsafe.Add(a, _consts[107]))
	ak = d7
	al = bM
	goto a3
a4:
	if ak == 0 {
		goto ba
	}
	d9 = *(*int32)(unsafe.Add(a, _consts[108]))
	if d9 == 0 {
		a8 = ak
		goto l
	}
	m.StepsLeft = b - 1
	bN = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = bN
	am = bN
	goto a5
ba:
	a8 = 28490624
	goto l
a6:
	m.StepsLeft = b - 1
	eb = Fn11163(m, am)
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
	ev = Fn9399(m, ap, R, S)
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
	eE = Fn10718(m, az, J, 0)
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
	E = 27869976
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
	Fn5091(m, aH, E)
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
	Fn5092(m, j, bc)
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
	G = 27870040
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
	Fn5091(m, aP, G)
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
	Fn5092(m, k, bg)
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
	f4 = *(*int32)(unsafe.Add(a, _consts[105]))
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
func Fn10891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	b1 = Fn5617(m, ag, I, ah)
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
	Fn5621(m, Q, r)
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
	Fn5723(m, Q)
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
	Fn5621(m, S, e)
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
	Fn5621(m, d, g)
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
	Fn5621(m, d, g)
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
	dv = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dw = Fn5770(m, 24)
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
	dz = Fn5617(m, D, 8199, 24)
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
	be = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	Z = be
	goto aV
aW:
	m.StepsLeft = b - 1
	dE = Fn5616(m, Z, Y, 7, 24)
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
	dI = Fn5714(m, 0, 4)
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
	Fn5621(m, d, i)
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
	Fn3996(m, G, aA, g)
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
func Fn11070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var d, g, Z, k, aF, aG, aH, aI, aJ, bT, bU, bV, bW, bX, bY, bZ int32
	var j, b0, b1, e, y, aa, aK, aL, aM, aN, b2, b3, aO, b4, ab, c int32
	var ac, h, J, z, b5, aP, b6, b7, l, b8, b9, aQ, ca, cb, cc, cd int32
	var ce, aR, cf, cg, K, aS, ch, ci, ad, cj, ck, cl, cm, cn, co, cp int32
	var cq, aT, cr, cs, aU, ct, cu, cv, cw, cx, cy, cz, aV, cA, cB, cC int32
	var aW, aX, cD, n, cE, aY, ae, af, cF, aZ, cG, ag, cH, cI, a0, A int32
	var B, C, cJ, cK, cL, ah, cM, D, L, N, O, cN, ai, cO, cP, cQ int32
	var cR, cS, a1, cT, cU, a2, a3, cV, cW, cX, cY, cZ, c0, c1, a4, c2 int32
	var c3, a5, c4, P, Q, c5, c6, a6, R, c7, a7, c8, c9, a8, aj, da int32
	var db, dc, dd, de, df, dg, a9, dh, di, dj, ba, dk, ak, dl, dm, S int32
	var dn, al, do, dp, bb, am, bc, bd, be, bf, dq, dr, T, ds, an, dt int32
	var bg, ao, ap, bh, du, E, dv, dw, U, dx, dy, aq, ar, as, o, V int32
	var dz, dA, F, dB, G, dC, dD, dE, dF, dG, W, dH, dI, dJ, dK, H int32
	var bi, bj, bk, dL, dM, dN, dO, dP, dQ, dR, bl, dS, dT, bm, bn, bo int32
	var bp, dU, bq, br, bs, dV, dW, dX, at, bt, au, av, aw, bu, bv, ax int32
	var dY, bw, dZ, d0, d1, d2, d3, d4, d5, d6, X, d7, d8, d9, bx, ea int32
	var ay, eb, ec, az, ed, by, aA, aB, bz, ee, I, ef, eg, Y, eh, ei int32
	var aC, ej, ek, el, em, en, eo, ep, eq, aD, er, es, et, eu, ev, ew int32
	var ex, bA, ey, bB, ez, aE, eA, bC, bD, eB, eC, eD, eE, eF, eG, eH int32
	var bE, eI, eJ, eK, eL, eM, eN, eO, p, q, r, s, t, u, v, w int32
	var eP, eQ, eR, eS, eT, eU, i, eV, eW, eX int32
	x = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	d = l0
	g = l1
	Z = l2
	k = l3
	aF = x
	aG = x
	aH = x
	aI = x
	aJ = x
l:
	bT = m.G1
	if bT == 2 {
		goto m
	}
	j = x
n:
	b0 = m.G1
	if b0 == 0 {
		goto o
	}
	c = aF
	ac = aG
	h = aH
	J = aI
	z = aJ
p:
	b5 = m.G1
	aP = 0
	if base.B2i32(b5 == aP)|base.B2i32(j == aP) != 0 {
		goto q
	}
	l = ac
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	n = J
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	ae = l
	af = z
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	A = k
	B = ae
	C = af
z:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	ah = d
B:
	cM = m.G1
	if cM == 0 {
		am = ah
		bc = g
		bd = A
		be = B
		bf = C
		goto C
	}
	D = ah
	L = A
	N = B
	O = C
D:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	ak = g
F:
	dl = m.G1
	if dl == 0 {
		goto G
	}
	S = ak
H:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(j == 4) != 0 {
		goto I
	}
	bb = D
J:
	am = bb
	bc = S
	bd = L
	be = N
	bf = O
C:
	dq = m.G1
	if dq == 0 {
		goto K
	}
	aq = am
	ar = bc
	as = bd
	o = be
	V = bf
L:
	dz = m.G1
	if dz == 0 {
		goto M
	}
	F = h
N:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
	ay = aq
P:
	eb = m.G1
	if eb == 0 {
		goto Q
	}
	aC = ar
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(j == 6) != 0 {
		goto S
	}
T:
	eO = m.G1
	if eO == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bK
	g = bS
	Z = bL
	k = bM
	aF = bN
	aG = bO
	aH = bP
	aI = bR
	aJ = bQ
	goto l
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = w
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 36
	m.StepsLeft = b
	return 0
m:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = bZ
	goto n
o:
	b1 = m.G0
	e = b1 - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 2
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 10
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	aK = 12
	aL = *(*int32)(unsafe.Add(a, uint32(y+aK)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(y+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aM+aK)))
	aO = base.B2i32(b2 != b3)
	if aO == aa {
		goto V
	}
	ab = aa
W:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	c = e
	ac = ab
	h = y
	J = aO
	z = aL
	goto p
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(aN+48)))
	ab = b4
	goto W
q:
	m.StepsLeft = b - 1
	b6 = Fn5790(m, 98328)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		p = d
		q = g
		r = k
		s = ac
		t = h
		u = J
		v = z
		w = 0
		goto a
	}
	l = b6
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l
	goto t
u:
	aQ = 0
	ca = m.G1
	if ca == 2 {
		goto X
	}
	K = l
	aS = aQ
Y:
	ch = m.G0
	ci = m.G1
	if ci != 0 {
		goto Z
	}
	ad = ch
aa:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	aT = aQ
ac:
	if base.B2i32(cj == 0)|base.B2i32(aT == 0) != 0 {
		goto ad
	}
	aU = K
ae:
	ct = m.G1
	if ct == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = 1
	cD = m.G1
	if cD == aX {
		p = d
		q = g
		r = k
		s = l
		t = h
		u = J
		v = z
		w = aX
		goto a
	}
	n = aW
	goto v
ag:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = K
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ad
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aW = 0
	goto f
X:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aR)))
	cg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	K = cf
	aS = cg
	goto Y
Z:
	ad = aS
	goto aa
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aT = cq
	goto ac
ad:
	m.StepsLeft = b - 1
	cr = Fn12374(m, K)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto ag
	}
	aU = cr
	goto ae
af:
	m.G0 = ad
	aW = aU
	goto f
w:
	if n != 0 {
		aq = d
		ar = g
		as = k
		o = l
		V = z
		goto L
	}
	aY = c + 8
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aY
	ae = base.B2i32(d == 0)
	af = aY
	goto x
y:
	if ae != 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	cG = base.B2i32(aZ&31 == 5)
	if aZ&31 == 5 {
		D = d
		L = k
		N = cG
		O = af
		goto D
	}
g:
	ag = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ag
	cH = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+12)))
	if k != 0 {
		goto ah
	}
	a0 = 1
ai:
	A = a0
	B = ag
	C = cI
	goto z
ah:
	a0 = 4
	goto ai
A:
	m.StepsLeft = b - 1
	cK = Fn11037(m, B, d, 3569, g, Z, A, C)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		p = d
		q = g
		r = A
		s = B
		t = h
		u = n
		v = C
		w = 2
		goto a
	}
	ah = cK
	goto B
E:
	ai = 0
	cO = m.G1
	if cO == 2 {
		goto aj
	}
	a2 = ai
	a3 = ai
ak:
	cV = m.G1
	if cV == 2 {
		goto al
	}
	a4 = ai
am:
	c2 = m.G1
	if c2 == 0 {
		goto an
	}
	P = a2
	Q = a3
ao:
	c5 = m.G1
	if c5 == 0 {
		goto ap
	}
	R = P
aq:
	c7 = m.G1
	a7 = 0
	if base.B2i32(c7 == a7)|base.B2i32(a4 == a7) != 0 {
		goto ar
	}
	a8 = R
as:
	aj = a8
h:
	da = m.G1
	if da == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dk = m.G1
	if dk == 1 {
		p = D
		q = g
		r = L
		s = N
		t = h
		u = n
		v = O
		w = 3
		goto a
	}
	ak = ba
	goto F
aj:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	cU = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = cT
	a3 = cU
	goto ak
au:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = R
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = Q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	ba = 0
	goto i
al:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	a4 = c1
	goto am
an:
	c3 = m.G0
	a5 = c3 - 16
	m.G0 = a5
	c4 = *(*int32)(unsafe.Add(a, _consts[107]))
	P = c4
	Q = a5
	goto ao
ap:
	if P == 0 {
		goto av
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[108]))
	if c6 == 0 {
		aj = P
		goto h
	}
	m.StepsLeft = b - 1
	a6 = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a6
	R = a6
	goto aq
av:
	aj = 28490624
	goto h
ar:
	m.StepsLeft = b - 1
	c8 = Fn11163(m, R)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto au
	}
	a8 = c8
	goto as
at:
	m.G0 = Q + 16
	ba = aj
	goto i
G:
	dm = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	S = dm
	goto H
I:
	al = 0
	m.StepsLeft = b - 1
	do = Fn11065(m, S, D, al, al, al)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		p = D
		q = S
		r = L
		s = N
		t = h
		u = n
		v = O
		w = 4
		goto a
	}
	bb = do
	goto J
K:
	dr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(h+12))) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = am
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ds = m.G0
	an = ds - 16
	m.G0 = an
	if T == 0 {
		goto d
	}
	dt = *(*int32)(unsafe.Add(a, _consts[105]))
	if dt != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn12709(m, T)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = an + 16
	dy = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.G0 = c + 48
	m.StepsLeft = b
	return dy
aw:
	bg = *(*int32)(unsafe.Add(a, _consts[8]))
	if bg == 0 {
		goto ax
	}
	E = bg
ay:
	if E == 0 {
		U = E
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, _consts[110]))
	if dv != 0 {
		U = E
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E+328)))
	m.StepsLeft = b - 1
	Fn5715(m, dw, T)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	dx = Fn5597(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5715(m, dx, T)
	a = m.M
	b = m.StepsLeft
	goto d
ax:
	m.StepsLeft = b - 1
	ao = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		U = ap
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if bh == 0 {
		U = ap
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	E = du
	goto ay
M:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	F = dA
	goto N
O:
	G = 0
	dC = m.G1
	if dC == 2 {
		goto az
	}
	H = F
	bi = G
	bj = G
	bk = G
aA:
	dL = m.G1
	if dL == 2 {
		goto aB
	}
	bl = G
aC:
	dS = m.G1
	dT = m.G1
	if dT != 0 {
		goto aD
	}
	bm = 12
	bn = *(*int32)(unsafe.Add(a, uint32(H+bm)))
	bo = 16
	bp = bn + bo
	dU = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(H+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+bo)))
	dV = *(*int32)(unsafe.Add(a, uint32(bs+44)))
	dW = *(*int32)(unsafe.Add(a, uint32(br+bm)))
	if dV == dW {
		goto aE
	}
	at = bq
aF:
	bt = *(*int32)(unsafe.Add(a, uint32(bn+20)))
	au = dU
	av = bt
	aw = at
	bu = base.B2i32(at == bt)
aG:
	if bu != 0 {
		goto aH
	}
	bv = 1
aI:
	ax = 0
	dY = m.G1
	if base.B2i32(dY == ax)|base.B2i32(bl == ax) != 0 {
		goto aJ
	}
	bw = ax
aK:
	if bw != 0 {
		goto aL
	}
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		p = aq
		q = ar
		r = as
		s = o
		t = F
		u = n
		v = V
		w = 5
		goto a
	}
	ay = bx
	goto P
az:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(W)))
	dI = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(W)+12))
	H = dH
	bi = dK
	bj = dI
	bk = dJ
	goto aA
aO:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = H
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = au
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bx = 0
	goto j
aB:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bl = dR
	goto aC
aD:
	au = bi
	av = bj
	aw = bk
	bu = G
	goto aG
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(bs+48)))
	at = dX
	goto aF
aH:
	bv = dS
	goto aI
aJ:
	bw = bv
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn11460(m, H, av, aw)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aO
	}
	goto aM
aN:
	bx = au
	goto j
Q:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = V
	ec = m.G0
	az = ec - 16
	m.G0 = az
	if o == 0 {
		goto e
	}
	ed = *(*int32)(unsafe.Add(a, _consts[105]))
	if ed != 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn12709(m, o)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = az + 16
	ei = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aC = ei
	goto R
aP:
	by = *(*int32)(unsafe.Add(a, _consts[8]))
	if by == 0 {
		goto aQ
	}
	I = by
aR:
	if I == 0 {
		Y = I
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, _consts[110]))
	if ef != 0 {
		Y = I
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn5715(m, eg, o)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	eh = Fn5597(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5715(m, eh, o)
	a = m.M
	b = m.StepsLeft
	goto e
aQ:
	m.StepsLeft = b - 1
	aA = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	aB = 0
	if aA == aB {
		Y = aB
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bz == 0 {
		Y = aB
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	I = ee
	goto aR
S:
	ek = m.G1
	if ek == 2 {
		goto aS
	}
	aD = aC
aT:
	er = m.G1
	if er == 2 {
		goto aU
	}
	bA = 0
aV:
	ey = m.G1
	if ey == 0 {
		goto aW
	}
	aE = aD
aX:
	eA = m.G1
	bC = 0
	if base.B2i32(eA == bC)|base.B2i32(bA == bC) != 0 {
		goto aY
	}
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
a1:
	eN = m.G1
	if eN == 1 {
		p = ay
		q = aC
		r = as
		s = o
		t = F
		u = n
		v = V
		w = 6
		goto a
	}
	goto T
aS:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aD = eq
	goto aT
a2:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bE
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aE
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bE
	goto a1
aU:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	bA = ex
	goto aV
aW:
	bB = *(*int32)(unsafe.Add(a, uint32(aD+12)))
	*(*int32)(unsafe.Add(a, uint32(bB+16))) = ay
	ez = *(*int32)(unsafe.Add(a, uint32(bB+8)))
	aE = ez
	goto aX
aY:
	bD = 1
	m.StepsLeft = b - 1
	Fn12375(m, aE, bD)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bD {
		goto a2
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bj = Fn11305(m, f, d, i, v, G, w)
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
	bn = Fn11244(m, x, d, i)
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
	aH = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aH
	X = aH
	goto Q
R:
	aJ = 1
	m.StepsLeft = b - 1
	Fn10808(m, X, aJ)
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
	bX = Fn11244(m, y, d, i)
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
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, b, f, g, h, n, i, j, d, k, o, l int32
	e = 0
	if e < l1 {
		goto b
	}
c:
	l = 0
d:
	m.StepsLeft = a
	return l
a:
	k = l0 + d - 1
	o = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if o != 95 {
		l = d
		goto d
	}
	*(*int32)(unsafe.Add(c, uint32(l2))) = k
	m.StepsLeft = a
	return d
b:
	b = e
	f = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = l0 + b
	h = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	n = int32(*(*int8)(unsafe.Add(c, uint32(h)+uint32(_consts[111]))))
	if 0 <= n {
		goto f
	}
	i = base.B2i32(h == 95)
	if i&f != 0 {
		goto g
	}
h:
	j = b + 1
	if l1 != j {
		b = j
		f = i
		goto e
	}
	d = l1
	goto a
f:
	if b != 0 {
		d = b
		goto a
	}
	goto c
g:
	*(*int32)(unsafe.Add(c, uint32(l2))) = g
	goto h
}
func Fn12016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aX, aY, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var b, j, e, g, T, ak, al, z, A, bb, bc, bd, be, bf, bg, bh int32
	var p, bi, am, an, U, d, bj, ao, ap, bk, bl, q, bm, B, bn, bo int32
	var bp, C, D, E, F, bq, aq, br, V, W, G, H, bs, ar, bt, bu int32
	var r, bv, I, bw, bx, by, J, K, L, N, bz, bA, as, at, au, av int32
	var bB, aw, ax, ay, O, az, aA, X, bC, bD, aB, bE, aC, P, aD, aE int32
	var aF, bF, bG, bH, bI, aG, Y, aH, aI, bJ, aJ, aK, bK, Q, Z, aa int32
	var ab, aL, aM, bL, ac, bM, bN, bO, bP, bQ, k, bR, bS, bT, bU, bV int32
	var bW, bX, bY, R, ad, ae, af, ag, ah, ai, aN, bZ, b0, b1, b2, b3 int32
	var b4, b5, aO, b6, aP, n, aQ, b7, b8, aj, aR, aS, S, b9, aT, ca int32
	var cb, aU, h, cc, cd, ce, cf, cg, ch, ci, cj, l, ck, cl, cm, aV int32
	var cn, aW, co, s, t, u, v, w, x, y, cp, cq, cr, cs, ct, cu int32
	var i, cv, cw, cx int32
	var cy, cz, cA, cB int64
	o = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	b = l0
	j = l1
	e = l2
	g = l3
	T = o
	ak = o
	al = o
	z = o
	A = o
h:
	bb = m.G1
	if bb == 2 {
		goto i
	}
	p = o
j:
	bi = m.G1
	if bi == 0 {
		goto k
	}
	U = ak
	d = al
l:
	bj = m.G1
	ao = 0
	if base.B2i32(bj == ao)|base.B2i32(p == ao) != 0 {
		goto m
	}
	q = T
n:
	bm = m.G1
	if bm != 0 {
		goto o
	}
	B = base.B2i32(q == 0)
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	C = q
	D = B
	E = z
	F = A
r:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	V = C
	W = D
	G = E
	H = F
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	r = V
w:
	bv = m.G1
	if bv != 0 {
		goto x
	}
	I = base.B2i32(r == 0)
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
	J = r
	K = I
	L = G
	N = H
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	as = J
	at = K
	au = L
	av = N
D:
	bB = m.G1
	if bB == 0 {
		goto E
	}
	Q = b
	Z = e
	aa = as
	ab = at
	aL = au
	aM = av
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
	aW = Q
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 36
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = a2
	j = ba
	e = a3
	g = a4
	T = a5
	ak = a6
	al = a7
	z = a8
	A = a9
	goto h
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = y
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 36
	m.StepsLeft = c
	return 0
i:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	p = bh
	goto j
k:
	am = m.G0
	an = am - 32
	m.G0 = an
	U = am
	d = an
	goto l
m:
	ap = 1
	m.StepsLeft = c - 1
	bk = Fn12094(m, b, j, ap)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == ap {
		s = b
		t = e
		u = T
		v = U
		w = z
		x = A
		y = 0
		goto a
	}
	q = bk
	goto n
o:
	B = U
	goto p
q:
	if B != 0 {
		V = q
		W = B
		G = z
		H = A
		goto u
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bp = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bp
	D = b + 4
	E = bo
	F = b + 276
	goto r
s:
	m.StepsLeft = c - 1
	Fn11647(m, D, F, E, C, 295)
	a = m.M
	c = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		s = b
		t = e
		u = C
		v = D
		w = E
		x = F
		y = aq
		goto a
	}
	goto t
v:
	ar = 1
	m.StepsLeft = c - 1
	bt = Fn12094(m, b, g, ar)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == ar {
		s = b
		t = e
		u = V
		v = W
		w = G
		x = H
		y = 2
		goto a
	}
	r = bt
	goto w
x:
	I = W
	goto y
z:
	if I != 0 {
		as = r
		at = I
		au = G
		av = H
		goto D
	}
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	J = by
	K = b + 4
	L = bx
	N = b + 276
	goto A
B:
	m.StepsLeft = c - 1
	Fn11647(m, K, N, L, J, 295)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		s = b
		t = e
		u = J
		v = K
		w = L
		x = N
		y = 3
		goto a
	}
	goto C
E:
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax == 161 {
		goto J
	}
	ay = 0
K:
	if ax == 48 {
		goto L
	}
	O = ay
M:
	if j == 0 {
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if az == 108 {
		goto b
	}
	if az != 83 {
		aB = O
		goto c
	}
b:
	if g == 0 {
		goto d
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aA == 108 {
		goto d
	}
	if aA != 83 {
		X = O
		goto N
	}
d:
	X = O | 2
N:
	if j != 0 {
		aB = X
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aC = X
	P = bC - bD
O:
	if g == 0 {
		goto P
	}
	aF = 8
	bF = *(*int32)(unsafe.Add(a, uint32(e+aF)))
	bG = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bI = *(*int32)(unsafe.Add(a, uint32(g+aF)))
	aG = bG
	Y = bF
	aH = bH + bI
Q:
	aI = b + 28
	bJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aH - P
	aK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y - aK
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aK - aG
	bK = *(*int32)(unsafe.Add(a, uint32(b)))
	cy = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cz
	Q = bK
	Z = d + 8
	aa = aC
	ab = aJ
	aL = P
	aM = Y
	goto F
J:
	ay = aw
	goto K
L:
	O = aw
	goto M
c:
	bE = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aC = aB
	P = bE
	goto O
P:
	aD = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aG = aE
	Y = aD
	aH = aD - aE
	goto Q
G:
	ac = 0
	bM = m.G1
	if bM == 2 {
		goto R
	}
	R = Q
	ad = ab
	ae = aa
	af = Z
	ag = j
	ah = g
	ai = d
	aN = ac
S:
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	aO = ac
U:
	b6 = m.G1
	if b6 == 0 {
		goto V
	}
	n = aN
	aQ = ac
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
Y:
	b9 = m.G1
	aT = 0
	if base.B2i32(b9 == aT)|base.B2i32(aO == aT) != 0 {
		goto Z
	}
	aU = n
aa:
	h = aU
ab:
	cc = m.G1
	if cc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		s = Q
		t = Z
		u = aa
		v = ab
		w = aL
		x = aM
		y = 4
		goto a
	}
	aW = aV
	goto H
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 32
	bQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = bR
	ad = bY
	ae = bS
	af = bT
	ag = bU
	ah = bV
	ai = bW
	aN = bX
	goto S
ad:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 32
	aV = 0
	goto e
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aO = b5
	goto U
V:
	aP = *(*int32)(unsafe.Add(a, uint32(R)))
	n = aP
	aQ = base.B2i32(aP == 0)
	goto W
X:
	if aQ != 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aR = b8 - aj
	aS = n + aj
	S = (-12 - aS) & 3
	if uint32(aR) < uint32(S) {
		goto f
	}
	if !(uint32(aR-S) < 32) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = S + aj + 32
		h = S + (aS + 12)
		goto ab
	}
f:
	goto Y
Z:
	m.StepsLeft = c - 1
	ca = Fn11581(m, R, 32, 4)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ad
	}
	aU = ca
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(ae)
	cd = 123
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cd)
	cA = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cB
	aV = h
	goto e
I:
	m.G0 = d + 32
	m.StepsLeft = c
	return aW
}
func Fn12017(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bJ, bK, bL, bM, bN, d, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, g, k, aO, aj, ak, aP, al, am, an, ao, r, s, b0 int32
	var b1, b2, b3, b4, b5, b6, t, b7, b8, aQ, b9, c, E, ca, aR, cb int32
	var aS, aT, aU, aV, ap, aW, cc, cd, F, u, v, l, w, x, y, n int32
	var ce, aX, cf, cg, ch, G, ci, aq, h, z, aY, A, cj, aZ, ar, H int32
	var B, a0, as, a1, ck, a2, at, a3, a4, a5, I, C, a6, au, a7, cl int32
	var a8, a9, J, K, ba, bb, L, N, O, av, aw, ax, P, Q, R, cm int32
	var bc, cn, bd, ay, az, aA, aB, aC, aD, aE, aF, co, S, cp, be, aG int32
	var cq, cr, cs, ct, cu, o, cv, cw, cx, cy, cz, T, aH, aI, aJ, bf int32
	var cA, cB, cC, cD, cE, cF, cG, bg, cH, bh, i, bi, cI, cJ, aK, bj int32
	var bk, U, cK, bl, cL, cM, bm, j, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var p, cV, cW, cX, bn, cY, aL, cZ, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, bx, by, c0, bz, c1, c2, c3, c4, c5, c6, c7, bA, c8, c9, da int32
	var db, dc, dd, de, bB, df, dg, q, aM, dh, bC, di, dj, dk, dl, dm int32
	var dn, do, dp, bD, dq, dr, ds, dt, du, dv, dw, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, dx, dy, dz, dA, dB, dC, e, dD, dE int32
	var dF int32
	var dG, ah, dH, D, dI, aN, bE, ai float64
	var dJ, bF, bG, dK, bH, bI, dL, dM, dN, dO int64
	_ = di
	f = 0
	bJ = m.G1
	if bJ == 2 {
		goto e
	}
	g = l0
	k = l1
	aO = f
	aj = f
	ak = f
	aP = f
	al = f
	am = f
	an = f
	ah = float64(0)
	ao = f
	r = f
	s = f
f:
	b0 = m.G1
	if b0 == 2 {
		goto g
	}
	t = f
h:
	b7 = m.G1
	if b7 == 0 {
		goto i
	}
	c = aO
	E = aP
j:
	ca = m.G1
	if ca == 0 {
		goto k
	}
	F = k
	u = aj
	v = ak
	l = E
	w = al
	x = am
	y = an
	n = ao
l:
	ce = m.G1
	aX = 0
	if base.B2i32(ce == aX)|base.B2i32(t == aX) != 0 {
		goto m
	}
	D = ah
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	G = F
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	L = g
	N = G
	O = u
	av = v
	aw = w
	ax = x
	P = y
	Q = r
	R = s
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
t:
	bd = L
	ay = N
	az = O
	aA = av
	aB = aw
	aC = ax
	aD = P
	aE = Q
	aF = R
u:
	co = m.G1
	if co == 0 {
		goto v
	}
	S = bd
w:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(t == 2) != 0 {
		goto x
	}
	aL = S
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	bo = aL
	bp = ay
	bq = az
	br = aA
	bs = l
	bt = aB
	bu = aC
	bv = aD
	bE = D
	bw = n
	bx = aE
	by = aF
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(t == 3) != 0 {
		goto B
	}
C:
	dw = m.G1
	if dw == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 56
	bN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dG = *(*float64)(unsafe.Add(a, uint32(d)+40))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bO
	k = bZ
	aO = bP
	aj = bQ
	ak = bR
	aP = bS
	al = bT
	am = bU
	an = bV
	ah = dG
	ao = bW
	r = bX
	s = bY
	goto f
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = ag
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ad
	*(*float64)(unsafe.Add(a, uint32(e)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = af
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 56
	m.StepsLeft = b
	return 0
g:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	t = b6
	goto h
i:
	b8 = m.G0
	aQ = b8 + -64
	m.G0 = aQ
	b9 = *(*int32)(unsafe.Add(a, uint32(k)))
	c = aQ
	E = base.B2i32(b9 != 59)
	goto j
k:
	if E != 0 {
		bo = g
		bp = k
		bq = aj
		br = ak
		bs = E
		bt = al
		bu = am
		bv = an
		bE = ah
		bw = ao
		bx = r
		by = s
		goto A
	}
	aR = g + 28
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cb + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	aT = k + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = k + 4
	ap = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aU - ap
	aW = g + 172
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap - cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	F = ap
	u = aU
	v = aT
	l = aS
	w = aV
	x = c + 63
	y = aW
	n = cd
	goto l
m:
	m.StepsLeft = b - 1
	dH = Fn11911(m, F, u, x)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		V = g
		W = F
		X = u
		Y = v
		Z = l
		aa = w
		ab = x
		ac = y
		ai = ah
		ad = n
		ae = r
		af = s
		ag = 0
		goto a
	}
	D = dH
	goto n
o:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	G = base.B2i32(ch != 1)
	goto p
q:
	if G != 0 {
		bd = g
		ay = G
		az = u
		aA = v
		aB = w
		aC = x
		aD = y
		aE = r
		aF = s
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	z = aq - h
	aY = 20
	if uint32(z) < uint32(aY) {
		goto E
	}
	A = aY
F:
	cj = *(*int32)(unsafe.Add(a, uint32(y)))
	if h == aq {
		goto G
	}
	ar = 0
	H = h
	B = A
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(B) < 8 {
		goto I
	}
	a0 = 8
	dJ = *(*int64)(unsafe.Add(a, uint32(H)))
	bF = dJ ^ base.I64_extend_i32_u(ar)*72340172838076673
	bG = -9187201950435737472
	if (72340172838076672-bF|bF)&bG == bG {
		H = H + a0
		B = B - a0
		goto H
	}
J:
	as = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = as + H
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if ck == ar {
		at = a1
		goto L
	}
	a2 = as + 1
	if B != a2 {
		as = a2
		goto K
	}
M:
	at = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	if at != 0 {
		goto N
	}
	a3 = A
O:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a3
	if uint32(z) < 21 {
		J = ar
		K = 0
		goto b
	}
	a4 = 3
	a5 = 0
	I = 25348061
	C = a4
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(C) < 8 {
		goto Q
	}
	a6 = 8
	dK = *(*int64)(unsafe.Add(a, uint32(I)))
	bH = dK ^ base.I64_extend_i32_u(a5)*72340172838076673
	bI = -9187201950435737472
	if (72340172838076672-bH|bH)&bI == bI {
		I = I + a6
		C = C - a6
		goto P
	}
R:
	au = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = au + I
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if cl == a5 {
		a9 = a7
		goto T
	}
	a8 = au + 1
	if C != a8 {
		au = a8
		goto S
	}
U:
	a9 = 0
T:
	J = a4
	K = a9
b:
	ba = 25348061
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ba
	if K != 0 {
		goto V
	}
	bb = J
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bb
	dL = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dM
	L = c + 24
	N = c + 16
	O = z
	av = A
	aw = J
	ax = aq
	P = h - cj
	Q = g + 264
	R = g + 4
	goto r
E:
	A = z
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	if 21 <= uint32(z) {
		goto X
	}
	aZ = 0
Y:
	J = aZ
	K = 0
	goto b
X:
	aZ = 3
	goto Y
I:
	if B == 0 {
		goto M
	}
	goto J
N:
	a3 = at - h
	goto O
Q:
	if C == 0 {
		goto U
	}
	goto R
V:
	bb = K - ba
	goto W
s:
	m.StepsLeft = b - 1
	Fn11656(m, R, Q, P, O, 315, L, N)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cn = m.G1
	if cn == bc {
		V = L
		W = N
		X = O
		Y = av
		Z = l
		aa = aw
		ab = ax
		ac = P
		ai = D
		ad = n
		ae = Q
		af = R
		ag = bc
		goto a
	}
	goto t
v:
	dN = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dN
	S = c + 8
	goto w
x:
	be = 2
	aG = 0
	cq = m.G1
	if cq == be {
		goto Z
	}
	T = n
	aH = l
	aI = be
	aJ = S
	aN = D
	bf = aG
aa:
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	bg = aG
ac:
	cH = m.G1
	if cH == 0 {
		goto ad
	}
	i = bf
	bi = aG
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
ag:
	cK = m.G1
	bl = 0
	if base.B2i32(cK == bl)|base.B2i32(bg == bl) != 0 {
		goto ah
	}
	bm = i
ai:
	j = bm
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cY = m.G1
	if cY == 1 {
		V = S
		W = ay
		X = az
		Y = aA
		Z = l
		aa = aB
		ab = aC
		ac = aD
		ai = D
		ad = n
		ae = aE
		af = aF
		ag = 2
		goto a
	}
	aL = bn
	goto y
Z:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 28
	cu = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(o)))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dI = *(*float64)(unsafe.Add(a, uint32(o)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(o)+4))
	T = cv
	aH = cz
	aI = cw
	aJ = cx
	aN = dI
	bf = cy
	goto aa
al:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aJ
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = i
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 28
	bn = 0
	goto c
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	bg = cG
	goto ac
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(T)))
	i = bh
	bi = base.B2i32(bh == 0)
	goto ae
af:
	if bi != 0 {
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bj = cJ - aK
	bk = i + aK
	U = (-12 - bk) & 7
	if uint32(bj) < uint32(U) {
		goto d
	}
	if !(uint32(bj-U) < 24) {
		*(*int32)(unsafe.Add(a, uint32(i+8))) = U + aK + 24
		j = U + (bk + 12)
		goto aj
	}
d:
	goto ag
ah:
	m.StepsLeft = b - 1
	cL = Fn11581(m, T, 24, 8)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto al
	}
	bm = cL
	goto ai
ak:
	*(*float64)(unsafe.Add(a, uint32(j)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aH
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aI)
	cO = 55
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(cO)
	dO = *(*int64)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dO
	bn = j
	goto c
z:
	m.G0 = c - -64
	m.StepsLeft = b
	return aL
B:
	bz = 0
	c1 = m.G1
	if c1 == 2 {
		goto am
	}
	bA = bz
an:
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	bB = bz
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	aM = bA
ar:
	dh = m.G1
	bC = 0
	if base.B2i32(dh == bC)|base.B2i32(bB == bC) != 0 {
		goto as
	}
at:
	dk = m.G1
	if dk == 0 {
		goto au
	}
av:
	dv = m.G1
	if dv == 1 {
		V = bo
		W = bp
		X = bq
		Y = br
		Z = bs
		aa = bt
		ab = bu
		ac = bv
		ai = bE
		ad = bw
		ae = bx
		af = by
		ag = 3
		goto a
	}
	goto C
am:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bA = c7
	goto an
aw:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	bD = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + bD
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aM
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bD
	goto av
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bB = de
	goto ap
aq:
	dg = m.G0
	q = dg - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 4213
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 25259311
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25298933
	*(*int32)(unsafe.Add(a, uint32(q))) = 25307737
	aM = q
	goto ar
as:
	m.StepsLeft = b - 1
	di = Fn12645(m, 28475392, 25402282, aM)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn12498(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bc = Fn12094(m, e, i, aq)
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
	Fn11647(m, w, x, y, v, 295)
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
	bp = Fn11713(m, B, A, z, C, H, D, H, E, F, H, G, b, H)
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
	bN = Fn11635(m, L, ai, aj, ak, 2)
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
func Fn12191(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25214876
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
	Fn11653(m, Y, Z, k, aa, 253, h)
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
	Fn12193(m, ad, k, ae, 25214876, 22)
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
	c9 = Fn12204(m, g, v)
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
	dj = Fn12204(m, g, v)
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
func Fn12680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
